# Run — 2026-12-31 — Classes to level 3: a long rest ends what it ends, then recovers

Slice [rpg-project#2048](https://github.com/KirkDiggler/rpg-project/issues/2048) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), resolution's half. The rulebook half is [rpg-toolkit#3220](https://github.com/KirkDiggler/rpg-toolkit/pull/3220) (`rulebooks/dnd5e` v0.337.24). Base: `main` after [rpg-toolkit#3228](https://github.com/KirkDiggler/rpg-toolkit/pull/3228) (rpg-project#2036, the Martial Arts die) merged. Module `rulebooks/dnd5e/resolution` only.

## Shipped

- `LongRest` runs in this order:
  1. hears `long_rest` (the rest passing);
  2. hears `long_rest_finished`;
  3. recovers the sheet.

  Each hearing carries its consequences (link endings, `Ends` steps) before it returns.
- The pin moves to `rulebooks/dnd5e` v0.337.24.
- Three tests that the bump turns are rewritten:
  - #3225's waiting pin becomes `TestALongRestWhileFrenziedEndsAtNoExhaustion`, which goes from 0 → 1 to 0 → 0;
  - the base Hide on the activation path is now refused by name, since rpg-project#2027 (`TestTheBaseHideIsRefusedOnTheActivationPath`), and Dodge and Disengage keep their row.

- From #3220's review:
  - a plain long rest's drain is pinned through the real door (1 → 0, 2 → 1, 6 → 5). Nothing pinned it before, so a resolution that never heard the finish drained nothing with every test green. Dropping the finish's hearing now turns it red.
  - the base Hide's refusal pins that nothing is charged;
  - the rulebook's own "Cunning Action: Hide" makes the real check: a fail gives nothing and spends the bonus action, a pass gives `hidden`.

## Found

- **A maximum lowered "until a long rest"** (a Life Drain shape, max HP −5) used to wake its holder at 9 of 14. The sheet filled hit points before the status ended. Ends-first wakes her at 14 of 14.
- **Mutants**, each tried and restored:
  - the finish heard before the passing: killed;
  - the sheet recovering first: killed;
  - either hearing dropped: killed;
  - the sheet recovering between the two hearings: survives, and is equivalent. Nothing a rest ends today changes what the sheet's recovery reads differently between the two hearings.
- **The window:** a rulebook from v0.337.24 with an older resolution drains no exhaustion on a long rest.
