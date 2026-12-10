// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// senders_test.go is the table as a sender the encounter registers
// (rpg-project#1583, S6c): its moments, its notices, and the two levels of
// checking a row, over the site's own tables.

func tableSenderOf(t *testing.T) encounter.Sender {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t)))
	require.NoError(t, err)
	senders, err := session.SendersFor(compiled.GameTables)
	require.NoError(t, err)
	require.Len(t, senders, 1)

	return senders[0]
}

func TestASiteWithNoTableHasNoTableSender(t *testing.T) {
	senders, err := session.SendersFor(nil)
	require.NoError(t, err)
	require.Empty(t, senders, "a site with no table has the world's sender only")
}

func TestTheTableSenderIsRegisteredBesideTheWorldWithoutCollision(t *testing.T) {
	sender := tableSenderOf(t)
	require.Equal(t, session.TableSender, sender.Name())
	_, err := encounter.NewSenderSet(&encounter.NewSenderSetInput{Senders: []encounter.Sender{sender}})
	require.NoError(t, err, "its moments collide with none of the world's")

	words := map[string]encounter.BeatWord{}
	for _, m := range sender.Moments() {
		words[m.Word] = m
	}
	require.Len(t, words, 6)
	for _, picking := range []string{"dealt", "rolled", "table-turn"} {
		require.True(t, words[picking].Picks, "%s may pick (the sender says, per creature, whether it does: MomentPicks)", picking)
	}
	for _, quiet := range []string{"dealing", "caught", "sat"} {
		require.False(t, words[quiet].Picks, "%s picks nothing", quiet)
	}
	for _, naming := range []string{"caught", "sat"} {
		require.True(t, words[naming].Names, "%s names the one it is about", naming)
		require.NotEmpty(t, words[naming].About)
	}
	require.NotContains(t, words, "turn", "the world's own `turn` is not the table's")
	for word, m := range words {
		require.True(t, m.StepStands, "%s: his step stands when no row is open", word)
		require.False(t, m.Timed, "%s: only the world's clock raises a timed moment", word)
		require.Equal(t, encounter.WrittenInOn, m.Written.In)
		require.NotEmpty(t, m.Label)
	}
}

func TestTheTableSenderDeclaresTheNoticesItHands(t *testing.T) {
	notices := tableSenderOf(t).Notices()
	for _, want := range []string{"pot", "stake", "kept", "dice_left", "roll", "best_showing", "showing.1", "showing.6", "cup.3", "kept.6"} {
		require.Contains(t, notices, want)
	}
	require.NotContains(t, notices, "showing.7", "the site's die has six faces")
	require.NotContains(t, notices, "turns_left", "retired: every score is handed by its own name")
}

// THE TWO LEVELS OF LEGALITY: a creature seated at a table is judged against
// the game he sits at, one seated nowhere against what some game on the site
// has. Never accepted at seating to fail at play.
func TestTheTableSenderJudgesARowAtTwoLevels(t *testing.T) {
	sender := tableSenderOf(t)
	row := func(raw string) *behavior.Answer { return &behavior.Answer{Weight: 1, Host: json.RawMessage(raw)} }
	check := func(raw, creature string) error {
		return sender.CheckRow(&encounter.CheckRowInput{Key: "hand", Row: row(raw), Creature: encounter.MemberID(creature)})
	}
	require.NoError(t, check(`{"keep":{"faces":[6]}}`, "guard-1"), "positive first: a face of his die")
	err := check(`{"keep":{"faces":[7]}}`, "guard-1")
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
	require.Contains(t, err.Error(), "face 7 is not a face of the die")
	require.NoError(t, check(`{"keep":{"faces":[6]}}`, ""), "level 1: some game has a 6")
	require.ErrorIs(t, check(`{"keep":{"faces":[7]}}`, ""), encounter.ErrBadAnswer, "level 1: no game on the site has a 7")
	require.ErrorIs(t, check(`{}`, "guard-1"), encounter.ErrBadAnswer, "a row that says nothing")
	empty := sender.CheckRow(&encounter.CheckRowInput{Key: "hand", Row: &behavior.Answer{Weight: 1}})
	require.ErrorIs(t, empty, encounter.ErrBadAnswer, "a row with no host answer is not the table's")
}

func TestTheTableSenderReadsOnlyTheNumbersItWasHanded(t *testing.T) {
	sender := tableSenderOf(t)
	turn := &behavior.Answer{Weight: 1, Host: json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)}
	require.True(t, sender.Open(turn, behavior.Facts{Numbers: map[string]int{"Palm-uses": 1}}))
	require.False(t, sender.Open(turn, behavior.Facts{Numbers: map[string]int{"Palm-uses": 0}}))
	require.True(t, sender.Open(turn, behavior.Facts{}), "a move whose uses are not handed is not limited")
	require.Equal(t, "", sender.Kind(turn))
}

func TestTheTableSenderSaysEveryRowAsAClauseThatFollowsTheCreature(t *testing.T) {
	sender := tableSenderOf(t)
	for _, raw := range []string{`{"keep":{"best":2}}`, `{"keep":{"best_scores":3}}`, `{"keep":{"faces":[3,5]}}`,
		`{"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best":1}}`, `{"watch":true}`} {
		words, err := sender.Words(&encounter.RowWordsInput{Row: &behavior.Answer{Weight: 1, Host: json.RawMessage(raw)}, Who: "the guard"})
		require.NoError(t, err, raw)
		for _, clause := range []string{words.Full, words.Folded} {
			require.NotEmpty(t, clause)
			require.False(t, unicode.IsUpper([]rune(clause)[0]), "%q follows the creature", clause)
			require.False(t, strings.HasSuffix(clause, "."), "%q: the reader adds the stop", clause)
		}
	}
	_, err := sender.Decode([]byte(`{"keep":{"faces":[5,3]}}`))
	require.NoError(t, err)
	_, err = sender.Decode([]byte(`{"keep":{}}`))
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
}

// TWO TABLES, TWO DICE: a row is judged against the die of the table its
// creature sits at. guard-1 sits at a six-sided table and guard-2 at a
// four-sided one; a row that keeps the 5s is legal for the one and refused for
// the other, naming the die and the table, at the site's load.
func TestARowIsJudgedAgainstTheDieOfTheTableItsCreatureSitsAt(t *testing.T) {
	site := func(creature string) error {
		routine := "  fives:\n    recipe:\n      ref: site:behaviors:fives\n      initial: ready\n      states:\n        ready:\n          transitions:\n            - on: rolled\n              do:\n                - pick: hand\n" +
			"    table:\n      hand:\n        from: table\n        rows:\n          - { keep: { faces: [5] } }\n"
		bind := map[string]string{
			"guard-1": guard1Own + "        behaviors: [ { id: fives, use: fives } ]\n",
			"guard-2": guard2Own + "        behaviors: [ { id: fives, use: fives } ]\n",
		}
		pairs := []string{
			"games:\n  ladys-favor:", "behaviorDefinitions:\n" + routine + "games:\n  ladys-favor:",
			"\ngameTables:\n", knucklebones + "\ngameTables:\n",
			"      - npc: guard-2\n        purse: \"3 gp\"\n  - id: far-table\n    name: The far table\n    game: ladys-favor\n",
			"  - id: far-table\n    name: The far table\n    game: knucklebones\n",
			"npc: guard-far", "npc: guard-2",
		}
		if creature == "guard-1" {
			pairs = append(pairs, guard1Own, bind["guard-1"])
		} else {
			pairs = append(pairs, guard2Own, bind["guard-2"])
		}
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(tableSiteText(t, pairs...)), SendersFor: session.SendersFor})

		return err
	}
	require.NoError(t, site("guard-1"), "positive first: a 5 is a face of the six-sided die guard-1 sits at")
	err := site("guard-2")
	require.Error(t, err, "and not of the four-sided die guard-2 sits at")
	require.Contains(t, err.Error(), "face 5 is not a face of the die: they are 1 to 4")
	require.Contains(t, err.Error(), "far-table", "naming the table")
}

// A NUMBER A ROW TESTS MUST BE ONE THE SENDER DECLARES, EXACTLY: the encounter
// checks a `number` row against its list's sender's notices at the site's load,
// so a face the site's die does not have is refused by name.
func TestARowTestingANumberTheTableDoesNotHandIsRefusedByName(t *testing.T) {
	load := func(name string) error {
		rows := "          - { when: [{ number: { name: " + name + ", at_least: 1 } }], keep: { best: 1 } }\n"
		text := tableSiteText(t,
			"games:\n  ladys-favor:", "behaviorDefinitions:\n"+sendersGambler(rows)+"games:\n  ladys-favor:",
			guard1Own, guard1Own+"        behaviors: [ { id: gambler, use: gambler } ]\n")
		_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(text), SendersFor: session.SendersFor})

		return err
	}
	require.NoError(t, load("showing.6"), "positive first: the last face of the site's die is handed")
	require.NoError(t, load("pot"))
	err := load("showing.7")
	require.Error(t, err, "a seventh face is not handed on a six-sided die")
	require.Contains(t, err.Error(), "showing.7")
	require.Error(t, load("purse"), "a purse is never handed")
}

// ---- the table's words served with no site in hand ---------------------------------

func vocabularyWords(t *testing.T) encounter.MachineWordsTable {
	t.Helper()
	senders, err := session.VocabularySenders()
	require.NoError(t, err)
	set, err := encounter.NewSenderSet(&encounter.NewSenderSetInput{Senders: senders})
	require.NoError(t, err, "its moments collide with none of the world's")

	return encounter.MachineWordsWith(&encounter.MachineWordsWithInput{Senders: set})
}

// THE STUDIO LEARNS THE TABLE'S MOMENTS WITH NO SITE IN HAND: the words served
// over the vocabulary sender list every moment of the table, with the sender's
// name and the flags the real sender declares, and the world's words are the
// world's untouched. Positive first.
func TestTheVocabularySenderServesTheTablesMomentsWithNoSite(t *testing.T) {
	served := vocabularyWords(t)
	real := tableSenderOf(t)

	got := map[string]encounter.BeatWord{}
	var world []encounter.BeatWord
	for _, b := range served.Beats {
		if b.Sender == session.TableSender {
			got[b.Word] = b
		} else {
			world = append(world, b)
		}
	}
	require.Len(t, got, 6, "positive first: every moment of the table is served")
	for _, want := range real.Moments() {
		have, ok := got[want.Word]
		require.True(t, ok, "%s is served", want.Word)
		have.Sender = want.Sender
		require.Equal(t, want, have, "%s is declared as the real sender declares it", want.Word)
	}
	for _, word := range []string{"dealing", "dealt", "rolled", "table-turn", "caught", "sat"} {
		require.Contains(t, got, word)
	}

	plain := encounter.MachineWords()
	wantWorld, err := json.Marshal(plain.Beats)
	require.NoError(t, err)
	haveWorld, err := json.Marshal(world)
	require.NoError(t, err)
	require.Equal(t, string(wantWorld), string(haveWorld), "the world's words are byte-identical to MachineWords()")
}

// THE VOCABULARY SENDER HANDS THE NUMBERS THAT DEPEND ON NO SITE, exactly: the
// fixed names, and none of a die's faces.
func TestTheVocabularySenderDeclaresTheSiteIndependentNumbers(t *testing.T) {
	senders, err := session.VocabularySenders()
	require.NoError(t, err)
	require.ElementsMatch(t,
		[]string{"best_showing", "dice_left", "kept", "pot", "roll", "stake"}, senders[0].Notices())
	for _, n := range senders[0].Notices() {
		require.False(t, strings.HasPrefix(n, "showing."), "%s is a die's face, a site's", n)
	}
}

// A VOCABULARY SENDER JUDGES NOTHING, and so can never be passed to a site's
// load by mistake and have rows accepted unchecked.
func TestTheVocabularySenderRefusesToJudgeARow(t *testing.T) {
	senders, err := session.VocabularySenders()
	require.NoError(t, err)
	require.Len(t, senders, 1)
	sender := senders[0]
	row := &behavior.Answer{Weight: 1, Host: json.RawMessage(`{"keep":{"best":1}}`)}

	_, err = sender.Decode([]byte(`{"keep":{"best":1}}`))
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
	require.Contains(t, err.Error(), "a vocabulary sender does not judge rows")
	err = sender.CheckRow(&encounter.CheckRowInput{Key: "hand", Row: row})
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
	require.Contains(t, err.Error(), "a vocabulary sender does not judge rows")
	_, err = sender.Words(&encounter.RowWordsInput{Row: row})
	require.ErrorIs(t, err, encounter.ErrBadAnswer)
	require.False(t, sender.Open(row, behavior.Facts{Numbers: map[string]int{"Palm-uses": 3}}))

	// and a site loaded with it as its factory refuses a list that states the table.
	text := tableSiteText(t,
		"games:\n  ladys-favor:", "behaviorDefinitions:\n"+sendersGambler("          - { keep: { faces: [3] } }\n")+"games:\n  ladys-favor:",
		guard1Own, guard1Own+"        behaviors: [ { id: gambler, use: gambler } ]\n")
	_, err = dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(text),
		SendersFor: func([]dungeonspec.CompiledGameTable) ([]encounter.Sender, error) { return session.VocabularySenders() }})
	require.Error(t, err, "a vocabulary sender accepts no row: the site is refused")
	require.Contains(t, err.Error(), "a vocabulary sender does not judge rows")
}

// A SITE WITH NO TABLE GETS NO TABLE SENDER, vocabulary or not.
func TestASiteWithNoTableStillGetsNoSenderFromSendersFor(t *testing.T) {
	senders, err := session.SendersFor(nil)
	require.NoError(t, err)
	require.Empty(t, senders)
}

// knucklebones is a second game for the two-tables test: three dice of four
// faces, written the way the page writes Lady's Favor (a placeholder of ours).
const knucklebones = `  knucklebones:
    name: Knucklebones
    pieces:
      d4:
        kind: die
        faces: [{ face: 1, value: 1 }, { face: 2, value: 2 }, { face: 3, value: 3 }, { face: 4, value: 4 }]
    places:
      unrolled: { seenBy: everyone, show: count }
      cup:      { seenBy: owner }
      showing:  { seenBy: everyone }
      kept:     { seenBy: everyone }
    eachPlayerStarts:
      - { pieces: 3, of: d4, in: unrolled }
    steps:
      - open: { cost: stake, into: pot }
      - turns:
          moves: [roll, show, keep, watch]
          doneWhen: [{ place: kept, holds: 3 }]
          endsWhen: [{ playersLeft: 1 }]
      - settle: { from: pot }
    winner: { highest: total, of: kept }
    tie: split
    scores:
      pot:   { shared: true }
      watch: { perPlayer: true, perHand: true }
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
`
