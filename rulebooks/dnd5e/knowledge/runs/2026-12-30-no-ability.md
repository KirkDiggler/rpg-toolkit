# Run — 2026-12-30 — classes to level 3 S23 part 1: a roll can use no ability

Slice [rpg-project#1994](https://github.com/KirkDiggler/rpg-project/issues/1994), part 1 (package `status`), of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `rpg-toolkit` `main` at [`0e21a1ccb`](https://github.com/KirkDiggler/rpg-toolkit/commit/0e21a1ccb).

## Shipped

- `status.NoAbility` (`"none"`) is a value of the ability fact. A When may name it and an event may state it, and its words are "It uses no ability". See [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181).
- `abilityScores` (the six) checks `AskSave.Ability` and `Use.Ability`, and both refuse `"none"` at decode. See [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181).
- The author's When list gains `no ability` ("only when no ability is used"), and `released_words.json` grows by that one value. See [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181).
- `until.save.ability` reads the save words' list instead of the When list. See [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181).

## Decided

- Two sets, not the issue's one: the When fact set is the six plus `NoAbility`, and the six scores check what is rolled or looked up. The lead ruled this after the sweep stopped the build. See [rpg-project#1994 ruling](https://github.com/KirkDiggler/rpg-project/issues/1994#issuecomment-8236538872).
- An author names it in the When list (`PlaceWhen` `ability`), because that is where an author narrows a change. Lists that name a score stay at the six. See [rpg-project#1994 ruling](https://github.com/KirkDiggler/rpg-project/issues/1994#issuecomment-8236538872).
- The constant is `NoAbility`, its value is `"none"`, and its words are "It uses no ability", so it reads beside "It uses Dexterity". See [rpg-project#1994 rests-on](https://github.com/KirkDiggler/rpg-project/issues/1994#issuecomment-8236501803).

## Found

- `abilitySet` was the When fact set and also the check on `AskSave` and `Use`, so extending it as written would have let `"none"` be rolled as a save or looked up as a modifier. See [rpg-project#1994 rests-on](https://github.com/KirkDiggler/rpg-project/issues/1994#issuecomment-8236501803).
- `saveAbility` borrowed the When list's ability entry, so a When-only author value would have reached `until.save.ability`. `TestUntilSaveIsRefusedByItsSentence` catches the borrow. See [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181).
- Adding an author value fails `TestEveryWordHasACase` and `TestWordsIsExactlyTheReleasedTable` until both are given their entry. Those two tests are the guard on the authoring surface. See [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181).

## Mistaken

- The first `Say` assertion expected "advantage on saves"; the label is "advantage on saving throws". I fixed the test to the engine's label. See [rpg-toolkit#3181](https://github.com/KirkDiggler/rpg-toolkit/pull/3181).
