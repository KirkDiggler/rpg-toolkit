# Run — 2026-12-08 — the repin: retired words are refused when read

One-door cleanup slice, [rpg-project#1596](https://github.com/KirkDiggler/rpg-project/issues/1596), story [rpg-project#1583](https://github.com/KirkDiggler/rpg-project/issues/1583). Pins mind/machine v0.4.1 and mind/behavior v0.34.1, where `State.Answers` and `Answer.Play` are gone.

## Shipped

- The Go types no longer carry `play` or `answers`, so the checks that read them leave (`validateRowFor`, `checkStateLists`, the `row.Play` test in the completion shape).
- A persisted row is refused by name: `AnswerData.UnmarshalJSON` refuses a `play` in a list, a group, or an option's success or failure rows (`RetiredPlay`, `ErrBadAnswer`). `AnswerData.Play` stays, retired-only, omitted when empty.
- A persisted behavior is refused by name: `BehaviorData.UnmarshalJSON` decodes leniently into a small shadow struct (`retiredLocations`: the retired locations only, delete with the retired words) naming a state's `answers` and a table row's `Play` (recursing into group rows), and refuses every occurrence (`RetiredStateAnswers`, `RetiredPlay`).
- The site dialect's refusal by raw keys is untouched and passes unedited.
- `castleContentHash` moves a4878fa5… to 292075a9…, from the pins alone.

## Decided

- Any other member in a behavior reads as it always did; a junk `answers` outside a state is no state's and loads.
- A first version asked the decoder for its first unknown member; a retired word behind an earlier unknown key slipped through, and a junk top-level `answers` was refused naming a state that does not exist (steward, PR review). The shadow struct replaces it.

## Found

- A minimal repin passed every existing test while a blob carrying `play` or `answers` loaded and lost the word: nothing pinned the refusal on the read path. The new tests fail on the unguarded code.
- A Go-built `AnswerData{Play: …}` (never decoded) is not refused; only a decoded blob is.

## Mistaken

- none observed
