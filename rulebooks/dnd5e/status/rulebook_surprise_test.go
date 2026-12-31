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
// yet_to_act, to every creature in it, which declares it is never told;
// an attacker asks either of a target by its id ([status.TargetHolds]).
// The giving is resolution's; these are what is given and what it says.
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
		{surprisedID, status.ReasonLeftFight, "its holder was out of the fight"},
	} {
		out, err := s.game.EndedWords(&status.EndedWordsInput{Status: tc.id, Why: tc.why})
		s.Require().NoError(err, tc.id)
		s.Equal(tc.words, out.Words, "%s %s", tc.id, tc.why)
	}
	for _, why := range []effects.Value{status.ReasonNextTurn, status.ReasonLeftFight} {
		_, err := s.game.EndedWords(&status.EndedWordsInput{Status: yetToActID, Why: why})
		s.Require().ErrorIs(err, status.ErrQuiet, "yet_to_act's ending is never worded: no player is told of it")
	}
}

// Catches a target's status asked by a word of its own again: an
// attacker's effect asks whether its target holds surprised or yet_to_act
// as it asks of any status, by its id ([status.TargetHolds]), and the two
// facets that asked them by name are gone: a status naming one is refused
// as it is read.
func (s *SurpriseSuite) TestAnAttackAsksWhetherTheTargetHoldsEitherByItsID() {
	reader := status.Status{
		Name: "ambusher", Title: "Ambusher", Again: effects.Ignore,
		Effects: []status.Effect{
			{
				Name: "first strike", On: []effects.Subject{status.Attack},
				When: []effects.When{{status.TargetHolds(yetToActID): {status.Yes}}},
				Do:   []status.Do{status.Mode{Toward: status.ModeAdvantage}},
			},
			{
				Name: "unaware", On: []effects.Subject{status.Attack},
				When: []effects.When{{status.TargetHolds(surprisedID): {status.Yes}}},
				Do:   []status.Do{status.Mode{Toward: status.ModeAdvantage}},
			},
		},
	}
	g, err := status.NewGame(&status.GameInput{Rulebook: append(rulebookFamily(s.T(), []string{surprisedID, yetToActID}), reader)})
	s.Require().NoError(err)
	s.Empty(g.Check())
	s.Equal([]string{surprisedID, yetToActID}, g.AsksHolding())

	held := status.Held{reader}
	yetToAct := status.TargetHoldsFacts(g.AsksHolding(), s.holding(yetToActID))
	s.Equal(status.ModeAdvantage, rollMode(asked(held, event(status.Attack, facts(yetToAct)))))
	s.Empty(asked(held, event(status.Attack, facts(status.TargetHoldsFacts(g.AsksHolding(), nil)))), "a target holding neither is a real no")
	surprised := status.TargetHoldsFacts(g.AsksHolding(), s.holding(surprisedID))
	s.Equal(status.ModeAdvantage, rollMode(asked(held, event(status.Attack, facts(surprised)))))

	for _, gone := range []string{"target_surprised", "target_yet_to_act", "target_marked"} {
		_, err := status.Decode("ambusher", []byte(`{"effects":[{"on":["attack"],"when":[{"`+gone+`":["yes"]}],"do":[{"kind":"mode","toward":"advantage"}]}]}`))
		s.Require().Error(err, gone)
		s.Contains(err.Error(), `unknown fact "`+gone+`"`)
	}
}

// Catches yet_to_act told again, or surprised gone quiet with it. yet_to_act
// is given to every creature at every fight's start and gone by the end of
// round one; it is how the game knows a target has taken no turn, and
// nothing a creature is under. It declares told: never ([status.ToldNever]),
// so no sheet lists it and no row says it ([status.Game.Quiet]); surprised
// is what a creature is under, and is listed like any status.
func (s *SurpriseSuite) TestYetToActDeclaresItIsNeverToldAndSurprisedIsListed() {
	s.True(s.game.Quiet(yetToActID))
	s.True(status.RulebookGame().Quiet(yetToActID))
	s.Empty(s.game.View(s.holding(yetToActID)))
	s.False(s.game.Quiet(surprisedID))
	rows := s.game.View(s.holding(surprisedID))
	s.Require().Len(rows, 1)
	s.Equal(surprisedID, rows[0].Ref.ID)
}
