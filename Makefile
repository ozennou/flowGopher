run:
	@go run cmd/server/main.go

build:
	@go build -o bin/flow cmd/server/main.go

test:
	@go test ./...