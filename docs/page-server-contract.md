# Contract between the page and the server

Reversi exists in several languages: reversigo (Go), [reversiphp](https://github.com/yuta-yoshinaga/reversiphp), [reversiruby](https://github.com/yuta-yoshinaga/reversiruby), [ReversiPython](https://github.com/yuta-yoshinaga/ReversiPython), [reversinodejs](https://github.com/yuta-yoshinaga/reversinodejs), [reversijava](https://github.com/yuta-yoshinaga/reversijava), [reversispring](https://github.com/yuta-yoshinaga/reversispring), [ReversiAspDotNetCore](https://github.com/yuta-yoshinaga/ReversiAspDotNetCore), [reversirust](https://github.com/yuta-yoshinaga/reversirust), [reversizig](https://github.com/yuta-yoshinaga/reversizig), [reversikotlin](https://github.com/yuta-yoshinaga/reversikotlin), [reversiswift](https://github.com/yuta-yoshinaga/reversiswift), [reversielixir](https://github.com/yuta-yoshinaga/reversielixir), [reversihaskell](https://github.com/yuta-yoshinaga/reversihaskell), [reversic](https://github.com/yuta-yoshinaga/reversic), [reversicplusplus](https://github.com/yuta-yoshinaga/reversicplusplus), [reversid](https://github.com/yuta-yoshinaga/reversid), [reversiobjectivec](https://github.com/yuta-yoshinaga/reversiobjectivec) and [reversicobol](https://github.com/yuta-yoshinaga/reversicobol). [reversi4colorjava](https://github.com/yuta-yoshinaga/reversi4colorjava) and [reversi4colorphp](https://github.com/yuta-yoshinaga/reversi4colorphp) play it with [four colors](#four-players). All of these pages come from one original. This document is the single description of what the page and the server say to each other. When the code of reversigo changes the contract, change this document in the same pull request.

The code is not shared. The other versions serve a copy of a release of this page. reversinodejs, reversirust, reversizig, reversikotlin, reversiswift, reversielixir, reversihaskell, reversic, reversicplusplus, reversid, reversiobjectivec and reversicobol speak the form described here, and the others speak an older form. See [Other versions](#other-versions).

## Request

The page sends every command as a form with `POST /FrontController`. The field `func` names the command.

| `func` | Other fields | Effect |
|---|---|---|
| `setSetting` | `para` | Starts a new game with these settings |
| `resume` | `para` | Draws the current game with these settings if it is unfinished and can continue with them, and otherwise acts like `setSetting` |
| `reset` | | Starts a new game with the settings of the current one |
| `reversiPlay` | `y`, `x` | Places a stone; against the CPU, the reply includes the CPU's moves |
| `undo` | | Takes back the last move, or against the CPU the player's last move and the answers to it. After the end it only draws the game |
| `redraw` | | Draws the current game again, with the result if it has ended |

`y` is the row and `x` the column. Both start at 0 in the upper left corner.

A game can continue if `Mode`, `Type`, `Player` and `MasuCnt` are the same. `resume` changes the other settings of the game, so the page also sends it when the player changes `Assist`, `GameSpd` or `EndAnim` during a game.

### Settings

`para` is a JSON object in a string. A missing field takes its default. Except for the colors, all values are numbers.

| Field | Values |
|---|---|
| `Mode` | 0 against the CPU, 1 two players |
| `Type` | CPU level: 0 weak, 1 normal, 3 fairly strong, 2 strong |
| `Player` | Color of the player against the CPU: 1 black, who moves first, 2 white |
| `Assist` | 1 marks the legal squares, 0 does not |
| `GameSpd` | 0 fast, 1 normal, 2 slow. The server derives `PlayCpuInterVal`, `PlayDrawInterVal` and `EndDrawInterVal` from it |
| `EndAnim` | 1 sorts the stones after the end, 0 does not |
| `MasuCnt` | Squares per side, 6 to 20. The page offers even numbers up to 16 |
| `EndDrawInterVal`, `EndInterVal` | Delays of the end animation in milliseconds, for each step and before the first. The page sends an `EndDrawInterVal` that keeps the animation equally short on every board |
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
| 400, empty `Auth` and `Funcs` | `para` is not valid. The game is unchanged. Some [other versions](#invalid-settings) accept it | Shows a connection error |
| 409, empty `Auth` and `Funcs` | `reset`, `redraw`, `undo` or `reversiPlay` for a game the server no longer has | Tells the player and sends `setSetting` |
| 403 | The request came from another site | Shows a connection error |
| 404 | Not a `POST` | |

After a connection error the page does not know whether its move was played. It sends `redraw` before the next move.

A game can be open in two tabs. If the `Moves` in the reply to a move do not continue the list of the page, another tab has played. The same is true if the stored settings name another opponent, color or board size. The page then takes the stored settings, sends `redraw` and tells the player. It does not count a result that arrives this way, because the other tab has counted it.

The server keeps the game in the session, and also in a cookie that the page does not read. See [ADR-0002](adr/0002-game-cookie.md).

## Other versions

As of 2027-01-02, from the code of the `develop` branches:

| | reversigo | reversiphp | reversiruby | ReversiPython | reversinodejs | reversijava | reversispring | ReversiAspDotNetCore | reversirust | reversizig | reversikotlin | reversiswift | reversielixir | reversihaskell | reversic | reversicplusplus | reversid | reversiobjectivec | reversicobol |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| URL | `/FrontController` | `scripts/Controller/index.php` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` | `/FrontController` |
| Commands | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six | All six |
| Events | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight | All eight |
| `resume` with another `Assist`, `GameSpd` or `EndAnim` | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game | Continues the game |
| Reply names | `Auth`, `Callbacks`, `Funcs`, `Function`, `Param1` | `auth`, `callbacks`, `funcs`, `func`, `param1` | Same as PHP | Same as PHP | Same as reversigo | Same as PHP | Same as PHP | Same as PHP | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo |
| `funcs` | List | List, missing without events | Object with the keys `"0"`, `"1"`, …, missing without events | Same object, empty without events | List | List, empty without events | List, empty without events | List, empty without events | List | List | List | List | List | List | List | List | List | List | List |
| Setting names | `Mode` | `mMode` | `mMode` | `mMode` | `Mode` | `mMode` | `mMode` | `mMode` | `Mode` | `Mode` | `Mode` | `Mode` | `Mode` | `Mode` | `Mode` | `Mode` | `Mode` | `Mode` | `Mode` |
| `para` | JSON string | Form fields such as `para[mMode]` | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string | JSON string |
| Unknown command | 200 with an empty list | 400 with plain text | 200 without events | 200 without events | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list | 200 with an empty list |
| Lost game: 409 for | `reversiPlay`, `reset`, `redraw`, `undo` | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo | Same as reversigo |

ReversiPython also requires Django's CSRF token in the header `X-CSRFToken`. reversiphp, reversiruby, reversinodejs, reversijava, reversispring, ReversiAspDotNetCore, reversirust, reversizig, reversikotlin, reversiswift, reversielixir, reversihaskell, reversic, reversicplusplus, reversid, reversiobjectivec and reversicobol answer a command from a page of another site with 403.

The two four-color versions are not in the table. See [Four players](#four-players).

### Invalid settings

The page never sends invalid settings, so these differences do not affect players:

| Version | Reply to a `para` with a value that is not valid |
|---|---|
| reversigo, reversiruby, ReversiPython, reversinodejs, reversijava, reversispring, reversirust, reversizig, reversikotlin, reversiswift, reversielixir, reversihaskell, reversic, reversicplusplus, reversid, reversiobjectivec, reversicobol, reversi4colorjava | 400, and the game is unchanged |
| ReversiAspDotNetCore | The same for the mode, the player, the board size and the colors. It does not check the range of `mType`, `mGameSpd`, `mAssist` and `mEndAnim`, and answers 200 |
| reversiphp, reversi4colorphp | 200. The default replaces each value that is not valid, and `setSetting` starts a new game, so the current one is lost |

### Using the page of reversigo

The page of reversigo can speak both forms. reversiruby, reversiphp and ReversiPython have used it since 2026-12-28, reversinodejs, reversijava and ReversiAspDotNetCore since 2026-12-29, reversispring, reversi4colorjava and reversi4colorphp since 2026-12-30, reversirust and reversizig since 2026-12-31, reversikotlin, reversiswift, reversielixir and reversihaskell since 2027-01-01, and reversic, reversicplusplus, reversid, reversiobjectivec and reversicobol since 2027-01-02. Each keeps a copy of a release, and its CI compares the copy with that release. Each also checks for a new release once a week and opens a pull request.

A server uses it by serving the files of `public/` unchanged, with their directories, and its own host page in place of `public/index.html`.

The host page loads these files in this order. The scripts come after the element that receives the page, or run after it was parsed:

| File | Purpose |
|---|---|
| `css/bootstrap.min.css` | Layout, dialogs and buttons |
| `css/jquery.minicolors.css` | Color fields; needs `css/jquery.minicolors.png` beside it |
| `css/style.css` | Board, messages and buttons |
| `js/jquery-4.1.0.min.js` | |
| `js/jQuery.stringify.js` | |
| `js/bootstrap.min.js` | Dialogs |
| `js/jquery.minicolors.min.js` | Color fields |
| `js/ReversiSetting.js` | Settings and their defaults |
| `js/markup.js` | The elements of the page |
| `js/func.js` | `Reversi.start` |

The page loads `css/theme/<Theme>/bootstrap.min.css` itself, and most of these themes load a font from Google. The host page also needs what `public/index.html` has in its `<head>`: `lang="ja"`, the `viewport` for phones, and `color-scheme`, without which Safari inverts the white stones in dark mode. The icons, `manifest.json` and the `og:` tags belong to the site, not to the page.

Before a site replaces its old page with this one, it must make browsers check the files: either put `Cache-Control: no-cache` into production first, and give the browsers of recent players time to receive it, or load them from new addresses, with a hash in the file names or the version behind them, such as `./js/func.js?v=v1.7.2`. Otherwise a browser may combine an old `func.js` with the new host page. The page then stays blank, even after a reload.

The check needs an `ETag` or `Last-Modified` that changes with the file. Some servers make the `ETag` from the size and the time of the file, and some builds give every file the same fixed time. Then a new file of the same size looks unchanged, and browsers keep the old one. reversijava had this problem and now puts the time of the build into its files.

Then it starts the page with options:

| Option | Default | Meaning |
|---|---|---|
| `players` | 2 | 4 for the [four-color game](#four-players) |
| `url` | `./FrontController` | Where commands are sent |
| `assets` | `./` | The directory that contains `css/theme/` |
| `storage` | `go` | The end of the `localStorage` names |
| `headers` | none | Headers for each command, such as a CSRF token |
| `para` | `json` | `json` sends the settings as a JSON string, `fields` as form fields |
| `dialect` | `current` | `legacy` uses the reply names and setting names of the older form, and accepts `funcs` as a list or an object |
| `features` | all, none with `legacy` | What the server knows, of `resume`, `redraw`, `undo`, `changeSettings`, `Moves`, `GameResult` and `Type3` |

For ReversiPython, for example:

```js
Reversi.start('#reversi', {
    assets: '/static/reversi/', storage: 'python', dialect: 'legacy',
    features: ['resume', 'redraw', 'undo', 'changeSettings', 'Moves', 'GameResult', 'Type3'],
    headers: { 'X-CSRFToken': token }
});
```

reversinodejs, reversirust, reversizig, reversikotlin, reversiswift, reversielixir, reversihaskell, reversic, reversicplusplus, reversid, reversiobjectivec and reversicobol speak the current form, so they need no `dialect`. They name every feature, which is also the default. For reversinodejs:

```js
Reversi.start('#reversi', {
    storage: 'nodejs',
    features: ['resume', 'redraw', 'undo', 'changeSettings', 'Moves', 'GameResult', 'Type3']
});
```

Without a feature the page does the following:

| Missing | Page |
|---|---|
| `resume` | Starts with `setSetting`, so a reload starts a new game |
| `redraw` | Starts a new game after a lost reply, and tells the player |
| `changeSettings`: `resume` changes `Assist`, `GameSpd` and `EndAnim` of the current game | Starts a new game when the player changes them, after a question |
| `redraw` or `Moves` | Does not notice that another tab has played |
| `undo` or `Moves` | Has no undo button |
| `Moves` | Has no move list |
| `Type3` | Does not offer the fairly strong CPU |
| `GameResult` | Keeps no record. With `legacy`, the message titled `ゲーム終了` still counts as the end of the game |

Without `Moves` and `GameResult` there is no record button. A server that does not send `LastMove` needs no option: the page then marks no square.

All of these servers answer with 409 when the game is lost, and the page starts a new one. A `legacy` server may also not report it, as the servers of the older form did before. The page therefore also takes the refusal of a square it shows as legal as a lost game. With the hints off it cannot notice this, and the player has to reset.

#### Four players

reversi4colorjava and reversi4colorphp play with four colors and start the page with `players: 4`. The first otherwise speaks the same form as reversijava, and the second the same as reversiphp, both with all commands, events and features. With four players, the numbers go on where this document names black and white: 3 is blue and 4 is red in `Player`, in the stone of `DrawSingle`, in `Moves` and in the winner of `GameResult`. `Mode` 1 means four players, the page also sends `PlayerColor3` and `PlayerColor4`, and a game starts with 16 stones. This server does not know these values.

`e2e/legacy-server.js` imitates the older server behavior for the browser tests. The page has been tried with reversiruby, reversiphp and ReversiPython, and with reversinodejs in Chromium. All of these versions now name every feature.
