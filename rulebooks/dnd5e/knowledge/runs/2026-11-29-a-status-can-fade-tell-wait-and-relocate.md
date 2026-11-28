# Run — 2026-11-29 — a status can fade, tell, wait and relocate S6a when_given words

Slice [rpg-project#1309](https://github.com/KirkDiggler/rpg-project/issues/1309) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`f6c51605`](https://github.com/KirkDiggler/rpg-toolkit/commit/f6c51605).

## Shipped

- `when_given` takes five more words, `fade_out`, `words`, `rounds`, `relocate`, `fade_in`, in the table, the compiler and the read-back — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
- A new shape, `ShapeAlone`, for a word written as the entry itself — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
- `WhenGivenAct` has `Text`, and a kind constant per word — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
- Production files changed (4): `rulebooks/dnd5e/status/words.go`, `compile.go`, `say.go`, `doc.go` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).

## Decided

- An entry is a string for an alone word and an object for a valued word; refusals: `when_given[N]: "x" is not something done when given; one of: <words>`, `when_given[N]: heal takes a value: write heal: <value>`, `when_given[N].fade_out: is written alone, with no value: - fade_out` — [Design 4](https://github.com/KirkDiggler/rpg-project/issues/1309).
- Text words refuse with the package's own sentence for text, `when_given[N].words: must be non-empty text`, taken from `name`'s — [Design 4](https://github.com/KirkDiggler/rpg-project/issues/1309).
- Fade order refusals: `when_given[N]: fade_in has no fade_out before it`; `when_given[N]: fade_out is already in force from when_given[M]; write fade_in first`; `when_given[N]: fade_out is never followed by fade_in, and the screen would stay black`; `when_given[N]: words are shown on a faded screen: write fade_out before it and fade_in after` — [Design 5](https://github.com/KirkDiggler/rpg-project/issues/1309).
- The fade order is checked after the whole list is read, so a malformed entry is refused before an order fault — [Design 5](https://github.com/KirkDiggler/rpg-project/issues/1309).
- `relocate` takes any non-empty text; the host checks that it names a place — [Design 2](https://github.com/KirkDiggler/rpg-project/issues/1309).

## Found

- F1 to F4 and F6 held at `f6c51605`; F5 found four places that assume a number or a known shape (the `documents` builder, the `walk` in `TestWordsAndCompileAgree`, `TestEachWhenGivenWordIsItsOwnKind`, `TestSayUsesOnlyTheTablesLabels`) — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1309#issuecomment-7246709445).
- Edited existing tests: `status_test.go` the sentence at `TestRefusalsNameThePathAndTheWords` (`one of: heal` to `one of: heal, fade_out, words, rounds, relocate, fade_in`); `documents`; `walk`; `TestEachWhenGivenWordIsItsOwnKind`; `say_test.go` `TestSayUsesOnlyTheTablesLabels`; nothing weakened or removed — [first comment](https://github.com/KirkDiggler/rpg-project/issues/1309#issuecomment-7246709445).
- Before the change the new tests failed on real assertions: the table had no such words, so each refusal test got "not something done when given" or a compile that succeeded where an order refusal was wanted — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
- Proof (a), fade-order check skipped: \`TestTheFadesKeepTheirOrder\` fails on all six cases — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
- Proof (b), acts sorted by word: \`TestWhenGivenComesBackInTheOrderWritten\`, \`TestWhenGivenWordsStandWhereTheyAreAllowed/words_in_each_of_two\` and \`TestTheFadesKeepTheirOrder/words_after_the_fade\` fail — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
- Proof (c), \`Text\` dropped from a words act: \`TestWhenGivenComesBackInTheOrderWritten\` and \`TestEachWhenGivenWordIsItsOwnKind\` fail; the read-back test does not, because \`Say\` reads the author's document and not the acts, so a second proof dropping the text from \`sayWord\` fails \`TestSayTheFadeWords\` and \`TestSayUsesOnlyTheTablesLabels\` — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
- The suite passes in \`rulebooks/dnd5e\` before (\`f6c51605\`) and at the final head; \`golangci-lint run ./...\` prints 0 issues — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).

## Mistaken

- none observed — [slice](https://github.com/KirkDiggler/rpg-project/issues/1309).
