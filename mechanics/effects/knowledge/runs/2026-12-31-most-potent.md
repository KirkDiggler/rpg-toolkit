# Run — 2026-12-31 — the leaf's sixth Again, MostPotent

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949): the "keep the greater" mode that Song of Rest's `rest_song` waits on. Base: `rpg-toolkit` `main` at [`9f8616e0d`](https://github.com/KirkDiggler/rpg-toolkit/commit/9f8616e0d) (`mechanics/effects` unchanged since `v0.10.2`). The tag is minted at merge and named on the issue then.

## Shipped

- `Again` gains `MostPotent` (`"most_potent"`), named for the 2014 rule "same-named effects do not stack; the most potent applies". `Status` gains `PotentBy`, the key of `Given` a giving is compared by, and the one value of `Given` the leaf reads. `Check` refuses MostPotent with no `PotentBy`, and a `PotentBy` without MostPotent ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- `Held.Take` with MostPotent compares the giving with the first copy held:
  - a greater giving replaces it, as Replace does (Replaced; the new copy keeps its own giver and link, and hears Taken);
  - a lesser or equal giving changes nothing and fires nothing, as Ignore does. A tie keeps the first;
  - with none of its name held, it is added as with Stack.

  ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949))
- `Potency(held, given)` is the comparison. Whole numbers compare by value (int, int64, and a whole float64 or `json.Number`). Dice `NdS`/`dS` compare by average. A number against dice, a missing value, and anything else are refused in words ([potent.go](../../potent.go)).
- `Held.Outranks(given)` reports what Take does, beside `Held.Deepens`. Take reads it, so the two cannot disagree ([potent.go](../../potent.go)).
- The "again is not set" message names six words; `doc.go` lists the sixth ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).

## Decided

- **Dice compare by average, not by maximum.** This orders 2d4 (5) above 1d8 (4.5), and it is the same order as maximum for single dice (a d8 beats a d6) ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **A flat number against dice is refused, not ranked.** Is 3 more than 1d4? The leaf cannot say without choosing a rule the author did not write ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **The author names the key (`PotentBy`)** rather than the leaf guessing which given value matters. A status given with several values (a die and a giver) compares only the one it names ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
- **No author word is released here.** This module has none. The compiler's `again` words and its decode shape are the rulebook's, and the word is released when the rulebook carries it fully ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).

## Found

- **Re-pin, measured with a throwaway `replace` at main.**
  - `rulebooks/dnd5e` fails exactly two leaf tests, both pinning the old "again is not set" message: `TestDecodeSuite/TestTheLeafsRefusals` and `TestGameCheckSuite/TestEachStatusIsReadToo`.
  - `resolution` 2095/0, `session` 4111/0 and `examples/items` 59/0 are the same as their bases.

  ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949))
- **The rulebook's follow-up is more than one word.** It needs:
  - `potent_by` in its decode (`decode.go`);
  - the Again switches in `host.go` (`heldOnce`), `refusal.go`, and resolution's courier (which records a giving refused only for Ignore) to learn MostPotent, through `Held.Outranks`.

  Until then, a rulebook status written `most_potent` fails closed: `Check` refuses it for the missing `potent_by` ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).

## Mistaken

- **`Check` went over the gocyclo limit (32 of 30)** with the two new cases inline. They moved to `checkPotentBy`, beside `checkDeepens` ([rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949)).
