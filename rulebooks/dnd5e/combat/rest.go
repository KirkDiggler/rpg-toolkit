// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"

// RestSatisfies reports whether a rest of one kind fills an item pool that
// resets on another: like for like, and a long rest also fills what resets
// on a short one (PHB p.186). Item pools (an item's restore_on) are its only
// reader: a character's class pools fill by their own refill lines, one per
// event, and read nothing here. Whether items keep this rule is open on
// rpg-project#1977.
func RestSatisfies(rest, reset coreResources.ResetType) bool {
	return reset == rest || (rest == coreResources.ResetLongRest && reset == coreResources.ResetShortRest)
}
