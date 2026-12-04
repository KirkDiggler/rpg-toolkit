# Run — 2026-12-04 — A thing is given, carried, used up S1 a thing is used from the pack

Slice [rpg-project#1520](https://github.com/KirkDiggler/rpg-project/issues/1520) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`cd287c23`](https://github.com/KirkDiggler/rpg-toolkit/commit/cd287c23).

## Shipped

- An item with no slot that has grants is valid and compiles, with or without a pool; its abilities and counts are in play while the character owns it, through one predicate, `(*Character).abilitiesInPlay` — [rpg-project#1520](https://github.com/KirkDiggler/rpg-project/issues/1520).
- A spend that leaves a no-slot item at zero in every pool, none of which refills, removes it inside `(*Character).SpendPool`; `(*Character).UsedUpItems` names what went — [rpg-project#1520](https://github.com/KirkDiggler/rpg-project/issues/1520).

## Decided

- The item is removed in `SpendPool`, because the definition the machine runs is built before the payment and nothing after it looks the item up by id — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398114477).
- `UsedUpItems` takes an input and returns an output type, as every function here does, and is not saved — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398114477).
- Equipping a no-slot item keeps its sentence, so the check reads "has no slot" rather than `Carried()` — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398114477).
- The word `slot` is published as not required, and `lets` stays required of an item that has a slot — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398187836).
- The author-visible words that said "its wearer" say "its holder", because they are now true of a worn thing and a carried-and-used thing alike (amendment 1) — [amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398140112).

## Found

- The words-table test `TestRequiredWordsAreTheOnesTheCompilerNeeds` pins that a block without a required word is refused, so it failed once `slot` could be left out — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398187836).
- This module has no code that applies a definition's healing to hit points; a test publishes the healing event the resolver publishes — [Rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398114477).
- No test in this module pins the old phrase; the places outside it that do are listed in the pull request for the next slices — [amendment 1](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398140112).

## Mistaken

- The Rests-on comment did not list `words_test.go`'s required-words test as pinning the old rule; the first run of the module's tests found it — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1520#issuecomment-7398187836).
