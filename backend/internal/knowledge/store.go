package knowledge

import (
	"context"
	"errors"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	errStale     = errors.New("document version changed")
	errDuplicate = errors.New("already indexed")
	errQuota     = errors.New("document limit")
)

type document struct {
	Version   int       `json:"version"`
	IndexedAt time.Time `json:"indexed_at"`
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Count     int       `json:"count"`
	Encoder   string    `json:"encoder"`
	CreatedAt time.Time `json:"created_at"`
}

type scope struct {
	db             *pgxpool.Pool
	owner, company string
}

func (s scope) list(ctx context.Context) ([]document, error) {
	rows, err := s.db.Query(ctx, `SELECT version,indexed_at,id,title,chunk_count,encoder,created_at FROM knowledge_documents
        WHERE owner_id=$1 AND company_id=$2 ORDER BY indexed_at DESC`, s.owner, s.company)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[document])
}

func (s scope) save(ctx context.Context, title, hash string, index aiclient.Index, id string, version int) (document, error) {
	d := document{Title: title, Count: len(index.Chunks), Encoder: index.Encoder}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return d, err
	}
	defer tx.Rollback(ctx)
	// Serialize the quota check only after encoding is complete.
	var owned string
	if err = tx.QueryRow(ctx, `SELECT id FROM companies WHERE owner_id=$1 AND id=$2 FOR UPDATE`, s.owner, s.company).Scan(&owned); err != nil {
		return d, err
	}
	if id == "" {
		var count int
		if err = tx.QueryRow(ctx, `SELECT count(*) FROM knowledge_documents WHERE owner_id=$1 AND company_id=$2`, s.owner, s.company).Scan(&count); err != nil {
			return d, err
		}
		if count >= 20 {
			return d, errQuota
		}
		err = tx.QueryRow(ctx, `INSERT INTO knowledge_documents(owner_id,company_id,title,chunk_count,encoder,fingerprint)
        VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,created_at,version,indexed_at`, s.owner, s.company, title, d.Count, d.Encoder, hash).Scan(&d.ID, &d.CreatedAt, &d.Version, &d.IndexedAt)
	} else {
		err = tx.QueryRow(ctx, `UPDATE knowledge_documents SET title=$3,chunk_count=$4,encoder=$5,
			fingerprint=$6,version=version+1,indexed_at=now(),audit_items='[]',audited_at=NULL
			WHERE owner_id=$1 AND company_id=$2 AND id::text=$7 AND version=$8
			RETURNING id,created_at,version,indexed_at`, s.owner, s.company, title, d.Count, d.Encoder, hash, id, version).
			Scan(&d.ID, &d.CreatedAt, &d.Version, &d.IndexedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return d, errStale
		}
		if err == nil {
			_, err = tx.Exec(ctx, `DELETE FROM process_models WHERE document_id=$1`, d.ID)
		}
		if err == nil {
			_, err = tx.Exec(ctx, `DELETE FROM knowledge_chunks WHERE document_id=$1`, d.ID)
		}
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23505" {
		return d, errDuplicate
	}
	if err != nil {
		return d, err
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"knowledge_chunks"}, []string{"document_id", "seq", "location", "body", "embedding"},
		pgx.CopyFromSlice(d.Count, func(i int) ([]any, error) {
			chunk := index.Chunks[i]
			return []any{d.ID, i + 1, chunk.Location, chunk.Text, chunk.Vector}, nil
		}))
	if err != nil {
		return d, err
	}
	return d, tx.Commit(ctx)
}

func (s scope) remove(ctx context.Context, id string) (bool, error) {
	tag, err := s.db.Exec(ctx, `DELETE FROM knowledge_documents WHERE owner_id=$1 AND company_id=$2 AND id=$3`, s.owner, s.company, id)
	return tag.RowsAffected() == 1, err
}
