# Run — 2026-12-31 — Turn Undead's rulebook parts

This run builds the rulebook parts of the cleric's Channel Divinity, first step of the build order, for story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It follows the operator's ruling (comment 8269629698 on #1949): Turn Undead is the full 2014 reading, each undead within 30 feet "that can see or hear" the cleric. His standard for the run: "it is fine to take a simple approach but it is not great if it is a throw away shortcut". The run starts from `main` at [`ec567a737`](https://github.com/KirkDiggler/rpg-toolkit/commit/ec567a737) and touches the `rulebooks/dnd5e` module only (`status`, `combat/actions`, `healing`).

It adds no feature, no pool and no Channel Divinity. Those come in the next piece. Nothing here is read yet by resolution or session.

## Shipped

Each part is a general piece with a second user named in its doc.

- **The `turned` status** (cleric family, `clericTurned`). What Turn Undead gives an undead that fails its save:
  - the word "turned", compelled as its giver commands (`Compelled{Word: "turned", By: "$giver"}`);
  - cannot react (`CanReact`);
  - ten rounds of the host's count, as raging's count runs;
  - ends on its holder's damage (`Hurt`);
  - `Replace` on a second turning, so the later turner is whom it runs from.

  Second user: the paladin's Turn the Unholy (fiends and undead).
- **`CanReact`, a word of the Can question.** It means taking reactions alone.
  - A status that takes acting (`CanAct`) takes reacting with it: `CannotAny(…, CanReact)` counts both, and so does `CannotReactOf`.
  - `ReadSheet` answers it, the decoder takes it as a `what` word, and its words are "It is about reacting".
  - Surprised and bound now show `react` in the sheet's Cannot map beside `act`, which is true of them.

  Second user: any authored "cannot take reactions" (the 2014 shocking-grasp family, a world's stagger).
- **`CastAffects` on a cast profile** (`affects`). It narrows whom a cast lands on among its recipients:
  - `creature_types`: the types it affects;
  - `perceives_caster`: the senses by which a recipient must perceive the caster, any one enough (`sight`, `hearing`).

  It is refused when empty, for a repeated or malformed word, on an attack cast, and on a place-opening cast. Second users: Turn the Unholy (types), Vicious Mockery (hearing).
- **`status.Ceiling` on a heal** (`healing.Declaration.Ceiling`, and `status.Heal.Ceiling`). It is a fraction below the whole maximum ("no higher than half"), and `Room(current, maximum)` is how much a recipient may still regain under it. Second user: an author's shrine that mends only to half, `when_given: heal_to: half`. It is held back until resolution reads it (see the repair below).

## Would the full version throw any of it away?

No. The full version is what the next pieces add around these. This is checked against Part A's picture of how hearing reaches a cast.

| Part | What the full version adds | Thrown away |
|---|---|---|
| `turned` | resolution's `Obey` arm for "turned" (run from the giver, Dash, Dodge when cornered, the operator's ruling), the Channel Divinity feature that gives it | nothing: the arm reads the word this status already says |
| `CanReact` | the reaction offers ask `CanReact` where they ask `CanAct` today | nothing: asking `CanReact` already answers for every status that takes acting |
| `CastAffects.CreatureTypes` | resolution drops a caught recipient whose sheet type is not listed | nothing |
| `CastAffects.PerceivesCaster` | resolution reads sight today (its live world's `SeesWithin`). Hearing comes after the encounter exposes who hears a voice from the caster's cell (Part A: `HearsVoiceOf`, over the sounds channel `say` already uses) | nothing: the field names the requirement, not how it is answered |
| `status.Ceiling` | the deliverer clamps a cast's heal by `Room`, and a status's heal step by `Heal.Regains`; `heal_to` is released; Preserve Life's pool split, one target first (the operator's ruling) | nothing |

## What resolution can fill today

- **Sight:** yes. The live world's `SeesWithin` is already on the cast's view.
- **Creature type:** yes. A sheet carries it, and healing's `HealingExcludes` already reads it.
- **Hearing:** not yet. The encounter computes it (`hearersOf`, the voice's DC and the regions between), but no seam carries it to resolution. The module order is encounter, then resolution, then session.

Until resolution reads `affects`, no content may declare it. An unread narrowing would land the cast on every recipient.

## Consumer checks

- **resolution at `main` (`ec567a737`), with a replace to this tree:** builds and vets. Its suite is **not** green. Two tests fail, `TestSaveCourierSuite/TestBardicInspirationIsNotOfferedOnASave` and the `fight_end_ends_inspired` case of `TestBoundaryStatusesSuite`. They fail the same way with the replace pointed at `main` without this change. They are resolution's debt for [#3300](https://github.com/KirkDiggler/rpg-toolkit/pull/3300) (Inspiration on saves, for ten minutes), not this change's. The first version of this record said the suite was green; review 6580414371 found that it is not.
- **session at [rpg-toolkit#3211](https://github.com/KirkDiggler/rpg-toolkit/pull/3211)'s head `8917c9de2`:** it cannot build against `main`'s rulebook with or without this change, because it pins resolution v0.117.27, which reads `status.IsBookkeeping`, and [#3289](https://github.com/KirkDiggler/rpg-toolkit/pull/3289) removed that. So the check applies this change onto the rulebook it pins (v0.340.2). Session builds, and its suite is green but for one test, R11's guard (`TestSelectorProjectionClassifiesEveryDefinitionField`). The guard does its job: it names the six new definition fields as unclassified.
  - **Session owes this on its bump:** list `actions.CastProfile.Affects`, `actions.CastAffects.CreatureTypes`, `actions.CastAffects.PerceivesCaster`, `healing.Declaration.Ceiling`, `status.Ceiling.Numerator` and `status.Ceiling.Denominator` as mechanical (the ceiling now lives in status, see the repair below), and mirror `Affects` in `selectorCastProfile`.
  - The ceiling rides the mirror already, since it carries `*healing.Declaration` whole.
  - Without the mirror, two definitions that differ only in what they affect would share a selector.

## Mutants

Eighteen hand mutants, all killed once the place-opening refusal got its test (it survived the first round):

- `CannotAny` forgetting that acting takes reacting;
- turned's `Again`, rounds, hurt ending, word and no-reactions effect;
- `sheetCans` without react;
- `Room` without its floor;
- the ceiling's bound;
- `Declaration.Validate` skipping the ceiling;
- `Declaration.Clone` sharing the ceiling;
- `Validate` ignoring affects;
- `Clone` sharing either list;
- affects allowed on an attack or a place;
- a repeated sense;
- a spaced type.

## Repair after review 6580414371

- **I1, the ceiling's home.** `healing` imports `events`, which imports `status`, so `status.Heal` could not carry a `healing.Ceiling`. `Ceiling`, `Validate` and `Room` moved to `status`.
  - `healing.Declaration.Ceiling` is now a `*status.Ceiling`. `healing` already reached `status` through `events`, so the direct import adds no dependency, and `status` still imports nothing of `healing`.
  - A leaf package under both was the other option. It would add an import path for one type, and it buys nothing `status` does not already give.
  - `status.Heal` gains `Ceiling`, and `Heal.Regains(current, maximum)` is the one answer for what it gives: the amount, or up to the ceiling when there is no amount; never past the ceiling or the maximum; never below zero.
  - Decode refuses a bad ceiling, and the words say it ("heals up to half its hit point maximum").
  - An author writes it as `when_given: heal_to: half`, which compiles to `Heal{Ceiling: 1/2}`.
  - **It is held back** (`HeldBackWords`): resolution's heal step heals `Amount`, which `heal_to` leaves at zero. So a site is refused it in words until resolution gives `Heal.Regains`, and it is never silently ignored.
- **m3, `cannot: react`.** The author's `cannot` gains `react`, "cannot take reactions". It compiles to `Cannot{react}` and has its words.
  - **It is held back too, as a held value of a released word:** no reaction offer asks `react` yet, so an authored "cannot react" would be told and not done.
  - It is released by deleting its line the day the offers ask it. (This is my call; the brief asked for the word. It stands in the table, the compile and the words below the line, and a site is refused it until it is carried out.)
- **m4:** the `SheetRead.Cannot` doc names move, act, react, notice, see and speak.
- **m5:** `CanReact`'s doc says how it differs from `combat.Member`'s `CanReact()`. That method asks whether a reaction slot is left; the word asks whether a status forbids reacting.
  - The slot read folds in `CannotReactOf` when the offers move over, as a character's `SlotsLeft` folds in `CannotAct` today.
  - No rename: the method is `combat.Member`'s interface, read across resolution.
- **Mutants:** seventeen, all killed. They cover:
  - `Regains`' cap, fill and floor;
  - the decode check;
  - the three word forms;
  - the compiled heal;
  - both held lines;
  - both held-word checks;
  - the ceiling's words;
  - the react value;
  - the declaration's validate;
  - the bound;
  - the act's ceiling.

  Two survived the first round, the floor (a holder above a lowered maximum) and `heal_to` written alone above the line. Each got its test.

## Hard conditions on the order (review m1, m2)

These must hold before **session takes this rulebook**:

1. **Resolution reads what is declared, and refuses what it cannot answer.** It reads `CastAffects` creature types and sight, a cast heal's `Ceiling`, and a status heal step by `Heal.Regains`. It refuses a `perceives_caster: hearing` it cannot answer, rather than treating the sense as met, until it reads the encounter's `HearsVoiceOf` ([rpg-toolkit#3303](https://github.com/KirkDiggler/rpg-toolkit/pull/3303)).
2. **`Obey` carries "turned"**, and **the reaction offers ask `react`**. Today a `turned` holder's compelled turn errors in `Obey` on the unknown word. Session accepts a thing's giving of a rulebook id as it is, so an item could give `turned` the day session takes this rulebook.
