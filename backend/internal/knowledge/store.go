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
	errDuplicate = errors.New("already indexed")
	errQuota     = errors.New("document limit")
)

type document struct {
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
	rows, err := s.db.Query(ctx, `SELECT id,title,chunk_count,encoder,created_at FROM knowledge_documents
        WHERE owner_id=$1 AND company_id=$2 ORDER BY created_at DESC`, s.owner, s.company)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[document])
}

func (s scope) save(ctx context.Context, title, hash string, index aiclient.Index) (document, error) {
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
	var count int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM knowledge_documents WHERE owner_id=$1 AND company_id=$2`, s.owner, s.company).Scan(&count); err != nil {
		return d, err
	}
	if count >= 20 {
		return d, errQuota
	}
	err = tx.QueryRow(ctx, `INSERT INTO knowledge_documents(owner_id,company_id,title,chunk_count,encoder,fingerprint)
        VALUES ($1,$2,$3,$4,$5,$6) RETURNING id,created_at`, s.owner, s.company, title, d.Count, d.Encoder, hash).Scan(&d.ID, &d.CreatedAt)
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

// Exact search over a bounded private collection. No global nearest neighbours are
// fetched or filtered after ranking. Vectors from a different model are never mixed.
func (s scope) search(ctx context.Context, id, question string, query aiclient.Vector) ([]passage, error) {
	rows, err := s.db.Query(ctx, `
        WITH q AS (
          SELECT to_tsquery('russian',coalesce(string_agg(quote_literal(t),' | '),'')) AS terms
          FROM unnest(tsvector_to_array(to_tsvector('russian',$3))) t
        )
        SELECT d.id,d.title,c.seq,c.location,c.body,
            CASE WHEN d.encoder=$4 AND $4<>'' THEN c.embedding END,
            ts_rank_cd(c.terms,q.terms,32)
        FROM knowledge_documents d JOIN knowledge_chunks c ON c.document_id=d.id CROSS JOIN q
        WHERE d.owner_id=$1 AND d.company_id=$2 AND ($5='' OR d.id::text=$5)
        ORDER BY d.created_at DESC,d.id,c.seq`, s.owner, s.company, question, query.Encoder, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []passage
	for rows.Next() {
		var x passage
		var vector []float32
		if err := rows.Scan(&x.DocumentID, &x.Title, &x.Seq, &x.Location, &x.Text, &vector, &x.lexical); err != nil {
			return nil, err
		}
		x.semantic = dot(vector, query.Values)
		items = append(items, x)
	}
	return items, rows.Err()
}
