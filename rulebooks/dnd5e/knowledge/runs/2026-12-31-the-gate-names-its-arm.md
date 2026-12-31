# Run — 2026-12-31 — Classes to level 3 S58: the check gate names its arm and its Of words

Slice [rpg-project#2049](https://github.com/KirkDiggler/rpg-project/issues/2049) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), found by the review of rpg-toolkit#3214. Base: `rpg-toolkit` `main` at [`4919513cc`](https://github.com/KirkDiggler/rpg-toolkit/commit/4919513cc). Package `combat/actions` only.

## Shipped

- `actions.CheckArm` (`CheckArmDC`, `CheckArmPassive`), named by the field's JSON key, and `CheckAgainst.Arm() (CheckArm, error)`. It errors for no arm or more than one.
- `actions.CheckOfs()`: the closed, sorted list of `PassiveScore.Of` words, read from the words table that validation already uses.
- `CheckGate.validate` counts arms through `Arm`, so a third arm is refused beside the others by the same rule. Its texts are unchanged.

## Decided

- **The same pattern as `Parts`.** The type owns its enumeration, and a reflection test sets each field of `CheckAgainst` alone and expects its JSON key back. So a field added without an arm fails, and the closed list is pinned.
- **The `Of` list is the words table.** A word cannot validate without a player's words, so adding a word changes the table, and with it `CheckOfs()` and its pinned test line.
- **A passive score is a DC.** Meeting it beats it (rpg-project#2025). The old doc called it "one side of a contest", which would give a tie to the watcher, and the rulebook never ruled that.
- **Not widened.** `EffectTest`'s own one-of (one arm, Check) already counts its arms in `validate`. It has no consumer gap today, so no `Arm` for it here.

## Found

- Mutants, each tried and restored, all killed:
  - the passive arm not counted;
  - a negative DC not counted as the DC arm;
  - two arms read as the first;
  - the passive arm's key renamed;
  - an extra `Of` word;
  - the passive score's own validation dropped.
