# Run — 2026-11-30 — the front gate in the new pieces S7k going quietly marches the held inside the line

Slice [rpg-project#1346](https://github.com/KirkDiggler/rpg-project/issues/1346) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`1dead95e`](https://github.com/KirkDiggler/rpg-toolkit/commit/1dead95e).

## Shipped

- Pin: `rulebooks/dnd5e/encounter` v0.271.0 to v0.272.0; tidy moved only the two go.sum lines of that module — [rpg-project#1346](https://github.com/KirkDiggler/rpg-project/issues/1346).
- `TestGoingQuietlyMarchesThemToTheCells` pins the march inside the line: no Wait, and the world clock rises by exactly the march's five rounds across the Speak — [rpg-project#1346](https://github.com/KirkDiggler/rpg-project/issues/1346).
- No production code changed — [rpg-project#1346](https://github.com/KirkDiggler/rpg-project/issues/1346).

## Decided

- Design 3's test was left out: Test 2 already holds that one line marches both the speaker and bob, and the extra claim about gate-2 has no reader in this file that could fail for the right reason — [rpg-project#1346](https://github.com/KirkDiggler/rpg-project/issues/1346).

## Found

- With the pin alone the whole suite passes (session 63.6s) and no existing test needed an Allowed edit — [rpg-project#1346](https://github.com/KirkDiggler/rpg-project/issues/1346).
- Seen to fail before the pin: the clock read 2 where the line plus the march should give 7 (alice not marched by the line alone), and both members' march pieces were empty — [rpg-project#1346](https://github.com/KirkDiggler/rpg-project/issues/1346).

## Mistaken

none observed
