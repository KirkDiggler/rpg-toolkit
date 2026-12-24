// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// save_status.go is the save door on the statuses path (courier plan R8):
// the saver hears save (its ability), its statuses' Mode, Bonus and
// AutoFail join the test, the die is thrown, the saver hears rolled and an
// offer it takes (Resistance's die) joins, and the outcome is the settled
// test ([courier.throwTest]). The SavingThrowChain and the post-roll offer
// chain are not published on this path, and the save never poses: an offer
// goes to the door's chooser ([SaveInput.Chooser]).

// perCallShape marks the save as running on the call's path
// ([callOnStatuses]) until the legacy path is deleted at R13. A contest's
// save is this door too ([requestSave]).
func (m *saveMachine) perCallShape() {}

// statusStart is Start on the statuses path: the save's preflight, then the
// step that throws it.
//
// Errors: a pause the old path posed ([ErrBadFrozen]); a saver not in the
// cast ([ErrNoSaver]); no roller ([ErrNoRoller]); no d20 source
// ([ErrBadAction]).
func (m *saveMachine) statusStart(cast *Participants) (Step, error) {
	if m.resume != nil {
		return nil, fmt.Errorf("%w: a pause the old save posed does not resume on the statuses path", ErrBadFrozen)
	}
	if _, err := savingThrowModifier(cast, m.in.SaverID, m.in.Ability); err != nil {
		return nil, err
	}
	if m.in.Roller == nil {
		return nil, fmt.Errorf("%w: a saving throw rolls with no roller", ErrNoRoller)
	}
	if m.in.D20Source.Ref == nil {
		return nil, fmt.Errorf("%w: a saving throw needs its d20 source", ErrBadAction)
	}
	return Gather{
		name: "saving throw, heard",
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			return m.statusThrow(ctx, cast)
		},
	}, nil
}

// statusThrow throws the save through the courier ([courier.throwSave])
// and finishes with its outcome.
//
// Errors: throwSave's.
func (m *saveMachine) statusThrow(ctx context.Context, cast *Participants) (Step, error) {
	c := cast.courier
	src := m.in.D20Source
	src.SourceID = m.in.SaverID
	t, err := c.throwSave(ctx, &doorSave{
		Saver: m.in.SaverID, Ability: m.in.Ability, DC: m.in.DC, Source: src, Parts: m.statusParts(),
		Dice: m.in.Roller, Chooser: c.doorChooser(m.in.Chooser),
	})
	if err != nil {
		return nil, err
	}
	return Done{Outcome: SaveOutcome{Result: c.savingThrow(t)}}, nil
}

// statusParts names the save's participants: the saver, and whoever raised
// the save when the cause names one.
func (m *saveMachine) statusParts() map[string][]string {
	parts := map[string][]string{"saver": {m.in.SaverID}}
	if m.in.Cause.InstigatorID != "" {
		parts["instigator"] = []string{m.in.Cause.InstigatorID}
	}
	return parts
}

// savingThrow is a settled save test as the rules package's result: the
// face kept, the total and its calculation, the DC, success (no status
// failed it and the total met the DC), and the statuses that failed it.
func (c *courier) savingThrow(t *pendingTest) *saves.SavingThrowResult {
	result := savingThrowOf(t)
	if result == nil {
		return nil
	}
	result.Calculation = t.Die.Calc
	result.AutoFailed = c.autoFailed(t)
	return result
}
