.PHONY: run build test migrate-up migrate-down seed docker-up docker-down tidy

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -v -race

tidy:
	go mod tidy

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

seed:
	go run ./scripts/seed.go

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down