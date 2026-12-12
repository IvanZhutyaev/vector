package model

import "time"

type Review struct {
	ID          string    `json:"id"`
	PilotID     string    `json:"pilot_id"`
	TaskID      string    `json:"task_id"`
	AuthorID    string    `json:"author_id"`
	AuthorRole  string    `json:"author_role"`
	SubjectType string    `json:"subject_type"`
	SubjectID   string    `json:"subject_id"`
	Rating      int       `json:"rating"`
	Text        string    `json:"text"`
	CreatedAt   time.Time `json:"created_at"`
}

type ReviewAuthor struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role"`
}

type ReviewWithAuthor struct {
	Review
	Author ReviewAuthor `json:"author"`
}

type ReviewSummary struct {
	Count     int      `json:"count"`
	AvgRating *float64 `json:"avg_rating"`
}

type ReviewList struct {
	Summary ReviewSummary      `json:"summary"`
	Items   []ReviewWithAuthor `json:"items"`
}

type CreateReviewInput struct {
	Rating int    `json:"rating"`
	Text   string `json:"text"`
}
