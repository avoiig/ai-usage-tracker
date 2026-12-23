#!/bin/bash
# Executado pelo LocalStack quando ele termina de subir (/etc/localstack/init/ready.d).
set -euo pipefail

TABLE="${DYNAMODB_TABLE:-usage-events}"
INDEX="${DYNAMODB_DEVELOPER_INDEX:-developer-timestamp-index}"

# PK event_id: cada evento é único, então um PutItem condicional barra duplicados.
# Índice developer_id + timestamp: atende à listagem e ao resumo mensal com Query.
awslocal dynamodb create-table \
  --table-name "$TABLE" \
  --billing-mode PAY_PER_REQUEST \
  --attribute-definitions \
    AttributeName=event_id,AttributeType=S \
    AttributeName=developer_id,AttributeType=S \
    AttributeName=timestamp,AttributeType=S \
  --key-schema AttributeName=event_id,KeyType=HASH \
  --global-secondary-indexes \
    "IndexName=$INDEX,KeySchema=[{AttributeName=developer_id,KeyType=HASH},{AttributeName=timestamp,KeyType=RANGE}],Projection={ProjectionType=ALL}"

echo "Tabela $TABLE criada"
