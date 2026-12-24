// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"maps"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// informOnStatuses is [InformAttack]'s path, the interim rule
// ([callOnStatuses]) read from what the preview has: the statuses path if and
// only if a game was given and no participant holds a condition, neither the
// actor nor anyone as the actor saw them. Otherwise the legacy path, and the
// statuses held or seen are carried untouched. An actor whose sheet does not
// write is left to the legacy path, which reports it.
func informOnStatuses(in *InformAttackInput) bool {
	if in.Game == nil {
		return false
	}
	if data, err := in.Actor.ToData(); err != nil || len(data.Conditions) > 0 {
		return false
	}
	prefix := status.RefOf("").String()
	for _, member := range in.Observed.Members {
		if member.Conditions == nil {
			continue
		}
		for _, key := range member.Conditions.Conditions {
			if !strings.HasPrefix(key.ConditionRef, prefix) {
				return false
			}
		}
	}
	return true
}

// withoutSightedStatuses is in for the legacy path: the same call with every
// status a member was seen holding left out of its sighting, so the legacy
// assessment, which knows only conditions, carries the statuses untouched
// rather than reading them. in itself is not changed; a call with no sighted
// status is returned as it is.
func withoutSightedStatuses(in *InformAttackInput) *InformAttackInput {
	prefix := status.RefOf("").String()
	sawStatus := func(set *encounter.ConditionSet) bool {
		if set == nil {
			return false
		}
		for _, key := range set.Conditions {
			if strings.HasPrefix(key.ConditionRef, prefix) {
				return true
			}
		}
		return false
	}
	any := false
	for _, member := range in.Observed.Members {
		any = any || sawStatus(member.Conditions)
	}
	if !any {
		return in
	}
	observed := *in.Observed
	observed.Members = append([]encounter.ObservedContextMember(nil), in.Observed.Members...)
	for i, member := range observed.Members {
		if !sawStatus(member.Conditions) {
			continue
		}
		kept := &encounter.ConditionSet{Conditions: []encounter.ConditionKey{}}
		for _, key := range member.Conditions.Conditions {
			if !strings.HasPrefix(key.ConditionRef, prefix) {
				kept.Conditions = append(kept.Conditions, key)
			}
		}
		observed.Members[i].Conditions = kept
	}
	call := *in
	call.Observed = &observed
	return &call
}

// informStatuses is [InformAttack] on the statuses path: the preview (design
// F, law 14). Every status in the actor's view is asked with [status.Held]'s
// Ask, the walk the strike's hearing makes, and never heard, so a row that
// applies here is a do the strike joins with the same facts and a row that
// depends here is one the strike refuses.
//
// What is asked, all from what the actor knows (K1, K4):
//   - the actor's own statuses, loaded from its sheet through Game, hear the
//     attack ([status.Attack]) and its damage ([status.Damage]): once with no
//     target (StatusRows) and once per candidate (StatusRowsByTarget);
//   - the candidate's statuses as the actor SAW them, each given again from
//     Game by its id under the link it was seen with, hear being attacked
//     ([status.Attacked]) and each kind of damage the attack deals
//     ([status.Damaged]) (StatusRowsHeldByTarget);
//   - every other sighted creature's seen statuses hear the candidate
//     attacked ([status.OtherAttacked]), a protector's moment
//     (StatusRowsOthersByTarget).
//
// The facts are the facts maker's over an information frame built from
// Observed alone; a fact the actor does not know is left out and its "when"
// depends. Damage has not been rolled, so the number damage and the fact
// critical are left out. Whether the roll has advantage is cancelled from the
// applying mode rows ([status.Cancel]) and left out when it is not settled: a
// row that would push it depends, an offer that could (a protector's or a
// warding flare's choice) applies or depends, the candidate's or a sighted
// bystander's holdings are unknown, a seen status cannot be given again, or
// there is no target. A do whose number is missing is shown as depending,
// with the reason ([status.FillFor]).
//
// A seen status that cannot be given again from its id alone (a hole or a
// size its giving filled, which a sighting does not carry) is one depending
// row, naming why.
//
// Errors: a saved status the game refuses; an empty or repeated target; an information frame that fails
// validation.
func informStatuses(in *InformAttackInput) (*InformAttackOutput, error) {
	p, err := newPreview(in)
	if err != nil {
		return nil, err
	}
	rows, err := p.actorRows("", "")
	if err != nil {
		return nil, err
	}
	out := &InformAttackOutput{
		StatusRows:               rows,
		StatusRowsByTarget:       make(map[string][]status.Row, len(in.Targets)),
		StatusRowsHeldByTarget:   make(map[string][]status.Row, len(in.Targets)),
		StatusRowsOthersByTarget: make(map[string][]status.Row, len(in.Targets)),
	}
	for _, target := range in.Targets {
		if target == "" {
			return nil, fmt.Errorf("inform attack: an empty target")
		}
		if _, repeated := out.StatusRowsByTarget[target]; repeated {
			return nil, fmt.Errorf("inform attack: target %q appears twice", target)
		}
		got, err := p.against(target)
		if err != nil {
			return nil, err
		}
		out.StatusRowsByTarget[target] = got.mine
		out.StatusRowsHeldByTarget[target] = got.theirs
		out.StatusRowsOthersByTarget[target] = got.others
	}
	return out, nil
}

// preview is one call on the statuses path: the input, the actor alone as a
// cast (its sheet is the only one a preview may read), what the actor holds,
// and what each sighted member was seen holding.
type preview struct {
	in   *InformAttackInput
	cast *Participants
	held status.Held
	seen map[string]seenHeld
}

// seenHeld is what one sighted member was seen holding: the statuses given
// again from the game, whether its holdings are known at all, and a
// depending row for each seen status that could not be given again.
type seenHeld struct {
	held    status.Held
	known   bool
	refused []status.Row
}

// newPreview loads the actor's statuses from its own sheet and what every
// sighted member was seen holding. It is only reached on the statuses path
// ([informOnStatuses]).
//
// Errors: a saved status the game refuses.
func newPreview(in *InformAttackInput) (*preview, error) {
	actor := in.Actor.GetID()
	cast := &Participants{
		characters: map[string]*character.Character{actor: in.Actor},
		order:      []string{actor},
	}
	if err := loadCourier(cast, in.Game); err != nil {
		return nil, fmt.Errorf("inform attack: %w", err)
	}
	p := &preview{in: in, cast: cast, held: cast.courier.heldBy(actor), seen: map[string]seenHeld{}}
	for _, member := range in.Observed.Members {
		id := string(member.ID)
		if id == actor {
			continue
		}
		got, err := p.seenHolding(id, member.Conditions)
		if err != nil {
			return nil, err
		}
		p.seen[id] = got
	}
	return p, nil
}

// seenHolding is what member was seen holding (sighting), each status given
// again from the game by its id under the link it was seen with. A nil
// sighting observed nothing: the holdings are unknown.
//
// It is only reached on the statuses path ([informOnStatuses]), where no
// sighting names a condition and a game was given.
func (p *preview) seenHolding(member string, sighting *encounter.ConditionSet) (seenHeld, error) {
	if sighting == nil {
		return seenHeld{}, nil
	}
	out := seenHeld{known: true}
	prefix := status.RefOf("").String()
	for _, key := range sighting.Conditions {
		id, _ := strings.CutPrefix(key.ConditionRef, prefix)
		given, err := p.in.Game.Give(&status.GiveInput{ID: id})
		if err != nil {
			out.refused = append(out.refused, status.Row{
				Who: member, Status: id, Title: id, State: generic.Depends,
				Why: fmt.Sprintf("what it does was set when it was given: %v", err),
			})
			continue
		}
		st := given.Status
		st.Link = key.SourceID
		out.held = append(out.held, st)
	}
	return out, nil
}

// frame is the information frame for target ("" for none).
func (p *preview) frame(target string) (contributions.Frame, error) {
	framed, err := informationFrame(&informationFrameInput{
		Observed: p.in.Observed, Attack: p.in.Attack, Target: target,
		ActorClassLevels: p.in.Actor.ClassLevels(),
	})
	if err != nil {
		return contributions.Frame{}, err
	}
	return framed.Frame, nil
}

// actorRows is the actor's rows against target ("" for none): its answers to
// the attack, then to the damage with mode ("" when unknown).
func (p *preview) actorRows(target string, mode generic.Value) ([]status.Row, error) {
	frame, err := p.frame(target)
	if err != nil {
		return nil, err
	}
	attack := previewAsk(p.held, p.attackerEvent(status.Attack, frame, ""))
	damaged := previewAsk(p.held, p.attackerEvent(status.Damage, frame, mode))
	actor := p.in.Actor.GetID()
	return append(status.Rows(actor, p.held, attack), status.Rows(actor, p.held, damaged)...), nil
}

// previewed is one candidate's rows: the actor's own, the candidate's seen
// statuses', and every other sighted creature's.
type previewed struct {
	mine, theirs, others []status.Row
}

// against is the rows for target.
//
// Errors: an information frame that fails validation.
func (p *preview) against(target string) (previewed, error) {
	frame, err := p.frame(target)
	if err != nil {
		return previewed{}, err
	}
	in := &statusAttackInput{Frame: frame, Attack: p.in.Attack, Cast: p.cast}
	attackEvent, err := statusAttackEvent(in)
	if err != nil {
		return previewed{}, err
	}
	attackedEvent, err := statusAttackedEvent(in)
	if err != nil {
		return previewed{}, err
	}
	seen := p.seen[target]
	attack := previewAsk(p.held, attackEvent)
	attacked := previewAsk(seen.held, attackedEvent)
	settled := seen.known && len(seen.refused) == 0
	pushes := [][]status.Answer{attack, attacked}

	var out previewed
	for _, member := range p.in.Observed.Members {
		id := string(member.ID)
		if id == frame.Actor || id == target {
			continue
		}
		bystander := p.seen[id]
		if !bystander.known || len(bystander.refused) > 0 {
			settled = false
		}
		if len(bystander.held) == 0 {
			continue
		}
		e, err := statusOtherAttackedEvent(in, id)
		if err != nil {
			return previewed{}, err
		}
		said := previewAsk(bystander.held, e)
		pushes = append(pushes, said)
		out.others = append(out.others, status.Rows(id, bystander.held, said)...)
	}
	mode := generic.Value("")
	if settled {
		mode = settledMode(pushes...)
	}

	actor := p.in.Actor.GetID()
	out.mine = append(status.Rows(actor, p.held, attack),
		status.Rows(actor, p.held, previewAsk(p.held, p.attackerEvent(status.Damage, frame, mode)))...)
	out.theirs = append(status.Rows(target, seen.held, attacked), seen.refused...)
	for _, e := range p.damagedEvents(frame, mode) {
		out.theirs = append(out.theirs, status.Rows(target, seen.held, previewAsk(seen.held, e))...)
	}
	return out, nil
}

// attackerEvent is the attack as the actor hears it under subject (attack or
// damage), with frame's target when it is known: the facts maker's attack
// facts, seen and holder_seen from frame, the actor's other hand and armor,
// and its numbers ([statusHolderNumbers], ability_mod, weapon_die). Damage
// adds type, the primary damage's, and mode when it is known; the number
// damage and the fact critical are not known before the roll and are left
// out.
func (p *preview) attackerEvent(subject generic.Subject, frame contributions.Frame, mode generic.Value) generic.Event {
	attack := p.in.Attack
	actor := frame.Actor
	target, _ := frame.Target.Get()
	facts := statusAttackFacts(frame, attack, p.cast)
	setYesNo(facts, status.FacetSeen, frame.Pair(actor, target).Sees)
	if subject != status.Damage {
		setYesNo(facts, status.FacetHolderSeen, frame.Pair(target, actor).Sees)
	}
	statusOtherHand(facts, frame, p.cast)
	statusArmored(facts, p.cast, actor)

	numbers := statusHolderNumbers(p.cast, actor)
	statusAbilityModifier(numbers, frame)
	primary, ok := primaryDamage(attack)
	if ok && attack.Category == combatActions.AttackCategoryWeapon {
		statusWeaponDie(numbers, primary.Dice)
	}
	if subject == status.Damage {
		if ok {
			setDamageType(facts, primary.Type)
		}
		if mode != "" {
			facts[status.FacetMode] = mode
		}
	}
	return generic.Event{Subject: subject, Facts: facts, Numbers: numbers}
}

// damagedEvents is the attack's damage as the target hears it, one
// [status.Damaged] per damage the attack deals: the attack facts, mode when
// known, the damage's type, radiant (whether any damage the attack deals is
// radiant), seen from the target and the target's armor — which, with no
// sheet of the target's, is left out. The number damage and the fact
// critical are not known before the roll and are left out.
func (p *preview) damagedEvents(frame contributions.Frame, mode generic.Value) []generic.Event {
	actor := frame.Actor
	target, _ := frame.Target.Get()
	radiant := status.No
	for _, d := range p.in.Attack.Damage {
		if d.Type == damage.Radiant {
			radiant = status.Yes
		}
	}
	out := make([]generic.Event, 0, len(p.in.Attack.Damage))
	for _, d := range p.in.Attack.Damage {
		facts := statusAttackFacts(frame, p.in.Attack, p.cast)
		if mode != "" {
			facts[status.FacetMode] = mode
		}
		setDamageType(facts, d.Type)
		facts[status.FacetRadiant] = radiant
		setYesNo(facts, status.FacetSeen, frame.Pair(target, actor).Sees)
		statusArmored(facts, p.cast, target)
		out = append(out, generic.Event{
			Subject: status.Damaged, Facts: facts, Numbers: statusHolderNumbers(p.cast, target),
		})
	}
	return out
}

// primaryDamage is the attack's primary damage, as the facts maker reads it
// for weapon_die: the first damage that adds the attack's ability modifier,
// else the first. ok is false for an attack that deals none.
func primaryDamage(attack *combatActions.AttackProfile) (damage.Damage, bool) {
	if len(attack.Damage) == 0 {
		return damage.Damage{}, false
	}
	for _, d := range attack.Damage {
		if d.HasProperty(damage.AddsAttackAbilityModifier) {
			return d, true
		}
	}
	return attack.Damage[0], true
}

// previewAsk is what held answers to e, asked and never heard: each answer's
// dos filled with e's numbers beneath the numbers its status was given with
// ([status.FillFor]). An applying answer whose number is missing is shown as
// depending, with the reason; another answer whose dos do not fill keeps them
// as written.
func previewAsk(held status.Held, e generic.Event) []status.Answer {
	if len(held) == 0 {
		return nil
	}
	said := held.Ask(e)
	for i, a := range said {
		st, ok := heldNamed(held, a.Status)
		if !ok {
			continue
		}
		filled, err := status.FillFor(st, a.Do, maps.Clone(e.Numbers))
		switch {
		case err == nil:
			said[i].Do = filled
		case a.State == generic.Applies:
			said[i].State, said[i].Why = generic.Depends, err.Error()
		}
	}
	return said
}

// heldNamed is the first status in held called name: the one whose answer
// counts when two of a name overlap.
func heldNamed(held status.Held, name string) (status.Status, bool) {
	for _, st := range held {
		if st.Name == name {
			return st, true
		}
	}
	return status.Status{}, false
}

// settledMode is the attack's mode as the answers settle it: the modes of
// the answers that apply, cancelled ([status.Cancel]); "" (unknown) when an
// answer that would push the mode depends, or when an offer applies or
// depends — its choice, not yet made, may push it (a protector's, a warding
// flare's).
func settledMode(said ...[]status.Answer) generic.Value {
	var pushes []status.Mode
	for _, answers := range said {
		for _, a := range answers {
			if a.State != generic.Applies && a.State != generic.Depends {
				continue
			}
			if len(status.Of[status.Offer](a.Do)) > 0 {
				return ""
			}
			modes := status.Of[status.Mode](a.Do)
			if a.State == generic.Depends && len(modes) > 0 {
				return ""
			}
			if a.State == generic.Applies {
				pushes = append(pushes, modes...)
			}
		}
	}
	return status.Cancel(pushes)
}
