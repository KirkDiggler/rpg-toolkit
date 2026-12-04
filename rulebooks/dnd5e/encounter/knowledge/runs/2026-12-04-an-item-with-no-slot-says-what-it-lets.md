# Run — 2026-12-04 — a thing is used up, the authoring half: an item with `lets` and no `slot`

Slice [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `cd287c23`.

One line per entry.

## Shipped

- A `customItems` entry with `lets` and no `slot` compiles: a thing used from the pack, carried and used without being worn; the block a row gives is the author's, with no `slot` key — [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521).
- The read-back says such an item is "carried and used, not worn: it has no slot" — [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521).

## Decided

- `slot` and `charges` each stand only beside `lets`, so one refusal at `.lets` covers a slot with no lets, charges with no lets and an empty `lets`, worded true of all three ("what it lets its holder do, which is what its charges are spent by and what a slot is for") — [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521).
- The old sentence "a custom item needs a slot: where it is worn" is gone; an empty or non-text `slot` still refuses at `.slot` with "a custom item's slot, when written, is text that is not empty, and names where it is worn" — [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521).
- The read-back does not describe charges for the new item; it says only carried, used and not worn — [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521).

## Found

- Nothing else in this module reads whether an item has a slot: `validateEquipment` checks only the id and that the block is an object, so a creature's `equipment:` carries a no-slot item as it carries a name-only one — [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521).

## Mistaken

- none observed — [rpg-project#1521](https://github.com/KirkDiggler/rpg-project/issues/1521).
