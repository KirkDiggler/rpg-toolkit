// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// status_facts.go is the facts maker: what resolution already knows at an
// attack, a damage component, a save or a check, turned into the
// [generic.Event] a held status is asked with — the subject from the holder's
// side, the [generic.Facts] its "when"s read, and the named numbers
// [status.Fill] reads. Nothing calls it yet; the courier that raises these
// events is the next step of statuses-are-data.
//
// One law decides every line here (design law 9, ruling R4): a fact the real
// code cannot establish is LEFT OUT — never guessed, never defaulted — so a
// "when" that names it answers Depends with the missing fact named. A fact
// resolution knows to be false is written as its "no" value; only an unknown
// is absent.
//
// Facets that are left out everywhere, and why:
//   - target_marked: the rulebook has no mark. No Hunter's Mark or Hex exists
//     in conditions, and a condition the target holds with the attacker as
//     its source (a Bless, a Guiding Bolt glow, a Sanctuary) is not a mark.
//     Reading one as a mark would be the guess law 9 forbids.
//   - mode on attack and attacked: the mode is what the test settles once
//     every status has answered; it is the courier's to compute from those
//     answers, not a fact the event can carry in. A damage event carries its
//     attack's mode ([statusAttackMode]).
//   - spell: no event here is a cast. A spell attack's spell is the cast's
//     fact and belongs on [status.Cast].
//
// Facts the shape has no facet for are not invented here: an opportunity
// attack is [contributions.ActionFacts.Opportunity] on the frame, and "the
// first attack on your turn" lives in no frame at all.

// The named numbers the maker writes, beside the per-ability "<ability>_mod"
// and per-class "<class>_level" numbers ([statusHolderNumbers]).
const (
	// statusNumberAbilityMod is the attack's own ability modifier as
	// assembled.
	statusNumberAbilityMod = "ability_mod"
	// statusNumberLevel is a character's total level.
	statusNumberLevel = "level"
	// statusNumberDamage is one damage component's amount.
	statusNumberDamage = "damage"
)

// statusAttackInput is what an attack's status events are built from: the
// strike's frame, the assembled attack its action facts were read from, and
// the loaded cast.
//
// Frame is [strikeMachine.attackRollFrame] or [strikeMachine.executionFrame]:
// its Actor is the attacker and its Target, which must be known, the target.
// Attack is the profile [attackActionFacts] read for Frame.Action. Cast holds
// the participants' sheets.
type statusAttackInput struct {
	Frame  contributions.Frame
	Attack *combatActions.AttackProfile
	Cast   *Participants
}

// statusAttackEvent is the attack as its attacker hears it: [status.Attack],
// with the attacker as holder.
//
// Facts, and where each comes from:
//   - ability: Frame.Action.Ability, when the profile declares one. A stat
//     block declares none (Known("")), and that is left out: there is no
//     ability to name.
//   - reach: Frame.Action.Melee — melee or ranged. A thrown melee weapon is
//     ranged, as the delivery says.
//   - finesse: Frame.Action.Finesse, when the weapon was read. An unreadable
//     weapon leaves it out.
//   - hands: Frame.Action.TwoHanded, only when the attack names the hand its
//     weapon is held in (Frame.Action.WeaponSlot known and not ""). A stat
//     block names no hand and a spell attack has no weapon in a hand, so both
//     leave it out.
//   - weapon: the profile's category — yes for a weapon, natural or unarmed
//     attack, no for a spell attack.
//   - other_hand: the attacker's other hand ([statusOtherHand]) — left out
//     for a monster, for a two-handed grip and for an attack that names no
//     hand.
//   - armored: whether the attacker wears armor ([statusArmored]) — left out
//     for a monster.
//   - seen: Frame's attacker→target Sees, when visibility answered it.
//   - enemy_beside_target and ally_beside_target: [statusBesideTarget], read
//     from the frame's pairs as Sneak Attack and Pack Tactics read them.
//   - target_hurt: the target's sheet, current hit points below its maximum.
//     A target with no sheet in the cast leaves it out.
//
// Left out always: target_marked, mode and spell (see the file comment).
//
// Numbers: the attacker's own ([statusHolderNumbers]) and ability_mod, the
// attack's assembled ability modifier, when the profile declares an ability.
//
// Errors: [statusAttackInput.check]'s.
func statusAttackEvent(in *statusAttackInput) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	attacker, target := in.Frame.Actor, in.target()
	facts := statusAttackFacts(in.Frame, in.Attack, in.Cast)
	setYesNo(facts, status.FacetSeen, in.Frame.Pair(attacker, target).Sees)
	statusOtherHand(facts, in.Frame, in.Cast)
	statusArmored(facts, in.Cast, attacker)

	numbers := statusHolderNumbers(in.Cast, attacker)
	statusAbilityModifier(numbers, in.Frame)
	return generic.Event{Subject: status.Attack, Facts: facts, Numbers: numbers}, nil
}

// statusAttackedEvent is the same attack as its target hears it:
// [status.Attacked], with the target as holder.
//
// It carries the attack's facts exactly as [statusAttackEvent] does —
// ability, reach, finesse, hands, weapon, enemy_beside_target,
// ally_beside_target, target_hurt — and the holder's own facts from the
// target's side:
//   - seen: Frame's target→attacker Sees, when visibility answered it.
//   - armored: whether the target wears armor ([statusArmored]) — left out
//     for a monster.
//
// Left out, besides target_marked, mode and spell: other_hand, which is the
// attacker's grip — the target holds nothing in this attack.
//
// Numbers: the target's own ([statusHolderNumbers]).
//
// Errors: [statusAttackInput.check]'s.
func statusAttackedEvent(in *statusAttackInput) (generic.Event, error) {
	if err := in.check(); err != nil {
		return generic.Event{}, err
	}
	attacker, target := in.Frame.Actor, in.target()
	facts := statusAttackFacts(in.Frame, in.Attack, in.Cast)
	setYesNo(facts, status.FacetSeen, in.Frame.Pair(target, attacker).Sees)
	statusArmored(facts, in.Cast, target)

	return generic.Event{Subject: status.Attacked, Facts: facts, Numbers: statusHolderNumbers(in.Cast, target)}, nil
}

// statusDamageInput is what a blow's damage events are built from.
//
// Dealt is the damage as the door holds it: its AttackerID, TargetID, Frame
// (whose Actor is the attacker and whose Target, when known, is the target)
// and its Components, one damage type each. Attack is the profile of the
// attack that dealt it, or nil for damage no attack dealt (a failed save's
// damage), which leaves weapon out. Mode is the attack's mode
// ([statusAttackMode]), or "" for damage no attack roll decided, which leaves
// mode out. Cast holds the participants' sheets.
type statusDamageInput struct {
	Dealt  *dnd5eEvents.DamageChainEvent
	Attack *combatActions.AttackProfile
	Mode   generic.Value
	Cast   *Participants
}

// statusDamageEvents is the damage as its dealer hears it: one [status.Damage]
// per component, with the attacker as holder.
//
// Real damage is several components of different types (a dagger's piercing
// and a Divine Favor's radiant), and the shape's event names one type, so
// each component is its own event, in the order the components arrive. Each
// carries:
//   - type: the component's damage type. A component typed "none" or not
//     typed leaves it out.
//   - mode: the input's Mode, when it is one.
//   - the attack's facts, read from Dealt.Frame and Attack as
//     [statusAttackEvent] reads them: ability, reach, finesse, hands, weapon,
//     enemy_beside_target, ally_beside_target, target_hurt.
//   - the dealer's own: seen (attacker→target), other_hand, armored.
//
// Left out: target_marked and spell (see the file comment).
//
// Numbers: the attacker's own, ability_mod as on the attack, and damage, the
// component's total as dealt. The target's resistance has not been asked: the
// courier replaces damage with the taken amount before the target hears it.
//
// Errors: [statusDamageInput.check]'s.
func statusDamageEvents(in *statusDamageInput) ([]generic.Event, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	attacker, target := in.Dealt.AttackerID, in.Dealt.TargetID
	return in.perComponent(status.Damage, func(facts generic.Facts, numbers map[string]int) map[string]int {
		setYesNo(facts, status.FacetSeen, in.Dealt.Frame.Pair(attacker, target).Sees)
		statusOtherHand(facts, in.Dealt.Frame, in.Cast)
		statusArmored(facts, in.Cast, attacker)
		own := statusHolderNumbers(in.Cast, attacker)
		statusAbilityModifier(own, in.Dealt.Frame)
		for name, n := range numbers {
			own[name] = n
		}
		return own
	}), nil
}

// statusDamagedEvents is the same damage as its target hears it: one
// [status.Damaged] per component, with the target as holder, carrying the
// component's type, the mode and the attack's facts exactly as
// [statusDamageEvents] does, and the holder's own facts from the target's
// side: seen (target→attacker) and armored. other_hand, the attacker's grip,
// is left out.
//
// Numbers: the target's own, and damage, the component's total as dealt —
// the courier replaces it with the taken amount ([status.Taken]) before
// [status.Held.Hear].
//
// Errors: [statusDamageInput.check]'s.
func statusDamagedEvents(in *statusDamageInput) ([]generic.Event, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	attacker, target := in.Dealt.AttackerID, in.Dealt.TargetID
	return in.perComponent(status.Damaged, func(facts generic.Facts, numbers map[string]int) map[string]int {
		setYesNo(facts, status.FacetSeen, in.Dealt.Frame.Pair(target, attacker).Sees)
		statusArmored(facts, in.Cast, target)
		own := statusHolderNumbers(in.Cast, target)
		for name, n := range numbers {
			own[name] = n
		}
		return own
	}), nil
}

// perComponent builds one event of subject per component of the dealt
// damage, the side's own facts and numbers added by side.
func (in *statusDamageInput) perComponent(
	subject generic.Subject, side func(generic.Facts, map[string]int) map[string]int,
) []generic.Event {
	out := make([]generic.Event, 0, len(in.Dealt.Components))
	for i := range in.Dealt.Components {
		component := &in.Dealt.Components[i]
		facts := statusAttackFacts(in.Dealt.Frame, in.Attack, in.Cast)
		if component.DamageType != "" && component.DamageType != damage.None {
			facts[status.FacetType] = generic.Value(component.DamageType)
		}
		if in.Mode != "" {
			facts[status.FacetMode] = in.Mode
		}
		numbers := side(facts, map[string]int{statusNumberDamage: component.Total()})
		out = append(out, generic.Event{Subject: subject, Facts: facts, Numbers: numbers})
	}
	return out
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
// saves, with which ability, and the loaded cast — [SaveInput]'s SaverID and
// Ability.
type statusSaveInput struct {
	SaverID string
	Ability abilities.Ability
	Cast    *Participants
}

// statusSaveEvent is a saving throw as its saver hears it: [status.Save], with
// the saver as holder.
//
// Facts: ability, the save's ability. Left out: seen — a save is made with no
// frame and no sight read, so whether the saver sees what it saves against
// (Danger Sense's "effects that you can see") is unknown here.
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
	return generic.Event{
		Subject: status.Save,
		Facts:   generic.Facts{status.FacetAbility: generic.Value(in.Ability)},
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
		Facts:   generic.Facts{status.FacetAbility: generic.Value(ability)},
		Numbers: statusHolderNumbers(in.Cast, in.CheckerID),
	}, nil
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

// statusAttackFacts are the facts about the attack itself, the same whoever
// hears it: ability, reach, finesse, hands, weapon (from attack, when there
// is one), enemy_beside_target, ally_beside_target and target_hurt. Each is
// set only where frame (or the target's sheet in cast) knows it.
func statusAttackFacts(frame contributions.Frame, attack *combatActions.AttackProfile, cast *Participants) generic.Facts {
	facts := generic.Facts{}
	action := frame.Action
	if ability, known := action.Ability.Get(); known && ability != "" {
		facts[status.FacetAbility] = generic.Value(ability)
	}
	if melee, known := action.Melee.Get(); known {
		facts[status.FacetReach] = pick(melee, status.Melee, status.Ranged)
	}
	setYesNo(facts, status.FacetFinesse, action.Finesse)
	if slot, known := action.WeaponSlot.Get(); known && slot != "" {
		if two, known := action.TwoHanded.Get(); known {
			facts[status.FacetHands] = pick(two, status.Two, status.One)
		}
	}
	if attack != nil {
		switch attack.Category {
		case combatActions.AttackCategoryWeapon:
			facts[status.FacetWeapon] = status.Yes
		case combatActions.AttackCategorySpell:
			facts[status.FacetWeapon] = status.No
		}
	}
	if target, known := frame.Target.Get(); known {
		enemy, ally := statusBesideTarget(frame, target)
		setYesNo(facts, status.FacetEnemyBesideTarget, enemy)
		setYesNo(facts, status.FacetAllyBesideTarget, ally)
		if hp, maximum, ok := sheetHitPoints(cast, target); ok {
			facts[status.FacetTargetHurt] = pick(hp < maximum, status.Yes, status.No)
		}
	}
	return facts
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

// statusHolderNumbers are holder's own numbers a status may read by name:
// "<ability>_mod" for each of the six abilities ("con_mod"), from its sheet's
// own modifier; for a character, "<class>_level" for each class it has levels
// in ("barbarian_level") and "level", its total level. A monster has no class
// levels and no level, and those numbers are left out: a status that reads
// one fails to fill rather than reading zero. A holder with no sheet in the
// cast has no numbers. The map is the caller's.
func statusHolderNumbers(cast *Participants, holder string) map[string]int {
	numbers := map[string]int{}
	var sheet interface {
		GetAbilityModifier(ability abilities.Ability) int
	}
	var levels contributions.ClassLevels
	if c, ok := cast.Character(holder); ok {
		sheet, levels = c, c.ClassLevels()
		numbers[statusNumberLevel] = c.GetLevel()
	} else if m, ok := cast.Monster(holder); ok {
		sheet = m
	} else {
		return numbers
	}
	for _, ability := range abilities.AllAbilities() {
		numbers[string(ability)+"_mod"] = sheet.GetAbilityModifier(ability)
	}
	held, _ := levels.Get()
	for _, level := range held {
		numbers[string(level.Class)+"_level"] = level.Levels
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
