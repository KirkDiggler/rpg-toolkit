---
name: rulebooks/dnd5e statuses
description: What a status is, where one lives, what a giving is, what a spell names, and what a held status that cannot play reads as
updated: 2026-12-27
confidence: drawings read from Go declarations; behavior is cited in the proof tables
---

# Statuses

**Paths:** `rulebooks/dnd5e/status/`, with the leaf that holds and fires a
status in `mechanics/effects/`, and the doors that give one in
`rulebooks/dnd5e/resolution/` and `rulebooks/dnd5e/session/`.

A **status** is data. Everything that changes a creature for a while, or
until something ends it, is one: a condition of the rules (prone,
poisoned), a spell's lasting effect (Bless, Sanctuary), a feature's
running state (raging), a monster's trait (pack tactics), a site's
blessing (the castle's `feasted`). The rulebook writes its statuses as Go
values; a world writes its own in an author's words on its list. There is
no conditions package, no part library and no second shape: the
`conditions`, `effects` and `monstertraits` packages were deleted with
[#3136](https://github.com/KirkDiggler/rpg-toolkit/pull/3136).

A status never carries out its own step. It answers questions the courier
asks of it (a roll, armor class, a giving) and says what is to be done
(deal damage, end a link, relocate its holder); the courier does it.

## Where a status lives

![A game is the rulebook's statuses, written in Go, and the world's list, written in an author's words; a site names a status by id; an entry compiles when first asked for, and a held one that cannot play loads inert by its reason.](../drawings/where-a-status-lives.svg)

**Key.** Slate lines leave a header for what it becomes or what it means.
`CompileStatus` is the one compiler of an author's words. A site names a
status by id and owns none: the words of a world's status live only on the
world's list, and `CheckAuthored` checks what a site writes against it.

<details><summary>Proof: 11 claims</summary>

| Claim | Proof |
|---|---|
| A world status is given, saved and loaded like a rulebook one. | `TestAWorldStatusIsGivenSavedAndLoaded` |
| An entry that does not compile fails its own giving and no other. | `TestAnEntryThatDoesNotCompileFailsOnlyItsOwnGiving` |
| A broken entry is had, its giving fails with `ErrBroken`, and it keeps no record. | `TestGivingABrokenEntryFailsLoudly`; `TestABrokenEntryKeepsNoRecord`; `TestABrokenEntryIsHadAndItsRecordIsNot` |
| An id on neither the rulebook nor the list is `ErrNotInGame`, never `ErrBroken`. | `TestAnEntryNotOnTheListIsNotBroken`; `TestAStatusOnNoListIsNotInTheGame` |
| A held status whose id is gone loads inert as gone. | `TestAHeldStatusGoneFromTheListLoadsInert` |
| A held status whose entry no longer fits loads inert as changed. | `TestAHeldStatusItsEntryNoLongerFitsLoadsInertAsChanged` |
| A held status whose entry does not compile loads inert as broken. | `TestAnEntryThatDoesNotCompileLoadsInertAsBroken`; `TestABrokenEntryAlreadyHeldLoadsInertAsBroken` |
| Every reader reads an inert status as nothing. | `TestEveryReaderReadsAnInertStatusAsNothing` |
| A site's blocks and a world entry are checked as they are written. | `TestCheckAuthored`; `TestCheckWorld` |
| A site writes no status words, `kept_by` included: the loader refuses the root `statuses:` and names a status by id only, and `kept_by` is read from the world's list against the one table. | `encounter/dungeonspec/retired_words.go:statusesAreTheWorlds`; `status/words.go:table`; `TestDungeonspec_TheRootStatusesIsRefusedByName` |
| A status its giver keeps, given by a prop or a table game (no sheet to keep it on), is refused at the content check and at launch, in the giver's words. | `TestALiveKeptStatusASheetlessGiverWouldKeepIsRefusedAtLaunch`; `TestCheckKeptStatusGivers` |

</details>

## One giving

![A giving is an id and what fills its holes; Give refuses in words, and what is held is saved as Data, which Load gives again; a second giving does what the status's Again says.](../drawings/a-giving.svg)

**Key.** Slate lines leave a header for what follows. A hole is a string
in the status that starts with `$`; only a giving fills one (the giver, the
link, a relocate's place). An author's words cannot leave one by accident:
author text that starts with `$` is refused.

<details><summary>Proof: 10 claims</summary>

| Claim | Proof |
|---|---|
| A second giving of a status whose again is refused is refused in words. | `TestRagingHeldIsRefusedAsTheOldFeatureWas`; `TestASiteStatusIsRefusedByItsName` |
| Every other again is not refused. | `TestEveryOtherAgainIsNotRefused`; `TestAgainOfReadsEachOfTheFour` |
| Two givers of a status whose again stacks are both held and both count: two +5 maximum-HP benefits add. | `TestTwoGiversOfAStackingStatusBothCountOnStatuses` |
| A giving that starts over starts its count over: the wait is armed again, and one Wait ends the renewed holding. | `TestNextTurnR9OrdinaryRestartRearmsTheWait` |
| A held status that stops a giving refuses it, in its own words. | `TestAHeldStatusThatStopsTheGivingRefusesIt`; `TestTheCooldownRefusesItselfInTheSameWords` |
| A relocate sets its holder down where the giving says. | `TestTheGivingNamesThePlace`; `TestTheSameStatusSetsDownWhereEachGivingSays` |
| A giving that names no place is refused. | `TestAGivingThatNamesNoPlaceIsRefused` |
| A status names no place of its own. | `TestAStatusNamesNoPlaceOfItsOwn` |
| Author text that starts with `$` is refused; a `$` inside text is text. | `TestAuthorTextThatStartsWithAHoleIsRefused`; `TestADollarInsideTextIsText` |
| The released words are exactly the checked-in table. | `TestWordsIsExactlyTheReleasedTable` |

</details>

## What a spell names

![A spell's cast profile names each status it gives in Effects, or on a hit in its attack's OnHitStatuses, with who receives it and which hole the other party fills; the courier gives each through the game.](../drawings/a-spell-names-what-it-gives.svg)

**Key.** Slate lines from field rows point to the shape the field holds.
**1:** every effect gives a status; a cast effect has no other half.
**2:** one save gates every status the cast gives the saver. **3:** the
other party fills the named hole. **4:** concentration and a spell's
lasting are statuses given to the caster under the casting's link;
`spell_lasting` is a count of rounds on the caster's clock.

<details><summary>Proof: 5 claims</summary>

| Claim | Proof |
|---|---|
| Nothing a cast gives is a condition: every effect of every spell gives a status. | `TestNothingACastGivesIsACondition` |
| A cast effect with no status is refused. | `TestAnEffectThatGivesNoStatusIsRefused` |
| A condition's old words on a cast effect no longer read. | `TestAConditionsWordsOnAnEffectDoNotRead` |
| Bless is armed as rounds on its caster, and its lapse ends every target. | `TestBlessIsArmedAsRoundsOnTheCaster`; `TestBlessLapsingEndsEveryTarget` |
| A rest ends a spell's lasting; a fight's end does not. | `TestARestEndsItAndTheFightsEndDoesNot` |

</details>

## A status's name

Every status's ref is `refs.Statuses`, `dnd5e:statuses:<id>`, the same ref
`status.RefOf(id)` makes; every entry names a rulebook status.

<details><summary>Proof: 1 claim</summary>

| Claim | Proof |
|---|---|
| Every `refs.Statuses` entry is a rulebook status equal to `status.RefOf(id)`. | `TestEveryRefNamesARulebookStatus` |

</details>

## What an offer costs

An offer's cost (`effects.Cost`) names who pays what under an outer key.
Two outer keys are reserved and are no status: `status.TurnCost` (`turn`),
the turn's action, bonus action, reaction or movement, and
`status.PoolCost` (`pool`), pools on the payer's sheet by resource key and
how many. Every other outer key is a held status whose resource pays.
`status.SplitCost` returns the three parts apart: the turn, the payer's
pools, and what held statuses pay. `Game.Check` accepts a `pool` cost with
no status and any key, since it cannot know the payer's sheet, and refuses
an amount that is not a whole number above zero. `turn` and `pool` are
refused as a status id wherever an id is taken: the rulebook's list, a
world's list, `Game.WithShapes` and `CompileStatus`. Pricing the payer's
part on its sheet is `rulebooks/dnd5e/resolution`'s.

The cleric's Warding Flare and Wrath of the Storm are statuses that hold no
count: each offer costs the turn's reaction and one of the payer's
`warding_flare` or `wrath_of_the_storm` pool, which the cleric's domain row
brings the sheet (the character component page, "Every class pool comes
from a row").

<details><summary>Proof: 7 claims</summary>

| Claim | Proof |
|---|---|
| `SplitCost` returns the turn's part, the payer's pools and the held part apart. | `TestCourierSuite/TestPoolCosts`; `TestCourierSuite/TestTurnCosts` |
| The check accepts a `pool` cost naming any key with no status, and refuses 0, -1 and 1.5. | `TestCourierSuite/TestPoolCosts` |
| `pool` is refused as a status id on the rulebook's list, a world's list, by `WithShapes` and by `CompileStatus`, as `turn` is. | `TestCourierSuite/TestNewGameRefusesIDs`; `TestCourierSuite/TestWithShapesRefusesTheCostsReservedNames`; `TestCompileStatusWordsSuite/TestReservedIDsAreRefused` |
| Warding Flare and Wrath of the Storm hold no resources, fill and drain nothing, and a long rest changes nothing they hold. | `TestClericPortSuite/TestTheStatusesHoldNoCount` |
| Each of their offers costs the turn's reaction and one of the payer's pool of the feature's key, and nothing held. | `TestClericPortSuite/TestWardingFlareCostsTheReactionAndAPoolUse`; `TestClericPortSuite/TestWrathCostsTheReactionAndAPoolUse` |
| A Light or Tempest cleric made through the draft holds its status given with nothing but what it came from, holding no resources. | `TestClericPoolsSuite/TestTheHeldStatusCarriesNoCount` |
| Every pool a rulebook status's offer names on its payer is one some class's or subclass's rows bring. | `TestClericPoolsSuite/TestEveryPoolAnOfferCostsIsOneARowBrings` |

</details>

## The courier's side

`rulebooks/dnd5e/resolution` carries these statuses: its courier holds
what each creature and place holds, raises events at them, and does the
steps they answer with. A status never rolls; it asks, and the courier
rolls and fires the result back at the status that asked.

![A status asks a save as a step and the courier rolls it, then fires the result back at the status that asked; a missing fact refuses the firing, through an effect or an ending.](../drawings/the-courier-rolls-what-a-status-asks.svg)

<details><summary>Proof: 6 claims</summary>

| Claim | Proof |
|---|---|
| A save a status asks is rolled by the courier with the call's roller. | `TestATurnEndSaveIsRolledWithTheBoundarysRoller` |
| The result is fired back at the status that asked, not at every holder that hears saves. | `TestAResultFiresAtTheStatusThatAsked` |
| A failed save ends the status that asked it. | `TestAFailedTurnEndSaveEndsItsStatus` |
| A save a status asked can pause on an offer at its die. | `TestAResistedConcentrationSavePausesOnTheDie` |
| A fact an effect's When reads and the event leaves out refuses the firing, naming the status. | `TestAMissingFactRefusesTheFiringAndNamesTheStatus` |
| An ending's missing fact refuses the firing too, and on a giving's taken nothing is taken. | `TestAnEndingMissingItsFactRefusesTheFiring`; `TestAnEndingMissingItsFactOnTakenRefusesTheGiving` |

</details>

An offer's price is priced on the payer's sheet. The courier puts the
turn part of the offer's cost and the pools it names on the payer
(`status.PoolCost`) into one `combat.SpendProfile` (`offerCost`): a
chooser `combat.CanPay` refuses is not asked and nothing is passed over,
and a yes pays both at the door with `combat.Pay`, all or none; a no pays
nothing. A monster's sheet keeps only its kit's pools, so a monster
holding the cleric's Warding Flare is not asked. Offers of one status on
one hearing are one question only at the same turn part and the same
pools. What a status that keeps its own count spends is stated on the
pause as `Cost.Uses` and paid by the taking, after the choice.

<details><summary>Proof: 9 claims</summary>

| Claim | Proof |
|---|---|
| A drafted Light cleric attacked by a creature it sees is asked at a reaction and one `warding_flare` in `Profile.Pools`, nothing spent at the pause; a yes spends one use and the reaction and the attack rolls at disadvantage. | `TestOfferPoolCostSuite/TestALightClericIsAskedAndAYesPaysTheReactionAndAUseAtTheDoor` |
| A chooser answering at the host's door, with no pause, pays one `warding_flare` and the reaction on a yes, and neither on a no. | `TestOfferPoolCostSuite/TestAChooserAtTheHostsDoorPaysThePoolAndTheReaction` |
| A cleric with no use left, or no reaction left, is not asked and spends nothing. | `TestOfferPoolCostSuite/TestAClericWhoCannotPayIsNotAsked` |
| A decline spends neither the use nor the reaction. | `TestOfferPoolCostSuite/TestADeclineSpendsNothing` |
| A drafted Tempest cleric is asked once with two choices at one price; one yes spends one use and the other choice is not asked. | `TestOfferPoolCostSuite/TestATempestClericIsAskedOnceWithTwoChoicesAndOneYesSpendsOneUse` |
| A pause saved as JSON charges the price it froze, pool included; the price with the pool edited off is refused. | `TestOfferPoolCostSuite/TestASavedPauseChargesTheFrozenPricePoolIncluded` |
| A monster holding Warding Flare is not asked: `combat.CanPay` refuses a wolf a `warding_flare`. | `TestOfferPoolCostSuite/TestAMonsterHoldingTheStatusIsNotAsked` |
| Two offers of one status at the same turn part and different pools are asked apart: the first alone at its pool, then, declined, the second alone at its own. | `TestOfferPoolCostSuite/TestOffersAtDifferentPoolsAreNotOneQuestion` |
| A status that keeps its own count states one use on the pause, pays it once on a yes, and is not asked with none left. | `TestCostUsesSuite/TestAStatusWithUsesLeftStatesOneUse`; `TestCostUsesSuite/TestATakenOfferPaysOneUseOnce`; `TestCostUsesSuite/TestAStatusWithNoUsesLeftIsNotOffered` |

</details>

The encounter keeps a part's clocks and tells what ended:

![A next-turn part can end on its holder's fight turn or on a one-round deadline kept by the encounter.](../drawings/two-clocks.svg)

![A reported status ending carries its name and reason; endings from a first-admission long rest are not told.](../drawings/where-an-ending-is-told.svg)

## Further reading

- [Status words, the four agains and worked examples](../../../rulebooks/dnd5e/status/README.md)
- [The leaf that holds and fires a status](../../../mechanics/effects/README.md)
- [Resolving interactions](../../../rulebooks/dnd5e/resolution/README.md), [recording the encounter](../../../rulebooks/dnd5e/encounter/README.md), and [composing a session](../../../rulebooks/dnd5e/session/README.md)
- [The D&D 5e rulebook module](rulebook-dnd5e.md)
- [Where the conditions went](rulebook-dnd5e-conditions.md)
