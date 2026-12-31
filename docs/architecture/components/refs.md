---
name: core.Ref and the rulebook's refs
description: What a rulebook name is, where the rulebook mints each one, the seams a name crosses, which authored words carry one, and what stands in for a ref
updated: 2026-12-16
confidence: drawings read from Go declarations; every seat and every file is cited in the proof tables; rpg-api's use is read from its dev branch
---

# Refs: how the toolkit names rulebook things

**Paths:** `core/` for the shape of a name; `rulebooks/dnd5e/refs/` for the
names the rulebook mints; `rulebooks/dnd5e/encounter/dungeonspec/` for the
words an author writes.

## What this is for

KirkDiggler, 16 December 2026, on
[rpg-project#1829](https://github.com/KirkDiggler/rpg-project/issues/1829):

> This is a simple example where having an easy way for you to see the
> architecture and apply that knowledge before making decisions like that.

- **Holds:** A rulebook thing is named by one shape, `core.Ref`, wherever a
  site, a save or a wire names it by a ref: a module, a type and an id,
  printed `module:type:id`. The rulebook's catalog names are each written
  once, in `rulebooks/dnd5e/refs`, as an accessor that returns the ref.
- **Falls short:** [The vocabulary is spelled again outside
  `refs`](https://github.com/KirkDiggler/rpg-toolkit/issues/3072), and
  [`targeting`, `machines` and `consequences` have no constant
  anywhere](https://github.com/KirkDiggler/rpg-toolkit/issues/3089). A site's
  own things are spelled where they are used.

A **ref** is one rulebook name. A **namespace** is the group of accessors for
one type, as `refs.Tools`. An **accessor** is the one method that returns one
ref, as `refs.Tools.ThievesTools()`. A **seat** is a field an author fills
with a name.

<details><summary>Proof: 3 claims</summary>

| Claim | Proof |
|---|---|
| A ref is a module, a type and an id, printed `module:type:id`. | `core/ref.go:Ref`, `Ref.String`; `TestID_String` |
| The rulebook's names are accessors in one leaf package. | `refs/module.go` package comment; `refs/tools.go:Tools`, `toolsNS.ThievesTools`; `TestToolsNamespace` |
| Types are spelled again outside `refs`; `targeting`, `machines` and `consequences` have no constant anywhere. | `monster/targeting.go:TargetingStrategy.Ref`; `encounter/dungeonspec/states.go:recipeOf`; `encounter/passage.go:relocateCause`; `encounter/dungeonspec/validate.go:typeProps`; [rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072), [rpg-toolkit#3089](https://github.com/KirkDiggler/rpg-toolkit/issues/3089) |

</details>

## What a ref is

![A core.Ref box with Module, Type and ID, the same ref filled in as dnd5e:tools:thieves-tools, a note of what ParseString refuses, and a note of how the refs package writes each name once.](../drawings/a-ref.svg)

**Key.** A solid slate line between headers shows the same ref in its next
form: the boxes tagged `values` are refs filled in, the second with its id in
two parts. The gold dashed box lists what `ParseString` refuses on the way to
a ref. The slate dashed line up the left says what each accessor returns. A
dashed box is a note, and every row of a note is a claim. A red number marks a
claim below.

1. The type constants `equipment` and `resources` in `refs` name no namespace:
   `equipment` is used only as a kind, and `resources` refs are built inline
   in `character`
   ([rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072)).
2. One accessor builds its ref on each call, so a switch on its pointer
   misses: `refs.Features.BlessingOfTheTrickster()`
   ([rpg-toolkit#3088](https://github.com/KirkDiggler/rpg-toolkit/issues/3088)).

`ParseString` turns a string into a ref or a parse error. Module and type are
each one part. The id is everything after the second colon: one part, or two
joined by a colon, each drawn from letters, digits, underscore and dash; four
parts in all is the cap. The cap is four for a purpose: an id in two parts
organizes assets by group, as `dnd5e:props:plushie:skeleton-dog`. What the id's
parts mean belongs to the content that mints them. Two refs compare with
`Equals`, field by field.

<details><summary>Proof: 11 claims</summary>

| Claim | Proof |
|---|---|
| `Ref` has the fields `Module`, `Type` and `ID`. | `core/ref.go:Ref` |
| An empty string, too few parts, more than four parts, and an empty or badly spelled part are refused. | `core/ref.go:ParseString`, `validate`, `validateIDParts`; `TestParseString`, `TestParseString_NamesTheEmptyPart`, `TestParseString_QuotesThePartItNames` |
| Four parts in all is the cap. | `core/ref.go:maxSegments`; `TestParseString_CapsTheSegments` |
| `dnd5e:tools:thieves-tools` is one of the rulebook's refs. | `refs/tools.go:toolThievesTools`, `toolsNS.ThievesTools`; `TestToolsNamespace` |
| `refs.Module` is `dnd5e`. | `refs/module.go:Module`; `TestModuleConstants` |
| `refs` declares one constant of `core.Type` per type: the group in `module.go`, and `TypeMonsterActions` beside its namespace. | `refs/module.go` const group; `refs/monster_actions.go:7`; `TestModuleConstants` |
| Each namespace is a file whose methods each return one `*core.Ref`. | one `var` and one method group per file in `rulebooks/dnd5e/refs/` |
| Four parts is the cap, and it exists for ids that organize assets by group. | `core/ref.go:maxSegments`; `core/README.md`, "Ref Structure"; `TestParseString_CapsTheSegments` |
| `TypeEquipment` mints nothing; it is a kind in the character's pricing. | `character/equip_price.go` (`kind := refs.TypeEquipment`) |
| `TypeResources` has no accessor; `character` builds its refs inline, once per resource key. | `character/character.go:777` |
| Two refs compare field by field. | `core/ref.go:Ref.Equals`; `TestID_Equals` |

</details>

## Where each rulebook name is born

![Three bands: the refs package with every type, its namespace and an accessor of each; the same vocabulary spelled again in effects, status, the encounter module's private copy and character; and a site's own items, coins, bundles and statuses spelled where they are used.](../drawings/where-each-name-is-born.svg)

**Key.** Each band is one place a name is born. The violet dashed line joins a
site's item to the note that says where its module is spelled. A dashed box
is a note, and every row of a note is a claim. A red number marks a claim
below.

1. A type the rulebook checks has no home in `refs`: a package that checks it
   spells it itself, as a private constant or a bare literal
   ([rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072)).
2. No accessor mints a site's type; each is a literal where it is used.

`refs` is where the rulebook's names live: for each type a namespace, and for
each name one accessor. Other packages spell a type that `refs` does not hand
them. `effects` and `status` each write `activities` and `visuals`. The
encounter module keeps its own private copy of the types it checks, because it
does not import the rulebook root. `character` builds a resources ref by
hand, once per resource key. A site's own things (its items, coins, bundles and statuses) take the
module `site`, spelled where they are used, in `magicitems`, `session`,
`encounter/dungeonspec` and `resolution`.

<details><summary>Proof: 9 claims</summary>

| Claim | Proof |
|---|---|
| Each namespace and its example accessor are as drawn. | one `var` and one method group per file in `rulebooks/dnd5e/refs/`; e.g. `refs/spells.go:spellsNS.FireBolt`, `refs/conditions.go:conditionsNS.Raging` |
| An accessor returns a ref of its namespace's type: `refs.Spells.FireBolt()` is `dnd5e:spells:fire-bolt`. | `refs/spells.go:spellsNS.FireBolt`; `TestSpellsNamespace` |
| `effects` declares `activities` and `visuals` as private constants. | `effects/seen_as.go:seenTypeActivity`, `seenTypeVisual` |
| `status` spells the same types as literals. | `status/compile.go:compiler.seenId` |
| The encounter module keeps a private copy of the types it checks. | `encounter/dungeonspec/validate.go:moduleDND5e`, `typeProps`, `typeItems`, `typeWeapons`, `typeArmor`, `typeTools`, `typeEquipment`, `typeEnv`, `typeMonsters` |
| `character` builds a resources ref inline, once per key. | `character/character.go:777` |
| A site's item carries `site:items:<id>`. | `magicitems/compile.go:69`; `magicitems.Description.Ref`; `session/given.go:125,180`; `session/land.go:438` |
| A site's coins, bundles and statuses are spelled the same way. | `session/given.go:133,192` (`coins`); `encounter/dungeonspec/stated_lists.go:270` (`bundles`); `resolution/maintenance_information.go:53` (`statuses`) |
| The encounter module's copy exists because it does not import the rulebook root. | `encounter/dungeonspec/validate.go:50-54` (the comment above `moduleDND5e`); `rulebooks/dnd5e/encounter/go.mod` |

</details>

## The seams a name crosses

![Four bands, top to bottom: the wire with typed enums and string refs; a ref saved as its own string; a site file with ApproachSpec, RoomPropBinding, RoomMonsterSource and RoomWallDoor; and the rulebook's refs.](../drawings/the-names-across-the-seams.svg)

**Key.** Top to bottom is the order a name travels: minted in the rulebook,
written by an author, saved, sent. A solid slate line between headers shows the
same name in its next form. The gold lines leave the header of a seat's type
and say which names reach the rulebook. A type box shows only the fields a
name touches. A dashed box is a note. A red number marks a claim below.

1. One word, two kinds of name: `tool:` and `item:` take a full rulebook ref
   or the plain id of an item the site declares under `customItems`. The same
   item is `site:items:<id>` once it runs.
2. A monster's `appearanceRef` and `defaultActivityRef` are carried to the
   client as ids; no catalog in the toolkit reads them.
3. A door's `assetRef` is carried unread; the catalog it names belongs to the
   client.

The table lists the seats this pass read, and what the toolkit does with each;
a word read later is added to it. Not yet in it: a site's `status:` words
(`encounter/dungeonspec/statuses.go:readableStatus`), and the v2 dialect's
`place: - ref:`, whose type routes a placement (`spec.go:MonsterPlacement.Ref`,
`validate.go`).

| Word | Written in | Takes | Checked against | Read by |
|---|---|---|---|---|
| `tool:` | `dungeonspec.ApproachSpec.Tool` | a `dnd5e:tools:<id>` ref, or the plain id of an item the site declares under `customItems` | `grammar.toolWord`: the ref must parse with module `dnd5e` and type `tools`; a plain id must be a declared custom item; the host's `ToolNames` when it is not nil | the session: a way that names a tool asks whether the holder has it (`session/doors.go`) |
| `item:` | `dungeonspec.RoomPropBinding.Item` | a full ref of type `weapons`, `armor`, `tools` or `equipment`, or a declared custom item's plain id | `isItemRefType`; the host's `ItemNames` | `encounter.PlacedPropInput.Item`, then `Encounter.Loot` |
| `ref:` | `dungeonspec.RoomMonsterSource.Ref`, and the v2 dialect's `MonsterPlacement.Ref` | a monster ref of any module | `core.ParseString`; the type must be `monsters`; a member id claimed twice is refused | the room's monster input (`single_room_compile.go`) |
| `appearanceRef`, `defaultActivityRef` | `dungeonspec.RoomMonsterSource` | a ref in the ref grammar, any module and type; or empty | `core.ParseString` when nonempty; no catalog | the session's projection of what a creature looks like and does |
| `assetRef` | `dungeonspec.RoomWallDoor`, `RoomWallAppearance`, `RoomWallSection`, and a scene item's `assetRef` (`single_room_presentation.go`) | a nonempty catalog name | nonempty; `materialChannels` requires it | nothing in the toolkit: the catalog belongs to the client |
| `ability:` | `dungeonspec.ApproachSpec.Ability` | a rulebook skill or ability as a bare word, as `perception` or `str` | nonempty at decode; the word is looked up when the check is rolled | `resolution`: a word that names no skill or ability refuses the check ([rpg-toolkit#3090](https://github.com/KirkDiggler/rpg-toolkit/issues/3090)) |
| `body_does:`, `drawn_on:` | a status's `seen_as` part (`status/words.go`) | `dnd5e:activities:<id>` for `body_does:`, `dnd5e:visuals:<id>` for `drawn_on:` | `compiler.seenId`: the ref's type must be the one asked for | the sheets' `SeenAs`: what the holder is seen doing, and what is drawn on it |
| a monster's `actions:` | a monster binding's `Actions`, and a template's | full `dnd5e:weapons:<id>` refs | full refs; refused on anything but a monster | the monster's attacks |
| a template's `base:`, `armor:` | `dungeonspec.TemplateSpec` | `base:` a `dnd5e:monsters:<id>` ref, required; `armor:` a `dnd5e:armor:<id>` ref, or empty | `base:` must not name another template in the file | the template's stats, derived from the base and the armor |
| `notice:` | `dungeonspec.ConcealmentSpec.Notice` | the same approach list as `checks:` | validated like `checks:` | nothing in play: validated and persisted |

<details><summary>Proof: 18 claims</summary>

| Claim | Proof |
|---|---|
| `tool:` takes a full tools ref or a declared custom item's id. | `encounter/dungeonspec/grammar.go:grammar.toolWord`; `TestToolIsTheWord_ARulebookToolRequiresItsFullRef`, `TestToolIsTheWord_ADeclaredItemIsATool`, `TestToolIsTheWord_WrongOrUnknownRefsAreRefusedAtTheTool` |
| A way that names a tool asks whether the holder has it. | `session/doors.go` (`holdsRulebookTool`, `holdsAuthored`); `TestAMemberHoldingThievesToolsRollsTheToolWay`, `TestAMemberWithoutThievesToolsIsRefusedBeforeAnyDie`, `TestAMisspeltToolIsRefusedWhenTheSessionsNamesAreHandedIn` |
| With no names handed in, a tool ref is not looked up. | `encounter/dungeonspec/statuses.go:ToolNames`; `TestToolIsTheWord_WithNoNamesTheRefIsNotLookedUp` |
| `item:` takes a ref of four types or a declared custom item. | `encounter/dungeonspec/custom_items.go:isItemRefType`; `encounter/dungeonspec/statuses.go:ItemNames`; `TestDungeonspec_CustomItemsAreRefusedWhereTheyAreWrong`, `TestDungeonspec_ACustomItemCompilesIntoWhoHasItAndWhichPropIsOne` |
| A site's custom item is `site:items:<id>` once it runs. | `magicitems/compile.go:69`; `session/given.go:125,180`; `TestUsingADraughtHealsAndTellsTheUserAlone`; `TestASheetTakesACarriedItemAndKeepsItThroughSaveAndLoad` |
| A monster's `ref:` is parsed and must be of type `monsters`; a member id claimed twice is refused. | `encounter/dungeonspec/single_room_decode.go:monsterValues`; `encounter/dungeonspec/members.go`; `TestCompileMintsEveryMonstersMemberID`, `TestCompileRefusesAMemberIDClaimedTwice` |
| `ability:` is a bare word, looked up when the check is rolled. | `encounter/dungeonspec/grammar.go` (nonempty); `resolution/check.go:approachModifier`; [rpg-toolkit#3090](https://github.com/KirkDiggler/rpg-toolkit/issues/3090) |
| `body_does:` and `drawn_on:` take a ref of one type each. | `status/words.go:wordBodyDoes`, `wordDrawnOn`; `status/compile.go:compiler.seenId` |
| A monster's `actions:` are full weapon refs; a template's `base:` and `armor:` are refs. | `encounter/dungeonspec/spec.go` (`Actions`, monsters only); `encounter/dungeonspec/single_room.go:TemplateSpec` |
| A scene item's `assetRef` is required where it is written, and by `materialChannels`. | `encounter/dungeonspec/single_room_presentation.go:readPropPresentation` |
| A monster's `appearanceRef` and `defaultActivityRef` must be refs, or empty. | `encounter/dungeonspec/single_room_decode.go:monsterValues` (`core.ParseString`); `SingleRoomSourceSuite.TestMalformedExplicitAppearanceRefNamesItsSourcePath`, `SingleRoomSourceSuite.TestMalformedExplicitDefaultActivityRefNamesItsSourcePath` |
| A monster's appearance and default activity reach the client as ids. | `session/read.go` (`projected.AppearanceRef`, `projected.DefaultActivityRef`); `session/doc.go` (Launch carries them); `TestAppearanceRosterSuite`, `TestDefaultActivityRosterSuite` |
| No catalog reads an appearance or an activity. | `encounter/dungeonspec/single_room.go:469-471` ("No catalog is read"); `status/compile.go:compiler.seenId` ("Nothing here knows which activities or visuals exist") |
| An asset ref is required and carried unread. | `encounter/dungeonspec/single_room.go:971-974` |
| A concealment's `notice:` is validated and persisted, and nothing in play resolves it. | `encounter/concealment.go:ConcealmentInput.Notice` and its validation; `encounter/dungeonspec/single_room.go:804-814` |
| A ref saves as its string, and reads a string or an object. | `core/ref.go:Ref.MarshalJSON`, `Ref.UnmarshalJSON`; `TestID_JSONMarshaling`, `TestID_JSONUnmarshal_BackwardCompatibility` |
| The wire carries typed enums and string refs. | `dnd5e/api/v1alpha1/enums.proto` (`Weapon`, `Tool` and `Spell` among others); `dnd5e/api/v1alpha2/weapons/weapons.proto`, `dnd5e/api/v1alpha2/armor/armor.proto`; fields named `*_ref` in rpg-api-protos |
| rpg-api maps an enum to a ref through the ref's id. | rpg-api `internal/handlers/dnd5e/v1alpha1/character/converters.go` (`refs.Weapons.Club().ID`, `featureIDToEnum`); `refs/weapons.go:weaponByID`; `TestWeaponsByID` |

</details>

## What stands in for a ref

Each list has its issue. The page says what the code does; each fix is its
own decision.

1. **Types with no constant anywhere**, built by string: `targeting`,
   `machines`, `consequences` ([rpg-toolkit#3089](https://github.com/KirkDiggler/rpg-toolkit/issues/3089)). **A name built by
   string under a type that has a namespace**: `dnd5e:rules:every-creature`.
   **Types with a constant only outside `refs`**: `props`, `items`, `env`,
   `activities`, `visuals`. **Constants in `refs` that name no namespace**:
   `equipment`, `resources`.
   [rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072).
2. **A comment example that names a type the rulebook does not have**:
   `session/attack.go:434` spells `dnd5e:monster-actions:unarmed-strike`; the
   type is `monster_actions`, and unarmed strike is a weapon.
   [rpg-toolkit#3073](https://github.com/KirkDiggler/rpg-toolkit/issues/3073).
3. **Exported shapes in `core` with no caller**: `SourcedRef`, `WithSourcedRef`,
   `TypedRef`.
   [rpg-toolkit#3074](https://github.com/KirkDiggler/rpg-toolkit/issues/3074).

## Why this is its own package

`refs` imports only `core`, so every other dnd5e package can import it without
an import cycle. Its other purpose is discovery: `refs.Features.` followed by
completion lists every feature.

<details><summary>Proof: 3 claims</summary>

| Claim | Proof |
|---|---|
| `refs` imports only `core` outside the standard library and its tests. | the import blocks of `rulebooks/dnd5e/refs/*.go`; `refs/module.go` package comment |
| A namespace is made for discovery: one method per name, listed by completion. | `refs/module.go` package comment; `refs/tools.go:toolsNS` |
| A ref got from an accessor can be switched on by pointer. | `refs/tools.go:58` (the comment above the methods); `TestSingletonSwitchPattern` |

</details>

## How rpg-api uses it

The files outside tests that import `refs`:

- `internal/handlers/dnd5e/v1alpha1/character/converters.go`
- `internal/handlers/dnd5e/v1alpha1/character/spell_refs.go`
- `internal/orchestrators/authoring/orchestrator.go`
- `internal/orchestrators/character/orchestrator.go`
- `internal/sessionworld/templates.go`

The character converters map a proto enum to a ref's **id**, as
`refs.Weapons.Club().ID`, and an id back to an enum. The authoring and the
character orchestrators find a ref from a catalog id with `ByID`, as
`refs.Weapons.ByID(w.ID)`. The toolkit owns what a name does; rpg-api routes
by it.

The uses by namespace move with rpg-api, so they are not written here. To
count them:

```sh
git -C rpg-api grep -l 'rpg-toolkit/rulebooks/dnd5e/refs"' origin/dev -- '*.go' | grep -v _test
git -C rpg-api grep -o -h -E '\brefs\.[A-Z][A-Za-z]+\.' origin/dev -- $(git -C rpg-api grep -l 'rpg-toolkit/rulebooks/dnd5e/refs"' origin/dev -- '*.go' | grep -v _test | sed 's/^origin\/dev://') | sort | uniq -c | sort -rn
```

<details><summary>Proof: 2 claims</summary>

| Claim | Proof |
|---|---|
| The files outside tests that import `refs` are those listed. | rpg-api `internal/handlers/dnd5e/v1alpha1/character/converters.go`, `internal/handlers/dnd5e/v1alpha1/character/spell_refs.go`, `internal/orchestrators/authoring/orchestrator.go`, `internal/orchestrators/character/orchestrator.go`, `internal/sessionworld/templates.go` |
| An enum becomes a ref's id, and `refs` finds the ref again by that id. | rpg-api `internal/handlers/dnd5e/v1alpha1/character/converters.go` (`refs.Weapons.Club().ID`, `featureIDToEnum`); rpg-api `internal/orchestrators/authoring/orchestrator.go` (`refs.Weapons.ByID`); rpg-api `internal/orchestrators/character/orchestrator.go` (`refs.Spells.ByID`); `refs/weapons.go:weaponByID`, `Weapons.ByID`; `TestWeaponsByID` |

</details>

## The namespace pattern

Each namespace is an empty struct with one method per name. Each method
returns an unexported `*core.Ref`; all but one return the same ref every time,
so two calls return one pointer and a comparison by pointer holds. The
exception is `refs.Features.BlessingOfTheTrickster()`, which builds its ref on
each call, so a switch on its pointer misses
([rpg-toolkit#3088](https://github.com/KirkDiggler/rpg-toolkit/issues/3088)). Some namespaces also
find a ref by its id, as `refs.Weapons.ByID("longsword")`, and return the same
pointer. Every ref the package mints carries `Module: "dnd5e"`.

```go
var Tools = toolsNS{}

type toolsNS struct{}

func (n toolsNS) ThievesTools() *core.Ref { return toolThievesTools }
```

<details><summary>Proof: 5 claims</summary>

| Claim | Proof |
|---|---|
| A namespace is an empty struct with one method per name. | `refs/tools.go:Tools`, `toolsNS`, `toolsNS.ThievesTools` |
| Each method but `BlessingOfTheTrickster` returns one unexported ref, built once. | `refs/tools.go:toolThievesTools`; `refs/features.go:BlessingOfTheTrickster`; `TestSingletonIdentity`; [rpg-toolkit#3088](https://github.com/KirkDiggler/rpg-toolkit/issues/3088) |
| A comparison by pointer holds for a returned ref. | `refs/tools.go:58` (the comment above the methods); `TestSingletonIdentity`, `TestSingletonSwitchPattern` |
| A lookup by id returns the same pointer as the named method. | `refs/weapons.go:weaponByID`, `Weapons.ByID`; `TestWeaponsByID` |
| Every ref the package mints carries the module `dnd5e`. | `refs/tools.go:toolThievesTools`; `TestModuleConstants` |

</details>

## The namespaces

The last column names one accessor of each namespace.

| Type | Namespace | An accessor |
|---|---|---|
| `abilities` | `refs.Abilities` | `Strength()` |
| `actions` | `refs.Actions` | `Move()` |
| `armor` | `refs.Armor` | `Padded()` |
| `backgrounds` | `refs.Backgrounds` | `Acolyte()` |
| `classes` | `refs.Classes` | `Barbarian()` |
| `combat_abilities` | `refs.CombatAbilities` | `Attack()` |
| `conditions` | `refs.Conditions` | `Raging()` |
| `damage_types` | `refs.DamageTypes` | `Bludgeoning()` |
| `features` | `refs.Features` | `DiscipleOfLife()` |
| `languages` | `refs.Languages` | `Common()` |
| `monster_actions` | `refs.MonsterActions` | `AnimatedArmorSlam()` |
| `monsters` | `refs.Monsters` | `Skeleton()` |
| `monster_traits` | `refs.MonsterTraits` | `Immunity()` |
| `npcs` | `refs.NPCs` | `Vendor()` |
| `races` | `refs.Races` | `Human()` |
| `rules` | `refs.Rules` | `HitDieFloor()` |
| `skills` | `refs.Skills` | `Acrobatics()` |
| `spells` | `refs.Spells` | `FireBolt()` |
| `tools` | `refs.Tools` | `AlchemistSupplies()` |
| `weapons` | `refs.Weapons` | `Club()` |

## core.Ref, SourcedRef and WithSourcedRef

`refs` is a layer of constructors over `core.Ref`. `core` exports more shapes
beside it. `SourcedRef` pairs a ref with a `Source`, a category and a
name printed `class:barbarian`. `WithSourcedRef` is the same pair with JSON
tags, built by `NewWithSourcedRef`. `TypedRef` ties a ref to a Go type at
compile time. None of the three has a caller in the toolkit or in rpg-api
outside tests
([rpg-toolkit#3074](https://github.com/KirkDiggler/rpg-toolkit/issues/3074)).

<details><summary>Proof: 4 claims</summary>

| Claim | Proof |
|---|---|
| A `Source` is a category and a name, printed `category:name`. | `core/ref.go:Source`, `Source.String`; `TestWithSource` |
| `SourcedRef` and `WithSourcedRef` each pair a ref with a source. | `core/ref.go:SourcedRef`, `WithSourcedRef`, `NewWithSourcedRef`; `TestWithSource` |
| `TypedRef` ties a ref to a Go type. | `core/typed_ref.go:TypedRef`; `TestTypedRef` |
| None of the three has a caller outside its declaration and tests. | a search of the toolkit and of rpg-api for the three names; [rpg-toolkit#3074](https://github.com/KirkDiggler/rpg-toolkit/issues/3074) |

</details>

## Further reading

- [`rulebooks/dnd5e/refs/README.md`](../../../rulebooks/dnd5e/refs/README.md):
  every type the rulebook mints, and how a namespace is written.
- [`core/README.md`](../../../core/README.md), "Using Refs": the shape of a
  ref and its errors.
- [`docs/architecture/draw/README.md`](../draw/README.md): how the drawings
  are kept true to the code.
- The wire's design:
  [`ideas/typed-ref-vocabulary/design.md`](https://github.com/KirkDiggler/rpg-project/blob/main/ideas/typed-ref-vocabulary/design.md)
  in rpg-project: the proto contract mirrors the toolkit, and thin is not
  generic.
