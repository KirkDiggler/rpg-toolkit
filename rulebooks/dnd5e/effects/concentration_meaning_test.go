// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// The description an assessed concentration hands out names the save it asks
// for: Constitution when the part names none (the text it always had), and the
// named one otherwise.
func TestConcentrationDescriptionNamesTheSaveItAsksFor(t *testing.T) {
	owner := dndevents.ConditionAddress{MemberID: "maintainer", ConditionRef: "example:conditions:owner", SourceID: "application-1"}
	wisdom := abilities.WIS
	for name, tc := range map[string]struct {
		ability *abilities.Ability
		want    string
	}{
		"no ability": {nil, "Maintains this application by concentration; damage can require a Constitution save."},
		"wisdom":     {&wisdom, "Maintains this application by concentration; damage can require a Wisdom save."},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(concentrationOutputParams{Owner: owner, Ability: tc.ability})
			require.NoError(t, err)
			got, err := concentrationMeaning(raw)
			require.NoError(t, err)
			require.Equal(t, tc.want, got.description)
		})
	}
}
