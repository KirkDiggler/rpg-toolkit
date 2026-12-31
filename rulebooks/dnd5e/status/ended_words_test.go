// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	effects "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ended_words_test.go: an ending carries words for why it ended
// (rpg-project#2059), the way a refused step carries its Why. The words
// read after "<Title> ended: " for the holder and for anyone who saw it, so
// they speak of "its holder", never "you". The door is [status.Game.EndedWords].

type EndedWordsSuite struct {
	suite.Suite
	game *status.Game
}

func TestEndedWordsSuite(t *testing.T) { suite.Run(t, new(EndedWordsSuite)) }

func (s *EndedWordsSuite) SetupTest() { s.game = status.RulebookGame() }

// words is the game's words for st ending for why, failing on a refusal.
func (s *EndedWordsSuite) words(in *status.EndedWordsInput) string {
	out, err := s.game.EndedWords(in)
	s.Require().NoError(err)
	s.Require().NotNil(out)
	return out.Words
}

// TestFrenziedEndingWithItsRageSaysSo: Frenzied ends when nothing else
// carries its link (members_empty), and that is its rage ending, so it
// says so; another status ending for the same reason reads the generic
// line, which is not Frenzied's.
func (s *EndedWordsSuite) TestFrenziedEndingWithItsRageSaysSo() {
	frenzied := s.words(&status.EndedWordsInput{Status: "frenzied", Why: status.ReasonMembersEmpty})
	s.Equal("the rage it came with ended", frenzied)

	generic := s.words(&status.EndedWordsInput{Status: "concentrating", Why: status.ReasonMembersEmpty})
	s.NotEmpty(generic)
	s.NotEqual(frenzied, generic, "the override is Frenzied's alone")
	s.NotContains(generic, "members_empty", "never the id")
}

// TestAnOverrideIsForItsReasonOnly: Frenzied ending for another reason
// reads that reason's line, not its rage's.
func (s *EndedWordsSuite) TestAnOverrideIsForItsReasonOnly() {
	departed := s.words(&status.EndedWordsInput{Status: "frenzied", Why: status.ReasonDeparted})
	s.Equal(s.words(&status.EndedWordsInput{Status: "raging", Why: status.ReasonDeparted}), departed)
	s.NotEqual("the rage it came with ended", departed)
}

// TestTheWordsSpeakOfItsHolder: one form serves the holder and every
// observer, so no line says "you".
func (s *EndedWordsSuite) TestTheWordsSpeakOfItsHolder() {
	s.Equal("a rest ended it", s.words(&status.EndedWordsInput{Status: "blessed", Why: status.ReasonRested}))
	s.Equal("its time ran out", s.words(&status.EndedWordsInput{Status: "blessed", Why: status.ReasonExpired}))
}

// TestAGivingsEndingNamesWhatWasGiven: a status a giving ended
// (ReasonGiven) is worded from the given status's own title, so no reader
// builds words from an id; with no giver said, it reads the plain line.
func (s *EndedWordsSuite) TestAGivingsEndingNamesWhatWasGiven() {
	s.Equal("Raging was given to its holder",
		s.words(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven, GivenBy: "raging"}))
	plain := s.words(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven})
	s.NotEmpty(plain)
	s.NotContains(plain, "Raging")
}

// TestAWorldStatusEndsWithTheTablesWords: an author's "ends_on: rest"
// compiles to the rested reason, so a world status's ending reads the same
// words as a rulebook status's; a world status given ends one too, named by
// its author's name.
func (s *EndedWordsSuite) TestAWorldStatusEndsWithTheTablesWords() {
	world, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"feasted": json.RawMessage(`{"name":"Feasted","changes":[{"advantage":"checks"}],` +
			`"maintenance":[{"ends_on":"rest"}],"again":"stacks"}`),
	})
	s.Require().NoError(err)
	s.game = world

	s.Equal("a rest ended it", s.words(&status.EndedWordsInput{Status: "feasted", Why: status.ReasonRested}))
	s.Equal("Feasted was given to its holder",
		s.words(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven, GivenBy: "feasted"}))
}

// TestAnEndingWithoutWordsIsRefusedNeverTheId: a reason the rulebook has no
// words for fails loudly; nothing falls back to the id.
func (s *EndedWordsSuite) TestAnEndingWithoutWordsIsRefusedNeverTheId() {
	for name, in := range map[string]*status.EndedWordsInput{
		"an unknown reason":   {Status: "blessed", Why: "zapped"},
		"no reason":           {Status: "blessed"},
		"no status":           {Why: status.ReasonRested},
		"an unknown giver":    {Status: "dodging", Why: status.ReasonGiven, GivenBy: "no_such_status"},
		"a giver not a given": {Status: "dodging", Why: status.ReasonRested, GivenBy: "raging"},
		"an unknown status":   {Status: "frenzy", Why: status.ReasonMembersEmpty},
	} {
		s.Run(name, func() {
			out, err := s.game.EndedWords(in)
			s.Require().Error(err)
			s.Nil(out)
		})
	}
	_, err := s.game.EndedWords(nil)
	s.Require().Error(err)
}

// TestConcentrationLostToAFailedSaveSaysSo: concentrating's "lost" ending
// fires on a failed concentration save, whatever the damage, so it says the
// save failed, not that its holder took damage.
func (s *EndedWordsSuite) TestConcentrationLostToAFailedSaveSaysSo() {
	words := s.words(&status.EndedWordsInput{Status: "concentrating", Why: status.ReasonDamaged})
	s.Equal("its holder failed to keep concentrating", words)
	s.NotContains(words, "took damage")
}

// TestAStatusAnAttackEndsSaysItsHolderAttacked: hidden and helped end on
// their holder's attack, which is what a player reads.
func (s *EndedWordsSuite) TestAStatusAnAttackEndsSaysItsHolderAttacked() {
	s.Equal("its holder attacked", s.words(&status.EndedWordsInput{Status: "hidden", Why: status.ReasonConsumed}))
	s.Equal("its holder attacked", s.words(&status.EndedWordsInput{Status: "helped", Why: status.ReasonConsumed}))
}

// TestANextTurnReadsTrueInAndOutOfAFight: next_turn is a holder's next turn
// in a fight and one world round outside one, and a kept record passes
// its keeper's to its receivers: the words say what is true of all three.
func (s *EndedWordsSuite) TestANextTurnReadsTrueInAndOutOfAFight() {
	words := s.words(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonNextTurn})
	s.Equal("a round passed", words)
	s.NotContains(words, "turn")
}

// TestAGiverWithNoTitleIsNamedInWords: a giving's words name the given
// status by its title; one with none is named by its id in words
// ([status.NameOf]), as every other place a player is shown it, never by
// the id itself.
func (s *EndedWordsSuite) TestAGiverWithNoTitleIsNamedInWords() {
	world, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), status.Status{
		Name: "untitled_thing", Again: effects.Ignore,
		Ends: []effects.Ending{{On: []effects.Subject{status.ShortRest}, Why: status.ReasonRested}},
	})})
	s.Require().NoError(err)
	out, err := world.EndedWords(&status.EndedWordsInput{Status: "dodging", Why: status.ReasonGiven, GivenBy: "untitled_thing"})
	s.Require().NoError(err)
	s.Equal("Untitled Thing was given to its holder", out.Words)
}

// TestAHostsEndingIsWorded: a place the host closes, and a giving the host
// remakes, end with the host's own reasons, worded here like any other.
func (s *EndedWordsSuite) TestAHostsEndingIsWorded() {
	s.Equal("its place was closed", s.words(&status.EndedWordsInput{Status: "blessed", Why: status.ReasonClosed}))
	s.Equal("its giving was made again, leaving its holder out", s.words(&status.EndedWordsInput{Status: "blessed", Why: status.ReasonRestarted}))
}

// inertHeld is id loaded as a held status whose world entry is gone from
// the list ([status.InertGone]), with why it is inert.
func (s *EndedWordsSuite) inertHeld(id string) status.InertReason {
	out, err := s.game.Load(&status.LoadInput{Saved: status.Data{ID: id, Link: "feast-1"}})
	s.Require().NoError(err)
	why, ok := status.InertOf(out.Status)
	s.Require().True(ok, "%q loads inert", id)
	return why
}

// TestAnInertStatusEndsInTheReasonsWords: a world status whose entry left
// the list loads inert and keeps its link, so it still truly ends: its
// holder departs, or the concentration keeping its link up breaks. The
// game no longer has it, yet its ending is worded, by the reason's line,
// when the caller says it is held inert; only a status neither in the game
// nor held inert (a typo) is refused.
func (s *EndedWordsSuite) TestAnInertStatusEndsInTheReasonsWords() {
	why := s.inertHeld("feasted")
	s.Equal("the one holding or keeping it left the run",
		s.words(&status.EndedWordsInput{Status: "feasted", Why: status.ReasonDeparted, Inert: why}))
	s.Equal("the concentration keeping it up ended",
		s.words(&status.EndedWordsInput{Status: "feasted", Why: status.ReasonConcentrationBroken, Inert: why}))

	_, err := s.game.EndedWords(&status.EndedWordsInput{Status: "feasted", Why: status.ReasonDeparted})
	s.Require().Error(err, "not said to be held inert, it is a status this game does not have")
	s.Contains(err.Error(), "feasted")
}

// TestAnInertCopyTakesNoRulebookStatussOwnLine: a status's own line is the
// rulebook status's, and a copy held inert under its name (a world status
// the rulebook's name has since taken, [status.InertClash]) is not that
// status: its ending reads the reason's line.
func (s *EndedWordsSuite) TestAnInertCopyTakesNoRulebookStatussOwnLine() {
	s.Equal("nothing it kept up remains",
		s.words(&status.EndedWordsInput{Status: "frenzied", Why: status.ReasonMembersEmpty, Inert: status.InertClash}))
}

// TestAnInertReasonTheGameDoesNotHaveIsRefused: inert is one of the
// reasons a load writes; any other is refused, as an unknown reason is.
func (s *EndedWordsSuite) TestAnInertReasonTheGameDoesNotHaveIsRefused() {
	_, err := s.game.EndedWords(&status.EndedWordsInput{Status: "feasted", Why: status.ReasonDeparted, Inert: "misplaced"})
	s.Require().Error(err)
	s.Contains(err.Error(), "misplaced")
}
