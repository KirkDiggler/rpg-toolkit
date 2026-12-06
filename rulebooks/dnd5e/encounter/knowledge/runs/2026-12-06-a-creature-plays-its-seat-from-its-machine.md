# Run — 2026-12-06 — a creature plays its seat from its own machine

Slice, PR 2 of ruling 21 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458), issue [rpg-project#1562](https://github.com/KirkDiggler/rpg-project/issues/1562). PR 1 is [#2831](https://github.com/KirkDiggler/rpg-toolkit/pull/2831) (`Answer.Move`).

## Shipped

- Two beat words, `dealt` (a hand dealt to him: watch is decided here, once a hand) and `rolled` (he sees his roll under the cup: "what do you do now?"), both `Picks`; `Encounter.TableTurn` steps the machine on one, picks the list the step names and returns the picked row's move verbatim.
- `TableTurn` is NOT a world opportunity: no `runIntents`, no `answerTime`, no act, no clock spent. The state beat (`silentSteps`), the table beat and the `answered` beat are all record-only (audience nobody); the `answered` beat says which beat asked (`asked`), the list, the state he was asked in, the numbers handed and the move.
- A list a `dealt` or `rolled` step picks is judged under the key `move` (`AnswerMove`): it takes only `move` rows, no line; a move row is refused under any other list; a list picked by a table beat and another beat is refused. The dialect says `keep: {best|best_scores|faces}`, `turn: worst`, `watch: true|false` (one `move` word however many of them a row says), judges `number:` names (`showing.<face>`, `dice_left`, `turns_left`, `roll`, `kept`, `best_showing`, `pot`, `stake`), takes a bundle of such rows in a list (`use:`), and the read-back says them.
- `Answer.Move` is saved as the behavior module's own JSON; `AnswerData` and the table beat carry it as `move`.

## Decided

- The door is its own, beside `AnswerNow`, which is unchanged: the old `play:` path keeps working, its tests unedited.
- No answer is not an error: no machine, no step picks a list on the beat, or no row applies is `Move == nil` with a reason, and the die is not touched. The caller decides what that means.
- Numbers ride in the pick's `Facts.Numbers`, as `AnswerNow` hands them; a step's `when` cannot read them.

## Pins moved (old → new)

- `TestMachineWords_*`: the beat table gains `dealt` and `rolled` after `approached`; the sentence "selection is only authorized on time, turn, seen, barred or approached" becomes "... on time, turn, seen, barred, approached, dealt or rolled" (machinewords_internal_test.go, sighting_answered_test.go, dungeonspec/step_paths_test.go), the picking-beats and `MachineBeats` pins gain the two words, and the labels pin gains "a hand is dealt to it" and "it sees its roll". The generic "a pick on every beat" test skips the two table beats, proved in tableturn_internal_test.go.
- `castleContentHash`: `7a1b977d…` → `9a9c49c0…` (the compiled rows gain `Answer.Move`; the castle file is byte-identical).
- The read-back's "not yet said" lists acknowledge `keep`, `turn`, `watch` on an option row, which cannot carry a move.

## Mistaken

- none observed
