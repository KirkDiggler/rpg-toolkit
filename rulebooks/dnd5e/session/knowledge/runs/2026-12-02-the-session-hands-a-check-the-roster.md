# Run — 2026-12-02 — the session hands a check the roster and saves every sheet it changed

Slice [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`f79de956`](https://github.com/KirkDiggler/rpg-toolkit/commit/f79de956).

## Shipped

- The session pins resolution `v0.91.1`; tidy moved only go.sum — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).
- Every check hands in the roster as `Others` (`MakeCheck`, the decline of a staged offer, and every `ResumeCheck` of an answer) and saves every sheet in `DirtyCharacters`, on a posed output and between two questions too — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).
- Seven focused tests in `check_roster_test.go` on the speak hall (and the gate) with a cleric whose Guidance is a real cast — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).

## Decided

- The roster is `othersOf` (the rest, depart and death-save roster), not a third copy of `castFor`: the same members, with the checker left out and a player whose sheet is absent passed over — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).
- A cast that ended while its die's question stands: the answer lands the roll as rolled, nothing added, and the run goes on; pinned — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).

## Found

- The fault reproduces in the session on the old code as the walk's error ("requires missing member"); the keep, walk-away tests pass there because they pin what stays — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).
- `LongRest` at first admission is handed the one character and no others; reported, not changed — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).
- Before the change the module built, vetted and linted clean and its tests passed in 49.3 s — [rpg-project#1423](https://github.com/KirkDiggler/rpg-project/issues/1423).

## Mistaken

- none observed
