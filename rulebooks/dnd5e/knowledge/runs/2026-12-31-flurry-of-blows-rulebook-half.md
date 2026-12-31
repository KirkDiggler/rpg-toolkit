# Run — 2026-12-31 — Flurry of Blows makes its strikes: the rulebook half

This run is the rulebook half of [rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060), part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `rpg-toolkit` `main` at [`80a7d5d10`](https://github.com/KirkDiggler/rpg-toolkit/commit/80a7d5d10) and touches the `rulebooks/dnd5e` module only. The rests-on comment is [on #2060](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8248789707).

## Shipped

- **A feature that is not in play refuses its press.** `features.NotInPlay` is the one list: Deflect Missiles, Flurry of Blows and Blessing of the Trickster. Each refuses `CanActivate` and `Activate` in player words ("… is not yet implemented, so using it spends nothing"). The sheet's road spends no ki, slot or reaction, and the menu row says it cannot be used. `TestEveryNotInPlayFeatureRefusesItsPress` holds every listed feature to it. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The Flurry press, behind the list:** 1 ki and the bonus action, banking two flurry strikes. It is refused before the Attack action this turn ("Flurry of Blows comes right after you take the Attack action this turn"). The bank is the turn's, pinned by `TestFlurryStrikesEndWithTheTurn`. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **The flurry strike is the fourth entry of the capacity table:** `CanMakeFlurryStrike`, `CostOfFlurryStrike` (one flurry strike, no slot) and `AssembleFlurryStrike` (the unarmed strike). ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **`Definition.SpentCapacity()`** reads which capacity an attack spends from its price. **`status.FacetSpends`** (the action-banked capacities, and `none`) is the fact's vocabulary, with words. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **From #3230's review:**
  - the table's doc now says a row is not a promise of payability;
  - "a capacity is one entry" is now scoped to capacities a status or a press banks;
  - the pin test ranges `capacity.Types()`.

  Also #3222's nit ("Nothing asks you to choose …"), and the marks test names session's reader of `nimble_escape`. ([rpg-toolkit#3230](https://github.com/KirkDiggler/rpg-toolkit/pull/3230))

## Decided

- **Read the cost's key, do not add a field.** The cost is what the gate charges, so a field beside it could only repeat it or contradict it. It is already on every capacity attack, whoever assembled it, and the existing rows stay byte-identical. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8248789707))
- **The Attack-action evidence is the banked Martial Arts bonus attack**, not `Requires: attack`. The attack capacity is 0 once the swings are spent, so a level-2 monk who has attacked would be refused. The shortfall against 2014 (a non-monk weapon, armour or a shield) is named in the code and in `docs/status.md`. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8248789707))
- **Flurry stays on the list in this PR.** Words, press and row flip together in a small rulebook PR after resolution's half makes the strikes. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060#issuecomment-8248789707))

## Found

- **Measured against the nested modules with replace, base main vs head:**
  - resolution on `main` gives the same results at both: 1,997 pass, and 9 `TestMartialArtsDieSuite` cases fail at both (its pin lags);
  - session's integration branch gives the same at both: 4,137 pass, and `TestAffordAbsentProseStaysAbsent` fails at both.

  No session or resolution test presses Flurry or Deflect through a door that changed. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **No reaction feature is in play now,** so the cannot-act test lost its reaction control (Deflect Missiles). It returns when Deflect leaves the list. ([toolkit#1992](https://github.com/KirkDiggler/rpg-toolkit/issues/1992))
- **Filed:** a monk with two light weapons is never offered the two-weapon attack ([rpg-project#2063](https://github.com/KirkDiggler/rpg-project/issues/2063)).

## Mistaken

- **I opened a reshape of #3230 (rpg-toolkit#3234) after it had merged.** The lead's "drop it" crossed with my push. It is closed unmerged, and its decision (field vs key) is made here instead. Checking `origin/main` and the lead's newest message before pushing would have shown it. ([rpg-toolkit#3234](https://github.com/KirkDiggler/rpg-toolkit/pull/3234))
