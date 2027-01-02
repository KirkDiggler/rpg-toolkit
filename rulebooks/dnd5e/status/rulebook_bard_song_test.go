// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Song of Rest plays (rpg-project#1949, Kirk's ruling of 2026-12-31): the
// bard's short rest gives rest_song, with her die, to everyone who hears
// her; rest_song answers the holder's hit_dice question with that die and
// ends when the holder's short rest is finished, on a long rest, or when
// its hour runs out.
type SongOfRestSuite struct {
	suite.Suite
	game *status.Game
}

func TestSongOfRestSuite(t *testing.T) { suite.Run(t, new(SongOfRestSuite)) }

func (s *SongOfRestSuite) SetupTest() { s.game = status.RulebookGame() }

// song is rest_song given with die by the bard "bard-1", under link.
func (s *SongOfRestSuite) song(die string) status.Status {
	st := given(s.T(), s.game, "rest_song", map[string]any{"die": die, status.GiverHole: "bard-1"})
	st.Link = "song_of_rest"
	return st
}

// The bard's short rest gives rest_song to the hearers who are on her side
// (only recipient_ally yes, call 27a; she always receives it herself), with the
// die her bard level picks: 1d6 from bard 2, 1d8 at 9, 1d10 at 13, 1d12
// at 17.
func (s *SongOfRestSuite) TestTheBardsShortRestGivesTheSongToItsHearers() {
	held := status.Held{given(s.T(), s.game, "song_of_rest", nil)}
	for level, die := range map[int]string{2: "1d6", 8: "1d6", 9: "1d8", 12: "1d8", 13: "1d10", 16: "1d10", 17: "1d12", 20: "1d12"} {
		dos := asked(held, event(status.ShortRest, nil))
		filled, err := status.FillFor(held[0], dos, map[string]int{"bard_level": level})
		s.Require().NoError(err)
		s.Equal([]status.Do{status.Apply{Status: "rest_song", To: status.PartHearers, Only: effects.When{status.FacetRecipientAlly: {status.Yes}},
			With: map[string]any{"die": die}, Link: "song_of_rest"}}, filled, "bard level %d", level)
	}
	s.Empty(asked(held, event(status.LongRest, nil)), "a long rest sings nothing")
	s.Empty(asked(held, event(status.ShortRestFinished, nil)), "the song is given as the rest is taken, not after")
}

// A bard whose sheet has no bard level cannot sing: the step does not fill,
// and the giving is refused rather than given a die nobody picked.
func (s *SongOfRestSuite) TestNoBardLevelFillsNoDie() {
	held := status.Held{given(s.T(), s.game, "song_of_rest", nil)}
	_, err := status.FillFor(held[0], asked(held, event(status.ShortRest, nil)), map[string]int{})
	s.Require().ErrorIs(err, status.ErrNoNumber)
}

// rest_song answers hit_dice with its die, and only hit_dice.
func (s *SongOfRestSuite) TestTheSongAnswersHitDiceWithItsDie() {
	held := status.Held{s.song("1d8")}
	s.Equal([]string{"1d8"}, bonusDice(asked(held, event(status.HitDice, nil))))
	s.Empty(asked(held, event(status.Initiative, nil)))
	s.Empty(asked(held, event(status.Save, nil)))
}

// Taken, the song starts the host's count of an hour, 600 rounds, as
// Bardic Inspiration starts its ten minutes; the count's lapse ends it
// expired and another count's leaves it.
func (s *SongOfRestSuite) TestTheSongLastsAnHour() {
	dos, held, gone := took(s.T(), nil, s.song("1d6"))
	s.Empty(gone)
	s.Equal([]status.Do{status.Count{Name: "song of rest", Rounds: 600}}, dos, "the giving starts the host's count")

	_, held, gone = held.Hear(event(status.Lapsed, facts{status.FacetCount: "inspiration"}))
	s.Empty(gone, "another count's lapse leaves it")
	s.Len(held, 1)

	_, held, gone = held.Hear(event(status.Lapsed, facts{status.FacetCount: "song of rest"}))
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: "rest_song", Link: "song_of_rest", Why: status.ReasonExpired}}, gone)
}

// The song outlasts the rest passing, so it is there when the dice are
// rolled, and ends when the holder's short rest is finished, or on a long
// rest. A fight's end leaves it.
func (s *SongOfRestSuite) TestTheSongEndsWhenTheRestIsFinished() {
	held := status.Held{s.song("1d6")}
	for _, leaves := range []effects.Subject{status.ShortRest, status.FightEnd, status.TurnEnd} {
		_, after, gone := held.Hear(event(leaves, nil))
		s.Empty(gone, "%s leaves it", leaves)
		s.Len(after, 1, "%s leaves it", leaves)
	}
	for _, ends := range []effects.Subject{status.ShortRestFinished, status.LongRest} {
		_, after, gone := held.Hear(event(ends, nil))
		s.Empty(after, "%s ends it", ends)
		s.Equal([]effects.Gone{{Status: "rest_song", Link: "song_of_rest", Why: status.ReasonRested}}, gone, "%s", ends)
	}
}

// A second song, from another bard, changes nothing: the first is kept.
// Until bard 9 every song is a d6, so which is kept changes no number.
func (s *SongOfRestSuite) TestASecondSongKeepsTheFirst() {
	_, held, _ := took(s.T(), nil, s.song("1d6"))
	second := given(s.T(), s.game, "rest_song", map[string]any{"die": "1d8", status.GiverHole: "bard-2"})
	dos, after, gone := took(s.T(), held, second)
	s.Empty(dos)
	s.Empty(gone)
	s.Equal(held, after)
}

// The song is told honestly on the sheet: its row is titled Song of Rest
// and names the bard who gave it, and it is no mark.
func (s *SongOfRestSuite) TestTheSongIsToldOnTheSheet() {
	rows := s.game.View(status.Held{s.song("1d6")})
	s.Require().Len(rows, 1)
	s.Equal("Song of Rest", rows[0].Title)
	s.Equal("bard-1", rows[0].Giver)
	s.NotContains(rows[0].Detail, status.NotInPlayWords)
	s.NotContains(given(s.T(), s.game, "song_of_rest", nil).Detail, status.NotInPlayWords, "the bard's feature plays")
}

// ReadHitDice is what the held statuses add to hit dice healing, each
// answer named by its status and its giver.
func (s *SongOfRestSuite) TestReadHitDiceNamesTheSongAndItsBard() {
	data, err := status.ToData(s.song("1d6"))
	s.Require().NoError(err)
	read, err := status.RulebookGame().ReadHitDice([]status.Data{data}, nil)
	s.Require().NoError(err)
	s.Equal([]status.HitDiceAnswer{{Status: "rest_song", Title: "Song of Rest", Giver: "bard-1", Dice: []string{"1d6"}}}, read)

	read, err = status.RulebookGame().ReadHitDice(nil, nil)
	s.Require().NoError(err)
	s.Empty(read, "nothing held adds nothing")
}

// hitDiceFixtures are the question's other users, written as data and not
// shipped: a Periapt of Wound Closure's doubling (a scale) and a flat
// amount, beside a typed bonus the question refuses, dice kept from a
// critical, and a roll's mode the read refuses.
//
// The Periapt here scales the whole healing, the song's die included.
// 2014's Periapt doubles what a Hit Die restores, and the song's die is
// not a Hit Die, so whether the song is doubled is a pick to make when the
// Periapt is built: name "after the song" deliberately, or scale only the
// hit-die lines. For a doubling the two agree whenever each die is floored
// at zero first; they differ for a fraction (a halving rounds once over
// the whole).
const hitDiceFixtures = `{
  "periapt": {"title": "Periapt of Wound Closure", "again": "ignore",
    "effects": [{"name": "doubles", "on": ["hit_dice"], "do": [{"kind": "scale", "num": 2, "den": 1}]}]},
  "hearty": {"title": "Hearty", "again": "ignore",
    "effects": [{"name": "adds", "on": ["hit_dice"], "do": [{"kind": "bonus", "amount": 2}]}]},
  "typed": {"title": "Typed", "again": "ignore",
    "effects": [{"name": "fire", "on": ["hit_dice"], "do": [{"kind": "bonus", "dice": "1d4", "type": "fire"}]}]},
  "kept": {"title": "Kept", "again": "ignore",
    "effects": [{"name": "adds", "on": ["hit_dice"], "do": [{"kind": "bonus", "dice": "1d4", "no_crit": true}]}]},
  "moded": {"title": "Moded", "again": "ignore",
    "effects": [{"name": "says", "on": ["hit_dice"], "do": [{"kind": "mode", "toward": "advantage"}]}]}
}`

// The question's other users read as data: a doubling is a scale on
// hit_dice, a flat amount a bonus. Each is named by its status.
func (s *SongOfRestSuite) TestHitDiceFixturesReadAsData() {
	g := siteGame(s.T(), hitDiceFixtures)
	s.Empty(g.Check())
	var saved []status.Data
	for _, id := range []string{"periapt", "hearty"} {
		d, err := status.ToData(given(s.T(), g, id, nil))
		s.Require().NoError(err)
		saved = append(saved, d)
	}
	read, err := g.ReadHitDice(saved, nil)
	s.Require().NoError(err)
	s.Equal([]status.HitDiceAnswer{
		{Status: "periapt", Title: "Periapt of Wound Closure", Scale: &status.Scale{Num: 2, Den: 1}},
		{Status: "hearty", Title: "Hearty", Amount: 2},
	}, read)
}

// A typed bonus on hit_dice is healing of a damage type, which nothing
// means: the read refuses it, naming the status, rather than dropping it.
func (s *SongOfRestSuite) TestATypedBonusOnHitDiceIsRefused() {
	g := siteGame(s.T(), hitDiceFixtures)
	d, err := status.ToData(given(s.T(), g, "typed", nil))
	s.Require().NoError(err)
	_, err = g.ReadHitDice([]status.Data{d}, nil)
	s.Require().ErrorContains(err, `"typed"`)
}

// Dice kept from a critical's doubling are still dice a hit die's healing
// adds: the read keeps them.
func (s *SongOfRestSuite) TestKeptDiceOnHitDiceAreAdded() {
	g := siteGame(s.T(), hitDiceFixtures)
	d, err := status.ToData(given(s.T(), g, "kept", nil))
	s.Require().NoError(err)
	read, err := g.ReadHitDice([]status.Data{d}, nil)
	s.Require().NoError(err)
	s.Equal([]status.HitDiceAnswer{{Status: "kept", Title: "Kept", Dice: []string{"1d4"}}}, read)
}

// An answer of another kind that the game lets onto hit_dice (a roll's
// mode, which has no home question) means nothing to hit dice healing:
// the read refuses it, naming the status and the kind, rather than
// dropping it.
func (s *SongOfRestSuite) TestAnotherKindOfAnswerOnHitDiceIsRefused() {
	g := siteGame(s.T(), hitDiceFixtures)
	d, err := status.ToData(given(s.T(), g, "moded", nil))
	s.Require().NoError(err)
	_, err = g.ReadHitDice([]status.Data{d}, nil)
	s.Require().EqualError(err, `status: "moded" answers hit_dice with a status.Mode, which hit dice healing does not take`)
}

// hit_dice is a question: a step on it is refused when the status is
// written, and a scale may answer it as it answers speed.
func (s *SongOfRestSuite) TestHitDiceIsAQuestion() {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(`{"sings": {"again": "ignore",
    "effects": [{"name": "gives", "on": ["hit_dice"], "do": [{"kind": "apply", "status": "sings", "to": "holder"}]}]}}`), &shapes))
	g, err := gameOfShapes(shapes)
	s.True(err != nil || len(g.Check()) > 0, "a step on hit_dice is refused")
}

// An apply's with_by picks a value by a number as a bonus's by picks its
// dice: the dice at the step reached, else the amount; below every step it
// writes nothing. Fill clears with_by and keeps what with already says.
func (s *SongOfRestSuite) TestWithByPicksAValueByANumber() {
	apply := status.Apply{Status: "x", To: "holder", With: map[string]any{"kept": "yes"}, WithBy: map[string]status.Steps{
		"die":   {Number: "level", Dice: map[int]string{2: "1d6", 9: "1d8"}},
		"count": {Number: "level", Amount: map[int]int{3: 1, 10: 2}},
	}}
	for level, want := range map[int]map[string]any{
		1:  {"kept": "yes"},
		2:  {"kept": "yes", "die": "1d6"},
		3:  {"kept": "yes", "die": "1d6", "count": 1},
		10: {"kept": "yes", "die": "1d8", "count": 2},
	} {
		filled, err := status.Fill([]status.Do{apply}, map[string]int{"level": level})
		s.Require().NoError(err)
		s.Equal([]status.Do{status.Apply{Status: "x", To: "holder", With: want}}, filled, "level %d", level)
	}
	s.Equal(map[string]any{"kept": "yes"}, apply.With, "the written step is left alone")
}

// A key written in both with and with_by is refused when the status is
// read: which one wins would be nobody's choice.
func (s *SongOfRestSuite) TestAKeyInBothWithAndWithByIsRefused() {
	g := siteGame(s.T(), `{
  "target": {"again": "ignore", "effects": [{"on": ["hit_dice"], "do": [{"kind": "bonus", "dice": "$die"}]}]},
  "giver": {"again": "ignore", "effects": [{"on": ["short_rest"], "do": [{"kind": "apply", "status": "target", "to": "holder",
    "with": {"die": "1d4"}, "with_by": {"die": {"number": "level", "dice": {"1": "1d6"}}}}]}]}
}`)
	s.Equal([]string{`giver: effect 0 applies "target" and writes "die" in both with and with_by`}, messages(g.Check()))
}

// A number with_by reads is one the step reads: a number only a giving
// supplies (rounds) must come with the giving, as any step's must.
func (s *SongOfRestSuite) TestWithByReadsItsNumberFromTheGiving() {
	g := siteGame(s.T(), `{
  "target": {"again": "ignore", "effects": [{"on": ["hit_dice"], "do": [{"kind": "bonus", "dice": "$die"}]}]},
  "giver": {"again": "ignore", "effects": [{"on": ["short_rest"], "do": [{"kind": "apply", "status": "target", "to": "holder",
    "with_by": {"die": {"number": "rounds", "dice": {"1": "1d6"}}}}]}]}
}`)
	_, err := g.Give(&status.GiveInput{ID: "giver"})
	s.Require().ErrorIs(err, status.ErrNothingGiven)
	_, err = g.Give(&status.GiveInput{ID: "giver", With: map[string]any{status.NumberRounds: 3}})
	s.Require().NoError(err)
}
