// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"
)

// heldLibrary is the Keep's hold as the status compiler writes it: it ends when
// a fight its holder is in starts (rpg-project#990), and grants advantage on
// Strength checks meanwhile so the sheet has a benefit to hold.
var heldLibrary = strings.NewReplacer(
	`"beat":"run_end","reason":"run_ended"`, `"beat":"combat_start","reason":"fight_started"`,
	`"well-fed":{"name":"Well fed"`, `"held":{"name":"Held"`,
).Replace(wellFedLibrary)
