package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"ai-usage-tracker/api/internal/model"
	"ai-usage-tracker/api/internal/service"
)

// fakeRepo embute a interface: só é preciso escrever os métodos que o teste usa.
type fakeRepo struct {
	service.Repository
	pingErr error
	saveErr error
	listErr error
	page    model.EventPage
	month   []model.Event
	sumErr  error
}

func (f fakeRepo) Ping(context.Context) error { return f.pingErr }
func (f fakeRepo) Save(context.Context, model.Event) error {
	return f.saveErr
}
func (f fakeRepo) ListByDeveloper(context.Context, string, int, string) (model.EventPage, error) {
	return f.page, f.listErr
}
func (f fakeRepo) ListByMonth(context.Context, string, time.Time) ([]model.Event, error) {
	return f.month, f.sumErr
}

func newTestHandler(repo fakeRepo) http.Handler {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	fixedNow := func() time.Time { return time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC) }
	return New(service.New(repo, fixedNow), log)
}

// Fica aqui, e não na suíte integrada, porque lá seria preciso derrubar o DynamoDB.
func TestHealth(t *testing.T) {
	tests := []struct {
		name    string
		pingErr error
		want    int
	}{
		{"banco acessível", nil, http.StatusOK},
		{"banco fora do ar", errors.New("connection refused"), http.StatusServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(fakeRepo{pingErr: tt.pingErr})

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))

			if rec.Code != tt.want {
				t.Errorf("status = %d, esperava %d", rec.Code, tt.want)
			}
		})
	}
}

func TestErroInesperadoNaoVazaDetalhes(t *testing.T) {
	secretErr := errors.New("dynamodb internal timeout: token=abc123")
	validBody := `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":1,"cost_usd":2,"timestamp":"2026-12-15T10:00:00Z"}`

	tests := []struct {
		name string
		repo fakeRepo
		req  *http.Request
	}{
		{
			name: "POST /events",
			repo: fakeRepo{saveErr: secretErr},
			req:  httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(validBody)),
		},
		{
			name: "GET /developers/{id}/events",
			repo: fakeRepo{listErr: secretErr},
			req:  httptest.NewRequest(http.MethodGet, "/developers/dev-123/events", nil),
		},
		{
			name: "GET /developers/{id}/summary",
			repo: fakeRepo{sumErr: secretErr},
			req:  httptest.NewRequest(http.MethodGet, "/developers/dev-123/summary?month=2026-12", nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newTestHandler(tt.repo)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tt.req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, esperava 500", rec.Code)
			}
			if strings.Contains(rec.Body.String(), "token=abc123") {
				t.Errorf("resposta vazou detalhe interno: %s", rec.Body.String())
			}
		})
	}
}

func TestCreateEvent_DuplicadoE409(t *testing.T) {
	validBody := `{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":1,"cost_usd":2,"timestamp":"2026-12-15T10:00:00Z"}`
	h := newTestHandler(fakeRepo{saveErr: model.ErrDuplicateEvent})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(validBody)))

	if rec.Code != http.StatusConflict {
		t.Errorf("status = %d, esperava 409", rec.Code)
	}
}

func TestCreateEvent_TipoErradoNaoEscondeOutrosErros(t *testing.T) {
	body := `{"event_id":123,"developer_id":"","tool":"chatgpt","quantity":"abc","cost_usd":-1,"timestamp":null}`
	rec := httptest.NewRecorder()
	newTestHandler(fakeRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body)))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400", rec.Code)
	}
	var got errorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := []model.FieldError{
		{Field: "event_id", Message: "deve ser um texto"},
		{Field: "developer_id", Message: "é obrigatório"},
		{Field: "tool", Message: "deve ser um de: devin, copilot, bedrock"},
		{Field: "quantity", Message: "deve ser um número"},
		{Field: "cost_usd", Message: "deve ser maior ou igual a 0"},
		{Field: "timestamp", Message: "é obrigatório"},
	}
	if !slices.Equal(got.Errors, want) {
		t.Errorf("erros = %+v\nesperava %+v", got.Errors, want)
	}
}

func TestCreateEvent_JSONInvalido(t *testing.T) {
	for _, body := range []string{``, `{`, `[]`, `"texto"`, `{} {}`} {
		t.Run(body, func(t *testing.T) {
			rec := httptest.NewRecorder()
			newTestHandler(fakeRepo{}).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(body)))

			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"field":"body"`) {
				t.Errorf("status = %d, corpo = %s; esperava 400 no campo body", rec.Code, rec.Body)
			}
		})
	}
}
