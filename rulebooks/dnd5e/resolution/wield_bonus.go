// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"errors"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// wield_bonus.go: what a wielder's own statuses add at the roll, decided
// before any target (rpg-project#2061). Archery's +2 to hit, Rage's and
// Dueling's +2 damage, Two-Weapon Fighting's off-hand modifier: each is a
// bonus the strike adds when it rolls, and none of them reads anything about
// the target or the roll. They are decided here, once, with the wield
// ([wieldedAttack]); a host's row reads them from [WieldAttacks] and the
// strike rolls them from the same answer ([strikeMachine.fromTheWield]).
//
// The line: a bonus is decided here when its effect applies to the attack
// asked with no target and no roll, as an ordinary attack. A fact the target
// or the roll would give is left out of the question, so an effect whose
// when reads one depends here and is left to the strike's own hearing:
//   - the target: Sneak Attack (an ally beside the target, or advantage), a
//     Dodging target, a hurt target, being seen;
//   - the roll: the attack's mode, a critical, the damage rolled (a bonus
//     whose amount reads the damage, or any number this question does not
//     carry, is left to the hearing too);
//
// The question is an ordinary attack, opportunity "no": a row is never an
// opportunity attack. A strike that is one still rolls only what its own
// hearing fired: a bonus on "opportunity: no" was decided here but is not
// heard there, and so is not rolled ([strikeMachine.fromTheWield]).
//
// Why there: a row describes the attack before anyone picks a target or
// rolls, so what it can say truthfully is what holds against every target
// on every roll. What depends on the target or the roll is the row's "more
// on a hit", said from the statuses in their own words, never a number.

// heldBonus is one bonus a wielder's own held status adds at a roll, as the
// wield decided it: Roll is the subject of the roll it joins ([status.Attack]
// for the d20, [status.Damage] for the blow), Source the held status and its
// effect that answered ([sourced.At]) with Do the bonus filled with the
// question's numbers.
type heldBonus struct {
	Roll   generic.Subject
	Source sourced
}

// heldBonusKey names one do of one held status's effects at one roll: the
// same effect heard by the strike has the same key.
type heldBonusKey struct {
	roll                 generic.Subject
	holder, status, link string
	at                   effectAt
}

// key is b's [heldBonusKey].
func (b heldBonus) key() heldBonusKey {
	return heldBonusKey{roll: b.Roll, holder: b.Source.Holder, status: b.Source.Status, link: b.Source.Link, at: *b.Source.At}
}

// heldBonuses is attack's bonuses at both rolls as wielder's own held
// statuses add them before any target ([heldRollEvent]): each status asked
// (never heard: nothing is spent, counted or ended), and each bonus of an
// effect that applies kept, filled with the question's numbers. An effect
// that depends on a fact the question leaves out is not an error here: it
// is the strike's to decide. A bonus whose number the question does not
// carry ([status.ErrNoNumber]) is left to the strike in the same way, where
// the hearing fills it or refuses it as it always has.
//
// Errors: a bonus that cannot be filled for any other reason (a step this
// build cannot read, [ErrBadStep]).
func heldBonuses(cast *Participants, wielder string, attack *combatActions.AttackProfile) ([]heldBonus, error) {
	var out []heldBonus
	for _, roll := range []generic.Subject{status.Attack, status.Damage} {
		e, ok := heldRollEvent(cast, wielder, attack, roll)
		if !ok {
			continue
		}
		c := cast.courier
		held := c.heldBy(wielder)
		if len(held) == 0 {
			return nil, nil
		}
		e = c.numbered(courierEvent{Holder: wielder, Event: e})
		spoke, err := splitAnswers(held, -1, roll, held.Ask(e))
		if err != nil {
			return nil, err
		}
		for _, sp := range spoke {
			for i, d := range sp.dos {
				if _, bonus := d.(status.Bonus); !bonus || sp.at(i) == nil {
					continue
				}
				filled, err := status.FillFor(sp.status, []status.Do{d}, e.Numbers)
				if errors.Is(err, status.ErrNoNumber) {
					continue
				}
				if err != nil {
					return nil, unfilled(wielder, sp.status, string(roll), err)
				}
				one := c.heldSourced(wielder, sp.status, filled[0])
				one.At = sp.at(i)
				out = append(out, heldBonus{Roll: roll, Source: one})
			}
		}
	}
	return out, nil
}

// heldRollEvent is attack as wielder hears it at roll ([status.Attack] or
// [status.Damage]) with no target and no roll, as an ordinary attack: the facts the
// strike's own events carry ([statusAttackerSide], [statusDamageEvent]) that
// are the attack's and the wielder's alone, built by the same makers over a
// frame naming only the wielder and the attack:
//   - the attack's facts ([statusAttackFacts]): ability, reach, by, the
//     attacker, the weapon's facts, and opportunity "no";
//   - the wielder's other hand ([statusOtherHand]) and armor ([statusArmored]);
//   - on damage, the type of the primary damage ([primaryDamage]), the type
//     the strike's blow names first.
//
// Numbers: the wielder's own, ability_mod and, for a weapon attack,
// weapon_die; never damage, which is the roll's. ok is false for an attack
// with no damage asked about damage.
func heldRollEvent(cast *Participants, wielder string, attack *combatActions.AttackProfile, roll generic.Subject) (generic.Event, bool) {
	action := attackActionFacts(attack, false)
	frame := contributions.Frame{Actor: wielder, Target: contributions.Unknown[string](), Action: action}
	facts := statusAttackFacts(frame, attack, cast)
	statusOtherHand(facts, frame, cast)
	statusArmored(facts, cast, wielder)
	numbers := statusHolderNumbers(cast, wielder)
	statusAbilityModifier(numbers, frame)
	primary, hasDamage := primaryDamage(attack)
	if hasDamage && attack.Category == combatActions.AttackCategoryWeapon {
		statusWeaponDie(numbers, primary.Dice)
	}
	if roll == status.Damage {
		if !hasDamage {
			return generic.Event{}, false
		}
		setDamageType(facts, primary.Type)
	}
	return generic.Event{Subject: roll, Facts: facts, Numbers: numbers}, true
}

// fromTheWield is answers, heard by the strike at roll, with every bonus
// its wield already decided taken from the wield ([heldBonuses]): the
// hearing says the effect fired (a status that left before this roll did
// not), and the amount is the wield's, the one a host's row shows. Every
// other answer is as heard.
func (m *strikeMachine) fromTheWield(roll generic.Subject, answers []sourced) []sourced {
	if len(m.held) == 0 {
		return answers
	}
	decided := make(map[heldBonusKey]sourced, len(m.held))
	for _, b := range m.held {
		decided[b.key()] = b.Source
	}
	out := make([]sourced, len(answers))
	for i, a := range answers {
		out[i] = a
		if _, bonus := a.Do.(status.Bonus); !bonus || a.At == nil {
			continue
		}
		k := heldBonusKey{roll: roll, holder: a.Holder, status: a.Status, link: a.Link, at: *a.At}
		if from, ok := decided[k]; ok {
			out[i].Do = from.Do
		}
	}
	return out
}
