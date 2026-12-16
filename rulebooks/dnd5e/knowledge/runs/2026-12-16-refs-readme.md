# Run — 2026-12-16 — refs as built S1, PR B: the refs README

Slice [rpg-project#1834](https://github.com/KirkDiggler/rpg-project/issues/1834) of story [rpg-project#1833](https://github.com/KirkDiggler/rpg-project/issues/1833). Base: `rpg-toolkit` `docs/refs-as-built` at [`8cac31a2`](https://github.com/KirkDiggler/rpg-toolkit/commit/8cac31a2), which carries the drawings this README embeds.

## Shipped

- `rulebooks/dnd5e/refs/README.md`: what a ref is, every type the package mints with three accessors of each, the types four other packages spell, the two modules a name carries, how a namespace is written, and a link to the table of seats that carry a name — [rpg-toolkit#__PRB__](https://github.com/KirkDiggler/rpg-toolkit/pull/__PRB__).
- One line on the architecture page's further reading that points at the README — [the page](../../../../docs/architecture/components/refs.md#further-reading).

## Decided

- The README links to the page's table of authored seats instead of repeating it · options: repeat the table, link it · because: a table kept in two places drifts in one of them — [the slice](https://github.com/KirkDiggler/rpg-project/issues/1834).
- The table's last column names three accessors of each namespace rather than a prose purpose · options: a purpose in words, the code's own names · because: the names are what a search proves — [the README](../../refs/README.md).
- The modules section names `dnd5e` and `site` only: they are the two the rulebook's code spells; what `core` mints under its own module is not read in this slice — [the README](../../refs/README.md#the-modules-a-name-carries).

## Found

- Nothing beyond PR A's findings; each is linked from the README — [rpg-toolkit#3072](https://github.com/KirkDiggler/rpg-toolkit/issues/3072).

## Mistaken

- none observed
