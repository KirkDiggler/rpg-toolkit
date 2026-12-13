# Run — 2026-12-13 — Status wiring S3: act and speak are released to sites

Slice [rpg-project#1765](https://github.com/KirkDiggler/rpg-project/issues/1765) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`8fd447868c4b8e2dc929487254b44478509c40b8`](https://github.com/KirkDiggler/rpg-toolkit/commit/8fd447868c4b8e2dc929487254b44478509c40b8).

## Shipped

- Site callers can compile `cannot: [act]`, `cannot: [speak]`, and `cannot: [act, speak, move]` without `AllowUnreleased`; the compiled `cannot` parts and read-back labels are unchanged, and `Words` lists both released values beside `move` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1765).
- `notice`, `ends_after_given`, `turns_halve_when_given`, and `kept_by` remain held back, pinned by the exact list and tested refusals — [slice](https://github.com/KirkDiggler/rpg-project/issues/1765).

## Decided

- `cannot: act` and `cannot: speak` are released together; `notice` is not · options: release all three; release `speak` alone · because: acting and speaking are enforced in play for a player and a creature via the sheets and encounter behind the session; no verb refuses noticing yet — [slice](https://github.com/KirkDiggler/rpg-project/issues/1765).

## Found

- `Words` projects the existing `cannot act` and `cannot speak` labels from the same table as `move`, and `Say` uses those labels; neither needed new wording or a new table — [word table at base](https://github.com/KirkDiggler/rpg-toolkit/blob/8fd447868c4b8e2dc929487254b44478509c40b8/rulebooks/dnd5e/status/words.go#L308-L313).
- The session and server refusal examples use `turns_halve_when_given`, and the server compares its wire table with `status.Words` rather than pinning the `cannot` values — [slice census](https://github.com/KirkDiggler/rpg-project/issues/1765).

## Mistaken

- The brief called `[act, notice]` a green-before-and-after control, but the compiler reports the first held value in author order; the lead kept `[move, notice]` as the unchanged mixed control and made `[act, notice]` a red-to-green assertion on the path — [slice](https://github.com/KirkDiggler/rpg-project/issues/1765).
