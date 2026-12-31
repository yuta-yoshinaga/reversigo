# ADR-0004: Make the page usable by the other versions

## Status

Accepted

## Date

2026-12-27

## Context

The PHP, Ruby and Python versions of this game have pages from the same original. Improvements made here do not reach them. Their servers speak an older form of the [contract](../page-server-contract.md).

The page cannot be used elsewhere today. `index.html` holds its markup, and `func.js` fixes the command URL, the theme path, the storage names `appSetting-go` and `record-go`, and the reply format.

The page and the server of reversigo change together: undo, the move list and the lost-game reply each changed both in one pull request. The browser tests start this server.

## Decision

reversigo stays the source of the page and keeps serving its own copy. The release tags are the versions of the page. Other versions refer to a tag.

1. **One entry point.** `Reversi.start(element, options)` creates the markup and starts the page. The host page keeps `<head>` and loads the scripts and styles.
2. **Options.** The defaults are those of reversigo.
   - `url`: where commands are sent
   - `assets`: where the themes are
   - `storage`: the suffix of the storage names
   - `headers`: added to each request, for example a CSRF token
   - `dialect`: `current` or `legacy`. `legacy` covers the reply names, `funcs` as a list or an object, and setting names such as `mMode`
   - `para`: a JSON string or form fields
   - `features`: what the server can do
3. **Missing features.** The page must stay playable without each of them:

   | Missing | Page |
   |---|---|
   | `resume` | Starts with `setSetting`. A reload starts a new game |
   | `redraw` | After a lost reply, tells the player and starts a new game |
   | `undo` | Has no undo button |
   | `Moves` | Has no move list |
   | `GameResult` | Shows the result, but keeps no record |
   | `LastMove` | Does not mark or announce the last move. This needs no option |

   Without both `Moves` and `GameResult`, the record button is hidden.
4. **No bundler.** The files stay as they are, including jQuery and Bootstrap, because the other versions use older ones.

The work comes in two pull requests. The first only moves code: the document in the browser must stay the same. The second adds `legacy` and `features`, tested through a small proxy that makes this server speak the older form.

## Decided by the pilot

Added on 2026-12-28. The decision above left two questions open.

- **How others refer to a tag:** with a copy, and a check in CI that the copy equals the release. The alternatives were a CDN and a submodule. A CDN adds a third party that must be up, and integrity hashes in the host page do not cover theme files chosen later.
- **Which version is the pilot:** reversiruby. It has run the page of v1.6.0 in production since 2026-12-28 ([reversiruby#87](https://github.com/yuta-yoshinaga/reversiruby/pull/87)).

## Not included

- Undo, the move list, or the game cookie in other servers.
- Changes in other repositories.

## Alternatives

- **A repository of its own for the page:** a clear home, but each change to page and server would need two pull requests and a release in between, and the browser tests would need a server from another repository.
- **Only the contract document:** no work, but the pages keep drifting apart.
- **One hosted page for all servers:** the browser would treat the servers as other sites, which breaks sessions and CSRF protection.

## Consequences

- The page has options that reversigo itself does not use. Tests must cover them, or they count as dead code.
- Without a pilot, the second pull request has no user. If no other version will follow, stop after the first.
- A change to the options or the contract can break other versions once they update their tag.

Added on 2026-12-30. The four-color version uses this page through an option instead of keeping a separate page, so improvements need to be made in one place. This server does not use four players; `e2e/four-players.spec.js` checks that option instead.

Added on 2027-01-01. The page now uses jQuery 4, Bootstrap 5 and Bootswatch 5, because Bootstrap 3 gets no more fixes. The reason in point 4 is gone, since every version now uses this page, but the files still stay as they are, without a bundler. A host page has to change with the copy: `css/bootstrap-theme.min.css` no longer exists, and jQuery has a new file name. A copy with an old host page stays blank. Most versions build their host page from `public/index.html`, so theirs follows by itself. `public/fonts/` has only a note now: the scripts of the other versions stop when the directory is missing. Bootstrap's parts that need Popper, such as menus and tooltips, do not work, because the page does not load it.
