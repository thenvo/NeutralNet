.PHONY: test fmt vet run

test:
	go test ./...

fmt:
	gofmt -w ./cmd ./core

vet:
	go vet ./...

run:
	go run ./cmd/neutralnet
