# Run — 2026-12-31 — Classes to level 3: leaving an area is told in words

Slice [rpg-project#2071](https://github.com/KirkDiggler/rpg-project/issues/2071) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949), encounter's half. It follows [rpg-project#2059](https://github.com/KirkDiggler/rpg-project/issues/2059). The shape, with its reasons, is the [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/2071#issuecomment-8249799957). Module `rulebooks/dnd5e/encounter` only.

## Shipped

- **Walking out of an area is encounter's own fact**, worded by encounter. No rule ends it and the area stays. The reason id stays `"left area"`, and the words are "its holder walked out of it".
- **An area removed for no stated reason is encounter's own fact too.** The reason id stays `"area ended"`, and the words are "its area went away".
- **An area removed for a reason carries the remover's words.** `RemoveSightAreaInput.Description` goes onto every ended membership beat, opaque. Words with no reason are refused (`ErrInvalidData`); the area stays open and nothing is told.
- **A concentration break may carry words.** `ConcentrationBreak.Description` goes on the concentration-ended beat only. With no words, no key is written.
- **Allowed, not yet required.** Resolution's break words and session's area words come next. Once both send them, encounter can require them (step 4 in the rests-on comment).

## Proof per observer

- **An area's ending:**
  - alice and bob, in the fog, are told it in its words;
  - billy, behind the wall, sees byte-identical View and story with the words set or not.
- **A walk-out:**
  - alice is told it in encounter's words;
  - bob, in the fog, has lost sight of her and is told none of it, and neither is billy.
- **Save and load:** a saved area ending loads and tells every member the same.

## Found

- **The fog hides a walk-out from the people inside it.** A member in the fog does not see another member walk out, so only the walker is told. That follows from the veil, and the test states it.
- **Session pins the payloads at its bump.** Its membership beats gain `description` keys. Encounter's own tests read reasons with `Contains` and stay green.
- **Mutants**, each tried and restored. All were killed:
  - the walk-out with no words;
  - the went-away with no words;
  - words not on the beat;
  - words without a reason allowed;
  - the remover's words dropped;
  - the break's words dropped;
  - the walk-out told as an area ending.
