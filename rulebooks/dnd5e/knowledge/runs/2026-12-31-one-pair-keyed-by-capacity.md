# Run — 2026-12-31 — One price and assembly keyed by capacity

This run is the second half of slice [rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), reshaped by [the slice's newest comment](https://github.com/KirkDiggler/rpg-project/issues/2058#issuecomment-8247416974). It starts from `rpg-toolkit` `main` at [`b18372023`](https://github.com/KirkDiggler/rpg-toolkit/commit/b18372023), where the table ([rpg-toolkit#3230](https://github.com/KirkDiggler/rpg-toolkit/pull/3230)) is merged, and touches the `rulebooks/dnd5e` module only.

## Shipped

- **Each table entry is data:** the capacity; what it spends beside itself (the bonus action for all three); its static check with its refusal words; and its swing. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- **One generic pair keyed by capacity.**
  - `CostOfCapacityAttack(c, capacity)` returns one of the capacity plus what the entry spends beside it.
  - `AssembleCapacityAttack(c, &AssembleCapacityAttackInput{Capacity, Cost})` assembles the swing, names the capacity on the attack, and validates.
  - A capacity with no entry is refused by name. A sheet that cannot make the attack is refused in the entry's words.
  - `AttackCapacityRows` is built on the pair.

  ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- **`AttackProfile.Capacity`** (`json:"capacity,omitempty"`) names the capacity an attack spends, as one fact for every capacity attack. `Validate` refuses a profile whose `IsOffHandAttack` contradicts a set `Capacity`. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- **The six named doors** (`CostOf`/`Assemble` for Martial Arts, off-hand and bonus melee) are deprecated one-line wrappers over the pair. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- **Tests:** the price per entry; the assembly per entry equals its swing plus the field; every row names its capacity; refusals for a missing entry, a sheet that cannot, and nil; the wrappers equal the pair; and the field's JSON and its agreement with the off-hand flag. 12 of 12 mutants were killed. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))

## Decided

- **The named doors stay as deprecated wrappers.** Session and resolution (Frenzy, [rpg-toolkit#3225](https://github.com/KirkDiggler/rpg-toolkit/pull/3225)) call them, and both are nested modules that pin this one. Removing them would break their next bump. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2058#issuecomment-8248232678))
- **`IsOffHandAttack` stays beside `Capacity`.** Resolution reads it, and the off-hand damage-modifier rule depends on it. Folding the flag into the field means resolution changing its read. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2058#issuecomment-8248232678))
- **The Martial Arts bonus attack now validates its assembly**, as the other two always did. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))

## Found

- **Measured against the nested modules, as a throwaway with replace:**
  - resolution on `main`: 1,987 tests pass at base and at head, and 4 fail identically at both (the Hide suite, whose pin lags [rpg-toolkit#3227](https://github.com/KirkDiggler/rpg-toolkit/pull/3227));
  - session's integration branch (rpg-toolkit#3211 at `f1a1c3970`): 4,138 pass against dnd5e main. At head, one fails: `TestSelectorProjectionClassifiesEveryDefinitionField`, which asks for `actions.AttackProfile.Capacity` to be classified. That is a tripwire, and one line in session at its bump.

  ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- **Not built:**
  - the flurry-strike entry ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060));
  - a status facet reading `Capacity`, which Open Hand Technique's `when` would use;
  - the "after the Attack action" refusal for a flurry.

  ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))

## Mistaken

- **I started this on the merged branch.** #3230 squash-merged while I worked, and I found out only when a probe worktree from `origin/main` showed it. The diff moved to a fresh branch from `main`, and nothing was lost. Looking at `origin/main` before writing would have shown it. ([rpg-toolkit#3230](https://github.com/KirkDiggler/rpg-toolkit/pull/3230))
