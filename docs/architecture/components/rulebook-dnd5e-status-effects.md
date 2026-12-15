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

- **Holds:** The compiler turns changes and endings into **parts**—pieces of behavior, such as ending on damage—or settings on those parts, then checks the resulting definition library.
- **Falls short:** `when_given` and `again` are not parts: the code that gives the status decides what to do on the first and later givings.

> all status should have a listener for removing itself

- **Holds:** A part can end the giving when its **holder**, the member whose sheet carries its record, rests or takes damage.
- **Falls short:** The encounter keeps round deadlines and tells the status when they run out, and [outside a fight no turn is announced](https://github.com/KirkDiggler/rpg-project/issues/1803) for a next-turn ending or a turn-end save.

> conditions are what we want to be a composition of effects long term.

- **Holds:** Blessed, Baned and Poisoned use lists of the same parts a site can use, while Raging builds its own recipe for the shared effects composer.
- **Falls short:** Thirty-seven other named entries in the registry are written directly in Go, alongside the generic entry for authored records; reserved IDs with no implementation are not included in those counts.

> a status effect could carry an animation with it so as long as the effect is active, the animation plays

- **Holds:** A `seen_as` part supplies a body or overlay ID, and the session passes the sheet's answer to the observers who can see that member.
- **Falls short:** The toolkit supplies IDs, not animation playback; what the server and screen do with them is outside this repository.

<details><summary>Proof: 11 claims</summary>

| Claim | Proof |
|---|---|
| Changes and maintenance produce or configure parts; the definition library is checked. | `status/compile.go:compiler.change`, `compiler.rule`, `compiler.library`; `conditions.CompileDefinitions` |
| `when_given` and `again` are separate from parts and are interpreted by the giving path. | `status/compile.go:CompileOutput`; `resolution/give_status.go:GiveStatus` |
| An end-on part can end a giving when its holder rests or takes damage. | `effects/end_parts.go:bindEndOnPart`; `conditions/linked_condition.go:partEnded` |
| Encounter maintains the deadline and reports lapse; free roam has no next-turn or turn-end-save event. | `TestALapseFiresWhenTheWorldReachesItsRound`; `encounter/clocks.go:EndTurn`; `resolution/boundary.go:boundaryTopics`; rpg-project#1803 |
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

A **giving** is one status given once. It has two kinds of record:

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

The keeper's record does not count as holding the status by itself. The session tells each receiver at the address it got back, even when a restart adds no attachment.

**Recorded behavior, not chosen rules:**

1. Two givers get separate givings, so two +5 maximum-hit-point benefits add to +10.
2. Restarting for a different group removes the standing giving before remaking it, which can cap even a retained member's hit points in between.
3. Adjacent due grants from different entries into the same creature's state can be grouped if their receivers do not overlap.
4. The site loader keeps a separate top-level word list, including `kept_by`.

Damage to the keeper ends [Kathy's blessing](../../../rulebooks/dnd5e/status/testdata/stories/kathy_keeps_a_blessing_up_for_alice.txt) for every receiver; damage to a receiver does not. When the last receiver leaves, `until_empty` ends the keeper's record. A prop or table with no sheet cannot be the keeper.

A giving that adds nothing to a sheet can still count as given, including a restart that keeps its existing records. An ignored repeat does not count, and a keeper's own record does not make the keeper a receiver.

<details><summary>Proof: 32 claims</summary>

| Claim | Proof |
|---|---|
| A giving links one keeper record to receiver records; one keeper-kept request answers each receiver. | `conditions/linked_data.go:LinkedRole`; `resolution/give_status.go:GiveStatusInput`, `GiveStatusOutput` |
| `LinkedCoordinator` owns the shared lifetime, one per giving. | `conditions/linked_data.go:LinkedCoordinator`; `conditions/application.go:CreateApplication` |
| `LinkedRecipient` owns the receiver's local parts and links to the coordinator. | `conditions/linked_data.go:LinkedRecipient`; `conditions/application.go:CreateRecipient` |
| Ordinary site givings put both records on the receiver. | `status/compile.go:library`; `conditions/definition_bind.go:BindDefinition` |
| Kept site givings put the coordinator on the giver and the benefits on the receivers. | `TestCompileWithKeptByGiverPutsTheGivingOnItsUser`; `TestAKeptStatusReadsItsKeeperAndTheKeeperHoldsItsEndings` |
| The session asks once for a kept giving even for one receiver. | `session/statuses.go:giveStatusGroup`, `askStatus`; `resolution/give_status.go:GiveStatusInput.Members` |
| A kept application ID includes the session, status ID and giver. | `session/statuses.go:keptStatusApplicationID` |
| The session lands a kept giving before the next ask. | `session/statuses.go:giveStatusGroup`, `landStatus` |
| The session asks the holding provider rather than reading a linked role directly. | `session/statuses.go:heldStatusIDs`, `isHeldCondition`; `session/status_landing.go:heldFacts` |
| A linked recipient counts as holding. | `conditions/linked_condition.go:IsHeldByHolder` |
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
| The loader has an independent top-level word list that includes `kept_by`. | `encounter/dungeonspec/statuses.go:statusWords`; `status/words.go:table`; `TestDungeonspec_AStatusCarriesKeptByInTheAuthorsWords` |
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
| **Giving (application)** | One status given once, stored as its own record and a record for each receiver. |
| **Coordinator** | The giving's own record. |
| **Recipient** | A receiver's record. |
| **Keeper** | The member whose sheet holds the giving's own record. |
| **Group** | A name that lets a keeper replace their standing giving with another of the same group. |
| **Seen as** | What the last applicable held status says the body does, plus what is drawn on it, each overlay once. |
| **Held-back word** | A word or value the rules implement but do not allow at sites. |
| **Follow-up** | A question a part appends to an event for its publisher to answer, such as a saving throw. |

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

![A status counts its holder's fight turns in its own parts, while the encounter keeps world-round deadlines and reports when they expire.](../drawings/two-clocks.svg)

**Key.** Slate lines leave headers to show what follows each event or request. The turn event carries a fight round; the encounter's world clock stores the furthest world round reached. A world-round count stores a deadline, not a value that changes each round. World time advances in free roam and fights, and a rest can pass a deadline in one jump.

1. [Outside a fight there is no turn](https://github.com/KirkDiggler/rpg-project/issues/1803), so a next-turn ending or a turn-end save cannot run there.

A site can give a status for a number of world rounds with `until`. A record can ask to start or scale a count; resolution passes the request to the session, which changes the encounter's timer. Scaling answers whether the count existed and what remains; halving one remaining round ends it during that giving. When a count runs out, the session hands resolution the count that expired and resolution publishes its lapse event.

The round words can work together. `ends_after_given` starts a named count the first time the matching giving counts, even if it adds no attachment. `rounds_halve_when_given` halves the giving's own count, rounding down, each time the matching giving counts. The two turn forms are held back from sites.

<details><summary>Proof: 26 claims</summary>

| Claim | Proof |
|---|---|
| Status parts count the holder's fight turns; encounter owns and expires the world-round deadlines. | `effects/duration_part.go:bindDurationPart`; `encounter/status_lapse.go:ArmStatusLapse`; `TestALapseFiresWhenTheWorldReachesItsRound` |
| A turn end identifies the subject and fight round. | `events/events.go:TurnEndEvent` |
| The duration part keeps remaining turns in its bag. | `effects/duration_part.go:bindDurationPart` |
| The part decrements at its own holder's turn end. | `effects/duration_part.go:bindDurationPart`; `effects/vocabulary.go:BeatTurnEnd`, `Holder` |
| Outside fights no turn is announced, so next-turn endings and turn-end saves do not run. | `encounter/clocks.go:EndTurn`; `resolution/boundary.go:boundaryTopics`; `effects/end_on_save_part.go:attachEndOnSave`; rpg-project#1803 |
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
