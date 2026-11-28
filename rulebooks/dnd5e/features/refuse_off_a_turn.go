// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
)

// offATurnReason is the one place the words of "not here, not off a turn" are
// written. It is the whole text a player reads.
const offATurnReason = "only in a fight"

// RefuseOffATurn refuses a named ability that needs a turn. Whoever knows the
// user is NOT on a turn asks it: the rules cannot tell, because a sheet off a
// turn is lent one round of economy. It is nil for an ability that needs no
// turn and for a ref no entry knows. The refusal is CodeTimingRestriction and
// its whole text is the reason a player reads: "only in a fight".
func RefuseOffATurn(ref core.Ref) error {
	if !NeedsATurn(ref) {
		return nil
	}
	return rpgerr.New(rpgerr.CodeTimingRestriction, offATurnReason)
}
