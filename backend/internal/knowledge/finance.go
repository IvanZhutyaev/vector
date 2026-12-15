package knowledge

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/jackc/pgx/v5"
)

// Only assumptions are persisted. Projections, NPV and deltas are derived from
// the same baseline in the dashboard and in its export.
type investment struct {
	Name       string   `json:"name"`
	Source     string   `json:"source"`
	Hours      *float64 `json:"hours"`
	Hourly     *float64 `json:"hourly"`
	Conversion *float64 `json:"conversion"`
	Upfront    *float64 `json:"upfront"`
	Monthly    *float64 `json:"monthly"`
}
type baseline struct {
	Title    string       `json:"title"`
	Start    string       `json:"start"`
	Budget   *float64     `json:"budget"`
	Rate     *float64     `json:"rate"`
	Spread   *float64     `json:"spread"`
	Projects []investment `json:"projects"`
}
type actual struct {
	Month   *int     `json:"month"`
	Benefit *float64 `json:"benefit"`
	Cost    *float64 `json:"cost"`
}
type financialPlan struct {
	ID       string    `json:"id"`
	Created  time.Time `json:"created_at"`
	Revision int       `json:"revision"`
	Baseline baseline  `json:"baseline"`
	Actuals  []actual  `json:"actuals"`
}

func moneyOK(n *float64, max float64) bool {
	return n != nil && validNumber(n, max) && *n == math.Round(*n*100)/100
}
func (b baseline) valid() bool {
	if _, err := time.Parse("2006-01", b.Start); err != nil || b.Start < "1900-01" || b.Start > "9998-12" {
		return false
	}
	if !validText(b.Title, 120) || strings.TrimSpace(b.Title) == "" || len(b.Projects) < 1 || len(b.Projects) > 300 ||
		!moneyOK(b.Budget, 3e12) || b.Rate == nil || !validNumber(b.Rate, 1000) || b.Spread == nil || !validNumber(b.Spread, 100) {
		return false
	}
	var cents int64
	seen := map[string]bool{}
	for _, p := range b.Projects {
		key := strings.ReplaceAll(strings.ToLower(strings.Join(strings.Fields(p.Name), " ")), "ё", "е")
		if seen[key] || key == "" || !validText(p.Name, 160) || !validText(p.Source, 400) ||
			p.Hours == nil || !validNumber(p.Hours, 1e6) || !moneyOK(p.Hourly, 1e6) || p.Conversion == nil || !validNumber(p.Conversion, 100) ||
			!moneyOK(p.Upfront, 1e10) || !moneyOK(p.Monthly, 1e10) {
			return false
		}
		seen[key] = true
		cents += int64(math.Round(*p.Upfront * 100))
	}
	return cents <= int64(math.Round(*b.Budget*100))
}

func validActuals(rows []actual) bool {
	if rows == nil || len(rows) > 13 {
		return false
	}
	seen := map[int]bool{}
	for _, a := range rows {
		if a.Month == nil || *a.Month < 0 || *a.Month > 12 || seen[*a.Month] || !moneyOK(a.Cost, 3e12) ||
			!moneyOK(a.Benefit, 3e12) || *a.Month == 0 && *a.Benefit != 0 {
			return false
		}
		seen[*a.Month] = true
	}
	return true
}

func (h *Handler) Finance(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	if r.Method == http.MethodPost {
		var in baseline
		if !decode(w, r, &in, 1<<20) {
			return
		}
		if !in.valid() {
			invalid(w, "Проверьте даты, сумму внедрения, ставки и названия проектов. Один процесс можно выбрать только один раз.")
			return
		}
		out := financialPlan{Baseline: in, Actuals: []actual{}}
		err := s.db.QueryRow(ctx, `INSERT INTO financial_plans(owner_id,company_id,baseline) VALUES($1,$2,$3)
    RETURNING id,created_at,revision`, s.owner, s.company, in).Scan(&out.ID, &out.Created, &out.Revision)
		if err != nil {
			unavailable(w)
			return
		}
		response.WriteJSON(w, http.StatusCreated, response.Envelope{Success: true, Data: out})
		return
	}
	type candidate struct {
		investment
		Document string `json:"document"`
		Position int    `json:"position"`
	}
	type summary struct {
		ID      string    `json:"id"`
		Title   string    `json:"title"`
		Created time.Time `json:"created_at"`
	}
	plans := []summary{}
	err := s.db.QueryRow(ctx, `SELECT coalesce(jsonb_agg(jsonb_build_object('id',id,'title',baseline->>'title','created_at',created_at)
      ORDER BY created_at DESC),'[]') FROM financial_plans WHERE owner_id=$1 AND company_id=$2`, s.owner, s.company).Scan(&plans)
	if err != nil {
		unavailable(w)
		return
	}
	rows, err := s.db.Query(ctx, `SELECT d.id,d.title,m.revision,m.processes FROM knowledge_documents d
    JOIN LATERAL (SELECT processes,revision,created_at FROM process_models
      WHERE document_id=d.id AND document_version=d.version ORDER BY revision DESC LIMIT 1) m ON true
    WHERE d.owner_id=$1 AND d.company_id=$2 ORDER BY m.created_at DESC,d.id`, s.owner, s.company)
	if err != nil {
		unavailable(w)
		return
	}
	defer rows.Close()
	items := []candidate{}
	for rows.Next() {
		var id, title string
		var revision int
		var processes []aiclient.Process
		if rows.Scan(&id, &title, &revision, &processes) != nil {
			unavailable(w)
			return
		}
		for i, p := range processes {
			_, hours := processSummary(p)
			items = append(items, candidate{Document: id, Position: i + 1, investment: investment{
				Name: p.Name, Source: fmt.Sprintf("%s · Модель %d · Процесс %d", title, revision, i+1),
				Hours: hours, Hourly: p.Hourly, Conversion: p.Conversion, Upfront: p.Upfront, Monthly: p.Monthly}})
		}
	}
	if rows.Err() != nil {
		unavailable(w)
		return
	}
	response.OK(w, map[string]any{"models": items, "plans": plans})
}

func (h *Handler) FinancePlan(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	ctx, id := r.Context(), r.PathValue("id")
	var out financialPlan
	var err error
	columns := "id,created_at,revision,baseline,actuals"
	filter := " WHERE owner_id=$1 AND company_id=$2 AND id::text=$3"
	if r.Method == http.MethodPut {
		var in struct {
			Revision int      `json:"revision"`
			Actuals  []actual `json:"actuals"`
		}
		if !decode(w, r, &in, 16384) {
			return
		}
		if in.Revision < 1 || in.Revision > 2147483647 || !validActuals(in.Actuals) {
			invalid(w, "Проверьте месяцы и суммы. Для старта указывают только стоимость внедрения.")
			return
		}
		err = s.db.QueryRow(ctx, "UPDATE financial_plans SET actuals=$4,revision=revision+1"+filter+" AND revision=$5 RETURNING "+columns, s.owner, s.company, id, in.Actuals, in.Revision).Scan(&out.ID, &out.Created, &out.Revision, &out.Baseline, &out.Actuals)
		if errors.Is(err, pgx.ErrNoRows) {
			var exists bool
			if s.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM financial_plans"+filter+")", s.owner, s.company, id).Scan(&exists) != nil {
				unavailable(w)
				return
			}
			if exists {
				response.Error(w, 409, "STALE_PLAN", "Факт изменился. Откройте план заново перед сохранением.", nil)
				return
			}
		}
	} else {
		err = s.db.QueryRow(ctx, "SELECT "+columns+" FROM financial_plans"+filter, s.owner, s.company, id).Scan(&out.ID, &out.Created, &out.Revision, &out.Baseline, &out.Actuals)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		response.Error(w, 404, "NOT_FOUND", "Финансовый план не найден.", nil)
		return
	}
	if err != nil {
		unavailable(w)
		return
	}
	response.OK(w, out)
}
