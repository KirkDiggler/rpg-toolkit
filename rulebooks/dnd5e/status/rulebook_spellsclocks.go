// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// rulebook_spellsclocks.go is the spells with clocks and markers, ported
// from rulebooks/dnd5e/conditions as statuses written as Go values: blade
// ward, true strike, vicious mockery, guiding bolt, shillelagh, sanctuary,
// sanctuary's immunity and commanded. Each Name is the bare id of the old
// condition's ref ("blade_ward"), the kind of id a site author's words
// name a status by, since a game's statuses are one namespace. Each does what the old
// condition does, including where that departs from the 5e text; each
// status's godoc names its departures.
//
// "A rest" in the old code (conditions/rest.go subscribeRemoveOnRest, and
// the conditions that subscribe RestTopic themselves) is any rest, so each
// of these ends on ShortRest and on LongRest. The old CombatEndTopic is
// FightEnd.

// spellsclocksRests is the two endings every one of these has: a short
// rest and a long rest.
var spellsclocksRests = []effects.Ending{
	{On: []effects.Subject{ShortRest}, Why: ReasonRested},
	{On: []effects.Subject{LongRest}, Why: ReasonRested},
}

// spellsclocksEnds is the fight's end and any rest, the endings these share,
// with extra endings first.
func spellsclocksEnds(extra ...effects.Ending) []effects.Ending {
	out := append([]effects.Ending{}, extra...)
	out = append(out, effects.Ending{On: []effects.Subject{FightEnd}, Why: ReasonFightEnded})
	return append(out, spellsclocksRests...)
}

// spellsclocksRecast is the ending that makes a status replace by giver:
// held under Stack, so two givers' stand side by side, it ends when the
// same giver gives another of name ([Given] is heard before the new one
// lands, with FacetStatus and FacetGiver; "$giver" is this one's giver).
// That is the old address of member, ref and caster: a same-caster recast
// replaced, another caster's stood beside it.
func spellsclocksRecast(name string) effects.Ending {
	return effects.Ending{
		Name: "recast", On: []effects.Subject{Given},
		When: []effects.When{{FacetStatus: {effects.Value(name)}, FacetGiver: {"$" + GiverHole}}},
		Why:  ReasonRecast,
	}
}

// spellsclocksDrain is a change that drains one of resource.
func spellsclocksDrain(resource string) pools.Change {
	return pools.Change{Drain: map[string]pools.Amount{resource: {N: 1}}}
}

// spellsclocksBladeWard is Blade Ward on its caster: resistance to
// bludgeoning, piercing and slashing damage dealt by a weapon attack, for
// two of the caster's own turn ends (the casting turn's end is the first,
// so the ward lasts to the end of the caster's next turn), the fight, or a
// rest.
//
// "A weapon attack" is read from how the damage arrived: by an attack roll
// with a weapon (the old frame's roll kind and weapon pool), never from the
// component's stamp. A save's damage and a spell attack are not warded. The
// count is the number "turn_ends" given with it (the content's
// {"turn_ends":2}, spells/cast.go BladeWardTurnEnds): its "turns" pool is
// sized by the giving ([Game.Give]), and a giving without it is refused.
var spellsclocksBladeWard = Status{
	Name:   "blade_ward",
	Title:  "Blade Ward",
	Detail: "You have resistance to bludgeoning, piercing, and slashing damage from weapon attacks until the end of your next turn.",
	// Two wards stand side by side, each with its own count, and ward no
	// more than one: Overlap (rpg-project#1932).
	Again:         effects.Overlap,
	Resources:     pools.Pool{"turns": {From: NumberTurnEnds}},
	EndsWhenEmpty: []string{"turns"},
	Ends:          spellsclocksEnds(),
	Effects: []Effect{
		{
			Name: "ward", On: []effects.Subject{Damaged},
			When: []effects.When{{
				FacetWeapon: {Yes}, FacetBy: {ByAttackRoll},
				FacetType: {Bludgeoning, Piercing, Slashing},
			}},
			Do: []Do{Resistance{}},
		},
		{Name: "clock", On: []effects.Subject{TurnEnd}, Change: spellsclocksDrain("turns")},
	},
}

// spellsclocksTrueStrike is True Strike on its caster: advantage on the
// caster's next attack against the creature given as $target, then spent.
// It keeps its own clock, blade ward's shape: two of its caster's own turn
// ends (the number "turn_ends" given with it, spells/cast.go
// TrueStrikeTurnEnds; the casting turn's end is the first, so it lasts to
// the end of the caster's next turn), drained from its "turns" pool; the
// last ends it expired, as spell_lasting's turn ends did. A
// caster outside a fight takes no turns, so for one it goes after one round
// instead: a one-round count started as it is taken only outside a fight
// ([Count] OutsideFight), whose lapse ends it expired. The spell is
// concentration, so it is given under the casting's link beside
// concentrating, whose break ends it and which it lets go as it ends
// (members_empty); no spell_lasting keeps it. The fight's end and a rest
// end it too.
//
// Departs from 5e on purpose (conditions/true_strike.go): RAW gives the
// advantage on the caster's next turn; this is the caster's next attack
// against that target, whenever it comes within the clock. It is spent when
// the attack fires, which in the old code was the attack's assembly, before
// the roll (a cancelled attack still spent it), unlike guiding bolt.
var spellsclocksTrueStrike = Status{
	Name:   "true_strike",
	Title:  "True Strike",
	Detail: "Your next attack against the chosen target has advantage.",
	// Two castings both stand, each against its own target and spent on
	// its own attack: Stack (rpg-project#1932).
	Again:         effects.Stack,
	Resources:     pools.Pool{"uses": {Max: 1, Have: 1}, "turns": {From: NumberTurnEnds}},
	EndsWhenEmpty: []string{"uses"},
	Ends: spellsclocksEnds(
		effects.Ending{Name: "duration", On: []effects.Subject{TurnEnd}, When: []effects.When{{"turns": {"1"}}}, Why: ReasonExpired},
		effects.Ending{Name: countTrueStrike + " lapses", On: []effects.Subject{Lapsed},
			When: []effects.When{{FacetCount: {countTrueStrike}}}, Why: ReasonExpired}),
	Effects: []Effect{
		{
			Name: "advantage", On: []effects.Subject{Attack},
			When:   []effects.When{{FacetTarget: {"$target"}}},
			Change: spellsclocksDrain("uses"),
			Do:     []Do{Mode{Toward: ModeAdvantage}},
		},
		{Name: "clock", On: []effects.Subject{TurnEnd}, Change: spellsclocksDrain("turns")},
		{Name: countTrueStrike + " starts", On: []effects.Subject{effects.Taken},
			Do: []Do{Count{Name: countTrueStrike, Rounds: 1, OutsideFight: true}}},
	},
}

// countTrueStrike is the name of true strike's one-round count, started
// only for a caster outside a fight.
const countTrueStrike = "outside a fight"

// spellsclocksViciousMockery is Vicious Mockery on the mocked creature:
// disadvantage on its next attack roll, against anyone, then spent. It ends
// at the mocked creature's first turn end (the end of its next turn, since
// it is given on the bard's), the fight's end, or a rest.
var spellsclocksViciousMockery = Status{
	Name:   "vicious_mockery",
	Title:  "Vicious Mockery",
	Detail: "Your next attack roll has disadvantage.",
	// Two mockeries stand side by side and put disadvantage on no more
	// than one attack at a time: the first given is spent on the next
	// attack, the second on the one after, each ending by its own clock:
	// Overlap (rpg-project#1932).
	Again:         effects.Overlap,
	Resources:     pools.Pool{"uses": {Max: 1, Have: 1}},
	EndsWhenEmpty: []string{"uses"},
	Ends:          spellsclocksEnds(effects.Ending{On: []effects.Subject{TurnEnd}, Why: ReasonExpired}),
	Effects: []Effect{{
		Name: "disadvantage", On: []effects.Subject{Attack},
		Change: spellsclocksDrain("uses"),
		Do:     []Do{Mode{Toward: ModeDisadvantage}},
	}},
}

// spellsclocksGuidingBolt is Guiding Bolt on the lit creature: advantage on
// the next attack roll against it, by anyone, then spent. Its clock is the
// caster's ($giver's) turn ends, two of them (the casting turn's and the
// caster's next); the fight's end and a rest end it too.
//
// The old code gave the advantage at the attack's assembly and spent it
// only after an actual roll (conditions/guiding_bolt.go onRolled, on
// PostRollOfferChain), so an attack cancelled between the two did not spend
// it. Here the advantage is answered on Attacked, which changes nothing,
// and the use is spent on [AttackProceeds], which the target hears only
// when nothing stopped the attack: an attack a sanctuary save stops keeps
// the glow.
var spellsclocksGuidingBolt = Status{
	Name:   "guiding_bolt",
	Title:  "Guiding Bolt",
	Detail: "The next attack roll against the lit creature has advantage.",
	// The old address is member, ref and caster (guiding_bolt.go
	// ConditionAddress): two casters' bolts stand side by side and each
	// spends itself. Stack keeps both; a same-caster recast replaces the
	// old one through its recast ending (spellsclocksRecast).
	Again:         effects.Stack,
	Resources:     pools.Pool{"uses": {Max: 1, Have: 1}, "turns": {Max: 2, Have: 2}},
	EndsWhenEmpty: []string{"uses", "turns"},
	Ends:          spellsclocksEnds(spellsclocksRecast("guiding_bolt")),
	Effects: []Effect{
		{
			Name: "advantage", On: []effects.Subject{Attacked},
			Do: []Do{Mode{Toward: ModeAdvantage}},
		},
		{
			Name: "spent", On: []effects.Subject{AttackProceeds},
			Change: spellsclocksDrain("uses"),
		},
		{
			Name: "caster clock", On: []effects.Subject{OtherTurnEnd},
			When:   []effects.When{{FacetWhose: {"$giver"}}},
			Change: spellsclocksDrain("turns"),
		},
	},
}

// spellsclocksShillelagh is Shillelagh on its caster: the one held weapon
// given as $slot (the hand) and $item (its item id) attacks with 1d8 for
// its damage dice, the better of its own ability and $ability (the
// caster's spellcasting ability), and magical damage; and that hand cannot
// put it away. It lasts ten of the caster's own turn ends after the casting
// turn's (eleven in all; the old code skipped the first), the fight, or a
// rest.
//
// Departs from 5e: RAW (2014) uses the spellcasting ability in place of
// Strength; the old code takes the better of the two (weaponattack.go). The
// old condition also moved its binding when the club changed hands
// (MoveEquipmentBinding); a filled hole cannot move, so here the binding
// stays on the hand it was given for.
var spellsclocksShillelagh = Status{
	Name:   "shillelagh",
	Title:  "Shillelagh",
	Detail: "Selected held weapon: 1d8 magical bludgeoning; uses the better of Strength or spellcasting ability.",
	// The old address is member, ref and the member again (shillelagh.go
	// ConditionAddress): one per caster, so a recast replaces it.
	Again:         effects.Replace,
	Resources:     pools.Pool{"turns": {Max: 11, Have: 11}},
	EndsWhenEmpty: []string{"turns"},
	Ends:          spellsclocksEnds(),
	Effects: []Effect{
		{
			Name: "weapon", On: []effects.Subject{Wield},
			When: []effects.When{{FacetSlot: {"$slot"}, FacetItem: {"$item"}}},
			Do:   []Do{Use{Ability: []effects.Value{"$ability"}, Dice: "1d8", Magical: true}},
		},
		{
			Name: "hand", On: []effects.Subject{Can},
			When: []effects.When{{FacetWhat: {CanUnequip}, FacetSlot: {"$slot"}}},
			Do:   []Do{Cannot{What: []effects.Value{CanUnequip}}},
		},
		{Name: "clock", On: []effects.Subject{TurnEnd}, Change: spellsclocksDrain("turns")},
	},
}

// spellsclocksSanctuary is Sanctuary's ward on the warded creature. When
// someone attacks it ([Attacked], heard before the attacker's [Attack]) or
// chooses it as the target of a spell that harms it ([Targeted]), that
// creature makes a Wisdom save against the ward's DC first; on a failure
// the attack or spell against the holder is lost. The ward ends when its
// holder declares an attack ([DeclaresAttack]: the attempt, whether or not
// a ward on its target then stops it) or casts a spell that harms another
// creature, on a rest, and with the casting's link (the cast's maintenance,
// ten turn ends with the first skipped, spells/cast.go, which this status
// does not hold, as the old condition did not).
//
// The DC is the caster's spell save DC when the ward landed, which the old
// ward stored and refused to read when it was zero. It is another
// creature's DC (the caster's), not the holder's, so unlike wrath of the
// storm it is given with the ward as [NumberCasterSaveDC], which the
// courier never puts on an event: a giving without it is refused at
// [Game.Give], and the ward can never read the warded creature's DC.
//
// Departs from 5e as the old code does: there is no retarget (RAW lets the
// attacker choose a new target; resolution loses the attack); the
// self-break is any attack, and a cast at a creature the old code's stance
// called hostile, which is what "harms" means ([FacetHarms]: aimed at an
// enemy, not whether the spell does damage; an unknown stance leaves it out
// and the cast is refused); the
// old godoc calls the duration concentration, which RAW Sanctuary is not.
var spellsclocksSanctuary = Status{
	Name:   "sanctuary",
	Title:  "Sanctuary",
	Detail: "A creature that targets the warded creature must first succeed on a Wisdom saving throw. The ward ends if the warded creature attacks.",
	// The old address is member, ref and caster, and resolution makes an
	// attacker clear every ward on the target (sanctuaryWardsOn): two
	// casters' wards both stand and both ask. Stack.
	Again: effects.Stack,
	Ends: append([]effects.Ending{
		spellsclocksRecast("sanctuary"),
		{Name: "attacks", On: []effects.Subject{DeclaresAttack}, Why: ReasonBroken},
		{Name: "casts harm", On: []effects.Subject{Cast}, When: []effects.When{{FacetHarms: {Yes}}}, Why: ReasonBroken},
	}, spellsclocksRests...),
	Effects: []Effect{
		{
			Name: "ward", On: []effects.Subject{Attacked},
			Do: []Do{AskSave{To: "attacker", Ability: Wis, DCFrom: NumberCasterSaveDC, For: "sanctuary"}},
		},
		{
			Name: "ward against spells", On: []effects.Subject{Targeted},
			When: []effects.When{{FacetHarms: {Yes}}},
			Do:   []Do{AskSave{To: "attacker", Ability: Wis, DCFrom: NumberCasterSaveDC, For: "sanctuary"}},
		},
		{
			Name: "lost", On: []effects.Subject{SaveResult},
			When: []effects.When{{FacetFor: {"sanctuary"}, FacetSave: {Failed}}},
			Do:   []Do{Stop{}},
		},
	},
}

// spellsclocksSanctuaryImmune is the cooldown Sanctuary leaves on its
// recipient: while it is held, another Sanctuary does not take hold. It
// lasts twenty of the holder's own turn ends, the fight, or a rest.
//
// Not RAW: the cooldown is the table's own ruling (conditions/
// sanctuary_immune.go SanctuaryImmuneTurnEnds). The block is a Stop on
// Given, so the courier must give the ward before the immunity that comes
// with it. The same Stop is what [Game.RefusesGiving] reads before
// anything is paid, so a cast at a creature holding it is refused whole,
// in its words ("cannot receive another Sanctuary yet"), as the old cast's
// RecipientBlockedBy refused it.
var spellsclocksSanctuaryImmune = Status{
	Name:   "sanctuary_immune",
	Title:  "Sanctuary Immune",
	Detail: "You cannot receive another Sanctuary until this ends.",
	// It blocks the sanctuary it comes with, and the old cast was refused
	// whole while it was held (RecipientBlockedBy), so nothing refreshed
	// it: a second giving while it is held changes nothing. Ignore.
	Again:         effects.Ignore,
	Resources:     pools.Pool{"turns": {Max: 20, Have: 20}},
	EndsWhenEmpty: []string{"turns"},
	Ends:          spellsclocksEnds(),
	Effects: []Effect{
		{
			Name: "blocks", On: []effects.Subject{Given},
			When: []effects.When{{FacetStatus: {"sanctuary"}}},
			Do:   []Do{Stop{}},
		},
		{Name: "clock", On: []effects.Subject{TurnEnd}, Change: spellsclocksDrain("turns")},
	},
}

// spellsclocksCommanded is Command's compulsion on the creature that
// failed its save: whoever drives its turn reads it ([Compelled]) as the
// caster's chosen option writes it: the word ($word), its direction,
// pace and cornered ($direction, $pace, $cornered: empty for a word that
// is an act, grovel), measured from the caster ($giver). It lasts to its own first turn end
// (the number "turn_ends" given with it, the content's one, spells/cast.go
// CommandTurnEnds: its "turns" pool is sized by the giving, [Game.Give]),
// the fight, or a rest.
var spellsclocksCommanded = Status{
	Name:   "commanded",
	Title:  "Commanded",
	Detail: "On your next turn you are compelled to obey the word you were commanded, and that turn ends with it. The compulsion ends at the end of that turn.",
	// The old address is member, ref and caster (commanded.go
	// ConditionAddress): two casters' commands stand side by side, each on
	// its own clock, and the first given drives the turn (CompelledBy). A
	// same-caster command replaced the old one; its recast ending does
	// that here (spellsclocksRecast).
	Again:         effects.Stack,
	Resources:     pools.Pool{"turns": {From: NumberTurnEnds}},
	EndsWhenEmpty: []string{"turns"},
	Ends:          spellsclocksEnds(spellsclocksRecast("commanded")),
	Effects: []Effect{
		{Name: "word", On: []effects.Subject{Sheet}, Do: []Do{Compelled{
			Word: "$word", By: "$giver", Direction: "$direction", Pace: "$pace", Cornered: "$cornered",
		}}},
		{Name: "clock", On: []effects.Subject{TurnEnd}, Change: spellsclocksDrain("turns")},
	},
}

// spellsclocksStatuses is the spells with clocks and markers, as the
// rulebook's statuses: blade ward, true strike, vicious mockery, guiding
// bolt, shillelagh, sanctuary, sanctuary's immunity and commanded. Their
// holes, filled at the giving: true strike's $target; guiding bolt's and
// commanded's $giver (which the courier fills itself); shillelagh's $slot,
// $item and $ability; commanded's $word. Sanctuary is given its caster's
// "save_dc" too.
func spellsclocksStatuses() []Status {
	return []Status{
		spellsclocksBladeWard,
		spellsclocksTrueStrike,
		spellsclocksViciousMockery,
		spellsclocksGuidingBolt,
		spellsclocksShillelagh,
		spellsclocksSanctuary,
		spellsclocksSanctuaryImmune,
		spellsclocksCommanded,
	}
}
