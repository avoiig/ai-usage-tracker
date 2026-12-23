#!/bin/bash
# Popula o sistema via POST /events: 18 eventos válidos e 3 inválidos.
# As datas são relativas a hoje, para o mês corrente nunca aparecer vazio na demonstração.
# Pode rodar mais de uma vez: os event_id são fixos por mês, e 409 conta como "já estava lá".
set -euo pipefail

API="${API_BASE_URL:-http://localhost:8080}"
failures=0

YEAR=$(date -u +%Y)
MONTH=$((10#$(date -u +%m)))
DAY=$((10#$(date -u +%d)))
if [ "$MONTH" -eq 1 ]; then PREV_YEAR=$((YEAR - 1)); PREV_MONTH=12; else PREV_YEAR=$YEAR; PREV_MONTH=$((MONTH - 1)); fi
CURRENT=$(printf '%04d-%02d' "$YEAR" "$MONTH")
PREVIOUS=$(printf '%04d-%02d' "$PREV_YEAR" "$PREV_MONTH")

# post <status aceitos> <corpo>
post() {
  local expected="$1" body="$2" response status
  response=$(curl -sS -X POST "$API/events" -H 'Content-Type: application/json' -d "$body" -w '\n%{http_code}')
  status="${response##*$'\n'}"
  if [[ " $expected " == *" $status "* ]]; then
    echo "ok    $status"
  else
    echo "FALHA $status (esperava: $expected)  $body"
    failures=$((failures + 1))
  fi
  if [ "$status" = 400 ]; then echo "      ${response%$'\n'*}"; fi
}

# valid <nº> <mês> <dia> <hora> <developer> <ferramenta> <quantidade> <custo>
valid() {
  local timestamp
  timestamp=$(printf '%s-%02dT%s:00Z' "$2" "$3" "$4")
  # No mês corrente, um dia que ainda não chegou vira "agora" (o futuro é inválido).
  if [ "$2" = "$CURRENT" ] && [ "$3" -ge "$DAY" ]; then timestamp=$(date -u +%Y-%m-%dT%H:%M:%SZ); fi
  local id
  id=$(printf '00000000-0000-4000-8000-%s%06d' "${2/-/}" "$1")
  post "201 409" "{\"event_id\":\"$id\",\"developer_id\":\"$5\",\"tool\":\"$6\",\"quantity\":$7,\"cost_usd\":$8,\"timestamp\":\"$timestamp\"}"
}

echo "== válidos: $PREVIOUS"
valid  1 "$PREVIOUS"  3 09:15 dev-123 devin   8.5    19.13
valid  2 "$PREVIOUS"  7 14:40 dev-123 copilot 120    4.80
valid  3 "$PREVIOUS" 12 11:05 dev-123 bedrock 48000  18.34
valid  4 "$PREVIOUS" 19 16:20 dev-123 copilot 95     3.80
valid  5 "$PREVIOUS"  5 10:00 dev-456 copilot 210    8.40
valid  6 "$PREVIOUS" 21 13:30 dev-456 bedrock 91000  34.77
valid  7 "$PREVIOUS" 10 17:45 dev-789 devin   22     49.50
valid  8 "$PREVIOUS" 26 08:55 dev-789 devin   6.25   14.06

echo "== válidos: $CURRENT"
valid  9 "$CURRENT"  1 09:00 dev-123 devin   12.5   28.13
valid 10 "$CURRENT"  2 10:30 dev-123 copilot 15     0.60
valid 11 "$CURRENT"  4 15:10 dev-123 bedrock 64000  24.45
valid 12 "$CURRENT"  8 11:25 dev-123 devin   2      4.50
valid 13 "$CURRENT" 11 18:00 dev-123 copilot 88     3.52
valid 14 "$CURRENT"  3 09:40 dev-456 copilot 170    6.80
valid 15 "$CURRENT"  6 14:15 dev-456 devin   4.75   10.69
valid 16 "$CURRENT"  9 16:50 dev-456 bedrock 32500  12.42
valid 17 "$CURRENT"  2 12:00 dev-789 bedrock 152000 58.08
valid 18 "$CURRENT"  7 10:10 dev-789 copilot 60     2.40

echo "== inválidos (400 é o esperado)"
post 400 '{"event_id":"00000000-0000-4000-8000-000000000901","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-01-10T10:00:00Z"}'
post 400 '{"event_id":"nao-e-uuid","developer_id":"","tool":"devin","quantity":1,"cost_usd":-5,"timestamp":"ontem"}'
post 400 '{"event_id":"00000000-0000-4000-8000-000000000903","developer_id":"dev-123","tool":"devin","quantity":1,"cost_usd":1,"timestamp":"2999-01-01T00:00:00Z"}'

if [ "$failures" -gt 0 ]; then echo "$failures resposta(s) fora do esperado"; exit 1; fi
echo "Seed concluído. Experimente: dev-123, dev-456 e dev-789 em $PREVIOUS e $CURRENT"
