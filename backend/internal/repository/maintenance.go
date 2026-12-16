package repository

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The notice marker and inbox item commit together, including across replicas.
func RunMaintenance(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `WITH due AS (
    SELECT t.id,t.deadline FROM tasks t
    WHERE t.deadline<now() AND t.status IN ('PUBLISHED','MATCHING','IN_REVIEW','ASSIGNED','PILOT_ACTIVE')
    AND NOT EXISTS(SELECT FROM deadline_notices n WHERE n.task_id=t.id AND n.deadline=t.deadline)
    ORDER BY t.deadline,t.id LIMIT 200 FOR UPDATE SKIP LOCKED
 ), sent AS (
    INSERT INTO deadline_notices(task_id,deadline) SELECT id,deadline FROM due
    ON CONFLICT DO NOTHING RETURNING task_id
 ), notices AS (
    INSERT INTO notifications(user_id,type,title,message,link)
    SELECT t.customer_id,'deadline','Срок задачи истёк',t.title,'/request/'||t.id
    FROM sent s JOIN tasks t ON s.task_id=t.id RETURNING user_id
 )
 INSERT INTO activity_log(company_id,event,subject_id)
 SELECT t.company_id,'task.overdue',t.id FROM sent s JOIN tasks t ON t.id=s.task_id`)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `DELETE FROM account_factors WHERE expires_at<=now();
 DELETE FROM refresh_tokens WHERE id IN (SELECT id FROM refresh_tokens
 WHERE expires_at<now()-interval '7 days' LIMIT 1000)`)
	return err
}

func Maintain(ctx context.Context, db *pgxpool.Pool) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		batch, cancel := context.WithTimeout(ctx, 20*time.Second)
		err := RunMaintenance(batch, db)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.Error("scheduled maintenance failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
