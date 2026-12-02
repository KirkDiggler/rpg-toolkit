# Run — 2026-12-03 — A thing is given, carried S1 an authored item that is only carried

Slice [rpg-project#1450](https://github.com/KirkDiggler/rpg-project/issues/1450) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`e4ea9781`](https://github.com/KirkDiggler/rpg-toolkit/commit/e4ea9781).

## Shipped

- An item with no slot, no grant and no pool is valid and compiles; `character.AddItem` takes it and the sheet saves, loads, finds and removes it; `(*Character).CarriesItem` asks the sheet by definition ref; equipping it is refused as carried, not worn — [rpg-project#1450](https://github.com/KirkDiggler/rpg-project/issues/1450).

## Decided

- Carried is the three absences together, with no new field, so no saved form changes — [issue brief](https://github.com/KirkDiggler/rpg-project/issues/1450).
- `CarriesItem` matches the definition ref, not the item id, because an id names one instance (a key taken from two bodies has two ids) and the ref is shared by every copy — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1450#issuecomment-7356471297).
- `slot` and `lets` stay published as required words, because they are still required of a worn item and the table has no word for required together — [failing-tests comment](https://github.com/KirkDiggler/rpg-project/issues/1450#issuecomment-7356537130).
- `CarriesItem` takes an input and returns an output type, as `GrantedAbility` does, because every function carries both — [issue brief](https://github.com/KirkDiggler/rpg-project/issues/1450).

## Found

- A block with only `name` now compiles while the words table publishes `slot` and `lets` as required: the table is true of a worn item only — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1450#issuecomment-7356471297).
- One existing test asserted the old refusal sentence of a `lets` with no slot (`TestCompileIsByteForByteWhatItWasBeforeTheTable`, case "no slot"); every other test passed unedited — [failing-tests comment](https://github.com/KirkDiggler/rpg-project/issues/1450#issuecomment-7356537130).

## Mistaken

- none observed — [rpg-project#1450](https://github.com/KirkDiggler/rpg-project/issues/1450).
