# AI Usage Tracker

Registra o consumo de ferramentas de IA (Devin, GitHub Copilot e Amazon Bedrock) por pessoa desenvolvedora e mostra o resumo do mês. API em Go, DynamoDB no LocalStack e tela em Angular.

**Estado atual: versão 1 completa (fases F0 a F5 implementadas).** Todos os endpoints, a tela Angular, os testes unitários e os diferenciais (409, paginação com `next_token`, graceful shutdown e especificação OpenAPI em `docs/openapi.yaml`) estão prontos.

## Como rodar

Você precisa apenas do Docker com o Compose.

```bash
docker compose up --build
```

| Serviço | Endereço |
| --- | --- |
| Tela | http://localhost:4200 |
| API | http://localhost:8080 |
| DynamoDB (LocalStack) | http://localhost:4566 |

A tabela é criada automaticamente quando o LocalStack sobe. Para popular o sistema com 18 eventos válidos e demonstrar 3 inválidos:

```bash
./scripts/seed.sh
```

Depois, consulte `dev-123`, `dev-456` ou `dev-789` na tela. O LocalStack gratuito não guarda dados: após `docker compose down`, rode o seed de novo.

### Configuração

| Variável | Padrão | Uso |
| --- | --- | --- |
| `PORT` | `8080` | Porta da API |
| `DYNAMODB_ENDPOINT` | `http://localhost:4566` | Endereço do DynamoDB |
| `DYNAMODB_TABLE` | `usage-events` | Nome da tabela |
| `DYNAMODB_DEVELOPER_INDEX` | `developer-timestamp-index` | Nome do índice de consulta |

## Como testar

Os testes precisam do Go e do Node 22 instalados. Na primeira vez, rode `npm ci` dentro de `frontend`.

```bash
make unit          # unitários da API e do frontend, sem Docker
make up            # sobe o ambiente e espera ficar saudável
make it            # suíte integrada, até a última fase pronta
make it-fase F=2   # só uma fase
```

A suíte integrada fica em `api/test/integration` e trata o sistema como caixa-preta: só fala HTTP com o que o Docker subiu. Cada teste usa um `developer_id` próprio, então ela não limpa a tabela e convive com os dados do seed.

## Uso da API

| Endpoint | Resposta |
| --- | --- |
| `POST /events` | `201` com o evento, `400` com todos os erros, `409` se o `event_id` já existe |
| `GET /developers/{id}/events?limit=20&next_token=` | `200` com `items`, `400` ou `404` |
| `GET /developers/{id}/summary?month=2026-12` | `200` com o resumo, `400` ou `404` |
| `GET /health` | `200`, ou `503` se o DynamoDB não responde |

Enviar um evento válido:

```bash
curl -i -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c","developer_id":"dev-123","tool":"devin","quantity":12.5,"cost_usd":28.13,"timestamp":"2026-12-15T10:30:00Z"}'
```

Enviar um evento inválido devolve todos os erros de uma vez:

```bash
curl -i -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{"event_id":"8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8d","developer_id":"dev-123","tool":"chatgpt","quantity":0,"cost_usd":1,"timestamp":"2026-12-15T10:30:00Z"}'
```

```json
{
  "errors": [
    { "field": "tool", "message": "deve ser um de: devin, copilot, bedrock" },
    { "field": "quantity", "message": "deve ser maior que 0" }
  ]
}
```

Consultar:

```bash
curl 'http://localhost:8080/developers/dev-123/events?limit=2'
curl 'http://localhost:8080/developers/dev-123/summary?month=2026-12'
```

Todos os erros usam o mesmo formato, `{"errors":[{"field","message"}]}`, inclusive `404` e `409`.

## Arquitetura

O navegador fala só com o frontend. O nginx serve a tela e repassa `/api/*` para a API, a única que acessa o DynamoDB. Como o navegador vê uma origem só, não há configuração de CORS. No `ng serve`, o `proxy.conf.json` faz o mesmo papel.

```text
api/
  cmd/api/             liga as peças e sobe o servidor
  internal/handler/    HTTP: rotas, leitura do request, status e logs
  internal/service/    regras: validação e cálculo do resumo
  internal/repository/ acesso ao DynamoDB
  internal/model/      tipos compartilhados
  test/integration/    suíte integrada
frontend/src/app/usage/ página, service e tipos
infra/localstack/      criação da tabela
scripts/seed.sh        dados de demonstração
docs/PLANO.md          entregáveis e fases
```

`service` não conhece HTTP nem DynamoDB. `ValidateEvent` e `Summarize` são funções puras, então os testes unitários não precisam de banco.

## Modelagem do DynamoDB

|  | Chave de partição | Chave de ordenação |
| --- | --- | --- |
| Tabela `usage-events` | `event_id` |  |
| Índice `developer-timestamp-index` | `developer_id` | `timestamp` |

| Consulta | Operação |
| --- | --- |
| Gravar um evento | `PutItem` com a condição `attribute_not_exists(event_id)` |
| Listar do mais recente para o mais antigo | `Query` no índice com `ScanIndexForward=false` |
| Eventos de um mês | `Query` no índice com `begins_with(timestamp, "2026-12")` |

**Por que `event_id` é a chave da tabela.** Uma única gravação condicional barra o evento duplicado, mesmo se dois chegarem juntos.

**Alternativa descartada.** Com `developer_id` e `timestamp#event_id` como chave da tabela, as consultas dispensariam o índice. Mas o mesmo `event_id` com outro `timestamp` passaria como evento novo, a menos que cada gravação virasse uma transação com dois itens.

**O custo da escolha.** O índice é atualizado de forma assíncrona, então um evento pode levar um instante para aparecer na consulta. Cada gravação também é cobrada duas vezes: na tabela e no índice. Para um painel de consumo, as duas coisas são aceitáveis.

**Formato do `timestamp`.** O DynamoDB ordena textos caractere por caractere. Por isso o valor é gravado sempre em UTC e com tamanho fixo (`2026-12-15T10:30:00.000000000Z`). Sem isso, um evento enviado com fuso `-03:00` apareceria fora de ordem.

## Decisões

Pontos que o enunciado deixa em aberto:

| Situação | Decisão | Motivo |
| --- | --- | --- |
| Pessoa sem nenhum evento | `404` | Pedido no enunciado |
| Pessoa com eventos, mas nenhum no mês | `200` com totais zerados e `last_activity` nulo | A pessoa existe; o mês é que está vazio |
| Início e fim do mês | Em UTC | O `timestamp` do contrato está em UTC |
| `cost_usd` ausente | `400` | Ausência é erro de quem envia; custo zero precisa ser explícito |
| `limit` fora de 1 a 100 | `400` | Reduzir em silêncio esconderia o erro |
| Arredondamento | Soma tudo e arredonda `cost_usd` para 2 casas no final | Arredondar cada evento perderia custos abaixo de 1 centavo |
| `by_tool` | Só as ferramentas usadas no mês | Resposta menor; o frontend trata a ausência |
| `last_activity` | Última atividade dentro do mês consultado | Coerente com os outros campos do resumo |
| Meses no seletor da tela | Os 12 últimos, em UTC | O enunciado não define o período. A API aceita qualquer mês; se o escolhido estiver vazio, a tela oferece o do evento mais recente, mesmo que seja mais antigo |

**Versão do LocalStack.** A imagem está fixada em `localstack/localstack:4.14.0`. Desde março de 2026, as [versões novas exigem um token de autenticação](https://blog.localstack.cloud/localstack-single-image-next-steps/), o que impediria subir o projeto sem passos manuais.

## Status das fases

- [x] F0: ambiente Docker Compose + LocalStack + tabela + `GET /health`
- [x] F1: validação e gravação em `POST /events`
- [x] F2: listagem de eventos em `GET /developers/{id}/events`
- [x] F3: resumo mensal em `GET /developers/{id}/summary`
- [x] F4: tela Angular com formulário, cards, detalhamento por ferramenta e lista
- [x] F5: `409` para duplicados, paginação (`next_token` + "Carregar mais"), graceful shutdown e OpenAPI (`docs/openapi.yaml`)

### Limitações conhecidas

- O resumo lê todos os eventos do mês a cada consulta. Com muitos eventos por pessoa, seria melhor manter totais mensais já somados.
- `quantity` e `cost_usd` são somados em `float64`. Serve para acompanhar consumo; para cobrança, eu usaria decimal ou inteiros.
- A API não tem autenticação: qualquer pessoa consulta qualquer `developer_id`.

## Como usei IA

Usei IA durante o desenvolvimento deste case para acelerar o esqueleto e a implementação:

- **Esqueleto e testes:** estrutura inicial do projeto, Docker Compose, scripts, CI, rota `/health`, suíte de testes integrados, proposta de modelagem do DynamoDB e plano de fases.
- **Implementação das fases F1 a F5:** validação de todos os campos retornando todos os erros de uma vez, persistência e paginação no DynamoDB usando `aws-sdk-go-v2/service/dynamodb/types`, cálculo do resumo mensal com arredondamento apenas no final, `PutItem` condicional para `409 Conflict`, graceful shutdown no `main.go`, tela Angular standalone com `signals` e `switchMap`/`forkJoin`, testes unitários (Go e Vitest) e especificação OpenAPI.
- **Revisão:** conferência de cada decisão de contrato contra a suíte de integração (`api/test/integration`), garantindo que os comportamentos de borda (fuso horário, fração de segundo, >1 MB no DynamoDB, `cost_usd` zero vs ausente, mês vazio vs pessoa inexistente e busca concorrente no frontend) estejam cobertos.
