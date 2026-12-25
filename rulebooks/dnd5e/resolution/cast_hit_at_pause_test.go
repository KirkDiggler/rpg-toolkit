// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// castHurtSite is a site with one status that offers once its holder is
// hurt, as Wrath of the Storm does, beside the party's marker:
//
//	stormer   offers "storm" on hurt; a yes shows "stormed"
const castHurtSite = `{
  "marker": {"again": "stack"},
  "stormer": {"again": "stack", "effects": [
    {"on": ["hurt"], "do": [{"kind": "offer", "to": "holder", "for": "storm"}]},
    {"on": ["choice"], "when": [{"for": ["storm"], "choice": ["yes"]}], "do": [{"kind": "show", "words": "stormed"}]}]}
}`

// stormers is the party as out wrote it back (nil: as it starts), the
// hero holding the stormer, over the hurt site.
func (s *CastStatusTestSuite) stormers(out *Output) []Participant {
	s.scenes.game = s.scenes.gameOf(castHurtSite)
	party := s.party(out)
	if len(party[0].Character.Statuses) == 0 {
		party[0].Character.Statuses = []status.Data{{ID: "stormer"}}
	}
	return party
}

// TestASpellAttackPausedAtTheHurtTellsItsHitAtThePause: a guiding bolt
// hits the hero, who is asked once hurt. The pause tells the cast's hit:
// its roll, that it hit and its damage. The resume tells only what came
// after: the Continued half of the strike, the bolt's mark given under the
// cast's link, and the answer heard. Catches: a cast's pause that drops
// the strike's settled hit (the host has no hit to tell), and a resumed
// cast that reads the Continued half as a miss and gives no mark.
func (s *CastStatusTestSuite) TestASpellAttackPausedAtTheHurtTellsItsHitAtThePause() {
	roller := facedRoller{d20: 20, other: 3}
	out, err := s.castIn(spells.GuidingBolt, "bolt-1", []string{heroID}, "", roller, s.stormers(nil)...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the hero is asked once hurt")
	s.Equal(PausePostHit, out.Posed.Kind)
	paused := s.castOf(out)
	s.Require().Len(paused.Targets, 1, "the hit is told at the pause")
	s.Equal(heroID, paused.Targets[0].TargetID)
	s.Require().NotNil(paused.Targets[0].Attack)
	s.True(paused.Targets[0].Attack.Hit)
	s.Equal(20, paused.Targets[0].Attack.Roll)
	s.Positive(paused.Targets[0].Attack.Damage)
	s.False(paused.Targets[0].Attack.Continued)

	done, err := s.resumeCast(out, Take(""), roller, s.stormers(out)...)
	s.Require().NoError(err)
	s.Nil(done.Posed)
	s.Equal([]string{"stormed"}, words(done))
	cast := s.castOf(done)
	s.Require().Len(cast.Targets, 1)
	s.Require().NotNil(cast.Targets[0].Attack)
	s.True(cast.Targets[0].Attack.Continued, "the resume tells the Continued half")
	s.Zero(cast.Targets[0].Attack.Roll, "the roll is not told again")
	s.Zero(cast.Targets[0].Attack.Damage, "nor the damage")
	s.Equal("bolt-1", links(statusesOf(done, heroID))["guiding_bolt"], "the hit gives the bolt's mark under the link")
}
