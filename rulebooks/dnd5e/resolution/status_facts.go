// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/core"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// status_facts.go is the facts maker: what resolution already knows at an
// attack, a blow, a save, a check, a turn, a cast or a step out of reach,
// turned into the [generic.Event] a held status is asked with — the subject
// from the holder's side, the [generic.Facts] its "when"s read, and the named
// numbers [status.Fill] reads. The courier raises these events.
//
// One law decides every line here (design law 9, ruling R4): a fact the real
// code cannot establish is LEFT OUT — never guessed, never defaulted — so a
// "when" that names it answers Depends with the missing fact named. A fact
// resolution knows to be false is written as its "no" value; only an unknown
// is absent.
//
// Facets that are left out everywhere, and why:
//   - target_holds on any event the rulebook does not say carries it
//     ([statusTargetHolds]): a wield, a save, a turn. The wield-time ask has
//     no target, so a status asking it there depends.
//   - mode on attack and attacked: the mode is what the test settles once
//     every status has answered; it is the courier's to compute from those
//     answers, not a fact the event can carry in. A damage event carries its
//     attack's mode ([statusAttackMode]).
//   - your_turn on an attack, a blow, a save or a check: no frame or door
//     input says whose turn it is. Only the turn events
//     ([statusTurnEvent]) know it.
//   - to_zero on damaged: whether the blow drops the holder to 0 is known
//     only from the holder's hit points and the components' answers taken
//     together, which is the target step's to add when it asks (R7).
//   - harms on cast: nothing in a cast's profile says whether the spell
//     harms another creature without a rule for what "harms" means.

// statusTargetHolds sets, on an event the rulebook says carries the
// target's statuses (attack, declares_attack, attacked, attack_proceeds,
// hit, other_attacked, damage, damaged, hurt, dropped_to_zero), the fact
// target_holds of every id the game's statuses ask
// ([status.Game.AsksHolding]), from what target holds in the call
// ([status.TargetHoldsFacts]): yes or no, a status no player is told of
// included, since the strike is a real one and the answer is the rule's.
// Words said of it name only what the sheet shows ([status.Game.WhyInWords]).
//
// Left out, so a when that asks depends, for a target that is no
// participant in cast (no courier, or a preview's cast of the actor alone:
// a preview fills what the actor saw instead, [preview.seenTargetHolds]),
// and for an unknown target.
func statusTargetHolds(facts generic.Facts, cast *Participants, target string) {
	if cast == nil || cast.courier == nil || target == "" || !slices.Contains(cast.order, target) {
		return
	}
	maps.Copy(facts, status.TargetHoldsFacts(cast.courier.asksHolding(), cast.courier.heldBy(target)))
}

// asksHolding is [status.Game.AsksHolding] of the courier's game, read
// once per call.
func (c *courier) asksHolding() []string {
	if !c.asked {
		c.asks, c.asked = c.game.AsksHolding(), true
	}
	return c.asks
}

// The named numbers the maker writes, beside the per-ability "<ability>_mod"
// sheet numbers ([statusHolderNumbers]).
const (
	// statusNumberAbilityMod is the attack's own ability modifier as
	// assembled.
	statusNumberAbilityMod = "ability_mod"
	// statusNumberDamage is [status.NumberDamage]: the blow's primary
	// component on damage, one component on damaged, the blow's total on
	// hurt and dropped_to_zero.
	statusNumberDamage = status.NumberDamage
	// statusNumberRoll is [status.NumberRoll], the d20's kept face on
	// rolled.
	statusNumberRoll = status.NumberRoll
	// statusNumberWeaponDie is [status.NumberWeaponDie]: the faces of the
	// primary weapon damage die, on attack and damage of a weapon attack.
	statusNumberWeaponDie = status.NumberWeaponDie
	// statusNumberSaveDC is the holder's spell save DC, where its sheet
	// casts: an AskSave's DCFrom "save_dc" reads it when the giving gave
	// none (the given number wins, [status.FillFor]).
	statusNumberSaveDC = status.NumberSaveDC
)

// statusAttackInput is what an attack's status events are built from: the
// strike's frame, the assembled attack its action facts were read from, and
// the loaded cast.
//
// Frame is [strikeMachine.attackRollFrame] or [strikeMachine.executionFrame]:
// its Actor is the attacker and its Target, which must be known, the target.
// Attack is the profile [attackActionFacts] read for Frame.Action. Cast holds
// the participants' sheets. Spends is what the attack spends, as the fact
// spends says it ([strikeSpends]); "" when it is not known, and the fact is
// left out.
type statusAttackInput struct {
	Frame  contributions.Frame
	Attack *combatActions.AttackProfile
	Cast   *Participants
	Spends generic.Value
}

// statusAttackEvent is the attack as its attacker hears it: [status.Attack],
// with the attacker as holder.
//
// The attack's own facts are [statusAttackFacts]'s. The holder's own, from
// the attacker's side:
//   - seen: Frame's attacker→target Sees; holder_seen: target→attacker Sees.
//     Each left out when visibility did not answer.
//   - other_hand: the attacker's other hand ([statusOtherHand]) — left out
//     for a monster, for a two-handed grip and for an attack that names no
//     hand.
//   - armored: whether the attacker wears armor ([statusArmored]) — left out
//     for a monster.
//
// Numbers: the attacker's own ([statusHolderNumbers]) and ability_mod, the
// attack's assembled ability modifier, when the profile declares an ability.
//
// Errors: [statusAttackInput.check]'s.
func statusAttackEvent(in *statusAttackInput) (generic.Event, error) {
	return statusAttackerSide(in, status.Attack)
}

// statusDeclaresAttackEvent is the attack as its attacker declares it:
// [status.DeclaresAttack], heard first, before the target hears
// [status.Attacked]. It carries what [statusAttackEvent] carries; only the
// subject differs, because the attack has not yet proceeded.
//
// Errors: [statusAttackInput.check]'s.
func statusDeclaresAttackEvent(in *statusAttackInput) (generic.Event, error) {
	return statusAttackerSide(in, status.DeclaresAttack)
}

// statusAttackerSide is the attack as its attacker hears it under subject.
// Numbers add weapon_die ([statusWeaponDie]) when the attack has a weapon
// die.
func statusAttackerSide(in *statusAttackInput, subject generic.Subject) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	attacker, target := in.Frame.Actor, in.target()
	facts := statusAttackFacts(in.Frame, in.Attack, in.Cast)
	setSpends(facts, in.Spends)
	setYesNo(facts, status.FacetSeen, in.Frame.Pair(attacker, target).Sees)
	setYesNo(facts, status.FacetHolderSeen, in.Frame.Pair(target, attacker).Sees)
	statusOtherHand(facts, in.Frame, in.Cast)
	statusArmored(facts, in.Cast, attacker)
	statusTargetHolds(facts, in.Cast, target)

	numbers := statusHolderNumbers(in.Cast, attacker)
	statusAbilityModifier(numbers, in.Frame)
	if in.Attack != nil && in.Attack.Category == combatActions.AttackCategoryWeapon && len(in.Attack.Damage) > 0 {
		primary := in.Attack.Damage[0]
		for _, d := range in.Attack.Damage {
			if d.HasProperty(damage.AddsAttackAbilityModifier) {
				primary = d
				break
			}
		}
		statusWeaponDie(numbers, primary.Dice)
	}
	return generic.Event{Subject: subject, Facts: facts, Numbers: numbers}, nil
}

// statusWeaponDie sets weapon_die to the faces of the first die in dice
// ("1d12" → 12). Dice with no die ("", "3") leave it out, so a status that
// names it without "?" refuses there.
func statusWeaponDie(numbers map[string]int, dice string) {
	if m := weaponDiePattern.FindStringSubmatch(dice); m != nil {
		if faces, err := strconv.Atoi(m[1]); err == nil && faces > 0 {
			numbers[statusNumberWeaponDie] = faces
		}
	}
}

// weaponDiePattern finds the faces of the first die in a dice expression.
var weaponDiePattern = regexp.MustCompile(`\d*d(\d+)`)

// statusAttackedEvent is the same attack as its target hears it:
// [status.Attacked], with the target as holder: [statusAttackFacts], and the
// holder's own facts from the target's side —
//   - seen: Frame's target→attacker Sees; holder_seen: attacker→target Sees
//     (the attacker can see the holder). Each left out when visibility did
//     not answer.
//   - armored: whether the target wears armor ([statusArmored]) — left out
//     for a monster.
//   - within_30ft: the attacker→target distance against [statusCells30ft]
//     (warding flare); left out when the room does not know it.
//
// Left out: other_hand, which is the attacker's grip.
//
// Numbers: the target's own ([statusHolderNumbers]).
//
// Errors: [statusAttackInput.check]'s.
func statusAttackedEvent(in *statusAttackInput) (generic.Event, error) {
	return statusTargetAttackEvent(in, status.Attacked)
}

// statusAttackProceedsEvent is [status.AttackProceeds] at the target: the
// attack going ahead, after the attacker heard attack, with the same facts
// and numbers as [statusAttackedEvent].
//
// Errors: [statusAttackInput.check]'s.
func statusAttackProceedsEvent(in *statusAttackInput) (generic.Event, error) {
	return statusTargetAttackEvent(in, status.AttackProceeds)
}

// statusTargetAttackEvent is subject at the target with the facts of
// [statusAttackedEvent].
//
// Errors: [statusAttackInput.check]'s.
func statusTargetAttackEvent(in *statusAttackInput, subject generic.Subject) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	event := statusTargetSide(in, subject)
	if cells, known := in.Frame.Pair(in.Frame.Actor, in.target()).DistanceCells.Get(); known {
		event.Facts[status.FacetWithin30ft] = pick(cells <= statusCells30ft, status.Yes, status.No)
	}
	return event, nil
}

// statusCells30ft is "within 30 feet" in the units a grid answers in: six
// cells of five feet, as [combat.AdjacentCells] is one.
const statusCells30ft = 6 * combat.AdjacentCells

// statusHitEvent is the attack, having hit, as its target hears it:
// [status.Hit], before damage is dealt. It carries what [statusAttackedEvent]
// carries and critical, whether the hit is a critical one.
//
// Errors: [statusAttackInput.check]'s.
func statusHitEvent(in *statusAttackInput, critical bool) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	event := statusTargetSide(in, status.Hit)
	event.Facts[status.FacetCritical] = pick(critical, status.Yes, status.No)
	return event, nil
}

// statusTargetSide is the attack as the target hears it under subject.
func statusTargetSide(in *statusAttackInput, subject generic.Subject) generic.Event {
	attacker, target := in.Frame.Actor, in.target()
	facts := statusAttackFacts(in.Frame, in.Attack, in.Cast)
	setSpends(facts, in.Spends)
	setYesNo(facts, status.FacetSeen, in.Frame.Pair(target, attacker).Sees)
	setYesNo(facts, status.FacetHolderSeen, in.Frame.Pair(attacker, target).Sees)
	statusArmored(facts, in.Cast, target)
	statusTargetHolds(facts, in.Cast, target)
	return generic.Event{Subject: subject, Facts: facts, Numbers: statusHolderNumbers(in.Cast, target)}
}

// statusOtherAttackedEvent is the attack as a third creature, holder, hears
// it before the roll: [status.OtherAttacked] (Protection's moment). It
// carries [statusAttackFacts] and the holder's own:
//   - target_ally: the stance from holder toward the target is allied (yes)
//     or known otherwise (no); an unknown stance leaves it out.
//   - beside_holder: the target is within 5 feet of the holder, by the
//     frame's target→holder distance; a holder not on the map ([unplaced])
//     is beside nobody (no); otherwise unknown leaves it out.
//   - seen: holder→attacker Sees — whether the holder can see the attacker.
//   - shield: whether the holder has a shield in hand ([statusShield]).
//   - armored: [statusArmored].
//
// Numbers: holder's own.
//
// Errors: [statusAttackInput.check]'s, and a holder that is the attacker or
// the target, or empty ([ErrNilInput]).
func statusOtherAttackedEvent(in *statusAttackInput, holder string) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	attacker, target := in.Frame.Actor, in.target()
	if holder == "" || holder == attacker || holder == target {
		return generic.Event{}, fmt.Errorf("%w: other_attacked is heard by a third creature, not %q", ErrNilInput, holder)
	}
	facts := statusAttackFacts(in.Frame, in.Attack, in.Cast)
	setSpends(facts, in.Spends)
	if stance, known := in.Frame.Pair(holder, target).Stance.Get(); known {
		facts[status.FacetTargetAlly] = pick(stance == contributions.StanceAllied, status.Yes, status.No)
	}
	if cells, known := in.Frame.Pair(target, holder).DistanceCells.Get(); known {
		facts[status.FacetBesideHolder] = pick(cells <= combat.AdjacentCells, status.Yes, status.No)
	} else if unplaced(in.Frame, holder) {
		facts[status.FacetBesideHolder] = status.No
	}
	setYesNo(facts, status.FacetSeen, in.Frame.Pair(holder, attacker).Sees)
	statusShield(facts, in.Cast, holder)
	statusArmored(facts, in.Cast, holder)
	statusTargetHolds(facts, in.Cast, target)
	return generic.Event{Subject: status.OtherAttacked, Facts: facts, Numbers: statusHolderNumbers(in.Cast, holder)}, nil
}

// statusRolledEvent is a d20 seen before its outcome is decided:
// [status.Rolled], heard by the holder of base (the roller). It carries
// base's facts and numbers, roll_kind (RollAttack, RollSave or RollCheck),
// and the number roll, the face kept; never target_holds, which the
// rulebook's table does not carry on rolled ([statusTargetHolds]). base is
// left alone.
//
// Errors: a roll kind that is not one of the three ([ErrBadAction]).
func statusRolledEvent(kind generic.Value, base generic.Event, roll int) (generic.Event, error) {
	switch kind {
	case status.RollAttack, status.RollSave, status.RollCheck:
	default:
		return generic.Event{}, fmt.Errorf("%w: %q is not a roll kind", ErrBadAction, kind)
	}
	facts := maps.Clone(base.Facts)
	if facts == nil {
		facts = generic.Facts{}
	}
	facts[status.FacetRollKind] = kind
	// The rulebook lets no status ask target_holds on rolled: what base
	// carried of the target's statuses stays with base.
	maps.DeleteFunc(facts, func(facet generic.Facet, _ generic.Value) bool {
		_, asked := status.HoldsAsked(facet)
		return asked
	})
	numbers := maps.Clone(base.Numbers)
	if numbers == nil {
		numbers = map[string]int{}
	}
	numbers[statusNumberRoll] = roll
	return generic.Event{Subject: status.Rolled, Facts: facts, Numbers: numbers}, nil
}

// statusDamageInput is what a blow's damage events are built from.
//
// Dealt is the damage as the door holds it: its AttackerID, TargetID,
// IsCritical, Frame (whose Actor is the attacker and whose Target, when
// known, is the target) and its Components, one damage type each, the
// weapon's own first as the strike rolls them. Attack is the profile of the
// attack that dealt it, or nil for damage no attack dealt (a failed save's
// damage), which leaves weapon out. Mode is the attack's mode
// ([statusAttackMode]), or "" for damage no attack roll decided, which leaves
// mode out. Cast holds the participants' sheets.
type statusDamageInput struct {
	Dealt  *dnd5eEvents.DamageChainEvent
	Attack *combatActions.AttackProfile
	Mode   generic.Value
	Cast   *Participants
	// Spends is what the attack that dealt the blow spends, as
	// [statusAttackInput.Spends].
	Spends generic.Value
}

// statusDamageEvent is the blow as its dealer hears it: one [status.Damage]
// per blow, with the attacker as holder, so a weapon of two damage types
// does not add a dealer's bonus twice.
//
// It carries [statusBlowFacts] — the attack's facts, mode, critical, by —
// and type, the primary component's ([statusPrimary]); the dealer's own:
// seen (attacker→target), other_hand, armored.
//
// Numbers: the attacker's own, ability_mod as on the attack, damage, the
// primary component's total as dealt, and weapon_die, the faces of the
// weapon's own damage die (Dealt.WeaponDamageDice), when it has one.
//
// Errors: [statusDamageInput.check]'s, and a blow with no component
// ([ErrBadAction]).
func statusDamageEvent(in *statusDamageInput) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	if len(in.Dealt.Components) == 0 {
		return generic.Event{}, fmt.Errorf("%w: a blow with no damage component", ErrBadAction)
	}
	attacker, target := in.Dealt.AttackerID, in.Dealt.TargetID
	primary := statusPrimary(in.Dealt)
	facts := statusBlowFacts(in)
	setDamageType(facts, primary.DamageType)
	setYesNo(facts, status.FacetSeen, in.Dealt.Frame.Pair(attacker, target).Sees)
	statusOtherHand(facts, in.Dealt.Frame, in.Cast)
	statusArmored(facts, in.Cast, attacker)
	numbers := statusHolderNumbers(in.Cast, attacker)
	statusAbilityModifier(numbers, in.Dealt.Frame)
	numbers[statusNumberDamage] = primary.Total()
	statusWeaponDie(numbers, in.Dealt.WeaponDamageDice)
	return generic.Event{Subject: status.Damage, Facts: facts, Numbers: numbers}, nil
}

// statusPrimary is a blow's primary component: the weapon's own damage. The
// strike rolls the profile's damage in order and appends the ability
// modifier as a component of its own with the primary's type
// (strikeMachine.rollDamage), and names the primary's type as
// WeaponDamageType; so the primary is the first component of that type that
// is not the ability's. A blow that names no weapon type (no primary: a
// spell's damage) has the first component as primary. Dealt has at least
// one component.
func statusPrimary(dealt *dnd5eEvents.DamageChainEvent) *dnd5eEvents.DamageComponent {
	if dealt.WeaponDamageType != "" {
		for i := range dealt.Components {
			c := &dealt.Components[i]
			if c.DamageType == dealt.WeaponDamageType && c.Source != dnd5eEvents.DamageSourceAbility {
				return c
			}
		}
	}
	return &dealt.Components[0]
}

// statusDamagedEvents is the blow as its target is asked about it: one
// [status.Damaged] per component, in order, because resistance, immunity and
// vulnerability answer one damage type. Damaged is a question, never heard.
// Each carries [statusBlowFacts], the component's type, radiant (whether
// any component of the blow is radiant), and the holder's own facts from the
// target's side: seen (target→attacker) and armored. other_hand, the
// attacker's grip, is left out; so is to_zero (see the file comment).
//
// Numbers: the target's own, and damage, the component's total as dealt —
// the courier replaces it with the taken amount ([status.Taken]).
//
// Errors: [statusDamageInput.check]'s.
func statusDamagedEvents(in *statusDamageInput) ([]generic.Event, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	attacker, target := in.Dealt.AttackerID, in.Dealt.TargetID
	out := make([]generic.Event, 0, len(in.Dealt.Components))
	for i := range in.Dealt.Components {
		component := &in.Dealt.Components[i]
		facts := statusBlowFacts(in)
		setDamageType(facts, component.DamageType)
		facts[status.FacetRadiant] = statusRadiant(in.Dealt)
		setYesNo(facts, status.FacetSeen, in.Dealt.Frame.Pair(target, attacker).Sees)
		statusArmored(facts, in.Cast, target)
		numbers := statusHolderNumbers(in.Cast, target)
		numbers[statusNumberDamage] = component.Total()
		out = append(out, generic.Event{Subject: status.Damaged, Facts: facts, Numbers: numbers})
	}
	return out, nil
}

// statusHurtEvent is the blow, landed, as its target hears it: [status.Hurt],
// once per blow, where steps fire (concentration's save, Armor of Agathys)
// and a status that ends on damage ends. It carries [statusWholeBlow]'s
// facts. Numbers: the target's own, and damage, taken, the blow's total as
// it landed.
//
// Errors: [statusDamageInput.check]'s.
func statusHurtEvent(in *statusDamageInput, taken int) (generic.Event, error) {
	return statusWholeBlow(in, status.Hurt, taken)
}

// statusDroppedToZeroEvent is a blow dropping the target to 0 hit points:
// [status.DroppedToZero], heard once with the blow settled and still pending,
// before it is applied. It carries [statusWholeBlow]'s facts. Numbers: the
// target's own, and damage, settled, the blow's total.
//
// Errors: [statusDamageInput.check]'s.
func statusDroppedToZeroEvent(in *statusDamageInput, settled int) (generic.Event, error) {
	return statusWholeBlow(in, status.DroppedToZero, settled)
}

// statusWholeBlow is the blow as one event its target hears under subject:
// [statusBlowFacts], type only when every component is of one type, radiant
// (any radiant component), seen (target→attacker) and armored; numbers the
// target's own and damage, total.
func statusWholeBlow(in *statusDamageInput, subject generic.Subject, total int) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	attacker, target := in.Dealt.AttackerID, in.Dealt.TargetID
	facts := statusBlowFacts(in)
	if len(in.Dealt.Components) > 0 {
		one := in.Dealt.Components[0].DamageType
		for i := range in.Dealt.Components {
			if in.Dealt.Components[i].DamageType != one {
				one = ""
				break
			}
		}
		setDamageType(facts, one)
	}
	facts[status.FacetRadiant] = statusRadiant(in.Dealt)
	setYesNo(facts, status.FacetSeen, in.Dealt.Frame.Pair(target, attacker).Sees)
	statusArmored(facts, in.Cast, target)
	numbers := statusHolderNumbers(in.Cast, target)
	numbers[statusNumberDamage] = total
	return generic.Event{Subject: subject, Facts: facts, Numbers: numbers}, nil
}

// statusRadiant is whether any component of the blow is radiant.
func statusRadiant(dealt *dnd5eEvents.DamageChainEvent) generic.Value {
	for i := range dealt.Components {
		if dealt.Components[i].DamageType == damage.Radiant {
			return status.Yes
		}
	}
	return status.No
}

// statusBlowFacts are the facts every event of one blow carries:
// [statusAttackFacts] over Dealt.Frame and Attack (attacker and target from
// Dealt, by from the frame's roll kind), mode when the input names one, and
// critical from Dealt.IsCritical — "no" too for damage no attack roll dealt.
//
// Spends is the input's ([setSpends]).
//
// Damage no attack dealt (Attack nil: a fireball, a failed save's damage) is
// known to have no weapon and to spend no banked capacity: weapon, unarmed,
// off_hand and monk_weapon are "no", spends is [status.NoCapacity], and the weapon's other facts (weapon_kind, finesse, hands,
// weapon_slot, weapon_item) are left out — there is none to read them from.
// Without this a status that adds to weapon damage would answer Depends on
// every spell its holder casts.
func statusBlowFacts(in *statusDamageInput) generic.Facts {
	facts := statusAttackFacts(in.Dealt.Frame, in.Attack, in.Cast)
	setSpends(facts, in.Spends)
	if in.Attack == nil {
		facts[status.FacetSpends] = status.NoCapacity
		for _, facet := range []generic.Facet{status.FacetWeaponKind, status.FacetFinesse, status.FacetHands,
			status.FacetSlot, status.FacetItem} {
			delete(facts, facet)
		}
		for _, facet := range []generic.Facet{status.FacetWeapon, status.FacetUnarmed, status.FacetOffHand,
			status.FacetMonkWeapon} {
			facts[facet] = status.No
		}
	}
	facts[status.FacetAttacker] = generic.Value(in.Dealt.AttackerID)
	facts[status.FacetTarget] = generic.Value(in.Dealt.TargetID)
	if in.Mode != "" {
		facts[status.FacetMode] = in.Mode
	}
	facts[status.FacetCritical] = pick(in.Dealt.IsCritical, status.Yes, status.No)
	statusTargetHolds(facts, in.Cast, in.Dealt.TargetID)
	return facts
}

// setDamageType sets type to t, unless t is "none" or empty.
func setDamageType(facts generic.Facts, t damage.Type) {
	if t != "" && t != damage.None {
		facts[status.FacetType] = generic.Value(t)
	}
}

// statusAttackMode is the mode a folded attack was rolled under, as the
// strike rolls it: advantage when something granted it and nothing imposed
// disadvantage, disadvantage the other way round, and normal when neither or
// both — the cancelling the strike's own roll applies.
func statusAttackMode(folded *dnd5eEvents.AttackChainEvent) generic.Value {
	granted, imposed := len(folded.AdvantageSources) > 0, len(folded.DisadvantageSources) > 0
	switch {
	case granted && !imposed:
		return status.ModeAdvantage
	case imposed && !granted:
		return status.ModeDisadvantage
	default:
		return status.ModeNormal
	}
}

// statusSaveInput is what a saving throw's status event is built from: who
// saves, with which ability, the loaded cast — [SaveInput]'s SaverID and
// Ability — and whether the saver sees the creature the save came from
// ([courier.saverSees]).
type statusSaveInput struct {
	SaverID string
	Ability abilities.Ability
	Cast    *Participants
	// Seen is whether the saver can see the creature the save came from:
	// no when there is no such creature; unknown when sight cannot say.
	Seen contributions.Fact[bool]
}

// statusSaveEvent is a saving throw as its saver hears it: [status.Save], with
// the saver as holder.
//
// Facts: ability, the save's ability; seen, whether the saver sees the
// creature the save came from: a spell's caster, an attacker's on-hit save,
// whoever gave the status that asks the save, the holder of an ungiven
// status that asks someone else (Wrath of the Storm's cleric), the maker of
// a place a spell opened. It is yes when the saver can see that creature
// and no when she cannot. It is also no when no creature but the saver is
// behind the save (a host-raised save, a bare save roll, her own ungiven
// status asking her) and when a place is (a trap or a place an author put
// in the room names itself, and a place is no creature, so Danger Sense
// does not cover traps: rpg-project#1988 G1). Seen is left out when a
// creature is behind the save and the sight cannot say (a source off the
// map, a call with no world). A status whose When reads it then answers
// Depends and the courier refuses the firing ([answerable], law 9). The
// death save and a contest's carrier build their own save event and say
// seen no; the carrier states the ability its save rolled, and the death
// save states [status.NoAbility] (a death save rolls no ability). Only an
// event built outside this door states NoAbility: the door states one of
// the six.
//
// Numbers: the saver's own ([statusHolderNumbers]).
//
// Errors: a nil input or cast, or an ability that is not one of the six
// ([ErrNilInput], [ErrBadParticipant]).
func statusSaveEvent(in *statusSaveInput) (generic.Event, error) {
	if in == nil || in.Cast == nil {
		return generic.Event{}, fmt.Errorf("%w: a save's status event needs a cast", ErrNilInput)
	}
	if _, err := abilities.GetByID(string(in.Ability)); err != nil {
		return generic.Event{}, fmt.Errorf("%w: a save's status event: %w", ErrBadParticipant, err)
	}
	facts := generic.Facts{status.FacetAbility: generic.Value(in.Ability)}
	setYesNo(facts, status.FacetSeen, in.Seen)
	return generic.Event{
		Subject: status.Save,
		Facts:   facts,
		Numbers: statusHolderNumbers(in.Cast, in.SaverID),
	}, nil
}

// statusCheckInput is what an ability check's status event is built from: who
// checks, the approach it rolls ([CheckOutput.Applied]), and the loaded cast.
type statusCheckInput struct {
	CheckerID string
	Approach  encounter.CheckApproach
	Cast      *Participants
}

// statusCheckEvent is an ability check as its checker hears it:
// [status.Check], with the checker as holder.
//
// Facts: ability, the ability the check rolls — the approach's own when it
// names an ability, or its skill's governing ability when it names a skill,
// the same dispatch [approachModifier] makes (skill first, then ability).
//
// proficient, whether the checker adds its proficiency bonus to the roll
// ([checkProficient]): the fact Jack of All Trades reads, asked through
// [status.CheckFacts], the one question the sheet asks too
// ([character.Character.CheckBonuses]), so the roll and the sheet's number
// agree.
//
// Numbers: the checker's own ([statusHolderNumbers]).
//
// Errors: a nil input or cast ([ErrNilInput]), or an approach that names no
// rulebook skill or ability ([ErrBadCheck]).
func statusCheckEvent(in *statusCheckInput) (generic.Event, error) {
	if in == nil || in.Cast == nil {
		return generic.Event{}, fmt.Errorf("%w: a check's status event needs a cast", ErrNilInput)
	}
	ability, err := approachAbility(in.Approach)
	if err != nil {
		return generic.Event{}, err
	}
	return generic.Event{
		Subject: status.Check,
		Facts:   status.CheckFacts(status.Ability(ability), checkProficient(in.Cast, in.CheckerID, in.Approach)),
		Numbers: statusHolderNumbers(in.Cast, in.CheckerID),
	}, nil
}

// checkProficient is whether checker adds its proficiency bonus to a check
// by approach: yes when the approach names a skill the checker is
// proficient or expert in; no for a skill it is untrained in, and for a
// bare ability, which no proficiency adds to (the sheet's own arithmetic,
// [approachModifier]). A character answers from its skills
// ([character.Character.SkillProficiency]); a monster from the skills its
// block lists with a bonus (the same map its [monster.Monster.GetSkillModifier]
// adds). A checker that is neither is not proficient.
func checkProficient(cast *Participants, checker string, approach encounter.CheckApproach) bool {
	skill, err := skills.GetByID(approach.Ability)
	if err != nil {
		return false
	}
	if c, ok := cast.Character(checker); ok {
		return c.SkillProficiency(skill) != shared.NotProficient
	}
	if m, ok := cast.Monster(checker); ok {
		for _, p := range m.ToData().Proficiencies {
			if p.Skill == string(skill) && p.Bonus > 0 {
				return true
			}
		}
	}
	return false
}

// approachAbility is the ability an approach rolls: its skill's governing
// ability, or the ability it names.
func approachAbility(a encounter.CheckApproach) (abilities.Ability, error) {
	if skill, err := skills.GetByID(a.Ability); err == nil {
		return skills.Ability(skill), nil
	}
	ability, err := abilities.GetByID(a.Ability)
	if err != nil {
		return "", fmt.Errorf("%w: approach names no rulebook skill or ability (%q)", ErrBadCheck, a.Ability)
	}
	return ability, nil
}

// check refuses an attack input the maker cannot read: no input, attack or
// cast, or a frame with no actor or no known target.
func (in *statusAttackInput) check() error {
	if in == nil || in.Attack == nil || in.Cast == nil {
		return fmt.Errorf("%w: an attack's status events need an attack and a cast", ErrNilInput)
	}
	if in.Frame.Actor == "" || in.target() == "" {
		return fmt.Errorf("%w: an attack's status events need a frame naming its attacker and target", ErrNilInput)
	}
	return nil
}

// target is the frame's target, or "" when it is unknown.
func (in *statusAttackInput) target() string {
	target, _ := in.Frame.Target.Get()
	return target
}

// check refuses a damage input the maker cannot read: no input, dealt event
// or cast, or a dealt event naming no attacker or target, or a mode that is
// not one of the shape's.
func (in *statusDamageInput) check() error {
	if in == nil || in.Dealt == nil || in.Cast == nil {
		return fmt.Errorf("%w: damage's status events need the dealt damage and a cast", ErrNilInput)
	}
	if in.Dealt.AttackerID == "" || in.Dealt.TargetID == "" {
		return fmt.Errorf("%w: damage's status events need an attacker and a target", ErrNilInput)
	}
	switch in.Mode {
	case "", status.ModeAdvantage, status.ModeDisadvantage, status.ModeNormal:
		return nil
	default:
		return fmt.Errorf("%w: %q is not an attack mode", ErrBadAction, in.Mode)
	}
}

// setSpends sets spends, what the attack spends ([status.FacetSpends]),
// when it is known: "" leaves it out, so a status that asks it of an
// attack whose price named none is refused rather than told something
// false.
func setSpends(facts generic.Facts, spends generic.Value) {
	if spends != "" {
		facts[status.FacetSpends] = spends
	}
}

// statusAttackFacts are the facts about the attack itself, the same whoever
// hears it. Each is set only where frame (or a sheet in cast) knows it:
//   - ability: Frame.Action.Ability, when the profile declares one (a stat
//     block declares none, Known(""), and that is left out).
//   - reach: Frame.Action.Melee — melee or ranged, as the delivery says.
//   - opportunity: Frame.Action.Opportunity.
//   - by: attack_roll for an attack frame, save for a saving-throw frame
//     (Frame.Action.Roll).
//   - attacker and target: the frame's actor and known target, by id.
//   - within_5ft: the attacker→target distance against
//     [combat.AdjacentCells].
//   - enemy_beside_target and ally_beside_target: [statusBesideTarget].
//   - target_hurt: the target's sheet, current hit points below its maximum.
//   - the weapon's facts: [statusWeaponFacts].
func statusAttackFacts(frame contributions.Frame, attack *combatActions.AttackProfile, cast *Participants) generic.Facts {
	facts := generic.Facts{}
	action := frame.Action
	if ability, known := action.Ability.Get(); known && ability != "" {
		facts[status.FacetAbility] = generic.Value(ability)
	}
	if melee, known := action.Melee.Get(); known {
		facts[status.FacetReach] = pick(melee, status.Melee, status.Ranged)
	}
	setYesNo(facts, status.FacetOpportunity, action.Opportunity)
	if roll, known := action.Roll.Get(); known {
		switch roll {
		case contributions.RollKindAttack:
			facts[status.FacetBy] = status.ByAttackRoll
		case contributions.RollKindSavingThrow:
			facts[status.FacetBy] = status.BySave
		}
	}
	if frame.Actor != "" {
		facts[status.FacetAttacker] = generic.Value(frame.Actor)
	}
	statusWeaponFacts(facts, action, attack, cast, frame.Actor)
	if target, known := frame.Target.Get(); known {
		facts[status.FacetTarget] = generic.Value(target)
		if cells, known := frame.Pair(frame.Actor, target).DistanceCells.Get(); known {
			facts[status.FacetWithin5ft] = pick(cells <= combat.AdjacentCells, status.Yes, status.No)
		}
		enemy, ally := statusBesideTarget(frame, target)
		setYesNo(facts, status.FacetEnemyBesideTarget, enemy)
		setYesNo(facts, status.FacetAllyBesideTarget, ally)
		if hp, maximum, ok := sheetHitPoints(cast, target); ok {
			facts[status.FacetTargetHurt] = pick(hp < maximum, status.Yes, status.No)
		}
	}
	return facts
}

// statusWeaponFacts sets the facts about the weapon an attack is made with,
// from action (the frame's action facts) and attack (its profile, when there
// is one), wielded by wielder:
//   - weapon: the profile's category — yes for a weapon, natural or unarmed
//     attack, no for a spell attack; left out with no profile.
//   - finesse: Frame.Action.Finesse, when the weapon was read.
//   - hands: Frame.Action.TwoHanded, only when the attack names its hand.
//   - weapon_slot: Frame.Action.WeaponSlot, when it names a hand.
//   - off_hand: Frame.Action.OffHandAttack.
//   - unarmed, weapon_kind, monk_weapon: from the weapon's catalogue entry.
//     An attack with no weapon at all (Weapon Known(""): a bite, a spell) is
//     not unarmed and not a monk weapon, and has no weapon kind (left out). An
//     unarmed strike is unarmed, a melee weapon kind, and not a monk weapon. A
//     weapon the catalogue does not hold, or an unread weapon, leaves all three
//     out. A monk weapon is a shortsword, or a simple melee weapon that is
//     neither heavy nor two-handed.
//   - weapon_item: the item id in the wielder's equipment slot the attack is
//     made from — a character's only; an empty hand (the unarmed strike) and
//     a monster leave it out.
func statusWeaponFacts(facts generic.Facts, action contributions.ActionFacts, attack *combatActions.AttackProfile,
	cast *Participants, wielder string,
) {
	if attack != nil {
		switch attack.Category {
		case combatActions.AttackCategoryWeapon:
			facts[status.FacetWeapon] = status.Yes
		case combatActions.AttackCategorySpell:
			facts[status.FacetWeapon] = status.No
		}
	}
	setYesNo(facts, status.FacetFinesse, action.Finesse)
	setYesNo(facts, status.FacetOffHand, action.OffHandAttack)
	if slot, known := action.WeaponSlot.Get(); known && slot != "" {
		facts[status.FacetSlot] = generic.Value(slot)
		if two, known := action.TwoHanded.Get(); known {
			facts[status.FacetHands] = pick(two, status.Two, status.One)
		}
		if sheet, ok := cast.Character(wielder); ok {
			if data, err := sheet.ToData(); err == nil {
				if item := data.EquipmentSlots.Get(character.InventorySlot(slot)); item != "" {
					facts[status.FacetItem] = generic.Value(item)
				}
			}
		}
	}
	ref, known := action.Weapon.Get()
	switch {
	case !known:
		return
	case ref == "":
		facts[status.FacetUnarmed] = status.No
		facts[status.FacetMonkWeapon] = status.No
		return
	}
	parsed, err := core.ParseString(ref)
	if err != nil {
		return
	}
	weapon, err := weapons.GetByID(weapons.WeaponID(parsed.ID))
	if err != nil {
		return
	}
	facts[status.FacetWeaponKind] = pick(weapon.IsRanged(), status.Ranged, status.Melee)
	if weapon.ID == weapons.UnarmedStrike {
		facts[status.FacetUnarmed] = status.Yes
		facts[status.FacetMonkWeapon] = status.No
		return
	}
	facts[status.FacetUnarmed] = status.No
	facts[status.FacetMonkWeapon] = pick(weapons.IsMonkWeapon(weapon.ID), status.Yes, status.No)
}

// statusBesideTarget reads, from frame's pairs, whether another enemy of the
// target stands within 5 feet of it (enemy_beside_target) and whether an ally
// of the attacker does (ally_beside_target).
//
// enemy_beside_target reads target→other pairs exactly as Sneak Attack does:
// a pair whose stance is known hostile and whose distance is known within
// [combat.AdjacentCells] proves yes; a pair whose distance or stance is
// unknown and could still qualify keeps the answer open; and only a complete
// frame with no open pair proves no. The attacker never counts: the relation
// is the target's, and the attacker's own adjacency is not "another enemy".
//
// ally_beside_target reads other→target pairs, with the stance taken from the
// attacker toward the other, as Pack Tactics does, with the same three
// answers.
//
// Neither reads "and is not incapacitated": the frame carries no
// incapacitated fact for a member (rpg-toolkit#1963), and both rules leave it
// unenforced rather than approximated. A yes here is therefore as strong as
// Sneak Attack's and Pack Tactics' own today, no stronger.
func statusBesideTarget(frame contributions.Frame, target string) (enemy, ally contributions.Fact[bool]) {
	attacker := frame.Actor
	enemyOpen, allyOpen := false, false
	enemy, ally = contributions.Unknown[bool](), contributions.Unknown[bool]()
	for _, pair := range frame.Pairs {
		switch {
		case pair.From == target && pair.To != attacker && pair.To != target:
			if _, settled := enemy.Get(); settled {
				continue
			}
			switch besideAnswer(pair.DistanceCells, pair.Stance, contributions.StanceHostile) {
			case besideYes:
				enemy = contributions.Known(true)
			case besideOpen:
				enemyOpen = true
			}
		case pair.To == target && pair.From != attacker && pair.From != target:
			if _, settled := ally.Get(); settled {
				continue
			}
			stance := frame.Pair(attacker, pair.From).Stance
			switch besideAnswer(pair.DistanceCells, stance, contributions.StanceAllied) {
			case besideYes:
				ally = contributions.Known(true)
			case besideOpen:
				allyOpen = true
			}
		}
	}
	if _, settled := enemy.Get(); !settled && frame.Complete && !enemyOpen {
		enemy = contributions.Known(false)
	}
	if _, settled := ally.Get(); !settled && frame.Complete && !allyOpen {
		ally = contributions.Known(false)
	}
	return enemy, ally
}

// besideSay is one pair's say on a beside-the-target fact.
type besideSay int

const (
	besideNo besideSay = iota
	besideOpen
	besideYes
)

// besideAnswer is whether a member at distance with stance proves a member of
// the wanted stance within 5 feet (yes), rules it out (no), or cannot rule it
// out (open).
func besideAnswer(distance contributions.Fact[float64], stance contributions.Fact[contributions.Stance],
	wanted contributions.Stance,
) besideSay {
	cells, distanceKnown := distance.Get()
	got, stanceKnown := stance.Get()
	if distanceKnown && cells > combat.AdjacentCells {
		return besideNo
	}
	if stanceKnown && got != wanted {
		return besideNo
	}
	if distanceKnown && stanceKnown {
		return besideYes
	}
	return besideOpen
}

// statusOtherHand sets other_hand, what the attacker holds in the hand the
// attack is not made with, when the attacker's sheet answers it.
//
// Only a character answers. The hand the attack is made with is
// Frame.Action.WeaponSlot, and the other hand is the other of main and off
// hand; that slot of the character's equipment is empty (nothing equipped),
// a shield, or a weapon. Left out:
//   - for a monster: a stat block has no loadout — its shield, if it has one,
//     is already inside its authored armor class, and
//     [monster.Monster.HasShieldEquipped]'s constant false is that answer, not
//     a read of an empty hand;
//   - for an attack that names no hand (WeaponSlot unknown or ""): which hand
//     is "the other" is unknown;
//   - for a two-handed grip, or an unknown grip: both hands are on the weapon,
//     and none of empty, shield or weapon is true;
//   - when the other slot names an item the inventory does not hold, or one
//     that is neither a shield nor a weapon: the shape has no word for it;
//   - when the character's record does not read.
func statusOtherHand(facts generic.Facts, frame contributions.Frame, cast *Participants) {
	sheet, ok := cast.Character(frame.Actor)
	if !ok {
		return
	}
	slot, known := frame.Action.WeaponSlot.Get()
	if !known {
		return
	}
	var other character.InventorySlot
	switch character.InventorySlot(slot) {
	case character.SlotMainHand:
		other = character.SlotOffHand
	case character.SlotOffHand:
		other = character.SlotMainHand
	default:
		return
	}
	if two, known := frame.Action.TwoHanded.Get(); !known || two {
		return
	}
	data, err := sheet.ToData()
	if err != nil {
		return
	}
	if data.EquipmentSlots.Get(other) == "" {
		facts[status.FacetOtherHand] = status.Empty
		return
	}
	held := sheet.GetEquippedSlot(other)
	if a := held.AsArmor(); a != nil && a.Category == armor.CategoryShield {
		facts[status.FacetOtherHand] = status.Shield
		return
	}
	if held.AsWeapon() != nil {
		facts[status.FacetOtherHand] = status.Weapon
	}
}

// statusArmored sets armored, whether holder wears armor, when its sheet
// answers it: a character wears armor when an armor occupies its armor slot,
// the same reading its own armor class makes. A monster's stat block names a
// number, not what it wears, so a monster leaves it out; so does a holder
// with no sheet in the cast.
func statusArmored(facts generic.Facts, cast *Participants, holder string) {
	sheet, ok := cast.Character(holder)
	if !ok {
		return
	}
	worn := sheet.GetEquippedSlot(character.SlotArmor).AsArmor()
	facts[status.FacetArmored] = pick(worn != nil && worn.Category != armor.CategoryShield, status.Yes, status.No)
}

// statusHolderNumbers are holder's own numbers a status may read by name,
// as its own sheet says them ([status.SheetFacts].Numbers, the list
// [status.Holdable] and [status.ReadSheet] read too: one list): its six
// "<ability>_mod", "proficiency", and for a character "<class>_level" for
// each class it has levels in and "level". A monster has no levels, and a
// status that reads one fails to fill rather than reading zero. A holder
// with no sheet in the cast has no numbers. A character whose class casts
// also has "save_dc", its spell save DC now
// ([character.Character.SpellSaveDC]), which no sheet question reads:
// Wrath of the Storm, a reaction, reads it, so a real cleric needs nothing
// given. The map is the caller's.
func statusHolderNumbers(cast *Participants, holder string) map[string]int {
	facts, creature := sheetFactsOf(cast, holder)
	if !creature {
		return map[string]int{}
	}
	numbers := maps.Clone(facts.Numbers)
	if numbers == nil {
		numbers = map[string]int{}
	}
	if c, ok := cast.Character(holder); ok {
		if dc := c.SpellSaveDC(); dc > 0 {
			numbers[statusNumberSaveDC] = dc
		}
	}
	return numbers
}

// statusAbilityModifier adds ability_mod, the attack's own assembled ability
// modifier, when frame's action declares an ability and the modifier is
// known.
func statusAbilityModifier(numbers map[string]int, frame contributions.Frame) {
	ability, known := frame.Action.Ability.Get()
	if !known || ability == "" {
		return
	}
	if modifier, known := frame.Action.AbilityModifier.Get(); known {
		numbers[statusNumberAbilityMod] = modifier
	}
}

// sheetHitPoints is a member's current and maximum hit points from its sheet
// in the cast; ok is false for a member with no sheet.
func sheetHitPoints(cast *Participants, id string) (hp, maximum int, ok bool) {
	if c, found := cast.Character(id); found {
		return c.GetHitPoints(), c.GetMaxHitPoints(), true
	}
	if m, found := cast.Monster(id); found {
		return m.GetHitPoints(), m.GetMaxHitPoints(), true
	}
	return 0, 0, false
}

// setYesNo sets facet to yes or no when fact is known, and leaves it out when
// it is not.
func setYesNo(facts generic.Facts, facet generic.Facet, fact contributions.Fact[bool]) {
	if v, known := fact.Get(); known {
		facts[facet] = pick(v, status.Yes, status.No)
	}
}

// pick is yes when b, otherwise no.
func pick(b bool, yes, no generic.Value) generic.Value {
	if b {
		return yes
	}
	return no
}

// statusShield sets shield, whether holder has a shield in hand, from its
// sheet's own answer. A monster's answer is known — a stat block holds no
// loadout, and [monster.Monster.HasShieldEquipped] says so — so it is "no",
// not left out. A holder with no sheet leaves it out.
func statusShield(facts generic.Facts, cast *Participants, holder string) {
	if c, ok := cast.Character(holder); ok {
		facts[status.FacetShield] = pick(c.HasShieldEquipped(), status.Yes, status.No)
	} else if m, ok := cast.Monster(holder); ok {
		facts[status.FacetShield] = pick(m.HasShieldEquipped(), status.Yes, status.No)
	}
}

// statusTurnEvent is a turn crossing as holder hears it. subject is
// [status.TurnStart] or [status.TurnEnd] for holder's own turn (whose must be
// holder), or [status.OtherTurnStart] or [status.OtherTurnEnd] for whose
// turn (whose must not be holder). Facts: whose, the id whose turn it is,
// and your_turn. Numbers: holder's own.
//
// Errors: another subject, an empty whose or holder, or a whose that does not
// fit the subject ([ErrBadAction]).
func statusTurnEvent(cast *Participants, subject generic.Subject, whose, holder string) (generic.Event, error) {
	if whose == "" || holder == "" {
		return generic.Event{}, fmt.Errorf("%w: a turn event names whose turn and who hears it", ErrBadAction)
	}
	own := whose == holder
	switch subject {
	case status.TurnStart, status.TurnEnd:
		if !own {
			return generic.Event{}, fmt.Errorf("%w: %s is heard by the creature whose turn it is", ErrBadAction, subject)
		}
	case status.OtherTurnStart, status.OtherTurnEnd:
		if own {
			return generic.Event{}, fmt.Errorf("%w: %s is heard by the others", ErrBadAction, subject)
		}
	default:
		return generic.Event{}, fmt.Errorf("%w: %q is not a turn subject", ErrBadAction, subject)
	}
	return generic.Event{
		Subject: subject,
		Facts:   generic.Facts{status.FacetWhose: generic.Value(whose), status.FacetYourTurn: pick(own, status.Yes, status.No)},
		Numbers: statusHolderNumbers(cast, holder),
	}, nil
}

// statusCastInput is what a cast's status event is built from: who casts,
// which spell (its ref), who hears it, and the loaded cast.
type statusCastInput struct {
	CasterID string
	Spell    core.Ref
	Holder   string
	Cast     *Participants
}

// statusCastEvent is a spell being cast as holder hears it: [status.Cast]
// when holder is the caster, [status.CastSeen] otherwise (the courier raises
// it only at those who see the caster). Facts: spell, the spell's id
// (Spell.ID), and attacker, the caster. harms is left out (see the file
// comment). Numbers: holder's own.
//
// Errors: a nil input or cast, an empty caster, holder or spell id
// ([ErrNilInput]).
func statusCastEvent(in *statusCastInput) (generic.Event, error) {
	if in == nil || in.Cast == nil || in.CasterID == "" || in.Holder == "" || in.Spell.ID == "" {
		return generic.Event{}, fmt.Errorf("%w: a cast's status event needs a caster, a holder and a spell", ErrNilInput)
	}
	subject := status.CastSeen
	if in.Holder == in.CasterID {
		subject = status.Cast
	}
	return generic.Event{
		Subject: subject,
		Facts:   generic.Facts{status.FacetSpell: generic.Value(in.Spell.ID), status.FacetAttacker: generic.Value(in.CasterID)},
		Numbers: statusHolderNumbers(in.Cast, in.Holder),
	}, nil
}

// statusLeavingReachEvent is mover about to leave reactor's reach, as mover
// hears it: [status.LeavingReach], with attacker the creature whose reach it
// is. Numbers: mover's own. A Stop answer means the move provokes nothing
// from reactor.
//
// Errors: an empty or equal mover and reactor ([ErrBadAction]).
func statusLeavingReachEvent(cast *Participants, mover, reactor string) (generic.Event, error) {
	if mover == "" || reactor == "" || mover == reactor {
		return generic.Event{}, fmt.Errorf("%w: leaving reach names two creatures", ErrBadAction)
	}
	return generic.Event{
		Subject: status.LeavingReach,
		Facts:   generic.Facts{status.FacetAttacker: generic.Value(reactor), status.FacetTarget: generic.Value(mover)},
		Numbers: statusHolderNumbers(cast, mover),
	}, nil
}

// statusLeftReachEvent is mover leaving reactor's reach, as reactor hears it:
// [status.LeftReach], with target the mover — the creature a MakeAttack
// answer strikes, since an event carries no named parts at this pin — and
// attacker the reactor (who would strike). seen is whether the reactor sees
// the mover, as the movement door's sight answered (sees); unknown leaves it
// out. Numbers: reactor's own.
//
// Errors: an empty or equal mover and reactor ([ErrBadAction]).
func statusLeftReachEvent(cast *Participants, mover, reactor string, sees contributions.Fact[bool]) (generic.Event, error) {
	if mover == "" || reactor == "" || mover == reactor {
		return generic.Event{}, fmt.Errorf("%w: leaving reach names two creatures", ErrBadAction)
	}
	facts := generic.Facts{status.FacetAttacker: generic.Value(reactor), status.FacetTarget: generic.Value(mover)}
	setYesNo(facts, status.FacetSeen, sees)
	return generic.Event{Subject: status.LeftReach, Facts: facts, Numbers: statusHolderNumbers(cast, reactor)}, nil
}

// statusStoodUpEvent is holder standing up: [status.StoodUp]. It carries no
// facts; numbers are holder's own.
//
// Errors: an empty holder ([ErrNilInput]).
func statusStoodUpEvent(cast *Participants, holder string) (generic.Event, error) {
	if holder == "" {
		return generic.Event{}, fmt.Errorf("%w: standing up names who stands", ErrNilInput)
	}
	return generic.Event{Subject: status.StoodUp, Facts: generic.Facts{}, Numbers: statusHolderNumbers(cast, holder)}, nil
}

// statusWieldEvent is the question asked while wielder's weapon attack is
// assembled, before anything is rolled: [status.Wield]. Facts: the weapon's
// ([statusWeaponFacts], over [attackActionFacts] of attack) and reach and
// ability as the profile assembled them. Numbers: wielder's own.
//
// Errors: a nil attack or cast, or an empty wielder ([ErrNilInput]).
func statusWieldEvent(cast *Participants, wielder string, attack *combatActions.AttackProfile) (generic.Event, error) {
	if cast == nil || attack == nil || wielder == "" {
		return generic.Event{}, fmt.Errorf("%w: a wield question needs a wielder and its attack", ErrNilInput)
	}
	action := attackActionFacts(attack, false)
	facts := generic.Facts{}
	if ability, known := action.Ability.Get(); known && ability != "" {
		facts[status.FacetAbility] = generic.Value(ability)
	}
	if melee, known := action.Melee.Get(); known {
		facts[status.FacetReach] = pick(melee, status.Melee, status.Ranged)
	}
	statusWeaponFacts(facts, action, attack, cast, wielder)
	return generic.Event{Subject: status.Wield, Facts: facts, Numbers: statusHolderNumbers(cast, wielder)}, nil
}

// unplaced is whether member is not on the map: frame's pairs cover every
// placed member (Complete) and none names member. Such a member stands
// beside nobody, so a reaction that needs it beside someone is not
// offered rather than unanswerable.
func unplaced(frame contributions.Frame, member string) bool {
	if !frame.Complete {
		return false
	}
	return !slices.ContainsFunc(frame.Pairs, func(p contributions.PairFacts) bool {
		return p.From == member || p.To == member
	})
}
