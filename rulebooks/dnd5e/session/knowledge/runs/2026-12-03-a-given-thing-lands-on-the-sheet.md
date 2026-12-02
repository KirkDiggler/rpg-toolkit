# Run — 2026-12-03 — a given item or coins lands on the sheet

Slice [rpg-project#1457](https://github.com/KirkDiggler/rpg-project/issues/1457) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`661ef406`](https://github.com/KirkDiggler/rpg-toolkit/commit/661ef406).

## Shipped

- The session pins `rulebooks/dnd5e` `v0.260.1` and encounter `v0.294.0`; tidy moved nothing else — [rpg-project#1457](https://github.com/KirkDiggler/rpg-project/issues/1457).
- A row's gives land after `giveStatuses` in `landSpoken`, before the verb's commit: an item as a stamped authored row (as loot lands it), coins in the wallet, once per member per run, a unique item already held given nothing more and no error — [rpg-project#1457](https://github.com/KirkDiggler/rpg-project/issues/1457).
- The receiver alone is shown "You receive: …" through the existing `shown` act — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1457#issuecomment-7360922940).
- An unknown coin unit refuses the site at launch, naming the line and the amount — [rpg-project#1457](https://github.com/KirkDiggler/rpg-project/issues/1457).

## Decided

- Every give of a row is resolved in memory and the sheets are saved only after all resolved; the words are told before the saves, so a failure at any step fails the verb — [rpg-project#1457](https://github.com/KirkDiggler/rpg-project/issues/1457).
- A given item that is not unique has the id `givenItemID(session, receiver, source, option, item)`; a unique one has loot's `siteItemID` — [rpg-project#1457](https://github.com/KirkDiggler/rpg-project/issues/1457).
- The encounter's `given` beat is record-only, as loot's `taken` is — [failing-test comment](https://github.com/KirkDiggler/rpg-project/issues/1457#issuecomment-7360957297).

## Found

- `TestEveryBeatHasAFamily` caught the new `given` beat at the pin; the production fix is one line in `act_family.go` — [rpg-project#1457](https://github.com/KirkDiggler/rpg-project/issues/1457).
- On a plain repository a give saves its sheets before the commit, so a commit failing after them can leave a non-unique item on a sheet with the mark unsaved; a fenced repository keeps both in one transaction — [facts comment](https://github.com/KirkDiggler/rpg-project/issues/1457#issuecomment-7360922940).

## Mistaken

- none observed
