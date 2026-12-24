// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// status_move_swing.go is a step on the statuses path stopped inside an
// opportunity attack's swing: an offer made during the swing that the
// door's chooser ([MovementInput.Chooser]) does not answer (a seated
// bystander's Warding Flare) pauses the swing, and the step with it. The
// swing resumes where it stopped; then the step's other swings and its
// other reactors are carried on, and the step lands once, on the resume.

// machineMovementSwingStatus is a step on the statuses path paused inside
// one of its swings.
const machineMovementSwingStatus = "movement.status_swing"

func init() {
	resumers[machineMovementSwingStatus] = resumeMovementSwingStatus
}

// swingThen is what a step does once its swings are done: raise the
// step at its remaining reactors, or finish.
type swingThen string

const (
	// thenReact goes on with the step's remaining reactors.
	thenReact swingThen = "react"
	// thenDone finishes the step (an answered opportunity's swing).
	thenDone swingThen = "done"
)

// then carries the step on after its swings, as then says.
func (st *statusMove) then(ctx context.Context, then swingThen) (Step, error) {
	if then == thenReact {
		return st.react(ctx)
	}
	return Done{Outcome: st.outcome()}, nil
}

// frozenSwing is one swing, as frozen.
type frozenSwing struct {
	Reactor string     `json:"reactor"`
	Target  string     `json:"target"`
	By      heldSource `json:"by"`
}

// frozenMovementSwingStatus is the step stopped inside a swing: the step,
// the reactors still to hear it and their answers, the swing in hand and
// the swings after it, the attack each reactor swings, and the swing's
// own frozen pause. The reactions that settled before were told with the
// pause and are not kept.
type frozenMovementSwingStatus struct {
	Mover     string                              `json:"mover"`
	MoverKind string                              `json:"mover_kind,omitempty"`
	From      spatial.Position                    `json:"from"`
	To        spatial.Position                    `json:"to"`
	Reactors  []string                            `json:"reactors,omitempty"`
	Next      int                                 `json:"next"`
	Answers   map[string]frozenReaction           `json:"answers,omitempty"`
	Prevented bool                                `json:"prevented,omitempty"`
	Asked     bool                                `json:"asked,omitempty"`
	Swings    []frozenSwing                       `json:"swings"`
	Attacks   map[string]combatActions.Definition `json:"attacks"`
	Then      swingThen                           `json:"then"`
	Inner     json.RawMessage                     `json:"inner"`
}

// freezeSwing turns swings[0]'s paused swing into the step's pause. Kind,
// ask and price are the swing's. What settled (the swings before it, the
// paused swing's own hit, every player asked so far) rides the pause, told
// now, once; the step is not reported moved until it lands.
//
// Errors: a state that cannot be written ([ErrBadFrozen]).
func (st *statusMove) freezeSwing(swings []pendingSwing, then swingThen, inner Pause) (Step, error) {
	m := st.m
	f := frozenMovementSwingStatus{
		Mover: string(m.in.Mover), MoverKind: m.in.MoverKind, From: m.in.From, To: m.in.To,
		Reactors: st.reactors, Next: st.next, Answers: map[string]frozenReaction{},
		Prevented: st.prevented, Asked: st.stepAsked || len(st.asked) > 0,
		Attacks: map[string]combatActions.Definition{}, Then: then, Inner: inner.Frozen,
	}
	for _, s := range swings {
		f.Swings = append(f.Swings, frozenSwing{Reactor: s.reactor, Target: s.target, By: s.by})
		f.Attacks[s.reactor] = st.chooser.attacks[s.reactor].Clone()
	}
	if m.in.Reactions != nil {
		for _, id := range st.reactors[st.next:] {
			if d, answer := m.in.Reactions.AttackFor(id); answer != ReactionNone {
				f.Answers[id] = frozenReaction{Definition: d, Answer: answer}
			}
		}
	}
	raw, err := writeFrozen(machineMovementSwingStatus, inner.Kind, f)
	if err != nil {
		return nil, err
	}
	settled := st.outcome()
	settled.From, settled.To = spatial.Position{}, spatial.Position{}
	settled.Reactions = append([]ReactionOutcome(nil), st.reactions...)
	if struck, ok := inner.settled.(StrikeOutcome); ok {
		one := swings[0]
		settled.Reactions = append(settled.Reactions, st.reactionOf(one, st.chooser.attacks[one.reactor], struck))
	}
	var told Outcome
	if len(settled.Reactions) > 0 || len(settled.Asked) > 0 {
		told = settled
	}
	return Pause{Kind: inner.Kind, Ask: inner.Ask, Cost: inner.Cost, Frozen: raw,
		settled: told, followUps: inner.followUps}, nil
}

// resumeMovementSwingStatus takes a step paused inside a swing up again:
// the swing resumes with the answer, through the one table.
//
// Errors: a blob this build cannot read ([ErrBadFrozen]); the swing's
// resume.
func resumeMovementSwingStatus(h frozenHeader, in *ResumeInput) (Machine, error) {
	var f frozenMovementSwingStatus
	if err := decodeState(h, &f); err != nil {
		return nil, err
	}
	if f.Mover == "" || len(f.Swings) == 0 || f.Next < 0 || f.Next > len(f.Reactors) ||
		(f.Then != thenReact && f.Then != thenDone) {
		return nil, fmt.Errorf("%w: invalid opportunity swing on the statuses path", ErrBadFrozen)
	}
	swing, err := resumeInner(f.Inner, in, machineStrikeStatus)
	if err != nil {
		return nil, err
	}
	return &statusSwingResumed{frozen: f, swing: swing, roller: in.Roller, chooser: in.Chooser}, nil
}

// statusSwingResumed is a step resumed inside a swing.
type statusSwingResumed struct {
	frozen  frozenMovementSwingStatus
	swing   Machine
	roller  dice.Roller
	chooser StatusChooser
}

// doorShape is the statuses path: the pause was made there.
func (r *statusSwingResumed) doorShape() doorShape { return shapeStatuses }

// Start carries the paused swing on, then the step.
//
// Errors: a cast holding no statuses ([ErrBadFrozen]).
func (r *statusSwingResumed) Start(_ context.Context, cast *Participants) (Step, error) {
	if cast.courier == nil {
		return nil, fmt.Errorf("%w: a swing paused on the statuses path resumed over a cast holding none", ErrBadFrozen)
	}
	f := r.frozen
	m := &movementMachine{
		in: &MovementInput{
			Mover: encounter.MemberID(f.Mover), MoverKind: f.MoverKind, From: f.From, To: f.To,
			Reactions: storedReactionAttacks(f.Answers), Roller: r.roller, Chooser: r.chooser,
		},
		cast: cast,
	}
	st := &statusMove{
		m: m, reactors: f.Reactors, next: f.Next, prevented: f.Prevented, stepAsked: f.Asked,
		chooser: &reactionChooser{reactions: m.in.Reactions, attacks: map[string]combatActions.Definition{}},
	}
	for id, d := range f.Attacks {
		st.chooser.attacks[id] = d
	}
	swings := make([]pendingSwing, len(f.Swings))
	for i, s := range f.Swings {
		swings[i] = pendingSwing{reactor: s.Reactor, target: s.Target, by: s.By}
	}
	return st.swingWith(r.swing, swings, f.Then), nil
}
