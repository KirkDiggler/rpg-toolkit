// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SurpriseSuite holds the two statuses a fight's start gives
// (rpg-project#2066): surprised, to each creature the fight surprised, and
// yet_to_act, to every creature in it; and the two attack facets that read
// them on a target (target_surprised, target_yet_to_act). The giving is
// resolution's; these are what is given and what it says.
type SurpriseSuite struct {
	suite.Suite
	game *status.Game
}

func TestSurpriseSuite(t *testing.T) { suite.Run(t, new(SurpriseSuite)) }

var (
	surprisedID = refs.Statuses.Surprised().ID
	yetToActID  = refs.Statuses.YetToAct().ID
)

func (s *SurpriseSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: rulebookFamily(s.T(), []string{surprisedID, yetToActID})})
	s.Require().NoError(err)
	s.game = g
}

func (s *SurpriseSuite) holding(id string) status.Held {
	var held status.Held
	_, held, gone := took(s.T(), held, given(s.T(), s.game, id, nil))
	s.Require().Empty(gone)
	return held
}

// Catches a status the rulebook cannot check, or one given with a hole
// nothing fills: a fight's start gives both with nothing.
func (s *SurpriseSuite) TestBothAreSoundAndGivenWithNothing() {
	s.Empty(s.game.Check())
	s.Equal("surprised", surprisedID)
	s.Equal("yet_to_act", yetToActID)
	for _, id := range []string{surprisedID, yetToActID} {
		st := given(s.T(), s.game, id, nil)
		s.Equal(effects.Ignore, st.Again, "%s: a second giving changes nothing", id)
		s.NotEmpty(st.Title, id)
		s.NotEmpty(st.Detail, id)
	}
}

// Catches surprise that leaves its holder free to move, to act, or to react:
// the text takes all three until its first turn is over.
func (s *SurpriseSuite) TestASurprisedCreatureCannotMoveOrAct() {
	read, err := status.ReadSheet(s.holding(surprisedID), status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal([]string{surprisedID}, read.Cannot[status.CanMove])
	s.Equal([]string{surprisedID}, read.Cannot[status.CanAct], "actions, bonus actions and reactions alike")
	s.Empty(read.Cannot[status.CanNotice], "a surprised creature still notices")
	s.Empty(read.Cannot[status.CanSpeak])
}

// Catches yet_to_act taking anything away: it is a fact about the holder for
// an attacker to read, nothing more.
func (s *SurpriseSuite) TestYetToActTakesNothingAway() {
	read, err := status.ReadSheet(s.holding(yetToActID), status.SheetFacts{})
	s.Require().NoError(err)
	s.Empty(read.Cannot)
}

// Catches surprise ending at its holder's turn START, or at another
// creature's turn end: it lasts to the END of its holder's first turn (the
// lead's pick, by the text), and the fight's end ends it too.
func (s *SurpriseSuite) TestSurpriseLastsToTheEndOfItsHoldersFirstTurn() {
	held := s.holding(surprisedID)
	for _, keeps := range []effects.Subject{status.TurnStart, status.OtherTurnStart, status.OtherTurnEnd} {
		var gone []effects.Gone
		_, held, gone = held.Hear(event(keeps, facts{status.FacetWhose: "goblin"}))
		s.Empty(gone, string(keeps))
	}
	_, after, gone := held.Hear(event(status.TurnEnd, nil))
	s.Equal([]effects.Gone{{Status: surprisedID, Why: status.ReasonExpired}}, gone)
	s.Empty(after)

	_, _, gone = s.holding(surprisedID).Hear(event(status.LeftFight, nil))
	s.Equal([]effects.Gone{{Status: surprisedID, Why: status.ReasonLeftFight}}, gone)
}

// Catches yet_to_act outliving its holder's first turn START, or ending on
// somebody else's: a turn is taken at its start (the lead's pick), and the
// fight's end ends it too.
func (s *SurpriseSuite) TestYetToActEndsWhenItsHoldersFirstTurnStarts() {
	held := s.holding(yetToActID)
	for _, keeps := range []effects.Subject{status.OtherTurnStart, status.OtherTurnEnd} {
		var gone []effects.Gone
		_, held, gone = held.Hear(event(keeps, facts{status.FacetWhose: "goblin"}))
		s.Empty(gone, string(keeps))
	}
	_, after, gone := held.Hear(event(status.TurnStart, nil))
	s.Equal([]effects.Gone{{Status: yetToActID, Why: status.ReasonNextTurn}}, gone)
	s.Empty(after)

	_, _, gone = s.holding(yetToActID).Hear(event(status.LeftFight, nil))
	s.Equal([]effects.Gone{{Status: yetToActID, Why: status.ReasonLeftFight}}, gone)
}

// Catches either status outliving its holder's part in the fight
// (review 6575066441, MUST). A creature leaves a fight that goes on without
// a turn or the fight's end: dropped out when down, stepped back when
// opposed to nobody, moved out by the host. Neither ends on anything but
// its own turn and its holder being out of the fight, held as an exact
// list, so an ending added or lost is caught; and the fight ending is not
// a separate ending, because a fight that ends puts its members out of it
// (resolution raises [status.LeftFight] there too, after the fight's end).
func (s *SurpriseSuite) TestEachEndsWhenItsHolderIsOutOfTheFightAndOnNothingElse() {
	s.Equal(effects.Subject("left_fight"), status.LeftFight)
	s.Equal(effects.Value("left_fight"), status.ReasonLeftFight)
	for id, ends := range map[string][]effects.Ending{
		surprisedID: {
			{On: []effects.Subject{status.TurnEnd}, Why: status.ReasonExpired},
			{On: []effects.Subject{status.LeftFight}, Why: status.ReasonLeftFight},
		},
		yetToActID: {
			{On: []effects.Subject{status.TurnStart}, Why: status.ReasonNextTurn},
			{On: []effects.Subject{status.LeftFight}, Why: status.ReasonLeftFight},
		},
	} {
		s.Equal(ends, given(s.T(), s.game, id, nil).Ends, id)
		for _, keeps := range []effects.Subject{status.FightEnd, status.DroppedToZero, status.Relocated} {
			_, _, gone := s.holding(id).Hear(event(keeps, nil))
			s.Empty(gone, "%s keeps through %s", id, keeps)
		}
	}
}

// Catches the word made for these two and nobody else being taken up by
// the rest of the rulebook (every family, not only the standard) before its ruling: whether leaving a fight ends
// Rage, Inspired or anything ending "when the fight ends" is
// rpg-project#2078's, so no other status ends on it.
func (s *SurpriseSuite) TestOnlyTheseTwoEndOnLeavingAFight() {
	var on []string
	for _, st := range status.Rulebook() {
		for _, e := range st.Ends {
			for _, subject := range e.On {
				if subject == status.LeftFight {
					on = append(on, st.Name)
				}
			}
		}
	}
	s.ElementsMatch([]string{surprisedID, yetToActID}, on)
}

// Catches a sheet's does-line that reads as a broken list: said aloud,
// surprise is "cannot move or act".
func (s *SurpriseSuite) TestSurpriseSaysWhatItTakesAloud() {
	s.Contains(status.SayDo(status.Cannot{What: []effects.Value{status.CanMove, status.CanAct}}), "cannot move or act")
}

// Catches an ending worded the generic way where that is not true of it: a
// round did not pass when a creature's first turn started, and a surprised
// creature's time did not run out, its first turn did.
func (s *SurpriseSuite) TestEachEndingSaysWhatHappened() {
	for _, tc := range []struct {
		id    string
		why   effects.Value
		words string
	}{
		{surprisedID, status.ReasonExpired, "its holder's first turn ended"},
		{yetToActID, status.ReasonNextTurn, "its holder took its first turn"},
		{surprisedID, status.ReasonLeftFight, "its holder was out of the fight"},
		{yetToActID, status.ReasonLeftFight, "its holder was out of the fight"},
	} {
		out, err := s.game.EndedWords(&status.EndedWordsInput{Status: tc.id, Why: tc.why})
		s.Require().NoError(err, tc.id)
		s.Equal(tc.words, out.Words, "%s %s", tc.id, tc.why)
	}
}

// Catches a facet the rulebook does not know, or one with no words: an
// attacker's effect may be narrowed by whether its target is surprised or has
// yet to act, and a player is told which.
func (s *SurpriseSuite) TestAnAttackMayReadEitherOfTheTargetsFacts() {
	s.Equal(effects.Facet("target_surprised"), status.FacetTargetSurprised)
	s.Equal(effects.Facet("target_yet_to_act"), status.FacetTargetYetToAct)
	reader := status.Status{
		Name: "ambusher", Title: "Ambusher", Again: effects.Ignore,
		Effects: []status.Effect{
			{
				Name: "first strike", On: []effects.Subject{status.Attack},
				When: []effects.When{{status.FacetTargetYetToAct: {status.Yes}}},
				Do:   []status.Do{status.Mode{Toward: status.ModeAdvantage}},
			},
			{
				Name: "unaware", On: []effects.Subject{status.Attack},
				When: []effects.When{{status.FacetTargetSurprised: {status.Yes}}},
				Do:   []status.Do{status.Mode{Toward: status.ModeAdvantage}},
			},
		},
	}
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{reader}})
	s.Require().NoError(err)
	s.Empty(g.Check())

	held := status.Held{reader}
	s.Equal(status.ModeAdvantage, rollMode(asked(held, event(status.Attack, facts{status.FacetTargetYetToAct: status.Yes}))))
	s.Empty(asked(held, event(status.Attack, facts{status.FacetTargetYetToAct: status.No, status.FacetTargetSurprised: status.No})))
	s.Equal(status.ModeAdvantage, rollMode(asked(held, event(status.Attack, facts{status.FacetTargetSurprised: status.Yes}))))
}

// THE NOISE, AS A FINDING (rpg-project#2066, probe a). yet_to_act is given to
// every creature at every fight's start and gone by the end of round one.
// The one quiet way to hold a status is bookkeeping ([status.IsBookkeeping]):
// resolution tells no bookkeeping giving or ending, and a sheet lists none.
// It is decided by the id's shape alone: a kept record, a group's record, a
// place's marker. yet_to_act is none of them, so it is told and listed like
// any other status: one given beat and one ended beat per creature per
// fight, and a row on every sheet through round one. Making it quiet would
// mean a fourth bookkeeping shape, which nothing here invents.
func (s *SurpriseSuite) TestBothAreToldAndListedLikeAnyStatus() {
	for _, id := range []string{surprisedID, yetToActID} {
		s.False(status.IsBookkeeping(id), id)
		rows := status.View(s.holding(id))
		s.Require().Len(rows, 1, id)
		s.Equal(id, rows[0].Ref.ID, id)
	}
}
