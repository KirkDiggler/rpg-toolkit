# Run — 2026-12-04 — items, coins and keys: a thing's effect heals through the session's doors

Slice [rpg-project#1547](https://github.com/KirkDiggler/rpg-project/issues/1547) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`c270e0d8`](https://github.com/KirkDiggler/rpg-toolkit/commit/c270e0d8e62e44cc65136a6b69616250133c827e).

## Shipped

- The session module pins dnd5e `v0.272.0`; a new site `testdata/a-thing-gives-an-effect-walk.yaml` and seven tests in `a_thing_gives_an_effect_test.go` prove a `give: { heal }` thing is a row, heals, is told and is paid through the doors; no production change — [rpg-project#1547](https://github.com/KirkDiggler/rpg-project/issues/1547).

## Decided

- The cloak's bonus-action cost is shown in a fight (a fixture worn before the launch), because `Equip` is refused in a fight and a row off a turn carries no slot — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1547#issuecomment-7404777207).

## Found

- Off a turn an Activate row carries `SlotNone` for every ability, Second Wind's included, so the cost shows only in a fight — [issue 1547](https://github.com/KirkDiggler/rpg-project/issues/1547).
- The unavailable row's reason for a spent bonus action reads "bonus: 1 needed, 0 left" — [issue 1547](https://github.com/KirkDiggler/rpg-project/issues/1547).

## Mistaken

- Two expectations were written from memory of the code (the reason's wording, and a free-roam slot) and failed first; the tests now state what the code does — [issue 1547](https://github.com/KirkDiggler/rpg-project/issues/1547).
