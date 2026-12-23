package service

import (
	"testing"
	"time"

	"ai-usage-tracker/api/internal/model"
)

var fixedNow = time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)

func ptr(f float64) *float64 { return &f }

func validInput() model.EventInput {
	return model.EventInput{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    ptr(12.5),
		CostUSD:     ptr(28.13),
		Timestamp:   "2026-12-15T10:30:00Z",
	}
}

func TestValidateEvent(t *testing.T) {
	tests := []struct {
		name       string
		change     func(*model.EventInput)
		wantFields []string
	}{
		{"evento válido", func(*model.EventInput) {}, nil},
		{"tool copilot é válida", func(in *model.EventInput) { in.Tool = "copilot" }, nil},
		{"tool bedrock é válida", func(in *model.EventInput) { in.Tool = "bedrock" }, nil},
		{"custo zero é válido", func(in *model.EventInput) { in.CostUSD = ptr(0) }, nil},
		{"quantidade mínima positiva", func(in *model.EventInput) { in.Quantity = ptr(0.01) }, nil},
		{"timestamp igual a agora é válido", func(in *model.EventInput) { in.Timestamp = fixedNow.Format(time.RFC3339) }, nil},
		{"event_id ausente", func(in *model.EventInput) { in.EventID = "" }, []string{"event_id"}},
		{"event_id inválido", func(in *model.EventInput) { in.EventID = "nao-e-uuid" }, []string{"event_id"}},
		{"developer_id ausente", func(in *model.EventInput) { in.DeveloperID = "" }, []string{"developer_id"}},
		{"developer_id só com espaços", func(in *model.EventInput) { in.DeveloperID = "   " }, []string{"developer_id"}},
		{"tool ausente", func(in *model.EventInput) { in.Tool = "" }, []string{"tool"}},
		{"tool desconhecida", func(in *model.EventInput) { in.Tool = "chatgpt" }, []string{"tool"}},
		{"quantity ausente", func(in *model.EventInput) { in.Quantity = nil }, []string{"quantity"}},
		{"quantity zero", func(in *model.EventInput) { in.Quantity = ptr(0) }, []string{"quantity"}},
		{"quantity negativa", func(in *model.EventInput) { in.Quantity = ptr(-1) }, []string{"quantity"}},
		{"cost_usd ausente", func(in *model.EventInput) { in.CostUSD = nil }, []string{"cost_usd"}},
		{"cost_usd negativo", func(in *model.EventInput) { in.CostUSD = ptr(-0.01) }, []string{"cost_usd"}},
		{"timestamp ausente", func(in *model.EventInput) { in.Timestamp = "" }, []string{"timestamp"}},
		{"timestamp sem hora", func(in *model.EventInput) { in.Timestamp = "2026-12-15" }, []string{"timestamp"}},
		{"timestamp 1 segundo no futuro", func(in *model.EventInput) {
			in.Timestamp = fixedNow.Add(time.Second).Format(time.RFC3339)
		}, []string{"timestamp"}},
		{"entrada vazia devolve todos os 6 erros", func(in *model.EventInput) {
			*in = model.EventInput{}
		}, []string{"event_id", "developer_id", "tool", "quantity", "cost_usd", "timestamp"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.change(&in)

			_, errs := ValidateEvent(in, fixedNow)

			if len(errs) != len(tt.wantFields) {
				t.Fatalf("erros = %v, esperava campos %v", errs, tt.wantFields)
			}
			for i, want := range tt.wantFields {
				if errs[i].Field != want {
					t.Errorf("erro %d no campo %q, esperava %q", i, errs[i].Field, want)
				}
			}
		})
	}
}

func TestValidateEvent_Normalizacoes(t *testing.T) {
	in := validInput()
	in.EventID = "8F14E45F-CEEA-4C6A-A1B2-3D4E5F6A7B8C"
	in.DeveloperID = "  dev-123  "
	in.Timestamp = "2026-12-15T08:30:00-03:00"

	ev, errs := ValidateEvent(in, fixedNow)
	if len(errs) != 0 {
		t.Fatalf("não esperava erros; veio %v", errs)
	}
	if ev.EventID != "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c" {
		t.Errorf("event_id = %q, esperava minúsculas", ev.EventID)
	}
	if ev.DeveloperID != "dev-123" {
		t.Errorf("developer_id = %q, esperava 'dev-123'", ev.DeveloperID)
	}
	wantTS := time.Date(2026, 12, 15, 11, 30, 0, 0, time.UTC)
	if !ev.Timestamp.Equal(wantTS) || ev.Timestamp.Location() != time.UTC {
		t.Errorf("timestamp = %v (%v), esperava %v (UTC)", ev.Timestamp, ev.Timestamp.Location(), wantTS)
	}
}
