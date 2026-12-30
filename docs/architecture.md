# Architecture

The application uses Clean Architecture. Dependencies point inward: `infrastructure` -> `adapter` -> `usecase` -> `domain`.

```text
cmd/server/                         # Process entrypoint
internal/
  domain/                           # Reversi rules, settings, play state, events
    interfaces/ReversiGame.go      # Game contract used by the interactor
  usecase/                          # Reversi interactor
    presenter/ReversiPresenter.go  # Output contract
  adapter/
    controller/                     # HTTP form parsing and command routing
    presenter/                      # Event-to-JSON conversion
  infrastructure/
    web/                            # HTTP mux, static files, session storage
public/                             # Browser assets served at /
```

The package dependency rule is checked by `internal/architecture_test.go`.

## Data flow

The adapter controller handles `/FrontController`: it opens the session through `ReversiSessionProvider`, gets the game through `ReversiSession`, parses the form, and dispatches `setSetting`, `resume`, `reset`, `redraw`, `reversiPlay`, or an unknown command to the interactor. The interactor applies the operation to the domain game and asks the presenter to transform recorded domain events into the existing JSON response. The controller then saves through `ReversiSession` and writes the response. `infrastructure/web` implements the session interfaces with Gorilla filesystem sessions and gob.

Setting input is validated in the domain before it is applied. Invalid setting input returns HTTP 400 and leaves the current game unchanged.

`public/index.html` holds only the document head, the scripts, and a call of `Reversi.start(element, options)`. The script creates the rest of the page from `public/js/markup.js`. The options name what differs between sites and servers. They are listed in the contract below, and [ADR-0004](adr/0004-shared-page.md) explains why they exist.

The commands, settings, events, and status codes are defined in the [contract between the page and the server](page-server-contract.md).

For a browser asset request, the web server serves the corresponding file from `public/`. The URLs `/`, `/js/...`, and `/FrontController` stay unchanged. Browsers check with the server before they use a stored file, so that a page never mixes files of two deploys. Pages stay open across a deploy, so the reply format only grows: the page ignores event kinds it does not know.

`GET /version` returns the commit the running binary was built from, or `unknown` when it was built without git (as in the Docker image). `.github/workflows/verify-deploy.yml` compares production with `master` after every push there and once a day. Render deploys only when a file of the site changes, so the site may run an older commit; the check then compares the site files of both commits.

## Layer responsibilities

- **Domain** owns the board, settings, turn progression, and game rules. `ReversiPlay` records rendering instructions as events; it does not serialize the HTTP response.
- **Use case** coordinates `SetSetting`, `Resume`, `Reset`, `Redraw`, `Play`, and `Unknown` operations through `ReversiInteractorIF`. Its methods return strings as in the reference implementation. The game contract lives in `internal/domain/interfaces`; the presenter contract lives in this layer.
- **Adapter** translates web form fields into use case commands and translates domain events into the current JSON shape.
- **Infrastructure** wires the mux, serves `public/`, chooses the port, and stores sessions using Gorilla filesystem sessions and gob.
- **Entry point** in `cmd/server/main.go` starts the server.

## One play request

1. The browser posts a command and its fields to `/FrontController`.
   The web server answers other methods with 404 and requests sent from other sites with 403, before a session is opened.
2. The controller calls `ReversiSessionProvider.Open` and obtains the game through the returned `ReversiSession`.
3. The controller calls `ParseForm`, parses the command fields, and invokes the matching interactor operation.
4. The domain advances the game and records rendering events; the presenter maps those events to the current JSON response.
5. The controller calls `ReversiSession.Save`, sets the response content type, and writes the JSON response.

## Session and static files

`infrastructure/web` implements `ReversiSessionProvider` and `ReversiSession` using Gorilla filesystem sessions and gob. It stores session files in a dedicated directory (by default `reversigo-sessions` under the operating system temporary directory). Sessions idle for 24 hours are removed by a cleanup pass every hour; sessions are also lost when the server restarts. So that a game survives this, every reply also stores the unfinished game in the `reversi-game` cookie, and the server restores it from there when it has no stored game (see [ADR-0002](adr/0002-game-cookie.md)). On load the page sends `resume`, which draws the current game if it is unfinished and matches the settings on screen, and otherwise starts a new one. When a request carries a session cookie but its game is gone and cannot be restored, `reset`, `redraw`, `undo`, and `reversiPlay` return HTTP 409 with no events and change nothing. The page then tells the player and sends `setSetting`, which starts a new game with the settings on screen. When a reply to a move is lost, the page sends `redraw` before the next move, because the server may have played it. For an ended game, `redraw` sends the result again. `undo` replays the game from the start without its last move, or, against the CPU, without the player's last move and the answers to it. It does nothing after the end. A game with an undo is not counted: its `GameResult` has no player. The page counts the results of games against the CPU in `localStorage`, once per game. A game is not counted when its last reply is lost and the player reloads before the page has connected again. The session is server-side; the browser keeps the session cookie and the game cookie. The web mux serves `public/` from the repository working directory. Run the built binary from the repository root so this relative asset directory resolves.

## Known differences from the reference project

- Display text remains in the domain.
- The presenter returns the rendering event sequence, not a snapshot of the final state.
- This project does not add CUI, React, Workers, OpenAPI, i18n, a registry, testify mocks, or a `test` build tag.
