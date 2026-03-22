.PHONY: help up down restart logs ps test testInfo test-integration cover fmt tidy lint seed smoke swagger

help:
	@echo "Available commands:"
	@echo "  make up       - build and start services in background"
	@echo "  make down     - stop services and remove volumes"
	@echo "  make restart  - restart all services"
	@echo "  make logs     - follow docker compose logs"
	@echo "  make ps       - show docker compose service status"
	@echo "  make test     - run unit tests"
	@echo "  make test-integration - run DB integration tests for HTTP flows"
	@echo "  make cover    - run tests with coverage summary"
	@echo "  make fmt      - format Go code"
	@echo "  make tidy     - tidy Go modules"
	@echo "  make lint     - run basic go vet"
	@echo "  make swagger  - generate Swagger docs from code annotations"
	@echo "  make seed     - seed DB with demo data"
	@echo "  make smoke    - quick HTTP smoke check for /_info"

up:
	docker compose up --build -d

down:
	docker compose down -v

restart: down up

logs:
	docker compose logs -f

ps:
	docker compose ps

test:
	go test ./...

testInfo:
	go test ./... -v

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.4 init -g main.go -d cmd/server,internal/transport/http/handler,internal/transport/http/dto -o docs --parseInternal

test-integration:
	@docker compose up -d postgres
	@POSTGRES_CONTAINER_ID=$$(docker compose ps -q postgres); \
	if [ -z "$$POSTGRES_CONTAINER_ID" ]; then \
		echo "postgres container is not running"; \
		exit 1; \
	fi; \
	DB_NAME=$$(docker compose exec -T postgres sh -c 'printf %s "$$POSTGRES_DB"'); \
	DB_USER=$$(docker compose exec -T postgres sh -c 'printf %s "$$POSTGRES_USER"'); \
	DB_PASSWORD=$$(docker compose exec -T postgres sh -c 'printf %s "$$POSTGRES_PASSWORD"'); \
	docker run --rm --network=container:$$POSTGRES_CONTAINER_ID \
		-v "$$PWD":/src -w /src \
		-e INTEGRATION_TEST_REQUIRED=1 \
		-e INTEGRATION_TEST_DB_HOST=127.0.0.1 \
		-e INTEGRATION_TEST_DB_PORT=5432 \
		-e INTEGRATION_TEST_DB_NAME=$$DB_NAME \
		-e INTEGRATION_TEST_DB_USER=$$DB_USER \
		-e INTEGRATION_TEST_DB_PASSWORD=$$DB_PASSWORD \
		-e INTEGRATION_TEST_DB_SSLMODE=$${DB_SSLMODE:-disable} \
		golang:1.24-alpine sh -c 'go test ./internal/transport/http/handler -run Integration -v'

cover:
	go test ./... -coverprofile=cover.out
	go tool cover -func=cover.out | tail -n 1

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './vendor/*')

tidy:
	go mod tidy

lint:
	go vet ./...

seed:
	@echo "Seeding PostgreSQL with demo data..."
	@docker compose up -d postgres
	@cat docker/seed.sql | docker compose exec -T postgres psql -v ON_ERROR_STOP=1 -U $${DB_USER:-room_booking} -d $${DB_NAME:-room_booking}
	@echo "Seed completed."

smoke:
	curl -fsS "http://localhost:$${APP_PORT:-8080}/_info" >/dev/null
	@echo "Smoke check passed on /_info"
