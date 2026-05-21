.PHONY: build install test clean

BIN := gloss
CMD := ./cmd/gloss

# Default: build a local binary for quick testing
build:
	go build -o $(BIN) $(CMD)

# Install to ~/go/bin — makes `gloss` available anywhere in your PATH
install:
	go install $(CMD)
	@echo "installed: $$(which gloss)"

# Run tests
test:
	go test ./...

# Remove local binary
clean:
	rm -f $(BIN)
