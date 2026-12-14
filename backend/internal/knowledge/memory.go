package knowledge

import (
	"errors"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/jackc/pgx/v5"
)

// A single opt-in bookmark per owner and company. Resuming always invokes the
// normal copilot pipeline, so persisted questions cannot replay stale evidence.
func (h *Handler) Memory(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	switch r.Method {
	case http.MethodGet:
		var topic copilotInput
		err := s.db.QueryRow(ctx, `SELECT topic FROM copilot_memory WHERE owner_id=$1 AND company_id=$2`, s.owner, s.company).Scan(&topic)
		if errors.Is(err, pgx.ErrNoRows) {
			response.OK(w, map[string]any{"topic": nil})
		} else if err != nil {
			unavailable(w)
		} else {
			response.OK(w, map[string]any{"topic": topic})
		}
	case http.MethodDelete:
		_, err := s.db.Exec(ctx, `DELETE FROM copilot_memory WHERE owner_id=$1 AND company_id=$2`, s.owner, s.company)
		if err != nil {
			unavailable(w)
			return
		}
		response.OK(w, true)
	case http.MethodPost:
		var input copilotInput
		if !decode(w, r, &input, 16000) {
			return
		}
		if !input.valid() {
			response.Error(w, 400, "INVALID_TOPIC", "Проверьте вопрос и фильтры.", nil)
			return
		}
		// Resolve both foreign keys within the current tenant in the same statement.
		result, err := s.db.Exec(ctx, `
        INSERT INTO copilot_memory(owner_id,company_id,document_id,diagnostic_id,topic)
        SELECT $1,$2,d.id,g.id,$5
        FROM (SELECT 1) AS one
        LEFT JOIN knowledge_documents d ON d.id::text=$3 AND d.owner_id=$1 AND d.company_id=$2
        LEFT JOIN diagnostics g ON g.id::text=$4 AND g.user_id=$1 AND g.company_id=$2 AND g.status='COMPLETED'
        WHERE ($3='' OR d.id IS NOT NULL) AND ($4='' OR g.id IS NOT NULL)
        ON CONFLICT (owner_id,company_id) DO UPDATE SET
          document_id=excluded.document_id, diagnostic_id=excluded.diagnostic_id, topic=excluded.topic`,
			s.owner, s.company, input.DocumentID, input.DiagnosticID, input)
		if err != nil {
			unavailable(w)
			return
		}
		if result.RowsAffected() == 0 {
			response.Error(w, 404, "NOT_FOUND", "Источник недоступен.", nil)
			return
		}
		response.OK(w, map[string]any{"topic": input})
	}
}
