//go:build integration

package integration

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"
)

// F1: POST /events valida e grava.

func TestF1_EventoValido(t *testing.T) {
	t.Parallel()
	sent := newEvent(newDeveloper(), "2025-03-10T10:30:00Z")

	status, body := post(t, sent)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, esperava 201; corpo: %s", status, body)
	}
	var got event
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("corpo não é JSON: %s", body)
	}
	if !maps.Equal(got, sent) {
		t.Errorf("a resposta deveria ser o evento gravado\n veio:    %v\n enviado: %v", got, sent)
	}
}

func TestF1_CustoZeroEValido(t *testing.T) {
	t.Parallel()
	mustPost(t, newEvent(newDeveloper(), "2025-03-10T10:30:00Z").with("cost_usd", 0))
}

func TestF1_CadaRegraDeValidacao(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(event) event
		field  string
	}{
		{"event_id ausente", func(e event) event { return e.without("event_id") }, "event_id"},
		{"event_id não é UUID", func(e event) event { return e.with("event_id", "123") }, "event_id"},
		{"developer_id ausente", func(e event) event { return e.without("developer_id") }, "developer_id"},
		{"developer_id só com espaços", func(e event) event { return e.with("developer_id", "   ") }, "developer_id"},
		{"tool ausente", func(e event) event { return e.without("tool") }, "tool"},
		{"tool desconhecida", func(e event) event { return e.with("tool", "chatgpt") }, "tool"},
		{"quantity ausente", func(e event) event { return e.without("quantity") }, "quantity"},
		{"quantity zero", func(e event) event { return e.with("quantity", 0) }, "quantity"},
		{"quantity negativa", func(e event) event { return e.with("quantity", -1) }, "quantity"},
		{"cost_usd ausente não é custo zero", func(e event) event { return e.without("cost_usd") }, "cost_usd"},
		{"cost_usd negativo", func(e event) event { return e.with("cost_usd", -0.01) }, "cost_usd"},
		{"timestamp ausente", func(e event) event { return e.without("timestamp") }, "timestamp"},
		{"timestamp sem hora e fuso", func(e event) event { return e.with("timestamp", "2025-03-10") }, "timestamp"},
		{"timestamp no futuro", func(e event) event {
			return e.with("timestamp", time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
		}, "timestamp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			status, body := post(t, tt.change(newEvent(newDeveloper(), "2025-03-10T10:30:00Z")))

			errs := wantErrors(t, http.StatusBadRequest, status, body)

			if len(errs) != 1 || errs[tt.field] == "" {
				t.Errorf("esperava erro só em %q; veio: %v", tt.field, errs)
			}
		})
	}
}

func TestF1_DevolveTodosOsErrosDeUmaVez(t *testing.T) {
	t.Parallel()
	status, body := do(t, http.MethodPost, apiURL+"/events", []byte(`{}`))

	errs := wantErrors(t, http.StatusBadRequest, status, body)

	want := []string{"cost_usd", "developer_id", "event_id", "quantity", "timestamp", "tool"}
	if got := slices.Sorted(maps.Keys(errs)); !slices.Equal(got, want) {
		t.Errorf("campos com erro = %v, esperava %v", got, want)
	}
}

func TestF1_MensagensDoExemploDoEnunciado(t *testing.T) {
	t.Parallel()
	status, body := post(t, newEvent(newDeveloper(), "2025-03-10T10:30:00Z").with("tool", "chatgpt").with("quantity", 0))

	errs := wantErrors(t, http.StatusBadRequest, status, body)

	want := map[string]string{
		"tool":     "deve ser um de: devin, copilot, bedrock",
		"quantity": "deve ser maior que 0",
	}
	if !maps.Equal(errs, want) {
		t.Errorf("erros = %v, esperava %v", errs, want)
	}
}

func TestF1_CorpoIlegivelE400(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"vazio":                  ``,
		"JSON malformado":        `{"tool":`,
		"número como texto":      `{"quantity":"doze"}`,
		"lista em vez de objeto": `[]`,
	} {
		t.Run(name, func(t *testing.T) {
			status, got := do(t, http.MethodPost, apiURL+"/events", []byte(body))
			wantErrors(t, http.StatusBadRequest, status, got)
		})
	}
}
