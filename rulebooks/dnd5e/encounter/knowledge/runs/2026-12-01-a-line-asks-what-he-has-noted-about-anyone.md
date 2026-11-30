# Run — 2026-12-01 — a line asks what he has noted about anyone

Slice [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`9ae6fc14`](https://github.com/KirkDiggler/rpg-toolkit/commit/9ae6fc14).

## Shipped

- A line's `noted` takes `about: anyone` (or `the_speaker`, the plain form), lowered onto `TriggerRecognized.Anyone`, saved as `TriggerData.Anyone`, judged by `requirementHolds` through `Encounter.holdsAboutAnybody`, read back as "about anyone" — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).
- `holdsAboutAnybody` is the one read a machine's `noted.anyone:` guard (`addGuardFacts`) and a line's `about: anyone` (`requirementHolds`) both make — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).
- `anyone` is a who-word of `requires` beside `the_speaker`; the grammar validates `about` through `WhoWordAt` — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).
- Production files changed: `recognition.go`, `option.go`, `machine.go`, `data.go`, `whowords.go`, `dungeonspec/predicate.go`, `grammar.go`, `states.go`, `compile.go`, `readback/words.go` — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).

- Amendment 1: the engine's own door refuses `Anyone` with `As` (`validateOptionRequirement`, line or pass, plain or under a `not`) and `Anyone` on a pass (`validatePass`, `post.go`), with `errAnyoneWithValue` and `errAnyoneOnAPass` in `recognition.go` — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1375#issuecomment-7290230508).

## Decided

- A pass's `about` is refused in `passRefusal` at `<pass>.noted.about`: `anyone` and `the_speaker` each with their own sentence, any other word with the line's unknown-word sentence — the issue named the first two and left the third to the table check — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).
- The shared read returns `(held, ok)` so a guard keeps its "unknown on a failed read" answer and a line fails closed — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).
- No document lists a line's requirements for an author, so no doc was edited — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).

## Found

- F1 to F8 hold; the suite passed before any change (1m20s) — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1375#issuecomment-7289940174).
- The castle's content hash moved (`castleContentHash`) and its committed picture did not — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).
- A single requirement's refusal path carries no `[0]` (`...options[1].requires.noted.about`) — [rpg-project#1375](https://github.com/KirkDiggler/rpg-project/issues/1375).

## Mistaken

- The brief put the two refusals at the compiler's door only; a hand-built or saved requirement was judged silently as something else until amendment 1 — [amendment](https://github.com/KirkDiggler/rpg-project/issues/1375#issuecomment-7290230508).
