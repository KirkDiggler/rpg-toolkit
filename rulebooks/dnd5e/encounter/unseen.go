// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"

	"github.com/KirkDiggler/rpg-toolkit/play/clock"
)

// unseen.go is A FIGHT NOBODY IN IT SEES OR HOLDS A PLACE FOR ENDS
// ([ByUnseen]; rpg-project#2066, the lead's pick (ii) for Kirk to overturn).
//
// WHAT IT DOES NOT DO: end a fight against a hidden hero. A player's own sight
// testimony is never rewritten (memory.go: only a driven creature's `toward`
// loses a memory), so a player who saw an opponent holds it Known for the
// rest of the run, and the fight that player is in never ends by this rule.
// The castle's finding test pins that (castletest, the hidden hero).
//
// A fight keeps one count: how many of its turns have ended since any member
// last held a place for an opponent, or a blow last landed on or by a member.
//
//   - It grows by one at each of the three places a fight's turn ends
//     ([Encounter.EndTurn], a driven turn, an auto-pass): [turnEndedUnseen].
//   - A blow on or by a member ([Encounter.landAttack]: swings and hostile
//     casts alike, blind or in the dark — a fight in which blows land is not
//     over) sets it back to zero, and the turn it landed in ends as contact,
//     not as a turn unseen: [blowLanded].
//   - At the next turn's boundary ([Encounter.noticeDown]) it is set back to
//     zero if any member still holds a place for an opponent, and the fight
//     ends once it has reached the number of members in it — every one of
//     them has ended a turn with nobody holding one: [nobodyPlacesAnOpponent].
//
// HOLDS A PLACE is one read of the member's own sight testimony of an opposed
// member in contact ([placesAnOpponent]): its state is not Unknown. That is
// an opponent in sight now (a sighting places its subject, Known), one
// remembered (Known), or one being searched for (Lost) — the very states the
// pursuit rows read (rpg-project#668 R3). Unknown places nobody, so a search
// given up (R5) lets the fight end. Hearing is a place, not a held member; a
// downed opponent is not in contact.
//
// What it does end: a fight in which nobody has ever placed anybody, or no
// longer does — a fight formed with no sight, a blow from the dark once the
// blows stop, a pursuit whose every placed memory was given up. And what it
// leaves besides the players: a driven member holding Known or Lost that
// never searches keeps its fight forever; that wants a forgetting rule of
// its own, not this one.
//
// It cannot re-form at once: formation reads only first contact
// ([Encounter.classify]), and a fight that ended here ended with nobody in
// sight of anybody, so the next one needs a new sighting, a blow or a stance
// turning, as after any end.

// unseenCount is one fight's count toward [ByUnseen]: turns ended with no
// blow in them since any member last perceived an opponent, and whether a
// blow has landed in the turn now running.
type unseenCount struct {
	turns  int
	struck bool
}

// turnEndedUnseen counts one of the bubble's turns ending: as contact if a
// blow landed in it, otherwise as one more turn unseen.
func (e *Encounter) turnEndedUnseen(bubble *clock.Turn) {
	if e.unseen == nil {
		e.unseen = make(map[*clock.Turn]unseenCount)
	}
	count := e.unseen[bubble]
	if count.struck {
		delete(e.unseen, bubble)
		return
	}
	count.turns++
	e.unseen[bubble] = count
}

// blowLanded marks a blow in the running turn of the fight the actor or the
// target is in, and sets its count back to zero. A blow between two members
// in no fight touches nothing.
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

// nobodyPlacesAnOpponent reads the fight at a turn's boundary: if any member holds a
// place for an opponent the count goes back to zero and the fight goes on;
// otherwise it reports whether every member has ended a turn since.
func (e *Encounter) nobodyPlacesAnOpponent(bubble *clock.Turn, participation *participationState) (bool, error) {
	turns := e.unseen[bubble].turns
	if turns == 0 {
		return false, nil
	}
	order, err := bubble.Order()
	if err != nil {
		return false, err
	}
	for _, id := range order {
		placed, err := e.placesAnOpponent(MemberID(id), participation.contact)
		if err != nil {
			return false, err
		}
		if placed {
			delete(e.unseen, bubble)
			return false, nil
		}
	}
	return turns >= len(order), nil
}

// placesAnOpponent reports whether the member's own sight testimony places an
// opposed member in contact: in sight now or remembered (Known), or searched
// for (Lost). Unknown places nobody. A sight holding that does not decode is
// corrupt, not absent.
func (e *Encounter) placesAnOpponent(id MemberID, contact map[MemberID]bool) (bool, error) {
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
		testimony, ok := DecodeSightTestimony(h.Payload)
		if !ok {
			return false, fmt.Errorf("sighting of %q: %w", other, ErrInvalidData)
		}
		if testimony.State != LocationUnknown {
			return true, nil
		}
	}
	return false, nil
}
