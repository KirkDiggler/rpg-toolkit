# refs: the names the rulebook mints

`rulebooks/dnd5e/refs` holds the D&D 5e rulebook's catalog names: a namespace
for each type it names, an accessor for each name. What other packages spell
is listed below. It imports only `core`, so any other package of the rulebook
can import it without a cycle.

A **ref** is one rulebook name. A **namespace** is the group of accessors for
one type, as `refs.Tools`. An **accessor** is the one method that returns one
ref, as `refs.Tools.ThievesTools()`.

## What a ref is

![A ref is a module, a type and an id; a string that does not parse is refused; and the rulebook writes each of its names once, as an accessor that returns one ref.](../../../docs/architecture/drawings/a-ref.svg)

A ref is a module, a type and an id, printed `module:type:id`, as
`dnd5e:tools:thieves-tools`. The id may carry a second part, as
`dnd5e:props:plushie:skeleton-dog`, to organize assets by group. The shape, its refusals and its JSON form are
`core`'s: [`core/README.md`](../../../core/README.md), "Using Refs".

## Every type this package mints

![The rulebook mints a name in the refs package; other packages spell a type the refs package does not hand them; and a site mints types of its own, each spelled where it is used.](../../../docs/architecture/drawings/where-each-name-is-born.svg)

The last column names accessors of each namespace.

| Type | Namespace | Accessors of it |
|---|---|---|
| `abilities` | `refs.Abilities` | `Strength()`, `Dexterity()`, `Constitution()` |
| `actions` | `refs.Actions` | `Move()`, `Strike()`, `FlurryStrike()` |
| `armor` | `refs.Armor` | `Padded()`, `Leather()`, `StuddedLeather()` |
| `backgrounds` | `refs.Backgrounds` | `Acolyte()`, `Charlatan()`, `Criminal()` |
| `classes` | `refs.Classes` | `Barbarian()`, `Bard()`, `Cleric()` |
| `combat_abilities` | `refs.CombatAbilities` | `Attack()`, `Dash()`, `Dodge()` |
| `conditions` | `refs.Conditions` | `Raging()`, `BrutalCritical()`, `RecklessAttack()` |
| `damage_types` | `refs.DamageTypes` | `Bludgeoning()`, `Piercing()`, `Slashing()` |
| `features` | `refs.Features` | `DiscipleOfLife()`, `WrathOfTheStorm()`, `Rage()` |
| `languages` | `refs.Languages` | `Common()`, `Dwarvish()`, `Elvish()` |
| `monster_actions` | `refs.MonsterActions` | `AnimatedArmorSlam()`, `BrownBearBite()`, `BrownBearClaw()` |
| `monsters` | `refs.Monsters` | `Skeleton()`, `Zombie()`, `SkeletonArcher()` |
| `monster_traits` | `refs.MonsterTraits` | `Immunity()`, `Vulnerability()`, `PackTactics()` |
| `npcs` | `refs.NPCs` | `Vendor()`, `Merchant()` |
| `races` | `refs.Races` | `Human()`, `Elf()`, `Dwarf()` |
| `rules` | `refs.Rules` | `Untrained()`, `HitDieFloor()`, `Initiative()` |
| `skills` | `refs.Skills` | `Acrobatics()`, `AnimalHandling()`, `Arcana()` |
| `spells` | `refs.Spells` | `FireBolt()`, `RayOfFrost()`, `ShockingGrasp()` |
| `tools` | `refs.Tools` | `AlchemistSupplies()`, `BrewerSupplies()`, `CalligrapherSupplies()` |
| `weapons` | `refs.Weapons` | `Club()`, `Dagger()`, `Greatclub()` |

The type constants `TypeEquipment` and `TypeResources` in `module.go` name no
namespace: `TypeEquipment` is a kind in `character/equip_price.go`, and
`TypeResources` refs are built inline in `character/character.go`
([rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072)).

## Types the rulebook checks that this package does not hand out

Other packages spell a type of their own
([rpg-toolkit#3072](%s3072)); this
README says what the code does:

- `effects/seen_as.go` keeps `activities` and `visuals` as private constants,
  and `status/compile.go` spells the same types as literals.
- `encounter/dungeonspec/validate.go` keeps a private copy of the types it
  checks (`props`, `items`, `weapons`, `armor`, `tools`, `equipment`, `env`,
  `monsters`), because the encounter module does not import the rulebook root.
- `monster/targeting.go` returns `dnd5e:targeting:<strategy>`,
  `encounter/dungeonspec/states.go` parses `dnd5e:machines:<owner>`, and
  `encounter/passage.go` and `session/statuses.go` spell
  `dnd5e:consequences:relocate`; and none of those types has a constant
  anywhere ([rpg-toolkit#3089](https://github.com/KirkDiggler/rpg-toolkit/issues/3089)).

## The modules a name carries

- `dnd5e`: every ref this package mints (`Module` in `module.go`).
- `site`: a site's own things, its items, coins, bundles and statuses, spelled
  where they are used (`magicitems`, `session`, `encounter/dungeonspec`,
  `resolution`).
- `encounter` and `session`: the cause of a change, as `encounter:intent:wait`
  or `session:used-up:<id>`, spelled where it is used. No toolkit code mints a
  ref under `core`; that module appears in a comment and in `core/README.md`'s
  example.

Where a seat takes a rulebook thing, an author writes `dnd5e:<type>:<id>`.
Where it also takes a site's own item, the author may write the plain id of an
item the site declares under `customItems`; the same item is `site:items:<id>`
once it runs (`encounter/dungeonspec/grammar.go`, `toolWord`;
`magicitems/compile.go`).

## How a namespace is written

Each namespace is an empty struct with one method per name, and each method
returns an unexported ref, as in `tools.go`:

```go
var toolThievesTools = &core.Ref{Module: Module, Type: TypeTools, ID: "thieves-tools"}

var Tools = toolsNS{}

type toolsNS struct{}

func (n toolsNS) ThievesTools() *core.Ref { return toolThievesTools }
```

For every method but one, two calls return one pointer, so a comparison by
pointer holds (`TestSingletonIdentity`). The exception is
`refs.Features.BlessingOfTheTrickster()`, which builds its ref on each call,
so a switch on its pointer misses
([rpg-toolkit#3088](https://github.com/KirkDiggler/rpg-toolkit/issues/3088)). Some namespaces also
find a ref by its id: `refs.Weapons.ByID("longsword")` returns the same
pointer as `refs.Weapons.Longsword()` (`TestWeaponsByID`). A type is a `Type…`
constant in `module.go`, or beside its namespace's file as `TypeMonsterActions`
is, and a file of its own; a name is an unexported ref in that file and the
method that returns it.

## Who writes a rulebook name

The seats an author fills, what each takes, what checks it and what reads it
are one table, kept with the drawings:
[the seams a name crosses](../../../docs/architecture/components/refs.md#the-seams-a-name-crosses).

## Further reading

- [Refs: how the toolkit names rulebook things](../../../docs/architecture/components/refs.md),
  the architecture page these drawings come from.
- [`core/README.md`](../../../core/README.md), "Using Refs".
