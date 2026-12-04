# Run — 2026-12-05 — items, coins and keys: a status gives disadvantage

Slice [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550) of story [rpg-project#1448](https://github.com/KirkDiggler/rpg-project/issues/1448). Base: `rpg-toolkit` `main` at [`6af5b160`](https://github.com/KirkDiggler/rpg-toolkit/commit/6af5b1602fe971b85dd7b576defbaadad31d4f4d).

## Shipped

- The status word `disadvantage`, beside `advantage`, with the same four values and the same `when` words; it compiles to a new part kind `disadvantage` that shares one implementation with `advantage` — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).
- A status that writes `advantage` and `disadvantage` with the same value and the same `when` is refused with a sentence naming both entries — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).

## Decided

- The kind is named `disadvantage` and is never an `advantage` part with a flag, so a stored part says what it names; one function set serves both and reads the direction from the kind — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).
- The cancelling pair is refused only when value and `when` are both the same; any difference compiles, since the two then do not always cancel — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).
- Two identical entries of the same word in one status are left as they are (both compile, both name a source) — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).

## Found

- The `when` ability words are `strength`, `dexterity` and so on; the issue's `ability: str` example is refused as written, and `str` is only the internal fact value in the stored guard — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).
- Three table-driven tests (`TestEveryWordAndValueCompilesAndRuns`, `TestWordsAndCompileAgree`, `TestSayUsesOnlyTheTablesLabels`) pick the new word up with no edit; two refusal tests that pin the list of change words needed the word added — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).

## Mistaken

- The implementation was written before the new tests; their failing first was shown by running them against a detached `origin/main` worktree, where the word is refused — [rpg-project#1550](https://github.com/KirkDiggler/rpg-project/issues/1550).
