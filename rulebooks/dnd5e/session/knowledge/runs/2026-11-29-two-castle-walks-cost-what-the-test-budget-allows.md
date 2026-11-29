# Run — 2026-11-29 — step 7 S7s two castle walks under the test budget

Slice [rpg-project#1341](https://github.com/KirkDiggler/rpg-project/issues/1341) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`2901da55`](https://github.com/KirkDiggler/rpg-toolkit/commit/2901da55).

## Shipped

- Two castle tests now set alice down one step short of the cell they are about and walk that step through `walkedTo`; tests only, no production code, nothing added to the allow-list — [rpg-project#1341](https://github.com/KirkDiggler/rpg-project/issues/1341).

## Decided

- Way 2 of the issue (shorten the walk), because way 1 was already in place: `atTheAdmittedGate` is built once and restored per test — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1341#issuecomment-7253486233).
- The east test now stands at the first yard cell the gatehouse wall hides from the gate, (2, 2), not at (6, 2): crossing to (6, 2) from the last seen cell costs five steps, and setting her down at (5, 2) in the record leaves her stored sighting stale, so `walkedTo` reports a loss the fresh look does not — [rpg-project#1341](https://github.com/KirkDiggler/rpg-project/issues/1341).
- The west test stands at (-12, 3) and walks to (-12, 2), the same hint cell as before — [rpg-project#1341](https://github.com/KirkDiggler/rpg-project/issues/1341).

## Found

- Before: east 12.12s, 12.65s, 12.01s; west 13.51s, 13.43s, 13.38s under -race on this machine — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1341#issuecomment-7253486233).
- The time is the path length: about 0.4s a cell for the fresh looks and 0.4s a cell for the real Move, plus 0.7s setup and 0.7s for the hint; the shared gate build is not in either test — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1341#issuecomment-7253486233).
- Setting a member down in the stored record does not move her stored sighting; a walk from there reports the sight change owed since the original cell on its first step — [rpg-project#1341](https://github.com/KirkDiggler/rpg-project/issues/1341).

## Mistaken

- none observed — [rpg-project#1341](https://github.com/KirkDiggler/rpg-project/issues/1341).
