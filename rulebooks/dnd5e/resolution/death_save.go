// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// DeathSaveInput is the persisted character and authoritative d20 for one
// explicit tabletop death saving throw.
type DeathSaveInput struct {
	// Others supplies the remaining affected holders for linked effects. Empty
	// is valid only when the character's current application graph is local.
	Others []Participant
	// Character is a record, never a live sheet. DeathSave clones it before
	// strict loading so neither the rule nor its snapshot can alias the caller.
	Character *character.Data

	// Roller is required: it throws the d20 and every die a held status
	// adds or takes away. No default randomness is substituted for missing
	// session wiring.
	Roller dice.Roller

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game
	// NotHandedIn are holders the host affirms it cannot hand in
	// ([Input.NotHandedIn]): the same behaviour, told in ReachDropped.
	NotHandedIn []HolderNotHandedIn

	// Live is the encounter the roll is made in, lent, as [CheckInput.Live].
	Live LiveWorld
}

// DeathSaveOutput contains the changed record and the root rulebook's complete
// typed result.
type DeathSaveOutput struct {
	// DirtyCharacters excludes Character; DirtyMonsters carries changed peer sheets.
	DirtyCharacters []*character.Data
	DirtyMonsters   []*monster.Data
	// Character is an independently owned persistence snapshot taken after the
	// accepted save and before registration teardown.
	Character *character.Data

	// Result is character.MakeDeathSave's answer by value. Its outcome and
	// continuation are provider vocabulary, never reclassified here.
	Result character.MakeDeathSaveOutput

	// ReachDropped is every reach let go of because a holder (or a giver)
	// was named in NotHandedIn ([Output.ReachDropped]).
	ReachDropped []ReachDrop

	// Refused is every held status's step refused in this save, as
	// [CheckOutput.Refused] tells it: a bystander's (one of Others) that
	// cannot answer the save's other_rolled, in a call that installs no
	// world. Empty is the ordinary case.
	Refused []RefusedStep
}

// DeathSave strictly clones, loads, attaches, executes, snapshots, and tears
// down the character and every affected linked holder. It installs no encounter
// world: the caller supplies the affected sheets and d20, and a future effect
// that needs a world must add that fact to the input
// rather than receiving an invented empty room.
func DeathSave(ctx context.Context, in *DeathSaveInput) (*DeathSaveOutput, error) {
	return deathSaveOn(ctx, in, newSurface(events.NewEventBus()))
}

// deathSaveOn is DeathSave with its transient surface supplied for lifecycle
// tests. It stays unexported so a caller cannot retain the operation's bus.
func deathSaveOn(
	ctx context.Context, in *DeathSaveInput, surf *surface,
) (out *DeathSaveOutput, err error) {
	// Own teardown from the first instruction. Validation, strict loading,
	// partial attachment, provider refusal, and success all leave by this path;
	// errors.Join keeps operation and teardown failures independently reachable.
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
	if in.Roller == nil {
		return nil, fmt.Errorf("%w: a death save rolls a d20", ErrNoRoller)
	}

	one := Participant{Character: cloneCharacterData(in.Character)}
	if err := one.validate(); err != nil {
		return nil, err
	}

	participants, err := castWithOthers(one, in.Others)
	if err != nil {
		return nil, err
	}
	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants: participants,
		Roller:       refusingRoller{},
		// The zero value is deliberately strict. This operation writes the
		// sheet back, so dropping an unreadable effect would persist deletion.
		Game:        in.Game,
		NotHandedIn: in.NotHandedIn,
	})
	if err != nil {
		return nil, err
	}

	// The shared truth door, with the honest world answer for this record-only
	// operation: no encounter exists, while the attached cast does.
	ctx = installTruth(ctx, nil, cast, lentOrNone(in.Live))

	ch, ok := cast.Character(one.ID())
	if !ok {
		return nil, fmt.Errorf("%w: %q attached but is not in the cast", ErrBadParticipant, one.ID())
	}

	// Eligibility is the root's, and it is asked before any die: a
	// creature not dying, or with its death save spent, is handed an empty
	// throw, which the root refuses with its own sentence before reading it.
	thrown := &dnd5eEvents.RollCalculation{}
	if deathSaveDue(ch) {
		thrown, err = throwDeathSave(ctx, cast.courier, one.ID(), in.Roller)
		if err != nil {
			return nil, fmt.Errorf("resolution: death save for %q: %w", one.ID(), err)
		}
	}
	result, err := ch.MakeDeathSave(ctx, &character.MakeDeathSaveInput{Thrown: thrown})
	if err != nil {
		return nil, fmt.Errorf("resolution: death save for %q: %w", one.ID(), err)
	}

	// The statuses are written back first ([dirtyCharacters]): a hold the
	// save let go is the dying sheet's change too, and a snapshot taken
	// before it would save the hold as still standing.
	dirty, err := dirtyCharacters(cast)
	if err != nil {
		return nil, err
	}
	// Snapshot before deferred teardown. Cleanup is never called: registration
	// ownership belongs to the surface.
	changed, err := ch.ToData()
	if err != nil {
		return nil, fmt.Errorf("resolution: death save for %q: %w", one.ID(), err)
	}

	out = &DeathSaveOutput{Character: changed, Result: *result, DirtyMonsters: dirtyMonsters(cast),
		ReachDropped: cast.courier.reachDrops(), Refused: cast.courier.refusedSteps()}
	for _, sheet := range dirty {
		if sheet.ID != one.ID() {
			out.DirtyCharacters = append(out.DirtyCharacters, sheet)
		}
	}
	return out, nil
}

// deathSaveDC is the death save's fixed DC. The rule that reads it (natural
// 1 and 20 off the die, the total against 10 for the faces between) lives
// in the root's saves package; this number only sets the test's Against.
const deathSaveDC = 10

// throwDeathSave throws the dying creature's death save through the
// courier's save hearing ([courier.throwTest]): one d20 named by the death
// save action with the dying creature as its SourceID, no sheet modifier,
// DC 10, the saver hearing [status.Save] (so Bless adds its die and Bane
// takes its away). The save says seen no: no creature but the dying one is
// behind it ([courier.saverSees]'s rule for a self-sourced save). It says
// it rolls no ability ([status.NoAbility]): a death save is tied to no
// ability score in the 2014 rules, so a status reading the save's ability
// (dodging's Dexterity) is refused by it rather than left depending on a
// missing fact. Nothing can pause here: an offer no chooser answers is
// passed over. It hands back the settled calculation for
// [character.MakeDeathSaveInput.Thrown].
//
// Errors: the hearing's ([courier.carryTest]).
func throwDeathSave(ctx context.Context, c *courier, dyingID string, roller dice.Roller) (*dnd5eEvents.RollCalculation, error) {
	source := dnd5eEvents.RollSource{Ref: refs.Actions.DeathSave(), Name: "Death Save", SourceID: dyingID}
	t, err := c.throwTest(ctx, &doorTest{
		Kind: status.RollSave, Roller: dyingID, Against: deathSaveDC, Source: source,
		Event: generic.Event{Subject: status.Save, Facts: generic.Facts{status.FacetAbility: status.NoAbility, status.FacetSeen: status.No}, Numbers: statusHolderNumbers(c.cast, dyingID)},
		Parts: map[string][]string{"saver": {dyingID}}, Dice: roller,
	})
	if err != nil {
		return nil, err
	}
	return t.Die.Calc, nil
}

// deathSaveDue says whether the root would take a death save from ch now:
// dying, with the save's turn grant still to pay. Anything else is refused
// by the root ([character.Character.MakeDeathSave]) before a die is thrown.
func deathSaveDue(ch *character.Character) bool {
	if ch.LifeState() != combat.LifeStateDying {
		return false
	}
	cost, err := character.CostOfDeathSave(ch)
	return err == nil && combat.CanPay(ch, cost)
}
