// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// Everything end_on_save hands out is true for every combination, and byte for
// byte what it was for a part without the new settings (rpg-project#1712).

// 6. THE SENTENCE the part says.
func (s *sayPartSuite) TestEndOnSaveSaysEachCombination() {
	for name, tc := range map[string]struct{ params, ends string }{
		"today's":                    {`{"ability":"con","dc":13}`, "when its holder succeeds on a constitution saving throw of 13 or more, made at the end of each of its holder's turns"},
		"damaged, half, failure":     {`{"ability":"cha","dc_from":"damage","on":"damaged","ends_on":"failure"}`, "when its holder takes damage and fails a charisma saving throw against 10 or half the damage, the higher"},
		"damaged, half, success":     {`{"ability":"cha","dc_from":"damage","on":"damaged","ends_on":"success"}`, "when its holder takes damage and succeeds on a charisma saving throw against 10 or half the damage, the higher"},
		"damaged, number, success":   {`{"ability":"wis","dc":12,"on":"damaged","ends_on":"success"}`, "when its holder takes damage and succeeds on a wisdom saving throw of 12 or more"},
		"damaged, number, failure":   {`{"ability":"wis","dc":12,"on":"damaged","ends_on":"failure"}`, "when its holder takes damage and fails a wisdom saving throw against 12"},
		"turn end, number, failure":  {`{"ability":"wis","dc":13,"ends_on":"failure"}`, "when its holder fails a wisdom saving throw against 13, made at the end of each of its holder's turns"},
		"turn end, explicit success": {`{"ability":"con","dc":13,"on":"turn_end","ends_on":"success"}`, "when its holder succeeds on a constitution saving throw of 13 or more, made at the end of each of its holder's turns"},
	} {
		s.Run(name, func() {
			s.Equal(SayPartOutput{Ends: tc.ends}, s.sayFresh(partOf("p", KindEndOnSave, tc.params)))
		})
	}
}

// THE DESCRIPTION an assessed effect carries.
func TestEndOnSaveDescriptionIsTrueForEveryCombination(t *testing.T) {
	owner := dndevents.ConditionAddress{MemberID: "maintainer", ConditionRef: "example:conditions:owner", SourceID: "application-1"}
	damaged, failure := "damaged", "failure"
	for name, tc := range map[string]struct {
		params endOnSaveOutputParams
		want   string
	}{
		"today's":         {endOnSaveOutputParams{Owner: owner, Ability: abilities.CON, DC: 13}, "Its holder may throw it off with a saving throw at the end of each of its turns."},
		"damaged":         {endOnSaveOutputParams{Owner: owner, Ability: abilities.CON, DC: 13, On: damaged}, "Its holder may throw it off with a saving throw when it takes damage."},
		"failure":         {endOnSaveOutputParams{Owner: owner, Ability: abilities.CON, DC: 13, EndsOn: failure}, "Its holder is asked for a saving throw at the end of each of its turns; a failure ends it."},
		"damaged failure": {endOnSaveOutputParams{Owner: owner, Ability: abilities.CHA, DCFrom: "damage", On: damaged, EndsOn: failure}, "Its holder is asked for a saving throw when it takes damage; a failure ends it."},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(tc.params)
			require.NoError(t, err)
			got, err := endOnSaveMeaning(raw)
			require.NoError(t, err)
			require.Equal(t, tc.want, got.description)
		})
	}
}

// THE PART'S SAVED OUTPUT is today's bytes when the settings are absent.
func TestEndOnSaveOutputParamsAreTodaysBytesWithoutTheNewSettings(t *testing.T) {
	owner := dndevents.ConditionAddress{MemberID: "maintainer", ConditionRef: "example:conditions:owner", SourceID: "application-1"}
	raw, err := json.Marshal(endOnSaveOutputParams{Owner: owner, Ability: abilities.CON, DC: 13})
	require.NoError(t, err)
	require.Equal(t, `{"owner":{"member_id":"maintainer","condition_ref":"example:conditions:owner","source_id":"application-1"},"ability":"con","dc":13}`, string(raw))
}

// A FAILURE THAT ENDS IT has words of its own.
func (s *sayPartSuite) TestAFailedSaveSaysItsReason() {
	said := s.sayReason("save_failed")
	s.Equal("its holder failed the saving throw", said.Words)
	s.True(said.Declared)
}
