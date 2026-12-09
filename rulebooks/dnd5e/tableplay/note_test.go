// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func caughtTopic(word string) func(*tableplay.Settings) {
	return func(x *tableplay.Settings) { x.CaughtTopic = word }
}

func (s *WatchSuite) TestACaughtTurnCarriesANoteForEverySeatThatBeatIt() {
	data, c := s.scene([]string{"ana", "bo", "cy"}, caughtTopic("cheated"))
	c.passive["guard-a"] = 13 // a guard beats it
	c.passive["bo"] = 13      // a player beats it
	c.passive["cy"] = 12      // a tie goes to the cheater
	out, err := s.turn(data, c)
	s.Require().NoError(err)

	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Require().NotNil(compared)
	s.Require().NotNil(compared.Note)
	s.Equal("cheated", compared.Note.Topic)
	s.Equal("ana", compared.Note.Subject, "the turner")
	s.Equal([]string{"guard-a", "bo"}, compared.Note.Holders, "every seat that beat it, guards included, in table order")
	s.Equal(compared.Beaten, compared.Note.Holders)
	s.True(compared.RecordOnly)
	s.NotContains(marshal(s.T(), compared), "cheated", "the note is never written into the step's data")
}

func (s *WatchSuite) TestAnUncaughtTurnCarriesNoNote() {
	data, c := s.scene([]string{"ana", "bo"}, caughtTopic("cheated"))
	c.passive["bo"] = 13
	caught, err := s.turn(data, c)
	s.Require().NoError(err)
	s.Require().NotNil(stepOf(caught.Steps, tableplay.StepCompared).Note, "a caught turn carries one")

	data, c = s.scene([]string{"ana", "bo"}, caughtTopic("cheated"))
	out, err := s.turn(data, c) // every seat scores 5 against a cheat of 12
	s.Require().NoError(err)
	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Empty(compared.Beaten)
	s.Nil(compared.Note)
}

func (s *WatchSuite) TestNoCaughtTopicMeansNoNote() {
	data, c := s.scene([]string{"ana", "bo"}, caughtTopic("cheated"))
	c.passive["bo"] = 13
	written, err := s.turn(data, c)
	s.Require().NoError(err)
	s.Require().NotNil(stepOf(written.Steps, tableplay.StepCompared).Note, "written, a caught turn carries one")

	data, c = s.scene([]string{"ana", "bo"}, nil)
	c.passive["bo"] = 13
	out, err := s.turn(data, c)
	s.Require().NoError(err)
	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Contains(compared.Beaten, "bo", "bo did beat it")
	s.Nil(compared.Note, "unwritten, nothing is carried")
}

// Nothing any seat can read depends on the setting: every step and every view,
// for every member, is the same with the topic written and unwritten.
func (s *WatchSuite) TestTheTopicChangesNothingAnySeatCanRead() {
	run := func(word string) (*tableplay.TurnOutput, tableplay.SittingData) {
		data, c := s.scene([]string{"ana", "bo"}, caughtTopic(word))
		c.passive["bo"] = 13
		c.passive["guard-a"] = 13
		out, err := s.turn(data, c)
		s.Require().NoError(err)
		return out, data
	}
	written, wData := run("cheated")
	plain, pData := run("")
	s.Require().NotNil(stepOf(written.Steps, tableplay.StepCompared).Note, "the written run carries the note")
	s.Nil(stepOf(plain.Steps, tableplay.StepCompared).Note)

	// the steps, note aside, are identical.
	s.Require().Len(written.Steps, len(plain.Steps))
	for i := range written.Steps {
		a, b := written.Steps[i], plain.Steps[i]
		if a.Kind != tableplay.StepCompared {
			s.Nil(a.Note, "only the compared step carries a note (step %d, %s)", i, a.Kind)
		}
		a.Note, b.Note = nil, nil
		s.Equal(b, a, "step %d (%s)", i, a.Kind)
		s.Equal(marshal(s.T(), b), marshal(s.T(), a), "step %d (%s) as recorded", i, a.Kind)
	}
	// every member's story is the same.
	for _, m := range []string{"ana", "bo", "guard-a", "guard-b"} {
		s.Equal(kindsOf(story(plain.Steps, m)), kindsOf(story(written.Steps, m)), m)
	}
	// every member's view is the same, and so is the author's.
	for _, m := range []string{"ana", "bo", "guard-a", "guard-b", ""} {
		a, err := tableplay.ViewFor(written.Data, m, allKinds)
		s.Require().NoError(err)
		b, err := tableplay.ViewFor(plain.Data, m, allKinds)
		s.Require().NoError(err)
		s.Equal(b, a, "view for %q", m)
	}
	a, err := tableplay.ViewOf(written.Data, allKinds)
	s.Require().NoError(err)
	b, err := tableplay.ViewOf(plain.Data, allKinds)
	s.Require().NoError(err)
	s.Equal(b, a)

	// the data differs by the setting alone.
	s.Equal("cheated", wData.Settings.CaughtTopic)
	s.Equal("", pData.Settings.CaughtTopic)
	written.Data.Settings.CaughtTopic = ""
	s.Equal(plain.Data, written.Data)
}

func (s *WatchSuite) TestTheCaughtTopicSurvivesARoundTrip() {
	settings := messHall()
	settings.CaughtTopic = "cheated"
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	s.Require().NoError(err)
	s.Contains(marshal(s.T(), out.Data.Settings), `"caught_topic":"cheated"`)

	settings.CaughtTopic = ""
	plain, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	s.Require().NoError(err)
	s.NotContains(marshal(s.T(), plain.Data.Settings), "caught_topic")
}
