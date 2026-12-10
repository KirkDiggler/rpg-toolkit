# Run — 2026-12-10 — Rules.Clone copies a move's faces (handplay)

Found in the review of rpg-toolkit#2958 ([rpg-project#1701](https://github.com/KirkDiggler/rpg-project/issues/1701)).

## Shipped

- `handplay.Rules.Clone` now copies `MoveVerbs.Faces` (added by the one-tool turn, rpg-toolkit#2924; only `From` was cloned), so a caller writing to a clone's `Verbs[i].Faces` no longer changes the game it was cloned from.

## Found

- A new test fills every slice, map and pointer reachable from `Rules` by reflection (in the test only), scribbles on every value of a clone, and shows the original unchanged; a field added to `Rules` later is covered with no edit. Red before the fix: `Faces:[]int{1}` read back as `[]int{2}`.
