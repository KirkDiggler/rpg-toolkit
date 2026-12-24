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

// InformAttackInput is everything effect information for one attack may draw
// from: the acting character's own observed context, its own sheet, the
// assembled attack, and the candidate targets to ask about.
//
// THERE IS NO FIELD FOR A TARGET SHEET OR THE CAST, and that absence is the
// guarantee (K4): information draws only from what the actor knows, so a
// target's hidden state has no way in. What the actor knows of the others is
// Observed — its sightings, the distances between them, the stances it
// believes and the statuses it saw them hold.
type InformAttackInput struct {
	// Observed is the actor's own observed context
	// ([encounter.Encounter.ObservedContext]). REQUIRED.
	Observed *encounter.ObservedContextOutput

	// Actor is the acting character's loaded sheet; only the statuses it
	// holds are asked for its rows. REQUIRED, and its ID must be Observed's
	// observer.
	Actor *character.Character

	// Attack is the assembled attack profile the actor would swing. REQUIRED.
	Attack *combatActions.AttackProfile

	// Targets are the candidate member IDs to ask about, in candidate order.
	// Each must be non-empty and appear once. Empty asks only the no-target
	// question.
	Targets []string

	// Game is the game's statuses, built by the host's session. It is
	// required when the actor holds statuses or a candidate was seen holding
	// one ([ErrNoGame]).
	Game *status.Game
}

// InformAttackOutput is what every status in view would say to the attack, as
// rows ([status.Rows]): one row per answer, applying, not applying (with its
// reason) or depending on a fact nobody knows (with the fact named). It holds
// no total and decides nothing.
type InformAttackOutput struct {
	// Rows are the actor's own statuses' answers with no target in
	// particular: to the attack, then to its damage, in the order the actor
	// holds them. With no target, whether the roll has advantage is unknown,
	// so a damage row that reads it depends.
	Rows []status.Row

	// ByTarget holds the actor's own statuses' answers against each
	// candidate: to the attack, then to its damage. Non-nil, with one entry
	// per target.
	ByTarget map[string][]status.Row

	// HeldByTarget holds, per candidate, the answers of the statuses the
	// actor SAW that candidate hold: to being attacked, then to each kind of
	// damage the attack deals. A candidate the actor has not seen, or whose
	// sighting observed nothing of what it holds, gets no rows; so does one
	// seen holding nothing that answers. These rows are never in Rows or
	// ByTarget, whose rows are the actor's own. Non-nil, with one entry per
	// target.
	HeldByTarget map[string][]status.Row
}

// InformAttack is the preview of an attack: what each status would say to it,
// asked and never heard (design F, law 14). The answers come from
// [status.Held]'s Ask, the same walk the strike's hearing makes, so a row that
// applies here is a do the strike joins with the same facts, and a row that
// depends here is one the strike refuses.
//
// What is asked, all from what the actor knows (K1, K4):
//   - the actor's own statuses, loaded from its sheet through Game, hear the
//     attack ([status.Attack]) and its damage ([status.Damage]) once with no
//     target and once per candidate;
//   - each candidate's statuses as the actor SAW them (Observed's sightings,
//     each status given again from Game by its id, under the link it was
//     seen with) hear being attacked ([status.Attacked]) and each kind of
//     damage the attack deals ([status.Damaged]).
//
// The facts are the facts maker's over an information frame built from
// Observed alone: a fact the actor does not know is left out and its "when"
// depends. Damage has not been rolled, so the number damage and the fact
// critical are left out. Whether the roll has advantage is cancelled from the
// mode rows that apply ([status.Cancel]); it is left out when a row that
// would change it depends, when the candidate's holdings are unknown, and
// with no target. A do whose number is missing is shown as depending, with
// the reason ([status.FillFor]).
//
// A candidate seen holding a status that cannot be given again from its id
// alone (a hole or a size its giving filled, which a sighting does not carry)
// gets one depending row for it, naming why.
//
// Reading spends, rolls and publishes nothing; the actor's sheet is left as
// it was, and rows never grant or refuse the attack.
//
// Errors: a nil input, a nil Observed, Actor or Attack ([ErrNilInput]); an
// actor that is not Observed's observer; an empty or repeated target; an
// actor or a sighting holding statuses with no Game ([ErrNoGame]); an actor
// carrying a condition blob, or a sighting naming a condition rather than a
// status ([ErrLegacyHeld], the one flip); a saved status the game refuses; and
// an information frame that fails validation.
func InformAttack(in *InformAttackInput) (*InformAttackOutput, error) {
	if in == nil || in.Observed == nil || in.Actor == nil || in.Attack == nil {
		return nil, fmt.Errorf("%w: inform attack needs an observed context, an actor and an attack", ErrNilInput)
	}
	actor := in.Actor.GetID()
	if string(in.Observed.Observer) != actor {
		return nil, fmt.Errorf("inform attack: observed context is %q's, not the actor %q's",
			in.Observed.Observer, actor)
	}
	p, err := newPreview(in)
	if err != nil {
		return nil, err
	}

	rows, err := p.actorRows("", "")
	if err != nil {
		return nil, err
	}
	out := &InformAttackOutput{
		Rows:         rows,
		ByTarget:     make(map[string][]status.Row, len(in.Targets)),
		HeldByTarget: make(map[string][]status.Row, len(in.Targets)),
	}
	for _, target := range in.Targets {
		if target == "" {
			return nil, fmt.Errorf("inform attack: an empty target")
		}
		if _, repeated := out.ByTarget[target]; repeated {
			return nil, fmt.Errorf("inform attack: target %q appears twice", target)
		}
		mine, theirs, err := p.against(target)
		if err != nil {
			return nil, err
		}
		out.ByTarget[target] = mine
		out.HeldByTarget[target] = theirs
	}
	return out, nil
}

// preview is one InformAttack: the input, the actor alone as a cast (its
// sheet is the only one a preview may read) and what the actor holds.
type preview struct {
	in   *InformAttackInput
	cast *Participants
	held status.Held
}

// newPreview loads the actor's statuses from its own sheet.
//
// Errors: [ErrNoGame]; [ErrLegacyHeld] for an actor carrying a condition
// blob; a sheet that does not write; a saved status the game refuses.
func newPreview(in *InformAttackInput) (*preview, error) {
	actor := in.Actor.GetID()
	data, err := in.Actor.ToData()
	if err != nil {
		return nil, fmt.Errorf("inform attack: %w", err)
	}
	if len(data.Conditions) > 0 {
		return nil, fmt.Errorf("%w: %q holds %s", ErrLegacyHeld, actor, blobRef(data.Conditions[0]))
	}
	cast := &Participants{
		characters: map[string]*character.Character{actor: in.Actor},
		order:      []string{actor},
	}
	if err := loadCourier(cast, in.Game); err != nil {
		return nil, fmt.Errorf("inform attack: %w", err)
	}
	return &preview{in: in, cast: cast, held: cast.courier.heldBy(actor)}, nil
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

// against is the actor's rows and the candidate's seen rows for target.
//
// Errors: [ErrNoGame], [ErrLegacyHeld] from what target was seen holding;
// an information frame that fails validation.
func (p *preview) against(target string) (mine, theirs []status.Row, err error) {
	frame, err := p.frame(target)
	if err != nil {
		return nil, nil, err
	}
	seen, known, refused, err := p.seenHolding(target)
	if err != nil {
		return nil, nil, err
	}
	in := &statusAttackInput{Frame: frame, Attack: p.in.Attack, Cast: p.cast}
	attackEvent, err := statusAttackEvent(in)
	if err != nil {
		return nil, nil, err
	}
	attackedEvent, err := statusAttackedEvent(in)
	if err != nil {
		return nil, nil, err
	}
	attack := previewAsk(p.held, attackEvent)
	attacked := previewAsk(seen, attackedEvent)
	mode := generic.Value("")
	if known && len(refused) == 0 {
		mode = settledMode(attack, attacked)
	}

	actor := p.in.Actor.GetID()
	mine = append(status.Rows(actor, p.held, attack),
		status.Rows(actor, p.held, previewAsk(p.held, p.attackerEvent(status.Damage, frame, mode)))...)
	theirs = append(status.Rows(target, seen, attacked), refused...)
	for _, e := range p.damagedEvents(frame, mode) {
		theirs = append(theirs, status.Rows(target, seen, previewAsk(seen, e))...)
	}
	return mine, theirs, nil
}

// seenHolding is what target was seen holding, each status given again from
// the game by its id under the link it was seen with. known is false when
// target was not sighted or its sighting observed nothing of what it holds.
// refused holds one depending row for each seen status the game cannot give
// from its id alone.
//
// Errors: [ErrLegacyHeld] for a sighting naming a condition; [ErrNoGame] for
// a sighting naming a status with no game.
func (p *preview) seenHolding(target string) (held status.Held, known bool, refused []status.Row, err error) {
	var sighting *encounter.ConditionSet
	for _, member := range p.in.Observed.Members {
		if string(member.ID) == target {
			sighting, known = member.Conditions, member.Conditions != nil
		}
	}
	if !known {
		return nil, false, nil, nil
	}
	prefix := status.RefOf("").String()
	for _, key := range sighting.Conditions {
		id, ok := strings.CutPrefix(key.ConditionRef, prefix)
		if !ok {
			return nil, false, nil, fmt.Errorf("%w: %q was seen holding %s", ErrLegacyHeld, target, key.ConditionRef)
		}
		if p.in.Game == nil {
			return nil, false, nil, fmt.Errorf("%w: %q was seen holding %s", ErrNoGame, target, key.ConditionRef)
		}
		given, err := p.in.Game.Give(&status.GiveInput{ID: id})
		if err != nil {
			refused = append(refused, status.Row{
				Who: target, Status: id, Title: id, State: generic.Depends,
				Why: fmt.Sprintf("what it does was set when it was given: %v", err),
			})
			continue
		}
		st := given.Status
		st.Link = key.SourceID
		held = append(held, st)
	}
	return held, true, refused, nil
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
// answer that would push the mode depends.
func settledMode(said ...[]status.Answer) generic.Value {
	var pushes []status.Mode
	for _, answers := range said {
		for _, a := range answers {
			modes := status.Of[status.Mode](a.Do)
			switch a.State {
			case generic.Applies:
				pushes = append(pushes, modes...)
			case generic.Depends:
				if len(modes) > 0 {
					return ""
				}
			}
		}
	}
	return status.Cancel(pushes)
}
