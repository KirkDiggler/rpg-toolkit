# Run — 2026-12-02 — Roll windows an ending closes

Slice [rpg-project#1431](https://github.com/KirkDiggler/rpg-project/issues/1431) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`b156e8cc`](https://github.com/KirkDiggler/rpg-toolkit/commit/b156e8cc).

## Shipped

- The step that closes the encounter closes every open roll window, withdrawn with the reason "the run ended", and drops the records — [rpg-project#1431](https://github.com/KirkDiggler/rpg-project/issues/1431).

## Decided

- (A) the encounter closes its own questions, not (B) a closing door that works on a closed encounter, because a closed encounter accepts no write and (A) makes no exception — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1431#issuecomment-7335647442).
- Windows are found from the story (an opened beat with no closed beat), so an attack's post-roll window that keeps no record closes too; a record whose opened beat a bounded story dropped closes as well — [rpg-project#1431](https://github.com/KirkDiggler/rpg-project/issues/1431).

## Found

- Before this, closing an encounter left `Encounter.rollWindows` and the saved `RollWindows` as they were, and no door could close them — [rollscene.go](https://github.com/KirkDiggler/rpg-toolkit/blob/b156e8cc/rulebooks/dnd5e/encounter/rollscene.go#L483).

## Mistaken

- none observed — [rpg-project#1431](https://github.com/KirkDiggler/rpg-project/issues/1431).
