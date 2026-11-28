.PHONY: test build db migrate serve image

test:
	cd go && go vet ./... && go test ./...

build:
	cd go && go build -o ../plugin/bin/line-item ./cmd/line-item

DATABASE_URL ?= postgres://lineitem:lineitem@localhost:5433/lineitem?sslmode=disable
export DATABASE_URL

db:
	docker compose -f infra/docker-compose.yml up -d db

migrate:
	cd go && go run ./cmd/line-item-server migrate

serve:
	cd go && go run ./cmd/line-item-server serve

image:
	docker build -f infra/server.Dockerfile -t line-item-server .
