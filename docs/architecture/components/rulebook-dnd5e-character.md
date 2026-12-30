---
name: rulebooks/dnd5e/character module
description: Character creation mechanics — two-phase draft/finalize, the three-identifier choice model, source clearing, equipment structure, compilation, validation, worked examples, and known gaps
updated: 2026-12-29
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

A class row (`classes.Grant`) brings pools as it brings statuses:
`Grant.Pools` holds a `classes.PoolRef` per pool, with its key, the rule for
its size (`classes.PoolSize`), the one rest that fills it (`RestoreOn`) and
how much comes back (`Refill`: `PoolRefillAll`, the zero value, or
`PoolRefillHalfAtLeastOne`). The pool does not know what its size means: the
rule is the rulebook working out the number, and `PoolSize.At` answers it
from a `classes.PoolSizeInput` (the class level, the character level and a
reader for the character's ability modifiers). A rule is one of:

- a fixed `Number` (rage, Second Wind, Action Surge);
- `ClassLevel`, the class level it is asked at (ki);
- `CharacterLevel`, every level whatever class took it (hit dice);
- `Modifier`, an ability's modifier with a floor (`PoolModifier`: Bardic
  Inspiration is Charisma, at least 1).

The rows:

| Class | Pool | Row | Size | Filled by |
|---|---|---|---|---|
| Barbarian | `rage_charges` | 1, said again at 3, 6, 12, 17, 20 | 2, then 3, 4, 5, 6, and 0 at 20 | long rest |
| Fighter | `second_wind` | 1 | 1 | short rest |
| Fighter | `action_surge` | 2 | 1 | short rest |
| Bard | `inspiration` | 1 | Charisma modifier, at least 1 | long rest |
| Monk | `ki` | 2 | the monk level | short rest |
| every class | `hit_dice` | 1 | the character level | long rest, half back, at least one |

Hit dice are written once, in `classes`, as the pool every class brings at
level 1, not on each class's rows. `classes.GetPoolsForLevel` gives the pools
a class level holds, one per key: the every-class pools, then the class's rows
up to that level in level order, a later row that says a key again being the
pool. A size that answers zero means the character holds no such pool:
barbarian 20 says rage with 0, because rage is unlimited there. Each key is
spelled on the row because `resources` imports `classes`; it is the same key
as the `resources` constant.

The sheet holds every class pool from these rows and names none of them:

- `buildClassResources` (`character/draft.go`) builds every pool
  `GetPoolsForLevel` gives, full at its rule's size; a pool whose size
  answers zero is not built. Spell slots are the one class pool not from a
  row: `addSpellSlots` sizes them from the class's spell progression table.
- `resizeClassResources` (`character/advance.go`) replaces each row's pool
  with the freshly built one, full at its new size, and reports the move when
  its maximum changed. A level is taken at a long rest, never inside an
  encounter, so the pool meets its new size full. A row's pool whose size now
  answers zero is removed and reported as moved to 0. Spell slots grow by the
  difference and keep what was spent.
- `Load` and `LoadFromData` (`character/load.go`, `sizeRowPools`) size every
  row's pool from its row, at the class level, the character level and the
  saved ability scores, never from the saved maximum: the saved current is
  kept, lowered to the row's maximum when above it, a row's pool the save does
  not hold is added full, and a row's pool whose size answers zero is removed.
  `loadResources` names no pool by key. The saved shape (`Data.Resources`) is
  unchanged.

A rest refills the pool (below), and a feature spends it by key
(`Character.UseResource`).

| Claim | Test |
|---|---|
| The monk's level 2 row brings ki, sized by the class level, filled by a short rest | `classes.TestPoolRefSuite/TestMonkLevelTwoBringsKi` |
| A size reads its one rule: a fixed number ignores the levels and the modifier; a class-level size is the class level; a character-level size is the character level; a modifier size is the modifier, never below its floor | `classes.TestPoolRefSuite/TestAPoolSizeReadsItsOneRule` |
| Merging a monk's rows to level 2 carries its one pool, ki | `classes.TestPoolRefSuite/TestMergeGrantsCarriesPools` |
| The barbarian's rows bring rage, 2 at 1 and 2, 3 at 3 and 5, 4 at 6 and 11, 5 at 12 and 16, 6 at 17 and 19, a size of 0 at 20, filled by a long rest | `classes.TestPoolRefSuite/TestBarbarianRowsBringRage` |
| The fighter's rows bring Second Wind at 1 and Action Surge from 2, each 1, filled by a short rest | `classes.TestPoolRefSuite/TestFighterRowsBringSecondWindThenActionSurge` |
| The bard's row brings Bardic Inspiration: it reads Charisma, at least 1, filled by a long rest | `classes.TestPoolRefSuite/TestBardRowBringsBardicInspiration` |
| Every class brings hit dice at level 1, sized by the character level, half back on a long rest | `classes.TestPoolRefSuite/TestEveryClassBringsHitDiceAtLevelOne` |
| A key four rows say is held once, at the latest row's size | `classes.TestPoolRefSuite/TestALaterRowSaysThePoolAgain` |
| No pools below level 1 or for an unknown class | `classes.TestPoolRefSuite/TestNoPoolsBeforeLevelOneOrForAnUnknownClass` |
| Every granted pool has a key, at most one size rule, a size when a key is first said, a floor only on a modifier, and one rest | `classes.TestPoolRefSuite/TestEveryGrantedPoolIsWellFormed`, `classes.TestPoolRefSuite/TestTheWellFormedCheckRefusesWhatItNames` |
| Every key a row spells is its `resources` key | `character.TestEveryPoolFromARowSuite/TestEverySpelledKeyIsItsResourceKey`, `character.TestRowPoolSuite/TestTheMonkRowKeyIsTheKiResource` |
| A bard with Charisma 8 has 1 use, with Charisma 16 has 3 | `character.TestEveryPoolFromARowSuite/TestBardicInspirationIsTheCharismaModifierAtLeastOne` |
| A bard saved with Charisma 16 and inspiration 5 of 5 loads as 3 of 3, through `Load` and `LoadFromData` | `character.TestEveryPoolFromARowSuite/TestASavedInspirationIsSizedFromCharisma` |
| A created barbarian's rage and hit dice: spend one, a short rest leaves them, a long rest fills them, both loaders read the same counts | `character.TestEveryPoolFromARowSuite/TestABarbariansPools` |
| A level 2 fighter's Second Wind and Action Surge: spend one, a short rest fills them; hit dice: a long rest fills them; both loaders read the same counts | `character.TestEveryPoolFromARowSuite/TestAFightersPools` |
| A created bard's inspiration and hit dice: as the barbarian's | `character.TestEveryPoolFromARowSuite/TestABardsPools` |
| A level 2 monk's ki: a short rest fills it; hit dice: a long rest fills them; both loaders read the same counts | `character.TestEveryPoolFromARowSuite/TestAMonksPools` |
| A level 1 fighter with Second Wind and a hit die spent, advanced to 2, has Second Wind 1 of 1, Action Surge 1 of 1 and hit dice 2 of 2 | `character.TestEveryPoolFromARowSuite/TestAFighterMeetsLevelTwoFull` |
| A level meets its hit dice full | `character.TestAdvanceSuite/TestALevelMeetsItsHitDiceFull` |
| A level meets a row's pool full, and reports it only when its maximum moved | `character.TestRowPoolSuite/TestAdvanceFillsARowsPool` |
| Barbarian 20 holds no rage pool: the resize removes it and reports 2 to 0; a strict load of a saved rage pool at 20 drops it | `character.TestEveryPoolFromARowSuite/TestALevelTwentyBarbarianHoldsNoRagePool` |
| A saved hit dice maximum of 9 at level 2 loads as 2, keeping the saved 1 left, through `Load` and `LoadFromData` | `character.TestEveryPoolFromARowSuite/TestASavedHitDiceMaximumIsNotTrusted` |
| The load's sizing counts hit dice by the character level, not a class level | `character.TestEveryPoolFromARowSuite/TestLoadSizingCountsHitDiceByTheCharacterLevel` |
| A load sizes ki from the row, not the save | `character.TestRowPoolSuite/TestLoadSizesARowsPoolFromItsRow` |
| `LoadFromData` sizes ki the same way, and adds it full when it drops a malformed saved ki | `character.TestRowPoolSuite/TestLenientLoadSizesARowsPoolFromItsRow` |
| An unseeded monk's ki from creation through spend, short rest, reload and status view | `character.TestRowPoolSuite/TestAMonksKiFromCreationToRest` |

### A pool refills itself

A character-owned pool (`combat.RecoverableResource`) carries the rest that
fills it (`ResetType`) and how much comes back (`Refill`): `RefillAll`, the
zero value, or `RefillHalfAtLeastOne` — half the maximum, rounded down, at
least one, never above the maximum. Told which rest happened
(`RecoverableResource.Rest`), the pool answers for itself: a rest that
satisfies its reset kind fills it by its refill, any other rest leaves it
alone, and it reports whether its count rose. A long rest covers a short rest;
`combat.RestSatisfies` is the one copy of that rule, read by the pool, by item
pools (`restoreItemPools`) and by the rest report (`refilledSince`).

The rest verbs only tell. `Character.recoverOnRest` tells every pool on the
sheet which rest happened and names no pool. A pool keeps no listener on the
bus: a `RestEvent` published straight on the bus refills nothing.

A row's pool takes its refill from the row (`newRowPool` maps
`classes.PoolRefill` onto `combat.Refill`). Hit dice differ only by their
row's value, `PoolRefillHalfAtLeastOne`. The save holds no refill, and a
loaded class pool takes its refill from its row when `sizeRowPools` rebuilds
it.

| Claim | Test |
|---|---|
| A pool with all, told its rest, is full; told a long rest, a short-rest pool is full | `combat.TestRecoverableResourceSuite/TestAPoolWithAllToldItsRestIsFull`, `combat.TestRecoverableResourceSuite/TestAShortRestPoolToldALongRestIsFull` |
| A pool told a rest that does not fill it is unchanged and reports no rise | `combat.TestRecoverableResourceSuite/TestAPoolToldARestThatDoesNotFillItIsUnchanged` |
| Half, at least one: 5 at 0 reads 2; 1 at 0 reads 1; 4 of 5 reads 5 | `combat.TestRecoverableResourceSuite/TestAPoolWithHalfAtLeastOne` |
| A level 4 character at 0 hit dice reads 2 of 4 after a long rest | `character.TestPoolRefillSuite/TestALevelFourCharacterGetsHalfItsHitDiceBack` |
| The same after `ToData` and `Load` | `character.TestPoolRefillSuite/TestALoadedCharacterGetsHalfItsHitDiceBack` |
| The same after `LoadFromData` | `character.TestPoolRefillSuite/TestALenientlyLoadedCharacterGetsHalfItsHitDiceBack` |
| A row's refill reaches its pool; the monk's ki row carries all | `character.TestPoolRefillSuite/TestARowsRefillReachesItsPool` |
| A raw `RestEvent` moves no loaded pool; the verbs do | `character.TestCharacterResourceSuite/TestLoadResourceDataIsInertUntilCharacterRest` |

### The status view reads the same pools

`Character.StatusView` shows the pools the sheet holds, and allows a held
pool only when the rulebook gives it to the character. It asks the place
that builds the pools: `poolsTheRulebookGives` (`character/status_view.go`)
calls `buildClassResources` for each class in the character's level record,
at the character's level in that class and its character level, and takes
the keys it builds. So the allowed pools are the rows' pools at that class
level with a size above zero (hit dice for every class) and the spell slot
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
| Each feature that reports a pool names a pool its class's rows bring by level 2 | `character.TestEveryFeatureWithAPoolNamesAPoolItsClassesRowsBring` |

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