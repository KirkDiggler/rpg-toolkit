# Run — 2026-12-30 — classes to level 3 s54: a subrace of another race, an answer of nothing

Slice [rpg-project#2038](https://github.com/KirkDiggler/rpg-project/issues/2038) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`c5050326f`](https://github.com/KirkDiggler/rpg-toolkit/commit/c5050326f).

## Shipped

- A subrace whose `ParentRace` is not the race is refused by `SetRace`, by creation, and by `IsRaceComplete`, in player words. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- `choices.NothingChosen` refuses an answer that selects nothing, at creation and at a level, so none is written into the level record. `SubmissionsFrom` and it read `ChoiceData` through one function, `answerValues`. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- `races.Race.Name` names the nine subraces; it said "Unknown". See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).

## Decided

- Which race a subrace belongs to is `ParentRace`, not the race data's `Subraces` map: that map lacks the Dark Elf, which would have refused a Dark Elf Elf. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- An empty answer is refused under any choice id, asked or not, before `Unasked` reads the submissions. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).

## Found

- The race data has no Dark Elf entry under the Elf. It is a subrace by `ParentRace` and gives no modifications. Not built here. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
- The exhaustion comment cited closed rpg-project#1999. It now names resolution's ARCHITECTURE.md and its pinning test. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).

## Mistaken

- The rests-on comment was posted after the failing tests and the code, not before. I went straight from reading the code into tests while another PR's CI was pending. The fix: post the rests-on as the first step after the worktree is made, before any test file is opened. See [rpg-project#2038 rests-on](https://github.com/KirkDiggler/rpg-project/issues/2038#issuecomment-8242435967).
