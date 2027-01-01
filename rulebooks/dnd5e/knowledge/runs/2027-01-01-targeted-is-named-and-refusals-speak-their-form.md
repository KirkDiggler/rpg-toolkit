# Run — 2027-01-01 — targeted is named, and refusals speak their form

Part of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). This is words and docs only. It follows Kirk's call 25a ("area affects are on the area, no targeting"), merged in resolution as [rpg-toolkit#3325](https://github.com/KirkDiggler/rpg-toolkit/pull/3325), and its [review m2](https://github.com/KirkDiggler/rpg-toolkit/pull/3325#pullrequestreview-6586344039). It also takes the three word nits of [review 6586316207](https://github.com/KirkDiggler/rpg-toolkit/pull/3324#pullrequestreview-6586316207). Base: `rpg-toolkit` `main` at [`6f477eb1f`](https://github.com/KirkDiggler/rpg-toolkit/commit/6f477eb1f).

## Shipped

- **"Targeted" now says a creature only caught in an area does not hear it.**
  - The row words are "when a spell names it as a target (not when it is only caught in a spell's area)".
  - The `status.Targeted` godoc says what a caught creature's statuses do hear: its own save, which has no spell fact today; the damage; and any status the spell gives it.
  - It names the gap: no moment says "caught in an area" yet.

  ([subject_words.go](../../status/subject_words.go), [subjects.go](../../status/subjects.go))
- **A `whom` left out at the giving is refused in the form the status was written in.**
  - A status handed in as a shape is told `"$leader"`.
  - A world entry compiled from an author's words is told `"given leader"`.
  - A world compile marks its templates `authored`.

  ([template.go](../../status/template.go), [world.go](../../status/world.go), [game.go](../../status/game.go))
- **`"Giver"` is refused as "whom's word in another case: write it giver".** The whom label also names the two ids it cannot reach: one spelled giver in any case, and one whose first word is given ([compile.go](../../status/compile.go), [words.go](../../status/words.go)).

## Decided

- **The gap is named, not filled.** A "caught in an area" moment waits for a use case ([rpg-toolkit#3325](https://github.com/KirkDiggler/rpg-toolkit/pull/3325)).

## Found

- **The author's world format offers no targeted moment.** Its lists of moments are `save_when.on` (turn ends, damaged) and `occupants.on` (entered, turn starts). So the row words and the godoc are where an author reads "targeted" ([words.go](../../status/words.go)).
- **No world entry reaches the author's form of the whom refusal today.** `compelled` is held back from a world's list. An internal test pins that form's words on a template marked authored ([compelled_refusal_form_internal_test.go](../../status/compelled_refusal_form_internal_test.go)).
- **Nothing shipped moves.** `status.Rulebook()`, all 69 statuses, marshals byte-identical, main against head ([rulebook.go](../../status/rulebook.go)).

## Mistaken

- **#3324 said every refusal of a left-out whom in the author's form**, including a shape writer's `$target` ([review 6586316207](https://github.com/KirkDiggler/rpg-toolkit/pull/3324#pullrequestreview-6586316207)).
