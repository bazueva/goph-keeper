MIGRATIONS_DIR := migrations
DATABASE_DSN ?= postgres://postgres:postgres@localhost:5432/gophkeeper?sslmode=disable

export GOOSE_DRIVER := postgres
export GOOSE_DBSTRING = $(DATABASE_DSN)

.PHONY: install-goose migrate-up migrate-down migrate-status

# Установка инструмента миграций
install-goose:
	go install github.com/pressly/goose/v3/cmd/goose@latest

# Применение всех новых миграций
migrate-up:
	goose -dir $(MIGRATIONS_DIR) up

# Откат последней миграции
migrate-down:
	goose -dir $(MIGRATIONS_DIR) down

# Просмотр состояния миграций
migrate-status:
	goose -dir $(MIGRATIONS_DIR) status

# Запуск PostgreSQL
db-up:
	docker compose up -d --wait postgres

# Остановка PostgreSQL
db-down:
	docker compose stop postgres


.PHONY: proto

generate_proto:
	protoc \
		--go_out=. \
		--go_opt=paths=source_relative \
		--go-grpc_out=. \
		--go-grpc_opt=paths=source_relative \
		proto/*.proto

JET_DIR := internal/repository/generated

.PHONY: install-jet generate_models

# Установка генератора Go Jet
install-jet:
	go install github.com/go-jet/jet/v2/cmd/jet@latest

# Генерация моделей и описаний таблиц PostgreSQL
generate_models:
	jet -dsn="$(DATABASE_DSN)" \
    	-schema=public \
    	-path=./schema.gen \
		-ignore-tables=goose_db_version

generate_mocks:
	mockery --config .mockery.yml

.PHONY: coverage coverage-force

coverage: coverage.out
	@echo "Total coverage:"
	@go tool cover -func=coverage.out | tail -n 1
	@grep -Ev '/mocks/|/schema\.gen/|\.pb\.go:' coverage.out > coverage.filtered.out
	@echo "Coverage without generated code:"
	@go tool cover -func=coverage.filtered.out | tail -n 1

coverage.out: coverage-force
	go test ./... -count=1 -coverpkg=./... -covermode=atomic -coverprofile=$@

coverage-force: