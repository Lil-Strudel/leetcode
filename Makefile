install:
	go build -ldflags "-X main.installedRoot=$(CURDIR)" -o $(HOME)/.local/bin/lc .

test:
	go test ./...

.PHONY: install test
