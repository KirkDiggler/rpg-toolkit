// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// WaitKind names what a game waits on. Every wait is ended only by the verb
// named beside it (R27): the game offers no way to skip a step.
type WaitKind string

// The closed list of waits.
const (
	// WaitPay is an open step: Players still to pay Key into Into. Ended by Paid
	// for each player, or Fold for one who cannot pay.
	WaitPay WaitKind = "pay"
	// WaitSetUp is a setup step: the caller carries out Keys. Ended by SetUp.
	WaitSetUp WaitKind = "set_up"
	// WaitMoves is a turns or round step: Players still to have their go, in
	// hand order. Ended by Apply, then Advance.
	WaitMoves WaitKind = "moves"
	// WaitAsk is an open ask the rulebook answers. Ended by Answer, or by
	// Fold of the player asked.
	WaitAsk WaitKind = "ask"
	// WaitCounts is Player having made a move: the caller reports the counts
	// after carrying it out. Ended by Advance.
	WaitCounts WaitKind = "counts"
	// WaitSettle is a settle step: the caller hands in each player's total.
	// Ended by Settle.
	WaitSettle WaitKind = "settle"
	// WaitHand is the hand over: NextHand starts the next.
	WaitHand WaitKind = "hand"
)

// Wait is what the game waits on, a value the caller carries out. At is the
// position: the step's index from the top, one per nesting level inside a
// repeat.
type Wait struct {
	Kind    WaitKind
	At      []int
	Key     string          // WaitPay: the step's Cost
	Keys    []string        // WaitSetUp: the step's Do
	Into    string          // WaitPay: the score a payment lands in
	Players []core.EntityID // WaitPay, WaitMoves: still to act; WaitSettle: who is in
	Player  core.EntityID   // WaitCounts: whose counts
	Ask     *Ask            // WaitAsk
}

// Next returns what the game waits on. It is derived from the position and
// never saved. It returns a nil error.
func (g *Game) Next() (Wait, error) {
	return g.wait(), nil
}

func (g *Game) wait() Wait {
	at := slices.Clone(g.at)
	switch {
	case g.ask != nil:
		a := g.ask.clone()
		return Wait{Kind: WaitAsk, At: at, Ask: &a}
	case g.reporting != "":
		return Wait{Kind: WaitCounts, At: at, Player: g.reporting}
	case len(g.at) == 0:
		return Wait{Kind: WaitHand}
	}
	s := g.step()
	switch s.Word {
	case StepOpen:
		return Wait{Kind: WaitPay, At: at, Key: s.Cost, Into: s.Into, Players: g.pending()}
	case StepSetup:
		return Wait{Kind: WaitSetUp, At: at, Keys: slices.Clone(s.Do)}
	case StepTurns, StepRound:
		return Wait{Kind: WaitMoves, At: at, Players: g.pending()}
	default: // StepSettle
		return Wait{Kind: WaitSettle, At: at, Players: g.left()}
	}
}

// pending lists the players still in who have not ended their go or paid.
func (g *Game) pending() []core.EntityID {
	var out []core.EntityID
	for _, p := range g.left() {
		if !slices.Contains(g.over, p) {
			out = append(out, p)
		}
	}
	return out
}

func (g *Game) stepAt(path []int) Step {
	steps := g.def.Steps
	var s Step
	for _, i := range path {
		s = steps[i]
		steps = s.Steps
	}
	return s
}

// step is the step the game is in; only valid while the hand is not over.
func (g *Game) step() Step { return g.stepAt(g.at) }

// mustWaitOn returns an error wrapping ErrNotNow, naming both waits, unless the
// game waits on kind. An open ask also wraps ErrWaiting.
func (g *Game) mustWaitOn(verb string, kind WaitKind) error {
	w := g.wait()
	if w.Kind == kind {
		return nil
	}
	msg := fmt.Sprintf("%s needs the game waiting on %s, and it waits on %s", verb, kind, w.Kind)
	if w.Kind == WaitAsk {
		return fmt.Errorf("%w: %w: %s %q", ErrNotNow, ErrWaiting, msg, w.Ask.Key)
	}
	return fmt.Errorf("%w: %s", ErrNotNow, msg)
}

// enter starts the step at g.at, entering a repeat's first inner step as well.
func (g *Game) enter(ms *[]Milestone) {
	s := g.step()
	*ms = append(*ms, Milestone{Kind: StepStarted, At: slices.Clone(g.at), Word: s.Word})
	g.over = nil
	if s.Word == StepRepeat {
		// a pass that begins in this verb and ends in it waited on no one.
		if g.reent == nil {
			g.reent = map[string]int{}
		}
		g.reent[fmt.Sprint(g.at)] = 1
		g.at = append(g.at, 0)
		g.enter(ms)
	}
}

// leave ends the step the game is in and moves on: to its next sibling, back
// to the first inner step of a repeat whose Until does not hold, or out of the
// last step, which ends the hand's steps (WaitHand). Each time a repeat's steps
// begin again its Raise scores are raised (ScoreChanged); the first pass is not.
func (g *Game) leave(counts map[string]int, ms *[]Milestone) {
	for {
		*ms = append(*ms, Milestone{Kind: StepEnded, At: slices.Clone(g.at), Word: g.step().Word})
		last := len(g.at) - 1
		siblings := g.def.Steps
		if last > 0 {
			siblings = g.stepAt(g.at[:last]).Steps
		}
		if g.at[last]+1 < len(siblings) {
			g.at[last]++
			g.enter(ms)
			return
		}
		g.over = nil
		if last == 0 {
			g.at = nil
			*ms = append(*ms, Milestone{Kind: StepsEnded, Amount: g.hand})
			return
		}
		g.at = g.at[:last]
		if g.untilHolds(g.step().Until, counts) {
			continue // the repeat itself ends
		}
		key := fmt.Sprint(g.at)
		if g.reent == nil {
			g.reent = map[string]int{}
		}
		g.reent[key]++
		if g.reent[key] > 1 {
			// a whole pass ended without waiting on anyone, and nothing a caller
			// can do changes what the next pass will find.
			*ms = append(*ms, Milestone{Kind: RepeatCouldNotGoOn, At: slices.Clone(g.at), Word: StepRepeat})
			g.endSteps(ms)
			*ms = append(*ms, Milestone{Kind: StepsEnded, Amount: g.hand})
			return
		}
		for _, r := range g.step().Raise {
			g.shared[r.Score] += r.Amount
			*ms = append(*ms, Milestone{Kind: ScoreChanged, Score: r.Score, Amount: r.Amount})
		}
		g.at = append(g.at, 0)
		g.enter(ms)
		return
	}
}

// endSteps ends every step in progress, innermost first, drops any wait and
// leaves the game at the hand wait.
func (g *Game) endSteps(ms *[]Milestone) {
	for n := len(g.at); n > 0; n-- {
		*ms = append(*ms, Milestone{Kind: StepEnded, At: slices.Clone(g.at[:n]), Word: g.stepAt(g.at[:n]).Word})
	}
	g.at, g.over, g.ask = nil, nil, nil
	g.reporting, g.reportMove = "", ""
}

// progress ends every step that is over by itself: a payment step when all
// still in have paid; a turns or round step when all still in have ended their
// go, or its Until holds. It waits while an ask or counts are due. Counts are
// those of the call that caused it, and may be nil. They apply only to the step
// that was running when the verb was called: once a step has ended in this verb,
// every later end test is read with no counts (a count test then does not hold;
// players-left and a reaches on a shared score still read normally).
//
// When nobody is still in the hand is over at once, from any step; and a repeat
// that ends a whole pass without waiting while its Until does not hold cannot
// go on, so the hand is over too, with RepeatCouldNotGoOn. The runner therefore
// always hands back a wait.
func (g *Game) progress(counts map[string]int, ms *[]Milestone) {
	defer func() { g.reent = nil }()
	for len(g.at) > 0 {
		if len(g.left()) == 0 {
			g.endSteps(ms)
			*ms = append(*ms, Milestone{Kind: StepsEnded, Amount: g.hand})
			return
		}
		if g.ask != nil || g.reporting != "" {
			return
		}
		s := g.step()
		ended := false
		switch s.Word {
		case StepOpen:
			ended = len(g.pending()) == 0
		case StepTurns, StepRound:
			ended = len(g.pending()) == 0 || g.untilHolds(s.Until, counts)
		case StepGroup:
			g.resolveGroup(s, ms)
			ended = true
		}
		if !ended {
			return
		}
		g.leave(counts, ms)
		counts = nil // the counts were for the step that has just ended
	}
}

// resolveGroup combines the answers of the players still in, as the group step
// s says, and reads the result against its Beats score; a result that reaches it
// raises Into by 1. A player still in with no answer contributes nothing and
// cannot win.
func (g *Game) resolveGroup(s Step, ms *[]Milestone) {
	var winner core.EntityID
	var best arrival
	result, won := 0, false
	for _, p := range g.left() {
		a, ok := g.answered[s.Of][p]
		if !ok {
			continue
		}
		v := g.per[s.Of][p]
		if s.Method == GroupTotal {
			result += v
			continue
		}
		better := !won || v > result ||
			(v == result && (a.edge > best.edge || (a.edge == best.edge && a.order < best.order)))
		if better {
			winner, best, result, won = p, a, v, true
		}
	}
	delete(g.answered, s.Of) // the next group on this score reads only fresh answers
	*ms = append(*ms, Milestone{Kind: GroupResolved, Player: winner, Amount: result, Score: s.Of, Key: string(s.Method),
		At: slices.Clone(g.at), Word: StepGroup})
	if result >= g.shared[s.Beats] {
		g.shared[s.Into]++
		*ms = append(*ms, Milestone{Kind: ScoreChanged, Score: s.Into, Amount: 1})
	}
}

// AdvanceInput is the input to Advance. Counts are the reporting player's, after
// the caller carried the move out.
type AdvanceInput struct {
	Player core.EntityID
	Counts map[string]int
}

// AdvanceOutput is the result of Advance.
type AdvanceOutput struct {
	Milestones []Milestone
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
}

// Advance takes the counts after a move and moves the game on. In a turns step
// it ends Player's go when the step's Done tests hold for them; in a round step
// it ends their go after an OnTurn move (GoEnded). It ends the step when every
// player still in has ended their go, or its Until holds. It returns
// ErrNilInput; ErrNotNow unless the game waits on this player's counts; and
// ErrInvalidData when a Done or Until test of the step reads a count that
// Counts lacks, before anything changes. Verbs that carry no counts skip an
// Until count test.
func (g *Game) Advance(input *AdvanceInput) (*AdvanceOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Advance", ErrNilInput)
	}
	if err := g.mustWaitOn("Advance", WaitCounts); err != nil {
		return nil, err
	}
	if g.reporting != input.Player {
		return nil, fmt.Errorf("%w: Advance for %s, and the game waits on the counts of %s", ErrNotNow, input.Player, g.reporting)
	}
	before := g.left()
	ends := false
	m, _ := g.def.move(g.reportMove)
	s := g.step()
	if err := needCounts(s.Until, input.Counts); err != nil {
		return nil, err
	}
	switch s.Word {
	case StepTurns:
		if err := needCounts(s.Done, input.Counts); err != nil {
			return nil, err
		}
		ok, err := g.all(s.Done, input.Player, input.Counts)
		if err != nil {
			return nil, err
		}
		ends = ok && m.OnTurn && !slices.Contains(g.over, input.Player)
	case StepRound:
		ends = m.OnTurn && !slices.Contains(g.over, input.Player)
	}
	var ms []Milestone
	g.reporting, g.reportMove = "", ""
	if ends {
		g.over = append(g.over, input.Player)
		ms = append(ms, Milestone{Kind: GoEnded, Player: input.Player})
	}
	g.progress(input.Counts, &ms)
	return &AdvanceOutput{Milestones: ms, Requested: g.requested(before, ms), Next: g.wait()}, nil
}

// PaidInput is the input to Paid. The caller made the payment; the game only
// counts it.
type PaidInput struct {
	Player core.EntityID
	Amount int
}

// PaidOutput is the result of Paid.
type PaidOutput struct {
	Milestones []Milestone
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
}

// Paid records Player's payment at an open step: Amount is added to the step's
// Into score (PaymentLanded). The step ends when every player still in has
// paid. It returns ErrNilInput; ErrNotNow unless the game waits on payments, or
// when Player has already paid; ErrNotInGame; and ErrInvalidData for a negative
// Amount.
func (g *Game) Paid(input *PaidInput) (*PaidOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Paid", ErrNilInput)
	}
	if err := g.mustWaitOn("Paid", WaitPay); err != nil {
		return nil, err
	}
	switch {
	case !g.isIn(input.Player):
		return nil, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	case slices.Contains(g.over, input.Player):
		return nil, fmt.Errorf("%w: %s has already paid", ErrNotNow, input.Player)
	case input.Amount < 0:
		return nil, fmt.Errorf("%w: payment %d is negative", ErrInvalidData, input.Amount)
	}
	before := g.left()
	into := g.step().Into
	g.shared[into] += input.Amount
	g.over = append(g.over, input.Player)
	ms := []Milestone{{Kind: PaymentLanded, Player: input.Player, Score: into, Amount: input.Amount}}
	g.progress(nil, &ms)
	return &PaidOutput{Milestones: ms, Requested: g.requested(before, ms), Next: g.wait()}, nil
}

// SetUpInput is the input to SetUp. Keys must equal the step's Do.
type SetUpInput struct {
	Keys []string
}

// SetUpOutput is the result of SetUp.
type SetUpOutput struct {
	Milestones []Milestone
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
}

// SetUp reports that the caller carried out a setup step's keys, and moves on.
// It returns ErrNilInput; ErrNotNow unless the game waits on a setup; and
// ErrInvalidData unless Keys equals the step's Do, the message naming them.
func (g *Game) SetUp(input *SetUpInput) (*SetUpOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: SetUp", ErrNilInput)
	}
	if err := g.mustWaitOn("SetUp", WaitSetUp); err != nil {
		return nil, err
	}
	want := g.step().Do
	if !slices.Equal(input.Keys, want) {
		return nil, fmt.Errorf("%w: setup keys %v, and the step waits on %v", ErrInvalidData, input.Keys, want)
	}
	before := g.left()
	ms := []Milestone{{Kind: SetUpDone, Key: strings.Join(want, ",")}}
	g.leave(nil, &ms)
	g.progress(nil, &ms)
	return &SetUpOutput{Milestones: ms, Requested: g.requested(before, ms), Next: g.wait()}, nil
}
