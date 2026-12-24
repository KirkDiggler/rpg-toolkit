// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func (s *authoredApplicationSuite) TestLoadedRecordsSayWhetherTheHolderHasIt() {
	const (
		ordinary = `{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
		mark     = `{"name":"Held","maintenance":[{"ends_on":"rest"}]}`
		kept     = `{"name":"Held","kept_by":"giver","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
		cook     = "A"
		alice    = "B"
		keeper   = conditions.LinkedCoordinator
		receiver = conditions.LinkedRecipient
	)
	for _, tc := range []struct {
		name, doc, recipient, sheet string
		answers                     map[conditions.LinkedRole]bool
	}{
		{"ordinary receiver", ordinary, alice, alice, map[conditions.LinkedRole]bool{keeper: false, receiver: true}},
		{"mark holder", mark, alice, alice, map[conditions.LinkedRole]bool{keeper: false, receiver: true}},
		{"kept receiver", kept, alice, alice, map[conditions.LinkedRole]bool{receiver: true}},
		{"giver who only keeps", kept, alice, cook, map[conditions.LinkedRole]bool{keeper: false}},
		{"giver who also receives", kept, cook, cook, map[conditions.LinkedRole]bool{keeper: false, receiver: true}},
		{"named linked Poisoned recipient", "", alice, alice, map[conditions.LinkedRole]bool{receiver: true}},
	} {
		s.Run(tc.name, func() {
			w, err := newDefinitionWorld()
			s.Require().NoError(err)
			defer func() { s.NoError(w.close()) }()
			const application = "one-giving"
			origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: "held"}, EntityID: cook}
			var bound *conditions.BindDefinitionOutput
			if tc.doc != "" {
				compiled, err := status.Compile(&status.CompileInput{ID: "held", Status: json.RawMessage(tc.doc)})
				s.Require().NoError(err)
				defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
				s.Require().NoError(err)
				bound, err = conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID,
					UserID: cook, RecipientID: tc.recipient, ApplicationID: application, Origin: origin})
				s.Require().NoError(err)
			} else {
				origin.Ref = *refs.Conditions.Poisoned()
				bound = &conditions.BindDefinitionOutput{CoordinatorID: cook, Spec: conditions.ApplicationSpec{
					Name: "Poisoned",
					CoordinatorParts: []dndfx.PartDeclaration{{Key: "rest", Kind: dndfx.KindEndOn,
						Params: json.RawMessage(`{"beat":"rest","reason":"rested"}`), OnTerminal: fx.EndApplication}},
					Recipients: []conditions.RecipientSpec{{MemberID: tc.recipient, Ref: refs.Conditions.Poisoned().String(),
						Lifetime: conditions.LifetimeShared, AddressSourceID: "poisoned-recipient"}},
				}}
			}
			prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: application, CoordinatorID: bound.CoordinatorID,
				Spec: bound.Spec, Origin: origin, Existing: bindingParticipants(w.sheets)})
			s.Require().NoError(err)
			s.Require().NoError(w.apply(prepared))
			data, err := w.holder(tc.sheet).ToData()
			s.Require().NoError(err)
			s.Require().Len(data.Conditions, len(tc.answers))

			seen := make(map[conditions.LinkedRole]bool)
			for _, raw := range data.Conditions {
				loaded, err := conditions.LoadJSON(raw)
				s.Require().NoError(err)
				linked, linkedOK := loaded.(*conditions.LinkedCondition)
				s.Require().True(linkedOK, "the saved giving must load as a linked record")
				role := linked.LinkedApplicationInfo().Role
				want, exists := tc.answers[role]
				s.Require().True(exists, "unexpected %s record", role)
				s.Require().False(seen[role], "duplicate %s record", role)
				seen[role] = true
				s.Equal(origin, linked.ConditionOrigin())
				s.False(loaded.IsApplied(), "the answer needs no event bus attachment")
				if tc.doc == mark && role == receiver {
					s.False(linked.CarriesParts(), "the mark is held even though it changes nothing")
				}
				answer, ok := loaded.(dndevents.ConditionHoldingProvider)
				if s.True(ok, "loaded %s record must say whether its holder has it", role) {
					s.Equal(want, answer.IsHeldByHolder(), "%s record", role)
				}
				again, err := loaded.ToJSON()
				s.Require().NoError(err)
				s.Equal(raw, again, "asking leaves the persisted record byte-identical")
			}
		})
	}
}

func (s *authoredApplicationSuite) TestLoadedNonLinkedConditionDoesNotAnswerWhetherHeld() {
	raw, err := conditions.NewProneCondition("alice").ToJSON()
	s.Require().NoError(err)
	loaded, err := conditions.LoadJSON(raw)
	s.Require().NoError(err)
	s.Equal(refs.Conditions.Prone(), loaded.Ref())
	_, answers := loaded.(dndevents.ConditionHoldingProvider)
	s.False(answers, "a non-linked condition is held by its holder without implementing the optional answer")
}
