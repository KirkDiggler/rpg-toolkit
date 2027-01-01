// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// NetCountsTestSuite proves what a count list hands the host
// ([NetRoundCounts]): a clearing drops every beginning of its count since
// the count's last clearing, and stays; every other change stays, in order.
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

// Door: NetRoundCounts. The bard's rest: her begin and the halving after it
// are dropped by her later clear, which stays; the hearer's begin
// survives; a lone clear survives; order is kept.
func (s *NetCountsTestSuite) TestAClearDropsTheBeginsBeforeItAndStays() {
	got := NetRoundCounts(begin("bard"), clearOf("earlier"), begin("ally"), halving("bard"), clearOf("bard"))
	s.Equal([]StatusRoundCountChange{clearOf("earlier"), begin("ally"), clearOf("bard")}, got)
}

// Door: NetRoundCounts. A count an earlier call began, re-begun and cleared
// in this list: the clear stays, so the earlier count is stopped, not left
// running with its status gone.
func (s *NetCountsTestSuite) TestAnEarlierCallsCountIsStillCleared() {
	s.Equal([]StatusRoundCountChange{clearOf("bard")}, NetRoundCounts(begin("bard"), clearOf("bard")))
}

// Door: NetRoundCounts. A clear closes every begin of its count since the
// last clear, not only the latest: [begin, begin, clear] leaves the clear.
func (s *NetCountsTestSuite) TestAClearClosesEveryOpenBegin() {
	s.Equal([]StatusRoundCountChange{clearOf("bard")}, NetRoundCounts(begin("bard"), begin("bard"), clearOf("bard")))
}

// Door: NetRoundCounts. A begin after a clear is a new count and stays;
// a second clear stays too.
func (s *NetCountsTestSuite) TestABeginAfterAClearIsANewCount() {
	s.Equal([]StatusRoundCountChange{clearOf("bard"), begin("bard")},
		NetRoundCounts(begin("bard"), clearOf("bard"), begin("bard")))
	s.Equal([]StatusRoundCountChange{clearOf("bard"), begin("bard")},
		NetRoundCounts(clearOf("bard"), begin("bard")))
	s.Equal([]StatusRoundCountChange{clearOf("bard"), clearOf("bard")},
		NetRoundCounts(begin("bard"), clearOf("bard"), clearOf("bard")))
}

// Door: NetRoundCounts. A scaling with no begin before it since the
// count's last clear (a count an earlier call began) stays, even when a
// clear follows it.
func (s *NetCountsTestSuite) TestALoneScalingStays() {
	s.Equal([]StatusRoundCountChange{halving("bard"), clearOf("ally")},
		NetRoundCounts(halving("bard"), clearOf("ally")))
	s.Equal([]StatusRoundCountChange{clearOf("bard"), halving("bard"), clearOf("bard")},
		NetRoundCounts(begin("bard"), clearOf("bard"), halving("bard"), clearOf("bard")))
}

// Door: NetRoundCounts. Another key never drops a begin: a different
// member, giving or count name.
func (s *NetCountsTestSuite) TestOnlyTheSameCountDrops() {
	other := clearOf("bard")
	other.ApplicationID = "bless-1"
	named := clearOf("bard")
	named.CountName = "other"
	in := []StatusRoundCountChange{begin("bard"), clearOf("ally"), other, named}
	s.Equal(in, NetRoundCounts(in...))
}

// Door: NetRoundCounts. Nothing left is nil, as an empty list always was.
func (s *NetCountsTestSuite) TestNothingLeftIsNil() {
	s.Nil(NetRoundCounts())
	s.Nil(NetRoundCounts([]StatusRoundCountChange{}...))
}

// ResolveNetsCountsTestSuite proves a Resolve hands out the same netted
// list: a status given twice in one interaction, the second replacing the
// first, asks the host to clear the count and begin it once, not to begin,
// clear and begin.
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

// Door: Resolve. The first blink's begin is dropped by its clear within
// the interaction; the clear and the second's begin reach the host.
func (s *ResolveNetsCountsTestSuite) TestAStatusGivenAndReplacedInOneResolveAsksOneCount() {
	s.game = s.gameOf(twiceSite)
	out, err := s.resolve(&courierProbe{at: doused(heroID)}, s.member(heroID, status.Data{ID: "twice"}))
	s.Require().NoError(err)
	s.Equal([]StatusRoundCountChange{
		{Member: heroID, ApplicationID: "blink-1", CountName: "b", Cleared: true},
		{Member: heroID, ApplicationID: "blink-1", CountName: "b", Rounds: 5},
	}, out.StatusRoundCountChanges)
}
