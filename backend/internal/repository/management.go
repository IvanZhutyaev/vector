package repository

import (
	"context"
	_ "embed"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
)

// One statement keeps all dashboard panels on the same PostgreSQL snapshot.
//
//go:embed management.sql
var managementSQL string

// ManagementSnapshot is shared by the dashboard and the copilot. The optional
// company is always resolved on the server, never taken from the question.
func ManagementSnapshot(ctx context.Context, db *pgxpool.Pool, owner, company string) (json.RawMessage, error) {
	var payload json.RawMessage
	err := db.QueryRow(ctx, managementSQL, owner, company).Scan(&payload)
	return payload, err
}
