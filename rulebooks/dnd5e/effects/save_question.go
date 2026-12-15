// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// This file is the one place a held part asks for a saving throw. A part that
// needs one builds its question here and appends it to the event that triggered it; the
// layer that published the event rolls the throw and does what the question says
// a success or a failure does. No other file of this package builds a
// dndevents.FollowUp: look here to see what every question holds.

// saveAbilities are the abilities a throw can be made with, as they are written
// in a part's parameters.
var saveAbilities = []abilities.Ability{abilities.STR, abilities.DEX, abilities.CON, abilities.INT, abilities.WIS, abilities.CHA}

// checkSaveAbility refuses an ability a throw cannot be made with. The kind
// names the part in the sentence.
func checkSaveAbility(kind string, ability abilities.Ability) error {
	if !slices.Contains(saveAbilities, ability) {
		return fmt.Errorf("%s does not know the ability %q", kind, ability)
	}
	return nil
}

// saveQuestion is what a part asks: who saves, with which ability, against what
// difficulty, why it is asked, and what a success or a failure does.
type saveQuestion struct {
	SaverID   string
	Ability   abilities.Ability
	DC        int
	Cause     dndevents.SaveCause
	OnSuccess dndevents.Consequence
	OnFailure dndevents.Consequence
}

// askForSave builds the follow-up a part appends to the event that triggered it.
func askForSave(q saveQuestion) dndevents.FollowUp {
	return dndevents.FollowUp{
		SaverID: q.SaverID, Ability: q.Ability, DC: q.DC, Cause: q.Cause,
		OnSuccess: q.OnSuccess, OnFailure: q.OnFailure,
	}
}
