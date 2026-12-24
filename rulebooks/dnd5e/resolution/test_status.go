// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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
// The hearings cannot pause: an offer is put to the door's chooser
// ([courier.doorChooser]: the caller's, else one that takes it), and an
// offer no chooser answers is [ErrStepNotHere]. Every save thrown, a door's
// or a status's ([courier.save]), is recorded in one place
// ([courier.throwSave]).

// doorTest is one d20 test a door throws on the statuses path.
//
// Kind is status.RollSave or RollCheck; Roller who throws it; Event the save
// or check event its roller hears; Against its DC. Source names the die (the
// door's cause) and Modifier is what the roller's sheet adds, named on the
// calculation by ModifierSource (the source the legacy path gives it). Granted and
// Imposed are the door's own advantage and disadvantage sources (the
// caller's), which cancel with the statuses' like any other. Parts names
// the test's participants for the statuses' steps. Dice is the door's
// roller and Chooser its chooser; nil keeps the courier's own.
type doorTest struct {
	Kind     generic.Value
	Roller   string
	Event    generic.Event
	Against  int
	Source   dnd5eEvents.RollSource
	Modifier int
	// ModifierSource names Modifier on the calculation.
	ModifierSource dnd5eEvents.RollSource
	Granted        []dnd5eEvents.RollSource
	Imposed        []dnd5eEvents.RollSource
	Parts          map[string][]string
	Dice           dice.Roller
	Chooser        StatusChooser
}

// throwTest throws in on c and hands back the settled test. The door's
// roller and chooser, when given, are the courier's for the throw and the
// courier's own are put back after it, so a door nested in another (a
// contest's save inside a cast) leaves the outer door's alone.
//
// Errors: the hearings' ([ErrStepNotHere] for an offer no chooser answers,
// [ErrStatusCannotAnswer], [ErrStepLimit]); [ErrAnswerOutOfPlace]; the
// roller's.
func (c *courier) throwTest(ctx context.Context, in *doorTest) (*pendingTest, error) {
	roller, chooser := c.roller, c.chooser
	defer func() { c.roller, c.chooser = roller, chooser }()
	if in.Dice != nil {
		c.roller = in.Dice
	}
	if in.Chooser != nil {
		c.chooser = in.Chooser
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
	if err := c.rollTest(ctx, t, in.Source, in.ModifierSource, in.Modifier); err != nil {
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

// doorChooser is the chooser a door throws with: the one its caller gave;
// otherwise, when the courier has none, one that takes every offer it can
// pay, so a door's own offers default to yes.
func (c *courier) doorChooser(given StatusChooser) StatusChooser {
	if given == nil && c.chooser == nil {
		return takeEveryOffer{}
	}
	return given
}

// doorSave is one saving throw on the statuses path: who saves, with which
// ability, against what, the source that names its die, and the status that
// asked for it (By), or nil for a door's own save. Dice and Chooser are
// [doorTest]'s.
type doorSave struct {
	Saver   string
	Ability abilities.Ability
	DC      int
	Source  dnd5eEvents.RollSource
	Parts   map[string][]string
	By      *heldSource
	Dice    dice.Roller
	Chooser StatusChooser
}

// throwSave throws a saving throw ([courier.throwTest]) and records it, the
// one place every save the courier throws is recorded: on the courier's
// saves ([courier.lastSave]), and, when a status asked for it, told on the
// interaction's Saved. A door's own save is told on its door's outcome
// ([SaveOutcome]), so it is not told twice.
//
// Errors: the saver's sheet ([ErrNoSaver]); the event's; throwTest's.
func (c *courier) throwSave(ctx context.Context, in *doorSave) (*pendingTest, error) {
	modifier, err := savingThrowModifier(c.cast, in.Saver, in.Ability)
	if err != nil {
		return nil, err
	}
	e, err := statusSaveEvent(&statusSaveInput{SaverID: in.Saver, Ability: in.Ability, Cast: c.cast})
	if err != nil {
		return nil, err
	}
	t, err := c.throwTest(ctx, &doorTest{
		Kind: status.RollSave, Roller: in.Saver, Event: e, Against: in.DC,
		Source: in.Source, Modifier: modifier, ModifierSource: abilitySource(in.Ability), Parts: in.Parts, Dice: in.Dice, Chooser: in.Chooser,
	})
	if err != nil {
		return nil, err
	}
	thrown := savedThrow{Saver: in.Saver, Ability: in.Ability, Test: t}
	if in.By != nil {
		thrown.By = *in.By
	}
	c.saves = append(c.saves, thrown)
	if in.By == nil {
		return t, nil
	}
	ref := ""
	if in.Source.Ref != nil {
		ref = in.Source.Ref.String()
	}
	c.cast.saved = append(c.cast.saved, SaveToTell{
		Source: encounter.SpellIdentity{Ref: ref, Name: in.Source.Name},
		Save: encounter.CastSave{
			Saver: encounter.MemberID(in.Saver), Ability: string(in.Ability), Roll: t.Die.Face, Total: t.Die.Total,
			DC: in.DC, Calculation: encounterRollCalculation(t.Die.Calc), Succeeded: t.passed(),
		},
	})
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

// abilitySource is ability as the source of a saving throw's modifier, as
// the legacy save names it.
func abilitySource(ability abilities.Ability) dnd5eEvents.RollSource {
	return dnd5eEvents.RollSource{Ref: attackAbilityRef(ability), Name: ability.Display()}
}
