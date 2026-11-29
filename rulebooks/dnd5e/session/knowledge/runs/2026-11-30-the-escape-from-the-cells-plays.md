# Run — 2026-11-30 — the front gate in the new pieces S7n the escape from the cells plays

Slice [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`42c465b9`](https://github.com/KirkDiggler/rpg-toolkit/commit/42c465b9).

## Shipped

- The site `testdata/the-front-gate-walk.yaml` is replaced by the lead's file with the escape, copied as it stood — [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347).
- Six tests in `front_gate_escape_test.go` play the escape, each a top-level test of its own; all pass, none skipped — [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347).
- No production code changed — [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347).

## Decided

- The new tests live in a second file, `front_gate_escape_test.go`, sharing the walk file's suite helpers, which the issue let the builder choose — [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347).
- The two variants (mind `gate-2`; the five seen transitions sent to `seizing`) replace text of the site file before it compiles; the `alarmed` state and its row stayed written and the compiler took them — [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347).

## Found

- The garrison turns as the site stands: the guard who shouts is among those who catch his own words, so the fact reaches his own mind; the shout lands after the walk plus one Wait and the fight forms on that same round — [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347).
- A seizure sent from `seen` lands on the walk itself, with no Wait; and the one never jailed walks into the yard unheld and unreported — [rpg-project#1347](https://github.com/KirkDiggler/rpg-project/issues/1347).

## Mistaken

none observed
