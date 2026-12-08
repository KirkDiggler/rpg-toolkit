# play/game — Design (the WHAT)

**Status:** PROPOSED
**Module:** `github.com/KirkDiggler/rpg-toolkit/play/game` (package `game`)
**Story:** rpg-project#1605, slice S2 (rpg-project#1610). The law above this leaf is `ideas/base-game/design.md` on rpg-project, rulings R2, R6, R12, R20, R22 and R24.

## Scope

A game's definition in the closed step words, and a game in progress: moves
offered by `when` tests over counts handed in, uses, an ask named by an opaque
key that waits for a plain result, scores, and a settle that names winners and
splits the pot.

**Non-goals:** pieces, places and combining (the sibling leaf `play/pieces`); a
turn order (a clock's); a roll, a coin, a die; expressions; publishing.

## Rules

- **R1** — The module MUST depend only on `core` and the standard library. It MUST NOT import a rulebook, `play/pieces`, `play/clock` or any `play/` sibling.
- **R2** — No function takes `context.Context`.
- **R3** — Every function that takes parameters takes one `*XxxInput`, guards nil first and returns `ErrNilInput`; mutating verbs return `(*XxxOutput, error)`. Exemptions: `Done` and `Score`, which return their value, and the persistence pair `ToData` and `Load`.
- **R4** — Every mutating verb returns the milestones it caused, in causal order. The module never publishes or calls back.
- **R5** — Verbs are atomic: on a non-nil error the game is unchanged.
- **R6** — Scores belong to the game in progress. A `Definition` is copied by `New` and `Load` and never changed by play.
- **R7** — No randomness. A roll is an ask; its result arrives from the caller.
- **R8** — State round-trips through `ToData` and `Load`; the definition is configuration and is re-supplied.
- **R9** — `Load` rejects state no verb can produce, wrapping `ErrInvalidData`.
- **R10** — Instances are not safe for concurrent use.

## The closed lists (design R20)

Step words: `setup`, `open`, `turns`, `round`, `repeat`, `settle`. Test kinds:
`holds` (count is exactly N), `empty`, `not-empty`, `players-left` (exactly N),
`reaches` (score is N or more; a per-player score is read for the player asked
about). Winner rules: `lowest`, `highest`. Tie rule: `split`. `Check` refuses
any other word with `ErrUnknownWord`, naming it and listing what may be written.

## Verbs

- `Offered` lists the moves a player may make: each `When` holds against `Counts` and the scores, `Uses` is above zero, a once-per-hand move is not yet made, an `OnTurn` move is for the `Active` player.
- `Apply` makes an offered move: counts `Uses` down, marks a once-per-hand move made, and for a move with an `Ask` returns `Waits`. Until `Answer`, `Apply` and `Settle` return `ErrWaiting` and `Offered` lists nothing, so the list and `Apply` never disagree. `Fold` and `Add` stay allowed; folding the asked player cancels the ask (`AskCancelled`) and `Answer` then returns `ErrNoAsk`.
- `Answer` stores the plain result in the move's `Sets` score for the asker.
- `Done` reads the first `turns` step's `Done` tests. `Fold` takes a player out. `Add` changes a score. `Score` reads one.
- `Settle` pays the pot: one player left wins it all, none left carries it, otherwise the best total wins and each winner gets `pot / winners`, the remainder the carry (the rule of `play/tablegame` `Settle`).

A count a test reads that `Counts` lacks is `ErrInvalidData`, never zero.

## What Check refuses (beyond the closed lists)

A `Pot`, `Carry` or `open` step's `Into` that names a per-player score, so a settle can never lose the pot. A definition with a `settle` step or a `Pot` and no winner rule or no tie rule; a game with neither may leave both empty.
