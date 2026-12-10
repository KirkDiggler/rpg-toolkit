# Run — 2026-12-11 — An author's status can be kept by concentration

Slice: step 1 of 4 of [rpg-project#1670](https://github.com/KirkDiggler/rpg-project/issues/1670), slice issue [rpg-project#1708](https://github.com/KirkDiggler/rpg-project/issues/1708). Rules level only: nothing in `resolution`, `encounter` or `session`.

## Shipped

- An author's maintenance word `concentration: constitution`. `status.Compile` turns it into the existing `concentration` part, with no parameters, ending the whole giving, as a spell's maintenance carries it. The part is unchanged.
- Who concentrates follows from who holds the giving's own record: the giver for a status kept up by its giver, the receiver for any other. One concentration word per status, refused by this package's own sentence; it may sit beside every other ending and a giver's numbers; a name-only status may be kept by it.
- It is held back from sites from its first commit: one more line in `heldBack`, nothing in `Words()`.
- The bench answers a hit's follow-up with the next die the story gives (a failure ends what the follow-up says ends, as the resolution's `runFollowUps` and `publishRemoval` do), and ends an older concentration of the same keeper before delivering the new giving (`PreparedApplication.Replacement()`, reason `recast`). Each says so in a line at the foot of the story. Six stories.

## Decided

- The save is written with the word, so the next step needs no new shape; `constitution` is its only value.

## Found

- A hit that drops the keeper to zero asks nothing: the part ends by its own recipe (`caster_down`). A story says so.
- A receiver who concentrates on its own status holds two records of one giving that the rules name differently ("Concentrating on Focus" and "Focus"), so a story tells two endings.
- The part's words were written for spells: "lets go" suggests a choice the rules do not have.

## Mistaken

- None.
