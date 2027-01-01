---
name: rulebooks/dnd5e module
description: D&D 5e rules implementation — 43 Go sub-packages (44 packages including the module root; character/ alone is imported by 24 rpg-api files)
updated: 2026-09-03
confidence: high — verified by directory listing, grep over public symbols, rpg-api import-graph audit 049, and Wave 2.11d shipped-code verification
---

# rulebooks/dnd5e module

**Path:** `rulebooks/dnd5e/`
**Module:** `github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e`
**Grade:** B+

The top of the dependency tree. The most actively worked module. Implements
the D&D 5e rules and content currently supported by this toolkit: character
creation and leveling paths, combat resolution, initiative, selected features
(Rage, Second Wind, Martial Arts, etc.), statuses (raging, dodging,
unconscious, etc.), spells, monsters, and dungeon layouts. It is not a complete
implementation of every D&D 5e rule or content clause.

## Supported host path

The host-facing live-play path is the nested `rulebooks/dnd5e/session` module,
not a direct combat resolver. The host implements repositories, sends IDs and
intent to session verbs, and stores returned data. The toolkit owns every D&D
rule along the path.

| Layer | Current responsibility | Contract |
|---|---|---|
| [`session`](../../../rulebooks/dnd5e/session/doc.go) | Host seam: IDs, repositories, load–act–save | No inner runtime type or rule crosses the boundary |
| [`encounter`](../../../rulebooks/dnd5e/encounter/doc.go) | Bus-free composition over `play/*`, world, and spatial capabilities | Coordinates play and records returned facts |
| [`resolution`](../../../rulebooks/dnd5e/resolution/doc.go) | One interaction-scoped bus, participant attachment, preflight, payment, and step execution | Returns data; nothing runtime survives the call |
| Root `rulebooks/dnd5e` packages | Rulebook content, sheets, statuses, saves, and combat vocabulary | A status is data, asked through `status.Game`; it attaches nothing to a bus |
| [`play/clock`](../../../play/clock/doc.go) | Generic world ticks, turn bubbles, and atomic transfer between clocks | No D&D rules, randomness, context, or bus |

The [code-local layer overview](../../../rulebooks/dnd5e/overview.md) explains
why mechanics join these owners and uses Bane as an explicitly labelled worked
example. `session` is the ordinary integration boundary; direct root package
imports remain appropriate for authoring rulebook content and character data.

### Historical sight at a keyed door

`encounter` retains a seat's seen-now cells from the opening sweep and its
held target-door testimony, separate from the wake that can follow on the
world clock. These [developer Record receipts](../../../rulebooks/dnd5e/encounter/README.md#reading-keyed-unlock-evidence)
are not player Story entries or a second atlas. The existing attributed
unlock still supplies the alpha2 action, and `cells_revealed` still supplies
new layout. The receipt writer neither asks for another sweep nor promotes a
layout reveal to a sighting or a private observation to party knowledge.
When the same door reveals its concealment to a seat, that reveal's existing
look contributes a later receipt in the same phase. It does not revise the
earlier cut or attribute unrelated reveal looks to the unlock.

<details>
<summary>Proof</summary>

| Claim | Test |
|---|---|
| Previously known cells can come back into view; the retained opening and wake cuts survive reload after the gate closes. | `TestKeyedUnlockRetainsObserverView` |
| An unrevealed door remains withheld, and seeing the door without its actor does not widen the attributed action's audience. Receipts enter neither input to shared Story. | `TestKeyedUnlockObservationPrivacy` |
| The masked, revealed and wake cuts fold in order after reload; the reveal uses its existing look, an unrelated reveal is not attributed to the unlock, and a skipped wake sweep leaves the earlier visible set intact. | `TestKeyedUnlockRetainsSecretDoorRevealInOrder` |
| Quiet and unchanged wake passes do not cause extra seat sweeps; refusal and roll-window verdicts record no receipt. | `TestKeyedUnlockUsesExistingSweep` |
| The existing save-time Record window applies. | `TestKeyedUnlockReceiptsFollowRecordRetention` |

</details>

## Sub-package map (toolkit-side)

| Sub-package | Purpose | Test coverage |
|---|---|---|
| `character/` | Character struct, ToData/LoadFromData, finalization — mechanics: `rulebook-dnd5e-character.md` | High — full suite with fixture-driven tests |
| `character/choices/` | Choice system (class/race at creation) | Medium — testdata from external API |
| `customization/` | Provider-neutral appearance intent, validation, and deep cloning | High — focused validation, clone, and character integration tests |
| `combat/` | AC chain, attack resolution, damage, healing, action economy | High — integration and unit tests |
| `combatabilities/` | Attack, Dash, Disengage, Dodge, Hide, Move | Medium — `move.go` minimally tested |
| `combat/actions/` | Inert shared definitions, typed attack profiles, validation, deep clones | High |
| `features/` | Feature loader for dnd5e features | High — Rage, SecondWind, MartialArts, etc. |
| `status/` | Every status as data: the rulebook's in Go, a world's in an author's words; the game, the giving, save and load | High — suites per status family; `rulebook-dnd5e-status-effects.md` |
| `initiative/` | Legacy initiative tracker; `play/clock` owns current time/turn membership | High |
| `saves/` | Saving throw resolution | Medium |
| `skills/` | Skill check resolution | Medium |
| `monster/` | Monster stat block, direct definition storage, load/persistence | High |
| `monster/monsters/` | Bandit, Brown Bear, Ghoul — sibling of `monster/` | High |
| `resources/` | Recoverable-resource keys and helpers (ki, rage uses, hit dice, and similar pools) | Medium |
| `spells/` | Spell identity and cast-definition content | Medium |
| `equipment/` | Equipment slots + item interface | Medium |
| `weapons/` | Weapon definitions and proficiencies | High — used in combat tests |
| `dungeon/` | Procedural dungeon: room types, wall perimeters, door spawning | Medium (336 test lines) |
| `gamectx/` | Resolution-local room, cast, and reaction-readiness views used by rule predicates | Low |
| `refs/` | Typed ref constructors (`refs.Features.Rage()`) | Medium |
| `shared/` | Shared type aliases (EquipmentID, etc.) | — |
| `events/` | D&D event payloads and topics | High |
| `integration/` | Full encounter integration tests (Barbarian/Fighter/Monk/Rogue) | High |

## Owner-private character status projection (#1246)

`character.StatusView` is the immutable, display-ready owner projection beside
`EquipmentView`. It reports level, current/maximum HP, base speed, sorted owned
features and non-magical resource counts for the current
Barbarian/Fighter/Monk/Rogue builds. Values are detached; callers never receive
a live feature or resource object; a held status is read from `status.Data`, not from the view.

The identity chain is explicit rather than persistence-driven:

- every status is named `dnd5e:statuses:<id>` (`refs.Statuses`, `status.RefOf`);
- feature status providers report their own ref/name/detail and optional
  resource relationship without serializing feature JSON;
- private Second Wind and Action Surge resources use stable keys, while Ki
  consumers report the shared Ki key through the owner reader;
- the resource catalog is closed by class: Barbarian owns RageCharges+HitDice,
  Fighter HitDice, Monk Ki+HitDice, and Rogue HitDice; private Second Wind and
  Action Surge belong only to Fighter, while Rage/Ki feature reports must match
  their class-owned pools;
- provider key and name are validated before matching resource rows deduplicate;
  unknown/spell-like keys, cross-class keys, and any name/count conflict fail
  the whole projection.

Unknown/unrenderable loaded effects fail loudly instead of disappearing.
`SpellSlots` are excluded (the legacy `ClassResources` field is deleted
outright, rpg-project#542 slice 1): this wave is explicitly
non-magical and does not reserve a magic status or action shelf. Strict
`character.Load` also rejects negative/over-maximum owner and feature-private
resource persistence before construction; the legacy lenient loader drops a
malformed resource/feature rather than normalizing it into plausible counts.

## go.mod status

Clean. All published versions. No replace directives.

Key dependencies: `core`, `dice`, `events`, `mechanics/resources`, `rpgerr`,
`tools/environments`, `tools/spatial`.

## refs/ — the boundary key

The single biggest non-character import (12 files in rpg-api, ~400 ref usages
across the histogram). The boundary rule of the project — "client sends
references, never calculations" — makes `refs/` the literal API surface
between rpg-api and the toolkit.

The `refs/` package exposes namespaced constructors:

```go
refs.Features.Rage()           // *core.Ref{Module: "dnd5e", Type: "features", ID: "rage"}
refs.Statuses.Raging()         // *core.Ref{Module: "dnd5e", Type: "statuses", ID: "raging"}
refs.CombatAbilities.Attack()  // *core.Ref{Module: "dnd5e", Type: "combat_abilities", ID: "attack"}
refs.Actions.Strike()          // *core.Ref{Module: "dnd5e", Type: "actions", ID: "strike"}
```

Methods return **singleton pointers**, enabling identity comparison
(`ref == refs.Features.Rage()` is true if both came from the same
constructor). Every namespace (`Features`, `Statuses`, `Actions`,
`CombatAbilities`, `Weapons`, `Armor`, `Spells`, `Monsters`, `Classes`,
`Races`, `Backgrounds`, `Skills`, `Abilities`, `Tools`, `DamageTypes`,
`Languages`, `MonsterActions`) is a struct singleton with
methods returning unexported `*core.Ref` variables.

The histogram from rpg-api's source (audit Section 1):

| Namespace | Refs in rpg-api |
|---|---|
| `refs.Weapons` | 96 |
| `refs.Features` | 85 |
| `refs.Conditions` (now `refs.Statuses`; rpg-api's pin predates it) | 51 |
| `refs.Actions` | 45 |
| `refs.Monsters` | 43 |
| `refs.Tools` | 35 |
| `refs.CombatAbilities` | 31 |
| `refs.Abilities` | 15 |
| `refs.Module`, `refs.Armor` | 14, 13 |

How the boundary rule looks in practice: rpg-api passes `refs.Features.Rage()`
to a toolkit factory or activation call; the toolkit looks up the
implementation by ref, owns the rule, and returns a result. rpg-api never
implements "what Rage does."

The full `refs/` surface and how it composes with `core.Ref` /
`core.SourcedRef` is documented separately in `refs.md`.

## gamectx/ — resolution-local rule views

Current `gamectx` room, cast, and reaction-readiness views are legitimate
inputs to rule predicates. They are installed by resolution's single
`installTruth` door for the lifetime of an attached-behavior operation. The
host and session layer do not build a combatant registry or place a bus in
`context.Context`.

| Current view | Role |
|---|---|
| `WithRoom` / `Room` / `RequireRoom` | Read the encounter world supplied to this interaction |
| `WithCast` / `CastOf` | Read participant relationships assembled by resolution |
| `WithReactionReadiness` / `IsReactionReady` | Read reaction availability derived from that cast |

These scoped views do not contradict ADR-0038: resolution still owns the one
bus and all attachment. A general-purpose context bag or a host-installed
registry would be a different, unsupported design.

## resolution/ — the interaction entry point

Rulebook packages author inert `combat/actions.Definition` values and rule
behavior. Resolution selects the profile arm, creates one interaction bus,
attaches persisted participant effects, runs pure machine preflight, pays the
compiled cost, drives the machine, tears down, and returns data:

```go
machine, err := resolution.NewAction(&resolution.ActionInput{
    Definition: definition,
    AttackerID: "wolf",
    TargetID:   "hero",
    Roller:     roller,
})
if err != nil {
    return err
}

out, err := resolution.Resolve(ctx, &resolution.Input{
    World:        worldData,
    Participants: participants,
    Machine:      machine,
    Cost:         cost,
    Initiative:   initiative,
    Standing:     standing,
    Sight:        sight,
    TurnDriver:   turns,
    Roller:       loaderRoller,
})
```

The caller checks every error and persists only the returned data. It does not
invoke a second combat path or hold the interaction bus. See
[`resolution/README.md`](../../../rulebooks/dnd5e/resolution/README.md),
[`resolution/doc.go`](../../../rulebooks/dnd5e/resolution/doc.go), and
[ADR-0038](../../adr/0038-resolution-owns-the-bus.md).

### combat.AttackContext as pure data (Wave 2.11d)

`combat.AttackContext` started as a struct that carried both attack-state
(`AbilityMod`, `AbilityUsed`, `IsOffHandAttack`, etc.) and the
infrastructure it needed to apply outcomes (`eventBus`, `roller`). That
shape was convenient for the in-process path but blocked persistence
across an RPC gap: the bus is a process-scoped Go struct, not something
serializable.

Wave 2.11d (PR #656) split the data from the infrastructure:

- `AttackContext` is now pure data — eventBus and roller are gone;
  `AbilityMod` / `AbilityUsed` / `IsOffHandAttack` are exported so the
  context round-trips through `json.Marshal` / `json.Unmarshal` cleanly.
- The two-phase input symmetry is enforced by signature:
  `ResolveAttackHitInput` and `ApplyAttackOutcomeInput` both carry
  `EventBus` (required) + `Roller` (defaults to `dice.NewRoller()`). The
  host supplies them on each phase from the encounter-scoped bus + cfg
  roller. The orchestrator never has to plumb infrastructure through the
  serialized context.

The cleanup let the SDK's `Encounter.PendingReactionPrompts` shape carry
`AttackContextJSON []byte` between phase 1 and phase 2 without any
custom marshaling logic at the rulebook layer.

### combat.PostAttackRollChain — the post-roll subscription seam (Wave 2.11d)

Wave 2.11d introduced a new typed chained-topic in
`rulebooks/dnd5e/events/events.go`:

```go
// PostAttackRollChain publishes after the d20 has been rolled and
// wouldHit has been computed in ResolveAttackHit, but before
// AttackContext returns to the orchestrator. Subscribers see the raw
// roll, modifiers, target AC, and the boolean wouldHit; they can mark
// the event for reaction-prompt fan-out at the SDK layer.
var PostAttackRollChain = events.NewChainedTopic[PostAttackRollEvent]("combat.post_attack_roll")
```

The chained-topic form (rather than a plain typed topic) was deliberate:
the publish-time `context.Context` carries `gamectx.WithReactionReadiness`
that subscribers need to evaluate predicates against (e.g., Shield's
"would this make me miss?" gate runs against the current reaction
readiness for the target). A flat topic would lose the chain context.

Shield's predicate subscribes here. Cutting Words does not: it is a held
status whose offer hears `status.OtherRolled`, the bystander's
after-the-roll moment, which resolution raises (a Lucky-style reroll would
hear the same family). A bystander's moment carries a fixed row of facts
(`status/bystander_facts.go`), and `Game.Check` refuses a status narrowed
by any other, so an author's slip is a load error rather than a stalled
fight.

## Statuses, and the abilities that give them

There is no conditions package. Every condition, spell effect, feature
state and monster trait is a status in `status/`: data that answers the
questions a roll asks of it and says what is to be done. Opportunity
attacks, Shield and Disengage are statuses too; nothing subscribes itself
to a chain. See [Statuses](rulebook-dnd5e-status-effects.md).

An ability or feature whose use gives a status returns the giving as a
value: `combatabilities.GivingAbility.ActivateGiving` (Dodge, Disengage,
Help, Hide) and `features.GivingFeature.ActivateGiving` (Reckless Attack,
Patient Defense, Bardic Inspiration) return an
`*actions.EffectProfile` naming the status (`disengaging`, `dodging`, ...),
and whoever holds statuses gives it. Rage is used from its description:
`Rage.Activate` refuses, and the resolver builds the status from
`Rage.Definition`. A feature may instead describe options
(`features.DescribesOptions`): Step of the Wind's two options are each a
bonus action and 1 ki. `dash` has no profile and banks its owner's speed in
movement (`SpendProfile.Grants`, a description that is only its price), and
`disengage` gives `disengaging`. The rogue's Cunning Action describes the
same pair for a bonus action alone (no pool); one builder in `features`
makes both features' options. The sheet lists a row per
option (`AvailableAbility.Option`) and compiles the one named
(`Character.AbilityOptionDefinition`); `Character.AbilityDefinition` answers
false for such a feature.

## character/choices/ — service-shaped surface

`character/choices/` is its own service-shaped surface inside the rulebook
(6 files in rpg-api). rpg-api treats it like a service: ask for requirements,
post a validation request, get a `ValidationResult`. Hot path:

| Symbol | Role |
|---|---|
| `choices.ValidationResult`, `choices.ValidationError` | return shape (11, 2 references) |
| `choices.GetClassRequirements`, `choices.GetClassRequirementsGainedAtLevel`, `choices.GetClassRequirementsWithSubclass`, `choices.GetRaceRequirements` | per-step requirement queries |
| `choices.Requirements`, `choices.ChoiceData`, `choices.ChoiceID` | request shape |
| Class-specific selectors (`choices.FighterPack`, `choices.WizardWeaponsPrimary`, etc.) | typed equipment-choice constants |
| `choices.SkillRequirement`, `choices.ToolRequirement`, `choices.FightingStyleRequirement`, `choices.EquipmentRequirement` | requirement-type taxonomy |

A subclass's questions live on its level-tagged requirement rows in
`subclass_requirements.go` (what it gives outright, a domain's spells among
it, is its grant rows in `classes/subclass_grant.go`). The `submissions.go`
file is the input shape rpg-api converts proto requests into. Implementation
notes are in `character/choices/CHOICES_SYSTEM.md`.

## monster/ — runtime, actions, content, and traits

Monster support spans `monster` and `monster/monsters`.
Factories author complete `combat/actions.Definition` literals with unique
content refs. `monster.Load` validates and deep-clones them directly; traits
are rulebook statuses (`status.IsMonsterTrait`). The active encounter
TurnDriver chooses opaque action refs, session selects the exact definition,
and resolution dispatches by profile arm. The retired `Monster.TakeTurn` and
runtime action loader are not compatibility paths.

See the [current monster README](../../../rulebooks/dnd5e/monster/README.md) and
[monster contribution guide](../../how-to/add-a-dnd5e-monster.md) for the exact
current paths, known unsupported clauses, and the clearly labelled proposal to
flatten built-in content to `rulebooks/dnd5e/monsters` later without creating a
new module.

## initiative/ — round/turn tracker

7 files in rpg-api. The tracker is reconstituted from data in repository load
paths:

| Symbol | Role |
|---|---|
| `initiative.TrackerData` | the persisted shape (54 references) |
| `initiative.EntityData` | per-entity entry in the tracker |
| `initiative.NewParticipant` | participant constructor |
| `initiative.Roll` | typed roll result |
| `initiative.New` | tracker constructor |
| `initiative.RollForOrder` | roll all initiatives at once |
| `initiative.LoadFromData` | reconstitute from `TrackerData` |

Persistence pattern matches the broader `ToData`/`LoadFromData` convention
(see `docs/architecture/data-model.md`).

## character/ — the dominant import

24 files in rpg-api. This module owns the character domain model:

| Symbol | Role |
|---|---|
| `character.Data` | the persisted character shape (47 references) |
| `character.Character`, `character.LoadFromData` | runtime character |
| `character.DraftData`, `character.DraftConfig`, `character.NewDraft`, `character.LoadDraftFromData` | draft lifecycle |
| `character.SetRaceInput`, `character.SetClassInput`, `character.SetBackgroundInput`, `character.SetAbilityScoresInput`, `character.SetNameInput` | per-step setters |
| `character.Progress`, `character.ProgressClass`, `character.ProgressRace`, `character.ProgressName` | draft progress |
| `character.EquipmentSlots`, `character.SlotMainHand`, `character.SlotOffHand` | equipment slots |
| `character.ActionEconomyData`, `character.GrantedActionKey` | action-economy |
| `character.ClassChoices`, `character.RaceChoices` | choice-data conversion |
| `character.GetCharacterInput`, `character.DeleteCharacterInput` | service-shape inputs |

The canonical `ToData` / `LoadFromData` round-trip lives here:

```go
// Create and finalize
char := character.New(config)
char.Finalize()

// Serialize (what rpg-api stores); refuses rather than drop an effect
data, err := char.ToData()

// Reconstitute (what rpg-api does before any rule call)
newChar, err := character.LoadFromData(ctx, data, bus)
```

`LoadFromData` reconnects the event bus — features resubscribe their handlers
on reconstruct; held statuses are data and are given again by `status.Game.Load`. This is the critical step that makes the
toolkit stateless from rpg-api's perspective.

### Two-level action economy as inert data (ADR-0045)

The character owns the D&D 5e two-level model: per-turn slots are what an actor
spends, while keyed capacity is what that spend grants permission to do.
`combat.SpendProfile` is the inert contract between the character compilers and
the resolution gate; executable/self-subscribing action objects from ADR-0032
were retired by ADR-0045.

`CostOfAttack` spends one action and banks the class's attacks. It also compiles
at most one ordinary bonus-attack grant from static sheet facts. An eligible
Martial Arts sheet using an unarmed strike or Monk weapon banks
`CapacityMartialArtsBonusAttack`; otherwise, two light melee weapons may bank
`CapacityOffHandAttack`. That ordering preserves the established Martial Arts
over two-weapon-fighting priority.

`CostOfMartialArtsBonusAttack` spends one bonus action plus that granted
capacity. `AssembleMartialArtsBonusAttack` produces an explicit inert Unarmed
Strike definition independent of either occupied hand and does not mark it as
an off-hand attack, so the normal positive ability modifier remains eligible.
The `martial_arts` status owns the DEX substitution and damage
die scaling during resolution.

## Activation surface — features Activate, statuses answer

A feature implements `core.Action[T]` (Activate / CanActivate), or is used
from its description. A status is data and implements nothing: it is
asked, through `status.Game`, and answers. A feature whose use leaves the
owner changed for a while gives a status, returned as a value; it never
attaches anything to a bus.

## Integration tests

`integration/` contains full encounter simulations. Each file creates a
character, enters combat, and exercises the full rule pipeline:
- `barbarian_encounter_test.go` — Rage activation, reckless attack, extra attack
- `fighter_encounter_test.go` — Second Wind, Action Surge, Fighting Style
- `monk_encounter_test.go` — Martial Arts, Flurry of Blows, ki expenditure, Unarmored Defense
- `rogue_encounter_test.go` — Sneak Attack, Cunning Action, DEX-based combat

These are the most valuable tests in the toolkit. They exercise the full
chain: character creation → finalization → combat entry → feature
activation → attack resolution → resource consumption.

## Known gaps

### Untested grant logic (issue #615)

`backgrounds/grants.go` (172 lines) implements `GetGrants(bg Background)
*Grant` — a switch on 13 background types returning skill proficiencies, tool
proficiencies, and language grants. **No test file.** The switch is
straightforward data-mapping but is non-trivial: wrong skill assignments
break character creation in rpg-api.

`races/grants.go` (109 lines) implements `GetGrants(race Race) *Grant` —
racial language grants, skill proficiencies (e.g., Half-Orc's Intimidation
from Menacing), weapon/armor proficiencies (not yet populated). **No test
file.**

Both are called during character creation finalization. A bug here silently
produces a character with wrong proficiencies.

### dungeon/ location (planned move)

`rulebooks/dnd5e/dungeon/` implements procedural dungeon generation: room
shape selection, hex-perimeter wall calculation, door spawning, theme-based
layout. It uses `tools/environments` and `tools/spatial` (correct direction —
lower layers), but living inside the rulebook means rpg-api must import the
full dnd5e module to use dungeon logic. The planned move is to
`tools/dungeon/` or a standalone module. No issue filed yet.

### character/choices testdata provenance

`character/choices/testdata/api/classes/` and `testdata/api/races/` contain
JSON fixtures from an external API. No note documents when they were fetched,
from which URL, or how to refresh them. If the upstream API changes its
schema, tests silently test stale data.

### combatabilities/move.go

`move.go` (movement action) is tested minimally — no test for stopping
reasons, multi-leg paths, or movement exhaustion mid-turn. This matters for
the multi-room dungeon when movement spans a door.

### monster.Data deprecation comment

The audit flagged a deprecation comment on `monster.Data` in rpg-api's
repository file (`internal/repositories/encounters/repository.go`) — "DEPRECATED:
migrating to Entities." Whether that migration is in flight or stalled wasn't
verified. Track separately when the migration's status is clarified.

## Verification

From the repository root:

```sh
# Current live-play contracts and host boundary
grep -n 'Package encounter' rulebooks/dnd5e/encounter/doc.go
grep -n 'Package resolution' rulebooks/dnd5e/resolution/doc.go
grep -n 'Package session' rulebooks/dnd5e/session/doc.go

# Canonical identity and what a status is
grep -n 'ID ID' core/ref.go
grep -n 'Status = effects.Status' rulebooks/dnd5e/status/*.go

# Owning module gates
(cd rulebooks/dnd5e && go test -race ./...)
(cd rulebooks/dnd5e/resolution && go test -race ./...)
(cd rulebooks/dnd5e/encounter && go test -race ./...)
(cd rulebooks/dnd5e/session && go test -race ./...)
```
