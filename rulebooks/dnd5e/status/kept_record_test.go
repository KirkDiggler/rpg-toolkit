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
		s.True(b.game.Quiet(id), "%q is a keeper's record", id)
	}
	s.False(b.game.Quiet("tune"), "Alice is under the tune")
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
		s.False(status.RulebookGame().Quiet(id), "%q is not bookkeeping", id)
	}
	for _, st := range status.Rulebook() {
		if st.Name == "yet_to_act" {
			continue // It declares told: never (TestYetToActDeclaresItIsNeverTold).
		}
		s.False(status.RulebookGame().Quiet(st.Name), "the rulebook's %q is a status a creature is under", st.Name)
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
	s.Empty(b.game.View(b.held["Kathy"]), "the keeper is under nothing")
	rows := b.game.View(b.held["Alice"])
	s.Require().Len(rows, 1)
	s.Equal("Kathy's tune", rows[0].Title)
}

// Catches a record, or any status no player is told of, answering a sheet
// question: what it answered would change the sheet with no row to say
// why. The compiler's records answer nothing, and a status declaring told:
// never that answers is refused where it is read ([status.Decode]), so a
// sheet read needs to leave nothing out.
func (s *KeptRecordSuite) TestARecordSaysNothingToTheSheet() {
	b := newCompileStatusBench(s.Require(), compileStatusAuthored{id: "tune", doc: musicDoc})
	b.give("Kathy", "Alice", "tune")
	read, err := status.ReadSheet(b.held["Kathy"], status.SheetFacts{})
	s.Require().NoError(err)
	s.Empty(read.Cannot)
	s.Empty(read.Initiative)
	s.Empty(rowsAt("Kathy", b.held["Kathy"], effects.Event{Subject: status.Initiative}))

	for _, answer := range []string{
		`{"on":["initiative"],"do":[{"kind":"bonus","amount":5}]}`,
		`{"on":["can"],"do":[{"kind":"cannot","what":["act"]}]}`,
	} {
		_, err := status.Decode("tune-kept", []byte(`{"told":"never","again":"ignore","effects":[`+answer+`]}`))
		s.Require().Error(err, answer)
		s.Contains(err.Error(), `a status told "never" answers nothing`)
		_, err = status.Decode("drowsy", []byte(`{"again":"ignore","effects":[`+answer+`]}`))
		s.Require().NoError(err, "a status a player is told of answers: %s", answer)
	}
}
