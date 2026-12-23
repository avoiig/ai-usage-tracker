//go:build integration

// Package integration testa o sistema de fora para dentro: só fala HTTP com o que o
// docker compose subiu e não importa nada de internal/. Por isso continua valendo
// mesmo que você reorganize o código ou troque a modelagem da tabela.
//
// Cada teste usa developer_id próprio. Assim ninguém precisa limpar a tabela, os testes
// rodam em paralelo e convivem com os dados do seed.
package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

var (
	apiURL      = env("API_BASE_URL", "http://localhost:8080")
	frontendURL = env("FRONTEND_BASE_URL", "http://localhost:4200")
	httpClient  = &http.Client{Timeout: 10 * time.Second}
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Os tipos abaixo repetem o contrato do enunciado de propósito, em vez de importar os da
// API: se alguém renomear um campo JSON lá, o teste quebra aqui.

type event map[string]any

type eventsPage struct {
	Items []struct {
		EventID   string  `json:"event_id"`
		Tool      string  `json:"tool"`
		Quantity  float64 `json:"quantity"`
		CostUSD   float64 `json:"cost_usd"`
		Timestamp string  `json:"timestamp"`
	} `json:"items"`
	NextToken string `json:"next_token"`
}

type summary struct {
	DeveloperID  string  `json:"developer_id"`
	Month        string  `json:"month"`
	TotalCostUSD float64 `json:"total_cost_usd"`
	TotalEvents  int     `json:"total_events"`
	ByTool       map[string]struct {
		Quantity float64 `json:"quantity"`
		CostUSD  float64 `json:"cost_usd"`
		Events   int     `json:"events"`
	} `json:"by_tool"`
	LastActivity *string `json:"last_activity"`
}

type errorBody struct {
	Errors []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"errors"`
}

func newDeveloper() string { return "it-" + uuid.NewString() }

// newEvent cria um evento válido; os testes mudam só o que interessa a eles.
func newEvent(developerID, timestamp string) event {
	return event{
		"event_id":     uuid.NewString(),
		"developer_id": developerID,
		"tool":         "devin",
		"quantity":     1.0,
		"cost_usd":     1.0,
		"timestamp":    timestamp,
	}
}

func (e event) with(field string, value any) event {
	e[field] = value
	return e
}

func (e event) without(field string) event {
	delete(e, field)
	return e
}

func do(t *testing.T, method, target string, body []byte) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, target, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v (o ambiente está no ar? rode `make up`)", method, target, err)
	}
	defer res.Body.Close()
	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, got
}

func post(t *testing.T, e event) (int, []byte) {
	t.Helper()
	body, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return do(t, http.MethodPost, apiURL+"/events", body)
}

func mustPost(t *testing.T, e event) {
	t.Helper()
	if status, body := post(t, e); status != http.StatusCreated {
		t.Fatalf("POST /events = %d, esperava 201; corpo: %s", status, body)
	}
}

func developerURL(base, developerID, resource string, query url.Values) string {
	u := base + "/developers/" + url.PathEscape(developerID) + "/" + resource
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	return u
}

// getJSON exige status 200 e decodifica o corpo em T.
func getJSON[T any](t *testing.T, target string) T {
	t.Helper()
	status, body := do(t, http.MethodGet, target, nil)
	if status != http.StatusOK {
		t.Fatalf("GET %s = %d, esperava 200; corpo: %s", target, status, body)
	}
	var out T
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("GET %s: JSON inválido: %v; corpo: %s", target, err, body)
	}
	return out
}

func listEvents(t *testing.T, developerID string, query url.Values) eventsPage {
	t.Helper()
	return getJSON[eventsPage](t, developerURL(apiURL, developerID, "events", query))
}

func getSummary(t *testing.T, developerID, month string) summary {
	t.Helper()
	return getJSON[summary](t, developerURL(apiURL, developerID, "summary", url.Values{"month": {month}}))
}

// wantErrors exige o status e o formato {"errors":[{field,message}]}; devolve campo -> mensagem.
func wantErrors(t *testing.T, wantStatus, status int, body []byte) map[string]string {
	t.Helper()
	if status != wantStatus {
		t.Fatalf("status = %d, esperava %d; corpo: %s", status, wantStatus, body)
	}
	var parsed errorBody
	if err := json.Unmarshal(body, &parsed); err != nil || len(parsed.Errors) == 0 {
		t.Fatalf(`corpo deveria ser {"errors":[...]} com ao menos um erro; veio: %s`, body)
	}
	byField := map[string]string{}
	for _, e := range parsed.Errors {
		if e.Message == "" {
			t.Errorf("erro do campo %q sem mensagem", e.Field)
		}
		byField[e.Field] = e.Message
	}
	return byField
}

// eventually repete a verificação por até 3 s. O índice do DynamoDB é atualizado de forma
// assíncrona, então uma leitura logo após a escrita pode, em teoria, não ver o evento.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("não aconteceu em 3 s: %s", what)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// waitForEvents espera a listagem mostrar n eventos (n <= 100).
func waitForEvents(t *testing.T, developerID string, n int) {
	t.Helper()
	target := developerURL(apiURL, developerID, "events", url.Values{"limit": {"100"}})
	eventually(t, "listagem com todos os eventos gravados", func() bool {
		status, body := do(t, http.MethodGet, target, nil)
		if status == http.StatusNotImplemented {
			t.Fatal("GET /developers/{id}/events ainda responde 501 (fase F2)")
		}
		var page eventsPage
		return status == http.StatusOK && json.Unmarshal(body, &page) == nil && len(page.Items) == n
	})
}
