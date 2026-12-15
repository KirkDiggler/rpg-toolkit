# Run — 2026-12-16 — A next-turn ending says it waits

Slice [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`f1c60bb77a1245c2ce53d7e2a87611e8dd78a659`](https://github.com/KirkDiggler/rpg-toolkit/commit/f1c60bb77a1245c2ce53d7e2a87611e8dd78a659).

## Shipped

- A next-turn part reports `NextTurnAwaitedEvent` on fresh attachment and at its holder's fight end, not on restore, and ends on the first of its holder's turn start or its own named lapse with the same reason and scope — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
- The label, part wording, story and architecture proof distinguish what the part can do from what play does without a consumer — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).

## Decided

- A next-turn part reports its wait on its own event, not the round-count event · options: a flag on `StatusRoundCountChangedEvent`; the sheet's own `InCombat` · because: current consumers arm every round count they are handed without checking the holder's fight, and `monster/abilities.go:sheetLedger.InCombat` always returns true; a round count armed in a fight can end the status before its holder's turn — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
- A nil-by-default `NextTurnAwaited` snapshot reader is the sibling of `RoundCountChange`; only `end_on: turn_start` sets it. The held record uses the fresh/restore distinction on attachment and the existing committed-change route on fight end; neither changes saved state — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).

## Found

- A turn-end save (`save_when: { on: turn ends }`) still does not roll outside a fight, and without a consumer the next-turn status still waits there; the architecture red mark remains — [rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803).
- The existing `two-clocks` drawing shows the round-change and lapse paths. Its event band has no room for a separate producer and future consumer without moving boxes; the prose and proof cover the current event and the drawing waits for the final wiring — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).

## Mistaken

- None observed — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
