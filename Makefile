.PHONY: fmt vet test race build check clean

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./...

race:
	go test -race ./...

build:
	mkdir -p bin
	go build -o bin/birdproxy ./cmd/birdproxy

check: fmt vet test race build

clean:
	rm -rf bin coverage.out coverage.html
