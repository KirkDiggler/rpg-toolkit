# Run — 2026-12-09 — base game S18a a guard's roll waits under his cup, and the table plays on with a nudge

Slice [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`4fc99b8f`](https://github.com/KirkDiggler/rpg-toolkit/commit/4fc99b8f) (`rulebooks/dnd5e/v0.283.9`; PR 2883, S17, is not merged and nothing here depends on it).

One line per entry. Every line ends with a link.

## Shipped

- `PlayOn`, the nudge any seated member may send: once a guard's cup has waited the game's beat it lands his `rolled` moment, his cheat (the Door's use, the skill roll, the compare against every seat as it stands then), lifts the cup, keeps, and rolls the next guard roll or ends; with nothing due it returns the sitting unchanged, no step, no error, no draw — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- A guard's roll goes under his cup stamped with the verb's `At` and waits; `At` is new on `DealInput`, `KeepInput`, `LeaveInput`, `FoldSeatInput` and `UnseatInput` (zero is legal) — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- The game's per-player, per-hand score `rolls`, raised at every roll under a cup, is what a telling's `roll` reads (a caught or a sat told to another guard still carries 0) — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- `OfferedMove{Name: "play_on", Sends: "play_on", NotBefore: cup stamp + beat}` to every seated member (a seat sitting out and a folded seat included; no guard, no spectator) while a guard's cup is down, none otherwise; `NotBefore` is zero with no beat — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- A sitting whose game holds no `rolls` score (dealt by an earlier build, mid-hand or between hands) is refused by name with the old-shape sentence — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).

## Decided

- Steps 2 and 3 are one green commit: with a guard that waits and no verb to carry him on, the suite cannot be green, so step 3's tests are `test:` commits with the mutants that fail them named — [a998f471](https://github.com/KirkDiggler/rpg-toolkit/commit/a998f471).
- The old fixtures play the table on through `playedDeal`, `playedKeep`, `playedLeave`, `playedFoldSeat`, `playedUnseat` (`played_test.go`): the verb, then the nudge at each cup's own offered `NotBefore`, steps and wallets returned as one ordered list; 151 call sites in 28 files changed by name alone and no expected value changed, no guard-cup step inserted (a guard's roll already told `cupped`) — [dbe9566c](https://github.com/KirkDiggler/rpg-toolkit/commit/dbe9566c).
- A game with no beat is due at once, as a `Show` is: `NotBefore` zero means now — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- A guard's `Slow` is never set (no one is late for a guard); the nudge's time only stamps and judges — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- The nudge asks the Door only what a guard's cheat asks, beside the coin read every verb makes; a refused use is no turn and the nudge succeeds, as before — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).

## Found

- Draw order proof: `TestTheDrawsKeepTheirOrderAcrossTheNudges` plays the golden hand with a nudge at each wait and compares all 16 draws, in order, with `testdata/default-hand.draws.json`, captured by running `playTheFixedHand` with a recording roller on the code at tag `rulebooks/dnd5e/v0.283.9`; the 16 draws now fall in 16 separate moves (11 nudges). Mutant (one die too many) fails it — [16ba1a48](https://github.com/KirkDiggler/rpg-toolkit/commit/16ba1a48).
- Differential: `diff_harness_test.go` run on the old tag and on this head, 500 seeds, 1500 hands, two players and two guards with cheats, watches, turns and keeps drawn from seeded streams, the sitting saved and loaded after every verb and nudge: the two output files (every draw in order, every telling with its numbers, each hand's result, wallet totals) are byte identical, 8,536,688 bytes, including 5,947 sleight-of-hand rolls, 2,721 Perception rolls, 1,492 worsens, 2,989 caught tellings and 10,244 tell-and-rolls — [16ba1a48](https://github.com/KirkDiggler/rpg-toolkit/commit/16ba1a48).
- Pins moved: only `testdata/default-hand.golden.json` (the saved game gains `rolls`, 0 for every seat; six lines) — [2a5e6225](https://github.com/KirkDiggler/rpg-toolkit/commit/2a5e6225). The merged story of the golden hand is unchanged, so the fixed-order and sixth-draw pins did not move.
- A watch made during a wait counts by `watch`, one after the nudge by `passive`, a nudge before the wait changes nothing, two nudges are one, and the cheat is decided at the nudge and never at the roll; mutants named in [6feb87ec](https://github.com/KirkDiggler/rpg-toolkit/commit/6feb87ec).
- `TestWhatTheTableOffersItAccepts` walks the table's verbs raw (a guard waits between them), sends `play_on` at its `NotBefore` and a nanosecond before, and reaches "a guard's roll waiting under his cup" — [9eaf5049](https://github.com/KirkDiggler/rpg-toolkit/commit/9eaf5049).
- Atomicity of a failing nudge rests on the verb working on a copy and returning data only on success; the mutant sharing the caller's slices is not caught by `TestAFailedPlayOnChangesNothing`, so `AtomicSuite` now also covers `PlayOn` — [0088b94a](https://github.com/KirkDiggler/rpg-toolkit/commit/0088b94a).
- The slowest test is 1.5 s (`TestNoViewOffersAnotherSeatsMoves`) without `-race`; `rulebooks/dnd5e` `go test -race -count=1 ./tableplay/...`, `golangci-lint run ./...`, `go mod tidy` and `scripts/check-knowledge-map.sh` pass — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- `session` does not build against this `tableplay` until its own slice (it was not touched): what it must do is on [rpg-project#1638](https://github.com/KirkDiggler/rpg-project/issues/1638).

## Mistaken

- The first plan to make step 2 green on its own was wrong: about 150 existing tests turned red (every fixture dealt guards who finished inside the verb); stopped at the red commit and asked, then did the mechanical rewrite the lead set the rule for — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- My first rests-on comment said a sitting between hands would still load; it will not (the game checks every score against its keys), corrected in a second comment — [rpg-project#1637](https://github.com/KirkDiggler/rpg-project/issues/1637).
- The commit body of the draw-order proof says the draws fall in 10 moves; it is 16 — [16ba1a48](https://github.com/KirkDiggler/rpg-toolkit/commit/16ba1a48).

— mini-game agent (sonnet), on behalf of KirkDiggler
