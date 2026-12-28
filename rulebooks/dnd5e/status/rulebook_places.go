// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// FogCloudID is the id of the rulebook status a Fog Cloud's place holds:
// given to the place the cast opens, under the cast's link, beside the
// caster's [ConcentratingID] and [SpellLastingID] under the same link, so
// the cloud goes when either ends (law 13).
const FogCloudID = "fog_cloud"

// placesStatuses is the rulebook's statuses a place holds: fog_cloud.
func placesStatuses() []Status { return []Status{fogCloud()} }

// fogCloud is Fog Cloud's place: heavily obscured ([VeilHeavy]), which
// only perceiving without sight ([VeilAny], blindsight) sees through. It
// has no ending of its own: its caster's concentrating and spell_lasting,
// under the same link, end it as they end. Again is Replace: one place
// holds one cloud.
func fogCloud() Status {
	return Status{Name: FogCloudID, Title: "Fog Cloud",
		Detail:  "A sphere of fog heavily obscures the area: nothing sees into, out of or through it without perceiving without sight.",
		Again:   effects.Replace,
		Effects: []Effect{{Name: "fog", On: []effects.Subject{Sight}, Do: []Do{Obscures{Veil: VeilHeavy}}}}}
}
