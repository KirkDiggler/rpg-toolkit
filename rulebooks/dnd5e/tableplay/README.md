# tableplay

The table is the place where a written game meets seats, coin, a rulebook and
viewers. A site writes a game in keys. This package plays it at a table of
guards and players.

Authors write the game: [`dungeonspec/games.md`](../encounter/dungeonspec/games.md).
This page is a guided reading of the code that plays it.

## 1. What the table is

The table owns:

- **Seats.** Up to eight, guards and players together (`maxSeats`), the button,
  who sits out, who is barred, whether the table is closed.
- **Coin.** A stake in, winnings out. It holds no coin. Every payment and every
  coin read is a request its host answers.
- **The cup.** For a game of pieces: the one roll under a cup, its time stamp
  and its beat.
- **Guards.** A guard sits in a seat and is played by the table: told things,
  asked what he does, answered by his rows or by a default.
- **Views.** What each seat, and a bystander, may see.
- **The story.** `Step` values in causal order, each with the audience it is told
  to.

The table does not own:

- **The base game.** `play/game` holds a game's definition and a game in
  progress. `play/pieces` holds pieces and the places they lie in. `play/clock`
  holds whose go it is.
- **The hand engine.** `internal/handplay` drives those three together for one
  table. Everything in a hand goes through its `Table`.
- **The rulebook.** The table never rolls a skill, reads a sheet or builds a
  status. It asks the host a request of a kind and the host answers.
- **Dice.** Faces arrive from a `Roller` the caller hands in.
- **Time.** The host sets `At` on a verb. A value a client sent is never read.

A verb holds no state between calls. It takes a `SittingData`, returns a new one,
the `Step` values that happened and the `WalletChange` values the host must apply.
It never changes the data it was given. A refused verb changes nothing.

## 2. Reading order

Read in this order. Each entry names the file and what it holds.

1. **`settings.go`: `Settings`, `Game`, `GameRules`, `SittingData`.** `Settings` is
   one authored table. `Game` is `{ID, Name, Slots, RollBeatSeconds, Words, Authored}`.
   `Authored` is the written game as the rules the table plays it by. Nothing of
   the game's dice, moves or scores is stored beside it. `SittingData` is
   everything that changes. `Game.Words` holds the author's names for the pot, the
   hand, the button and the turn (`Forms`: `one`, `many`, `a`), carried as written
   and left out of the saved bytes when none are written. The table derives no
   plural, article or capital from a name. `checkWords` refuses, by name and at every
   door (`WrittenGame`, `NewSitting` and a load, through `rulesOf`). Each sentence
   below is the table's own:
   - a thing outside `pot`, `hand`, `button` and `turn`:
     ``the game's words name "table", and the things a game names are button, hand, pot and turn: remove it``;
   - `many` or `a` on the pot, the button or the turn, which take `one` only:
     ``the game's word for the pot writes `many`, and the pot takes `one` only: remove it``;
   - a form with a control or format character (a line break, a tab, a zero-width space, a byte order mark; the Unicode categories Cc and Cf):
     ``the game's `one` form for the pot, "kit\nty", holds a character that cannot be shown (a line break, a tab, a zero-width space or the like): write plain letters``;
   - a `one` or `many` that is blank:
     ``the game's `one` form for the pot is blank: write the word, or leave the form out``;
   - a `one` or `many` that starts or ends with white space:
     ``the game's `one` form for the pot, " kitty", has white space at its start or end: write the word with none``;
   - a thing with no `one`: ``the game's word for the pot has no `one`: write `pot: { one: <word> }` ``;
   - a `hand` without `many` and `a`:
     ``the game's word for the hand is written without `many` and `a`: write `hand: { one: <word>, many: <plural>, a: <the word after "a", as "a round"> }` ``;
   - a `one` or `many` whose first word is "the", "a" or "an", in any case:
     ``the game's word "the kitty" for the pot begins with an article, and the table's sentence keeps its own: write the bare noun in `one` ``;
   - an `a` that does not begin with a lower-case "a " or "an ":
     ``the game's `a` form for the hand, "An innings", does not begin with a lower-case "a " or "an ": write the word as it follows an article, as "a round"``;
   - an `a` with nothing after its article:
     ``the game's `a` form for the hand, "a ", has no word after its article: write the word as it follows an article, as "a round"``;
   - an `a` with white space after its article beyond the one space, or at its end:
     ``the game's `a` form for the hand, "a  round", has white space after its article beyond the one space, or at its end: write the word as "a round"``;
   - an `a` with a second article after its article:
     ``the game's `a` form for the hand, "a the round", has a second article after its article: write the bare noun after the one article, as "a round"``.

   The words are public: every view carries
   them with the game, a step's view included.
2. **`written.go`: `WrittenGame`.** Turns the compiled written game (as JSON) into
   a `Game`. It reads the keys into its own structs, refuses a key it does not
   know, and for a game of pieces calls `cupShape` and adds the table's own
   scores. This package does not import the compiler.
3. **`settings.go`: `NewSitting`, `checkSettings`; `definition.go`: `rulesOf`.**
   `NewSitting` starts a table: every guard sits in seat order and the first takes
   the button. `checkSettings` refuses settings the table cannot play (`ErrBadSettings`).
   `rulesOf` builds the rules a `handplay.Table` is made from: `cupRules` for a game
   with pieces, `authoredRules` for a game with none.
4. **`sitting.go`: `openTable`, `load`, `save`.** `openTable` loads the table of a
   sitting and refuses a sitting no verb could have produced. It builds the rules
   once per load and the table keeps them (`handplay.Table.Rules()`); every read
   of the game's moves and scores goes through that copy. `TestAVerbBuildsTheRulesOfItsTableOnce`
   pins it.
5. **The verbs.** Each takes `Data`, `Member` and a `Host`, and returns the new
   data.
   - `sitting.go`: `Sit`, `Leave`, `SitOut` (`Out: false` sits in).
   - `moves.go`: `Deal`, `Roll`, `Keep`, `Show`.
   - `watch.go`: `Watch`, `Turn`.
   - `play.go`: `Play`, the one verb that makes a move of a game with no pieces.
   - `playon.go`: `PlayOn`, the nudge that carries a guard's go on after his wait.
   - `tools.go`: `FoldSeat`, `Unseat`, `Bar`, `Unbar`, `Award`, `Fine`, `CallOff`,
     `Close`, `Reopen`. They act on a table from outside a seat.
6. **`door.go`: coin and uses.** The stake, a fine and a face-turning move's use
   are `pay` requests (`payCoin`, `payUse`). A guard's coin is a `coin_held` read.
   `gameBudget` lets the host spend the hand's `<move>-uses` score.
7. **`host.go`, `kinds.go`, `registry.go`: the host and its kinds.** `Host` has
   four methods: `Kinds`, `Read`, `Would`, `Do`. A *read* kind changes nothing
   (`skill_check`, `saving_throw`, `passive_score`, `remake_at_disadvantage`,
   `coin_held`). A *change* kind is asked "would you?" before any roll and "do it"
   after (`pay`, `give_status`). `checkKinds` refuses, by name, a host that does not
   answer a kind the table or the game asks. A move's `asks` becomes a request of
   one of these kinds; an effect's `give` becomes a `give_status` request. See
   section 5.
8. **`status.go`: effects.** `wouldEffects` asks the host "would you?" for every
   change a move's failing may ask, before the roll. `doEffects` makes them after.
   A refusal after the roll does not undo the failed save: it is a record-only
   `StepStatusRefused`.
9. **`facts.go`: `factsOf`; `view.go`: `View.Facts`.** `factsOf` reads a game's
   dice off the written game: how many each seat starts with, the faces and their
   values, the keep floor, which end wins, and the face-turning moves. `View.Facts`
   (`GameFacts`) carries the same values to a reader once, so nothing downstream
   derives them. A game with no pieces has no facts.
10. **`view.go`: `View`, `ViewOf`, `ViewFor`, `buildView`.** `ViewOf` is the whole
    truth for a read. `ViewFor` is one seat's eyes and adds `Offered` (the moves that
    seat may make now) and `WatchingNext`. A step's view is public. A game with no
    pieces lists its scores in `View.Scores`. A game with pieces lists none.
11. **`steps.go`, `result.go`: the story.** `StepKind` names what happened. A step
    has `Told` (who hears it, empty for everyone) and `RecordOnly` (the record keeps
    it and no one is told). `HandResult` is one closed hand; a sitting keeps the
    newest `maxResults`.
12. **`teller.go`, `tell.go`, `answer.go`, `guard.go`: guards.** `Teller.Tell`
    carries a `Telling` to a guard's machine and returns a `Told`. `answer.go` reads
    his answer (`keep`, `make`, `watch`) and judges it with `CheckAnswer`. `guard.go`
    plays his go: his default keep is `guardPicks` (the best two scores), and in a
    game with no pieces `playAuthored` asks his machine which move to make
    (`chosenMove`) and, when it names none he can make, plays the default
    (`defaultMove`): the first on-turn move he can make.
13. **`moments.go`, `words.go`: words and notices.** `Moments` lists what a guard
    is told. `NoticesFor` lists the numbers a row may read. `Words` is the table as
    a sender for the encounter: it decodes a row, checks it against the games at
    the site (`CheckRow`) and says it in words.
    The moments a guard is told (`Moments`, and `Moment.AsksAt` per game). `turn` is
    `table-turn` in a row:

    | Moment | Told | Asks at a game of pieces | Asks at a game with no pieces |
    |---|---|---|---|
    | `dealing` | a hand is being dealt, before his stake (`Deal`, `moves.go`) | no | no |
    | `dealt` | he is dealt in (`guardDealt`) | yes: he may watch | never told |
    | `rolled` | his roll under the cup (`guardRolled`) | yes: keep, make (a watch is skipped and recorded) | never told |
    | `turn` | the turn has come to him (`playAuthored` at a game with no pieces; before each roll at a game of pieces) | no | yes: the move he makes |
    | `sat` | someone sat down (`tell.go`) | no | no |
    | `caught` | he saw a die turned and his own score beat it (`tellTurn`, `watch.go`) | no | never told: no die is turned |

    A guard whose go is played with no `Teller` is asked nothing, and no line says what
    his row did or that the default was played; only a fold is recorded, as it is with
    one (`folded: his go did not end after 20 askings`, `folded: no default move: …`).
    With a `Teller`, the record keeps `StepMoved` steps, `RecordOnly`
    (`noteMoved`). At a game with no pieces: `skipped <move>: <why>`, `played the
    default: <move>`, `folded: <why>` and, for a row that carries a `watch` or a `keep`
    beside its make (the site check refuses both there), `skipped the watch and the
    keep: his go has none`; a move his row chose leaves no line. At a game
    of pieces: what his row did (`made <move> on his <pick> die`, `kept`, `watches`), what
    it skipped (`skipped the watch: it is decided before the first roll` at `rolled`,
    `skipped the turn and the keep: nothing is rolled yet` at `dealt`), and `fell back to
    keeping the best two: <why>`.

14. **`errors.go`: sentinels.** Every refusal is an `Err*`. The sentences a player
    reads for them live in the session: `tableSentences` in
    `rulebooks/dnd5e/session/table_sentences.go`.

## 3. What is general

A game with no pieces is played entirely from its written steps. The drinking
contest is one. It needs no code of its own.

`Game.pieceless()` is true when `Authored` holds no piece source. Then:

- `rulesOf` calls `authoredRules`, which takes the game as it stands and adds
  nothing to it.
- The steps run in `play/game` through `handplay`: `open` takes the stake,
  `repeat` and `round` give every seat in a go, `settle` pays the pot out.
- A move is made with `Play`. It must ask something (`playableIn` refuses a
  move that asks nothing with `ErrNotPlayable`). The ask is read from the host,
  the total is answered to the game, and the game judges it: `sets` keeps the
  total, `outBelow` puts the seat out when it falls below the named score.
- A failed ask may give a status: an `on` effect (`ask_failed`, a named move, for
  the player) becomes a `give_status` request (`status.go`).
- A guard plays through the verb that left him the turn (`playAuthored`). He is
  told his turn (`MomentTurn`), and in a game with no pieces the telling ASKS
  (`Moment.AsksAt`): his own machine chooses his move. Each asking lands on his
  machine as a fresh `table-turn`, so in a go that takes several moves his machine
  steps once per MOVE (a transition `on: table-turn` fires on every move), as it
  does once per roll at a game of pieces. Which row his machine's list gives is not
  the table's choice: every row whose `when` holds is a candidate and one is drawn by
  weight (a row with no `weight` weighs 1, so rows weigh against each other as written; `weight: 0` never fires), unless the list says `select: first`, which takes
  the first row that holds, in the order written, and rolls no die (`mind/behavior`;
  the rules are in `rulebooks/dnd5e/encounter/dungeonspec/games.md`, section 4). A row `make: { <move>: {} }`
  names a move the game lists that `Play` can make (the empty body is the whole
  row: `pick` and `to` belong to a face-turning move only). It is carried out
  through the one path a player's `Play` uses, after the checks the default runs
  (`firstMakeable`): offered him now, `Play` accepts it, the host answers the kinds
  its failing ask names and would make those changes. A row that is ILLEGAL for the
  game (a move the game lacks, a pick on a move that moves no piece, a move not made
  on a turn) is refused when the site loads, not skipped here: the skip is for a move
  he cannot make RIGHT NOW (not offered him, or the host would refuse it). Such a
  row is skipped, the record says `skipped <move>: <why>`, and the
  default is played. He is put out only when the default has no move either. With no answer the default is played: the first
  on-turn move the game lists that moves no piece and the host would allow
  (`defaultMove`), and, when a `Teller` was asked, the record says `played the
  default: <move>`. A game of pieces' `turn` does not ask.
- THE ONE FILTER (`guardMakes`): a move a guard makes on his go, by the default or
  by a row, is made on a turn (so it ends his go) and moves no piece; a row that
  names another is refused at load, and one that bypassed the load is skipped with
  its reason and the default played. A guard's go makes ONE move per asking, and
  while it is still his go his machine is asked AGAIN (a `turns` step done at a
  score takes several drinks, as a player would move again). A go that can never
  end is bounded: past `maxGoAskings` (20, a placeholder of ours) he is put out and
  the record says `folded: his go did not end after 20 askings`.
- `make` is judged against the game by `CheckAnswer`. The refusals, by name:
  `` `make` drink takes no pick and no faces: it moves no piece ``;
  `` `make` "sing": game "liars-toast" has no such move to make (it has: <the game's moves>) ``;
  `` `make` Palm turns a face, and needs a pick and the faces (`pick` and `to`) ``;
  `` `make` names 2 moves; it names exactly one ``;
  `` `make` second is not a move a row can make: it is not made on a turn, so it never ends his go (a row may name: <the game's moves>) ``, with `second` a placeholder for the move's name.
- The view lists the game's scores (`scoresOf`), and a hand's result keeps them
  (`closingScores`). Rows read each score by its name (`scoreNumbers`).
- `checkEffects` accepts two shapes, which the table carries out, and refuses every other by name:
  `moment: ask_failed` and `to: the_player` on a named move, and
  `moment: steps_ended` and `to: everyone_in` with no move (see "The hand's
  ending" below). It runs at every door: `WrittenGame`,
  `NewSitting` and a load (`cupRules`, `authoredRules`). `checkPotEnds` refuses a
  step that ends on the pot's score. Both hold for every game.
- A game with no pieces has no totals to rank: every seat's total is zero
  (`internal/handplay/doc.go`). The contest settles with one seat left.

### A table whose game names no pot

A game that names no pot (it has no `open` and no `settle` step) is played at a table
with no stake and no guard. `checkSettings` accepts a stake of exactly 0 and refuses any
other, by name, since a stake there would never be charged; a game with a pot is refused a
stake under one copper and no guard seat, as before. Guard seats may still be written and
are seated as for any table. With no guard seat the sitting starts with no button, and the
first player to sit takes it; with guard seats it starts at the first, as before. The button
then passes from seat to seat as it does at any table, and a deal orders the seats from it.

A deal asks nobody whether they can pay: every seat that would be a deal candidate, a guard
included, is dealt in, and a seat sitting out stays out. A hand still needs two seats; the
sentence for a game with no pot does not mention a stake. Calling a hand off returns no coin
and tells no refund: the hand is called off, and no payment step or wallet change is made.
The view of such a table shows a stake of 0 and a carry of 0, and adds no field.

### The hand's ending

An effect on `steps_ended` may carry `when`, a list of score tests (`{ score, reaches }` or
`{ score, below }`) that must all hold for its request to be handed back; the game's
check refuses any other test by naming the effect. An effect on `ask_failed` takes no
`when`: the table gives a failed ask's status whenever the ask fails, and `checkEffects`
refuses a `when` there. An effect on `moment: steps_ended`
with `to: everyone_in` and no `move` gives its status to each seat that was in when the
hand's steps ended and whose `when` holds. The game hands the requests back in order, and
the table asks the host for each (`give_status`) after the verb that ended the steps:
the last roll's answer (a player's or a guard's), a fold or leave of the last seat due, and an
answer that puts the last seat out. A hand called off (`CallOff`, `EndHand`) ends no steps
by play and gives no ending, and a hand everyone left gives none either. An award, a fine and a call-off carry out no ending: if the game ever ended its steps in one, the verb fails by name rather than dropping the request. Each ending is
carried out once: the requests are never saved, so a load and a later verb do not ask again.

Which ending applies is not known before the last roll, so the table does not ask "would
you?" of an ending's status first, as it does for a failed roll's. A host refusal or
fault of one seat's status is told as a failed roll's is, as a record-only
`StepStatusRefused`; it does not stop the other seats' statuses and does not undo the hand,
which is closed and counted. A status that applied nothing is a record-only
`StepNothingApplied`. A status given is told to no one by the table: the host that gave it
tells its own.

### A group step, the edge and the group's result

An author may write `group: { of, method, beats, into }` as a step. After a round in
which each seat's move asked the host for a roll and `sets` kept it in the per-player
score `of`, the step combines those rolls by `method` (`best` or `total`), reads the
result against the shared score `beats`, and raises the shared score `into` by 1 when it
is reached. An unknown `method` is refused by the game's own check, which names the
methods. A written test may also be `{ score: <name>, below: <n> }`, which holds when the
score is under `n`, beside `reaches`.

The roll's modifier reaches the game as the edge: `Reading.Edge` is a number the host
gives to break a tie between equal totals, and the table hands it on to the game's answer
and never reads it. Under `best` a tie goes to the higher edge, and a tie after that to
the earlier roll.

Every seat is told the result with one `StepGroupResolved` step (`group_resolved`),
after the last roll's `saved` step of the round and before the next turn: `Seat` is the
winner (empty for `total`, or when nobody rolled), `Total` the result, `Method` how the
rolls were combined, `Target` the value of the score the result was read against at the
moment it was read (left out when 0) and `Met` whether the result reached it (left out
when false). The edge reaches the game on every path that answers an ask from a host
reading: a move's `Play`, a guard's go, a watch and a cheat's turn. A guard's machine is
told nothing new.

A game that names no pot (it has no `open` and no `settle` step) takes no payment at its
deal; a game with a `settle` and no `open` still names a pot and is refused at the deal as
before. A hand of such a game that ends with its last step closes with no payout: the hand
is counted, its scores are kept as its result, and the button passes to the next seat. A
written test may name `reaches` or `below`, not both, and a step that ends on the pot's
score is refused for either.

What the table still does for any game: it takes the stake through the host,
pays winners as `WalletChange` values, passes the button, keeps the seats and
the results, and keeps the story and its audiences.

## 4. What is Lady's Favor's shape

A game with pieces is played by the table's cup code. The written game supplies
the numbers and the words. The table's Go supplies the shape. This section lists
every behaviour that lives in Go and not in the written game.

### 4.1 The fixed shape

`cupShape` (`written.go`) judges the compiled game. `cupRules` (`definition.go`)
runs it at every door: `WrittenGame`, `NewSitting` and a load. A game that does
not match is `ErrBadSettings` with the reason. The shape:

- **Four places by name:** `unrolled`, `cup`, `showing`, `kept` (`cupPlaces`;
  constants `placeCold`, `placeCup`, `placeShown`, `placeKept`).
- **Four moves by name:** `roll`, `show`, `keep`, `watch` (`cupMoves`), and a
  score named `watch`.
- **One kind of piece**, dealt once to each player.
- **`roll`** is `does: { roll: unrolled, into: cup }`, offered when the cup is
  empty, `showing` is empty and `unrolled` is not empty.
- **`show`** is `does: { reveal: cup, into: showing }`, offered when the cup is
  not empty.
- **`keep`** is `does: { move: showing, into: kept, rest: unrolled }`, offered when
  `showing` is not empty. Its `atLeast` is read, not fixed.
- **`roll`, `show` and `keep`** are on the seat's own go (`onYourTurn: true`).
- **`watch`** is once a hand, asks the skill `perception` and sets the score
  `watch`.
- **A face-turning move** asks a skill (`asks: { skill: ... }`).
- **The pieces dealt equal the pieces a go keeps** (`doneWhen: place kept holds N`).
- **Slots** are written on `kept` only, one for each die dealt.
- **The words the cup rules never read are refused by name** (`cupWordsRead`, run by
  `cupShape` at every door, a load included), with what to remove: `sets` or `asks`
  on `roll`, `show` or `keep`; `oncePerHand` on `roll`, `show`, `keep` or a
  face-turning move; `outBelow`, `sets` or `onYourTurn` on a face-turning move;
  `when`, `onYourTurn`, `does` or `outBelow` on `watch`; any other move that asks a
  roll and moves no piece; and a `winner` with no `of` or with an `of` other than `kept`.
  `pays` on a move that turns no face, and slots that are not as many as the dice,
  are refused when the game is built (`WrittenGame`); a game with no pieces refuses
  `pays` and `showBeatSeconds` there too (`pielessWordsRead`).
- **A face-turning move's uses**: a score `<move>-uses` with `pays: { <move>-uses: 1 }`
  on the move, both or neither.

### 4.2 Behaviour in Go

| Behaviour | Where |
|---|---|
| The dice: how many, the faces and values, the keep floor, low wins, read off the first piece source and the `keep` move | `factsOf`, `diceFacts.check` in `facts.go` |
| Rolling the unkept dice: `Dice - kept` dice of `Sides` sides, from the `Roller` | `Roll` in `moves.go`; a guard's roll in `playOn` in `guard.go` |
| Every roll goes under the cup, stamped with the host's clock; faces go to the roller, the table is told a roll is down (`StepRolled`, `StepCupped`) | `rollUnderCup` in `moves.go`, `Cup` in `settings.go` |
| The keep floor: a keep takes at least `min(KeepAtLeast, faces showing)` dice | `checkKeep`, `keepFloor` in `moves.go` |
| The refusals of a roll, a pick and a keep: `ErrMustRoll`, `ErrMustKeep`, `ErrBadPick`, `ErrKeepTooFew`, `ErrBadFace`, `ErrBadDice` | `errors.go`, `oldName` in `moves.go` |
| The beat: a roll stays under the cup for `showBeatSeconds` before it is shown; `Show` refuses sooner with `ErrBeatNotPassed`; a game with no beat has none | `Show` in `moves.go`, `beatOf`, `Cup.notBefore` in `settings.go` |
| The tell on a slow lift: a roll shown after twice the beat is marked `Step.Slow` | `Show`, `Cup.slowAfter` |
| A guard's roll waits under his cup for the same beat; `PlayOn` carries his go on once it has passed, and does nothing, without a refusal, when nothing is due | `playOn`, `resume` in `guard.go`; `PlayOn`, `guardWaitOver` in `playon.go` |
| With no player seated nothing waits: a guard's go is played through inside the verb | `playerSeated` in `guard.go` |
| The watch: one `perception` roll a hand through the host; at disadvantage once the seat has made any face-turning move this hand (`both`, `bothName`); told to the watcher alone, record-only for a guard | `Watch`, `work.watch` in `watch.go` |
| The mark between hands: `Watch` between hands raises the table's `watch-next` score and rolls nothing; `Deal` rolls each marked seat's watch and spends the mark (`watch-marked` records it came from the mark) | `markNext`, `watchMarked` in `watch.go` |
| The working of a watch roll is kept in `SittingData.WatchRolls` so it can be made again | `holdWorking` |
| A face-turning move (a "cheat"): the move's own rule judges the die and face, the host is asked whether it would pay one use, the die turns, the skill is rolled through the host, a standing watch is re-made at disadvantage on the seat's first turn (`remake_at_disadvantage`) | `Turn`, `cheatMade` in `watch.go` |
| Uses: `<move>-uses` counts down by one per turn, paid through the host; `ErrAlreadyTurned` at none left. A move with no `<move>-uses` score has no limit | `mayCheat` in `watch.go`, `payUse` in `door.go` |
| The count of each face-turning move made this hand, `<move>-made`, the game's own record of who has turned | `madeScore` in `definition.go`, `made`, `madeAny` |
| The catch: every other seat is scored by its watch roll, else its passive perception (`passive_score`); a score higher than the turn's total beats it, a tie goes to the turner | `compare` in `watch.go` |
| What a catch tells: `StepTurned` to the turner, `StepCompared` record-only, `StepSpotted` to each player who beat the turn (shareable unless `sharing: own`), `MomentCaught` to each guard who beat it, and a note when `caughtTopic` is written | `tellTurn` in `watch.go` |
| A guard's default keep: every die scoring one of the best two distinct scores, else the best die, topped up to the floor | `guardPicks`, `keepBest` in `guard.go` |
| A guard's row: `keep`, `make`, `watch`; a turn is open only while `<move>-uses` is above zero; a turn the table cannot make is skipped and recorded | `answer.go` (`AnswerOpen`, `checkMake`), `guardRolled` in `tell.go`, `makeMove`, `rowTarget` in `watch.go` |
| A guard decides his watch once a hand, before his first roll (`MomentDealt`) | `guardDealt` in `tell.go` |
| The table's own scores: `rolls`, `watch-next`, `watch-marked` and `<move>-made`. A game that writes one is refused | `WrittenGame` (`cup` in `written.go`), `tableOwnScore` in `moments.go` |
| The numbers a guard's row reads that only a game of pieces has: `kept`, `dice_left`, `best_showing`, and `<place>.<face>` | `numbersFor` in `tell.go`, `NoticesFor` in `moments.go` |
| No scores shown: a game with pieces lists none in `View.Scores`, so a guard who turned looks like one who did not | `buildView` in `view.go` |
| Offered moves: a face-turning move is offered as `turn` with the dice it may turn and the faces it may turn them to; a `keep` carries its floor; a `show` carries `NotBefore` | `handMovesOf` in `view.go` |
| `Play` refuses a move of a game with pieces (`ErrNotPlayable`): its own verb makes it | `playableIn` in `play.go` |

## 5. One worked example: the contest through a failed drink

The contest has no pieces. Its written game is
`encounter/dungeonspec/testdata/written-games/drinking-contest.yaml`. The
compiler turns it into JSON; `tableplay` reads that JSON.

1. **`WrittenGame`** reads the keys into its own structs
   (`WrittenGameInput.Written`). It builds the rules: a score `kitty` shared, a
   score `dc` starting at 12 each hand, a score `drinks` for each player, the steps
   `open`, `repeat` and `settle`, the move `drink` and the effect on it. There are no
   pieces, so there is no cup shape and no table-own score. The game is
   `pieceless()`.
2. **`NewSitting`** takes `Settings` with that game. `checkSettings` builds the rules
   through `rulesOf` (`authoredRules`), builds a `handplay.Table` to prove they load,
   and refuses a stake under one copper, no guard seat, or a game that asks a kind
   the host does not answer (`checkKinds`).
3. **`Sit`** seats the players. **`Deal`** asks the host whether each seat can pay the
   stake (`pay`, "would you?"), then takes it, opens the hand in `handplay`, and
   puts each guard's go through `playAuthored`.
4. **`Play`** with the move `drink` is the verb below.
5. A failed save puts the drinker out. The last seat in takes the pot: `StepPaid`,
   `StepSettled`, `StepButton`, and a `WalletChange` for the winner.

```mermaid
sequenceDiagram
    participant C as caller
    participant P as tableplay.Play
    participant E as handplay.Table
    participant H as Host
    C->>P: PlayInput(move drink)
    P->>E: mayPlay: is drink offered to this seat
    P->>H: Would(give_status)
    H-->>P: Verdict
    P->>E: openAsk (drink)
    P->>H: Read(saving_throw, constitution)
    H-->>P: Reading(total)
    P->>E: Answer(total)
    Note over E: total below dc puts the seat out
    P->>H: Do(give_status)
    P->>E: settle when the hand is ready
    P-->>C: PlayOutput(Data, Steps, Wallets)
```

The tests that run this end to end:

- `contestRun` in `written_golden_test.go` builds the contest with `WrittenGame`,
  seats two players with `NewSitting` and `Sit`, deals, and drinks to a settle.
- `TestAFailedSavePutsTheDrinkerOut` in `play_test.go` pins the steps
  `StepSaved, StepOut, StepPaid, StepSettled, StepButton` and the winner's wallet change.
- `TestAFailedSaveAsksForItsStatus` in `status_test.go` pins the `give_status`
  request on a failed save.
- `TestAFailedDrinkOfAWrittenContestGivesTheStatusOnlyTheGameGives` in
  `rulebooks/dnd5e/session/table_written_status_test.go` runs it from a site's
  text through the session.

## 6. Saved shape and older saves

A `SittingData` holds the settings (with the written game as `Settings.Game.Authored`),
`Seats` in table order, the `Button`, `Play` (the game in progress: its steps, its
pieces and whose go it is), who is sitting out, the hands counted, the `Cup`
under which a roll lies, `WatchRolls`, who is barred, whether the table is
closed, and the newest results. The coin is not saved: it is the host's. The
game's dice, moves and scores are not copied beside the written game. They are
read off it each time.

A sitting that no verb could have produced is refused by name at load
(`openTable`, `invalidData`, wrapping `ErrInvalidData`). It is never migrated and a
refused verb leaves it unchanged. The refusals:

- **No written game.** A sitting whose game is the old dice settings has no
  `authored` key: "the sitting is in the old shape, with its game the dice settings
  and no written game; it is not migrated, and the table is set up again from the
  site".
- **Old keys.** `table`, `purses`, `watch`, `turns` and `turned` (`oldRecordWords`).
- **A game of pieces dealt before the table counted a seat's rolls or kept a mark to
  watch the next hand:** it holds no `rolls` or `watch-next` score.
- **A broken record:** a repeated or empty seat, a button not seated, a cup with no
  hand open, a watch working for a seat that has not watched, and rules that do not
  build or a table that does not load.

The session maps such a sitting to `ErrTableFromBeforeTheChange` (`fromBeforeTheChange`
in `rulebooks/dnd5e/session/table_move.go`) and names it per table in
`TablesOutput.Refused`, so the run's other tables still read. A sitting that still
carries the `rules` and `cup` keys an earlier build wrote beside a written game
loads: those keys are read no more. `TestSavesMadeByEarlierTagsStillLoad` in
`door_shape_test.go` pins it with the real saves in `testdata/`.
