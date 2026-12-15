package knowledge

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
)

type copilotInput struct {
	Question     string   `json:"question"`
	Previous     []string `json:"previous"`
	Scope        string   `json:"scope"`
	Months       int      `json:"months"`
	DocumentID   string   `json:"document_id"`
	DiagnosticID string   `json:"diagnostic_id"`
}

func (in *copilotInput) valid() bool {
	if in.Months == 0 {
		in.Months = 6
	}
	if in.Scope == "" {
		in.Scope = "all"
	}
	switch in.Scope {
	case "all", "management", "documents", "diagnostics":
	default:
		return false
	}
	if in.Months != 3 && in.Months != 6 && in.Months != 12 || len(in.Previous) > 2 {
		return false
	}
	if in.DocumentID != "" && (in.Scope != "documents" || len(in.DocumentID) != 36) ||
		in.DiagnosticID != "" && (in.Scope != "diagnostics" || len(in.DiagnosticID) != 36) ||
		strings.ContainsRune(in.DocumentID+in.DiagnosticID, 0) {
		return false
	}
	in.Question = strings.TrimSpace(in.Question)
	for _, q := range append([]string{in.Question}, in.Previous...) {
		if strings.TrimSpace(q) == "" || utf8.RuneCountInString(q) > 600 || strings.ContainsRune(q, 0) {
			return false
		}
	}
	return true
}

var errNoEvidence = errors.New("source not found")

// Only user questions can steer retrieval. Never accept prior generated facts,
// tenant identifiers, source texts or balances from the browser.
func (h *Handler) Copilot(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var in copilotInput
	if !decode(w, r, &in, 16000) {
		return
	}
	if !in.valid() {
		response.Error(w, 400, "INVALID_COPILOT_REQUEST", "Проверьте источник, период и вопрос до 600 символов.", nil)
		return
	}
	out, err := h.consult(r.Context(), s, in)
	switch {
	case errors.Is(err, errNoEvidence):
		response.Error(w, 404, "NOT_FOUND", "Источник больше недоступен. Выберите другой.", nil)
	case err != nil:
		response.Error(w, 503, "COPILOT_UNAVAILABLE", "Копилот временно недоступен. Повторите вопрос.", nil)
	default:
		response.OK(w, out)
	}
}

func (h *Handler) consult(ctx context.Context, s scope, in copilotInput) (aiclient.CopilotReply, error) {
	var empty aiclient.CopilotReply
	data := aiclient.CopilotRequest{Question: in.Question, Previous: in.Previous, Scope: in.Scope, Months: in.Months, Evidence: []aiclient.CopilotSource{}}
	if in.Scope == "all" || in.Scope == "management" {
		report, err := repository.ManagementSnapshot(ctx, s.db, s.owner, s.company)
		if err != nil {
			return empty, err
		}
		data.Dashboard = report
	}
	// A follow-up re-reads current evidence. Removed documents cannot be replayed via chat history.
	query := in.Question
	for i := len(in.Previous) - 1; i >= 0; i-- {
		query += " " + in.Previous[i]
	}
	if chars := []rune(query); len(chars) > 600 {
		query = string(chars[:600])
	}
	if in.Scope == "all" || in.Scope == "diagnostics" {
		diagnoses, err := s.diagnosticSources(ctx, query, in.DiagnosticID)
		if err != nil {
			return empty, err
		}
		if in.DiagnosticID != "" && len(diagnoses) == 0 {
			return empty, errNoEvidence
		}
		data.Evidence = append(data.Evidence, diagnoses...)
	}
	decisions := decisionIndex{}
	search := "none"
	if in.Scope == "all" || in.Scope == "documents" {
		models, err := s.processSources(ctx, in.DocumentID, query, decisions)
		if err != nil {
			return empty, err
		}
		data.Evidence = append(data.Evidence, models...)
		vector, err := h.AI.Embed(ctx, query)
		if err != nil && ctx.Err() != nil {
			return empty, ctx.Err()
		}
		// PostgreSQL full-text search still works when the encoder is unavailable.
		items, err := s.search(ctx, in.DocumentID, query, vector)
		if err != nil {
			return empty, err
		}
		if in.DocumentID != "" && len(items) == 0 {
			return empty, errNoEvidence
		}
		search = "lexical"
		for _, p := range items {
			if p.semantic != 0 {
				search = "hybrid"
				break
			}
		}
		hits := retrieve(items, false, query)
		if in.DocumentID != "" && len(hits) == 0 {
			hits = retrieve(items, true, "")
			search = "overview"
		}
		for _, p := range hits {
			data.Evidence = append(data.Evidence, aiclient.CopilotSource{Kind: "document", ID: p.DocumentID, Title: p.Title,
				Detail: fmt.Sprintf("%s · Версия %d · Фрагмент %d", p.Location, p.Version, p.Seq), Text: p.Text})
		}
	}
	out, err := h.AI.Copilot(ctx, data)
	if err != nil {
		return empty, err
	}
	for i := range out.Sources {
		src := &out.Sources[i]
		src.Decision = nil
		if src.Kind == "process" {
			src.Decision = decisions[planKey{src.ID, src.Position}]
			if src.Decision == nil {
				return empty, errNoEvidence
			}
			_, src.Hours = processSummary(src.Decision.Plan)
		}
	}
	out.Search = search
	out.Months = in.Months
	return out, nil
}

// Select specific fields of completed reports only. Avoid passing raw chat logs,
// draft attachments, credentials or other company metadata to the model.
func (s scope) diagnosticSources(ctx context.Context, query, id string) ([]aiclient.CopilotSource, error) {
	rows, err := s.db.Query(ctx, `
        WITH reports AS (
          SELECT id,coalesce(completed_at,created_at) AS dt,
            left(coalesce(nullif(task_draft->>'title',''),'Диагностика'),160) AS title,
            concat_ws(E'\n',
              left(result_data->>'identified_problem',260),
              left(result_data->>'current_process',180),
              left(result_data->>'proposed_solution',300),
              'Риски — '||left(result_data->'risks'->>0,200),
              'Дальше — '||left(result_data->'next_actions'->>0,200)) AS body
          FROM diagnostics WHERE user_id=$1 AND company_id=$2 AND status='COMPLETED'
            AND result_data IS NOT NULL AND ($3='' OR id::text=$3)
        ), q AS (
          SELECT to_tsquery('russian',coalesce(string_agg(quote_literal(t),' | '),'')) AS terms
          FROM unnest(tsvector_to_array(to_tsvector('russian',$4))) t
        )
        SELECT id,title,to_char(dt AT TIME ZONE 'UTC','DD.MM.YYYY'),body FROM reports CROSS JOIN q
        WHERE trim(body)<>'' ORDER BY ts_rank_cd(to_tsvector('russian',title||' '||body),terms) DESC, dt DESC,id LIMIT 4
    `, s.owner, s.company, id, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sources []aiclient.CopilotSource
	for rows.Next() {
		item := aiclient.CopilotSource{Kind: "diagnostic"}
		if err := rows.Scan(&item.ID, &item.Title, &item.Detail, &item.Text); err != nil {
			return nil, err
		}
		sources = append(sources, item)
	}
	return sources, rows.Err()
}
