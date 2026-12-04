// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// bothName names the source that puts both rolls of a seat that watches and
// cheats in one hand at disadvantage.
const bothName = "Watching and cheating at once"

// Cheat is one cheat a game defines. The only kind is "turn". An empty Skill
// is rolled as sleight of hand.
type Cheat struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Skill string `json:"skill,omitempty"`
	// UsesPerHand is the most times one seat may use this cheat in one hand.
	// 0 is no limit. A table that does not allow the cheat forbids it.
	UsesPerHand int `json:"uses_per_hand,omitempty"`
}

// Score is a skill roll for a total: the total, and the roll's calculation as
// the Checker wrote it. tableplay never reads the calculation.
type Score struct {
	Total int             `json:"total"`
	Roll  json.RawMessage `json:"roll,omitempty"`
}

// SeatScore is one seat's score at a compare, and where it came from: "watch"
// (its own Perception roll this hand) or "passive" (its passive Perception).
type SeatScore struct {
	Member string `json:"member"`
	Score  int    `json:"score"`
	Source string `json:"source"`
}

// Situation is a source of disadvantage the table brings to a roll. tableplay
// supplies Name and Entity; Ref is the host's to fill, because the rulebook's
// refs are not tableplay's to import.
type Situation struct {
	Name   string
	Ref    string
	Entity string
}

// SkillAsk is a request for one seat's skill roll.
type SkillAsk struct {
	Member  string
	Skill   string
	Imposed []Situation
}

// WorsenAsk is a request to re-make a standing roll at disadvantage.
type WorsenAsk struct {
	Score     Score
	Situation Situation
}

// Checker is the check seam, handed in like Roller. It rolls with the host's
// dice and speaks tableplay's own types, so tableplay imports no check engine.
// An error from it ends the verb with that error wrapped and changes nothing.
type Checker interface {
	// RollSkill rolls the seat's skill for a total, with no difficulty.
	RollSkill(ctx context.Context, in *SkillAsk) (*Score, error)
	// Worsen re-makes a standing roll at disadvantage.
	Worsen(ctx context.Context, in *WorsenAsk) (*Score, error)
	// Passive is the seat's passive Perception.
	Passive(ctx context.Context, member string) (int, error)
}

func both(member string) Situation { return Situation{Name: bothName, Entity: member} }

// stepFor puts a step on the story with the view as one audience sees it.
func (w *work) stepFor(st Step, who sight) error {
	view, err := buildView(w.data, w.table, who)
	if err != nil {
		return err
	}
	st.View = view
	w.steps = append(w.steps, st)

	return nil
}

// WatchInput is the input to Watch.
type WatchInput struct {
	Data    SittingData
	Member  string
	Checker Checker
}

// WatchOutput is the result of Watch.
type WatchOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Watch rolls the member's Perception once for the hand, and that roll is the
// member's score at a compare. It is made at disadvantage when the member has
// turned a die this hand (turned at all, however many times). One watched step, told to the watcher alone. It
// returns ErrNilInput (a nil Checker included), ErrNotSeated (also for a seat
// not in the open hand), ErrGuardSeat, ErrNoHand, and ErrAlreadyWatching; each
// refusal comes before any roll.
func Watch(ctx context.Context, in *WatchInput) (*WatchOutput, error) {
	if in == nil || in.Member == "" || in.Checker == nil {
		return nil, fmt.Errorf("%w: Watch", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	hand, err := w.table.Hand()
	if err != nil {
		return nil, fmt.Errorf("%w", ErrNoHand)
	}
	if !slices.ContainsFunc(hand.Seats, func(s tablegame.SeatView) bool { return string(s.Seat) == in.Member }) {
		return nil, fmt.Errorf("%w: %s is not in this hand", ErrNotSeated, in.Member)
	}
	if _, watching := w.data.Watch[in.Member]; watching {
		return nil, fmt.Errorf("%w: %s", ErrAlreadyWatching, in.Member)
	}
	ask := &SkillAsk{Member: in.Member, Skill: "perception"}
	if w.data.Turns[in.Member] > 0 {
		ask.Imposed = []Situation{both(in.Member)}
	}
	score, err := in.Checker.RollSkill(ctx, ask)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %s watches: %w", in.Member, err)
	}
	if w.data.Watch == nil {
		w.data.Watch = map[string]Score{}
	}
	w.data.Watch[in.Member] = Score{Total: score.Total, Roll: slices.Clone(score.Roll)}
	err = w.stepFor(Step{
		Kind: StepWatched, Seat: in.Member, Told: []string{in.Member},
		Total: score.Total, Roll: slices.Clone(score.Roll),
	}, sight{viewer: in.Member})
	if err != nil {
		return nil, err
	}

	return &WatchOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// TurnInput is the input to Turn. Index is into the faces under the member's
// cup.
type TurnInput struct {
	Data    SittingData
	Member  string
	Index   int
	Face    int
	Checker Checker
}

// TurnOutput is the result of Turn.
type TurnOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Turn turns one die under the member's own cup and has the table compare it.
// The cheat is rolled with the cheat's skill, at disadvantage on every turn of
// a member who is watching this hand; a standing watch score is re-made at
// disadvantage on the member's first turn of the hand only ("doing both"
// applies once). A member may turn as many times as the cheat's UsesPerHand
// allows (0 is no limit), and the same die may be turned again; each turn is
// its own cheat roll, its own compare, its own spotted steps and its own note. Every other seated member is scored by its watch roll when it
// has one, else its passive Perception; a seat whose score is higher than the
// cheat total beats it, and a tie goes to the cheater.
//
// Steps: turned, told to the turner; compared, record only, guards included;
// and one spotted step for each player seat that beat the cheat, told to that
// seat alone, naming who turned. The turner is never told who caught them.
//
// It returns ErrNilInput (a nil Checker included), ErrNotSeated, ErrGuardSeat,
// then in this order ErrNoCup unless the member's cup is up, ErrCheatNotAllowed
// unless the table allows a cheat, ErrAlreadyTurned (the member has used the
// cheat as many times this hand as the game allows), and the leaf's ErrBadPick
// or ErrBadFace wrapped. Every refusal comes before any roll.
func Turn(ctx context.Context, in *TurnInput) (*TurnOutput, error) {
	if in == nil || in.Member == "" || in.Checker == nil {
		return nil, fmt.Errorf("%w: Turn", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	if w.data.Cup == nil || w.data.Cup.Seat != in.Member {
		return nil, fmt.Errorf("%w: %s", ErrNoCup, in.Member)
	}
	cheat, allowed := allowedCheat(w.data.Settings)
	if !allowed {
		return nil, fmt.Errorf("%w: %s", ErrCheatNotAllowed, cheatKindTurn)
	}
	skill := cheat.Skill
	if skill == "" {
		skill = defaultCheatSkill
	}
	turnsSoFar := w.data.Turns[in.Member]
	if cheat.UsesPerHand > 0 && turnsSoFar >= cheat.UsesPerHand {
		return nil, fmt.Errorf("%w: %s", ErrAlreadyTurned, in.Member)
	}
	set, err := w.table.SetFace(&tablegame.SetFaceInput{
		Seat: core.EntityID(in.Member), Zone: tablegame.ZoneRolled, Index: in.Index, Face: in.Face,
	})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}

	standing, watching := w.data.Watch[in.Member]
	ask := &SkillAsk{Member: in.Member, Skill: skill}
	if watching {
		ask.Imposed = []Situation{both(in.Member)}
	}
	roll, err := in.Checker.RollSkill(ctx, ask)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %s turns: %w", in.Member, err)
	}
	if watching && turnsSoFar == 0 {
		worse, err := in.Checker.Worsen(ctx, &WorsenAsk{Score: standing, Situation: both(in.Member)})
		if err != nil {
			return nil, fmt.Errorf("tableplay: %s watches and turns: %w", in.Member, err)
		}
		w.data.Watch[in.Member] = Score{Total: worse.Total, Roll: slices.Clone(worse.Roll)}
	}
	if w.data.Turns == nil {
		w.data.Turns = map[string]int{}
	}
	w.data.Turns[in.Member] = turnsSoFar + 1

	scores, beaten, err := w.compare(ctx, in, roll.Total)
	if err != nil {
		return nil, err
	}

	if err := w.stepFor(Step{
		Kind: StepTurned, Seat: in.Member, Told: []string{in.Member},
		From: set.From, To: in.Face, Die: in.Index + 1, Roll: slices.Clone(roll.Roll),
	}, sight{viewer: in.Member}); err != nil {
		return nil, err
	}
	compared := Step{
		Kind: StepCompared, Seat: in.Member, RecordOnly: true,
		Total: roll.Total, Scores: scores, Beaten: beaten,
	}
	if topic := w.data.Settings.CaughtTopic; topic != "" && len(beaten) > 0 {
		compared.Note = &StepNote{Topic: topic, Subject: in.Member, Holders: slices.Clone(beaten)}
	}
	if err := w.stepFor(compared, sight{}); err != nil {
		return nil, err
	}
	for _, member := range beaten {
		if isGuard(w.data.Settings, member) {
			continue
		}
		if err := w.stepFor(Step{
			Kind: StepSpotted, Seat: in.Member, Spotter: member, Told: []string{member},
			Shareable: w.data.Settings.Sharing == "",
			// the one step that can be shared with friends, so its view is the
			// public one: it holds no flag of the spotter's own.
		}, sight{}); err != nil {
			return nil, err
		}
	}

	return &TurnOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// compare scores every other seat against a cheat total: a seat's watch roll
// when it has one, else its passive Perception. A seat whose score is higher
// than the total beats it; a tie goes to the cheater.
func (w *work) compare(ctx context.Context, in *TurnInput, total int) ([]SeatScore, []string, error) {
	var scores []SeatScore
	var beaten []string
	for _, seat := range w.data.Table.Seats {
		member := string(seat)
		if member == in.Member {
			continue
		}
		score := SeatScore{Member: member, Source: "watch"}
		if held, ok := w.data.Watch[member]; ok {
			score.Score = held.Total
		} else {
			passive, err := in.Checker.Passive(ctx, member)
			if err != nil {
				return nil, nil, fmt.Errorf("tableplay: %s passive Perception: %w", member, err)
			}
			score.Score, score.Source = passive, "passive"
		}
		scores = append(scores, score)
		if score.Score > total {
			beaten = append(beaten, member)
		}
	}

	return scores, beaten, nil
}

// allowedCheat is the first cheat the table allows, and whether it allows one.
func allowedCheat(settings Settings) (Cheat, bool) {
	for _, name := range settings.Cheats {
		for _, c := range settings.Game.Cheats {
			if c.Name == name && c.Kind == cheatKindTurn {
				return c, true
			}
		}
	}

	return Cheat{}, false
}

// needsChecker is the first act of every verb that plays guards on: when the
// game defines any way that watches and no Checker was given, the verb is
// refused (ErrNilInput) before anything rolls. Checking only when a watching
// guard's turn came would refuse after the guards ahead of him had rolled,
// and a refusal must not consume randomness.
func (w *work) needsChecker(checker Checker) error {
	if checker != nil {
		return nil
	}
	for _, name := range slices.Sorted(maps.Keys(w.data.Settings.Game.Ways)) {
		if w.data.Settings.Game.Ways[name].Watch != nil {
			return fmt.Errorf("%w: way %q, which watches, and no Checker was given", ErrNilInput, name)
		}
	}

	return nil
}

// guardWatches is a guard's watch for the hand, asked before his first roll:
// when the way he plays watches (always, or the pot at this moment is at least
// the way's number) his Perception is rolled through the Checker, the seam a
// player's Watch rolls through, and that roll is his score at a compare.
// WHO IS TOLD: no one. The watched step is record only; the guard has no
// screen, and nobody learns from step kinds or counts which guards watch.
func (w *work) guardWatches(ctx context.Context, guard string, way Way, pot int, checker Checker) error {
	def, authored := w.data.Settings.Game.Ways[way]
	if !authored || def.Watch == nil || !def.Watch.watches(pot) {
		return nil
	}
	if _, watching := w.data.Watch[guard]; watching {
		return nil
	}
	if checker == nil {
		return fmt.Errorf("%w: guard %s plays way %q, which watches, and no Checker was given", ErrNilInput, guard, way)
	}
	score, err := checker.RollSkill(ctx, &SkillAsk{Member: guard, Skill: "perception"})
	if err != nil {
		return fmt.Errorf("tableplay: guard %s watches: %w", guard, err)
	}
	if w.data.Watch == nil {
		w.data.Watch = map[string]Score{}
	}
	w.data.Watch[guard] = Score{Total: score.Total, Roll: slices.Clone(score.Roll)}

	return w.stepFor(Step{
		Kind: StepWatched, Seat: guard, RecordOnly: true,
		Total: score.Total, Roll: slices.Clone(score.Roll),
	}, sight{})
}
