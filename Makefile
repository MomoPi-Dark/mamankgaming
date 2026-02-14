APP_NAME=server
POSTGRES_URL=postgres://appuser:Pg_9Xv!3kLm@localhost:5432/mamank?sslmode=disable

.PHONY: run build test

run:
	go run ./cmd/server

build:
	go build -o bin/$(APP_NAME) ./cmd/server

test:
	go test ./...

dev:
	go run github.com/air-verse/air -c ./pkg/configs/.air.toml

deps: ## Download dependencies
	@go mod download
	@go mod tidy

migrate-up:  ## Apply database migrations
	@docker run --rm --network host \
		-v "$(PWD)/db:/db" \
		-e DATABASE_URL=$(POSTGRES_URL) \
		amacneil/dbmate:latest up

migrate-down: ## Rollback database migrations
	@docker run --rm --network host \
		-v "$(PWD)/db:/db" \
		-e DATABASE_URL=$(POSTGRES_URL) \
		amacneil/dbmate:latest down

migrate-create: ## Create a new migration (usage: make migrate-create NAME=your_migration_name)
	@read -p "migration name (do not use space): " NAME; \
	docker run --rm \
		-v "$(PWD)/db:/db" \
		amacneil/dbmate:latest new $$NAME

migrate-status:
	@docker run --rm --network host \
		-v "$(PWD)/db:/db" \
		-e DATABASE_URL=$(POSTGRES_URL) \
		amacneil/dbmate:latest status