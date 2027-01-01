// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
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
// endings.

// statusPreflight refuses what a contest over statuses does not deliver:
// a giving the statuses path does not carry ([statusGivingCarried]).
//
// Errors: [ErrBadAction] for a giving the statuses path does not carry.
func (m *contestMachine) statusPreflight(cast *Participants) error {
	in := m.in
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

// statusSource is the contest as the source of what it gives: the
// instigator holding the contest's effect, the effect the origin.
func (m *contestMachine) statusSource() sourced {
	var id string
	if m.in.Cause.EffectRef != nil {
		id = m.in.Cause.EffectRef.ID
	}
	return sourced{Holder: m.in.Cause.InstigatorID, Status: id, From: status.OriginOfRef(m.in.Cause.EffectRef)}
}

// statusOrigin refuses Statuses from a contest whose cause names no effect:
// every held status records its origin (rpg-project#1932), and a
// contest's is its effect (Cause.EffectRef, [contestMachine.statusSource]),
// so with none there is no origin to state and nothing is given.
//
// Errors: Statuses with no Cause.EffectRef ([ErrBadAction]).
func (m *contestMachine) statusOrigin() error {
	if len(m.in.Statuses) > 0 && m.in.Cause.EffectRef == nil {
		return fmt.Errorf("%w: a contest that gives statuses names its effect (Cause.EffectRef), the origin of what it gives",
			ErrBadAction)
	}
	return nil
}

// statusAt is the happening a contest's giving and ending are carried
// under: the save that failed, rolled with ability, the saver its part. It
// is a carrier, never heard: a giving reads its parts. It states its facts
// as every save the courier builds does: the ability rolled, and seen no
// (no creature but the saver is behind it as a carrier).
func (m *contestMachine) statusAt(ability abilities.Ability) courierEvent {
	return courierEvent{Holder: m.in.Cause.InstigatorID, Parts: map[string][]string{"saver": {m.in.SaverID}},
		Event: generic.Event{Subject: status.Save, Facts: generic.Facts{
			status.FacetBy: status.BySave, status.FacetAbility: generic.Value(ability), status.FacetSeen: status.No,
		}}}
}

// statusAtStake is what the save is against on the statuses path: the
// first status a failure gives that a player is told of, or, for a
// removal-only contest, the status a failure ends when a player is told
// of it. told is false when every status at stake is one no player is told
// of ([status.Game.Quiet], [status.Game.QuietHeld] of the held copy):
// the stake is then a giving with no ref, no address and no words, so the
// save names nothing.
func (m *contestMachine) statusAtStake() (ImposedEffect, bool) {
	c := m.cast.courier
	for _, g := range m.in.Statuses {
		if c.game.Quiet(g.ID) {
			continue
		}
		ref := status.RefOf(g.ID)
		return ImposedEffect{
			Kind: ImposedStatusGiven, Ref: ref, Description: c.titleGiven(g.ID, g.With),
			RecipientID: m.in.SaverID,
			Address:     status.Address{Holder: m.in.SaverID, Status: g.ID},
		}, true
	}
	if owner := m.in.Removal; owner != nil {
		name, told := c.linkedTitle(c.heldBy(owner.Owner.Holder), owner.Owner.Status, owner.Owner.Link)
		if told {
			return removedEffect(owner.Owner, name, owner.Reason, name+" ends"), true
		}
	}
	return ImposedEffect{Kind: ImposedStatusGiven, RecipientID: m.in.SaverID}, false
}

// statusGive gives a failed save's Statuses to the saver, in order, under
// the save rolled with ability ([contestMachine.statusAt]), and hands next
// what landed ([appliedStatuses]). A saver whose status
// refuses a second giving is skipped: it keeps what it holds. A status the
// saver cannot hold rides the failed save, so it is skipped too and told
// on [Output.Refused] ([courier.riderNotHeld]).
func (m *contestMachine) statusGive(ability abilities.Ability, next func([]ImposedEffect) (Step, error)) Gather {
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
			notHeld, err := c.riderNotHeld(m.statusSource(), apply)
			if err != nil {
				return nil, err
			}
			if notHeld {
				continue
			}
			if _, err := c.giveOne(ctx, m.statusSource(), apply, m.statusAt(ability)); err != nil {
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
		match := func(st status.Status) bool { return st.Name == owner.Status && st.Link == owner.Link }
		before := c.heldBy(owner.Holder)
		name, told := c.linkedTitle(before, owner.Status, owner.Link)
		held := false
		for _, st := range before {
			held = held || match(st)
		}
		if !held {
			return next(nil)
		}
		if err := c.leave(ctx, owner.Holder, match, generic.Value(m.in.Removal.Reason)); err != nil {
			return nil, err
		}
		if !told {
			// Ended, and told as nothing: no player is told of it.
			return next(nil)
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
// link in held ([copyTitle]), or [status.TitleOf] when none is, and told,
// whether a player is told of it at all: false for a copy no player is
// told of ([status.Game.QuietHeld]; [status.Game.Quiet] of id when none
// is held), whose name is then said nowhere and title is empty. A removal
// names a status and its link only, so of two copies under one link the
// first is told.
func (c *courier) linkedTitle(held status.Held, id, link string) (title string, told bool) {
	for _, st := range held {
		if st.Name == id && st.Link == link {
			if c.game.QuietHeld(st) {
				return "", false
			}
			return copyTitle(st), true
		}
	}
	if c.game.Quiet(id) {
		return "", false
	}
	return status.TitleOf(held, id), true
}
