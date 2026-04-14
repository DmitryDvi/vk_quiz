.PHONY: dev down logs migrate migrate-down

COMPOSE = docker compose --env-file .env.local -f docker-compose-local.yml

dev:
	$(COMPOSE) up --build -d $(filter-out $@,$(MAKECMDGOALS))

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f $(filter-out $@,$(MAKECMDGOALS))

migrate:
	$(COMPOSE) run --rm -e GOOSE_COMMAND=up migrate

migrate-down:
	$(COMPOSE) run --rm -e GOOSE_COMMAND=down migrate

%:
	@:
