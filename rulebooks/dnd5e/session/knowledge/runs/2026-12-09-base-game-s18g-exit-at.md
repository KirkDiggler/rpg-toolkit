# Run — 2026-12-09 — base game S18g a player exiting the run does not cut a guard's wait short

Slice [rpg-project#1641](https://github.com/KirkDiggler/rpg-project/issues/1641) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`911dfaa6`](https://github.com/KirkDiggler/rpg-toolkit/commit/911dfaa6) (`rulebooks/dnd5e/session/v0.275.6`).

One line per entry. Every line ends with a link.

## Shipped

- `ExitInput.At`, the host's time, threaded to the table leave: the guard put down by an exit has his cup stamped with it and waits the beat — [d5f1c8ac](https://github.com/KirkDiggler/rpg-toolkit/commit/d5f1c8ac).
- An exit with no time is refused as a deal, keep and leave are (`ErrBadTableMove`, "The table has no time for this move."), asked before anything else — [d5f1c8ac](https://github.com/KirkDiggler/rpg-toolkit/commit/d5f1c8ac).
- `End` is unchanged: its leave still carries no time — [d5f1c8ac](https://github.com/KirkDiggler/rpg-toolkit/commit/d5f1c8ac).

## Decided

- Exit refuses a zero `At` even for a member seated at no table: a leave asks the time before it looks at a seat, so an exit does the same, and the refusal does not depend on what the run holds. The cost is that every exit caller passes a time; the other way (refuse only for a seated member) would make a host's bug show only on a run with a table — [d5f1c8ac](https://github.com/KirkDiggler/rpg-toolkit/commit/d5f1c8ac).
- The existing exits in tests (56 call sites in 33 files) were given one shared `hostTime`; no expected value changed — [5339eeac](https://github.com/KirkDiggler/rpg-toolkit/commit/5339eeac).

## Found

- Holders of `session.ExitInput` in the toolkit: only the session module's own tests (56 call sites, 33 files); `encounter.ExitInput` is another type that the session's `Exit` builds itself; the one outside caller is rpg-api, whose handler must now pass its own clock — [rpg-project#1639](https://github.com/KirkDiggler/rpg-project/issues/1639).
- Red lines: the cup was stamped `0001-01-01` instead of the host's time, and a zero-time exit returned no error — [acb5b891](https://github.com/KirkDiggler/rpg-toolkit/commit/acb5b891).

## Mistaken

- The first commit's body counted 65 call sites in 37 files from a loose grep; the exact count (56 in 33) is in the rewrite commit — [8e3490ce](https://github.com/KirkDiggler/rpg-toolkit/commit/8e3490ce).
