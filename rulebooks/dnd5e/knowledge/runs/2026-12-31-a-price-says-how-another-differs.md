# Run — 2026-12-31 — A price says how another differs

The rulebook half of [rpg-project#2011](https://github.com/KirkDiggler/rpg-project/issues/2011), part of [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Module `rulebooks/dnd5e`, package `combat`.

## Shipped

- `(*SpendProfile).Differs(other) string` returns empty when two prices are the same. Otherwise it says each part that differs, in the profile's field order:
  - Each part reads "<verb> <this one's> where the other <verb> <the other's>", for example "spends 1 bonus action where the other spends 1 action" or "costs 1 point of ki where the other costs nothing".
  - Parts are joined with "; ".
  - Entries within a part are joined with " and ", in a fixed order: slots as action, bonus action, reaction; capacity in the order of `CapacityTypes`; pools by key.
- Nil and empty maps are equal, and a nil profile equals an empty one.
- A zero entry is compared as written and said as zero ("0 attacks"). `Validate` still refuses it as malformed, and `Differs` never reads it as the same price.
- The `SpendProfile` type doc points at `Differs`.

## Decided

- **The guard is closed by construction.** `Differs` walks the struct by reflection, just as `movesNothing` and `namesOnlyPools` already do. A field added later is compared the day it lands, even before it has words: it reads "differs in <Field>, which has no words". A test fails until the field gets words: `TestEveryFieldOfASpendProfileIsComparedInWords` fills each field in turn and requires words with no Go map syntax and no field name. Two layers: the price is never wrongly the same, and the missing words are caught in CI.
- **It returns a string, not a structure.** The issue asks for words a reader can use. The resolution half puts the string into its refusal. When a caller needs to act per part, that caller brings the structure.
- **The receiver is the reference price.** "p.Differs(paid)" reads "this price, and where the payment differs".

## Found

- `status/rulebook_exhaustion.go:28-31` still says resolution's doors fail until rpg-project#1999. rpg-toolkit#3197 had not merged when this PR was pushed, so that comment is left as it is (the lead's instruction).

## Mutants

- 7 run:
  - killed: a field without words; nil not the same as empty; only the first part said; zero not said; entries unordered; an unknown field skipped.
  - equivalent: a nil profile read as `{Slots: {}}`, which is the same free action.

## Mistaken

- Nothing in this slice.
