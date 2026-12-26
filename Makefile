.PHONY: build run test lint coverage hooks-test

build:
	go build -o app ./cmd/server

run:
	PORT=8080 go run ./cmd/server

test:
	go test ./...

lint:
	golangci-lint run ./...

coverage:
	bash .claude/skills/coverage-gate/scripts/coverage-gate.sh

hooks-test:
	@for t in .claude/hooks/*.test.sh; do bash "$$t" || exit $$?; done
