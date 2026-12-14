package knowledge

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB        *pgxpool.Pool
	Companies *repository.CompanyRepository
	AI        *aiclient.Client
}

func (h *Handler) scope(w http.ResponseWriter, r *http.Request) (scope, bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	owner, _ := r.Context().Value(middleware.UserIDKey).(string)
	c, err := h.Companies.GetByOwnerID(r.Context(), owner)
	if errors.Is(err, repository.ErrCompanyNotFound) {
		response.Error(w, 403, "COMPANY_REQUIRED", "База знаний доступна владельцу компании.", nil)
		return scope{}, false
	}
	if err != nil {
		unavailable(w)
		return scope{}, false
	}
	return scope{db: h.DB, owner: owner, company: c.ID}, true
}

func unavailable(w http.ResponseWriter) {
	response.Error(w, 503, "KNOWLEDGE_UNAVAILABLE", "База знаний временно недоступна. Повторите попытку.", nil)
}
func invalid(w http.ResponseWriter, msg string) {
	response.Error(w, 400, "INVALID_DOCUMENT", msg, nil)
}
func decode(w http.ResponseWriter, r *http.Request, body any, limit int64) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if d.Decode(body) != nil || d.Decode(&struct{}{}) != io.EOF {
		invalid(w, "Проверьте размер и формат данных.")
		return false
	}
	return true
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	list, err := s.list(r.Context())
	if err != nil {
		unavailable(w)
		return
	}
	response.OK(w, list)
}

func (h *Handler) Add(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var in struct {
		Version int             `json:"version"`
		Title   string          `json:"title"`
		Parts   []aiclient.Part `json:"parts"`
	}
	if !decode(w, r, &in, 800000) {
		return
	}
	id := r.PathValue("id")
	if (id == "" && in.Version != 0) || (id != "" && (len(id) != 36 || in.Version < 1 || in.Version > 2147483646)) {
		invalid(w, "Укажите текущую версию документа.")
		return
	}
	in.Title = strings.TrimSpace(in.Title)
	size := 0
	if in.Title == "" || strings.ContainsRune(in.Title, 0) || utf8.RuneCountInString(in.Title) > 160 || len(in.Parts) < 1 || len(in.Parts) > 500 {
		invalid(w, "Укажите название и от 1 до 500 частей документа.")
		return
	}
	for i := range in.Parts {
		part := &in.Parts[i]
		part.Text = strings.TrimSpace(part.Text)
		part.Location = strings.TrimSpace(part.Location)
		size += utf8.RuneCountInString(part.Text)
		if part.Text == "" || part.Location == "" || utf8.RuneCountInString(part.Location) > 70 || strings.ContainsRune(part.Location, 0) || size > 100000 {
			invalid(w, "Нужен непустой текст до 100 000 символов с указанием источника.")
			return
		}
	}
	body, _ := json.Marshal(in.Parts)
	hash := fmt.Sprintf("%x", sha256.Sum256(body))
	idx, err := h.AI.Index(r.Context(), in.Parts)
	if err != nil {
		unavailable(w)
		return
	}
	if idx.Error != "" || len(idx.Chunks) == 0 || len(idx.Chunks) > 160 {
		invalid(w, "Проверьте текст или разделите документ на части до 160 фрагментов.")
		return
	}
	doc, err := s.save(r.Context(), in.Title, hash, idx, id, in.Version)
	switch {
	case errors.Is(err, errStale):
		response.Error(w, 409, "STALE_VERSION", "Документ изменён или недоступен. Обновите список.", nil)
	case errors.Is(err, errDuplicate):
		response.Error(w, 409, "DUPLICATE", "Такой документ уже есть в базе.", nil)
	case errors.Is(err, errQuota):
		response.Error(w, 409, "QUOTA", "В базе уже 20 документов. Удалите ненужные материалы.", nil)
	case err != nil:
		unavailable(w)
	default:
		if id != "" {
			response.OK(w, doc)
			return
		}
		response.WriteJSON(w, 201, response.Envelope{Success: true, Data: doc})
	}
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	removed, err := s.remove(r.Context(), r.PathValue("id"))
	if err != nil {
		unavailable(w)
		return
	}
	if !removed {
		response.Error(w, 404, "NOT_FOUND", "Документ не найден.", nil)
		return
	}
	response.OK(w, true)
}

type query struct {
	DocumentIDs []string `json:"document_ids"`
	Question    string   `json:"question"`
	DocumentID  string   `json:"document_id"`
	Analysis    bool     `json:"analysis"`
}

type result struct {
	aiclient.Answer
	Sources []passage `json:"sources"`
	Total   int       `json:"total"`
	Search  string    `json:"search"`
}

func (h *Handler) Query(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	var input query
	if !decode(w, r, &input, 8000) {
		return
	}
	if input.DocumentIDs != nil {
		seen := map[string]bool{}
		if input.Analysis || input.DocumentID != "" || len(input.DocumentIDs) < 2 || len(input.DocumentIDs) > 6 {
			invalid(w, "Выберите от двух до шести документов для поиска.")
			return
		}
		for _, id := range input.DocumentIDs {
			if len(id) != 36 || strings.ContainsRune(id, 0) || seen[id] {
				invalid(w, "Проверьте список документов.")
				return
			}
			seen[id] = true
		}
	}
	input.Question = strings.TrimSpace(input.Question)
	if input.Analysis {
		if input.DocumentID == "" {
			invalid(w, "Выберите документ для анализа.")
			return
		}
		input.Question = "Опиши бизнес-процесс, его ограничения и риски по представленным фрагментам."
	}
	if input.Question == "" || utf8.RuneCountInString(input.Question) > 600 || strings.ContainsRune(input.Question+input.DocumentID, 0) || len(input.DocumentID) > 36 {
		invalid(w, "Введите вопрос длиной до 600 символов.")
		return
	}
	out, err := h.read(r.Context(), s, input)
	if err != nil {
		unavailable(w)
		return
	}
	if out.Total == 0 && (input.DocumentID != "" || len(input.DocumentIDs) > 0) {
		response.Error(w, 404, "NOT_FOUND", "Документ не найден.", nil)
		return
	}
	response.OK(w, out)
}

func (h *Handler) read(ctx context.Context, s scope, input query) (result, error) {
	out := result{Search: "lexical", Answer: aiclient.Answer{Provider: "none", Claims: []aiclient.Claim{}, Steps: []aiclient.Claim{}}}
	var vector aiclient.Vector
	var err error
	if !input.Analysis {
		vector, err = h.AI.Embed(ctx, input.Question)
		if err != nil && ctx.Err() != nil {
			return out, ctx.Err()
		}
	} else {
		out.Search = "overview"
	}
	items, err := s.search(ctx, input.DocumentID, input.Question, vector, input.DocumentIDs...)
	if err != nil {
		return out, err
	}
	if len(input.DocumentIDs) > 0 {
		found := map[string]bool{}
		for _, item := range items {
			found[item.DocumentID] = true
		}
		if len(found) != len(input.DocumentIDs) {
			return out, nil
		}
	}
	out.Total = len(items)
	for _, item := range items {
		if item.semantic != 0 {
			out.Search = "hybrid"
			break
		}
	}
	out.Sources = retrieve(items, input.Analysis, input.Question, input.DocumentIDs...)
	if len(out.Sources) == 0 {
		return out, nil
	}
	texts := make([]string, len(out.Sources))
	documents := make([]string, len(out.Sources))
	for i, p := range out.Sources {
		texts[i] = p.Text
		documents[i] = p.DocumentID
	}
	out.Answer, err = h.AI.Read(ctx, input.Question, input.Analysis, texts, documents)
	return out, err
}

// Audit scans the entire bounded document. The owner and locations are resolved here.
func (h *Handler) Audit(w http.ResponseWriter, r *http.Request) {
	s, ok := h.scope(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	if len(id) != 36 {
		invalid(w, "Выберите документ для аудита.")
		return
	}
	items, err := s.search(r.Context(), id, "", aiclient.Vector{})
	if err != nil {
		unavailable(w)
		return
	}
	if len(items) == 0 {
		response.Error(w, 404, "NOT_FOUND", "Документ не найден.", nil)
		return
	}
	texts := make([]string, len(items))
	for i, item := range items {
		texts[i] = item.Text
	}
	out, err := h.AI.Audit(r.Context(), texts)
	if err != nil {
		unavailable(w)
		return
	}
	out.Total = len(items)
	for i, item := range out.Items {
		if item.Source < 1 || item.Source > len(items) || item.Quote == "" || !strings.Contains(texts[item.Source-1], item.Quote) {
			unavailable(w)
			return
		}
		out.Items[i].Location = items[item.Source-1].Location
	}
	// Only the fields used for prioritization are retained. The source text stays in the index.
	summary := make([]map[string]any, 0, len(out.Items))
	for _, item := range out.Items {
		summary = append(summary, map[string]any{
			"label": item.Label, "volume": item.Volume, "minutes": item.Minutes,
			"target": item.Target, "signal": item.Signal, "action": item.Action,
			"location": item.Location, "provider": item.Provider,
		})
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE knowledge_documents SET audit_items=$1, audited_at=now()
		WHERE id=$2 AND owner_id=$3 AND company_id=$4 AND version=$5`, summary, id, s.owner, s.company, items[0].Version)
	if err != nil {
		unavailable(w)
		return
	}
	if tag.RowsAffected() == 0 {
		response.Error(w, 409, "STALE_VERSION", "Документ изменён или удалён. Повторите аудит.", nil)
		return
	}
	response.OK(w, out)
}
