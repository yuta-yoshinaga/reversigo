# ADR-0002: Keep the unfinished game in a cookie

## Status

Accepted

## Date

2026-12-27

## Context

Sessions are files on the server, signed with a key made at startup. Render's free plan stops the server after 15 minutes without requests and discards its files, so a player who pauses loses the game. The solution must cost nothing.

## Decision

Store the unfinished game in the `reversi-game` cookie with every reply, and restore it when the server has no stored game. The session stays the main copy.

- The value is a versioned list of numbers: the settings that affect play, the color to move, and one digit per square. Everything else is recalculated.
- The value is not signed. Editing it changes only that player's own game, and a key that survives restarts would be one more secret to keep.
- `domain.RestoreReversiPlay` treats the value as hostile. It rejects any state the game cannot be played from, in particular one where the color to move has no legal move. A rejected cookie counts as a lost game.
- The cookie is removed when the game ends, because the end animation rewrites the board.

## Alternatives

- **`localStorage`:** needs the state in the response and code in the page to save, send, and clear it, and the page has no automated tests.
- **Free database on Render:** Postgres expires after 30 days, and Key Value keeps its data in memory only.
- **Paid plan with a disk:** costs money.

## Consequences

- A game continues after a reload, a restart, or a deploy, in the same browser only.
- A finished game is not kept: reloading starts a new one.
- The largest board needs about 500 bytes in each request to `/FrontController`.
- Changing the fields requires a new format number. Games saved in the old format are then lost.
