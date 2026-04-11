.PHONY: build test test-race lint vet clean install

BIN     := githubreview
GOFLAGS := -trimpath

build:
	go build $(GOFLAGS) -o $(BIN) .

install:
	go install $(GOFLAGS) .

deps:
	go mod download

test:
	go test ./...

test-race:
	go test -race -count=1 ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

clean:
	rm -f $(BIN)
