# Run — 2026-12-05 — a state names the list a game's ask is answered from (encounter)

Ruling 20 on [rpg-project#851](https://github.com/KirkDiggler/rpg-project/issues/851) (an NPC's style at a game table is a state of his own machine), story [rpg-project#1458](https://github.com/KirkDiggler/rpg-project/issues/1458). PR 2 of two, on `mind/machine` v0.4.0 (`State.Answers`).

## Shipped

- `AnswerNow` answers from the list each bound routine's CURRENT state names for the ask (`answerRows`); a state that names none answers from the routine's own list of the ask, as before. Rows are joined in bind order, each by its own routine's state.
- The `answered` beat of an ask answered at a table carries `routine`, `state`, `list` and `from`; the `table` beat gains `lists` only when some state named a list.
- The dialect word `play: <list>` on a state, lowered to the machine's own `answers: { table: <list> }`; a state naming a list the routine lacks is refused at `...recipe.states.<state>.play`; a named list holds `play` rows only; a way the guard's game lacks is refused in every list a state names.
- The read-back says a state's play list, with an `answers-from` connection, and the rows of that list are said as rows of that list.

## Decided

- `entry`, `candidates` and `rows` of the `answered` beat keep indexing the JOINED rows the `table` beat before it describes (so a creature whose states name no list writes what it wrote); `from` is where the chosen routine's list starts, so the index within the list is entry less from. A change of state changes the joined rows, so a new `table` beat is written (its hash changes) and answers after it index that one.
- The topic route is what moves the state at once: a line that TELLS the creature a topic wakes his machine on `topic:<id>` inside the same `Speak` (`holdTopic`, recognition.go), so the state is already the new one at his next ask. A status given by a line is applied by the session after `Speak` returns, so `on: heard` and the line's own world raise do not see it.
- `castleContentHash` moved because `machine.State.Answers` enters every compiled recipe: proved on a clean main with only the machine pin changed, `ef5cb3f7...` to `7a1b977d...`.

## Found

- The walk site's shape (no state names a list) answers exactly as before: every existing AnswerNow test passes unedited.

## Mistaken

- none observed
