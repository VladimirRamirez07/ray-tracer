BINARY := raytracer
PKG := ./...

.PHONY: all build run test vet fmt fmt-check clean

all: fmt-check vet test build

build:
	go build -o bin/$(BINARY) ./cmd/raytracer

run:
	go run ./cmd/raytracer

test:
	go test -race $(PKG)

vet:
	go vet $(PKG)

fmt:
	gofmt -w .

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "gofmt needed on:"; gofmt -l .; exit 1)

clean:
	rm -rf bin *.ppm *.png
