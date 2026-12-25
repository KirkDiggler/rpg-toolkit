// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// activate_status.go is an activation on the statuses path (courier plan
// R9): Dodge, Disengage, Help, Hide, Reckless Attack, Step of the Wind and
// Bardic Inspiration give their rulebook status through the courier
// ([combatActions.GivesStatus]) instead of keeping the condition their own
// Activate publishes.
//
// The ability still runs its own Activate on the sheet: that is where its
// price is paid, from the sheet's economy (the action, the bonus action,
// a ki point, a use of inspiration) and where a use can fail (Hide's
// Stealth check, Step of the Wind's Dash). Activate publishes no condition;
// the status it landed is [character.ActivateAbilityOutput.Gives], nil when
// the use landed none (a failed Hide, Step of the Wind's Dash), and only
// then is a status given.
//
// The status lands where the ability says ([combatActions.EffectProfile]
// To: the user, or the creature named, for Help and Bardic Inspiration),
// with the user as its giver, under the activation's link
// ([ActivationInput.ApplicationID]) when the caller names one; a status
// that counts rounds needs a link to be lapsed by.
//
// A driven Disengage gives disengaging to the monster; a driven Dash lands
// nothing, as on the legacy path. An ability that still lands a condition
// is refused rather than leaving the condition on a statuses door.

// perCallShape marks the activation as running on the call's path
// ([callOnStatuses]) until the legacy path is deleted at R13.
func (m *activationMachine) perCallShape() {}

// statusStart is Start on the statuses path for an ability activation:
// the same preflight as the legacy path, then the step that runs the
// ability and gives its status.
//
// Errors: the legacy preflight's ([ErrBadActivation]).
func (m *activationMachine) statusStart(cast *Participants) (Step, error) {
	if m.driven {
		return m.statusStartDriven(cast)
	}
	actor, ok := cast.Character(m.member)
	if !ok {
		if _, isMonster := cast.Monster(m.member); isMonster {
			return nil, fmt.Errorf("%w: %q is a monster; its abilities are driven, not declared",
				ErrBadActivation, m.member)
		}
		return nil, fmt.Errorf("%w: %q is not a participant", ErrBadActivation, m.member)
	}
	if err := m.checkTargetContract(actor); err != nil {
		return nil, err
	}
	var target core.Entity
	if m.targetID != "" {
		found, err := memberEntity(cast, m.targetID)
		if err != nil {
			return nil, err
		}
		target = found
	}
	if giving, gives := abilityStatus(actor, m.ability); gives {
		if err := m.linkFor(cast, giving); err != nil {
			return nil, err
		}
		if err := m.refusedToOther(cast, giving); err != nil {
			return nil, err
		}
	}
	return m.statusStep(actor, target), nil
}

// refusedToOther refuses, before the ability's price, an activation that
// gives its status to another creature ([combatActions.EffectOther]) who
// already holds one whose second giving is refused
// ([status.Game.RefusesGiving]): a bard's second Bardic Inspiration to a
// creature still inspired, "already inspired". A giving to the user is
// the ability's own to refuse ([features.RefuseHeldStatuses]).
//
// Errors: [ErrActivationRefused] in the status's words; the reader's
// ([courier.refusesGiving]).
func (m *activationMachine) refusedToOther(cast *Participants, giving combatActions.EffectProfile) error {
	if giving.To != combatActions.EffectOther || giving.Status == nil || m.targetID == "" || cast.courier == nil {
		return nil
	}
	words, refused, err := cast.courier.refusesGiving(m.targetID, giving.Status.ID)
	if err != nil {
		return err
	}
	if refused {
		return fmt.Errorf("%w: %s", ErrActivationRefused, words)
	}
	return nil
}

// linkFor refuses, before the ability's price, an activation whose status
// starts a count of rounds when the caller names no link
// ([ActivationInput.ApplicationID]): the host's Lapse could not name the
// count, and resolution neither mints a link nor drops the count.
//
// Errors: [ErrBadActivation] naming the ability, the status and the
// missing link; a status the game cannot give.
func (m *activationMachine) linkFor(cast *Participants, giving combatActions.EffectProfile) error {
	if m.link != "" || giving.Status == nil || cast.courier == nil {
		return nil
	}
	with := maps.Clone(giving.Status.With)
	if with == nil {
		with = map[string]any{}
	}
	with[status.GiverHole] = m.member
	given, err := cast.courier.game.Give(&status.GiveInput{ID: giving.Status.ID, With: with})
	if err != nil {
		return fmt.Errorf("%w: %s gives %s: %w", ErrBadActivation, m.ability.String(), giving.Status.ID, err)
	}
	if counted := startedCounts(given.Status); len(counted) > 0 {
		return fmt.Errorf("%w: %s gives %s, which counts %q, and names no link to count it under: "+
			"the caller sets ActivationInput.ApplicationID", ErrBadActivation, m.ability.String(), giving.Status.ID, counted[0])
	}
	return nil
}

// statusStartDriven is the driven arm on the statuses path: a Disengage
// gives disengaging to the monster, everything else is the legacy arm's
// (a Dash lands nothing; an ability with no driven arm is refused by name).
func (m *activationMachine) statusStartDriven(cast *Participants) (Step, error) {
	if m.ability.String() != refs.CombatAbilities.Disengage().String() {
		return m.startDriven(cast)
	}
	if _, isCharacter := cast.Character(m.member); isCharacter {
		return nil, fmt.Errorf("%w: %q is a character; characters declare, and a driven activation is a monster's",
			ErrBadActivation, m.member)
	}
	if _, ok := cast.Monster(m.member); !ok {
		return nil, fmt.Errorf("%w: %q is not a participant", ErrBadActivation, m.member)
	}
	if m.targetID != "" {
		return nil, fmt.Errorf("%w: %s takes no target, but %q was named", ErrBadActivation, m.ability.String(), m.targetID)
	}
	disengaging := combatActions.EffectProfile{To: combatActions.EffectSelf, Status: &combatActions.StatusGiving{ID: "disengaging"}}
	if err := m.linkFor(cast, disengaging); err != nil {
		return nil, err
	}
	return Gather{name: fmt.Sprintf("driven %s for %s", m.ability.String(), m.member),
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			given, err := m.statusGive(ctx, disengaging)
			if err != nil {
				return nil, err
			}
			return Done{Outcome: ActivationOutcome{Ability: m.ability.String(), Effects: given.effects,
				StartedOver: given.startedOver, WhenGiven: given.whenGiven}}, nil
		}}, nil
}

// statusStep runs the ability on the sheet (its price, its check), takes
// off the condition it landed, and gives its status in its place.
func (m *activationMachine) statusStep(actor *character.Character, target core.Entity) Step {
	return Gather{
		name: fmt.Sprintf("activate %s for %s", m.ability.String(), m.member),
		run: func(ctx context.Context, bus events.EventBus) (next Step, err error) {
			collector, err := newNamedActivationEffectCollector(ctx, bus, m.world)
			if err != nil {
				return nil, fmt.Errorf("activate %s for %q: collect effects: %w", m.ability.String(), m.member, err)
			}
			defer func() {
				if closeErr := collector.Close(ctx); closeErr != nil {
					next = nil
					err = errors.Join(err, fmt.Errorf("activate %s for %q: close effect collector: %w",
						m.ability.String(), m.member, closeErr))
				}
			}()
			out, err := actor.ActivateAbility(ctx, &character.ActivateAbilityInput{
				AbilityRef: m.ability, TargetID: m.targetID, Target: target,
				ObserverPassivePerceptions: m.observers, Roller: m.roller,
			})
			if err != nil {
				return nil, fmt.Errorf("activate %s for %q: %w", m.ability.String(), m.member, err)
			}
			if !out.Success {
				return nil, fmt.Errorf("%w: %s", ErrActivationRefused, out.Error)
			}
			var kept []ActivationEffect
			var given activationGiven
			for _, e := range collector.Effects() {
				switch e.Kind {
				case EffectConditionApplied:
					return nil, fmt.Errorf("%w: %s on the statuses path landed the condition %s",
						ErrBadActivation, m.ability.String(), e.Ref)
				case EffectConditionRemoved:
				default:
					kept = append(kept, e)
				}
			}
			if out.Gives != nil {
				given, err = m.statusGive(ctx, *out.Gives)
				if err != nil {
					return nil, err
				}
				kept = append(kept, given.effects...)
			}
			if out.GrantedCapacity != "" {
				kept = append(kept, ActivationEffect{Kind: EffectCapacityGranted, TargetID: m.member, Description: out.GrantedCapacity})
			}
			return Done{Outcome: ActivationOutcome{
				Ability: m.ability.String(), GrantedCapacity: out.GrantedCapacity, Effects: kept,
				StartedOver: given.startedOver, WhenGiven: given.whenGiven,
			}}, nil
		},
	}
}

// abilityStatus is the status the actor's ability ref says it gives
// ([combatActions.GivesStatus]), found among its combat abilities and its
// features. It is read before the price, for the checks a giving needs
// first (a link, a second giving refused); what the use gives is what
// it returns ([character.ActivateAbilityOutput.Gives]).
func abilityStatus(actor *character.Character, ref *core.Ref) (combatActions.EffectProfile, bool) {
	for _, ca := range actor.GetCombatAbilities() {
		if ca.Ref().ID == ref.ID {
			if g, ok := ca.(combatActions.GivesStatus); ok {
				return g.StatusGiven(), true
			}
			return combatActions.EffectProfile{}, false
		}
	}
	for _, f := range actor.GetFeatures() {
		if f.Ref().ID == ref.ID {
			if g, ok := f.(combatActions.GivesStatus); ok {
				return g.StatusGiven(), true
			}
			return combatActions.EffectProfile{}, false
		}
	}
	return combatActions.EffectProfile{}, false
}

// statusGive gives the profile's status, from the user, to the user or the
// creature named, and reports what landed, whether it started over and
// what it did when given ([courier.activationGiven]).
func (m *activationMachine) statusGive(ctx context.Context, profile combatActions.EffectProfile) (activationGiven, error) {
	if profile.Status == nil {
		return activationGiven{}, fmt.Errorf("%w: %s gives no status", ErrBadActivation, m.ability.String())
	}
	to := m.member
	if profile.To == combatActions.EffectOther {
		if m.targetID == "" {
			return activationGiven{}, fmt.Errorf("%w: %s gives %s to another creature, and none was named",
				ErrBadActivation, m.ability.String(), profile.Status.ID)
		}
		to = m.targetID
	}
	c := m.world.courier
	mark := c.givingMark()
	from := sourced{Holder: m.member, Status: m.ability.ID, From: status.OriginOfRef(m.ability)}
	apply := status.Apply{Status: profile.Status.ID, To: to, With: maps.Clone(profile.Status.With), Link: m.link}
	if _, err := c.giveOne(ctx, from, apply, courierEvent{Holder: m.member}); err != nil {
		return activationGiven{}, err
	}
	return c.activationGiven(mark, to, profile.Status.ID), nil
}
