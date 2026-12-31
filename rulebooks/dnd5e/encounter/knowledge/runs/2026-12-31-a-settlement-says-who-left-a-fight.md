# Run — 2026-12-31 — Classes to level 3: a settlement says who left a fight

Slice [rpg-project#2074](https://github.com/KirkDiggler/rpg-project/issues/2074) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). The shape, with its reasons, is the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2074#issuecomment-8250827093). Module `rulebooks/dnd5e/encounter` only.

## Shipped

- **`SettlementOutput.LeftFights`** lists every member who left a fight that goes on, in order. Settlement reads it from the `transferred` beat to the world clock that `transfer` already writes. Every way of leaving goes through that one function: dropping out when down (participation), stepping out when opposed to nobody (a stance settle), and the host's `Transfer`.
- **`SettlementOutput.JoinedFights`** lists every member who joined a running fight, with the round it joined in and the round of its first turn. Settlement reads it from the `transferred` beat to the turn clock.
- **A fight that ends is not a leaving.** Its members are named on `FightsEnded`, as before.
- **A `transferred` beat that does not say what it must is refused** (`ErrInvalidData`). That covers a beat with no member, no clock, or an unknown clock.
- **Nothing told changes.** This change adds no beat, no audience and no saved field.

## Proof

- **Per observer, main against head:** a probe dumps `ToData` and every member's story for three scenes: a downed member leaving, out-and-in twice, and a dissolve. After the record entry ids (wall-clock ULIDs) are normalised, the dumps are byte-identical. Two runs of main differ in those ids alone.
- **Save and load:** a loaded encounter settles exactly what the live one does.
- **One test per door:**
  - participation (`TestADownedMemberLeavesAFightThatGoesOn`);
  - stance settle (a sub-test in `TestAThirdFactionStillHostileKeepsItsFight`);
  - straggler join (a sub-test in `TestAGuardWhoTurnedOnTheThugsJoinsThePartysFight`);
  - the host's `Transfer`, out and in twice;
  - a dissolve that is not a leaving;
  - the `FromSeq` bound;
  - refusals.
- **Consumers, with a replace onto this tree:** resolution at rpg-toolkit#3240's head and session's integration branch (rpg-toolkit#3211) are both green.
- **Mutants**, each tried and restored. All were killed:
  - leave and join swapped;
  - leaves dropped;
  - only the last leave kept;
  - only the last join kept;
  - the empty-member refusal removed;
  - an unknown clock skipped;
  - the first round wrong;
  - the round dropped;
  - the leave's seq dropped.

## Found

- **Leaving a fight that goes on announces no `combat_ended` for the leaver.** `CombatEnded` is "the fight Subject was in ending". Rage and Inspired end "when the fight ends", so a member who leaves a fight that goes on keeps them. Whether leaving a fight counts as the fight ending for that member is a rules question. It is filed as [rpg-project#2078](https://github.com/KirkDiggler/rpg-project/issues/2078).
- **Leaving the run from inside a fight** is told as `exited`, and that beat does not say a fight was left, so Settlement does not list it. A departing member's sheet leaves with them.
- **Resolution main fails against encounter main without this change** (`TestABrokenConcentrationClosesItsCastersArea`, an unsaid place). rpg-toolkit#3240 already carries the fixture fix.
- **No fight identity.** A leave belongs to the fight running at its seq, because one fight runs at a time.
