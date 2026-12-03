APP_NAME := eva-api-go
CMD_PATH := ./cmd/api

.PHONY: run build test tidy fmt vet clean

run:
	go run $(CMD_PATH)

build:
	go build -o bin/$(APP_NAME) $(CMD_PATH)

test:
	go test -v ./...

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

clean:
	rm -rf bin/
