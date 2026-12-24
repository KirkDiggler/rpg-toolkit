// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// test_status.go throws a door's own d20 test on the statuses path (courier
// plan R8, section G): the save door's, the check door's, and through the
// save door a contest's. The roller hears its test (save or check) and what
// it answers joins before the die; the die is thrown through the one d20
// roller with the statuses that granted and imposed named; the roller hears
// rolled, and what it answers (an offer taken: Resistance's die, Guidance's,
// Bardic Inspiration's) joins after the die; then the test settles. No
// chain is published on this path.
//
// The hearings cannot pause: an offer is put to the door's chooser, which
// takes it unless the caller gave one that answers otherwise, and an offer
// no chooser answers is [ErrStepNotHere].

// doorTest is one d20 test a door throws on the statuses path.
//
// Kind is status.RollSave or RollCheck; Roller who throws it; Event the save
// or check event its roller hears; Against its DC. Source names the die (the
// door's cause) and Modifier is what the roller's sheet adds. Granted and
// Imposed are the door's own advantage and disadvantage sources (the
// caller's), which cancel with the statuses' like any other. Parts names
// the test's participants for the statuses' steps. Dice is the door's
// roller and Chooser its chooser; nil takes every offer.
type doorTest struct {
	Kind     generic.Value
	Roller   string
	Event    generic.Event
	Against  int
	Source   dnd5eEvents.RollSource
	Modifier int
	Granted  []dnd5eEvents.RollSource
	Imposed  []dnd5eEvents.RollSource
	Parts    map[string][]string
	Dice     dice.Roller
	Chooser  StatusChooser
}

// throwTest throws in for the door, on c, and hands back the settled test.
// The courier's roller and chooser are the door's for the throw and are
// put back after it, so a door nested in another (a contest's save inside
// a strike's rider) leaves the outer door's alone.
//
// Errors: the hearings' ([ErrStepNotHere] for an offer no chooser answers,
// [ErrStatusCannotAnswer], [ErrStepLimit]); [ErrAnswerOutOfPlace]; the
// roller's.
func (c *courier) throwTest(ctx context.Context, in *doorTest) (*pendingTest, error) {
	roller, chooser := c.roller, c.chooser
	defer func() { c.roller, c.chooser = roller, chooser }()
	c.roller = in.Dice
	switch {
	case in.Chooser != nil:
		c.chooser = in.Chooser
	case c.chooser == nil:
		c.chooser = takeEveryOffer{}
	}

	t := newPendingTest(in.Kind, in.Roller, in.Against)
	t.GrantedBy = append(t.GrantedBy, in.Granted...)
	t.ImposedBy = append(t.ImposedBy, in.Imposed...)
	before, err := c.sealedHear(ctx, courierEvent{Holder: in.Roller, Event: in.Event, Parts: in.Parts})
	if err != nil {
		return nil, err
	}
	if err := t.join(before.Answers, phaseBeforeDie); err != nil {
		return nil, err
	}
	if err := c.rollTest(ctx, t, in.Source, in.Modifier); err != nil {
		return nil, err
	}
	rolled, err := statusRolledEvent(in.Kind, in.Event, t.Die.Face)
	if err != nil {
		return nil, err
	}
	after, err := c.sealedHear(ctx, courierEvent{Holder: in.Roller, Event: rolled, Parts: in.Parts})
	if err != nil {
		return nil, err
	}
	if err := t.join(after.Answers, phaseAfterDie); err != nil {
		return nil, err
	}
	if err := c.settleTest(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

// autoFailed is the statuses that failed t whatever it rolled, as roll
// sources.
func (c *courier) autoFailed(t *pendingTest) []dnd5eEvents.RollSource {
	if len(t.AutoFail) == 0 {
		return nil
	}
	return c.rollSources(t.AutoFail)
}
