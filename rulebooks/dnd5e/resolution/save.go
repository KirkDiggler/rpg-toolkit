// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// SaveInput describes one saving throw.
//
// Note what is absent: the modifier. The saver's own bonus is read off the
// sheet resolution loaded, because asking a caller for it would mean the caller
// had to load the participant too — and then "everything at the seam is data"
// would be true of the signature and false of the usage.
//
// ADVANTAGE IS NOT AN INPUT HERE. This struct used to carry
// HasAdvantage/HasDisadvantage for advantage "the caller already knows about"
// — a pair of booleans nothing ever set true, and which could name neither the
// rule nor the entity a keep record requires (rpg-project#462 R7). Every
// source now arrives on the SavingThrowChain, where Dodging, Raging and the
// rest already come from.
type SaveInput struct {
	// SaverID names the participant making the save.
	SaverID string

	// Ability is the ability score being tested.
	Ability abilities.Ability

	// DC is what the total must reach.
	DC int

	// Cause is what provoked the save, and is what effect predicates read to
	// decide whether they apply.
	Cause dnd5eEvents.SaveCause

	// D20Source is the canonical rule or content source that caused this save.
	D20Source dnd5eEvents.RollSource

	// Roller rolls the save. It is required; resolution never substitutes hidden randomness.
	Roller dice.Roller

	// Chooser answers a status's offer made during this save on the statuses
	// path (Resistance's die). An offer it does not answer, or any when it is
	// nil, pauses the save ([PauseStatusOffer]); the host says who chooses.
	Chooser StatusChooser
}

// SaveOutcome is what a saving throw produces.
type SaveOutcome struct {
	// Result is the roll, its total, whether it beat the DC — and the record of
	// *which* effects granted advantage, imposed disadvantage, or added a
	// bonus, in its source lists. Kept per-source because a total alone can say
	// "there was advantage" but not "Raging granted it", and the difference is
	// the whole point of a bus.
	//
	// This used to travel alongside a second field, Folded, carrying the chain
	// event resolution folded itself before rolling bus-free. The fold lives
	// inside [saves.MakeSavingThrow] now — see [NewSave] — and the result's
	// source lists are that fold's own record, so a second copy of it would be
	// the dual representation this repo's rules name as a defect.
	Result *saves.SavingThrowResult
}

func (SaveOutcome) isOutcome() {}

// NewSave returns the machine for a saving throw: one Gather, then Done.
//
// This is the smallest interaction that genuinely folds a chain, which is why
// it was the first. Custody of the fold has moved once since: this machine
// used to fold the SavingThrowChain itself and then roll through the rules
// package bus-free. rpg-toolkit#1382 removed the bus-free entry — for a real
// character nobody can prove no condition applies, so a save that skips the
// chain must not be expressible — which made "fold here, roll there" a
// double-fold waiting to happen. So the Gather now hands resolution's bus to
// [saves.MakeSavingThrow] and the chain folds exactly once, inside the rules
// entry that owns the arithmetic. The machine still never touches the bus
// (R6): the closure receives it from the driver, the same way every Gather
// does. The precedent is the damage chain's slice-1 shape — hand the lawful
// bus to the rules entry that requires one (see "The bus-effect tally" in this
// package's doc).
func NewSave(in *SaveInput) Machine {
	return &saveMachine{in: in}
}

type saveMachine struct {
	in *SaveInput

	// resume is the answer to a pose this machine already made, or nil for a
	// fresh save. See [NewSaveResumed].
	resume *saveResume

	// status is the answer to a pause this save made on the statuses path,
	// or nil ([machineSaveStatus]).
	status *saveStatusResume
}

func describeRollContributions(
	cast *Participants, memberID string, kind dnd5eEvents.RollKind,
) ([]dnd5eEvents.DiceContribution, error) {
	var owner dnd5eEvents.RollConditionOwner
	if character, ok := cast.Character(memberID); ok {
		owner = character
	} else if monster, ok := cast.Monster(memberID); ok {
		owner = monster
	} else {
		return nil, fmt.Errorf("%w: %q", ErrNoSaver, memberID)
	}
	output, err := owner.DescribeRollContributions(&dnd5eEvents.DescribeRollContributionsInput{Kind: kind})
	if err != nil {
		return nil, err
	}
	if output == nil {
		return nil, fmt.Errorf("%w: %q returned no contribution description", ErrBadStep, memberID)
	}
	return append([]dnd5eEvents.DiceContribution(nil), output.Contributions...), nil
}

// Start reads the saver's own modifier off its sheet, then asks resolution to
// run the saving throw on its bus.
//
// A RESUMED machine takes a different first step: the d20 has already been
// rolled and the offer chain already folded, so re-rolling would throw away
// the number the saver was asked about and re-folding would be a second fold
// with side effects — [strikeMachine.Start]'s own reason.
func (m *saveMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	if m.in == nil {
		return nil, ErrNilInput
	}
	return m.statusStart(cast)
}
