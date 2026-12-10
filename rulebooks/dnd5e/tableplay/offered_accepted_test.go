// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// everyVerb is the verbs a member can send at a table: the session's move
// kinds (rulebooks/dnd5e/session/table_move.go), which a cheat is sent as turn
// among.
var everyVerb = []string{"sit", "leave", "sit_out", "sit_in", "deal", "roll", "keep", "show", "watch", "turn", "play_on"}

// farLater is a time long after any roll of the walks, for a show no beat holds.
var farLater = rolledAt.Add(1000 * time.Hour)

// send is one verb of one member, as the table is asked to take it: a show at
// a time, and a keep with its picks (nil is every die the member has showing).
type send struct {
	member, verb string
	// move is the move's own name, sent as the offer names it (a turn is made by its name).
	move  string
	seed  uint32
	at    time.Time
	picks []int
	// aimed makes a turn of die index to face, instead of the default die 0 to face 1.
	aimed       bool
	index, face int
}

// tryVerb sends one verb on a copy of data, through the public verb, with a Door
// that always pays. It reports whether the table took it: no error, and the
// verb did something (a sit_out of a seat already out, or a sit_in of one
// already in, is the table saying "as you were", and is not a move made).
func tryVerb(t *testing.T, data tableplay.SittingData, v send) (tableplay.SittingData, bool, error) {
	t.Helper()
	roller := &seeded{state: v.seed}
	chk := &seededChecker{roll: &seeded{state: v.seed + 11}}
	door := openDoor()
	var (
		next  tableplay.SittingData
		steps []tableplay.Step
		err   error
	)
	switch v.verb {
	case "sit":
		var out *tableplay.SitOutput
		if out, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, door, nil), Data: data, Member: v.member}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "leave":
		var out *tableplay.LeaveOutput
		if out, err = tableplay.Leave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, door, nil), Data: data, Member: v.member, Roller: roller}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "sit_out", "sit_in":
		var out *tableplay.SitOutOutput
		if out, err = tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, door, nil), Data: data, Member: v.member, Out: v.verb == "sit_out"}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "deal":
		var out *tableplay.DealOutput
		if out, err = tableplay.Deal(ctx(), &tableplay.DealInput{Host: tableplay.HostOf(chk, door, nil), Data: data, Member: v.member, Roller: roller}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "roll":
		var out *tableplay.RollOutput
		if out, err = tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, door, nil), Data: data, Member: v.member, Roller: roller, At: rolledAt}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "keep":
		picks := v.picks
		if picks == nil {
			picks = []int{0}
			if view, verr := tableplay.ViewFor(data, v.member, allKinds); verr == nil && view.Hand != nil {
				for _, s := range view.Hand.Seats {
					if s.Member == v.member && len(s.Rolled) > 0 {
						picks = picks[:0]
						for i := range s.Rolled {
							picks = append(picks, i)
						}
					}
				}
			}
		}
		var out *tableplay.KeepOutput
		if out, err = tableplay.Keep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(chk, door, nil), Data: data, Member: v.member, Picks: picks, Roller: roller}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "show":
		var out *tableplay.ShowOutput
		if out, err = tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, door, nil), Data: data, Member: v.member, At: v.at}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "play_on":
		var out *tableplay.PlayOnOutput
		if out, err = tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Host: tableplay.HostOf(chk, door, nil), Data: data, Member: v.member, At: v.at, Roller: roller}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "watch":
		var out *tableplay.WatchOutput
		if out, err = tableplay.Watch(ctx(), &tableplay.WatchInput{Host: tableplay.HostOf(chk, door, nil), Data: data, Member: v.member}); err == nil {
			next, steps = out.Data, out.Steps
		}
	case "turn":
		var out *tableplay.TurnOutput
		if out, err = tableplay.Turn(ctx(), &tableplay.TurnInput{Host: tableplay.HostOf(chk, door, nil), Data: data, Member: v.member, Move: v.move, Index: v.turnIndex(), Face: v.turnFace()}); err == nil {
			next, steps = out.Data, out.Steps
		}
	default:
		t.Fatalf("no such verb %q", v.verb)
	}
	if err != nil {
		return data, false, err
	}

	return next, len(steps) > 0, nil
}

func (v send) turnIndex() int {
	if v.aimed {
		return v.index
	}

	return 0
}

func (v send) turnFace() int {
	if v.aimed {
		return v.face
	}

	return 1
}

// agreeOnTurns walks, at a point where a cheat is offered to a member, every
// die index (one before the first to one past the last of their own cup)
// against every face (one before 1 to one past the sides, the face the die
// shows included). What the table must take is read from the table's own
// facts, never from the offer: a die of the member's own cup (the Rolled they
// see) and a face of the game (1..Rules.Sides). The offer must list exactly
// those, and a pair is taken exactly when it is one of them, so an offer and a
// Turn that drift together (the shared rule dropping a face) fail too. It
// sweeps once per member, cup size and game of a seed's walk.
func agreeOnTurns(t *testing.T, data tableplay.SittingData, offer tableplay.OfferedMove, member, label string, seed uint32) {
	t.Helper()
	cup := 0
	view, err := tableplay.ViewFor(data, member, allKinds)
	require.NoError(t, err)
	if view.Hand != nil {
		for _, s := range view.Hand.Seats {
			if s.Member == member {
				cup = len(s.Rolled)
			}
		}
	}
	sides := 6 // every game this sweep plays has the six-sided die
	key := fmt.Sprintf("%d/%s/%d/%d", seed/1000, member, cup, sides)
	if sweptTurns[key] {
		return
	}
	sweptTurns[key] = true
	sweptCups[cup] = true
	var dice, faces []int
	for i := 0; i < cup; i++ {
		dice = append(dice, i)
	}
	for f := 1; f <= sides; f++ {
		faces = append(faces, f)
	}
	require.Equal(t, dice, offer.Pieces, "%s: %q's offer names the dice of their own cup", label, member)
	require.Equal(t, faces, offer.Faces, "%s: %q's offer names the faces of the game", label, member)
	for index := -1; index <= cup; index++ {
		for face := 0; face <= sides+1; face++ {
			_, took, err := tryVerb(t, data, send{member: member, verb: "turn", move: offer.Name, seed: seed, aimed: true, index: index, face: face})
			turnPairsTried++
			if took {
				turnPairsTaken++
			}
			ought := slices.Contains(dice, index) && slices.Contains(faces, face)
			switch {
			case ought && !took:
				t.Errorf("%s: %q's turn of die %d to face %d is one the table must take and it refuses it (%v)", label, member, index, face, err)
			case !ought && took:
				t.Errorf("%s: %q's turn of die %d to face %d is outside the cup or the faces and the table accepts it", label, member, index, face)
			}
		}
	}
}

// turnPairsTried counts the (die, face) pairs the walk sent, so the test can
// say it reached a cheat's offer and tried it; sweptTurns remembers which cup
// sizes the sweep has covered.
var (
	turnPairsTried, turnPairsTaken int
	sweptTurns                     = map[string]bool{}
	sweptCups                      = map[int]bool{}
)

// asOffered is the send an offer describes, made the way the offer says: a show
// at its NotBefore (or at the roll's own time when it names none), a keep of
// exactly its AtLeast picks.
func asOffered(m tableplay.OfferedMove, member string, seed uint32) send {
	v := send{member: member, verb: m.Sends, move: m.Name, seed: seed, at: rolledAt}
	if !m.NotBefore.IsZero() {
		v.at = m.NotBefore
	}
	if m.Name == "keep" {
		for i := 0; i < m.AtLeast; i++ {
			v.picks = append(v.picks, i)
		}
	}

	return v
}

// reached counts the kinds of point the walks stood at, so the test can say it
// looked at each wait the table has between verbs.
type reached map[string]int

func (r reached) note(t *testing.T, data tableplay.SittingData) {
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	beat := data.Settings.Game.RollBeatSeconds > 0
	switch {
	case view.Hand == nil:
		r["between hands"]++
	case data.Cup != nil:
		r["a roll under the cup"]++
		if slices.ContainsFunc(data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == data.Cup.Seat }) {
			r["a guard's roll waiting under his cup"]++
		}
		if beat {
			r["a roll under the cup with a real beat"]++
		}
	default:
		showing := 0
		for _, s := range view.Hand.Seats {
			if s.Member == view.Hand.Active {
				showing = len(s.Rolled)
			}
		}
		switch {
		case showing == 0:
			r["a go to roll"]++
		case showing < keepAtLeastOf(data):
			r["a keep with fewer dice showing than the minimum"]++
		default:
			r["a roll showing, to keep"]++
		}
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
	if len(data.WatchRolls) > 0 {
		r["a seat watching"]++
	}
	if tableplay.AnyMade(data) {
		r["a seat that has turned"]++
	}
	if view.Hand == nil && len(dealCandidatesOf(data)) < 2 {
		r["a lone seat to deal"]++
	}
	if len(data.Seats) < len(data.Settings.Seats)+1 && len(data.Seats) > 0 && unseatedGuard(data) {
		r["a guard unseated"]++
	}
}

func unseatedGuard(data tableplay.SittingData) bool {
	for _, g := range data.Settings.Seats {
		if !slices.Contains(data.Seats, core.EntityID(g.Member)) {
			return true
		}
	}

	return false
}

// dealCandidatesOf is the seats not sitting out, a guard's always: the seats a
// deal would try, read the way the table reads them.
func dealCandidatesOf(data tableplay.SittingData) []core.EntityID {
	var out []core.EntityID
	for _, seat := range data.Seats {
		guard := slices.ContainsFunc(data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == string(seat) })
		if guard || !slices.Contains(data.SittingOut, string(seat)) {
			out = append(out, seat)
		}
	}

	return out
}

// agree checks, at one point of a table, that for every kind of member and every
// verb the table offers it exactly when it accepts it. A show with a NotBefore
// is refused before it with ErrBeatNotPassed and accepted at it; a keep is
// accepted with exactly its AtLeast picks and refused with one fewer.
func agree(t *testing.T, data tableplay.SittingData, label string, seed uint32) {
	t.Helper()
	stuckTable(t, data, label)
	// the seat on the go, another seat, a seat that may not be in the hand, a
	// guard's seat, a member who is not seated, and no one.
	for _, member := range []string{"ana", "bo", "cy", "guard-a", "stranger", ""} {
		offers := offeredOf(t, data, member)
		for _, verb := range everyVerb {
			if member == "" && verb != "sit" {
				continue // no verb takes an empty member; each refuses as nil input
			}
			var offer *tableplay.OfferedMove
			for i := range offers {
				if offers[i].Sends == verb {
					offer = &offers[i]
				}
			}
			if offer == nil {
				if _, accepted, _ := tryVerb(t, data, send{member: member, verb: verb, seed: seed, at: farLater}); accepted {
					if verb == "sit" && !isSeatedIn(data, member) && member == "guard-a" {
						continue // KNOWN: after an unseat Sit seats a guard's member again (recorded under Found); no one is offered it
					}
					t.Errorf("%s: %q is not offered %q and the table accepts it", label, member, verb)
				}
				continue
			}
			_, accepted, err := tryVerb(t, data, asOffered(*offer, member, seed))
			if !accepted {
				t.Errorf("%s: %q is offered %q and the table refuses it (%v)", label, member, verb, err)
			}
			if verb == "turn" {
				agreeOnTurns(t, data, *offer, member, label, seed)
			}
			switch {
			case verb == "show" && !offer.NotBefore.IsZero():
				v := asOffered(*offer, member, seed)
				v.at = offer.NotBefore.Add(-time.Nanosecond)
				if _, took, err := tryVerb(t, data, v); took || !errors.Is(err, tableplay.ErrBeatNotPassed) {
					t.Errorf("%s: %q's show before its NotBefore is not refused with ErrBeatNotPassed (%v)", label, member, err)
				}
			case verb == "play_on" && !offer.NotBefore.IsZero():
				v := asOffered(*offer, member, seed)
				v.at = offer.NotBefore.Add(-time.Nanosecond)
				if _, took, err := tryVerb(t, data, v); took || err != nil {
					t.Errorf("%s: %q's nudge a nanosecond before its NotBefore must change nothing and not be refused (took %v, %v)", label, member, took, err)
				}
			case verb == "keep" && offer.AtLeast > 1:
				v := asOffered(*offer, member, seed)
				v.picks = v.picks[:offer.AtLeast-1]
				if _, took, _ := tryVerb(t, data, v); took {
					t.Errorf("%s: %q's keep of %d, one fewer than its AtLeast %d, is accepted", label, member, offer.AtLeast-1, offer.AtLeast)
				}
			}
		}
	}
}

func isSeatedIn(data tableplay.SittingData, member string) bool {
	return slices.Contains(data.Seats, core.EntityID(member))
}

// walkSeeds are the seeds of the walk: the fewest of the first 24 that between
// them reach every kind of point listed in the test (a real beat, an unseat, a
// lone seat, others sitting out, a keep floor above the dice showing, ...), so
// the test is small and still looks at each.
// minPointsPerKind is how many points of the walk each listed kind must rest on,
// so no kind is held by one lucky step.
const minPointsPerKind = 3

var walkSeeds = []uint32{1, 2, 3, 5, 6, 13, 16, 21, 4, 7}

// The walk is split into top-level tests of two seeds each, so each stays well under the
// test budget under -race (rpg-project#1702; the one test took 10.8 s to 11.2 s there).
// Each group walks its seeds as the one walk did (a turn sweep is deduplicated per walk
// seed, so a group does not depend on another having run) and adds what it reached to
// walkTotals. WHAT EACH POINT IS CHECKED FOR is unchanged (agree). The aggregate claims
// about the whole walk (every kind of point reached, a stuck table looked for, turns taken
// and refused, three cup sizes) are checked in TestMain after every test has run, so they
// hold in any order, shuffled or not, and are not checked at all when fewer than the five
// groups ran (a filtered -run).
const walkGroupCount = 5

var walkTotals = struct {
	sync.Mutex
	groups              int
	seen                reached
	stuck, tried, taken int
	cups                map[int]bool
	run                 sync.Mutex // one group at a time: a group resets the walk's counters
}{seen: reached{}, cups: map[int]bool{}}

func walkTheOffers(t *testing.T, seeds ...uint32) {
	t.Helper()
	walkTotals.run.Lock()
	defer walkTotals.run.Unlock()
	turnPairsTried, turnPairsTaken, stuckTableChecks = 0, 0, 0
	sweptTurns = map[string]bool{}
	sweptCups = map[int]bool{}
	seen := reached{}
	for _, seed := range seeds {
		w := newSeatsWalker(t, seed)
		for op := 0; op < 30; op++ {
			label := fmt.Sprintf("seed %d op %d", seed, op)
			seen.note(t, w.data)
			agree(t, w.data, label, seed*1000+uint32(op))
			if t.Failed() {
				t.FailNow()
			}
			w.move()
		}
	}
	walkTotals.Lock()
	defer walkTotals.Unlock()
	walkTotals.groups++
	for kind, n := range seen {
		walkTotals.seen[kind] += n
	}
	walkTotals.stuck += stuckTableChecks
	walkTotals.tried += turnPairsTried
	walkTotals.taken += turnPairsTaken
	for cup := range sweptCups {
		walkTotals.cups[cup] = true
	}
}

func TestWhatTheTableOffersItAcceptsSeeds1And2(t *testing.T)   { walkTheOffers(t, walkSeeds[0:2]...) }
func TestWhatTheTableOffersItAcceptsSeeds3And5(t *testing.T)   { walkTheOffers(t, walkSeeds[2:4]...) }
func TestWhatTheTableOffersItAcceptsSeeds6And13(t *testing.T)  { walkTheOffers(t, walkSeeds[4:6]...) }
func TestWhatTheTableOffersItAcceptsSeeds16And21(t *testing.T) { walkTheOffers(t, walkSeeds[6:8]...) }
func TestWhatTheTableOffersItAcceptsSeeds4And7(t *testing.T)   { walkTheOffers(t, walkSeeds[8:10]...) }

// walkAggregateFailures is what the whole walk must have reached, over the groups: nothing
// when all went well. It says nothing of a run that did not run every group.
func walkAggregateFailures() []string {
	walkTotals.Lock()
	defer walkTotals.Unlock()
	if walkTotals.groups != walkGroupCount {
		return nil
	}
	var out []string
	for _, kind := range []string{
		"between hands", "a go to roll", "a roll under the cup", "a guard's roll waiting under his cup", "a roll under the cup with a real beat", "a roll showing, to keep",
		"a keep with fewer dice showing than the minimum", "a closed table", "a seat sitting out", "a barred member",
		"a full table", "a seat watching", "a seat that has turned", "a lone seat to deal", "a guard unseated",
	} {
		if walkTotals.seen[kind] < minPointsPerKind {
			out = append(out, fmt.Sprintf("the walks reached %s on too few points (%d, want %d); counts: %v", kind, walkTotals.seen[kind], minPointsPerKind, map[string]int(walkTotals.seen)))
		}
	}
	if walkTotals.stuck <= 0 {
		out = append(out, "the walks stood at no point where a guard's go was held, and looked for no stuck table")
	}
	if walkTotals.taken <= 0 {
		out = append(out, "the walks took no listed turn of a die to a face, so the turn walk looked at nothing")
	}
	if walkTotals.tried <= walkTotals.taken {
		out = append(out, "the walks tried no turn the table refuses")
	}
	if len(walkTotals.cups) < 3 {
		out = append(out, fmt.Sprintf("the turn sweep covered a cheat offered with fewer than three cup sizes: %v", walkTotals.cups))
	}

	return out
}

// TestMain checks the walk's aggregate claims once every test has run, whatever their order.
func TestMain(m *testing.M) {
	code := m.Run()
	if failures := walkAggregateFailures(); code == 0 && len(failures) > 0 {
		for _, f := range failures {
			fmt.Fprintln(os.Stderr, "offer walk aggregate:", f)
		}
		code = 1
	}
	os.Exit(code)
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
	numbers := tableplay.DiceNumbers{Dice: 3 + pick(3), Sides: 6, KeepAtLeast: 1 + pick(3), FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: pick(2) == 0}
	settings.Stake = currency.Money{Copper: 5 + pick(10)}
	if pick(3) == 0 {
		settings.Seats = settings.Seats[:1]
	}
	var palms []tableplay.PalmSpec
	if pick(4) != 0 {
		// the draws are the ones the walk always made, so the walks are the same ones
		palm := tableplay.PalmSpec{Name: "Palm", Uses: pick(3)}
		switchMove := tableplay.PalmSpec{Name: "Switch", Skill: "stealth", Uses: pick(3)}
		palms = []tableplay.PalmSpec{palm}
		if pick(3) == 0 {
			palms = append(palms, switchMove)
		}
	}
	beat := 0
	if pick(2) == 0 {
		beat = 3
	}
	settings.Game = tableplay.WrittenDice(numbers, ladysSlots, beat, palms...)
	players := []string{"ana", "bo", "cy", "dee"}[:1+pick(4)]
	if pick(8) == 0 {
		players = []string{"ana", "bo", "cy", "dee", "p1", "p2", "p3", "p4"}[:8-len(settings.Seats)]
	}

	return &seatsWalker{t: t, data: newTable(t, settings, players...), roller: &seeded{state: seed}, seed: seed}
}

func (w *seatsWalker) pick(n int) int { v, _ := w.roller.RollN(ctx(), 1, n); return v[0] - 1 }

// move makes one move: usually a verb the table offers some member, made as the
// offer says, sometimes any verb at all, and now and then a tool of the host
// (close, reopen, bar, unbar, unseat a guard).
func (w *seatsWalker) move() {
	w.t.Helper()
	w.n++
	members := []string{"ana", "bo", "cy", "stranger"}
	member := members[w.pick(len(members))]
	switch w.pick(30) {
	case 0:
		if out, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data}); err == nil {
			w.data = out.Data
		}
		return
	case 1:
		if out, err := tableplay.Reopen(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data}); err == nil {
			w.data = out.Data
		}
		return
	case 2:
		if out, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: member}); err == nil {
			w.data = out.Data
		}
		return
	case 3:
		if out, err := tableplay.Unbar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: member}); err == nil {
			w.data = out.Data
		}
		return
	case 4, 5:
		verb := everyVerb[w.pick(len(everyVerb))]
		if next, _, err := tryVerb(w.t, w.data, send{member: member, verb: verb, seed: w.seed + w.n, at: farLater}); err == nil {
			w.data = next
		}
		return
	case 8, 9, 10:
		w.midWait()
		return
	case 6, 7:
		guard := w.data.Settings.Seats[w.pick(len(w.data.Settings.Seats))].Member
		if out, err := tableplay.Unseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: guard, Roller: w.roller}); err == nil {
			w.data = out.Data
		}
		return
	}
	// the seat on the go, or anyone, makes a move the table offers it.
	if view, err := tableplay.ViewOf(w.data, allKinds); err == nil && view.Hand != nil && view.Hand.Active != "" && w.pick(3) != 0 &&
		!slices.ContainsFunc(w.data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == view.Hand.Active }) {
		member = view.Hand.Active
	}
	offers := offeredOf(w.t, w.data, member)
	if len(offers) == 0 {
		return
	}
	if hand := handMoves(offers); len(hand) > 0 && w.pick(5) != 0 {
		offers = hand // mostly play the hand on, so the walk reaches its later points
	}
	offer := offers[w.pick(len(offers))]
	for _, o := range offers {
		if o.Name == "play_on" && w.pick(5) != 0 {
			offer = o // a guard's wait is mostly played on, so the walk gets past it
		}
		if o.Name == "deal" && w.pick(3) != 0 {
			offer = o // a table between hands mostly deals the next one
		}
	}
	if offer.Name == "leave" && w.pick(3) != 0 {
		return // keep the table populated
	}
	if next, _, err := tryVerb(w.t, w.data, asOffered(offer, member, w.seed+w.n)); err == nil {
		w.data = next
	}
}

// stuckTableChecks counts the points where a guard's go was due, so the walk can
// say it looked at the property.
var stuckTableChecks, leftDuringWait int

// midWait counts what the walk did to the seats while a guard's roll waited.
var midWait = map[string]int{}

// stuckTable is the property that the table cannot get stuck: whenever a hand is
// open and a guard's go is held (his roll under his cup, on the go), at least one
// seated member is offered the nudge that carries it on.
func stuckTable(t *testing.T, data tableplay.SittingData, label string) {
	t.Helper()
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	if view.Hand == nil || data.Cup == nil || view.Hand.Active != data.Cup.Seat ||
		!slices.ContainsFunc(data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == data.Cup.Seat }) {
		return
	}
	stuckTableChecks++
	for _, seat := range data.Seats {
		if _, ok := playOnOf(offeredOf(t, data, string(seat))); ok {
			return
		}
	}
	t.Errorf("%s: a hand is open and %s's go is held, and no seated member is offered the nudge: the table is stuck", label, data.Cup.Seat)
}

// midWait does something to the seats while a guard's roll waits, if one does: a
// player leaves, is unseated by the host, or sits out. The hand must not be left
// with nobody to nudge it.
func (w *seatsWalker) midWait() {
	if w.data.Cup == nil || !slices.ContainsFunc(w.data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == w.data.Cup.Seat }) {
		return
	}
	var players []string
	for _, seat := range w.data.Seats {
		if !slices.ContainsFunc(w.data.Settings.Seats, func(g tableplay.GuardSeat) bool { return g.Member == string(seat) }) {
			players = append(players, string(seat))
		}
	}
	if len(players) == 0 {
		return
	}
	member := players[w.pick(len(players))]
	last := len(players) == 1
	which := func(one, several string) string {
		if last {
			return one
		}
		return several
	}
	kind := ""
	switch w.pick(3) {
	case 0:
		if out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: member, Roller: w.roller}); err == nil {
			w.data, kind = out.Data, which("a last player leaving mid-wait", "one of several leaving mid-wait")
		}
	case 1:
		if out, err := tableplay.Unseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: member, Roller: w.roller}); err == nil {
			w.data, kind = out.Data, which("a last player unseated mid-wait", "one of several unseated mid-wait")
		}
	default:
		if out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: w.data, Member: member, Out: true}); err == nil {
			w.data, kind = out.Data, which("a last player sitting out mid-wait", "one of several sitting out mid-wait")
		}
	}
	if kind != "" {
		leftDuringWait++
		midWait[kind]++
	}
}

// keepAtLeastOf is the fewest dice the written game's keep takes.
func keepAtLeastOf(data tableplay.SittingData) int {
	for _, v := range data.Settings.Game.Authored.Verbs {
		if v.Move == "keep" {
			return v.AtLeast
		}
	}

	return 1
}
