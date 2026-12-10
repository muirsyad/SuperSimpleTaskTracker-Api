APP       := rest
PORT      ?= 8080
BASE_URL  := http://localhost:$(PORT)


.PHONY: help run build test up down logs get clean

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

down: ## Stop and remove the docker compose stack
	docker compose down

logs: ## Follow docker compose logs
	docker compose logs -f

get: ## Send a simple GET request to /hello
	curl -i $(BASE_URL)/hello

clean: ## Remove build output
	rm -rf bin
