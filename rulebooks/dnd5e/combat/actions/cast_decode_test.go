// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

func (s *CastProfileSuite) TestHistoricalCombinedConcentrationDeclarationIsRefused() {
	var p actions.CastProfile
	s.Error(json.Unmarshal([]byte(`{"range_feet":30,"target":"self","concentration":{"turn_ends":10}}`), &p), "silently dropping the hold is not a current-data reader")
}
