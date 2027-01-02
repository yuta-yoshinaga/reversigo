# Reversigo

## Overview

Reversigo is a small Go web application that implements Reversi. The Go module is `github.com/yuta-yoshinaga/reversigo` and declares Go 1.27. The server serves files from `public/` at `/` and handles game commands at `/FrontController`. Game state is stored in a server-side session. The default port is 80; set `PORT` to choose another port.

## Required tools

- Go 1.21 or later. It downloads the version on the `toolchain` line in `go.mod` automatically. CI uses the latest stable Go because Render always builds with it.
- golangci-lint v2.16.0, goimports, jq, and python3 for the repository hooks.

## Commands

```sh
go build ./...
go test ./...
go test ./internal/domain -run '^TestReversi1$'
(cd e2e && npm ci && npx playwright install chromium webkit && npm test)  # Browser tests; run after editing public/
golangci-lint run ./...
goimports -local github.com/yuta-yoshinaga/reversigo -w <file.go>
for t in .claude/hooks/*.test.sh .agents/hooks/*.test.sh; do bash "$t" || echo "FAIL $t"; done  # Run after editing .claude/ or .agents/
bash scripts/shared-hooks.sh check  # Compare the shared hooks with their source
PORT=8080 go run ./cmd/server
```

## Architecture

- Dependencies point inward: `internal/infrastructure` -> `internal/adapter` -> `internal/usecase` -> `internal/domain`. `internal/architecture_test.go` checks this rule.
- `internal/domain/` contains Reversi rules, settings, turn progression, and rendering events.
- `internal/usecase/` coordinates game commands; `internal/usecase/presenter/` defines its output contract.
- `internal/adapter/controller/` parses form commands and `internal/adapter/presenter/` converts events to the existing JSON response.
- `internal/infrastructure/web/` wires the mux, serves `public/`, and persists Gorilla filesystem sessions with gob. `cmd/server/main.go` starts the server.
- [docs/page-server-contract.md](docs/page-server-contract.md) defines the commands, settings, and reply events. Update it in the same change as the code.
- See [docs/architecture.md](docs/architecture.md) and [docs/adr/](docs/adr/README.md) for the full layout, request flow, and decision record. Check the ADRs and get the plan approved before changing the architecture.

## Testing

Run `go test ./...`. Tests must be deterministic: directly arrange board states with confirmed helpers such as `SetMasuStsForcibly` rather than relying on random outcomes. Coverage must be at least 80% statement coverage for all packages under `internal/` except `internal/infrastructure/`; Go coverage measures statements, not branch coverage.

Browser tests are in `e2e/` (Playwright) and run in Chromium and WebKit, the engine of Safari. Set `PAGE_ROOT` to another version's folder containing `public/` and `PAGE_STORAGE` to its storage name to run the tests against that page. WebKit needs system libraries: install them with `sudo npx playwright install-deps webkit`, or run only Chromium with `npm test -- --project=chromium` and leave WebKit to CI. Each test starts its own server, so tests can restart it. Play through the helpers of `game` in `e2e/fixtures.js`: they wait until the page has drawn the last reply, because it ignores moves before that. Wait for a condition, not a fixed time, and use a two-player game when the moves matter: the CPU moves at random.

## Self-review checklist

1. Run `go build ./...` and `go test ./...`.
2. Run `golangci-lint run ./...`.
3. Format changed Go files with repository-local `goimports`.
4. Check in-scope `internal/` package statement coverage against the 80% target.
5. Review the diff for dead code and confirm new exported symbols have useful GoDoc comments. The linter only checks that they exist and start with the name.

## Git workflow

- `develop` is the default branch and the target for pull requests.
- Render deploys production, the service `reversigo`, automatically from `master` when a commit changes a file of the site; no site runs `develop`. The list of the site's paths is in `scripts/verify-deploy.sh` and in the build filter of the Render service: when the build needs a new path, add it in both places, or a change to it is never deployed. A deploy ends the server sessions, and unfinished games continue from their cookie. `scripts/verify-deploy.sh <url> <sha>` checks that a site really runs the files of a commit, and `scripts/land.sh` merges a release and checks it in one step; Render's own status is not proof.
- The Render service uses `/` as the health check: a new version takes over only after it answers there. `render services update` removes the build filter when the command does not name it, so always pass `--health-check-path /` and every `--build-filter-path` together, and compare the settings before and after.
- A push to `develop` also publishes the Go documentation at https://yuta-yoshinaga.github.io/reversigo/ (`.github/workflows/godoc.yml`).
- A push to `master` deploys production and creates a tag and GitHub Release.
- Renovate (`renovate.json`) opens the dependency updates every Monday, and Dependabot only the security fixes. A person merges both. No check on a pull request tries the "release actions" group.
- PR merge and push require an explicit instruction from the user in that session. Merging to `master` deploys production and creates a Release, so confirm that separately.

## Shared hooks

The files in `.claude/hooks/shared-hooks.manifest` are exact copies from repo-standards, at the commit in `scripts/shared-hooks.conf`. CI fails when a copy differs. Change them in repo-standards, then run `bash scripts/shared-hooks.sh sync <SHA>` here with a commit of its `main` and read the diff. Checks that only this repository needs go into a hook of their own, such as `go-format-guard.sh`. See [shared-hooks.md](https://github.com/yuta-yoshinaga/repo-standards/blob/main/docs/shared-hooks.md).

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
