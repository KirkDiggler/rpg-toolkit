# Run — 2026-11-29 — the front gate in the new pieces S7b a relocation the encounter announces ends what ends on it

Slice [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`29dffbd3`](https://github.com/KirkDiggler/rpg-toolkit/commit/29dffbd3).

## Shipped

- `boundaryTopics` gains the kind `relocated`, publishing `RelocatedTopic` with `RelocatedEvent{SubjectID}`; the kind is declared in `boundary.go` beside `combatStarted` — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).
- `rulebooks/dnd5e` pinned from `v0.256.0` to `v0.257.0`; tidy moved only that `go.mod` line and its two `go.sum` lines — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).

## Decided

- The count pin in `TestTheTableCoversEveryKindThisBuildKnows` moves from 4 to 5, as the issue's Allowed edits provide — [comment](https://github.com/KirkDiggler/rpg-project/issues/1337#issuecomment-7252695849).
- A test helper returns a member's dirty sheet or, when the resolve did not change it, the sheet it was given, because an unchanged member is not in `DirtyCharacters` — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).

## Found

- Suite before any change: `ok`; with the pin alone: `ok`; at the final head: `ok`; build and vet clean, `golangci-lint run ./...` 0 issues — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).
- Tests first failed on real assertions with the kind declared and no entry: the table test said `boundaryTopics has no entry for "relocated"` and the count was 4 not 5; both status tests failed on the `NewBoundary` refusal — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).
- Proof (a), entry removed: the table test and both status tests failed — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).
- Proof (b), `CombatStartTopic` published from the entry: Test 1 failed (hero's hold not ended) and Test 2 failed (the fight-start hold was ended) — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).
- The encounter does not announce the kind yet; that is the next slice — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).

## Mistaken

- none observed — [rpg-project#1337](https://github.com/KirkDiggler/rpg-project/issues/1337).
