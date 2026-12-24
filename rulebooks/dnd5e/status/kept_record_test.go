// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// KeptRecordSuite is telling the record a giver keeps for a `kept_by:
// giver` status from a status a creature is under, from what is held, and
// finding a kept status's record in a game.
type KeptRecordSuite struct {
	suite.Suite
}

func TestKeptRecordSuite(t *testing.T) { suite.Run(t, new(KeptRecordSuite)) }

func (s *KeptRecordSuite) TestTheGiverHoldsTheRecordAndTheReceiverTheStatus() {
	b := newCompileStatusBench(s.Require(),
		compileStatusAuthored{id: "blessing", doc: plainBlessingDoc},
		compileStatusAuthored{id: "drunk", doc: drunk})
	b.give("Kathy", "Alice", "blessing")
	b.give("Kathy", "Alice", "drunk")
	under := func(who string) map[string]string {
		out := map[string]string{}
		for _, st := range b.held[who] {
			data, err := status.ToData(st)
			s.Require().NoError(err)
			kept, ok := status.KeptStatusOf(data.ID)
			if ok {
				out[data.ID] = "keeps " + kept
				continue
			}
			out[data.ID] = "under"
		}
		return out
	}
	s.Equal(map[string]string{"blessing": "under", "drunk": "under"}, under("Alice"))
	s.Equal(map[string]string{"blessing-kept": "keeps blessing"}, under("Kathy"), "Kathy keeps the blessing's record and is under nothing")
}

func (s *KeptRecordSuite) TestAGameFindsAKeptStatusesRecord() {
	b := newCompileStatusBench(s.Require(),
		compileStatusAuthored{id: "blessing", doc: plainBlessingDoc},
		compileStatusAuthored{id: "drunk", doc: drunk})
	record, ok := b.game.KeptRecordOf("blessing")
	s.True(ok)
	s.Equal("blessing-kept", record)
	for _, id := range []string{"drunk", "dodging", "nothing-here", "", "blessing-kept"} {
		_, ok := b.game.KeptRecordOf(id)
		s.False(ok, "%q has no record", id)
	}
}

func (s *KeptRecordSuite) TestOnlyARecordsIDAnswers() {
	for _, id := range []string{"blessing", "dodging", "kept", "-kept", "", "blessing-kept-not"} {
		kept, ok := status.KeptStatusOf(id)
		s.False(ok, "%q is not a record", id)
		s.Empty(kept)
	}
	for _, st := range status.Rulebook() {
		_, ok := status.KeptStatusOf(st.Name)
		s.False(ok, "the rulebook's %q is a status, not a record", st.Name)
	}
	_, err := status.CompileStatus(&status.CompileInput{ID: "watch-kept", Status: json.RawMessage(drunk)})
	s.Require().Error(err)
	s.True(strings.Contains(err.Error(), status.KeptSuffix), "an author cannot name a status as a record")
}
