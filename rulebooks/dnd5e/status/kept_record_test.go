// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// KeptRecordSuite is telling the record a giver keeps for a `kept_by:
// giver` status, and a group's record, from a status a creature is under,
// from what is held, and finding a kept status's record in a game.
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

// musicDoc is a kept status one of the group "music": its giver holds its
// record and the group's.
const musicDoc = `{"name":"Kathy's tune","kept_by":"giver","changes":[{"advantage":"saves"}],"maintenance":[{"one_at_a_time":"music"},{"ends_on":"rest"}],"again":"refused"}`

func (s *KeptRecordSuite) TestTheKeeperHoldsOnlyBookkeepingAndTheListenerAStatus() {
	b := newCompileStatusBench(s.Require(), compileStatusAuthored{id: "tune", doc: musicDoc})
	b.give("Kathy", "Alice", "tune")
	s.Equal([]string{"tune"}, b.names("Alice"))
	s.ElementsMatch([]string{"tune-kept", "group-music"}, b.names("Kathy"))
	for _, id := range b.names("Kathy") {
		s.True(status.IsBookkeeping(id), "%q is a keeper's record", id)
	}
	s.False(status.IsBookkeeping("tune"), "Alice is under the tune")
	group, ok := status.GroupOf("group-music")
	s.True(ok)
	s.Equal("music", group)
	_, ok = status.KeptStatusOf("group-music")
	s.False(ok, "a group's record is not a kept record")
	_, ok = status.GroupOf("tune-kept")
	s.False(ok, "and a kept record is not a group's")
}

func (s *KeptRecordSuite) TestOnlyAGroupRecordsIDIsAGroups() {
	for _, id := range []string{"music", "group", "group-", "", "my-group-music"} {
		group, ok := status.GroupOf(id)
		s.False(ok, "%q is not a group's record", id)
		s.Empty(group)
		s.False(status.IsBookkeeping(id), "%q is not bookkeeping", id)
	}
	for _, st := range status.Rulebook() {
		s.False(status.IsBookkeeping(st.Name), "the rulebook's %q is a status a creature is under", st.Name)
	}
	_, err := status.CompileStatus(&status.CompileInput{ID: "group-tune", Status: json.RawMessage(drunk)})
	s.Require().Error(err)
	s.Contains(err.Error(), status.GroupPrefix, "an author cannot name a status as a group's record")
	_, err = status.CompileStatus(&status.CompileInput{ID: "tune", Status: json.RawMessage(strings.Replace(musicDoc, `"music"`, `"music-kept"`, 1))})
	s.Require().Error(err)
	s.Contains(err.Error(), status.KeptSuffix, "a group's name cannot read as a kept record")
}

func (s *KeptRecordSuite) TestTheViewsShowNoBookkeeping() {
	b := newCompileStatusBench(s.Require(), compileStatusAuthored{id: "tune", doc: musicDoc})
	b.give("Kathy", "Alice", "tune")
	s.Empty(status.View(b.held["Kathy"]), "the keeper is under nothing")
	rows := status.View(b.held["Alice"])
	s.Require().Len(rows, 1)
	s.Equal("Kathy's tune", rows[0].Title)
}

func (s *KeptRecordSuite) TestARecordSaysNothingToTheSheet() {
	// A record that answered a sheet question (hand-written, as no
	// compiler writes one) is still left out of every sheet read.
	record := func(name string) status.Status {
		return status.Status{Name: name, Title: name, Again: effects.Ignore, Effects: []status.Effect{
			{On: []effects.Subject{status.Can}, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanAct}}}},
			{On: []effects.Subject{status.Initiative}, Do: []status.Do{status.Bonus{Amount: 5}}},
		}}
	}
	held := status.Held{record("group-music"), record("tune-kept")}
	read, err := status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err)
	s.Empty(read.Cannot)
	s.Empty(read.Initiative)
	s.Empty(rowsAt("Kathy", held, effects.Event{Subject: status.Initiative}))

	held = append(held, record("drowsy"))
	read, err = status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal([]string{"drowsy"}, read.Cannot[status.CanAct], "a status the creature is under still answers")
	s.Equal([]status.Sourced{{Status: "drowsy", Title: "drowsy", Amount: 5}}, read.Initiative)
	asked := rowsAt("Kathy", held, effects.Event{Subject: status.Initiative})
	s.Require().Len(asked, 2, "its bonus answers, and its cannot does not bear")
	s.Equal("drowsy", asked[0].Status)
	s.Equal(effects.Applies, asked[0].State)
	s.Equal("drowsy", asked[1].Status)
	s.Equal(status.NotBearing, asked[1].State)
}
