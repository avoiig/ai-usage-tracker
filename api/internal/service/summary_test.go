package service

import (
	"testing"
	"time"

	"ai-usage-tracker/api/internal/model"
)

func TestSummarize_SomaSemErroDeFloat(t *testing.T) {
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var events []model.Event
	for i := 0; i < 10; i++ {
		events = append(events, model.Event{Tool: "copilot", Quantity: 1, CostUSD: 0.1, Timestamp: month})
	}

	got := Summarize("dev-123", month, events)

	if got.TotalCostUSD != 1 {
		t.Errorf("total_cost_usd = %v, esperava 1", got.TotalCostUSD)
	}
	if got.ByTool["copilot"].CostUSD != 1 {
		t.Errorf("copilot.cost_usd = %v, esperava 1", got.ByTool["copilot"].CostUSD)
	}
}

func TestSummarize_ArredondaSoNoFinal(t *testing.T) {
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	var events []model.Event
	for i := 0; i < 5; i++ {
		events = append(events, model.Event{Tool: "devin", Quantity: 0.5, CostUSD: 0.004, Timestamp: month})
	}

	got := Summarize("dev-123", month, events)

	if got.TotalCostUSD != 0.02 {
		t.Errorf("total_cost_usd = %v, esperava 0.02", got.TotalCostUSD)
	}
}

func TestSummarize_ListaVazia(t *testing.T) {
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	got := Summarize("dev-123", month, nil)

	if got.DeveloperID != "dev-123" || got.Month != "2026-12" {
		t.Errorf("developer_id/month = %q/%q", got.DeveloperID, got.Month)
	}
	if got.TotalCostUSD != 0 || got.TotalEvents != 0 {
		t.Errorf("totais = %v / %d, esperava 0 / 0", got.TotalCostUSD, got.TotalEvents)
	}
	if got.ByTool == nil || len(got.ByTool) != 0 {
		t.Errorf("by_tool deveria ser mapa vazio não nulo, veio %#v", got.ByTool)
	}
	if got.LastActivity != nil {
		t.Errorf("last_activity = %v, esperava nil", got.LastActivity)
	}
}

func TestSummarize_VariasFerramentasEForaDeOrdem(t *testing.T) {
	month := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 20, 15, 30, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 10, 8, 0, 0, 0, time.UTC)

	events := []model.Event{
		{Tool: "devin", Quantity: 10, CostUSD: 22.5, Timestamp: t1},
		{Tool: "bedrock", Quantity: 50000, CostUSD: 19.1, Timestamp: t2},
		{Tool: "devin", Quantity: 2.5, CostUSD: 5.63, Timestamp: t3},
	}

	got := Summarize("dev-123", month, events)

	if got.TotalEvents != 3 || got.TotalCostUSD != 47.23 {
		t.Errorf("totais = %d / %v, esperava 3 / 47.23", got.TotalEvents, got.TotalCostUSD)
	}
	if d := got.ByTool["devin"]; d.Quantity != 12.5 || d.CostUSD != 28.13 || d.Events != 2 {
		t.Errorf("devin = %+v, esperava 12.5 / 28.13 / 2", d)
	}
	if b := got.ByTool["bedrock"]; b.Quantity != 50000 || b.CostUSD != 19.1 || b.Events != 1 {
		t.Errorf("bedrock = %+v, esperava 50000 / 19.1 / 1", b)
	}
	if _, ok := got.ByTool["copilot"]; ok {
		t.Error("copilot não foi usado e não deveria aparecer em by_tool")
	}
	if got.LastActivity == nil || !got.LastActivity.Equal(t2) {
		t.Errorf("last_activity = %v, esperava %v", got.LastActivity, t2)
	}
}
