// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"math/rand/v2"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// seededHands is how many seeds the random play runs (110, down from 250: it
// took 7.38s on CI against a 5s target; the divergences below still fail it).
const seededHands = 110

// TestGoldenSeededHands plays random hands through handplay, hand after hand: random
// faces and picks in random order, palms, watches, folds of any seat at any time, awards,
// fines, refused awards, hands called off, and a save and load before half the verbs.
// Until S24e every verb was also played through the dice-table package and required equal (events,
// and the hand shown: pot, whose go, kept, rolled, done and total). The golden is a hash of
// handplay's side for each seed, recorded from main while that parity held.
func TestGoldenSeededHands(t *testing.T) {
	for seed := uint64(1); seed <= seededHands; seed++ {
		r := rand.New(rand.NewPCG(seed, 7))
		p := newPair(t, 1+r.IntN(7))
		for hands := 1 + r.IntN(4); hands > 0; hands-- {
			p.seededHand(r)
		}
		p.finishSeed(seed)
	}
}

func (p *pair) seededHand(r *rand.Rand) {
	p.t.Helper()
	p.open()
	uses := map[core.EntityID]int{}
	watched := map[core.EntityID]bool{}
	for range 500 {
		if r.IntN(2) == 0 {
			p.reload()
		}
		hand, err := p.hp.Hand()
		if err != nil {
			return // the hand is void
		}
		p.view()
		pick := func() core.EntityID { return hand.Seats[r.IntN(len(hand.Seats))].Seat }
		if hand.Ready {
			switch r.IntN(8) {
			case 0:
				p.fold(pick())
			case 1:
				p.callOff()
				return
			case 2:
				if hand.Pot > 0 {
					p.award(1 + r.IntN(hand.Pot))
				}
			case 3:
				p.fine(1 + r.IntN(9))
			default:
				p.settle()
				return
			}
			continue
		}
		switch n := r.IntN(100); {
		case n < 3:
			p.callOff()
			return
		case n < 8:
			p.fold(pick())
		case n < 12:
			if hand.Pot > 0 {
				p.award(1 + r.IntN(hand.Pot))
			}
		case n < 16:
			p.fine(1 + r.IntN(9))
		case n < 19:
			p.tooMuch()
		case n < 30:
			seat := pick()
			for _, s := range hand.Seats {
				if s.Seat == seat && len(s.Rolled) > 0 && uses[seat] < 3 {
					uses[seat]++
					p.palm(seat, r.IntN(len(s.Rolled)), 1+r.IntN(6))
				}
			}
		case n < 38:
			if seat := pick(); !watched[seat] {
				watched[seat] = true
				p.watch(seat)
			}
		default:
			s := hand.Seats[0]
			for _, c := range hand.Seats {
				if c.Seat == hand.Active {
					s = c
				}
			}
			if len(s.Rolled) == 0 {
				faces := make([]int, 5-len(s.Kept))
				for i := range faces {
					faces[i] = 1 + r.IntN(6)
				}
				p.roll(s.Seat, faces...)
				continue
			}
			picks := r.Perm(len(s.Rolled))[:1+r.IntN(len(s.Rolled))]
			p.keep(s.Seat, picks...)
		}
	}
	p.t.Fatalf("a seeded hand did not end in 500 steps")
}
