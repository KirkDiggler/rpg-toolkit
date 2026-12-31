# Run — 2026-12-31 — Classes to level 3: an activation's record carries the check it made

Slice [rpg-project#2028](https://github.com/KirkDiggler/rpg-project/issues/2028) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: `main` at [`2cc01b95e`](https://github.com/KirkDiggler/rpg-toolkit/commit/2cc01b95e).

## Shipped

- `RecordActivationInput.Check *ActivationCheck{Checker, Skill, ToldTo, Roll, Total, Calculation, DC, Verdicts []CheckVerdict{Watcher, DC, Beaten}, Passed}`, told as `BeatChecked` (`checked`) right after `activated`, before any save or result beat.
- `CheckAudience`: `CheckToldChecker` (a fixed audience of the checker) or `CheckToldTable` (the default policy). Every other value, the empty one included, is refused.
- `Encounter.nameIfHeld`: the law "a beat never names a creature its reader cannot see" as one function. `tellSnuck` calls it in place of its inline pair, and so does the checked beat.

## Decided

- **The audience belongs to the use, not to the check.** A Hide or a Search for a creature is the checker's alone; a Medicine check at an ally's side is the table's. The caller states it; this module allows those two and nothing else. Argued row by row against #2024's fifteen-rule table in the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2028#issuecomment-8242983171).
- **A table check carries no verdicts.** A verdict names a creature, and who holds whom is this module's fact.
- **A verdict against a watcher she cannot see is not told** (the lead's ruling on review 6570051128, a call the operator may overturn). A bare `{beaten}` entry would still tell her how many unseen creatures judged her and where each falls in the rulebook's order; `passed` carries what she is owed, and the record keeps the full verdicts for the host. On a failed check with every told verdict beaten she can infer that something unseen caught her: intended.
- **The names are read when the activation is prepared**, which is when its beat is told: a train refreshes no sight between its units. The issue's "after the train's refresh" cannot hold together with the beat preceding its results.

## Found

- The snuck law had no function of its own; it was two inline lines in `tellSnuck`. Extracted, not copied.
- Mutants, each tried and restored, all killed:
  - name every watcher;
  - keep an unnamed verdict's DC;
  - drop the fixed audience;
  - allow verdicts on a table check;
  - allow a checker who is not the actor;
  - allow a duplicate watcher;
  - allow the checker as a watcher;
  - recompute `passed`;
  - recompute `beaten`.
