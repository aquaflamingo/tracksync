BINARY=tracksync

.PHONY: build test vet fmt clean all

build:
	go build -o $(BINARY) .

test:
	go test -v ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

clean:
	rm -f $(BINARY)

all: fmt vet test build
