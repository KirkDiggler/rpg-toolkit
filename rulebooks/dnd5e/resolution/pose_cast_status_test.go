// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// castPoseSite is the cast statuses site with three that offer:
//
//	watcher   offers "notice" on cast_seen; a yes shows "noticed"
//	ducker    offers "duck" on targeted; a yes stops the spell
//	parrier   offers "parry" on attacked; a yes shows "parried"
const castPoseSite = `{
  "marker": {"again": "stack"},
  "watcher": {"again": "stack", "effects": [
    {"on": ["cast_seen"], "do": [{"kind": "offer", "to": "holder", "for": "notice"}]},
    {"on": ["choice"], "when": [{"for": ["notice"], "choice": ["yes"]}], "do": [{"kind": "show", "words": "noticed"}]}]},
  "ducker": {"again": "stack", "effects": [
    {"on": ["targeted"], "do": [{"kind": "offer", "to": "holder", "for": "duck"}]},
    {"on": ["choice"], "when": [{"for": ["duck"], "choice": ["yes"]}], "do": [{"kind": "cancel"}]}]},
  "parrier": {"again": "stack", "effects": [
    {"on": ["attacked"], "do": [{"kind": "offer", "to": "holder", "for": "parry"}]},
    {"on": ["choice"], "when": [{"for": ["parry"], "choice": ["yes"]}], "do": [{"kind": "show", "words": "parried"}]}]}
}`

// resumeCast answers out's pause with a and resolves the resumed cast over
// cast, rolled with roller.
func (s *CastStatusTestSuite) resumeCast(out *Output, a Answer, roller dice.Roller, cast ...Participant) (*Output, error) {
	s.Require().NotNil(out.Posed, "the cast paused")
	machine, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: a, Roller: roller})
	s.Require().NoError(err)
	return s.scenes.resolveWith(machine, roller, cast...)
}

// posers is the party as out wrote it back (nil: as it starts), the hero
// holding held when out did not write the hero back, over the pose site.
func (s *CastStatusTestSuite) posers(out *Output, held ...status.Data) []Participant {
	s.scenes.game = s.scenes.gameOf(castPoseSite)
	party := s.party(out)
	if len(party[0].Character.Statuses) == 0 {
		party[0].Character.Statuses = held
	}
	return party
}

func (s *CastStatusTestSuite) TestAnOfferOnCastSeenPausesTheCastAndTheResumeFinishesIt() {
	party := s.posers(nil, status.Data{ID: "watcher"})
	out, err := s.castIn(spells.Bless, "bless-1", []string{heroID, allyID}, "", dice.NewRoller(), party...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the hero is asked")
	s.Equal(PauseStatusOffer, out.Posed.Kind)
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.NotContains(links(statusesOf(out, heroID)), "blessed", "nothing is given before the answer")

	done, err := s.resumeCast(out, Take(""), dice.NewRoller(), s.posers(out, status.Data{ID: "watcher"})...)
	s.Require().NoError(err)
	s.Nil(done.Posed)
	s.Equal([]string{"noticed"}, words(done), "the answer is heard by the status that offered")
	s.Equal("bless-1", links(statusesOf(done, heroID))["blessed"])
	s.Equal("bless-1", links(statusesOf(done, allyID))["blessed"])
	s.Equal("bless-1", links(statusesOf(done, courierClericID))[status.ConcentratingID])
	s.Equal(map[string][]string{heroID: {"blessed"}, allyID: {"blessed"}}, appliedIDs(s.castOf(done)))
}

func (s *CastStatusTestSuite) TestAnOfferOnTargetedPausesAndItsStopWardsTheTarget() {
	party := s.posers(nil, status.Data{ID: "ducker"})
	out, err := s.castIn(spells.Bless, "bless-1", []string{allyID, heroID}, "", dice.NewRoller(), party...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the hero is asked when targeted")

	done, err := s.resumeCast(out, Take(""), dice.NewRoller(), s.posers(out, status.Data{ID: "ducker"})...)
	s.Require().NoError(err)
	s.Nil(done.Posed)
	cast := s.castOf(done)
	s.Require().Len(cast.Targets, 2)
	s.Equal(allyID, cast.Targets[0].TargetID, "the target reached before the pause is told with the cast")
	s.NotEmpty(cast.Targets[0].Applied)
	s.Equal(heroID, cast.Targets[1].TargetID)
	s.NotNil(cast.Targets[1].Warded, "the yes stopped the spell against the hero")
	s.NotContains(links(statusesOf(done, heroID)), "blessed")
}

func (s *CastStatusTestSuite) TestDecliningAnOfferOnTargetedLetsTheSpellLand() {
	party := s.posers(nil, status.Data{ID: "ducker"})
	out, err := s.castIn(spells.Bless, "bless-1", []string{heroID}, "", dice.NewRoller(), party...)
	s.Require().NoError(err)

	done, err := s.resumeCast(out, Decline(), dice.NewRoller(), s.posers(out, status.Data{ID: "ducker"})...)
	s.Require().NoError(err)
	s.Equal("bless-1", links(statusesOf(done, heroID))["blessed"])
}

func (s *CastStatusTestSuite) TestAnOfferInsideAnAttackCastsStrikePausesTheCast() {
	party := s.posers(nil, status.Data{ID: "parrier"})
	roller := facedRoller{d20: 20, other: 3}
	out, err := s.castIn(spells.GuidingBolt, "bolt-1", []string{heroID}, "", roller, party...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the hero is asked when attacked")
	s.Equal(heroID, out.Posed.Ask.Audience)

	done, err := s.resumeCast(out, Take(""), roller, s.posers(out, status.Data{ID: "parrier"})...)
	s.Require().NoError(err)
	s.Nil(done.Posed)
	s.Equal([]string{"parried"}, words(done))
	cast := s.castOf(done)
	s.Require().Len(cast.Targets, 1)
	s.Require().NotNil(cast.Targets[0].Attack)
	s.True(cast.Targets[0].Attack.Hit)
	s.Equal("bolt-1", links(statusesOf(done, heroID))["guiding_bolt"], "the hit gives the bolt's mark under the link")
}

// TestAStatusesCastsPauseDoesNotResumeWithNoGame: a cast's pause resumed
// with no game is refused ([ErrNoGame]); every call is given the game.
func (s *CastStatusTestSuite) TestAStatusesCastsPauseDoesNotResumeWithNoGame() {
	out, err := s.castIn(spells.Bless, "bless-1", []string{heroID}, "", dice.NewRoller(), s.posers(nil, status.Data{ID: "watcher"})...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	machine, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	s.scenes.game = nil
	_, err = s.scenes.resolveWith(machine, dice.NewRoller(), s.party(nil)...)
	s.Require().ErrorIs(err, ErrNoGame)
}
