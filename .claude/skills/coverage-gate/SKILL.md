---
name: coverage-gate
description: Measure Go statement coverage for changed in-scope internal packages and report which fall under 80%, before pushing. Use when finishing a change or checking whether coverage is sufficient.
allowed-tools: Read, Grep, Glob, Bash
argument-hint: "[base-ref]"
---

# Coverage Gate

Run coverage for changed Go packages under `internal/`, excluding `internal/infrastructure/` and `_test.go` files:

```bash
bash .claude/skills/coverage-gate/scripts/coverage-gate.sh          # vs develop
bash .claude/skills/coverage-gate/scripts/coverage-gate.sh master   # vs another base
```

Exit 0 means every changed in-scope package reached 80% statement coverage, or has no executable statements. Exit 1 means a package is below the threshold, its tests failed, or it has executable functions without a coverage result. Exit 2 means the base ref is missing or the tracked repository contains no in-scope Go files (a target configuration error).

## Scope

Only changed non-test Go files matching `^internal/.*\.go$`, except `^internal/infrastructure/`, are measured. This includes future subpackages below `internal/`. Go reports statement coverage, not branch coverage.

Changed files include differences from the base to `HEAD`, staged and unstaged changes, and untracked files. Deleted package directories are skipped. Each existing package is tested with `go test -cover`. A test command that exits nonzero fails the gate, even if its output contains a coverage percentage. If there is no percentage, the gate inspects the package's Go files: declarations-only packages are reported as `no statements` and pass, while packages with function declarations fail because executable code has no coverage result.
