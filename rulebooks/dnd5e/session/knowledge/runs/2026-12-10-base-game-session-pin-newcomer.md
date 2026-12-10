# Run — 2026-12-10 — The session carries the newcomer's Watch and the one-tool turn

Slice: the session half of carrying the watch mark out, [rpg-project#1668](https://github.com/KirkDiggler/rpg-project/issues/1668). Pins `rulebooks/dnd5e` v0.288.0 (encounter stays v0.332.7, the newest).

## Shipped

- The pin brings the newcomer's Watch (rpg-toolkit#2922), scores between hands (#2921) and the one-tool turn (#2924).
- `TableMoveTurn` takes the cheat's name in `TableMoveInput.Move` and hands it to `tableplay.Turn`; the refusal "a move's name goes only with playing the game's own move" now also lets a turn carry one (and its sentence says so). Empty still makes the one cheat a table allows.
- Through the session: a newcomer who sits between hands marks a watch via `TableMove`; `Tables` shows `WatchingNext` to her alone (alice and bob read none, and the JSON carries no `watching_next`); the next deal rolls it; leaving drops it; the mark survives a reload. A two-cheat table offers both face-turning moves by name through `Tables` and accepts each by name.

## Decided

- Exactly two session tests failed at the pin, as the review said, each rewritten ON PURPOSE in its own commit: `TestTheMoveAnswerCarriesTheMoversOffers` (old: a seated player outside a hand is offered `[deal sit_out leave]`; new: `[watch deal sit_out leave]`) and `TestWatchBeforeAnyHandIsRefusedInWords` (old: watch not offered before a hand, refused with `ErrNoHand`; new: `TestASeatedPlayerMayMarkAWatchBeforeTheFirstHandAndOnlyOnce`: someone not seated is refused with `ErrNotAtTable`, a seated player may mark, a second mark is `ErrAlreadyWatching`). No other test failed.

## Found

- Session differential, dice table, seeded (120 seeds x 60 random moves of sit, deal, roll, show, keep, turn, leave by three players, saved sittings and every member's `Tables` read and every wallet compared after each move; 7,200 moves, 1,178 accepted), before the pin (dnd5e v0.286.10, the session's pin at v0.276.8's behaviour for these paths) against after: of 36,000 lines, 3,820 differ, and EVERY ONE differs only by the single `{"name":"watch","sends":"watch"}` entry in a seated player's `offered` outside a hand. With that entry removed from both sides the two files are byte-identical. No errors, coin, sitting, step or view field differs. The harness was a scratch file, deleted.
- rpg-api's `tableconv` has no field for the turn's move name yet; the wire carries the session's turn as before (a one-cheat table is unchanged).
