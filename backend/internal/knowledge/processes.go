package knowledge

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/jackc/pgx/v5"
)

type snapshot struct {
	Version   int                `json:"version"`
	Revision  int                `json:"revision"`
	Processes []aiclient.Process `json:"processes"`
}

func validText(s string, n int) bool {
	return !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= n
}
func validNumber(v *float64, max float64) bool {
	return v == nil || *v >= 0 && *v <= max && !math.IsNaN(*v)
}

// Source locations are assigned here, never by the client or the model.
// Edges reference earlier steps in this process only, so cycles are impossible.
func checkProcesses(plans []aiclient.Process, items []passage, allowManual bool) bool {
	if len(plans) > 6 {
		return false
	}
	for _, p := range plans {
		if strings.TrimSpace(p.Name) == "" || !validText(p.Name, 100) || len(p.Steps) < 1 || len(p.Steps) > 10 ||
			p.Volume != nil && (*p.Volume < 1 || *p.Volume > 1e6) ||
			!validNumber(p.Hourly, 1e6) || !validNumber(p.Conversion, 100) || !validNumber(p.Monthly, 1e10) || !validNumber(p.Upfront, 1e10) {
			return false
		}
		for i := range p.Steps {
			op := &p.Steps[i]
			if strings.TrimSpace(op.Action) == "" || !validText(op.Action, 160) || !validText(op.Role, 80) ||
				!validText(op.Owner, 80) || !validText(op.Proposal, 240) || !validNumber(op.Minutes, 1440) || !validNumber(op.Target, 1440) ||
				op.Depends == nil || len(op.Depends) > i {
				return false
			}
			seen := map[int]bool{}
			for _, d := range op.Depends {
				if d < 1 || d > i || seen[d] {
					return false
				}
				seen[d] = true
			}
			if allowManual && op.Source == 0 && op.Quote == "" {
				op.Location = ""
				continue
			}
			if op.Source < 1 || op.Source > len(items) || strings.TrimSpace(op.Quote) == "" || !strings.Contains(items[op.Source-1].Text, op.Quote) {
				return false
			}
			op.Location = items[op.Source-1].Location
		}
	}
	return true
}

func missingDocument(w http.ResponseWriter) {
	response.Error(w, 404, "NOT_FOUND", "Документ или версия не найдены.", nil)
}
func staleModel(w http.ResponseWriter) {
	response.Error(w, 409, "STALE_MODEL", "Документ или модель изменились. Обновите страницу перед сохранением.", nil)
}
func (h *Handler) Discover(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	items, err := s.search(r.Context(), r.PathValue("id"), "", aiclient.Vector{})
	if err != nil {
		unavailable(w)
		return
	}
	if len(items) == 0 {
		missingDocument(w)
		return
	}
	texts := make([]string, len(items))
	for i, x := range items {
		texts[i] = x.Text
	}
	out, err := h.AI.Discover(r.Context(), texts)
	if err != nil || !checkProcesses(out.Processes, items, false) {
		unavailable(w)
		return
	}
	out.Version = items[0].Version
	response.OK(w, out)
}

type revisionInfo struct {
	Revision int       `json:"revision"`
	Created  time.Time `json:"created_at"`
}

func (h *Handler) Processes(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	selected := 0
	if value := r.URL.Query().Get("revision"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 2147483647 {
			invalid(w, "Укажите номер версии.")
			return
		}
		selected = n
	}
	var out struct {
		snapshot
		History []revisionInfo `json:"history"`
	}
	err := s.db.QueryRow(r.Context(), `
 SELECT d.version,coalesce(m.revision,0),coalesce(m.processes,'[]'::jsonb),
   coalesce((SELECT jsonb_agg(jsonb_build_object('revision',revision,'created_at',created_at) ORDER BY revision DESC)
    FROM process_models WHERE document_id=d.id AND document_version=d.version),'[]'::jsonb)
 FROM knowledge_documents d LEFT JOIN LATERAL (
   SELECT revision,processes FROM process_models WHERE document_id=d.id AND document_version=d.version
    AND ($4::integer=0 OR revision=$4) ORDER BY revision DESC LIMIT 1
 ) m ON true WHERE d.id::text=$1 AND d.owner_id=$2 AND d.company_id=$3`, r.PathValue("id"), s.owner, s.company, selected).
		Scan(&out.Version, &out.Revision, &out.Processes, &out.History)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && selected != 0 && out.Revision == 0 {
		missingDocument(w)
		return
	}
	if err != nil {
		unavailable(w)
		return
	}
	response.OK(w, out)
}

func (h *Handler) SaveProcesses(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var in snapshot
	if !decode(w, r, &in, 350000) {
		return
	}
	ctx, id := r.Context(), r.PathValue("id")
	items, err := s.search(ctx, id, "", aiclient.Vector{})
	if err != nil {
		unavailable(w)
		return
	}
	if len(items) == 0 {
		missingDocument(w)
		return
	}
	if in.Version != items[0].Version {
		staleModel(w)
		return
	}
	if len(in.Processes) == 0 || !checkProcesses(in.Processes, items, true) {
		invalid(w, "Проверьте этапы, ссылки на фрагменты, зависимости и числовые значения.")
		return
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		unavailable(w)
		return
	}
	defer tx.Rollback(ctx)
	var version, last int
	err = tx.QueryRow(ctx, `SELECT version FROM knowledge_documents WHERE id::text=$1 AND owner_id=$2 AND company_id=$3 FOR UPDATE`, id, s.owner, s.company).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) || err == nil && version != in.Version {
		staleModel(w)
		return
	}
	if err != nil {
		unavailable(w)
		return
	}
	if err = tx.QueryRow(ctx, `SELECT coalesce(max(revision),0) FROM process_models WHERE document_id=$1`, id).Scan(&last); err != nil {
		unavailable(w)
		return
	}
	if in.Revision != last {
		staleModel(w)
		return
	}
	in.Revision++
	_, err = tx.Exec(ctx, `INSERT INTO process_models(document_id,document_version,revision,processes) VALUES($1,$2,$3,$4)`, id, version, in.Revision, in.Processes)
	if err == nil {
		_, err = tx.Exec(ctx, `DELETE FROM process_models WHERE document_id=$1 AND revision <= $2`, id, in.Revision-20)
	}
	if err != nil || tx.Commit(ctx) != nil {
		unavailable(w)
		return
	}
	response.OK(w, in)
}

// Recompute from the current revision. Never trust a client-supplied total.
func processSummary(p aiclient.Process) (string, *float64) {
	var before, after float64
	longest := -1
	complete := true
	for i, s := range p.Steps {
		if s.Minutes == nil {
			complete = false
			continue
		}
		before += *s.Minutes
		if longest < 0 || *s.Minutes > *p.Steps[longest].Minutes {
			longest = i
		}
		if s.Target != nil {
			after += *s.Target
		} else {
			complete = false
		}
	}
	summary := p.Name + ". "
	if longest >= 0 && *p.Steps[longest].Minutes > 0 {
		step := p.Steps[longest]
		description := strings.TrimRight(step.Action, ".; ")
		if step.Role != "" && !strings.Contains(strings.ToLower(description), strings.ToLower(step.Role)) {
			description += " (" + step.Role + ")"
		}
		summary += fmt.Sprintf("Самый долгий из замеренных этапов — %s, %g мин. ", description, *step.Minutes)
		if step.Proposal != "" {
			summary += "Гипотеза — " + strings.TrimRight(step.Proposal, ".; ") + ". "
		}
	}
	if !complete || p.Volume == nil {
		return summary + "Для расчёта нужны объём и время всех этапов до и после.", nil
	}
	hours := (before - after) * float64(*p.Volume) / 60
	summary += fmt.Sprintf("Объём %d в месяц. Время с %g до %g мин. Резерв %.2f ч/мес.", *p.Volume, before, after, hours)
	if p.Hourly != nil && p.Monthly != nil && p.Conversion != nil && hours >= 0 {
		net := hours*(*p.Hourly)*(*p.Conversion)/100 - *p.Monthly
		summary += fmt.Sprintf(" Прогноз эффекта %.2f ₽/мес.", net)
		if p.Upfront != nil {
			summary += fmt.Sprintf(" За первый год %.2f ₽.", 12*net-*p.Upfront)
		}
	}
	return summary, &hours
}

var detailQuery = regexp.MustCompile(`(?i)этап|зависимост|исполнител|отвечает|последовательност`)

func (s scope) processSources(ctx context.Context, id, question string, decisions decisionIndex) ([]aiclient.CopilotSource, error) {
	rows, err := s.db.Query(ctx, `
 WITH latest AS (
 SELECT d.id,d.title,d.version,m.revision,m.processes FROM knowledge_documents d JOIN LATERAL (
  SELECT revision,processes FROM process_models WHERE document_id=d.id AND document_version=d.version ORDER BY revision DESC LIMIT 1
 ) m ON true WHERE d.owner_id=$1 AND d.company_id=$2 AND ($3='' OR d.id::text=$3)
 ), q AS (SELECT to_tsquery('russian',coalesce(string_agg(quote_literal(t),' | '),'')) AS terms
  FROM unnest(tsvector_to_array(to_tsvector('russian',$4))) t)
 SELECT id,title,version,revision,ord,p FROM latest CROSS JOIN LATERAL jsonb_array_elements(processes) WITH ORDINALITY AS entry(p,ord) CROSS JOIN q
 ORDER BY ts_rank_cd(to_tsvector('russian',p->>'name'),terms) DESC,
 ts_rank_cd(to_tsvector('russian',p->'steps'),terms) DESC,id,ord LIMIT (CASE WHEN $3='' THEN 4 ELSE 6 END)`, s.owner, s.company, id, question)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []aiclient.CopilotSource
	for rows.Next() {
		var p aiclient.Process
		var version, revision int
		src := aiclient.CopilotSource{Kind: "process"}
		if err = rows.Scan(&src.ID, &src.Title, &version, &revision, &src.Position, &p); err != nil {
			return nil, err
		}
		src.Detail = fmt.Sprintf("%s · Модель %d", p.Name, revision)
		src.Text, src.Hours = processSummary(p)
		if detailQuery.MatchString(question) {
			for i, step := range p.Steps {
				preceding := "старт"
				if len(step.Depends) > 0 {
					preceding = fmt.Sprintf("после %v", step.Depends)
				}
				src.Text += fmt.Sprintf("\n%d. %s · %s (%s) → %s · %s", i+1, step.Action, step.Role, preceding, step.Proposal, step.Owner)
			}
		}
		risks := assess(p, src.Hours)
		if riskQuestion.MatchString(question) {
			for _, r := range risks {
				src.Text += "\n" + r.Reason + " " + r.Control
			}
		}
		// Keep the private editor payload out of model requests and source excerpts.
		for i := range p.Steps {
			p.Steps[i].Quote = ""
			p.Steps[i].Location = ""
			p.Steps[i].Source = 0
		}
		decisions[planKey{src.ID, src.Position}] = &aiclient.Decision{Version: version, Revision: revision, Plan: p, Risks: risks}
		result = append(result, src)
	}
	return result, rows.Err()
}
