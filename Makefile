build:
	go build -o lc .

test:
	go test ./...

.PHONY: build test
