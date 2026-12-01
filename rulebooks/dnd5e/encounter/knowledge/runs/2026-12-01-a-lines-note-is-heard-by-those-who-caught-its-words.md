# Run — 2026-12-01 — the castle's gate in the new pieces S8m a line's note is heard by those who caught its words

Slice [rpg-project#1381](https://github.com/KirkDiggler/rpg-project/issues/1381) of story [rpg-project#989](https://github.com/KirkDiggler/rpg-project/issues/989). Base: `rpg-toolkit` `main` at [`8c42665d`](https://github.com/KirkDiggler/rpg-toolkit/commit/8c42665d).

## Shipped

- `give: { ..., heard_by: carriers_who_witnessed }` loads on a line that names no interaction, and at run time every other member who caught the line's words, who is up and is not of the speaker's party, holds the note as heard — [rpg-project#1381](https://github.com/KirkDiggler/rpg-project/issues/1381).
- The read-back says who hears for such a line: the others the words reached, up, outside the speaker's party — [rpg-project#1381](https://github.com/KirkDiggler/rpg-project/issues/1381).

## Decided

- The speaker's party never notes about itself this way, and no `carries` filter applies where no interaction is named, as the issue's Design 2 says; a line that names an interaction keeps its carriers filter unchanged — [Design 2 and 3](https://github.com/KirkDiggler/rpg-project/issues/1381).
- `validateConsequence` and `givingOf` keep their `carriers` argument (now unused, written `_`) because existing tests call them with it and the issue allows editing only the refusal's own tests — [allowed edits](https://github.com/KirkDiggler/rpg-project/issues/1381).
- The one-conversation form of the read-back (a state's outcome) is unchanged: an outcome always names its interaction, so it never takes the new sentence — [Design 6](https://github.com/KirkDiggler/rpg-project/issues/1381).

## Found

- The engine refuses the same thing a second time, at `recognition.go` `validateConsequence` (reached from `validateGrants`), beside the compiler's refusal in `givingOf`; both are lifted — [Rests-on F1](https://github.com/KirkDiggler/rpg-project/issues/1381#issuecomment-7296349566).
- A hearer's machine already woke on `topic` as the holder's does: `holdTopic` reacts for every holder it is called for, so nothing was added for Design 4 — [Rests-on F4](https://github.com/KirkDiggler/rpg-project/issues/1381#issuecomment-7296349566).
- Two existing tests asserted the refusal: `dungeonspec/recognition_test.go` and `vouch_internal_test.go`; the grep in F6 found only the first, the suite the second — [edits comment](https://github.com/KirkDiggler/rpg-project/issues/1381#issuecomment-7296459577).
- Dropping the "is up" check fails only the test that names a downed hearer directly; a creature that is down when the words are said is never among those who caught them, so the check guards a hearer named by a line judged as spoken — [proof (c)](https://github.com/KirkDiggler/rpg-project/issues/1381).

## Mistaken

- The first Rests-on comment missed the second refusing test; the suite found it before any code was committed — [edits comment](https://github.com/KirkDiggler/rpg-project/issues/1381#issuecomment-7296459577).
