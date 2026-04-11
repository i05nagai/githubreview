.PHONY: build test lint clean install

BIN := githubreview
GOFLAGS := -trimpath

build:
	go build $(GOFLAGS) -o $(BIN) .

install:
	go mod download

test:
	go test ./...

lint:
	go vet ./...

clean:
	rm -f $(BIN)
