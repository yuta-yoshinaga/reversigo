# Reversigo

## Overview

Reversigo is a small Go web application that implements Reversi. The Go module is `github.com/yuta-yoshinaga/reversigo` and declares Go 1.23. The server serves files from `static/` at `/` and handles game commands at `/FrontController`. Game state is stored in a server-side session. The default port is 80; set `PORT` to choose another port.

## Required tools

- Go 1.26 or later for development and CI (the pinned tools need it). `go.mod` declares Go 1.23 as the language version.
- golangci-lint v2.15.0, goimports, jq, and python3 for the repository hooks.

## Commands

```sh
go build ./...
go test ./...
go test ./model -run '^TestReversi1$'
golangci-lint run ./...
goimports -local github.com/yuta-yoshinaga/reversigo -w <file.go>
for t in .claude/hooks/*.test.sh; do bash "$t" || echo "FAIL $t"; done  # Run after editing .claude/
PORT=8080 go run .
```

## Architecture

- `main.go` registers `/` with an `http.FileServer` rooted at `static/` and `/FrontController` with `frontController`.
- `frontController` loads or creates a Gorilla filesystem session, restores or initializes `model.ReversiPlay`, installs JSON callbacks and a play delegate, then handles `setSetting`, `reset`, and `reversiPlay` form commands. It saves the session and returns JSON.
- `model/` contains the Reversi rules, play flow, settings, callbacks, delegates, and model tests.
- `static/` contains the HTML, CSS, and JavaScript client.

## Testing

Run `go test ./...`. Tests must be deterministic: directly arrange board states with confirmed helpers such as `SetMasuStsForcibly` rather than relying on random outcomes. Model coverage should be at least 80% statement coverage; Go coverage measures statements, not branch coverage.

## Self-review checklist

1. Run `go build ./...` and `go test ./...`.
2. Run `golangci-lint run ./...`.
3. Format changed Go files with repository-local `goimports`.
4. Check model package statement coverage against the 80% target.
5. Review the diff for dead code and confirm new exported symbols have useful GoDoc comments.

## Git workflow

- `develop` is the default branch and the target for pull requests.
- A push to `master` creates a tag and GitHub Release.
- PR merge and push require an explicit instruction from the user in that session. Merging to `master` creates a Release, so confirm that separately.

## Commit message format

Use Conventional Commits: `<type>[optional scope]: <description>`. Use a lowercase, imperative description without a trailing period. Common types are `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, and `chore`. Mark breaking changes with `!` or a `BREAKING CHANGE:` footer.

## Core principles

- Find the root cause and keep changes focused.
- Add or update unit tests with implementation changes.
- Remove confirmed dead code encountered during a change.
- Keep tests deterministic and make failures easy to understand.

## Skill routing

Use these routes:

- Coverage analysis and coverage improvement: `coverage-gate` skill.
- Preparing and landing a pull request: `land-pr` skill. Verify the gate; merge only with an explicit instruction.
- Demonstrating that a test catches a regression: `mutation-proof` skill.
- Reviewing tests for assertions that pass without checking behavior: `vacuous-test-hunter` agent.

- Go-specific development rules: `.claude/rules/go.md`.
