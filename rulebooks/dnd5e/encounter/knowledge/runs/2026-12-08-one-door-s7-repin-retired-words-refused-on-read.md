# Run — 2026-12-08 — the repin: retired words are refused when read

One-door cleanup slice, [rpg-project#1596](https://github.com/KirkDiggler/rpg-project/issues/1596), story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583). Pins mind/machine v0.4.1 and mind/behavior v0.34.1, where `State.Answers` and `Answer.Play` are gone.

## Shipped

- The Go types no longer carry `play` or `answers`, so the checks that read them leave (`validateRowFor`, `checkStateLists`, the `row.Play` test in the completion shape).
- A persisted row is refused by name: `AnswerData.UnmarshalJSON` refuses a `play` in a list, a group, or an option's success or failure rows (`RetiredPlay`, `ErrBadAnswer`). `AnswerData.Play` stays, retired-only, omitted when empty.
- A persisted behavior is refused by name: `BehaviorData.UnmarshalJSON` asks the decoder (`RejectUnknownMembers`) for the first member this build does not read and refuses it when its name is `answers` (`RetiredStateAnswers`) or `Play` (`RetiredPlay`). No walk of the recipe's shape: the module reads the name and the decoder's pointer only.
- The site dialect's refusal by raw keys is untouched and passes unedited.
- `castleContentHash` moves a4878fa5… to 292075a9…, from the pins alone.

## Decided

- Any other unknown member in a behavior reads as it always did.

## Found

- A minimal repin passed every existing test while a blob carrying `play` or `answers` loaded and lost the word: nothing pinned the refusal on the read path. The new tests fail on the unguarded code.
- The decoder reports only the first unknown member, so a retired word behind an earlier unknown member is not seen.
- A Go-built `AnswerData{Play: …}` (never decoded) is not refused; only a decoded blob is.

## Mistaken

- none observed
