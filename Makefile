build:
	go build

test:
	go test ./...

test-pkg:
	go test ./$(PKG)/...

mod:
	go mod tidy
	go mod vendor
