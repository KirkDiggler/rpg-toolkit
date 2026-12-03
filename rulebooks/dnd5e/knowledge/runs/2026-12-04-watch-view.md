# Run — 2026-12-04 — Table games watch screen prerequisites (tableplay) and the watching-and-cheating ref

Slice: the "Wire, server and screen" prerequisites of [rpg-project#1524](https://github.com/KirkDiggler/rpg-project/issues/1524) (gaps G1 to G3) and part 1 of [rpg-project#1526](https://github.com/KirkDiggler/rpg-project/issues/1526), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`e7b5be46`](https://github.com/KirkDiggler/rpg-toolkit/commit/e7b5be46).

## Shipped

- `View.Cheats` (the game's cheats this table allows, by name), `HandSeatView.Watching` and `Turned` (the viewer's own seat only, in `ViewFor`), and `Step.Die` (1-based, on `turned`) — [https://github.com/KirkDiggler/rpg-project/issues/1524](https://github.com/KirkDiggler/rpg-project/issues/1524).
- `refs.Rules.WatchingAndCheating()`, ID `dnd5e:rules:watching_and_cheating` — [https://github.com/KirkDiggler/rpg-project/issues/1526](https://github.com/KirkDiggler/rpg-project/issues/1526).

## Decided

- `View.Cheats` follows the order the table lists the cheats in, and every view carries it, steps included, because it is the table's rule and not a secret — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).
- The flags are set whenever a view is built for one viewer, so the step told to a watcher carries that watcher's own flag; `ViewOf` and every public view set none — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).

## Found

- A step view told to another seat never carries a seat's flags: the spotted step's view of the turner shows the cup down and neither flag — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).

## Mistaken

- My first test for the watching flag could not tell "this seat watched" from "someone watched", so a widened mutant survived; the own-seat test now asserts a seat that did not watch says so while another does — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1524).
