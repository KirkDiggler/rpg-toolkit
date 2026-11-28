# Run — 2026-11-29 — a giving carries out each piece S6d2 the courier

Slice [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`7b8683ff`](https://github.com/KirkDiggler/rpg-toolkit/commit/7b8683ff).

One line per entry. Every line ends with a link.

## Shipped

- `giveStatuses` passes `HoldsNothing` and `Name`, arms or clears no timer for a status that holds nothing, and carries out each `ForCaller` piece of the answer in the author's order (Show, PassRounds, FreeCellsIn then Relocate) — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).
- Room is asked first: before the first landing, each `relocate` region is asked for the members it must hold, and a region with too little room refuses the whole line as `ErrNoRoom` — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).
- A walk site `testdata/marched-to-the-cells-walk.yaml` (copied from `guard-hails-walk.yaml`, the smallest walk site: one hall, a shut gate wall, a cells region, a closet of one free cell, a room whose one cell a sleeper stands on) and `status_pieces_test.go` with eight tests — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).
- Production files changed, by name: `rulebooks/dnd5e/session/statuses.go` (one) — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).

## Decided

- The relocation's cause is the fixed `dnd5e:consequences:relocate`, built once in `statuses.go` as `relocationCause` (the ref at `encounter/passage.go:44`, unexported there), and a `Show` carries the status's own ref; the issue gave both — [Design 2](https://github.com/KirkDiggler/rpg-project/issues/1315).
- A member relocated by two pieces to one region counts once in the room check; the issue said "the receivers each region must hold" — [Design 3](https://github.com/KirkDiggler/rpg-project/issues/1315).
- The room check runs at the head of `landAll`, so a member given two statuses by one row (landed in two batches) is asked per batch; the issue's one ahead-check is the common case — [Design 3](https://github.com/KirkDiggler/rpg-project/issues/1315).

## Found

- A fight that forms: `session/social.go` reads no `SpeakOutput.Formed` (`encounter/option.go:643` says it is only the fight a row's own relocation forms); the fight is told by its own record entry. This slice reads no `Formed` or `IntelDeltas` of `PassRounds` or `Relocate` either — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1315#issuecomment-7247515991).
- A plain repository refused mid-way is left with every sheet already landed (a heal of the first receiver, say) and nothing of the encounter: the verb never commits on an error, so the world, the record and the clock are as they were. No rollback is built — [Design 3](https://github.com/KirkDiggler/rpg-project/issues/1315).
- `resolution`'s `GiveStatusOutput.WhenGiven` is empty for an already-held giving, so proof (b) as written (carry out on a held giving too) cannot bite on that list; it bites only when the pieces come from the status's own compiled list — [Design 2](https://github.com/KirkDiggler/rpg-project/issues/1315).
- Rounds do not add up across receivers: two receivers each marched with `rounds: 5` raise the clock by 5, not 10 (the clock takes the furthest driver, `PassRoundsInput` doc) — [relocate.go](https://github.com/KirkDiggler/rpg-project/issues/1315).
- The session tells no event of a status's heal, so a heal's source name ("A dose") is not observable at the session door; the resolution module's own test reads it. Test 8 asserts the heal by 2, twice — [gap comment on rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315#issuecomment-7247633545).
- Before the change the suite passed: `go build`, `go vet`, `go test ./... -count=1 -timeout 20m` (62.9s) — [F7](https://github.com/KirkDiggler/rpg-project/issues/1315#issuecomment-7247515991).
- How each test was seen to fail first: with the test written and no code, a real error at the line (`status library does not compile: definition library: JSON value is required`) for The march, Given again, The order, An onlooker, A dose and (as an ErrorIs miss) No room; The held status failed on its piece list (expected the nine pieces, none told). After Design 1 alone (HoldsNothing, Name, no timer) A dose passed, and The march, Given again, An onlooker, No room and The held status failed on the missing pieces, the missing relocation and the missing refusal. Two receivers was written once and first run with the pieces — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).
- Proofs, each made on the working tree after the commit and restored with `git checkout -- statuses.go`: (a) pieces sorted by kind: The march, Given again, The order, The held status and Two receivers fail; (b) carried out on an already-held giving: passes as written (the held list is empty), and with the pieces taken from the status's own list The held status fails at its no-second-giving assertions; (c) the status's own ref as the relocation's cause: The march, Given again, The order, The held status, An onlooker and Two receivers fail on the cause; (d) room check skipped: first run passed because nothing in the closet and full-room statuses wrote a sheet, so both of those statuses now heal first and the proof fails both No room cases ("no sheet was saved", alice left at 22 hit points) — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).

## Mistaken

- Proof (d) first passed: the refused statuses wrote no sheet, so a skipped ahead-check left nothing to find. The statuses now heal before they relocate and the tests hurt each receiver first; the mutant fails — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).
- Two receivers first asserted ten ticks (five per member); the clock takes the furthest driver, so it is five. The expectation was a guess, not read from `PassRounds`' doc — [rpg-project#1315](https://github.com/KirkDiggler/rpg-project/issues/1315).
