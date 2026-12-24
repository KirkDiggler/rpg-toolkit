// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// save_status.go is the save door on the statuses path (courier plan R8):
// the saver hears save (its ability), its statuses' Mode, Bonus and
// AutoFail join the test, the die is thrown, the saver hears rolled and an
// offer it takes (Resistance's die) joins, and the outcome is the settled
// test ([courier.carryTest]). The SavingThrowChain and the post-roll offer
// chain are not published on this path. An offer goes to the door's chooser
// ([SaveInput.Chooser]); one it does not answer, or any with no chooser,
// pauses the save as [PauseStatusOffer] ([machineSaveStatus]), and the
// resume carries the frozen test on with the answer.

// machineSaveStatus is the save door on the statuses path frozen at a
// status's offer.
const machineSaveStatus = "save.status_offer"

// init registers the resumer, after pause.go's init makes the table.
func init() {
	resumers[machineSaveStatus] = resumeSaveStatus
}

// frozenSaveStatus is the save door stopped at an offer: what rebuilds the
// save (saver, ability, DC, cause, the die's source), the test where it
// stands, the turn's price of a yes, and the frozen courier.
type frozenSaveStatus struct {
	SaverID   string                 `json:"saver_id"`
	Ability   abilities.Ability      `json:"ability"`
	DC        int                    `json:"dc"`
	Cause     dnd5eEvents.SaveCause  `json:"cause"`
	D20Source dnd5eEvents.RollSource `json:"d20_source"`
	Open      *openTest              `json:"open"`
	Cost      *Cost                  `json:"cost,omitempty"`
	Courier   *frozenCourier         `json:"courier"`
}

// saveStatusResume is a save door taken up again at its pause: the frozen
// half and the answer.
type saveStatusResume struct {
	frozen frozenSaveStatus
	answer Answer
}

// resumeSaveStatus rebuilds a save door frozen at a status's offer.
//
// Errors: a state that cannot be read, or a frozen price that is not the
// pause's ([ErrBadFrozen]).
func resumeSaveStatus(h frozenHeader, in *ResumeInput) (Machine, error) {
	return saveStatusResumed(h, in.Pause.Cost, in.Answer, in.Roller, in.Chooser)
}

// saveStatusResumed is the save machine that carries h's frozen save on
// with answer, rolling with roller and asking chooser. cost is the price
// the pause stated, which must be the frozen one.
//
// Errors: a state that cannot be read, a header that is not a frozen save
// door's, a test that is not open, or a price that is not the pause's
// ([ErrBadFrozen]).
func saveStatusResumed(h frozenHeader, cost *Cost, answer Answer, roller dice.Roller, chooser StatusChooser) (Machine, error) {
	if h.Machine != machineSaveStatus || h.Kind != PauseStatusOffer {
		return nil, fmt.Errorf("%w: %q/%q is not a frozen save door", ErrBadFrozen, h.Machine, h.Kind)
	}
	var f frozenSaveStatus
	if err := decodeState(h, &f); err != nil {
		return nil, err
	}
	if f.SaverID == "" || f.Open == nil || f.Open.Test == nil || f.Courier == nil {
		return nil, fmt.Errorf("%w: invalid save continuation", ErrBadFrozen)
	}
	if err := samePrice(f.Cost, cost); err != nil {
		return nil, err
	}
	return &saveMachine{
		in: &SaveInput{
			SaverID: f.SaverID, Ability: f.Ability, DC: f.DC, Cause: f.Cause, D20Source: f.D20Source,
			Roller: roller, Chooser: chooser,
		},
		status: &saveStatusResume{frozen: f, answer: answer},
	}, nil
}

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
	if m.status != nil {
		return Gather{name: "saving throw, resumed", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			return m.statusResume(ctx, cast)
		}}, nil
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

// statusDoor is the save as the courier throws it: the saver, the die's
// source naming the saver, the door's chooser.
func (m *saveMachine) statusDoor() *doorSave {
	src := m.in.D20Source
	src.SourceID = m.in.SaverID
	return &doorSave{
		Saver: m.in.SaverID, Ability: m.in.Ability, DC: m.in.DC, Source: src, Parts: m.statusParts(),
		Dice: m.in.Roller, Chooser: m.in.Chooser,
	}
}

// statusThrow throws the save through the courier ([courier.carryTest]) and
// finishes with its outcome, or pauses at an offer ([saveMachine.statusPose]).
//
// Errors: the save's ([courier.saveTest], [courier.carryTest]).
func (m *saveMachine) statusThrow(ctx context.Context, cast *Participants) (Step, error) {
	c := cast.courier
	in := m.statusDoor()
	door, err := c.saveTest(in)
	if err != nil {
		return nil, err
	}
	open := newOpenTest(door)
	if err := c.carryTest(ctx, door, open, nil); err != nil {
		return m.statusPose(c, open, err)
	}
	c.recordSave(in, open.Test)
	return Done{Outcome: SaveOutcome{Result: c.savingThrow(open.Test)}}, nil
}

// statusResume carries the frozen save on with the answer (a yes paying the
// turn's price at the door first), and finishes or pauses again.
//
// Errors: the price's; the save's ([courier.saveTest],
// [courier.resumeTest]).
func (m *saveMachine) statusResume(ctx context.Context, cast *Participants) (Step, error) {
	f, answer := m.status.frozen, m.status.answer
	if answer.Taken() {
		if err := payAtTheDoor(ctx, f.Cost, cast); err != nil {
			return nil, err
		}
	}
	c := cast.courier
	in := m.statusDoor()
	door, err := c.saveTest(in)
	if err != nil {
		return nil, err
	}
	if err := c.resumeTest(ctx, door, f.Open, f.Courier, answer); err != nil {
		return m.statusPose(c, f.Open, err)
	}
	c.recordSave(in, f.Open.Test)
	return Done{Outcome: SaveOutcome{Result: c.savingThrow(f.Open.Test)}}, nil
}

// statusPose freezes the save at open when err is the courier stopping for
// an offer, and returns every other error as it is.
//
// Errors: err; a state that cannot be written ([ErrBadFrozen]).
func (m *saveMachine) statusPose(c *courier, open *openTest, err error) (Step, error) {
	var stop *courierPaused
	if !errors.As(err, &stop) {
		return nil, err
	}
	f, err := c.freeze(stop)
	if err != nil {
		return nil, err
	}
	frozen, err := writeFrozen(machineSaveStatus, PauseStatusOffer, frozenSaveStatus{
		SaverID: m.in.SaverID, Ability: m.in.Ability, DC: m.in.DC, Cause: m.in.Cause, D20Source: m.in.D20Source,
		Open: open, Cost: stop.cost, Courier: f,
	})
	if err != nil {
		return nil, err
	}
	ask := stop.ask
	if open.Test.Die != nil {
		ask.Total = open.Test.Die.Total
	}
	return Pause{Kind: PauseStatusOffer, Ask: ask, Cost: stop.cost, Frozen: frozen}, nil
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
