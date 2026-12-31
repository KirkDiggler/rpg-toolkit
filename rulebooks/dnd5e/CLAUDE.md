# D&D 5e Rulebook Development Guidelines

This document contains patterns specific to the dnd5e rulebook module.

The seams between `encounter`, `resolution`, `session` and this module — what flows and what must not cross — are mapped in [`knowledge/`](knowledge/map.md).

## Live play — who plays which part

The three-kind layering is described in the root `CLAUDE.md` ("How live play is
layered"). In this rulebook the parts are currently cast like this:

- **`encounter/` is the composition** — a composable approach to encounter
  tracking. It is the courier between the `play/*` leaves (`clock`, `intel`,
  `interrupt`, `record`) and `tools/spatial`: it surveils percepts into intel,
  lets deciders act on their own intel, appends the story to record, and pumps
  the clock. **Game rules and trigger detection belong here** — it is the first
  layer allowed an opinion about D&D. Laws C1–C8, plus anchoring W1–W5.

- **`session/` is the host seam** — rpg-api's one interface to the toolkit.
  Verbs take IDs, repositories are key-value (S12), every verb loads-acts-saves
  with no session process (S4), and no runtime object crosses the boundary (S2,
  enforced by `TestNoInnerTypeCrossesTheBoundary`). **It owns no rules.** A rule
  found here is misplaced, not convenient.

- **`combat/`, `character/`, `status/`, `features/` … are the rules.** They
  know what Rage does. They do not know what a session is.

**Time, turns, and "whose turn is it" are not this rulebook's invention.** They
live in `play/clock`: `Tick` is the player-driven world clock, `Turn` is a
localized initiative bubble, and `Transfer` moves an entity between them
atomically under R6 (an entity belongs to at most one clock). There is no
`Mode` enum anywhere in the new stack, and `FREE_ROAM`/`TURN_BASED` is an
artifact of the *old* encounter module rather than a D&D concept. Read
`play/README.md` and `play/clock`'s godoc before designing anything that
touches turns, rounds, or initiative — the vocabulary already exists.

_(`initiative/` in this module is dead — imported by nothing. `play/clock` superseded it.)_

## Refs Pattern

**Everything has a Ref.** All identifiable content (features, statuses, combat abilities, actions, weapons, etc.) must have a `*core.Ref` with `{Module, Type, ID}`.

- Module: `"dnd5e"` (enables future modules like `"artificer"` without ID conflicts)
- Type: Category (`"features"`, `"statuses"`, `"actions"`, etc.)
- ID: Specific identifier (`"rage"`, `"dodging"`, `"strike"`)

**Game server uses Refs** to identify what to activate/check. Proto enum maps to Ref.

**Loaders reconstitute behavior.** Refs identify the module/package, then:
- `LoadFromData(data)` - When types share a consistent schema (e.g., actions)
- `LoadJSON(data)` - When types have unique state structures (e.g., features)

Choose based on whether the data structure is homogeneous or heterogeneous.

**Refs namespace pattern** (`refs/` package):
```go
refs.Features.Rage()           // *core.Ref for Rage feature
refs.Statuses.Dodging()        // *core.Ref for the dodging status
refs.CombatAbilities.Attack()  // *core.Ref for Attack ability
refs.Actions.Strike()          // *core.Ref for Strike action
```

## Statuses, not conditions

A character or monster holds statuses (`status/`); the old `conditions` package is deleted, and a sheet's saved condition blobs are refused by the strict load and dropped by the lenient one. Use `status.Find(sheet.Statuses(), id)` to check for a held status like Dodging or Disengaging.

## Two-Level Action Economy

D&D 5e has two levels of resource consumption:

1. **Action Economy** - What you spend (action, bonus action, reaction)
2. **Capacity** - What you get to do (attacks, movement, off-hand attacks, Martial Arts bonus attacks, flurry strikes, bonus melee attacks)

Example: Taking the Attack ability (spends action) grants attacks (capacity). Each Strike action consumes one attack from that capacity.

Key fields in `ActionEconomy`:
- Primary: `ActionsRemaining`, `BonusActionsRemaining`, `ReactionsRemaining`
- Capacity: keyed `combat.CapacityType` values (aliases of package `capacity`, which `status` can also import) stored on characters in `ActionEconomyData.Granted`; the fielded combat ledger mirrors attacks, movement, off-hand attacks, Martial Arts bonus attacks, flurry strikes, death saves, the object interaction, bonus melee attacks and the Attack action's record (`capacity.IsRecord`: banked and read, never a cost)
- A held status banks capacity with its `grant` step (`status.Grant`), carried to the sheet by `Character.GrantFromStatus`; a monster's sheet refuses it in words
- The object interaction is the one capacity a turn seeds rather than an action granting it; `Character.PriceEquipment` spends it on a draw (rpg-project#542 R1)
