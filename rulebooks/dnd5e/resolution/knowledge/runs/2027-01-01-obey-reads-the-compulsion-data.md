# Run: 2027-01-01: Obey reads the compulsion's data

This run is follow-on step 1 of call 21b on story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949) (comment 8290048814). The rulebook half is rpg-toolkit#3318 (rulebook v0.349.2): a compulsion is data on the status, whom (`By`), `Direction`, `Pace` and `Cornered`. The rule is that a Direction drives the turn, and without one the Word is an act. This run changes the `rulebooks/dnd5e/resolution` module only. It is pinned to rulebook v0.349.2 and encounter v0.350.2.

## Shipped

- **`ObeyInput.Compulsion` is the rulebook's `status.Compelled`, handed over whole.** It replaces `CasterID` and `Word`. What session reads off the sheet (`SheetRead.Compelled`) is what Obey takes, with nothing translated.
- **A walk is read from the data.** A compulsion with a Direction becomes a `MoveDirective`:
  - toward or away from `By`;
  - `Dash` when the Pace is dash;
  - `Cornered` carrying dodge or stand.
  Turned runs away and Dodges when cornered. Command's approach is unchanged: it walks toward the caster in the same words, and now says it stands when cornered. Command's flee now runs. An author's wordless "cowed" is obeyed.
- **The word switch keeps only acts (grovel).** The old `turned`, `approach` and `flee` arms are gone. Those words survive only as `bridgeWords`, checked against the data and never read for the walk. A bridge word with no data is refused in words.
- **A compulsion that cannot be carried out is refused in words** (`checkCompulsion`), in the rulebook's sentences. Resolution does not trust the giving. It refuses:
  - a word whose data goes the other way;
  - an act beside a Direction;
  - a Direction without both its pace and its cornered;
  - a pace or cornered with no Direction;
  - a word outside its set;
  - a way from nobody;
  - a compulsion of nothing;
  - a turn with no cause (`Source`, never defaulted to Command).
- **`MoveDirective.Dash` and `MoveDirective.Cornered`** belong only to a Turn budget, and `validateMove` refuses them on a push. The description says ", dashing" for a run.
- **Cornered is decided by the board, not here.** The encounter reads `Cornered` where its routed walk finds no path.
- **Fixture:** `cast_twin_test.go`'s hand-given commanded now takes flee's word and data from Command's own `WithByOption`.

## Pins

- rulebook v0.349.0 to v0.349.2 (#3318). The only test it turned red was the named fixture.
- encounter v0.350.0 to v0.350.2: #3319 (a status lapse keyed by holder) and #3315 (witnessed approach for reconnect). The suite stayed green with no change.

## Not here

- encounter: the cornered answer (`Routed.Cornered`, Dodge through `dodging` priced by `monster.CostOfDodge`, or stand) at the empty route. It should charge a run's Dash only when there is somewhere to go; today `refuseUnpaidDash` runs before routing.
- session: pass `SheetRead.Compelled` whole, and pass the held status's own ref (`CompelledBy`) as `Source` and as `Routed.Cause`, never `Commanded`. Carry `MoveDirective.Dash` into `Routed.Dash` and `Cornered` into the encounter's new field. Tell a compelled player why their turn was taken (21y).
- No session run: nothing here is walked in play.

## Evidence

- Tests (each failed first: the input shape did not exist):
  - `TestATurnedHolderRunsFromItsGiverAndDodgesWhenCornered`
  - `TestCommandsApproachWalksTowardAsBeforeAndStandsWhenCornered`
  - `TestCommandsFleeRunsAwayAndStandsWhenCornered`
  - `TestAnAuthorsWordlessCompulsionIsObeyedFromItsData`
  - `TestCommandsGrovelIsStillAnActAndWalksNobody`
  - `TestACompulsionThatCannotBeObeyedIsRefusedInWords`
  - `TestARunAndACorneredAnswerAreOnlyATurnsWalk`
  - `TestEveryCompulsionARulebookStatusHoldsIsObeyed`
- Mutants: 25 of 25 killed.
- `go test -race ./...` passes, `golangci-lint` reports 0 issues, and `go fmt` and `go mod tidy` leave the tree clean.
