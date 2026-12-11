# Run — 2026-12-11 — Status and effects wiring step 1 an imposed removal says its name and reason

Slice [rpg-project#1736](https://github.com/KirkDiggler/rpg-project/issues/1736) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`d7aa2f72`](https://github.com/KirkDiggler/rpg-toolkit/commit/d7aa2f723).

## Shipped

- `ImposedEffect` carries `Name` and `Reason` for every removal of kind `ImposedConditionRemoved`, from the values its `Description` is written from; the sentence is unchanged — [rpg-project#1736](https://github.com/KirkDiggler/rpg-project/issues/1736).

## Decided

- `Name` and `Reason` stay empty for every other kind, because an applied condition is named by `Ref` and the registry and nothing asks for its name — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1736#issuecomment-7613503461).
- The one constructor `removedEffect` takes the name and reason beside the sentence, so no caller can build a removal without them — [rpg-project#1736](https://github.com/KirkDiggler/rpg-project/issues/1736).

## Found

- Every removal of the kind is built by `removedEffect` from three callers: `removalEffect`, `replaceSameAddress` and the cast's gateless arm — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1736#issuecomment-7613503461).

## Mistaken

- none observed — [rpg-project#1736](https://github.com/KirkDiggler/rpg-project/issues/1736).
