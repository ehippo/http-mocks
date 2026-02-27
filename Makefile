IMAGE ?= yourregistry/httpmock
TAG   ?= latest

.PHONY: build run test docker-build docker-push k8s-apply

## Build binary locally (requires CGO / sqlite libs)
build:
	CGO_ENABLED=1 go build -o bin/httpmock ./cmd/server

## Run locally (creates ./data dir for sqlite)
run:
	mkdir -p ./data
	DB_PATH=./data/mocks.db ADDR=:8080 go run ./cmd/server

## Run tests
test:
	go test ./...

## Build Docker image
docker-build:
	docker build -t $(IMAGE):$(TAG) .

## Push Docker image
docker-push:
	docker push $(IMAGE):$(TAG)

## Apply k8s manifests (namespace must exist or be created first)
k8s-apply:
	kubectl apply -f k8s/httpmock.yaml

## Delete k8s resources
k8s-delete:
	kubectl delete -f k8s/httpmock.yaml
