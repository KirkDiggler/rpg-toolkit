// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// written_game_refusals_test.go: what a written game may not say
// (rpg-project#1680, ruling 39). Every closed list (a step word, a test shape,
// a verb, a pick word, a winner or tie word, a receiver word, a request kind)
// refuses a word outside it BY NAME, saying what may be written there; every
// name a game uses (a place, a move, a score, a status) must be one the game
// or the site declares. Each case starts from one of the two games the spelling
// page writes whole, which compile, and changes ONE thing: a fresh input, so the
// refusal is that thing's and nothing else's.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const (
	lady    = "ladys-favor"
	contest = "drinking-contest"
)

const (
	placesAre = "the places are cup, kept, showing, unrolled"
	movesAre  = "the moves are keep, palm, roll, show, watch"
	scoresAre = "the scores are palm-uses, pot, watch"
	testShape = "a test is one of `{ place: <place>, holds: <number> }`, `{ place: <place>, empty: <true or false> }`, " +
		"`{ playersLeft: <number> }` or `{ score: <score>, reaches: <number> }`"
	stepWords = "write one of open, repeat, round, settle, turns"
	skillWord = "acrobatics, animal-handling, arcana, athletics, deception, history, insight, intimidation, investigation, " +
		"medicine, nature, perception, performance, persuasion, religion, sleight-of-hand, stealth, survival"
)

// changed is the named game's file with ONE place old written as replacement.
func changed(t *testing.T, game, old, replacement string, all bool) string {
	t.Helper()
	source := writtenGameSource(t, game)
	if all {
		require.Contains(t, source, old, "the game says %q", old)

		return strings.ReplaceAll(source, old, replacement)
	}
	require.Equal(t, 1, strings.Count(source, old), "the game says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

type refusalCase struct {
	name, game, old, new string
	all                  bool
	path, message        string
}

func runRefusals(t *testing.T, cases []refusalCase) {
	t.Helper()
	for _, game := range []string{lady, contest} {
		_, err := dungeonspec.Load([]byte(writtenGameSource(t, game)))
		require.NoError(t, err, "positive first: %s as written compiles", game)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, changed(t, c.game, c.old, c.new, c.all)), c.path, c.message)
		})
	}
}

func TestWrittenGame_APieceAPlaceAndAStartAreRefusedByTheirWords(t *testing.T) {
	runRefusals(t, []refusalCase{
		{name: "a piece kind outside the list", game: lady, old: "kind: die", new: "kind: card",
			path: "games.ladys-favor.pieces.d6.kind", message: "\"card\" is not a kind of piece: write `kind: die`"},
		{name: "a face written twice", game: lady, old: "{ face: 2, value: 2 }", new: "{ face: 1, value: 2 }",
			path: "games.ladys-favor.pieces.d6.faces[1].face", message: "face 1 is written twice on piece \"d6\": each face has its own number"},
		{name: "a piece with one face", game: lady,
			old: "faces:\n          - { face: 1, value: 1 }\n          - { face: 2, value: 2 }\n          - { face: 3, value: 0 }\n" +
				"          - { face: 4, value: 4 }\n          - { face: 5, value: 5 }\n          - { face: 6, value: 6 }\n",
			new:  "faces: [{ face: 1, value: 1 }]\n",
			path: "games.ladys-favor.pieces.d6.faces", message: "a piece has at least two faces: write one `{ face: 1, value: 1 }` for each"},
		{name: "who sees a place, outside the list", game: lady, old: "cup:      { seenBy: owner }", new: "cup:      { seenBy: nobody }",
			path: "games.ladys-favor.places.cup.seenBy", message: "\"nobody\" is not who sees a place: write `seenBy: everyone` or `seenBy: owner`"},
		{name: "who sees a place, left out", game: lady, old: "cup:      { seenBy: owner }", new: "cup:      {}",
			path: "games.ladys-favor.places.cup.seenBy", message: "\"\" is not who sees a place: write `seenBy: everyone` or `seenBy: owner`"},
		{name: "how a pile is shown, outside the list", game: lady, old: "show: count", new: "show: list",
			path: "games.ladys-favor.places.unrolled.show", message: "\"list\" is not how a pile is shown: write `show: count`, or leave it out"},
		{name: "a start names a piece the game lacks", game: lady, old: "of: d6", new: "of: d8",
			path: "games.ladys-favor.eachPlayerStarts[0].of", message: "\"d8\" is not a piece of this game: the pieces are d6"},
		{name: "a start names a place the game lacks", game: lady, old: "in: unrolled }", new: "in: pile }",
			path: "games.ladys-favor.eachPlayerStarts[0].in", message: "\"pile\" is not a place of this game: " + placesAre},
		{name: "a start of no pieces", game: lady, old: "pieces: 5", new: "pieces: 0",
			path: "games.ladys-favor.eachPlayerStarts[0].pieces", message: "a player starts with at least one piece: write `pieces: 5`"},
	})
}

func TestWrittenGame_AScoreIsRefusedByItsWordsAndTheTablesOwnNames(t *testing.T) {
	const own = " is a score the table keeps for itself: name this score something else"
	runRefusals(t, []refusalCase{
		{name: "the table's own rolls", game: lady, old: "palm-uses", new: "rolls", all: true,
			path: "games.ladys-favor.scores.rolls", message: "`rolls`" + own},
		{name: "the table's own watch-next", game: lady, old: "pot", new: "watch-next", all: true,
			path: "games.ladys-favor.scores.watch-next", message: "`watch-next`" + own},
		{name: "the table's own watch-marked", game: contest, old: "kitty", new: "watch-marked", all: true,
			path: "games.drinking-contest.scores.watch-marked", message: "`watch-marked`" + own},
		{name: "shared and per player", game: lady, old: "pot:       { shared: true }", new: "pot:       { shared: true, perPlayer: true }",
			path: "games.ladys-favor.scores.pot", message: "a score is `shared` or `perPlayer`, not both"},
		{name: "a negative start", game: lady, old: "start: 3", new: "start: -1",
			path: "games.ladys-favor.scores.palm-uses.start", message: "a score starts at zero or more: write `start: 3`"},
	})
}

func TestWrittenGame_AStepIsRefusedByItsWordAndItsNames(t *testing.T) {
	runRefusals(t, []refusalCase{
		{name: "a step of no word", game: lady, old: "- settle: { from: pot }", new: "- {}",
			path: "games.ladys-favor.steps[2]", message: "a step is written in one word: " + stepWords},
		{name: "a step of two words", game: lady, old: "- settle: { from: pot }", new: "- settle: { from: pot }\n        round: { moves: [roll] }",
			path: "games.ladys-favor.steps[2]", message: "a step is written in one word, and this one has two (round, settle): write each as its own step"},
		{name: "a step word outside the list", game: lady, old: "- settle: { from: pot }", new: "- payout: { from: pot }",
			path: "games.ladys-favor.steps[2].payout", message: "\"payout\" is not a key this build reads: they are open, repeat, round, settle, turns"},
		{name: "a step names a move the game lacks", game: lady, old: "watch, palm]", new: "watch, pam]",
			path: "games.ladys-favor.steps[1].turns.moves[4]", message: "\"pam\" is not a move of this game: " + movesAre},
		{name: "a cost outside the list", game: lady, old: "cost: stake", new: "cost: gold",
			path: "games.ladys-favor.steps[0].open.cost", message: "\"gold\" is not what a hand opens with: write `cost: stake`"},
		{name: "an open lands in a score the game lacks", game: lady, old: "- open: { cost: stake, into: pot }", new: "- open: { cost: stake, into: potte }",
			path: "games.ladys-favor.steps[0].open.into", message: "\"potte\" is not a score of this game: " + scoresAre},
		{name: "a settle from a score the game lacks", game: lady, old: "- settle: { from: pot }", new: "- settle: { from: potte }",
			path: "games.ladys-favor.steps[2].settle.from", message: "\"potte\" is not a score of this game: " + scoresAre},
		{name: "a raise of a score the game lacks", game: contest, old: "raise: { dc: 1 }", new: "raise: { dcc: 1 }",
			path: "games.drinking-contest.steps[1].repeat.raise.dcc", message: "\"dcc\" is not a score of this game: the scores are dc, drinks, kitty"},
		{name: "a raise by nothing", game: contest, old: "raise: { dc: 1 }", new: "raise: { dc: 0 }",
			path: "games.drinking-contest.steps[1].repeat.raise.dc", message: "a repeat raises a score by at least 1: write `raise: { dc: 1 }`"},
		{name: "a step inside a repeat names a move the game lacks", game: contest, old: "moves: [drink]", new: "moves: [drnk]",
			path: "games.drinking-contest.steps[1].repeat.steps[0].round.moves[0]", message: "\"drnk\" is not a move of this game: the moves are drink"},
	})
}

func TestWrittenGame_ATestIsRefusedByItsShapeAndItsNames(t *testing.T) {
	runRefusals(t, []refusalCase{
		{name: "a test key outside the list", game: lady, old: "{ place: kept, holds: 5 }", new: "{ place: kept, hold: 5 }",
			path:    "games.ladys-favor.steps[1].turns.doneWhen[0].hold",
			message: "\"hold\" is not a key this build reads: they are empty, holds, place, playersLeft, reaches, score"},
		{name: "a place with no count", game: lady, old: "{ place: kept, holds: 5 }", new: "{ place: kept }",
			path: "games.ladys-favor.steps[1].turns.doneWhen[0]", message: testShape},
		{name: "two counts at once", game: lady, old: "{ place: kept, holds: 5 }", new: "{ place: kept, holds: 5, empty: false }",
			path: "games.ladys-favor.steps[1].turns.doneWhen[0]", message: testShape},
		{name: "a count with no place", game: lady, old: "{ place: kept, holds: 5 }", new: "{ holds: 5 }",
			path: "games.ladys-favor.steps[1].turns.doneWhen[0]", message: testShape},
		{name: "an empty test", game: lady, old: "{ playersLeft: 1 }", new: "{}",
			path: "games.ladys-favor.steps[1].turns.endsWhen[0]", message: testShape},
		{name: "a test names a place the game lacks", game: lady, old: "{ place: kept, holds: 5 }", new: "{ place: kpt, holds: 5 }",
			path: "games.ladys-favor.steps[1].turns.doneWhen[0].place", message: "\"kpt\" is not a place of this game: " + placesAre},
		{name: "a move's test names a place the game lacks", game: lady, old: "- { place: cup, empty: true }", new: "- { place: cp, empty: true }",
			path: "games.ladys-favor.moves.roll.when[0].place", message: "\"cp\" is not a place of this game: " + placesAre},
		{name: "a test names a score the game lacks", game: lady, old: "{ score: palm-uses, reaches: 1 }", new: "{ score: palm-use, reaches: 1 }",
			path: "games.ladys-favor.moves.palm.when[1].score", message: "\"palm-use\" is not a score of this game: " + scoresAre},
		{name: "an until test of the repeat", game: contest, old: "until: [{ playersLeft: 1 }]", new: "until: [{ place: cup, empty: true }]",
			path: "games.drinking-contest.steps[1].repeat.until[0].place", message: "\"cup\" is not a place of this game: this game writes no places"},
	})
}

func TestWrittenGame_AMoveIsRefusedByItsVerbItsKeysAndItsNames(t *testing.T) {
	runRefusals(t, []refusalCase{
		{name: "two verbs", game: lady, old: "does: { roll: unrolled, into: cup }", new: "does: { roll: unrolled, reveal: unrolled, into: cup }",
			path: "games.ladys-favor.moves.roll.does", message: "`does` holds one verb, and this has two (roll, reveal): write one of roll, reveal, move, turn"},
		{name: "no verb", game: lady, old: "does: { roll: unrolled, into: cup }", new: "does: { into: cup }",
			path: "games.ladys-favor.moves.roll.does", message: "`does` holds one verb: write one of roll, reveal, move, turn"},
		{name: "a verb with no place to go", game: lady, old: "does: { roll: unrolled, into: cup }", new: "does: { roll: unrolled }",
			path: "games.ladys-favor.moves.roll.does.into", message: "`roll` needs `into:`, the place its pieces go"},
		{name: "a key of another verb", game: lady, old: "does: { roll: unrolled, into: cup }", new: "does: { roll: unrolled, into: cup, pick: any }",
			path: "games.ladys-favor.moves.roll.does.pick", message: "`pick` belongs to `turn`, and this move does `roll`"},
		{name: "a rest on a reveal", game: lady, old: "does: { reveal: cup, into: showing }", new: "does: { reveal: cup, into: showing, rest: cup }",
			path: "games.ladys-favor.moves.show.does.rest", message: "`rest` belongs to `move`, and this move does `reveal`"},
		{name: "a verb takes from a place the game lacks", game: lady, old: "does: { reveal: cup, into: showing }", new: "does: { reveal: cp, into: showing }",
			path: "games.ladys-favor.moves.show.does.reveal", message: "\"cp\" is not a place of this game: " + placesAre},
		{name: "a verb puts into a place the game lacks", game: lady, old: "does: { reveal: cup, into: showing }", new: "does: { reveal: cup, into: shwing }",
			path: "games.ladys-favor.moves.show.does.into", message: "\"shwing\" is not a place of this game: " + placesAre},
		{name: "a move's rest is a place the game lacks", game: lady, old: "rest: unrolled", new: "rest: pile",
			path: "games.ladys-favor.moves.keep.does.rest", message: "\"pile\" is not a place of this game: " + placesAre},
		{name: "a keep of at least nothing", game: lady, old: "atLeast: 1", new: "atLeast: 0",
			path: "games.ladys-favor.moves.keep.does.atLeast", message: "a move keeps at least one piece: write `atLeast: 1`"},
		{name: "a turn with no pick", game: lady, old: "does: { turn: cup, pick: any }", new: "does: { turn: cup }",
			path: "games.ladys-favor.moves.palm.does.pick", message: "`turn` needs `pick:`: write `pick: any`, `pick: highest` or `pick: lowest`"},
		{name: "a pick outside the list", game: lady, old: "pick: any", new: "pick: biggest",
			path: "games.ladys-favor.moves.palm.does.pick", message: "\"biggest\" is not how a die is picked: write `pick: any`, `pick: highest` or `pick: lowest`"},
		{name: "a face no piece has", game: lady, old: "does: { turn: cup, pick: any }", new: "does: { turn: cup, pick: any, to: [3, 7] }",
			path: "games.ladys-favor.moves.palm.does.to[1]", message: "7 is not a face of any piece of this game: the faces are 1, 2, 3, 4, 5, 6"},
		{name: "a face listed twice", game: lady, old: "does: { turn: cup, pick: any }", new: "does: { turn: cup, pick: any, to: [3, 3] }",
			path: "games.ladys-favor.moves.palm.does.to[1]", message: "face 3 is listed twice: a list of faces names each once"},
		{name: "two requests", game: lady, old: "asks: { skill: perception }", new: "asks: { skill: perception, save: constitution }",
			path: "games.ladys-favor.moves.watch.asks", message: "`asks` is one request: write `{ skill: <skill> }` or `{ save: <ability> }`"},
		{name: "no request", game: lady, old: "asks: { skill: perception }", new: "asks: {}",
			path: "games.ladys-favor.moves.watch.asks", message: "`asks` is one request: write `{ skill: <skill> }` or `{ save: <ability> }`"},
		{name: "a skill outside the list", game: lady, old: "skill: perception", new: "skill: percepton",
			path: "games.ladys-favor.moves.watch.asks.skill", message: "\"percepton\" is not a skill: write one of " + skillWord},
		{name: "a save outside the list", game: contest, old: "save: constitution", new: "save: con",
			path:    "games.drinking-contest.moves.drink.asks.save",
			message: "\"con\" is not an ability: write one of charisma, constitution, dexterity, intelligence, strength, wisdom"},
		{name: "a move sets a score the game lacks", game: lady, old: "sets: watch", new: "sets: wach",
			path: "games.ladys-favor.moves.watch.sets", message: "\"wach\" is not a score of this game: " + scoresAre},
		{name: "a move pays a score the game lacks", game: lady, old: "pays: { palm-uses: 1 }", new: "pays: { palm-usess: 1 }",
			path: "games.ladys-favor.moves.palm.pays.palm-usess", message: "\"palm-usess\" is not a score of this game: " + scoresAre},
		{name: "a move pays nothing", game: lady, old: "pays: { palm-uses: 1 }", new: "pays: { palm-uses: 0 }",
			path: "games.ladys-favor.moves.palm.pays.palm-uses", message: "a move pays at least 1: write `pays: { palm-uses: 1 }`"},
		{name: "a move goes out below a score the game lacks", game: contest, old: "outBelow: dc", new: "outBelow: dcc",
			path: "games.drinking-contest.moves.drink.outBelow", message: "\"dcc\" is not a score of this game: the scores are dc, drinks, kitty"},
	})
}

func TestWrittenGame_AnEffectIsRefusedByItsWordsAndItsNames(t *testing.T) {
	runRefusals(t, []refusalCase{
		{name: "a moment outside the list", game: contest, old: "moment: ask_failed", new: "moment: ask_lost",
			path:    "games.drinking-contest.on[0].moment",
			message: "\"ask_lost\" is not a moment an effect hangs on: write one of ask_answered, ask_failed, player_folded, go_ended, step_started, step_ended, hand_started, hand_ended, paid, settled"},
		{name: "a receiver outside the list", game: contest, old: "to: the_player", new: "to: the_dealer",
			path: "games.drinking-contest.on[0].to", message: "\"the_dealer\" is not who an effect is for: write `to: the_player` or `to: everyone_in`"},
		{name: "an effect names a move the game lacks", game: contest, old: "move: drink,", new: "move: drunk,",
			path: "games.drinking-contest.on[0].move", message: "\"drunk\" is not a move of this game: the moves are drink"},
		{name: "a status the site does not declare", game: contest, old: "give: { status: tipsy }", new: "give: { status: tispy }",
			path: "games.drinking-contest.on[0].give.status", message: "\"tispy\" is not a status of this site: the statuses declared are tipsy"},
		{name: "a give of no status", game: contest, old: "give: { status: tipsy }", new: "give: {}",
			path: "games.drinking-contest.on[0].give.status", message: "`give` names the status given: write `status: <id>` (the statuses declared are tipsy)"},
		{name: "an effect that gives nothing", game: contest, old: ", give: { status: tipsy } }", new: " }",
			path: "games.drinking-contest.on[0].give", message: "an effect gives something: write `give: { status: <id> }`"},
		{name: "a give key outside the list", game: contest, old: "give: { status: tipsy }", new: "give: { status: tipsy, item: ale }",
			path: "games.drinking-contest.on[0].give.item", message: "\"item\" is not a key this build reads: they are status"},
	})
}

func TestWrittenGame_AWinnerATieAndABeatAreRefusedByTheirWords(t *testing.T) {
	const winners = "a game says who wins: write `winner: { lowest: total }` or `winner: { highest: total }`"
	runRefusals(t, []refusalCase{
		{name: "no winner", game: contest, old: "    winner: { highest: total }\n", new: "",
			path: "games.drinking-contest.winner", message: winners},
		{name: "two winners", game: contest, old: "winner: { highest: total }", new: "winner: { highest: total, lowest: total }",
			path: "games.drinking-contest.winner", message: winners},
		{name: "a winner read from nothing the game has", game: lady, old: "lowest: total", new: "lowest: sum",
			path: "games.ladys-favor.winner.lowest", message: "\"sum\" is not what a winner is read from: write `lowest: total`"},
		{name: "a winner of a place the game lacks", game: lady, old: "of: kept }", new: "of: kpt }",
			path: "games.ladys-favor.winner.of", message: "\"kpt\" is not a place of this game: " + placesAre},
		{name: "no tie word", game: contest, old: "    tie: split\n", new: "",
			path: "games.drinking-contest.tie", message: "a game says what a tie does: write `tie: split`"},
		{name: "a tie outside the list", game: contest, old: "tie: split", new: "tie: toss",
			path: "games.drinking-contest.tie", message: "\"toss\" is not how a tie is settled: write `tie: split`"},
		{name: "a negative beat", game: lady, old: "showBeatSeconds: 3", new: "showBeatSeconds: -1",
			path: "games.ladys-favor.showBeatSeconds", message: "showBeatSeconds is how many seconds the beat lasts on a show, zero or more: write `showBeatSeconds: 3`"},
	})
}

func TestWrittenGame_AGameWithNoStepsOrMovesIsRefused(t *testing.T) {
	const steps = "    steps:\n      - open: { cost: stake, into: kitty }\n      - repeat:\n          until: [{ playersLeft: 1 }]\n" +
		"          raise: { dc: 1 }\n          steps:\n            - round: { moves: [drink] }\n      - settle: { from: kitty }\n"
	const moves = "    moves:\n      drink:\n        onYourTurn: true\n        asks: { save: constitution }\n        sets: drinks\n        outBelow: dc\n"
	runRefusals(t, []refusalCase{
		{name: "no steps", game: contest, old: steps, new: "",
			path: "games.drinking-contest.steps", message: "a game has steps: write `steps:` with at least one step"},
		{name: "no moves", game: contest, old: moves, new: "",
			path: "games.drinking-contest.moves", message: "a game has moves: write `moves:` with at least one move"},
	})
}

func TestWrittenGame_AStatusAGameGivesIsCountedAsUsedNoLineIsNeeded(t *testing.T) {
	source := writtenGameSource(t, contest)
	require.NotContains(t, source, "apply_status", "no dialogue line or row gives the status")
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err, "the site declares tipsy and only the game gives it")
	effect := compiled.GameTables[0].Game.Written.On[0]
	require.Equal(t, "tipsy", effect.Give.Status)
	require.JSONEq(t, `{"name":"Tipsy (placeholder)","maintenance":[{"ends_on":"rest"}]}`, string(effect.Give.Block),
		"carried in the author's words and nothing added, so the host finds it with the effect")
}
