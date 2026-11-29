# Run — 2026-11-29 — a creature's state gives a status S6i

Slice [rpg-project#1326](https://github.com/KirkDiggler/rpg-project/issues/1326) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`4159ca83`](https://github.com/KirkDiggler/rpg-toolkit/commit/4159ca83).

One line per entry. Every line ends with a link.

## Shipped

- A state of a creature's own machine may write `apply_status: { status, to, until }`; entering it works out who receives it and holds the giving due ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- `Encounter.TakeDueStatuses` hands the host what is due and forgets it; `HasDueStatuses` lets a host assert it took them ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- The who-place `state.apply_status.to` with `the_one_named`, `party_in_sight`, `the_gone` ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- The author's word, its refusals at the author's path, and the read-back sentence ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- Production files changed (10): `whowords.go`, `state_outcomes.go`, `status_grant.go`, `recognition.go`, `encounter.go`, `dungeonspec/spec.go`, `dungeonspec/behaviors.go`, `dungeonspec/interactions.go`, `dungeonspec/readback/routines.go`, `dungeonspec/readback/notyet.go` ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).

## Decided

- The receivers are resolved by asking `whoNow` at `state.give.about`, since the three words mean the same there; `whonow.go` is untouched, and the new place carries the table entries and the validation ([gap](https://github.com/KirkDiggler/rpg-project/issues/1326#issuecomment-7249876081)).
- `validateStatusGrant` keeps its signature (`passage.go` calls it and is left alone); `validateStatusGrantAt` takes the place ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- The due list is one unexported field of `Encounter`, never saved ([gap](https://github.com/KirkDiggler/rpg-project/issues/1326#issuecomment-7249902995)).
- `cloneOutcomes` now copies a status grant so a member's outcomes never alias the caller's ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- The of-no-kind sentence reads "the kinds are recognize and apply_status" ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- The read-back's key table lists `apply_status` on an outcome ([gap](https://github.com/KirkDiggler/rpg-project/issues/1326#issuecomment-7249947496)).

## Found

- F2: `enteredState` is reached only through `behaviorStepped`, from `selectDecision` (`behavior.go:301`), `completeBehaviorWork` (`behavior_work.go:204`) and `react` (`wakebeats.go:532`); every path (world wake via `deedMovesTheWorld`, `spendWorldAction`, `spendWorldPace`, `payRounds`; fight rounds via `noticeRounds`; a creature's own turn at `clocks.go:647`, `clocks.go:761`, `pause.go:943`) sits behind a verb that writes, none is a read ([comment](https://github.com/KirkDiggler/rpg-project/issues/1326#issuecomment-7249875868)).
- F4: pinned the who-words or the state sentences only in this module (`whowords_internal_test.go`, `dungeonspec/whowords_internal_test.go`, `dungeonspec/state_outcomes_test.go:207`, `state_outcomes_internal_test.go:370,:380`); readers for the lead: `readback/noteedges.go:49`, `machinewords.go:571`, and the server's `machine_words_test.go` ([comment](https://github.com/KirkDiggler/rpg-project/issues/1326#issuecomment-7249875868)).
- A state's grant sits at `MemberInput.Outcomes[state][i].ApplyStatus`, on the compiled `MonsterPlacement.Outcomes`; the session's `siteStatusGrants` walk (`session/statuses.go:516`) reaches it by reflection through exported fields and maps ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- F5: no content hash moved; `go test ./dungeonspec` passes with `contenthash_test.go` unedited ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- Refusals, each at its path: `to` not one of `the_one_named`, `party_in_sight`, `the_gone` (names the three with labels); status not of the site; `until` out of range; a beat that names nobody ("has no one to receive it"); two kinds; a conversation's state ("a conversation's state gives no status: a line's row gives one, or a creature's own machine does on entering a state") ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- Tests seen to fail first: a compile failure (undefined `DueStatus`, `TakeDueStatuses`, `HasDueStatuses`), then stubs returning nothing: Tests 3, 4, 7, 8 and the twice-named case fail on an assertion; Test 2 failed on the old refusal sentence; the dungeonspec and read-back tests failed on the decoder's "not a key" and an empty sentence. Tests 5 and 6 are negative and passed against the stub: they bite only through the proofs ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- Existing tests edited: `state_outcomes_internal_test.go` (the "a status" case removed; the no-kind sentence), `dungeonspec/state_outcomes_test.go:207` (the no-kind sentence); `TestDungeonspec_AStatesOutcomesAreRefusedWhereTheyAreWrong/apply_status_is_not_a_key...` keeps passing but its name is stale, since `apply_status` is now a key ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
- The suite passed before (`go test ./... -count=1 -timeout 20m`, encounter 57.6s) and at the final head ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).

## Mistaken

- The first draft of Test 6 compared two runs whose record ids differ; it now drops the ids before comparing ([slice](https://github.com/KirkDiggler/rpg-project/issues/1326)).
