---
name: coverage-gate
description: Measure Go statement coverage for changed model packages and report which fall under 80%, before pushing. Use when finishing a change or checking whether coverage is sufficient.
allowed-tools: Read, Grep, Glob, Bash
argument-hint: "[base-ref]"
---

# Coverage Gate

Run coverage for the changed Go package under `model/` before pushing:

```bash
bash .claude/skills/coverage-gate/scripts/coverage-gate.sh          # vs develop
bash .claude/skills/coverage-gate/scripts/coverage-gate.sh master   # vs another base
```

The default base is `develop`. An unknown base is an error (exit 2), never a passing empty diff. Exit 0 means every changed in-scope package reached 80% statement coverage; exit 1 means a package is below the threshold or its tests failed.

## Scope

Only changed non-test Go files matching `^model/.*\.go$` are measured. This includes future subpackages below `model/`. `main.go` (`package main`) is outside this gate. Go reports statement coverage, not branch coverage.

Changed files include differences from the base to `HEAD`, staged and unstaged changes, and untracked files. Each package is tested with `go test -cover`. A test command that exits nonzero is reported as `NO RESULT` and fails the gate, even if its output contains a coverage percentage.

A change with no in-scope files passes without running tests. This gate does not replace the package tests or CI.
