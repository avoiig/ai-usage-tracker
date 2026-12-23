//go:build integration

package integration

import "testing"

// F4: o caminho que o navegador usa. O evento entra pela API e é lido através do proxy do
// frontend. A tela em si é testada no Angular (frontend/src/**/*.spec.ts).
func TestF4_EventoDaAPIChegaPeloProxyDoFrontend(t *testing.T) {
	t.Parallel()
	dev := newDeveloper()
	mustPost(t, newEvent(dev, "2025-03-10T10:30:00Z").with("cost_usd", 28.13))
	waitForEvents(t, dev, 1)

	page := getJSON[eventsPage](t, developerURL(frontendURL+"/api", dev, "events", nil))
	if len(page.Items) != 1 {
		t.Errorf("veio %d eventos pelo proxy, esperava 1", len(page.Items))
	}
	sum := getJSON[summary](t, developerURL(frontendURL+"/api", dev, "summary", map[string][]string{"month": {"2025-03"}}))
	if sum.TotalCostUSD != 28.13 {
		t.Errorf("custo pelo proxy = %v, esperava 28.13", sum.TotalCostUSD)
	}
}
