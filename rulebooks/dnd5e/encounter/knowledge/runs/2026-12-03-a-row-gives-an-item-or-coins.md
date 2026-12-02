# Run — 2026-12-03 — a thing is given S2 a row gives an item or coins: the site grammar and the encounter

Slice [rpg-project#1451](https://github.com/KirkDiggler/rpg-project/issues/1451) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`6cfee342`](https://github.com/KirkDiggler/rpg-toolkit/commit/6cfee342).

One line per entry.

## Shipped

- A `customItems` entry with no `slot`, no `lets` and no `charges` is a carried item; a row's `give:` list names `item: <id>` or `coins: 5 gp` with `to: speaker`, beside notes — [rpg-project#1451](https://github.com/KirkDiggler/rpg-project/issues/1451).
- `Speak` and `Interact` return `Given []GivenThing` (member, an item's grant or coins as written), once to each character in a run, remembered in `EncounterData.Given`, with a record-only `given` beat — [rpg-project#1451](https://github.com/KirkDiggler/rpg-project/issues/1451).

## Decided

- Coins are carried unread as the author's words; the encounter checks the shape (one whole number above zero, a space, one word) and the host reads the unit and refuses one it does not know, so `5 zz` compiles here — [the amendment](https://github.com/KirkDiggler/rpg-project/issues/1451#issuecomment-7356854301).
- `Given` rides in the knowledge piece, with the other per-member remembered facts — [rpg-project#1451](https://github.com/KirkDiggler/rpg-project/issues/1451).
- A prop's option may give an item or coins; a note is still refused on a prop's row — [rpg-project#1451](https://github.com/KirkDiggler/rpg-project/issues/1451).
- A state's `give:` naming an item or coins is refused with "only a line's row gives a thing for now" — [rpg-project#1451](https://github.com/KirkDiggler/rpg-project/issues/1451).

## Found

- This module cannot import `currency`, which lives in `rulebooks/dnd5e`; the brief assumed a pin of that module that does not exist — [the gap](https://github.com/KirkDiggler/rpg-project/issues/1451#issuecomment-7356841775).
- The castle's content hash moves with two new compiled fields though its file and compiled picture do not change — [failing-test comment](https://github.com/KirkDiggler/rpg-project/issues/1451#issuecomment-7357125856).

## Mistaken

- none observed — [rpg-project#1451](https://github.com/KirkDiggler/rpg-project/issues/1451).
