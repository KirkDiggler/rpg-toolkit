# Run — 2026-12-03 — a running encounter lists what its lines require a member to have

Slice [rpg-project#1465](https://github.com/KirkDiggler/rpg-project/issues/1465) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`e9a23a12`](https://github.com/KirkDiggler/rpg-toolkit/commit/e9a23a12).

One line per entry.

## Shipped

- `(*Encounter).HasRequirements() []HasRequirement` lists the distinct `has` requirements of every line the encounter carries (roster, reserve, cell props, placed props), sorted by key, an item or a sum each — [rpg-project#1465](https://github.com/KirkDiggler/rpg-project/issues/1465).
- The list is built in one place, `encounter.HasRequirementsIn`, which `(*dungeonspec.Compiled).HasRequirements()` now calls too, so the compiled site and a running encounter cannot disagree — [facts](https://github.com/KirkDiggler/rpg-project/issues/1465#issuecomment-7362619809).

## Decided

- `dungeonspec.HasRequirement` is an alias of `encounter.HasRequirement`, because the encounter cannot import `dungeonspec` and one assertion must compare the two lists — [facts](https://github.com/KirkDiggler/rpg-project/issues/1465#issuecomment-7362619809).
- The list is read from the live roster and reserve, not the site, because a join adds lines after launch and an exit takes them away; it is worked out on the first call, kept, and dropped at `Join`, an arrival from reserve and `Exit` — [facts](https://github.com/KirkDiggler/rpg-project/issues/1465#issuecomment-7362619809).
- The keep is not saved, so the saved form does not change — [facts](https://github.com/KirkDiggler/rpg-project/issues/1465#issuecomment-7362619809).

## Found

- A line can be added to a run after launch (`Join`, an arrival from reserve), so a list taken from the compiled site at launch would be short — [facts](https://github.com/KirkDiggler/rpg-project/issues/1465#issuecomment-7362619809).

## Mistaken

- none observed
