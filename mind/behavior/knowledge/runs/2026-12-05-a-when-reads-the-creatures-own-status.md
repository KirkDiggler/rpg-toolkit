# Run — 2026-12-05 — a when reads the creature's own status

Slice [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the `mind/behavior` PR.

## Shipped

- `When.Status string` (`status`) and `Facts.Statuses []string`; `When.holds` is true when the creature's own `Statuses` hold the word; `conditions()` counts it, so it is one condition per entry — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- `StatusSuite` in `status_test.go` and a README example — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Decided

- A `When` names exactly one condition, so `status` is one more single word, as `hit_points` is, and "and" is the list: an entry list is every entry must hold — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- `status` is added to the sentence that lists the words a `When` may name, and the one pinned copy of it (`table_test.go`, "no condition") is edited with it: the list is the dialect's words and a new word rightly changes it (lead's ruling) — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- The status is a string the caller spells (an id or a ref), compared whole: this module names no status and invents none — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Found

- A status given to a creature does not show in its `ConditionSet` under `site:statuses:<id>`: it is stored as a linked-effects condition whose ref is the same for every status, its source is `["recipient","status:<session>:<id>:<member>"]`, and `site:statuses:<id>` is only its origin; a status that holds nothing stores no condition — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1561#issuecomment-7423672273).
- No digest or golden moved: `Status` and `Statuses` are omitted or unmarshalled as zero for every existing table — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Mistaken

- none observed
