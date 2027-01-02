// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SaveRollInput is one character or monster rolling a saving throw for its
// total.
type SaveRollInput struct {
	// Character is the roller's sheet as the host stored it, when the roller
	// is a character. Exactly one of Character and Monster is set; both, or
	// neither, is refused (ErrBadParticipant).
	Character *character.Data

	// Monster is the roller when it is a monster.
	Monster *monster.Data

	// Others are the other participants of the scene, as [CheckInput.Others].
	Others []Participant

	// Ability is the ability the save is made with. Anything outside the six
	// rulebook abilities is refused (ErrBadCheck) before any die.
	Ability abilities.Ability

	// Roller rolls the d20. REQUIRED, never defaulted (ErrNoRoller).
	Roller dice.Roller

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game

	// Places are the standing places' held statuses, as the host saves them
	// ([Input.Places]): a place's status hears and ends here as a
	// participant's does (a link that ends takes the place's status with it).
	Places []Place
	// NotHandedIn are holders the host affirms it cannot hand in
	// ([Input.NotHandedIn]): the same behaviour, told in ReachDropped.
	NotHandedIn []HolderNotHandedIn

	// Live is the encounter the roll is made in, lent, as [CheckInput.Live].
	Live LiveWorld
}

// SaveRollOutput is the roll and its total. There is no DC and no success:
// the caller compares the total with whatever it stands against.
type SaveRollOutput struct {
	// Roll is the kept d20 face.
	Roll int

	// Total is the roll plus the save's modifier and any chain bonuses.
	Total int

	// IsNat1 and IsNat20 are read off the kept face.
	IsNat1, IsNat20 bool

	// Calculation is the sourced arithmetic: the d20 with every face and its
	// keep record, then the modifier, then the chain's bonuses.
	Calculation *dnd5eEvents.RollCalculation

	// DirtyCharacters is every character sheet the roll changed.
	DirtyCharacters []*character.Data

	// DirtyMonsters is every monster sheet the roll changed.
	DirtyMonsters []*monster.Data

	// DirtyPlaces are the places whose held statuses changed
	// ([Output.DirtyPlaces]); one now holding nothing is here with no
	// statuses, and its area ends.
	DirtyPlaces []Place
	// PlacesEnded is every status a place held that ended in this call,
	// told as the place's ([PlaceEnded]) and never as a member's ending.
	PlacesEnded []PlaceEnded

	// ReachDropped is every reach let go of because a holder (or a giver)
	// was named in NotHandedIn ([Output.ReachDropped]).
	ReachDropped []ReachDrop
}

// RollSave rolls a saving throw for its total, with no difficulty. It is made
// on the same test road as [NewSave] (the saver's held statuses answer it,
// [courier.carryTest]) and through the same door as [RollSkill], for a
// character or a monster: a status that gives advantage on saves is heard,
// and the keep record names it. What it
// returns is a number for the caller to compare with its own DC, never a pass
// or a fail.
//
// A table has no encounter world to hand [Resolve], so this direct function is
// the seam, as RollSkill is. It gathers no offers: a roll for a score has no
// DC to pause on, and the roll finishes in this call.
func RollSave(ctx context.Context, in *SaveRollInput) (*SaveRollOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Roller == nil {
		return nil, fmt.Errorf("%w: a saving throw rolls a d20", ErrNoRoller)
	}
	if !slices.Contains(abilities.List(), in.Ability) {
		return nil, fmt.Errorf("%w: %q is not a rulebook ability", ErrBadCheck, in.Ability)
	}

	surf := newSurface(events.NewEventBus())
	checker, err := attachChecker(ctx, surf, in.Character, in.Monster, in.Others, in.Game, in.Places, in.NotHandedIn)
	if err != nil {
		return nil, err
	}
	cast := checker.cast

	// The door, once and unconditionally, as [RollSkill] calls it.
	ctx = installTruth(ctx, nil, cast, lentOrNone(in.Live))
	return rollSaveOnStatuses(ctx, in, checker, surf)
}
