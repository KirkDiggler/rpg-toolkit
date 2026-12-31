// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
)

// unseen.go is A FIGHT ENDS WHEN THE HUNT IS GIVEN UP ([ByUnseen];
// rpg-project#2066, Kirk: "combat is over when they go back to their
// patrol").
//
// THE HUNT is the read of the fight's members' own sight testimony of an
// opposed member in contact ([Encounter.huntGoesOn]):
//
//   - any member SEEING an opponent now (its sighting is current on sight)
//     keeps the hunt on, player or driven, so a fight does not end HERE
//     while an enemy is in plain sight. Other ways still leave one in plain
//     sight with no fight: the drop (a player who sees an opponent unaware of
//     her forms nothing, at first contact or after), and a fight ended by
//     decision, after which watching is not news. A blow struck there is
//     the contact that starts one ([deedBlow]);
//   - a DRIVEN member (one nobody plays) holding a place for an opponent —
//     remembered (Known) or searched for (Lost), the very states the pursuit
//     rows read (rpg-project#668 R3) — keeps it on too. Its search is the
//     author's give-up dial (`search: {distance}`): when the search ends its
//     testimony becomes Unknown ([Encounter.giveUpSearch]) and the hunt is
//     given up;
//   - a PLAYER's memory is not read while the fight holds a driven member. A
//     player's sighting does change — her own look corrects a ghost on a
//     cell she sees empty (prop_observation.go), and a witnessed relocation
//     rewrites it (relocate.go) — but whether she can see that cell is
//     geometry, and a hidden hero who cannot see where the guard last stood
//     would otherwise hold a fight the guard has walked away from;
//   - A FIGHT WITH NO DRIVEN MEMBER (players against players) has nobody to
//     hunt, so every member's memory is read, as for a driven one: the whole
//     round with nobody placing anybody is what ends it.
//
// A fight keeps one count: which of its members have ended a turn since the
// hunt was last on, or a blow last landed on or by a member.
//
//   - At each of the three places a fight's turn ends ([Encounter.EndTurn], a
//     driven turn, an auto-pass) [Encounter.huntAtTurnEnd] reads the hunt:
//     on, and the count is emptied; given up, and the member whose turn
//     ended is added to it.
//   - A blow on or by a member ([Encounter.landAttack]: swings and hostile
//     casts alike, blind or in the dark — a fight in which blows land is not
//     over) empties it, and the turn it landed in ends as contact:
//     [Encounter.blowLanded].
//   - Once every member now in the fight is in it, the fight ends there —
//     after ONE LAST LOOK ([Encounter.refreshSight]) for sight gained with
//     nobody moving, a light lit or a blindness lapsed, which nothing else
//     reads until somebody steps. A member who left is not waited for; one
//     who joined is.
//
// It never ends a fight the rulebook keeps a one-sided order in for ordered
// follow-up (death saves), as defeat does not. And what it leaves: a driven
// member holding Known or Lost that never searches keeps its fight forever —
// a table that chases with no search row never gives up; that is the
// author's to write, not this rule's to guess.
//
// SEEING AN ENEMY AGAIN STARTS THE NEXT ONE (Kirk, rpg-project#2066: "seeing
// an enemy can start a fight"). The members part on the world clock, each to
// its `enemy: none` rows; a later sighting of an opponent who was a ghost to
// its observer is Reacquired, and formation reads it as it reads first
// contact ([Encounter.classify]).

// unseenCount is one fight's count toward [ByUnseen]: who has ended a turn
// with no blow in it since the hunt was last on, and whether a blow has
// landed in the turn now running.
type unseenCount struct {
	quiet  map[MemberID]bool
	struck bool
}

// quietIn is the count's members that are still in the bubble, sorted: what
// a save keeps. A member who left is dropped, never waited for.
func (c unseenCount) quietIn(bubble *clock.Turn) []MemberID {
	if len(c.quiet) == 0 {
		return nil
	}
	order, err := bubble.Order()
	if err != nil {
		return nil
	}
	var out []MemberID
	for _, id := range order {
		if c.quiet[MemberID(id)] {
			out = append(out, MemberID(id))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// loadUnseenCount is a saved count, checked against the bubble it belongs
// to: a quiet turn names a member of that fight, once.
func loadUnseenCount(bubble *clock.Turn, data BubbleInitiativeData) (unseenCount, error) {
	count := unseenCount{struck: data.StruckThisTurn}
	if len(data.QuietTurns) == 0 {
		return count, nil
	}
	order, err := bubble.Order()
	if err != nil {
		return unseenCount{}, err
	}
	in := make(map[MemberID]bool, len(order))
	for _, id := range order {
		in[MemberID(id)] = true
	}
	count.quiet = make(map[MemberID]bool, len(data.QuietTurns))
	for _, id := range data.QuietTurns {
		if !in[id] || count.quiet[id] {
			return unseenCount{}, fmt.Errorf("quiet turn of %q: %w", id, ErrInvalidData)
		}
		count.quiet[id] = true
	}
	return count, nil
}

// huntAtTurnEnd counts member's turn ending in bubble, which the caller has
// just ended and told: as contact if a blow landed in it or the hunt is on,
// otherwise as one more quiet turn. It reports whether the fight ends HERE —
// every member now in it has had a quiet turn, and one last look found no
// hunt — and what that look changed, for the caller's deltas. The caller
// announces the turn's boundaries without the next turn's start, which
// nobody takes, and then dissolves the bubble.
func (e *Encounter) huntAtTurnEnd(bubble *clock.Turn, member MemberID) (bool, map[MemberID]*IntelDelta, error) {
	count := e.unseen[bubble]
	if count.struck {
		delete(e.unseen, bubble)
		return false, nil, nil
	}
	participation, err := e.participationNow()
	if err != nil {
		return false, nil, fmt.Errorf("hunt: %w", err)
	}
	order, err := bubble.Order()
	if err != nil {
		return false, nil, err
	}
	on, err := e.huntGoesOn(order, participation.contact)
	if err != nil || on {
		delete(e.unseen, bubble)
		return false, nil, err
	}
	if count.quiet == nil {
		count.quiet = make(map[MemberID]bool)
	}
	count.quiet[member] = true
	if e.unseen == nil {
		e.unseen = make(map[*clock.Turn]unseenCount)
	}
	e.unseen[bubble] = count
	if !count.covers(order) || participation.assessment.KeepTurnOrder {
		return false, nil, nil
	}

	// ONE LAST LOOK: sight gained with nobody moving is read before the
	// fight ends on its absence. A look that forms or joins a fight, or finds
	// an opponent in sight, keeps this one.
	looked := make([]MemberID, 0, len(order))
	for _, id := range order {
		looked = append(looked, MemberID(id))
	}
	deltas, _, err := e.refreshSight(looked)
	if err != nil {
		return false, nil, fmt.Errorf("hunt last look: %w", err)
	}
	order, err = bubble.Order()
	if err != nil {
		return false, nil, err
	}
	on, err = e.huntGoesOn(order, participation.contact)
	if err != nil {
		return false, nil, err
	}
	if on {
		delete(e.unseen, bubble)
		return false, deltas, nil
	}
	return count.covers(order), deltas, nil
}

// covers reports whether every member in order has had a quiet turn.
func (c unseenCount) covers(order []core.EntityID) bool {
	for _, id := range order {
		if !c.quiet[MemberID(id)] {
			return false
		}
	}
	return len(order) > 0
}

// withoutTurnStarts is a turn end's milestones less the next turn's start:
// what a turn end the fight ends on announces.
func withoutTurnStarts(ms []clock.Milestone) []clock.Milestone {
	out := make([]clock.Milestone, 0, len(ms))
	for _, m := range ms {
		if m.Kind != clock.TurnStarted {
			out = append(out, m)
		}
	}
	return out
}

// blowLanded marks a blow in the running turn of the fight the actor or the
// target is in, and empties its count. A blow between two members in no
// fight touches nothing.
func (e *Encounter) blowLanded(actor, target MemberID) error {
	for _, id := range []MemberID{actor, target} {
		if id == "" {
			continue
		}
		bubble, err := e.bubbleFor(id)
		if err != nil && !errors.Is(err, errNotInBubble) {
			return err
		}
		if bubble != nil {
			if e.unseen == nil {
				e.unseen = make(map[*clock.Turn]unseenCount)
			}
			e.unseen[bubble] = unseenCount{struck: true}
		}
	}
	return nil
}

// huntGoesOn reads the hunt in a fight of order: some member in contact
// sees an opposed member in contact now, or one whose memory is read holds a
// place for one (not Unknown). Whose memory is read: a driven member's, and
// every member's in a fight with no driven member. A sight holding that does
// not decode is corrupt, not absent.
func (e *Encounter) huntGoesOn(order []core.EntityID, contact map[MemberID]bool) (bool, error) {
	driven := false
	for _, id := range order {
		if m, ok := e.members[MemberID(id)]; ok && contact[m.ID] && m.Kind != KindPlayer {
			driven = true
			break
		}
	}
	for _, raw := range order {
		id := MemberID(raw)
		m, ok := e.members[id]
		if !ok || !contact[id] {
			continue
		}
		readMemory := !driven || m.Kind != KindPlayer
		holdings, err := e.memberIntel(id)
		if err != nil {
			return false, err
		}
		for _, h := range holdings {
			if h.Channel != perception.Sight {
				continue
			}
			other := MemberID(h.Subject)
			if !contact[other] || !e.opposed(id, other) {
				continue
			}
			if h.CurrentOn(perception.Sight) {
				return true, nil
			}
			if !readMemory {
				continue
			}
			testimony, ok := DecodeSightTestimony(h.Payload)
			if !ok {
				return false, fmt.Errorf("sighting of %q: %w", other, ErrInvalidData)
			}
			if testimony.State != LocationUnknown {
				return true, nil
			}
		}
	}
	return false, nil
}

// closeTurnBoundary is the end of member's turn in bubble, which the clock
// has just ended (out): the hunt read ([Encounter.huntAtTurnEnd], its last
// look included), the turn-ended beat, the turn's boundaries announced, and —
// when the hunt is given up — the fight ended there. A turn end the fight
// ends on tells no next turn and no wrapped round, because neither starts:
// its beat names no next member, the next turn's start is not announced, and
// the wrap reported is false. It returns the beat's sequence, whether a round
// wrapped, and what the last look changed. Shared by the three places a
// fight's turn ends, so none of them can end differently.
//
// THE LAST LOOK IS TOLD BEFORE THE TURN'S END: whether a next turn starts is
// what the beat says, and the look decides it.
func (e *Encounter) closeTurnBoundary(bubble *clock.Turn, member MemberID, out *clock.EndOutput) (uint64, bool, map[MemberID]*IntelDelta, error) {
	over, deltas, err := e.huntAtTurnEnd(bubble, member)
	if err != nil {
		return 0, false, nil, err
	}
	order, err := bubble.Order()
	if err != nil {
		return 0, false, nil, err
	}
	beat := map[string]interface{}{"beat": BeatTurnEnded, "member": string(member)}
	ms, wrapped := out.Milestones, out.RoundWrapped
	if over {
		ms, wrapped = withoutTurnStarts(ms), false
	} else {
		beat["next"] = out.Next
	}
	seq, err := e.appendClockBeat(beat, order...)
	if err != nil {
		return 0, false, nil, fmt.Errorf("append beat: %w", err)
	}
	if err := e.announce(bubble, ms); err != nil {
		return 0, false, nil, err
	}
	if !over {
		return seq, wrapped, deltas, nil
	}
	if _, err := e.dissolveBubble(bubble, ByUnseen()); err != nil {
		return 0, false, nil, fmt.Errorf("hunt given up: %w", err)
	}
	return seq, wrapped, deltas, nil
}
