# Run — 2026-12-16 — refs as built S1, PR B: the refs README

Slice [rpg-project#1834](https://github.com/KirkDiggler/rpg-project/issues/1834) of story [rpg-project#1833](https://github.com/KirkDiggler/rpg-project/issues/1833). Base: `rpg-toolkit` `docs/refs-as-built` at [`9f95ea1a`](https://github.com/KirkDiggler/rpg-toolkit/commit/9f95ea1a), which carries the drawings this README embeds; the head is stacked on `6559b325` by a merge.

## Shipped

- `rulebooks/dnd5e/refs/README.md`: what a ref is, every type the package mints with accessors of each, the types other packages spell, the modules a name carries, how a namespace is written, and a link to the table of seats that carry a name — [rpg-toolkit#3076](https://github.com/KirkDiggler/rpg-toolkit/pull/3076).
- One line on the architecture page's further reading that points at the README — [the page](../../../../docs/architecture/components/refs.md#further-reading).

## Decided

- The review round's findings, each written to the code: the opening sentence claims the catalog names only; the singleton sentence names `BlessingOfTheTrickster`; `TypeMonsterActions` sits beside its namespace, not in `module.go`; the alt texts are the drawings' claims — [the review](https://github.com/KirkDiggler/rpg-toolkit/pull/3076#pullrequestreview-6399426731).
- No count of accessors in the table, and no count of packages or places in the prose: nothing checks them and each moves with content; the table names accessors instead · the operator, 16 December 2026 · [the operator's word](https://github.com/KirkDiggler/rpg-project/issues/1834#issuecomment-7818447611).
- The README links to the page's table of authored seats instead of repeating it · options: repeat the table, link it · because: a table kept in two places drifts in one of them — [the slice](https://github.com/KirkDiggler/rpg-project/issues/1834).
- The table's last column names accessors of each namespace rather than a prose purpose · options: a purpose in words, the code's own names · because: the names are what a search proves — [the README](../../refs/README.md).
- The modules section names the content modules, `dnd5e` and `site`, and the two that name a cause, `encounter` and `session`, and says no toolkit code mints a ref under `core`; the first cut named the first two only · [the README](../../refs/README.md#the-modules-a-name-carries); [the review](https://github.com/KirkDiggler/rpg-toolkit/pull/3076#pullrequestreview-6399426731).

## Found

- Nothing beyond PR A's findings; each is linked from the README — [rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072), [rpg-toolkit#3088](https://github.com/KirkDiggler/rpg-toolkit/issues/3088), [rpg-toolkit#3089](https://github.com/KirkDiggler/rpg-toolkit/issues/3089).

## Mistaken

- The README's table named `CalligrapherTools()`, which does not exist; the accessor is `CalligrapherSupplies()`. Every accessor the table names is checked against the namespace files before the review's closure — [the review](https://github.com/KirkDiggler/rpg-toolkit/pull/3076#pullrequestreview-6399426731).
