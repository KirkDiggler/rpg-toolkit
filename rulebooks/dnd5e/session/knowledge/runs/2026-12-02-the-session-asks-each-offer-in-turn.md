# Run — 2026-12-02 — the session asks about each offered die in turn

Slice [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`2446e1e6`](https://github.com/KirkDiggler/rpg-toolkit/commit/2446e1e6).

## Shipped

- The session pins `rulebooks/dnd5e` `v0.258.0`, resolution `v0.91.0` and encounter `v0.285.0`; tidy moved only go.sum — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).
- An answer that leaves another offer standing poses the next question as a window of its own, with a roll-window record that continues the first (`RollWindowInput.Continues`), recorded before the first is closed — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).
- A kept roll declines every remaining offer in one commit and lands the plain verdict — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).
- Nine focused tests in `waiting_offers_test.go` on the small speak hall, with a member who holds real Guided and Inspired — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).

## Decided

- The second offer is the real Inspired condition, not a test double the session cannot load — [lead's call on the gap](https://github.com/KirkDiggler/rpg-project/issues/1411#issuecomment-7330603227).
- `landCheck` takes a `restOfOffers` (ask the rest, or decline the rest): the answer path asks, the kept path declines, so one loop serves both — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).
- A window posed before records existed (`RollWindow == 0`) poses its next question with no record, as it was answered with none — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).

## Found

- The beat a roll window opens is witnessed by whoever sees the member now; the recorded scene decides the landing's witnesses, so the continuing record is observed through who hears the speech beat — [encounter roll_window.go](https://github.com/KirkDiggler/rpg-toolkit/blob/2446e1e6/rulebooks/dnd5e/encounter/roll_window.go).
- Moving the three pins alone broke no existing test; before the change the module built, linted and tested green in 2.8 s, 13.5 s and 52.6 s — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).
- Against the old production code the seven tests that need a second question fail; the single-offer, first-die-passes and order tests pass there, because they pin what stays — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).

## Mistaken

- The production change was written before the new tests, so no test was seen failing first; the tests were then run against the old files and against two mutants (no `Continues`, no sheet save), and each fails — [rpg-project#1411](https://github.com/KirkDiggler/rpg-project/issues/1411).
