// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"math"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// effect_check.go: a described effect that waits on a check
// ([combatActions.EffectProfile.Test], rpg-project#2025). The effect's user
// makes the check on the courier's one test road after the door has
// charged; the body (a status or a heal) lands on a pass and nothing lands
// on a fail. The price is spent either way.
//
//   - The check is the rulebook's: the die and modifier are the user's
//     sheet's skill, named as the check door names them
//     ([checkApproachSource]), heard as a check event by the user's
//     statuses, so Guidance and the rest answer it as they answer any
//     check. Nothing here knows what a skill does.
//   - Against a DC, the check passes at the DC.
//   - Against the passive Perception of everyone watching, the watchers
//     are the other participants hostile to the user who see the user,
//     read from the world the call is lent ([LiveWorld]): who watches is a
//     rule and lives here; who is hostile and who sees is the encounter's
//     answer. Each watcher's DC is its passive Perception as its statuses
//     leave it ([status.SheetRead.PassivePerception]), shifted by what the
//     places the user stands in do to that watcher's notice
//     ([noticeDimmed]). One throw is compared with every watcher: a watcher
//     is beaten when the total meets its DC, and the check passes when
//     every watcher is beaten (with none, it passes).
//   - An offer nobody answers during the throw is passed over and told
//     ([courier.throwTest]); pausing there is rpg-project#2026.
//
// Watchers are worked out before the door charges, so a use whose watchers
// cannot be told is refused with nothing spent.

// CheckMade is the check a gated effect's user made, told whole on its
// outcome ([ActivationOutcome.Check]).
type CheckMade struct {
	// Checker is who made the check: the effect's user.
	Checker string
	// Skill is the skill the check rolled.
	Skill skills.Skill
	// Roll is the d20 face kept, and Total the check's total.
	Roll, Total int
	// Calculation is the arithmetic, the die named as the skill with the
	// checker as its source id.
	Calculation *dnd5eEvents.RollCalculation
	// Against is one verdict per watcher, sorted by id, for a check against
	// the watchers' passive scores; empty against a DC and when nobody
	// watches.
	Against []CheckVerdict
	// DC is the number the check was against, for a check against a DC;
	// zero against watchers.
	DC int
	// Passed is whether the effect landed: the DC met, or every watcher
	// beaten, and no status failed the check outright.
	Passed bool
}

// CheckVerdict is how one watcher's passive score fared against a check.
type CheckVerdict struct {
	// Watcher is the watcher's id.
	Watcher string
	// DC is the watcher's passive score, as its statuses leave it and as
	// the places shift it.
	DC int
	// Dimmed is what dimmed this watcher's notice, nil when nothing did.
	Dimmed *CheckDimmed
	// Beaten is whether the total met DC.
	Beaten bool
}

// readsEffectParts refuses, by name, a part of profile this runner does not
// read, so a part the rulebook adds later fails closed rather than being
// ignored ([combatActions.EffectProfile.Parts]). parts is what profile
// carries. A test is read only by its check arm; a test that names none is
// refused. Refusals are [ErrBadAction].
func readsEffectParts(profile combatActions.EffectProfile, parts []combatActions.EffectPart) error {
	for _, part := range parts {
		switch part {
		case combatActions.EffectPartHealing, combatActions.EffectPartStatus:
		case combatActions.EffectPartTest:
			if profile.Test == nil || profile.Test.Check == nil {
				return fmt.Errorf("%w: the effect waits on a test whose kind this runner does not read", ErrBadAction)
			}
		default:
			return fmt.Errorf("%w: the effect carries the part %q, which this runner does not read", ErrBadAction, part)
		}
	}
	return nil
}

// gateWatcher is one watcher of a check against watchers: who, the DC it
// sets, and what dimmed its notice.
type gateWatcher struct {
	id     string
	dc     int
	dimmed *CheckDimmed
}

// watchers reads which arm the gate's check is against
// ([combatActions.CheckAgainst.Arm]) and, against passive scores, who
// watches the user, each with the DC it sets; against a DC, nobody.
// Preflight, before the door charges. Who watches is [watchersOf].
//
// Errors, all [ErrBadAction] but the world's ([watchersOf]'s
// [ErrBadWorld]) or the reads' own: an arm that cannot be read
// (against nothing, or more than one) or that this runner does not read,
// by name; a passive score other than Perception (not read yet); no world
// lent; [watchersOf]'s; a watcher whose sheet, position, statuses or places
// cannot be read.
func (m *effectMachine) watchers(ctx context.Context, cast *Participants) (combatActions.CheckArm, []gateWatcher, error) {
	ref := m.definition.Ref.String()
	arm, err := m.gate.Against.Arm()
	if err != nil {
		return "", nil, fmt.Errorf("%w: %s waits on a check that cannot be read: %v", ErrBadAction, ref, err)
	}
	switch arm {
	case combatActions.CheckArmDC:
		return arm, nil, nil
	case combatActions.CheckArmPassive:
	default:
		return "", nil, fmt.Errorf("%w: %s waits on a check against %q, which this runner does not read", ErrBadAction, ref, arm)
	}
	passive := m.gate.Against.Passive
	if passive.Skill != skills.Perception {
		return "", nil, fmt.Errorf("%w: %s is against a passive %s, which is not read yet", ErrBadAction, ref, skills.Display(passive.Skill))
	}
	live := liveOf(ctx)
	if live == nil {
		return "", nil, fmt.Errorf("%w: %s is a check against passive scores, which needs the world", ErrBadAction, ref)
	}
	room, err := gamectx.RequireRoom(ctx)
	if err != nil {
		return "", nil, err
	}
	ids, err := watchersOf(cast, live, passive.Of, m.actorID, ref)
	if err != nil {
		return "", nil, err
	}
	out := make([]gateWatcher, 0, len(ids))
	for _, id := range ids {
		w, err := m.watcher(cast, room, live, id)
		if err != nil {
			return "", nil, err
		}
		out = append(out, w)
	}
	return arm, out, nil
}

// watchersOf is the one resolver from a passive score's Of word
// ([combatActions.CheckOf], the rulebook's closed list
// [combatActions.CheckOfs]) to the ids it names for user. It reads one
// word, [combatActions.CheckOfWatchers] (the operator's ruling,
// rpg-project#2051 item 1): every other participant not on user's side
// ([LiveWorld.IsAllied]: a neutral guard watches, an ally does not) that
// sees user ([LiveWorld.SeesWithin]), in the cast's sorted order (R4).
// Places are never watchers.
//
// Errors: [ErrBadAction], naming ref, for a word this runner does not read,
// by name; [ErrBadWorld], naming ref and the pair, for a participant whose
// side or whose sight of user the world cannot tell (the definition is
// fine; the world cannot answer).
func watchersOf(cast *Participants, live LiveWorld, word combatActions.CheckOf, user, ref string) ([]string, error) {
	switch word {
	case combatActions.CheckOfWatchers:
	default:
		return nil, fmt.Errorf("%w: %s is against the passive scores of %q, which this runner does not read", ErrBadAction, ref, word)
	}
	c, of := cast.courier, encounter.MemberID(user)
	var out []string
	for _, id := range cast.order {
		if id == user || c.isPlace(id) {
			continue
		}
		allied, known := live.IsAllied(encounter.MemberID(id), of)
		if !known {
			return nil, fmt.Errorf("%w: %s: the world cannot tell whether %q is on %q's side", ErrBadWorld, ref, id, user)
		}
		if allied {
			continue
		}
		sees, known := live.SeesWithin(encounter.MemberID(id), of, math.MaxInt)
		if !known {
			return nil, fmt.Errorf("%w: %s: the world cannot tell whether %q sees %q", ErrBadWorld, ref, id, user)
		}
		if sees {
			out = append(out, id)
		}
	}
	return out, nil
}

// watcher is id as a watcher of the user: its sheet's passive Perception,
// which the sheet reads as its statuses leave it (zero when one takes
// noticing away, [status.SheetRead.PassivePerception]), shifted by what
// the places the user stands in do to its notice at its distance.
//
// Errors: a watcher with no sheet in the call ([ErrBadAction]); a position
// the room does not hold ([ErrBadWorld]); [noticeDimmed]'s.
func (m *effectMachine) watcher(cast *Participants, room spatial.Room, live LiveWorld, id string) (gateWatcher, error) {
	ref := m.definition.Ref.String()
	var sheet int
	if ch, ok := cast.Character(id); ok {
		sheet = ch.PassivePerception()
	} else if mon, ok := cast.Monster(id); ok {
		sheet = mon.PassivePerception()
	} else {
		return gateWatcher{}, fmt.Errorf("%w: %s: the watcher %q has no sheet in this call", ErrBadAction, ref, id)
	}
	c := cast.courier
	w := gateWatcher{id: id, dc: sheet}
	from, ok := room.GetEntityPosition(id)
	if !ok {
		return gateWatcher{}, fmt.Errorf("%w: %s: the watcher %q has no position", ErrBadWorld, ref, id)
	}
	to, ok := room.GetEntityPosition(m.actorID)
	if !ok {
		return gateWatcher{}, fmt.Errorf("%w: %s: %q has no position", ErrBadWorld, ref, m.actorID)
	}
	feet := int(math.Round(room.GetGrid().Distance(from, to))) * encounter.FeetPerCell
	notice := &CheckInput{
		Notice:     &CheckNotice{Observer: id, Passive: true, In: c.heldPlaces(live.PlacesAt(encounter.MemberID(m.actorID))), Feet: feet},
		Approaches: []encounter.CheckApproach{{Ability: string(m.gate.Skill), DC: w.dc}},
	}
	dimmed, isDimmed, err := noticeDimmed(c, m.actorID, notice, m.gate.Skill)
	if err != nil {
		return gateWatcher{}, err
	}
	if isDimmed {
		w.dimmed = &dimmed
		w.dc += dimmed.PassiveShift
	}
	return w, nil
}

// makeCheck throws the gate's check for the user on the courier's test
// road and reads its verdicts against m.watching (or the gate's DC). An
// offer nobody answers is passed over and told.
//
// Errors: a user with no sheet in the call ([ErrBadAction]); the check
// event's; the throw's.
func (m *effectMachine) makeCheck(ctx context.Context, cast *Participants) (*CheckMade, error) {
	gate := m.gate
	var sheet checkSheet
	if ch, ok := cast.Character(m.actorID); ok {
		sheet = ch
	} else if mon, ok := cast.Monster(m.actorID); ok {
		sheet = mon
	} else {
		return nil, fmt.Errorf("%w: %s: %q has no sheet in this call to make its check", ErrBadAction, m.definition.Ref.String(), m.actorID)
	}
	against := gate.Against.DC
	for _, w := range m.watching {
		against = max(against, w.dc)
	}
	approach := encounter.CheckApproach{Ability: string(gate.Skill), DC: against}
	event, err := statusCheckEvent(&statusCheckInput{CheckerID: m.actorID, Approach: approach, Cast: cast})
	if err != nil {
		return nil, err
	}
	ref, name := checkApproachSource(approach, gate.Skill)
	door := &doorTest{
		Kind: status.RollCheck, Roller: m.actorID, Event: event, Against: against,
		Source:   dnd5eEvents.RollSource{Ref: ref, Name: name, SourceID: m.actorID},
		Modifier: sheet.GetSkillModifier(gate.Skill), ModifierSource: dnd5eEvents.RollSource{Ref: ref, Name: name},
		Parts: map[string][]string{"checker": {m.actorID}},
	}
	// What the user's worn gear imposes on the check (plate on Stealth); a
	// watcher's dimmed notice is its own DC's shift, never the user's roll.
	door.Imposed = sheet.CheckImposed(checks.Check{Ability: skills.Ability(gate.Skill), Skill: gate.Skill})
	t, err := cast.courier.throwTest(ctx, door)
	if err != nil {
		return nil, err
	}
	made := &CheckMade{Checker: m.actorID, Skill: gate.Skill, Roll: t.Die.Face, Total: t.Die.Total, Calculation: t.Die.Calc}
	failed := len(t.AutoFail) > 0
	switch m.arm {
	case combatActions.CheckArmDC:
		made.DC = gate.Against.DC
		made.Passed = t.passed()
		return made, nil
	case combatActions.CheckArmPassive:
	default:
		return nil, fmt.Errorf("%w: %s waits on a check against %q, which this runner does not read", ErrBadAction, m.definition.Ref.String(), m.arm)
	}
	made.Passed = !failed
	for _, w := range m.watching {
		beaten := !failed && made.Total >= w.dc
		made.Against = append(made.Against, CheckVerdict{Watcher: w.id, DC: w.dc, Dimmed: w.dimmed, Beaten: beaten})
		made.Passed = made.Passed && beaten
	}
	return made, nil
}

// gated is the step that makes the gate's check and then lands: land's
// step on a pass, with the check on its outcome ([withCheck]); on a fail,
// nothing lands and the use is done with the check alone.
func (m *effectMachine) gated(cast *Participants, land func(ctx context.Context) (Step, error)) Step {
	return Gather{name: "check " + m.definition.Ref.String(), run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		made, err := m.makeCheck(ctx, cast)
		if err != nil {
			return nil, err
		}
		if !made.Passed {
			m.ended = true
			return Done{Outcome: ActivationOutcome{Ability: m.definition.Ref.String(), Check: made}}, nil
		}
		step, err := land(ctx)
		if err != nil {
			return nil, err
		}
		return withCheck(step, made), nil
	}}
}

// withCheck is step with made told on the activation outcome it ends in:
// a gathered step carries it on to the step it yields.
func withCheck(step Step, made *CheckMade) Step {
	switch s := step.(type) {
	case Done:
		if o, ok := s.Outcome.(ActivationOutcome); ok {
			o.Check = made
			s.Outcome = o
		}
		return s
	case Gather:
		run := s.run
		s.run = func(ctx context.Context, bus events.EventBus) (Step, error) {
			next, err := run(ctx, bus)
			if err != nil {
				return nil, err
			}
			return withCheck(next, made), nil
		}
		return s
	}
	return step
}
