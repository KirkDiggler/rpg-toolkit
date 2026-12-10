// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"sort"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// WordsSuite is the table's sender built from its tables (rpg-project#1592).
type WordsSuite struct{ suite.Suite }

func TestWordsSuite(t *testing.T) { suite.Run(t, new(WordsSuite)) }

func fourSided() tableplay.Game {
	g := tableplay.WrittenDice(tableplay.DiceNumbers{Dice: 3, Sides: 4, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4}}, nil, 0, tableplay.PalmSpec{Name: "Palm"})
	g.ID, g.Name = "knucklebones", "Knucklebones"

	return g
}

func (s *WordsSuite) words() *tableplay.Words {
	six := tableplay.WrittenDice(ladysFavor, ladysSlots, 0, tableplay.PalmSpec{Name: "Palm"})
	w, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{
		{ID: "mess-hall-table", Game: six, Members: []string{"guard-a", "guard-b"}},
		{ID: "bone-table", Game: fourSided(), Members: []string{"gnome"}},
	}, Host: anyHost})
	s.Require().NoError(err)

	return w
}

func (s *WordsSuite) TestTheNoticesAreTheGamesOwnFaces() {
	w := s.words()
	got := w.Notices()
	s.True(sort.StringsAreSorted(got))
	s.Contains(got, "showing.6", "positive first: the six-sided game's face is declared")
	s.NotContains(got, "showing.7")
	s.Contains(got, "showing.1")
	s.Equal(tableplay.NoticesFor(messHall().Game), got, "the site's most sides is six")

	only, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{{ID: "t", Game: fourSided()}}, Host: anyHost})
	s.Require().NoError(err)
	s.Contains(only.Notices(), "showing.4")
	s.NotContains(only.Notices(), "showing.5", "a site of one four-sided game declares four faces")
}

// A notice for a face the seated game's die lacks is simply not handed: the key
// set of a telling is the seat's own game's, per game.
func (s *WordsSuite) TestAGuardIsHandedOnlyHisGamesFaces() {
	settings := messHall()
	settings.Game = fourSided()
	data := newTable(s.T(), settings, "ana")
	t := &scriptTeller{}
	_, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), doorFor(data, map[string]int{"ana": 1000}), nil), Roller: threes{}, Teller: t,
	})
	s.Require().NoError(err)
	s.Require().NotEmpty(t.tellings)
	for _, in := range t.tellings {
		keys := make([]string, 0, len(in.Numbers))
		for k := range in.Numbers {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		s.Equal(tableplay.NoticesFor(fourSided()), keys, "%s: exactly the four-sided game's names", in.Moment)
		s.NotContains(in.Numbers, "showing.5")
		s.Contains(s.words().Notices(), "showing.4", "and all of them are declared by the site's sender")
	}
}

func (s *WordsSuite) TestTheRowCheckHasTwoLevels() {
	w := s.words()
	six := json.RawMessage(`{"keep":{"faces":[6]}}`)
	seven := json.RawMessage(`{"keep":{"faces":[7]}}`)

	s.Require().NoError(w.CheckRow(six, "guard-a"), "level 2, positive first: legal at the six-sided table")
	err := w.CheckRow(six, "gnome")
	s.Require().ErrorIs(err, tableplay.ErrBadAnswer, "level 2: refused at the four-sided table")
	s.Contains(err.Error(), "face 6 is not a face of the die: they are 1 to 4")
	s.Contains(err.Error(), `at the table "bone-table", where gnome sits`)
	s.Require().NoError(w.CheckRow(six, ""), "level 1: possible on some game the site has")
	s.Require().NoError(w.CheckRow(six, "nobody-seated"), "a creature seated at no table is judged at level 1")

	err = w.CheckRow(seven, "")
	s.Require().ErrorIs(err, tableplay.ErrBadAnswer, "level 1: a face no die on the site has")
	s.Contains(err.Error(), "no game at this site can carry it")
	s.Contains(err.Error(), "face 7 is not a face of the die")
	s.Require().ErrorIs(w.CheckRow(seven, "guard-a"), tableplay.ErrBadAnswer)

	s.Require().ErrorIs(w.CheckRow(json.RawMessage(`{}`), "guard-a"), tableplay.ErrBadAnswer, "shape first, at either level")
	s.Require().ErrorIs(w.CheckRow(json.RawMessage(`{`), ""), tableplay.ErrBadAnswer)
	// a turn needs a cheat on the game he sits at
	bare := tableplay.WrittenDice(tableplay.DiceNumbers{Dice: 3, Sides: 4, KeepAtLeast: 1, FaceScores: []int{1, 2, 3, 4}}, nil, 0)
	bare.ID = "knucklebones"
	only, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{
		{ID: "a", Game: messHall().Game, Members: []string{"x"}}, {ID: "b", Game: bare, Members: []string{"y"}},
	}, Host: anyHost})
	s.Require().NoError(err)
	turn := json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`)
	s.Require().ErrorIs(only.CheckRow(turn, ""), tableplay.ErrBadAnswer, "no game at the site has a turn cheat")
	s.Require().ErrorIs(only.CheckRow(turn, "y"), tableplay.ErrBadAnswer)
}

func (s *WordsSuite) TestAMemberAtTwoTablesIsJudgedAtBoth() {
	six := messHall().Game
	w, err := tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{
		{ID: "a", Game: six, Members: []string{"twice"}}, {ID: "b", Game: fourSided(), Members: []string{"twice"}},
	}, Host: anyHost})
	s.Require().NoError(err)
	s.Require().NoError(w.CheckRow(json.RawMessage(`{"keep":{"faces":[4]}}`), "twice"))
	s.Require().ErrorIs(w.CheckRow(json.RawMessage(`{"keep":{"faces":[5]}}`), "twice"), tableplay.ErrBadAnswer,
		"legal on one of his tables and not the other: refused")
}

func (s *WordsSuite) TestTheConstructorRefusesWhatItCannotBuildFrom() {
	_, err := tableplay.NewWords(nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.NewWords(&tableplay.NewWordsInput{Host: anyHost})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	_, err = tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{{Game: fourSided()}}, Host: anyHost})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)
	_, err = tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{{ID: "a", Game: fourSided()}, {ID: "a", Game: fourSided()}}, Host: anyHost})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)
	bad := fourSided()
	bad.Authored = nil
	_, err = tableplay.NewWords(&tableplay.NewWordsInput{Tables: []tableplay.WordsTable{{ID: "a", Game: bad}}, Host: anyHost})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings, "a game with no written form is refused")
}

func (s *WordsSuite) TestTheSendersOtherAnswersAreTheTables() {
	w := s.words()
	s.Equal(tableplay.Moments(), w.Moments())
	canon, err := w.Decode([]byte(`{ "keep": {"faces": [5,3]} }`))
	s.Require().NoError(err)
	s.Equal(`{"keep":{"faces":[3,5]}}`, string(canon))
	s.True(w.Open(json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`), map[string]int{"Palm-uses": 1}))
	s.False(w.Open(json.RawMessage(`{"make":{"Palm":{"pick":"highest","to":[3]}}}`), map[string]int{"Palm-uses": 0}))
	s.Equal("", w.Kind(canon), "a way of playing is no disposition")
	full, folded, err := w.Words(canon)
	s.Require().NoError(err)
	s.NotEmpty(full)
	s.NotEmpty(folded)
}
