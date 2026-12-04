# Run — 2026-12-05 — Table games a table can ask a creature's answer table now (encounter)

Slice: the encounter PR of [rpg-project#1560](https://github.com/KirkDiggler/rpg-project/issues/1560), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). Base: `rpg-toolkit` `main` at [`806d479e`](https://github.com/KirkDiggler/rpg-toolkit/commit/806d479e), on `mind/behavior` pushed commit `75e340137f80` (the prior PR [#2788](https://github.com/KirkDiggler/rpg-toolkit/pull/2788)).

## Shipped

- `Encounter.AnswerNow` with `AnswerNowInput`, `AnswerNowOutput` and `ErrNoAnswer`; the answer-table key `table` (`AnswerTable`, in `TableKeys`); the word `play: <way>` in the dialect, with `BuiltInWays`; refusals for a way not in the list, for `play` under any key but `table`, and for any other word under `table`; the record-only `answered` beat — [https://github.com/KirkDiggler/rpg-project/issues/1560](https://github.com/KirkDiggler/rpg-project/issues/1560).

## Decided

- The prior `mind/behavior` PR carries the word, because `behavior.Answer` had no field for it (the lead's call, option a) — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7423674177).
- A creature's rows under a key are those of every behavior bound to it, in order, because a canonical creature has no table of its own — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7424239711).
- \`play\` travels through every place an \`Answer\` is copied, saved or described field by field: the data pair (\`answerDataFrom\`, \`answerFromData\`), \`cloneAnswer\` (a value copy) and the table description (\`tableRows\`), each with a test — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1560).
- The door adds no behaviour: no rows, or none eligible, is `ErrNoAnswer` (wrapping `behavior.ErrSilent`), never a default — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1560).
- The beat is the ordinary `answered` beat with an empty audience, written with the creature's table description, which is record-only too; the way is on it as `play` — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1560).

## Found

- The castle's content hash moves with any new spec field, though the issue said it would not; the constant and its "Old:" line were edited as every earlier field did — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7424239711).
- `MemberInput.Table` is refused at setup ("use canonical behaviors"), so the tests seat a creature's table through `Behaviors` — [gap comment](https://github.com/KirkDiggler/rpg-project/issues/1560#issuecomment-7424239711).

## Mistaken

- My first scene gave the guard a `Table` directly and was refused at setup; and my first die mutant never compiled, so it proved nothing until redone — [slice issue](https://github.com/KirkDiggler/rpg-project/issues/1560).
