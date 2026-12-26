// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import "github.com/KirkDiggler/rpg-toolkit/core"

// condition is the "dnd5e:conditions:<id>" ref a ConditionApplication
// validates: the one remaining true-condition ref, which refs no longer
// mints.
func condition(id string) core.Ref {
	return core.Ref{Module: "dnd5e", Type: "conditions", ID: id}
}
