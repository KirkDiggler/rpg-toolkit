# Run — 2026-12-10 — A refusal names only the words a site may write

Slice: rpg-project#1698, a fix found in review of the held-back words (rpg-project#1697).

## Shipped

- Every refusal sentence the status compiler builds from the table's words or values (`wordsAt`, `topWords`, `changeKinds`, `valueWords`) is built through one `lex`, which is the whole table for a caller below the line (`AllowUnreleased`) and the released words only for a site. Above the line each reads exactly as at `rulebooks/dnd5e/v0.286.8`.
- The sentences affected: the status's own words (unknown word, not an object), a maintenance entry (not an object, one rule per entry, not a maintenance rule), `ends_on`'s values (unknown, not text) and `cannot`'s values (unknown, not a list, empty list). The other lists (change words, `when` words, `when_given` acts) hold no held-back word and are unchanged.
- `Say` reads a status the compiler already accepted, so the sentences it can build use the whole table; none is reachable above the line.

## Mistaken

- #1697 held the words back from `Compile` and `Words()` but left the sentences that list the words on the whole table; a site could be told, in a refusal, about a word it may not write.
