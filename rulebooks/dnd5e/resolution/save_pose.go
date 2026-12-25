// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// frozenSave is a saving throw stopped after its d20, in enough detail to
// finish it and in no more detail than that — the save sibling of
// [frozenCheck]. THE FOLD IS STORED RATHER THAN RECOMPUTED, for
// [frozenPostRoll]'s reason.
type frozenSave struct {
	SaverID string            `json:"saver_id"`
	Ability abilities.Ability `json:"ability"`
	DC      int               `json:"dc"`
	Roll    int               `json:"roll"`
	Total   int               `json:"total"`
	IsNat1  bool              `json:"is_nat1"`
	IsNat20 bool              `json:"is_nat20"`

	BonusSources []dnd5eEvents.SaveBonusSource `json:"bonus_sources"`

	// Calculation is the settled pre-offer arithmetic — [saves.MakeSavingThrow]
	// already builds it sourced, unlike a check, so it is stored verbatim
	// rather than rebuilt. It is also where advantage and disadvantage are
	// frozen: the d20 component's keep record names the rules that met over
	// it, so no parallel source list sits beside it here (rpg-project#462 R1).
	Calculation *dnd5eEvents.RollCalculation `json:"calculation"`

	// Offer is what was put on the table.
	Offer dnd5eEvents.Offer `json:"offer"`
}

// saveResume is a frozen save plus the answer it came back with.
type saveResume struct {
	frozen frozenSave
	answer Answer
}

// newSaveResumedFromJSON builds the machine that finishes a saving throw
// somebody answered, from the whole header [poseContest] embedded. Unexported:
// a bare save is never resolved on its own ([requestSave] is the only caller
// of [NewSave]), so resuming one is a concern internal to [contestMachine]'s
// own resume, not a public entry.
//
// It starts where the pause was: apply the answer, then hand back the same
// [SaveOutcome] a finished [NewSave] would. Nothing is re-rolled and nothing
// is re-folded.
//
// # It fails closed on a frozen blob it cannot trust
//
// Before the world is loaded and before anything is charged: the header (a
// stale version is [ErrStalePause]; a machine or kind that is not a save's is
// [ErrBadFrozen]), a d20 in range, and a calculation that validates and agrees
// with the stored total.
func newSaveResumedFromJSON(
	raw json.RawMessage, answer Answer, roller dice.Roller, cost *Cost, chooser StatusChooser,
) (Machine, error) {
	h, err := readFrozen(raw)
	if err != nil {
		return nil, err
	}
	if h.Machine == machineSaveStatus {
		return saveStatusResumed(h, cost, answer, roller, chooser)
	}
	if h.Machine != machineSave || h.Kind != PauseSaveRoll {
		return nil, fmt.Errorf("%w: %q/%q is not a frozen save", ErrBadFrozen, h.Machine, h.Kind)
	}
	var frozen frozenSave
	if err := decodeState(h, &frozen); err != nil {
		return nil, err
	}
	if frozen.Roll < 1 || frozen.Roll > 20 {
		return nil, fmt.Errorf("%w: a d20 does not read %d", ErrBadFrozen, frozen.Roll)
	}
	if err := dnd5eEvents.ValidateRollCalculation(frozen.Calculation); err != nil {
		return nil, fmt.Errorf("%w: calculation: %v", ErrBadFrozen, err)
	}
	if frozen.Calculation.Total != frozen.Total {
		return nil, fmt.Errorf("%w: total does not match the frozen calculation", ErrBadFrozen)
	}
	if frozen.Offer.Audience != frozen.SaverID {
		return nil, fmt.Errorf("%w: the offer names %q on %q's roll",
			ErrNotOffered, frozen.Offer.Audience, frozen.SaverID)
	}
	if answer.Taken() && roller == nil {
		return nil, fmt.Errorf("%w: a resumed save rolls with no roller", ErrNoRoller)
	}

	return &saveMachine{
		in:     &SaveInput{SaverID: frozen.SaverID, Ability: frozen.Ability, DC: frozen.DC, Roller: roller},
		resume: &saveResume{frozen: frozen, answer: answer},
	}, nil
}
