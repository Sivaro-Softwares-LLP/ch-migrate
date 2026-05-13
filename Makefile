.PHONY: build test clean

build:
	go build -o bin/ch-migrate ./cmd/ch-migrate

test:
	go test ./...

clean:
	rm -rf bin/

lint:
	golangci-lint run