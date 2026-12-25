// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// FactWords is what a player is told about one fact when an effect turns on
// it: Unknown when the event did not carry the fact (the effect Depends),
// and, when the fact refused the effect, Is the words for the value the
// event had, or Other for any value Is does not name ("{got}" in it stands
// for that value).
type FactWords struct {
	Unknown string
	Is      map[effects.Value]string
	Other   string
}

// yesNoWords is words for a Yes/No fact: what is so when it is yes, and
// when it is no.
func yesNoWords(unknown, yes, no string) FactWords {
	return FactWords{Unknown: unknown, Is: map[effects.Value]string{Yes: yes, No: no}}
}

// factWords is every fact's words, one entry per facet (the test holds
// every facet [Decode] knows to one). "You" is the creature holding the
// status.
var factWords = map[effects.Facet]FactWords{
	FacetAbility: {Unknown: "Depends on which ability is used", Is: map[effects.Value]string{
		Str: "It uses Strength", Dex: "It uses Dexterity", Con: "It uses Constitution",
		Int: "It uses Intelligence", Wis: "It uses Wisdom", Cha: "It uses Charisma"}},
	FacetReach: {Unknown: "Depends on whether it is melee or ranged", Is: map[effects.Value]string{
		Melee: "It is a melee attack", Ranged: "It is a ranged attack"}},
	FacetFinesse: yesNoWords("Depends on whether the weapon has finesse",
		"The weapon has finesse", "The weapon does not have finesse"),
	FacetHands: {Unknown: "Depends on how many hands hold the weapon", Is: map[effects.Value]string{
		One: "The weapon is held in one hand", Two: "The weapon is held in two hands"}},
	FacetOtherHand: {Unknown: "Depends on what the other hand holds", Is: map[effects.Value]string{
		Empty: "The other hand is empty", Shield: "The other hand holds a shield", Weapon: "The other hand holds a weapon"}},
	FacetType:   {Unknown: "Depends on the type of damage", Other: "It is {got} damage"},
	FacetWeapon: yesNoWords("Depends on whether it is made with a weapon", "It is made with a weapon", "It is not made with a weapon"),
	FacetMode: {Unknown: "Depends on whether you have advantage", Is: map[effects.Value]string{
		ModeAdvantage: "You have advantage", ModeDisadvantage: "You have disadvantage", ModeNormal: "You have neither advantage nor disadvantage"}},
	FacetEnemyBesideTarget: yesNoWords("Depends on whether another enemy of the target is within 5 feet of it",
		"Another enemy of the target is within 5 feet of it", "No other enemy of the target is within 5 feet of it"),
	FacetAllyBesideTarget: yesNoWords("Depends on whether an ally of the attacker is within 5 feet of the target",
		"An ally of the attacker is within 5 feet of the target", "No ally of the attacker is within 5 feet of the target"),
	FacetArmored:      yesNoWords("Depends on whether you wear armor", "You wear armor", "You wear no armor"),
	FacetSeen:         yesNoWords("Depends on whether you can see it", "You can see it", "You cannot see it"),
	FacetTargetMarked: yesNoWords("Depends on whether the target bears your mark", "The target bears your mark", "The target does not bear your mark"),
	FacetTargetHurt: yesNoWords("Depends on whether the target is hurt",
		"The target is below its hit point maximum", "The target is at its hit point maximum"),
	FacetSpell: {Unknown: "Depends on which spell is cast", Other: "It is not a spell this works on"},
	FacetSave: {Unknown: "Depends on whether the save passed", Is: map[effects.Value]string{
		Passed: "The save passed", Failed: "The save failed"}},
	FacetRoll: {Unknown: "Depends on whether the roll passed", Is: map[effects.Value]string{
		Passed: "The roll passed", Failed: "The roll failed"}},
	FacetChoice: yesNoWords("Depends on the choice made", "The choice was yes", "The choice was no"),
	FacetFor:    {Unknown: "Depends on what it was for", Other: "It was for something else"},
	FacetStatus: {Unknown: "Depends on which status is given", Other: "It is not a status this works on"},
	FacetGiver:  {Unknown: "Depends on who gives it", Other: "Someone else gives it"},
	FacetWhose:  {Unknown: "Depends on whose turn it is", Other: "It is someone else's turn"},
	FacetLink:   {Unknown: "Depends on which link ended", Other: "A different link ended"},
	FacetLeft: {Unknown: "Depends on how many others still hold it", Is: map[effects.Value]string{
		"0": "No one else holds it any more", "1": "One other still holds it"}, Other: "{got} others still hold it"},
	effects.Reason:   {Unknown: "Depends on why it ended", Other: "It ended another way"},
	FacetCritical:    yesNoWords("Depends on whether it is a critical hit", "It is a critical hit", "It is not a critical hit"),
	FacetOpportunity: yesNoWords("Depends on whether it is an opportunity attack", "It is an opportunity attack", "It is not an opportunity attack"),
	FacetOffHand:     yesNoWords("Depends on whether it is an off-hand attack", "It is an off-hand attack", "It is not an off-hand attack"),
	FacetUnarmed:     yesNoWords("Depends on whether it is an unarmed strike", "It is an unarmed strike", "It is not an unarmed strike"),
	FacetWeaponKind: {Unknown: "Depends on whether the weapon is a melee or ranged weapon", Is: map[effects.Value]string{
		Melee: "It is a melee weapon", Ranged: "It is a ranged weapon"}},
	FacetMonkWeapon: yesNoWords("Depends on whether it is a monk weapon", "It is a monk weapon", "It is not a monk weapon"),
	FacetItem:       {Unknown: "Depends on which weapon is used", Other: "It is made with another weapon"},
	FacetSlot:       {Unknown: "Depends on which hand holds the weapon", Other: "The weapon is held in another hand"},
	FacetShield:     yesNoWords("Depends on whether you have a shield in hand", "You have a shield in hand", "You have no shield in hand"),
	FacetWithin5ft: yesNoWords("Depends on how far the attacker is from the target",
		"The attacker is within 5 feet of the target", "The attacker is not within 5 feet of the target"),
	FacetWithin30ft: yesNoWords("Depends on whether the attacker is within 30 feet of you",
		"The attacker is within 30 feet of you", "The attacker is not within 30 feet of you"),
	FacetHalved: yesNoWords("Depends on whether halving ran the count out",
		"Halving took the count to nothing", "The count ran out without halving"),
	FacetTarget:   {Unknown: "Depends on who is attacked", Other: "Someone else is attacked"},
	FacetAttacker: {Unknown: "Depends on who is attacking", Other: "Someone else is attacking"},
	FacetBy: {Unknown: "Depends on whether it comes by an attack roll or a saving throw", Is: map[effects.Value]string{
		ByAttackRoll: "It comes by an attack roll", BySave: "It comes by a saving throw"}},
	FacetHolderSeen:   yesNoWords("Depends on whether they can see you", "They can see you", "They cannot see you"),
	FacetTargetAlly:   yesNoWords("Depends on whether the target is your ally", "The target is your ally", "The target is not your ally"),
	FacetBesideHolder: yesNoWords("Depends on whether the target is within 5 feet of you", "The target is within 5 feet of you", "The target is not within 5 feet of you"),
	FacetHarms:        yesNoWords("Depends on whether it is aimed at an enemy", "It is aimed at an enemy", "It is not aimed at an enemy"),
	FacetToZero: yesNoWords("Depends on whether the damage would drop you to 0 hit points",
		"The damage would drop you to 0 hit points", "The damage would not drop you to 0 hit points"),
	FacetYourTurn: yesNoWords("Depends on whether it is your turn", "It is your turn", "It is not your turn"),
	FacetWhat: {Unknown: "Depends on what is asked", Is: map[effects.Value]string{
		CanMove: "It is about moving", CanAct: "It is about acting", CanNotice: "It is about noticing",
		CanSee: "It is about seeing", CanSpeak: "It is about speaking", CanUnequip: "It is about putting gear away"}},
	FacetCount: {Unknown: "Depends on which count ran out", Other: "A different count ran out"},
	FacetRollKind: {Unknown: "Depends on which d20 is rolled", Is: map[effects.Value]string{
		RollAttack: "It is an attack roll", RollSave: "It is a saving throw", RollCheck: "It is an ability check"}},
	FacetRadiant: yesNoWords("Depends on whether any of the damage is radiant", "Some of the damage is radiant", "None of the damage is radiant"),
	FacetForced:  yesNoWords("Depends on whether it was moved or walked", "It was moved, not walked", "It walked"),
}

// WhyInWords is why a did not apply, in a player's words: the fact it
// turned on ([effects.Answer] Facet and Got) through its [FactWords], or,
// for one of the status's own resources, how much of it is left. It is
// empty when a applies, and a.Why (the leaf's own text) when no fact
// decided it (an older overlapping status, a spent once-per, a From not
// held) or when the event had a value of an author's that the fact's words
// do not name.
func WhyInWords(a Answer) string {
	if a.State == effects.Applies {
		return ""
	}
	if a.Facet == "" {
		return a.Why
	}
	words, known := factWords[a.Facet]
	if !known {
		words = poolWords(a.Facet)
	}
	if a.State == effects.Depends {
		return words.Unknown
	}
	if said, ok := words.Is[a.Got]; ok {
		return said
	}
	if words.Other != "" {
		return strings.ReplaceAll(words.Other, "{got}", string(a.Got))
	}
	return a.Why
}

// poolWords is the words for one of a status's own resources, counted: a
// pool with none left, and one with some.
func poolWords(pool effects.Facet) FactWords {
	name := strings.ReplaceAll(string(pool), "_", " ")
	return FactWords{
		Unknown: "Depends on how many " + name + " are left",
		Is:      map[effects.Value]string{"0": "No " + name + " left"},
		Other:   "{got} " + name + " left",
	}
}
