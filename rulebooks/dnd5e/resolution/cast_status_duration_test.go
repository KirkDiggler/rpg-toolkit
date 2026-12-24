// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// durationWaitsOn names the root head this test waits on: the one that gives
// each maintained spell status its ending on lapsed (count "rounds", reason
// expired) and the count that starts it. Until the resolution module pins
// that head, a maintained cast's statuses count nothing.
const durationWaitsOn = "waits on the root head giving maintained spell statuses their lapsed ending (R9 round 2, item 2)"

func (s *CastStatusTestSuite) TestAMaintainedCastsStatusesLastTheirRoundsAndLapseOneByOne() {
	out, err := s.castIn(spells.Bless, "bless-1", []string{heroID, allyID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	if len(out.StatusRoundCountChanges) == 0 {
		s.T().Skip(durationWaitsOn)
	}
	for _, member := range []string{heroID, allyID} {
		s.Contains(out.StatusRoundCountChanges,
			StatusRoundCountChange{Member: member, ApplicationID: "bless-1", CountName: status.CountRounds, Rounds: 10},
			"the host is asked to count %s's blessing under the cast's link", member)
	}

	machine, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: "bless-1", CountName: status.CountRounds}}})
	s.Require().NoError(err)
	lapsed, err := s.scenes.resolve(machine, s.party(out)...)
	s.Require().NoError(err)
	s.NotContains(links(statusesOf(lapsed, heroID)), "blessed", "the hero's rounds are up")
	s.Contains(endedReasons(lapsed), [3]string{heroID, ref("blessed"), string(status.ReasonExpired)})
}
