# Run — 2026-12-02 — retirement R1 the old conversation's words are refused where a site is read

Slice [rpg-project#1390](https://github.com/KirkDiggler/rpg-project/issues/1390) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`65c9df7d`](https://github.com/KirkDiggler/rpg-toolkit/commit/65c9df7d).

One line per entry.

## Shipped

- A root `interactions:`, a line's `advance:` and a line's `requires: - interaction:` are refused at their line with a sentence saying what to write now — [rpg-project#1390](https://github.com/KirkDiggler/rpg-project/issues/1390).
- The compiler's interaction code, its spec types, the old conversation's read-back and four fixtures' old blocks are gone; the engine's runtime is untouched — [rpg-project#1390](https://github.com/KirkDiggler/rpg-project/issues/1390).

## Decided

- `FieldInput.Interactions` stays in the engine, always empty from the compiler, because `data.go`, `encounter.go`, `pieces.go` and `session/launch.go` read it; its removal is the next slice's — [F5](https://github.com/KirkDiggler/rpg-project/issues/1390#issuecomment-7321892006).
- A heard give on a line with no conversation is a way past the holder spoken to and only a partial way past another holder of the door; no reach is invented — [amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1390#issuecomment-7322345594).
- `TestWays_Site_AGrantHeardByEveryHolderIsAWay` is deleted; two ways tests that need a way for certain remove g2's post in their own setup, so the other ways tests keep two holders — [amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1390#issuecomment-7322345594).
- The "topic nobody gives" sentences (guards and `noted`) say "no line's row and no routine's state gives" instead of naming interactions' outcomes; the engine's own runtime sentences are left — [amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1390#issuecomment-7322345594).

## Found

- The read-back's ways reach for a heard grant ran only through a conversation's carriers; without a conversation it reached the one spoken to — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1390#issuecomment-7322317968).
- A block-style `interactions:` is refused at its first child's line, the value node's line, as `sceneMove`'s pattern gives — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1390#issuecomment-7322317968).
- Unlisted compiler sites carried the old words: `compile.go` (option `Advance`), `factions.go`, `behaviors.go` — [rpg-project#1390](https://github.com/KirkDiggler/rpg-project/issues/1390).

## Mistaken

- The first refusal test expected the key's line and the refusal is at the value's line; found by its first run — [rpg-project#1390](https://github.com/KirkDiggler/rpg-project/issues/1390).
- The failing-test list was read for `readback` with three build-breaking tests set aside, so it was posted before the three ways tests that later failed were known — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1390#issuecomment-7322317968).
