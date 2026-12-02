# Run — 2026-12-02 — the front gate in the new pieces equip loads and saves everyone its outcome touches

Slice [rpg-project#1428](https://github.com/KirkDiggler/rpg-project/issues/1428) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`c89be544`](https://github.com/KirkDiggler/rpg-toolkit/commit/c89be544).

## Shipped

- `EquipInput.Others` attaches the other participants beside the equipper; `EquipOutput.DirtyCharacters` returns every sheet the equip changed, the equipper's included — [rpg-project#1428](https://github.com/KirkDiggler/rpg-project/issues/1428).

## Decided

- Named `Others`, built by `castWithOthers`, as the check is — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1428#issuecomment-7334985350).
- The equipper's record is always in `DirtyCharacters` (the sheet reports itself clean after an equip), other sheets only when changed — [rpg-project#1428](https://github.com/KirkDiggler/rpg-project/issues/1428).
- No test that equipping ends something on another sheet: the only equipment-bound condition is Shillelagh, held by its own caster — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1428#issuecomment-7334985350).

## Found

- A caster keeping Guidance on another member cannot equip when only she attaches: `requires missing holder "hero"` — [rpg-project#1428](https://github.com/KirkDiggler/rpg-project/issues/1428).

## Mistaken

- none observed — [rpg-project#1428](https://github.com/KirkDiggler/rpg-project/issues/1428).
