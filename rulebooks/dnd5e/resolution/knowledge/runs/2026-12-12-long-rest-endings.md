# Run — 2026-12-12 — A long rest hands back what it ended

Slice [rpg-project#1746](https://github.com/KirkDiggler/rpg-project/issues/1746) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`b7f0cbe744b8658ca9493d8d59432eee1e173f80`](https://github.com/KirkDiggler/rpg-toolkit/commit/b7f0cbe744b8658ca9493d8d59432eee1e173f80).

## Shipped

- `LongRestOutput.Ended` returns rest removals with holder address, name, and reason; four tests pin naming, retention, concentration deduplication, and parity — [work PR by head branch](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr%20head%3Afeat%2Fa-long-rest-hands-back-what-it-ended)

## Decided

- Long and short rest share the removal collector and snapshot the exact concentration owner address so the collector can exclude the hold and the removals already carried by its break; session telling stays in the follow-up slice — [slice contract](https://github.com/KirkDiggler/rpg-project/issues/1746)

## Found

- Both rests report the authored status `Cursed` on `hero` with reason `rested`; `Well fed` stays held on a long rest, and a long rest breaks the self-held Bane fixture with reason `rest` and reports the `Baned` removal only on that break — [work PR proof](https://github.com/KirkDiggler/rpg-toolkit/pulls?q=is%3Apr%20head%3Afeat%2Fa-long-rest-hands-back-what-it-ended)

## Mistaken

- none observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1746)
