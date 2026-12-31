// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
)

// turning.go is A PAIR TURNS, AND WHO FINDS OUT (rpg-project#493, the
// both-ways design R1–R3): the authored `until` that is not a fact, the
// aggression law nobody authors, and the fight that a new hostility starts.
//
// # Three things turn a pair, and only one of them was here before
//
//   - A `fact` on an `until` — the pair's MIND comes to know something. That
//     one is the graph's: a Settle reads the mind's flag and this file has
//     nothing to do with it (world.go, flip.go).
//   - A `round`, a `down` or another pair's `stance` on an `until` — the
//     world's own truth, which no flag records until somebody writes one.
//     [Encounter.turnUntils] is that somebody, and it runs at the sites that
//     already notice each of those events.
//   - HOSTILE INTENT DELIVERED ACROSS A NEUTRAL PAIR — nothing authored at
//     all ([Encounter.aggression], R3 as R5 rebound it). An author never
//     writes "if attacked, become hostile" on a camp, and a camp that did
//     not have the line was never meant to stand there and take it. What
//     counts as hostile intent is [hostileIntent], and it is read off the
//     DELIVERY rather than off the door it came through.
//
// All three end in the same place, [Encounter.settleStances]: one `stance`
// beat to everyone, the fights that lost their sides and the fight that just
// gained them, the arrivals waiting on the stance, the cascade, the endings.
// The cause differs; what a turn IS does not.

// turnUntils asks one site's question of every `until` that is not a fact,
// and writes the public turn for each pair whose answer is yes.
//
// holds is the site's own closure — [onRound], [onFall], [onStance] — the
// same one the arrivals at that site are asked with, so a pair and a
// placement waiting for the same thing can never disagree about whether it
// happened.
//
// FACT UNTILS ARE SKIPPED, and that is the grain rule rather than an
// optimisation (R2). A fact is somebody's knowledge: it turns the pair when
// the pair's MIND holds it, which is the fold's answer and not a fact this
// composition may write. The other three are true for the whole world the
// moment they happen, and nobody's mind has to learn them.
//
// ONCE PER PAIR PER STANCE. `until: { round: 3 }` still holds in round 4, and
// the flag it raised is still up; asking [encounterWorld.settled] first is
// what keeps the journal from growing a fact per round and the beat from
// being told twice.
func (e *Encounter) turnUntils(holds func(Trigger) (string, bool), at uint64) error {
	before := e.stanceTable()
	turned := false
	for _, d := range e.field.dispositions {
		// A list of steps names facts only ([untilListOnFacts]), so a public
		// step is always a disposition's one step.
		for _, step := range d.Until {
			if _, isFact := step.When.(TriggerFact); isFact {
				continue
			}
			pair := pairOf(d.Between[0], d.Between[1])
			to := d.turnsTo(step)
			if e.world.settled(pair, to) {
				continue
			}
			cause, ok := holds(step.When)
			if !ok {
				continue
			}
			if err := e.world.settlePair(pair, to, cause); err != nil {
				return err
			}
			turned = true
		}
	}
	if !turned {
		return nil
	}
	return e.settleStances(before, at, nil)
}

// aggression is THE LAW (R3): a member of one faction attacks a member of a
// faction it is NEUTRAL with, and the pair is hostile from that moment —
// faction-wide, publicly, whatever the author wrote.
//
// # Before the deed, deliberately
//
// Called from [Encounter.landAttack] ahead of the deed it is about, so the
// testimony the swing lands is read by creatures who are ALREADY at war. A
// goblin's `time` table reads `{ attacked: { within: 3 } } -> attack:
// attacker` on one row and `{ enemy: reach } -> attack: enemy` on the next,
// and the second row is the difference between one aggrieved goblin and a
// camp: it is `enemy:` that reads the graph. Stamp the deed first and the
// very pick the attack provokes still sees `enemy: none`.
//
// # Neutral only
//
// An allied pair is not turned — friendly fire is not betrayal in this cut,
// and is named out of scope in the design. A hostile pair has nothing to
// become. A member in no faction is on no side and there is no pair: that is
// a world NPC, and [Encounter.attackable] has already refused it as a target
// before this is reached.
//
// SYMMETRIC, because a pair is a pair. Two neutral monster factions that come
// to blows turn on each other by this same call, with no player involved.
//
// blow is the swing this attack is, or nil for a cast: a pair a swing turns
// forms its fight with the blow in it, in the one formation ([deedBlow]).
func (e *Encounter) aggression(actor, target MemberID, blow *deedBlow, at uint64) error {
	ma, ok := e.members[actor]
	if !ok {
		return nil
	}
	mb, ok := e.members[target]
	if !ok {
		return nil
	}
	fa, fb := factionOf(ma), factionOf(mb)
	if fa == "" || fb == "" || fa == fb {
		return nil
	}
	pair := pairOf(fa, fb)
	if e.stanceBetween(pair) != StanceNeutral {
		return nil
	}
	before := e.stanceTable()
	if err := e.world.settlePair(pair, StanceHostile, "attacked by "+string(actor)); err != nil {
		return err
	}
	return e.settleStances(before, at, blow)
}

// hostileIntent answers R5 (rpg-project#493, as the review of #1868 amended
// it): did this cast deliver hostile intent to this recipient — the one
// question [Encounter.aggression] and the `attacked` deed are both owed,
// whichever door the harm came through.
//
// # It reads the DELIVERY, not the arm
//
// R3 was written against the SWING, and 5e's damage verbs are heavily
// save-based: a failed-save Vicious Mockery on a scout of a neutral camp left
// the pair neutral, the caster on the world clock and the scout with no
// testimony that anything had been done to it, so even its own
// `attacked within 3 -> attack: attacker` row never fired. R5 rebound the law
// to the intent — and then enumerated two doors, the attack roll and the
// save, which is one door short. A magic missile asks for neither and hits
// anyway; `sleep` lands its status ungated; resolution already names the
// shape it will deliver when it is wired. A predicate that asked which ARM
// was set would answer that third delivery silently wrong, and would
// contradict itself one branch over, where a save that delivered NOTHING
// provokes but delivered harm with no arms does not.
//
// So the question asked here is the one the design asks: is this delivery
// wholly a kindness. Everything that is not provokes, whatever door it came
// through — an attack roll, a save, or no gate at all.
//
// # The three answers this makes, and why each is right
//
// AN ATTACK ROLL PROVOKES HIT OR MISS. A miss is still a shot at you, which
// is [DeedAttack]'s own rule and [Encounter.RecordTrain]'s: OutcomeMissed lands the
// same deed and the same turn as OutcomeStruck, and a spell attack roll that
// misses arrives on this arm as exactly that strike.
//
// A SAVE ASKED PROVOKES EVEN IF NOTHING LANDED. A Vicious Mockery the scout
// shrugged off was still an attempt to hurt it, and a camp that turns only
// when the dice land is a camp that forgives a bad roll. The asked save is
// the attempt's own evidence.
//
// A GATELESS EMPTY DELIVERY PROVOKES NOTHING, and that is the difference
// between this branch and the one above rather than an inconsistency: with no
// arm and nothing delivered there is no attempt to read. That is where
// `Missed` and `Warded` land — resolution's "attempted delivery to an
// outdated location", and the CASTER's own failed save against somebody
// else's Sanctuary — and neither is this recipient being harmed.
//
// # Kindness is the exemption, because intent cannot be read
//
// This composition carries no spell semantics (C1): a [SpellIdentity] is a
// ref and a name it may not interpret, and no input anywhere says "this
// effect is harmful". What it CAN read is what the cast delivered, so the
// exemption the design names — a delivery that only helps provokes nothing —
// is stated in the negative and narrowly: healing, a status lifted, a
// stabilization, a granted capacity. A gateless buff on an ally is a
// kindness; a gateless debuff on an enemy is not, and [ResultMoved] is not
// either — a creature shoved is a creature something was done TO, and it
// answers the same way through every arm.
//
// The residue is one false positive nobody can reach in this build — a
// beneficial save-gated cast the recipient RESISTED reads as a save with an
// empty delivery and provokes — and it is the fail-closed direction of the
// ambiguity: the alternative reads a betrayal as nothing happening.
func hostileIntent(target CastTargetResult) bool {
	if target.Attack != nil {
		return true
	}
	if len(target.Results) == 0 {
		return target.Save != nil
	}
	return !whollyAKindness(target.Results)
}

// whollyAKindness is true when every result delivered to one recipient only
// helps them — the one judgement [hostileIntent] makes about content it may
// not otherwise interpret.
//
// EVERY RESULT, not any: a cast that heals and burns the same creature burned
// it. An empty list is NOT a kindness, because nothing was given; the caller
// separates "nothing delivered" from "nothing but help delivered" before it
// asks.
func whollyAKindness(results []ActivationResult) bool {
	for _, result := range results {
		switch result.Kind {
		case ResultHealingApplied, ResultStatusEnded, ResultStabilized, ResultCapacityGranted:
			continue
		default:
			return false
		}
	}
	return true
}

// attackable refuses a member that cannot be the target of an attack
// (rpg-project#493, R4) — a world NPC — and says how to author one that can.
//
// # It is the ref check, in the words this module has
//
// The ruling is written against refs: a `dnd5e:monsters:*` may be attacked
// and a `dnd5e:npcs:*` may not. This composition carries no member ref and
// cannot import the rulebook that would name those types (C1), so it asks the
// question it CAN ask, which is the same question: [KindWorld] is what an
// npcs ref becomes when the session places it, and it is documented as the
// member that "carries no content of its own — no ref, no capabilities, no
// policy". Nothing else here is spared, players included: a player may be
// attacked, and so may every monster.
//
// ASKED AT THE VERB, BEFORE ANY APPEND, at both doors an attack comes through
// — a recorded outcome ([Encounter.RecordTrain]) and a cast with an attack roll on
// a target ([Encounter.RecordCast]). Refusing inside landAttack would refuse
// after the beat that announced the swing had already been told.
func (e *Encounter) attackable(what string, id MemberID) error {
	member, ok := e.members[id]
	if !ok || member.Kind != KindWorld {
		return nil
	}
	return fmt.Errorf("%s: %q is an npc and cannot be attacked; author it as a monster to make it a target: %w",
		what, id, ErrNotATarget)
}

// formOnStance is THE FIGHT A TURN STARTS.
//
// The members it names were already in each other's sight — you attack what
// you can see, and the guards were civil in plain view until midnight — so
// the next sight refresh reports them Refreshed and [Encounter.classify]
// reads only FirstContact, by a law that is right for every other reason it
// exists. What just happened is nonetheless a first contact: not with a
// creature, with an ENEMY. So this hands classify that contact, and every
// rule about what a contact means — spotted and mutual form, the drop does
// not, a running fight is joined rather than started twice, surprise is read
// from the current view — stays in the one place it is written.
//
// ANY OPPOSED PAIR, LIKE EVERY OTHER FORMATION (rpg-project#569, D0).
// classify pairs every two contact members the graph holds hostile, of any
// kind, and forms only a pair a player anchors: a garrison that turns on the
// thugs the party is fighting joins the party's fight, by the straggler rule,
// and fights the thugs beside the party, opposed to neither. Two monster
// factions turning on each other with no player in it form nothing — the
// graph says they are at war, `enemy:` answers so — and come into the fight
// when a player makes contact with either side. A fight with no player in it
// has nobody to end a turn, and inventing one here would be a second
// formation rule rather than this one.
//
// A BLOW IS A CONTACT TOO ([deedBlow]). When the turning is a blow's, or a
// blow turned nothing, the attacker's contact with its target joins the
// deltas, so the one fight formed holds the struck target with everyone the
// turning brought face to face — and who it caught is read once, from
// current view, as for every formation.
func (e *Encounter) formOnStance(before, after map[factionPair]Stance, blow *deedBlow) error {
	participation, err := e.participationNow()
	if err != nil {
		return err
	}
	deltas, err := e.firstContactWithNewEnemies(before, after, participation.contact)
	if err != nil {
		return err
	}
	blow.contactInto(deltas)
	if len(deltas) == 0 {
		return nil
	}
	verdict, err := e.classify(deltas, participation.contact, blow)
	if err != nil {
		return err
	}
	formed, _, err := e.applyVerdict(verdict, participation)
	if err != nil {
		return err
	}
	if formed != nil {
		e.stanceFormed = formed
	}
	return nil
}

// firstContactWithNewEnemies is the contact a turn created: per member in
// contact, every member it can SEE right now whose faction its own just
// became hostile to.
//
// CURRENT SIGHT, not a transition — which is the whole point. The transition
// is the stance, and it happened; what this answers is who was standing there
// when it did. A remembered position is not sight ([Holding.CurrentOn]) for
// the reason [Encounter.unawareOfOpposition] gives: knowing where a wolf used
// to be is not watching one.
//
// Sorted throughout, from the roster walk down to each member's list, because
// beat order is observable (C8).
func (e *Encounter) firstContactWithNewEnemies(
	before, after map[factionPair]Stance, contact map[MemberID]bool,
) (map[MemberID]*IntelDelta, error) {
	newly := make(map[factionPair]bool)
	for pair, stance := range after {
		if stance == StanceHostile && before[pair] != StanceHostile {
			newly[pair] = true
		}
	}
	if len(newly) == 0 {
		// No pair turned hostile: the answer is nobody, not absent (#2220:
		// zero values tell the truth).
		return map[MemberID]*IntelDelta{}, nil
	}

	out := make(map[MemberID]*IntelDelta)
	for _, id := range e.rosterIDs() {
		if !contact[id] {
			continue
		}
		faction := factionOf(e.members[id])
		if faction == "" {
			continue
		}
		holdings, err := e.memberIntel(id)
		if err != nil {
			return nil, fmt.Errorf("stance formation: %q's view: %w", id, err)
		}
		seen := make([]perception.Presence, 0, len(holdings))
		for _, holding := range holdings {
			if !holding.CurrentOn(perception.Sight) {
				continue
			}
			other, ok := e.members[holding.Subject]
			if !ok || !contact[other.ID] {
				continue
			}
			otherFaction := factionOf(other)
			if otherFaction == "" || !newly[pairOf(faction, otherFaction)] {
				continue
			}
			seen = append(seen, perception.Presence{ID: other.ID})
		}
		if len(seen) == 0 {
			continue
		}
		sort.Slice(seen, func(i, j int) bool { return seen[i].ID < seen[j].ID })
		out[id] = &IntelDelta{FirstContact: seen}
	}
	return out, nil
}

// deedBlow is THE FIGHT A BLOW STARTS (rpg-project#2066, under
// rpg-project#785 R3): "the deed lands on the world clock, the fight forms
// inside the deed, then the world is charged its round: the swinger gets the
// first blow for free, the surprise flag records who was caught." Kirk, on
// the same issue: "seeing an enemy can start a fight. we have to ensure we
// can do things" — so a blow at a creature in no fight starts one wherever
// it is struck from: the drop, plain sight after a fight was called off or
// its hunt given up, or a creature struck in another fight, whose fight the
// striker joins.
//
// # Why the blow is a contact
//
// [Encounter.classify] forms on contact, and contact is sight: a pair where
// only the player sees is a drop, and a drop forms nothing. A creature struck
// from the dark stood outside any fight while it bled, hostile and unaware.
// The blow itself is the contact. A recorded swing — hit or miss: a miss
// forming the fight is read from the aggression law, which counts an attack
// roll as hostile either way ([hostileIntent]), not from R3's words — engages
// the attacker and its target whether the target saw it coming or not. A
// cast does not, yet ([Encounter.landAttack]). trigger.go's contactDrop named this as the designed behaviour,
// "attacking from here counting as initiation".
//
// # Everything else is the one formation
//
// The blow joins the deltas [Encounter.formOnStance] hands classify, so a
// neutral pair the blow turns forms ONE fight with everyone the turning
// brought face to face, and a pair already hostile forms by the same door.
// A running fight is joined rather than started twice, watchers come in, and
// who is surprised is read from current view: the struck target that holds
// no opposing member in sight is caught, and an attacker who sees its target
// is not. An attacker who sees nobody (a blind swing) is read the same way
// and is marked caught; whether the blow's actor is ever surprised is a call
// on rpg-project#2066, pinned as found. A joiner is never marked caught, so
// a blow while any fight runs catches nobody (a finding, also there).
//
// It engages nothing when the pair is not opposed, when either is out of
// contact (a blow that put its target down starts no fight with a body), or
// when neither anchors a fight (two monsters with no player). A target that
// already saw the attacker is what it was: that hostile pair is already in
// one fight.
type deedBlow struct {
	actor, target MemberID
}

// is reports whether the unordered pair x, y is this blow's. A nil blow is
// nobody's pair.
func (b *deedBlow) is(x, y MemberID) bool {
	if b == nil {
		return false
	}
	return (x == b.actor && y == b.target) || (x == b.target && y == b.actor)
}

// contactInto adds the attacker's first contact with its target to deltas.
// A nil blow adds nothing.
//
// It filters nothing, because classify already does: it pairs only members
// in contact, so a target the blow put down (or an attacker that is) forms
// no pair; a first contact is read as membership, so a target the turning
// already put in the attacker's delta is harmless twice; and an empty or
// self target is no pair at all.
func (b *deedBlow) contactInto(deltas map[MemberID]*IntelDelta) {
	if b == nil {
		return
	}
	delta, ok := deltas[b.actor]
	if !ok || delta == nil {
		delta = &IntelDelta{}
		deltas[b.actor] = delta
	}
	delta.FirstContact = append(delta.FirstContact, perception.Presence{ID: b.target})
}

// inOneFight reports whether both members are in a fight: one fight runs at
// a time (rpg-toolkit#963), so both in one is both in the same.
func (e *Encounter) inOneFight(a, b MemberID) (bool, error) {
	for _, id := range []MemberID{a, b} {
		bubble, err := e.bubbleFor(id)
		if err != nil && !errors.Is(err, errNotInBubble) {
			return false, err
		}
		if bubble == nil {
			return false, nil
		}
	}
	return true, nil
}
