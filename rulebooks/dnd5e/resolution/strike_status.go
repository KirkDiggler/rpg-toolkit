// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// strike_status.go is the strike on the statuses path (courier plan R6): the
// attack raised at the statuses each participant holds, in the order the
// rulebook writes on declares_attack —
//
//  1. Wield, asked while the attack is assembled ([status.UseOf]);
//  2. declares_attack, heard by the attacker (its own sanctuary ends);
//  3. attacked, heard by the target: a Stop there (sanctuary's failed save)
//     is the Warded outcome, and the attacker never hears attack;
//  4. attack, heard by the attacker (its CritRange read through FillFor;
//     true strike and helped spent here);
//  5. attack_proceeds, heard by the target, only when nothing stopped the
//     attack (guiding bolt spent, warding flare offered), so a warded
//     attack spends nothing;
//  6. other_attacked, heard by every other participant a status of hers
//     listens on it ([heldListens]), never the attacker,
//     after attack_proceeds so a protector's reaction is never spent on an
//     attack a ward stopped (protection's Mode goes on the attacker's roll);
//     a bystander whose status cannot answer is refused alone
//     ([courier.hearBystander]);
//  7. the d20 ([courier.rollTest]), then rolled, heard by the attacker,
//     and other_rolled, heard by every other participant a status of hers
//     listens on it, in cast order
//     ([courier.afterTheRoll]: Cutting Words), before the test settles;
//  8. the hit settled with [pendingTest] CritFrom; on a hit, hit, heard by
//     the target: a Stop cancels the hit, and the armor class is read again
//     and the hit settled again;
//  9. damage ([strikeMachine.statusRollBlow]): damage, damaged per
//     component, dropped_to_zero if lethal, hurt.
//
// The attack chain, the post-roll and post-hit chains and the sanctuary
// ward are not published on this path. An offer the door's chooser does
// not answer pauses the strike as [PauseStatusOffer] ([machineStrikeStatus]);
// the resume carries the frozen courier on and goes on from the phase it
// froze in.

// machineStrikeStatus is the strike frozen at a status's offer.
const machineStrikeStatus = "strike.status_offer"

func init() {
	resumers[machineStrikeStatus] = resumeStrikeStatus
}

// strikePhase is the point a strike on the statuses path has reached.
type strikePhase string

const (
	// strikeDeclares is declares_attack, heard by the attacker.
	strikeDeclares strikePhase = "declares_attack"
	// strikeAttacked is attacked, heard by the target.
	strikeAttacked strikePhase = "attacked"
	// strikeAttack is attack, heard by the attacker.
	strikeAttack strikePhase = "attack"
	// strikeProceeds is attack_proceeds, heard by the target once nothing
	// stopped the attack: where an attack made against it spends a status
	// (guiding bolt) and warding flare offers.
	strikeProceeds strikePhase = "attack_proceeds"
	// strikeOthers is other_attacked, heard by each other participant in
	// cast order.
	strikeOthers strikePhase = "other_attacked"
	// strikeDie is the d20, thrown.
	strikeDie strikePhase = "die"
	// strikeRolled is the after-the-roll moment: rolled, heard by the
	// attacker (other 0), then other_rolled, heard by each other
	// participant in cast order (other i, the i-th; [courier.afterTheRoll]).
	strikeRolled strikePhase = "rolled"
	// strikeHit is hit, heard by the target.
	strikeHit strikePhase = "hit"
	// strikeDamage is damage, heard by the attacker once per blow.
	strikeDamage strikePhase = "damage"
)

// strikeBeforeTheDie is the strike's phases before the d20, in the order
// [strikeMachine.statusAbsorb] raises them. The preview asks in this order
// ([preview.questions]), and a test walks both against it, so the two
// cannot drift.
var strikeBeforeTheDie = []strikePhase{strikeDeclares, strikeAttacked, strikeAttack, strikeProceeds, strikeOthers}

// frozenStrikeStatus is a strike on the statuses path stopped at an offer:
// the strike's input, the phase it froze in (and, in other_attacked, the
// participant it had reached), its pending test and blow, the outcome so
// far, the turn's price of a yes and the courier.
type frozenStrikeStatus struct {
	AttackerID  string                             `json:"attacker_id"`
	TargetID    string                             `json:"target_id"`
	Definition  combatActions.Definition           `json:"definition"`
	Opportunity bool                               `json:"opportunity,omitempty"`
	Imposed     []dnd5eEvents.AttackModifierSource `json:"imposed,omitempty"`
	Phase       strikePhase                        `json:"phase"`
	Other       int                                `json:"other,omitempty"`
	Test        *pendingTest                       `json:"test"`
	Blow        *pendingBlow                       `json:"blow,omitempty"`
	Save        *openTest                          `json:"save,omitempty"`
	Landing     *pendingBlow                       `json:"landing,omitempty"`
	HP          int                                `json:"hp,omitempty"`
	Primary     int                                `json:"primary"`
	Outcome     StrikeOutcome                      `json:"outcome"`
	Cost        *Cost                              `json:"cost,omitempty"`
	Courier     *frozenCourier                     `json:"courier"`
}

// statusStrike is the statuses path's own state on a strike machine.
type statusStrike struct {
	phase   strikePhase
	other   int
	pending *pendingTest
	blow    *pendingBlow
	// primary is the index of the weapon's own component in blow, or -1.
	primary int
	// save is the target's save against what the hit gives, once asked
	// ([strikeOnHitSave]).
	save *openTest
	// landing and hp are the blow pending at the target's dropped_to_zero
	// and its hit points before it ([strikeDropped]).
	landing *pendingBlow
	hp      int
	// continued is a strike resumed at its target's hurt: the blow was
	// told by the output that paused, so this call reports only what
	// came after ([strikeMachine.reported]).
	continued bool

	// frozen and answer are a resumed strike's frozen half and the answer
	// it came back with.
	frozen *frozenStrikeStatus
	answer Answer
	// gateFrom is how many saves this call had told when the strike's
	// hearings before its die began, or last joined: a save told since
	// then gated the swing ([Participants.gateSaves]). It is this call's
	// alone and is never frozen.
	gateFrom int
}

// resumeStrikeStatus finishes a strike frozen at a status's offer. The
// frozen price must be the pause's.
//
// Errors: a blob this build cannot read, or a price that is not the
// pause's ([ErrBadFrozen]).
func resumeStrikeStatus(h frozenHeader, in *ResumeInput) (Machine, error) {
	var frozen frozenStrikeStatus
	if err := decodeState(h, &frozen); err != nil {
		return nil, err
	}
	if err := samePrice(frozen.Cost, in.Pause.Cost); err != nil {
		return nil, err
	}
	if frozen.Test == nil || frozen.Courier == nil {
		return nil, fmt.Errorf("%w: a strike frozen with no test or no courier", ErrBadFrozen)
	}
	if err := frozen.Test.checkFrozen(); err != nil {
		return nil, err
	}
	if frozen.Save != nil {
		if err := frozen.Save.Test.checkFrozen(); err != nil {
			return nil, err
		}
	}
	if err := frozen.Courier.checkChooser(); err != nil {
		return nil, err
	}
	if (frozen.Phase == strikeDropped) != (frozen.Landing != nil) {
		return nil, fmt.Errorf("%w: a strike frozen at %q with a pending blow, or at its target's dropped_to_zero without one",
			ErrBadFrozen, frozen.Phase)
	}
	m := newStrikeMachine(&StrikeInput{
		AttackerID:  frozen.AttackerID,
		TargetID:    frozen.TargetID,
		Definition:  frozen.Definition,
		Opportunity: frozen.Opportunity,
		Imposed:     frozen.Imposed,
		Roller:      in.Roller,
		Chooser:     in.Chooser,
	})
	m.status = &statusStrike{frozen: &frozen, answer: in.Answer}
	return m, nil
}

// statusStart is Start on the statuses path: the preflight, the Wield
// question, and the first step, which raises the attack (fresh) or carries
// the frozen courier on with the answer (resumed). Nothing is heard before
// the first step runs, so a strike the door refuses changes nothing.
//
// Errors: the preflight's; the Wield question's.
func (m *strikeMachine) statusStart(ctx context.Context, cast *Participants) (Step, error) {
	if err := m.preflight(ctx, cast); err != nil {
		return nil, err
	}
	if err := m.statusWield(cast); err != nil {
		return nil, err
	}
	if err := m.statusOnHitCarried(); err != nil {
		return nil, err
	}
	c := cast.courier
	c.chooser = m.in.Chooser
	c.useRoller(m.in.Roller)
	if m.status == nil {
		m.status = &statusStrike{phase: strikeDeclares, primary: -1, gateFrom: len(cast.saved)}
		return Gather{name: "attack, heard", run: m.statusRun}, nil
	}
	return Gather{name: "attack, resumed", run: m.statusResume}, nil
}

// statusResume takes a frozen strike up again: a yes that lands pays the
// turn's price at the door ([payIfLands]), the courier carries on with the answer, and what it gathered
// joins the phase the strike froze in.
func (m *strikeMachine) statusResume(ctx context.Context, bus events.EventBus) (Step, error) {
	frozen := m.status.frozen
	st := m.status
	st.phase, st.other, st.pending, st.blow, st.primary = frozen.Phase, frozen.Other, frozen.Test, frozen.Blow, frozen.Primary
	st.save, st.landing, st.hp = frozen.Save, frozen.Landing, frozen.HP
	st.frozen = nil
	st.gateFrom = len(m.cast.saved)
	m.outcome = frozen.Outcome
	if err := payIfLands(ctx, frozen.Cost, frozen.Courier, st.answer, m.cast); err != nil {
		return nil, err
	}
	if st.phase == strikeOnHitSave {
		return m.statusResumeOnHit(ctx, frozen.Courier)
	}
	if st.phase == strikeDropped {
		return m.statusResumeDropped(ctx, frozen.Courier)
	}
	if st.phase == strikeHurt {
		// The blow landed before the pause and was told by the output
		// that paused; the hurt hearing is carried on, then what the hit
		// gives, and only that is told here.
		st.continued = true
		if _, err := m.cast.courier.resume(ctx, frozen.Courier, st.answer); err != nil {
			return m.statusPaused(err)
		}
		return m.givenOnHit()
	}
	joined, err := m.cast.courier.resume(ctx, frozen.Courier, st.answer)
	if err != nil {
		return m.statusPaused(err)
	}
	next, err := m.statusAbsorb(ctx, bus, joined)
	if err != nil {
		return nil, err
	}
	if _, on := next.(nextPhase); !on {
		return next, nil
	}
	return m.statusRun(ctx, bus)
}

// statusRun raises the strike's events from the phase it has reached until
// the strike ends or reaches the target step.
func (m *strikeMachine) statusRun(ctx context.Context, bus events.EventBus) (Step, error) {
	for {
		answers, err := m.statusHear(ctx)
		if err != nil {
			return m.statusPaused(err)
		}
		next, err := m.statusAbsorb(ctx, bus, answers)
		if err != nil {
			return nil, err
		}
		if _, on := next.(nextPhase); !on {
			return next, nil
		}
	}
}

// statusParts are the parts of the attack a step may name.
func (m *strikeMachine) statusParts() map[string][]string {
	return map[string][]string{"attacker": {m.in.AttackerID}, "target": {m.in.TargetID}}
}

// statusAttackInput is the input every attack event is built from.
func (m *strikeMachine) statusAttackInput(ctx context.Context) (*statusAttackInput, error) {
	frame, err := m.attackRollFrame(ctx)
	if err != nil {
		return nil, err
	}
	return &statusAttackInput{Frame: frame, Attack: m.attack, Cast: m.cast, Spends: m.spends()}, nil
}

// spends is what this strike spends, as the fact spends says it
// (rpg-project#2060): read from its definition's own price
// ([combatActions.Definition.SpentCapacity]), the price the gate charges, so
// a flurry strike says flurry_strike and the Attack action's swing attack.
// An opportunity attack spends the reaction, never a banked capacity: none,
// whatever the definition the host handed in is priced at. A price that
// spends two banked capacities names none truly, and spends is left out
// (""): a status that asks it is refused rather than told something false.
func (m *strikeMachine) spends() generic.Value {
	if m.in.Opportunity {
		return status.NoCapacity
	}
	spent, err := m.in.Definition.SpentCapacity()
	switch {
	case err != nil:
		return ""
	case spent == combat.CapacityNone:
		return status.NoCapacity
	}
	return generic.Value(spent)
}

// statusOthers is every participant but the attacker and the target, in
// cast order: who hears other_attacked.
func (m *strikeMachine) statusOthers() []string {
	var out []string
	for _, id := range m.cast.order {
		if id != m.in.AttackerID && id != m.in.TargetID {
			out = append(out, id)
		}
	}
	return out
}

// statusHear raises the current phase's event at its holder and returns
// what came back; a phase that hears nothing returns nothing.
//
// Errors: an event that cannot be built; whatever the hearing returns, a
// [courierPaused] included.
func (m *strikeMachine) statusHear(ctx context.Context) ([]sourced, error) {
	st := m.status
	c := m.cast.courier
	var holder string
	var event generic.Event
	switch st.phase {
	case strikeDie:
		return nil, nil
	case strikeDamage:
		return m.statusHearDamage(ctx)
	case strikeOthers:
		others := m.statusOthers()
		if st.other >= len(others) {
			return nil, nil
		}
		in, err := m.statusAttackInput(ctx)
		if err != nil {
			return nil, err
		}
		holder := others[st.other]
		h, err := c.hearBystander(ctx, holder, status.OtherAttacked, m.statusParts(), func() (generic.Event, error) {
			return statusOtherAttackedEvent(in, holder)
		})
		if err != nil {
			return nil, err
		}
		return h.Answers, nil
	case strikeRolled:
		in, err := m.statusAttackInput(ctx)
		if err != nil {
			return nil, err
		}
		base, err := statusAttackEvent(in)
		if err != nil {
			return nil, err
		}
		h, _, err := c.afterTheRoll(ctx, rolledD20{
			Kind: status.RollAttack, Roller: m.in.AttackerID, Base: base, Face: st.pending.Die.Face, Parts: m.statusParts(),
		}, st.other)
		if err != nil {
			return nil, err
		}
		return h.Answers, nil
	default:
		in, err := m.statusAttackInput(ctx)
		if err != nil {
			return nil, err
		}
		holder, event, err = m.statusAttackEvent(in)
		if err != nil {
			return nil, err
		}
	}
	h, err := c.hear(ctx, courierEvent{Holder: holder, Event: event, Parts: m.statusParts()})
	if err != nil {
		return nil, err
	}
	return h.Answers, nil
}

// statusAttackEvent is the holder and event of the phases heard by the
// attacker or the target.
func (m *strikeMachine) statusAttackEvent(in *statusAttackInput) (string, generic.Event, error) {
	st := m.status
	switch st.phase {
	case strikeDeclares:
		e, err := statusDeclaresAttackEvent(in)
		return m.in.AttackerID, e, err
	case strikeAttacked:
		e, err := statusAttackedEvent(in)
		return m.in.TargetID, e, err
	case strikeAttack:
		e, err := statusAttackEvent(in)
		return m.in.AttackerID, e, err
	case strikeProceeds:
		e, err := statusAttackProceedsEvent(in)
		return m.in.TargetID, e, err
	case strikeHit:
		e, err := statusHitEvent(in, m.outcome.Critical)
		return m.in.TargetID, e, err
	}
	return "", generic.Event{}, fmt.Errorf("%w: a strike has no phase %q", ErrBadStep, st.phase)
}

// nextPhase is what [strikeMachine.statusAbsorb] returns to have the next
// phase raised; it never leaves the strike.
type nextPhase struct{}

// isStep marks nextPhase a step, so statusAbsorb has one return for both.
func (nextPhase) isStep() {}

// statusAbsorb joins what the current phase's hearing brought back and
// moves the strike on. It returns a step when the strike ends here or goes
// on to the target step, and [nextPhase] to raise the next phase.
//
// Errors: [ErrAnswerOutOfPlace]; the d20's; an armor class that cannot be
// read.
func (m *strikeMachine) statusAbsorb(ctx context.Context, bus events.EventBus, answers []sourced) (Step, error) {
	st := m.status
	switch st.phase {
	case strikeDeclares, strikeAttacked, strikeAttack, strikeProceeds, strikeOthers:
		if st.pending == nil {
			ac, err := m.statusArmorClass()
			if err != nil {
				return nil, err
			}
			st.pending = newPendingTest(status.RollAttack, m.in.AttackerID, ac)
			if err := m.statusDoorModes(ctx); err != nil {
				return nil, err
			}
		}
		if err := st.pending.join(answers, phaseBeforeDie); err != nil {
			return nil, err
		}
		// A save told in a hearing before the die decided whether the
		// swing was made.
		st.gateFrom = m.cast.gateSaves(st.gateFrom)
		if st.pending.Stopped != nil {
			return m.statusStopped(*st.pending.Stopped), nil
		}
		switch st.phase {
		case strikeDeclares:
			st.phase = strikeAttacked
		case strikeAttacked:
			st.phase = strikeAttack
		case strikeAttack:
			st.phase = strikeProceeds
		case strikeProceeds:
			st.phase, st.other = strikeOthers, 0
		case strikeOthers:
			if st.other >= len(m.statusOthers()) {
				st.phase = strikeDie
			} else {
				st.other++
			}
		}
		return nextPhase{}, nil
	case strikeDie:
		src := dnd5eEvents.RollSource{
			Ref: cloneCoreRef(&m.in.Definition.Ref), Name: m.in.Definition.Name, SourceID: m.in.AttackerID,
		}
		// The sheet's bonus is named as the legacy strike names it: by the
		// attack's definition, with no holder.
		bonus := dnd5eEvents.RollSource{Ref: cloneCoreRef(&m.in.Definition.Ref), Name: m.in.Definition.Name}
		if err := m.cast.courier.rollTest(ctx, st.pending, src, bonus, m.attack.AttackBonus); err != nil {
			return nil, fmt.Errorf("roll attack: %w", err)
		}
		st.phase, st.other = strikeRolled, 0
		return nextPhase{}, nil
	case strikeRolled:
		if err := st.pending.join(answers, phaseAfterDie); err != nil {
			return nil, err
		}
		// The roller has heard rolled (st.other 0); each bystander hears
		// other_rolled in turn ([courier.afterTheRoll]) before the test
		// settles, so a cut lands before the outcome is decided.
		if st.other < len(m.cast.courier.rollBystanders(m.in.AttackerID)) {
			st.other++
			return nextPhase{}, nil
		}
		if err := m.cast.courier.settleTest(ctx, st.pending); err != nil {
			return nil, err
		}
		m.statusSettle()
		if !m.outcome.Hit {
			return Done{Outcome: m.reported()}, nil
		}
		st.phase = strikeHit
		return nextPhase{}, nil
	case strikeHit:
		if err := st.pending.join(answers, phaseAfterHit); err != nil {
			return nil, err
		}
		if st.pending.Stopped != nil {
			m.outcome.Hit, m.outcome.Critical = false, false
			return Done{Outcome: m.reported()}, nil
		}
		ac, err := m.statusArmorClass()
		if err != nil {
			return nil, err
		}
		if ac != st.pending.Against {
			st.pending.Against = ac
			m.statusSettle()
			if !m.outcome.Hit {
				return Done{Outcome: m.reported()}, nil
			}
		}
		return m.statusRollBlow(ctx, bus)
	case strikeDamage:
		return m.statusDealBlow(ctx, bus, answers)
	}
	return nil, fmt.Errorf("%w: a strike has no phase %q", ErrBadStep, st.phase)
}

// statusSettle records the thrown test on the outcome and decides the hit:
// a natural 20 always hits, a natural 1 always misses, everything between
// is the total against the armor class; a hit is critical at the test's
// CritFrom or above. The crit range widens which hits crit, never which
// rolls hit.
func (m *strikeMachine) statusSettle() {
	t := m.status.pending
	face := t.Die.Face
	m.outcome.AttackerID, m.outcome.TargetID = m.in.AttackerID, m.in.TargetID
	m.outcome.Roll, m.outcome.Total, m.outcome.TargetAC = face, t.Die.Total, t.Against
	m.outcome.Calculation = dnd5eEvents.CloneRollCalculation(t.Die.Calc)
	switch face {
	case 20:
		m.outcome.Hit = true
	case 1:
		m.outcome.Hit = false
	default:
		m.outcome.Hit = t.Die.Total >= t.Against
	}
	m.outcome.Critical = m.outcome.Hit && face >= t.CritFrom
}

// statusArmorClass is the target's armor class as the strike reads it:
// the sheet's, with what the target's statuses answer to armor_class
// ([Participants.armorClass]), read before the die and again after hit.
//
// Errors: [Participants.armorClass]'s, naming the target.
func (m *strikeMachine) statusArmorClass() (int, error) {
	ac, err := m.cast.armorClass(m.in.TargetID)
	if err != nil {
		return 0, fmt.Errorf("armor class of target %s: %w", m.in.TargetID, err)
	}
	return ac.Total, nil
}

// statusDoorModes puts the door's own advantage and disadvantage on the
// pending test: a target beyond normal range, the caller's imposed sources,
// and what sight says ([applySightAttackModifiers]). None is a status.
//
// Errors: the frame's; an unknown sight.
func (m *strikeMachine) statusDoorModes(ctx context.Context) error {
	frame, err := m.attackRollFrame(ctx)
	if err != nil {
		return err
	}
	scratch := dnd5eEvents.AttackChainEvent{AttackerID: m.in.AttackerID, TargetID: m.in.TargetID}
	if m.longRange {
		scratch.DisadvantageSources = append(scratch.DisadvantageSources, dnd5eEvents.AttackModifierSource{
			SourceRef: cloneCoreRef(&m.in.Definition.Ref), SourceID: m.in.AttackerID, Reason: "target is beyond normal range",
		})
	}
	for _, imposed := range m.in.Imposed {
		scratch.DisadvantageSources = append(scratch.DisadvantageSources, dnd5eEvents.AttackModifierSource{
			SourceRef: cloneCoreRef(imposed.SourceRef), SourceID: imposed.SourceID, Reason: imposed.Reason,
		})
	}
	if err := applySightAttackModifiers(frame, &scratch, m.in.AttackerID, m.in.TargetID, m.sourceRef); err != nil {
		return err
	}
	t := m.status.pending
	t.GrantedBy = attackRollSources(scratch.AdvantageSources)
	t.ImposedBy = attackRollSources(scratch.DisadvantageSources)
	return nil
}

// statusStopped is the strike stopped before its d20 by the status by: the
// Warded outcome, naming whoever gave that status (sanctuary's caster) and,
// when the status asked the attacker a save that stopped it, the save.
func (m *strikeMachine) statusStopped(by heldSource) Step {
	c := m.cast.courier
	ward := &WardOutcome{SourceID: c.sourceOf(by)}
	if saved := c.lastSave(by, m.in.AttackerID); saved != nil {
		ward.Ability = saved.Ability
		ward.Save = savingThrowOf(saved.Test)
		m.cast.wardSaveTold(m.in.AttackerID, status.RefOf(by.Status).String())
	}
	m.outcome = StrikeOutcome{AttackerID: m.in.AttackerID, TargetID: m.in.TargetID, Warded: ward}
	return Done{Outcome: m.reported()}
}

// savingThrowOf is a thrown save as the story tells it.
func savingThrowOf(t *pendingTest) *saves.SavingThrowResult {
	if t == nil || t.Die == nil {
		return nil
	}
	return &saves.SavingThrowResult{
		Roll: t.Die.Face, Total: t.Die.Total, DC: t.Against, Success: t.passed(),
		IsNat1: t.Die.Face == 1, IsNat20: t.Die.Face == 20,
		Calculation: dnd5eEvents.CloneRollCalculation(t.Die.Calc),
	}
}

// statusWield asks the attacker's statuses [status.Wield] while the attack
// is assembled and applies what they answer ([status.UseOf]) to a copy of
// the attack: the best of the offered abilities and the profile's own (the
// attack bonus moves by the difference), and the dice the last Use sets on
// the weapon's own damage. Magical is not read: nothing on this path reads
// a weapon's magic yet.
//
// Errors: the event's; [ErrStatusCannotAnswer]; an offered ability the
// attacker's numbers do not have ([ErrBadStep]).
func (m *strikeMachine) statusWield(cast *Participants) error {
	attack, err := wieldedProfile(cast, m.in.AttackerID, m.in.Definition)
	if err != nil {
		return err
	}
	m.attack = attack
	return nil
}

// wielded is one attack as its wielder's statuses wield it: the attack,
// its die and ability changed, and what the wielder's own statuses add at
// its rolls whatever the target ([heldBonuses]).
type wielded struct {
	attack *combatActions.AttackProfile
	held   []heldBonus
}

// wieldedAttack is definition's attack as wielder's statuses wield it:
// the wielder is asked Wield ([statusWieldEvent]) and what its statuses
// answer with Use ([status.UseOf]) changes the attack: the best of the
// attack's own ability and the abilities the one offering status lets it
// swing with (two statuses offering differently are refused, never
// chosen between here), the bonus following the modifier, and the
// primary damage's dice, as the rulebook decides them from the weapon's
// own ([status.Use.DamageDice]: a replacement die, then an at-least die
// such as Martial Arts' if it is higher). With no Use answered it is definition's attack
// as it is. A strike swings it ([strikeMachine.statusWield]) and a
// character's projection shows it ([projectCharacterOn]), so the two
// cannot disagree.
//
// Errors: the Wield question's; two statuses offering different abilities
// or dice ([status.ErrUseConflict], its Error the player's words); a status
// whose answer reads a number the wielder does not have, such as Martial
// Arts' monk level on a creature with none ([status.ErrNoNumber], its Error
// the player's words: [unreadableStatus]); a Use naming an ability the
// wielder has no modifier for, or dice the rulebook cannot read
// ([ErrBadStep]).
func wieldedAttack(cast *Participants, wielder string, definition combatActions.Definition) (wielded, error) {
	attack, err := wieldedProfile(cast, wielder, definition)
	if err != nil {
		return wielded{}, err
	}
	held, err := heldBonuses(cast, wielder, attack)
	if err != nil {
		return wielded{}, err
	}
	return wielded{attack: attack, held: held}, nil
}

// wieldedProfile is definition's attack with what the wielder's statuses
// answer to Wield worked in: [wieldedAttack]'s die and ability.
//
// Errors: [wieldedAttack]'s, but those of [heldBonuses].
func wieldedProfile(cast *Participants, wielder string, definition combatActions.Definition) (*combatActions.AttackProfile, error) {
	e, err := statusWieldEvent(cast, wielder, definition.Attack)
	if err != nil {
		return nil, err
	}
	said, err := cast.courier.ask(courierEvent{Holder: wielder, Event: e})
	if err != nil {
		return nil, err
	}
	held := cast.courier.heldBy(wielder)
	var uses []status.SourcedUse
	var links []string
	for _, s := range said {
		if u, ok := s.Do.(status.Use); ok {
			title := s.Title
			if title == "" {
				title = status.TitleOf(held, s.Status)
			}
			uses = append(uses, status.SourcedUse{Status: s.Status, Title: title, Use: u})
			links = append(links, s.Link)
		}
	}
	if len(uses) == 0 {
		return definition.Attack, nil
	}
	use, err := status.UseOf(uses)
	var conflict *status.UseConflict
	if errors.As(err, &conflict) {
		return nil, newUseRefused(wielder, conflict, uses, links)
	}
	if err != nil {
		return nil, err
	}
	attack := definition.Clone().Attack
	if attack.Ability != nil && len(use.Ability) > 0 {
		numbers := statusHolderNumbers(cast, wielder)
		best := *attack.Ability
		for _, a := range use.Ability {
			modifier, ok := numbers[string(a)+"_mod"]
			if !ok {
				return nil, fmt.Errorf("%w: %s wields with %q, which it has no modifier for", ErrBadStep, wielder, a)
			}
			if modifier > best.Modifier {
				best = combatActions.AbilityContribution{Ability: abilities.Ability(a), Modifier: modifier}
			}
		}
		attack.AttackBonus += best.Modifier - attack.Ability.Modifier
		attack.Ability = &best
	}
	for i := range attack.Damage {
		if attack.Damage[i].HasProperty(primaryDamageProperty) {
			dice, err := use.DamageDice(attack.Damage[i].Dice)
			if err != nil {
				return nil, fmt.Errorf("%w: %s wields %s: %w", ErrBadStep, wielder, definition.Ref.String(), err)
			}
			attack.Damage[i].Dice = dice
			break
		}
	}
	return attack, nil
}

// useRefused is a [*status.UseConflict] over one wielder's swing, with the
// copies that compete as a player reads them ([useRefused.refusedSteps]).
// Its Error is the conflict's own words and it unwraps to the conflict, so
// errors.Is and errors.As find [status.ErrUseConflict] and the
// [*status.UseConflict] as before.
type useRefused struct {
	conflict *status.UseConflict
	steps    []RefusedStep
}

// newUseRefused is conflict over wielder's swing, told as one step per
// competing copy (a status's own answers that disagree are one copy): its
// title, what it offers in words ([status.SayDo]), and the conflict as why.
// uses are what was weighed and links each one's copy's link, by index.
func newUseRefused(wielder string, conflict *status.UseConflict, uses []status.SourcedUse, links []string) *useRefused {
	r := &useRefused{conflict: conflict}
	why := conflict.Error()
	for _, side := range []status.SourcedUse{conflict.First, conflict.Second} {
		link := ""
		if i := slices.IndexFunc(uses, func(u status.SourcedUse) bool {
			return u.Status == side.Status && u.Title == side.Title && status.SayDo(u.Use) == status.SayDo(side.Use)
		}); i >= 0 {
			link = links[i]
		}
		if slices.ContainsFunc(r.steps, func(s RefusedStep) bool { return s.Status == side.Status && s.Link == link }) {
			continue
		}
		name := side.Title
		if name == "" {
			name = side.Status
		}
		r.steps = append(r.steps, RefusedStep{
			Holder: wielder, Status: side.Status, Name: name, Link: link, Step: status.SayDo(side.Use), Why: why,
		})
	}
	return r
}

func (r *useRefused) Error() string { return r.conflict.Error() }

// Unwrap is the conflict.
func (r *useRefused) Unwrap() error { return r.conflict }

// refusedSteps is the refusal as a player reads it.
func (r *useRefused) refusedSteps() []RefusedStep { return r.steps }

// refusalKind is [RefusedConflict].
func (r *useRefused) refusalKind() RefusalKind { return RefusedConflict }

// statusPaused freezes the strike when err is the courier stopping for an
// offer, and returns every other error as it is.
//
// Errors: err; a state that cannot be written ([ErrBadFrozen]).
func (m *strikeMachine) statusPaused(err error) (Step, error) {
	var stop *courierPaused
	if !errors.As(err, &stop) {
		return nil, err
	}
	st := m.status
	f, err := m.cast.courier.freeze(stop)
	if err != nil {
		return nil, err
	}
	frozen, err := writeFrozen(machineStrikeStatus, stop.kind, frozenStrikeStatus{
		AttackerID: m.in.AttackerID, TargetID: m.in.TargetID, Definition: m.in.Definition.Clone(),
		Opportunity: m.in.Opportunity, Imposed: m.in.Imposed,
		Phase: st.phase, Other: st.other, Test: st.pending, Blow: st.blow, Primary: st.primary, Save: st.save,
		Landing: st.landing, HP: st.hp,
		Outcome: m.outcome, Cost: stop.cost, Courier: f,
	})
	if err != nil {
		return nil, err
	}
	asked := st.pending
	if st.phase == strikeOnHitSave {
		asked = st.save.Test
	}
	ask := askAt(stop.ask, asked)
	pause := Pause{Kind: stop.kind, Ask: ask, Cost: stop.cost, Frozen: frozen}
	if st.phase == strikeHurt && !st.continued {
		// The blow has landed: the hit, its damage and what it made the
		// target do so far are told at the pause, not again on the resume.
		// A strike already resumed past its hit told it in the call that
		// first paused, and settles nothing new before pausing again.
		pause.settled = m.reported()
	}
	return pause, nil
}

// statusFrame is the frame the blow is dealt under: the attack-roll frame
// with Advantage the pending test's mode, kept as the strike's execution
// frame so every later read agrees.
//
// Errors: the attack-roll frame's.
func (m *strikeMachine) statusFrame(ctx context.Context) (contributions.Frame, error) {
	if m.frame != nil {
		return m.frame.Clone(), nil
	}
	frame, err := m.attackRollFrame(ctx)
	if err != nil {
		return contributions.Frame{}, err
	}
	frame.Action.Advantage = contributions.Known(m.status.pending.mode() == status.ModeAdvantage)
	m.frame = &frame
	return frame.Clone(), nil
}
