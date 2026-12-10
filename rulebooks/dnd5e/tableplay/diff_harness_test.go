// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE DIFFERENTIAL HARNESS (rpg-project#1637). The same file runs against the
// table as it was before a guard's roll waited (tag rulebooks/dnd5e/v0.283.9)
// and against this one: each plays N seeded hands of two players and two
// guards with cheats, watches, turns and keeps all drawn from seeded streams,
// saving and loading the sitting after every verb, and writes ONE LINE PER SEED:
// every draw in order (the dice, the checks, the tellings with their numbers),
// and what each hand ended with. The two sides' files must be byte equal. The
// side's own file says how a verb is made (sideDeal, sideKeep): the new side
// plays the table on at every cup's end and acts during no wait.

// drawLog is one seed's record.
type drawLog struct {
	Seed  int      `json:"seed"`
	Draws []string `json:"draws"`
	Hands []string `json:"hands"`
	// Steps is every step of every verb in order, with what it carries and who
	// it is told to, its View left out (a step's view differs by design: a guard's
	// cup is visible during his wait); Wallets is every verb's wallet changes.
	Steps []string `json:"steps"`
	// Views is, after every verb, the whole truth (ViewOf) and each seat's own view
	// with its offers (ViewFor) for every member, a guard and a stranger, as JSON; Doors
	// is every payment the Door was asked, in order, drained after each verb.
	Views   []string `json:"views"`
	Doors   []string `json:"doors"`
	Wallets []string `json:"wallets"`
	Wallet  string   `json:"wallet"`
}

// stream is the one seeded stream every die of a seed is drawn from.
type stream struct {
	state uint32
	log   *drawLog
}

func (s *stream) next(size int) int {
	s.state = s.state*1664525 + 1013904223
	return 1 + int(s.state>>16)%size
}

func (s *stream) RollN(_ context.Context, count, size int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = s.next(size)
	}
	s.log.Draws = append(s.log.Draws, fmt.Sprintf("roll %d d%d %v", count, size, out))
	return out, nil
}

// checker draws every skill roll from the same stream, so the order of rolls and
// checks is one sequence.
type streamChecker struct{ s *stream }

func (c streamChecker) RollSkill(_ context.Context, in *tableplay.SkillAsk) (*tableplay.Score, error) {
	total := c.s.next(20) + 2
	c.s.log.Draws = append(c.s.log.Draws, fmt.Sprintf("skill %s %s imposed=%d -> %d", in.Member, in.Skill, len(in.Imposed), total))
	raw, _ := json.Marshal(map[string]any{"total": total})
	return &tableplay.Score{Total: total, Roll: raw}, nil
}

func (c streamChecker) Worsen(_ context.Context, in *tableplay.WorsenAsk) (*tableplay.Score, error) {
	total := min(in.Score.Total, c.s.next(20)+2)
	c.s.log.Draws = append(c.s.log.Draws, fmt.Sprintf("worsen %d -> %d", in.Score.Total, total))
	raw, _ := json.Marshal(map[string]any{"total": total})
	return &tableplay.Score{Total: total, Roll: raw}, nil
}

func (c streamChecker) Passive(_ context.Context, member string) (int, error) {
	return 8 + len(member)%5, nil
}

// harnessTeller answers from its own seeded stream and records every telling.
type harnessTeller struct {
	rng *stream
	log *drawLog
}

func (h *harnessTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	nums, _ := json.Marshal(in.Numbers)
	h.log.Draws = append(h.log.Draws, fmt.Sprintf("tell %s %s about=%q asks=%v %s", in.Member, in.Moment, in.About, in.Asks, nums))
	if !in.Asks {
		return &tableplay.Told{}, nil
	}
	r := h.rng.next(100)
	answer := ""
	switch in.Moment {
	case tableplay.MomentDealt:
		if r <= 25 {
			answer = `{"watch":true}`
		}
	case tableplay.MomentRolled:
		switch {
		case r <= 35:
			answer = `{"make":{"Palm":{"pick":"highest","to":[3]}},"keep":{"best_scores":2}}`
		case r <= 50:
			answer = `{"keep":{"best":1}}`
		case r <= 65:
			answer = `{"keep":{"faces":[3]}}`
		}
	}
	if answer == "" {
		return &tableplay.Told{}, nil
	}
	return &tableplay.Told{Answer: json.RawMessage(answer)}, nil
}

// noteSteps writes down the steps and wallet changes of one verb, in order, with
// each step's audience, and the sitting's cup left out.
func (l *drawLog) noteSteps(steps []tableplay.Step, wallets []tableplay.WalletChange) {
	for _, st := range steps {
		told, recordOnly := st.Told, st.RecordOnly
		st.View = tableplay.View{}
		raw, _ := json.Marshal(st)
		l.Steps = append(l.Steps, fmt.Sprintf("%s told=%v record=%v", raw, told, recordOnly))
	}
	raw, _ := json.Marshal(wallets)
	l.Wallets = append(l.Wallets, string(raw))
}

// noteViews writes down what each audience would see of the sitting now.
func (l *drawLog) noteViews(t *testing.T, d tableplay.SittingData, door *testDoor) {
	t.Helper()
	whole, err := tableplay.ViewOf(d, allKinds)
	require.NoError(t, err)
	raw, _ := json.Marshal(whole)
	l.Views = append(l.Views, "of "+string(raw))
	for _, viewer := range []string{"guard-a", "guard-b", "ana", "bo", "stranger", ""} {
		v, err := tableplay.ViewFor(d, viewer, allKinds)
		require.NoError(t, err)
		raw, _ := json.Marshal(v)
		l.Views = append(l.Views, viewer+" "+string(raw))
	}
	l.Doors = append(l.Doors, door.asks()...)
	door.log = nil
}

// harnessSettings is the table the harness plays: Lady's Favor with the palm
// the dice settings define.
func harnessSettings() tableplay.Settings {
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn", UsesPerHand: 2}}
	settings.Cheats = []string{"Palm"}
	return settings
}

// runSeed plays hands of one seed and returns what it drew and ended with.
func runSeed(t *testing.T, seed, hands int) drawLog {
	t.Helper()
	return runSeedOn(t, seed, hands, harnessSettings())
}

// runSeedOn is runSeed on the table of the settings it is given.
func runSeedOn(t *testing.T, seed, hands int, settings tableplay.Settings) drawLog {
	t.Helper()
	return runSeedKeeping(t, seed, hands, settings, 1)
}

// runSeedKeeping is runSeedOn for a game that keeps at least minKeep dice: a keep
// that picked fewer is made up, in order, from the dice not yet picked (no draw is
// spent, so a game that keeps one die plays as it always did).
func runSeedKeeping(t *testing.T, seed, hands int, settings tableplay.Settings, minKeep int) drawLog {
	t.Helper()
	out := drawLog{Seed: seed}
	rolls := &stream{state: uint32(seed)*2654435761 + 1, log: &out}
	teller := &harnessTeller{rng: &stream{state: uint32(seed)*40503 + 7, log: &out}, log: &out}
	acts := &stream{state: uint32(seed)*69069 + 3, log: &out}
	checker := streamChecker{s: rolls}

	data := newTable(t, settings, "ana", "bo")
	door := doorFor(data, map[string]int{"ana": 400, "bo": 400})
	clock := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	wallet := map[string]int{}

	// every verb's data goes through JSON, as a host saves and loads it.
	reload := func(d tableplay.SittingData) tableplay.SittingData {
		raw, err := json.Marshal(d)
		require.NoError(t, err)
		var back tableplay.SittingData
		require.NoError(t, json.Unmarshal(raw, &back))
		out.noteViews(t, back, door)
		return back
	}
	apply := func(changes []tableplay.WalletChange) {
		for _, c := range changes {
			wallet[c.Member] += c.Delta
		}
		door.apply(changes)
	}
	seenHands := 0
	record := func(d tableplay.SittingData) {
		for seenHands < d.Hands {
			seenHands++
			res := d.Results[d.Hands-seenHands]
			raw, _ := json.Marshal(res)
			out.Hands = append(out.Hands, string(raw))
		}
	}

	for guard := 0; seenHands < hands && guard < 400; guard++ {
		clock = clock.Add(time.Minute)
		view, err := tableplay.ViewOf(data, allKinds)
		require.NoError(t, err)
		if view.Hand == nil {
			d, err := sideDeal(&tableplay.DealInput{
				Data: data, Member: "ana", Host: tableplay.HostOf(checker, door, nil), Roller: rolls, Teller: teller,
			}, clock)
			if err != nil {
				out.Draws = append(out.Draws, "deal refused: "+err.Error())
				break
			}
			out.noteSteps(d.Steps, d.Wallets)
			apply(d.Wallets)
			data = reload(d.Data)
			record(data)
			continue
		}
		who := view.Hand.Active
		if who == "" {
			t.Fatalf("seed %d: a hand is open with no active seat", seed)
		}
		wantsWatch := acts.next(100) <= 30
		offered, err := tableplay.ViewFor(data, who, allKinds)
		require.NoError(t, err)
		names := map[string]bool{}
		for _, m := range offered.Offered {
			names[m.Name] = true
		}
		if wantsWatch && names["watch"] {
			w, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: data, Member: who, Host: tableplay.HostOf(checker, door, nil)})
			require.NoError(t, err)
			out.noteSteps(w.Steps, w.Wallets)
			apply(w.Wallets)
			data = reload(w.Data)
		}
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: who, Roller: rolls, At: clock, Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		out.noteSteps(rolled.Steps, rolled.Wallets)
		data = reload(rolled.Data)
		if acts.next(100) <= 30 {
			offered, err = tableplay.ViewFor(data, who, allKinds)
			require.NoError(t, err)
			for _, m := range offered.Offered {
				if m.Sends == "turn" {
					tr, err := tableplay.Turn(ctx(), &tableplay.TurnInput{
						Data: data, Member: who, Move: "Palm", Index: 0, Face: acts.next(6), Host: tableplay.HostOf(checker, door, nil), Teller: teller,
					})
					require.NoError(t, err)
					out.noteSteps(tr.Steps, tr.Wallets)
					apply(tr.Wallets)
					data = reload(tr.Data)
				}
			}
		}
		shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: data, Member: who, At: clock.Add(3 * time.Second), Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		out.noteSteps(shown.Steps, shown.Wallets)
		data = reload(shown.Data)
		after, err := tableplay.ViewOf(data, allKinds)
		require.NoError(t, err)
		var showing []int
		for _, s := range after.Hand.Seats {
			if s.Member == who {
				showing = s.Rolled
			}
		}
		picks := []int{acts.next(len(showing)) - 1}
		for i := range showing {
			if i != picks[0] && acts.next(100) <= 30 {
				picks = append(picks, i)
			}
		}
		for i := 0; len(picks) < minKeep && i < len(showing); i++ {
			if !slices.Contains(picks, i) {
				picks = append(picks, i)
			}
		}
		kept, err := sideKeep(&tableplay.KeepInput{
			Data: data, Member: who, Picks: picks, Roller: rolls, Teller: teller, Host: tableplay.HostOf(checker, door, nil),
		}, clock.Add(4*time.Second))
		require.NoError(t, err)
		out.noteSteps(kept.Steps, kept.Wallets)
		apply(kept.Wallets)
		data = reload(kept.Data)
		record(data)
	}
	raw, _ := json.Marshal(wallet)
	out.Wallet = string(raw)
	return out
}

// runLastLeaves plays the case the table once stuck on: ONE player is dealt in
// against the guards and leaves at once, so the hand settles inside the leave
// (at the tag the guards had finished in the deal and the leave settled it; now
// the leave plays them through, nobody being seated to nudge). The two sides'
// steps fall in different verbs here by design, so it compares the draws, the
// hand's result and the wallets, not the steps.
func runLastLeaves(t *testing.T, seed int) drawLog {
	t.Helper()
	out := drawLog{Seed: -seed}
	rolls := &stream{state: uint32(seed)*2654435761 + 9, log: &out}
	teller := &harnessTeller{rng: &stream{state: uint32(seed)*40503 + 11, log: &out}, log: &out}
	checker := streamChecker{s: rolls}
	settings := messHall()
	settings.Game.RollBeatSeconds = 3
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn", UsesPerHand: 2}}
	settings.Cheats = []string{"Palm"}
	data := newTable(t, settings, "ana")
	door := doorFor(data, map[string]int{"ana": 400})
	wallet := map[string]int{}
	dealt, err := sideDeal(&tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(checker, door, nil), Roller: rolls, Teller: teller}, time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	for _, c := range dealt.Wallets {
		wallet[c.Member] += c.Delta
	}
	door.apply(dealt.Wallets)
	left, err := sideLeave(&tableplay.LeaveInput{Data: dealt.Data, Member: "ana", Host: tableplay.HostOf(checker, door, nil), Roller: rolls, Teller: teller}, time.Date(2026, 12, 8, 9, 0, 1, 0, time.UTC))
	require.NoError(t, err)
	for _, c := range left.Wallets {
		wallet[c.Member] += c.Delta
	}
	view, err := tableplay.ViewOf(left.Data, allKinds)
	require.NoError(t, err)
	require.Nil(t, view.Hand, "the hand is settled, not left open")
	for i := 0; i < left.Data.Hands; i++ {
		raw, _ := json.Marshal(left.Data.Results[i])
		out.Hands = append(out.Hands, string(raw))
	}
	raw, _ := json.Marshal(wallet)
	out.Wallet = string(raw)
	return out
}

// TestDifferentialDump writes one line per seed to $HARNESS_OUT, for
// comparing the two sides. It does nothing unless HARNESS_OUT is set.
func TestDifferentialDump(t *testing.T) {
	path := os.Getenv("HARNESS_OUT")
	if path == "" {
		t.Skip("HARNESS_OUT is not set")
	}
	seeds := 500
	if n, err := strconv.Atoi(os.Getenv("HARNESS_SEEDS")); err == nil {
		seeds = n
	}
	f, err := os.Create(path)
	require.NoError(t, err)
	defer func() { require.NoError(t, f.Close()) }()
	for seed := 1; seed <= seeds; seed++ {
		for _, log := range []drawLog{runSeed(t, seed, 3), runLastLeaves(t, seed)} {
			line, err := json.Marshal(log)
			require.NoError(t, err)
			_, err = f.Write(append(line, '\n'))
			require.NoError(t, err)
		}
	}
}
