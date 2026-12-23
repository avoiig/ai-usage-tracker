# ATE = última fase já implementada (0 a 5). Aumente ao terminar cada fase:
# `make it` roda todas até ela, então uma fase nova não quebra as antigas sem você ver.
ATE ?= 5

.PHONY: up down logs seed unit it it-fase test

up: ## sobe tudo e espera ficar saudável
	docker compose up --build -d --wait

down:
	docker compose down

logs:
	docker compose logs -f api

seed:
	./scripts/seed.sh

unit: ## testes unitários (não precisam do Docker)
	cd api && go test ./...
	cd frontend && npx ng test --watch=false

it: ## suíte integrada, da fase 0 até ATE (precisa do `make up`)
	cd api && go test -tags=integration -count=1 -v -run '^TestF[0-$(ATE)]_' ./test/integration

it-fase: ## só uma fase: make it-fase F=2
	cd api && go test -tags=integration -count=1 -v -run '^TestF$(F)_' ./test/integration

test: unit it
