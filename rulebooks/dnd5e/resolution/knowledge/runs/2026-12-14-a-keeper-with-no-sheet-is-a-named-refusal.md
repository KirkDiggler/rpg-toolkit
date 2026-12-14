# Run — 2026-12-14 — Status wiring: a keeper with no sheet is a named refusal

Part 1 of [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782), part of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`fef0320f9`](https://github.com/KirkDiggler/rpg-toolkit/commit/fef0320f986f346ff8f8ebaa7942b045040df572).

## Shipped

- `ErrNoStatusKeeperSheet` is discoverable through `errors.Is` alongside `ErrBadAction` when a giver-kept status has a sheetless giver; the one- and several-receiver paths keep the same text — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).

## Decided

- Wrap both sentinels at the existing binding refusal, using the keeper sentinel as the unchanged end of the sentence; replacing `ErrBadAction` would break existing classifications, and adding text would break the session's suffix check — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).

## Found

- Session v0.284.0 `statusGivingRefusal` matches the complete resolver suffix, while `tableStatuses.give` labels every translated `ErrNoSheet` as a keeper refusal; moving those readers to the new identity is part 2, not changed here — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).
- Missing application ID, duplicate receivers, and an unhealable single receiver (even with a sheetless source) remain `ErrBadAction` but do not match `ErrNoStatusKeeperSheet` — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).

## Mistaken

- None observed — [rpg-project#1782](https://github.com/KirkDiggler/rpg-project/issues/1782).
