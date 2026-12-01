# Run — 2026-12-01 — the castle's gate S8n a second routine gives on entering its states

Slice [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`8c42665d`](https://github.com/KirkDiggler/rpg-toolkit/commit/8c42665d).

## Shipped

- A creature's second routine gives its notes and statuses on entering its states, beside the routine that moves him: `RoleOutcomes` by routine id then state, judged, lowered, saved, loaded and done in `behaviorStepped` — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).
- The compiler's refusal of outcomes on a non-body routine is gone — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).

## Decided

- The body named in `RoleOutcomes` is refused ("it moves the creature, so its outcomes are Outcomes, not RoleOutcomes"), because accepted it would never run — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).
- A second routine's outcomes are looked up by routine id first, then state, never by state alone, so two states of one name stay apart — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).
- `recognitionTestimony.State` and `DueStatus.State` stay the bare state name; nothing decides on them and the saved log does not move — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).
- `grantedTopics` sees a second routine's notes (`notesOf`), or a line requiring a topic only it gives would be refused — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).

## Found

- The read-back already says a second routine's outcomes in the body's words; nothing changed there, one sentence is now asserted — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).
- `session/launch.go:250` is the one line outside this module that copies `Outcomes`; its own slice copies `RoleOutcomes` — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).
- `castleContentHash` moved to `e91551bc...`; the committed compiled picture did not — [rpg-project#1382](https://github.com/KirkDiggler/rpg-project/issues/1382).

## Mistaken

- none observed
