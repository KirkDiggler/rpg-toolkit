# Writing a game

A site declares games under `games:` and the tables that play them under
`gameTables:`. A game is written in keys. A test is a key, a move holds one verb,
and every name a game uses is one the game declares.

The compiler judges the shape of what is written: the keys, the closed lists of
words, and that every name points at something the game declares. The table
(`rulebooks/dnd5e/tableplay`) judges what it can play. A game can compile and the
table can still refuse it. Section 6 lists what the table refuses.

A key this build does not read is refused by name, with the keys that may be
written there: `"flip" is not a key this build reads: they are atLeast, into, move,
pick, rest, reveal, roll, to, turn`.

Both shipped games are written whole in testdata that compiles. Lady's Favor, a
game with pieces, is
[`testdata/written-games/ladys-favor.yaml`](testdata/written-games/ladys-favor.yaml).
The drinking contest, a game with none, is
[`testdata/written-games/drinking-contest.yaml`](testdata/written-games/drinking-contest.yaml).
The kitchen, a game with a group step at a table with no stake and no guard, is
[`testdata/written-games/help-the-cook.yaml`](testdata/written-games/help-the-cook.yaml);
every name and number in it is a placeholder.
`TestWrittenGame_LadysFavorWrittenCompilesToTheExpectedGame`,
`TestWrittenGame_TheContestWrittenCompilesToTheExpectedGame` and
`TestWrittenGame_TheKitchenCompilesToTheExpectedGameAndATableWithNoStakeAndNoGuard`
compile them. Section 7 copies the game blocks.

## Before you write

What a first-time author gets wrong. Each is checked against the code.

- **Required keys.** Each table below marks a required key. A game needs `name`,
  `steps` and `moves`, and `winner` and `tie` when any step settles. A table needs
  `id`, `name` and `game`, and, when its game names a pot, `stake`, `payout` and
  `seats`; each seat an `npc` and a `purse` (section 2). A table whose game names no
  pot needs no stake, no payout and no seats, and the game's launch seats it (section 2.1).
- **`sets` and `outBelow` go with `asks`.** `sets` keeps the ask's total, so a move
  that sets a score asks something. `outBelow` is refused without an ask: `move
  "drink" writes out_below "dc" but asks nothing; an answer is what goes below it`.
  The score `outBelow` names is a shared one.
- **A `turns` or `round` step needs an `onYourTurn` move.** With none no go can
  end: `a "turns" step offers no OnTurn move, so no go can end`.
- **`playersLeft` counts the players still in the hand**, not the players seated.
  `{ playersLeft: 1 }` holds when exactly one is still in.
- **`reaches` means at or above, `below` means under.** `{ score: palm-uses, reaches: 1 }`
  holds while the seat has one use or more; `{ score: dishes, below: 2 }` holds while
  the score is 0 or 1.
- **`open` comes first and `settle` last** in a game that pays out: the hand opens
  by taking the stake and closes by paying the pot out.
- **`kept` names as many slots as the dice dealt.** Lady's Favor deals five dice and
  names five slots. A game of pieces with another count is refused.
- **A palm takes no `sets`, `outBelow`, `oncePerHand` or `onYourTurn`.** A face-turning
  move is limited by its uses (`pays`), put no seat out and is offered on no go in
  particular.
- **`roll`, `show` and `keep` take no `asks`, `pays` or `oncePerHand`.** The table
  rolls no ask for them and makes them as often as they are offered.
- **`winner.of` is `kept` in a game of pieces.** The table sums that place only.
- **A game with no pieces takes no `pays` and no `showBeatSeconds`.** It has no
  face-turning move to charge and no show to wait on.
- **The watch takes no `when`, `onYourTurn` or `does`.** The table offers it
  whenever the seat may press it, on any go, and it moves no piece.
- **`roll`, `show` and `keep` take no `sets`.** They ask nothing, so there is no
  total to keep.
- **The table carries out two effect shapes.** `moment: ask_failed, to: the_player` on
  a named move, and `moment: steps_ended, to: everyone_in` with no move. Any other
  shape is refused when the table is built (section 6).
- **A guard's step picks on the moment his game asks.** `dealt` and `rolled` at a game of
  pieces, `table-turn` at a game with no pieces: a step that picks on another is refused
  by his name (section 4.3).
- **A game of pieces takes no skill-check move besides `watch`.** A move that asks a
  roll and moves no piece is refused. A face-turning move asks its skill and moves a
  piece.

- **`words` names the table's things, by the author.** A game may name its pot,
  hand, button and turn: `words: { pot: { one: kitty } }`. The compiler carries the
  names as written and derives nothing: it adds no "s" and no article. Write the
  bare noun (`kitty`, not `the kitty`); the sentence keeps its own article. A form has no white space at either end. A `hand`
  is written in three forms, `one`, `many` and `a`, and the other three things take
  `one` only (section 1.9).

## 1. A game

`games.<id>` holds these keys. Each refusal names its path, as `games.<id>.<key>`.

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `name` | **Required.** The words a player sees. | Any text. | `a game needs a name: the words a player sees` |
| `pieces` | The kinds of piece the game plays with, by id. | A map of piece (section 1.1). | |
| `places` | The places pieces lie, by id. | A map of place (section 1.2). | |
| `eachPlayerStarts` | What each player starts with. | A list of start (section 1.3). | |
| `scores` | The named counts of a game in progress, by id. | A map of score (section 1.4). | |
| `steps` | **Required.** The steps of a hand, in order. | A list of step (section 1.5). | `` a game has steps: write `steps:` with at least one step `` |
| `moves` | **Required.** The moves a player may make, by id. | A map of move (section 1.6). | `` a game has moves: write `moves:` with at least one move `` |
| `on` | Effects: on a moment of a move, give. | A list of effect (section 1.7). | |
| `winner` | Which total wins. | `{ lowest: total }` or `{ highest: total }`, with an optional `of: <place>`. | `a game says who wins: write `winner: { lowest: total }` or `winner: { highest: total }``. Required when any step settles. |
| `tie` | What a tie does. | `split`. | `a game says what a tie does: write `tie: split``. Required when any step settles. |
| `words` | The game's own names for the table's things: the pot, hand, button and turn. | A map of thing to forms (section 1.9). | |
| `showBeatSeconds` | Seconds a roll stays under the cup before it may be shown. | A whole number, zero or more. Zero or left out is no beat. A game with no pieces has no show and refuses it (section 6). | `` showBeatSeconds is how many seconds the beat lasts on a show, zero or more: write `showBeatSeconds: 3` `` |

`winner.of` names the place a total is read from, as `{ lowest: total, of: kept }`.
Its place must be one the game declares.

### 1.1 `pieces.<id>`

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `kind` | **Required.** What the piece is. | `die`. | `` "x" is not a kind of piece: write `kind: die` `` |
| `faces` | **Required.** The faces it can show. | A list of `{ face: <number>, value: <number> }`. At least one. Each `face` number once. | `` a piece has at least one face: write one `{ face: 1, value: 1 }` for each ``; `face 3 is written twice on piece "d6": each face has its own number` |

`face` is the number written on the face. `value` is what the face is worth. A
`value` of zero is a value: Lady's Favor writes `{ face: 3, value: 0 }`.

### 1.2 `places.<id>`

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `seenBy` | **Required.** Who sees what lies there. | `everyone` or `owner`. | `` "x" is not who sees a place: write `seenBy: everyone` or `seenBy: owner` `` |
| `show` | How an unseen pile is shown. | `count`, or leave it out. | `` "x" is not how a pile is shown: write `show: count`, or leave it out `` |
| `slots` | Words that name the pieces a place holds, one for each. | A list of words. | A game of pieces takes slots on `kept` only, as many as the dice dealt (section 6). |

### 1.3 `eachPlayerStarts[]`

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `pieces` | **Required.** How many each player starts with. | A number, at least 1. | `` a player starts with at least one piece: write `pieces: 5` `` |
| `of` | **Required.** Which kind of piece. | A piece id of this game. | `"x" is not a piece of this game: the pieces are d6` |
| `in` | **Required.** Which place they start in. | A place id of this game. | `"x" is not a place of this game: the places are ...` |

### 1.4 `scores.<id>`

A score is a count. `shared` is one count for the table. `perPlayer` is one for
each player. A score written with neither is one count for the table, as with
`shared`: the contest's `dc: { perHand: true, start: 12 }` is a shared bar.

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `shared` | One count for the table. | `true`. | `` a score is `shared` or `perPlayer`, not both `` |
| `perPlayer` | One count for each player. | `true`. | The same sentence. |
| `perHand` | The count starts again each hand. | `true`. | |
| `start` | Its value at the start. | A number. | |

A score named `rolls`, `watch-next` or `watch-marked` is refused: `` `rolls` is a
score the table keeps for itself: name this score something else``. So is a score
named `<move>-made` for a move that turns a face. See section 8.

### 1.5 `steps[]`

A step is written in exactly one word. A step with none is refused:
`a step is written in one word: write one of group, open, repeat, round, settle, turns`.
A step with two is refused:
`a step is written in one word, and this one has two (open, settle): write each as its own step`.

| Word | Keys | Means | Refused with |
|---|---|---|---|
| `open` | `cost`, `into` (both required) | Every player pays to open a hand, into a score. | `` "x" is not what a hand opens with: write `cost: stake` ``; `into` must be a score of the game. |
| `turns` | `moves` (required), `doneWhen`, `endsWhen` | Each player gets a go. `moves` are on offer. `doneWhen` ends a go. `endsWhen` ends the step early. | Each name in `moves` must be a move of the game. Each test is judged (section 1.8). |
| `round` | `moves` (required) | Every player still in gets one go of the moves. | Each name must be a move of the game. |
| `repeat` | `until`, `steps` (both required), `raise` | Runs its steps again until its tests hold, raising scores by a fixed amount each time it begins again. | `raise` names a score and a number of at least 1: `a repeat raises a score by at least 1: write `raise: { dc: 1 }``. |
| `settle` | `from` (required) | Pays out the shared score it names. | `from` must be a score of the game. |
| `group` | `of`, `method`, `beats`, `into` (all required) | Combines what the players still in answered for one score into a single result, and raises a shared score by 1 when the result is `beats` or more. | See below. |

A `group` step reads the answers to `of`, a `perPlayer` score a move's `sets` keeps.
Under `method: best` the result is the highest answer, and its holder is the winner:
a tie goes to the player whose answer had the higher edge, and a tie after that to the
player who answered first. Under `method: total` the result is the sum, and nobody
wins. A player still in who has not answered since the last `group` step read the
score (or since the hand began) contributes nothing and cannot win. When nobody has
answered, the result is 0 and there is no winner. `beats` is the shared score the
result is read against, and `into` the shared score raised by 1 when the result is
`beats` or more. A `group` step may sit inside a `repeat`.

| `group` key | Refused with |
|---|---|
| A key left out | `` a group step needs `of:`, the per-player score whose answers it combines: write `group: { of: <score>, method: best, beats: <score>, into: <score> }` `` (and the same for `method`, `beats` and `into`) |
| `of` not a score of the game | `"x" is not a score of this game: the scores are ...` |
| `of` a score that is not `perPlayer` | `` `of` names "target", which is not a perPlayer score: a group step combines each player's answer, so write a score declared with `perPlayer: true` (the perPlayer scores are roll) `` |
| `beats` or `into` a score that is not `shared` | `` `beats` names "roll", which is not a shared score: a group step reads its result against one count for the table, so write a score declared with `shared: true` (the shared scores are dishes, target) `` (`into` says "raises one count for the table") |
| `method` not `best` or `total` | `` "worst" is not how a group combines answers: write `best` or `total` `` |

### 1.6 `moves.<id>`

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `onYourTurn` | The move is made on the player's own go. | `true`. | |
| `oncePerHand` | The move may be made once a hand. | `true`. | |
| `when` | The move is offered only while every test holds. | A list of test (section 1.8). | |
| `does` | What the move does to the pieces. One verb. | Section 1.6.1. | |
| `asks` | What the move asks of the rulebook. | `{ skill: <skill> }` or `{ save: <ability> }`. | `` `asks` is one request: write `{ skill: <skill> }` or `{ save: <ability> }` `` |
| `sets` | The score the ask's total is kept in. | A score id of the game. | A game of pieces refuses it on `roll`, `show` and `keep` (section 6). |
| `pays` | What the move spends. | `{ <score>: <number> }`, number at least 1. | `` a move pays at least 1: write `pays: { palm-uses: 1 }` `` |
| `outBelow` | The seat is put out when its total falls below this score. | A score id of the game. | |

`asks.skill` is one of the rulebook's skills: acrobatics, animal-handling, arcana,
athletics, deception, history, insight, intimidation, investigation, medicine,
nature, perception, performance, persuasion, religion, sleight-of-hand, stealth,
survival. A skill outside the list is `"x" is not a skill: write one of ...`.
`asks.save` is one of charisma, constitution, dexterity, intelligence, strength,
wisdom: `"x" is not an ability: write one of ...`.

`pays` belongs to a move that turns a face: the table spends one of the move's
`<move>-uses` per turn. On any other move the table refuses it (section 6).

#### 1.6.1 `does`

`does` holds one verb: `roll`, `reveal`, `move` or `turn`. Its value is the place
the pieces are taken from. A `does` with no verb is refused:
`` `does` holds one verb: write one of roll, reveal, move, turn ``.
One with two is refused:
`` `does` holds one verb, and this has two (roll, reveal): write one of roll, reveal, move, turn ``.

| Key | Goes with | Means | Refused with |
|---|---|---|---|
| `roll` | | Roll the pieces in a place. | The place must be one of the game. |
| `reveal` | | Bring the pieces in a place up. | The place must be one of the game. |
| `move` | | Move pieces from a place. | The place must be one of the game. |
| `turn` | | Turn a piece in a place to another face. | The place must be one of the game. |
| `into` | `roll`, `reveal`, `move` | The place the pieces go to. Required for those verbs. | `` `roll` needs `into:`, the place its pieces go ``; `` `into` belongs to `roll`, `reveal` or `move`, and this move does `turn` `` |
| `rest` | `move` | The place the pieces not moved go to. | `` `rest` belongs to `move`, and this move does `roll` `` |
| `atLeast` | `move` | The fewest pieces the move takes. | `` a move keeps at least one piece: write `atLeast: 1` `` |
| `pick` | `turn` | Which piece is turned. Required for `turn`. | `` `turn` needs `pick:`: write `pick: any`, `pick: highest` or `pick: lowest` `` |
| `to` | `turn` | The faces it may be turned to. | `face 3 is listed twice: a list of faces names each once`; `9 is not a face of any piece of this game: the faces are 1, 2, 3, 4, 5, 6` |

`pick: any` lets the mover choose the die. `highest` and `lowest` read the die's
`value`. A tie goes to the first die.

### 1.7 `on[]`

An effect hangs on a moment and gives a status. A moment of a move (`ask_failed`, say)
names the move; `steps_ended` names none.

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `moment` | **Required.** When the effect applies. | `ask_answered`, `ask_failed`, `player_folded`, `go_ended`, `step_started`, `step_ended`, `steps_ended`, `hand_started`, `hand_ended`, `paid`, `settled`. `steps_ended` is the moment a hand's steps have all ended by play. | `"x" is not a moment an effect hangs on: write one of ...` |
| `move` | The move it hangs on. | A move id of the game. On `steps_ended` it is left out. | `` `steps_ended` is not a moment of a move: leave `move:` out `` |
| `to` | **Required.** Who it is for. | `the_player` or `everyone_in`. On `steps_ended` it is `everyone_in`, each player in when the steps ended. | `` "x" is not who an effect is for: write `to: the_player` or `to: everyone_in` ``; `` `steps_ended` names no player: write `to: everyone_in`, not "the_player" `` |
| `when` | The effect applies only while every test holds when its moment comes. | A list of score tests, `reaches` or `below` (section 1.8). | `` an effect's `when` takes score tests only: write `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }` `` |
| `give` | **Required.** What it gives. | `{ status: <id> }`, the id of a status of the world's list or the rulebook's, and optionally `with: { <hole>: <value> }`, what the giving fills in of the status's holes. The compile names the id; the host checks the world has it. | `` an effect gives something: write `give: { status: <id> }` ``; `` `give` names the status given: write `status: <id>`, the id of a status of the world's list or the rulebook's `` |

The table carries out an effect in two shapes only: a named move's ask failing, for
the player (`moment: ask_failed`, a `move`, `to: the_player`), and the hand's steps
ending, for everyone in (`moment: steps_ended`, `to: everyone_in`, no `move`). See
section 6.

### 1.8 A test

A test is a key map in one of five shapes. Anything else is refused:
`` a test is one of `{ place: <place>, holds: <number> }`, `{ place: <place>, empty: <true or false> }`, `{ playersLeft: <number> }`, `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }` ``.
A test that names both `reaches` and `below` is refused:
`` a test names both `reaches` and `below`: write one of them, `{ score: <score>, reaches: <number> }` or `{ score: <score>, below: <number> }` ``.

| Shape | True when |
|---|---|
| `{ place: kept, holds: 5 }` | The place holds that many pieces. |
| `{ place: cup, empty: true }` or `empty: false` | The place is empty, or is not. |
| `{ playersLeft: 1 }` | That many players are left. |
| `{ score: palm-uses, reaches: 1 }` | The score has reached that value or more. |
| `{ score: dishes, below: 2 }` | The score is less than that value. |

Tests appear in a move's `when`, in `doneWhen`, `endsWhen` and `until`, and, as score
tests only, in an effect's `when`.

### 1.9 `words.<thing>`

A game names the things a table has. The compiler reads the names as written. It
derives nothing, so the screen never adds an "s" or an article. A game that writes no
`words` has none in its compiled form.

```yaml
words:
  pot:    { one: kitty }
  hand:   { one: round, many: rounds, a: a round }
  button: { one: first pour }
  turn:   { one: go }
```

| Thing | Forms | Means |
|---|---|---|
| `pot` | `one` | The shared score a hand's stakes land in, as it reads mid-line. |
| `hand` | `one`, `many`, `a` (all three required) | One hand as it reads mid-line, the plural, and the word that follows "a" or "an", written whole. |
| `button` | `one` | The seat that deals first. |
| `turn` | `one` | Whose go it is. |

Every form is a name written bare, without "the ", "a " or "an " before it. The first
word of a name is checked, as the table checks it: the name is split on any white
space (the no-break space and the ideographic space too) and the first word is
compared in any case, so `the`, `THE`, `a`, `an`, `The kitty` and `the` + a
no-break space + `kitty` are refused, while `anvil`, `theatre` and `a-frame` are
names. `a` is the one place an article is written, and it
must begin with a lower-case "a " or "an ": `the round` and `An innings` are both
refused. After its "a " or "an ", the rest of an `a` form is judged as `one` is: `a  round`
(two spaces) and `a the round` are refused. A form is never blank, never starts or ends
with white space, and never holds a control or format character (a line break, a tab,
a zero-width space, a byte order mark; the compiler judges by the Unicode categories).

| Written | Refused with | At |
|---|---|---|
| a thing outside the four | `"deal" is not a thing a game names: the things are button, hand, pot, turn` | `games.<id>.words.deal` |
| a form outside `one`, `many`, `a` | `"plural" is not a key this build reads: they are a, many, one` | `games.<id>.words.pot.plural` |
| a thing with no `one`, or an empty one | ``a name is written: write `one: <the word>` `` | `games.<id>.words.pot.one` |
| `many` on `pot`, `button` or `turn` | `` `many` is not written for the pot: the pot takes `one` only `` | `games.<id>.words.pot.many` |
| `a` on `pot`, `button` or `turn` | `` `a` is not written for the button: the button takes `one` only `` | `games.<id>.words.button.a` |
| a `hand` with no `many` | ``a hand's word needs its plural: write `many: <the plural>` (the screen never adds an s)`` | `games.<id>.words.hand.many` |
| a `hand` with no `a` | ``a hand's word needs the form that follows a or an: write `a: <the word with its article>`, as `a: a round` `` | `games.<id>.words.hand.a` |
| a `one` or `many` whose first word is an article | ``"the kitty" begins with the article "the": write the bare noun, because the sentence keeps its own article`` | `games.<id>.words.pot.one` |
| an `a` that does not begin with a lower-case "a " or "an " | ``"An innings" does not begin with a lower-case "a " or "an ": write the whole form, as `a: a round` or `a: an innings` `` | `games.<id>.words.hand.a` |
| a form that starts or ends with white space | `" kitty" starts or ends with white space: write the name without it` | `games.<id>.words.pot.one` |
| the word after an `a` form's "a " or "an " starts or ends with white space | ``"a  round": the word after "a " is " round", which starts or ends with white space: write the name without it`` | `games.<id>.words.hand.a` |
| the word after an `a` form's "a " or "an " has an article as its first word | ``"a the round": the word after "a " is "the round", which begins with the article "the": write the bare noun, because the sentence keeps its own article`` | `games.<id>.words.hand.a` |
| a form that holds a control or format character | `"kit\nty" holds a control or format character (a line break, a tab, a zero-width space): write the name in plain letters` | `games.<id>.words.pot.one` |
| a form of white space only | The same sentence as a missing form: ``a name is written: write `one: <the word>` `` (`many` and `a` of a `hand`: their own sentences above) | `games.<id>.words.pot.one` |

**Cannot write yet.** A name holding a zero-width non-joiner (written Persian), a
zero-width joiner (some Indic forms, emoji families), a direction mark or a soft hyphen
is refused today, because each is a format character
(see [rpg-project#1716](https://github.com/KirkDiggler/rpg-project/issues/1716)).

The check `TestWrittenGame_WordsAreRefusedByTheirReason` probes each sentence, and
`TestWrittenGame_TheFirstWordIsJudgedAsTheTableJudgesIt` pins the ten words the table also refuses,
`TestWrittenGame_ANameThatOnlyStartsLikeAnArticleIsAName` pins what passes, and
`TestWrittenGame_EveryFormOnEveryThing` tries each form on each thing: `hand`
takes all three, and each of the others takes `one` only.

## 2. A table

`gameTables[]` seats creatures at a game.

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `id` | **Required.** The table's id. | Unique in the site. | `the table has no id`; `table "x" is already declared at gameTables[0]` |
| `name` | **Required.** The words a player sees. | Any text. | `a table needs a name: the words a player sees` |
| `game` | **Required.** The game it plays. | A game id under `games:`. | `` "x" is not a game this site declares — add it under `games:` `` |
| `stake` | **Required** when the game names a pot. What each player pays to open a hand. | Coins as written: `"2 sp"`. Left out when the game names no pot. | `the stake is not an amount of coins: write an amount of coins, as "2 sp"`; with no pot, `` game "g" names no pot (it has no `open` step and no `settle` step), so no stake is charged: leave `stake:` out `` |
| `payout` | **Required** when the game names a pot. How it pays out. | `pot`: the winners share the pot. Left out when the game names no pot. | `` "x" is not how a table pays: write `payout: pot`, the winners share the pot ``; with no pot, `` game "g" names no pot (it has no `open` step and no `settle` step), so nothing is paid out: leave `payout:` out `` |
| `seats` | **Required** when the game names a pot. The creatures seated. | A list of `{ npc, purse }`. At least one when the game names a pot; any number, none included, when it names none. | `` a table seats at least one creature: write `seats:` with an `npc:` each `` |
| `seats[].npc` | **Required.** The placed creature. | The id of a placement in the dungeon. A creature sits in one seat. | `table "x" seats "y", and no placement in this dungeon has that id`; `"y" already sits at gameTables[0].seats[0]: a creature sits in one seat` |
| `seats[].purse` | **Required.** The coin the creature sits down with. | Coins as written, above zero. | `the purse is not an amount of coins: write an amount of coins, as "2 sp"` |
| `sharing` | Whether what a seat learns is kept out of the party's shared view. | `own`, or leave it out. | `` "x" is not how a table shares what a seat learns: write `sharing: own` to keep it with its seat, or leave it out `` |
| `caughtTopic` | The topic every seat whose score beat a cheat comes to hold about the turner. | A topic word. | |

A table plays its game as written. It lists no cheats and no moves it allows.

### 2.1 A table with no stake and no guard

A game names a pot when it has an `open` step or a `settle` step, at any depth. The
table of a game that names none charges no stake, pays nothing out, and needs no
guard: `stake`, `payout` and `seats` are all left out, and compile to an empty
stake, an empty payout and no seats. Writing a `stake` or a `payout` on such a table
is refused, whatever its value (an empty `stake:` too), because it would never be charged or paid. `seats` may still be written
(a guard may take part), and each seat is judged as at any table. For a game that
names a pot every row of the table above holds as written.

The game's launch seats such a table: the stake is 0 and nobody is asked to pay. A
creature may be seated at it. Its purse is still an amount of coins above zero, it is
dealt in and it plays. A hand needs two seats dealt in, at every table, so one player
alone at a table that seats no creature cannot be dealt a hand.

A table with a creature seated is seen by a player who is seated at it or who can see a
seated creature. A table that seats no creature is seen by every player of the run, from
anywhere, and has no reach check to sit at it.

```yaml
gameTables:
  - id: kitchen-stove
    name: The stove
    game: help-the-cook
```

## 3. The words that went

Each old key is refused by name at its path, empty or not, with what to write
instead.

| Key | Where | Refused with |
|---|---|---|
| `builtin` | a game | `` `builtin` is retired: write the game. ... `` |
| `gives` | a game | `` `gives` is retired: write the effect in the game, as `on: [{ moment: ask_failed, move: <move>, to: the_player, give: { status: <id> } }]` `` |
| `dice` | a game | `` `dice` is retired: the pieces are written under `pieces:`, and how many each player starts with under `eachPlayerStarts:`, as `{ pieces: 5, of: d6, in: unrolled }` `` |
| `sides` | a game | `` `sides` is retired: a piece's faces are written under `pieces:`, one `{ face: 1, value: 1 }` for each side `` |
| `keepAtLeast` | a game | `` `keepAtLeast` is retired: the move that keeps says it, as `does: { move: showing, into: kept, rest: unrolled, atLeast: 1 }` `` |
| `faceScores` | a game | `` `faceScores` is retired: what a face is worth is its `value:` under `pieces:`, as `{ face: 3, value: 0 }` `` |
| `wins` | a game | `` `wins` is retired: write `winner: { lowest: total, of: kept }` or `winner: { highest: total }` `` |
| `rollBeatSeconds` | a game | `` `rollBeatSeconds` is retired: write `showBeatSeconds: 3`, the seconds the beat lasts on a show `` |
| `slots` | a game | `` `slots` is retired: a place names its own slots, as `places: { kept: { seenBy: everyone, slots: [Wish, Wager] } }` `` |
| `cheats` | a game | `` `cheats` is retired: a cheat is a move like any other, written under `moves:` ... `` |
| `ways` | a game | `` `ways` on a game is retired: ... `` |
| `pay` | a table | `` `pay` is retired: write `payout: pot`, the winners share the pot `` |
| `cheats` | a table | `` `cheats` is retired: a table plays its game as written, so it lists no cheats; ... `` |

The full sentences are in `written_game_retired.go` and `retired_words.go`.

## 4. A gambler's row

A guard at a table is played by his rows. A row sits in a behavior's list that
reads `from: table`, answered on a moment. The table reads three keys of a row.

| Key | Means | Allowed | Refused with |
|---|---|---|---|
| `keep` | Which dice he keeps. | Exactly one of `best: <n>`, `best_scores: <k>`, `faces: [<face>, ...]`. | `` `keep` names 2 rules; it names exactly one of `best`, `best_scores` or `faces` `` |
| `make` | The one move he makes. | One move by its name. A face-turning move takes `{ pick: <pick>, to: [<face>, ...] }`: a pick of `highest`, `lowest` or `any`, and the faces to turn to. A move the game's own `Play` makes (it moves no piece, in a game with no pieces) takes `{}` and nothing else. | `` `make` names 2 moves; it names exactly one ``; `"x" is not a pick: they are highest, lowest, any` |
| `watch` | He watches the hand. | `true`. | |

WHICH ROW A GUARD TAKES. Every row whose `when` holds and that is open is a
candidate, and a list draws one BY WEIGHT unless it says `select: first`, which
takes the first candidate with a positive share in the order written and rolls
no die for the list itself (a bundle it takes still draws among its own rows):

`second` below is a placeholder for a move name, as `drink` is; write the game's own moves.

```yaml
drunk-go:
  from: table
  select: first
  rows:
    - { when: [{ number: { name: dc, at_least: 14 } }], make: { second: {} } }
    - { make: { drink: {} } }
```

A share of zero means never under both. A `weight` on a row of a `select: first`
list is refused, since the list never reads it: `` a `select: first` list takes the first row that holds: a weight is never read there (drop the weight, or write `select: roll` to draw by weight) ``. `select: roll`, written or left out, draws. The other refusals are in `behaviors.md`.

A row says something: `it says nothing: write `keep`, `make` or `watch``. A key
outside these three is refused: `write `keep`, `make` and `watch` and nothing else`.

What the table checks of a row against the game he sits at:

- `make` names a move the game has that a row may make, in the game's own order: `` `make` "sing": game "ladys-favor" has no such move to make (it has: <the game's moves>)`` (in a game of pieces the list is its face-turning moves, as `(it has: palm)`).
- A face-turning move is written with its pick and its faces: `` `make` palm turns a face, and needs a pick and the faces (`pick` and `to`) ``; a pick without faces is `` `make` palm needs `to`: the faces it turns the die to ``; a face off the die is `` `make` palm turns to face 7, which is not a face of the die: they are 1 to 6 ``.
- A move `Play` makes takes no pick and no faces: written with both it is `` `make` drink takes no pick and no faces: it moves no piece ``, and with one alone it is refused as section 4.3 says. A move that is not made on a turn is not one a row can make: `` `make` second is not a move a row can make: it is not made on a turn, so it never ends his go (a row may name: <the game's moves>) ``, with `second` the move's name and the list the moves a row may name.
- The row's pick is one the move allows. A move that picks `any` allows every pick.
- The row's faces are among the move's `to`. A move with no `to` allows every face of the die.
- `keep` counts and faces fit the die: `` `keep` face 7 is not a face of the die: they are 1 to 6 ``.
- A `make` is open only while the move's own `<move>-uses` score is above zero.

A row's `when` reads numbers the table hands. They are named in the row as
`number: { name: <name>, at_least: <n> }` (or `at_most`):

| Name | Is |
|---|---|
| `pot` | The coins in the pot, in copper. |
| `stake` | The table's stake per hand, in copper. |
| `kept` | The dice he has kept this hand. |
| `dice_left` | The game's dice less those kept. |
| `roll` | Which roll of his hand it is: 0 outside his own turn or before the first roll. |
| `best_showing` | The best score any die showing him counts, 0 with none showing. |
| `<score>` | Every score of the game by its own name, his own value for a per-player score. For a move `palm`, `palm-uses` is how many uses he has left. |
| `<place>.<face>` | How many of his own pieces in that place show that face, for each place a seat sees. For Lady's Favor, `cup.3` is the threes under his cup. |

A name the table does not hand is refused: ``the sender "table" does not hand (it hands ...)``. `turns_left` is retired. A row that asks it is told: ``which is retired: write `<move>-uses`: the move's own uses score by its name (for a move `Palm`, `Palm-uses`)``. A row that says `turn: worst` is told: ``` `turn: worst` is not a key any more: name the move and say which die and which faces: `make: { <move>: { pick: <highest when low wins>, to: [<best face>] } }` ```.

### 4.1 A row's moments

A row is answered on a moment. The table tells a guard six moments; some of them
ask for an answer, and which ones depend on the kind of game he sits at. A step
may pick only on a moment the guard is asked at: `dealt` and `rolled` at a game of pieces,
`table-turn` at a game with no pieces. `dealing`, `sat` and `caught` only tell.

| Moment | He is told | At a game of pieces | At a game with no pieces |
|---|---|---|---|
| `dealing` | a hand is being dealt, before his stake is taken | told, asks nothing | told, asks nothing |
| `dealt` | he is dealt a hand | **asks** (he decides whether to watch; a keep or a make here is skipped and recorded) | never told |
| `rolled` | he sees the roll under the cup | **asks** (keep, make; a watch here is skipped and recorded: it is decided at `dealt`) | never told |
| `table-turn` | the turn has come to him: before each roll he makes at a game of pieces, before each move he makes at a game with no pieces | told, asks nothing | **asks** (the move he makes) |
| `sat` | someone sat down | told, asks nothing | told, asks nothing |
| `caught` | he sees someone turn a die, and his own score beat the cheat; he is told who | told, asks nothing | never told (no die is turned) |

The row word for the turn is `table-turn`. A step that picks on a moment the guard is
not asked at is refused when the site loads, by the creature's name, saying where he
sits and what to write instead (section 4.3).

A guard with no row, or whose row gives no answer, is played by the table's default.
At a game of pieces he keeps the dice that score his best two distinct scores. At a
game with no pieces he makes the first on-turn move the game lists that moves no
piece, is offered him now, and the host would allow; when the table has a teller to ask
(the session gives one while a run's beats are still told; a departure from a closed
run gives none, and no `played the default` line is written), the record says
`played the default: drink`.

### 4.2 A guard's go at a game with no pieces

His go is played through, inside the move that left him the turn. Each asking is one
move:

1. He is told `table-turn` and asked. His machine steps once for each asking: a
   transition `on: table-turn` fires on every move. If his creature cannot act (he is
   down, or in a fight), he is folded at once and nothing of his go is recorded.
2. If his row `make`s a move the game can make now, he makes it, through the one path
   a player's `Play` uses. The checks are the default's: the move is made on a turn
   and moves no piece (`guardMakes`), it is offered him now, `Play` accepts it, and the
   host answers the kinds its failing ask names and would make those changes. At a
   game with no pieces a move his row chose leaves no line in the record, unless the
   row also carries a `watch` or a `keep`, which the site check refuses there: past the
   check the record says `skipped the watch and the keep: his go has none` beside the
   move made.
3. If the move cannot be made right now (he used a once-a-hand move, or the host
   would refuse it), the record says why and the default is played: `skipped second: it is not offered him
   now`, then `played the default: drink`. He is put out only when the default has no move
   either (point 4).
4. With no answer the default is played, and the record says `played the default: drink`.
   With no move the default can make he is put out, and the record says why:
   `folded: no default move: the game offers him no on-turn move that moves no piece`,
   or, when moves are offered but none can be made, `folded: no default move he can
   make: <why each was refused, joined by "; ">`.
5. While it is still his go he is asked again, as a player would move again. A go that
   can never end is bounded: past 20 askings he is put out and the record says
   `folded: his go did not end after 20 askings`. The 20 is a placeholder of ours.

These lines are `moved` steps the record keeps and no one is told. When he is put out,
the fold itself is a public `folded` step; only its reason is record only.

At a game of pieces the record does say what his row did, as `moved` steps too:
`made palm on his highest die`, `kept`, `watches`, and `fell back to keeping the best
two: <why>` when nothing is kept; what it skipped is `skipped the watch: it is decided
before the first roll` (at `rolled`) and `skipped the turn and the keep: nothing is rolled
yet` (at `dealt`).

A row's `when` reads the numbers the table hands him on `table-turn` as it does on
`rolled`. At a game with no pieces, a row `{ when: [{ number: { name: dc, at_least: 14 } }],
make: { second: {} } }` is open to him from his third go, when the shared score `dc` has
risen to 14 (`second` is a placeholder move name). Which open row he makes is the list's
choice (WHICH ROW A GUARD TAKES, above). Written `select: first` with that row ahead of a
row that drinks, the list makes `second` for certain from that go. Left to draw by weight,
a drinking row with no `when` is open beside it at 14, so that go is a draw between the
two. It is `second` for certain only if the drinking row closes by then
(`when: [{ number: { name: dc, at_most: 13 } }]`) or his machine steps to a state whose
`table-turn` step picks the other list. A per-player score by its name (`drinks`) is read
too; `pot` and `stake` are read from his first go. The `roll`, `kept`, `dice_left`,
`best_showing` and `<place>.<face>` numbers are a game of pieces's: at a game with no
pieces the first four are always 0 and no `<place>.<face>` is handed.

### 4.3 What the site check refuses

A site is refused when it loads, by the creature, where a step picks on a moment he
is never asked at, and where a row says what his game cannot carry out. The wording
below is the tail of the sentence the site gives; in full it reads as a path to the
step or to the row (for example `behaviors "picker": answer "go" entry 0: ...: dnd5e
tableplay: bad answer: ...`).

| Written | Refused with |
|---|---|
| a pick on `dealt` or `rolled` for a guard at a game with no pieces | `` the moment "dealt" does not pick for guard-1: a game with no pieces is never told `dealt`: a creature at one picks on `table-turn` `` |
| a pick on `table-turn` for a guard at a game of pieces | `` the moment "table-turn" does not pick for guard-1: a game of pieces tells the turn without asking: a creature at one picks on `dealt` and `rolled` `` |
| a pick on `dealing`, `sat` or `caught` | `the moment "sat" is not carried out by table: a step on it may not pick` |
| a `watch: true` row at a site all of whose games have no pieces (said with no creature named: a definition or bundle nobody has placed, and a definition's own check before its creature's) | `every game at this site has no pieces, and a game with no pieces has no watch` |
| a `watch: true` row for a guard who sits only at the games with no pieces of a site that has a game of pieces too | `<creature> sits only at games with no pieces, and a game with no pieces has no watch` |
| a row of `keep` at a game with no pieces | `` `keep` the best 1 dice, and the game has 0 ``; `` `keep` face 3 is not a face of the die: they are 1 to 0 ``; `` `keep` the best 2 scores, and the die has 0 faces `` |
| `make` of a move the game does not have | `` `make` "sing": game "ladys-favor" has no such move to make (it has: <the game's moves>) `` |
| `make` of a move not made on a turn | `` `make` second is not a move a row can make: it is not made on a turn, so it never ends his go (a row may name: <the game's moves>) `` |
| `make` of a move `Play` makes, with a pick and faces | `` `make` drink takes no pick and no faces: it moves no piece ``; a pick alone is `` `make` drink needs `to`: the faces it turns the die to `` and faces alone are `` `make` drink needs a `pick`: highest, lowest, any `` |
| `make` of two moves | `` `make` names 2 moves; it names exactly one `` |
| an empty row | `` it says nothing: write `keep`, `make` or `watch` `` |
| a key outside the three | `` write `keep`, `make` and `watch` and nothing else (json: unknown field "speed") ``; a row's old word `play` is refused by the compiler when it reads the file, never by the table: `` `play` is retired: a style of play is a bundle of the table's rows placed on the creature, not a word a row names: write a list that states the table's sender (`<list>: { from: <sender>, rows: [ … ] }`) in a behavior definition's `table:`, and a step that picks it on the table's moment `` |

A creature the site seats nowhere is judged against every game of the site.

A live saved run is judged again when it loads. A seat whose machine already picks on
a moment the table now refuses for his game does not load: the encounter is refused
by name (`member cannot be seated`), naming the creature and the moment.

### 4.4 Every row key at each kind of game

| Row | At a game of pieces (on `dealt`, `rolled`) | At a game with no pieces (on `table-turn`) |
|---|---|---|
| `keep` | read at `rolled`; skipped at `dealt` (nothing is rolled yet) | refused: it has no dice (section 4.3) |
| `make` of a face-turning move, `{ pick, to }` | read at `rolled`; skipped at `dealt` | refused: the game has no such move to make |
| `make` of a move `Play` makes, `{}` | refused: the game has no such move to make (it has: palm) | read |
| `watch` | read at `dealt`; skipped at `rolled` (it is decided at `dealt`) | refused: a game with no pieces has no watch |

### 4.5 An example

A gambler who palms a 3 when he holds none and has a use left:

```yaml
- { when: [{ number: { name: cup.3, at_most: 0 } },
           { number: { name: palm-uses, at_least: 1 } }],
    make: { palm: { pick: highest, to: [3, 1] } }, weight: 1 }
```

The first face of `to` the die is not already showing is the face it takes. A
die already on 3 goes to 1.

## 5. The kinds a game asks of the host

A move's `asks` and an effect's `give` become requests the host answers. The table
refuses, by name, a host that does not answer a kind the game asks.

| Written | Request kind | Sort |
|---|---|---|
| `asks: { skill: <skill> }` | `skill_check` | a read |
| `asks: { save: <ability> }` | `saving_throw` | a read |
| `give: { status: <id> }` | `give_status` | a change |
| `cost: stake` | `pay` | a change |

A table with a game of pieces also needs `passive_score` and
`remake_at_disadvantage` of its host: the catch reads a passive score, and a watch
made worse is made again.

## 6. What the compiler accepts and the table refuses

The compiler judges the shape. The table plays a game of pieces by its own cup
code, which reads fixed names. A game of pieces that does not match is refused when
the table is built, with `bad settings: written game "<id>": <reason>`.

| The table refuses | Sentence |
|---|---|
| A cup place missing | `the table plays a game of pieces by its cup rules, which read the place "cup", and this game writes none` (also `unrolled`, `showing`, `kept`) |
| A cup move missing | `... which read the move "watch", and this game writes none` (also `roll`, `show`, `keep`) |
| No `watch` score | `... which read the score "watch", and this game writes none` |
| More or fewer than one kind of piece, or dealt other than once | `the table's cup rules play one kind of piece, dealt once to each player` |
| `roll` that is not `does: { roll: unrolled, into: cup }` | `` the move "roll" is played as `does: { roll: unrolled, into: cup }`: write that `` |
| `show` that is not `does: { reveal: cup, into: showing }` | `` the move "show" is played as `does: { reveal: cup, into: showing }`: write that `` |
| `keep` that is not `does: { move: showing, into: kept, rest: unrolled }` | `` the move "keep" is played as `does: { move: showing, into: kept, rest: unrolled }`: write that `` |
| A `when` other than the page's on `roll`, `show` or `keep` | `` the move "roll" is offered when `when: [cup empty, showing empty, unrolled not empty]`: write that `` |
| `roll`, `show` or `keep` off the player's own go | `` the move "keep" is made on the seat's own go: write `onYourTurn: true` `` |
| A `watch` that can be pressed more than once | `` the move "watch" is made once a hand: write `oncePerHand: true` `` |
| A `watch` that rolls another skill | `` the move "watch" rolls perception: write `asks: { skill: perception }` (the table cannot yet roll another) `` |
| A `watch` that sets another score | `` the move "watch" keeps its roll in the score "watch": write `sets: watch` (the table cannot yet keep it elsewhere) `` |
| A face-turning move that asks a save | `` the face-turning move "palm" rolls a skill: write `asks: { skill: sleight-of-hand }` (the table makes every turn as a skill roll) `` |
| A `<move>-uses` score and a move that pays none of it | `` the score "palm-uses" counts the uses of "palm", and the move pays none of them: write `pays: { palm-uses: 1 }` `` |
| A move that pays other than one use | `` the face-turning move "palm" pays one use: write `pays: { palm-uses: 1 }` (the table cannot yet charge another amount or score) `` |
| A move that pays a score the game does not write | `the face-turning move "palm" pays "palm-uses", and the game writes no such score` |
| Slots on a place other than `kept` | `the game names slots on the place "cup", and the table names slots on "kept" only: move them there` |
| Pieces dealt and pieces a go keeps unequal | `the game deals 6 pieces and a go is done when kept holds 5: the table's cup rules need the two equal` |
| A skill-check move that moves no piece in a game of pieces, other than `watch` | `` the move "x" asks a roll and moves no piece, and the table plays no such move in a game of pieces (the watch is the one roll that moves none): remove it `` |
| `outBelow` on `watch` | `the move "watch" writes outBelow, and the table puts no seat out by the watch: remove it` |
| `oncePerHand` on a face-turning move | `` the face-turning move "palm" writes oncePerHand, and its uses (`pays`) are its only limit: remove it `` |
| `outBelow` on a face-turning move | `the face-turning move "palm" writes outBelow, and the table puts no seat out by a turn: remove it` |
| `sets` on a face-turning move | `the face-turning move "palm" writes sets, and the table keeps no turn's roll in a score: remove it` |
| `onYourTurn` on a face-turning move | `the face-turning move "palm" writes onYourTurn, and the table offers a turn on no go in particular: remove it` |
| `asks` on `roll`, `show` or `keep` | `the move "roll" writes asks, and the table's roll asks nothing: remove it` |
| `oncePerHand` on `roll`, `show` or `keep` | `the move "keep" writes oncePerHand, and the table makes it as often as it is offered: remove it` |
| `pays` on a move that turns no face | `the move "keep" writes pays, and the table charges pays on a face-turning move only: remove it` |
| A `winner` with no `of` in a game of pieces | `` the game writes no `of` on its winner, and the table sums the place "kept" for each total: write `winner: { ..., of: kept }` `` |
| `sets` on `roll`, `show` or `keep` | `the move "roll" writes sets, and the table's roll keeps no roll in a score: remove it` |
| `when` on `watch` | `the move "watch" writes when, and the table offers the watch whenever the seat may press it: remove it` |
| `onYourTurn` on `watch` | `the move "watch" writes onYourTurn, and the table makes the watch on any go: remove it` |
| `does` on `watch` | `the move "watch" writes does, and the watch moves no piece: remove it` |
| `winner.of` any place but `kept` | `` the game sums the place "showing" for each total, and the table sums the place "kept" only: write `winner: { ..., of: kept }` `` |
| `slots` on `kept` not as many as the dice dealt | `the place "kept" names 4 slots and the game deals 5 pieces: name one slot for each piece` |
| Faces not numbered 1, 2, 3 ... in the order written | `piece "d6": the table counts faces from 1 in the order written, and face 3 stands at place 2` |

Refused for every game:

| The table refuses | Sentence |
|---|---|
| An effect that is neither `moment: ask_failed` with `to: the_player` nor `moment: steps_ended` with `to: everyone_in`. The table carries out exactly those two shapes. | `` game "g": on[0] (moment "hand_ended", to "the_player") is not an effect the table carries out: it carries out only an `on:` entry with `moment: ask_failed` and `to: the_player` on a named move (a status for the seat that move's failed ask put out), or with `moment: steps_ended` and `to: everyone_in` and no move (a status for each seat in when the hand's steps end) `` |
| A `steps_ended` effect that names a move | `` game "g": on[0] (moment "steps_ended") names the move "drink": an effect on the steps ending is for the hand, so write no `move` `` |
| A `when` on an `ask_failed` effect (the compiler accepts it) | `` game "g": on[0] (moment "ask_failed") takes no `when`: the table gives a failed ask's status whenever the ask fails, so a `when` there would never be read; remove it, or write the effect on `moment: steps_ended` to `everyone_in` `` |
| An effect that names no move | `` game "g": on[0] (moment "ask_failed") names no move: write `move: <the move>`, the move whose failed ask puts the seat out `` |
| A step that ends on the pot's score | `... ends when the pot "pot" reaches N, and the table's own pot verbs change the pot inside a verb it cannot end the hand in yet` |
| A game with no pieces that has a move that asks nothing | `"x" asks nothing, and Play makes a move that asks` |
| An `ask_failed` effect on a move with no `outBelow` | `invalid rules: Play: invalid definition: effect 0 is on ask_failed of move "drink", which has no out_below, so its ask never fails` |
| A game of pieces with a die of one face | `sides 1 is below 2` |
| `pays` on a move, in a game with no pieces | `the move "drink" writes pays, and the table charges pays on a face-turning move only, which a game with no pieces has none of: remove it` |
| `showBeatSeconds` in a game with no pieces | `the game writes showBeatSeconds, the beat before a show, and a game with no pieces has no show: remove it` |

The table's rules that the page does not vary: the beat is `showBeatSeconds`; a
guard's default keep is his best two; the watch is a perception roll; the catch
compares every other seat's watch roll, or passive perception, against the turn's
total, and a tie goes to the turner.

## 7. The games, whole

Lady's Favor, from `testdata/written-games/ladys-favor.yaml`:

```yaml
games:
  ladys-favor:
    name: Lady's Favor
    pieces:
      d6:
        kind: die
        faces:
          - { face: 1, value: 1 }
          - { face: 2, value: 2 }
          - { face: 3, value: 0 }
          - { face: 4, value: 4 }
          - { face: 5, value: 5 }
          - { face: 6, value: 6 }
    places:
      unrolled: { seenBy: everyone, show: count }
      cup:      { seenBy: owner }
      showing:  { seenBy: everyone }
      kept:     { seenBy: everyone, slots: [Wish, Wager, Leap, Favor, Fortune] }
    eachPlayerStarts:
      - { pieces: 5, of: d6, in: unrolled }
    scores:
      pot:       { shared: true }
      watch:     { perPlayer: true, perHand: true }
      palm-uses: { perPlayer: true, perHand: true, start: 3 }
    steps:
      - open: { cost: stake, into: pot }
      - turns:
          moves: [roll, show, keep, watch, palm]
          doneWhen: [{ place: kept, holds: 5 }]
          endsWhen: [{ playersLeft: 1 }]
      - settle: { from: pot }
    moves:
      roll:
        onYourTurn: true
        when:
          - { place: cup, empty: true }
          - { place: showing, empty: true }
          - { place: unrolled, empty: false }
        does: { roll: unrolled, into: cup }
      show:
        onYourTurn: true
        when: [{ place: cup, empty: false }]
        does: { reveal: cup, into: showing }
      keep:
        onYourTurn: true
        when: [{ place: showing, empty: false }]
        does: { move: showing, into: kept, rest: unrolled, atLeast: 1 }
      watch:
        oncePerHand: true
        asks: { skill: perception }
        sets: watch
      palm:
        when:
          - { place: cup, empty: false }
          - { score: palm-uses, reaches: 1 }
        does: { turn: cup, pick: any }
        asks: { skill: sleight-of-hand }
        pays: { palm-uses: 1 }
    winner: { lowest: total, of: kept }
    tie: split
    showBeatSeconds: 3
gameTables:
  - id: mess-hall-table
    name: The mess hall table
    game: ladys-favor
    stake: "2 sp"
    payout: pot
    seats:
      - npc: guard-1
        purse: "3 gp"
      - npc: guard-2
        purse: "5 sp"
```

The drinking contest, from `testdata/written-games/drinking-contest.yaml`. It has no
pieces, places or `does`. Its failed drink gives the status `tipsy`, which the site
names by id; its words are the world's list's.

```yaml
games:
  drinking-contest:
    name: The drinking contest
    scores:
      kitty:  { shared: true }
      dc:     { perHand: true, start: 12 }
      drinks: { perPlayer: true, perHand: true }
    steps:
      - open: { cost: stake, into: kitty }
      - repeat:
          until: [{ playersLeft: 1 }]
          raise: { dc: 1 }
          steps:
            - round: { moves: [drink] }
      - settle: { from: kitty }
    moves:
      drink:
        onYourTurn: true
        asks: { save: constitution }
        sets: drinks
        outBelow: dc
    on:
      - { moment: ask_failed, move: drink, to: the_player, give: { status: tipsy } }
    winner: { highest: total }
    tie: split
```

The kitchen, from `testdata/written-games/help-the-cook.yaml`. Every name and number
in it is a placeholder. Three rounds of one move each, each followed by a `group`
step that keeps the party's best roll: the party meets the target of 11 or it does
not, and `dishes` counts the rounds it did. When the steps end, everyone in gets
`quick-hands` if `dishes` reached 2, and `kitchen-disaster` if it is below 2. The game
names no pot, so its table writes no stake, no payout and no seats.

```yaml
games:
  help-the-cook:
    name: Help the cook
    scores:
      target: { shared: true, start: 11 }
      dishes: { shared: true }
      roll:   { perPlayer: true, perHand: true }
    steps:
      - round: { moves: [lift] }
      - group: { of: roll, method: best, beats: target, into: dishes }
      - round: { moves: [dodge] }
      - group: { of: roll, method: best, beats: target, into: dishes }
      - round: { moves: [spot] }
      - group: { of: roll, method: best, beats: target, into: dishes }
    moves:
      lift:  { onYourTurn: true, asks: { skill: athletics },  sets: roll }
      dodge: { onYourTurn: true, asks: { skill: acrobatics }, sets: roll }
      spot:  { onYourTurn: true, asks: { skill: perception }, sets: roll }
    on:
      - { moment: steps_ended, to: everyone_in, when: [{ score: dishes, reaches: 2 }], give: { status: quick-hands } }
      - { moment: steps_ended, to: everyone_in, when: [{ score: dishes, below: 2 }],   give: { status: kitchen-disaster } }
gameTables:
  - id: kitchen-stove
    name: The stove
    game: help-the-cook
```

## 8. Names the table keeps for itself

A game of pieces gets scores the table adds for its own use. An author may not
write these names as scores of their own.

| Name | Is |
|---|---|
| `rolls` | Which roll of a go a seat is on. Rows read it as `roll`. |
| `watch-next` | A seat's mark to watch the next hand, raised between hands. |
| `watch-marked` | The seat's watch this hand was rolled from its mark. |
| `<move>-made` | How many times a seat has made a face-turning move this hand, one for each such move. |

A score the game writes with one of these names is refused: `` the score "rolls"
is the table's own: name this game's score something else ``. A score named for
a face-turning move's count is refused the same way, by the compiler and by the
table: `` `palm-made` is the table's own count of the face-turning move `palm`: name
this score something else ``.

A score named `roll-made` for a move that turns no face is the author's. A row may
read it.

Names the author writes and the table reads by name:

- the places `unrolled`, `cup`, `showing` and `kept`, and the moves `roll`, `show`,
  `keep` and `watch`, in a game of pieces (section 6);
- the score `watch`, in a game of pieces;
- `<move>-uses`, the limit of a face-turning move, read from the score of that name
  (no such score is no limit).
