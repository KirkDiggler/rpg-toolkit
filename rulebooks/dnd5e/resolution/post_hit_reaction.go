// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	dndEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// RetaliationOutcome preserves provider identity and the save/damage result.
type RetaliationOutcome struct {
	Offer    dndEvents.PostHitOffer
	TargetID string
	Result   ContestOutcome
}
