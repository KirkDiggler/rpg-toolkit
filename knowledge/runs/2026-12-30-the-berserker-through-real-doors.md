# Run — 2026-12-30 — The Berserker through resolution's real doors

Base: `main` at `d4fc2485`.

Issue [rpg-project#2016](https://github.com/KirkDiggler/rpg-project/issues/2016), PR [#3225](https://github.com/KirkDiggler/rpg-toolkit/pull/3225), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949).

## Shipped

- `berserker_doors_test.go` covers a level-3 Berserker created by a player's methods (a draft, then Advance to 2 and 3). It runs her through Resolve and the cost door, Boundary, Strike, ShortRest, LongRest and Depart, using the rulebook's own Frenzy and frenzied (rulebooks/dnd5e v0.337.20) — [issue](https://github.com/KirkDiggler/rpg-project/issues/2016).
- A departure now tells what its statuses gave and what its sheets refused: `DepartOutput.Given` and `DepartOutput.Refused`, held by the told-once witness — [issue](https://github.com/KirkDiggler/rpg-project/issues/2016).
- `RefusedStep.Name`: a refused step names its status by the held copy's title, on `Output.Refused`, both rests and the departure — [issue](https://github.com/KirkDiggler/rpg-project/issues/2017#issuecomment-8246979379).
- The three #3223 closure Minors — [comment](https://github.com/KirkDiggler/rpg-project/issues/2039):
  - a paused check's `CheckOutput.Given` is pinned;
  - `Input.validatePayer` holds every machine that charges to "the one who acts pays", and a machine with no one who acts is sent no payment;
  - `caster()` is off the eight scenes that cast nothing.

## Decided

- The long rest's row pins today's 0 → 1 as waiting on [rpg-project#2048](https://github.com/KirkDiggler/rpg-project/issues/2048). The rest takes away a level of exhaustion before frenzied ends and gives one.
- The pin stays at v0.337.20, which still has `become`. Whichever resolution PR first pins past it drops the `become` row in `kinds_placed_test.go`.

## Found

- A paused check's givings were unpinned: dropping the fill in `statusCheckPose` survived. `TestAPausedCheckTellsWhatItGaveBeforeThePause` now kills that mutant.
- Making the payer check general showed `TestMalformedDamageIsRefusedBeforeThePriceIsCharged` passing for the wrong reason: a bare contest with a cost was refused as payer-less (also `ErrBadAction`). It now names its actor and pins its reason (`not-dice`).
- A movement step and standing up take no payment: session sends a step no cost (a reaction during it is charged as it is taken), and nothing prices standing up. So they are not acting machines.

- A departure gave frenzied's exhaustion and told it nowhere: `DepartOutput` had no `Given` field and was not witnessed. A departure step a sheet refused was dropped the same way. Both fixes are generic; nothing in them names frenzy.
- frenzied's ending is told as the id `members_empty`, with no description or detail beside it, and session passes the id straight through. The words a player reads have no writer today; that is a session/client line.
- A turn-start grant banks into the economy the host seeds for that turn (`BoundaryInput.CombatTurns`). Without that seed, the next turn's cost door reseeds the economy and the bank is lost.
- Paying the bonus melee attack spends the bonus action with it. A second attempt in the same turn is therefore refused on the bonus action first, so the door's words never name the spent bank.

## Mistaken

- None observed.
