// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_save.go throws the saving throws a held status asks
// ([status.AskSave]) so that they pause as a door's do. The save in
// progress is held on the frame of the hearing carrying the step, so a
// pause inside it (an offer on the saver's roll no chooser answers: the
// attacker's Resistance on Wrath of the Storm's save) freezes with the
// frame and the resume carries it on to its result. Legacy offered and
// paused on a reaction's save the same way (a retaliation's contest).

// statusSave is one AskSave step being carried: the step, as the status
// that asked made it; the savers who have still to save; and the saver
// whose test is open, with the test where it stands. Open is nil between
// savers, and while the result of a settled save is fired back.
type statusSave struct {
	Step   sourced
	Savers []string
	Saver  string
	Open   *openTest
}

// frozenStatusSave is a [statusSave] as data.
type frozenStatusSave struct {
	Step   sourcedData `json:"step"`
	Savers []string    `json:"savers,omitempty"`
	Saver  string      `json:"saver,omitempty"`
	Open   *openTest   `json:"open,omitempty"`
}

// freezeSave writes ss down.
//
// Errors: a step the status package cannot write ([ErrBadFrozen]).
func freezeSave(ss *statusSave) (*frozenStatusSave, error) {
	step, err := encodeSourced([]sourced{ss.Step})
	if err != nil {
		return nil, err
	}
	return &frozenStatusSave{Step: step[0], Savers: ss.Savers, Saver: ss.Saver, Open: ss.Open}, nil
}

// thawSave is what [freezeSave] wrote, read back.
//
// Errors: a step this build cannot read, or one that asks no save
// ([ErrBadFrozen]).
func thawSave(f *frozenStatusSave) (*statusSave, error) {
	steps, err := decodeSourced([]sourcedData{f.Step})
	if err != nil {
		return nil, err
	}
	if _, ok := steps[0].Do.(status.AskSave); !ok {
		return nil, fmt.Errorf("%w: a frozen save whose step is %s", ErrBadFrozen, status.SayDo(steps[0].Do))
	}
	if (f.Open == nil) != (f.Saver == "") {
		return nil, fmt.Errorf("%w: a frozen save with a test and no saver, or a saver and no test", ErrBadFrozen)
	}
	return &statusSave{Step: steps[0], Savers: f.Savers, Saver: f.Saver, Open: f.Open}, nil
}

// carrySave carries frame's save on: each saver left throws in turn
// ([courier.carryTest], unsealed: the hearing it stands in decides), and
// each settled save is recorded and fired back ([courier.firedSave]).
// When no saver is left the frame holds no save. A pause leaves the save
// on the frame where it stands.
//
// Errors: [ErrStepLimit]; [courier.saveTest]'s; [courier.carryTest]'s, a
// pause included; [courier.firedSave]'s.
func (c *courier) carrySave(ctx context.Context, frame *courierFrame) error {
	ss := frame.Save
	for {
		if ss.Open == nil {
			if len(ss.Savers) == 0 {
				frame.Save = nil
				return nil
			}
			saver := ss.Savers[0]
			ss.Savers = ss.Savers[1:]
			if err := c.spend(ss.Step, frame.Event); err != nil {
				return err
			}
			door, err := c.statusSaveDoor(ctx, ss.Step, saver, frame.Event.Parts)
			if err != nil {
				return err
			}
			ss.Saver, ss.Open = saver, newOpenTest(door)
			if err := c.carryTest(ctx, door, ss.Open, nil); err != nil {
				return err
			}
		}
		if err := c.firedSave(ctx, frame); err != nil {
			return err
		}
	}
}

// resumeSave takes frame's save up again at a resume, with joined, what
// the hearing above it gathered: a save whose test is open takes it into
// the test at its stage and carries it on to settled, as a door's test
// resumes ([courier.resumeTest]); a save between savers (its result was
// being fired back) adds it to the frame's answers. Then the save is
// carried on ([courier.carrySave]).
//
// Errors: [courier.saveTest]'s; [courier.carryTest]'s, a new pause
// included; [courier.carrySave]'s.
func (c *courier) resumeSave(ctx context.Context, frame *courierFrame, joined []sourced) error {
	ss := frame.Save
	if ss.Open == nil {
		frame.Joined = append(frame.Joined, joined...)
		return c.carrySave(ctx, frame)
	}
	door, err := c.statusSaveDoor(ctx, ss.Step, ss.Saver, frame.Event.Parts)
	if err != nil {
		return err
	}
	if joined == nil {
		joined = []sourced{}
	}
	if err := c.carryTest(ctx, door, ss.Open, joined); err != nil {
		return err
	}
	if err := c.firedSave(ctx, frame); err != nil {
		return err
	}
	return c.carrySave(ctx, frame)
}

// firedSave records frame's settled save ([courier.recordSave]) and fires
// its result back at the status that asked, with the saver as the part
// "saver"; what that answers joins the frame. The save is closed before it
// is fired, so a pause in what the result does leaves it between savers.
//
// Errors: [courier.saveTest]'s; whatever the firing returns.
func (c *courier) firedSave(ctx context.Context, frame *courierFrame) error {
	ss := frame.Save
	in, err := c.statusSaveInput(ss.Step, ss.Saver, frame.Event.Parts)
	if err != nil {
		return err
	}
	t := ss.Open.Test
	c.recordSave(in, t)
	ss.Saver, ss.Open = "", nil
	parts := maps.Clone(frame.Event.Parts)
	if parts == nil {
		parts = map[string][]string{}
	}
	parts["saver"] = []string{in.Saver}
	step, _ := ss.Step.Do.(status.AskSave)
	back, err := c.fireBack(ctx, ss.Step.source(), generic.Event{Subject: status.SaveResult, Facts: generic.Facts{
		status.FacetSave: pick(t.passed(), status.Passed, status.Failed), status.FacetFor: step.For,
	}}, parts)
	if err != nil {
		return err
	}
	frame.Joined = append(frame.Joined, back...)
	return nil
}

// statusSaveDoor is the d20 test saver throws for the AskSave s carries
// ([courier.saveTest]).
//
// Errors: [courier.statusSaveInput]'s; [courier.saveTest]'s.
func (c *courier) statusSaveDoor(ctx context.Context, s sourced, saver string, parts map[string][]string) (*doorTest, error) {
	in, err := c.statusSaveInput(s, saver, parts)
	if err != nil {
		return nil, err
	}
	return c.saveTest(ctx, in)
}

// statusSaveInput is the saving throw saver makes for the AskSave s
// carries: its ability and DC, the die named by the status that asked,
// its source whoever made the place when a place asked it or gave the
// status that did ([courier.madeBy]), otherwise whoever gave the status
// that asked, or its holder when nobody gave it ([courier.sourceOf]). A
// status the saver holds that nobody gave names the saver herself.
//
// Errors: a step that asks no save, or an ability the rulebook does not
// have ([ErrBadStep]).
func (c *courier) statusSaveInput(s sourced, saver string, parts map[string][]string) (*doorSave, error) {
	step, ok := s.Do.(status.AskSave)
	if !ok {
		return nil, fmt.Errorf("%w: %s's %s carries %s as a save", ErrBadStep, s.Holder, s.Status, status.SayDo(s.Do))
	}
	ability, err := abilities.GetByID(string(step.Ability))
	if err != nil {
		return nil, fmt.Errorf("%w: %s's %s asks a save of %q: %w", ErrBadStep, s.Holder, s.Status, step.Ability, err)
	}
	by := s.source()
	source := c.sourceOf(by)
	if maker, ok := c.madeBy(by); ok {
		source = maker
	}
	return &doorSave{
		Saver: saver, Ability: ability, DC: step.DC, Parts: parts, By: &by,
		Source: dnd5eEvents.RollSource{Ref: status.RefOf(s.Status), Name: c.titleOf(by), SourceID: source, Origin: c.recordedOrigin(by)},
	}, nil
}
