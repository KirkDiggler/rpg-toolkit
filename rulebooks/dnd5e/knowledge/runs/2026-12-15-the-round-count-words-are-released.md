# Run — 2026-12-15 — Status wiring S5: the round count words are released

Slice [rpg-project#1792](https://github.com/KirkDiggler/rpg-project/issues/1792) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`31b01963f0ab1236d45e1402b18919f26b6b137f`](https://github.com/KirkDiggler/rpg-toolkit/commit/31b01963f0ab1236d45e1402b18919f26b6b137f).

## Shipped

- A site can compile `ends_after_given` with `status` and `rounds`, `rounds_halve_when_given`, or both, with or without `kept_by: giver`; the released word table shows the round label and neither turn form — [slice](https://github.com/KirkDiggler/rpg-project/issues/1792).
- The tests owed by the round forms' review pass on their first run; a failed state-change publish returns its error and does not send the count message, so that behavior is unchanged — [review](https://github.com/KirkDiggler/rpg-toolkit/pull/3045#issuecomment-7708395202).

## Decided

- The round forms are released and the turn forms stay held back · options: release all four; release after the session slice · because: a site cannot set a count of turns, a count of turns does not move outside a fight, and the session's played runs prove more when the words are written the way a site writes them — [slice](https://github.com/KirkDiggler/rpg-project/issues/1792).

## Found

- The existing held-list shape can name `turns` under `PlaceEndsAfterGiven` without holding the parent; the released table needs no one-of metadata because it offers only `status` and `rounds` for this object — [slice](https://github.com/KirkDiggler/rpg-project/issues/1792).
- The encounter loader checks the outer maintenance shape and passes the child keys through unchanged, so no loader change is needed for either round form — [slice](https://github.com/KirkDiggler/rpg-project/issues/1792).

## Mistaken

- The first word-table fixture edit put the new child rows before the `save_when` children; the exact fixture test caught the order and the rows were moved to match the table — [slice](https://github.com/KirkDiggler/rpg-project/issues/1792).

## Known until the session slice lands

- `rulebooks/dnd5e/session/v0.285.1` does not arm or scale on these words, so a count after coffee never ends on its own and a halving does nothing; a server must not pin this tag without the session that follows — [slice](https://github.com/KirkDiggler/rpg-project/issues/1792).
