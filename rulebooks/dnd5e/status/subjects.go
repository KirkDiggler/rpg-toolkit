// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// The events a 5e status hears, named from the holder's side. An effect's
// "on" and "once_per", and an ending's "on" and "unless", name one of these
// or the leaf's [effects.Ends]; [Decode] refuses any other word.
const (
	// Attack is the holder making an attack.
	Attack effects.Subject = "attack"
	// Attacked is the holder being attacked.
	Attacked effects.Subject = "attacked"
	// Damage is the holder dealing damage.
	Damage effects.Subject = "damage"
	// Damaged is the holder taking damage.
	Damaged effects.Subject = "damaged"
	// Save is the holder making a saving throw.
	Save effects.Subject = "save"
	// Check is the holder making an ability check.
	Check effects.Subject = "check"
	// Hit is the holder being hit by an attack, before damage is dealt.
	Hit effects.Subject = "hit"

	// AbilityScore is one of the holder's ability scores being worked out.
	AbilityScore effects.Subject = "ability_score"
	// Speed is the holder's speed being worked out.
	Speed effects.Subject = "speed"
	// ArmorClass is the holder's armor class being worked out.
	ArmorClass effects.Subject = "armor_class"
	// Sheet is the holder's sheet being read: what [Become] answers.
	Sheet effects.Subject = "sheet"

	// TurnStart is the holder's turn starting.
	TurnStart effects.Subject = "turn_start"
	// TurnEnd is the holder's turn ending.
	TurnEnd effects.Subject = "turn_end"
	// OtherTurnStart is another creature's turn starting.
	OtherTurnStart effects.Subject = "other_turn_start"
	// OtherTurnEnd is another creature's turn ending.
	OtherTurnEnd effects.Subject = "other_turn_end"
	// ShortRest is the holder finishing a short rest.
	ShortRest effects.Subject = "short_rest"
	// LongRest is the holder finishing a long rest.
	LongRest effects.Subject = "long_rest"

	// Cast is the holder casting a spell.
	Cast effects.Subject = "cast"
	// CastSeen is the holder seeing someone cast a spell.
	CastSeen effects.Subject = "cast_seen"
	// Inspire is the holder using bardic inspiration on someone.
	Inspire effects.Subject = "inspire"
	// Doused is the holder being put out with water.
	Doused effects.Subject = "doused"
	// StoodUp is the holder standing up.
	StoodUp effects.Subject = "stood_up"
	// LeftReach is someone leaving the holder's reach.
	LeftReach effects.Subject = "left_reach"
	// Given is a status about to be given to the holder, with the facts
	// FacetStatus and FacetGiver. A [Stop] answer keeps it from landing.
	Given effects.Subject = "given"
	// LinkEnded is a status that shares a link with one the holder holds
	// leaving someone, with the facts FacetLink and FacetLeft.
	LinkEnded effects.Subject = "link_ended"

	// SaveResult is the answer to an [AskSave] the status made, fired back
	// at it with the facts FacetSave and FacetFor.
	SaveResult effects.Subject = "save_result"
	// RollResult is the answer to an [AskRoll] the status made, fired back
	// at it with the facts FacetRoll and FacetFor.
	RollResult effects.Subject = "roll_result"
	// Choice is the answer to an [Offer] the status made, fired back at it
	// with the facts FacetChoice and FacetFor.
	Choice effects.Subject = "choice"

	// FightStart is a fight starting with the holder in it.
	FightStart effects.Subject = "fight_start"
	// FightEnd is the fight the holder is in ending.
	FightEnd effects.Subject = "fight_end"
	// RunEnd is the run (the site's play-through) the holder is in ending.
	RunEnd effects.Subject = "run_end"
	// Relocated is the holder being moved to another place of the site.
	Relocated effects.Subject = "relocated"
	// Lapsed is a named count of world rounds, kept by the host for this
	// status, running out. FacetCount names the count. The courier fires it
	// at the status the count was started for.
	Lapsed effects.Subject = "lapsed"

	// DroppedToZero is the holder having fallen to 0 hit points: fired
	// AFTER the damage has landed (raging ends here). To answer before
	// lethal damage lands, a status hears [Damaged] with FacetToZero Yes.
	DroppedToZero effects.Subject = "dropped_to_zero"
	// Targeted is the holder being chosen as the target of an attack or a
	// spell, before anything is rolled, with FacetAttacker (the chooser),
	// FacetBy and, for a spell, FacetSpell and FacetHarms. The targeting is
	// pending while its steps are carried out: a [Stop] among its answers,
	// or among the answers of a [SaveResult], [RollResult] or [Choice] fired
	// back while it is pending (sanctuary: the attacker saves, and on a
	// failure the attack is lost), loses the attack or the spell against the
	// holder.
	Targeted effects.Subject = "targeted"

	// Initiative is the holder's initiative being rolled: a question. Its
	// [Bonus] answers add to the roll; its [Mode] answers push it.
	Initiative effects.Subject = "initiative"
	// MaxHitPoints is the holder's hit point maximum being worked out: a
	// question. Its [Bonus] amounts add to the maximum.
	MaxHitPoints effects.Subject = "max_hit_points"
	// Can is the question "may the holder do this?", with FacetWhat one of
	// CanMove, CanAct, CanNotice or CanSpeak. A [Cannot] answer that names
	// it takes it away. See [CannotAny].
	Can effects.Subject = "can"
	// Appearance is the question "how is the holder seen?": what its body
	// does and what is drawn on it. Its answers are [Show]s with Does or
	// Drawn. See [SeenFrom].
	Appearance effects.Subject = "appearance"
	// Wield is the question asked while the holder's weapon attack is
	// assembled, before anything is rolled, with the attack's facts
	// (FacetUnarmed, FacetMonkWeapon, FacetWeaponKind, FacetItem, FacetSlot
	// and the rest). Its answers are [Use]s. Written "weapon" in data.
	Wield effects.Subject = "weapon"

	// Rolled is the holder's d20 rolled and seen, its outcome not yet
	// decided. FacetRollKind says which (RollAttack, RollSave or RollCheck)
	// and the roll's other facts ride along. The roll is pending while the
	// steps of this firing are carried out: an [Offer] heard here is put to
	// its chooser before the outcome is decided, the courier fires [Choice]
	// back at the offering status with the same facts and the number
	// "roll", and the [Bonus] and [Mode] answers that firing returns apply
	// to the pending roll.
	Rolled effects.Subject = "rolled"
	// OtherAttacked is a creature other than the holder being attacked,
	// before the roll, with the attack's facts and FacetTarget,
	// FacetAttacker, FacetTargetAlly and FacetBesideHolder. The attack is
	// pending: an [Offer] heard here is answered before the roll, and the
	// [Mode] answers of the [Choice] it brings back apply to the attacker's
	// pending roll.
	OtherAttacked effects.Subject = "other_attacked"
	// LeavingReach is the holder about to leave another creature's reach,
	// with FacetAttacker naming the creature whose reach it is. A [Stop]
	// answer here means the move provokes nothing from that creature.
	LeavingReach effects.Subject = "leaving_reach"
)

// The facts 5e names about an event. An event carries every one that
// applies; an effect's "when" names only the ones it cares about. A "when"
// may also name one of its status's own resources; [Decode] refuses any
// other word.
const (
	// FacetAbility is an [Ability]: what is rolled or worked out.
	FacetAbility effects.Facet = "ability"
	// FacetReach is Melee or Ranged.
	FacetReach effects.Facet = "reach"
	// FacetFinesse is Yes when the weapon has finesse.
	FacetFinesse effects.Facet = "finesse"
	// FacetHands is One or Two: the hands the weapon is held in.
	FacetHands effects.Facet = "hands"
	// FacetOtherHand is Empty, Shield or Weapon.
	FacetOtherHand effects.Facet = "other_hand"
	// FacetType is a [DamageType].
	FacetType effects.Facet = "type"
	// FacetWeapon is Yes when the attack or damage is made with a weapon.
	FacetWeapon effects.Facet = "weapon"
	// FacetMode is how the attack was rolled, once advantage and
	// disadvantage have cancelled: ModeAdvantage, ModeDisadvantage or
	// ModeNormal. A damage event carries its attack's mode.
	FacetMode effects.Facet = "mode"
	// FacetEnemyBesideTarget is Yes when another enemy of the creature being
	// attacked is within 5 feet of it and is not incapacitated. The enemy
	// need not be the attacker's ally: anyone hostile to the target counts.
	FacetEnemyBesideTarget effects.Facet = "enemy_beside_target"
	// FacetAllyBesideTarget is Yes when an ally of the attacker is within 5
	// feet of the target and is not incapacitated.
	FacetAllyBesideTarget effects.Facet = "ally_beside_target"
	// FacetArmored is Yes when the holder wears armor.
	FacetArmored effects.Facet = "armored"
	// FacetSeen is Yes when the holder can see what it is reacting to.
	FacetSeen effects.Facet = "seen"
	// FacetTargetMarked is Yes when the target bears the holder's mark.
	FacetTargetMarked effects.Facet = "target_marked"
	// FacetTargetHurt is Yes when the target is below its hit point maximum.
	FacetTargetHurt effects.Facet = "target_hurt"
	// FacetSpell names the spell being cast.
	FacetSpell effects.Facet = "spell"

	// FacetSave is Passed or Failed, on SaveResult.
	FacetSave effects.Facet = "save"
	// FacetRoll is Passed or Failed, on RollResult.
	FacetRoll effects.Facet = "roll"
	// FacetChoice is Yes or No, on Choice.
	FacetChoice effects.Facet = "choice"
	// FacetFor is what a save, roll or offer was for, as the asking do
	// named it.
	FacetFor effects.Facet = "for"

	// FacetStatus names the status about to be given, on Given.
	FacetStatus effects.Facet = "status"
	// FacetGiver names who gives it, on Given.
	FacetGiver effects.Facet = "giver"
	// FacetWhose names whose turn it is, on OtherTurnStart and OtherTurnEnd.
	FacetWhose effects.Facet = "whose"
	// FacetLink is the link that lost a holder, on LinkEnded.
	FacetLink effects.Facet = "link"
	// FacetLeft is how many statuses with that link are still held by
	// others, written as a number, on LinkEnded.
	FacetLeft effects.Facet = "left"

	// FacetCritical is Yes when the attack is a critical hit.
	FacetCritical effects.Facet = "critical"
	// FacetOpportunity is Yes when the attack is an opportunity attack.
	FacetOpportunity effects.Facet = "opportunity"
	// FacetOffHand is Yes when the attack is made with the off hand (the
	// two-weapon fighting bonus attack). FacetOtherHand says only what the
	// other hand holds.
	FacetOffHand effects.Facet = "off_hand"
	// FacetUnarmed is Yes when the attack is an unarmed strike.
	FacetUnarmed effects.Facet = "unarmed"
	// FacetWeaponKind is the weapon's category, Melee or Ranged, whatever
	// the attack's delivery (FacetReach): a thrown dagger is a melee weapon
	// attacking at range.
	FacetWeaponKind effects.Facet = "weapon_kind"
	// FacetMonkWeapon is Yes when the weapon is a monk weapon: a shortsword,
	// or a simple melee weapon without heavy or two-handed.
	FacetMonkWeapon effects.Facet = "monk_weapon"
	// FacetItem is the item id of the weapon the attack is made with.
	FacetItem effects.Facet = "weapon_item"
	// FacetSlot is the hand (equipment slot) the weapon is held in.
	FacetSlot effects.Facet = "weapon_slot"
	// FacetToZero, on [Damaged], is Yes when the damage would drop the
	// holder to 0 hit points. It is asked before the damage lands, so a
	// [LeaveAt] can answer it.
	FacetToZero effects.Facet = "to_zero"
	// FacetShield is Yes when the holder has a shield in hand. It is asked
	// outside an attack too (on ArmorClass); FacetOtherHand is the attack's
	// own view of the other hand.
	FacetShield effects.Facet = "shield"
	// FacetWithin5ft is Yes when the attacker is within 5 feet of the
	// target.
	FacetWithin5ft effects.Facet = "within_5ft"
	// FacetTarget is the id of the creature attacked, so a when can compare
	// it with a hole such as "$target" or "$giver".
	FacetTarget effects.Facet = "target"
	// FacetAttacker is the id of the creature attacking.
	FacetAttacker effects.Facet = "attacker"
	// FacetBy is how damage or an effect was delivered: ByAttackRoll or
	// BySave.
	FacetBy effects.Facet = "by"
	// FacetHolderSeen is Yes when the other creature of the event (the
	// attacker, on Attacked) can see the holder. FacetSeen is the holder's
	// own view.
	FacetHolderSeen effects.Facet = "holder_seen"
	// FacetTargetAlly, on OtherAttacked, is Yes when the target is the
	// holder's ally.
	FacetTargetAlly effects.Facet = "target_ally"
	// FacetBesideHolder, on OtherAttacked, is Yes when the target is within
	// 5 feet of the holder.
	FacetBesideHolder effects.Facet = "beside_holder"
	// FacetHarms, on Cast and Targeted, is Yes when the spell harms a
	// creature other than its caster.
	FacetHarms effects.Facet = "harms"
	// FacetYourTurn is Yes when the event happens on the holder's own turn.
	FacetYourTurn effects.Facet = "your_turn"
	// FacetWhat is what is asked on Can: CanMove, CanAct, CanNotice,
	// CanSpeak or CanUnequip.
	FacetWhat effects.Facet = "what"
	// FacetCount names the count that ran out, on Lapsed.
	FacetCount effects.Facet = "count"
	// FacetRollKind is which d20 was rolled, on Rolled: RollAttack,
	// RollSave or RollCheck.
	FacetRollKind effects.Facet = "roll_kind"
)

// Ability is one of the six scores. It is a fact's value.
type Ability = effects.Value

// The six abilities.
const (
	// Str is Strength.
	Str Ability = "str"
	// Dex is Dexterity.
	Dex Ability = "dex"
	// Con is Constitution.
	Con Ability = "con"
	// Int is Intelligence.
	Int Ability = "int"
	// Wis is Wisdom.
	Wis Ability = "wis"
	// Cha is Charisma.
	Cha Ability = "cha"
)

// DamageType is a kind of damage. It is a fact's value.
type DamageType = effects.Value

// The thirteen damage types.
const (
	// Acid damage.
	Acid DamageType = "acid"
	// Bludgeoning damage.
	Bludgeoning DamageType = "bludgeoning"
	// Cold damage.
	Cold DamageType = "cold"
	// Fire damage.
	Fire DamageType = "fire"
	// Force damage.
	Force DamageType = "force"
	// Lightning damage.
	Lightning DamageType = "lightning"
	// Necrotic damage.
	Necrotic DamageType = "necrotic"
	// Piercing damage.
	Piercing DamageType = "piercing"
	// Poison damage.
	Poison DamageType = "poison"
	// Psychic damage.
	Psychic DamageType = "psychic"
	// Radiant damage.
	Radiant DamageType = "radiant"
	// Slashing damage.
	Slashing DamageType = "slashing"
	// Thunder damage.
	Thunder DamageType = "thunder"
)

// The other fact values 5e uses.
const (
	// Melee is a FacetReach value.
	Melee effects.Value = "melee"
	// Ranged is a FacetReach value.
	Ranged effects.Value = "ranged"
	// Yes is a yes-or-no fact's yes, and FacetChoice's yes.
	Yes effects.Value = "yes"
	// No is a yes-or-no fact's no, and FacetChoice's no.
	No effects.Value = "no"
	// One is a FacetHands value.
	One effects.Value = "one"
	// Two is a FacetHands value.
	Two effects.Value = "two"
	// Empty is a FacetOtherHand value: nothing in the other hand.
	Empty effects.Value = "empty"
	// Shield is a FacetOtherHand value.
	Shield effects.Value = "shield"
	// Weapon is a FacetOtherHand value.
	Weapon effects.Value = "weapon"
	// Passed is a FacetSave or FacetRoll value.
	Passed effects.Value = "passed"
	// Failed is a FacetSave or FacetRoll value.
	Failed effects.Value = "failed"

	// ModeAdvantage is a FacetMode value and a [Mode] toward advantage.
	ModeAdvantage effects.Value = "advantage"
	// ModeDisadvantage is a FacetMode value and a [Mode] toward
	// disadvantage.
	ModeDisadvantage effects.Value = "disadvantage"
	// ModeNormal is a FacetMode value: neither, or both cancelled.
	ModeNormal effects.Value = "normal"

	// ByAttackRoll is a FacetBy value: delivered by an attack roll.
	ByAttackRoll effects.Value = "attack_roll"
	// BySave is a FacetBy value: delivered by a saving throw.
	BySave effects.Value = "save"

	// CanMove is a FacetWhat value: moving.
	CanMove effects.Value = "move"
	// CanAct is a FacetWhat value: taking actions, bonus actions and
	// reactions.
	CanAct effects.Value = "act"
	// CanNotice is a FacetWhat value: seeing and hearing.
	CanNotice effects.Value = "notice"
	// CanSpeak is a FacetWhat value: speaking.
	CanSpeak effects.Value = "speak"
	// CanUnequip is a FacetWhat value: putting away or dropping what is in
	// a hand (shillelagh keeps its club in hand).
	CanUnequip effects.Value = "unequip"

	// RollAttack is a FacetRollKind value: an attack roll.
	RollAttack effects.Value = "attack"
	// RollSave is a FacetRollKind value: a saving throw.
	RollSave effects.Value = "save"
	// RollCheck is a FacetRollKind value: an ability check.
	RollCheck effects.Value = "check"
)

// subjects and facets are the words a status may use in an "on" and in a
// "when". A word that is not here is refused when the status is read, so a
// typo cannot load and then never fire.
var (
	subjects = wordSet(Attack, Attacked, Damage, Damaged, Save, Check, Hit,
		AbilityScore, Speed, ArmorClass, Sheet,
		TurnStart, TurnEnd, OtherTurnStart, OtherTurnEnd, ShortRest, LongRest,
		Cast, CastSeen, Inspire, Doused, StoodUp, LeftReach, Given, LinkEnded,
		SaveResult, RollResult, Choice, effects.Ends,
		FightStart, FightEnd, RunEnd, Relocated, Lapsed, DroppedToZero, Initiative, MaxHitPoints,
		Can, Appearance, Wield, Rolled, OtherAttacked, LeavingReach, Targeted, effects.Taken)
	facets = wordSet(FacetAbility, FacetReach, FacetFinesse, FacetHands, FacetOtherHand, FacetType,
		FacetWeapon, FacetMode, FacetEnemyBesideTarget, FacetAllyBesideTarget, FacetArmored, FacetSeen,
		FacetTargetMarked, FacetTargetHurt, FacetSpell, FacetSave, FacetRoll, FacetChoice, FacetFor,
		FacetStatus, FacetGiver, FacetWhose, FacetLink, FacetLeft, effects.Reason,
		FacetCritical, FacetOpportunity, FacetOffHand, FacetUnarmed, FacetWeaponKind, FacetMonkWeapon,
		FacetItem, FacetSlot, FacetShield, FacetWithin5ft, FacetTarget, FacetAttacker, FacetBy,
		FacetHolderSeen, FacetTargetAlly, FacetBesideHolder, FacetHarms, FacetToZero,
		FacetYourTurn, FacetWhat, FacetCount, FacetRollKind)
)

// wordSet is the words given, as a set.
func wordSet[W comparable](words ...W) map[W]bool {
	out := make(map[W]bool, len(words))
	for _, word := range words {
		out[word] = true
	}
	return out
}
