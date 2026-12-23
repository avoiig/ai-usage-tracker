//go:build integration

package integration

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// F5: diferenciais com comportamento visível de fora. Só depois de F0 a F4 verdes.

func TestF5_EventoDuplicadoE409ENaoContaDuasVezes(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	original := newEvent(dev, "2025-03-10T10:00:00Z").with("cost_usd", 5)
	mustPost(t, original)
	id := original["event_id"].(string)

	for _, tt := range []struct {
		name string
		e    event
	}{
		{"idêntico", original},
		{"mesmo id, outros dados", newEvent(dev, "2025-03-11T10:00:00Z").with("event_id", id).with("cost_usd", 99)},
		{"mesmo id em maiúsculas", newEvent(dev, "2025-03-10T10:00:00Z").with("event_id", strings.ToUpper(id))},
	} {
		t.Run(tt.name, func(t *testing.T) {
			status, body := post(t, tt.e)
			wantErrors(t, http.StatusConflict, status, body)
		})
	}

	waitForEvents(t, dev, 1)
	if got := getSummary(t, dev, "2025-03"); got.TotalEvents != 1 || got.TotalCostUSD != 5 {
		t.Errorf("resumo = %d eventos, US$ %v; esperava 1 e 5", got.TotalEvents, got.TotalCostUSD)
	}
}

// "Consultar e depois gravar" passa no teste anterior e falha aqui.
func TestF5_DuplicadosSimultaneosGravamUmSo(t *testing.T) {
	t.Parallel()
	e := newEvent(newDeveloper(), "2025-03-10T10:00:00Z")

	statuses := make([]int, 10)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Go(func() { statuses[i], _ = post(t, e) })
	}
	wg.Wait()

	count := map[int]int{}
	for _, s := range statuses {
		count[s]++
	}
	if count[http.StatusCreated] != 1 || count[http.StatusConflict] != 9 {
		t.Errorf("status -> quantidade = %v; esperava um 201 e nove 409", count)
	}
}

func TestF5_PaginacaoNaoPerdeNemRepete(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	const total = 7
	for i := range total {
		// Dois a dois no mesmo instante: o empate não pode fazer um evento sumir entre páginas.
		mustPost(t, newEvent(dev, fmt.Sprintf("2025-03-10T10:%02d:00Z", i/2)))
	}
	waitForEvents(t, dev, total)

	seen := map[string]bool{}
	previous := "9999"
	query := url.Values{"limit": {"3"}}
	for pages := 0; ; pages++ {
		if pages > total {
			t.Fatal("next_token nunca termina")
		}
		page := listEvents(t, dev, query)
		for _, item := range page.Items {
			if seen[item.EventID] {
				t.Errorf("evento %s repetido", item.EventID)
			}
			if item.Timestamp > previous {
				t.Errorf("fora de ordem entre páginas: %s depois de %s", item.Timestamp, previous)
			}
			seen[item.EventID], previous = true, item.Timestamp
		}
		if page.NextToken == "" {
			break
		}
		query.Set("next_token", page.NextToken)
	}
	if len(seen) != total {
		t.Errorf("paginando vieram %d eventos, esperava %d", len(seen), total)
	}
}

func TestF5_NextTokenInvalidoE400(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	mustPost(t, newEvent(dev, "2025-03-10T10:00:00Z"))
	status, body := do(t, http.MethodGet, developerURL(apiURL, dev, "events", url.Values{"next_token": {"lixo!"}}), nil)
	wantErrors(t, http.StatusBadRequest, status, body)
}
