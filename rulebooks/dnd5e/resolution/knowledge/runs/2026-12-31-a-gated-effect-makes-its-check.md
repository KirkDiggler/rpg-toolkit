# Run — 2026-12-31 — A gated effect makes its check

[rpg-project#2025](https://github.com/KirkDiggler/rpg-project/issues/2025), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e/resolution`. The pin moves to `rulebooks/dnd5e` v0.337.19 (the worn-gear answer, rpg-toolkit#3213, and the gate's arm and `Of` words, rpg-toolkit#3217); v0.337.14 carries the check gate (rpg-toolkit#3204).

## Shipped

- **The guard.** `newEffect` asks `EffectProfile.Parts()` and refuses with `ErrBadAction`, by name, any part it does not read (`readsEffectParts`). A test whose kind it does not read is refused too. This replaces the hand-listed "supported body" as the first refusal.
- **The check.** `effect_check.go` throws the gate's check once on the courier's test road (`throwTest`).
  - The user's sheet gives the skill modifier.
  - The die is named as the check door names it (`checkApproachSource`).
  - The user's statuses hear the check event.
  - A pass lands the status or the heal. A fail lands nothing, and the price is spent either way.
- **Watchers.**
  - Who: every other participant not on the user's side that sees the user, read from the lent world in preflight (`watchersOf`). The review round widened it from the hostile only, by the operator's ruling (rpg-project#2051, item 1).
  - Refusal: an unknown side or sight refuses the use before the charge.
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

- **Heavy armour's Stealth disadvantage needed a rulebook primitive.** `skill` is not a status `when` word, and nothing read `armor.StealthDisadvantage` into a roll mode. The sheet now answers it (`CheckImposed`, rpg-project#2043), and review round 1 joins it at both doors. The gate's skill is not put on the check event as a fact, because nothing reads it.
- **The encounter's sight treats every standing place as a veil** unless the host's `Sight` also answers `Veils`. A host must say that thin smoke takes no sight, or a hider in thin smoke has no watchers at all. Filed as rpg-project#2050 (encounter and session).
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

## Review round 1 (review 6570225109)

Taken in this round, all but the Important's arm switch, which waits on the rulebook naming a gate's arm and its `Of` words (rpg-project#2049):
- **Worn gear, at both doors** (rulebooks/dnd5e v0.337.17). `checkSheet` gains `CheckImposed`. The plain check door joins it beside the situation's disadvantage, building the check from the route; the gate's road joins it before the throw. The waiting test flipped: `TestHideInPlateIsAtDisadvantageNamingTheArmour` (two d20s, the lower kept, the plate named; a fail gives no hidden), and `TestAdvantageOnTheCheckCancelsThePlate`.
- **The route pick under the gear.** At an equal margin, a route the gear hinders ranks below one it does not: plate picks Acrobatics over Stealth (`TestAnEqualRouteFreeOfTheArmourIsPicked`). Ties otherwise stay in authored order.
- **Watchers (operator ruling, item 1).** Everyone not on the hider's side who sees it, a neutral guard included (`TestANeutralWhoSeesTheUserIsAWatcher`). Item 2 (seen plainly, no roll gets past) waits on the plain-versus-dimmed sight answer and rpg-project#2050.
- **Minor 1.** The dimmed-disadvantage branch on the gate is deleted: a watcher's passive notice is a DC shift, never the hider's roll.
- **Minor 2.** A real monster watcher (a wolf, passive 13: 12 loses, 13 wins) and a monster hider (its stat block's Stealth) are pinned.
- **Minor 3.** Pinned: a status's auto fail on both arms; watchers for a gated heal; the test's DC as the highest watcher's (a second offer is put while it is not beaten). The watcher sort was redundant, because the cast's order is sorted at attach (R4); it is removed rather than pinned.
- **Minor 4.** The old activation path asks the effect's parts and refuses any part but a status by name (`activationReadsParts`), at preflight and at the giving. No producer carries a test there, so its pin is the function's own test.
- **Minor 5.** The veil gap is rpg-project#2050 (encounter and session).

Mutants killed: the gear dropped at the gate and at the plain door; the tie rule dropped; a monster watcher's passive zeroed; the monster hider's sheet skipped; allies counted; auto fail ignored on the watchers arm and on the DC arm; watchers skipped for a heal; the highest DC dropped from the test.

### The arm switch (rulebooks/dnd5e v0.337.19)

- **The arm.** Preflight reads `CheckAgainst.Arm()` and switches on it: DC, passive scores, and a default that refuses by name before the charge. An arm that cannot be read (against nothing, or both) is refused in the rulebook's words. The check's verdicts switch on the same arm.
- **The word.** `watchersOf` takes the `Of` word and switches on it: watchers, and a default that refuses by name.
- **Pins.** The rulebook's validation refuses every gate built in Go that holds nothing valid, before the runner sees it (`TestAGateTheRulebookRefusesIsRefusedBeforeTheCharge`: nothing charged). The runner's own switches are therefore pinned directly, without a rulebook edit (`TestTheRunnerSwitchesOnTheArmAndTheWordAndRefusesTheRest`).
- **Mutants killed:** a nil passive read as a DC; any `Of` read as watchers; the verdict switch dropped.
- **Open by the review:** `EffectTest` names no arm until its second kind, and `CheckGate` and `PassiveScore` have no field guard; both are recorded on rpg-project#2026.
- **Trap:** a test file named `*_arm_test.go` is silently excluded from the build, because Go reads `_arm` as a GOARCH suffix.

## Mistaken

- None this run.
