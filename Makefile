.PHONY: dev api worker infra migrate test seed

infra:
	docker compose up -d postgres redis minio

api:
	go run cmd/api/main.go

worker:
	go run cmd/worker/main.go

dev:
	make infra && sleep 3 && make migrate && make api

migrate:
	go run migrations/migrate.go

seed:
	go run scripts/seed.go

test:
	go test ./... -v

build:
	CGO_ENABLED=0 go build -o bin/api cmd/api/main.go
	CGO_ENABLED=0 go build -o bin/worker cmd/worker/main.go

clean:
	docker compose down -v
