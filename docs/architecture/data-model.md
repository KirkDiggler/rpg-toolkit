---
name: rpg-toolkit data model
description: Entity types, serialization structures, the chain/breakdown pattern, and known type-system gaps
updated: 2026-05-04
confidence: high — verified by reading core/entity.go, rulebooks/dnd5e/character/, tools/spatial/data.go, tools/environments/environment_data.go
---

# rpg-toolkit data model

## Core types

### Entity and EntityType

Every game object is an `Entity` (`core/entity.go:15`):

```go
type EntityType string

type Entity interface {
    GetID() string
    GetType() EntityType
}
```

`EntityType` is a distinct named type (not `string`). Mocks and test doubles must declare `GetType() core.EntityType`; returning raw `string` does not satisfy `core.Entity`. (A previous mock-drift bug at `items/validation/basic_validator_test.go:27` was resolved per issue #612.)

Domain packages define `EntityType` constants:
- `core` defines `EntityTypeCharacter`, `EntityTypeItem`, etc.
- `rulebooks/dnd5e` defines `EntityTypeMonster`, `EntityTypeRoom`, `EntityTypeDoor`, etc.

### Ref and TypedRef

```go
// core/ref.go
type Ref struct {
    Module string  // "dnd5e"
    Type   string  // "features", "conditions", "actions"
    Value  string  // "rage", "dodging", "strike"
}

// TypedRef adds domain-typed ID
type TypedRef[T any] struct {
    Ref
    ID T
}
```

`Ref` is the routing key that flows between rpg-api and rpg-toolkit. rpg-api passes `Ref` values; toolkit routes them to the correct implementation. The `refs/` package in `rulebooks/dnd5e` provides named constructors:
```go
refs.Features.Rage()           // *core.Ref{Module:"dnd5e", Type:"features", Value:"rage"}
refs.Conditions.Dodging()      // *core.Ref
refs.CombatAbilities.Attack()  // *core.Ref
```

### Source and SourcedRef

```go
type SourceCategory string  // "class", "race", "background", "feat", "item", "manual"

type Source struct {
    Category SourceCategory
    Name     string
}

type SourcedRef struct {
    Ref
    Source *Source
    Label  string  // Display name for breakdown rendering
}
```

`SourcedRef` carries provenance through the modifier chain so the UI knows that a +2 bonus came from "Barbarian (class) — Rage" rather than an anonymous integer.

### Identifier constants — the source of truth

Toolkit is the source of truth for game-mechanics identifiers; rpg-api is a
pure translator: proto enum in → toolkit typed constant → toolkit validates,
processes, returns result/error → server maps the response to proto and passes
it through unchanged. If the game server passes a decision parameter to the
toolkit, it must be a typed constant. Toolkit error messages are user-facing
because they pass through unchanged.

Base types live in `shared/` or the domain package; constants live in domain
packages:

```go
// weapons/common.go
type WeaponID = shared.EquipmentID
const (
    Longsword WeaponID = "longsword"
    Dagger    WeaponID = "dagger"
)
```

---

## Serializable data structs

Every stateful component has a `Data` struct — a plain Go struct with JSON tags, no methods, no embedded event bus. The `Data` struct is what rpg-api serializes to Redis.

### CharacterData (`rulebooks/dnd5e/character/`)

The canonical D&D 5e character state. Fields (non-exhaustive):

```go
type Data struct {
    ID               string
    Name             string
    Level            int
    Race             Race
    Class            Class
    AbilityScores    AbilityScores
    HitPoints        HitPoints
    Conditions       []ConditionJSON      // opaque JSON blobs, routed by Ref
    Features         []FeatureJSON        // opaque JSON blobs, routed by Ref
    Resources        map[string]ResourceData
    Equipment        EquipmentData
    ActionEconomy    ActionEconomyData
    // ... position, initiative, saves, skills
}
```

Roundtrip:
```go
data, err := char.ToData()          // serialize to Data struct; refuses if any effect cannot serialize
// rpg-api stores data as JSON in Redis
char, err := LoadFromData(ctx, data, bus)  // reconstitute live character
```

### EnvironmentData (`tools/environments/environment_data.go`)

```go
type EnvironmentData struct {
    ID       string
    Rooms    []RoomData
    Passages []PassageData
    Origins  map[string]OriginData  // room ID → absolute position
}
```

### RoomData (`tools/spatial/data.go`)

```go
type RoomData struct {
    RoomID      string
    RoomType    string
    GridType    string
    Width       int
    Height      int
    Orientation string       // "pointy" or "flat" for hex
    Entities    []PlaceableData
}
```

### ConditionJSON / FeatureJSON

Conditions and features serialize to `json.RawMessage` blobs. The blob contains a `{"ref": {...}}` field that the loader uses for routing:

```go
type RagingData struct {
    Ref            core.Ref `json:"ref"`
    CharacterID    string   `json:"member_id"`
    WasHitThisTurn bool     `json:"was_hit_this_turn"`
}
```

A blob holds the effect's own state, never a copy of a sheet fact. A class
level, a number derived from one (dice count, damage bonus) or an ability
modifier is asked where it is used: a rule reads the acting member's class
levels from its frame, a feature asks its owner at activation, an override is
handed the sheet's level record by attack assembly. An old blob that still
carries such a copy loads, and the copy is ignored.

`LoadJSON(data json.RawMessage)` peeks at `ref.Value`, switches to the correct constructor, unmarshals the full struct. This keeps rpg-api's stored JSON opaque — it never needs to parse condition internals.

The condition and feature loader described here belongs to the old effects
stack, which rpg-project#1859 replaces; it is left as it is until then.

```go
func LoadJSON(data json.RawMessage) (ConditionBehavior, error) {
    var peek struct { Ref core.Ref `json:"ref"` }
    json.Unmarshal(data, &peek)

    switch peek.Ref.Value {
    case "raging":
        c := &RagingCondition{}
        c.loadJSON(data)
        return c, nil
    // ...
    }
}
```

### One representation, stored directly

A thing has one type, and that type is what gets stored. It carries its own
JSON tags and is marshalled as it is; there is no second "data" struct that
mirrors it field for field, and no pair of `xDataFrom` / `xFromData`
functions copying between the two. This is the law in `CLAUDE.md`: pick one
way to represent data and use it directly, and avoid conversion layers and
dual representations.

A hand-copied twin drifts. Every field added to the live type has to be added
to the twin and to both copy functions, and nothing fails when one is
forgotten: the field is simply lost on save.

The right way, in `rulebooks/dnd5e/encounter`:

- `BehaviorData` (`behavior.go:75`) stores `[]BoundBehavior`, each of which
  holds the tagged live `behavior.InstanceSpec` (recipe and table) as it is,
  and the composer's own `behavior.ComposerData` for progress.
- `MemberData` stores the authored `*machine.Recipe` and its
  `map[string][]Consequence` outcomes directly.

A `...Data` type is still right where it is a second state rather than a
copy: it records something the live type does not hold, such as the progress a
composer has made, or the live value is an interface and the stored form has to
name which kind it is. It is a twin when the live type holds nothing that
cannot be stored, could carry its own tags and be stored as it is, and the
`...Data` type only repeats its fields under JSON tags.

The `ToData()` / `LoadFromData()` pattern this file opens with is a different
case. A live type that also holds things that cannot be stored (a bus,
subscription ids, caches) is today split into an untagged runtime type and a
tagged stored type, as `character.Character` and `character.Data` are. By the
letter of the law that is also two representations. Whether that pattern stays
is an open design question
([rpg-project#1932](https://github.com/KirkDiggler/rpg-project/issues/1932),
[rpg-project#1859](https://github.com/KirkDiggler/rpg-project/issues/1859)),
and it is not what the violations register lists.

The known twins in `rulebooks/dnd5e/encounter` are listed as violations in
`overview.md`. That register is not exhaustive.

### ActionEconomyData

Introduced in PR #597. Tracks per-turn action spending:

```go
type ActionEconomyData struct {
    TurnNumber            int
    ActionsRemaining      int
    BonusActionsRemaining int
    ReactionsRemaining    int
    MovementRemaining     int
    Granted               map[GrantedActionKey]int
}
```

Two-level model:
- **Action economy** — what you spend (action, bonus action, reaction)
- **Capacity** — what you get to do (attacks, movement, off-hand attacks, Martial Arts bonus attacks, flurry strikes, bonus melee attacks). The vocabulary is package `capacity`, beneath both `combat` (whose `CapacityType` aliases it) and `status`, so a price's `Grants` and a held status's `grant` step name the same capacities in the same words.

The rulebook compiles these currencies into inert `combat.SpendProfile` data.
A qualifying Attack spends the action and grants attack capacity; it may also
bank one mutually selected bonus-attack capacity (Martial Arts takes precedence
over two-weapon fighting). A held status's `grant` step banks capacity too, on
its holder's turn (`Character.GrantFromStatus`): Frenzy's bonus melee attack.
Each resulting attack definition carries the exact capacity and slot cost that
resolution pays.

---

## The chain / breakdown pattern

Modifiers flow through a `ChainedTopic` rather than direct function calls. A chain is a sequence of handlers that each contribute a modifier to a running `Breakdown`:

```go
// Illustrative, not exact code
type Breakdown struct {
    Base      int
    Modifiers []Modifier
    Total     int
}

type Modifier struct {
    Source SourcedRef
    Delta  int
}
```

Each subscribed handler receives the current chain event, adds its modifier, and publishes the updated value. The final handler collects the `Breakdown`. This is why `BusEffect.Apply()` subscribes a handler and `BusEffect.Remove()` unsubscribes — the feature's modifier is active only while it is applied.

The chain pattern is defined in `events/chain.go` and `events/chained_topic.go`. D&D-specific chains (AC, attack roll, damage) are wired in `rulebooks/dnd5e/combat/`.

---

## Entity relationships

```
Character
  ├─ AbilityScores (STR, DEX, CON, INT, WIS, CHA)
  ├─ HitPoints (current, max, temporary)
  ├─ Conditions[] → ConditionBehavior (implements BusEffect)
  ├─ Features[]   → FeatureBehavior  (implements BusEffect)
  ├─ Resources{}  → ResourcePool (spell slots, ki, rage uses)
  ├─ Equipment    → EquipmentSlots → Item refs
  └─ ActionEconomy

Environment (multi-room dungeon graph)
  ├─ Room[]   → BasicRoom (spatial.Room)
  │   ├─ GridType (Hex | Square | Gridless)
  │   └─ Entities[] → Placeable (extends core.Entity)
  └─ Passage[] → Connection (BasicConnection)

Combat
  ├─ InitiativeTracker → ordered combatant list
  ├─ CombatantState   → per-entity HP, action economy snapshot
  └─ ActionResolution → Attack, Damage, Save, Check breakdowns
```

---

## Known data model gaps

### `items` module: no implementation types
`items/item.go` defines `Item`, `EquippableItem`, `WeaponItem`, `ArmorItem`, `ConsumableItem` as interfaces. There are no implementing structs in the base `items` module — implementations live in `rulebooks/dnd5e/weapons`, `rulebooks/dnd5e/armor`, etc. This is intentional (the base module is infrastructure).

### `game` module: version spread
`game` is pinned at `v0.1.0` across all consumers but carries no replace directive. However the module's dependency on `events v0.1.1` means it receives older event types than the spatial or dnd5e modules. This has not caused a runtime issue but creates a version spread that makes it hard to know "which events interface does game.Context use." Watch for this when upgrading events past v0.6.x.

### ActionEconomyData.TurnNumber is an integer, not a turn ID
The `TurnNumber` field increments across the whole encounter, not per-round. If a round has 4 combatants and the encounter goes 3 rounds, TurnNumber might be 12. There is no separate `Round` field. Callers that want per-round tracking must track separately. This is not a bug — it was an explicit design choice in PR #597 — but it is non-obvious.
