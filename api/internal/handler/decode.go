package handler

import (
	"encoding/json"
	"errors"
	"io"

	"ai-usage-tracker/api/internal/model"
)

// decodeEvent lê o corpo do POST /events campo a campo. O json.Decode direto na struct
// só informa o primeiro tipo errado, e a API precisa devolver todos os erros de uma vez.
// O mapa devolvido vai do nome do campo à mensagem de tipo inválido; o campo fica vazio.
func decodeEvent(body io.Reader) (model.EventInput, map[string]string, error) {
	var raw struct {
		EventID     json.RawMessage `json:"event_id"`
		DeveloperID json.RawMessage `json:"developer_id"`
		Tool        json.RawMessage `json:"tool"`
		Quantity    json.RawMessage `json:"quantity"`
		CostUSD     json.RawMessage `json:"cost_usd"`
		Timestamp   json.RawMessage `json:"timestamp"`
	}
	dec := json.NewDecoder(body)
	if err := dec.Decode(&raw); err != nil {
		return model.EventInput{}, nil, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return model.EventInput{}, nil, errors.New("conteúdo depois do objeto JSON")
	}

	var in model.EventInput
	typeErrs := make(map[string]string)
	text := func(field string, value json.RawMessage) (s string) {
		if value != nil && json.Unmarshal(value, &s) != nil {
			typeErrs[field] = "deve ser um texto"
		}
		return s
	}
	number := func(field string, value json.RawMessage) *float64 {
		var n *float64
		if value != nil && json.Unmarshal(value, &n) != nil {
			typeErrs[field] = "deve ser um número"
			return nil
		}
		return n
	}

	in.EventID = text("event_id", raw.EventID)
	in.DeveloperID = text("developer_id", raw.DeveloperID)
	in.Tool = text("tool", raw.Tool)
	in.Quantity = number("quantity", raw.Quantity)
	in.CostUSD = number("cost_usd", raw.CostUSD)
	in.Timestamp = text("timestamp", raw.Timestamp)
	return in, typeErrs, nil
}
