.PHONY: build run lint fmt

build:
	go build ./...

run:
	go run ./cmd/main.go

lint:
	golangci-lint run ./...

fmt:
	gofmt -w $$(go list -f '{{.Dir}}' ./...)
