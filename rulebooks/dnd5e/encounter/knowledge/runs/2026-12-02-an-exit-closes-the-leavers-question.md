# Run — 2026-12-02 — Roll windows an exit closes

Slice [rpg-project#1435](https://github.com/KirkDiggler/rpg-project/issues/1435) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`6744b781`](https://github.com/KirkDiggler/rpg-toolkit/commit/6744b781).

## Shipped

- An Exit closes the leaver's open roll windows, withdrawn with the reason "the member left", and the last exit's `abandoned` close runs the close-all step — [rpg-project#1435](https://github.com/KirkDiggler/rpg-project/issues/1435).

## Decided

- The leaver's windows close right after the departure beat, before any ending an Exit fires closes the rest, so each window is recorded once with the most specific reason — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1435#issuecomment-7335970286).
- The `abandoned` close calls the close-all step directly; it still writes no ended beat, as before — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1435#issuecomment-7335970286).

## Found

- Only `Exit` removes a member from the run, so it is the only place a window can ask someone who is gone — [encounter.go](https://github.com/KirkDiggler/rpg-toolkit/blob/6744b781/rulebooks/dnd5e/encounter/encounter.go#L3169).

## Mistaken

- none observed — [rpg-project#1435](https://github.com/KirkDiggler/rpg-project/issues/1435).
