# Run — 2026-12-02 — in free roam a waiting check holds only the member it asks

Slice [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`b224c870`](https://github.com/KirkDiggler/rpg-toolkit/commit/b224c870).

## Shipped

- The freeze skips a check window asked of a member on the world clock (`freezesTable`, `tableFreezers`, `writeScope.frozen`), and the panel answers the frozen panel only to a member asked or when a window that freezes is open (`afford.go`) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
- Eight new tests in `waiting_check_test.go` (tests 1, 2, 3, 7, 8, 9, 10, 11 of the issue) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).

## Decided

- Design 4 (a waiting roll that loses what it asked about) is not built here; it waits on the encounter's own door for a line already rolled — [lead's call on rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7327855897).
- A window the build cannot read, or whose member is on no clock, still freezes (fail closed) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).

## Found

- The encounter at `v0.283.0` keeps no reservation, so a kept roll cannot land once its speaker is out of reach or sight — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1401#issuecomment-7327793575).
- No existing test fails with the freeze moved: the windows they pose are attack, step and cast windows — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
- Tests 2, 8 and 10 pass before the change as well: they pin what must stay (the asked member's second line refused, the turn clock frozen, a rest waiting) — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).

## Mistaken

- The production edit was written before the tests; it was reverted from a saved patch, the tests were written and seen to fail (1, 3, 7, 9, 11), then it was reapplied — [rpg-project#1401](https://github.com/KirkDiggler/rpg-project/issues/1401).
