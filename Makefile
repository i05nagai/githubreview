BIN     := githubreview
GOFLAGS := -trimpath

REPOSITORY_DIR := $(shell git rev-parse --show-toplevel)

.PHONY: build
build:
	go build $(GOFLAGS) -o $(BIN) .

.PHONY: install
install:
	go install $(GOFLAGS) .

.PHONY: deps
deps:
	go mod download

.PHONY: test
test:
	go test ./...

.PHONY: test
test-race:
	go test -race -count=1 ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: lint
lint:
	golangci-lint run ./...

.PHONY: clean
clean:
	rm -f $(BIN)

.PHONY: cli-build
cli-build:
	go build $(GOFLAGS) -o $(BIN) $(REPOSITORY_DIR)/cmd
	chmod 755 $(BIN)