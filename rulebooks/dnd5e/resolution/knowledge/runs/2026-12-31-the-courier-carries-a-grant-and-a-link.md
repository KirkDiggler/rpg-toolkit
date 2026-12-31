# Run — 2026-12-31 — The courier carries a grant and a link

[rpg-project#2013](https://github.com/KirkDiggler/rpg-project/issues/2013), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. The pin moves to `rulebooks/dnd5e` v0.337.10, which carries rpg-toolkit#3200.

## Shipped

- **The grant step is carried.** On main a grant was dropped silently: `isStep` did not list `status.Grant`, so the hearing filed it as an answer no door read. Now `courier.grant` carries it to the holder's own sheet with `GrantFromStatus`.
- **A refusal is told, never an error.** It goes on `Output.Refused`, `LongRestOutput.Refused` and `ShortRestOutput.Refused` as a `RefusedStep`.
- **The link fill is by trial, and only on a refusal.** `courier.linkFilled` fills a giving's link into a status that reads `$link`, which the game had refused.

## Decided

- **(a) A monster's refused grant does not fail its turn start.** The refusal is told, and the boundary announces the turn.
- **(b) A grant heard on `taken`:**
  - Outside a fight, it is refused in the sheet's words ("has no turn to hold"). **The status is still given**: the grant is one step of the status, not its giving.
  - In a fight off the holder's turn, it banks into the turn the holder is in, and the next seed empties it.
  - A grant heard at a rest is refused the same way and told on the rest's output.
- **Link fill: no saved key changes for any status on main.** The fill runs only where the game refused the giving without it, so a giving that succeeds today keeps its `With` byte for byte. A probe of the whole suite found the fill running in exactly the three new link tests and nowhere else.

## Tests

Each test was written first and failed for its stated reason; each drives a real door.

- Boundary:
  - `TestAGrantOnTurnStartGivesTheCapacityThisTurn`
  - `TestTheGrantIsGoneNextTurn`, the seed-then-hear proof: one, never two, never zero
  - `TestAGrantOnAMonsterIsRefusedAndItsTurnStillStarts`
- Cost door: `TestTheGrantSurvivesTheFirstPaidActionOfTheTurn`
- GiveStatus:
  - `TestAGrantTakenOutsideAFightIsRefusedAndTheStatusStillGiven`
  - `TestAGrantTakenOffTheHoldersTurnIsEmptiedByItsNextSeed`
- Rests: `TestAGrantHeardAtARestIsRefusedAndTheRestGoesOn`
- Apply step:
  - `TestAStatusGivenUnderALinkReadsItsLink`
  - `TestALinkedGivingThatReadsNoLinkSavesNoLinkKey`
- Lapse, then the link hearing: `TestAStatusEndsWhenItsLinkPartnerLeaves`
- Activation: `TestAFeatureStatusReadsItsLink`

## Mutants

6 killed:
- the grant not a step;
- a refusal failing the call;
- a refusal not told;
- `Refused` not on `Output`;
- the link never filled;
- the link filled always.

## Found

- `readsLink`'s doc ("the game refuses a key the status has no use for") does not hold for `link` on a status written as text: `withKeys` admits it for every giving. Filling unconditionally would have changed saved keys, which is why the fill is by trial.

## Gaps (named, not built)

- Departure and a check keep their own outputs, and a grant refused there is not told.

## Review round 1

The round is in two parts. The two Important findings wait on the rulebook to answer what it owns (rpg-project#2040): which kinds are steps, and whether a status reads `$link`. This round adds only the pins.

- A malformed grant fails loudly. `TestAMalformedGrantIsRefusedLoudly` kills the mutant that skips the courier's `Check`. With that mutant, the monster's sheet refused the grant and the refusal was told.
- The no-sheet refusal and its link are pinned by `TestAGrantWithNoSheetToHoldItIsToldWithItsLink`. It kills two mutants: the no-sheet refusal kept silent, and `Link` emptied.
- Two holders of one grant each hold their own: `TestTwoHoldersOfOneGrantEachHoldTheirOwn`. It kills the mutant that grants to the cast's first character.
- A refusal made before a pause is told on the paused output, and the resume does not repeat it: `TestARefusalBeforeAPauseIsToldOnThePausedOutputOnly`. The earlier Gaps line said a pause loses its refusals. It was wrong and is removed.
- `RefusedStep.Why` is named as words only. No reader branches on it yet. The first reader that must branch brings a typed reason, owned by the sheet that refuses.
- Found while pinning: an offer to a monster at its turn start does not pause the boundary. That is the existing offer path, not this PR.

## Rework on the rulebook's answers (rulebooks/dnd5e v0.337.16)

rpg-toolkit#3209 gave the rulebook the two answers the Importants waited on. This round asks them, and takes the #2039 Minors.

- Steps. `isStep` asks `status.RoleOf` and fails closed (`ErrBadStep`) on a do of no kind. No list of kinds is left in resolution. `TestEveryKindTheRulebookListsIsPlaced` walks `status.Kinds()`: every kind has a sample, is filed by its role, and every step reaches a carrier in `courier.step`. It kills the mutant that drops the grant's carrier.
- Cancel. A Stop is an answer, heard only, as it was filed before: `TestACancelIsAnAnswerHeardOnly`. The filing of a Stop did not change, so every Stop on main still stops.
- A show of What alone. The rulebook makes it a step, where the old list made it an answer that nothing read. Nothing in resolution draws a scene. It is refused `ErrStepNotHere` before anything is spent, so an author's What is never told as empty words or dropped unseen: `TestAShowOfWhatOnlyIsRefusedAndTellsNothing`. A show of nothing is `ErrBadStep`: `TestAShowOfNothingIsRefused`. A show with both a look and a step is refused at decode by the rulebook.
- Links. The courier's take, the give-status door and a cast's place ask `status.Game.ReadsLink`. There is no trial giving and no retry. `linkFilled` and its dead write to `with` are gone. The cast's place guess turned out to be redundant: its giving reaches the courier's take with its link, so the courier fills it. The block is removed.
- Saved shape. A status given under a link that it does not read no longer saves a `link` key (fed, fog_cloud): `TestAGivingWhoseStatusReadsNoLinkSavesNoLinkKey`, and the Fog Cloud place test. The burning floor, which reads its link, still saves it. This is covered by the release wipe.
- The #2039 Minors:
  - `From` and `FromLink` are pinned on a fresh giving, on an Ignore giving and on the long rest's telling.
  - The `FromLink` doc names a status held under no link.
  - `knownMirror` is one field of one output type: `CastTargetOutcome.Save` and `OnHitStatusOutcome.Contest`.
  - The law now counts a telling the call does not owe, so a phantom is caught.
  - The law carries what a paused call left untold under its frozen bytes, through the nil hook `resumeWitness` in `Resume`, so a double in a resumed call and a zero across a pause and its resume are caught (`TestTheWitnessHoldsAPauseAndItsResume`). Over the suite, 145 resumed calls are tracked, and 6 carry an owed giving that their resume tells.

Mutants killed:
- the show guard skipped;
- the grant carrier dropped;
- each link site filling always or never;
- `FromLink` emptied on a fresh giving and on an Ignore giving;
- `From` zeroed on an Ignore giving;
- the resumed call owing nothing from its pause;
- the output telling every giving twice.
