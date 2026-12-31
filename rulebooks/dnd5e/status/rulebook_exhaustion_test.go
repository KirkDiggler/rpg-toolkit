// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ExhaustionSuite holds the rulebook's exhaustion: one status that carries
// its level in its own pool, deepened by the leaf's word Deepen
// (rpg-project#1998). Every count names its door. This module gives no
// status itself: its doors are Held.Take (the leaf, on a status from the
// rulebook game), the rest events (Held.Hear), the sheet read
// (Game.LoadHeld), the save (ToData and Game.Load), the written form
// (Encode, Decode, NewGame) and the refusal every choosing door asks
// (Game.RefusesGiving). The doors that give a status in play (GiveStatus,
// casts, failed saves, activations, the courier's apply step, the session)
// are resolution's and session's, proved in rpg-project#1999 and #2000.
type ExhaustionSuite struct {
	suite.Suite
	game *status.Game
}

func TestExhaustionSuite(t *testing.T) { suite.Run(t, new(ExhaustionSuite)) }

var exhaustionID = refs.Statuses.Exhaustion().ID

func (s *ExhaustionSuite) SetupTest() {
	s.game = status.RulebookGame()
}

// exhaustion is exhaustion as the rulebook game gives it, under link.
func (s *ExhaustionSuite) exhaustion(link string) status.Status {
	st := given(s.T(), s.game, exhaustionID, nil)
	st.Link = link
	return st
}

// taken is a creature given exhaustion n times through Held.Take, each
// giving under its own link.
func (s *ExhaustionSuite) taken(n int) status.Held {
	var held status.Held
	for i := range n {
		_, after, gone := took(s.T(), held, s.exhaustion(string(rune('a'+i))))
		s.Require().Empty(gone)
		held = after
	}
	return held
}

// level is the one held exhaustion's level.
func (s *ExhaustionSuite) level(held status.Held) int {
	s.Require().Equal([]string{exhaustionID}, heldNames(held), "exhaustion is held once")
	return held[0].Resources[status.ExhaustionLevel].Have
}

func (s *ExhaustionSuite) mode(held status.Held, subject effects.Subject) effects.Value {
	return rollMode(asked(held, event(subject, nil)))
}

// modes is every Mode held answers on subject: none means it adds nothing.
func (s *ExhaustionSuite) modes(held status.Held, subject effects.Subject) []status.Mode {
	return status.Of[status.Mode](asked(held, event(subject, nil)))
}

func (s *ExhaustionSuite) cannotMove(held status.Held) bool {
	for _, c := range status.Of[status.Cannot](asked(held, event(status.Can, facts{status.FacetWhat: status.CanMove}))) {
		for _, what := range c.What {
			if what == status.CanMove {
				return true
			}
		}
	}
	return false
}

// Door: NewGame, which writes each rulebook status out (Encode) and reads
// it back (Decode). The deepening survives it.
func (s *ExhaustionSuite) TestNewGameKeepsExhaustionDeepeningItsLevel() {
	s.True(s.game.Has(exhaustionID))
	st := s.exhaustion("a")
	s.Equal(effects.Deepen, st.Again)
	s.Equal(effects.Deepening{Resource: status.ExhaustionLevel, By: pools.Amount{N: 1}}, st.Deepens)
}

// Door: Encode then Decode. Losing the field fails it.
func (s *ExhaustionSuite) TestExhaustionRoundTripsItsDeepen() {
	st := s.exhaustion("a")
	text, err := status.Encode(st)
	s.Require().NoError(err)
	again, err := status.Decode(exhaustionID, text)
	s.Require().NoError(err)
	s.Equal(st.Again, again.Again)
	s.Equal(st.Deepens, again.Deepens)
}

// The leaf's word is the only fill: an effect on Given beside it would add
// a second level on every giving that reaches the courier.
func (s *ExhaustionSuite) TestExhaustionHasNoGivenEffect() {
	for _, e := range s.exhaustion("a").Effects {
		s.NotContains(e.On, status.Given, "effect %q", e.Name)
	}
}

// Door: Held.Take, once.
func (s *ExhaustionSuite) TestTakeGivesExhaustionAtLevelOneWithDisadvantageOnChecks() {
	held := s.taken(1)
	s.Equal(1, s.level(held))
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Check), "a check")
	s.Empty(s.modes(held, status.Save), "a save")
	s.Empty(s.modes(held, status.Attack), "an attack")
}

// Door: Held.Take, seven givings under seven links: 1, 2, 3, 4, 5, 6, 6,
// one copy held, and the seventh reported unchanged.
func (s *ExhaustionSuite) TestTakeDeepensExhaustionByOnePerGiving() {
	var held status.Held
	for i, want := range []int{1, 2, 3, 4, 5, 6, 6} {
		link := string(rune('a' + i))
		report, deepens, err := held.Deepens(s.exhaustion(link))
		s.Require().NoError(err)
		s.Equal(i > 0, deepens, "giving %d", i+1)
		if i == 6 {
			s.True(report.Unchanged(), "the seventh giving finds it at 6")
		}
		_, held, _ = took(s.T(), held, s.exhaustion(link))
		s.Equal(want, s.level(held), "giving %d", i+1)
		s.Equal("a", held[0].Link, "the held copy keeps the first giving's link")
	}
}

// Door: Held.Take to 3.
func (s *ExhaustionSuite) TestTakeToThreeGivesDisadvantageOnAttacksAndSaves() {
	held := s.taken(3)
	s.Equal(3, s.level(held))
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Attack), "an attack")
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Save), "a save")
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Check), "a check")
}

// Door: Held.Take to 2. The guard on the "3+" gate.
func (s *ExhaustionSuite) TestTakeToTwoDoesNotTouchAttacksOrSaves() {
	held := s.taken(2)
	s.Empty(s.modes(held, status.Attack), "an attack")
	s.Empty(s.modes(held, status.Save), "a save")
}

// Door: Held.Take to 4, then to 5.
func (s *ExhaustionSuite) TestTakeToFiveCannotMove() {
	s.False(s.cannotMove(s.taken(4)), "level 4 still moves")
	held := s.taken(5)
	s.Equal(5, s.level(held))
	s.True(s.cannotMove(held), "level 5 cannot move")
}

// Door: Held.Hear of a long rest's finish, at 3.
func (s *ExhaustionSuite) TestFinishingALongRestLowersExhaustionByOne() {
	_, held, gone := s.taken(3).Hear(event(status.LongRestFinished, nil))
	s.Empty(gone)
	s.Equal(2, s.level(held))
	s.Empty(s.modes(held, status.Attack), "attacks lose disadvantage")
	s.Equal(status.ModeDisadvantage, s.mode(held, status.Check), "checks keep it")
}

// Door: Held.Hear of a long rest's finish, at 1.
func (s *ExhaustionSuite) TestFinishingALongRestAtLevelOneEndsExhaustion() {
	_, held, gone := s.taken(1).Hear(event(status.LongRestFinished, nil))
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: exhaustionID, Link: "a", Why: status.ReasonRested}}, gone)
}

// Door: Held.Hear of a long rest passing, at 1 and at 3. The long rest
// passing ends what lasts less than it; it gives back no level, so what
// that ending causes comes before the finish takes one (rpg-project#2048).
func (s *ExhaustionSuite) TestALongRestPassingLeavesExhaustion() {
	for _, level := range []int{1, 3} {
		_, held, gone := s.taken(level).Hear(event(status.LongRest, nil))
		s.Empty(gone, "level %d", level)
		s.Equal(level, s.level(held), "level %d", level)
	}
}

// Door: Held.Hear of a short rest, at 3.
func (s *ExhaustionSuite) TestAShortRestLeavesExhaustion() {
	_, held, gone := s.taken(3).Hear(event(status.ShortRest, nil))
	s.Empty(gone)
	s.Equal(3, s.level(held))
}

// Door: Held.Hear of an event another held status drains exhaustion's
// level on (the shape a "remove one level" takes, as Greater Restoration).
// At 1 that drain ends exhaustion Emptied, not rested: EndsWhenEmpty, not
// the rested ending, ends it.
func (s *ExhaustionSuite) TestExhaustionEndsEmptiedWhenDrainedByAnotherStatus() {
	game, err := s.game.WithShapes(map[string]json.RawMessage{
		"restoring": json.RawMessage(`{"again": "ignore", "effects": [{"on": ["turn_end"], "from": "exhaustion", "drain": {"level": 1}}]}`),
	})
	s.Require().NoError(err)
	held := append(s.taken(1), given(s.T(), game, "restoring", nil))

	_, after, gone := held.Hear(event(status.TurnEnd, nil))
	s.Equal([]effects.Gone{{Status: exhaustionID, Link: "a", Why: effects.Emptied}}, gone)
	s.Equal([]string{"restoring"}, heldNames(after))
}

// Door: ToData, Game.Load, then Held.Take. Saved at 4, it is 5 after one
// more giving.
func (s *ExhaustionSuite) TestLoadKeepsTheLevelAndTakeDeepensItFromFourToFive() {
	held := s.taken(4)
	data, err := status.ToData(held[0])
	s.Require().NoError(err)
	loaded, err := s.game.Load(&status.LoadInput{Saved: data})
	s.Require().NoError(err)
	s.Equal(held[0], loaded.Status)
	again := status.Held{loaded.Status}
	s.Equal(4, s.level(again))
	s.Equal(status.ModeDisadvantage, s.mode(again, status.Attack), "level 4 still has disadvantage on attacks")

	_, again, _ = took(s.T(), again, s.exhaustion("e"))
	s.Equal(5, s.level(again))
	s.True(s.cannotMove(again))
}

// Door: Game.LoadHeld, the sheet read. Two copies of a deepening status are
// never made by play, so a sheet holding two fails closed.
func (s *ExhaustionSuite) TestHeldOnceRefusesTwoExhaustions() {
	var saved []status.Data
	for _, link := range []string{"a", "b"} {
		data, err := status.ToData(s.exhaustion(link))
		s.Require().NoError(err)
		saved = append(saved, data)
	}
	_, err := s.game.LoadHeld(saved)
	s.EqualError(err, `status: "exhaustion" (Exhaustion) is held twice, and a second one is never kept`)
}

// Door: Game.RefusesGiving, asked by every door a player chooses. A holder
// of exhaustion is not refused it: the second giving is a giving.
func (s *ExhaustionSuite) TestRefusesGivingLetsADeepeningGivingThrough() {
	data, err := status.ToData(s.taken(2)[0])
	s.Require().NoError(err)
	words, refused, err := s.game.RefusesGiving([]status.Data{data}, exhaustionID)
	s.Require().NoError(err)
	s.False(refused)
	s.Empty(words)
}

// Door: Game.RefusesGiving. A held status that stops exhaustion being given
// still refuses it, in its own words.
func (s *ExhaustionSuite) TestAStopStillRefusesADeepeningGiving() {
	game, err := s.game.WithShapes(map[string]json.RawMessage{
		"tireless": json.RawMessage(`{"title": "Tireless", "again": "ignore", "effects": [{"on": ["given"], "when": [{"status": ["exhaustion"]}], "do": [{"kind": "cancel"}]}]}`),
	})
	s.Require().NoError(err)
	var saved []status.Data
	for _, st := range []status.Status{s.taken(2)[0], given(s.T(), game, "tireless", nil)} {
		data, err := status.ToData(st)
		s.Require().NoError(err)
		saved = append(saved, data)
	}
	words, refused, err := game.RefusesGiving(saved, exhaustionID)
	s.Require().NoError(err)
	s.True(refused)
	s.Equal("already holding Tireless", words)
}

// What ending by link does to held exhaustion today, at the leaf's door
// Held.Leave: the copy keeps the first giving's link, so ending that link
// ends every level, and ending a later giving's link takes none back. Each
// link's share of a deepened count is a later opt-in (rpg-project#1999).
func (s *ExhaustionSuite) TestEndingByLinkTakesBackNoShareOfTheLevel() {
	byLink := func(link string) func(status.Status) bool {
		return func(st status.Status) bool { return st.Link == link }
	}
	_, after, gone := s.taken(3).Leave(byLink("b"), effects.Ended)
	s.Empty(gone, "nothing is held under a later giving's link")
	s.Equal(3, s.level(after))

	_, after, gone = s.taken(3).Leave(byLink("a"), effects.Ended)
	s.Equal([]effects.Gone{{Status: exhaustionID, Link: "a", Why: effects.Ended}}, gone)
	s.Empty(after)
}

// Door: Game.Give. Exhaustion's title and detail are what a player reads
// of it, read aloud: every level it applies, and nothing it does not (no
// hit point halving, no death).
func (s *ExhaustionSuite) TestExhaustionSaysWhatItIs() {
	st := s.exhaustion("")
	s.Equal("Exhaustion", st.Title)
	s.Equal("Disadvantage on ability checks. From the second level, your speed is halved. "+
		"From the third level, disadvantage on attack rolls and saving throws. "+
		"From the fifth, your speed is 0 and you cannot move. A long rest removes one level.", st.Detail)
}
