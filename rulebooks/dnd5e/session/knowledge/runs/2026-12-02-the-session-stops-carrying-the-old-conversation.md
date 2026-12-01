# Run — 2026-12-02 — the session stops carrying the old conversation

Slice [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396) (R3) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`c46b3226`](https://github.com/KirkDiggler/rpg-toolkit/commit/c46b3226).

## Shipped

- The session pins encounter `v0.283.0`; tidy moved only its two go.sum lines — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- The address is gone: `Address`, `projectAddress`, `MoveOutput.Addressed`, `ContinuationOutput.Addressed` (`MoveRest`), `Declaration.Address`, the walk's stop on an address, `launch.go`'s `ValidateApproachReach` — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- The reservation's hold and the pending line are gone: `Interaction`, `Pending`, `PendingOn` on both row types, `ShortfallLineReserved`, `ErrLineReserved`, the abandon-and-resume path in `react.go`, `closeAbandonedLines`, `holdsTheTable`, `tableHolders`, `windowStory.Interaction` and `Held` — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- The arrest and custody are gone: `ArrestAct`, `arrestPiece`, `ErrInCustody`, `CustodyMoveError`, and the five record-only conversation beats from the family map — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- `TestAPausedCheckedLineSettlesAtTheRevisionItWasOfferedAt`, one new focused test on the small speak fixture — [amendment on rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396#issuecomment-7325471646).
- Tests: two deleted (`TestFoldAnInteractionBeatIsNoAct`, `TestTranslateNamesWhomTheGuardsHold`), six repaired by dropping a row, a name or a line, and `walkOn` reduced to one Move — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).

## Decided

- `story.Revision = in.Revision` is set on every checked line's window, where it was set only for a line that reserved an interaction; the issue says the revision stays and the settle carries it, and `ReserveOutput` no longer has one to read it from — [gap comment on rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- `holdsTheTable` and `tableHolders` go whole: with no story able to hold an interaction every checked line freezes the table, as every line that read none did — [gap comment on rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- `ReactOutput.RollKept` goes with the path that set it: a name of the old way that nothing sets is removed in the slice that removes what set it, and rpg-api meets it in R5 — [amendment on rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396#issuecomment-7325471646).
- A row's `Available` is true for every listed line; `Why` stays for a shortfall — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- `walkOn` is one Move, not a loop on `Hailed`: a creature's own hail must stop the walk, and the loop existed only for a conversation's address — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).

## Found

- `castle_gate_roll_kept_test.go` holds only `castleStores` and `restoreInto`, used by `castle_jail_test.go` and `castle_sharing_test.go`; nothing in it is about a kept roll, and its name is stale — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- `openForChangeBy`, `rollWaitsOn` and `anyWaitingRoll` (`write.go`) can no longer refuse anything the freeze has not already refused; they are called by many verbs and the issue does not list them — [gap comment on rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
- `ErrJailRefused` (`errors.go`), the deprecated alias of `ErrNoRoom`, goes by the same rule as `RollKept`; `ErrNoRoom` stays — [amendment on rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396#issuecomment-7325492603).
- `encounter.ReserveOutput` is an empty struct at `v0.283.0`, so `Reserve` is only a door that refuses a line with no check — [encounter at v0.283.0](https://github.com/KirkDiggler/rpg-toolkit/blob/c46b3226/rulebooks/dnd5e/encounter/interaction_hold.go#L319).
- Before the change the module built, linted and tested green in 2.6 s, 12.5 s and 50.9 s; none of the tests the issue expected to fail (`castle_gate_reserve_test.go`, `front_gate_walk_test.go`, `castle_jail_test.go`) asserts a removed name — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).

## Mistaken

- The first repair of `walkOn` swapped `Addressed` for `Hailed` in its loop, which walked past the creature's own hail and failed `TestGuardHailsWalkSuite/TestTheGuardHails`; the suite caught it and the loop was removed — [rpg-project#1396](https://github.com/KirkDiggler/rpg-project/issues/1396).
