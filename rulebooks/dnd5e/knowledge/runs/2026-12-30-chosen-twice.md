# Run — 2026-12-30 — classes to level 3 s53: the last refusals that showed an id

Slice [rpg-project#2022](https://github.com/KirkDiggler/rpg-project/issues/2022) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`c5050326f`](https://github.com/KirkDiggler/rpg-toolkit/commit/c5050326f).

## Shipped

- An item picked from a category, inside a bundle or as a top-level pick, that the choice does not offer is refused by `notOffered`: "Club is not offered", or `There is no equipment called "x"`. The draft reaches it through `choices.EquipmentNotOffered`. See [rpg-project#2022 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2022#issuecomment-8242275008).
- An answer given more than once reads "Fire Bolt is chosen more than once". One sibling, `chosenTwice`, serves the three duplicate refusals. See [rpg-project#2022 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2022#issuecomment-8242275008).

## Decided

- A bonus cantrip that repeats another choice's cantrip gets the same words as one repeated within a choice: it is the same thing, chosen twice. See [rpg-project#2022 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2022#issuecomment-8242275008).
- `draft.go`'s two data-integrity refusals (stored choices, class requirements) keep their words. A player's answer never reaches them. See [rpg-project#2022 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2022#issuecomment-8242275008).

## Found

- No class offers a top-level category pick today, so that path is proven with a requirement built in the test. See [rpg-project#2022 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2022#issuecomment-8242275008).
- Two module tests pinned the old category-pick sentence and were updated. Session's `level_up_test.go` and rpg-api's `creation_test.go` change at their re-pin. See [rpg-project#2022 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2022#issuecomment-8242275008).

## Mistaken

- Nothing this run. See [rpg-project#2022 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2022#issuecomment-8242275008).
