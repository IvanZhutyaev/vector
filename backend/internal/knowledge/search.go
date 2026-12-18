package knowledge

import (
	"context"
	"errors"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Audits and process extraction need every passage in source order. They do
// not need embeddings, tokenization of a question, or a full-text rank.
func (s scope) documentPassages(ctx context.Context, id string) ([]passage, error) {
	rows, err := s.db.Query(ctx, `
 SELECT d.id,d.title,d.version,c.seq,c.location,c.body
 FROM knowledge_documents d JOIN knowledge_chunks c ON c.document_id=d.id
 WHERE d.owner_id=$1 AND d.company_id=$2 AND d.id::text=$3
 ORDER BY c.seq`, s.owner, s.company, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []passage{}
	for rows.Next() {
		var p passage
		if err := rows.Scan(&p.DocumentID, &p.Title, &p.Version, &p.Seq, &p.Location, &p.Text); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

type searchResult struct {
	hits   []passage
	total  int
	hybrid bool
}

// Count passages from the same snapshot as the hits. An authorized document
// with no match still has a nonzero total. A partially authorized selection
// must produce no rows, even if a visible document would match.
const scopeSQL = `
 WITH docs AS MATERIALIZED (
    SELECT id,title,version,created_at,chunk_count,encoder FROM knowledge_documents
    WHERE owner_id=$1 AND company_id=$2 AND ($3='' OR id::text=$3)
      AND ($4::text[] IS NULL OR id::text=ANY($4))
 ), stats AS (
    SELECT coalesce(sum(chunk_count),0) AS total FROM docs
    HAVING $4::text[] IS NULL OR count(*)=cardinality($4)
 ), q AS (
    -- The lexemes are already stemmed. Serialize each with PostgreSQL's
    -- escaping rules, without applying the Russian dictionary a second time.
    SELECT coalesce(string_agg(array_to_tsvector(ARRAY[t])::text,' | '),'')::tsquery AS terms
    FROM unnest(tsvector_to_array(to_tsvector('russian',$5))) t
 )
`

// Use the same tie order as lexicalOrder. Fetch text only for the shortlist.
const lexicalSQL = scopeSQL + `
 , best AS MATERIALIZED (
    SELECT c.document_id,c.seq,ts_rank_cd(c.terms,q.terms,32) AS relevance,d.created_at
    FROM docs d JOIN knowledge_chunks c ON c.document_id=d.id CROSS JOIN q
    WHERE c.terms @@ q.terms
    ORDER BY relevance DESC,d.created_at DESC,d.id,c.seq LIMIT $6
 )
 SELECT stats.total, coalesce(d.id::text,''), coalesce(d.title,''), coalesce(d.version,0),
        coalesce(c.seq,0),coalesce(c.location,''),coalesce(c.body,''),coalesce(b.relevance,0)
 FROM stats LEFT JOIN best b ON true LEFT JOIN docs d ON d.id=b.document_id
 LEFT JOIN knowledge_chunks c ON c.document_id=b.document_id AND c.seq=b.seq
 ORDER BY b.relevance DESC,b.created_at DESC,b.document_id,b.seq`

// Do not prune an embedding match just because it has no lexical overlap.
// Only vectors from the query encoder are eligible for a dot product.
const hybridSQL = scopeSQL + `
 SELECT stats.total,d.id,c.seq,
        CASE WHEN c.terms @@ q.terms THEN ts_rank_cd(c.terms,q.terms,32) ELSE 0 END,
        CASE WHEN d.encoder=$6 THEN c.embedding END
 FROM stats CROSS JOIN docs d JOIN knowledge_chunks c ON c.document_id=d.id CROSS JOIN q
 ORDER BY d.created_at DESC,d.id,c.seq`

// pgx normally allocates a fresh []float32 per row. The scanner belongs to
// this query only and the vector never escapes the current dot product.
type embeddingBuffer struct{ pgtype.FlatArray[float32] }

func (b *embeddingBuffer) SetDimensions(dims []pgtype.ArrayDimension) error {
	if len(dims) == 0 {
		b.FlatArray = b.FlatArray[:0]
		return nil
	}
	if len(dims) != 1 || dims[0].Length < 0 {
		return errors.New("invalid embedding dimensions")
	}
	n := int(dims[0].Length)
	if n > cap(b.FlatArray) {
		b.FlatArray = make([]float32, n)
	}
	b.FlatArray = b.FlatArray[:n]
	return nil
}

func (s scope) search(ctx context.Context, id, question string, query aiclient.Vector, selected ...string) (searchResult, error) {
	var out searchResult
	var candidates []*candidate
	var err error
	if query.Encoder == "" || len(query.Values) == 0 {
		rows, queryErr := s.db.Query(ctx, lexicalSQL, s.owner, s.company, id, selected, question, candidateLimit)
		if queryErr != nil {
			return out, queryErr
		}
		candidates, err = out.collect(rows, nil)
	} else {
		// Document replacement atomically rewrites every chunk. Rank and load
		// text in one snapshot, releasing the connection before model inference.
		opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
		err = pgx.BeginTxFunc(ctx, s.db, opts, func(tx pgx.Tx) error {
			rows, e := tx.Query(ctx, hybridSQL, s.owner, s.company, id, selected, question, query.Encoder)
			if e != nil {
				return e
			}
			candidates, e = out.collect(rows, query.Values)
			if e != nil || len(candidates) == 0 {
				return e
			}
			return s.loadTexts(ctx, tx, candidates)
		})
	}
	if err != nil {
		return searchResult{}, err
	}
	out.hits = rerank(candidates, question, len(selected))
	return out, nil
}

func (out *searchResult) collect(rows pgx.Rows, query []float32) ([]*candidate, error) {
	defer rows.Close()
	var rank ranking
	var p passage
	var vector embeddingBuffer
	dest := []any{&out.total, &p.DocumentID, &p.Title, &p.Version, &p.Seq, &p.Location, &p.Text, &p.lexical}
	if len(query) > 0 {
		dest = []any{&out.total, &p.DocumentID, &p.Seq, &p.lexical, &vector}
	}
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		if p.DocumentID == "" {
			continue
		}
		if len(query) > 0 {
			p.semantic = dot(vector.FlatArray, query)
			out.hybrid = out.hybrid || p.semantic != 0
		}
		rank.add(p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return rank.fused(), nil
}

// Fetch at most 64 texts, even for the full 3,200-passage hybrid collection.
func (s scope) loadTexts(ctx context.Context, tx pgx.Tx, hits []*candidate) error {
	ids, seqs := make([]string, len(hits)), make([]int32, len(hits))
	for i, c := range hits {
		ids[i], seqs[i] = c.DocumentID, int32(c.Seq)
	}
	rows, err := tx.Query(ctx, `
        SELECT d.title,d.version,c.location,c.body
        FROM unnest($3::text[],$4::int[]) WITH ORDINALITY AS hit(doc,seq,pos)
        JOIN knowledge_documents d ON d.id=hit.doc::uuid
        JOIN knowledge_chunks c ON c.document_id=d.id AND c.seq=hit.seq
        WHERE d.owner_id=$1 AND d.company_id=$2 ORDER BY hit.pos`, s.owner, s.company, ids, seqs)
	if err != nil {
		return err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		c := hits[n]
		if err := rows.Scan(&c.Title, &c.Version, &c.Location, &c.Text); err != nil {
			return err
		}
		n++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if n != len(hits) {
		return errStale
	}
	return nil
}

// Both the library and copilot fall back to PostgreSQL when encoding fails.
func (h *Handler) lookup(ctx context.Context, s scope, id, question string, selected ...string) (searchResult, error) {
	vector, err := h.AI.Embed(ctx, question)
	if err != nil {
		if ctx.Err() != nil {
			return searchResult{}, ctx.Err()
		}
		vector = aiclient.Vector{}
	}
	return s.search(ctx, id, question, vector, selected...)
}
