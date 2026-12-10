# Run — 2026-12-10 — A status can be kept up by its giver

Slice: step 12 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1696](https://github.com/KirkDiggler/rpg-project/issues/1696). Low level only: the resolution putting the record on the real giver is a later slice.

## Shipped

- An author's word `kept_by: giver`. `status.Compile` writes the definition's coordinator as `user` and adds `until_empty` to the giving's maintenance; `CompileOutput.KeptByGiver` says it. Without the word: exactly today's output.
- What ends it is the keeper's: the giving's own record sits on the giver with every ending the author wrote, so `hurt`, `rest`, `dropped to zero` and the rest are about the keeper. No part changed.
- It says itself ("It is kept up by the one who gave it: what ends it is its keeper's."), and `Display.Keeper` on a receiver's record names the member who keeps it (empty when the holder keeps its own).
- The bench gives from one member to another (`givesFrom`), prints what a member "keeps up" and for whom, "Kept up by <name>" on a receiver's line, and says "its keeper" where the rules say "its holder" for the keeper's own record. A bench may now be about other members than Alice and Bob (`runStoryWith`).

## Decided

- `until_empty` is needed: a receiver's record can be removed on its own (a host's removal, a dispel, a departure), and nothing else ends a giving whose last receiver has gone; without it the keeper would hold the giving's record, with its endings, for nobody.
- "Given X" still means being a recipient: the keeper's own record's event is about the keeper and is not heard (`givenAsRecipient`), so a keeper is not given what she keeps. Shown by a story.

## Found

- A receiver's record's ending, told by name, read as the receiver's ("ends on Alice: hurt") when it was the keeper who was hurt; the bench says "Kathy, who kept it up, ended it: hurt".

## Mistaken

- None.
