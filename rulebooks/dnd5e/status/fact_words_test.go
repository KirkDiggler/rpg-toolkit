// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type FactWordsSuite struct{ suite.Suite }

func TestFactWordsSuite(t *testing.T) { suite.Run(t, new(FactWordsSuite)) }

func (s *FactWordsSuite) why(state effects.State, facet effects.Facet, got effects.Value) string {
	return status.WhyInWords(status.Answer{State: state, Why: "leaf words", Facet: facet, Got: got}, "")
}

func (s *FactWordsSuite) theirs(state effects.State, facet effects.Facet, got effects.Value) string {
	return status.WhyInWords(status.Answer{State: state, Why: "leaf words", Facet: facet, Got: got}, "Grik")
}

func (s *FactWordsSuite) because(cause effects.Cause, holder string) string {
	return status.WhyInWords(status.Answer{State: effects.DoesNotApply, Why: "leaf words", Because: cause}, holder)
}

// A missing fact says what it depends on; a refusing one says what is so.
func (s *FactWordsSuite) TestAFactIsSaidPlainly() {
	s.Equal("Depends on whether the attack has advantage", s.why(effects.Depends, status.FacetMode, ""))
	s.Equal("No other enemy of the target is within 5 feet of it", s.why(effects.DoesNotApply, status.FacetEnemyBesideTarget, status.No))
	s.Equal("The attacker is not within 5 feet of the target", s.why(effects.DoesNotApply, status.FacetWithin5ft, status.No))
	s.Equal("It is fire damage", s.why(effects.DoesNotApply, status.FacetType, status.Fire))
	s.Equal("3 others still hold it", s.why(effects.DoesNotApply, status.FacetLeft, "3"))
}

// A status's own pool says how much of it is left.
func (s *FactWordsSuite) TestAShortPoolSaysWhatIsLeft() {
	s.Equal("No superiority dice left", s.why(effects.DoesNotApply, "superiority_dice", "0"))
	s.Equal("Only 2 charges left", s.why(effects.DoesNotApply, "charges", "2"))
	s.Equal("Grik has no superiority dice left", s.theirs(effects.DoesNotApply, "superiority_dice", "0"))
	s.Equal("Grik has only 2 charges left", s.theirs(effects.DoesNotApply, "charges", "2"))
}

// A row read by someone other than its holder names the holder; words that
// never say you read the same to anyone.
func (s *FactWordsSuite) TestAnotherReaderIsToldTheHoldersName() {
	s.Equal("You wear no armor", s.why(effects.DoesNotApply, status.FacetArmored, status.No))
	s.Equal("Grik wears no armor", s.theirs(effects.DoesNotApply, status.FacetArmored, status.No))
	s.Equal("Depends on whether Grik is seen", s.theirs(effects.Depends, status.FacetHolderSeen, ""))
	s.Equal("The damage would not drop Grik to 0 hit points", s.theirs(effects.DoesNotApply, status.FacetToZero, status.No))
	s.Equal("It is not Grik's turn", s.theirs(effects.DoesNotApply, status.FacetYourTurn, status.No))
	s.Equal("The attack has disadvantage", s.theirs(effects.DoesNotApply, status.FacetMode, status.ModeDisadvantage))
}

// A cause no fact decided has words for the holder and for anyone else.
func (s *FactWordsSuite) TestACauseIsSaidBothWays() {
	s.Equal("Already used; it comes back later", s.because(effects.CauseOncePer, ""))
	s.Equal("Grik already used it; it comes back later", s.because(effects.CauseOncePer, "Grik"))
	s.Equal("Another one already applies to you", s.because(effects.CauseOverlap, ""))
	s.Equal("Grik does not have what it draws on", s.because(effects.CauseFromNotHeld, "Grik"))
	s.Equal("Not enough left", s.because(effects.CauseShort, ""))
}

// The leaf's own text stays where no fact decided it, and for an author's
// value the fact's words do not name; an applying answer has no why.
func (s *FactWordsSuite) TestTheLeafsTextStaysWhereNoFactDecided() {
	s.Equal("leaf words", s.why(effects.DoesNotApply, "", ""))
	s.Equal("leaf words", s.because("", "Grik"))
	s.Equal("leaf words", s.why(effects.DoesNotApply, status.FacetHands, "three"))
	s.Empty(s.why(effects.Applies, "", ""))
}

// Rows carry the words: a wolf with no packmate known, and a battle master
// out of dice.
func (s *FactWordsSuite) TestRowsCarryTheWords() {
	answers := []status.Answer{
		{Status: "pack_tactics", State: effects.Depends, Why: "ally_beside_target is missing", Facet: status.FacetAllyBesideTarget},
		{Status: "battle-master", State: effects.DoesNotApply, Why: "dice is 0, not some", Facet: "dice", Got: "0"},
	}
	held := status.Held{{Name: "pack_tactics"}, {Name: "battle-master"}}
	rows := status.RulebookGame().Rows(&status.RowsInput{Who: "wolf-1", Held: held, Answers: answers})
	s.Require().Len(rows, 2)
	s.Equal("Depends on whether an ally of the attacker is within 5 feet of the target", rows[0].Why)
	s.Equal("No dice left", rows[1].Why)
}

// A status seen without what it was given with is refused by Give with
// ErrNothingGiven, and its row says so in both voices.
func (s *FactWordsSuite) TestAStatusSeenBareDependsOnHowItWasGiven() {
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	_, err = game.Give(&status.GiveInput{ID: "sanctuary"})
	s.Require().ErrorIs(err, status.ErrNothingGiven)
	s.Equal("Depends on how it was given to you", status.WhyNotGiven(""))
	s.Equal("Depends on how it was given to Grik", status.WhyNotGiven("Grik"))
}

// Every other refusal of Give is ErrCannotRead and never ErrNothingGiven,
// keeping its own words for a host; its row says so in both voices.
func (s *FactWordsSuite) TestAGivingGiveCannotReadIsToldApart() {
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	for name, in := range map[string]*status.GiveInput{
		"an id the game does not have": {ID: "no_such_status"},
		"a key it has no use for":      {ID: "prone", With: map[string]any{"save_dcc": 13}},
		"a value Decode refuses":       {ID: "shillelagh", With: map[string]any{"slot": "main_hand", "item": "club", "ability": 5}},
		"a from that is no origin":     {ID: "prone", With: map[string]any{status.FromHole: "nonsense"}},
		"a count that is not whole":    {ID: "blade_ward", With: map[string]any{"turn_ends": "two"}},
		"no input":                     nil,
	} {
		_, err := game.Give(in)
		s.Require().ErrorIs(err, status.ErrCannotRead, name)
		s.NotErrorIs(err, status.ErrNothingGiven, name)
		s.NotContains(err.Error(), "cannot be read", "%s: the error keeps its own words", name)
	}
	_, err = game.Give(&status.GiveInput{ID: "no_such_status"})
	s.ErrorIs(err, status.ErrNotInGame, "still the id's own sentinel")

	for name, in := range map[string]*status.GiveInput{
		"a hole":         {ID: "sanctuary"},
		"a sizing count": {ID: "blade_ward"},
	} {
		_, err := game.Give(in)
		s.Require().ErrorIs(err, status.ErrNothingGiven, name)
		s.NotErrorIs(err, status.ErrCannotRead, name)
	}

	s.Equal("Sanctuary on you cannot be read here", status.WhyCannotRead("Sanctuary", ""))
	s.Equal("Sanctuary on Grik cannot be read here", status.WhyCannotRead("Sanctuary", "Grik"))
}

// A held status the game no longer knows has its own sentence, in both
// voices, under the title it is given.
func (s *FactWordsSuite) TestAStatusNoLongerKnownSaysSo() {
	s.Equal("coffee on you is no longer known", status.WhyNoLongerKnown("coffee", ""))
	s.Equal("coffee on Grik is no longer known", status.WhyNoLongerKnown("coffee", "Grik"))
}
