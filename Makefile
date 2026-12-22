.PHONY: test vet fmt build run docker-build clean

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

build:
	mkdir -p bin
	go build -trimpath -ldflags='-s -w' -o bin/ctxrunner ./cmd/ctxrunner

run:
	go run ./cmd/ctxrunner

docker-build:
	docker compose build runner-base manager

clean:
	rm -rf bin
