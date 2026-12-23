package service

import (
	"math"
	"time"

	"ai-usage-tracker/api/internal/model"
)

func roundCents(v float64) float64 {
	return math.Round(v*100) / 100
}

// Summarize calcula o resumo de um mês a partir dos eventos desse mês.
// Função pura: não acessa o banco, então é barata de testar.
func Summarize(developerID string, month time.Time, events []model.Event) model.Summary {
	byTool := make(map[string]model.ToolUsage)
	var totalCost float64
	var lastActivity *time.Time

	for _, e := range events {
		totalCost += e.CostUSD

		usage := byTool[e.Tool]
		usage.Quantity += e.Quantity
		usage.CostUSD += e.CostUSD
		usage.Events++
		byTool[e.Tool] = usage

		ts := e.Timestamp.UTC()
		if lastActivity == nil || ts.After(*lastActivity) {
			t := ts
			lastActivity = &t
		}
	}

	for tool, usage := range byTool {
		usage.CostUSD = roundCents(usage.CostUSD)
		byTool[tool] = usage
	}

	return model.Summary{
		DeveloperID:  developerID,
		Month:        month.UTC().Format("2006-01"),
		TotalCostUSD: roundCents(totalCost),
		TotalEvents:  len(events),
		ByTool:       byTool,
		LastActivity: lastActivity,
	}
}
