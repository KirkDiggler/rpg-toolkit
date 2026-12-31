// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// resultOriginOf is a giving's cause as the record carries it
// ([encounter.ResultOrigin], rpg-project#2057): the rules' origin kind and
// id, verbatim, and the link of the held copy whose step gave it (empty for
// a door's giving). Nil when the rules said no origin: absent is an origin
// not said, never "nothing gave it", so a half-said one is not invented.
func resultOriginOf(from status.Origin, link string) *encounter.ResultOrigin {
	if from.Kind == "" || from.ID == "" {
		return nil
	}
	return &encounter.ResultOrigin{Kind: string(from.Kind), ID: from.ID, Link: link}
}

// resultDeepenedOf is what a giving did to the copy its recipient already
// held, as the record carries it ([encounter.ResultDeepened]): the resource
// the rules counted, before and after. Nil for a giving that put a copy on.
func resultDeepenedOf(deepened *generic.Deepened) *encounter.ResultDeepened {
	if deepened == nil {
		return nil
	}
	return &encounter.ResultDeepened{Resource: deepened.Resource, Before: deepened.Before, After: deepened.After}
}
