# Run — 2026-12-05 — the sheet seam tells the statuses a member holds

Slice [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561) of story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), the session fill.

## Shipped

- `readFacts` sets `SheetFacts.Statuses` for a character and a monster: the ids of the held conditions whose origin ref is `site:statuses:<id>`, each once, in id order — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- `statusIDOf` reads a status ref back, beside `statusSourceRef`; both use the same two constants — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- Pins: dnd5e v0.275.0, encounter v0.313.0, resolution v0.98.1 (mind/behavior v0.30.0 follows) — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Decided

- One load serves a monster's hold and its statuses (`monsterHeldReads`), and a record with no condition is answered without a load; `monsterCannotMove` and `characterSheetReads` stay as wrappers so callers and tests do not move — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- `actions.StatusGiving.Again` is classified mechanical in the selector projection test, omitted when empty: the other lane's decision, taken here because this is the first PR to pin dnd5e v0.275.0. No production change: the projection copies `Effect` whole, and `Again` is `omitempty` with `ignored` as its zero, so no declaration-id golden moves — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- `encounter.MonsterView.Statuses` gets an omission line in the convert completeness test, with no host-facing field in this slice (the lead's ruling) — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Found

- A status given to a creature stores two conditions with the same origin (a coordinator and a recipient), so the read dedupes by id; without it every status is listed twice — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).
- A status that holds nothing stores no condition and is never listed; status ids are per site, so a status carried in from another site by a thing matches a row using the same id — [rpg-project#1561](https://github.com/KirkDiggler/rpg-project/issues/1561).

## Mistaken

- none observed
