// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// NetCountsTestSuite proves what one call's count list hands the host
// ([netCounts]): a count begun and cleared within the call cancels, and
// every other change stays, in order.
type NetCountsTestSuite struct {
	suite.Suite
}

func TestNetCountsSuite(t *testing.T) {
	suite.Run(t, new(NetCountsTestSuite))
}

func begin(member string) StatusRoundCountChange {
	return StatusRoundCountChange{Member: member, ApplicationID: "song_of_rest", CountName: "song of rest", Rounds: 600}
}

func clearOf(member string) StatusRoundCountChange {
	return StatusRoundCountChange{Member: member, ApplicationID: "song_of_rest", CountName: "song of rest", Cleared: true}
}

func halving(member string) StatusRoundCountChange {
	return StatusRoundCountChange{Member: member, ApplicationID: "song_of_rest", CountName: "song of rest",
		Numerator: 1, Denominator: 2, RoundDown: true}
}

// Door: netCounts. The bard's rest: her begin and later clear cancel, with
// the halving between them; the hearer's begin survives; a lone clear (a
// count an earlier call began) survives, in order.
func (s *NetCountsTestSuite) TestABeginAndALaterClearCancelOthersStay() {
	got := netCounts([]StatusRoundCountChange{
		begin("bard"), clearOf("earlier"), begin("ally"), halving("bard"), clearOf("bard"),
	})
	s.Equal([]StatusRoundCountChange{clearOf("earlier"), begin("ally")}, got)
}

// Door: netCounts. begin, clear, begin of one count leaves the last begin;
// clear then begin (a renewal) keeps both; a begin cancels one clear only,
// so a second clear after it stays.
func (s *NetCountsTestSuite) TestALaterBeginIsANewCount() {
	s.Equal([]StatusRoundCountChange{clearOf("bard")},
		netCounts([]StatusRoundCountChange{begin("bard"), clearOf("bard"), clearOf("bard")}))
	s.Equal([]StatusRoundCountChange{begin("bard")},
		netCounts([]StatusRoundCountChange{begin("bard"), clearOf("bard"), begin("bard")}))
	s.Equal([]StatusRoundCountChange{clearOf("bard"), begin("bard")},
		netCounts([]StatusRoundCountChange{clearOf("bard"), begin("bard")}))
}

// Door: netCounts. Another key never cancels: a different member, giving
// or count name.
func (s *NetCountsTestSuite) TestOnlyTheSameCountCancels() {
	other := clearOf("bard")
	other.ApplicationID = "bless-1"
	named := clearOf("bard")
	named.CountName = "other"
	in := []StatusRoundCountChange{begin("bard"), clearOf("ally"), other, named}
	s.Equal(in, netCounts(in))
}

// Door: netCounts. Nothing left is nil, as an empty list always was.
func (s *NetCountsTestSuite) TestNothingLeftIsNil() {
	s.Nil(netCounts([]StatusRoundCountChange{begin("bard"), clearOf("bard")}))
	s.Nil(netCounts(nil))
}

// ResolveNetsCountsTestSuite proves a Resolve hands out the same netted
// list: a status given twice in one interaction, the second replacing the
// first, asks the host for one count, not a begin, a clear and a begin.
type ResolveNetsCountsTestSuite struct {
	courierScenes
}

func TestResolveNetsCountsSuite(t *testing.T) {
	suite.Run(t, new(ResolveNetsCountsTestSuite))
}

// twiceSite is "twice", which gives "blink" to its holder twice when
// doused, and "blink", replaced by a second giving, counting 5 rounds as
// it is taken.
const twiceSite = `{
  "twice": {"again": "replace", "effects": [{"on": ["doused"], "do": [
    {"kind": "apply", "status": "blink", "to": "holder", "link": "blink-1"},
    {"kind": "apply", "status": "blink", "to": "holder", "link": "blink-1"}]}]},
  "blink": {"again": "replace", "effects": [{"on": ["taken"], "do": [{"kind": "count", "name": "b", "rounds": 5}]}]}
}`

// Door: Resolve. The first blink's count is begun and cleared within the
// interaction, so only the second's begin reaches the host.
func (s *ResolveNetsCountsTestSuite) TestAStatusGivenAndReplacedInOneResolveAsksOneCount() {
	s.game = s.gameOf(twiceSite)
	out, err := s.resolve(&courierProbe{at: doused(heroID)}, s.member(heroID, status.Data{ID: "twice"}))
	s.Require().NoError(err)
	s.Equal([]StatusRoundCountChange{{Member: heroID, ApplicationID: "blink-1", CountName: "b", Rounds: 5}},
		out.StatusRoundCountChanges)
}
