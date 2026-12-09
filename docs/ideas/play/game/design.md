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
- **R3** — Every function that takes parameters takes one `*XxxInput`, guards nil first and returns `ErrNilInput`; mutating verbs return `(*XxxOutput, error)`. Exemptions: `Score` and `Next`, which return their value, and the persistence pair `ToData` and `Load`.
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

## Running the steps (design R27, R28)

- **R11** — The game keeps where it is: `at`, one step index per nesting level, empty when the hand is over. Entering a `repeat` enters its first inner step.
- **R12** — The game waits on exactly one thing (`Next`): `pay`, `set_up`, `moves`, `ask`, `counts`, `settle` or `hand`. Each is ended only by its verb (`Paid`, `SetUp`, `Apply` then `Advance`, `Answer`, `Advance`, `Settle`, `NextHand`); a verb at any other wait is `ErrNotNow`, naming both waits.
- **R13** — `Offered` lists only the current step's `Moves`, and only at `moves`. `Apply` refuses a move of another step as `ErrNotOffered`, naming the step.
- **R14** — A `turns` step ends a player's go when its `Done` tests hold after `Advance`; a `round` step ends it after an `OnTurn` move. A step ends when every player still in has ended their go or paid, or when its own `Until` holds (read after every verb that can change who is in or a score, with the counts of the call that caused it; a count not handed in makes the test not hold). A `repeat` reads its `Until` each time its last inner step ends.
- **R15** — `Fold` and `Add` are allowed at every wait. Folding the asked player cancels the ask; folding the player whose counts are due drops that wait; either may end a step.
- **R16** — `Settle` splits the step's `From` score; the remainder stays in it. `NextHand` resets `PerHand` scores and keeps the rest (a per-player score stays for a player who stays, starts at `Start` for a new one, is dropped for one who left).
- **R17** — `GameData` saves `Hand`, `At`, `Over`, `Reporting` and `ReportingMove`; `Next` is derived on load. `Load` refuses a position no verb can produce.

- **R18** — The runner always hands back a wait. Nobody still in ends the hand at once, from any step. A `repeat` that ends a whole pass without waiting while its `Until` does not hold ends the hand with `RepeatCouldNotGoOn` (its position), no error. `New` obeys the same two rules.
- **R19** — A go ends only after an `OnTurn` move (and only once); `Check` refuses a `turns` or `round` that offers none. In `Advance`, a count a `Done` or `Until` test reads that was not handed in is `ErrInvalidData`; verbs without counts skip an `Until` count test. A `repeat`'s `Until` is limited to `players-left` and `reaches` on a shared score.
- **R20** — `NextHand` keeps every score that is not per hand for everyone who ever sat (`GameData.Seated`); a player out of a hand is not playing but keeps their scores. `Load` refuses a position the runner would already have left.

## Verbs

- `Offered` lists the moves a player may make: each `When` holds against `Counts` and the scores, `Uses` is above zero, a once-per-hand move is not yet made, an `OnTurn` move is for the `Active` player.
- `Apply` makes an offered move: counts `Uses` down, marks a once-per-hand move made, and for a move with an `Ask` returns `Waits`. Until `Answer`, `Apply` and `Settle` return `ErrWaiting` and `Offered` lists nothing, so the list and `Apply` never disagree. `Fold` and `Add` stay allowed; folding the asked player cancels the ask (`AskCancelled`) and `Answer` then returns `ErrNoAsk`.
- `Answer` stores the plain result in the move's `Sets` score for the asker. When the move writes `OutBelow` (a shared score) and the result is below it, the asker is out: `AskFailed` then `PlayerFolded`, nobody waits on their counts, and the step may end. Nothing else is compared (no arithmetic, no comparison between two players).
- `Advance` takes the counts after a move and ends a go or a step. `Paid`, `SetUp` and `Settle` end their waits. `NextHand` and `EndHand` move between hands. `Fold` takes a player out, `Add` changes a score, `Score` reads one.
- `Settle` pays out the settle step's `From` score: one player left wins it all, none left leaves it whole, otherwise the best total wins and each winner gets `pot / winners`, the remainder the carry (the rule of `play/tablegame` `Settle`).

A count a test reads that `Counts` lacks is `ErrInvalidData`, never zero.

## Out below, and raise (S19b)

- **R21** — `Move.OutBelow` names a shared score. `Answer` below it folds the asking player (`AskFailed`, `PlayerFolded`, in that order, after `AskAnswered`); at or above it the player stays in and the game waits on their counts as before. If it leaves nobody in, the hand is over at once (R18): no settle runs and a shared score such as the pot stays for the next hand.
- **R22** — `Step.Raise` is a list of `{score, amount}` on a `repeat`: each time its inner steps begin again, every named shared score is raised by its fixed amount (`ScoreChanged`). The first pass is not a raise, and a repeat that ends or cannot go on does not raise. A raised score is a score, so it is saved in `GameData.Shared` and `GameData` is unchanged; both new fields omit when empty in a definition.

The drinking contest is these two plus existing words: `open` (the stake), a `repeat` of one `round` of an `OnTurn` move that asks, with `Raise` on the shared `dc` and `Until` of one player left, then `settle`. All its numbers are placeholders.

## Seating between hands, and a game with no hand yet (S19b2)

- **R23** — `Seat` sits a player at a game with no hand open: they join the seated with every per-player score at its `Start` (`PlayerSeated`), and `Players` does not change; `NextHand` still names who plays, and keeps a non-per-hand score they were given in between. It needs the hand over: mid-hand is `ErrNotNow` naming both waits (a seat mid-hand would give a score to someone the hand's steps never counted); a player already seated or the zero ID is `ErrBadPlayer` (a seated player keeps their scores). This lets a table hold a per-player mark for a member who has not yet been in a hand.
- **R24** — `NewTable` makes a game with no hand: it waits on `hand`, and `NextHand` starts hand 1 (`HandStarted` with no `HandEnded`). Its saved shape is `GameData` with `Hand` 0, no `Players` and no `At`; `players` and `seated` now omit when empty, and no new field exists. `Load` accepts `Hand` 0 only with no players and no step, and a begun hand (`Hand` 1 or more) only with players, so an earlier save (always `Hand` 1 or more, with players) loads as it did and is never read as a table.

## Requests (S20a; rulings 35 and 36 on rpg-project#851)

- **R25** — The game asks its host through one shape, `Request{Kind, Body}`: a kind word and a body of JSON bytes the game never reads. `Move.Ask` is a `*Request`. The kind is the ask's key (`Ask.Key`, `Answer`, the saved ask and the ask milestones are as they were); the body is held from the definition and handed back byte for byte in `ApplyOutput.Waits` and the wait, as a copy. A body is a JSON object, or absent (omitted, or `null`, which is handed back as none). A body is never saved: `GameData` has no new bytes, and `Load` takes it from the definition.
- **R26** — `Definition.On` is a list of `Effect{Moment, Move, To, Request}`. When a verb causes a milestone of kind `Moment`, its output's `Requested` lists `{Player, Request}` for `To`: `the_player` (the milestone's player) or `everyone_in` (each player in at that moment, in hand order: a player put out is in for their `ask_failed` and out from their `player_folded`; `hand_ended` has the lineup of the hand that ended and `hand_started` the lineup of the one that began). Order is causal, then the order written; `Move`, when set, limits an `ask_answered` or `ask_failed` effect to that move's ask. The moments are a closed list: `ask_answered`, `ask_failed`, `player_folded`, `go_ended`, `step_started`, `step_ended`, `hand_started`, `hand_ended`, `paid`, `settled`. `New` returns no output, so a moment it causes (hand 1's start) hands back nothing; `NewTable` then `NextHand` does.
- **R27** — The game stays a leaf: it does not know what a kind means, who answers it, or what the body says. What a kind does, and who is told of a roll's working, belong to the host.

## What Check refuses (beyond the closed lists)

No steps. A step field on a word that does not carry it (`cost` on `turns`, `moves` on `settle`), naming both. An `open` with no `cost` or shared `into`; a `setup` with no `do`; a `turns` with no `done`; a `repeat` with no `steps` or `until`; a `settle` with no shared `from`. A request (a move's ask or an effect's) with no kind, or a body that is not a JSON object (no body is allowed). An effect on a moment, or to a receiver, off the closed lists, naming a move the game lacks, a moment that carries none, a move with no ask, or (for `ask_failed`) a move with no `out_below` (an effect that could never fire), or to `the_player` on a moment that names no player. A step offering a move the game lacks, and a move no step offers. A reaches test in an `until` that reads a per-player score. An `OutBelow` that names no score, a per-player score, or sits on a move with no `ask`. A `raise` on any word but `repeat`, or one that names no score, a per-player score, or an amount not above zero. A game with a `settle` step and no winner or tie rule; a game with no settle step may leave both empty.
