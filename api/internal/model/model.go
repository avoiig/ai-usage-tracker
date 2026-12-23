// Package model tem os tipos compartilhados entre handler, service e repository.
package model

import (
	"errors"
	"time"
)

var (
	ErrNotFound       = errors.New("developer sem eventos")
	ErrDuplicateEvent = errors.New("event_id já registrado")
	ErrInvalidToken   = errors.New("next_token inválido")
)

// EventInput é o corpo do POST /events como chegou, ainda não validado.
// Quantity e CostUSD são ponteiros para diferenciar "não enviado" de "enviado como 0".
type EventInput struct {
	EventID     string   `json:"event_id"`
	DeveloperID string   `json:"developer_id"`
	Tool        string   `json:"tool"`
	Quantity    *float64 `json:"quantity"`
	CostUSD     *float64 `json:"cost_usd"`
	Timestamp   string   `json:"timestamp"`
}

// Event é um evento já validado. Timestamp está sempre em UTC.
type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id,omitempty"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}

type EventPage struct {
	Items     []Event `json:"items"`
	NextToken string  `json:"next_token,omitempty"`
}

type ToolUsage struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

type Summary struct {
	DeveloperID  string               `json:"developer_id"`
	Month        string               `json:"month"`
	TotalCostUSD float64              `json:"total_cost_usd"`
	TotalEvents  int                  `json:"total_events"`
	ByTool       map[string]ToolUsage `json:"by_tool"`
	LastActivity *time.Time           `json:"last_activity"` // null quando o mês está vazio
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}
