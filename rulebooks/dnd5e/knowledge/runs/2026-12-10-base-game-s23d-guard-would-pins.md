# Run — 2026-12-10 — Two pins from the review of the toast's first PR (tableplay)

Slice: S23d of [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605), slice issue [rpg-project#1666](https://github.com/KirkDiggler/rpg-project/issues/1666). Tests only; no code moved.

## Shipped

- A host fault on a guard's "would you?" fails the verb, with the host's own reason and no roll; it is no refusal, and the guard is not folded or sent to his second move. Mutant that makes it fail: any `Would` error read as a refusal in `firstMakeable`.
- A failed save of the toast's bluff gives the status once, and a guard's failed drink once. Mutant that makes it fail: the status effect asked twice for each move.
- `recordingHost` gains a `wouldFault` lever (test fixture).

## Found

- Both pins pass on `main` already, so neither has a red commit; each is shown to fail by its mutant (above).
