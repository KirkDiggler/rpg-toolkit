# refs: the names the rulebook mints

`rulebooks/dnd5e/refs` holds every name the D&D 5e rulebook mints for a
`core.Ref`: one namespace per type, one accessor per name. It imports only
`core`, so any other package of the rulebook can import it without a cycle.

A **ref** is one rulebook name. A **namespace** is the group of accessors for
one type, as `refs.Tools`. An **accessor** is the one method that returns one
ref, as `refs.Tools.ThievesTools()`.

## What a ref is

![A core.Ref box with Module, Type and ID, the same ref filled in as dnd5e:tools:thieves-tools, a note of what ParseString refuses, and a note of how the refs package writes each name once.](../../../docs/architecture/drawings/a-ref.svg)

A ref is a module, a type and an id, printed `module:type:id`, as
`dnd5e:tools:thieves-tools`. The shape, its refusals and its JSON form are
`core`'s: [`core/README.md`](../../../core/README.md), "Using Refs".

## Every type this package mints

![Three bands: the refs package with every type, its namespace and its accessor count; the same vocabulary spelled again in effects, status, the encounter module's private copy and character; and a site's own items, coins, bundles and statuses spelled where they are used.](../../../docs/architecture/drawings/where-each-name-is-born.svg)

Counts are the method declarations of each namespace's file; the last column
names three of them.

| Type | Namespace | Accessors | Three of them |
|---|---|---|---|
| `abilities` | `refs.Abilities` | 6 | `Strength()`, `Dexterity()`, `Constitution()` |
| `actions` | `refs.Actions` | 7 | `Move()`, `Strike()`, `FlurryStrike()` |
| `armor` | `refs.Armor` | 13 | `Padded()`, `Leather()`, `StuddedLeather()` |
| `backgrounds` | `refs.Backgrounds` | 17 | `Acolyte()`, `Charlatan()`, `Criminal()` |
| `classes` | `refs.Classes` | 12 | `Barbarian()`, `Bard()`, `Cleric()` |
| `combat_abilities` | `refs.CombatAbilities` | 7 | `Attack()`, `Dash()`, `Dodge()` |
| `conditions` | `refs.Conditions` | 51 | `Raging()`, `BrutalCritical()`, `RecklessAttack()` |
| `damage_types` | `refs.DamageTypes` | 13 | `Bludgeoning()`, `Piercing()`, `Slashing()` |
| `features` | `refs.Features` | 15 | `DiscipleOfLife()`, `WrathOfTheStorm()`, `Rage()` |
| `languages` | `refs.Languages` | 16 | `Common()`, `Dwarvish()`, `Elvish()` |
| `monster_actions` | `refs.MonsterActions` | 15 | `AnimatedArmorSlam()`, `BrownBearBite()`, `BrownBearClaw()` |
| `monsters` | `refs.Monsters` | 18 | `Skeleton()`, `Zombie()`, `SkeletonArcher()` |
| `monster_traits` | `refs.MonsterTraits` | 5 | `Immunity()`, `Vulnerability()`, `PackTactics()` |
| `npcs` | `refs.NPCs` | 2 | `Vendor()`, `Merchant()` |
| `races` | `refs.Races` | 18 | `Human()`, `Elf()`, `Dwarf()` |
| `rules` | `refs.Rules` | 4 | `Untrained()`, `HitDieFloor()`, `Initiative()` |
| `skills` | `refs.Skills` | 18 | `Acrobatics()`, `AnimalHandling()`, `Arcana()` |
| `spells` | `refs.Spells` | 163 | `FireBolt()`, `RayOfFrost()`, `ShockingGrasp()` |
| `tools` | `refs.Tools` | 39 | `AlchemistSupplies()`, `BrewerSupplies()`, `CalligrapherTools()` |
| `weapons` | `refs.Weapons` | 41 | `Club()`, `Dagger()`, `Greatclub()` |

Two type constants in `module.go` name no namespace: `TypeEquipment` is a kind
in `character/equip_price.go`, and `TypeResources` has one ref, built inline
in `character/character.go`
([rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072)).

## Types the rulebook checks that this package does not hand out

Four other packages spell a type of their own
([rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072);
this page says what the code does):

- `effects/seen_as.go` keeps `activities` and `visuals` as private constants,
  and `status/compile.go` spells the same two as literals.
- `encounter/dungeonspec/validate.go` keeps a private copy of eight types
  (`props`, `items`, `weapons`, `armor`, `tools`, `equipment`, `env`,
  `monsters`), because the encounter module does not import the rulebook root.
- `monster/targeting.go` returns `dnd5e:targeting:<strategy>` and
  `encounter/dungeonspec/states.go` parses `dnd5e:machines:<owner>`; neither
  type has a constant anywhere.

## The modules a name carries

- `dnd5e`: every ref this package mints (`Module` in `module.go`).
- `site`: a site's own things, its items, coins, bundles and statuses, spelled
  where they are used in four packages (`magicitems`, `session`,
  `encounter/dungeonspec`, `resolution`).

Where a seat takes a rulebook thing, an author writes `dnd5e:<type>:<id>`.
Where it also takes a site's own item, the author may write the plain id of an
item the site declares under `customItems`; the same item is `site:items:<id>`
once it runs (`encounter/dungeonspec/grammar.go`, `toolWord`;
`magicitems/compile.go`).

## How a namespace is written

Each namespace is an empty struct with one method per name, and each method
returns one unexported ref, built once, as in `tools.go`:

```go
var toolThievesTools = &core.Ref{Module: Module, Type: TypeTools, ID: "thieves-tools"}

var Tools = toolsNS{}

type toolsNS struct{}

func (n toolsNS) ThievesTools() *core.Ref { return toolThievesTools }
```

Two calls return one pointer, so a comparison by pointer holds
(`TestSingletonIdentity`). Some namespaces also find a ref by its id:
`refs.Weapons.ByID("longsword")` returns the same pointer as
`refs.Weapons.Longsword()` (`TestWeaponsByID`). A type is a `Type…` constant in
`module.go` and a file of its own; a name is an unexported ref in that file
and the method that returns it.

## Who writes a rulebook name

The seats an author fills, what each takes, what checks it and what reads it
are one table, kept with the drawings:
[the seams a name crosses](../../../docs/architecture/components/refs.md#the-seams-a-name-crosses).

## Further reading

- [Refs: how the toolkit names rulebook things](../../../docs/architecture/components/refs.md),
  the architecture page these drawings come from.
- [`core/README.md`](../../../core/README.md), "Using Refs".
