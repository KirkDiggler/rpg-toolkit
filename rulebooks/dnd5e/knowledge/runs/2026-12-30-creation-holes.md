# Run — 2026-12-30 — classes to level 3 s54: a subrace of another race, an answer of nothing, the class-step refusals

Slices [rpg-project#2038](https://github.com/KirkDiggler/rpg-project/issues/2038) and [rpg-project#2042](https://github.com/KirkDiggler/rpg-project/issues/2042) (the class-step refusals, folded in as a second commit) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`c5050326f`](https://github.com/KirkDiggler/rpg-toolkit/commit/c5050326f).

## Shipped

- A subrace whose `ParentRace` is not the race is refused by `SetRace`, by creation, and by `IsRaceComplete`, in player words. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- `choices.NothingChosen` refuses an answer that selects nothing, at creation and at a level, so none is written into the level record. `SubmissionsFrom` and it read `ChoiceData` through one function, `answerValues`. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- `races.Race.Name` names the nine subraces; it said "Unknown". See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).

- The five class-answer refusals the review of rpg-toolkit#3207 found reaching a player through `SetClass` now speak in player words: an equipment choice nothing asks, an option the bundle does not hold, a bundle with no pick or the wrong number of picks, and a choice the subclass does not declare or answers twice. The top-level category pick with no picks gets the same words. See [rpg-project#2038 rests-on, part 2](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242743613).
- A category pick is judged in one place, `choices.CategoryPickRefusal`, which the validator and the draft both call. See [rpg-project#2038 rests-on, part 2](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242743613).

## Decided

- Which race a subrace belongs to is `ParentRace`, not the race data's `Subraces` map: that map lacks the Dark Elf, which would have refused a Dark Elf Elf. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- An empty answer is refused under any choice id, asked or not, before `Unasked` reads the submissions. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).

## Found

- The race data has no Dark Elf entry under the Elf. It is a subrace by `ParentRace` and gives no modifications. Not built here. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- The exhaustion comment cited closed rpg-project#1999. It now names resolution's ARCHITECTURE.md and its pinning test. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).

- Still showing an id at `SetRace`, `SetClass` and `SetBackground`: `unknown race/class/background: <id>`, `expertise skill <id> must be from a proficient skill`, and `chosen <role> "<id>" is not a spell this build knows`. They are not in this issue's list and are named for the lead. See [rpg-project#2038 rests-on, part 2](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242743613).

## Mistaken

- The rests-on comment was posted after the failing tests and the code, not before. I went straight from reading the code into tests while another PR's CI was pending. The fix: post the rests-on as the first step after the worktree is made, before any test file is opened. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
