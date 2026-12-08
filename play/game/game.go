// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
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
}

type madeKey struct {
	player core.EntityID
	move   string
}

// Game is a game in progress: the players, who has folded, the scores, the
// once-per-hand moves made and the ask that waits. It holds no turn order; whose
// go it is arrives as an input. It is not safe for concurrent use.
type Game struct {
	def     Definition
	players []core.EntityID
	folded  []core.EntityID
	shared  map[string]int
	per     map[string]map[core.EntityID]int
	made    []madeKey
	ask     *Ask
}

// NewInput is the input to New.
type NewInput struct {
	Definition Definition
	Players    []core.EntityID
}

// New starts a game. It runs Check on the definition and copies it. It returns
// ErrNilInput, whatever Check returns, and ErrBadPlayer unless Players has at
// least one player, none zero and none repeated. Every score starts at its
// Start, a per-player score for each player.
func New(input *NewInput) (*Game, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: New", ErrNilInput)
	}
	if err := Check(&CheckInput{Definition: input.Definition}); err != nil {
		return nil, err
	}
	if len(input.Players) == 0 {
		return nil, fmt.Errorf("%w: nobody is playing", ErrBadPlayer)
	}
	for i, p := range input.Players {
		if p == "" {
			return nil, fmt.Errorf("%w: player %d is the zero ID", ErrBadPlayer, i)
		}
		if slices.Contains(input.Players[:i], p) {
			return nil, fmt.Errorf("%w: %s is listed twice", ErrBadPlayer, p)
		}
	}
	g := &Game{
		def:     input.Definition.clone(),
		players: slices.Clone(input.Players),
		shared:  map[string]int{},
		per:     map[string]map[core.EntityID]int{},
	}
	for _, s := range g.def.Scores {
		if !s.PerPlayer {
			g.shared[s.Name] = s.Start
			continue
		}
		g.per[s.Name] = map[core.EntityID]int{}
		for _, p := range g.players {
			g.per[s.Name][p] = s.Start
		}
	}
	return g, nil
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

func (g *Game) all(tests []Test, p core.EntityID, counts map[string]int) (bool, error) {
	for _, t := range tests {
		ok, err := g.holds(t, p, counts)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

// refusal returns nil when m is offered to p, an error wrapping ErrNotOffered
// when it is not, and ErrInvalidData when a count is missing.
func (g *Game) refusal(m Move, p, active core.EntityID, counts map[string]int) error {
	if m.OnTurn && p != active {
		return fmt.Errorf("%w: %q is for the player whose go it is", ErrNotOffered, m.Name)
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

// Offered lists, in definition order, the moves Player may make now. A move is
// offered when each When test holds against Counts and the scores, its Uses
// score is above zero, a OncePerHand move has not been made, and an OnTurn
// move's player is Active. While an ask is open it lists nothing, so what is
// offered and what Apply accepts never disagree. It returns ErrNilInput; ErrNotInGame unless Player
// is playing and has not folded; and ErrInvalidData when a test reads a count
// that Counts lacks.
func (g *Game) Offered(input *OfferedInput) ([]string, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Offered", ErrNilInput)
	}
	if !g.isIn(input.Player) {
		return nil, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	}
	if g.ask != nil {
		return nil, nil // Apply refuses every move while an ask is open, so none is offered.
	}
	var out []string
	for _, m := range g.def.Moves {
		err := g.refusal(m, input.Player, input.Active, input.Counts)
		switch {
		case err == nil:
			out = append(out, m.Name)
		case !isNotOffered(err):
			return nil, err
		}
	}
	return out, nil
}

func isNotOffered(err error) bool { return errors.Is(err, ErrNotOffered) }

// ApplyInput is the input to Apply.
type ApplyInput struct {
	Player, Active core.EntityID
	Move           string
	Counts         map[string]int
}

// ApplyOutput is the result of Apply. Waits is set when the move names an ask:
// the game then refuses every Apply until Answer.
type ApplyOutput struct {
	Milestones []Milestone
	Waits      *Ask
}

// Apply makes a move that is offered. It returns ErrNilInput; ErrWaiting while
// an ask is open; ErrNotInGame; ErrNotOffered for a move that is unknown or not
// offered, wrapping ErrNoUses when its uses are spent; and ErrInvalidData for a
// missing count. A move with Uses counts it down by one, a OncePerHand move is
// marked made, and a move with an Ask opens it.
func (g *Game) Apply(input *ApplyInput) (*ApplyOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Apply", ErrNilInput)
	}
	if g.ask != nil {
		return nil, fmt.Errorf("%w: %q is open", ErrWaiting, g.ask.Key)
	}
	if !g.isIn(input.Player) {
		return nil, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	}
	m, ok := g.def.move(input.Move)
	if !ok {
		return nil, fmt.Errorf("%w: there is no move %q", ErrNotOffered, input.Move)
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
	if m.Ask != "" {
		g.ask = &Ask{Key: m.Ask, Move: m.Name, Player: input.Player}
		w := *g.ask
		out.Waits = &w
		out.Milestones = append(out.Milestones, Milestone{Kind: AskOpened, Player: input.Player, Move: m.Name, Key: m.Ask})
	}
	return out, nil
}

// AnswerInput is the input to Answer. Result is the rulebook's plain result.
type AnswerInput struct {
	Key    string
	Player core.EntityID
	Result int
}

// AnswerOutput is the result of Answer.
type AnswerOutput struct {
	Milestones []Milestone
}

// Answer closes the open ask with the rulebook's result and stores it in the
// move's Sets score for the asking player. It returns ErrNilInput and ErrNoAsk
// unless an ask with that key is open for that player.
func (g *Game) Answer(input *AnswerInput) (*AnswerOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Answer", ErrNilInput)
	}
	a := g.ask
	if a == nil || a.Key != input.Key || a.Player != input.Player {
		return nil, fmt.Errorf("%w: %q for %s", ErrNoAsk, input.Key, input.Player)
	}
	m, _ := g.def.move(a.Move)
	ms := Milestone{Kind: AskAnswered, Player: a.Player, Move: a.Move, Key: a.Key, Amount: input.Result, Score: m.Sets}
	if m.Sets != "" {
		g.write(m.Sets, a.Player, input.Result)
	}
	g.ask = nil
	return &AnswerOutput{Milestones: []Milestone{ms}}, nil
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
}

// Add changes a score by Amount, which may be negative. It returns ErrNilInput,
// ErrBadDefinition for a score the definition lacks, ErrBadPlayer for a
// per-player score with no player, and ErrNotInGame for a player who is not
// playing.
func (g *Game) Add(input *AddInput) (*AddOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Add", ErrNilInput)
	}
	p, err := g.scoreOwner(input.Score, input.Player)
	if err != nil {
		return nil, err
	}
	g.write(input.Score, p, g.read(input.Score, p)+input.Amount)
	return &AddOutput{Milestones: []Milestone{{Kind: ScoreChanged, Player: p, Score: input.Score, Amount: input.Amount}}}, nil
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
	if !slices.Contains(g.players, p) {
		return "", fmt.Errorf("%w: %s", ErrNotInGame, p)
	}
	return p, nil
}

// DoneInput is the input to Done.
type DoneInput struct {
	Player core.EntityID
	Counts map[string]int
}

// Done reports whether Player's turn is done: every Done test of the first
// turns step holds against Counts. It returns ErrNilInput; ErrNotInGame unless
// Player is playing and has not folded; ErrBadDefinition when the game has no
// turns step or its Done is empty; and ErrInvalidData for a missing count.
func (g *Game) Done(input *DoneInput) (bool, error) {
	if input == nil {
		return false, fmt.Errorf("%w: Done", ErrNilInput)
	}
	if !g.isIn(input.Player) {
		return false, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	}
	turns, ok := findTurns(g.def.Steps)
	if !ok || len(turns.Done) == 0 {
		return false, fmt.Errorf("%w: no turns step with Done tests to read", ErrBadDefinition)
	}
	return g.all(turns.Done, input.Player, input.Counts)
}

func findTurns(steps []Step) (Step, bool) {
	for _, s := range steps {
		if s.Word == StepTurns {
			return s, true
		}
		if t, ok := findTurns(s.Steps); ok {
			return t, true
		}
	}
	return Step{}, false
}

// FoldInput is the input to Fold.
type FoldInput struct {
	Player core.EntityID
}

// FoldOutput is the result of Fold.
type FoldOutput struct {
	Milestones []Milestone
}

// Fold takes a player out of the game; their scores can still be read. It is
// allowed while an ask is open, and folding the player who was asked cancels
// the ask (AskCancelled), so Answer then returns ErrNoAsk. It
// returns ErrNilInput and ErrNotInGame unless the player is playing and has not
// folded.
func (g *Game) Fold(input *FoldInput) (*FoldOutput, error) {
	if input == nil {
		return nil, fmt.Errorf("%w: Fold", ErrNilInput)
	}
	if !g.isIn(input.Player) {
		return nil, fmt.Errorf("%w: %s", ErrNotInGame, input.Player)
	}
	g.folded = append(g.folded, input.Player)
	out := &FoldOutput{Milestones: []Milestone{{Kind: PlayerFolded, Player: input.Player}}}
	if g.ask != nil && g.ask.Player == input.Player {
		out.Milestones = append(out.Milestones, Milestone{Kind: AskCancelled, Player: input.Player, Move: g.ask.Move, Key: g.ask.Key})
		g.ask = nil
	}
	return out, nil
}

// ScoreInput is the input to Score.
type ScoreInput struct {
	Name   string
	Player core.EntityID
}

// Score reads a score. Player is read only for a per-player score. It returns
// ErrNilInput, ErrBadDefinition for a score the definition lacks, ErrBadPlayer
// for a per-player score with no player, and ErrNotInGame for a stranger.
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
