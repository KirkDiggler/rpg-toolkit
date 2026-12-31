# Run — 2026-12-31 — A gated effect makes its check

[rpg-project#2025](https://github.com/KirkDiggler/rpg-project/issues/2025), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. The pin moves to `rulebooks/dnd5e` v0.337.15, the newest tag; v0.337.14 carries the check gate (rpg-toolkit#3204).

## Shipped

- **The guard.** `newEffect` asks `EffectProfile.Parts()` and refuses with `ErrBadAction`, by name, any part it does not read (`readsEffectParts`). A test whose kind it does not read is refused too. This replaces the hand-listed "supported body" as the first refusal.
- **The check.** `effect_check.go` throws the gate's check once on the courier's test road (`throwTest`).
  - The user's sheet gives the skill modifier.
  - The die is named as the check door names it (`checkApproachSource`).
  - The user's statuses hear the check event.
  - A pass lands the status or the heal. A fail lands nothing, and the price is spent either way.
- **Watchers.**
  - Who: every other participant hostile to the user that sees the user, read from the lent world in preflight.
  - Refusal: an unknown stance or sight refuses the use before the charge.
  - DC: each watcher's sheet's passive Perception, shifted by `noticeDimmed`.
  - Verdict: a watcher is beaten when the total meets its DC.
- **Preflight refusals:** a passive score other than Perception, and a check against watchers with no world.
- **`ActivationOutcome.Check`** (`CheckMade`, `CheckVerdict`).
- **Pin bump fallout:** three fixtures meant a one-handed weapon. Since rpg-toolkit#3206, an empty other hand makes a versatile weapon two-handed, so the fixtures now hold one-handed weapons. No assertion changed.

## Decided

- **The line with #2026:** the pause and resume are #2026. An offer nobody answers is passed over and told (`Output.Passed`).
- **Passive Perception is the sheet's own.** The sheet already reads its statuses (zero when one takes noticing away). A second read of the courier's statuses was an equivalent mutant, so it was removed.
- **Dimming is per watcher, from the places the user stands in.** This is the sneak's notice context.

## Found

- **Heavy armour's Stealth disadvantage needs a rulebook primitive.** `skill` is not a status `when` word, and nothing reads `armor.StealthDisadvantage` into a roll mode. Resolution would have to know what Stealth is to do it. It waits on rpg-project#2043 (the sheet says what worn gear imposes on a check). Today's behaviour is pinned by `TestHideInPlateRollsAPlainD20WaitingOnWhatWornGearImposes`: Hide in plate rolls one plain d20. When #2043 lands, that one test flips. A disadvantage on the hider flips it now, as checked with exhaustion 1. The gate's skill is not put on the check event as a fact, because nothing reads it yet.
- **The encounter's sight treats every standing place as a veil** unless the host's `Sight` also answers `Veils`. A host must say that thin smoke takes no sight, or a hider in thin smoke has no watchers at all.
- **A watcher who is down is not yet excluded by an hp test.** Sight decides. Not built; named.

## Mutants

Killed:
- verdict `>=` → `>`;
- Passed from one watcher only;
- an ally counted as a watcher;
- a watcher who cannot see counted;
- an unknown part allowed;
- the dimming shift dropped;
- the check dropped from a heal's outcome;
- an unknown stance guessed;
- a non-Perception passive read;
- the gate skipped on a status body.

## Mistaken

- None this run.
