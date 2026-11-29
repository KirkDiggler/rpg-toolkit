# Run — 2026-11-30 — S7q a guard who sees you answers in that step, and your walk stops there

Slice [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`a9696108`](https://github.com/KirkDiggler/rpg-toolkit/commit/a9696108).

## Shipped

- The session runs encounter `v0.275.0`; the walk stops where a creature answered the walker (`stepped.Answered` joins the hail and the given status in the stop condition of `move.go`) — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).
- The site `testdata/the-front-gate-walk.yaml` is replaced by the lead's file: the five `seen` steps for the jailed `do: pick: alarm` in the step; the state `alarmed` is gone — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).
- The escape's tests assert the shout and the fight in the Move that made the sighting, and the wanted test takes the same timing, with no Wait; `state_status_test.go` is main's version, whose timing edits rpg-toolkit#2623 made — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).

## Decided

- A new test, `TestAnAnswerStopsTheWalkWithNoFight`, takes out the disposition that turns on the shout, so that only the answer can stop the walk; in the site as it stands a fight forming stops the walk too, so no other test can fail on the new stop — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).
- The header of `a-guard-marches-you-walk.yaml` said a sighting is heard at the next round; its words now say a walk's step is heard in that step and a set down or a door at the next round (a comment, no row changed) — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).

## Found

- The pin to `v0.275.0` took `v0.274.0` with it, which added `AtlasStructuralWall.MaterialChannels`; `TestConvertSuite` failed until the other lane's session slice (rpg-toolkit#2623) merged, and was left alone; the branch then merged main — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).
- At the old site and the new pin the shout is already told in the Move, but the walk goes on to its last cell and no fight is reported in it — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).
- On the road the first cell the guards see her on is `(-6,11)`, not the gap's `(-5,10)` — [rpg-project#1359](https://github.com/KirkDiggler/rpg-project/issues/1359).

## Mistaken

none observed
