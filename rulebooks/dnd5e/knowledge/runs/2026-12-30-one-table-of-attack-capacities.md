# Run — 2026-12-30 — One table of attack capacities

This run is slice [rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). It starts from `rpg-toolkit` `main` at [`64b12258e`](https://github.com/KirkDiggler/rpg-toolkit/commit/64b12258e) and touches the `rulebooks/dnd5e` module only.

## Shipped

- `attackCapacities` (`character/attack_capacity_rows.go`) has one entry per granted attack capacity. Each entry holds the capacity's existing trio: its static check, its price and its assembly. The three entries are Martial Arts, the off-hand attack and the bonus melee attack. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- `Character.AttackCapacityRows()` answers every row the character can make now, in table order. A row needs the capacity banked and the static check passing. Each row is `{Capacity, Definition}`, and the definition's Cost is the price. There are no rows (empty, never nil) when nothing qualifies, and a nil character is refused. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- Seven tests cover the table. Each row equals its trio's output. A frenzied two-weapon fighter gets two rows in table order. A capacity that is banked but cannot be made gives no row. Every action-banked capacity has an entry except attack and flurry strike. 9 of 9 mutants were killed. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))

## Decided

- **The trios stay, as the entries' functions.** Session is their only caller outside `character`, and their own tests hold them. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2058#issuecomment-8247508086))
- **Every row is shown, not the first one.** Session today shows Martial Arts *or else* the off-hand attack. One Attack action banks only one of the two (`CostOfAttack`), so a real turn never holds both, and showing every row hides nothing that used to be shown. ([rests-on](https://github.com/KirkDiggler/rpg-project/issues/2058#issuecomment-8247508086))

## Found

- **Session measured with its branches replaced by the table.** This was a throwaway, not committed. I took the session integration branch (rpg-toolkit#3211 at `2846cccab`), pointed it at this branch's dnd5e, and replaced its three per-capacity `if`s with one loop over `AttackCapacityRows`. Its 4,135 tests passed both before and after the swap, with no test changing. That includes the Martial Arts, off-hand and Berserker bonus-attack suites. Deleting the branches is session's own PR. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
- **Session's main branch does not build against dnd5e main.** It pins `v0.337.4`, and `next_level.go` reads `Requirements.EquipmentCategories`, which main no longer has. The integration branch is where session builds. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))

## Mistaken

- The first `TestNothingBankedHasNoRow` used `Empty`, which nil also passes, so returning nil instead of an empty slice survived. The test now also requires the rows to be non-nil, which the doc promises. ([rpg-project#2058](https://github.com/KirkDiggler/rpg-project/issues/2058))
