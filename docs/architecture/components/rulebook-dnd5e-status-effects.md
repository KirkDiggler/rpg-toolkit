---
name: rulebooks/dnd5e statuses and effects
description: How an author's status becomes records on sheets, runs as state machines, hears events, asks for saving throws, ends, and says itself in words — followed from the words to the ending
updated: 2026-12-11
confidence: high — each rule in the last table is pinned by a named test or story file
---

# Statuses and effects

**Paths:** `rulebooks/dnd5e/status/`, `rulebooks/dnd5e/effects/`,
`rulebooks/dnd5e/conditions/`, with the machine in `mechanics/effects/` and the
doors above in `rulebooks/dnd5e/resolution/` and `rulebooks/dnd5e/session/`.

## One part, filled in

![A concentration recipe ends on a drop to zero, while its output asks for a save on a hit and resolution ends the giving on failure.](../drawings/a-part-in-play.svg)

**Key.** The top boxes show the values made by `bindConcentrationPart`; the lower row follows a six-point hit (`TestAStrikeOnAConcentratingCasterRunsTheCheckInside`).

1. `attachConcentration` appends the question to the hit; the recipe's only transition is for dropping to zero (`TestConcentrationDescribesOneSaveAndZeroHPDoesNotRoll`).
2. On failure, resolution publishes the owner's removal, and the binding removes the receivers (`TestAStrikeOnAConcentratingCasterRunsTheCheckInside`); on success this question removes nothing (`TestAMadeCheckRemovesNothing`).
3. This nested contest cannot suspend the hit for a reaction: `requestContest` leaves `Request.onPause` unset and `driveStep` cannot propagate a pause (`resolution/strike.go`, `resolution/step.go`).

Concentration asks for Constitution unless the part names another ability (`TestConcentrationWithNoAbilityAsksForConstitution`, `TestConcentrationWithAnAbilityAsksForThatSave`). `end_on_save` also uses `askForSave`, but can ask on a holder's turn end or landed hit and can remove on either answer as configured (`attachEndOnSave` in `effects/end_on_save_part.go`).

## Glossary

Each term is explained once, with the type that carries it.

| Term | Meaning | Carried by |
|---|---|---|
| **Status** | A name and a list of pieces an author writes: what it changes, what ends it, what it does when given | `status.CompileOutput` |
| **Word** | One thing an author may write, in one place, with its allowed values and its plain label. Words are rows of one table | `entry` rows of `table` in `status/words.go`; listed by `status.Words` |
| **Definition library** | The compiled form of a status: named parts, benefit sets and definitions in JSON | `conditions.DefinitionLibrary` |
| **Part** | One independent piece of behaviour with its own state: "disadvantage on attacks", "end at a rest", "count four turns" | `effects.PartDeclaration` |
| **Part kind** | The meaning a part has, named by a string such as `duration` or `end_on`. Each kind has one row saying how to validate and bind it | `generic.KindName`, rows of `kindTable` in `effects/kinds.go` |
| **Recipe** | A small state machine written as data: states, transitions between them, and a bag. A part builds one | `machine.Recipe` |
| **Machine** | A recipe running for one holder. It listens to beats and moves between states | `machine.Machine` |
| **Bag** | The few named values a recipe keeps (a count, a flag). It is what a part saves | `machine.Bag` |
| **Beat** | A named occurrence a transition can listen to: a turn's end, a rest, damage landing, a status being given | `machine.Beat`; the rulebook's beats are constants in `effects/vocabulary.go` |
| **Fact** | A value a guard can read from the event that fired a beat, such as which status was given | `machine.FactName`; read by `machineVocabulary` in `effects/vocabulary.go` |
| **Guard** | A condition on a transition: a fact or a bag value compared with a number or text | `machine.Guard` |
| **Giving (application)** | One status given once: its own record and its receivers' records, sharing one lifetime | `conditions.ApplicationSpec`, `conditions.PreparedApplication` |
| **The giving's own record (coordinator)** | See above | `conditions.LinkedCondition` with role `LinkedCoordinator` |
| **A receiver's record (recipient)** | See above | `conditions.LinkedCondition` with role `LinkedRecipient` |
| **Keeper** | The member who holds the giving's own record of a status kept up by its giver | `Display.Keeper`, `status.CompileOutput.KeptByGiver` |
| **Group** | A name a keeper keeps one giving of: a new giving of the group by the same keeper replaces the older. Concentration is the group `concentration`; another is claimed by the part kind `one_at_a_time`. Worked out from a record's parts, never saved | `effects.PartCapabilities.Group`, `LinkedCondition.group` in `conditions/linked_condition.go` |
| **Seen as** | How a held status says its holder is seen: what the body does (one at a time; the status given last plays, and the earlier one plays again when it ends) or what is drawn on it (these stack, each once). A part that only answers a question, like `cannot` | `effects.KindSeenAs`, `conditions.SeenAs`, `Character.SeenAs`, `Monster.SeenAs` |
| **Held-back word** | A status word or value built in the rules and refused at sites until it is released | `status.HeldBack`, the list `heldBack` in `status/held_back.go` |
| **Follow-up** | A question a held part appends to an event for the layer above to answer, such as a saving throw to roll | `events.FollowUp` |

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
