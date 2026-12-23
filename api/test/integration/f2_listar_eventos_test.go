//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

// F2: GET /developers/{id}/events lê do DynamoDB, do mais recente para o mais antigo.

func timestamps(p eventsPage) []string {
	var out []string
	for _, item := range p.Items {
		out = append(out, item.Timestamp)
	}
	return out
}

func TestF2_DevolveOQueFoiGravado(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	sent := newEvent(dev, "2025-03-10T10:30:00Z").with("tool", "bedrock").with("quantity", 152000).with("cost_usd", 58.08)
	mustPost(t, sent)
	waitForEvents(t, dev, 1)

	got := listEvents(t, dev, nil).Items[0]

	if got.EventID != sent["event_id"] || got.Tool != "bedrock" || got.Quantity != 152000 ||
		got.CostUSD != 58.08 || got.Timestamp != "2025-03-10T10:30:00Z" {
		t.Errorf("evento lido = %+v, enviado = %v", got, sent)
	}
}

func TestF2_OrdemDoMaisRecenteParaOMaisAntigo(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	// Gravados fora de ordem, para a ordem de inserção não passar por acaso.
	for _, ts := range []string{"2025-03-10T10:00:00Z", "2025-04-01T00:00:00Z", "2024-12-31T23:59:59Z"} {
		mustPost(t, newEvent(dev, ts))
	}
	waitForEvents(t, dev, 3)

	got := timestamps(listEvents(t, dev, nil))

	want := []string{"2025-04-01T00:00:00Z", "2025-03-10T10:00:00Z", "2024-12-31T23:59:59Z"}
	if !slices.Equal(got, want) {
		t.Errorf("ordem = %v, esperava %v", got, want)
	}
}

// Fuso diferente de UTC e fração de segundo são ISO-8601 válidos. Se o timestamp for
// gravado como chegou, a ordem alfabética do DynamoDB não é a ordem cronológica.
func TestF2_OrdemCronologicaComFusoEFracaoDeSegundo(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	mustPost(t, newEvent(dev, "2025-03-10T09:00:00-03:00")) // 12:00:00 UTC, o mais recente
	mustPost(t, newEvent(dev, "2025-03-10T11:00:00.5Z"))
	mustPost(t, newEvent(dev, "2025-03-10T11:00:00Z"))
	waitForEvents(t, dev, 3)

	got := timestamps(listEvents(t, dev, nil))

	want := []string{"2025-03-10T12:00:00Z", "2025-03-10T11:00:00.5Z", "2025-03-10T11:00:00Z"}
	if !slices.Equal(got, want) {
		t.Errorf("ordem = %v, esperava %v", got, want)
	}
}

func TestF2_Limit(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	for i := range 25 {
		mustPost(t, newEvent(dev, fmt.Sprintf("2025-03-10T10:%02d:00Z", i)))
	}
	waitForEvents(t, dev, 25)

	for _, tt := range []struct {
		name  string
		query url.Values
		want  int
	}{
		{"padrão é 20", nil, 20},
		{"limit=2", url.Values{"limit": {"2"}}, 2},
		{"limit=100 é aceito", url.Values{"limit": {"100"}}, 25},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := timestamps(listEvents(t, dev, tt.query))
			if len(got) != tt.want {
				t.Errorf("veio %d eventos, esperava %d", len(got), tt.want)
			}
			if got[0] != "2025-03-10T10:24:00Z" {
				t.Errorf("o primeiro deveria ser o mais recente; veio %s", got[0])
			}
		})
	}
}

func TestF2_LimitInvalidoE400(t *testing.T) {
	t.Parallel()
	for _, limit := range []string{"0", "-1", "101", "abc"} {
		t.Run(limit, func(t *testing.T) {
			status, body := do(t, http.MethodGet, developerURL(apiURL, newDeveloper(), "events", url.Values{"limit": {limit}}), nil)
			if errs := wantErrors(t, http.StatusBadRequest, status, body); errs["limit"] == "" {
				t.Errorf("esperava erro em limit; veio: %v", errs)
			}
		})
	}
}

func TestF2_NaoMisturaDevelopers(t *testing.T) {
	t.Parallel()
	mine, other := newDeveloper(), newDeveloper()
	mustPost(t, newEvent(mine, "2025-03-10T10:00:00Z"))
	mustPost(t, newEvent(other, "2025-03-10T10:00:00Z"))
	waitForEvents(t, mine, 1)
	waitForEvents(t, other, 1)
}

func TestF2_DeveloperSemDadosE404(t *testing.T) {
	t.Parallel()
	status, body := do(t, http.MethodGet, developerURL(apiURL, newDeveloper(), "events", nil), nil)
	wantErrors(t, http.StatusNotFound, status, body)
}

func TestF2_EventoInvalidoNaoEGravado(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	if status, _ := post(t, newEvent(dev, "2025-03-10T10:00:00Z").with("quantity", -1)); status != http.StatusBadRequest {
		t.Fatalf("status = %d, esperava 400", status)
	}
	status, body := do(t, http.MethodGet, developerURL(apiURL, dev, "events", nil), nil)
	wantErrors(t, http.StatusNotFound, status, body)
}
