COMPOSE := docker compose --project-directory infra -f infra/docker-compose.yml
DB_USER ?= granthub
DB_NAME ?= granthub
STEP    ?= 1

.DEFAULT_GOAL := help

.PHONY: help
help:
	@echo make dev              - baza, migratsiya va server birga
	@echo make up               - bazani yoqish
	@echo make down             - bazani toxtatish, malumot saqlanadi
	@echo make ps               - konteyner holati
	@echo make logs             - baza loglari
	@echo make db               - psql ochish
	@echo make run              - api serverni yurgizish
	@echo make migrate-up       - migratsiyalarni qollash
	@echo make migrate-down     - bitta qaytarish, STEP=2 bilan ikkita
	@echo make migrate-version  - joriy versiya
	@echo make migrate-create   - yangi migratsiya, NAME=create_users
	@echo make check            - fmt, vet, test, build
	@echo make tidy             - go.mod ni tozalash
	@echo make swagger          - swagger hujjatini yangilash
	@echo make swagger-install  - swag ni ornatish, bir marta

# --- Hammasi birga ---

.PHONY: dev air-install
dev: swagger up migrate-up
	cd api && air

air-install:
	go install github.com/air-verse/air@v1.68.0


.PHONY: swagger swagger-install
swagger:
	cd api && swag init -g cmd/server/main.go -o docs --parseInternal

swagger-install:
	go install github.com/swaggo/swag/cmd/swag@v1.16.6

# --- Infra ---

.PHONY: up down ps logs db
up:
	$(COMPOSE) up -d --wait

down:
	$(COMPOSE) down

ps:
	$(COMPOSE) ps

logs:
	$(COMPOSE) logs -f

db:
	$(COMPOSE) exec postgres psql -U $(DB_USER) -d $(DB_NAME)

# --- API ---

.PHONY: run fmt vet test build check tidy
run:
	cd api && go run ./cmd/server

fmt:
	cd api && go fmt ./...

vet:
	cd api && go vet ./...

test:
	cd api && go test ./...

build:
	cd api && go build ./...

check: fmt vet test build

tidy:
	cd api && go mod tidy

# --- Migratsiya ---

.PHONY: migrate-up migrate-down migrate-version migrate-create
migrate-up:
	cd api && go run ./cmd/migrate up

migrate-down:
	cd api && go run ./cmd/migrate down $(STEP)

migrate-version:
	cd api && go run ./cmd/migrate version

migrate-create:
	$(if $(NAME),,$(error NAME kerak: make migrate-create NAME=create_users))
	cd api && go run github.com/golang-migrate/migrate/v4/cmd/migrate create -ext sql -dir migrations -seq $(NAME)
