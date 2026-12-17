// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// Ask is the value a move hands back when it waits on the rulebook's roll.
// Key is opaque to the game (R24).
type Ask struct {
	Key    string        `json:"key"`
	Move   string        `json:"move"`
	Player core.EntityID `json:"player"`
	// Body is the request's body, from the definition; it is never saved.
	Body json.RawMessage `json:"-"`
}

// clone returns the ask with its own copy of the body.
func (a Ask) clone() Ask {
	a.Body = slices.Clone(a.Body)
	return a
}

type madeKey struct {
	player core.EntityID
	move   string
}

// Game is a game in progress: the hand it is in, where in the steps it is, the
// players, who has folded, the scores, the once-per-hand moves made and what it
// waits on. It holds no turn order; whose go it is arrives as an input. It is
// not safe for concurrent use.
type Game struct {
	def        Definition
	players    []core.EntityID
	seated     []core.EntityID // everyone who has played any hand, in the order they first sat
	folded     []core.EntityID
	shared     map[string]int
	per        map[string]map[core.EntityID]int
	made       []madeKey
	ask        *Ask
	hand       int
	at         []int                                // the step the game is in; empty when the hand is over
	over       []core.EntityID                      // players whose go is over, or who have paid
	reporting  core.EntityID                        // the player whose counts the game waits on
	reportMove string                               // the move that player made
	reent      map[string]int                       // repeat re-entries in the verb being run
	answered   map[string]map[core.EntityID]arrival // per score a group step reads: how each player's answer arrived
}

// arrival is how an answer reached the game: its edge, and its place in the
// hand's order of answers, from 1.
type arrival struct {
	edge, order int
}

// NewInput is the input to New.
type NewInput struct {
	Definition Definition
	Players    []core.EntityID
}

// New starts a game at hand 1 and enters its first step. It runs Check on the
// definition and copies it. It returns ErrNilInput, whatever Check returns, and
// ErrBadPlayer unless Players has at least one player, none zero and none
// repeated. Every score starts at its Start, a per-player score for each
// player.
func New(input *NewInput) (*Game, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: New", ErrNilInput)
	}
	if err := Check(&CheckInput{Definition: input.Definition}); err != nil {
		return nil, err
	}
	if err := vetPlayers(input.Players); err != nil {
		return nil, err
	}
	g := newBare(input.Definition)
	g.players = slices.Clone(input.Players)
	g.seated = slices.Clone(input.Players)
	g.hand = 1
	for _, s := range g.def.Scores {
		if s.PerPlayer {
			for _, p := range g.players {
				g.per[s.Name][p] = s.Start
			}
		}
	}
	g.at = []int{0}
	var ms []Milestone
	g.enter(&ms)
	g.progress(nil, &ms)
	return g, nil
}

// newBare is a game with its own copy of the definition, every shared score at
// its Start and every per-player score held for nobody.
func newBare(def Definition) *Game {
	g := &Game{def: def.clone(), shared: map[string]int{}, per: map[string]map[core.EntityID]int{}}
	for _, s := range g.def.Scores {
		if s.PerPlayer {
			g.per[s.Name] = map[core.EntityID]int{}
		} else {
			g.shared[s.Name] = s.Start
		}
	}
	return g
}

// NewTableInput is the input to NewTable.
type NewTableInput struct {
	Definition Definition
}

// NewTable makes a game with no hand yet, for a table that seats players
// before its first deal. It waits on the first NextHand (WaitHand); Seat may
// seat players first. It runs Check on the definition and copies it, and
// returns ErrNilInput and whatever Check returns. Its saved shape is a
// GameData with Hand 0 and no Players, and no other game has that.
func NewTable(input *NewTableInput) (*Game, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: NewTable", ErrNilInput)
	}
	if err := Check(&CheckInput{Definition: input.Definition}); err != nil {
		return nil, err
	}
	return newBare(input.Definition), nil
}

func vetPlayers(players []core.EntityID) error {
	if len(players) == 0 {
		return fmt.Errorf("%w: nobody is playing", ErrBadPlayer)
	}
	for i, p := range players {
		if p == "" {
			return fmt.Errorf("%w: player %d is the zero ID", ErrBadPlayer, i)
		}
		if slices.Contains(players[:i], p) {
			return fmt.Errorf("%w: %s is listed twice", ErrBadPlayer, p)
		}
	}
	return nil
}

func (g *Game) isIn(p core.EntityID) bool {
	return slices.Contains(g.players, p) && !slices.Contains(g.folded, p)
}

func (g *Game) left() []core.EntityID {
	var out []core.EntityID
	for _, p := range g.players {
		if g.isIn(p) {
			out = append(out, p)
		}
	}
	return out
}

// read returns a score for a player the caller has already vetted.
func (g *Game) read(name string, p core.EntityID) int {
	if m, ok := g.per[name]; ok {
		return m[p]
	}
	return g.shared[name]
}

func (g *Game) write(name string, p core.EntityID, v int) {
	if m, ok := g.per[name]; ok {
		m[p] = v
		return
	}
	g.shared[name] = v
}

func count(counts map[string]int, name string) (int, error) {
	v, ok := counts[name]
	if !ok {
		return 0, fmt.Errorf("%w: count %q was not handed in", ErrInvalidData, name)
	}
	return v, nil
}

// holds reports whether one test holds for p against the counts handed in.
func (g *Game) holds(t Test, p core.EntityID, counts map[string]int) (bool, error) {
	switch t.Kind {
	case TestPlayersLeft:
		return len(g.left()) == t.N, nil
	case TestReaches:
		return g.read(t.Count, p) >= t.N, nil
	case TestBelow:
		return g.read(t.Count, p) < t.N, nil
	}
	v, err := count(counts, t.Count)
	if err != nil {
		return false, err
	}
	switch t.Kind {
	case TestHolds:
		return v == t.N, nil
	case TestEmpty:
		return v == 0, nil
	default: // TestNotEmpty
		return v > 0, nil
	}
}

// needCounts returns ErrInvalidData when a test reads a count that counts lacks,
// whether or not an earlier test already fails.
func needCounts(tests []Test, counts map[string]int) error {
	for _, t := range tests {
		switch t.Kind {
		case TestHolds, TestEmpty, TestNotEmpty:
			if _, err := count(counts, t.Count); err != nil {
				return err
			}
		}
	}
	return nil
}

func (g *Game) all(tests []Test, p core.EntityID, counts map[string]int) (bool, error) {
	for _, t := range tests {
		ok, err := g.holds(t, p, counts)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// untilHolds reads a step's Until tests. They read the game, not a player, and
// a count that was not handed in makes a test not hold: an Until is read after
// verbs that carry no counts.
func (g *Game) untilHolds(tests []Test, counts map[string]int) bool {
	if len(tests) == 0 {
		return false
	}
	ok, err := g.all(tests, "", counts)
	return err == nil && ok
}

// refusal returns nil when m is offered to p, an error wrapping ErrNotOffered
// when it is not, and ErrInvalidData when a count is missing.
func (g *Game) refusal(m Move, p, active core.EntityID, counts map[string]int) error {
	if m.OnTurn && p != active {
		return fmt.Errorf("%w: %q is for the player whose go it is", ErrNotOffered, m.Name)
	}
	if m.OnTurn && slices.Contains(g.over, p) {
		return fmt.Errorf("%w: %q is not offered, %s's go is over", ErrNotOffered, m.Name, p)
	}
	if m.OncePerHand && slices.Contains(g.made, madeKey{p, m.Name}) {
		return fmt.Errorf("%w: %q was already made", ErrNotOffered, m.Name)
	}
	if m.Uses != "" && g.read(m.Uses, p) <= 0 {
		return fmt.Errorf("%w: %q: %w", ErrNotOffered, m.Name, ErrNoUses)
	}
	ok, err := g.all(m.When, p, counts)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: a test of %q does not hold", ErrNotOffered, m.Name)
	}
	return nil
}

// OfferedInput is the input to Offered. Active is whose go it is, and Counts
// are the places' counts by name, handed in by the caller.
type OfferedInput struct {
	Player, Active core.EntityID
	Counts         map[string]int
}

// Offered lists, in the order the step names them, the moves Player may make
// now. Only the current step's Moves are offered, and only while the game waits
// on moves; at any other wait it lists nothing, so what is offered and what
// Apply accepts never disagree. A move is offered when each When test holds
// against Counts and the scores, its Uses score is above zero, a OncePerHand
// move has not been made, and an OnTurn move's player is Active and has not
// ended their go. It returns ErrNilInput; ErrNotInGame unless Player is playing
// and has not folded; and ErrInvalidData when a test reads a count that Counts
// lacks.
func (g *Game) Offered(input *OfferedInput) ([]string, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Offered", ErrNilInput)
	}
	if !g.isIn(input.Player) {
		return nil, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	}
	if g.wait().Kind != WaitMoves {
		return nil, nil
	}
	var out []string
	for _, name := range g.step().Moves {
		m, _ := g.def.move(name)
		err := g.refusal(m, input.Player, input.Active, input.Counts)
		switch {
		case err == nil:
			out = append(out, m.Name)
		case !errors.Is(err, ErrNotOffered):
			return nil, err
		}
	}
	return out, nil
}

// ApplyInput is the input to Apply.
type ApplyInput struct {
	Player, Active core.EntityID
	Move           string
	Counts         map[string]int
}

// ApplyOutput is the result of Apply. Waits is set when the move names an ask.
// Next is what the game now waits on: the ask, or the counts after the move.
type ApplyOutput struct {
	Milestones []Milestone
	Waits      *Ask
	Next       Wait
}

// Apply makes a move that is offered. It returns ErrNilInput; ErrNotNow unless
// the game waits on moves (also wrapping ErrWaiting while an ask is open);
// ErrNotInGame; ErrNotOffered for a move that is unknown, not in the current
// step or not offered, wrapping ErrNoUses when its uses are spent; and
// ErrInvalidData for a missing count. A move with Uses counts it down by one, a
// OncePerHand move is marked made, a move with an Ask opens it, and any other
// move leaves the game waiting on the mover's counts (Advance).
func (g *Game) Apply(input *ApplyInput) (*ApplyOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Apply", ErrNilInput)
	}
	if err := g.mustWaitOn("Apply", WaitMoves); err != nil {
		return nil, err
	}
	if !g.isIn(input.Player) {
		return nil, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	}
	m, ok := g.def.move(input.Move)
	if !ok {
		return nil, fmt.Errorf("%w: there is no move %q", ErrNotOffered, input.Move)
	}
	if !slices.Contains(g.step().Moves, m.Name) {
		return nil, fmt.Errorf("%w: %q is not offered by the %s step the game is in", ErrNotOffered, m.Name, g.step().Word)
	}
	if err := g.refusal(m, input.Player, input.Active, input.Counts); err != nil {
		return nil, err
	}
	out := &ApplyOutput{Milestones: []Milestone{{Kind: MoveMade, Player: input.Player, Move: m.Name}}}
	if m.Uses != "" {
		g.write(m.Uses, input.Player, g.read(m.Uses, input.Player)-1)
	}
	if m.OncePerHand {
		g.made = append(g.made, madeKey{input.Player, m.Name})
	}
	if m.Ask != nil {
		g.ask = &Ask{Key: m.Ask.Kind, Move: m.Name, Player: input.Player, Body: m.Ask.Body}
		w := g.ask.clone()
		out.Waits = &w
		out.Milestones = append(out.Milestones, Milestone{Kind: AskOpened, Player: input.Player, Move: m.Name, Key: m.Ask.Kind})
	} else {
		g.reporting, g.reportMove = input.Player, m.Name
	}
	out.Next = g.wait()
	return out, nil
}

// AnswerInput is the input to Answer. Result is the rulebook's plain result.
type AnswerInput struct {
	Key    string
	Player core.EntityID
	Result int
	// Edge breaks a tie between equal results of a group step. The game never
	// reads what it means.
	Edge int
}

// AnswerOutput is the result of Answer. Next is the wait on the asker's counts.
type AnswerOutput struct {
	Milestones []Milestone
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
}

// Answer closes the open ask with the rulebook's result and stores it in the
// move's Sets score for the asking player. When a group step reads that score,
// the answer's Edge and its place in the hand's order of answers are kept beside it. The game then waits on that player's
// counts, unless the move's OutBelow score is above the result: the player is
// then out (AskFailed, PlayerFolded), nobody waits on their counts, and the step
// may end. It returns ErrNilInput and ErrNoAsk unless an ask with that key is
// open for that player.
func (g *Game) Answer(input *AnswerInput) (*AnswerOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Answer", ErrNilInput)
	}
	before := g.left()
	a := g.ask
	if a == nil || a.Key != input.Key || a.Player != input.Player {
		return nil, fmt.Errorf("%w: %q for %s", ErrNoAsk, input.Key, input.Player)
	}
	m, _ := g.def.move(a.Move)
	ms := Milestone{Kind: AskAnswered, Player: a.Player, Move: a.Move, Key: a.Key, Amount: input.Result, Score: m.Sets}
	if m.Sets != "" {
		g.write(m.Sets, a.Player, input.Result)
		if groupReads(g.def.Steps, m.Sets) {
			g.recordArrival(m.Sets, a.Player, input.Edge)
		}
	}
	g.ask = nil
	out := []Milestone{ms}
	if m.OutBelow != "" && input.Result < g.shared[m.OutBelow] {
		out = append(out,
			Milestone{Kind: AskFailed, Player: a.Player, Move: a.Move, Key: a.Key, Score: m.OutBelow, Amount: input.Result},
			Milestone{Kind: PlayerFolded, Player: a.Player})
		g.folded = append(g.folded, a.Player)
		g.progress(nil, &out)
		return &AnswerOutput{Milestones: out, Requested: g.requested(before, out), Next: g.wait()}, nil
	}
	g.reporting, g.reportMove = a.Player, a.Move
	return &AnswerOutput{Milestones: out, Requested: g.requested(before, out), Next: g.wait()}, nil
}

// groupReads reports whether any group step reads the score.
func groupReads(steps []Step, score string) bool {
	for _, s := range steps {
		if (s.Word == StepGroup && s.Of == score) || groupReads(s.Steps, score) {
			return true
		}
	}
	return false
}

// recordArrival keeps the edge of the answer that wrote score for p, and its
// order: one more than the latest answer of the hand.
func (g *Game) recordArrival(score string, p core.EntityID, edge int) {
	latest := 0
	for _, m := range g.answered {
		for _, a := range m {
			latest = max(latest, a.order)
		}
	}
	if g.answered == nil {
		g.answered = map[string]map[core.EntityID]arrival{}
	}
	if g.answered[score] == nil {
		g.answered[score] = map[core.EntityID]arrival{}
	}
	g.answered[score][p] = arrival{edge: edge, order: latest + 1}
}

// AddInput is the input to Add. Player is read only for a per-player score.
type AddInput struct {
	Score  string
	Player core.EntityID
	Amount int
}

// AddOutput is the result of Add.
type AddOutput struct {
	Milestones []Milestone
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
}

// Add changes a score by Amount, which may be negative. It is allowed at any
// wait: a payment that landed must be countable. It returns ErrNilInput,
// ErrBadDefinition for a score the definition lacks, ErrBadPlayer for a
// per-player score with no player, and ErrNotInGame for a player who never sat
// at the game. A step whose Until reads the score may end.
func (g *Game) Add(input *AddInput) (*AddOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Add", ErrNilInput)
	}
	before := g.left()
	p, err := g.scoreOwner(input.Score, input.Player)
	if err != nil {
		return nil, err
	}
	g.write(input.Score, p, g.read(input.Score, p)+input.Amount)
	ms := []Milestone{{Kind: ScoreChanged, Player: p, Score: input.Score, Amount: input.Amount}}
	g.progress(nil, &ms)
	return &AddOutput{Milestones: ms, Requested: g.requested(before, ms), Next: g.wait()}, nil
}

// scoreOwner vets a score name and player; a shared score has no owner.
func (g *Game) scoreOwner(name string, p core.EntityID) (core.EntityID, error) {
	s, ok := g.def.score(name)
	if !ok {
		return "", fmt.Errorf("%w: %q is no score of this game", ErrBadDefinition, name)
	}
	if !s.PerPlayer {
		return "", nil
	}
	if p == "" {
		return "", fmt.Errorf("%w: score %q is per player", ErrBadPlayer, name)
	}
	if !slices.Contains(g.seated, p) {
		return "", fmt.Errorf("%w: %s", ErrNotInGame, p)
	}
	return p, nil
}

// FoldInput is the input to Fold.
type FoldInput struct {
	Player core.EntityID
}

// FoldOutput is the result of Fold.
type FoldOutput struct {
	Milestones []Milestone
	// Requested is what the definition's effects ask for the moments above.
	Requested []Requested
	Next      Wait
}

// Fold takes a player out of the game; their scores can still be read. It is
// allowed at any wait. Folding the player whose ask is open cancels the ask
// (AskCancelled), and folding the player whose counts are due drops that wait,
// so Answer then returns ErrNoAsk. A fold can end a step: a payment step when
// the rest have paid, a turns or round step when the rest have ended their go
// or its Until holds. It returns ErrNilInput and ErrNotInGame unless the player
// is playing and has not folded.
func (g *Game) Fold(input *FoldInput) (*FoldOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Fold", ErrNilInput)
	}
	if !g.isIn(input.Player) {
		return nil, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	}
	before := g.left()
	g.folded = append(g.folded, input.Player)
	ms := []Milestone{{Kind: PlayerFolded, Player: input.Player}}
	if g.ask != nil && g.ask.Player == input.Player {
		ms = append(ms, Milestone{Kind: AskCancelled, Player: input.Player, Move: g.ask.Move, Key: g.ask.Key})
		g.ask = nil
	}
	if g.reporting == input.Player {
		g.reporting, g.reportMove = "", ""
	}
	g.progress(nil, &ms)
	return &FoldOutput{Milestones: ms, Requested: g.requested(before, ms), Next: g.wait()}, nil
}

// ScoreInput is the input to Score.
type ScoreInput struct {
	Name   string
	Player core.EntityID
}

// Score reads a score. Player is read only for a per-player score. It returns
// ErrNilInput, ErrBadDefinition for a score the definition lacks, ErrBadPlayer
// for a per-player score with no player, and ErrNotInGame for someone who never
// sat at the game; a player sitting out a hand can still be read.
func (g *Game) Score(input *ScoreInput) (int, error) {
	if input == nil {
		return 0, fmt.Errorf("%w: Score", ErrNilInput)
	}
	p, err := g.scoreOwner(input.Name, input.Player)
	if err != nil {
		return 0, err
	}
	return g.read(input.Name, p), nil
}
