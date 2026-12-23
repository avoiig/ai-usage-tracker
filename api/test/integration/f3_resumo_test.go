//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// F3: GET /developers/{id}/summary soma o mês certo e soma direito.

func TestF3_ResumoPorFerramenta(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	mustPost(t, newEvent(dev, "2025-03-05T08:00:00Z").with("tool", "devin").with("quantity", 12.5).with("cost_usd", 28.13))
	mustPost(t, newEvent(dev, "2025-03-20T10:30:00Z").with("tool", "devin").with("quantity", 2).with("cost_usd", 4.50))
	mustPost(t, newEvent(dev, "2025-03-11T09:12:00Z").with("tool", "copilot").with("quantity", 15).with("cost_usd", 0.60))
	waitForEvents(t, dev, 3)

	got := getSummary(t, dev, "2025-03")

	if got.DeveloperID != dev || got.Month != "2025-03" {
		t.Errorf("developer_id/month = %q/%q", got.DeveloperID, got.Month)
	}
	if got.TotalEvents != 3 || got.TotalCostUSD != 33.23 {
		t.Errorf("totais = %d eventos, US$ %v; esperava 3 e 33.23", got.TotalEvents, got.TotalCostUSD)
	}
	if d := got.ByTool["devin"]; d.Quantity != 14.5 || d.CostUSD != 32.63 || d.Events != 2 {
		t.Errorf("devin = %+v, esperava 14.5 / 32.63 / 2", d)
	}
	if c := got.ByTool["copilot"]; c.Quantity != 15 || c.CostUSD != 0.60 || c.Events != 1 {
		t.Errorf("copilot = %+v, esperava 15 / 0.6 / 1", c)
	}
	if _, ok := got.ByTool["bedrock"]; ok {
		t.Error("bedrock não foi usado e não deveria aparecer em by_tool")
	}
	if got.LastActivity == nil || *got.LastActivity != "2025-03-20T10:30:00Z" {
		t.Errorf("last_activity = %v, esperava 2025-03-20T10:30:00Z", got.LastActivity)
	}
}

func TestF3_SoContaEventosDoMes(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	for ts, cost := range map[string]float64{
		"2025-02-28T23:59:59Z":      1000, // fora
		"2025-03-01T00:00:00Z":      1,    // primeiro instante do mês
		"2025-03-31T23:59:59.9Z":    2,    // último segundo do mês
		"2025-04-01T00:00:00Z":      1000, // fora
		"2025-03-31T22:00:00-03:00": 1000, // já é 1º de abril em UTC: fora
	} {
		mustPost(t, newEvent(dev, ts).with("cost_usd", cost))
	}
	waitForEvents(t, dev, 5)

	got := getSummary(t, dev, "2025-03")

	if got.TotalEvents != 2 || got.TotalCostUSD != 3 {
		t.Errorf("totais = %d eventos, US$ %v; esperava 2 e 3", got.TotalEvents, got.TotalCostUSD)
	}
}

func TestF3_ArredondaSoNoFinal(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		cost float64
		n    int
		want float64
	}{
		{"0.1 x 10 não vira 0.9999999999999999", 0.1, 10, 1},
		{"0.004 x 5 não some ao arredondar cada evento", 0.004, 5, 0.02},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dev := newDeveloper()
			for range tt.n {
				mustPost(t, newEvent(dev, "2025-03-10T10:00:00Z").with("cost_usd", tt.cost))
			}
			waitForEvents(t, dev, tt.n)

			got := getSummary(t, dev, "2025-03")

			if got.TotalCostUSD != tt.want || got.ByTool["devin"].CostUSD != tt.want {
				t.Errorf("total = %v, devin = %v; esperava %v", got.TotalCostUSD, got.ByTool["devin"].CostUSD, tt.want)
			}
		})
	}
}

func TestF3_SemMonthUsaOMesCorrente(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	now := time.Now().UTC()
	// Primeiro instante do mês: está sempre no mês corrente e nunca no futuro.
	firstInstant := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Format(time.RFC3339)
	mustPost(t, newEvent(dev, firstInstant))
	waitForEvents(t, dev, 1)

	got := getJSON[summary](t, developerURL(apiURL, dev, "summary", nil))

	if got.Month != now.Format("2006-01") || got.TotalEvents != 1 {
		t.Errorf("month = %s com %d eventos; esperava %s com 1", got.Month, got.TotalEvents, now.Format("2006-01"))
	}
}

func TestF3_MonthInvalidoE400(t *testing.T) {
	t.Parallel()
	for _, month := range []string{"abc", "2025-13", "2025-3", "2025-03-01"} {
		t.Run(month, func(t *testing.T) {
			status, body := do(t, http.MethodGet, developerURL(apiURL, newDeveloper(), "summary", url.Values{"month": {month}}), nil)
			if errs := wantErrors(t, http.StatusBadRequest, status, body); errs["month"] == "" {
				t.Errorf("esperava erro em month; veio: %v", errs)
			}
		})
	}
}

func TestF3_DeveloperSemDadosE404(t *testing.T) {
	t.Parallel()
	status, body := do(t, http.MethodGet, developerURL(apiURL, newDeveloper(), "summary", url.Values{"month": {"2025-03"}}), nil)
	wantErrors(t, http.StatusNotFound, status, body)
}

// Decisão: quem existe mas não usou nada no mês recebe 200 zerado, não 404.
func TestF3_MesVazioDeQuemTemOutrosMeses(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	mustPost(t, newEvent(dev, "2025-03-10T10:00:00Z"))
	waitForEvents(t, dev, 1)

	got := getSummary(t, dev, "2025-05")

	if got.TotalEvents != 0 || got.TotalCostUSD != 0 || got.LastActivity != nil {
		t.Errorf("esperava resumo zerado com last_activity null; veio %+v", got)
	}
	if got.ByTool == nil {
		t.Error("by_tool deveria ser {}, não null: o frontend percorre esse objeto")
	}
}

// O DynamoDB devolve no máximo 1 MB por Query. Um developer_id de 1900 caracteres deixa
// 700 eventos acima disso; quem lê só a primeira página perde eventos sem erro nenhum.
// Se você limitar o tamanho de developer_id na validação, refaça este teste.
func TestF3_SomaMaisDe1MBDeEventos(t *testing.T) {
	const total = 700
	dev := newDeveloper() + strings.Repeat("x", 1900)

	jobs := make(chan event)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for e := range jobs {
				if status, body := post(t, e); status != http.StatusCreated {
					t.Errorf("POST /events = %d; corpo: %.200s", status, body)
				}
			}
		})
	}
	for range total {
		jobs <- newEvent(dev, "2025-03-10T10:00:00Z")
	}
	close(jobs)
	wg.Wait()
	if t.Failed() {
		t.FailNow()
	}

	var got summary
	eventually(t, "resumo com os 700 eventos", func() bool {
		got = getSummary(t, dev, "2025-03")
		return got.TotalEvents == total
	})
	if got.TotalCostUSD != total {
		t.Errorf("total_cost_usd = %v, esperava %d", got.TotalCostUSD, total)
	}
}
