# Run — 2026-12-31 — Classes to level 3: a long rest has two moments (status half)

Slice [rpg-project#2048](https://github.com/KirkDiggler/rpg-project/issues/2048) of story [rpg-project#1949](https://github.com/KirkDiggler/rpg-project/issues/1949). Base: rpg-toolkit#3215's head [`988ddfd9c`](https://github.com/KirkDiggler/rpg-toolkit/commit/988ddfd9c), because the test this flips lives there. Module `rulebooks/dnd5e` only.

## Shipped

- `status.LongRestFinished` (`long_rest_finished`, "when it finishes a long rest"): finishing a long rest, a word an effect or an ending may name.
- `status.LongRest` documented as the long rest passing. Every rest ending is on it, and it gives nothing back.
- Exhaustion's drain (`rests`) and its `rested` ending moved from `long_rest` to `long_rest_finished`.
- The waiting test flipped: `TestTheRestPassingEndsTheRageAndOnlyItsFinishTakesExhaustion`.

## Decided

- **The order is resolution's; the words are the rulebook's.** Resolution cannot put the drain after a rage's ending while both answer one subject. Hearing `long_rest` twice would end things twice, and naming exhaustion in resolution is a special case. So the rulebook gets one subject, and resolution hears it second (the next PR).
- **Only the long rest splits.** Nothing recovers on a short rest's finish today. `ShortRestFinished` waits for its first use (Arcane Recovery, Song of Rest).
- **Sneak Attack's once-per mark stays on `long_rest`.** It is order-free today, because nothing can spend it between the two hearings.
- **The pools' refill word `"long_rest"` is unchanged.** It names a pool refill line, not a status hearing.

## Found

- **The window between this tag and resolution's PR.** A build that pins this rulebook with the old resolution hears no finish, so exhaustion would not drain on a long rest. Resolution's PR follows at once. Only resolution raises a rest subject (checked: rpg-api, rpg-dnd5e-web, rpg-project, rpg-game-assets, rpg-deployment, rpg-api-protos, and this repository outside `status`).
- Mutants, each tried and restored, all killed:
  - the drain back on `long_rest`;
  - the ending back on `long_rest`;
  - the drain on both subjects;
  - the ending on both subjects;
  - no words for the subject;
  - the subject missing from the word set.

— platform agent, on behalf of KirkDiggler
