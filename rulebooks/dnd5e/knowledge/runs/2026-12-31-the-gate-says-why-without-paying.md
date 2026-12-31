# Run — 2026-12-31 — the gate says why a price cannot be paid, without paying

Two voices said why a price cannot be paid: the gate, when a write is refused, and session, which re-walks the price in its own words when an action is offered ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082), [the rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2082#issuecomment-8253618247)).

This run is part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), starts from `main` at [`33a31f60f`](https://github.com/KirkDiggler/rpg-toolkit/commit/33a31f60f), and touches the `rulebooks/dnd5e` module only.

## Shipped

- **`combat.Shortfall(ledger, profile) (Short, bool, error)`.** It is the gate's check asked without paying. `Short` carries:
  - `Kind`: turn, slot, capacity, pool or requirement;
  - `Which`, `Owed` and `Left`;
  - `Words`;
  - `SaidAsKey`.

  `Pay` and `CanPay` both go through it. `Pay`'s refusal has the same words, under a code by kind. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
- **Requirements in words.** "no Attack action taken yet" and "2 attacks needed, 1 so far" replace "attack_action_taken: 1 needed, 0 present". ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
- **A sweep over 211 prices the rulebook builds:**
  - every class at 1 and 3: its `CostOf*`, features, combat abilities and options;
  - every spell's cast.

  Each entry is short in turn (254 entries), and each must give the same answer from `Shortfall`, `Pay` and `CanPay`, with nothing moved. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))

## Decided

- **The first short entry, not all of them.** Session shows one reason, and so does `Pay`. "All" has no reader. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
- **(Short, bool, error), not a nil pointer.** The module's lint refuses a nil value with a nil error (`nilnil`). The error is for a price that cannot be asked about at all: a nil ledger, or an invalid profile. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
- **A pool is said by its key, marked `SaidAsKey`; coin too.** The noun is the pool lane's. `resources.DisplayName` exists, and session reads it today; whether a pool's title comes from it is that lane's call. ([rpg-project#2079](https://github.com/KirkDiggler/rpg-project/issues/2079))

## Found

- **The gate's order was random.** It ranged over Go maps, so a price short of two slots or two pools named either one. It is fixed now: slots in a turn's order, then each map by key, which is session's own order in combat. **Corrected:** out of combat it is not: session has no turn step, and the gate answers `ShortTurn` first (one session test moves at the switch, `TestCapacityShortfallShowsTheFirstKeyInStableOrder`). ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
- **No rulebook price requires anything through the gate yet.** Flurry of Blows reads the Attack action's record in its own press (`canPress`), with its own words. When Flurry's press is priced with `Requires`, the gate's words "no Attack action taken yet" meet Flurry's own "Flurry of Blows comes right after you take the Attack action this turn": one of them has to be the voice. ([rpg-project#2060](https://github.com/KirkDiggler/rpg-project/issues/2060))
- **Not reached by the sweep:** monster stat-block prices, and named abilities a thing gives (Second Wind from an item). Neither has a registry to walk. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))

## Mistaken

- **The first shape returned `(*Short, error)`, nil when payable.** The module's lint refuses that (`nilnil`), and the shape became `(Short, bool, error)`. ([rpg-project#2082](https://github.com/KirkDiggler/rpg-project/issues/2082))
