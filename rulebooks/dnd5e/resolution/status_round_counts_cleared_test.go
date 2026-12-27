// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// drunkTwoCounts is the site's Drunk as the root compiles it given for
// three rounds and ending four rounds after coffee: two counts, rounds
// and after-given, under its giving's link.
func (s *BoundaryStatusesTestSuite) drunkTwoCounts(more map[string]json.RawMessage) {
	compiled, err := status.CompileStatus(&status.CompileInput{
		ID: "drunk", Until: &status.Until{Rounds: 3}, AllowUnreleased: true,
		Status: json.RawMessage(`{"name":"Drunk","changes":[{"disadvantage":"saves"}],"again":"refused",` +
			`"maintenance":[{"ends_on":"rest"},` + afterCoffee + `]}`),
	})
	s.Require().NoError(err)
	raw, err := json.Marshal(compiled.Statuses)
	s.Require().NoError(err)
	site := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal(raw, &site))
	for id, st := range more {
		site[id] = st
	}
	raw, err = json.Marshal(site)
	s.Require().NoError(err)
	s.scenes.game = s.scenes.gameOf(string(raw))
}

// TestAStatusEndedOnOneCountClearsItsOther: Drunk's three rounds run out
// before its four after coffee. As it ends, the courier asks the host to
// stop the other count, after-given, so its lapse is not left armed a
// round after Drunk is gone. Nothing else is asked.
func (s *BoundaryStatusesTestSuite) TestAStatusEndedOnOneCountClearsItsOther() {
	s.drunkTwoCounts(nil)
	drunk := status.Data{ID: "drunk", Link: roundDrunk}

	out, err := s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: roundDrunk, CountName: status.CountRounds}}},
		s.scenes.member(heroID, drunk), s.scenes.member(allyID))
	s.Require().NoError(err)

	s.Equal([][3]string{{heroID, ref("drunk"), string(status.ReasonExpired)}}, boundaryEnded(out))
	s.Contains(out.StatusRoundCountChanges,
		StatusRoundCountChange{Member: heroID, ApplicationID: roundDrunk, CountName: "after-given", Cleared: true},
		"the count Drunk did not end on is stopped with it")
	for _, change := range out.StatusRoundCountChanges {
		s.True(change.Cleared, "an ending starts no count: %+v", change)
	}
}

// TestACountAnotherStatusUnderTheLinkStillNamesIsKept: Drunk ends while
// a second status under the same link, on the same holder, still waits
// on after-given; that count is not stopped.
func (s *BoundaryStatusesTestSuite) TestACountAnotherStatusUnderTheLinkStillNamesIsKept() {
	s.drunkTwoCounts(map[string]json.RawMessage{"lingering": json.RawMessage(
		`{"again":"ignore","ends":[{"on":["lapsed"],"when":[{"count":["after-given"]}],"why":"expired"}]}`)})

	out, err := s.cross(&BoundaryInput{Lapses: []Lapse{{Member: heroID, ApplicationID: roundDrunk, CountName: status.CountRounds}}},
		s.scenes.member(heroID, status.Data{ID: "drunk", Link: roundDrunk}, status.Data{ID: "lingering", Link: roundDrunk}),
		s.scenes.member(allyID))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("drunk"), string(status.ReasonExpired)}}, boundaryEnded(out))
	s.Contains(out.StatusRoundCountChanges,
		StatusRoundCountChange{Member: heroID, ApplicationID: roundDrunk, CountName: status.CountRounds, Cleared: true},
		"a count only Drunk named is stopped")
	for _, change := range out.StatusRoundCountChanges {
		s.NotEqual("after-given", change.CountName, "lingering still waits on it")
	}
}
