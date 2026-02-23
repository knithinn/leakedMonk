BINARY     := leakedMonk
MODULE     := github.com/yourusername/leakedMonk
CMD        := ./cmd/leakedMonk
GOFLAGS    := -trimpath

.PHONY: all build clean test lint tidy

all: build

build:
	go build $(GOFLAGS) -o $(BINARY) $(CMD)

install:
	go install $(GOFLAGS) $(CMD)@latest

test:
	go test ./... -v -count=1 -timeout 60s

lint:
	golangci-lint run ./...

tidy:
	go mod tidy

clean:
	rm -f $(BINARY)

# Quick scan example (requires GITHUB_TOKEN to be set)
scan:
	GITHUB_TOKEN="$(GITHUB_TOKEN)" ./$(BINARY) --verbose
