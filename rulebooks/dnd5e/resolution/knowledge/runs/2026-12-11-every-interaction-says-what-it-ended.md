# Run — 2026-12-11 — Status and effects wiring step 1a every interaction hands back what it ended

Slice [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729) of story [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670). Base: `rpg-toolkit` `main` at [`41348d6e`](https://github.com/KirkDiggler/rpg-toolkit/commit/41348d6e3).

## Shipped

- `Output.Ended` tells every authored status that came off a holder during any interaction, by the status's own name with its reason; five tests on a cure inside a giving, a hit that wakes, a failed save on a hit, nothing ended, and a concentration break told once — [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729).

## Decided

- The list lives on `Output`, beside `ConcentrationBreaks`, and not on each outcome type, because `GiveStatus` already hands the runner's `Output` back as `Resolved` and a strike or a cast has no entry of its own — [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729).
- A boundary's ending stays on `BoundaryOutcome.Ended` and `Output.Ended` is left empty for it, so no ending is told in two lists of one interaction — [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729).
- For a sequence the list is the interaction's whole list and is not moved onto the steps — [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729).

## Found

- A status given through `GiveStatus` is two linked entries on a holder's sheet (the coordinator's and the member's), so a sheet names it twice; `endedNames.once` tells it once — [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729).
- Listening for every interaction does not move a strike's time: 1000 wolf bites on a three-sheet cast took 501, 534 and 514 ms before and 496, 513 and 508 ms after — [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729).

## Mistaken

- none observed — [rpg-project#1729](https://github.com/KirkDiggler/rpg-project/issues/1729).
