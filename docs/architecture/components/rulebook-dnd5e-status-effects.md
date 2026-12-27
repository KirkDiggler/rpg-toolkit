---
name: rulebooks/dnd5e statuses and effects
description: What statuses are for, the parts they are made of, who keeps a giving, and which clock ends it
updated: 2026-12-16
confidence: drawings read from Go declarations; behavior is cited in the proof tables
---

# Statuses and effects

**Paths:** `rulebooks/dnd5e/status/`, `rulebooks/dnd5e/effects/`,
`rulebooks/dnd5e/conditions/`, with the machine in `mechanics/effects/` and the
doors above in `rulebooks/dnd5e/resolution/` and `rulebooks/dnd5e/session/`.

## What this is for

KirkDiggler, 10 December 2026:

> we are making the composable pieces as effects and configuring a status effect that composes them into a condition

- **Holds:** The compiler turns changes and endings into **parts**—pieces of behavior, such as ending on damage—or settings on those parts, then checks the resulting definition library.
- **Falls short:** `when_given` and `again` are not parts: the code that gives the status decides what to do on the first and later givings.

> all status should have a listener for removing itself

- **Holds:** A part can end the giving when its **holder**, the member whose sheet carries its record, rests or takes damage. A fresh next-turn status given in a fight ends at the holder's turn start; a fresh giving in free roam arms a deadline at the next rise of the world clock.
- **Falls short:** [Outside a fight no turn end is announced](https://github.com/KirkDiggler/rpg-project/issues/1803), so a part that asks for a save at turn end still rolls nothing there.

> conditions are what we want to be a composition of effects long term.

- **Holds:** Blessed, Baned and Poisoned use lists of the same parts a site can use, while Raging builds its own recipe for the shared effects package that assembles recipes into running parts.
- **Falls short:** Thirty-seven other named entries in the registry are written directly in Go, alongside the generic entry for authored records; reserved IDs with no implementation are not included in those counts.

> a status effect could carry an animation with it so as long as the effect is active, the animation plays

- **Holds:** A `seen_as` part supplies a body or overlay ID, and the session passes the sheet's answer to the observers who can see that member.
- **Falls short:** The toolkit supplies IDs, not animation playback; what the server and screen do with them is outside this repository.

<details><summary>Proof: 13 claims</summary>

| Claim | Proof |
|---|---|
| Changes and maintenance produce or configure parts; the definition library is checked. | `status/compile.go:compiler.change`, `compiler.rule`, `compiler.library`; `conditions.CompileDefinitions` |
| `when_given` and `again` are separate from parts and are interpreted by the giving path. | `status/compile.go:CompileOutput`; `resolution/give_status.go:GiveStatus` |
| An end-on part can end a giving when its holder rests or takes damage. | `effects/end_parts.go:bindEndOnPart`; `conditions/linked_condition.go:partEnded` |
| A fresh next-turn status given in a fight ends at its holder's turn start, not the start of the round. | `TestNextTurnR3RoundWrapDoesNotEndBeforeHoldersTurn` |
| Outside a fight a fresh next-turn status ends on the next rise of the world clock. | `TestNextTurnR1PlainLineEndsAtOneWait`; `TestNextTurnR2EndsOnSixthStep` |
| A world round can end a next-turn status, but does not supply a turn-end save. | `TestNextTurnR1PlainLineEndsAtOneWait`; `TestOutsideAFightNothingAsksForTheSave`; rpg-project#1803 |
| Blessed, Baned and Poisoned are named definitions using the same parts. | `conditions/blessed.go:blessedDescriptor`; `baned.go:banedDescriptor`; `poisoned.go:poisonedDescriptor` |
| Raging is composed from a hand-written recipe, not a list of site-style part declarations. | `conditions/raging_definition.go:ragingDescriptor`, `bindRaging`, `ragingRecipe` |
| The registry also has 37 directly coded named descriptors and one generic authored-record descriptor; reserved refs are not descriptors. | `conditions/registry.go:descriptors` (42 entries, less the 3 named part lists, Raging, and generic linked) |
| The seen-as part supplies body or overlay IDs; character and monster sheets project these into observer-facing status data. | `TestTheSeenWordsCompileToTheSeenAsPart`; `character.Character.SeenAs`; `monster.Monster.SeenAs`; `session/conditions_seen.go:StatusShows`; `TestWhenTheGuardsStatusEndsTheSeeingPlayersRowNoLongerCarriesIt` |
| The toolkit surface carries presentation IDs, not animation playback. | `encounter/status_shown.go:StatusShown` |
| A part is one piece of behavior, such as ending on damage. | `effects/parts.go:PartDeclaration`; `effects/end_parts.go:bindEndOnPart` |
| A holder is the member whose sheet carries the record. | `conditions/linked_condition.go:LinkedCondition`, `buildLinked`; `events/events.go:ConditionAddress` |

</details>

## The shapes: a part and what it is assembled of

![The base machine Recipe drawn as boxes of real fields and types, with lines to the shapes it is assembled of, the Output stored inside a State, and the rulebook piece built on the Output.](../drawings/machine-types.svg)

**Key.** Solid lines leave fields that hold the indicated shape. The dark dashed line names a state, the gold dashed line carries an output as bytes, and the violet dashed lines show how the rulebook supplies the vocabulary and builds its part on `Output`. A dashed box is a note. The vocabulary supplies **beats**, named events such as a rest, and facts the machine can read.

1. The vocabulary supplies no class-level fact for the class-level guard.
2. Raging is the only production effects recipe that uses the three marked round operations.
3. No test checks that every beat in the effects vocabulary has a publisher.

The part's kind decides how to bind it to the holder. When a beat matches, the machine tries the state's transitions in order and runs the first whose guard passes; it can change the bag before changing states. A part's end scope says whether it ends itself, its record, or the whole giving.

<details><summary>Proof: 14 claims</summary>

| Claim | Proof |
|---|---|
| The recipe holds typed shapes, the state carries output bytes, and a rulebook part builds on the output. | `mechanics/effects/machine/recipe.go:Recipe`, `State`; `mechanics/effects/output.go:Output`; `effects/parts.go:PartDeclaration`, `BindPart` |
| A transition names its destination by string. | `mechanics/effects/machine/recipe.go:Transition`; `machine/machine.go:onBeat` |
| The vocabulary supplies beats and facts to the machine. | `effects/vocabulary.go:Bind`, `machineVocabulary`; `mechanics/effects/machine/vocabulary.go:Vocabulary` |
| There are 14 beats, including turn_end and rest. | `effects/vocabulary.go:machineVocabulary`, `BeatTurnEnd`, `BeatRest` |
| There are 14 facts, including action.melee. | `effects/vocabulary.go:machineVocabulary`, `FactMelee` |
| `holder` is the selector for the effects vocabulary. | `effects/vocabulary.go:typedBeat`, `Holder`, `machineVocabulary` |
| No class-level fact in the rulebook's vocabulary feeds the class-level guard. | `mechanics/effects/machine/guard.go:checker.guard`; `effects/vocabulary.go:machineVocabulary` |
| Only the Raging production recipe uses the three flagged round operations in this effects machine. | `conditions/raging_definition.go:ragingRecipe`; production uses of `AnchorRound`, `DeriveTurnsActive`, `RoundsLeaf` |
| No test checks the existence of a publisher for every registered effects beat. | `effects/vocabulary.go:machineVocabulary`; contrast `TestAnEndOnSavePartAsksOnceAtItsHoldersTurnEnd` and effects test inventory |
| BindPart dispatches on the kind; the assembly runs the recipes for the holder. | `effects/parts.go:BindPart`; `mechanics/effects/assembly.go:Assemble` |
| A machine runs the first applicable current-state transition, updating the bag before a move. | `mechanics/effects/machine/machine.go:onBeat` |
| A terminal part's scope decides whether it ends itself, the record or the whole giving. | `conditions/linked_condition.go:partEnded`; `mechanics/effects/assembly.go:partEnded` |
| The rulebook declaration has the same four named fields as Output, plus Key and OnTerminal. | `mechanics/effects/output.go:Output`; `rulebooks/dnd5e/effects/parts.go:PartDeclaration` |
| A beat is a named event, such as a rest. | `mechanics/effects/machine/recipe.go:Beat`; `effects/vocabulary.go:BeatRest` |

</details>

## One part, filled in

![A concentration recipe ends on a drop to zero, while its output asks for a save on a hit and resolution ends the giving on failure.](../drawings/a-part-in-play.svg)

**Key.** Teal and gold row links show fields holding their shapes, the dark row link names the terminal state, and slate links leave headers to show what happens next. The muted `values` tag marks an example, not a list of field types. The lower row follows a six-point hit that does not drop the holder to zero.

1. The output asks for the save when it can react; the recipe itself only reacts to dropping to zero.
2. On a failed save, resolution removes the giving's own record and the binding removes its receivers before resolution records the outcome; a successful save removes nothing.
3. This nested contest cannot stop the hit to wait for a reaction.

Concentration uses Constitution unless the part names another ability. An `end_on_save` part can instead ask at the holder's turn end or on a landed hit, and it can end the giving on either answer.

<details><summary>Proof: 44 claims</summary>

| Claim | Proof |
|---|---|
| Concentration ends on dropping to zero; a hit can instead ask for a save and failure ends the giving. | `TestACasterDroppedToZeroLosesTheSpellWithNoRoll`; `TestAStrikeOnAConcentratingCasterRunsTheCheckInside` |
| Recipe.Ref copies the binding input Ref. | `effects/concentration_part.go:bindConcentrationPart` |
| Recipe.Initial is `active`. | `bindConcentrationPart`; `effects/duration_part.go:partStateActive` |
| The bag is empty. | `bindConcentrationPart` |
| The recipe declares no trackers. | `bindConcentrationPart` |
| The only states are active and ended. | `bindConcentrationPart`; `effects/duration_part.go:partStateActive`, `partStateEnded` |
| Active carries one output. | `bindConcentrationPart` |
| Active carries one transition. | `bindConcentrationPart` |
| Active is not terminal. | `bindConcentrationPart` |
| Ended is terminal. | `bindConcentrationPart` |
| The output kind is `concentration`. | `bindConcentrationPart`; `effects/parts.go:KindConcentration` |
| Output parameters encode the owner and optional ability. | `effects/concentration_part.go:concentrationOutputParams`, `bindConcentrationPart` |
| The output specifies no guard. | `bindConcentrationPart` |
| The output specifies no amount. | `bindConcentrationPart` |
| The transition reacts to `dropped_to_zero`. | `bindConcentrationPart`; `effects/vocabulary.go:BeatDroppedToZero` |
| The transition is about the holder. | `bindConcentrationPart`; `effects/vocabulary.go:Holder` |
| The transition specifies no guard. | `bindConcentrationPart` |
| The transition goes to `ended`. | `bindConcentrationPart` |
| The transition specifies no acts. | `bindConcentrationPart` |
| The transition reason is `caster_down`. | `effects/concentration_part.go:reasonMaintainerDown`; `TestACasterDroppedToZeroLosesTheSpellWithNoRoll` |
| The output attaches to DamageTakenTopic, not a damage transition in the recipe. | `bindConcentrationPart`, `attachConcentration` |
| The output requires positive damage to its own holder. | `effects/concentration_part.go:attachConcentration` |
| The output skips a hit that drops the holder to zero. | `TestConcentrationDescribesOneSaveAndZeroHPDoesNotRoll`; `attachConcentration` |
| DC is the higher of 10 and half the applied damage. | `attachConcentration`; `TestTheDCIsHalfTheDamageWhenThatIsHigher` |
| The output appends a FollowUp onto the event. | `attachConcentration` |
| The test hit is to the holder. | `TestAStrikeOnAConcentratingCasterRunsTheCheckInside`; `resolution/damagetaken.go:reportDamage` |
| The test hit applies six damage. | `TestAStrikeOnAConcentratingCasterRunsTheCheckInside` |
| The test holder does not drop to zero. | `TestAStrikeOnAConcentratingCasterRunsTheCheckInside` (40 HP and six damage) |
| The publisher starts with no follow-ups. | `resolution/damagetaken.go:reportDamage` |
| The question's saver is the holder. | `attachConcentration`; `TestAStrikeOnAConcentratingCasterRunsTheCheckInside` |
| The ability defaults to CON but can be set. | `TestConcentrationWithNoAbilityAsksForConstitution`; `TestConcentrationWithAnAbilityAsksForThatSave` |
| The test's six damage makes DC 10. | `TestAStrikeOnAConcentratingCasterRunsTheCheckInside` |
| The cause trigger says concentration. | `attachConcentration`; `events/events.go:SaveTriggerConcentration` |
| The question's failure names the owner and reason `damage`. | `attachConcentration`; `effects/concentration_part.go:reasonConcentrationDamage` |
| The requested owner's removal names the keeper as the member. | `TestAStrikeOnAConcentratingCasterRunsTheCheckInside`; `resolution/damagetaken.go:followUpContest` |
| The requested removal names the owner's exact condition ref. | `resolution/damagetaken.go:followUpContest`; `resolution/concentration.go:publishRemoval` |
| The removal reason is `damage`. | `TestAStrikeOnAConcentratingCasterRunsTheCheckInside`; `effects/concentration_part.go:reasonConcentrationDamage` |
| The owner's removal cascades to the receivers. | `TestAStrikeOnAConcentratingCasterRunsTheCheckInside` |
| Success removes nothing on this question. | `TestAMadeCheckRemovesNothing` |
| The nested hit save cannot suspend the hit for a reaction. | `resolution/damagetaken.go:runFollowUps`; `resolution/strike.go:requestContest`; `resolution/step.go:driveStep` |
| End-on-save uses the same question builder; the trigger and the answer that removes are configurable. | `effects/end_on_save_part.go:attachEndOnSave`; `effects/save_question.go:askForSave` |
| The concentration output asks only if it is allowed to react. | `effects/concentration_part.go:attachConcentration`; `mechanics/effects/composed.go:Bound.CanReact` |
| On failure the owner is removed before resolution records the follow-up outcome. | `resolution/damagetaken.go:runFollowUps`, `followUpContest`; `resolution/concentration.go:publishRemoval` |
| The header tag values identifies an example rather than a list of field types. | `docs/architecture/draw/header_test.go:TestExampleHeaderMarksValues` |

</details>

## Where a status and its name live

![A part has a key but no display name; the rulebook names Poisoned in code, and the Asleep site fixture supplies its own name.](../drawings/where-a-status-lives.svg)

**Key.** Teal lines show fields carrying the `Taken` values, the dashed violet line links Poisoned's display to its parts, and slate lines follow the authored name through compilation to the refusal. A `values` tag marks a filled-in example. The bottom row uses the repository's [Asleep test fixture](../../../rulebooks/dnd5e/session/cannot_act_speak_test.go), not a walk site. The refusal names the holds that take acting away, not the keys of their parts.

1. `Incapacitated` has a reserved ID but no registered condition; Warding Flare and Wrath of the Storm still check it.

Of the standard refs, only `poisoned` and `prone` have definitions. The others are `blinded`, `charmed`, `deafened`, `frightened`, `grappled`, `incapacitated`, `invisible`, `paralyzed`, `petrified`, `restrained`, `stunned` and `exhaustion`. Sites can write `notice` as well as `act`, `move` and `speak`; the doors for acting and speaking enforce them separately.

<details><summary>Proof: 24 claims</summary>

| Claim | Proof |
|---|---|
| PartDeclaration has a key, not a display name. | `effects/parts.go:PartDeclaration` |
| Poisoned is named in the rulebook; Asleep is named in the site fixture. | `conditions/poisoned.go:poisonedDescriptor`; `session/cannot_act_speak_test.go:asleepStatus` |
| `TakenAct` is declared with value `"act"`. | `effects/cannot.go:TakenAct` |
| `TakenMove` is declared with value `"move"`. | `effects/cannot.go:TakenMove` |
| `TakenSpeak` is declared with value `"speak"`. | `effects/cannot.go:TakenSpeak` |
| `TakenNotice` is declared with value `"notice"`. | `effects/cannot.go:TakenNotice` |
| The compiled condition can answer which abilities its live parts take away. | `conditions/cannot.go:TakenAway` |
| Poisoned's display name is `Poisoned`. | `conditions/poisoned.go:PoisonedName`, `poisonedDescriptor` |
| Poisoned penalizes its holder's attacks. | `conditions/poisoned.go:poisonedParts` |
| Poisoned penalizes its holder's ability checks. | `conditions/poisoned.go:poisonedParts` |
| Being given `antidote` ends the Poisoned record. | `conditions/poisoned.go:poisonedParts`, `PoisonedCure`; `poisoned_and_its_cure.txt` |
| `incapacitated` is a reserved ref but not registered. | `refs/conditions.go:conditionIncapacitated`; `conditions/registry.go:descriptors` |
| Warding Flare and Wrath of the Storm check Incapacitated. | `features/warding_flare.go`, `features/wrath_of_the_storm.go` (their `HasCondition` checks) |
| Asleep is the site fixture's authored display name. | `session/cannot_act_speak_test.go:asleepStatus` |
| The fixture takes away acting and speaking. | `session/cannot_act_speak_test.go:asleepStatus` |
| The fixture includes an ending on run end. | `session/cannot_act_speak_test.go:asleepStatus`; `effects/end_parts.go:bindEndOnPart` |
| The fixture specifies `again: ignored`. | `session/cannot_act_speak_test.go:asleepStatus` |
| Compilation retains the authored name. | `status/compile.go:Compile`, `CompileOutput` |
| The refusal uses the holds' display names, not part keys. | `session/errors.go:CannotActError.Error`; `TestAsleepWorldAttackRefusedThenStatusEnds` |
| Among the standard refs, only Poisoned and Prone have descriptors; the twelve others listed have none. | `refs/conditions.go:90–103`; `conditions/registry.go:descriptors` |
| `notice` is not held back, and acting and speaking have distinct enforcement. | `status/held_back.go:heldBack`; `effects/cannot.go:takenWords`; `TestCannotActOnlyStillSpeaksPlainButNotRolled`; `TestAsleepRolledLineCannotSpeakBeforeCannotAct` |
| The cannot values are in the part parameters, not its key. | `status/compile.go:compiler.change`; `effects/cannot.go:cannotParams` |
| TakenAwayOutput holds a slice of Taken values. | `conditions/cannot.go:TakenAwayOutput` |
| The header tag values identifies example values, not field types. | `docs/architecture/draw/header_test.go:TestExampleHeaderMarksValues` |

</details>

## One giving, two records

A **giving** is one status given once. A giving that leaves something on the sheets has two kinds of record:

- **The giving's own record** carries what ends the giving, such as a rest, a count, or a saving throw. There is one per giving. The code calls it the *coordinator*.
- **A receiver's record** carries what the status changes for that receiver. There is one per receiver. The code calls it the *recipient*.

Both records sit on members' sheets. Who holds each depends on the giving:

| Giving | Holds the giving's own record | Holds a receiver's record |
|---|---|---|
| An ordinary status, such as Asleep | The member it is given to | The same member |
| A status kept by its giver, such as Kathy's blessing | The giver | The member it is given to |
| A spell such as Bless | The caster | Each affected target |

![One giving links its keeper's record to receiver records, and a giver-kept status has one resolution request with an answer for each receiver.](../drawings/a-giving.svg)

**Key.** Solid teal and violet lines show fields holding their shapes, slate lines show what happens next, and the labeled dashed line shows which readers ask whether a record counts as held. The two `Again` values are read from code; the notes describe what each does.

The keeper's record does not count as holding the status by itself. Each record also says which application it belongs to, through `events.ConditionApplicationProvider`: the giving's id on the keeper's record and on every receiver's, and on a record kept by itself the id it was made with. A hand-written condition belongs to no application and does not answer. The session tells each receiver at the address it got back, even when a restart adds no attachment.

**Recorded behavior, not chosen rules:**

1. Two givers get separate givings, so two +5 maximum-hit-point benefits add to +10.
2. Restarting for a different group removes the standing giving before remaking it, which can cap even a retained member's hit points in between.
3. Adjacent due grants from different entries into the same creature's state can be grouped if their receivers do not overlap.
4. A site writes no status words, so the loader keeps no word list of its own: `kept_by` is read from the world's list, against the one table in `status/words.go`.

Damage to the keeper ends [Kathy's blessing](../../../rulebooks/dnd5e/status/testdata/stories/kathy_keeps_a_blessing_up_for_alice.txt) for every receiver; damage to a receiver does not. When the last receiver leaves, `until_empty` ends the keeper's record. A prop or table with no sheet cannot be the keeper.

A giving that adds nothing to a sheet can still count as given, including a restart that keeps its existing records. An ignored repeat does not count, and a keeper's own record does not make the keeper a receiver.

<details><summary>Proof: 33 claims</summary>

| Claim | Proof |
|---|---|
| A giving links one keeper record to receiver records; one keeper-kept request answers each receiver. | `conditions/linked_data.go:LinkedRole`; `resolution/give_status.go:GiveStatusInput`, `GiveStatusOutput` |
| `LinkedCoordinator` owns the shared lifetime, one per giving. | `conditions/linked_data.go:LinkedCoordinator`; `conditions/application.go:CreateApplication` |
| `LinkedRecipient` owns the receiver's local parts and links to the coordinator. | `conditions/linked_data.go:LinkedRecipient`; `conditions/application.go:CreateRecipient` |
| When an ordinary site giving leaves records, both go on the receiver. | `status/compile.go:library`; `conditions/definition_bind.go:BindDefinition` |
| Kept site givings put the coordinator on the giver and the benefits on the receivers. | `TestCompileWithKeptByGiverPutsTheGivingOnItsUser`; `TestAKeptStatusReadsItsKeeperAndTheKeeperHoldsItsEndings` |
| The session asks once for a kept giving even for one receiver. | `session/statuses.go:giveStatusGroup`, `askStatus`; `resolution/give_status.go:GiveStatusInput.Members` |
| A kept application ID includes the session, status ID and giver. | `session/statuses.go:keptStatusApplicationID` |
| The session lands a kept giving before the next ask. | `session/statuses.go:giveStatusGroup`, `landStatus` |
| The session asks the holding provider rather than reading a linked role directly. | `session/statuses.go:heldStatusIDs`, `isHeldCondition`; `session/status_landing.go:heldFacts` |
| A linked recipient counts as holding. | `conditions/linked_condition.go:IsHeldByHolder` |
| Every linked record, keeper's, receiver's or kept by itself, answers its application through `events.ConditionApplicationProvider`, the id `LinkedApplicationInfo` gives; a hand-written condition does not answer. | `events/events.go:ConditionApplicationProvider`; `conditions/linked_condition.go:ConditionApplication`; `(*authoredApplicationSuite).TestEachRecordOfAGivingAnswersItsApplication`; `(*authoredApplicationSuite).TestARecordKeptByItselfAnswersTheApplicationItWasMadeWith`; `(*authoredApplicationSuite).TestAHandWrittenConditionDoesNotAnswerAnApplication` |
| The coordinator only keeps and does not count as holding or receiving. | `conditions/linked_condition.go:IsHeldByHolder`; `TestAGivenPartIsNotEndedByTheCoordinatorsRecordOfTheNamedThing` |
| A receiver's telling uses the exact address from resolution even when a restart does not add an attachment. | `TestKeptGivingPartyCountArmsOnTheGiverAndCanRestart`; `resolution/give_status.go:GiveStatusReceiverOutcome.Address`; `session/statuses.go:readStatusAnswers` |
| Ignore leaves the standing giving in place. | `TestPartyIgnoresSameIDWhileTheGivingStands` |
| Ignore gives no record or giving to new receivers. | `TestPartyIgnoresSameIDWhileTheGivingStands`; `resolution/give_status.go:NotGivenGivingStands` |
| An ignored repeat does not reset the count. | `session/statuses.go:askedStatus.given`, `armOrClear` |
| A same-set restart leaves records in place but counts as given again. | `resolution/give_status.go:GiveStatusInput.Again`; `resolution/give_status_group.go:finishGroup` |
| A changed-set restart remakes the giving for the requested set. | `TestPartyStartsOverForTheNewSetWithoutTellingARetainedReceiverItEnded` |
| A receiver left out of the new set loses its record. | `TestPartyStartsOverForTheNewSetWithoutTellingARetainedReceiverItEnded` |
| The timer is armed again on the giver when a restart specifies one. | `TestKeptGivingPartyCountArmsOnTheGiverAndCanRestart`; `session/statuses.go:armOrClear` |
| Two givers get independent givings and two +5 maximum-HP benefits add. | `TestKeptGivingTwoGiversExistingRule` |
| In a changed-set restart the still-present character's HP can be capped when the old raising record is removed. | `resolution/give_status_group.go:startKeptGiving` (remove before delivery); `character/character.go:onConditionRemoved` (cap after filtering) |
| Consecutive due grants from one creature/state can be grouped across entries if their receivers do not overlap. | `session/statuses.go:dueGroups`, `dueUnit`; `encounter.DueStatus` lacks an entry identity |
| A site writes no status words, `kept_by` included: the loader refuses the root `statuses:` and names a status by id only, and `kept_by` is read from the world's list against the one table. | `encounter/dungeonspec/retired_words.go:statusesAreTheWorlds`; `status/words.go:table`; `TestDungeonspec_TheRootStatusesIsRefusedByName` |
| A kept blessing's damaged ending applies to damage on the keeper, not the receiver. | `kathy_keeps_a_blessing_up_for_alice.txt`; `TestAKeptStatusReadsItsKeeperAndTheKeeperHoldsItsEndings` |
| The keeper's record ends when its last receiver leaves. | `TestAKeptStatusWhoseReceiverIsRemovedLeavesNothingOnItsKeeper` |
| A keeper with no sheet is refused, including props and tables. | `TestKeptGivingFromAPropRefusesWithTheGiverReason`; `TestKeptGivingFromATableRecordsTheGiverReason` |
| A hold-nothing giving or an in-place restart can count without an attachment; an ignored repeat cannot. | `resolution/give_status.go:GiveStatusOutput`; `TestAStatusThatHoldsNothingIsGivenEveryTime`; `TestPartyIgnoresSameIDWhileTheGivingStands` |
| The giving’s own record carries its endings; a receiver’s record carries its local changes. | `status/compile.go:compiler.library`; `conditions/linked_data.go:LinkedCoordinator`, `LinkedRecipient` |
| With Bless, the caster holds the giving’s own record and each affected target holds a receiver record. | `TestBlessTwoLiveCastersReloadRollsAndQualifiedRecast`; `TestTheCastRegistersItsDeliveredChildOnTheOwner` |
| The ignored choice is `status.AgainIgnored`. | `status/compile.go:AgainIgnored` |
| The starts-over choice is `status.AgainStartsOver`. | `status/compile.go:AgainStartsOver` |
| GiveStatusOutput.Receivers contains the per-receiver answers. | `resolution/give_status.go:GiveStatusOutput.Receivers` |

</details>

## Glossary

| Term | Meaning |
|---|---|
| **Status** | An authored name, the parts to hold if any, and instructions for giving it. |
| **Word** | Something an author can write in a particular place, with its allowed values and plain label. |
| **Definition library** | The JSON that collects the parts, benefit sets and definitions. |
| **Part** | One piece of behavior, such as ending on damage. |
| **Part kind** | The name that selects how to check and bind a part. |
| **Recipe** | A machine's states, transitions, bag and optional trackers. |
| **Machine** | A recipe running for one holder. |
| **Bag** | The named values a machine keeps and saves, such as a count. |
| **Beat** | A named event a part can react to, such as a rest or a turn end. |
| **Fact** | A value a guard can read, such as the ID of the status just given. |
| **Guard** | A test for whether a transition or output applies. |
| **Giving (application)** | One status given once. If it leaves records, it has its own record and one for each receiver. |
| **Coordinator** | The giving's own record. |
| **Recipient** | A receiver's record. |
| **Keeper** | The member whose sheet holds the giving's own record. |
| **Group** | A name that lets a keeper replace their standing giving with another of the same group. |
| **Seen as** | What the last applicable held status says the body does, plus what is drawn on it, each overlay once. |
| **Held-back word** | A word or value the rules implement but do not allow at sites. |
| **Follow-up** | A question a part appends to an event for resolution to answer, such as a saving throw or a concentration contest. |

<details><summary>Proof: 19 claims</summary>

| Claim | Proof |
|---|---|
| A status can have a name and giving instructions without a held record. | `status.CompileOutput`; `TestAStatusThatHoldsNothingIsGivenEveryTime` |
| Words are table entries with a place, allowed values and labels. | `status/words.go:entry`, `table`, `Words` |
| The library contains keyed parts, benefit sets and definitions. | `conditions/definition.go:DefinitionLibrary` |
| A part is bound independently; an ending on damage is one example. | `effects/parts.go:PartDeclaration`, `BindPart`; `effects/end_parts.go:bindEndOnPart` |
| A kind selects the checks and binding for a part. | `effects/kinds.go:kindTable`; `effects/parts.go:BindPart` |
| A recipe describes states, transitions, a bag and optional trackers. | `mechanics/effects/machine/recipe.go:Recipe`, `State` |
| A machine runs one holder's recipe and reacts to beats. | `mechanics/effects/machine/machine.go:Machine`, `Apply`, `onBeat` |
| The bag's named values are cloned into the saved blob. | `mechanics/effects/machine/recipe.go:Bag`; `machine/machine.go:Machine.ToBlob` |
| A beat identifies a named occurrence such as a rest or a turn end. | `effects/vocabulary.go:machineVocabulary`; `machine.Beat` |
| Facts read values from their frame, including which status was given. | `mechanics/effects/machine/vocabulary.go:FactSpec`; `effects/vocabulary.go:machineVocabulary` |
| Guards test whether a transition or output applies. | `machine.Transition.When`; `generic.Output.When`; `mechanics/effects/machine/machine.go:onBeat` |
| One application binds the coordinator and its receivers for one shared lifetime. | `conditions/application.go:ApplicationSpec`, `PreparedApplication` |
| The own record's role is LinkedCoordinator. | `conditions/linked_data.go:LinkedCoordinator` |
| The receiver record's role is LinkedRecipient. | `conditions/linked_data.go:LinkedRecipient` |
| A receiver's description can name a different keeper. | `conditions/display.go:Display.Keeper`; `conditions/linked_info.go:DescribeCondition` |
| One keeper's same-group replacement comes from part capabilities, not persisted group data. | `TestAGivingReplacesTheSameKeepersOlderOfItsGroupAndNoOther`; `conditions/linked_condition.go:buildLinked`, `sharesGroup` |
| The last applicable body ID wins, and overlays are deduplicated by ID. | `conditions/seen_as.go:SeenAs`, `drawn`; `TestTheBodyPlaysTheOneGivenLastAndTheEarlierOneWaits` |
| Held-back words work in rules but are refused on the site path. | `status/held_back.go:heldBack`, `checkReleased`; `TestEachHeldBackWordIsRefusedByDefaultAndCompilesBelowTheLine` |
| A follow-up carries a question for the publisher rather than rolling in the part. | `events/damage_taken.go:FollowUp`; `effects/save_question.go:askForSave`; `resolution/damagetaken.go:runFollowUps` |

</details>

## Two clocks

![A next-turn part can end on its holder's fight turn or on a one-round deadline kept by the encounter.](../drawings/two-clocks.svg)

**Key.** Slate lines leave headers to show what follows each event or request. The turn event carries a fight round; the encounter's world clock stores the furthest world round reached. A world-round count stores a deadline, not a value that changes each round. World time advances in free roam and fights, and a rest can pass a deadline in one jump.

1. [A world round is not a turn end](https://github.com/KirkDiggler/rpg-project/issues/1803). It can now end a next-turn status, but it still does not roll a save asked for at turn end.
2. A deadline armed in free roam survives joining a running fight and can lapse at the round wrap before the holder's first turn. The same holds for a rulebook condition such as Dodging.

A held record publishes `NextTurnAwaitedEvent` on fresh attachment and each time its holder's fight ends while it still waits, not when it is restored. The event names the holder, application and part key. Resolution returns the waits in publication order on `Output.NextTurnsAwaited`, separately from round-count changes. After setting or clearing the giving's own timer, the session checks the holder's clock. On the world clock it arms one round under that application and count name; in a fight it arms nothing for a newly announced wait. If the record is already gone from the saved sheet, the session skips the wait. If a fight ends before the holder's turn, the next world-clock rise ends the waiting status. Both a holder's turn start and the named lapse end it with `next_turn`. For a giver-kept status the session checks the giver's clock, and the one lapse ends all receiver records.

A rulebook condition built from the same parts, such as Dodging, waits the same way. The session finds a site status's waiting record by its address, whose source is the application. Only when no record sits there does it look for a rulebook record. It asks each record three questions through `events`: is it its holder's own, does it belong to this application, and is its origin something other than a site status. It reads no role. The count it arms carries the condition's ref as its label, and the encounter reads that label for nothing. A rulebook condition's application is the same on every use, and no giving clears its counts. So before such a record's wait is armed or passed over, in a fight or out of one, the session clears every count armed under that application. A free-roam count can then never end a later Dodging. Taking Dodge outside a fight is itself a round of the world, so Dodging ends at the round after the Dodge. To tell the two kinds of wait apart, the session reads the holder's stored conditions for every wait, a site status's in a fight too. That read can refuse the landing after the sheets are saved, and the only way it fails is a repository fault on re-reading a sheet the same landing has just saved.

An ordinary restart while still held clears the world deadline without reporting another wait; the mark survives a Wait and can still end on the holder's turn start.

A site can give a status for a number of world rounds with `until`. A record can ask to start or scale a count; resolution passes the request to the session, which changes the encounter's timer. Scaling answers whether the count existed and what remains; halving one remaining round ends it during that giving. When a count runs out, the session hands resolution the count that expired and resolution publishes its lapse event.

The round words can work together. `ends_after_given` starts a named count the first time the matching giving counts, even if it adds no attachment. `rounds_halve_when_given` halves the giving's own count, rounding down, each time the matching giving counts. The two turn forms are held back from sites.

<details><summary>Proof: 40 claims</summary>

| Claim | Proof |
|---|---|
| Status parts count the holder's fight turns; encounter owns and expires the world-round deadlines. | `effects/duration_part.go:bindDurationPart`; `encounter/status_lapse.go:ArmStatusLapse`; `TestALapseFiresWhenTheWorldReachesItsRound` |
| A turn end identifies the subject and fight round. | `events/events.go:TurnEndEvent` |
| The duration part keeps remaining turns in its bag. | `effects/duration_part.go:bindDurationPart` |
| The part decrements at its own holder's turn end. | `effects/duration_part.go:bindDurationPart`; `effects/vocabulary.go:BeatTurnEnd`, `Holder` |
| The next-turn part reports its wait on attachment and its holder's fight end, not on restore; a matching named lapse ends it with the same reason as a turn start. | `conditions/linked_condition.go:publishNextTurnAwaited`; `TestNextTurnAnnouncesAgainOnlyWhenTheHoldersFightEnds`; `TestNextTurnRestoresSilentlyAndStillEndsBothWays`; `TestNextTurnR3RoundWrapDoesNotEndBeforeHoldersTurn`; `TestNextTurnR4FightEndsBeforeHoldersTurn` |
| Resolution hands over next-turn waits in publication order on a list separate from round-count changes. | `resolution/resolve.go:resolveOn`; `TestBoundaryKeepsNextTurnWaitsInPublicationOrderEvenIfOneEnds`; `TestRoundCountAndNextTurnWaitStayOnSeparateLists`; `TestNextTurnR1PlainLineEndsAtOneWait` |
| A fresh next-turn status in free roam ends on the next world rise: one Wait or the sixth walking step at speed 30. | `TestNextTurnR1PlainLineEndsAtOneWait`; `TestNextTurnR2EndsOnSixthStep` |
| After the giving's own timer is set or cleared, the session arms a named one-round count only on the world clock. | `session/land.go:landNextTurnsAwaited`; `TestNextTurnR1PlainLineEndsAtOneWait`; `TestNextTurnR3RoundWrapDoesNotEndBeforeHoldersTurn`; `TestNextTurnR6GiversClockEndsEveryKeptReceiver` |
| For a status given in a fight the round can wrap while the holder still waits; the holder's next turn ends it with `next_turn`. | `TestNextTurnR3RoundWrapDoesNotEndBeforeHoldersTurn` |
| A late joiner can carry in a world deadline that lapses with `next_turn` at the round wrap, before their first turn. | `TestNextTurnR8LateJoinerEndsAtRoundWrapAsBuilt`; `TestNextTurnDodgingD7LateJoinerEndsAtRoundWrapAsBuilt` |
| Only when no record sits at the application's address is a rulebook record found: its holder holds it, it belongs to the application, and its origin is not a site status; its count's label is its condition ref. | `session/statuses.go:statusIDAtApplication`, `ruleRecordAtApplication`; `TestASiteStatusAtItsAddressIsFoundBeforeARuleRecord`; `TestARuleRecordAnswersAllThreeQuestions`; `TestNextTurnDodgingD1OutsideAFightEndsAtOneWait` |
| Dodging taken in free roam ends at the next world rise after the Dodge's own round: one Wait, the step that raises the world clock, or the first world rise after a fight ends; in a fight its holder's turn start ends it and the wrap does not. | `TestNextTurnDodgingD1OutsideAFightEndsAtOneWait`; `TestNextTurnDodgingD2EndsOnTheStepThatRaisesTheWorld`; `TestNextTurnDodgingD3InAFightTheWrapDoesNotEndIt`; `TestNextTurnDodgingD4FightEndsThenOneWait`; `TestNextTurnDodgingD5FightStartsAndTheFirstTurnEndsIt` |
| Before a rulebook record's wait is armed or passed over, every count under its application is cleared, so a stale count cannot end a later holding. | `session/land.go:landNextTurnsAwaited`; `session/statuses.go:ruleWaitAt`; `TestNextTurnDodgingD6AStaleCountDoesNotEndALaterDodging`; `TestNextTurnDodgingD8TwoMembersDoNotClearEachOthersCount`; `TestNextTurnDodgingD10InAFightNoCountIsArmed` |
| Every wait reads its holder's stored conditions before the clock is read; that read can refuse the landing after the sheets are saved, only on a repository fault re-reading a sheet the landing has just saved. | `session/land.go:landNextTurnsAwaited`; `session/statuses.go:ruleWaitAt`, `storedConditionsOf`; `session/store.go:sheetStore.load`; `session/saveerror.go:reportUnrecorded` |
| A fight ending before the holder's turn leaves the status held until the next world rise, with the same reason `next_turn`. | `TestNextTurnR4FightEndsBeforeHoldersTurn` |
| A wait for a record that the same resolution already ended lands without arming a deadline. | `TestNextTurnWaitIsSkippedWhenTheInteractionAlsoEndsIt` |
| Restarting an ordinary held status clears its deadline without arming a replacement; a later holder turn can still end it. | `TestNextTurnR9OrdinaryRestartClearsTheWaitAsBuilt` |
| The giver's clock sets the kept giving's one deadline; its lapse ends both receivers' records. | `TestNextTurnR6GiversClockEndsEveryKeptReceiver` |
| A world round can end a next-turn status but does not roll a turn-end save. | `TestNextTurnR1PlainLineEndsAtOneWait`; `TestOutsideAFightNothingAsksForTheSave`; rpg-project#1803 |
| WorldRound returns the world clock's high-water mark. | `encounter/clocks.go:WorldRound` |
| A world pace or fight round advances world time. | `TestCoffeeRoundsWorldPacesAndCheckedLines`; `TestCoffeeRoundsCupAndEndingInsideFightRounds`; `encounter/clocks.go:WorldRound` |
| A rest can pass a round deadline in one jump. | `TestCoffeeRoundsRestJumpsPastTheNamedCount` |
| Arming stores an absolute deadline, high-water plus rounds. | `encounter/status_lapse.go:ArmStatusLapse` |
| Scaling reports whether the timer was found and how many rounds are left. | `encounter/status_lapse.go:ScaleStatusLapse`, `ScaleStatusLapseOutput` |
| A site can give a world-round duration, not a choice of count units. | `TestSiteRoundCountsStillRefuseTurnsAndRequireRounds`; `session/statuses.go:untilOf`; `encounter/dungeonspec/statuses.go` |
| A record emits a round-count change and resolution returns it to the caller. | `conditions/linked_condition.go:partChanged`; `resolution/resolve.go:Resolve` |
| Session applies an arm or scale as appropriate to the encounter's count. | `session/land.go:landStatusRoundCounts` |
| Halving a single remaining round ends it during the same giving. | `TestCoffeeRoundsWithOneLeftEndsInTheCupVerb` |
| Session sends the member/application/count that expired, and resolution publishes that lapse. | `session/announcer.go`; `resolution/boundary.go:boundaryMachine.lapse`; `TestBoundaryPublishesTheNamedLapse` |
| The site can write `ends_after_given: {status: coffee, rounds: 4}`. | `status/README.md`; `TestCoffeeRoundsR1ArmsFourRoundsAfterTheCup` |
| The first matching giving arms a separate named round count. | `effects/end_after_given_part.go:bindEndAfterGivenPart`; `TestCoffeeRoundsR1ArmsFourRoundsAfterTheCup` |
| A later cup does not restart the named count. | `TestCoffeeRoundsSecondFreshCupDoesNotMoveTheNamedDeadline` |
| The round-count reason is `rounds_after_given_coffee`, not the turn-count reason. | `effects/end_after_given_part.go:bindEndAfterGivenPart`; `TestRoundsAfterGivingSaysItsOwnEndingAndKeepsTheTurnReason` |
| The site can write `rounds_halve_when_given: coffee`. | `status/README.md`; `TestCoffeeRoundsR2HalvesSevenRemainingRounds` |
| Each matching giving that counts halves only the giving's own count. | `TestCoffeeRoundsTwoFreshCupsScaleTheRemainingCount`; `TestCoffeeRoundsTodaysIgnoredCupInTheSameRoundHalvesOnlyOnce`; `TestCoffeeRoundsImmediateScaleAndNamedCountOnTheSameCup` |
| An odd round count rounds down when halved. | `TestCoffeeRoundsR2HalvesSevenRemainingRounds` |
| If the giving has no matching count, there is nothing to scale. | `TestCoffeeRoundsControls`; `encounter/status_lapse.go:ScaleStatusLapse` |
| `ends_after_given` with `turns` is held back from sites. | `status/held_back.go:heldBack`; `TestSiteRoundCountsStillRefuseTurnsAndRequireRounds` |
| `turns_halve_when_given` is held back from sites. | `status/held_back.go:heldBack`; `TestTurnsHalveIsRefusedByItsSentence` |
| A giving with no attachment can start the after-given count. | `TestCoffeeThatHoldsNothingStartsTheNamedCount` |

</details>

## What counts as given

![A giving counts for its receiver whether it attaches a record or not, but ignoring or refusing a giving sends no event for it.](../drawings/what-counts-as-given.svg)

**Key.** Slate lines leave headers to show how each event becomes a beat. Both beats check that the named thing was given to this holder, not just that the holder keeps the giving's own record.

The author can write `ends_when_given` to end a status, `ends_after_given` to start a count, or `rounds_halve_when_given` to halve the rounds left when the holder is given the named thing. Both beats make the same check, whether a record lands on the sheet or not. A part that is not attached yet cannot react to an earlier giving.

<details><summary>Proof: 20 claims</summary>

| Claim | Proof |
|---|---|
| A giving can count without attaching a record. | `events/events.go:ConditionGivenEvent`; `TestEachAntidoteThatHoldsNothingCuresPoisoned` (no applied effect, but the cure reacts to the giving) |
| Applying a record maps to `condition_given`. | `effects/vocabulary.go:machineVocabulary`, `BeatConditionGiven` |
| The attached record's target is the event subject. | `effects/vocabulary.go:machineVocabulary` (ConditionAppliedTopic) |
| The attached ID comes from the site status's original ref, or from the rulebook condition's own ref. | `effects/end_parts.go:givenIdentity` |
| A giving without attachment maps to `condition_given_without_attachment`. | `effects/vocabulary.go:machineVocabulary`, `beatConditionGivenWithoutAttachment` |
| The attachment-free beat is about the receiver. | `events/events.go:ConditionGivenEvent`; `effects/vocabulary.go:machineVocabulary` |
| The attachment-free event already carries the bare ID. | `events/events.go:ConditionGivenEvent.ConditionID`; `effects/vocabulary.go:machineVocabulary` |
| The guard matches the named ID and the holder selector limits the subject. | `effects/vocabulary.go:givenAsRecipient`, `typedBeat`; `TestAnAntidoteOnSomeoneElseDoesNotCureTheHolder` |
| The giving's own record is not a match. | `TestAGivenPartIsNotEndedByTheCoordinatorsRecordOfTheNamedThing` |
| The two beats use the same guard and transition. | `effects/vocabulary.go:bindGivingTransitions` |
| The first attachment counts as given to its receiver. | `TestTheHeldAntidoteNameMatchesOnFirstGivingAndRestart`; `resolution/give_status.go:deliverApplication` |
| A same-set restart counts once per receiver without another attachment. | `TestKeptCoffeeSameSetCountsOncePerReceiver`; `resolution/give_status_group.go:finishGroup` |
| A kept giving restarted with a changed set applies records for retained and added receivers. | `resolution/give_status_group.go:startKeptGiving`, `finishGroup`; `resolution/give_status.go:deliverApplication`; `TestKeptCoffeeChangedSetCountsOncePerRetainedAndAddedReceiver` |
| Resolution publishes a hold-nothing giving after the acts it runs, before the caller carries out any acts handed back to it. | `resolution/give_status.go:startHoldingNothing`, `runWhenGiven`, `WhenGivenDone.ForCaller`; `TestGivingWithoutAnAttachmentCountsAfterTheHeal` (heal before the ending it triggers) |
| An ignored repeat sends neither giving event. | `TestKeptCoffeeThatStandsDoesNotCountAsGiven`; `resolution/give_status.go:GiveStatusOutput` |
| A giving refused before delivery sends no giving event; a kept restart refused for an absent participant returns an error and nil output. | `resolution/give_status.go:GiveStatusOutput`, `GiveStatus`; `resolution/give_status_group.go:bindGroup`, `admitStatusReceiver`, `startGroup`; `TestRefusedKeptRestartHandsBackNoGivings` (error and nil output only) |
| A matching giving can remove a status, arm a named count or halve the giving's own count. | `TestEachAntidoteThatHoldsNothingCuresPoisoned`; `TestCoffeeThatHoldsNothingStartsTheNamedCount`; `TestCoffeeRoundsR2HalvesSevenRemainingRounds` |
| A part does not react to a giving before it is attached. | `TestAGivenPartDoesNotReactToGivingsBeforeAttachment` |
| The first half's two-record description applies when the giving leaves records; the glossary follows it. | `resolution/give_status.go:GiveStatusOutput`; `TestAStatusThatHoldsNothingIsGivenEveryTime` |
| The authored words select removal, delayed count and round halving. | `status/words.go:wordEndsWhenGiven`, `wordEndsAfterGiven`, `wordRoundsHalve`; `status/compile.go` |

</details>

## A save asked by a status

![Parts ask and resolution rolls; a hit-based status asks only on positive damage that does not drop its holder to zero.](../drawings/a-save-asked-by-a-status.svg)

**Key.** Solid slate heading lines follow the session input to the event, the question to an ordinary save or a concentration contest, the verdict to any removal, and the result to the report. Solid lines from `FollowUps` point to the question those fields carry. Labeled dashed lines leave the part headings to show who appends the question, not who rolls. **1:** A save asked on the damage path does not pause for a reaction.

The `end_on_save` part appends the question; it never rolls. It can ask at the end of its holder's turn or when a hit deals positive damage to its holder without dropping them to zero. It gives the roll its own cause and says which answer ends its record. The difficulty is either authored or, on damage, the higher of 10 and half the damage. If the turn count ends the giving first, the ended part cannot ask.

The encounter records ordinary saves, passed or failed, for the saver and those who can see them. The session does not change that audience: with shared view, party members can also read save rows their friends were told. A standalone save reads as its own row; a save with a matching source can fold into an open cast or activation. Concentration has its own report: a successful check or a break, with the failed roll if there was one.

<details><summary>Proof: 20 claims</summary>

| Claim | Proof |
|---|---|
| Session supplies a roller on the strike and boundary paths. | `session/attack.go` (StrikeInput); `session/announcer.go` (BoundaryInput); `TestATurnEndThatAsksForASaveDoesNotRefuseTheVerb` |
| Damage delivery publishes DamageTakenEvent and the boundary publishes TurnEndChecksEvent. | `resolution/damagetaken.go:reportDamage`; `resolution/boundary_checks.go:turnEndChecks` |
| Both events carry FollowUps to be filled by subscribers. | `events/damage_taken.go:DamageTakenEvent.FollowUps`; `events/events.go:TurnEndChecksEvent.FollowUps` |
| End-on-save asks for the holder, without rolling. | `effects/end_on_save_part.go:attachEndOnSave`; `TestAnotherMembersTurnEndRollsNothingForAlice` |
| The damage-triggered part asks only on positive damage to its holder that does not drop them to zero; the turn-triggered part asks at its holder's turn end. | `effects/end_on_save_part.go:attachEndOnSave`; `TestAHitBasedEndOnSavePartAsksOnlyAboutItsHoldersLandedHits`; `TestAnEndOnSavePartDoesNotAskAtAnotherMembersTurnEnd` |
| A number or the higher of 10 and half damage supplies the DC. | `effects/end_on_save_part.go:endOnSaveParams`, `attachEndOnSave` |
| The question names the part's cause and records the answer that removes the giving's own record. | `effects/end_on_save_part.go:attachEndOnSave`; `effects/save_question.go:askForSave`; `TestAHitThatAsksForASaveEndsDazedWhenTheDieFailsAndIsToldOnce` (ending and reason) |
| Resolution passes the caller's roller to the save and answers from the result. | `resolution/boundary_checks.go:answerSave`; `resolution/damagetaken.go:runFollowUps`; `TestASaveAskedWithNoRollerIsRefusedNamingTheSaver` |
| The turn count can end the giving before its attached save part asks. | `resolution/boundary.go:boundaryMachine.at`; `TestStoryTheCountRunsOutFirst` |
| Damage follow-up saves do not pause for reactions. | `resolution/damagetaken.go:runFollowUps`; `resolution/boundary_checks.go:answerSave` |
| On an open encounter, session passes the ordinary rolls awaiting report to TellSaved; a hit or turn-end save can appear as its own row. | `session/land.go:tellSaved`; `TestDamageSaveRows`; `TestTurnEndSaveRows` |
| TellSaved records passes and failures for the saver and those who see them. | `encounter/outcome.go:Encounter.TellSaved`; `TestTellSavedTellsAPassedSave`; `TestTellSavedTellsAFailedSave`; `TestTellSavedWithholdsASaveAcrossTheWall` |
| Shared view lets the party read friends' save rows without changing the recorded audience. | `encounter/sharing.go:Sharing`; `session/sharing.go:sharingParty.storyFor`; `session/acts_read.go:Manager.Acts`, `commitActs`; `TestTurnEndSaveRows`; `TestDamageSaveRows` |
| A standalone saved beat folds to SaveResult; an open cast or activation can absorb a save with the same source. | `session/act_family.go:savedPiece`; `TestDamageSaveRows` (independent row) |
| Concentration does not enter Saved; checks and breaks are told to the encounter. | `TestSavedExcludesConcentrationOnTheSameHit`; `encounter/cast.go:prepareConcentrationChecks`, `prepareConcentrationBreaks` |
| A rolled concentration failure is part of its break, but a break need not include a roll. | `TestOneHitReadsStruckSavedEndedRemoved`; `TestAnUngatedBreakAppendsNoSavedBeat` |
| A follow-up is a question appended to the event; resolution answers it with a save or, for concentration, a contest. | `events/damage_taken.go:FollowUp`; `resolution/damagetaken.go:runFollowUps`; `resolution/boundary_checks.go:rollCheck` |
| The verdict selects the removal address and reason already on the matching consequence, if it names one. | `resolution/save.go:SaveOutcome`; `resolution/boundary_checks.go:answerSave`; `resolution/damagetaken.go:ConditionRemoval` |
| The part's parameters specify timing, ability, difficulty and ending verdict. | `effects/end_on_save_part.go:endOnSaveParams`; `attachEndOnSave` |
| Concentration appends a question on positive damage to the maintainer without a drop to zero. Resolution routes that cause to a contest, using the supplied roller. | `effects/concentration_part.go:concentrationParams`, `attachConcentration`; `resolution/damagetaken.go:runFollowUps`, `followUpContest` |

</details>

## What a status takes away, and who asks

![Four sheet answers feed the encounter's move, act and speech checks and keep an unnoticing listener from catching a line.](../drawings/what-a-status-takes-away.svg)

**Key.** One lane per answer: labeled dashed lines from rows show which check reads that field and what the check refuses, stays or withholds. `values` boxes show the error fields in the tested example; the sentence below is what the player is told. *Move* takes away moving by choice, not being pushed or carried; *act* takes away actions, bonus actions and reactions, not movement; *speak* takes away saying or answering a line; *notice* takes away seeing and hearing what happens around the holder. The move check refuses a step or a cast whose landing would move its own caster; a driven member's walk instead stays put and ends its turn or share of the round.

The four typed refusals cover moving, acting, speaking, and answering. Answering uses the addressee's **speak** answer; it is not the refusal for **notice**. Notice changes what the sheet and encounter let the creature perceive rather than returning a `CannotNoticeError`.

<details><summary>Proof: 9 claims</summary>

| Claim | Proof |
|---|---|
| Move, act, speak and notice have distinct meanings and the listed values. | `effects/cannot.go:Taken`, `TakenMove`, `TakenAct`, `TakenSpeak`, `TakenNotice` |
| Both sheets expose the four answers through the encounter's sheet facts. | `character/character.go:Character.CannotMove`, `CannotAct`, `CannotSpeak`, `CannotNotice`; `monster/monster.go:Monster.CannotMove`, `CannotAct`, `CannotSpeak`, `CannotNotice`; `session/sheets.go:sheetSeam.readFacts` |
| A held player's step is refused, as is a cast whose landing would move its own held caster. A driven member's walk stays put instead, without error or charge. | `encounter/step.go:Encounter.Step`; `encounter/cannotmove.go:Encounter.refuseHeldCaster`, `stayHeld`; `encounter/clocks.go`; `TestAHeldPlayerCannotWalk`; `TestAHeldCasterIsNotCarriedOffByTheirOwnCast`; `TestAHeldMonstersOwnWalkDoesNotHappenAndTheRoundGoesOn` |
| Unlock, Loot and Interact check acting before paying and can report a named hold. | `encounter/doorverbs.go:Encounter.Unlock`; `encounter/loot.go:Encounter.Loot`; `encounter/interact.go:Encounter.Interact`; `encounter/cannotmove.go:Encounter.refuseCannotAct`; `TestAsleepUnlockLootAndInteractionAreRefused` |
| For a line to another creature, the speech door checks the speaker's and then the addressee's speech holds, with distinct refusals. | `encounter/option.go:Encounter.Speak`; `encounter/interaction_hold.go:Encounter.lineSite`; `TestAsleepRolledLineCannotSpeakBeforeCannotAct`; `TestAsleepGuardCannotAnswerAndIsNotOffered` |
| A speech or reply refusal is not a notice refusal. | `encounter/interaction_hold.go:Encounter.lineSite`; `TestCannotNoticeGuardHailAndWitnessPinsControls` |
| While unable to notice, the sheet's sight range and passive perception are zero; the holder is not a perceiving listener to a spoken line. | `TestCannotNoticeMasksBothSensesOnlyWhileHeld`; `encounter/utterance.go:Encounter.perceive`; `TestCannotNoticeGuardMissesAnOverheardLine` |
| Encounter hold refusals translate to session errors with the hold names. | `session/read.go:translate`; `session/errors.go:CannotMoveError`, `CannotActError`, `CannotSpeakError`, `CannotAnswerError` |
| The four example refusals use the subject, hold names and sentences asserted by the session tests. The driven Held example is a stayed beat, not one of those errors. | `session/hold_status_test.go:HoldStatusSuite.requireHeld`; `session/cannot_act_speak_test.go:assertCannotAct`; `TestAHeldPlayerCannotWalk`; `TestAsleepUnlockLootAndInteractionAreRefused`; `TestAsleepRolledLineCannotSpeakBeforeCannotAct`; `TestAsleepGuardCannotAnswerAndIsNotOffered`; `TestAHeldMonstersOwnWalkDoesNotHappenAndTheRoundGoesOn` |

</details>

## Where an ending is told

![A reported status ending carries its name and reason; endings from a first-admission long rest are not told.](../drawings/where-an-ending-is-told.svg)

**Key.** Slate lines from field rows point to the shape the field holds. A giving can return an ending in its resolved output. A strike's on-hit condition or a contest can carry an explicit removal in `Imposed`; an ending the interaction only caused goes in the enclosing `Output.Ended`. The boundary carries its own `Ended` list. **1:** The long rest on first admission returns an `Ended` list the session does not read, so nobody is told those statuses ended.

Every reported ending names the status itself and carries its reason. The encounter records ordinary interaction and boundary endings for the holder and those who can see them. A short rest carries removals on the rester's report to that same kind of audience; departures carry removals on their own report to the encounter. The session's shared view also lets party members read ending rows their friends were told, without adding anyone to the encounter's audience. An ending already accounted for by a concentration break is not told again as an ordinary ending.

An in-run rest request refuses a long rest. The session calls long rest on first admission through Join or Launch; those callers use the recovered and changed character sheets, not the ending list.

An application ID names one giving, not the authored status. The giving's own record uses that ID as its exact address source. When the session needs the status ID for that application, it finds the record on the named holder's sheet by that address and reads the ref that names the original site status.

<details><summary>Proof: 11 claims</summary>

| Claim | Proof |
|---|---|
| Boundary outcomes carry ordinary removals. | `resolution/boundary.go:BoundaryOutcome.Ended`; `TestAStatusThatEndsAtTheHoldersNextTurnIsToldOnceAtThatTurn` |
| A giving's resolved output can tell what its cure removed. | `resolution/give_status.go:GiveStatusOutput.Resolved`; `TestACureInsideAGivingTellsWhatItEnded` |
| A strike's on-hit condition or a contest carries explicit removals; an incidental ending travels in enclosing Output.Ended. | `resolution/strike.go:ConditionOutcome`; `resolution/contest.go:ContestOutcome`; `TestAContestsOwnRemovalIsToldOnce`; `TestAHitThatWakesTellsWhatItEnded`; `TestAnEndingACastOnlyCausedIsToldInEnded` |
| A short rest carries ordinary removals into RecordRest. | `session/rest.go:Manager.restOne`, `Manager.Rest`; `TestTheRestBeatTellsWhatItRefilledAndWhatItEnded` (RestShort) |
| An in-run long rest is refused. First-admission long rest returns ending data, but Join and Launch only consume the recovered and changed character sheets. | `session/rest.go:validateRestInput`; `session/write.go:Manager.restOnFirstAdmission`, `firstAdmissionRest`; `session/launch.go:Manager.Launch`; `resolution/long_rest.go:LongRestOutput` |
| Exit and End carry departure removals on the departure or run-ending beat for the encounter's roster, including the exiter at Exit. | `resolution/depart.go:DepartOutput.Ended`; `session/write.go:Manager.Exit`, `Manager.End`; `encounter/encounter.go:Encounter.Exit`, `closeWithEnded`; `TestAStatusEndingWithTheRunIsToldOnceByItsOwnNameOnDeparture` (resolution result) |
| A reported status removal carries its exact address, the status's own name and the reason code. | `encounter/activation.go:ActivationResult`; `resolution/ended_names.go:endedNames.statusesEnded`; `TestAStatusEndingAtARestIsToldOnceByItsOwnName` |
| The encounter tells ordinary endings to the holder and those who see them. For a short rest, the rester's audience is chosen the same way. | `session/announcer.go:tellEnded`; `encounter/outcome.go:Encounter.TellEnded`; `encounter/rest.go:Encounter.RecordRest`; `TestAHitThatDealsDamageEndsAsleepAndIsToldOnceToWhoSeesTheHolder` |
| Shared view lets the party read friends' ending rows without changing the recorded audience. | `encounter/sharing.go:Sharing`; `session/sharing.go:sharingParty.storyFor`; `session/acts_read.go:Manager.Acts`, `commitActs`; `TestTurnEndSaveRows`; `TestDamageSaveRows` |
| A concentration removal is accounted for by the break and not told as an ordinary ending too. | `session/land.go`; `TestAConcentrationBrokenByAHitIsNotAlsoToldAsEnded`; `TestAHushThatEndsAConcentratingWardIsToldOnceToEveryMember` |
| The coordinator address uses the application ID as its source; the session matches it and reads the origin ID. | `conditions/application.go:PreparedApplication.coordinatorCondition`; `session/statuses.go:Manager.statusIDAtApplication` |

</details>

## A status says itself

![A held record supplies its display and part text, but an ending carries its reason as a code rather than a sentence.](../drawings/a-status-says-itself.svg)

**Key.** The slate line from `Display` points to the shape that field holds. **1:** The rules can turn the reason into a sentence fragment, but the production reporting path passes codes such as `given_antidote` upward without calling that renderer.

The registry supplies the base display. A linked record can supply its own name, keeper and count details. Its parts supply what it does, what ends it and what's left, in their declared order. For example, a held Poisoned record supplies this detail:

> Disadvantage on attack rolls and ability checks.

Its ending clause is “when its holder is given antidote”.

<details><summary>Proof: 5 claims</summary>

| Claim | Proof |
|---|---|
| DescribeCondition returns a Display alongside the record's part text. | `conditions/linked_info.go:DescribeConditionOutput`, `DescribeCondition`, `LinkedCondition.sayParts`; `effects/say_part.go:SayPartOutput` |
| Registry display is the starting point; linked records supply name, keeper and count details when applicable. | `conditions/linked_info.go:DescribeCondition`; `conditions/display.go:Display` |
| The Does, Ends and Left lists come from each part, in order. | `conditions/linked_info.go:LinkedCondition.sayParts` |
| Poisoned says “Disadvantage on attack rolls and ability checks.” and ends “when its holder is given antidote”. | `TestPoisonedReadsInPlainWords` |
| The rulebook can render given_antidote, but production passes the unchanged reason instead. | `effects/say_part.go:SayEndReason` (test callers only); `resolution/ended_names.go:endedNames.statusesEnded`; `encounter/activation.go` (removal payload) |

</details>

## The rulebook's own conditions from the same parts

[Where a status and its name live](#where-a-status-and-its-name-live) shows both sources. A site status is compiled from authored words; a rulebook condition can build a declaration from the same parts in Go. A condition ref is an identifier, not by itself a registered condition or a behavior.

<details><summary>Proof: 2 claims</summary>

| Claim | Proof |
|---|---|
| The site compiler and rulebook declarations can both supply effect part declarations; Poisoned builds its list in Go. | `status/compile.go:compiler.library`; `conditions/poisoned.go:poisonedParts`; `conditions/registry.go:descriptors` |
| A ref alone neither registers nor implements the condition. | `conditions/display.go:DisplayFor`; `TestDisplayForUnknownRefReturnsFalse`; `conditions/registry.go` |

</details>

## The layers

![Generic recipes become rulebook parts, parts become held records, and the session lands the result of an interaction in the encounter.](../drawings/the-layers.svg)

**Key.** Read the bands from the bottom up for dependencies. Status and encounter do not import one another; resolution imports both. A solid slate line from a field names the shape it holds. Labeled dashed lines leave headings: the rulebook supplies recipes and vocabulary to the composer, the generic package that turns them into running parts; compiled definitions supply a giving and its records; the session translates resolution answers into encounter records and folds recorded beats into acts.

The generic machine does not import its composer or the rulebook. Neither generic package imports the rulebook, and the D&D effects vocabulary does not import the condition registry or items. Resolution's direct calls on the loaded encounter and the `LiveWorld` interface it reads are checked against nine allowed method names in `encounterReach`, in `resolution/encounter_reach_test.go`: `BelievedAim`, `Canvas`, `IsAllied`, `IsHostile`, `SeesWithin`, `StanceBetween`, `ToData`, `View` and `WorldView`. The check does not follow other interfaces. Resolution's outcomes carry answers rather than mutable sheets. Session does not construct checks or own the interaction bus; its exported declarations can name only allowlisted toolkit types.

<details><summary>Proof: 12 claims</summary>

| Claim | Proof |
|---|---|
| ComposeInput holds a generic machine Recipe and Vocabulary. | `mechanics/effects/composed.go:ComposeInput`; `mechanics/effects/machine/recipe.go:Recipe`; `mechanics/effects/machine/vocabulary.go:Vocabulary` |
| Resolution imports both encounter and status; neither of those imports the other. | `resolution/go.mod`; `status/go.mod`; `encounter/go.mod`; production imports in the three modules |
| BindPartInput holds the declaration; binding a machine part supplies the composer with the recipe and machine and output vocabularies. | `effects/parts.go:BindPartInput`, `BindPart`; `effects/vocabulary.go:machineVocabulary` |
| A linked record holds the assembly definition and its bindings; bindings keep the part declarations. | `conditions/linked_condition.go:LinkedCondition`; `conditions/linked_data.go:LinkedBindings` |
| Compiled status library supplies the giving's library, then the condition records' declarations. | `status/compile.go:CompileOutput`; `session/statuses.go` (GiveStatusInput); `resolution/give_status.go` (CompileDefinitions and prepare); `conditions/application.go:PreparedApplication.coordinatorCondition` |
| Session's live landing can hold the encounter. | `session/land.go:landing.Live`; `encounter/encounter.go:Encounter` |
| Session builds record inputs from resolution and folds the recorded beats to typed acts. | `session/landings.go:recordStrike`, `recordTrain`; `session/act.go:Act`; `session/act_family.go:savedPiece` |
| The machine cannot import the composer or rulebook; the composer cannot import the rulebook. | `mechanics/effects/machine/seam_test.go:TestComposerIsOutsideTheMachineSeam`, `TestImportsStayInsideTheSeam`; `mechanics/effects/seam_test.go:TestImportsStayInsideTheSeam` |
| The rulebook effects dependency check excludes the conditions package, toolkit examples and rpg-api. | `TestVocabularyStaysBelowConditionsAndItems` |
| The test compares direct encounter calls and the LiveWorld method set with the nine names in encounterReach; it does not follow other interfaces. | `resolution/encounter_reach_test.go:encounterReach`, `encounterMethodsCalled`; `resolution/resolve.go:LiveWorld` |
| Resolution outcomes carry answers rather than live sheet objects. | `TestEveryOutcomeIsAnswerShaped`; `TestEntriesReturnAnswersNotSheets` |
| Session does not construct checks or own the bus; its boundary test rejects toolkit types on exported declarations unless allowlisted. | `TestSessionConstructsNoCheck`; `TestNoBusLivesInThisModule`; `TestNoInnerTypeCrossesTheBoundary` |

</details>

## Where each rule lives

<!-- check-proof -->
| Rule | Where | Pinned by |
|---|---|---|
| At turn end, the count runs before any save is asked. | `resolution/boundary.go:boundaryMachine.at` | `TestStoryTheCountRunsOutFirst` |
| A turn count runs on its holder's turns. There are no turn ends outside a fight. | `effects/duration_part.go:bindDurationPart`; `resolution/boundary.go:boundaryTopics` | `TestAnAfterGivenPartCountsOnlyItsHoldersTurns`; `TestOutsideAFightNothingAsksForTheSave` |
| A positive hit that drops the holder to zero supplies both beats; a zero-damage hit supplies no damage beat. | `effects/vocabulary.go:machineVocabulary` | `TestAHitThatDamagesAndDropsToZeroEndsAStatusWithBothEndingsOnce`; `TestTheReasonOfAHitThatDamagesAndDropsToZeroIsTheFirstEndingHeld`; `TestAnEndOnDamagedPartIsNotEndedByAHitForNothing` |
| A later giving does not restart an already-running count armed by `ends_after_given`. | `effects/end_after_given_part.go:bindEndAfterGivenPart` | `TestAnAfterGivenPartDoesNotRestartWhenTheNameIsGivenAgain` |
| Each matching giving can halve the remaining count, rounding down. One left becomes zero. | `effects/duration_part.go:bindDurationPart`; `encounter/status_lapse.go:Encounter.ScaleStatusLapse` | `TestADurationHalvesWhatIsLeftWhenItsHolderIsGivenTheName`; `TestADurationWithOneLeftEndsWhenItsHolderIsGivenTheName`; `TestCoffeeRoundsR2HalvesSevenRemainingRounds`; `TestCoffeeRoundsWithOneLeftEndsInTheCupVerb` |
| A giving can count without an attachment. It is matched by receiver and bare ID; the coordinator's bookkeeping does not count. | `effects/vocabulary.go:givenAsRecipient`, `bindGivingTransitions` | `TestEachAntidoteThatHoldsNothingCuresPoisoned`; `TestAGivenPartIsNotEndedByTheCoordinatorsRecordOfTheNamedThing`; `TestADurationIsHalvedOncePerGivingNotOncePerRecord` |
| A part reacts only to givings after it attaches. | `effects/parts.go` (binding); `effects/vocabulary.go:bindGivingTransitions` | `TestAGivenPartDoesNotReactToGivingsBeforeAttachment` |
| A giver-kept status ends on the keeper's events or when the last receiver leaves. | `conditions/definition_bind.go:BindDefinition`; `effects/end_parts.go:bindUntilEmptyPart` | `TestAKeptStatusReadsItsKeeperAndTheKeeperHoldsItsEndings`; `TestAKeptStatusWhoseReceiverIsRemovedLeavesNothingOnItsKeeper` |
| A giving in a named group replaces only the same keeper's standing giving in that group, independently of concentration. | `conditions/linked_condition.go:sharesGroup` | `TestAGivingReplacesTheSameKeepersOlderOfItsGroupAndNoOther`; `TestTwoStandingOfOneGroupAreRefusedByTheGroupsSentence` |
| The last applicable body ID wins until it ends; overlays stack and deduplicate by ID. | `conditions/seen_as.go:SeenAs` | `TestTheBodyPlaysTheOneGivenLastAndTheEarlierOneWaits`; `TestTheSeenAnswersSurviveASaveAndALoad` |
| Poisoned's cure ends its local record. | `conditions/poisoned.go:poisonedParts`; `conditions/linked_condition.go:partEnded` | `TestPoisonedEndsWhenItsHolderIsGivenAntidoteAndOnlyThen` |
| A hit-based end-on-save needs positive damage to the holder without a drop to zero. A turn-based one asks at the holder's turn end. Success is the default ending verdict; the word can specify failure. | `effects/end_on_save_part.go:attachEndOnSave`; `resolution/boundary_checks.go:answerSave` | `TestAHitBasedEndOnSavePartAsksOnlyAboutItsHoldersLandedHits`; `TestAnEndOnSavePartDoesNotAskAtAnotherMembersTurnEnd`; `TestAnEndOnSavePartAsksAtATurnEndAndEndsOnAFailure` |
| The turn boundary supplies dice; both ordinary hit and turn-end saves have their own rows in the session. | `session/announcer.go`; `resolution/damagetaken.go`; `session/act_family.go:savedPiece` | `TestDamageSaveRows`; `TestTurnEndSaveRows` |
| A move, action or spoken line can be refused by its door. Notice limits perception rather than taking away speech. | `encounter/step.go`; `encounter/interaction_hold.go`; `encounter/utterance.go` | `TestAHeldPlayerCannotWalk`; `TestAsleepUnlockLootAndInteractionAreRefused`; `TestAsleepGuardCannotAnswerAndIsNotOffered`; `TestCannotNoticeGuardMissesAnOverheardLine` |
| A cure, hit or cast can report an incidental ending by name and reason. | `resolution/boundary.go:hearEndings`; `resolution/ended_names.go:endedNames.statusesEnded`; `session/land.go` | `TestACureInsideAGivingTellsWhatItEnded`; `TestAHitThatWakesTellsWhatItEnded`; `TestAnEndingACastOnlyCausedIsToldInEnded` |
| A reason can be rendered in words, but the production record keeps the code. | `effects/say_part.go:SayEndReason`; `encounter/activation.go` (removal payload) | `TestEveryDeclaredReasonSaysItselfByItsExactWords`; `TestEveryReasonAPartCanEndWithHasWordsOfItsOwn` |
| A held-back word is refused at a site. | `status/held_back.go:checkReleased` | `TestEachHeldBackWordIsRefusedByDefaultAndCompilesBelowTheLine`; `TestTheHeldBackListIsPinnedExactly` |

## Further reading

- [Status words and reading order](../../../rulebooks/dnd5e/status/README.md)
- [Rulebook effects and parts](../../../rulebooks/dnd5e/effects/README.md)
- [Composing effects and running the generic machine](../../../mechanics/effects/README.md)
- [Resolving interactions](../../../rulebooks/dnd5e/resolution/README.md), [recording the encounter](../../../rulebooks/dnd5e/encounter/README.md), and [composing a session](../../../rulebooks/dnd5e/session/README.md)
- [The D&D 5e rulebook module](rulebook-dnd5e.md)
- [Conditions: how one is written and where it hooks in](rulebook-dnd5e-conditions.md)
- [The status-and-effects work](https://github.com/KirkDiggler/rpg-project/issues/1670)
