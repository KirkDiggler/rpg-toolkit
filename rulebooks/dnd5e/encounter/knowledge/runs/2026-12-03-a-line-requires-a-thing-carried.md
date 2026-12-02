# Run — 2026-12-03 — a line requires a thing carried or a sum

Slice [rpg-project#1462](https://github.com/KirkDiggler/rpg-project/issues/1462) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`60b3cc32`](https://github.com/KirkDiggler/rpg-toolkit/commit/60b3cc32).

One line per entry.

## Shipped

- A line's `requires:` (and `not:`) takes `has: { item: <id> }` and `has: { coins: 5 gp }`, compiled to `encounter.TriggerHas{Key}`; the encounter looks the key up in what the host hands in per call and never works it out; absent is not met and a `not: has` is met — [rpg-project#1462](https://github.com/KirkDiggler/rpg-project/issues/1462).
- Every door that weighs a line takes `Has []HasKey` (`Speak`, `Interact`, `ChooseOption`, `Reserve`, `RecordRollWindow`, `CheckRollWindow`) and the offers take it as `OptionsForHaving` and `PropOptionsForHaving` — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362079139).
- `(*Compiled).HasRequirements()` lists a site's distinct `has` requirements for a host — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362079139).
- The read-back says each form in plain words; `has` anywhere but a line is refused with one sentence — [rpg-project#1462](https://github.com/KirkDiggler/rpg-project/issues/1462).

## Decided

- `OptionsFor` and `PropOptionsFor` keep their signatures and the doors keep `requirementHolds`, `evaluateOptions` and `offered` as no-input wrappers, because the session and many tests call them; the input rides new `...Having` forms — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362079139).
- Options are saved, so a requirement needs a saved form: `TriggerData.Has` and kind `has`, written only for a line that requires one, so every existing blob is byte-identical — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362079139).
- The list a host answers is a method on `Compiled`, not a field, so a site with no `has` hashes as before — [Rests on, F3](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362079139).
- A waiting line whose key is gone is unlandable (`ErrNoOption`), as any requirement that stopped holding is — [Rests on, F4](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362079139).
- A routine's guard is parsed by the machine, outside this module, so its refusal of `has` is the machine's unknown-key error told in this module's sentence — [rpg-project#1462](https://github.com/KirkDiggler/rpg-project/issues/1462).

## Found

- Two existing tests pin the sentence naming what an option may require, and it now names `has` — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362234948).
- A requirement's refusal for a given/required sum is one function (`CoinsRefusal`) for a give and a requirement — [Rests on, F5](https://github.com/KirkDiggler/rpg-project/issues/1462#issuecomment-7362079139).

## Mistaken

- The validators' arms were written with the new type, so their tests passed when first run; each was then seen to fail by removing its arm in a scratch copy — [rpg-project#1462](https://github.com/KirkDiggler/rpg-project/issues/1462).
