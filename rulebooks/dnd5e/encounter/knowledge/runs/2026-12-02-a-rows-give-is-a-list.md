# Run — 2026-12-02 — gate on tellings S0 a line's row gives more than one note

Slice [rpg-project#1417](https://github.com/KirkDiggler/rpg-project/issues/1417) of story [rpg-project#1408](https://github.com/KirkDiggler/rpg-project/issues/1408). Base: `rpg-toolkit` `main` at [`e8f8109a`](https://github.com/KirkDiggler/rpg-toolkit/commit/e8f8109a).

One line per entry.

## Shipped

- A line's success or failure row writes `give:` as one mapping or a list of mappings; a list compiles to one grant per note keyed to its row, in the written order, and the read-back says each note at its own `give[n]` — [rpg-project#1417](https://github.com/KirkDiggler/rpg-project/issues/1417).

## Decided

- The authored form is `give:` taking a mapping or a sequence; no new key and no second row — [rpg-project#1417](https://github.com/KirkDiggler/rpg-project/issues/1417).
- Two notes in one row with the same topic, `to` and `about` are refused, since the second would only replace the first — [rpg-project#1417](https://github.com/KirkDiggler/rpg-project/issues/1417).
- A list under a routine state's `give:` is refused with "write each give as its own entry under the state"; the state keeps its one `GiveSpec` — [rpg-project#1417](https://github.com/KirkDiggler/rpg-project/issues/1417).
- A single give is read back at `give` as before; only a row with more than one note indexes its paths — [rpg-project#1417](https://github.com/KirkDiggler/rpg-project/issues/1417).

## Found

- The runtime already lands every grant keyed to the answered row in slice order; no `.go` file outside `dungeonspec/` changed — [F3](https://github.com/KirkDiggler/rpg-project/issues/1417#issuecomment-7331822214).
- A note's wake runs as that note lands, before the next note of the row: a step waiting for the later-written topic can read the earlier note, and a step waiting for the earlier one cannot read the later — [F3](https://github.com/KirkDiggler/rpg-project/issues/1417#issuecomment-7331822214).

## Mistaken

- none observed — [rpg-project#1417](https://github.com/KirkDiggler/rpg-project/issues/1417).
