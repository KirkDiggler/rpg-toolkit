# Run — 2026-12-09 — base game S8b what a player reads at the table, in coin and in words

Slice [rpg-project#1631](https://github.com/KirkDiggler/rpg-project/issues/1631) of story [rpg-project#1605](https://github.com/KirkDiggler/rpg-project/issues/1605). Base: `rpg-toolkit` `main` at [`a303b55c`](https://github.com/KirkDiggler/rpg-toolkit/commit/a303b55c).

One line per entry. Every line ends with a link: a PR, an issue comment, a commit, or a design section anchor.

## Shipped

- A dealer short of the stake is told the amount short and the stake in coin ("You are 1 sp short of the 2 sp stake, so you cannot be dealt in."); the three sentences that said coin in words are reworded first, alone, with old and new in the body — red [1174855f](https://github.com/KirkDiggler/rpg-toolkit/commit/1174855f), red [1af52b3f](https://github.com/KirkDiggler/rpg-toolkit/commit/1af52b3f), green [66d9bba9](https://github.com/KirkDiggler/rpg-toolkit/commit/66d9bba9).
- The table door keeps what it refused (member, key, copper asked, copper held) and answers a refusal in words; `tableplay.ErrCannotPay` maps to the new `ErrCannotPayAtTable` with the amount short or "You have no palm left this hand." — red [d1c30ecd](https://github.com/KirkDiggler/rpg-toolkit/commit/d1c30ecd), green [66d9bba9](https://github.com/KirkDiggler/rpg-toolkit/commit/66d9bba9).
- `afford.go`: a shortfall on `combat.CoinPool` is `CurrencyCoin`, Text "coin: 2 sp needed, 1 sp left", Needed and Left in copper; never "charges" — red [62965449](https://github.com/KirkDiggler/rpg-toolkit/commit/62965449), green [1337fa83](https://github.com/KirkDiggler/rpg-toolkit/commit/1337fa83).
- Every refusal a table verb can return has a sentence: `tableplay.ErrNotInHand`, `tablegame.ErrBadFace` (a turn to a face no die has, told "invalid session data" before) and `ErrCannotPay` are new rows; `TestEverySentinelATableVerbReturnsHasASentenceOfItsOwn` reads the sentinels from tableplay's source with go/parser and fails when a sentinel is added and not worded — red [18f7d43f](https://github.com/KirkDiggler/rpg-toolkit/commit/18f7d43f), green [7120f9f4](https://github.com/KirkDiggler/rpg-toolkit/commit/7120f9f4).
- Every table sentence is one table in one file, `table_sentences.go` (rows of inner sentinel, session sentinel, words), with the shape refusals as constants beside it — [7120f9f4](https://github.com/KirkDiggler/rpg-toolkit/commit/7120f9f4).
- `TableMoveOutput.Offers` and `TablesOutput.Offers[table id]` carry the viewer's own moves, built from the viewer's view; a step, an act, an event and the record carry none (walked over a real hand) — red [697c1629](https://github.com/KirkDiggler/rpg-toolkit/commit/697c1629), green [f97c6993](https://github.com/KirkDiggler/rpg-toolkit/commit/f97c6993).

## Decided

- How the answers say "no move" and "not built": a pointer. `nil` (or a missing key in `TablesOutput.Offers`) is not built; non-nil with empty `Moves` is "may make no move"; the view's own `Offered` is nil in both, so it cannot — [gap](https://github.com/KirkDiggler/rpg-project/issues/1631#issuecomment-7532195607).
- The short-stake sentence a player reads is `ErrCannotCover`'s (the dealer fails `CanPay` before any `Pay`), so that existing sentence is reworded, not only `ErrCannotPay` given a new one — [gap](https://github.com/KirkDiggler/rpg-project/issues/1631#issuecomment-7532195105).
- Coin is written as the web's wallet writes it (`src/utils/money.ts`): gold the largest, platinum folded into gold, electrum kept ("1 ep 3 sp 1 cp" for 81 copper), `cp sp ep gp` units, never a bare copper number — [money.ts](https://github.com/KirkDiggler/rpg-dnd5e-web/blob/dev/src/utils/money.ts).
- `ErrNilInput`, `ErrBadSettings`, `ErrBadAmount`, `tablegame.ErrBadDice` and `tablegame.ErrInvalidData` keep the invalid-session sentence and its cause, and the test names them as no player's refusal — [gap](https://github.com/KirkDiggler/rpg-project/issues/1631#issuecomment-7532196579).
- `CurrencyCoin = "coin"` is a new currency word; the protos have none, S8c maps it — [gap](https://github.com/KirkDiggler/rpg-project/issues/1631#issuecomment-7532197056).
- The offers fields are `json:"-"`: they restate `Table.Offered` and add only presence, and the player-paths golden is a byte-for-byte pin that does not move — [618e8054](https://github.com/KirkDiggler/rpg-toolkit/commit/618e8054).
- An order of commits that differs from the brief's pairs: the two reword tests, the new coin test and the door tests were each committed red before their one green, with a compile-only `chore` between them naming the seam the test calls (`ErrCannotPayAtTable`, the door's refusal record, `CurrencyCoin`, `TableOffers`), so each red fails on an assertion and not on a build — [a9e03a09](https://github.com/KirkDiggler/rpg-toolkit/commit/a9e03a09).
- Existing assertions changed: only the three that pin a reworded sentence (listed in the first commit body); the boundary test's contract list gained `tableplay.OfferedMove` — [92eaef61](https://github.com/KirkDiggler/rpg-toolkit/commit/92eaef61).

## Sentences for the operator

PLACEHOLDERS: every sentence below is the operator's to change, in `table_sentences.go`. Each is told after its sentinel's own words ("not your turn: It is not your turn at this table."). A sentence marked NEW or REWORDED is this slice's.

| Cause | Sentinel | Sentence |
|---|---|---|
| the dealer is short of the stake (REWORDED) | ErrCannotCover | You are 1 sp short of the 2 sp stake, so you cannot be dealt in. (door's figures missing: "You are short of the 2 sp stake, so you cannot be dealt in.") |
| the dealer sits out | ErrCannotCover | You are sitting out of this hand, so you cannot deal it. |
| the door refuses a stake or a fine it said yes to, the mover's (NEW) | ErrCannotPayAtTable | You are 1 gp 2 sp short of the 2 gp stake. |
| the same, another seat's (NEW, REWORDED in review: names nobody, no amount) | ErrCannotPayAtTable | Someone at the table cannot cover the stake, so no hand is dealt. |
| a cheat's use is refused (NEW) | ErrCannotPayAtTable | You have no palm left this hand. |
| a dealer's refusal of something that is not a stake, e.g. a fine (NEW) | ErrCannotCover | You are 2 gp short of the 3 gp fine. |
| a refusal with no figures (NEW) | ErrCannotPayAtTable | You cannot pay for that. |
| a seat not in the hand (NEW) | ErrNotAtTable | You were not dealt in to this hand, so you cannot do that. |
| a turn to a face no die has (NEW) | ErrBadTableMove | No die has that face. Turn a die to a face from 1 to 6. (sides unknown: "No die has that face.") |
| a coin shortfall on a price (NEW, Shortfall.Text) | CurrencyCoin | coin: 2 sp needed, 1 sp left |
| a table saved before the change | ErrTableFromBeforeTheChange | This table was saved before the table changed; start a new run to play at it. |
| already seated | ErrAlreadyAtTable | You are already sitting at this table. |
| not seated | ErrNotAtTable | You are not sitting at this table. Sit down first. |
| a guard's seat | ErrNotAtTable | That seat belongs to a guard, not to you. |
| table full | ErrTableFull | Every seat at this table is taken. |
| a hand is open | ErrHandOpen | A hand is being played, so a new one cannot be dealt until it ends. |
| no hand | ErrNoHand | No hand is being played. Someone must deal first. |
| fewer than two can be dealt in | ErrNotEnoughSeats | A hand needs at least two players who can be dealt in. |
| no roll under the cup, a show | ErrNoCup | You have no roll under the cup to show. |
| no roll under the cup, a TURN (NEW, review) | ErrNoCup | You have no roll under your cup to turn. |
| the beat has not passed | ErrBeatNotPassed | The roll has not been under the cup long enough to show yet. |
| a roll not shown | ErrNotShown | Show the roll under the cup to the table first. |
| barred | ErrBarred | You are barred from this table. |
| closed | ErrTableClosed | This table is closed. |
| already watching | ErrAlreadyWatching | You are already watching this hand. |
| turn limit reached | ErrAlreadyTurned | You have turned 2 dice this hand, the most this table's game allows. |
| the table allows no such cheat | ErrCheatNotAllowed | This table does not allow that. |
| not your turn | ErrNotYourTurn | It is not your turn at this table. |
| a guard's answer the game cannot carry out | ErrUnknownContent | This table's guard gave an answer the game cannot carry out. |
| a keep before a roll | ErrBadTableMove | You must roll your dice first. |
| a roll before a keep | ErrBadTableMove | You must keep dice from your roll before you roll again. |
| a bad pick, a KEEP | ErrBadTableMove | Those dice cannot be kept. Pick dice that are showing, each only once. |
| a bad pick, a TURN: no such die (NEW, review) | ErrBadTableMove | There is no such die under your cup. |
| a keep of too few | ErrBadTableMove | You must keep more dice than that. |
| no table named | ErrNoTable | No table was named. |
| no time given for a roll or show | ErrBadTableMove | The table has no time for this move. |
| an unknown move | ErrBadTableMove | That is not a move a table accepts. |
| picks on a move that takes none | ErrBadTableMove | Dice can only be picked when keeping. |
| not a player of the run | ErrNoMember | Only a player of this run can move at a table. |
| no such table, or one the member cannot see | ErrNoTable | There is no such table in this run. |
| too far from the guards to sit | ErrOutOfRange | You are too far from the table's guards to sit down. |
| the table's guards cannot be reached | ErrInvalidSession | The table's guards cannot be reached right now: (cause) |
| a fault no player made | ErrInvalidSession | This table is in a state it cannot be played from: (cause) |

## Found

- The rests-on line: F1 to F4 hold; F4 with the finding that `View.Offered` is nil both for "no move" and "not built" — [rests-on comment](https://github.com/KirkDiggler/rpg-project/issues/1631#issuecomment-7531287363).
- No verb of the real session reaches `tableplay.ErrCannotPay` or `ErrNotInHand`: every `payCoin` and `payUse` is preceded by a `CanPay` that reads the same wallet or pool, and only `Fold` returns `ErrNotInHand`; their sentences are proven at the door and the translator — [gap](https://github.com/KirkDiggler/rpg-project/issues/1631#issuecomment-7532196133).
- The differential, session at `a303b55c` (the tag's head) against this head, `Manager.TableMove` and `Manager.Tables` on the cheat table site (alice, bob, carol, wallets 0 to 159 copper and guard purses 1 cp to 3 gp by seed, half the seeds with a turner and a watcher guard), seeded dice, 240 seeds x 80 calls = 19,200 calls, 4,829 accepted and 14,371 refused: the returned table, every viewer's tables, wallets, guards' coin, pots, the total, the dice, the record's events with audiences, each member's acts, sheets and NPCs are equal in all 19,200 (0 differences, 0 conservation violations). 208 refusals differ in their sentence, and in nothing else: 113 are a short dealer ("You cannot cover the stake of 2 silver, so you cannot be dealt in." became "You are N short of the 2 sp stake, so you cannot be dealt in."), 95 are a turn to a face past the die (`ErrInvalidSession`, "invalid session data: ... face out of range: 7 is outside 1..6" became `ErrBadTableMove`, "No die has that face. Turn a die to a face from 1 to 6."). On the new side every answer carried present offers equal to its view's list. The harness is the S8a reviewer's, adapted and never committed — [rpg-project#1631](https://github.com/KirkDiggler/rpg-project/issues/1631).
- Mutants tried and reverted: a step view handed a list fails `TestNoStepCarriesOffers`; the tables read built from alice's view for every viewer fails `TestEachViewersOffersAreTheirOwnAtEveryTable` and `TestAViewerWhoMayMakeNoMoveIsToldSoApartFromNotBuilt`; an added tableplay sentinel fails `TestEverySentinelATableVerbReturnsHasASentenceOfItsOwn` — [f97c6993](https://github.com/KirkDiggler/rpg-toolkit/commit/f97c6993).
- A turn to a die index that does not exist is `tablegame.ErrBadPick`, and a turn with no cup is `ErrNoCup`, both shared with keep and show; the review asked for sentences true for a turn, and the sentence is now chosen by the move tried (`tableWords.kind`) — [table_sentences.go](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s8b-words-and-offers/rulebooks/dnd5e/session/table_sentences.go).
- The sentinel guard also reads `play/tablegame/errors.go` and `tableplay/internal/handplay/errors.go`; a new sentinel in either must be worded or named never-returned / a fault — [table_every_sentinel_internal_test.go](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s8b-words-and-offers/rulebooks/dnd5e/session/table_every_sentinel_internal_test.go).
- `session` compiles against `rulebooks/dnd5e` at its pinned version, while the sentinel test reads `../tableplay/errors.go` of the checkout: a pin older than the checkout's sentinels would fail it until the pin moves — [table_every_sentinel_internal_test.go](https://github.com/KirkDiggler/rpg-toolkit/blob/feat/base-game-s8b-words-and-offers/rulebooks/dnd5e/session/table_every_sentinel_internal_test.go).

## Mistaken

- I ran only the table tests before the offers commit, and the boundary test (`TestNoInnerTypeCrossesTheBoundary`) failed on the whole-module run afterwards; its fix is a contract-list entry in its own commit, and the whole module now runs before a green is pushed — [92eaef61](https://github.com/KirkDiggler/rpg-toolkit/commit/92eaef61).
- My first expected figures in two red tests were wrong (80 copper reads "1 ep 3 sp", not "8 sp"; 1247 copper reads "12 gp 4 sp 7 cp" as the web writes it, not with platinum); the greens corrected them in the same commits and said so — [1337fa83](https://github.com/KirkDiggler/rpg-toolkit/commit/1337fa83).
- A first `git add -A` swept a red test into a chore commit; it was unpushed, so the commits were redone with explicit paths — [a9e03a09](https://github.com/KirkDiggler/rpg-toolkit/commit/a9e03a09).
