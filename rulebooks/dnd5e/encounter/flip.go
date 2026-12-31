// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/play/clock"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/world/journal"
)

// flip.go is KNOWLEDGE ARRIVING, AND WHAT IT CHANGES (rpg-project#375, the
// hold-out design §3.3–§3.6, §3.8): a member comes to know a fact, the graph
// folds the pair's stance from it, and the composition notices what that
// folded to — a beat, a fight that has no sides left, an ending.
//
// # Nothing here decides a stance
//
// [Encounter.learnFact] appends ONE fact and then asks the graph twice, before
// and after. Which pairs turned is the difference between two folds; the
// composition keeps neither, and could not decide the answer if it wanted to
// — the Settle in the graph's declaration is the only thing that knows a
// chief's knowledge is the camp's (R11, "the graph should tell the truth").
//
// # The three predicate sites
//
// Predicates are evaluated where each event is noticed, before that verb's
// sight refresh (design §3.8): a fact at its append (here), a round at the
// RoundStarted milestone ([Encounter.noticeRounds]), a stance in the fold
// after a flip ([Encounter.settleStances]). A member down keeps its home in
// noticeDown.
//
// AN `until` IS EVALUATED AT THOSE SAME SITES (rpg-project#493, R2). A fact
// until is the graph's own — the Settle reads the mind's flag, and nothing
// here decides it. The other three are the world's truth and no flag exists
// for them until somebody writes one, so [Encounter.turnUntils] runs at each
// site beside the arrivals that site already fires: it asks the site's own
// question of every non-fact until, writes the public settled fact for each
// pair whose answer is yes, and hands the difference to settleStances. Same
// question, same closure, one for the placement waiting and one for the pair
// turning.

// learnFact writes the fact that a member came to know a fact — actor and
// subject the learner, audience the learner alone (the subject is what the
// graph's Raise flags; the audience is whose fold carries it) — and then
// notices what the world folds to now. Idempotent: knowledge already held is
// never re-written.
func (e *Encounter) learnFact(member MemberID, id FactID, cause string, at uint64) error {
	if e.world.knowsFact(member, id) {
		return nil
	}
	before := e.stanceTable()
	if _, err := e.world.log.Append(journal.Fact{
		Kind:     factKnownKind(id),
		Actor:    journal.EntityID(member),
		Subject:  journal.EntityID(member),
		Audience: journal.Audience{journal.EntityID(member)},
		Outcome:  journal.Outcome{Detail: cause},
	}); err != nil {
		return fmt.Errorf("learn fact %q: %w", id, err)
	}
	// The learner's state may listen for what it learns (rpg-project#766 S4).
	e.landFactBeat(member, at)

	if err := e.settleStances(before, at, nil); err != nil {
		return err
	}
	// The fact site (design §3.8), on the TRUTH grain (R5): whatever waited
	// for this fact to exist in the run's journal arrives now — after the
	// flip it may have caused has settled, before the endings it may fire.
	if err := e.arrivals(onFact(id), at); err != nil {
		return fmt.Errorf("fact %q arrivals: %w", id, err)
	}
	return e.firedFact(id, at)
}

// settleStances notices every pair whose stance the last append turned: the
// `stance` beat to everyone (truth grain, like a door's state), the fights
// that lost their sides and the fight a turn STARTS, the untils that were
// waiting on one of these pairs, and the stance endings that now hold.
// before is the fold from before the append; the fold after is asked here.
//
// ANY CHANGE, IN EITHER DIRECTION (rpg-project#493, R1). This used to notice
// only `hostile -> anything`, which was the whole of what could happen: the
// one Settle removed a hostile edge and nothing wrote one back. A neutral
// pair turning hostile is the other half, and it is not the first half read
// backwards — it ends no fight, it starts one.
//
// blow is the deed being landed when a blow turned the pair (nil for a fact
// or a disposition's step): the fight a turning starts is the same formation
// as the fight the blow starts ([deedBlow]).
func (e *Encounter) settleStances(before map[factionPair]Stance, at uint64, blow *deedBlow) error {
	after := e.stanceTable()
	turned, madeEnemies := false, false
	for _, pair := range e.turnablePairs() {
		if before[pair] == after[pair] {
			continue
		}
		turned = true
		madeEnemies = madeEnemies || after[pair] == StanceHostile
		cause, _ := e.world.settledCause(pair, after[pair])
		if err := e.appendStanceBeat(pair, after[pair], cause, at); err != nil {
			return err
		}
	}
	if !turned {
		return nil
	}

	// A FIGHT WITH NO SIDES LEFT ENDS (R1, ByStance). A fight that still has
	// a hostile pair in it goes on — members of a third faction still
	// hostile keep their fight — and whoever in it is opposed to nobody any
	// more steps back to the world clock: they appear in no pair, so they are
	// in no fight.
	for _, bubble := range append([]*clock.Turn(nil), e.bubbles...) {
		order, err := bubble.Order()
		if err != nil {
			return fmt.Errorf("settle stances: %w", err)
		}
		members := make([]MemberID, 0, len(order))
		for _, id := range order {
			members = append(members, MemberID(id))
		}
		anyOpposed := false
		var idle []MemberID
		for _, a := range members {
			hasFoe := false
			for _, b := range members {
				if a != b && e.opposed(a, b) {
					hasFoe = true
				}
			}
			anyOpposed = anyOpposed || hasFoe
			if !hasFoe {
				idle = append(idle, a)
			}
		}
		if !anyOpposed {
			if _, err := e.dissolveBubble(bubble, ByStance()); err != nil {
				return fmt.Errorf("settle stances: %w", err)
			}
			continue
		}
		for _, id := range idle {
			if _, err := e.Transfer(&TransferInput{Member: id, To: ClockWorld}); err != nil {
				return fmt.Errorf("settle stances: %q leaves the fight: %w", id, err)
			}
		}
	}

	// AND A FIGHT THAT JUST GAINED SIDES STARTS. Asked only when a pair
	// turned hostile, because that is the only turn that can make one.
	if madeEnemies {
		if err := e.formOnStance(before, after, blow); err != nil {
			return err
		}
	}

	// The stance site (design §3.8; reserve.go): whatever waited for one of
	// the turned pairs to fold to this stance arrives now, before the endings
	// below.
	if err := e.arrivals(onStance(before, after), at); err != nil {
		return fmt.Errorf("stance arrivals: %w", err)
	}

	// THE CASCADE (rpg-project#493, R2): "when the raiders turn, so do their
	// dogs". An until waiting on one of the pairs that just turned holds now,
	// and turning its own pair re-enters here with a new before-and-after.
	//
	// IT TERMINATES BY THE FLAG. A pair is settled to a given stance once —
	// [encounterWorld.settled] is asked before every write — and there are
	// finitely many pairs, so each level of this recursion appends at least
	// one fact that can never be appended again. A ring of untils waiting on
	// each other runs once round and stops, rather than not being a ring the
	// author is allowed to write.
	if err := e.turnUntils(onStance(before, after), at); err != nil {
		return err
	}

	// The stance endings, in the fold after the flip — declaration order,
	// first match wins, the same walk every ending scan makes.
	if e.outcome != nil {
		return nil
	}
	notStance := onStance(before, after)
	for _, de := range e.endings {
		if _, negated := de.trigger.(TriggerNot); negated {
			// A `not` of a stance fires when the pair turned away from it
			// (rpg-project#719), the same edge an until and an arrival read.
			if _, ok := notStance(de.trigger); !ok {
				continue
			}
			if _, err := e.closeWith(de.key, at); err != nil {
				return fmt.Errorf("stance ending %q: %w", de.key, err)
			}
			return nil
		}
		ts, ok := de.trigger.(TriggerStance)
		if !ok {
			continue
		}
		if after[pairOf(ts.Between[0], ts.Between[1])] != ts.Stance {
			continue
		}
		if _, err := e.closeWith(de.key, at); err != nil {
			return fmt.Errorf("stance ending %q: %w", de.key, err)
		}
		return nil
	}
	return nil
}

// appendStanceBeat records that a pair's stance turned, to everyone: a stance
// is truth grain, like a door's state — the same for every member (design §6:
// STANCE_CHANGED goes to everyone in the run). The pair is UNORDERED and is
// written in its one normalized order, so two flips of one pair read the
// same whichever way the file spelled it.
//
// THE CAUSE IS CARRIED WHEN THERE IS ONE (rpg-project#493, R3): "attacked by
// <actor>", "the fall of scout", "round 3 started" — the same sentence the
// journal holds, so a streamer watching a camp turn is told why rather than
// left to infer it from the swing before it. It is absent for a turn a
// faction's MIND caused, and that absence is the honest one: the fold is what
// turned the pair, nobody wrote a cause, and inventing one here would be this
// composition deciding a thing the graph decided.
func (e *Encounter) appendStanceBeat(pair factionPair, to Stance, cause string, at uint64) error {
	body := map[string]interface{}{
		"beat":    BeatStance,
		"between": []FactionID{pair.a, pair.b},
		"stance":  string(to),
	}
	if cause != "" {
		body["cause"] = cause
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("stance beat payload: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: e.audienceFor(tableBeat),
		Tags:     map[string]string{"tag": "world"},
		Payload:  payload,
	}); err != nil {
		return fmt.Errorf("stance append beat: %w", err)
	}
	return nil
}

// firedFact evaluates every declared fact ending against the fact just
// learned — the truth grain: it exists in the run's journal, learned by
// anyone (design R5) — closing through the one close path if one fires.
// Declaration order decides when two could fire at once.
func (e *Encounter) firedFact(id FactID, at uint64) error {
	if e.outcome != nil {
		return nil
	}
	for _, de := range e.endings {
		tf, ok := de.trigger.(TriggerFact)
		if !ok || tf.Fact != id {
			continue
		}
		if _, err := e.closeWith(de.key, at); err != nil {
			return fmt.Errorf("fact ending %q: %w", de.key, err)
		}
		return nil
	}
	return nil
}

// noticeRounds is the one place a round is noticed — the RoundStarted
// milestone a turn ending or a formation crosses (design §3.8, R9: the
// fight's own clock, never the world's). It advances time by the round, and
// evaluates every declared round ending. An advance that started no round
// notices nothing.
func (e *Encounter) noticeRounds(bubble *clock.Turn, ms []clock.Milestone) error {
	for _, m := range ms {
		if m.Kind != clock.RoundStarted || e.outcome != nil {
			continue
		}
		// A FIGHT ROUND IS ONE UNIT OF TIME, and it is one unit FOR EVERY
		// MEMBER OF THE FIGHT — each of them lived it (rpg-project#465,
		// design §5). Every stamp this composition writes reads the world
		// clock's high-water: a percept's Confirmed
		// ([Encounter.rebuildPercepts]), a deed's At ([Encounter.landAttack]),
		// an outcome's, a concealment sweep's. Until this site existed that
		// high-water moved only in the retired Pump, so inside a fight nothing
		// aged — a deed landed in round 1 was exactly as fresh in round 9.
		// There is no second counter: a round is stamped by making the one
		// clock later.
		//
		// PER BUBBLE MEMBER, NAMING EACH AS THE DRIVER. It used to advance
		// once under the literal driver "world", and the accrual is
		// max-by-driver: ten rounds of fighting would have put "world" ten
		// ahead of everybody, and a player's first walk afterwards would have
		// raised nothing until they had walked ten paces. Advancing once per
		// fighter under its own name leaves the fight and the world on the
		// same scale.
		//
		// ROUND 1 DOES NOT ADVANCE. It is the formation's own milestone —
		// [Encounter.Form] announces SetOrder's, which starts at 1 — and
		// forming a fight is not a round passing. Every RoundStarted above 1
		// comes from the wrap in clock.Turn.End, the single place the round
		// counter moves, so "round > 1" is exactly "a round wrapped".
		//
		// Advanced BEFORE the arrivals below: a straggler who was waiting for
		// this round arrives in it, and is stamped at the round's own time.
		//
		// AND THE WORLD THINKS ON IT, which is what makes a creature outside
		// the fight close one round at a time while the fight runs — the
		// primitive Alarm needs.
		if m.Round > 1 {
			fighters, oerr := roundDrivers(bubble)
			if oerr != nil {
				return fmt.Errorf("round %d: %w", m.Round, oerr)
			}
			raised, aerr := e.spendRound(fighters)
			if aerr != nil {
				return fmt.Errorf("round %d: %w", m.Round, aerr)
			}
			// The round the fighters lived runs down their counts
			// (status_lapse.go): a fight's count reads its round.
			if lerr := e.fightLapsesDue(bubble, m.Round); lerr != nil {
				return fmt.Errorf("round %d lapses: %w", m.Round, lerr)
			}
			// THE FIGHT'S ROUND IS A CLOCK'S ROUND (rpg-project#766 S4, R5):
			// `clock: fight` lands once for every faction engaged, so a
			// faction's reserves outside the fight hear each round of it.
			e.landFightRound(fighters, uint64(e.clock.ToData().HighWater))
			if raised || len(e.landed) > 0 {
				if terr := e.wakePass(raised, false); terr != nil {
					return fmt.Errorf("round %d: %w", m.Round, terr)
				}
			}
		}
		// The round site (design §3.8, R9; reserve.go): whatever waited for
		// this round of a fight arrives now, before the endings below. A
		// member arriving refreshes sight inside this call and joins the
		// fight whose round this is, as a straggler walking into view would.
		//
		// THE GUARDS TURN AT MIDNIGHT (rpg-project#493, R2) — every
		// `until: { round }` is asked first, so a placement waiting on the
		// stance that round produced arrives into a world that already holds
		// it. R9 applies unchanged: a round is a FIGHT's own clock, so
		// `until: { round: 3 }` outside any fight has no milestone to notice
		// and never holds, exactly as an `arrives: { round: 3 }` does not.
		if err := e.turnUntils(onRound(m.Round), uint64(e.clock.ToData().HighWater)); err != nil {
			return fmt.Errorf("round %d stances: %w", m.Round, err)
		}
		if err := e.arrivals(onRound(m.Round), uint64(e.clock.ToData().HighWater)); err != nil {
			return fmt.Errorf("round %d arrivals: %w", m.Round, err)
		}
		if e.outcome != nil {
			continue
		}
		for _, de := range e.endings {
			tr, ok := de.trigger.(TriggerRound)
			if !ok || tr.Round != m.Round {
				continue
			}
			if _, err := e.closeWith(de.key, uint64(e.clock.ToData().HighWater)); err != nil {
				return fmt.Errorf("round ending %q: %w", de.key, err)
			}
			break
		}
	}
	return nil
}

// sweepPresence is PRESENCE TRANSFER (design §3.6, R3 — "we throw it at the
// chief, or be in the same room as the chief holding the letter"): every
// member holding a record that reveals a fact teaches every faction mind
// standing in the same wall partition — the same room as the walls make it,
// whatever regions its author painted (rpg-project#725). The record COPIES — the mind holds it too,
// and what it reveals is applied through the one routine a record is applied
// by — and the holder keeps it. Idempotent: a mind already holding the record
// is not taught it again.
//
// A mind that is Down can no longer learn (design §3.9 — a consequence, not a
// loss), so standing is asked, once, only when there is a candidate to ask
// about: a sweep with nobody carrying anything consults nothing.
//
// PRESENCE IS SYMMETRIC BY CONSTRUCTION (R3: the same room, nothing about
// who arrived). The mind walking INTO the carrier's room teaches him
// exactly as the carrier walking in does — a chief who charges into the
// yard after the letter's holder learns what the letter says and stands
// down. Kirk saw this on the raider camp (2026-09-05); it is the rule's
// own consequence, flagged as behaviour, not changed here.
func (e *Encounter) sweepPresence(at uint64) error {
	var down map[MemberID]bool
	for _, holder := range e.rosterIDs() {
		records := e.factRecordsHeldBy(holder)
		if len(records) == 0 {
			continue
		}
		cell, placed := e.canvas.GetEntityPosition(string(holder))
		if !placed {
			continue
		}
		// THE ROOM AS THE WALLS MAKE IT (rpg-project#725, R4): carrying a
		// record into a mind's presence is being in the same partition, so a
		// region boundary painted across an open hall separates nobody.
		partition, owned, err := e.field.partitionAt(cell)
		if err != nil {
			return fmt.Errorf("presence transfer: %w", err)
		}
		if !owned {
			continue
		}
		for _, faction := range e.field.factionIDs() {
			mind := e.world.minds[faction]
			if mind == "" || mind == holder {
				continue
			}
			mindCell, placed := e.canvas.GetEntityPosition(string(mind))
			if !placed {
				continue
			}
			p, ok, err := e.field.partitionAt(mindCell)
			if err != nil {
				return fmt.Errorf("presence transfer: %w", err)
			}
			if !ok || p != partition {
				continue
			}
			if down == nil {
				var err error
				if down, err = e.downNow(); err != nil {
					return fmt.Errorf("presence transfer: %w", err)
				}
			}
			if down[mind] {
				continue
			}
			for _, rec := range records {
				if e.holdings.holdsRecord(mind, rec) {
					continue
				}
				if err := e.holdings.holdIntel(mind, rec, "carried into its presence by "+string(holder)); err != nil {
					return fmt.Errorf("presence transfer %q to %q: %w", rec, mind, err)
				}
				if err := e.applyReveals(mind, rec, lootedCause, at); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// factRecordsHeldBy is every record a member carries that reveals a fact —
// held directly, or on a prop they hold — sorted, deduplicated. The only
// question presence transfer asks of holdings.
func (e *Encounter) factRecordsHeldBy(member MemberID) []IntelID {
	seen := make(map[IntelID]bool)
	consider := func(id IntelID) {
		if rec, ok := e.field.intelByID[id]; ok && rec.Reveals.Fact != "" {
			seen[id] = true
		}
	}
	for _, item := range e.holdings.holdingsOf(member) {
		switch {
		case item.record != "":
			consider(item.record)
		case item.prop != "":
			for _, id := range e.field.propHolds(item.prop) {
				consider(id)
			}
		}
	}
	out := make([]IntelID, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// roundDrivers is who a wrapped round is advanced for: the members of the
// fight whose round it is, in the clock's own order.
//
// THE BUBBLE IS THREADED RATHER THAN LOOKED UP, and that matters the day a
// second bubble exists. "Everybody currently in a fight" is the same answer
// today, because policy allows one bubble — and it would quietly become the
// wrong one, advancing the far fight's clock for a round it did not live.
func roundDrivers(bubble *clock.Turn) ([]MemberID, error) {
	if bubble == nil {
		return nil, nil
	}
	order, err := bubble.Order()
	if err != nil {
		return nil, fmt.Errorf("round drivers: %w", err)
	}
	out := make([]MemberID, 0, len(order))
	for _, id := range order {
		out = append(out, MemberID(id))
	}

	return out, nil
}
