package model

type Skill struct {
	ID       string `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	Category string `json:"category,omitempty" db:"category"`
}

type ExecutorSkill struct {
	ID                string `json:"id" db:"id"`
	ExecutorID        string `json:"executor_id" db:"executor_id"`
	SkillID           string `json:"skill_id" db:"skill_id"`
	ProficiencyLevel  int    `json:"proficiency_level,omitempty" db:"proficiency_level"`
	Verified          bool   `json:"verified,omitempty" db:"verified"`
}