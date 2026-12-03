# Run — 2026-12-03 — a row takes an item or coins

Slice [rpg-project#1470](https://github.com/KirkDiggler/rpg-project/issues/1470) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`28bdd597`](https://github.com/KirkDiggler/rpg-toolkit/commit/28bdd597).

One line per entry.

## Shipped

- A line's success or failure row (a creature's or a prop's) takes with `take:`, one mapping or a list, each entry an `item` or `coins`; it compiles to `Consequence.Take` and the line then requires what it takes (a `TriggerHas` the compiler adds), so no door changes — [rpg-project#1470](https://github.com/KirkDiggler/rpg-project/issues/1470).
- When the row lands the verb returns `HandedOver []HandedOverThing` on `SpeakOutput` and `InteractOutput` and writes a `handed_over` beat to that member alone, every time and never once per run; nothing is saved — [Rests on, F5](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363351936).
- The read-back says the row and says the line's requirement is implied by a row that takes it — [Rests on, F6](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363351936).

## Decided

- `take` reuses the give's list-or-mapping reader and entry type (`AnswerSpec.Take *RowGive`) and has its own judge, because a give's judge insists on `to: speaker` and a take has no `to` — [Rests on, F2](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363351936).
- A verdict takes coins once and each item once, and a line that takes what it requires not having is refused, because the host answers each key on its own — [rpg-project#1470](https://github.com/KirkDiggler/rpg-project/issues/1470).
- A row with a `take` and no `say` is refused as a give-only row is today ("does nothing and says nothing"), so the rows are written with a `say` — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363354006).
- Test 6 pins what is true of rows (each lands alone when picked) and not "a take and a give both returned", which the row machinery cannot do — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363354006).
- The castle's content hash is re-pinned, because `Consequence` gained a compiled field — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363500623).

## Found

- A verdict's rows are alternatives picked by weight and a row grants one thing, so no row can take one thing and give another — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363354006).
- Four existing tests and `TestEveryKeyIsClassified` pin text that now names `take` — [failing tests](https://github.com/KirkDiggler/rpg-project/issues/1470#issuecomment-7363500623).

## Mistaken

- The read-back tests were written after the read-back code, so they were not seen to fail first; each was then seen to fail by removing the code in a scratch copy — [rpg-project#1470](https://github.com/KirkDiggler/rpg-project/issues/1470).
