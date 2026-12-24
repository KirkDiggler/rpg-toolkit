// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// applicationOf asks a record, through the events provider alone, which
// application it belongs to.
func (s *authoredApplicationSuite) applicationOf(condition dndevents.ConditionBehavior) (string, bool) {
	answer, ok := condition.(dndevents.ConditionApplicationProvider)
	s.Require().True(ok, "a %s record answers which application it belongs to", condition.Ref())
	return answer.ConditionApplication()
}

// A site status's records, the giving's and each receiver's, answer the
// giving's application, fresh and after a save and a load, and the answer is
// the one LinkedApplicationInfo gives.
func (s *authoredApplicationSuite) TestEachRecordOfAGivingAnswersItsApplication() {
	const (
		ordinary = `{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
		kept     = `{"name":"Held","kept_by":"giver","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
		cook     = "A"
		alice    = "B"
	)
	for _, tc := range []struct {
		name, doc string
		sheets    map[string]int
	}{
		{"ordinary: both records on the receiver", ordinary, map[string]int{alice: 2}},
		{"kept: the giving's record on the giver, the receiver's on the receiver", kept, map[string]int{cook: 1, alice: 1}},
	} {
		s.Run(tc.name, func() {
			w, err := newDefinitionWorld()
			s.Require().NoError(err)
			defer func() { s.NoError(w.close()) }()
			const application = "one-giving"
			origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: "held"}, EntityID: cook}
			compiled, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(tc.doc)})
			s.Require().NoError(err)
			defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
			s.Require().NoError(err)
			bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID,
				UserID: cook, RecipientID: alice, ApplicationID: application, Origin: origin})
			s.Require().NoError(err)
			prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: application, CoordinatorID: bound.CoordinatorID,
				Spec: bound.Spec, Origin: origin, Existing: bindingParticipants(w.sheets)})
			s.Require().NoError(err)
			s.Require().NoError(w.apply(prepared))
			for sheet, count := range tc.sheets {
				fresh := w.holder(sheet).GetConditions()
				s.Require().Len(fresh, count, sheet)
				data, err := w.holder(sheet).ToData()
				s.Require().NoError(err)
				for i, raw := range data.Conditions {
					loaded, err := conditions.LoadJSON(raw)
					s.Require().NoError(err)
					for _, record := range []dndevents.ConditionBehavior{fresh[i], loaded} {
						id, ok := s.applicationOf(record)
						s.True(ok)
						s.Equal(application, id)
						s.Equal(record.(*conditions.LinkedCondition).LinkedApplicationInfo().ID, id)
					}
				}
			}
		})
	}
}

// The rulebook's Dodging, a record kept by itself, answers the Dodge
// ability's id it was made with, fresh and after a save and a load.
func (s *authoredApplicationSuite) TestARecordKeptByItselfAnswersTheApplicationItWasMadeWith() {
	made, err := conditions.CreateFromRef(combatabilities.DodgingIdentity("B", "B-dodge"))
	s.Require().NoError(err)
	raw, err := made.Condition.ToJSON()
	s.Require().NoError(err)
	loaded, err := conditions.LoadJSON(raw)
	s.Require().NoError(err)
	for _, record := range []dndevents.ConditionBehavior{made.Condition, loaded} {
		id, ok := s.applicationOf(record)
		s.True(ok)
		s.Equal("B-dodge", id)
		s.Equal(conditions.LinkedSelfKept, record.(*conditions.LinkedCondition).LinkedApplicationInfo().Role)
	}
}

// A hand-written condition belongs to no application and does not answer;
// a linked record, asked the same way, does.
func (s *authoredApplicationSuite) TestAHandWrittenConditionDoesNotAnswerAnApplication() {
	made, err := conditions.CreateFromRef(combatabilities.DodgingIdentity("B", "B-dodge"))
	s.Require().NoError(err)
	_, answers := made.Condition.(dndevents.ConditionApplicationProvider)
	s.Require().True(answers, "the question can be answered, by a linked record")
	raw, err := conditions.NewProneCondition("alice").ToJSON()
	s.Require().NoError(err)
	loaded, err := conditions.LoadJSON(raw)
	s.Require().NoError(err)
	s.Equal(refs.Conditions.Prone(), loaded.Ref())
	_, answers = loaded.(dndevents.ConditionApplicationProvider)
	s.False(answers, "Prone belongs to no application")
}
