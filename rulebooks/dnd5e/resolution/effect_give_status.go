// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/events"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// effect_give_status.go is an effect on its user on the statuses path
// (courier plan R9): a description whose effect is a status (Rage's raging)
// gives it through the courier rather than owing it to the session. The
// price is the door's, paid from the sheet's economy before the step runs;
// nothing here charges anything.
//
//   - The status is given under [ActionInput.StatusApplicationID], the
//     use's link, with the user as its giver; a use that names none is
//     refused before the door charges.
//   - A user already holding the status is refused ([ErrActivationRefused])
//     when the status's own again says a second giving is refused, in the
//     reader's words ([status.Game.RefusesGiving], asked through
//     [features.RefuseHeldStatuses] with the call's game). A thing's own
//     status is compiled beside the game to be read. A use is a door its
//     user chose, so it asks before the door charges.
//   - A giving for a count of rounds asks the host for those rounds under
//     the link ([Output.StatusRoundCountChanges]).
//   - Nothing is due: [Output.DueStatuses] is empty on this path.
//
// An effect whose body is healing is delivered as on the legacy path (a heal
// lands no condition).

// statusStart is Start on the statuses path: the preflight, and the step
// that gives the status once the door has charged.
//
// Errors: [ErrBadAction] for a user not in the run, or no application to
// give under; [ErrActivationRefused]
// for a user already holding a status whose second giving is refused.
func (m *effectMachine) statusStart(ctx context.Context, cast *Participants) (Step, error) {
	m.due = nil
	cast.courier.chooser = m.chooser
	cast.courier.useRoller(m.roller)
	m.watching, m.arm = nil, ""
	if m.gate != nil {
		arm, watching, err := m.watchers(ctx, cast)
		if err != nil {
			return nil, err
		}
		m.arm, m.watching = arm, watching
	}
	profile := m.definition.Effect
	if profile.Status == nil {
		step, err := m.delivery.Start(ctx, cast)
		if err != nil || m.gate == nil {
			return step, err
		}
		return m.gated(cast, func(context.Context) (Step, error) { return step, nil }), nil
	}
	if _, err := cast.entity(m.actorID); err != nil {
		return nil, fmt.Errorf("%w: %s was used by %q, who is not in the run", ErrBadAction, m.definition.Ref.String(), m.actorID)
	}
	giving := profile.Status.Clone()
	if m.statusLink == "" {
		return nil, fmt.Errorf("%w: %s gives the status %q and names no application to give it under: "+
			"the caller sets ActionInput.StatusApplicationID", ErrBadAction, m.definition.Ref.String(), giving.ID)
	}
	held, err := heldData(cast.courier.heldBy(m.actorID))
	if err != nil {
		return nil, fmt.Errorf("%w: %s for %q: %w", ErrBadAction, m.definition.Ref.String(), m.actorID, err)
	}
	if err := features.RefuseHeldStatuses(&features.RefuseHeldStatusesInput{Definition: m.definition, Statuses: held, Game: cast.courier.game}); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrActivationRefused, err)
	}
	land := func(ctx context.Context) (Step, error) {
		given, err := m.statusGive(ctx, cast, giving)
		if err != nil {
			return nil, err
		}
		m.ended = true
		return Done{Outcome: ActivationOutcome{Ability: m.definition.Ref.String(), Effects: given.effects,
			StartedOver: given.startedOver, WhenGiven: given.whenGiven}}, nil
	}
	if m.gate != nil {
		return m.gated(cast, land), nil
	}
	return Gather{name: "use " + m.definition.Ref.String(), run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		return land(ctx)
	}}, nil
}

// statusGive gives the effect's status to its user under the link, asks
// the host for its rounds when the giving counts any, and reports what
// landed as the activation's effects. A thing's rounds are the giving's
// until rounds, so they are counted under the root's name for those
// ([status.CountRounds]): a status that ends when its giving's rounds are
// up ends at that count's lapse, and a count the status's own Until
// started under that name is replaced by the thing's. A giving that
// deepened a copy already held ([ActivationEffect.Deepened]) arms no
// count: its link names nothing held, so its lapse would end nothing. What
// share of the count those rounds are is the per-link gap
// (rpg-project#1999), not built.
func (m *effectMachine) statusGive(ctx context.Context, cast *Participants, giving combatActions.StatusGiving) (activationGiven, error) {
	c := cast.courier
	mark := c.givingMark()
	from := sourced{Holder: m.actorID, Status: m.definition.Ref.ID, From: m.from}
	at := courierEvent{Holder: m.actorID}
	apply := status.Apply{Status: giving.ID, To: m.actorID, With: maps.Clone(giving.With), Link: m.statusLink}
	if _, err := c.giveOne(ctx, from, apply, at); err != nil {
		return activationGiven{}, err
	}
	given := c.activationGiven(mark, m.actorID, giving.ID)
	if giving.Rounds > 0 && len(given.effects) > 0 && given.effects[0].Deepened == nil {
		counted := sourced{Holder: m.actorID, Status: giving.ID, Link: m.statusLink}
		if err := c.count(counted, status.Count{Name: status.CountRounds, Rounds: giving.Rounds}, at); err != nil {
			return activationGiven{}, err
		}
	}
	return given, nil
}

// givingMark is where a giving starts in the courier's lists: what was
// given, gone and done before it.
type givingMark struct{ given, gone, acts int }

// givingMark is the courier's lists' lengths now ([givingMark]).
func (c *courier) givingMark() givingMark {
	return givingMark{given: len(c.given), gone: len(c.gone), acts: len(c.acts)}
}

// activationGiven is what an activation's giving tells on its outcome
// ([ActivationOutcome]): the statuses that landed as its effects, whether
// the status started over, and what it did when given.
type activationGiven struct {
	effects     []ActivationEffect
	startedOver bool
	whenGiven   []WhenGivenDone
}

// activationGiven is what the giving of id to holder since mark landed
// ([givenEffects]), whether it started a holding of id over (a renewed
// ending, [courier.renew]) and what id did on holder when given
// ([statusWhenGiven]).
func (c *courier) activationGiven(mark givingMark, holder, id string) activationGiven {
	out := activationGiven{effects: givenEffects(c, mark.given), whenGiven: statusWhenGiven(c.acts[mark.acts:], holder, id)}
	for _, g := range c.gone[mark.gone:] {
		if g.Renewed && g.Holder == holder && g.Gone.Status == id {
			out.startedOver = true
		}
	}
	return out
}

// givenEffects is every giving that landed since mark as an activation's
// condition-applied effects: the status's ref and title, the recipient, its
// address (member, ref, link) and its giver beside the address.
func givenEffects(c *courier, mark int) []ActivationEffect {
	var out []ActivationEffect
	for i := mark; i < len(c.given); i++ {
		g := c.given[i]
		if g.untold() {
			continue
		}
		c.given[i].Told = true
		ref := status.RefOf(g.Status).String()
		out = append(out, ActivationEffect{
			Kind: EffectStatusGiven, TargetID: g.Holder, Ref: ref,
			Name:     c.givenTitle(g),
			Detail:   c.instanceDetail(g),
			Address:  status.Address{Holder: g.Holder, Status: g.Status, Link: g.heldLink()},
			GiverID:  g.Giver,
			Given:    g.Given,
			Deepened: g.Deepened,
			From:     g.From,
			FromLink: g.FromLink,
		})
	}
	return out
}

// heldData is held as [status.ToData] saves it: what the user holds now,
// for the rulebook's held-status rule.
//
// Errors: a status ToData cannot save.
func heldData(held status.Held) ([]status.Data, error) {
	data := make([]status.Data, 0, len(held))
	for _, st := range held {
		d, err := status.ToData(st)
		if err != nil {
			return nil, err
		}
		data = append(data, d)
	}
	return data, nil
}
