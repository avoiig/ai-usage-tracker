# Plano de desenvolvimento

O prazo é de 5 dias corridos. O trabalho está dividido em 6 fases, e cada uma termina quando os
testes integrados dela ficam verdes. As fases F0 a F4 cobrem todos os itens essenciais; F5 são os
diferenciais. Se o tempo apertar, corte sempre de baixo para cima.

O esqueleto já entrega a F0. Os endpoints das outras fases respondem `501` até você implementá-los,
e cada ponto a preencher está marcado com `TODO(F1)`, `TODO(F2)` etc. Para achar todos:
`grep -rn "TODO(F" api frontend/src`

**Antes de começar a F1**, faça três conferências que não puderam ser feitas quando o esqueleto foi gerado:

1. `make up && make it`. Os contêineres nunca foram executados; a suíte foi validada com outro
   emulador de DynamoDB (moto) e o `ng serve` no lugar do nginx.
2. `cd api && rm go.sum && go mod tidy && git diff go.sum`. O `go.sum` foi gerado sem consultar o
   banco de checksums do Go. O esperado é não haver diferença.
3. Ler as seções "Modelagem do DynamoDB" e "Decisões" do README e mudar o que você não defenderia.

## Entregáveis

### Essenciais (vai / não vai)

- [ ] `docker compose up` sobe LocalStack, API e frontend sem passos manuais. **Prova:** testes F0, em um clone novo
- [ ] `POST /events` grava e responde 201; inválido responde 400 com todos os erros. **Prova:** F1
- [ ] `GET /developers/{id}/events`, do mais recente para o mais antigo. **Prova:** F2
- [ ] `GET /developers/{id}/summary` com valores corretos. **Prova:** F3
- [ ] `GET /health` acessa o DynamoDB. **Prova:** F0 e `handler_test.go`
- [ ] Eventos gravados e lidos do DynamoDB. **Prova:** F2; e `docker compose restart api` não perde dados
- [ ] Tela Angular consumindo a API, com carregando, erro e vazio. **Prova:** F4 e os `*.spec.ts`
- [ ] Testes unitários da validação, do resumo e do frontend. **Prova:** `make unit`, sem `Skip` nem `it.todo`
- [ ] `scripts/seed.sh` com 15+ eventos válidos e 2 a 3 inválidos. **Prova:** termina com "Seed concluído"
- [ ] README completo, incluindo como você usou IA
- [ ] Repositório Git acessível para a banca
- [ ] Apresentação de 15 minutos ensaiada

### Diferenciais

| Item | Situação | Prova |
|---|---|---|
| Duplicado responde 409 | A chave da tabela já permite; falta a condição no `PutItem` | F5 |
| Paginação com `next_token` e "carregar mais" | A fazer | F5 |
| Logs estruturados em JSON | Pronto no esqueleto | `make logs` |
| Dockerfile multi-stage | Pronto no esqueleto | `docker images` |
| CI no GitHub Actions | Pronto; roda até a fase `ATE` do Makefile | aba Actions |
| Makefile | Pronto | |
| Testes de integração com LocalStack | Prontos | `make it ATE=5` |
| Graceful shutdown | A fazer | `docker compose stop api` durante uma requisição |
| OpenAPI | A fazer por último | |

## Cronograma

| Dia | Fase | O que fazer | Terminou quando |
|---|---|---|---|
| 1 | F0 | Criar o repositório, subir o ambiente, confirmar as decisões do README | `make up && make it` verde |
| 1 e 2 | F1 | `ValidateEvent`, `Register`, `createEvent`, `Save` | `make it ATE=1` e `validation_test.go` completo |
| 2 | F2 | `ListByDeveloper`, `ListEvents`, `listEvents` | `make it ATE=2` |
| 3 | F3 | `ListByMonth`, `Summarize`, `monthlySummary` | `make it ATE=3`, `summary_test.go` completo e seed sem falhas |
| 4 | F4 | Service, página e componentes Angular | `make it ATE=4`, `make unit` sem `todo` |
| 5 | F5 | 409, depois paginação, depois o resto. Parar no meio do dia | `make it ATE=5` |
| 5 | Entrega | README, clone novo em outra pasta, ensaio cronometrado | Lista de essenciais toda marcada |

**Linha de corte:** se o dia 4 terminar sem a F4 verde, pule a F5 inteira. O enunciado prefere uma
entrega menor que você domine.

Ao terminar uma fase, aumente `ATE` no Makefile e faça commit. O CI passa a exigir aquela fase.

## Suíte de testes integrados

Fica em `api/test/integration` e trata o sistema como caixa-preta: só fala HTTP com o que o Docker
subiu. Os testes já estão escritos e são a especificação do que falta. O ciclo de cada fase é:

1. `make it-fase F=1` e ver falhar
2. Implementar o menor trecho que faz um teste passar
3. `make up` para reconstruir a API, e rodar de novo
4. `make it ATE=1` antes do commit, para garantir que nada anterior quebrou

Para um teste só: `cd api && go test -tags=integration -run TestF3_SoContaEventosDoMes -v ./test/integration`

| Fase | O que cobre | Erros que estes testes pegam |
|---|---|---|
| F0 | Ambiente | Tabela não criada, API sem acesso ao banco, proxy do frontend errado |
| F1 | Validação e gravação | Devolver só o primeiro erro; aceitar custo ausente como zero; responder 500 a JSON quebrado |
| F2 | Listagem | Ordem errada com fuso `-03:00` ou fração de segundo; `limit` sem máximo; misturar pessoas |
| F3 | Resumo | Evento do mês vizinho; `0.1 × 10 = 0.9999999999999999`; somar só o primeiro 1 MB que o DynamoDB devolve |
| F4 | Caminho do navegador | A API funciona, mas o frontend não a alcança |
| F5 | Diferenciais | Duplicados simultâneos gravados duas vezes; página que perde ou repete evento |

Cada teste cria seu próprio `developer_id`, então a suíte não limpa a tabela, roda em paralelo e
não interfere no seed.

## Testes unitários

Rodam sem Docker e cobrem as combinações que seriam lentas ou difíceis pela suíte integrada.

**`ValidateEvent`** (F1), com o relógio fixo em `fixedNow`:
- cada campo ausente, e cada campo com valor inválido
- limites: `quantity` 0 e 0.01; `cost_usd` 0 e -0.01
- `timestamp` exatamente igual a agora (válido) e 1 segundo depois (inválido)
- `timestamp` com fuso `-03:00` sai convertido para UTC
- `event_id` em maiúsculas sai em minúsculas
- entrada vazia devolve 6 erros

**`Summarize`** (F3):
- várias ferramentas, somas e contagens
- lista vazia: totais 0, `by_tool` vazio e não nulo, `last_activity` nulo
- eventos fora de ordem: `last_activity` é o maior timestamp
- arredondamento só no final

**Handler** (F1 a F3), com `fakeRepo`: erro inesperado do banco vira 500 sem vazar detalhes na resposta.

**Angular** (F4): os casos estão como `it.todo` em `usage-api.spec.ts` e `usage-page.spec.ts`.

## Antes da entrevista

- [ ] Ambiente no ar, seed executado e editor aberto. O LocalStack gratuito não guarda dados: depois de
      `docker compose down`, rode o seed de novo
- [ ] Um `curl` válido e um inválido prontos para colar
- [ ] Demonstração: enviar o evento, buscar na tela, enviar o inválido
- [ ] Saber responder sem consultar:
  - Por que `event_id` é a chave, e não `developer_id`? O que se perde com isso?
  - O que é um índice secundário global e por que a leitura nele é eventualmente consistente?
  - O que acontece quando a pessoa tem mais de 1 MB de eventos no mês?
  - Por que o timestamp é gravado com tamanho fixo e em UTC?
  - Por que `quantity` é um ponteiro em Go?
  - Como você somaria dinheiro em um sistema de cobrança de verdade?
