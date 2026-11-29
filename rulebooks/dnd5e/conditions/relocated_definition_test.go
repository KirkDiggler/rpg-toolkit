// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later
package conditions_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/stretchr/testify/suite"
)

// relocatedFixture is a status an author wrote: it lasts until its
// holder is relocated and grants advantage on Strength saving throws
// meanwhile.
const relocatedFixture = `{
 "parts":{
  "strength-saves":{"kind":"advantage","params":{"on":"saving_throw"},"when":{"fact":{"name":"action.ability","op":"eq","value":"str"}}},
  "relocated":{"kind":"end_on","params":{"beat":"relocated","reason":"relocated"}}
 },
 "benefit_sets":{"held":["strength-saves"]},
 "definitions":{
  "held":{"name":"Held","coordinator":"recipient","maintenance":[{"key":"relocated","part":"relocated"}],"benefits":[{"key":"held","set":"held"}]}
 }
}`

type relocatedDefinitionSuite struct{ suite.Suite }

func TestRelocatedDefinitionSuite(t *testing.T) { suite.Run(t, new(relocatedDefinitionSuite)) }

func (s *relocatedDefinitionSuite) setup() (*definitionWorld, *conditions.CompiledDefinitions) {
	w, err := newDefinitionWorld()
	s.Require().NoError(err)
	s.T().Cleanup(func() { s.NoError(w.close()) })
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: json.RawMessage(relocatedFixture)})
	s.Require().NoError(err)
	return w, defs.Definitions
}

func (w *definitionWorld) relocated(who string) error {
	return dndevents.RelocatedTopic.On(w.bus).Publish(context.Background(), dndevents.RelocatedEvent{SubjectID: who})
}

func (s *relocatedDefinitionSuite) TestEndsWhenTheHolderIsRelocatedAndNotAnother() {
	w, defs := s.setup()
	prepared, _, err := w.prepare(defs, "held", "B", "B", "keep")
	s.Require().NoError(err)
	s.Require().NoError(w.apply(prepared))
	s.Require().NotEmpty(w.holder("B").GetConditions())
	// The status is kept on the sheet, so it outlives a save and load.
	s.Require().NoError(w.reload())
	held, err := w.saveAdvantage("B", abilities.STR)
	s.Require().NoError(err)
	s.Positive(held)

	// Another member's relocation, a rest and a fight ending do not end it.
	s.Require().NoError(w.relocated("A"))
	s.Require().NoError(w.rest("B"))
	s.Require().NoError(dndevents.CombatEndTopic.On(w.bus).Publish(context.Background(), dndevents.CombatEndEvent{SubjectID: "B"}))
	s.NotEmpty(w.holder("B").GetConditions())
	held, err = w.saveAdvantage("B", abilities.STR)
	s.Require().NoError(err)
	s.Positive(held)

	// The holder being relocated does.
	s.Require().NoError(w.relocated("B"))
	s.Empty(w.holder("B").GetConditions())
	held, err = w.saveAdvantage("B", abilities.STR)
	s.Require().NoError(err)
	s.Zero(held)
}

func (s *relocatedDefinitionSuite) TestARelocateBeatIsStillRefused() {
	for name, raw := range map[string]string{
		"relocate is the act, not the beat": strings.Replace(relocatedFixture, `"beat":"relocated"`, `"beat":"relocate"`, 1),
		"missing reason":                    strings.Replace(relocatedFixture, `"reason":"relocated"`, `"reason":" "`, 1),
	} {
		s.Run(name, func() {
			out, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: json.RawMessage(raw)})
			s.Error(err)
			s.Nil(out)
		})
	}
}
