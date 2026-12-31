---
name: rulebooks/dnd5e/character module
description: Character creation mechanics — two-phase draft/finalize, the three-identifier choice model, source clearing, equipment structure, compilation, validation, worked examples, and known gaps
updated: 2026-12-30
confidence: high — moved verbatim from rulebooks/dnd5e/character/CLAUDE.md (the injected file now carries only charter, laws, and pointers); code references re-verified against draft.go
---

# rulebooks/dnd5e/character — creation mechanics

Loaded on demand: this is the deep dive for sessions changing character
creation mechanics. The laws and acceptance gates that bind all character work
live in `rulebooks/dnd5e/character/CLAUDE.md` (the injected file).

## The two-phase creation pattern

```go
// Phase 1: Build draft with choices
draft := character.NewDraft(...)
draft.SetName(...)
draft.SetRace(...)
draft.SetClass(...)
draft.SetBackground(...)

// Phase 2: Finalize when complete
character, err := draft.Finalize()
```

Why this shape: incremental building; validation only when complete (Finalize);
"save and continue later" workflows; clear separation — Draft is mutable,
Character is immutable.

## The choice model — three identifiers

```go
type ChoiceData struct {
    Category shared.ChoiceCategory  // WHAT: ChoiceSkills, ChoiceEquipment, etc.
    Source   shared.ChoiceSource    // WHERE: SourceClass, SourceRace, SourceBackground
    ChoiceID ChoiceID               // WHICH: "fighter-armor", "barbarian-skills"

    // One selection field populated based on Category
    SkillSelection         []skills.Skill
    EquipmentSelection     []shared.SelectionID
    // ... etc
}
```

The three-level hierarchy:

1. **Source** — where did this choice come from? (class, race, background, player)
2. **Category** — what type of choice is this? (skills, equipment, languages)
3. **ChoiceID** — which specific choice requirement? (fighter-armor vs barbarian-weapons)

Why it matters: changing class clears ALL SourceClass choices; multiple
equipment choices per source are allowed (armor + weapons + pack); the same
category from different sources coexists (class skills + background skills).

## Source-level clearing and deduplication

Two levels, both in `draft.go`:

**Level 1: `clearChoicesBySource`** — removes ALL choices of a source.
Called at the start of SetClass/SetRace/SetBackground before recording new
choices.

**Level 2: `recordChoice`** — within a source, equipment removes only
matching ChoiceIDs (so multiple equipment choices coexist); other categories
replace on Category AND Source match.

```go
// The pattern in every setter:
d.clearChoicesBySource(shared.SourceClass)   // Step 1: clear old choices
d.recordChoice(skillChoice)                  // Step 2: record fresh
d.recordChoice(equipmentChoice1)
d.recordChoice(equipmentChoice2)
```

## Equipment choice structure

Two levels: a **Choice** ("fighter-armor") lists **Options**
("fighter-armor-a": chain-mail …, "fighter-armor-b": leather …). The player
picks one option and receives all items in it. Recording:

```go
d.recordChoice(choices.ChoiceData{
    Category:           shared.ChoiceEquipment,
    Source:             shared.SourceClass,
    ChoiceID:           "fighter-armor",           // The choice
    OptionID:           "fighter-armor-a",          // The selected option
    EquipmentSelection: [...items...],             // Items from that option
})
```

A class has multiple equipment choices (armor, weapons, pack), all
`SourceClass` and `ChoiceEquipment`, differentiated by ChoiceID.

## Compilation

`Finalize()` orchestrates compilation (`draft.go`): validate completeness →
compile base stats (race modifiers) → proficiencies (race, class, background)
→ inventory (fixed grants plus equipment choices, preserving declared
quantities) → cantrips/spells → features → build the Character entity.

Each compilation method (`compileAbilityScores`, `compileProficiencies`,
`compileInventory`, `compileSpells`, `compileFeatures`) is stateless — a pure
function of draft data.

## Every class pool comes from a row

A class row (`classes.Grant`) brings pools as it brings statuses, and a
subclass row brings them the same way:
`Grant.Pools` holds a `classes.PoolRef` per pool, written in the engine's
words (`mechanics/effects/pools`): its key, its `Size` (a `pools.Amount`)
and its `Refills`, one `pools.Refill` per event that fills it. A size is a
number (`{N: 2}`) or a named number (`{From: "monk_level"}`); all of it is not
a size. A refill line's `On` is the word the status rulebook raises for that
rest (`status.ShortRest`, `status.LongRest`), and its `Fill` is all of it, a
number, or a named number. A pool that comes back on a short rest and on a
long rest writes both lines: one event never stands for another, and nothing
stands in for "a long rest covers a short one".

The named numbers are answered in one place, `classes.Numbers`, from plain
inputs (`classes.NumbersInput`: the level held in each class, the character
level and the ability modifiers). It answers one level per class
(`monk_level` and its siblings, 0 for a class not taken), `character_level`,
`half_hit_dice` (half the character level, rounded down, at least 1) and one
"modifier, at least 1" per ability (`charisma_modifier_at_least_1` and its
siblings). A row writes the word, never a function.

The rows:

| Class | Pool | Row | Size | Refill lines |
|---|---|---|---|---|
| Barbarian | `rage_charges` | 1, said again at 3, 6, 12, 17, 20 | 2, then 3, 4, 5, 6, and 0 at 20 | long rest: all |
| Fighter | `second_wind` | 1 | 1 | short rest: all; long rest: all |
| Fighter | `action_surge` | 2 | 1 | short rest: all; long rest: all |
| Bard | `inspiration` | 1 | `charisma_modifier_at_least_1` | long rest: all |
| Monk | `ki` | 2 | `monk_level` | short rest: all; long rest: all |
| every class | `hit_dice` | 1 | `character_level` | long rest: `half_hit_dice` |
| Cleric, Light domain | `warding_flare` | subclass row 1 | `wisdom_modifier_at_least_1` | long rest: all |
| Cleric, Tempest domain | `wrath_of_the_storm` | subclass row 1 | `wisdom_modifier_at_least_1` | long rest: all |

Hit dice are written once, in `classes`, as the pool every class brings at
level 1, not on each class's rows. `classes.GetPoolsForClassAndSubclass`
gives the pools a class level and subclass hold, one per key, each with its
own copy of its lines: the every-class pools, then the class's rows and the
subclass's rows (`classes.GetSubclassGrants`) up to that level in level
order, a class row before a subclass row of the same level, a later row that
says a key again being the pool. A subclass brings its pools only to its own
class (`classes.Data.Subclasses`). `classes.GetPoolsForLevel` is its class
half: the same answer with no subclass. A size that answers zero
means the character holds no such pool: barbarian 20 says rage with 0,
because rage is unlimited there. Each key is spelled on the row because
`resources` imports `classes`; it is the same key as the `resources`
constant.

The sheet holds its pools as one `pools.Pool` keyed by resource key
(`Character.resources`) and names none of them:

- `buildClassResources` (`character/draft.go`) builds every pool
  `GetPoolsForClassAndSubclass` gives for the class and the sheet's subclass
  as a `pools.Resource`, full at its size resolved
  from the named numbers at that class level and character level
  (`numbersAt`), its lines copied from the row, so a held pool never has
  `From` set; a pool whose size answers zero is not built. Spell slots are
  the one class pool not from a row: `addSpellSlots` sizes them from the
  class's spell progression table, each with one line, a long rest fills all
  of it.
- `resizeClassResources` (`character/advance.go`) replaces each row's pool
  with the freshly built one, full at its new size, and reports the move when
  its maximum changed. A level is taken at a long rest, never inside an
  encounter, so the pool meets its new size full. A row's pool whose size now
  answers zero is removed and reported as moved to 0. Spell slots grow by the
  difference and keep what was spent.
- `Load` and `LoadFromData` (`character/load.go`) put every saved pool back
  at its saved counts with no line (`loadResources`); then `sizeRowPools`
  rebuilds each pool the rulebook gives the character's classes from the
  rulebook, never from the saved maximum: the saved current is kept, lowered
  to the size when above it, a row's pool the save does not hold is added
  full, and a row's pool whose size answers zero is removed. A saved spell
  slot pool is sized from the table the same way; a slot pool the save does
  not hold is not added. A saved key the rulebook does not give keeps its
  saved counts and fills on no rest.

The saved shape (`Data.Resources`, `RecoverableResourceData`) is a count and
a size, `current` and `maximum`. What fills a pool is never saved and never
read from a save: a save written with the old `reset_type` field still
decodes, and the field decides nothing.

The sheet reads a pool through `Character.ResourceStatus` (what is left, the
size, and whether it is held) and hands none out; a feature spends one by key
through `Character.UseResource`, which drains exactly the amount through
`pools.Pool.Apply` or takes nothing.

A subclass's pool needs no case in `character`: the sheet's subclass is set
before its pools are built at creation, at a level and at a load, and each
of the three asks with it. The cleric's domain reactions (Warding Flare,
Wrath of the Storm) are such pools; the statuses the cleric holds for them
hold no count, and their offers' cost names the pool on the payer
(`status.PoolCost`).

<details><summary>Proof: 42 claims</summary>

| Claim | Test |
|---|---|
| The monk's level 2 row brings ki, sized by `monk_level`, with a short rest line and a long rest line, each all | `TestPoolRefSuite/TestMonkLevelTwoBringsKi` |
| Merging a monk's rows to level 2 carries its one pool, ki | `TestPoolRefSuite/TestMergeGrantsCarriesPools` |
| The barbarian's rows bring rage, 2 at 1 and 2, 3 at 3 and 5, 4 at 6 and 11, 5 at 12 and 16, 6 at 17 and 19, a size of 0 at 20, with one line, a long rest fills all | `TestPoolRefSuite/TestBarbarianRowsBringRage` |
| The fighter's rows bring Second Wind at 1 and Action Surge from 2, each 1, each with a short rest line and a long rest line | `TestPoolRefSuite/TestFighterRowsBringSecondWindThenActionSurge` |
| The bard's row brings Bardic Inspiration sized by `charisma_modifier_at_least_1`, which reads Charisma and is at least 1, with one long rest line | `TestPoolRefSuite/TestBardRowBringsBardicInspiration` |
| Every class brings hit dice at level 1, sized by `character_level`, with one line, a long rest fills `half_hit_dice` | `TestPoolRefSuite/TestEveryClassBringsHitDiceAtLevelOne` |
| A key four rows say is held once, at the latest row's size | `TestPoolRefSuite/TestALaterRowSaysThePoolAgain` |
| A pool `GetPoolsForLevel` returns shares no lines with the rulebook | `TestPoolRefSuite/TestAReturnedPoolSharesNoLinesWithTheRulebook` |
| No pools below level 1 or for an unknown class | `TestPoolRefSuite/TestNoPoolsBeforeLevelOneOrForAnUnknownClass`, `TestSubclassPoolSuite/TestNoPoolsBeforeLevelOneOrForAnUnknownClass` |
| The Light domain brings `warding_flare` and the Tempest domain `wrath_of_the_storm` at cleric 1, 5 and 20, each sized by `wisdom_modifier_at_least_1` with one line, a long rest fills all; neither brings the other's and the Life domain brings neither | `TestSubclassPoolSuite/TestTheLightAndTempestDomainsBringTheirReactionsUses` |
| The class's pools come with the subclass's; `GetPoolsForLevel` names no subclass pool; a subclass with no pools, or none, adds none | `TestSubclassPoolSuite/TestTheClassPoolsComeWithTheSubclassPools` |
| A Light domain named beside a fighter brings it nothing | `TestSubclassPoolSuite/TestASubclassOfAnotherClassBringsNothing` |
| Every granted pool, a class row's or a subclass row's, has a key, a size that is a number or a named number and not all, a size when a key is first said, at least one line, lines `pools.Pool.Check` accepts, and lines only on the two rest words | `TestPoolRefSuite/TestEveryGrantedPoolIsWellFormed`, `TestPoolRefSuite/TestTheWellFormedCheckRefusesWhatItNames` |
| Every named number a row writes, as a size or a fill, is one `classes.Numbers` answers | `TestNumbersSuite/TestEveryNameARowWritesIsAnswered`, `TestNumbersSuite/TestTheWalkRefusesAnUnansweredName` |
| Each class's level number is that class's level, 0 when not taken | `TestNumbersSuite/TestEveryClassHasItsLevel` |
| `character_level` is the character level; `half_hit_dice` is 1, 1, 1, 2, 2, 10 at levels 1, 2, 3, 4, 5, 20 | `TestNumbersSuite/TestCharacterLevelAndHalfHitDice` |
| Each ability's "modifier, at least 1" is its modifier, 1 for a zero or negative one | `TestNumbersSuite/TestEveryAbilityModifierAtLeastOne` |
| Every key a row spells is its `resources` key | `TestEveryPoolFromARowSuite/TestEverySpelledKeyIsItsResourceKey`, `TestRowPoolSuite/TestTheMonkRowKeyIsTheKiResource` |
| A bard with Charisma 8 has 1 use, with Charisma 16 has 3 | `TestEveryPoolFromARowSuite/TestBardicInspirationIsTheCharismaModifierAtLeastOne` |
| A bard saved with Charisma 16 and inspiration 5 of 5 loads as 3 of 3, through `Load` and `LoadFromData` | `TestEveryPoolFromARowSuite/TestASavedInspirationIsSizedFromCharisma` |
| A created barbarian's rage and hit dice: spend one, a short rest leaves them, a long rest fills them, both loaders read the same counts | `TestEveryPoolFromARowSuite/TestABarbariansPools` |
| A level 2 fighter's Second Wind and Action Surge: spend one, a short rest fills them; hit dice: a long rest fills them; both loaders read the same counts | `TestEveryPoolFromARowSuite/TestAFightersPools` |
| A created bard's inspiration and hit dice: as the barbarian's | `TestEveryPoolFromARowSuite/TestABardsPools` |
| A level 2 monk's ki: a short rest fills it; hit dice: a long rest fills them; both loaders read the same counts | `TestEveryPoolFromARowSuite/TestAMonksPools` |
| A level 1 fighter with Second Wind and a hit die spent, advanced to 2, has Second Wind 1 of 1, Action Surge 1 of 1 and hit dice 2 of 2 | `TestEveryPoolFromARowSuite/TestAFighterMeetsLevelTwoFull` |
| A level meets its hit dice full | `TestAdvanceSuite/TestALevelMeetsItsHitDiceFull` |
| A level meets a row's pool full, and reports it only when its maximum moved | `TestRowPoolSuite/TestAdvanceFillsARowsPool` |
| Barbarian 20 holds no rage pool: the resize removes it and reports 2 to 0; a strict load of a saved rage pool at 20 drops it | `TestEveryPoolFromARowSuite/TestALevelTwentyBarbarianHoldsNoRagePool` |
| A saved hit dice maximum of 9 at level 2 loads as 2, keeping the saved 1 left, through `Load` and `LoadFromData` | `TestEveryPoolFromARowSuite/TestASavedHitDiceMaximumIsNotTrusted` |
| The load's sizing counts hit dice by the character level, not a class level | `TestEveryPoolFromARowSuite/TestLoadSizingCountsHitDiceByTheCharacterLevel` |
| A load sizes ki from the row, not the save | `TestRowPoolSuite/TestLoadSizesARowsPoolFromItsRow` |
| `LoadFromData` sizes ki the same way, and adds it full when it drops a malformed saved ki | `TestRowPoolSuite/TestLenientLoadSizesARowsPoolFromItsRow` |
| An unseeded monk's ki from creation through spend, short rest, reload and status view | `TestRowPoolSuite/TestAMonksKiFromCreationToRest` |
| A Light cleric made through the draft holds `warding_flare` and a Tempest cleric `wrath_of_the_storm` at 3 with Wisdom 16 and 1 with Wisdom 8, full, with one line, a long rest fills all; neither holds the other's | `TestClericPoolsSuite/TestAReactionDomainClericHoldsItsPoolFull` |
| A Life or War cleric holds neither | `TestClericPoolsSuite/TestAClericOfAnotherDomainHoldsNeither` |
| Spent to 0, a short rest leaves the cleric's pool at 0 and a long rest fills it | `TestClericPoolsSuite/TestAShortRestLeavesItSpentAndALongRestFillsIt` |
| A save and a load keep a spent use; loaded with Wisdom 18 the pool is 4, keeping what was left | `TestClericPoolsSuite/TestASaveAndALoadKeepTheSpentCountAndReadTheSize` |
| A cleric at level 2 meets its pool full | `TestClericPoolsSuite/TestALevelUpMeetsItFull` |
| A Light or Tempest cleric's save that does not hold its pool loads with it full, 3 with Wisdom 16 and 1 with Wisdom 8 | `TestClericPoolsSuite/TestASaveWithoutThePoolLoadsItFull` |
| A save with `reset_type` on its resources loads; ki saved as long rest still fills on a short rest, hit dice saved as short rest do not, a key no row gives fills on neither rest, and the sheet saves no `reset_type` | `TestClassPoolIsTheEnginePoolSuite/TestASavedResetTypeDecidesNothing` |
| A read tells a held pool, an empty one and a missing one apart | `TestCharacterResourceSuite/TestResourceStatusReadsAHeldPool`, `TestCharacterResourceSuite/TestResourceStatusTellsAMissingPoolFromAnEmptyOne` |
| A spend drains exactly the amount and marks the sheet, or takes nothing: more than is left, a negative amount, a key not held | `TestCharacterResourceSuite/TestUseResourceDrainsExactlyOrNothing` |

</details>

### A rest raises its event at the pool

`Character.recoverOnRest` raises the rest's event once at the sheet's pool:
`c.resources = c.resources.Raised(<the rest's word>, c.poolNumbers())`, with
`string(status.ShortRest)` for `ShortRest` and `string(status.LongRest)` for
`LongRest`. Each pool with a line on that event fills by its line, up to its
size, a named number read from the character's named numbers
(`classes.Numbers` at its own levels); every other pool is left as it was. No
code asks a pool what kind it is. A pool keeps no listener on the bus: a
`RestEvent` published straight on the bus refills nothing. Item pools refill
by their own `restore_on` (`restoreItemPools`) through one unexported
helper, `itemRestCovers` (`character/worn_items.go`): like for like, and a
long rest also refills what resets on a short one. It is the item pools'
rule alone, never called for a class pool, and goes when item pools become
the engine's pool (ruled on rpg-project#1977). `TestItemRestCoversSuite` holds its four cases.

The rest report (`refilledSince`) names a pool the sheet holds as refilled
only when its count rose across the rest and it has a line on the rest's
event.

<details><summary>Proof: 10 claims</summary>

| Claim | Test |
|---|---|
| A level 3 monk at 1 ki and 0 hit dice reads ki 3 of 3 and hit dice 1 of 3 after a long rest | `TestClassPoolIsTheEnginePoolSuite/TestALongRestFillsKiAndHalfTheHitDice` |
| The same monk reads ki 3 of 3 and hit dice 0 of 3 after a short rest | `TestClassPoolIsTheEnginePoolSuite/TestAShortRestFillsKiAndNoHitDice` |
| A barbarian at 0 rage reads 0 after a short rest and 2 of 2 after a long rest | `TestClassPoolIsTheEnginePoolSuite/TestRageWaitsForALongRest` |
| A pool with only a short rest line is not filled by a long rest, and is by a short rest | `TestClassPoolIsTheEnginePoolSuite/TestAShortRestLineDoesNotHearALongRest` |
| A level 4 character at 0 hit dice reads 2 of 4 after a long rest | `TestPoolFillsByItsLinesSuite/TestALevelFourCharacterGetsHalfItsHitDiceBack` |
| The same after `ToData` and `Load` | `TestPoolFillsByItsLinesSuite/TestALoadedCharacterGetsHalfItsHitDiceBack` |
| The same after `LoadFromData` | `TestPoolFillsByItsLinesSuite/TestALenientlyLoadedCharacterGetsHalfItsHitDiceBack` |
| A row's lines reach its pool: a line on `half_hit_dice` fills 2 of 5 at character level 5; the monk's ki carries both rest lines | `TestPoolFillsByItsLinesSuite/TestARowsRefillReachesItsPool` |
| A raw `RestEvent` refills no pool on a loaded sheet; `LongRest` does | `TestSheetKeeperSuite/TestCharacterResourcesRecoverOnlyThroughCharacterRest` |
| A pool that rose during a short rest with no short rest line is not reported as refilled | `TestAPoolThatRoseForAnotherReasonIsNotARefill`, `TestAFeatureReportedPoolWithNoShortRestLineIsNotRefilled` |

</details>

### The status view reads the same pools

`Character.StatusView` shows the pools the sheet holds, and allows a held
pool only when the rulebook gives it to the character. It asks the place
that builds the pools: `poolsTheRulebookGives` (`character/status_view.go`)
calls `buildClassResources` for each class in the character's level record,
at the character's level in that class and its character level, and takes
the keys it builds. So the allowed pools are the rows' pools (the class's and
the sheet's subclass's) at that class level with a size above zero (hit dice for every class) and the spell slot
pools the class's table gives at that level. `status_view.go` holds no list
of pool keys per class: a class whose pools come from its rows and its spell
table needs no entry there.

The check stays closed. A held key the rulebook does not give the character
(ki on a fighter's sheet, ki on a level 1 monk's sheet, 2nd-level slots on a
level 1 bard's sheet, a key the rulebook gives nobody) refuses the whole view
with `resource <key> is not a pool the rulebook gives this <class>`, and no
partial output. A held key with no `resources.DisplayName` is refused too.

What a feature reports is checked against a different table,
`featureResourceCatalog`: a feature's pool, its class and its key. A new
class's features that report a pool still need a row there.

| Claim | Test |
|---|---|
| A level 1 character of every class in `classes.ClassData`, made through the draft, gets a status view whose resources are exactly the pools the sheet holds, at the sheet's counts and display names, hit dice among them | `character.TestEveryFreshlyFinalizedClassGetsItsStatusView` |
| A level 2 monk's view shows Ki 2 of 2 and hit dice | `character.TestALevelTwoMonksViewNamesItsKi` |
| A level 1 barbarian's view shows Rage 2 of 2 and hit dice | `character.TestABarbariansViewNamesRage` |
| A level 1 bard's view shows Bardic Inspiration 3 of 3, 1st-level Spell Slots 2 of 2 and hit dice | `character.TestABardsViewNamesInspirationAndItsSlots` |
| A level 1 wizard's view shows 1st-level Spell Slots 2 of 2 and Hit Dice 1 of 1 | `character.TestAWizardsViewNamesItsSlots` |
| A fighter made through the draft, its record then given two monk levels and holding a monk 2's ki, shows Ki 2 of 2 and Second Wind | `character.TestEveryClassInTheRecordIsAsked` |
| A fighter's sheet carrying ki is refused, the error naming ki and fighter, with no output | `character.TestAFighterCarryingKiIsRefused` |
| A wizard's sheet carrying a key the rulebook gives nobody is refused, the error naming the key and wizard, with no output | `character.TestASheetCarryingAnUnknownKeyIsRefused` |
| A level 1 monk's sheet carrying ki is refused, with no output | `character.TestALevelOneMonkCarryingKiIsRefused` |
| A level 1 bard's sheet carrying 2nd-level slots is refused, with no output | `character.TestABardCarryingSecondLevelSlotsAtLevelOneIsRefused` |
| Each of the nine features that reports a pool names a pool its class's rows, or its subclass's (the Light and Tempest domains'), bring by level 2 | `character.TestEveryFeatureWithAPoolNamesAPoolItsClassesRowsBring` |
| A Light or Tempest cleric's view names its pool once, 2 of 3 after a use, with its display name, before and after a load | `TestClericPoolsSuite/TestTheStatusViewNamesThePoolOnce` |

## Validation

Two levels: setters validate their inputs (class exists, skill count matches);
Finalize validates completeness (progress complete, all required choices made).
Cross-validation (chosen skills actually in the class skill list) is a known
gap — see below.

## Worked examples

### Creating a character from scratch

```go
draft := character.NewDraft(character.NewDraftInput{PlayerID: "player-123"})
draft.SetName("Conan")
draft.SetAbilityScores(character.SetAbilityScoresInput{
    Scores: shared.AbilityScores{STR: 15, DEX: 14, ...},
})
draft.SetRace(character.SetRaceInput{
    Race: races.Human, Subrace: races.SubraceNone,
    Choices: choices.RaceChoices{
        Languages: []languages.Language{languages.Common, languages.Orcish},
    },
})
draft.SetClass(character.SetClassInput{
    Class: classes.Barbarian, Subclass: classes.SubclassNone,
    Choices: choices.ClassChoices{
        Skills:    []skills.Skill{skills.Athletics, skills.Intimidation},
        Equipment: []choices.EquipmentChoiceSelection{
            {ChoiceID: "barbarian-weapons-primary", OptionID: "barbarian-weapon-a"},
            {ChoiceID: "barbarian-weapons-secondary", OptionID: "barbarian-secondary-a"},
            {ChoiceID: "barbarian-pack", OptionID: "barbarian-pack-explorer"},
        },
    },
})
draft.SetBackground(character.SetBackgroundInput{
    Background: backgrounds.Folk,
    Choices:    choices.BackgroundChoices{
        Skills: []skills.Skill{skills.AnimalHandling, skills.Survival},
    },
})
draft.SetProgress(character.ProgressComplete)
character, err := draft.Finalize()
```

### Changing class

```go
draft.SetClass(character.SetClassInput{Class: classes.Barbarian, Choices: ...})
// draft.choices now contains ONLY Barbarian choices:
// clearChoicesBySource(SourceClass) removed every Fighter choice first.
```

## Testing

Use the testify suite pattern (shape in `docs/how-to/run-tests.md`). What to
cover:

- **Draft operations:** setters record choices correctly; deduplication within
  category/source; source-level clearing on changes (the #344 regression)
- **Compilation:** racial ability bonuses, merged proficiencies, inventory
  with preserved quantities, spells from class choices
- **Validation:** invalid class rejected, wrong skill count rejected,
  incomplete finalization rejected

Test data patterns: use the ChoiceID constants from
`character/choices/choice_ids.go`; test class-specific finalizations
separately (`barbarian_finalize_test.go`, `fighter_finalize_test.go`).

## Questions before adding features

1. Is this character creation or character management? (Management of a
   finalized character is not supported.)
2. Is this a choice or a calculation?
3. What is the source of this data — which Source clears it on changes?
4. Does it need validation, and at which level: setter input, Finalize
   completeness, or cross-validation?

## Known gaps

- **Cross-validation missing** — chosen skills are not verified against the
  class's actual skill list; equipment OptionIDs are not verified against the
  Choice's options. Both are validation work, not design gaps.
- **Character management not supported** — a new draft from a finalized
  character (modify-then-refinalize) is a named future capability, not built.
- **Not yet built:** multiclassing, XP, ability score improvements and feats,
  spell slot progression above the resource pool, levelling down. Each has a
  seam named in rpg-project `ideas/characters/advancement/design.md`.
- **Equipment item resolution** waits on the items module (#31): choices
  reference item IDs today.