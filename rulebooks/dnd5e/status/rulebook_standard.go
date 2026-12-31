// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

// The standard conditions and actions, written as data: what
// rulebooks/dnd5e/conditions does today for prone, poisoned, dodging,
// disengaging, hidden, helped and the opportunity attack. Each Name is the
// bare id of the old condition's ref ("prone"), the one namespace a game's
// statuses share with a site's; each Title and Detail
// is its old display name and detail. "Rest" in the old code is any rest
// (conditions/rest.go subscribeRemoveOnRest), so a rest ending is both
// ShortRest and LongRest.

// standardProne is prone as the old code has it (conditions/prone.go,
// conditions/target_held.go newProneHeldRule): its holder's own attacks
// are at disadvantage at any range; an attack against it is at advantage
// from within 5 feet and at disadvantage from beyond, read from
// FacetWithin5ft and never from FacetReach (a glaive is melee at ten feet).
// An unknown distance depends, so the courier refuses the attack, as the
// old code failed it (R13).
//
// Departures from 5e kept from the old code: nothing about movement
// (crawling at half speed, standing up for half the movement;
// rpg-toolkit#961). It ends at any rest. The StoodUp ending is the one
// thing the old code lacks: it had no standing up at all, and nobody
// raises StoodUp until the movement half lands, so until then it changes
// nothing.
var standardProne = Status{
	Name:   "prone",
	Title:  "Prone",
	Detail: "A prone creature's attacks have disadvantage; attacks against it from within 5 feet have advantage, otherwise disadvantage.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{StoodUp}, Why: ReasonStoodUp},
		{On: []effects.Subject{ShortRest}, Why: ReasonRested},
		{On: []effects.Subject{LongRest}, Why: ReasonRested},
	},
	Effects: []Effect{
		{
			Name: "on the floor", On: []effects.Subject{Attack},
			Do: []Do{Mode{Toward: ModeDisadvantage, Label: "Prone attacker"}},
		},
		{
			Name: "stood over", On: []effects.Subject{Attacked},
			When: []effects.When{{FacetWithin5ft: {Yes}}},
			Do:   []Do{Mode{Toward: ModeAdvantage, Label: "Prone target within 5 feet"}},
		},
		{
			Name: "shot at lying down", On: []effects.Subject{Attacked},
			When: []effects.When{{FacetWithin5ft: {No}}},
			Do:   []Do{Mode{Toward: ModeDisadvantage, Label: "Prone target beyond 5 feet"}},
		},
	},
}

// standardPoisoned is poisoned as the old code has it (conditions/poisoned.go
// poisonedParts): disadvantage on its holder's attacks and ability checks,
// and it ends when its holder is given "antidote" (the old PoisonedCure).
// It holds no length of its own: how long it lasts is its giver's, through
// the link the giving shares (the giver's status ends it with an [End] on
// the link). It does not end at a rest and puts nothing on saving throws,
// as the old parts do not.
//
// Again is Overlap: the old keeper replaced a second poisoning at the same
// address (member, ref and giver; conditions/applied_twice_test.go) and kept
// two givers' poisonings side by side, each with its own length
// (resolution/contest.go replaceSameAddress). The leaf keys a second giving
// by name only, so a second poisoning by the same giver is now held beside
// the first rather than replacing it; the answers are the same, and the
// poisoning lasts until the later of the two links ends.
var standardPoisoned = Status{
	Name:   "poisoned",
	Title:  "Poisoned",
	Detail: "Disadvantage on attack rolls and ability checks.",
	Again:  effects.Overlap,
	Ends: []effects.Ending{
		{Name: "cured", On: []effects.Subject{Given}, When: []effects.When{{FacetStatus: {"antidote"}}}, Why: ReasonCured},
	},
	Effects: []Effect{
		{Name: "attacks", On: []effects.Subject{Attack}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
		{Name: "checks", On: []effects.Subject{Check}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
	},
}

// standardBlinded is blinded: its holder cannot see ([CanSee]), so it
// perceives only as far as its blindsight reaches ([SheetRead.SightFeet]),
// unlike a holder that cannot notice at all; its attack rolls have
// disadvantage and attack rolls against it have advantage. The old
// conditions named it (refs.Statuses.Blinded) and built nothing.
//
// It holds no length of its own: how long it lasts is its giver's, through
// the link the giving shares, as poisoned's. Again is Overlap: two
// blindings stand side by side, each with its own length, and blind no
// more than one; the later to end ends it.
//
// Departures from 5e: an ability check that needs sight is not failed,
// since no fact says a check needs sight; and the attack modes read no
// senses (an attacker with blindsight against it, or its blindsight
// against its target, still has them).
var standardBlinded = Status{
	Name:   "blinded",
	Title:  "Blinded",
	Detail: "Cannot see. Its attack rolls have disadvantage, and attack rolls against it have advantage.",
	Again:  effects.Overlap,
	Effects: []Effect{
		{Name: "sightless", On: []effects.Subject{Can}, Do: []Do{Cannot{What: []effects.Value{CanSee}}}},
		{Name: "attacks", On: []effects.Subject{Attack}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
		{Name: "attacked", On: []effects.Subject{Attacked}, Do: []Do{Mode{Toward: ModeAdvantage}}},
	},
}

// standardDodging is dodging as the old code has it (conditions/dodging.go
// dodgingParts): disadvantage on every attack against its holder, melee or
// ranged, and advantage on its holder's Dexterity saving throws. It ends at
// its holder's next turn start, after one world round for a holder who
// takes no turn (outside a fight, or once its fight ends: [nextTurnCounts]),
// and at any rest.
//
// Departure from 5e kept from the old code: it reads no sight. The 5e text
// gives disadvantage only to "an attacker you can see"; the old code
// flagged that for a ruling and did not build it, so this has no
// FacetSeen (the bench's dodging adds one).
var standardDodging = Status{
	Name:   "dodging",
	Title:  "Dodging",
	Detail: "Attack rolls against a dodging creature have disadvantage, and it has advantage on Dexterity saving throws.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{TurnStart}, Why: ReasonNextTurn},
		nextTurnLapses(countNextTurn),
		{On: []effects.Subject{ShortRest}, Why: ReasonRested},
		{On: []effects.Subject{LongRest}, Why: ReasonRested},
	},
	Effects: append(nextTurnCounts(countNextTurn), []Effect{
		{Name: "harder to hit", On: []effects.Subject{Attacked}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
		{
			Name: "dex saves", On: []effects.Subject{Save},
			When: []effects.When{{FacetAbility: {Dex}}},
			Do:   []Do{Mode{Toward: ModeAdvantage}},
		},
	}...),
}

// standardDisengaging is disengaging as the old code has it
// (conditions/disengaging.go): its holder's own movement provokes no
// opportunity attack. The old code put a prevention source on its holder's
// movement chain and resolution dropped the movement's opportunity-attack
// triggers after the fold; here its holder answers LeavingReach with a
// [Stop], which the courier reads as "this move provokes nothing from that
// creature". It ends at its holder's turn end and at any rest.
var standardDisengaging = Status{
	Name:  "disengaging",
	Title: "Disengaging",
	Again: effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{TurnEnd}, Why: ReasonExpired},
		{On: []effects.Subject{ShortRest}, Why: ReasonRested},
		{On: []effects.Subject{LongRest}, Why: ReasonRested},
	},
	Effects: []Effect{
		{Name: "slips away", On: []effects.Subject{LeavingReach}, Do: []Do{Stop{}}},
	},
}

// standardHidden is hidden as the old code has it (conditions/hidden.go,
// conditions/target_held.go newHiddenHeldRule): advantage on its holder's
// attacks and disadvantage on every attack against it. Its holder's own
// attack ends it, and that attack still has the advantage: the courier asks
// the attack before it fires it, and the firing returns the advantage with
// the ending. It ends at any rest.
//
// Departures from 5e kept from the old code: attacks against it are at
// disadvantage whether or not the attacker can see it, and being seen or
// found does not end it (nothing models being noticed).
var standardHidden = Status{
	Name:   "hidden",
	Title:  "Hidden",
	Detail: "A hidden creature's attacks have advantage, and attacks against it have disadvantage. Attacking ends it.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{Attack}, Why: ReasonConsumed},
		{On: []effects.Subject{ShortRest}, Why: ReasonRested},
		{On: []effects.Subject{LongRest}, Why: ReasonRested},
	},
	Effects: []Effect{
		{Name: "unseen strike", On: []effects.Subject{Attack}, Do: []Do{Mode{Toward: ModeAdvantage}}},
		{Name: "unseen", On: []effects.Subject{Attacked}, Do: []Do{Mode{Toward: ModeDisadvantage}}},
	},
}

// standardHelped is helped as the old code has it (conditions/helped.go):
// advantage on its holder's next attack, against any target, used up by
// that attack. The old helper_id is the giving's giver ($giver): the Help
// action is given by the helper. It also ends at the helper's next turn
// start, the old safety net, and at any rest.
//
// Departures from 5e kept from the old code: the attack need not be against
// a creature within 5 feet of the helper, and helping an ability check is
// not built.
var standardHelped = Status{
	Name:   "helped",
	Title:  "Helped",
	Detail: "Your next attack roll has advantage.",
	Again:  effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{Attack}, Why: ReasonConsumed},
		{On: []effects.Subject{OtherTurnStart}, Why: ReasonExpired, When: []effects.When{{FacetWhose: {"$" + GiverHole}}}},
		{On: []effects.Subject{ShortRest}, Why: ReasonRested},
		{On: []effects.Subject{LongRest}, Why: ReasonRested},
	},
	Effects: []Effect{
		{Name: "a helping hand", On: []effects.Subject{Attack}, Do: []Do{Mode{Toward: ModeAdvantage}}},
	},
}

// standardOpportunityAttackDetail is the opportunity attack's detail, which
// is also what its offer says: the old offer read the detail from the
// registry's display so the two could never disagree
// (conditions/opportunity_attack.go).
const standardOpportunityAttackDetail = "Use your reaction to make one melee attack against a creature that leaves your reach."

// standardOpportunityAttack is the opportunity attack as the old code has
// it (conditions/opportunity_attack.go): when someone leaves its holder's
// reach and its holder can see them, its holder is offered one attack on
// them, at the cost of the turn's reaction ([TurnCost], [CostReaction]), so
// a holder with no reaction left is not asked (law 10). The yes comes back
// as a [Choice] and carries the [MakeAttack] on the event's "target": the
// courier's LeftReach carries the mover as FacetTarget (events name no
// other parts), and sets FacetSeen from the holder to the mover, leaving it
// out when unknown.
//
// The old code fired without asking (the autofire ruling: nobody is
// prompted). The door's default chooser answers yes, which keeps that
// behaviour (courier plan decision Q5); a player who is asked may now
// decline. The reaction, which the old condition never spent (resolution
// billed it once the swing had run), is now the offer's cost, paid by the
// door on the yes.
//
// What the old condition checked that this leaves to the courier, which
// raises LeftReach: that the mover is not its holder; that the mover was in
// reach and leaves it, with reach fixed at 5 feet (one cell); that the
// holder is not down; that the holder is readied for it; and that a room is
// there to measure in. A mover whose LeavingReach answered [Stop]
// (disengaging) provokes nothing, so no LeftReach is raised for it.
//
// One departure from the old code: an unknown sight let the old trigger
// through ("not known unseen"), where here a missing FacetSeen depends and
// nothing is offered (law 9).
//
// The swing is melee only and is an opportunity attack ([MakeAttack] Reach
// melee, Opportunity), so its Attack carries "opportunity: yes" and
// reckless attack's advantage, which reads "opportunity: no", stays off it.
//
// Every combatant holds it. The old opportunity attack was a free reaction
// every combatant carried with no giving (conditions/holds.go
// FreeReactions); here it is a status like any other, so it must be given
// to each creature as it is created, with nothing (it has no holes). The
// session's creation of a combatant owns that giving; nothing in this
// package gives it.
var standardOpportunityAttack = Status{
	Name:   "opportunity_attack",
	Title:  "Opportunity Attack",
	Detail: standardOpportunityAttackDetail,
	Again:  effects.Replace,
	Effects: []Effect{
		{
			Name: "swing", On: []effects.Subject{LeftReach},
			When: []effects.When{{FacetSeen: {Yes}}},
			Do: []Do{Offer{To: "holder", For: "opportunity attack", Costs: effects.Cost{TurnCost: {CostReaction: 1}},
				Label: "Opportunity Attack", Says: standardOpportunityAttackDetail}},
		},
		{
			Name: "takes it", On: []effects.Subject{Choice},
			When: []effects.When{{FacetFor: {"opportunity attack"}, FacetChoice: {Yes}}},
			Do:   []Do{MakeAttack{To: "target", Reach: Melee, Opportunity: true}},
		},
	},
}

// standardSurprised is surprise (rpg-project#2066): given by a fight's start
// to each creature the fight surprised (the encounter decides who, and says
// so on the start it tells; resolution gives it there). Its holder cannot
// move or act ([CanMove], [CanAct]) until the END of its first turn in the
// fight, by the text: "you can't move or take an action on your first turn
// of the combat, and you can't take a reaction until that turn ends". It
// ends at its holder's turn end ([ReasonExpired], worded as that first turn
// ending) and when its holder is out of the fight ([LeftFight]: it left a
// fight that goes on, or the fight ended), so a creature in no fight never
// keeps it.
//
// CanAct is one hold over actions, bonus actions and reactions, so a
// surprised creature takes no bonus action on that turn either; the text
// names actions and reactions. A creature in no fight never holds it: a
// fight's start is the only giver.
var standardSurprised = Status{
	Name:   "surprised",
	Title:  "Surprised",
	Detail: "Caught unaware: cannot move or take actions, bonus actions or reactions until the end of its first turn in this fight.",
	Again:  effects.Ignore,
	Ends: []effects.Ending{
		{On: []effects.Subject{TurnEnd}, Why: ReasonExpired},
		{On: []effects.Subject{LeftFight}, Why: ReasonLeftFight},
	},
	Effects: []Effect{
		{Name: "unaware", On: []effects.Subject{Can}, Do: []Do{Cannot{What: []effects.Value{CanMove, CanAct}}}},
	},
}

// standardYetToAct is "has not taken a turn in the combat yet"
// (rpg-project#2069, the Assassin's advantage): given by a fight's start to
// every creature in it, asked of a target by its id ([TargetHolds]). It is
// how the game knows a target has taken no turn, and nothing a creature is
// under, so it declares no player is told of it ([untoldStatuses],
// [ToldNever]): no sheet lists it and no giving or ending of it is told. A turn is
// taken at its START, so it ends at its holder's first turn start
// ([ReasonNextTurn], worded as that first turn) and when its holder is out
// of the fight ([LeftFight]), so a target in no fight never reads as yet to
// act. It takes nothing away. A creature joining a fight under way is given it too:
// it has not taken a turn in that fight either.
var standardYetToAct = Status{
	Name:   "yet_to_act",
	Title:  "Yet to Act",
	Detail: "Has not taken a turn in this fight yet.",
	Again:  effects.Ignore,
	Ends: []effects.Ending{
		{On: []effects.Subject{TurnStart}, Why: ReasonNextTurn},
		{On: []effects.Subject{LeftFight}, Why: ReasonLeftFight},
	},
}

// standardStatuses is the standard conditions and actions as the rulebook's
// statuses: prone, poisoned, blinded, dodging, disengaging, hidden, helped and the
// opportunity attack, each named by the bare id of its old condition's ref,
// then the two a fight's start gives, surprised and yet_to_act.
func standardStatuses() []Status {
	return []Status{
		standardProne, standardPoisoned, standardBlinded, standardDodging, standardDisengaging,
		standardHidden, standardHelped, standardOpportunityAttack, standardSurprised, standardYetToAct,
	}
}
