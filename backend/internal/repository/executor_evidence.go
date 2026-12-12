package repository

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSkillNotFound = errors.New("skill not found")

type ExecutorEvidenceRepository struct {
	db *pgxpool.Pool
}

func NewExecutorEvidenceRepository(db *pgxpool.Pool) *ExecutorEvidenceRepository {
	return &ExecutorEvidenceRepository{db: db}
}

func (r *ExecutorEvidenceRepository) ListSkills(ctx context.Context) ([]model.ExecutorSkillView, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, category FROM skills ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	skills := make([]model.ExecutorSkillView, 0)
	for rows.Next() {
		var skill model.ExecutorSkillView
		if err := rows.Scan(&skill.SkillID, &skill.Name, &skill.Category); err != nil {
			return nil, err
		}
		skills = append(skills, skill)
	}
	return skills, rows.Err()
}

func (r *ExecutorEvidenceRepository) ListExecutorSkills(ctx context.Context, userID string) ([]model.ExecutorSkillView, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.name, s.category, es.proficiency_level, es.verified
		FROM executor_skills es
		JOIN skills s ON s.id = es.skill_id
		WHERE es.executor_id = $1
		ORDER BY s.name
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	skills := make([]model.ExecutorSkillView, 0)
	for rows.Next() {
		var skill model.ExecutorSkillView
		if err := rows.Scan(&skill.SkillID, &skill.Name, &skill.Category, &skill.ProficiencyLevel, &skill.Verified); err != nil {
			return nil, err
		}
		skills = append(skills, skill)
	}
	return skills, rows.Err()
}

// ListSkillsByUserIDs возвращает навыки для набора пользователей одним запросом.
func (r *ExecutorEvidenceRepository) ListSkillsByUserIDs(ctx context.Context, userIDs []string) (map[string][]model.ExecutorSkillView, error) {
	result := make(map[string][]model.ExecutorSkillView, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT es.executor_id, s.id, s.name, s.category, es.proficiency_level, es.verified
		FROM executor_skills es
		JOIN skills s ON s.id = es.skill_id
		WHERE es.executor_id = ANY($1::uuid[])
		ORDER BY s.name
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ownerID string
		var skill model.ExecutorSkillView
		if err := rows.Scan(&ownerID, &skill.SkillID, &skill.Name, &skill.Category, &skill.ProficiencyLevel, &skill.Verified); err != nil {
			return nil, err
		}
		result[ownerID] = append(result[ownerID], skill)
	}
	return result, rows.Err()
}

// ListProjectsByUserIDs возвращает портфолио-проекты для набора пользователей.
func (r *ExecutorEvidenceRepository) ListProjectsByUserIDs(ctx context.Context, userIDs []string) (map[string][]model.PortfolioProject, error) {
	result := make(map[string][]model.PortfolioProject, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT executor_id, id, title, description, technologies, industry, project_status, verification_status, created_at
		FROM projects WHERE executor_id = ANY($1::uuid[])
		ORDER BY created_at DESC, id DESC
	`, userIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ownerID string
		var project model.PortfolioProject
		if err := rows.Scan(&ownerID, &project.ID, &project.Title, &project.Description, &project.Technologies,
			&project.Industry, &project.ProjectStatus, &project.VerificationStatus, &project.CreatedAt); err != nil {
			return nil, err
		}
		project.ExecutorID = ownerID
		result[ownerID] = append(result[ownerID], project)
	}
	return result, rows.Err()
}

func (r *ExecutorEvidenceRepository) ReplaceExecutorSkills(ctx context.Context, userID string, skills []model.ExecutorSkillInput) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var profileID string
	if err := tx.QueryRow(ctx, `SELECT id FROM executor_profiles WHERE user_id = $1 FOR UPDATE`, userID).Scan(&profileID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrExecutorNotFound
		}
		return err
	}

	verified := make(map[string]bool)
	rows, err := tx.Query(ctx, `SELECT skill_id, verified FROM executor_skills WHERE executor_id = $1`, userID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var skillID string
		var isVerified bool
		if err := rows.Scan(&skillID, &isVerified); err != nil {
			rows.Close()
			return err
		}
		verified[skillID] = isVerified
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	if _, err := tx.Exec(ctx, `DELETE FROM executor_skills WHERE executor_id = $1`, userID); err != nil {
		return err
	}
	for _, skill := range skills {
		isVerified := verified[skill.SkillID]
		_, err := tx.Exec(ctx, `
			INSERT INTO executor_skills (executor_id, skill_id, proficiency_level, verified)
			SELECT $1, id, $3, $4 FROM skills WHERE id = $2
		`, userID, skill.SkillID, skill.ProficiencyLevel, isVerified)
		if err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM skills WHERE id = $1)`, skill.SkillID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrSkillNotFound
		}
	}
	return tx.Commit(ctx)
}

func (r *ExecutorEvidenceRepository) CreateProject(ctx context.Context, userID string, input model.CreatePortfolioProjectInput) (*model.PortfolioProject, error) {
	project := &model.PortfolioProject{
		ExecutorID:         userID,
		Title:              input.Title,
		Description:        input.Description,
		Technologies:       input.Technologies,
		Industry:           input.Industry,
		ProjectStatus:      "portfolio",
		VerificationStatus: "unverified",
	}
	err := r.db.QueryRow(ctx, `
		INSERT INTO projects (executor_id, title, description, technologies, industry, project_status, verification_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at
	`, project.ExecutorID, project.Title, project.Description, project.Technologies, project.Industry, project.ProjectStatus, project.VerificationStatus).
		Scan(&project.ID, &project.CreatedAt)
	if err != nil {
		return nil, err
	}
	return project, nil
}

func (r *ExecutorEvidenceRepository) ListProjects(ctx context.Context, userID string) ([]model.PortfolioProject, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, executor_id, title, description, technologies, industry, project_status, verification_status, created_at
		FROM projects WHERE executor_id = $1 ORDER BY created_at DESC, id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	projects := make([]model.PortfolioProject, 0)
	for rows.Next() {
		var project model.PortfolioProject
		if err := rows.Scan(&project.ID, &project.ExecutorID, &project.Title, &project.Description, &project.Technologies,
			&project.Industry, &project.ProjectStatus, &project.VerificationStatus, &project.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}
