.PHONY: build clean docker

# Build binary
build:
	go build -o iplimit-blocker .

# Build for Linux (cross-compile)
build-linux:
	GOOS=linux GOARCH=amd64 go build -o iplimit-blocker-linux-amd64 .

# Clean
clean:
	rm -f iplimit-blocker iplimit-blocker-*

# Build Docker image
docker:
	docker build -t xray-iplimit-blocker .

# Run tests
test:
	go test ./...
