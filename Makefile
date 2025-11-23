.PHONY: build run dev clean

# Build the custom PocketBase binary
build:
	go build -o pocketbase-ub .

# Run the custom PocketBase server
run: build
	./pocketbase-ub serve

# Development mode with auto-reload (requires air: go install github.com/air-verse/air@latest)
dev:
	air

# Clean build artifacts
clean:
	rm -f pocketbase-ub
	rm -rf pb_data

# Install dependencies
deps:
	go mod download
	go mod tidy
