.PHONY: test build

test:
	cd go && go vet ./... && go test ./...

build:
	cd go && go build -o ../plugin/bin/line-item ./cmd/line-item
