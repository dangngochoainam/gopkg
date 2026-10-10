build:
	go build ./...

test:
	go test ./...

test-pkg:
	go test ./$(PKG)/...

mod:
	go mod tidy
	go mod vendor

# golangci-lint pin theo version, chạy qua `go run` nên không cài gì lên máy.
# Config ở .golangci.yml; chỉ lỗi mới so với origin/master mới làm fail.
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0

fmt:
	$(GOLANGCI_LINT) fmt ./...

lint:
	$(GOLANGCI_LINT) run ./...

verify: lint build
