# Run — 2026-12-31 — Classes to level 3: a long rest ends what it ends, then recovers

Slice [rpg-project#2048](https://github.com/KirkDiggler/rpg-project/issues/2048) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), resolution's half. The rulebook half is [rpg-toolkit#3220](https://github.com/KirkDiggler/rpg-toolkit/pull/3220) (`rulebooks/dnd5e` v0.337.24). Base: `main` after [rpg-toolkit#3228](https://github.com/KirkDiggler/rpg-toolkit/pull/3228) (rpg-project#2036, the Martial Arts die) merged. Module `rulebooks/dnd5e/resolution` only.

## Shipped

- `LongRest` runs in this order:
  1. hears `long_rest` (the rest passing);
  2. hears `long_rest_finished`;
  3. recovers the sheet.

  Each hearing carries its consequences (link endings, `Ends` steps) before it returns.
- The pin moves to `rulebooks/dnd5e` v0.337.26, which also carries the described base Hide ([rpg-toolkit#3227](https://github.com/KirkDiggler/rpg-toolkit/pull/3227)).
- Three tests that the bump turns are rewritten:
  - #3225's waiting pin becomes `TestALongRestWhileFrenziedEndsAtNoExhaustion`, which goes from 0 → 1 to 0 → 0;
  - the base Hide on the activation path is now refused by name, since rpg-project#2027 (`TestTheBaseHideIsRefusedOnTheActivationPath`), and Dodge and Disengage keep their row.

- From #3220's review:
  - a plain long rest's drain is pinned through the real door (1 → 0, 2 → 1, 6 → 5). Nothing pinned it before, so a resolution that never heard the finish drained nothing with every test green. Dropping the finish's hearing now turns it red.
  - the base Hide's refusal pins that nothing is charged;
  - the rulebook's own "Cunning Action: Hide" makes the real check: a fail gives nothing and spends the bonus action, a pass gives `hidden`;
  - the base Hide as the sheet describes it makes the same check, paid with the action (`TestTheDescribedBaseHideMakesTheRealCheck`).
- With this pin, session's Activate refuses a base Hide where it used to give it unchecked, until session takes this resolution together with rulebook v0.337.26; then its described branch makes the check.

## Found

- **A maximum lowered until its holder finishes a long rest** (Life Drain's shape, max HP −5, ending on `long_rest_finished`) used to wake its holder at 9 of 14. The sheet filled hit points before the status ended. Ends-first wakes her at 14 of 14.
- **The rest leaves the fight first** (found by review). `Character.LongRest` clears the action economy, and on main the `long_rest` hearing ran after it. With the hearings moved first, a grant heard by a rester still holding an economy banked into it, and the clear wiped it: never refused, never told. The rest now calls `ExitCombat` before both hearings, so each hearing reads the sheet a rest reads. `ExitCombat` ends and gives nothing itself. Pinned by a rester from a fight whose grant is refused and told (red at `d455145e8`).
- **A short rest never leaves the fight**, on main and here: `Character.ShortRest` keeps the economy, so a grant heard at a short rest taken with one banks into it. This PR leaves it alone; it is reported as its own finding.
- **Mutants**, each tried and restored:
  - the finish heard before the passing: killed;
  - the sheet recovering first: killed;
  - either hearing dropped: killed;
  - the sheet recovering between the two hearings: killed, by drained ending on `long_rest_finished` (it wakes at 9 of 14). The first draft called this mutant equivalent, which was wrong: statuses are data, and a world can author one that ends on the finish and lowers the maximum;
  - the fight not left before the hearings: killed.
- **The window:** a rulebook from v0.337.24 with an older resolution drains no exhaustion on a long rest.
