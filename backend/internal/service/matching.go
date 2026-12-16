package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

var (
	ErrMatchingForbidden = errors.New("matching access is forbidden")
	ErrMatchingInvalid   = errors.New("task cannot be matched")
)

type MatchingService struct {
	tasks         *repository.TaskRepository
	matches       *repository.MatchingRepository
	evidence      *repository.ExecutorEvidenceRepository
	users         *repository.UserRepository
	executors     *repository.ExecutorRepository
	trust         *TrustService
	notifications *NotificationService
	ai            *aiclient.Client
	aiUsage       *repository.AIUsageRepository
	scoring       MatchScoring
	pricing       AIUsagePricing
}

func NewMatchingService(
	tasks *repository.TaskRepository,
	matches *repository.MatchingRepository,
	evidence *repository.ExecutorEvidenceRepository,
	users *repository.UserRepository,
	executors *repository.ExecutorRepository,
	trust *TrustService,
	notifications *NotificationService,
	ai *aiclient.Client,
	aiUsage *repository.AIUsageRepository,
	scoring MatchScoring,
	pricing AIUsagePricing,
) *MatchingService {
	return &MatchingService{
		tasks: tasks, matches: matches, evidence: evidence, users: users, executors: executors, trust: trust,
		notifications: notifications, ai: ai, aiUsage: aiUsage, scoring: scoring, pricing: pricing,
	}
}

func (s *MatchingService) MatchTask(ctx context.Context, userID, taskID string) (*model.MatchingResponse, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCustomer(ctx, userID); err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, repository.ErrTaskForbidden
	}
	if task.Status != model.TaskStatusPublished {
		return nil, repository.ErrTaskState
	}
	if len(task.RequiredSkills) == 0 {
		return nil, fmt.Errorf("%w: task must define required_skills", ErrMatchingInvalid)
	}

	catalog, err := s.evidence.ListSkills(ctx)
	if err != nil {
		return nil, err
	}
	knownSkills := make(map[string]struct{}, len(catalog))
	for _, skill := range catalog {
		knownSkills[canonicalSkill(skill.Name)] = struct{}{}
	}
	unsupported := make([]string, 0)
	for _, required := range task.RequiredSkills {
		if _, ok := knownSkills[canonicalSkill(required)]; !ok {
			unsupported = append(unsupported, required)
		}
	}
	if len(unsupported) > 0 {
		return &model.MatchingResponse{
			TaskID: task.ID, TaskStatus: task.Status, Matches: []*model.Match{},
			Message:           "Некоторые обязательные навыки отсутствуют в каталоге; обновите задачу или каталог.",
			UnsupportedSkills: unsupported, Retryable: true,
		}, nil
	}

	candidates, err := s.matches.ListCandidates(ctx, taskID)
	if err != nil {
		return nil, err
	}
	userIDs := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		userIDs = append(userIDs, candidate.UserID)
	}
	trustScores, err := s.trust.GetScoresByUserIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	for i := range candidates {
		trustScore := trustScores[candidates[i].UserID]
		candidates[i].TrustRating = &trustScore
		candidates[i].TrustScore = trustScore.Score
	}
	repeatCollaborators, err := s.matches.AcceptedPilotExecutorIDs(ctx, task.CustomerID)
	if err != nil {
		return nil, err
	}
	ranked := rankCandidates(task, candidates, repeatCollaborators, s.scoring)
	if len(ranked) == 0 {
		return &model.MatchingResponse{
			TaskID: task.ID, TaskStatus: task.Status, Matches: []*model.Match{},
			Message:   "Подходящих исполнителей не найдено: проверьте обязательные навыки, сведения профилей и подтверждённый юридический статус.",
			Retryable: true,
		}, nil
	}

	toSave := make([]*model.Match, 0, len(ranked))
	for _, item := range ranked {
		details, err := json.Marshal(item.details)
		if err != nil {
			return nil, fmt.Errorf("encode match details: %w", err)
		}
		toSave = append(toSave, &model.Match{
			TaskID: task.ID, ExecutorID: item.candidate.ProfileID,
			MatchScore: item.score, ScoreCoverage: item.coverage, Details: details,
		})
	}
	if err := s.matches.SaveMatches(ctx, task.ID, userID, toSave); err != nil {
		return nil, err
	}
	for _, item := range ranked {
		s.notifications.NotifyBestEffort(ctx, item.candidate.UserID, "invitation",
			"Новое приглашение на проект",
			fmt.Sprintf("Вас пригласили на задачу «%s» — откройте карточку и ответьте.", task.Title),
			"/opportunity/"+task.ID)
	}

	results, err := s.matches.ListForTask(ctx, task.ID)
	if err != nil {
		return nil, err
	}
	if err := s.attachTrustScoresToMatches(ctx, results); err != nil {
		return nil, err
	}
	return &model.MatchingResponse{
		TaskID: task.ID, TaskStatus: model.TaskStatusMatching, Matches: results,
		Message: "Созданы приглашения для наиболее релевантных исполнителей.",
	}, nil
}

func (s *MatchingService) RespondToInvitation(ctx context.Context, userID, matchID, decision string) error {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return err
	}
	if decision != "accept" && decision != "decline" {
		return fmt.Errorf("%w: decision must be accept or decline", ErrMatchingInvalid)
	}
	if err := s.matches.RespondToInvitation(ctx, userID, matchID, decision); err != nil {
		return err
	}
	if taskID, taskTitle, customerID, err := s.matches.MatchContext(ctx, matchID); err == nil {
		verb := "отклонил"
		if decision == "accept" {
			verb = "принял"
		}
		s.notifications.NotifyBestEffort(ctx, customerID, "invitation_response",
			"Ответ на приглашение",
			fmt.Sprintf("Исполнитель %s приглашение на задачу «%s».", verb, taskTitle),
			"/request/"+taskID)
	}
	return nil
}

// ApplyToTask — самостоятельный отклик исполнителя на опубликованную задачу.
// Отклик сразу считается согласием участвовать (match ACCEPTED), задача
// переходит в IN_REVIEW, заказчик получает уведомление.
func (s *MatchingService) ApplyToTask(ctx context.Context, userID, taskID string) (*model.Match, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	profile, err := s.executors.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	switch task.Status {
	case model.TaskStatusPublished, model.TaskStatusMatching, model.TaskStatusInReview:
	default:
		return nil, repository.ErrTaskState
	}
	candidates, err := s.matches.ListCandidates(ctx, taskID)
	if err != nil {
		return nil, err
	}
	var candidate *model.MatchCandidate
	for i := range candidates {
		if candidates[i].UserID == userID {
			candidate = &candidates[i]
			break
		}
	}
	if candidate == nil {
		return nil, fmt.Errorf("%w: executor is not eligible or has already responded", repository.ErrMatchState)
	}
	trustScores, err := s.trust.GetScoresByUserIDs(ctx, []string{userID})
	if err != nil {
		return nil, err
	}
	trustScore := trustScores[userID]
	candidate.TrustRating = &trustScore
	candidate.TrustScore = trustScore.Score
	repeatCollaborators, err := s.matches.AcceptedPilotExecutorIDs(ctx, task.CustomerID)
	if err != nil {
		return nil, err
	}
	score, coverage, details := scoreCandidate(task, *candidate, repeatCollaborators[profile.ID], s.scoring)
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return nil, fmt.Errorf("encode match details: %w", err)
	}
	if err := s.matches.ApplyToTask(ctx, taskID, profile.ID, &model.Match{
		TaskID: task.ID, ExecutorID: profile.ID,
		MatchScore: score, ScoreCoverage: coverage, Details: detailsJSON,
	}); err != nil {
		return nil, err
	}
	name := candidate.Specialization
	if name == "" {
		name = "Исполнитель"
	}
	s.notifications.NotifyBestEffort(ctx, task.CustomerID, "invitation_response",
		"Новый отклик на задачу",
		fmt.Sprintf("%s откликнулся на задачу «%s» — откройте карточку и выберите специалиста.", name, task.Title),
		"/request/"+task.ID)

	matches, err := s.matches.ListForTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	for _, match := range matches {
		if match.ExecutorID == profile.ID {
			return match, nil
		}
	}
	return nil, repository.ErrMatchNotFound
}

func (s *MatchingService) AssignExecutor(ctx context.Context, userID, taskID, matchID string, revision int) (*model.Task, error) {
	if err := s.ensureCustomer(ctx, userID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(matchID) == "" {
		return nil, fmt.Errorf("%w: match_id is required", ErrMatchingInvalid)
	}
	if err := s.matches.AssignExecutor(ctx, taskID, userID, matchID, revision); err != nil {
		return nil, err
	}
	return s.tasks.GetByID(ctx, taskID)
}

func (s *MatchingService) ListTaskMatches(ctx context.Context, userID, taskID string) ([]*model.Match, error) {
	task, err := s.tasks.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.ensureCustomer(ctx, userID); err != nil {
		return nil, err
	}
	if task.CustomerID != userID {
		return nil, repository.ErrTaskForbidden
	}
	matches, err := s.matches.ListForTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := s.attachTrustScoresToMatches(ctx, matches); err != nil {
		return nil, err
	}
	return matches, nil
}

func (s *MatchingService) ListMyInvitations(ctx context.Context, userID string) ([]*model.MatchInvitation, error) {
	if err := s.ensureExecutor(ctx, userID); err != nil {
		return nil, err
	}
	invitations, err := s.matches.ListForExecutor(ctx, userID)
	if err != nil {
		return nil, err
	}
	matches := make([]*model.Match, 0, len(invitations))
	for _, invitation := range invitations {
		matches = append(matches, &invitation.Match)
	}
	if err := s.attachTrustScoresToMatches(ctx, matches); err != nil {
		return nil, err
	}
	return invitations, nil
}

func (s *MatchingService) attachTrustScoresToMatches(ctx context.Context, matches []*model.Match) error {
	userIDs := make([]string, 0, len(matches))
	for _, match := range matches {
		userIDs = append(userIDs, match.Executor.UserID)
	}
	scores, err := s.trust.GetScoresByUserIDs(ctx, userIDs)
	if err != nil {
		return err
	}
	for _, match := range matches {
		score := scores[match.Executor.UserID]
		match.Executor.TrustRating = &score
		match.Executor.TrustScore = score.Score
	}
	return nil
}

func (s *MatchingService) ensureCustomer(ctx context.Context, userID string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != model.RoleCustomer || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return ErrMatchingForbidden
	}
	return nil
}

func (s *MatchingService) ensureExecutor(ctx context.Context, userID string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.Role != model.RoleExecutor || (user.Status != model.StatusActive && user.Status != model.StatusDemo) {
		return ErrMatchingForbidden
	}
	_, err = s.executors.GetByUserID(ctx, userID)
	return err
}
