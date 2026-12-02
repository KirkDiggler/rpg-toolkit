# Run — 2026-12-03 — the last member leaves while asked

Slice [rpg-project#1436](https://github.com/KirkDiggler/rpg-project/issues/1436) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`84a7215b`](https://github.com/KirkDiggler/rpg-toolkit/commit/84a7215b).

## Shipped

- The session pins encounter `v0.291.2` (was `v0.291.1`); tidy moved only that line of `go.mod` and its two lines of `go.sum` — [rpg-project#1436](https://github.com/KirkDiggler/rpg-project/issues/1436).
- Two tests in `last_member_leaves_test.go`: the last member leaving while asked, and the story's one withdrawn record when a member leaves while asked — [rpg-project#1436](https://github.com/KirkDiggler/rpg-project/issues/1436).

## Decided

- No code of this module changes: the encounter closes a leaver's question as they leave, so the session's pass finds nothing to settle — [encounter slice](https://github.com/KirkDiggler/rpg-project/issues/1435).

## Found

- At `v0.291.1` the last member's Exit while asked fails `exit: encounter closed`, and a member's Exit leaves a record whose reason is the settle's own refusal (`check roll window: actor "alice": encounter: not a member`) rather than `the member left` — [rpg-project#1436](https://github.com/KirkDiggler/rpg-project/issues/1436).

## Mistaken

- none observed
