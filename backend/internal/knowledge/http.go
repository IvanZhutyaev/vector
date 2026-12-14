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
		Title string          `json:"title"`
		Parts []aiclient.Part `json:"parts"`
	}
	if !decode(w, r, &in, 800000) {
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
	doc, err := s.save(r.Context(), in.Title, hash, idx)
	switch {
	case errors.Is(err, errDuplicate):
		response.Error(w, 409, "DUPLICATE", "Такой документ уже есть в базе.", nil)
	case errors.Is(err, errQuota):
		response.Error(w, 409, "QUOTA", "В базе уже 20 документов. Удалите ненужные материалы.", nil)
	case err != nil:
		unavailable(w)
	default:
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
	Question   string `json:"question"`
	DocumentID string `json:"document_id"`
	Analysis   bool   `json:"analysis"`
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
	if out.Total == 0 && input.DocumentID != "" {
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
		if err != nil {
			return out, err
		}
	} else {
		out.Search = "overview"
	}
	items, err := s.search(ctx, input.DocumentID, input.Question, vector)
	if err != nil {
		return out, err
	}
	out.Total = len(items)
	for _, item := range items {
		if item.semantic != 0 {
			out.Search = "hybrid"
			break
		}
	}
	out.Sources = retrieve(items, input.Analysis)
	if len(out.Sources) == 0 {
		return out, nil
	}
	texts := make([]string, len(out.Sources))
	for i, p := range out.Sources {
		texts[i] = p.Text
	}
	out.Answer, err = h.AI.Read(ctx, input.Question, input.Analysis, texts)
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
		WHERE id=$2 AND owner_id=$3 AND company_id=$4`, summary, id, s.owner, s.company)
	if err != nil {
		unavailable(w)
		return
	}
	if tag.RowsAffected() == 0 {
		response.Error(w, 404, "NOT_FOUND", "Документ удалён.", nil)
		return
	}
	response.OK(w, out)
}
