# Run — 2026-12-05 — Items, coins and keys S-again resolution: a second giving that starts over

Slice [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at `84cd7a5f`.

## Shipped

- `GiveStatusInput.Again` and `StartedOver` on `GiveStatusOutcome` and `GiveStatusOutput`: a second giving of a status that starts over does its when-given again by `runWhenGiven` and answers `AlreadyHeld` and `StartedOver` with the list — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).
- A thing whose status effect says `starts over` is not refused while the status is held; one that is ignored is refused as before — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).
- The module pins dnd5e `v0.275.0`; `go mod tidy` moved only that line and two `go.sum` lines — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).

## Decided

- The starts-over branch binds the definition only to read the status's name for the heal's source, and prepares no application, so the member keeps the one status — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).
- `AlreadyHeld` stays true for a second giving that starts over, so a caller that reads only it does what it does today — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).
- The effect machine reads the answer from `Effect.Status.Again` on the definition it holds; `DueStatus` gains no field — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).

## Found

- The session reads `AlreadyHeld` at `session/statuses.go` 159, 390, 395, 542 and 568 and skips an `AlreadyHeld` answer whole, so a starts-over answer is skipped until the session reads `StartedOver` — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1564#issuecomment-7424017707).
- A refusal of a healing status to a defeated member is raised before the starts-over branch does anything else, so a mutant that prepares a second application does not change that test — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).

## Mistaken

- The refusal test first downed a monster with a strike too small to kill after the first giving's heal; the first run showed hit points 3 and the monster's hit points were set to 1 — [rpg-project#1564](https://github.com/KirkDiggler/rpg-project/issues/1564).
