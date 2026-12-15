---
name: rulebooks/dnd5e statuses and effects
description: What statuses are for, the parts they are made of, who keeps a giving, and which clock ends it
updated: 2026-12-16
confidence: first half checked against Go declarations and cited code or tests; from “Hearing a giving” onward retained without updating
---

# Statuses and effects

**Paths:** `rulebooks/dnd5e/status/`, `rulebooks/dnd5e/effects/`,
`rulebooks/dnd5e/conditions/`, with the machine in `mechanics/effects/` and the
doors above in `rulebooks/dnd5e/resolution/` and `rulebooks/dnd5e/session/`.

## What this is for

KirkDiggler, 10 December 2026:

> we are making the composable pieces as effects and configuring a status effect that composes them into a condition

- **Holds:** `status.Compile` turns changes and maintenance into part declarations or settings on those parts, and `conditions.CompileDefinitions` checks the resulting `DefinitionLibrary` (`status/compile.go:compiler.change`, `compiler.rule`, `compiler.library`).
- **Falls short:** `when_given` and `again` are not parts: the compiler returns them separately and the giving code decides what runs and whether to replace the standing giving (`CompileOutput`, `resolution/give_status.go:GiveStatus`).

> all status should have a listener for removing itself

- **Holds:** A held `end_on` part can end the giving when damage or rest reaches its holder (`effects/end_parts.go:bindEndOnPart`, `conditions/linked_condition.go:partEnded`).
- **Falls short:** The encounter owns round deadlines and reports a lapse to the status; outside a fight there is no next-turn or turn-end-save event ([rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803); `TestALapseFiresWhenTheWorldReachesItsRound`, `encounter/clocks.go:EndTurn`, `resolution/boundary.go:boundaryTopics`).

> conditions are what we want to be a composition of effects long term.

- **Holds:** Three named rulebook conditions are lists of the same parts (Blessed, Baned and Poisoned), and a fourth, Raging, builds its own recipe for the shared effects composer (`conditions/blessed.go:blessedDescriptor`, `baned.go:banedDescriptor`, `poisoned.go:poisonedDescriptor`, `raging_definition.go:ragingDescriptor`).
- **Falls short:** The registry has 37 other named descriptors defined directly in code, such as `proneDescriptor`, plus the generic `linkedDescriptor` for authored records; neither count includes reserved refs that lack descriptors (`conditions/registry.go:descriptors`).

> a status effect could carry an animation with it so as long as the effect is active, the animation plays

- **Holds:** A `seen_as` part supplies a body or overlay ID, the sheet projects the held IDs through `SeenAs`, and the session includes that answer for observers (`TestTheSeenWordsCompileToTheSeenAsPart`, `character.Character.SeenAs`, `monster.Monster.SeenAs`, `session/conditions_seen.go:StatusShows`, `TestWhenTheGuardsStatusEndsTheSeeingPlayersRowNoLongerCarriesIt`).
- **Falls short:** This toolkit seam supplies IDs, not animation playback; what the server and the screen do with them is outside this repository (`encounter/status_shown.go:StatusShown`).

## The shapes: a part and what it is assembled of

![The base machine Recipe drawn as boxes of real fields and types, with lines to the shapes it is assembled of, the Output stored inside a State, and the rulebook piece built on the Output.](../drawings/machine-types.svg)

**Key.** Teal is machine data, gold is the output, violet is the rulebook part. Solid edges connect typed shapes; the dark dashed edge names a state (`machine.Transition.To`), the gold dashed edge carries output bytes (`machine.State.Outputs`), and the dotted edge supplies the rulebook vocabulary (`effects/vocabulary.go:machineVocabulary`, 14 beats and 14 facts, selector `holder`). A dashed box is a note, not a type.

1. No class-level fact in the rulebook vocabulary feeds `Guard.ClassLevel` (`machine/guard.go:checker.guard`, `effects/vocabulary.go:machineVocabulary`).
2. Raging is the only production effects recipe that uses `Act.AnchorRound`, `Act.DeriveTurnsActive` or `Guard.Rounds` (`conditions/raging_definition.go:ragingRecipe`).
3. No test checks that every beat in the effects vocabulary has a publisher (`effects/vocabulary.go:machineVocabulary`; contrast the particular beat tested by `TestAnEndOnSavePartAsksOnceAtItsHoldersTurnEnd`).

`BindPart` dispatches by kind, and `Assemble` runs the bound recipes for the record's holder (`effects/parts.go:BindPart`, `mechanics/effects/assembly.go:Assemble`). On a matching beat the machine tries the current state's transitions in order, runs the first whose guard passes and can write the bag before entering another state (`machine/machine.go:onBeat`). A terminal part can end just the part, its record, or the whole giving, as its end scope specifies (`conditions/linked_condition.go:partEnded`).

## One part, filled in

![A concentration recipe ends on a drop to zero, while its output asks for a save on a hit and resolution ends the giving on failure.](../drawings/a-part-in-play.svg)

**Key.** The top boxes show the values made by `bindConcentrationPart`; the lower row follows a six-point hit (`TestAStrikeOnAConcentratingCasterRunsTheCheckInside`).

1. `attachConcentration` appends the question to the hit; the recipe's only transition is for dropping to zero (`TestConcentrationDescribesOneSaveAndZeroHPDoesNotRoll`).
2. On failure, resolution publishes the owner's removal, and the binding removes the receivers (`TestAStrikeOnAConcentratingCasterRunsTheCheckInside`); on success this question removes nothing (`TestAMadeCheckRemovesNothing`).
3. This nested contest cannot suspend the hit for a reaction: `requestContest` leaves `Request.onPause` unset and `driveStep` cannot propagate a pause (`resolution/strike.go`, `resolution/step.go`).

Concentration asks for Constitution unless the part names another ability (`TestConcentrationWithNoAbilityAsksForConstitution`, `TestConcentrationWithAnAbilityAsksForThatSave`). `end_on_save` also uses `askForSave`, but can ask on a holder's turn end or landed hit and can remove on either answer as configured (`attachEndOnSave` in `effects/end_on_save_part.go`).

## Where a status and its name live

![A part has a key but no display name; the rulebook names Poisoned in code, and the Asleep site fixture supplies its own name.](../drawings/where-a-status-lives.svg)

**Key.** Teal is the vocabulary a part uses (`effects.Taken`); violet is the named rulebook condition (`poisonedDescriptor`); the bottom row follows the `asleepStatus` fixture in [`session/cannot_act_speak_test.go`](../../../rulebooks/dnd5e/session/cannot_act_speak_test.go). `CannotActError.HeldBy` carries the display names of the holds, not the keys of their parts (`CannotActError.Error`, `TestAsleepWorldAttackRefusedThenStatusEnds`).

1. The reserved `incapacitated` ref has no registered condition, but `Warding Flare` and `Wrath of the Storm` both check it (`conditions/registry.go:descriptors`, `features/warding_flare.go`, `features/wrath_of_the_storm.go`).

Of the standard refs in `refs/conditions.go`, the registry implements `poisoned` and `prone`; `blinded`, `charmed`, `deafened`, `frightened`, `grappled`, `incapacitated`, `invisible`, `paralyzed`, `petrified`, `restrained`, `stunned` and `exhaustion` have no descriptor (`conditions/registry.go:descriptors`). A site can write `notice`, as well as `act`, `move` and `speak` (`status/held_back.go:heldBack`, `effects/cannot.go:takenWords`); the doors for acting and speaking are exercised separately (`TestCannotActOnlyStillSpeaksPlainButNotRolled`, `TestAsleepRolledLineCannotSpeakBeforeCannotAct`).

## One giving, two records

![One giving links its keeper's record to receiver records, and a giver-kept status has one resolution request with an answer for each receiver.](../drawings/a-giving.svg)

**Key.** A **giving** is one application: the coordinator record owns the shared lifetime; each recipient record carries the receiver's local parts (`conditions/linked_data.go:LinkedRole`). In an ordinary site status the receiver also keeps the coordinator; in a giver-kept status `status.Compile` selects the giver (`TestCompileWithKeptByGiverPutsTheGivingOnItsUser`). The session uses `IsHeldByHolder`, not a guess based on which sheet contains the record (`session/statuses.go:heldStatusIDs`, `session/status_landing.go:heldFacts`). It tells a receiver at the address returned by resolution even when a restart adds no attachment (`TestKeptGivingR1TellsAtTheReceiversRecord`, `resolution/give_status.go:GiveStatusReceiverOutcome`).

**Recorded behavior, not chosen rules:**

1. Two givers get two application IDs; two +5 maximum-hit-point benefits give +10 (`TestKeptGivingTwoGiversExistingRule`).
2. A changed-set restart removes the old giving before delivering its replacement, so a retained character's current hit points can be capped at the maximum without the old benefit (`resolution/give_status_group.go:startKeptGiving`, `character/character.go:onConditionRemoved`).
3. Adjacent due grants from the same creature and state can be grouped across entries when the receivers do not overlap (`session/statuses.go:dueGroups`, `dueUnit`).
4. The site loader keeps its own top-level status word list, including `kept_by`, apart from the rulebook's compiler table (`encounter/dungeonspec/statuses.go:statusWords`, `status/words.go:table`).

For a kept blessing with `ends_on: damaged`, damage to the keeper ends every receiver's record; damage to a receiver does not ([Kathy's blessing](../../../rulebooks/dnd5e/status/testdata/stories/kathy_keeps_a_blessing_up_for_alice.txt)). When the last receiver leaves, `until_empty` ends the keeper's record (`TestAKeptStatusWhoseReceiverIsRemovedLeavesNothingOnItsKeeper`).

A kept giving needs a giver with a sheet: a prop or a table that lacks one cannot give it (`TestKeptGivingFromAPropRefusesWithTheGiverReason`, `TestKeptGivingFromATableRecordsTheGiverReason`). A giving that puts no record on a sheet, or restarts without adding an attachment, can still count as given via `ConditionGivenEvent`; an ignored repeat does not (`resolution/give_status.go:GiveStatusOutput`, `TestAStatusThatHoldsNothingIsGivenEveryTime`). A keeper who only holds the coordinator record is not a receiver of that giving (`TestAGivenPartIsNotEndedByTheCoordinatorsRecordOfTheNamedThing`).

## Glossary

| Term | Meaning | Carried by / proof |
|---|---|---|
| **Status** | Authored name, compiled parts if it holds anything, and separate instructions for giving it. | `status.CompileOutput` |
| **Word** | A term content may write in a particular place, with allowed values and a plain label. | `status/words.go:entry`, `table`, `Words` |
| **Definition library** | JSON containing keyed parts, benefit sets and definitions. | `conditions.DefinitionLibrary` |
| **Part** | One independently bound piece of a status, such as an ending on damage. | `effects.PartDeclaration`, `BindPart`, `bindEndOnPart` |
| **Part kind** | The name that selects a part's validation and binding. | `generic.KindName`, `effects/kinds.go:kindTable` |
| **Recipe** | A machine's data: states, transitions, a bag and optional trackers. | `machine.Recipe`, `machine.State` |
| **Machine** | A recipe running for a holder; it reacts to beats and moves between states. | `machine.Machine`, `Apply`, `onBeat` |
| **Bag** | A recipe's named state values, cloned into the saved machine blob. | `machine.Bag`, `Machine.ToBlob` |
| **Beat** | A named occurrence a part can react to, such as a rest or its holder's turn end. | `machine.Beat`, `effects/vocabulary.go:machineVocabulary` |
| **Fact** | A value a guard can read from the event or query, such as the ID of what was given. | `machine.FactName`, `FactSpec`, `effects/vocabulary.go:machineVocabulary` |
| **Guard** | A test for whether a transition or output applies. | `machine.Guard`, `machine.Transition.When`, `generic.Output.When` |
| **Giving (application)** | One lifelong association between a keeper's record and its receiver records, as described above. | `conditions.ApplicationSpec`, `PreparedApplication` |
| **Coordinator** | The giving's own record. | `conditions.LinkedCondition` with `LinkedCoordinator` |
| **Recipient** | A receiver's record. | `conditions.LinkedCondition` with `LinkedRecipient` |
| **Keeper** | The member who holds the coordinator; a receiver's description can name a different keeper. | `conditions.Display.Keeper`, `DescribeCondition` |
| **Group** | Another giving of a named group by the same keeper replaces the standing giving of that group; the group comes from the parts, not saved state. | `effects.PartCapabilities.Group`, `conditions/linked_condition.go:sharesGroup`, `buildLinked` |
| **Seen as** | The body ID from the last applicable held status, and overlays deduplicated by ID. | `conditions.SeenAs`; `TestTheBodyPlaysTheOneGivenLastAndTheEarlierOneWaits`, `TestWhatIsDrawnOnTheGuardIsCarriedBesideWhatHisBodyDoes` |
| **Held-back word** | A word or value the rules implement but the site compiler path refuses. | `status/held_back.go:heldBack`, `checkReleased` |
| **Follow-up** | A pending question a part appends for the publisher to answer, such as a saving throw. | `events.FollowUp`, `effects/save_question.go:askForSave`, `resolution/damagetaken.go:runFollowUps` |

## Two clocks

![A status counts its holder's fight turns in its own parts, while the encounter keeps world-round deadlines and reports when they expire.](../drawings/two-clocks.svg)

**Key.** `TurnEndEvent.Round` is a fight round; `Encounter.WorldRound()` is the world clock's high-water mark (`events/events.go:TurnEndEvent`, `encounter/clocks.go:WorldRound`). `ArmStatusLapse` sets a deadline at that high-water plus the requested rounds; the table keeps deadlines, not a bag value that must change each round (`encounter/status_lapse.go:ArmStatusLapse`). World time advances in free roam and in fights; a rest can cross a deadline in one jump (`TestCoffeeRoundsWorldPacesAndCheckedLines`, `TestCoffeeRoundsCupAndEndingInsideFightRounds`, `TestCoffeeRoundsRestJumpsPastTheNamedCount`).

1. Outside a fight no turn is announced, so neither an ending on the holder's next turn nor a save at its turn end happens there ([rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803); `encounter/clocks.go:EndTurn`, `resolution/boundary.go:boundaryTopics`, `effects/end_on_save_part.go:attachEndOnSave`).

A site's `until: { rounds: 3 }` is a world-round count, not a choice of units (`TestSiteRoundCountsStillRefuseTurnsAndRequireRounds`; `session/statuses.go:untilOf`). A record publishes `StatusRoundCountChangedEvent`; resolution puts it in its output as `StatusRoundCountChange`, and the session arms or scales the encounter's count (`conditions/linked_condition.go:partChanged`, `resolution/resolve.go:Resolve`, `session/land.go:landStatusRoundCounts`). `ScaleStatusLapse` answers whether the timer existed and its remaining rounds; halving one remaining round ends it in that same giving (`encounter/status_lapse.go:ScaleStatusLapse`, `TestCoffeeRoundsWithOneLeftEndsInTheCupVerb`). At a deadline the session sends `resolution.Lapse` and the boundary publishes `StatusLapsedEvent` for that same count (`session/announcer.go`, `TestBoundaryPublishesTheNamedLapse`).

The coffee words can run side by side: `ends_after_given` with `rounds` starts its own named count only once per giving; `rounds_halve_when_given` halves only the giving's own count each time a matching giving counts, rounding down (`TestCoffeeRoundsSecondFreshCupDoesNotMoveTheNamedDeadline`, `TestCoffeeRoundsTwoFreshCupsScaleTheRemainingCount`, `TestCoffeeRoundsImmediateScaleAndNamedCountOnTheSameCup`). A cup that puts nothing on a sheet can start the named count (`TestCoffeeThatHoldsNothingStartsTheNamedCount`).

## Hearing a giving

A status can wait for another status to be given: `ends_when_given`,
`ends_after_given` and `turns_halve_when_given` all listen on the `condition_given`
beat. The beat fires from `ConditionAppliedEvent`, and a fact, `given.condition`,
carries the id of what was given. For a status a site wrote, the id is the one on
the record's origin; for a condition of the rules, it is the id of its ref.

One giving raises one event **per record**: first for the giving's own record,
then for each receiver's record. A part that counted both would count a giving
twice. The rule is that **"given" means being a recipient**: a part hears a giving
once, from the receiver's record. The guard that says so is written once, as
`givenAsRecipient` in `effects/vocabulary.go`, and every part that listens for a
giving takes its guard from there, so a new listener cannot forget it. A keeper is
not given what she keeps up: her own record's event is about her, but it is the
giving's own record, so it is not heard. The story
[`a_keeper_is_not_given_what_she_keeps.txt`](../../../rulebooks/dnd5e/status/testdata/stories/a_keeper_is_not_given_what_she_keeps.txt)
shows Kathy staying Cursed while she keeps the blessing up for Alice, and the
curse lifting when Bob gives it to her.

A part also hears only what is given after it is held, and only its own holder's
givings.

## A save at a turn's end

Diagram 4 follows one saving throw: the giver's save, a status that its holder may
throw off with a constitution save at the end of each of its turns, where a success
ends it. A status's own `save_when` may instead ask when its holder takes damage and may
end on a failure; this section follows the giver's case, which is the part's default.

```mermaid
sequenceDiagram
    participant X as Resolution boundary
    participant B as Event bus
    participant D as The duration part
    participant Q as The end_on_save part
    participant V as The saving throw
    participant T as ApplicationBinding

    X->>B: the turn ends (TurnEndTopic)
    B->>D: beat turn_end, about the holder: the count goes down
    X->>B: the turn's checks (TurnEndChecksTopic, no follow-ups yet)
    B->>Q: about the holder: append one FollowUp
    Q-->>X: FollowUp (saver, ability, difficulty, OnSuccess names the owner, reason "saved")
    X->>V: roll the saving throw (requestSave)
    V->>B: SavingThrowChain gathers held advantage and disadvantage parts
    V-->>X: success or failure
    X->>B: on a success, remove the owner (reason "saved")
    B->>T: the giving ends
```

Notice the order. A turn's end is published first, so a count of turns runs before
anything is asked; when the count reaches its last turn the giving ends and the
saving part is gone before it could ask. Then the checks topic is published with
an empty list, and a held part appends its question to it. The question is data:
a saver, an ability, a difficulty and what each answer does. The part never rolls.
`boundaryMachine.turnEndChecks` in `resolution/boundary_checks.go` refuses a
malformed question before anything rolls, then rolls each question in the order
asked through `requestSave`, which makes a real saving throw. That roll folds the
saving-throw chain, so a disadvantage held by the saver changes it, as it does any
other saving throw. The answer the roll gives publishes the removal that answer
names, if it names one. For the giver's save a success names the owner and a failure
names nothing; a status's `save_when` may say the reverse.

The bench the stories use does not roll a real saving throw: it rolls the die a
story gives and removes, and says so in a closing line.

## A save on a hit

A hit works the same way with a different event. The resolution publishes the
damage as a pointer event (`DamageTakenTopic`), and a held part appends its
question to it: the `concentration` part, or an `end_on_save` part set to ask when
its holder takes damage. `runFollowUps` in `resolution/damagetaken.go` then answers
each question in the order asked.

Which path a question takes is decided by its **cause**, the reason written on
the question when it is asked (`events.SaveCause`), and by nothing else:

- **A concentration question** (its cause's trigger is concentration) is rolled
  as a contest (`followUpContest`). A failure removes the giving's owner. A save
  that is made is told to players as a concentration check, and a failed one as
  a concentration break (`checksFrom` and `isConcentration` in
  `resolution/concentration.go`).
- **Any other question** is rolled by the same code a turn's end uses
  (`answerSave` in `resolution/boundary_checks.go`): a real saving throw, then the
  removal the answer names, on a success or on a failure. Its roll stays on the
  hit's outcome and is not told as concentration, whether or not the saver also
  concentrates on something.

So a keeper who sings and concentrates is asked two saves by one hit, each
answered for its own status. This assumes the part that asks marks its question
truthfully: the `concentration` part marks every question it asks as
concentration, whichever ability it asks for, and no other part does.

Two things stop here. A roll that is not concentration is kept and not told to
players. A status that a hit's save ends is removed from the sheets, and a
strike's outcome carries no list of what ended, so that ending is not told
either.

## A status says itself

Every part can say what it does in plain words. `effects.SayPart` returns three
phrases: what the part **does** while held, what **ends** the status, and what it
has **left**. `effects.SayEndReason` turns an ending's reason into words: `damaged`
is "when its holder takes damage", `duration` is "its turns ran out". A reason that no part declares is an
author's own and is said as written.

`conditions.DescribeCondition` collects those phrases for one held record into
`DescribeConditionOutput`: the `Display` (a name, an old one-sentence `Detail`,
and for a receiver of a kept status the `Keeper`), then `Does`, `Ends` and `Left`.
The `Detail` sentence is what the layers above read today; the new fields are
read by the story bench. Each story's "holds" lines are this read-back.

A test walks every part kind and requires that every reason a part's recipe can
end with has words of its own, so a new part cannot ship an ending the read-back
cannot say.

## The rulebook's own conditions from the same parts

A condition of the rules can be written in Go as a list of the same parts. Blessed
and Baned (`blessed.go`, `baned.go` in `conditions/`) and Poisoned (`poisoned.go`)
are each a `namedLinkedDescriptor` with a fixed list of part declarations, and
each is registered in the `descriptors` list in `conditions/registry.go`.
Poisoned's three parts are disadvantage on its holder's attacks, disadvantage on
its holder's ability checks, and `end_when_given` the id `antidote`. It holds no
length: how long it lasts is the giver's, written in the giving's own record.

Because the parts are the ones an author's words compile to, such a condition
reads in the same words, ends by the same events, and is saved and loaded the same
way. The story
[`poisoned_and_its_cure.txt`](../../../rulebooks/dnd5e/status/testdata/stories/poisoned_and_its_cure.txt)
shows it given through a real giving and ended by its cure.

## The layers

Diagram 5 shows which layer owns what. An arrow points from a layer to the layer
it depends on, and only points down.

```mermaid
flowchart TD
    session["session: refuses a site's status the rules refuse (CheckContent) and asks for the giving (askStatus)"]
    resolution["resolution: gives a status (GiveStatus), publishes a turn's end and its checks, rolls the saving throws"]
    status["status: turns an author's words into a library (Compile) and publishes the words (Words)"]
    conditions["conditions: records of a giving, who holds which (BindDefinition, ApplicationBinding), and the read-back (DescribeCondition)"]
    effects["effects: the part kinds, the beats and facts, how a part says itself (kindTable, SayPart)"]
    machine["mechanics/effects: the machine, assemblies and lifetimes (knows no rulebook)"]

    session --> resolution
    session --> status
    resolution --> status
    resolution --> conditions
    status --> conditions
    conditions --> effects
    effects --> machine
```

The diagram shows the dependencies that carry a status. `resolution` and
`session` also import `conditions` and `effects` directly, and `conditions`
imports `mechanics/effects` beside `effects`; no arrow points up.

Each layer owns one thing here. `mechanics/effects` owns the machine: states,
transitions, a bag, and how a part ends; it knows nothing about D&D. `effects`
gives the machine the rulebook's meanings: what a beat is, what a fact is, what
each kind does. `conditions` owns the giving: which member holds which record, how
a giving is admitted, delivered, saved and ended, and how a record is read back.
`status` owns the author's words and the list of what a site may write.
`resolution` owns the moments: giving a status, a turn's end, a saving throw.
`session` owns the host's door.

**What the session does with a status today.** The session compiles every status a
site can give with `status.Compile` and `CheckContent` refuses a status the rules
refuse, before a launch. When it gives a status it passes the giver's rounds from
a site's grant and nothing else: it sets neither a count of turns nor a saving
throw. It passes no `AllowUnreleased`, so a site that writes a held-back word is
refused with a sentence that says the word is built in the rules and not yet
released. The words stop at that line: they work in this module's tests and stories
and are not offered to sites until released.

## Where each rule lives

| Rule | Where | Pinned by |
|---|---|---|
| A count of turns runs before a save is asked at one turn's end | `boundaryMachine.at` in `resolution/boundary.go` publishes the turn's end, then calls `turnEndChecks` | story `the_count_runs_out_first.txt`; test `TestStoryTheCountRunsOutFirst` |
| Only its holder's turns count a count. This assumes turns happen in a fight, which is the only place a turn ends today | the turn-end transitions of `bindDurationPart` in `effects/duration_part.go` | story `drunk_six_turns.txt`; test `TestAnAfterGivenPartCountsOnlyItsHoldersTurns` |
| A hit that drops its holder to zero also damages it | one `DamageTakenEvent` fires both beats, `BeatDamageReceived` and `BeatDroppedToZero`, in `effects/vocabulary.go` | tests `TestAHitThatDamagesAndDropsToZeroEndsAStatusWithBothEndingsOnce`, `TestTheReasonOfAHitThatDamagesAndDropsToZeroIsTheFirstEndingHeld` |
| A hit of no damage does not count as damage | the `BeatDamageReceived` subject in `effects/vocabulary.go` ignores an amount of zero or less | story `damaged_ends_it.txt`; test `TestAnEndOnDamagedPartIsNotEndedByAHitForNothing` |
| A second cup does not restart a count | the `counting` state of `bindEndAfterGivenPart` has no transition on the giving beat | story `a_second_cup_changes_nothing.txt`; test `TestAnAfterGivenPartDoesNotRestartWhenTheNameIsGivenAgain` |
| Each cup halves what is left; an odd number rounds down; with one left it ends | `bindDurationPart` with `halved_by` | stories `every_cup_halves_again.txt`, `coffee_on_the_last_turn.txt`; tests `TestADurationHalvesWhatIsLeftWhenItsHolderIsGivenTheName`, `TestADurationWithOneLeftEndsWhenItsHolderIsGivenTheName` |
| "Given" means being a recipient: a giving is heard once, from the receiver's record | `givenAsRecipient` in `effects/vocabulary.go` | story `a_keeper_is_not_given_what_she_keeps.txt`; tests `TestAGivenPartIsNotEndedByTheCoordinatorsRecordOfTheNamedThing`, `TestADurationIsHalvedOncePerGivingNotOncePerRecord` |
| A part hears only what is given after it is held | the part subscribes when it is bound | story `blessing_first.txt`; test `TestAPartDoesNotHearWhatWasGivenBeforeItWasAttached` |
| A status kept up by its giver ends by the keeper's events | `BindDefinition` in `conditions/definition_bind.go`; `library` in `status/compile.go` | stories `kathy_keeps_a_blessing_up_for_alice.txt`, `the_keeper_rests.txt`; test `TestAKeptStatusReadsItsKeeperAndTheKeeperHoldsItsEndings` |
| A keeper keeps one giving of a group: a new giving of the group by the same keeper replaces the older; another keeper's, another group's and a concentration's do not | `sharesGroup` in `conditions/linked_condition.go`, used by `prepareApplication`, `validateCoordinator` and `BindApplications` | stories `one_song_at_a_time.txt`, `a_song_and_a_spell_together.txt`, `two_singers.txt`; tests `TestAGivingReplacesTheSameKeepersOlderOfItsGroupAndNoOther`, `TestTwoStandingOfOneGroupAreRefusedByTheGroupsSentence` |
| The body plays the one thing given last; the earlier one plays again when it ends; what is drawn stacks and each thing is drawn once | `SeenAs` in `conditions/seen_as.go`, reading the held list, which keeps giving order through a save and a load | stories `one_thing_at_a_time_for_the_body.txt`, `drunk_and_on_fire.txt`, `on_fire_and_poisoned.txt`; tests `TestTheBodyPlaysTheOneGivenLastAndTheEarlierOneWaits`, `TestTheSeenAnswersSurviveASaveAndALoad` |
| A giving ends when its last receiver has left | `bindUntilEmptyPart` in `effects/end_parts.go` | test `TestAKeptStatusWhoseReceiverIsRemovedLeavesNothingOnItsKeeper` |
| A cure ends only the receiver's record, not the giving | the end scope `EndAttachment` of Poisoned's `cure` part; `partEnded` in `conditions/linked_condition.go` | story `poisoned_and_its_cure.txt` |
| A hit-based save asks only about its holder's landed hits, and the answer it names ends it | `attachEndOnSave` in `effects/end_on_save_part.go` | stories `a_song_a_hit_may_break.txt`, `she_sings_and_concentrates.txt`, `a_fear_thrown_off_when_struck.txt`; tests `TestAHitBasedEndOnSavePartAsksOnlyAboutItsHoldersLandedHits`, `TestAnEndOnSavePartAsksOnAHitWithANumberAndEndsOnASuccess` |
| A save at a turn's end asks only about its holder | `attachEndOnSave` in `effects/end_on_save_part.go` | story `she_throws_it_off.txt`; test `TestAnEndOnSavePartDoesNotAskAtAnotherMembersTurnEnd` |
| Which answer ends the status is the part's setting (`ends_on`): by default a success ends it and a failure changes nothing; a status may say a failure ends it, and the other answer then changes nothing. The question names the consequence of each answer and `rollCheck` in `resolution/boundary_checks.go` delivers the one the roll gives | the `OnSuccess` and `OnFailure` of the question built in `effects/save_question.go` | stories `she_throws_it_off.txt` (a success ends it), `a_song_a_hit_may_break.txt` (a failure ends it), `a_fear_thrown_off_when_struck.txt`; tests `TestAnEndOnSavePartAsksOnceAtItsHoldersTurnEnd`, `TestAnEndOnSavePartAsksAtATurnEndAndEndsOnAFailure` |
| Every reason a part ends with has its own words | `SayEndReason` in `effects/say_part.go` | tests `TestEveryDeclaredReasonSaysItselfByItsExactWords`, `TestEveryReasonAPartCanEndWithHasWordsOfItsOwn` |
| A held-back word is refused at a site | `checkReleased` in `status/held_back.go` | tests `TestEachHeldBackWordIsRefusedByDefaultAndCompilesBelowTheLine`, `TestTheHeldBackListIsPinnedExactly` |

## Further reading

- [`status/README.md`](../../../rulebooks/dnd5e/status/README.md): the way in, with
  every word and the reading order.
- [`effects/README.md`](../../../rulebooks/dnd5e/effects/README.md): the part
  vocabulary and the source map.
- [`mechanics/effects/README.md`](../../../mechanics/effects/README.md): the
  machine.
- [`rulebook-dnd5e.md`](rulebook-dnd5e.md): the rulebook module as a whole.
- The lane's issue: https://github.com/KirkDiggler/rpg-project/issues/1670
