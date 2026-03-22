.PHONY: help up down restart logs ps test testInfo cover fmt tidy lint seed smoke

help:
	@echo "Available commands:"
	@echo "  make up       - build and start services in background"
	@echo "  make down     - stop services and remove volumes"
	@echo "  make restart  - restart all services"
	@echo "  make logs     - follow docker compose logs"
	@echo "  make ps       - show docker compose service status"
	@echo "  make test     - run unit tests"
	@echo "  make cover    - run tests with coverage summary"
	@echo "  make fmt      - format Go code"
	@echo "  make tidy     - tidy Go modules"
	@echo "  make lint     - run basic go vet"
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
