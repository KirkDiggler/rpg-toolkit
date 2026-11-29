# Run — 2026-11-29 — status words S6c2 the pieces of a move are their own verbs

Slice [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`d125477e`](https://github.com/KirkDiggler/rpg-toolkit/commit/d125477e).

## Shipped

- `Encounter.Show` and `BeatShown` (`show.go`): one entry to one member alone, a fade or words, changing nothing else — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- A relocation's words are optional; the mover's `relocated` entry carries `words` only when there are some — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- `Encounter.PassRounds` (in `relocate.go`), sharing one unexported `payRounds` helper with `relocate` — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- Production files changed: 2, `rulebooks/dnd5e/encounter/show.go` (new) and `rulebooks/dnd5e/encounter/relocate.go` — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).

## Decided

- Design 3 lives in `relocate.go`, beside the loop it shares, not in `worldtime.go` — [issue Design 3](https://github.com/KirkDiggler/rpg-project/issues/1313).
- `Show` refusal sentences, in order: `show: encounter: nil input`; `show: ...closed`; `show: no member is shown it`; `show "<id>": ...not a member`; `show "<id>": "<kind>" is not something to show`; `show "<id>": cause: ...`; `words shown with no words`; `a fade carries no words` — [issue Design 1](https://github.com/KirkDiggler/rpg-project/issues/1313).
- `PassRounds` refusal sentences, in order: `pass rounds: ...nil input`; `...closed`; `no member they pass for`; `an empty member`; `<n> rounds`; `"<id>": twice`; `"<id>": ...not a member`; `"<id>": in a fight`; `"<id>" is already waiting on an answer` — [issue Design 3](https://github.com/KirkDiggler/rpg-project/issues/1313).
- Refusals are asked kind by kind in the issue's order (every empty member before rounds, rounds before duplicates, every member known before any fight is asked) — [issue Design 3](https://github.com/KirkDiggler/rpg-project/issues/1313).
- The three PassRounds cases that need engine state (guards hold, a sneak, a held walk) and Show's custody case sit in `show_test.go`, an internal file, because the fixtures (`heldIn`, `members[...].Sneaking`, `pause`) are internal — [issue Files](https://github.com/KirkDiggler/rpg-project/issues/1313).

## Found

- F1, F2, F3, F6 hold: five lines in `relocate.go`, four in `encounter.go` and `worldtime.go`, no hit for the new names in any module, and the suite passed (encounter package 57.9s) — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1313#issuecomment-7247092928).
- F4: one test pinned the refusal, `relocate_test.go:280` `"no words"`; the `session` tests `castle_gate_hint_test.go:186` and `castle_relocate_test.go:104` pass words — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1313#issuecomment-7247092928).
- F5: `session`'s `beatKindsOfTheEncounter` takes every exported untyped `Beat*` string constant from this module's non-test source, so `TestEveryBeatHasAFamily` fails once `session` pins this version until it classifies `shown`; `session/act_family.go` and `sharing.go` are the other readers of beats; this module has no list or order of all beats — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1313#issuecomment-7247092928).
- Test 8's finding: the two runs are equal in the clock, the creature's cell, alice's cell and the order of beats in her story; no difference in order — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- Test 9's fight half is left out: a world round changes sight only through creatures' own steps, which refresh as they go, and no fixture here forms a fight on the refresh that follows rounds (the hall sees the whole map, so a hostile one is in a fight from the start) — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- Edited test: `relocate_test.go` loses the `"no words"` row of `TestItRefuses` (`"no words": {&encounter.RelocateInput{Moves: move(relAlice, cellAt(26, 5)), Cause: encounter.RelocationCause{Ref: relCause.Ref}}, encounter.ErrInvalidData},`); the case is `TestARelocationNeedNotTellWords` in `relocate_nowords_test.go` — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1313#issuecomment-7247092928).
- Proof (a), `Show` writes an empty audience: `TestAFadeIsToldToTheMemberAlone` (both kinds), `TestWordsAreToldToTheMemberAlone` and `TestShowIsAllowedWhereAMoveIsNot/a_member_in_a_fight` failed — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- Proof (b), `Show` ends the sneak: `TestShowChangesNothing` failed — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- Proof (c), empty words refused in `Relocate`: `TestRelocateSuite/TestARelocationNeedNotTellWords` failed — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- Proof (d), `PassRounds` pays one round: `TestPassRoundsPassesTheWorldsRounds`, `TestPassRoundsAndARelocationsRoundsAreTheSameThing` and `TestPassRoundsIsNotRefusedForTheHeld` failed — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
- The suite: `go build ./...`, `go vet ./...` and `go test ./... -count=1 -timeout 20m` passed before any change and at the final head; `golangci-lint run ./...` printed 0 issues — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).

## Mistaken

- The production code was written before the new tests, against the issue's "tests first"; the four proofs above are what show the tests bite, not a failing run before the change — [rpg-project#1313](https://github.com/KirkDiggler/rpg-project/issues/1313).
