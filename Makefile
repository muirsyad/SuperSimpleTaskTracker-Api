APP       := rest
PORT      ?= 8080
BASE_URL  := http://localhost:$(PORT)

GOOSE      ?= $(or $(shell command -v goose 2>/dev/null),$(HOME)/go/bin/goose)
MIGRATIONS := db/migrations
DB_URL     ?= postgres://rest:rest@localhost:5432/rest?sslmode=disable


.PHONY: help run build test up down logs get clean migrate-up migrate-down migrate-status migrate-create seed

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

run: ## Run the server locally with go run
	PORT=$(PORT) go run .

build: ## Build the binary into ./bin
	go build -o bin/$(APP) .

test: ## Run Go tests
	go test ./...

up: ## Start the stack with docker compose (build + detached)
	docker compose up -d --build

up-log: ## Start the stack with docker compose and follow logs
	docker compose up --build

down: ## Stop and remove the docker compose stack
	docker compose down
	
down-v: ## Stop and remove the docker compose stack
	docker compose down -v

restart: ## Stop and remove the docker compose stack
	docker compose restart

logs: ## Follow docker compose logs
	docker compose logs -f

get: ## Send a simple GET request to /hello
	curl -i $(BASE_URL)/hello

clean: ## Remove build output
	rm -rf bin
db-ssh: ## ssh db , its for local check only
	docker exec -it rest-db psql -U rest -d rest
migrate-up: ## Apply all pending database migrations
	$(GOOSE) -dir $(MIGRATIONS) postgres "$(DB_URL)" up

migrate-down: ## Roll back the last database migration
	$(GOOSE) -dir $(MIGRATIONS) postgres "$(DB_URL)" down

migrate-status: ## Show which database migrations have been applied
	$(GOOSE) -dir $(MIGRATIONS) postgres "$(DB_URL)" status

migrate-create: ## Create a new migration: make migrate-create NAME=add_something
	$(GOOSE) -dir $(MIGRATIONS) create $(NAME) sql

seed: ## Insert seed data (superadmin role and user); run after migrate-up
	docker compose exec -T db psql -U rest -d rest -v ON_ERROR_STOP=1 < db/seeds/001_roles_users.sql
