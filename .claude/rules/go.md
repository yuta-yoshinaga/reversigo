---
globs: ["**/*.go"]
---
# Go Development Rules

- Format Go code with `goimports -local github.com/yuta-yoshinaga/reversigo -w <files>`.
- Run `golangci-lint run ./...` and resolve findings.
- Follow TDD: write a failing test, make it pass, then refactor.
- Run `go test ./...`; this module has no `test` build tag.
- Packages under `internal/` except `internal/infrastructure/` should have at least 80% statement coverage. Go's coverage measurement counts statements, not branches.
- Dependencies point inward: infrastructure -> adapter -> usecase -> domain.
- Keep tests deterministic. Construct board states directly with helpers such as `SetMasuStsForcibly`; verify each helper name in `internal/domain/Reversi.go` before using it. Do not rely on `rand`.
- Remove confirmed dead code when you encounter it.
