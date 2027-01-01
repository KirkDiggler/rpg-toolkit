// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// FactWords is what a player is told about one fact when an effect turns on
// it: Unknown when the event did not carry the fact (the effect Depends);
// Is the words for the value the event had, whether the fact refused the
// effect or met it; Other, when the fact refused the effect, for any value
// Is does not name; and Met, when the fact met it, for any value Is does
// not name, empty when such a value says nothing worth telling ("{got}" in
// Other and Met stands for that value). The words speak to the holder
// ("you"); Theirs is the same words for anyone else reading the holder's
// row, "{holder}" naming it, and is nil when the words never say you.
type FactWords struct {
	Unknown string
	Is      map[effects.Value]string
	Other   string
	Met     string
	Theirs  *FactWords
}

// yesNoWords is words for a Yes/No fact: what is so when it is yes, and
// when it is no.
func yesNoWords(unknown, yes, no string) FactWords {
	return FactWords{Unknown: unknown, Is: map[effects.Value]string{Yes: yes, No: no}}
}

// twoVoices is a Yes/No fact's words to the holder, then to anyone else.
func twoVoices(yours, theirs FactWords) FactWords {
	yours.Theirs = &theirs
	return yours
}

// factWords is every fact's words, one entry per facet (the test holds
// every facet [Decode] knows to one). "You" is the creature holding the
// status.
var factWords = map[effects.Facet]FactWords{
	FacetAbility: {Unknown: "Depends on which ability is used", Is: map[effects.Value]string{
		Str: "It uses Strength", Dex: "It uses Dexterity", Con: "It uses Constitution",
		Int: "It uses Intelligence", Wis: "It uses Wisdom", Cha: "It uses Charisma",
		NoAbility: "It uses no ability"}},
	FacetReach: {Unknown: "Depends on whether it is melee or ranged", Is: map[effects.Value]string{
		Melee: "It is a melee attack", Ranged: "It is a ranged attack"}},
	FacetFinesse: yesNoWords("Depends on whether the weapon has finesse",
		"The weapon has finesse", "The weapon does not have finesse"),
	FacetHands: {Unknown: "Depends on how many hands hold the weapon", Is: map[effects.Value]string{
		One: "The weapon is held in one hand", Two: "The weapon is held in two hands"}},
	FacetOtherHand: {Unknown: "Depends on what the other hand holds", Is: map[effects.Value]string{
		Empty: "The other hand is empty", Shield: "The other hand holds a shield", Weapon: "The other hand holds a weapon"}},
	FacetType:   {Unknown: "Depends on the type of damage", Other: "It is {got} damage", Met: "It is {got} damage"},
	FacetWeapon: yesNoWords("Depends on whether it is made with a weapon", "It is made with a weapon", "It is not made with a weapon"),
	FacetMode: {Unknown: "Depends on whether the attack has advantage", Is: map[effects.Value]string{
		ModeAdvantage: "The attack has advantage", ModeDisadvantage: "The attack has disadvantage", ModeNormal: "The attack has neither advantage nor disadvantage"}},
	FacetEnemyBesideTarget: yesNoWords("Depends on whether another enemy of the target is within 5 feet of it",
		"Another enemy of the target is within 5 feet of it", "No other enemy of the target is within 5 feet of it"),
	FacetAllyBesideTarget: yesNoWords("Depends on whether an ally of the attacker is within 5 feet of the target",
		"An ally of the attacker is within 5 feet of the target", "No ally of the attacker is within 5 feet of the target"),
	FacetArmored: twoVoices(yesNoWords("Depends on whether you wear armor", "You wear armor", "You wear no armor"),
		yesNoWords("Depends on whether {holder} wears armor", "{holder} wears armor", "{holder} wears no armor")),
	FacetSeen: twoVoices(yesNoWords("Depends on whether you can see it", "You can see it", "You cannot see it"),
		yesNoWords("Depends on whether {holder} can see it", "{holder} can see it", "{holder} cannot see it")),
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
	FacetSpends:      spendsWords(),
	FacetUnarmed:     yesNoWords("Depends on whether it is an unarmed strike", "It is an unarmed strike", "It is not an unarmed strike"),
	FacetWeaponKind: {Unknown: "Depends on whether the weapon is a melee or ranged weapon", Is: map[effects.Value]string{
		Melee: "It is a melee weapon", Ranged: "It is a ranged weapon"}},
	FacetMonkWeapon: yesNoWords("Depends on whether it is a monk weapon", "It is a monk weapon", "It is not a monk weapon"),
	FacetItem:       {Unknown: "Depends on which weapon is used", Other: "It is made with another weapon"},
	FacetSlot:       {Unknown: "Depends on which hand holds the weapon", Other: "The weapon is held in another hand"},
	FacetShield: twoVoices(yesNoWords("Depends on whether you have a shield in hand", "You have a shield in hand", "You have no shield in hand"),
		yesNoWords("Depends on whether {holder} has a shield in hand", "{holder} has a shield in hand", "{holder} has no shield in hand")),
	FacetWithin5ft: yesNoWords("Depends on how far the attacker is from the target",
		"The attacker is within 5 feet of the target", "The attacker is not within 5 feet of the target"),
	FacetWithin30ft: twoVoices(yesNoWords("Depends on whether the attacker is within 30 feet of you",
		"The attacker is within 30 feet of you", "The attacker is not within 30 feet of you"),
		yesNoWords("Depends on whether the attacker is within 30 feet of {holder}",
			"The attacker is within 30 feet of {holder}", "The attacker is not within 30 feet of {holder}")),
	FacetHalved: yesNoWords("Depends on whether halving ran the count out",
		"Halving took the count to nothing", "The count ran out without halving"),
	FacetTarget:   {Unknown: "Depends on who is attacked", Other: "Someone else is attacked"},
	FacetAttacker: {Unknown: "Depends on who is attacking", Other: "Someone else is attacking"},
	FacetBy: {Unknown: "Depends on whether it comes by an attack roll or a saving throw", Is: map[effects.Value]string{
		ByAttackRoll: "It comes by an attack roll", BySave: "It comes by a saving throw"}},
	FacetHolderSeen: twoVoices(yesNoWords("Depends on whether you are seen", "You are seen", "You are unseen"),
		yesNoWords("Depends on whether {holder} is seen", "{holder} is seen", "{holder} is unseen")),
	FacetTargetAlly: twoVoices(yesNoWords("Depends on whether the target is your ally", "The target is your ally", "The target is not your ally"),
		yesNoWords("Depends on whether the target is {holder}'s ally", "The target is {holder}'s ally", "The target is not {holder}'s ally")),
	FacetBesideHolder: twoVoices(yesNoWords("Depends on whether the target is within 5 feet of you", "The target is within 5 feet of you", "The target is not within 5 feet of you"),
		yesNoWords("Depends on whether the target is within 5 feet of {holder}", "The target is within 5 feet of {holder}", "The target is not within 5 feet of {holder}")),
	FacetRoller: {Unknown: "Depends on who rolled", Other: "Someone else rolled"},
	FacetRollerAlly: twoVoices(yesNoWords("Depends on whether the one rolling is your ally", "The one rolling is your ally", "The one rolling is not your ally"),
		yesNoWords("Depends on whether the one rolling is {holder}'s ally", "The one rolling is {holder}'s ally", "The one rolling is not {holder}'s ally")),
	FacetWithin60ft: twoVoices(yesNoWords("Depends on whether the one rolling is within 60 feet of you",
		"The one rolling is within 60 feet of you", "The one rolling is not within 60 feet of you"),
		yesNoWords("Depends on whether the one rolling is within 60 feet of {holder}",
			"The one rolling is within 60 feet of {holder}", "The one rolling is not within 60 feet of {holder}")),
	FacetHolderHeard: twoVoices(yesNoWords("Depends on whether you can be heard", "You can be heard", "You cannot be heard"),
		yesNoWords("Depends on whether {holder} can be heard", "{holder} can be heard", "{holder} cannot be heard")),
	FacetHarms: yesNoWords("Depends on whether it is aimed at an enemy", "It is aimed at an enemy", "It is not aimed at an enemy"),
	FacetToZero: twoVoices(yesNoWords("Depends on whether the damage would drop you to 0 hit points",
		"The damage would drop you to 0 hit points", "The damage would not drop you to 0 hit points"),
		yesNoWords("Depends on whether the damage would drop {holder} to 0 hit points",
			"The damage would drop {holder} to 0 hit points", "The damage would not drop {holder} to 0 hit points")),
	FacetYourTurn: twoVoices(yesNoWords("Depends on whether it is your turn", "It is your turn", "It is not your turn"),
		yesNoWords("Depends on whether it is {holder}'s turn", "It is {holder}'s turn", "It is not {holder}'s turn")),
	FacetWhat: {Unknown: "Depends on what is asked", Is: map[effects.Value]string{
		CanMove: "It is about moving", CanAct: "It is about acting", CanReact: "It is about reacting", CanNotice: "It is about noticing",
		CanSee: "It is about seeing", CanSpeak: "It is about speaking", CanUnequip: "It is about putting gear away"}},
	FacetCount: {Unknown: "Depends on which count ran out", Other: "A different count ran out"},
	FacetRollKind: {Unknown: "Depends on which d20 is rolled", Is: map[effects.Value]string{
		RollAttack: "It is an attack roll", RollSave: "It is a saving throw", RollCheck: "It is an ability check"}},
	FacetRadiant: yesNoWords("Depends on whether any of the damage is radiant", "Some of the damage is radiant", "None of the damage is radiant"),
	FacetForced:  yesNoWords("Depends on whether it was moved or walked", "It was moved, not walked", "It walked"),
	FacetProficient: yesNoWords("Depends on whether the check adds the proficiency bonus",
		"The check adds the proficiency bonus", "The check does not add the proficiency bonus"),
}

// causeWords is the words for each [effects.Cause]: why an effect did not
// apply when no fact decided it, to the holder and then to anyone else. A
// cause's words are its Other; it has no Unknown, since a cause is never a
// Depends. CauseShort says what a short pool's own words say ("... left").
var causeWords = map[effects.Cause]FactWords{
	effects.CauseOverlap: {Other: "Another one already applies to you",
		Theirs: &FactWords{Other: "Another one already applies to {holder}"}},
	effects.CauseOncePer: {Other: "Already used; it comes back later",
		Theirs: &FactWords{Other: "{holder} already used it; it comes back later"}},
	effects.CauseFromNotHeld: {Other: "You do not have what it draws on",
		Theirs: &FactWords{Other: "{holder} does not have what it draws on"}},
	effects.CauseShort: {Other: "Not enough left",
		Theirs: &FactWords{Other: "{holder} does not have enough left"}},
}

// notGivenWords is what a player is told about a status seen without what
// it was given with ([ErrNothingGiven]): what it does depends on that.
var notGivenWords = FactWords{Unknown: "Depends on how it was given to you",
	Theirs: &FactWords{Unknown: "Depends on how it was given to {holder}"}}

// WhyNotGiven is the Why of a depending row for a status seen without what
// it was given with (a sighting carries no giver or DC, so [Game.Give]
// refuses with [ErrNothingGiven]): spoken to the holder when holder is
// empty, naming it otherwise, as [WhyInWords].
func WhyNotGiven(holder string) string {
	return voiced(notGivenWords, holder).Unknown
}

// cannotReadWords is what a player is told about a status [Game.Give]
// refuses for a reason not theirs to fix ([ErrCannotRead]), {title} its
// title as a player is shown it.
var cannotReadWords = FactWords{Unknown: "{title} on you cannot be read here",
	Theirs: &FactWords{Unknown: "{title} on {holder} cannot be read here"}}

// noLongerKnownWords is what a player is told about a held status the game
// no longer knows ([InertGone]), {title} its title or, when it has none,
// its id.
var noLongerKnownWords = FactWords{Unknown: "{title} on you is no longer known",
	Theirs: &FactWords{Unknown: "{title} on {holder} is no longer known"}}

// WhyCannotRead is the row's sentence for a status [Game.Give] refuses
// with [ErrCannotRead], titled title (as [TitleOf] says it): spoken to
// the holder when holder is empty, naming it otherwise, as [WhyNotGiven].
// The refusal's own words stay on the error, for a host.
func WhyCannotRead(title, holder string) string {
	return strings.ReplaceAll(voiced(cannotReadWords, holder).Unknown, "{title}", title)
}

// WhyNoLongerKnown is the row's sentence for a held status the game no
// longer knows ([InertGone]), titled title (as [TitleOf] says it): spoken
// to the holder when holder is empty,
// naming it otherwise, as [WhyNotGiven].
func WhyNoLongerKnown(title, holder string) string {
	return strings.ReplaceAll(voiced(noLongerKnownWords, holder).Unknown, "{title}", title)
}

// WhyInWords is why a applied or did not, in a player's words, spoken to
// the holder when holder is empty and naming the holder (its name, as a
// player is shown it) otherwise.
//
// When a applies it is what the alternative that matched met
// ([effects.Answer] Met), each fact through its [FactWords] (Is, or Met
// for a value Is does not name; a resource of the status's own, how much
// is left), in facet order and joined by "; "; a fact whose words say
// nothing of the value is left out, and an effect with no when has none.
//
// When a does not apply it is the fact it turned on ([effects.Answer]
// Facet and Got) through its [FactWords], or, for one of the status's own
// resources, how much of it is left, or the cause no fact decided
// ([effects.Answer] Because); and a.Why (the leaf's own text) when neither
// a fact nor a cause decided it, or when the event had a value of an
// author's that the fact's words do not name.
//
// It is said with the rulebook's game ([RulebookGame]), so a fact about a
// world status is said without its name ([Game.WhyInWords]).
func WhyInWords(a Answer, holder string) string {
	return RulebookGame().WhyInWords(a, holder)
}

// WhyInWords is [WhyInWords] said with g: a fact asking whether the target
// holds a status ([TargetHolds]) names the status as g has it when a sheet
// would show it ([holdsWords]), a world status's author's name included.
func (g *Game) WhyInWords(a Answer, holder string) string {
	if a.State == effects.Applies {
		return g.metInWords(a.Met, holder)
	}
	if a.Facet == "" {
		words, known := causeWords[a.Because]
		if !known {
			return a.Why
		}
		return voiced(words, holder).Other
	}
	words := voiced(g.factWordsOf(a.Facet), holder)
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

// metInWords is what met holds in words, spoken as [WhyInWords]: each
// facet in order, through its words' Is or Met, joined by "; ".
func (g *Game) metInWords(met effects.Facts, holder string) string {
	var said []string
	for _, f := range slices.Sorted(maps.Keys(met)) {
		words := voiced(g.factWordsOf(f), holder)
		got := met[f]
		if is, ok := words.Is[got]; ok {
			said = append(said, is)
			continue
		}
		if words.Met != "" {
			said = append(said, strings.ReplaceAll(words.Met, "{got}", string(got)))
		}
	}
	return strings.Join(said, "; ")
}

// voiced is words as told to the holder (holder empty), or as told to
// anyone else about the holder named holder.
func voiced(words FactWords, holder string) FactWords {
	if holder == "" || words.Theirs == nil {
		return words
	}
	theirs := *words.Theirs
	name := func(s string) string { return strings.ReplaceAll(s, "{holder}", holder) }
	out := FactWords{Unknown: name(theirs.Unknown), Other: name(theirs.Other), Met: name(theirs.Met)}
	if theirs.Is != nil {
		out.Is = make(map[effects.Value]string, len(theirs.Is))
		for v, said := range theirs.Is {
			out.Is[v] = name(said)
		}
	}
	return out
}

// poolWords is the words for one of a status's own resources, counted: a
// pool with none left, and one with some, to the holder and to anyone else.
func poolWords(pool effects.Facet) FactWords {
	name := strings.ReplaceAll(string(pool), "_", " ")
	return FactWords{
		Unknown: "Depends on how many " + name + " you have left",
		Is:      map[effects.Value]string{"0": "No " + name + " left"},
		Other:   "Only {got} " + name + " left",
		Met:     "You have {got} " + name + " left",
		Theirs: &FactWords{
			Unknown: "Depends on how many " + name + " {holder} has left",
			Is:      map[effects.Value]string{"0": "{holder} has no " + name + " left"},
			Other:   "{holder} has only {got} " + name + " left",
			Met:     "{holder} has {got} " + name + " left",
		},
	}
}

// spendsWords is [FacetSpends]' words: one line per action-banked capacity,
// from the capacity's own noun, and one for an attack that spends none.
func spendsWords() FactWords {
	is := map[effects.Value]string{NoCapacity: "It spends no banked attack"}
	for _, key := range capacity.Types() {
		if capacity.IsActionBanked(key) {
			is[effects.Value(key)] = "It is made as " + article(capacity.Nouns(key)[0]) + " " + capacity.Nouns(key)[0]
		}
	}
	return FactWords{Unknown: "Depends on which banked attack it is made from", Is: is}
}

// article is "a" or "an" for noun.
func article(noun string) string {
	if noun != "" && strings.ContainsRune("aeiouAEIOU", rune(noun[0])) {
		return "an"
	}
	return "a"
}
