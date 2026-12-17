# Run — 2026-12-17 — Loot: the session lets the looter look first

Slice [rpg-project#1853](https://github.com/KirkDiggler/rpg-project/issues/1853) of story [rpg-project#1824](https://github.com/KirkDiggler/rpg-project/issues/1824). Base: `rpg-toolkit` `main` at [`4fb950631`](https://github.com/KirkDiggler/rpg-toolkit/commit/4fb95063179c1b83805035103b562e822662d947).

## Shipped

- The session pins encounter `v0.344.0` and adds a private `LootPreview` for item rows and held props without saving, recording, or telling — [encounter provider](https://github.com/KirkDiggler/rpg-toolkit/pull/3084).
- `LootInput.Leave` joins the caller's whole-item exclusions with the ownership exclusions the same helper supplies to preview; the module README and godoc describe both verbs — [slice](https://github.com/KirkDiggler/rpg-project/issues/1853).

## Decided

- Preview uses encounter's existing gates, including the roster sheet reads to check down state and sheet facts to check whether the looker can act; only the added ownership projection uses the looker's sheet — [roster-read finding and ruling context](https://github.com/KirkDiggler/rpg-project/issues/1853#issuecomment-7800090966).
- The played fixture uses one counted grant and leaves both bundles; the duplicate-ID mutant exercises the defensive row projection directly. The creature control looks at a body; the session suppresses nothing the encounter returns — [duplicate-grant finding and ruling context](https://github.com/KirkDiggler/rpg-project/issues/1853#issuecomment-7800199458).
- `Owned` is the one-per-character ownership result on every row, including placements; the existing take path is unchanged — [placed-copy question and ruling context](https://github.com/KirkDiggler/rpg-project/issues/1853#issuecomment-7800250017).

## Found

- All five base facts held; focused existing loot, sale and ownership controls passed before and after — [base check](https://github.com/KirkDiggler/rpg-project/issues/1853#issuecomment-7800056528).
- Read-save failed `TestLootPreviewListsBodyWithoutSavingOrTelling`, replacement and wrong-sheet mutants failed `TestLootLeavesChosenAndOwnedItemsForTheNextLooker`, and removing coalescing failed `TestLootPreviewRowsCoalesceGrantsOfTheSameID`; all four were restored — [slice tests](https://github.com/KirkDiggler/rpg-project/issues/1853).
- A placed custom copy already owned refuses as `loot: item "watch-cloak" taken from "cloak-on-the-floor": item "watch-cloak-37609e89" is already owned`; the saved sheet and encounter remain unchanged, and the next preview still lists the placement — [placed-copy finding](https://github.com/KirkDiggler/rpg-project/issues/1853#issuecomment-7800250017).

## Mistaken

- The first fixture tried to launch `human` as a stock creature instead of a template base; the loader refused setup. Using the registered goblin for the stock placements let the tests reach the intended assertions — [played fixture scope](https://github.com/KirkDiggler/rpg-project/issues/1853).
- The first ownership-fixture check expected a new sword row on an already armed fighter; inventory properly stacked it with the existing sword. A club-ready fighter now makes the one new sword row unambiguous — [saved-sheet test scope](https://github.com/KirkDiggler/rpg-project/issues/1853).
- The first module gate found that the new read omitted the session guard: `TestSessionLockCoverageSuite` and `TestSessionLockSuite` caught it. Preview now acquires once before repository access and defers release like the other reads — [first gate head](https://github.com/KirkDiggler/rpg-toolkit/commit/3d92e10556cf88b13e2ddfe652824a25d7f2db74).
