.PHONY: all build test clean install help

# Default target
all: build test

# Build segcatch
build:
	@echo "Building segcatch..."
	cd segcatch && go build -o segcatch

# Build the segfault example
build-example:
	@echo "Building segfault_example..."
	g++ -o segfault_example segfault_example.cpp

# Run all tests
test:
	@echo "Running tests..."
	cd segcatch && go test -v

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	cd segcatch && go test -v -coverprofile=coverage.out
	cd segcatch && go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: segcatch/coverage.html"

# Run only unit tests
test-unit:
	@echo "Running unit tests..."
	cd segcatch && go test -v -run "Test(GetSignalDescription|RunProgram|FormatOutput|Separator)"

# Run only integration tests
test-integration:
	@echo "Running integration tests..."
	cd segcatch && go test -v -run "TestSegfault|TestDebugger"

# Install segcatch to GOPATH/bin
install: build
	@echo "Installing segcatch..."
	cd segcatch && go install

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f segcatch/segcatch
	rm -f segcatch/coverage.out
	rm -f segcatch/coverage.html
	rm -f segfault_example
	rm -f segfault_example_test
	@echo "Clean complete"

# Run the segfault example with segcatch (for demonstration)
demo: build build-example
	@echo "Running segfault_example with segcatch..."
	@echo ""
	cd segcatch && ./segcatch -- ../segfault_example || true

# Run the segfault example with segcatch in debug mode
demo-debug: build build-example
	@echo "Running segfault_example with segcatch --debug..."
	@echo ""
	cd segcatch && ./segcatch --debug -- ../segfault_example || true

# Format Go code
fmt:
	@echo "Formatting code..."
	cd segcatch && go fmt ./...

# Run Go vet
vet:
	@echo "Running go vet..."
	cd segcatch && go vet ./...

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
