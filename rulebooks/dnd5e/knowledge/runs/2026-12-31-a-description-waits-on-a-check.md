# Run — 2026-12-31 — Classes to level 3 S42: a description's effect can wait on a check (the check gate)

Slice [rpg-project#2024](https://github.com/KirkDiggler/rpg-project/issues/2024) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), the first of ten (#2024–#2033) that make Hide a described ability. Base: `rpg-toolkit` `main` at [`1e539a6a0`](https://github.com/KirkDiggler/rpg-toolkit/commit/1e539a6a0).

## Shipped

- `actions.EffectTest{Check}` (a one-of; see Review round 1), `actions.CheckGate{Skill, Against}`, `CheckAgainst{DC | Passive}`, `PassiveScore{Skill, Of}`, `CheckOf` with `CheckOfWatchers`. These are carried as `EffectProfile.Test`.
- `Definition.Validate` refuses, each in its own words:
  - a gate with no skill or an unknown skill;
  - a gate against both a DC and a passive score, or against neither;
  - a DC below 1;
  - a passive score with no skill, an unknown skill, or an unknown `Of`.

  A gate on an effect that gives nothing is refused by the effect's own "exactly one thing" rule. A gate is allowed on either body.
- `EffectProfile.Clone` deep-copies the gate. `Definition.StatusOnUser` is unchanged: a gated `hidden` is still `hidden`.
- `CheckGate.Words`: "Stealth against the passive Perception of everyone watching", "Medicine against DC 10".
- `Describe` states the test as a fact, `BaseFacts.Test`, as a copy.
- `EffectProfile.Parts` lists the effect's parts (healing, status, test) by their JSON keys. A test fails when the type gains a field that is not a part.

## Decided

- **The check gate is the check's one spelling, beside the save's, not merged with it.**
  - `saves.SaveGate` is already the description-layer save (casts, attacks). The effect's save, when it comes, is that type.
  - A single test type is not built. A save's difficulty is one number per instance (`saves.DCSource`), while a check against watchers is met once per watcher, each with its own verdict. Folding `SaveGate` into a new type would touch every cast and attack in resolution; building one beside it would be a second spelling of the save.
  - `status.AskSave`/`AskRoll` are status steps, a different layer. Their check sibling, `AskCheck`, is named and not built.
  - The shared words are kept: the skill is `skills.Skill`, and a number DC follows the "at least 1" law of the save's static DC and the authored route.
- **"watchers" is only a word here.** Resolution decides who watches (#2025). The other "who" words the rules need are named, not built: the target, each creature in an area, and the giver of a held status.
- **The rulebook owns the list of an effect's parts** (the #2011 move). A runner must ask `Parts` and refuse what it does not read.

## Found

- **Two runners on main would ignore a gate:**
  - resolution's `newEffect` (resolution/effect.go), whose "supported body" test knows Healing and Status only. A gated status would become due unconditionally;
  - the activation path's `statusGive` (resolution/activate_status.go:236), which gives whatever `GivesStatus.StatusGiven()` returns.

  Neither can be closed from this module without refusing what #2025 needs (`NewAction` calls `Definition.Validate`, which must accept a gate). The guard #2025 adds is "ask `Parts`, refuse any part not read". Until then, no description carrying a gate may be handed out: #2027 merges only after #2025 and #2026.
- Session's selector projection copies `Effect` whole, so a gate joins the declaration id.
- Described abilities reach the player as prose only (session's `VerbActivate` → `proseInformation`). Rendering `BaseFacts.Test` is #2029's.
- Mutants, each tried and restored, all killed:
  - the gate's Clone aliasing the passive score;
  - the effect's Clone aliasing the gate;
  - skipping the gate's check on a status body;
  - skipping it on a heal body;
  - letting a negative DC through;
  - accepting any `Of`;
  - dropping the check from `Parts`;
  - `Describe` aliasing the gate.

## Review round 1

The first head was judged NOT MERGE-READY. The independent review found:

- **The window was closed by prose alone.** A Stealth gate at DC 30, run through `NewAction` → `Resolve`, landed its status with no roll and no error. `Parts()` protects every later part, but not this first one, because no runner asks it yet. Now `features.TestNoDescriptionTheRulebookHandsOutWaitsOnATestYet` sweeps every option, every described definition (for an owner of every class at level 3) and every status a feature or a combat ability gives, and refuses a test. Mutants giving a test to an option, a described definition, a feature's status and a combat ability's status are each killed.
- **Ruled: one slot, not a field.** On an effect, a check and a save mean one thing, with one "then", so the effect carries `Test *EffectTest`, a one-of. Its only built arm is `Check *CheckGate` (unchanged). The save arm is named, not built. The arm count refuses an empty test, and will refuse a second arm by the same rule. `Parts()` says `test`. The wire is `{"test":{"check":{...}}}`.
- **Decode kept no part safe.** `{"chek":…}` decoded as an ungated status. `EffectProfile` and `StatusGiving` now refuse unknown fields all the way down, with v1 name matching, so the Second Wind byte fixtures and every existing effect still decode.
- **The table missed heavy armour.** `armor.StealthDisadvantage` is read by nothing, and the check event carries only `ability`. Hide itself needs the `skill` fact (#2025), not only Jack of All Trades. The Medicine row was also wrong: a heal lands only on its user.

## Mistaken

- The first head named the sequencing law ("no description the rulebook hands out may carry a gate") only in a godoc, and nothing failed when it was broken. A law that guards a window between two modules needs a test in the module that can see every description.
