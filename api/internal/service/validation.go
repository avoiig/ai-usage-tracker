package service

import (
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"ai-usage-tracker/api/internal/model"
)

var validTools = map[string]bool{
	"devin":   true,
	"copilot": true,
	"bedrock": true,
}

// ValidateEvent aplica TODAS as regras da seção 04 e devolve todos os erros de uma vez.
// É uma função pura: recebe `now` em vez de chamar time.Now(), para o teste
// controlar o relógio na regra "não pode estar no futuro".
func ValidateEvent(in model.EventInput, now time.Time) (model.Event, []model.FieldError) {
	var errs []model.FieldError
	var ev model.Event

	rawID := strings.TrimSpace(in.EventID)
	if rawID == "" {
		errs = append(errs, model.FieldError{Field: "event_id", Message: "é obrigatório"})
	} else if parsedID, err := uuid.Parse(rawID); err != nil {
		errs = append(errs, model.FieldError{Field: "event_id", Message: "deve ser um UUID válido"})
	} else {
		ev.EventID = parsedID.String()
	}

	devID := strings.TrimSpace(in.DeveloperID)
	if devID == "" {
		errs = append(errs, model.FieldError{Field: "developer_id", Message: "é obrigatório"})
	} else {
		ev.DeveloperID = devID
	}

	if !validTools[in.Tool] {
		errs = append(errs, model.FieldError{Field: "tool", Message: "deve ser um de: devin, copilot, bedrock"})
	} else {
		ev.Tool = in.Tool
	}

	if in.Quantity == nil {
		errs = append(errs, model.FieldError{Field: "quantity", Message: "é obrigatório"})
	} else if math.IsNaN(*in.Quantity) || math.IsInf(*in.Quantity, 0) || *in.Quantity <= 0 {
		errs = append(errs, model.FieldError{Field: "quantity", Message: "deve ser maior que 0"})
	} else {
		ev.Quantity = *in.Quantity
	}

	if in.CostUSD == nil {
		errs = append(errs, model.FieldError{Field: "cost_usd", Message: "é obrigatório"})
	} else if math.IsNaN(*in.CostUSD) || math.IsInf(*in.CostUSD, 0) || *in.CostUSD < 0 {
		errs = append(errs, model.FieldError{Field: "cost_usd", Message: "deve ser maior ou igual a 0"})
	} else {
		ev.CostUSD = *in.CostUSD
	}

	rawTS := strings.TrimSpace(in.Timestamp)
	if rawTS == "" {
		errs = append(errs, model.FieldError{Field: "timestamp", Message: "é obrigatório"})
	} else if parsedTS, err := time.Parse(time.RFC3339Nano, rawTS); err != nil {
		errs = append(errs, model.FieldError{Field: "timestamp", Message: "deve estar no formato ISO-8601 (ex.: 2026-12-15T10:30:00Z)"})
	} else if parsedTS.After(now) {
		errs = append(errs, model.FieldError{Field: "timestamp", Message: "não pode estar no futuro"})
	} else {
		ev.Timestamp = parsedTS.UTC()
	}

	if len(errs) > 0 {
		return model.Event{}, errs
	}
	return ev, nil
}
