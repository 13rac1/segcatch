.PHONY: all build test clean install help

# Default target
all: build test

# Build segcatch
build:
	@echo "Building segcatch..."
	go build -o segcatch

# Build the segfault example
build-example:
	@echo "Building segfault_example..."
	cd examples && g++ -o segfault_example segfault_example.cpp

# Run all tests
test:
	@echo "Running tests..."
	go test -v

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run only unit tests
test-unit:
	@echo "Running unit tests..."
	go test -v -run "Test(GetSignalDescription|RunProgram|FormatOutput|Separator)"

# Run only integration tests
test-integration:
	@echo "Running integration tests..."
	go test -v -run "TestSegfault|TestDebugger"

# Install segcatch to GOPATH/bin
install:
	@echo "Installing segcatch..."
	go install

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f segcatch
	rm -f coverage.out
	rm -f coverage.html
	rm -f examples/segfault_example
	rm -f segfault_example_test
	@echo "Clean complete"

# Run the segfault example with segcatch (for demonstration)
demo: build build-example
	@echo "Running segfault_example with segcatch..."
	@echo ""
	./segcatch ./examples/segfault_example || true

# Run the segfault example with segcatch in debug mode
demo-debug: build build-example
	@echo "Running segfault_example with segcatch --debug..."
	@echo ""
	./segcatch --debug ./examples/segfault_example || true

# Format Go code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run Go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Run all quality checks
check: fmt vet test

# Show help
help:
	@echo "Available targets:"
	@echo "  make all            - Build and test (default)"
	@echo "  make build          - Build segcatch"
	@echo "  make build-example  - Build segfault_example"
	@echo "  make test           - Run all tests"
	@echo "  make test-coverage  - Run tests with coverage report"
	@echo "  make test-unit      - Run only unit tests"
	@echo "  make test-integration - Run only integration tests"
	@echo "  make install        - Install segcatch to GOPATH/bin"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make demo           - Run demo (segfault_example with segcatch)"
	@echo "  make demo-debug     - Run demo with debug mode"
	@echo "  make fmt            - Format Go code"
	@echo "  make vet            - Run go vet"
	@echo "  make check          - Run all quality checks (fmt, vet, test)"
	@echo "  make help           - Show this help message"
