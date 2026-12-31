// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FrenziedSuite pins frenzied, the Berserker's frenzy (rpg-project#2014), at
// this package's doors: the game's Give, Encode, Decode and Check, and the
// status's own hearing (Held.Take, Held.Hear, Held.Leave). How a courier
// carries what it says (the raging it applies, the grant, the exhaustion) is
// resolution's (rpg-project#2016), and no test here acts it out.
type FrenziedSuite struct {
	suite.Suite
	game *status.Game
}

func TestFrenziedSuite(t *testing.T) { suite.Run(t, new(FrenziedSuite)) }

func (s *FrenziedSuite) SetupTest() { s.game = status.RulebookGame() }

// rageLink is the link a Frenzy press gives frenzied under: the activation's.
const rageLink = "act-frenzy-1"

// frenzied is frenzied as a press gives it, under rageLink, with bonus.
func (s *FrenziedSuite) frenzied(bonus int) status.Status {
	st := given(s.T(), s.game, "frenzied", map[string]any{"damage_bonus": bonus, "link": rageLink})
	st.Link = rageLink
	return st
}

// held is frenzied and the raging it gave, both under rageLink.
func (s *FrenziedSuite) held() status.Held {
	raging := given(s.T(), s.game, "raging", map[string]any{"damage_bonus": 2})
	raging.Link = rageLink
	return status.Held{s.frenzied(2), raging}
}

// Door: Game.Check. frenzied is a rulebook status the rulebook's own check
// passes.
func (s *FrenziedSuite) TestFrenziedIsARulebookStatusThatChecks() {
	s.Empty(s.game.Check())
	again, err := s.game.AgainOf("frenzied")
	s.Require().NoError(err)
	s.Equal(effects.Ignore, again)
	reads, err := s.game.ReadsLink("frenzied")
	s.Require().NoError(err)
	s.True(reads, "frenzied names its link: it gives raging under it and ends when it empties")
}

// Door: Game.Give. Every giving carries the rage bonus it passes on, and
// the link it gives raging under; one without either is refused.
func (s *FrenziedSuite) TestFrenziedNeedsItsDamageBonusAndItsLink() {
	_, err := s.game.Give(&status.GiveInput{ID: "frenzied", With: map[string]any{"link": rageLink}})
	s.Require().Error(err)
	s.Contains(err.Error(), "damage_bonus")

	_, err = s.game.Give(&status.GiveInput{ID: "frenzied", With: map[string]any{"damage_bonus": 2}})
	s.Require().Error(err)
	s.Contains(err.Error(), "link")
}

// Door: Encode, then Decode. frenzied as given reads back the same.
func (s *FrenziedSuite) TestFrenziedRoundTrips() {
	st := s.frenzied(3)

	text, err := status.Encode(st)
	s.Require().NoError(err)
	again, err := status.Decode("frenzied", text)
	s.Require().NoError(err)
	s.Equal(st.Effects, again.Effects, "%s", text)
	s.Equal(st.Ends, again.Ends)
	s.Equal("Frenzied", again.Title)
}

// Door: Held.Take. Taking frenzied puts its holder in a rage: raging, with
// the bonus it was given, under its own link.
func (s *FrenziedSuite) TestTakingFrenziedAppliesRagingUnderItsLink() {
	dos, after, _, err := status.Held{}.Take(s.frenzied(3))

	s.Require().NoError(err)
	s.Len(after, 1)
	applies := status.Of[status.Apply](dos)
	s.Equal([]status.Apply{{Status: "raging", To: "holder", With: map[string]any{"damage_bonus": float64(3)}, Link: rageLink}},
		applies, "a filled hole is the number as written text reads it")

	raging, err := s.game.Give(&status.GiveInput{ID: applies[0].Status, With: applies[0].With})
	s.Require().NoError(err, "the raging it names is one the game gives")
	s.Equal(map[string]any{"damage_bonus": float64(3)}, raging.Status.Given)
}

// Door: Held.Hear. At each of its holder's turn starts frenzied grants one
// bonus melee attack, and at a turn end nothing. A status taken mid-turn
// first hears the next turn start: "each of your turns after this one".
func (s *FrenziedSuite) TestFrenziedGrantsABonusMeleeAttackAtEachTurnStart() {
	held := s.held()

	dos, after, gone := held.Hear(event(status.TurnStart, nil))
	s.Empty(gone)
	s.Len(after, 2)
	s.Equal([]status.Grant{{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}}}, status.Of[status.Grant](dos))

	dos, _, _ = after.Hear(event(status.TurnStart, nil))
	s.Len(status.Of[status.Grant](dos), 1, "and again the next turn")

	dos, _, _ = after.Hear(event(status.TurnEnd, nil))
	s.Empty(status.Of[status.Grant](dos), "nothing at a turn's end")
}

// Door: Held.Hear. When its rage leaves, frenzied hears its link empty, ends,
// and gives its holder a level of exhaustion, unlinked, so a second deepens.
func (s *FrenziedSuite) TestFrenziedEndsWhenItsRageLeavesAndGivesExhaustion() {
	held := status.Held{s.frenzied(2)}

	dos, after, gone := held.Hear(event(status.LinkEnded, facts{status.FacetLink: rageLink, status.FacetLeft: "0"}))

	s.Empty(after)
	s.Require().Len(gone, 1)
	s.Equal("frenzied", gone[0].Status)
	s.Equal([]status.Apply{{Status: "exhaustion", To: "holder"}}, status.Of[status.Apply](dos))
}

// Door: Held.Hear. Another giving's link emptying is not its own, and its
// link still held by another status is not empty.
func (s *FrenziedSuite) TestFrenziedOutlastsAnotherLinkAndAHeldOne() {
	held := status.Held{s.frenzied(2)}

	for _, f := range []facts{
		{status.FacetLink: "another-giving", status.FacetLeft: "0"},
		{status.FacetLink: rageLink, status.FacetLeft: "1"},
	} {
		dos, after, gone := held.Hear(event(status.LinkEnded, f))
		s.Empty(gone, "%v", f)
		s.Len(after, 1, "%v", f)
		s.Empty(status.Of[status.Apply](dos), "%v", f)
	}
}

// Door: Held.Leave. However frenzied ends (ended by a step, its holder
// departing, a rest's reason passed on) it gives one level of exhaustion.
func (s *FrenziedSuite) TestFrenziedGivesExhaustionHoweverItEnds() {
	for _, why := range []effects.Value{effects.Ended, status.ReasonRested, status.ReasonFightEnded, effects.ByRule} {
		dos, after, gone := status.Held{s.frenzied(2)}.Leave(func(status.Status) bool { return true }, why)
		s.Empty(after, why)
		s.Len(gone, 1, why)
		s.Equal([]status.Apply{{Status: "exhaustion", To: "holder"}}, status.Of[status.Apply](dos), why)
	}
}

// Door: Game.Give, then Held.Take. The exhaustion frenzied gives is the
// rulebook's, so the second frenzy's deepens the first's to level 2.
func (s *FrenziedSuite) TestASecondFrenzysExhaustionDeepens() {
	_, _, gone := status.Held{s.frenzied(2)}.Hear(event(status.LinkEnded, facts{status.FacetLink: rageLink, status.FacetLeft: "0"}))
	s.Require().Len(gone, 1)
	var held status.Held
	for range 2 {
		var err error
		_, held, _, err = held.Take(given(s.T(), s.game, "exhaustion", nil))
		s.Require().NoError(err)
	}

	s.Require().Len(held, 1, "one copy, deepened")
	s.Equal(2, held[0].Resources[status.ExhaustionLevel].Have)
}

// Door: Held.Hear, twice. What the rulebook owns of a long rest while
// frenzied, at no exhaustion: the long rest passing ends raging and leaves
// exhaustion alone, and frenzied is still held after it, ending only with
// its rage when its link empties. Its level arrives then, and only the
// finish takes one back. The order in which resolution hears the two and
// carries the link's ending between them is resolution's (rpg-project#2048);
// this test does not act it out, it shows each hearing's own part.
func (s *FrenziedSuite) TestTheRestPassingEndsTheRageAndOnlyItsFinishTakesExhaustion() {
	dos, after, gone := s.held().Hear(event(status.LongRest, nil))

	s.Require().Len(gone, 1)
	s.Equal("raging", gone[0].Status, "the long rest passing ends the rage")
	s.Require().Len(after, 1)
	s.Equal("frenzied", after[0].Name, "frenzied does not hear the rest: it waits for its link")
	s.Empty(status.Of[status.Apply](dos), "no exhaustion is given in the rest's own hearing")

	tired := status.Held{given(s.T(), s.game, "exhaustion", nil)}
	_, passed, gone := tired.Hear(event(status.LongRest, nil))
	s.Empty(gone, "the long rest passing takes no level")
	s.Require().Len(passed, 1)

	_, finished, gone := passed.Hear(event(status.LongRestFinished, nil))
	s.Empty(finished)
	s.Require().Len(gone, 1)
	s.Equal(status.ReasonRested, gone[0].Why, "the finish takes the level frenzied gave")
}

// Door: Game.Give. frenzied's title and detail are exactly what
// rpg-project#2014 gives it.
func (s *FrenziedSuite) TestFrenziedSaysWhatItIs() {
	st := s.frenzied(2)
	s.Equal("Frenzied", st.Title)
	s.Equal("You can make one melee weapon attack as a bonus action on each of your turns. "+
		"When your rage ends, you suffer one level of exhaustion.", st.Detail)
}
