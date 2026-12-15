# Run — 2026-12-16 — A next-turn ending says it waits

Slice [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822) of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`f1c60bb77a1245c2ce53d7e2a87611e8dd78a659`](https://github.com/KirkDiggler/rpg-toolkit/commit/f1c60bb77a1245c2ce53d7e2a87611e8dd78a659).

## Shipped

- A next-turn part reports `NextTurnAwaitedEvent` on fresh attachment and at its holder's fight end, not on restore, and ends on the first of its holder's turn start or its own named lapse with the same reason and scope — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
- The author label and part sentence keep their current-play wording; the new story and architecture proof show what the part does when told its own count lapsed — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).

## Decided

- A next-turn part reports its wait on its own event, not the round-count event · options: a flag on `StatusRoundCountChangedEvent`; the sheet's own `InCombat` · because: current consumers arm every round count they are handed without checking the holder's fight, and `monster/abilities.go:sheetLedger.InCombat` always returns true; a round count armed in a fight can end the status before its holder's turn — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
- A nil-by-default `NextTurnAwaited` snapshot reader is the sibling of `RoundCountChange`; only `end_on: turn_start` sets it. The held record uses the fresh/restore distinction on attachment and the existing committed-change route on fight end; neither changes saved state — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).

## Found

- A turn-end save (`save_when: { on: turn ends }`) still does not roll outside a fight, and without a consumer the next-turn status still waits there; the architecture red mark remains — [rpg-project#1803](https://github.com/KirkDiggler/rpg-project/issues/1803).
- The existing `two-clocks` drawing shows the round-change and lapse paths. Its event band has no room for a separate producer and future consumer without moving boxes; the prose and proof cover the current event and the drawing waits for the final wiring — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
- The author label and part sentence stay as on `main`; a later one-line slice changes them only when the session arms the count — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
- On fresh delivery `Apply` publishes before character or monster sheet storage and before the session lands the giving; arm from the resolution's output after the giving lands, not from a bus subscriber — [`character.go:1653–1665`](https://github.com/KirkDiggler/rpg-toolkit/blob/d639463ad57734829f9b19eeef26b7efafb38158/rulebooks/dnd5e/character/character.go#L1653-L1665), [`session/land.go:245–255`](https://github.com/KirkDiggler/rpg-toolkit/blob/d639463ad57734829f9b19eeef26b7efafb38158/rulebooks/dnd5e/session/land.go#L245-L255).
- A kept giving that starts over for the same receivers keeps its records and publishes no next-turn notice, but `armOrClear` clears every timer for the application at landing; a next-turn timer would be cleared without restarting — [`resolution/give_status_group.go:103–106`](https://github.com/KirkDiggler/rpg-toolkit/blob/d639463ad57734829f9b19eeef26b7efafb38158/rulebooks/dnd5e/resolution/give_status_group.go#L103-L106), [`session/statuses.go:236–246`](https://github.com/KirkDiggler/rpg-toolkit/blob/d639463ad57734829f9b19eeef26b7efafb38158/rulebooks/dnd5e/session/statuses.go#L236-L246).
- With `ends_on: next turn` before `ends_on: fight ends`, the next-turn part reports one wait on the fight-ending beat before the other part ends the giving; if armed, that count later lapses harmlessly — [`mechanics/effects/assembly.go:201–216`](https://github.com/KirkDiggler/rpg-toolkit/blob/d639463ad57734829f9b19eeef26b7efafb38158/mechanics/effects/assembly.go#L201-L216), [`encounter/status_lapse.go:14–24`](https://github.com/KirkDiggler/rpg-toolkit/blob/d639463ad57734829f9b19eeef26b7efafb38158/rulebooks/dnd5e/encounter/status_lapse.go#L14-L24).

## Mistaken

- None observed — [rpg-project#1822](https://github.com/KirkDiggler/rpg-project/issues/1822).
