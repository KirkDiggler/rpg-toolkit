// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/customization"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// LongRestInput is the persisted character to recover through the root D&D
// long-rest rules.
type LongRestInput struct {
	// Others supplies every other holder affected by current linked
	// applications: everyone the resting character's holds reach
	// ([status.ReachOf]) and the giver of every linked status it holds. One
	// left out, and not named in NotHandedIn, refuses the rest with
	// [ErrHolderNotHandedIn] when the rest would end a status it must reach.
	Others []Participant
	// Character is a record, not a live sheet. The entry strictly loads and
	// attaches it on its own transient interaction surface.
	Character *character.Data

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game

	// Places are the standing places' held statuses, as the host saves them
	// ([Input.Places]): a place's status hears and ends here as a
	// participant's does (a link that ends takes the place's status with it).
	Places []Place

	// NotHandedIn are holders the host affirms it cannot hand in, each with
	// why ([HolderNotHandedIn]): a member with no sheet. Each counts as
	// holding nothing: a hold reaching it ends
	// over the rest, and a receiver whose giver it is ends without telling
	// the giver; every reach let go of because of one is told in
	// ReachDropped ([Input.NotHandedIn]). A reached holder (or a giver to tell) neither handed in
	// nor named here refuses the call with [ErrHolderNotHandedIn]. An id
	// also handed in is [ErrBadParticipant].
	NotHandedIn []HolderNotHandedIn
}

// LongRestOutput is the recovered character record ready for persistence and
// the facts of what ended during the rest.
type LongRestOutput struct {
	// DirtyCharacters excludes Character; peers must be saved with the rest.
	DirtyCharacters []*character.Data
	DirtyMonsters   []*monster.Data
	// DirtyPlaces are the places whose held statuses changed
	// ([Output.DirtyPlaces]); one now holding nothing is here with no
	// statuses, and its area ends.
	DirtyPlaces []Place
	// PlacesEnded is every status a place held that ended in this call,
	// told as the place's ([PlaceEnded]) and never as a member's ending.
	PlacesEnded []PlaceEnded

	// ReachDropped is every reach this call let go of because a holder (or a
	// giver) was named in NotHandedIn ([ReachDrop]), in order; empty when
	// none was.
	ReachDropped []ReachDrop
	// ConcentrationBreaks carries exact ended-source and recipient facts.
	ConcentrationBreaks []encounter.ConcentrationBreak

	// Ended reports the other effects the rest took off the resting character,
	// in the order they ended. A hold and its effects are in ConcentrationBreaks,
	// not here, as with [ShortRestOutput.Ended].
	Ended []encounter.ActivationResult

	// Refused is every held status's step a sheet refused during the rest
	// ([Output.Refused]): a grant heard at a rest has no turn to bank into.
	// Empty is the ordinary case.
	Refused []RefusedStep

	// Given is every status a held status's step gave during the rest (a
	// status that gives another as the rest ends it), told as
	// [BoundaryOutcome.Given] tells a boundary's. Empty is the ordinary
	// case.
	Given []ImposedEffect

	// Unaffected is every recipient a giving's condition left out, as
	// [Output.Unaffected]. Empty is the ordinary case.
	Unaffected []UnaffectedRecipient

	// Character is an independently owned snapshot of the attached sheet after
	// its long rest completed.
	Character *character.Data

	// Result is character.LongRest's answer by value: Result.Refilled names
	// every resource the rest refilled, as fresh refs, for the rest beat.
	Result character.LongRestOutput

	// StatusRoundCountChanges is every round count the rest began, scaled
	// or cleared, in order, as [Output.StatusRoundCountChanges] (the same
	// shape): a counted status the rest ends (a song, rested) clears its
	// count, and one a rest step gives begins its own; a count begun and
	// cleared within the rest keeps only its clearing ([NetRoundCounts]).
	// Empty when no count changed.
	StatusRoundCountChanges []StatusRoundCountChange
}

// LongRest strictly loads and attaches the resting character and affected holders,
// invokes root D&D rules, snapshots every dirty sheet and tears down registrations.
// The rest ends what a rest ends before it recovers: its statuses hear the
// rest passing, then its finish, each carried before the next, and the
// sheet recovers last (rpg-project#2048).
// No runtime character or event bus crosses this data boundary.
func LongRest(ctx context.Context, in *LongRestInput) (*LongRestOutput, error) {
	return longRestOn(ctx, in, newSurface(events.NewEventBus()))
}

// longRestOn is LongRest with the surface handed in so lifecycle tests can hold
// the real bus underneath. It stays unexported because callers must not supply
// or retain an interaction bus.
func longRestOn(
	ctx context.Context, in *LongRestInput, surf *surface,
) (out *LongRestOutput, err error) {
	// The surface is torn down on every exit, including validation, load,
	// attach, and rule failures. When both the operation and teardown fail,
	// keep both reachable by errors.Is as Resolve does.
	defer func() {
		tearErr := surf.teardown(ctx)
		if tearErr == nil {
			return
		}

		out = nil
		if err != nil {
			err = errors.Join(err, tearErr)
			return
		}
		err = fmt.Errorf("resolution: teardown: %w", tearErr)
	}()

	if in == nil {
		return nil, ErrNilInput
	}
	// Clone at the record boundary. character.Load owns the rules but retains
	// references to a few immutable-on-load maps and slices; putting an owned
	// copy through the cast guarantees neither the rest nor its output aliases
	// the caller's record.
	one := Participant{Character: cloneCharacterData(in.Character)}
	if err := one.validate(); err != nil {
		return nil, err
	}

	participants, err := castWithOthers(one, in.Others)
	if err != nil {
		return nil, err
	}
	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants:   participants,
		Roller:         refusingRoller{},
		DropUnreadable: false,
		Game:           in.Game,
		Places:         in.Places,
		NotHandedIn:    in.NotHandedIn,
	})
	if err != nil {
		return nil, err
	}

	// The same truth door as every other resolution entry, with the honest
	// answer for this record-only operation: all affected holders, no world.
	ctx = installTruth(ctx, nil, cast, nil)

	ch, ok := cast.Character(one.ID())
	if !ok {
		return nil, fmt.Errorf("%w: %q attached but is not in the cast", ErrBadParticipant, one.ID())
	}

	// The long rest passing ([status.LongRest]) ends a rage, and the frenzy
	// that ends with it gives its level of exhaustion. Finishing the rest
	// ([status.LongRestFinished]) then takes a level of exhaustion, the
	// frenzy's included, and makes whole a maximum lowered until its holder
	// finishes a long rest. The sheet recovers last, after both, so "full"
	// hit points read the maximum the statuses left. ch.LongRest's own
	// ExitCombat finds no economy and writes nothing.
	var result *character.LongRestOutput
	//
	// A long rest is heard with no parts: no status gives to the rest's
	// hearers at a long rest (Song of Rest sings at a short one), so none
	// is asked of an encounter; a step that named them would be refused in
	// words ("names "hearers", who is not here"), never given to nobody.
	if err := restInOrder(ctx, cast, ch, nil, func() error {
		var err error
		result, err = ch.LongRest(ctx)
		return err
	}, status.LongRest, status.LongRestFinished); err != nil {
		return nil, fmt.Errorf("resolution: long rest %q: %w", one.ID(), err)
	}

	// Snapshot before the deferred teardown. Character.Cleanup is deliberately
	// never called: resolution owns registration teardown, and Cleanup would
	// erase conditions before this persistence snapshot.
	rested, err := ch.ToData()
	if err != nil {
		return nil, fmt.Errorf("resolution: long rest %q: %w", one.ID(), err)
	}

	_, breaks, err := cast.courier.concentrationRecord()
	if err != nil {
		return nil, err
	}
	ended, err := cast.courier.endedResults()
	if err != nil {
		return nil, err
	}
	out = &LongRestOutput{
		Character:           rested,
		Result:              *result,
		DirtyMonsters:       dirtyMonsters(cast),
		ConcentrationBreaks: breaks,
		Ended:               ended,
		Refused:             cast.courier.refusedSteps(),
		Unaffected:          cast.courier.unaffectedRecipients(),

		Given:                   cast.courier.untoldGivings(),
		StatusRoundCountChanges: NetRoundCounts(cast.counts...),
	}
	dirty, err := dirtyCharacters(cast)
	if err != nil {
		return nil, err
	}
	for _, sheet := range dirty {
		if sheet.ID != one.ID() {
			out.DirtyCharacters = append(out.DirtyCharacters, sheet)
		}
	}
	if out.DirtyPlaces, err = dirtyPlaces(cast); err != nil {
		return nil, err
	}
	if out.PlacesEnded, err = cast.courier.placesEnded(); err != nil {
		return nil, err
	}
	out.ReachDropped = cast.courier.reachDrops()
	witness(cast.courier, nil, out)
	return out, nil
}

// restInOrder is the one order both rests take (rpg-project#2048, #2064):
// the rester leaves the fight, then each of hearings is heard in turn
// (with parts, the parts of the happening a step may name), then recover
// recovers the sheet. Leaving first means each hearing reads the
// sheet a rest reads, with no turn: a grant heard at a rest has no turn to
// bank into and is refused and told, never banked into an economy the rest
// would then clear. ExitCombat ends and gives nothing itself, so nothing it
// does is a hearing's to see, and a rester out of a fight it finds no
// economy for and writes nothing. Each hearing carries what it caused
// before it returns. Recovering last means the sheet recovers over what
// the hearings left (a maximum made whole, a status ended).
//
// Errors: ExitCombat's, a hearing's, or recover's, as they come.
func restInOrder(
	ctx context.Context, cast *Participants, ch *character.Character, parts map[string][]string,
	recover func() error, hearings ...generic.Subject,
) error {
	if _, err := ch.ExitCombat(ctx, &character.ExitCombatInput{}); err != nil {
		return err
	}
	for _, hearing := range hearings {
		if err := hearAtEntry(ctx, cast, ch.GetID(), hearing, parts); err != nil {
			return err
		}
	}
	return recover()
}

// cloneCharacterData returns a deep-enough record copy for every mutable field
// on character.Data. The copy is the only record given to the live sheet, so
// shallow references retained by the root loader cannot reach the caller.
func cloneCharacterData(in *character.Data) *character.Data {
	if in == nil {
		return nil
	}

	out := *in
	// The level record is append-only and no rest writes to it, but the
	// clone owns every mutable field on the record it hands back rather
	// than every field some caller happens to write today.
	out.Levels = slices.Clone(in.Levels)
	out.Appearance = customization.CloneAppearance(in.Appearance)
	out.AbilityScores = maps.Clone(in.AbilityScores)
	if in.DeathSaveState != nil {
		state := *in.DeathSaveState
		out.DeathSaveState = &state
	}
	out.Skills = maps.Clone(in.Skills)
	out.SavingThrows = maps.Clone(in.SavingThrows)
	out.Languages = slices.Clone(in.Languages)
	out.ArmorProficiencies = slices.Clone(in.ArmorProficiencies)
	out.WeaponProficiencies = slices.Clone(in.WeaponProficiencies)
	out.ToolProficiencies = slices.Clone(in.ToolProficiencies)
	out.Inventory = cloneInventory(in.Inventory)
	out.EquipmentSlots = maps.Clone(in.EquipmentSlots)
	out.Resources = maps.Clone(in.Resources)
	out.KnownCantrips = slices.Clone(in.KnownCantrips)
	out.KnownSpells = slices.Clone(in.KnownSpells)
	out.Features = cloneRawMessages(in.Features)
	out.Statuses = status.CloneAll(in.Statuses)
	if in.ActionEconomy != nil {
		economy := *in.ActionEconomy
		economy.Granted = maps.Clone(in.ActionEconomy.Granted)
		out.ActionEconomy = &economy
	}

	return &out
}

func cloneRawMessages(in []json.RawMessage) []json.RawMessage {
	if in == nil {
		return nil
	}

	out := make([]json.RawMessage, len(in))
	for i := range in {
		out[i] = slices.Clone(in[i])
	}
	return out
}

// cloneInventory gives the copy its own rows: a new slice, and for every
// authored row a new item behind a new pointer, because an authored row holds a
// pointer to an item whose description and counts left are slices and maps.
// A slice copy alone would hand the copy and the original the same item. A
// rulebook row holds only values, and a nil list stays nil.
func cloneInventory(in []character.InventoryItemData) []character.InventoryItemData {
	if in == nil {
		return nil
	}

	out := make([]character.InventoryItemData, len(in))
	for i, row := range in {
		if row.Authored != nil {
			owned := row.Authored.Clone()
			row.Authored = &owned
		}
		out[i] = row
	}

	return out
}
