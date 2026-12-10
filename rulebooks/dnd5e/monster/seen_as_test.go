// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// A monster answers how it is seen from the conditions it holds, as a character
// does (rpg-project#1718): a guard is a monster.

// seen gives the monster a recipient half holding one seen_as part.
func (s *monsterHeldRaiseSuite) seen(application, name, params string) {
	config := json.RawMessage(`{"application_id":"` + application + `","address_source_id":"` + application + `","role":"recipient",` +
		`"bindings":{"name":"` + name + `","owner":{"member_id":"guard","condition_ref":"` + refs.Conditions.LinkedEffects().String() + `","source_id":"` + application + `"},` +
		`"member_key":"ogre-1","parts":[{"key":"seen","kind":"seen_as","on_terminal":"part","params":` + params + `}]}}`)
	made, err := conditions.CreateFromRef(&conditions.CreateFromRefInput{Ref: refs.Conditions.LinkedEffects().String(), MemberID: "ogre-1",
		Origin: &dnd5eEvents.ConditionOrigin{Ref: *refs.Conditions.LinkedEffects(), EntityID: "guard"}, Config: config})
	s.Require().NoError(err)
	s.Require().NoError(dnd5eEvents.ConditionAppliedTopic.On(s.bus).Publish(s.ctx,
		dnd5eEvents.ConditionAppliedEvent{Target: s.m, Condition: made.Condition}))
}

func (s *monsterHeldRaiseSuite) seenAs() *conditions.SeenAsOutput {
	out, err := s.m.SeenAs()
	s.Require().NoError(err)
	return out
}

// A monster holding a status that says what its body does answers it; the one
// given last plays, and it ends, the earlier plays again; what it holds is read
// again after a reload.
func (s *monsterHeldRaiseSuite) TestAMonsterAnswersHowItIsSeen() {
	s.seen("application:tipsy", "Tipsy", `{"does":"dnd5e:activities:drunken-sway"}`)
	s.Equal([]conditions.SeenDoing{{Activity: "dnd5e:activities:drunken-sway", Source: "Tipsy"}}, s.seenAs().Body, "a held status says what the body does")

	s.seen("application:burning", "On Fire", `{"drawn":"dnd5e:visuals:flames"}`)
	s.seen("application:slumped", "Slumped", `{"does":"dnd5e:activities:slumped"}`)
	both := s.seenAs()
	s.Equal([]conditions.SeenDoing{
		{Activity: "dnd5e:activities:slumped", Source: "Slumped"},
		{Activity: "dnd5e:activities:drunken-sway", Source: "Tipsy"},
	}, both.Body, "the one given last plays")
	s.Equal([]conditions.SeenDrawn{{Visual: "dnd5e:visuals:flames", Sources: []string{"On Fire"}}}, both.Drawn)

	s.reload()
	s.Equal(both, s.seenAs(), "the same answer, read again from the held conditions")

	s.end("application:slumped")
	s.Equal([]conditions.SeenDoing{{Activity: "dnd5e:activities:drunken-sway", Source: "Tipsy"}}, s.seenAs().Body, "when it ends the earlier plays again")
}
