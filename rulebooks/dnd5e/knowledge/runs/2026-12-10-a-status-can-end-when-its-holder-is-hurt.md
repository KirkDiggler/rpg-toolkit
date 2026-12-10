# Run — 2026-12-10 — A status can end when its holder is hurt

Slice: step 8 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1690](https://github.com/KirkDiggler/rpg-project/issues/1690). Low level only.

## Shipped

- The `end_on` part allows the `damage_received` beat (about its holder). An author's `ends_on: hurt` becomes `{"beat":"damage_received","reason":"hurt"}`; it says itself ("ends when its holder is hurt" / "when its holder is hurt").
- Two stories: `hurt_ends_it`, and `asleep_until_hurt_or_shaken`, told from pieces that exist (Asleep ends at a rest, when hurt, or when given `shaken`; Shaken is a name only that ends at its holder's next turn).
- Bench happenings `hitForNothing` and `turnStarts`.

## Decided

- Hurt means damage that landed: the beat itself drops an event whose amount is zero or less (`effects/vocabulary.go`), so nothing new was needed. Only its own holder's hurt ends it; any amount, kind, or source.

## Found

- A hit that drops its holder to zero is ONE damage event that fires both beats, so it also hurts. A status that ends only on dropped-to-zero is not ended by a hit that merely hurts, but a status that ends when hurt IS ended by a hit that drops to zero; the behaviour test that publishes every neighbouring beat skips that one neighbour for `hurt`.
- A status with both endings gives the reason of the ending written first (the parts are held in the order written, and the assembly ends once): `hurt` first gives `hurt`, `dropped to zero` first gives `dropped_to_zero`.

## Mistaken

- None.
