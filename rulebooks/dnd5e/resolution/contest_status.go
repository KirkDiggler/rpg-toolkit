// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// contest_status.go is the contest door on the statuses path (courier plan
// R8). Its save is the save door's ([requestSave]), so the saver's statuses
// answer it as they answer any save, and its damage is taken on the
// statuses path ([receiveStatusDamage]: the saver is asked damaged, heard
// dropped_to_zero and hurt; no dealer hears damage, as no attack dealt it).
//
// What a failed save gives is [ContestInput.Statuses], given the way a
// strike's hit gives its OnHitStatuses and a cast its effects
// ([courier.giveOne]): the saver is asked Given first, a holder whose
// status refuses a second giving keeps what it holds, the instigator is
// the giver and the contest's effect the origin. What a failed save ends
// is [ContestInput.Removal], a held status named by its address (member,
// status ref, link), ended with the removal's reason the way any ending
// is ([courier.leave]): recorded, its link told, and told in the call's
// endings. A condition Application, or a removal naming a condition, is
// refused before anything is rolled.

// statusPreflight refuses what a contest over statuses does not deliver:
// a condition Application, a removal naming anything but a status, and a
// giving the statuses path does not carry ([statusGivingCarried]).
//
// Errors: a condition or a condition removal ([ErrStatusesUnheard]); an
// author's status or one given for rounds ([ErrBadAction]).
func (m *contestMachine) statusPreflight(cast *Participants) error {
	in := m.in
	if in.Application.Ref != (core.Ref{}) {
		return fmt.Errorf("%w: a contest over statuses gives Statuses; the condition %s is not carried",
			ErrStatusesUnheard, in.Application.Ref.String())
	}
	if in.Removal != nil {
		if _, err := removedStatus(in.Removal.Owner); err != nil {
			return err
		}
	}
	refuse := func(what string) error {
		return fmt.Errorf("%w: %s on the statuses path: %s is not carried yet", ErrBadAction, m.effectName(), what)
	}
	for _, g := range in.Statuses {
		if err := statusGivingCarried(g, refuse); err != nil {
			return err
		}
	}
	return nil
}

// effectName is the contest's effect as a refusal names it: its ref, or
// "a contest" when the cause names none.
func (m *contestMachine) effectName() string {
	if m.in.Cause.EffectRef != nil {
		return m.in.Cause.EffectRef.String()
	}
	return "a contest"
}

// removedStatus is the status a removal's owner address names.
//
// Errors: an address whose ref is not a status ([ErrStatusesUnheard]).
func removedStatus(owner dnd5eEvents.ConditionAddress) (string, error) {
	ref, err := core.ParseString(owner.ConditionRef)
	if err != nil || ref.Module != status.RefOf("x").Module || ref.Type != status.RefOf("x").Type {
		return "", fmt.Errorf("%w: a contest over statuses ends a status; %q is not one", ErrStatusesUnheard, owner.ConditionRef)
	}
	return ref.ID, nil
}

// statusSource is the contest as the source of what it gives: the
// instigator holding the contest's effect, the effect the origin.
func (m *contestMachine) statusSource() sourced {
	var id string
	if m.in.Cause.EffectRef != nil {
		id = m.in.Cause.EffectRef.ID
	}
	return sourced{Holder: m.in.Cause.InstigatorID, Status: id, From: status.OriginOfRef(m.in.Cause.EffectRef)}
}

// statusAt is the happening a contest's giving and ending are carried
// under: the save that failed, the saver its part.
func (m *contestMachine) statusAt() courierEvent {
	return courierEvent{Holder: m.in.Cause.InstigatorID, Parts: map[string][]string{"saver": {m.in.SaverID}},
		Event: generic.Event{Subject: status.Save, Facts: generic.Facts{status.FacetBy: status.BySave}}}
}

// statusAtStake is what the save is against on the statuses path: the
// first status a failure gives, or, for a removal-only contest, the
// status a failure ends.
func (m *contestMachine) statusAtStake() ImposedEffect {
	c := m.cast.courier
	if len(m.in.Statuses) > 0 {
		g := m.in.Statuses[0]
		ref := status.RefOf(g.ID)
		return ImposedEffect{
			Kind: ImposedCondition, Ref: ref, Description: c.titleGiven(g.ID, g.With),
			RecipientID: m.in.SaverID,
			Address:     dnd5eEvents.ConditionAddress{MemberID: m.in.SaverID, ConditionRef: ref.String()},
		}
	}
	owner := m.in.Removal.Owner
	id, _ := removedStatus(owner)
	name := linkedTitle(c.heldBy(owner.MemberID), id, owner.SourceID)
	return removedEffect(owner, name, m.in.Removal.Reason, name+" ends")
}

// statusGive gives a failed save's Statuses to the saver, in order, and
// hands next what landed ([appliedStatuses]). A saver whose status
// refuses a second giving is skipped: it keeps what it holds.
func (m *contestMachine) statusGive(next func([]ImposedEffect) (Step, error)) Gather {
	return Gather{name: "give what the save failed against", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		c := m.cast.courier
		mark := len(c.given)
		for _, g := range m.in.Statuses {
			_, refuses, err := c.refusesGiving(m.in.SaverID, g.ID)
			if err != nil {
				return nil, err
			}
			if refuses {
				continue
			}
			apply := status.Apply{Status: g.ID, To: m.in.SaverID, With: maps.Clone(g.With)}
			if _, err := c.giveOne(ctx, m.statusSource(), apply, m.statusAt()); err != nil {
				return nil, err
			}
		}
		return next(appliedStatuses(c, mark))
	}}
}

// statusRemove ends the status a failed save's Removal names, on its
// member under its link, with the removal's reason ([courier.leave]), and
// hands next the removal as the record reads it. A status no longer held
// ends nothing and is told as nothing: next is handed no removal.
func (m *contestMachine) statusRemove(next func([]ImposedEffect) (Step, error)) Gather {
	return Gather{name: "end what the save failed to keep", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		c := m.cast.courier
		owner := m.in.Removal.Owner
		id, err := removedStatus(owner)
		if err != nil {
			return nil, err
		}
		match := func(st status.Status) bool { return st.Name == id && st.Link == owner.SourceID }
		before := c.heldBy(owner.MemberID)
		name := linkedTitle(before, id, owner.SourceID)
		held := false
		for _, st := range before {
			held = held || match(st)
		}
		if !held {
			return next(nil)
		}
		if err := c.leave(ctx, owner.MemberID, match, generic.Value(m.in.Removal.Reason)); err != nil {
			return nil, err
		}
		return next([]ImposedEffect{removedEffect(owner, name, m.in.Removal.Reason, name+" ends")})
	}}
}

// titleGiven is what a player is shown for id given with with: the title
// the copy would carry once given (a typed status is titled by its type at
// the giving, [copyTitle]), or id when the game refuses the giving.
func (c *courier) titleGiven(id string, with map[string]any) string {
	given, err := c.game.Give(&status.GiveInput{ID: id, With: maps.Clone(with)})
	if err != nil {
		return id
	}
	return copyTitle(given.Status)
}

// linkedTitle is what a player is shown for the copy of id held under
// link in held ([copyTitle]), or [status.TitleOf] when none is. A removal
// names a status and its link only, so of two copies under one link the
// first is told.
func linkedTitle(held status.Held, id, link string) string {
	for _, st := range held {
		if st.Name == id && st.Link == link {
			return copyTitle(st)
		}
	}
	return status.TitleOf(held, id)
}
