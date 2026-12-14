---
name: table games
description: How a game an author writes at a site becomes a table players sit at — followed from the site's words through the compiler, the session, the table and the engine, out to the wire and the screen
updated: 2026-12-11
confidence: high — each hop names the function that makes it; the use cases in how-it-plays.md are checked against the code
---

# Table games

**Paths:**
- `rulebooks/dnd5e/encounter/dungeonspec/`: the compiler;
- `rulebooks/dnd5e/session/`: the host seam;
- `rulebooks/dnd5e/tableplay/`: the table;
- `rulebooks/dnd5e/tableplay/internal/handplay/`: the engine;
- `play/game/` and `play/pieces/`: the base game;
- outside this repository, rpg-api's `internal/handlers/dnd5e/session/tableconv/`, the protos' `GameTable`, and the web's `src/components/session/tables/`.

This page follows **one thing: a written game**. It starts where an author writes it, at a site. It ends on a player's screen. Each step names the code that does it.

The words an author may write are in the table package's key reference. The base game's own rules are in [`play/game`](../../../play/game/) and [`play/pieces`](../../../play/pieces/). Two plays in time order are in [How It Plays](../how-it-plays.md): a palm, and a failed drink.

## The path of a written game

```mermaid
flowchart TD
    site["A site's games: and gameTables: (YAML)"]
    compile["dungeonspec compiles it: CompiledGame.Written, a CompiledWrittenGame in the author's own keys"]
    gameOf["session gameOf hands the keys, as JSON, to tableplay.WrittenGame"]
    written["tableplay.WrittenGame builds a tableplay.Game: Authored holds the game as handplay.Rules"]
    sitting["tableplay.NewSitting makes a SittingData; the session saves it in its data (Tables)"]
    load["Every verb loads the sitting: rulesOf builds the rules once, handplay.Load builds the table"]
    engine["handplay drives play/game (steps, moves, scores, tests) and play/pieces (dice, places, who sees)"]
    host["The table asks the session's tableHost by request kind: roll a skill or a save, pay, give a status"]
    out["The verb returns steps (each with who is told) and new data; ViewFor builds each viewer's view and offers"]
    manager["session Manager.TableMove and Manager.Tables save, record table_step beats, and answer"]
    api["rpg-api tableconv copies the view into GameTable and its offers; steps become TableStepAct"]
    web["The web's table panel draws what came; a click sends TableMove"]

    site --> compile --> gameOf --> written --> sitting --> load --> engine
    engine --> host --> engine
    engine --> out --> manager --> api --> web
    web -- "TableMoveRequest" --> manager
```

### 1. The author writes it

A site holds two lists:
- `games:` is each game, written whole in keys: its pieces, places, scores, steps, moves, effects, winner and tie;
- `gameTables:` is each table: which game it plays, its stake, its `payout:`, and the guards seated there with their purses.

### 2. The compiler reads it

`dungeonspec` reads the keys into its own structs: `CompiledWrittenGame` in `written_game.go`. It checks the closed lists and the names in `written_game_check.go` (`writtenGameValues`).

- Every closed list is a field per word, so a word outside it is refused by name. This covers step words, test shapes, verbs, pick words, winner and tie words, receivers and request kinds.
- The old words (`dice`, `faceScores`, `cheats`, `pay`, and the rest) are refused by name, each with what to write instead.
- A status a game gives must be one the site declares. The compiled game carries the status with it. At launch the session hands it to the run as `EncounterData.GameStatuses` (`gameStatusesOf`).

The compiler imports no rulebook and no `play` package. It checks the words, not what they mean.

### 3. The session hands it to the table

At launch, `launchTables` (`session/launch.go`) reads each compiled table:
- it parses the stake and the purses as coins;
- `gameOf` marshals the compiled game to JSON and calls `tableplay.WrittenGame`;
- `tableplay.NewSitting` makes the table's first `SittingData`;
- the session keeps every sitting in its own data, `SessionData.Tables`.

### 4. The table builds the game

`tableplay.WrittenGame` (`tableplay/written.go`) reads the JSON strictly: a key it does not know is refused by name. It builds `handplay.Rules`, the game in the engine's terms, and runs the engine's own `Rules.Check`.

The game is saved inside the sitting as `Game.Authored`. Nothing else about the game is saved beside it. What the table reads off a game of pieces (dice, faces' values, the face-turning moves) is derived from `Authored` on every call (`factsOf`, `tableplay/facts.go`).

There are two kinds of written game, and the table plays them differently:

| A game... | Played by | Checked by |
|---|---|---|
| with pieces (Lady's Favor) | the table's **cup rules**: the verbs `Roll`, `Show`, `Keep`, `Watch`, `Turn` | `cupRules` and `cupShape` |
| with no pieces (the drinking contest) | its **own steps**: the verb `Play` makes any offered move whose ask is a read | `authoredRules` and `playableIn` |

### 5. Every verb loads it

A verb takes the sitting's data and returns new data. It never changes what it was given. `load` (`tableplay/sitting.go`) calls `rulesOf` once and `handplay.Load` once. Every verb on that load uses those rules.

### 6. The base game plays it

`handplay` (internal to `tableplay`) joins the two leaves:
- `play/game` runs the steps (`open`, `turns`, `round`, `repeat`, `settle`), offers moves by their tests, keeps scores, waits on asks and judges answers;
- `play/pieces` holds the pieces, their places, and who sees each place. Its four verbs are roll, reveal, move and turn.

The leaves hold no rules of D&D and roll nothing. A move that asks something waits until the table answers it.

### 7. The table asks the rulebook

Everything the table needs from the rulebook is a **request of a kind**, through one `Host` (`tableplay/host.go`).
- A **read** changes nothing. The read kinds are `skill_check`, `saving_throw`, `passive_score`, `remake_at_disadvantage` and `coin_held`.
- A **change** is asked "would you?" (`Would`) before any roll of the move, and done (`Do`) after. The change kinds are `pay` and `give_status`.

The session's `tableHost` (`session/table_host.go`) answers every kind:
- `tableChecker` rolls skills and saves through `resolution.RollSkill` and `resolution.RollSave`;
- `tableDoor` pays through `resolution.Pay`;
- `tableStatuses` gives a status through the session's own `askStatus`.

A `Do` holds until the verb returns, and is dropped if the verb fails.

### 8. Steps and views

A verb returns its **steps**, in the order they happened. Each step says who is told:
- told to everyone;
- told to named seats (`Told`);
- record only (`RecordOnly`): kept, told to no client.

`ViewFor` builds one viewer's view of the table. It shows only the pieces that viewer may see, and in `Offered` only that viewer's own moves.

### 9. The session answers

`Manager.TableMove` (`session/table_move.go`) runs one move under the run's lock:
- it loads the sitting and builds the host;
- it calls the verb, applies wallet changes, and saves the sitting and the sheets;
- it records each step as a `table_step` beat for its audience (`tableStepUnits`);
- it answers with the mover's view and offers.

`Manager.Tables` (`session/tables_read.go`) reads every table a member can see, each as that member sees it. Offers ride only on these two answers, never on a step.

### 10. rpg-api copies it

`tableconv.GameTableToProto` spells the view as a `GameTable`, field for field. `WithOffers` adds the viewer's offers, and `StampPerViewer` adds the server's time. A step becomes a `TableStepAct` (`tableStepToProto`, in `v1alpha2/convert_act.go`) on the act stream. The handler (`v1alpha1/table_move.go`) turns each `TableMoveRequest` arm into a `TableMoveInput`, passing the move's name as sent; the session judges it.

### 11. The web draws it

The table panel (`TablePanel.tsx`, `TableView.tsx`, `TableSeats.tsx`) draws the table as it came. `tableOffers.ts` turns each offer into a control. `useTableMove` (`src/api/useTableMove.ts`) sends the move. A face-turning move opens the face picker (`useTurnPicker.ts`) and sends `turn` with the move's name.

## Who picks a guard's move

A guard at a table is a creature with his own machine, and his rows are the author's. At a game with no pieces the table asks his machine which move to make on each go. Follow one go of one guard:

```mermaid
sequenceDiagram
    autonumber
    participant P as tableplay playAuthored
    participant T as session tableTeller
    participant L as encounter Land
    participant M as his machine and row
    participant K as tableplay checks

    P->>P: past maxGoAskings (20, a placeholder of ours) he is folded
    P->>T: Tell(guard, turn, Asks: true)
    T->>L: Land(creature, sender table, moment table-turn, numbers)
    L->>M: the machine steps on table-turn
    M->>M: a step picks the list, a row is open or none is
    M-->>L: the row's answer bytes, unread
    L-->>T: LandOutput Answered, Answer
    T-->>P: Told{Answer} or Told{CannotAct}
    opt he cannot act
        P->>P: he is folded
    end
    P->>K: answerFor reads and judges the row against the game
    K->>K: chosenFrom: guardMakes, offered now, then firstMakeable
    alt the move can be made now
        K-->>P: the move
    else no row, or it cannot be made now
        K-->>P: defaultMove, the first move offered him now that he can make, and the record says so
    end
    P->>P: playAsk, and doEffects when the failed ask put him out
    P->>P: asked again while it is his go
```

What each hop is, and where:
- **1-2: the table asks.** `playAuthored` (`tableplay/guard.go`) counts his askings first: past `maxGoAskings` he is folded (`folded: his go did not end after 20 askings`). It then calls `tell` (`tableplay/tell.go`) with `asks` true: at a game with no pieces the turn asks. `Moment.AsksAt` (`tableplay/moments.go`) states the same rule for the session's site check, which asks it per creature; the table itself never calls it.
- **3: the session carries it.** `tableTeller.Tell` (`session/table_teller.go`) lands the moment on his creature through `Encounter.Land` (`encounter/land.go`). A creature that cannot step is the answer `cannot act`, never an error, and the table folds him.
- **4-6: his machine steps.** `Land` steps the machine on the moment (a transition `on: table-turn` fires on every asking), and a step that picks a list opens a row: every row whose `when` holds is a candidate and one is drawn by weight (a row with no `weight` weighs 1), unless the list says `select: first`, which takes the first row that holds, in the order written, with no die. The answer is the row's bytes, which the encounter never reads.
- **7-9: the answer comes back** as `LandOutput.Answer` and then `Told.Answer` (7-8), or `Told.CannotAct` and the fold (9).
- **10-11: the table judges.** `answerFor` (`tableplay/tell.go`) reads the row and judges it against the game with `checkAnswer` (`tableplay/answer.go`), the unexported form of `CheckAnswer` that reads the rules the table already opened instead of building a second copy. `chosenFrom` and `firstMakeable` (`tableplay/guard.go`) run the checks the default runs, beginning with `guardMakes` (made on a turn, moves no piece). A row that is illegal for the game never gets here: the site refused it when it loaded. If one does arrive (only if the site check was bypassed: a saved run is judged again when it loads), `answerFor` refuses it with `ErrBadAnswer` and the PLAYER's move fails.
- **12-13: the move, or the default.** With no answer, or a move he cannot make right now, `defaultMove` makes the first move offered him now, in the game's order, that is made on a turn, moves no piece, `Play` accepts and the host would make. With none he is put out and the record keeps `folded: <why>`. The record keeps `skipped <move>: <why>` and `played the default: <move>` as record-only `moved` steps (`noteMoved`).
- **14: the move is made** through `playAsk` (`tableplay/play.go`), the path a player's `Play` uses, and a failed save that put him out gives the game's status (`doEffects`, `tableplay/status.go`).
- **15: asked again** while it is still his go, as a player would move again.

Which moments a step may pick on is judged when the site loads, per creature, from the game he sits at: the encounter asks the sender (`encounter.MomentPickers`, `encounter/behavior.go`) and the session's `tableSender.MomentPicks` (`session/senders.go`) answers from his game. The encounter knows no table. A live saved run is judged again when it loads, so a seat whose machine picks on a moment his game never asks fails to load. A definition or bundle that nobody has placed is judged with no creature, and the question is not put until a creature takes it.

## Where a game's words travel

An author may name the pot, the hand, the button and the turn (`games.<id>.words`). The words are carried as written and nothing is derived from them: no plural, no article.

- **The compiler** reads `words` into `CompiledWrittenGame.Words` and refuses a name it cannot carry (`dungeonspec/written_game_check.go`).
- **The session** marshals the compiled game and `tableplay.WrittenGame` reads `words` into `Game.Words` (`tableplay/settings.go`, `Forms`), the table refusing the same names again (`checkWords`, at every door). The words are saved with the game and left out of the saved bytes when none are written.
- **The view** carries them: `ViewOf` and `ViewFor` carry the game, so a seat, a bystander and a step's view read the same words.
- **The session's sentences**, its refusals and the called-off line, say the game's word where they said "hand" or "turn" (`gameWord`, `session/table_game_words.go`): a refusal reads "A round is being played" instead of "A hand is being played", and a hand called off by a fight reads "The round was called off: someone at the table is in a fight." A name that starts a line has its first lower-case letter capitalised, and is otherwise left as written. The pot and the button appear in no refusal sentence of the session.
- **The wire and the screen** are the carry-out batch and are not in this repository.

## Who owns what

| Layer | Owns | Must not |
|---|---|---|
| The site | the words of a game and its tables | hold code; name a game it does not write |
| `dungeonspec` | the closed lists, the names agreeing, the old words refused by name | import a rulebook or a `play` package; judge what a game means |
| `encounter` (`Land`, the site check) | a guard's machine and rows, landing a moment on him, asking a sender whether a moment picks for a creature | know a table or a game |
| `session` (`gameOf`, `Manager.TableMove`, `tableHost`) | launch, the lock, saving, the beats and who hears them, answering each request kind from the rulebook | hold a rule of any game; pick a move for a player |
| `tableplay` | coins and the Door, seats and the button, guards, the cup rules, watching and the catch, steps and who is told, per-viewer views | roll dice itself; touch a sheet; keep state between calls |
| `handplay` | joining `play/game` and `play/pieces`; the one judge of a turn (`Table.TurnOf`) | know coins, guards or D&D |
| `play/game`, `play/pieces` | steps, moves, tests, scores, asks, effects; pieces, places, sight | import anything but `core`; publish; take a context |
| rpg-api `tableconv` | spelling the view and the steps as protos | compute a total, a pot, a turn or an offer |
| protos | the wire shape of `GameTable`, offers and steps | carry another viewer's offers or a step's private working to the table |
| the web | drawing what came; sending the move named by an offer | judge a move; derive a rule |

## What a game is built from today, and bases

The operator asked whether a dice game and a skill-check game could each be built on a base, with Lady's Favor and the drinking contest built on those. This section maps what exists. It does not choose.

### 1. The base game today, and what sits on it

The base game is `play/game` with `play/pieces`, joined by `handplay`. It knows:
- steps: `setup`, `open`, `turns`, `round`, `repeat`, `settle`;
- moves with tests, uses and once a hand;
- scores: shared or per player, per hand, with a start;
- asks with `sets` and `outBelow`;
- effects on moments (`on:`);
- a winner rule and a tie rule;
- pieces with faces and values, places with who sees them, and four verbs (roll, reveal, move, turn).

The base game knows every effect an author writes. **The table carries out one shape of effect:** `moment: ask_failed`, `to: the_player`, with `move:` naming the move whose ask failed (`effectsOn`, `status.go`). It gives it when that failed ask has put the seat out (`Play`, and a guard's go in `playAuthored`). The base game fails an ask only by `outBelow`, so that is every failed ask of that move.

Every other effect is refused when the game is built, by name, so none is written and silently dropped. An author hears from three checks, in this order:
1. **The compiler** (`dungeonspec`, `written_game_check.go`): a `moment` or `to` word outside its closed list, a `move:` the game does not define, and a `give` with no status or a status the site does not declare.
2. **The table** (`checkEffects`, `registry.go`). It runs inside `WrittenGame` before `rules.Check()`, and again in `NewSitting` and at a load (`cupRules`, `authoredRules`). It refuses:
   - an effect on any moment but `ask_failed`: `ask_answered`, `player_folded`, `go_ended`, `step_started`, `step_ended`, `hand_started`, `hand_ended`, `paid`, `settled`;
   - an effect `to: everyone_in`;
   - an effect on `ask_failed` with no `move:`.
3. **The base game's own check** (`play/game`, `check.go`), reached only by an effect the table lets through, `ask_failed` to `the_player` on a named move: the move has no ask, or no `outBelow`.

The base game's other sentences (`to: the_player` on a moment that names no player, a `move:` on a moment that carries no move) never reach an author: the table refuses those effects first.

**The drinking contest has no code of its own in the table.** Every part of the game is written:
- a stake into a kitty (`open`);
- a `repeat` until one player is left, raising `dc` each round;
- one move, `drink`, that `asks: { save: constitution }`, `sets: drinks` and is out below `dc`;
- one effect, on `ask_failed` to `the_player`, that gives a status. This is the one shape the table carries out.

It plays on table code that every game shares, and on the rules of the verb `Play`.

`Play`'s rules (`play.go`):
- it makes only a move that moves no piece and asks a read, in a game with no pieces;
- every change the move may cause is asked "would you?" before the roll;
- the saved step is public, and the working goes to the roller alone;
- the effect above is given only when the failed ask put the seat out.

A game with no pieces that writes `pays` or `showBeatSeconds` is refused by name: the table reads them only in a game of pieces (`pielessWordsRead`, `written.go`).

The guards' rules (`guard.go`):
- after a player's move, the guards whose turn follows play inside the same request (`finish`, then `playAuthored`);
- each guard is told his turn (`MomentTurn`) and ASKED which move to make: his own machine chooses (see "Who picks a guard's move" above). A row `make: { <move>: {} }` names a move the game lists that `Play` can make;
- with no answer, or a move he cannot make right now, he makes the first move offered him now, in the game's order, that is made on a turn, moves no piece, `Play` accepts and the host would make (`defaultMove`, `firstMakeable`), and the record says which (`played the default`, `skipped`). With none he is put out and the record keeps `folded: <why>`;
- while it is still his go he is asked again, up to `maxGoAskings` (20, a placeholder of ours), then he is put out;
- each guard's drink is a save like a player's, with its own steps, and a failed one gives the same status.

**Lady's Favor is the base game plus the table's cup code.** What is written and what is Go:

| Written by the author | Go in `tableplay` (the cup rules) |
|---|---|
| the die's six faces and each one's value. The table reads its dice off the written game (`factsOf`): the sides and values from the faces, the count from `eachPlayerStarts`, which end wins from `winner` | the verbs `Roll`, `Show`, `Keep`, `Watch`, `Turn` (`moves.go`, `watch.go`) |
| the places, and who sees each; the slots that name the kept dice | the four places must be `unrolled`, `cup`, `showing`, `kept`, shaped exactly so (`cupShape`); slots only on `kept`, and when written, one for each die dealt |
| five dice to each player | one kind of piece, dealt once; a go is done when `kept` holds them all |
| the moves `roll`, `show`, `keep`, with their tests and verbs, and `keep`'s `atLeast` | those three moves' tests and verbs must be written exactly as the cup plays them, or the game is refused, saying what to write |
| `watch: { oncePerHand, asks: { skill: perception }, sets: watch }` | the watch must ask Perception and keep its roll in `watch`. A watch made after a palm in the same hand is rolled at disadvantage. A mark to watch the next hand uses `watch-next` and `watch-marked` |
| `palm`, with `pick`, `to`, `asks: { skill: sleight-of-hand }`, `pays: { palm-uses: 1 }` | a face-turning move must ask a skill. With a `<move>-uses` score, each one pays one use through the Door. With no such score, it is free and unlimited (`usesOf`) |
| `palm-uses` starting at 3 | a palm made while watching is rolled at disadvantage; a standing watch is made again, worse, on the first palm of the hand |
| | the catch: every other seat's watch, or its passive Perception, against the palm's roll; `compared`, `spotted`, and a guard's `caught` (`tellTurn`, `compare`) |
| `showBeatSeconds: 3` | the cup: one roll under the cup (`Cup`), the beat before a Show, a slow Show, a guard's nudge (`playon.go`) |
| `winner: { lowest: total, of: kept }`: the place whose values are summed (`rules.Kept`, `written.go`), and which end wins | the summed place must be `kept`: any other `of:` is refused by name (`cupWordsRead`) |
| `tie: split` | |
| | these words on a move are refused by name, saying what to remove (`cupWordsRead`): `oncePerHand` on `roll`, `show` or `keep`; `oncePerHand`, `outBelow`, `sets` or `onYourTurn` on a face-turning move; `sets` or `asks` on `roll`, `show` or `keep`; `outBelow`, `when`, `onYourTurn` or `does` on `watch`; and any other move that asks a roll |
| | the table writes its own scores into every game of pieces: `rolls`, `watch-next`, `watch-marked`, and `<move>-made` for each face-turning move (`written.go`). An author may not use those names |
| gambler rows (`make: { palm: … }`, numbers by score name) | a guard hears the table through the teller at its moments: `dealing`, `dealt` (he decides whether to watch), `turn` (a row word `table-turn`), `rolled` (he decides what to do with his roll), `caught` (a palm he saw) and `sat` (`teller.go`). Which of them ask depends on the kind of game (`Moment.AsksAt`, `moments.go`): `dealt` and `rolled` at a game of pieces, `turn` at a game with no pieces. Also the guard's default keep rule (`guard.go`), how a row is read (`answer.go`), and the numbers handed to it (`tell.go`) |

**What both kinds share** is table code, not game code:
- Deal, and who is dealt in;
- the open step's `cost: stake`, charged as the table's `stake:` through the Door;
- settling into wallet changes;
- when every seat is out, the hand is voided and the pot carries to the next hand (`HandVoided`);
- `checkPotEnds`: a game whose step can end on the pot reaching a number is refused;
- seats and the button, sitting out, a fight calling the hand off, the results kept.

### 2. What each base would have to hold

**A dice-game base** would hold what the cup rules hold today, as one named thing or as written words:
- the cup: one roll hidden from the others, a beat, then shown;
- the places a die passes through, and the moves between them;
- the watch, and catching a face-turning move;
- the use of a face-turning move, paid at the Door.

Each Go entry in the table above would either become words an author writes or stay in the base. Today, which is which is fixed in `cupShape` and the cup verbs.

**A skill-check base already exists in all but name.** It is `asks`, `sets`, `outBelow`, `raise` and the one effect the table gives, played by `Play`. The contest uses all five. A skill check is `asks: { skill: … }`, and a save is `asks: { save: … }`. `Play` makes both, in a game with no pieces.

What a game of pieces does with such a move today: Lady's Favor plus a move like `sing: { onYourTurn: true, asks: { skill: performance } }` is **refused when it is built**, by name. The cup rules play one roll that moves no piece, `watch`, and refuse any other move that asks a roll, saying to remove it (`cupWordsRead`). `Play`, the verb that makes a skill-check move, plays only a game with no pieces.

### 3. What an author could then write, and what it costs

What an author cannot play today:
- a dice game whose places or moves are named or shaped otherwise than the cup's;
- a dice game with two kinds of piece, or pieces dealt more than once;
- a watch on another skill;
- a face-turning move that pays more than one use, or pays from another score;
- a catch written as words;
- a skill-check move in a game of pieces: it is refused by name;
- an effect other than `ask_failed` to `the_player` naming its move: it is refused by name (listed in part 1 above);
- on a move, one of the words `cupWordsRead` lists (see the table above): it is refused by name, saying what to remove.

What each change would touch:
- **Saved shapes.** Every sitting saves its game as the engine's built rules (`Game.Authored`, a `handplay.Rules`), not as the author's keys. A new author key moves the saved bytes only if it adds a field to those rules. Since empty fields are left out, it moves them only for games that use the key.
- **Old saves.** A table saved before a change loads under the new code. At every load the table rebuilds the game's rules, runs `checkEffects` (in `cupRules` and `authoredRules`) and, for a game of pieces, `cupShape`. So a saved game fails to load if it writes a word `cupWordsRead` refuses, an extra move that asks a roll, a `winner.of` other than `kept`, or an effect of a shape the table does not carry out. What is saved and where it is checked: `pays` is never saved. The sitting's `Game` saves `Slots` and `RollBeatSeconds` beside `Authored`. "One slot for each die", "slots only on `kept`" and "no show beat in a game with no pieces" are checked only at `WrittenGame`; `NewSitting` checks only that the beat is not negative, and a load checks neither. Otherwise a table is refused by name, and set up again from the site, only when that case is written into the session's `fromBeforeTheChange` (`session/table_move.go`). A key that is only added loads as absent (a game's `words` is such a key). A live saved run is also judged again by the site check, so a guard whose machine picks on a moment his game never asks does not load. A change of meaning must be added there, or old saves load under the new meaning.
- **Refusals.** Each fixed shape in `cupShape` is a refusal today. Moving it into words turns a refusal into a choice, and adds new refusals for the new words.
- **Modules.** The words live in `dungeonspec` (encounter module) and `tableplay/written.go`. The play lives in `tableplay` and `handplay` (dnd5e module). A new kind of step a client must see also needs the protos, rpg-api's converter and the web.

### 4. Open questions for the operator

1. Would an author name a base in the game (such as `base: dice`), or write every part of each game in full?
2. Lady's Favor plays by the table's cup rules: a roll hidden under a cup for a beat, four fixed places and moves, watching and catching, and a palm's use paid at the Door. Which of these belong to every dice game, and which to Lady's Favor alone?
3. Today a seat that watches catches a face-turning move by comparing its Perception with the move's roll, and that is the table's rule for every game of pieces. Should watching and catching be words the author writes instead?
4. Today a game of pieces that writes a skill-check move, other than the watch, is refused by name when it is built. Should such a move be playable in a game of pieces?

## Verification

```sh
cd rulebooks/dnd5e
go test ./tableplay/... -count=1
cd session && go test ./... -run 'Table' -count=1
cd ../encounter && go test ./dungeonspec/... -count=1
```

Key tests:
- `tableplay/written_golden_test.go`: Lady's Favor written whole.
- `tableplay/written_refusals_internal_test.go`: the cup shape's refusals.
- `session/table_written_test.go`: a written game through the session.
- `session/table_contest_test.go`: the contest end to end.
- `session/table_game_given_effect_test.go`: a given status turning the next save to disadvantage.

— mini-game agent (opus), on behalf of KirkDiggler
