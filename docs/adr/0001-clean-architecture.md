# ADR-0001: Clean Architecture and server entrypoint

## Status

Accepted

## Date

2026-12-26

## Context

The Reversi rules, web request handling, JSON rendering, and session persistence need clear boundaries while preserving the existing browser URLs and response format. The project also needs a dedicated executable entrypoint and a dependency direction that can be checked automatically.

## Decision

Use four layers with inward dependencies: `internal/infrastructure` -> `internal/adapter` -> `internal/usecase` -> `internal/domain`. Keep the domain game independent of HTTP and let `ReversiPlay` record rendering events. The adapter presenter converts those events to the existing JSON. Use Gorilla filesystem sessions with gob, serve browser files from `public/`, and start the server from `cmd/server/main.go`.

| Layer | File | Responsibility |
|---|---|---|
| Domain | `internal/domain/Reversi*.go` | Board, settings, turn progression; rendering events |
| Domain | `internal/domain/ReversiEvent.go` | Event type and kinds |
| Domain | `internal/domain/interfaces/ReversiGame.go` | Game interface used by the interactor |
| Use case | `internal/usecase/ReversiInteractor.go` | `ReversiInteractorIF` and implementation: SetSetting, Reset, Play, Unknown; string results |
| Use case | `internal/usecase/presenter/ReversiPresenter.go` | Presenter output interface |
| Adapter | `internal/adapter/controller/ReversiWebController.go` | Form parsing, command routing, session interface |
| Adapter | `internal/adapter/presenter/ReversiWebPresenter.go` | Event sequence to existing JSON |
| Infrastructure | `internal/infrastructure/web/ReversiWeb.go` | Mux, static serving, port |
| Infrastructure | `internal/infrastructure/web/ReversiSession.go` | Gorilla filesystem session and gob |
| Entry point | `cmd/server/main.go` | Start the server |

The alternative of retaining root `main.go` was rejected. It would avoid changing Render's build command, but leave two application entrypoints and make the intended server boundary unclear. A single `cmd/server` entrypoint gives the project one executable to build and run.

## Consequences

- Existing `/`, `/js/...`, and `/FrontController` URLs and response shapes remain stable.
- Domain behavior and event generation can be tested without HTTP or session infrastructure.
- Coverage applies to `internal/` packages except `internal/infrastructure/`; packages without executable statements have no numeric coverage target.
- Render's build command must be `go build -tags netgo -ldflags '-s -w' -o app ./cmd/server`; the start command remains `./app`. See the Git workflow section of `CLAUDE.md` for the branch each service deploys.
- The server must run from the repository root because `public/` is read relative to the working directory.
