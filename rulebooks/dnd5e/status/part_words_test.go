// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A part says itself in the words the author's status already uses
// (rpg-project#1672). The rules package that holds the part cannot import this
// one (this one imports it), so one test, here, holds the two together: for
// every change an author can write, the sentence the engine says of the
// author's row and the sentence the bound part says of itself are the same.
func (s *statusSuite) TestAPartSaysWhatTheAuthorsRowSays() {
	var docs []string
	for _, word := range []string{"advantage", "disadvantage"} {
		for _, value := range []string{"checks", "saves", "attacks", "attacks against you"} {
			docs = append(docs, fmt.Sprintf(`{"%s":"%s"}`, word, value))
		}
		for _, when := range []string{`{"ability":"strength"}`, `{"ability":"charisma"}`} {
			docs = append(docs, fmt.Sprintf(`{"%s":"checks","when":%s}`, word, when))
		}
		docs = append(docs, fmt.Sprintf(`{"%s":"attacks","when":{"ability":"dexterity","attack":"melee"}}`, word))
		docs = append(docs, fmt.Sprintf(`{"%s":"attacks","when":{"attack":"melee"}}`, word))
	}
	docs = append(docs, `{"resistance":["fire"]}`, `{"resistance":["fire","cold"]}`, `{"damage":2}`, `{"damage":-1,"when":{"ability":"strength"}}`,
		`{"max_hit_points":5}`, `{"initiative":3}`, `{"cannot":["move"]}`)
	for _, change := range docs {
		doc := `{"name":"Said","changes":[` + change + `],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`
		said, err := s.say("said", doc)
		s.Require().NoError(err, change)
		compiled, err := status.Compile(&status.CompileInput{ID: "said", Status: json.RawMessage(doc)})
		s.Require().NoError(err, change)
		defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
		s.Require().NoError(err, change)
		bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID,
			UserID: "holder", RecipientID: "holder", ApplicationID: "application-1",
			Origin: dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: compiled.DefinitionID}, EntityID: "site"}})
		s.Require().NoError(err, change)
		part := bound.Spec.Recipients[0].Parts[0]
		got, err := dndfx.SayPart(&dndfx.SayPartInput{Declaration: part, Snapshot: generic.Snapshot{State: "active", Bag: machine.Bag{}}})
		s.Require().NoError(err, change)
		s.Equal(said.Parts[0].Text, got.Does, change)
		s.NotEmpty(got.Does, change)
	}
}
