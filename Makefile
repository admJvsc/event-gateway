APP_NAME := event_gateway
IMAGE_TAG ?= dev-local
.PHONY: test linkt run docker-build compose-up compose-down
test:
	go test -race -cover ./...
lint:
	gofmt -l .
	go vet ./...
run:
	go run ./cmd/gateway
docker-build:
	docker build -f deploy/docker/Dockerfile -t $(APP_NAME):$(IMAGE_TAG) .
compose-up:
	docker compose up --build -d
compose-down:
	docker compose down -v 