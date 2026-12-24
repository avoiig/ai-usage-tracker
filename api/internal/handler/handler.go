// Package handler traduz HTTP para chamadas do service e vice-versa.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"ai-usage-tracker/api/internal/model"
	"ai-usage-tracker/api/internal/service"
)

const (
	defaultLimit = 20
	maxLimit     = 100
	maxBodyBytes = 1 << 20 // 1 MiB
)

type Handler struct {
	svc *service.Service
	log *slog.Logger
}

// New monta as rotas. O roteador do net/http (Go 1.22+) já aceita método e {parâmetro}.
func New(svc *service.Service, log *slog.Logger) http.Handler {
	h := &Handler{svc: svc, log: log}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", h.health)
	mux.HandleFunc("POST /events", h.createEvent)
	mux.HandleFunc("GET /developers/{developer_id}/events", h.listEvents)
	mux.HandleFunc("GET /developers/{developer_id}/summary", h.monthlySummary)

	return logRequests(log, mux)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Health(r.Context()); err != nil {
		h.log.Error("health check falhou", "error", err)
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	in, typeErrs, err := decodeEvent(r.Body)
	if err != nil {
		writeErrors(w, http.StatusBadRequest, model.FieldError{Field: "body", Message: "JSON inválido"})
		return
	}

	ev, fieldErrs, err := h.svc.Register(r.Context(), in)
	if len(fieldErrs) > 0 {
		// Um campo de tipo errado chega vazio ao service e sempre falha na validação;
		// aqui a mensagem genérica dá lugar à do tipo esperado.
		for i, fe := range fieldErrs {
			if msg, ok := typeErrs[fe.Field]; ok {
				fieldErrs[i].Message = msg
			}
		}
		writeErrors(w, http.StatusBadRequest, fieldErrs...)
		return
	}
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, ev)
}

func (h *Handler) listEvents(w http.ResponseWriter, r *http.Request) {
	limit := defaultLimit
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		n, err := strconv.Atoi(rawLimit)
		if err != nil || n < 1 || n > maxLimit {
			writeErrors(w, http.StatusBadRequest, model.FieldError{Field: "limit", Message: "deve ser um inteiro entre 1 e 100"})
			return
		}
		limit = n
	}

	page, err := h.svc.ListEvents(r.Context(), r.PathValue("developer_id"), limit, r.URL.Query().Get("next_token"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (h *Handler) monthlySummary(w http.ResponseWriter, r *http.Request) {
	month := h.svc.CurrentMonth()
	if rawMonth := r.URL.Query().Get("month"); rawMonth != "" {
		if len(rawMonth) != 7 {
			writeErrors(w, http.StatusBadRequest, model.FieldError{Field: "month", Message: "deve estar no formato AAAA-MM"})
			return
		}
		parsed, err := time.Parse("2006-01", rawMonth)
		if err != nil {
			writeErrors(w, http.StatusBadRequest, model.FieldError{Field: "month", Message: "deve estar no formato AAAA-MM"})
			return
		}
		month = parsed.UTC()
	}

	summary, err := h.svc.MonthlySummary(r.Context(), r.PathValue("developer_id"), month)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

type errorResponse struct {
	Errors []model.FieldError `json:"errors"`
}

// writeError é o único lugar que converte erro em status HTTP.
// Erro inesperado vai completo para o log e genérico para o cliente.
func (h *Handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, model.ErrNotFound):
		writeErrors(w, http.StatusNotFound, model.FieldError{Field: "developer_id", Message: "nenhum evento encontrado"})
	case errors.Is(err, model.ErrDuplicateEvent):
		writeErrors(w, http.StatusConflict, model.FieldError{Field: "event_id", Message: "evento já registrado"})
	case errors.Is(err, model.ErrInvalidToken):
		writeErrors(w, http.StatusBadRequest, model.FieldError{Field: "next_token", Message: "inválido"})
	default:
		h.log.Error("erro interno", "method", r.Method, "path", r.URL.Path, "error", err)
		writeErrors(w, http.StatusInternalServerError, model.FieldError{Field: "", Message: "erro interno"})
	}
}

func writeErrors(w http.ResponseWriter, status int, errs ...model.FieldError) {
	writeJSON(w, status, errorResponse{Errors: errs})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body) // status já enviado; não há como avisar o cliente
}
