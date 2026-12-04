# Run — 2026-12-04 — A resolution says which things it used up

Slice [rpg-project#1539](https://github.com/KirkDiggler/rpg-project/issues/1539) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `730c1785`.

## Shipped

- `resolution.Output.UsedUp`: the things a character's own spend used up during the call, each naming the character, the item id and the name, asked of every loaded character where the dirty sheets are gathered — [https://github.com/KirkDiggler/rpg-project/issues/1539](https://github.com/KirkDiggler/rpg-project/issues/1539).
- The module pins dnd5e `v0.271.0` (tidy moved only that line and two `go.sum` lines) — [https://github.com/KirkDiggler/rpg-project/issues/1539](https://github.com/KirkDiggler/rpg-project/issues/1539).

## Decided

- One ask in `resolveOn`, beside `dirtyCharacters`, carries every door that pays; no door has its own code, because each runs inside a `Resolve` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1539#issuecomment-7398580003).
- The entry type is `UsedUpItem{CharacterID, ItemID, Name}` with no json tags, because `Output` is not serialized in this module — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1539#issuecomment-7398580003).
- The "told once" and "other doors" tests are left out: an item can grant only second wind, rage or action surge, which are effects and gifts that cannot pause, and an equip price has no pool — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1539#issuecomment-7398580003).

## Found

- No test in this module resolved a character's item grant before; the tests build the item with `magicitems.New` and `character.AddItem` on the activation suite's fighter — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1539#issuecomment-7398580003).

## Mistaken

- none observed — [https://github.com/KirkDiggler/rpg-project/issues/1539](https://github.com/KirkDiggler/rpg-project/issues/1539).
