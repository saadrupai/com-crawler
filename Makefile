.PHONY: build test vet run export

build:
	go build -o bin/crawler ./cmd/crawler

test:
	go test -race ./...

vet:
	go vet ./...

run: build
	./bin/crawler -n 250

export: build
	./bin/crawler -export-only
