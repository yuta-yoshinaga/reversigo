# Contract between the page and the server

Reversi exists in several languages: reversigo (Go), [reversiphp](https://github.com/yuta-yoshinaga/reversiphp), [reversiruby](https://github.com/yuta-yoshinaga/reversiruby) and [ReversiPython](https://github.com/yuta-yoshinaga/ReversiPython). Their pages come from one original. This document is the single description of what the page and the server say to each other. When the code of reversigo changes the contract, change this document in the same pull request.

The code is not shared. The other versions keep their own pages, which speak the older form described in [Other versions](#other-versions).

## Request

The page sends every command as a form with `POST /FrontController`. The field `func` names the command.

| `func` | Other fields | Effect |
|---|---|---|
| `setSetting` | `para` | Starts a new game with these settings |
| `resume` | `para` | Draws the current game if it is unfinished and its settings match, and otherwise acts like `setSetting` |
| `reset` | | Starts a new game with the settings of the current one |
| `reversiPlay` | `y`, `x` | Places a stone; against the CPU, the reply includes the CPU's moves |
| `undo` | | Takes back the last move, or against the CPU the player's last move and the answers to it. After the end it only draws the game |
| `redraw` | | Draws the current game again, with the result if it has ended |

`y` is the row and `x` the column. Both start at 0 in the upper left corner.

`resume` compares `Mode`, `Type`, `Player`, `Assist`, `GameSpd`, `EndAnim` and `MasuCnt`.

### Settings

`para` is a JSON object in a string. A missing field takes its default. Except for the colors, all values are numbers.

| Field | Values |
|---|---|
| `Mode` | 0 against the CPU, 1 two players |
| `Type` | CPU level: 0 weak, 1 normal, 2 strong |
| `Player` | Color of the player against the CPU: 1 black, 2 white |
| `Assist` | 1 marks the legal squares, 0 does not |
| `GameSpd` | 0 fast, 1 normal, 2 slow. The server derives `PlayCpuInterVal` and `PlayDrawInterVal` from it |
| `EndAnim` | 1 sorts the stones after the end, 0 does not |
| `MasuCnt` | Squares per side, 6 to 20. The page offers even numbers up to 16 |
| `EndDrawInterVal`, `EndInterVal` | Delays of the end animation in milliseconds |
| `PlayerColor1`, `PlayerColor2`, `BackGroundColor`, `BorderColor` | Colors, at most 64 bytes each. Only the page uses them |

The page also sends `MasuCntMenu` (the position of `MasuCnt` in its menu) and `Theme`. They do not affect the game.

## Reply

```json
{"Auth": "[SUCCESS]", "Callbacks": {"Funcs": [
  {"Function": "Wait", "Param1": "500", "Param2": "", "Param3": "", "Param4": "", "Param5": ""}
]}}
```

`Funcs` is a list of events that the page carries out in order. All parameters are strings, and unused ones are empty.

| `Function` | Parameters | Meaning |
|---|---|---|
| `DrawSingle` | y, x, stone, mark, count | Draws one square. Stone: 0 none, 1 black, 2 white. Mark: 0 none, 1 legal, 2 legal and turns the most stones. Count: how many stones a move there turns |
| `Wait` | milliseconds | Delays all events after it. Delays add up |
| `CurColMsg` | text | Whose turn it is |
| `CurStsMsg` | text | The score |
| `ViewMsgDlg` | title, text | A message for the player |
| `LastMove` | y, x | The square of the last move, or -1, -1 when there is none |
| `Moves` | moves, undo | All moves, such as `1e3 2f3`: color, column letter, row from 1. A leading `…` means that earlier moves are unknown. Undo is `1` when `undo` can take back a move, and otherwise empty |
| `GameResult` | winner, player, level | The end of the game. Winner: 0 draw, 1 black, 2 white. Player and level are the `Player` and `Type` settings, or both 0 when the game does not count for the record |

Pages stay open while a new server is deployed. Therefore the reply only grows: the page ignores a `Function` it does not know, and existing events keep their meaning.

### Status codes

| Status | Cause | Page |
|---|---|---|
| 200 | The command was carried out. An illegal move is also 200, with a `ViewMsgDlg` | Carries out the events |
| 200, empty `Auth` and `Funcs` | Unknown command | Does nothing |
| 400, empty `Auth` and `Funcs` | `para` is not valid. The game is unchanged | Shows a connection error |
| 409, empty `Auth` and `Funcs` | `reset`, `redraw`, `undo` or `reversiPlay` for a game the server no longer has | Tells the player and sends `setSetting` |
| 403 | The request came from another site | Shows a connection error |
| 404 | Not a `POST` | |

After a connection error the page does not know whether its move was played. It sends `redraw` before the next move.

The server keeps the game in the session, and also in a cookie that the page does not read. See [ADR-0002](adr/0002-game-cookie.md).

## Other versions

As of 2026-12-27, from the code of the `develop` branches:

| | reversigo | reversiphp | reversiruby | ReversiPython |
|---|---|---|---|---|
| URL | `/FrontController` | `scripts/Controller/index.php` | `/FrontController` | `/FrontController` |
| Commands | All six | `setSetting`, `reset`, `reversiPlay` | Same as PHP | Same as PHP |
| Events | All eight | `ViewMsgDlg`, `DrawSingle`, `CurColMsg`, `CurStsMsg`, `Wait` | Same as PHP | Same as PHP |
| Reply names | `Auth`, `Callbacks`, `Funcs`, `Function`, `Param1` | `auth`, `callbacks`, `funcs`, `func`, `param1` | Same as PHP | Same as PHP |
| `funcs` | List | List | Object with the keys `"0"`, `"1"`, … | Same as Ruby |
| Setting names | `Mode` | `mMode` | `mMode` | `mMode` |
| `para` | JSON string | Form fields such as `para[mMode]` | JSON string | JSON string |
| Unknown command | 200 with an empty list | 200 with plain text | 200 without events | 200 without events |

ReversiPython also requires Django's CSRF token in the header `X-CSRFToken`.

To run the page of reversigo on another version, these differences must be handled in the page or in that server, and the buttons for commands the server lacks must be hidden. The page also starts with `resume`, which the other servers do not know.
