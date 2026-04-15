BINARY := flowra
PKG := ./...

.PHONY: build test vet fmt lint run tidy clean

build: ## Build the flowra binary
	go build -o $(BINARY) .

test: ## Run tests
	go test $(PKG)

vet: ## Run go vet
	go vet $(PKG)

fmt: ## Format the code
	gofmt -s -w .

tidy: ## Sync go.mod / go.sum
	go mod tidy

run: build ## Build, then run the hello example
	./$(BINARY) run examples/hello.yaml

clean: ## Remove build artifacts
	rm -f $(BINARY) $(BINARY).exe
	rm -rf dist
