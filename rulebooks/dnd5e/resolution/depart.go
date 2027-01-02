// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// DepartedReason is the removal reason a departure writes: on each effect of
// another member's concentration that comes off the leaver, and on a hold
// that ends because the leaver was all it still held.
const DepartedReason = "departed"

// DepartInput is a character leaving a run, and the run's other sheets.
type DepartInput struct {
	// Character is the leaver's record, not a live sheet. It is cloned before
	// it is loaded.
	Character *character.Data

	// Others are the other sheets of the run, every one of them (R3): whoever
	// holds a concentration whose effect sits on the leaver must be here, so
	// the hold can be told, and everyone the leaver's own holds reach
	// ([status.ReachOf]). One left out and not named in NotHandedIn refuses
	// the departure with [ErrHolderNotHandedIn]. They are cloned before they
	// are loaded.
	Others []Participant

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

// DepartOutput is the leaver's record and every other sheet the departure
// changed.
type DepartOutput struct {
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

	// Character is the leaver's record after every held effect came off it.
	Character *character.Data

	// Ended are the effects that came off the leaver, each a condition removal
	// with reason [DepartedReason], that no break accounts for: an effect of a
	// hold that ended is in that break's Removed, once.
	Ended []encounter.ActivationResult

	// Refused is every held status's step a sheet refused during the
	// departure ([Output.Refused]), as [LongRestOutput.Refused]. Empty is
	// the ordinary case.
	Refused []RefusedStep

	// Given is every status a held status's step gave during the departure
	// (a status that gives another as the departure ends it), told as
	// [LongRestOutput.Given] tells a rest's: the leaver's sheet in
	// Character already holds it. Empty is the ordinary case.
	Given []ImposedEffect

	// Unaffected is every recipient a giving's condition left out, as
	// [Output.Unaffected]. Empty is the ordinary case.
	Unaffected []UnaffectedRecipient

	// ConcentrationBreaks are the holds the departure ended — the leaver's
	// own, and another's whose last target was the leaver — each with reason
	// [DepartedReason], the caster to tell, and every effect that came off
	// with it: the same record a Resolve or a ShortRest returns.
	// A hold that continues for other targets is not here; its caster is in
	// DirtyCharacters or DirtyMonsters.
	ConcentrationBreaks []encounter.ConcentrationBreak

	// DirtyCharacters and DirtyMonsters are the [DepartInput.Others] the
	// departure changed, and only those: a caster whose hold no longer names
	// the leaver or ended, and a target of the leaver's own holds.
	DirtyCharacters []*character.Data
	DirtyMonsters   []*monster.Data
}

// Depart settles what concentration ties a leaving character to the run.
//
// Every effect another member's concentration holds on the leaver comes off
// it, and the hold is told: a hold that still holds an effect on somebody
// else continues, naming only them; a hold whose every effect was on the
// leaver ends, with reason [DepartedReason]. Every hold the leaver holds ends
// too, with the same reason, and its effects come off every remaining target:
// the run settles what it put on its members, or a target's own departure
// would later refuse for a caster who is gone.
//
// The leaver's run ends first: [dnd5eEvents.RunEndTopic] is published for
// them, so an effect whose lifetime is end_on run_end comes off with its own
// authored reason and is reported in Ended. Apart from that, an effect on the
// leaver that no hold names is not touched.
//
// Returns [ErrNilInput]; [ErrBadParticipant] for a record that is not one
// sheet, a leaver also among the others, or a holder both handed in and
// named in NotHandedIn; or [ErrHolderNotHandedIn] (a
// [HolderNotHandedInError]) for a linked status on the leaver whose giver
// was not passed in, or a hold of the leaver's reaching a member or place
// not passed in — refused before anything changes. No runtime character or event bus crosses this data
// boundary.
func Depart(ctx context.Context, in *DepartInput) (*DepartOutput, error) {
	return departOn(ctx, in, newSurface(events.NewEventBus()))
}

// departOn is Depart with its transient surface supplied for lifecycle tests.
// It stays unexported so a caller cannot retain the operation's bus.
func departOn(
	ctx context.Context, in *DepartInput, surf *surface,
) (out *DepartOutput, err error) {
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
	one := Participant{Character: cloneCharacterData(in.Character)}
	participants, err := castWithOthers(one, in.Others)
	if err != nil {
		return nil, err
	}

	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants: participants, Roller: refusingRoller{}, Game: in.Game, Places: in.Places,
		NotHandedIn: in.NotHandedIn,
	})
	if err != nil {
		return nil, err
	}

	ctx = installTruth(ctx, nil, cast, nil)

	leaver, ok := cast.Character(one.ID())
	if !ok {
		return nil, fmt.Errorf("%w: %q attached but is not in the cast", ErrBadParticipant, one.ID())
	}

	// The leaver's run ends first, so a status whose lifetime is the run
	// comes off for its own reason before the holds are released.
	if err := hearAtEntry(ctx, cast, one.ID(), status.RunEnd, nil); err != nil {
		return nil, err
	}
	if err := releaseStatuses(ctx, cast, one.ID()); err != nil { // depart_status.go
		return nil, err
	}

	left, err := leaver.ToData()
	if err != nil {
		return nil, fmt.Errorf("resolution: depart %q: %w", one.ID(), err)
	}
	_, breaks, err := cast.courier.concentrationRecord()
	if err != nil {
		return nil, err
	}
	ended, err := cast.courier.endedResults()
	if err != nil {
		return nil, err
	}

	out = &DepartOutput{
		Character: left, ConcentrationBreaks: breaks,
		Ended:      ended,
		Refused:    cast.courier.refusedSteps(),
		Given:      cast.courier.untoldGivings(),
		Unaffected: cast.courier.unaffectedRecipients(),
	}
	dirty, err := dirtyCharacters(cast)
	if err != nil {
		return nil, err
	}
	for _, record := range dirty {
		if record.ID != one.ID() {
			out.DirtyCharacters = append(out.DirtyCharacters, record)
		}
	}
	out.DirtyMonsters = dirtyMonsters(cast)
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

// castWithOthers validates and clones the cast an entry with others loads:
// the one acting first, then each other.
func castWithOthers(one Participant, others []Participant) ([]Participant, error) {
	if err := one.validate(); err != nil {
		return nil, err
	}
	participants := []Participant{one}
	for _, other := range others {
		if err := other.validate(); err != nil {
			return nil, err
		}
		if other.ID() == one.ID() {
			return nil, fmt.Errorf("%w: %q is also among the others", ErrBadParticipant, one.ID())
		}
		if other.Character != nil {
			other = Participant{Character: cloneCharacterData(other.Character)}
		} else {
			clone, err := cloneMonsterData(other.Monster)
			if err != nil {
				return nil, err
			}
			other = Participant{Monster: clone}
		}
		participants = append(participants, other)
	}
	return participants, nil
}

// cloneMonsterData is an owned copy of a monster record, through its own
// persisted form.
func cloneMonsterData(in *monster.Data) (*monster.Data, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, fmt.Errorf("%w: monster %q: %w", ErrBadParticipant, in.ID, err)
	}
	out := &monster.Data{}
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, fmt.Errorf("%w: monster %q: %w", ErrBadParticipant, in.ID, err)
	}
	return out, nil
}
