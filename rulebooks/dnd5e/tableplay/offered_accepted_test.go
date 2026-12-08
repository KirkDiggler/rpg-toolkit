// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// everyVerb is the verbs a member can send at a table: the session's move
// kinds (rulebooks/dnd5e/session/table_move.go), which a cheat is sent as turn
// among.
var everyVerb = []string{"sit", "leave", "sit_out", "sit_in", "deal", "roll", "keep", "show", "watch", "turn"}

// tryVerb sends one verb as member on a copy of data, through the public verb,
// with a Door that always pays. It reports whether the table took it: no error,
// and the verb did something (a sit_out of a seat already out, or a sit_in of
// one already in, is the table saying "as you were", and is not a move made).
func tryVerb(t *testing.T, data tableplay.SittingData, member, verb string, seed uint32) (tableplay.SittingData, bool, error) {
	t.Helper()
	roller := &seeded{state: seed}
	chk := &seededChecker{roll: &seeded{state: seed + 11}}
	door := openDoor()
	var (
		next  tableplay.SittingData
		steps []tableplay.Step
		err   error
	)
	switch verb {
	case "sit":
		var out *tableplay.SitOutput
		if out, err = tableplay.Sit(ctx(), &tableplay.SitInput{Door: door, Data: data, Member: member}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "leave":
		var out *tableplay.LeaveOutput
		if out, err = tableplay.Leave(ctx(), &tableplay.LeaveInput{Door: door, Data: data, Member: member, Roller: roller}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "sit_out", "sit_in":
		var out *tableplay.SitOutOutput
		if out, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Door: door, Data: data, Member: member, Out: verb == "sit_out"}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "deal":
		var out *tableplay.DealOutput
		if out, err = tableplay.Deal(ctx(), &tableplay.DealInput{Door: door, Data: data, Member: member, Roller: roller, Checker: chk}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "roll":
		var out *tableplay.RollOutput
		if out, err = tableplay.Roll(ctx(), &tableplay.RollInput{Door: door, Data: data, Member: member, Roller: roller, At: rolledAt}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "keep":
		picks := []int{0}
		if view, verr := tableplay.ViewFor(data, member); verr == nil && view.Hand != nil {
			for _, s := range view.Hand.Seats {
				if s.Member == member && len(s.Rolled) > 0 {
					picks = picks[:0]
					for i := range s.Rolled {
						picks = append(picks, i)
					}
				}
			}
		}
		var out *tableplay.KeepOutput
		if out, err = tableplay.Keep(ctx(), &tableplay.KeepInput{Door: door, Data: data, Member: member, Picks: picks, Roller: roller, Checker: chk}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "show":
		var out *tableplay.ShowOutput
		if out, err = tableplay.Show(ctx(), &tableplay.ShowInput{Door: door, Data: data, Member: member, At: rolledAt}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "watch":
		var out *tableplay.WatchOutput
		if out, err = tableplay.Watch(ctx(), &tableplay.WatchInput{Door: door, Data: data, Member: member, Checker: chk}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "turn":
		var out *tableplay.TurnOutput
		if out, err = tableplay.Turn(ctx(), &tableplay.TurnInput{Door: door, Data: data, Member: member, Index: 0, Face: 1, Checker: chk}); err == nil {
			next, steps = out.Data, out.Steps
		}
	default:
		t.Fatalf("no such verb %q", verb)
	}
	if err != nil {
		return data, false, err
	}

	return next, len(steps) > 0, nil
}

// sends is the verbs a seat's offers send.
func sends(moves []tableplay.OfferedMove) []string {
	var out []string
	for _, m := range moves {
		out = append(out, m.Sends)
	}

	return out
}

// reached counts the kinds of point the walks stood at, so the test can say it
// looked at each wait the table has between verbs.
type reached map[string]int

func (r reached) note(t *testing.T, data tableplay.SittingData) {
	view, err := tableplay.ViewOf(data)
	require.NoError(t, err)
	switch {
	case view.Hand == nil:
		r["between hands"]++
	case data.Cup != nil:
		r["a roll under the cup"]++
	case view.Hand.Active != "" && func() bool {
		for _, s := range view.Hand.Seats {
			if s.Member == view.Hand.Active {
				return len(s.Rolled) > 0
			}
		}
		return false
	}():
		r["a roll showing, to keep"]++
	default:
		r["a go to roll"]++
	}
	if data.Closed {
		r["a closed table"]++
	}
	if len(data.SittingOut) > 0 {
		r["a seat sitting out"]++
	}
	if len(data.Barred) > 0 {
		r["a barred member"]++
	}
	if len(data.Seats) >= 8 {
		r["a full table"]++
	}
	if len(data.Watch) > 0 {
		r["a seat watching"]++
	}
	if len(data.Turns) > 0 {
		r["a seat that has turned"]++
	}
}

// agree checks, at one point of a table, that for every member and every verb
// the table offers it exactly when it accepts it.
func agree(t *testing.T, data tableplay.SittingData, label string, seed uint32) {
	t.Helper()
	for _, member := range []string{"ana", "bo", "cy", "dee", "guard-a", "guard-b", "stranger", ""} {
		offered := sends(offeredOf(t, data, member))
		for _, verb := range everyVerb {
			_, accepted, err := tryVerb(t, data, member, verb, seed)
			if member == "" && verb != "sit" {
				continue // no verb takes an empty member; each refuses as nil input
			}
			isOffered := slices.Contains(offered, verb)
			switch {
			case isOffered && !accepted:
				t.Errorf("%s: %q is offered %q and the table refuses it (%v)", label, member, verb, err)
			case !isOffered && accepted:
				t.Errorf("%s: %q is not offered %q and the table accepts it", label, member, verb)
			}
		}
	}
}

func TestWhatTheTableOffersItAccepts(t *testing.T) {
	seen := reached{}
	for seed := uint32(1); seed <= 200; seed++ {
		w := newSeatsWalker(t, seed)
		for op := 0; op < 25; op++ {
			label := fmt.Sprintf("seed %d op %d", seed, op)
			seen.note(t, w.data)
			agree(t, w.data, label, seed*1000+uint32(op))
			if t.Failed() {
				t.FailNow()
			}
			w.move()
		}
	}
	for _, kind := range []string{
		"between hands", "a go to roll", "a roll under the cup", "a roll showing, to keep", "a closed table",
		"a seat sitting out", "a barred member", "a full table", "a seat watching", "a seat that has turned",
	} {
		require.Positive(t, seen[kind], "the walks reached %s", kind)
	}
	t.Logf("points looked at: %v", map[string]int(seen))
}

// seatsWalker plays a seeded table with every verb, accepted or not, to reach
// every point a table can stand at between verbs.
type seatsWalker struct {
	t      *testing.T
	data   tableplay.SittingData
	roller *seeded
	seed   uint32
	n      uint32
}

func newSeatsWalker(t *testing.T, seed uint32) *seatsWalker {
	t.Helper()
	r := &seeded{state: seed * 2654435761}
	pick := func(n int) int { v, _ := r.RollN(ctx(), 1, n); return v[0] - 1 }
	settings := messHall()
	settings.Game.Rules = tablegame.Rules{Dice: 3 + pick(3), Sides: 6, KeepAtLeast: 1 + pick(2), FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: pick(2) == 0}
	settings.Stake = currency.Money{Copper: 5 + pick(10)}
	if pick(3) == 0 {
		settings.Seats = settings.Seats[:1]
	}
	if pick(4) != 0 {
		settings.Game.Cheats = []tableplay.Cheat{
			{Name: "Palm", Kind: "turn", UsesPerHand: pick(3)},
			{Name: "Switch", Kind: "turn", Skill: "stealth", UsesPerHand: pick(3)},
		}
		settings.Cheats = []string{"Palm"}
		if pick(3) == 0 {
			settings.Cheats = []string{"Palm", "Switch"}
		}
	}
	if pick(2) == 0 {
		settings.Game.RollBeatSeconds = 0
	}
	players := []string{"ana", "bo", "cy", "dee"}[:1+pick(4)]
	if pick(8) == 0 {
		players = []string{"ana", "bo", "cy", "dee", "p1", "p2", "p3", "p4"}[:8-len(settings.Seats)]
	}

	return &seatsWalker{t: t, data: newTable(t, settings, players...), roller: &seeded{state: seed}, seed: seed}
}

func (w *seatsWalker) pick(n int) int { v, _ := w.roller.RollN(ctx(), 1, n); return v[0] - 1 }

// move makes one move: usually a verb the table offers some member, sometimes
// any verb at all, and now and then a tool of the host (close, reopen, bar,
// unbar).
func (w *seatsWalker) move() {
	w.t.Helper()
	w.n++
	members := []string{"ana", "bo", "cy", "dee", "stranger"}
	member := members[w.pick(len(members))]
	switch w.pick(14) {
	case 0:
		if out, err := tableplay.Close(ctx(), &tableplay.CloseInput{Door: openDoor(), Data: w.data}); err == nil {
			w.data = out.Data
		}
		return
	case 1:
		if out, err := tableplay.Reopen(ctx(), &tableplay.CloseInput{Door: openDoor(), Data: w.data}); err == nil {
			w.data = out.Data
		}
		return
	case 2:
		if out, err := tableplay.Bar(ctx(), &tableplay.BarInput{Door: openDoor(), Data: w.data, Member: member}); err == nil {
			w.data = out.Data
		}
		return
	case 3:
		if out, err := tableplay.Unbar(ctx(), &tableplay.BarInput{Door: openDoor(), Data: w.data, Member: member}); err == nil {
			w.data = out.Data
		}
		return
	case 4, 5:
		verb := everyVerb[w.pick(len(everyVerb))]
		if next, _, err := tryVerb(w.t, w.data, member, verb, w.seed+w.n); err == nil {
			w.data = next
		}
		return
	}
	// the seat on the go, or anyone, makes a move the table offers it.
	if view, err := tableplay.ViewOf(w.data); err == nil && view.Hand != nil && view.Hand.Active != "" && w.pick(3) != 0 {
		member = view.Hand.Active
	}
	offered := sends(offeredOf(w.t, w.data, member))
	if len(offered) == 0 {
		return
	}
	verb := offered[w.pick(len(offered))]
	if verb == "leave" && w.pick(3) != 0 {
		return // keep the table populated
	}
	if next, _, err := tryVerb(w.t, w.data, member, verb, w.seed+w.n); err == nil {
		w.data = next
	}
}
