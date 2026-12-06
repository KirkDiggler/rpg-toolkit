// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// tableturn.go is A CREATURE'S SEAT AT A TABLE GAME, PLAYED FROM HIS OWN
// MACHINE (rpg-project#1562, ruling 21 on rpg-project#851).
//
// The table referees and rolls for every seat. When a seat is a creature's, the
// table asks him by stepping his machine on one of two beats
// ([TableBeatDealt], [TableBeatRolled]); the step that fires picks a list,
// as `barred` does, and the picked row answers with a TABLE MOVE
// ([behavior.Move]): keep, turn, watch. The table hands the numbers his rows
// test with the `number` condition (dice showing, turns left, the pot).
//
// IT IS NOT A WORLD OPPORTUNITY. Where a bump or a hail runs a pick as an
// action ([Encounter.reactAsOpportunity] -> runIntents), this runs none: the
// machine steps, its state changes, one row is picked, and the move is
// RETURNED to the caller, not executed here. No clock is spent, no act is
// opened, nothing in the world moves, and every beat it writes is told to
// nobody: the record alone keeps that he was asked, what he saw and which row
// answered. That is the law that asking tells nobody.
//
// THE ENCOUNTER LEARNS NO DICE RULE. The move's words come back verbatim; the
// rulebook that owns the game turns them into dice.

// TableTurnInput is one ask of one creature's machine at a table game.
type TableTurnInput struct {
	// Creature is the seat's creature.
	Creature MemberID
	// Beat is the question: [TableBeatDealt] or [TableBeatRolled].
	Beat machine.Beat
	// Die is the caller's die: the pick is rolled with it, and the encounter
	// rolls nothing of its own. Required.
	Die behavior.Die
	// Numbers are the numbers the asker hands this ask, by name: what a row's
	// `number` condition compares. Nil is none. The map is copied.
	Numbers map[string]int
}

// TableTurnOutput is what the creature's machine answered.
type TableTurnOutput struct {
	// Move is the picked row's move, verbatim; nil when the creature gave no
	// answer, and then [TableTurnOutput.Why] says why.
	Move *behavior.Move
	// Why is, when there is no move, the reason in a few words: the creature has
	// no machine, no step of its state listens for the beat, or no row of the
	// picked list applies. Empty when there is a move.
	Why string
}

// TableTurn steps one creature's machine on a table beat and returns the move
// the picked row makes. It spends no clock, runs nothing in the world and
// tells nobody; the state change, the symbols of the list and the pick are
// written as record-only beats.
//
// THE DIE IS ROLLED ONLY WHEN A STEP FIRES AND A ROW IS ELIGIBLE, so a creature
// nobody listens for consumes no die: the caller's seeded stream moves only
// when he answers.
//
// Errors: ErrNilInput (no input, or no die), ErrBadAnswer (a beat that is not a
// table beat, or a blank number name), ErrNotMember, or an error from the
// machine or the pick, in which case nothing is recorded.
func (e *Encounter) TableTurn(in *TableTurnInput) (*TableTurnOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("table turn: %w", ErrNilInput)
	}
	if in.Die == nil {
		return nil, fmt.Errorf("table turn: a die is required: %w", ErrNilInput)
	}
	if !isTableBeat(in.Beat) {
		return nil, fmt.Errorf("table turn: this door asks the beats %q and %q, and %q was asked: %w",
			TableBeatDealt, TableBeatRolled, in.Beat, ErrBadAnswer)
	}
	creature, ok := e.members[in.Creature]
	if !ok {
		return nil, fmt.Errorf("table turn: %q is not a member of this encounter: %w", in.Creature, ErrNotMember)
	}
	for name := range in.Numbers {
		if name == "" {
			return nil, fmt.Errorf("table turn: a handed number has no name: %w", ErrBadAnswer)
		}
	}
	if creature.behaviors == nil || len(creature.behaviors.input.Instances) == 0 {
		return &TableTurnOutput{Why: "the creature has no machine"}, nil
	}
	facts, err := e.factsFor(in.Creature)
	if err != nil {
		return nil, fmt.Errorf("table turn: %w", err)
	}
	facts.Numbers = maps.Clone(in.Numbers)

	now := uint64(e.clock.ToData().HighWater)
	env := e.envFor(in.Creature)
	env.event = tickEv{Round: now}
	chosen, err := creature.behaviors.composer.Decide(context.Background(), &behavior.DecideInput{
		On: in.Beat, Event: env.event, Env: env, Now: now, Facts: facts, Temper: creature.Temper, Die: in.Die,
	})
	if err != nil {
		return nil, fmt.Errorf("table turn: %w", err)
	}
	if env.err != nil {
		return nil, fmt.Errorf("table turn: %w", env.err)
	}

	// THE STEP IS TOLD TO NOBODY. A transition is true the moment it fires, so
	// the state change is written whether or not a row then answers.
	previous := e.silentSteps
	e.silentSteps = true
	err = e.behaviorStepped(creature, chosen.Steps, "", now)
	e.silentSteps = previous
	if err != nil {
		return nil, fmt.Errorf("table turn: %w", err)
	}

	if chosen.Pick == nil {
		return &TableTurnOutput{Why: "no step of its state picks a list on " + string(in.Beat)}, nil
	}
	if chosen.Pick.Answer.Move == nil {
		return &TableTurnOutput{Why: "no row of the list " + string(chosen.Pick.Key) + " applies"}, nil
	}

	// THE SYMBOLS FIRST, then the pick: both record-only. The state named is the
	// one he was in when he was asked, the step's own `from`.
	list := chosen.Pick.Key
	var rows []Answer
	for _, bound := range creature.behaviors.input.Instances {
		if bound.Instance.ID == chosen.Instance {
			rows = bound.Instance.Table[list]
		}
	}
	source := answerSource{Routine: chosen.Instance, List: list, Named: true, From: 0, Count: len(rows)}
	if state, err := creature.behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: chosen.Instance}); err == nil {
		source.State = state.State
	}
	for _, step := range chosen.Steps {
		if step.ID == chosen.Instance && step.Step.From != "" {
			source.State = step.Step.From
		}
	}
	if err := e.describeTableFrom(in.Creature, "", list, rows, creature.Temper, now, []answerSource{source}); err != nil {
		return nil, fmt.Errorf("table turn: %w", err)
	}
	body := answeredBeatBody(answeredBy{creature: in.Creature, numbers: in.Numbers, source: &source}, chosen.Pick)
	body["asked"] = string(in.Beat)
	if err := e.appendAnsweredPayload(body, nil, now); err != nil {
		return nil, fmt.Errorf("table turn: %w", err)
	}

	return &TableTurnOutput{Move: moveFromData(moveDataFrom(chosen.Pick.Answer.Move))}, nil
}

// stateAudience is who is told a creature's state change: everyone in the
// roster, except while a table turn steps it, when nobody is.
func (e *Encounter) stateAudience(id MemberID) []MemberID {
	if e.silentSteps {
		return nil
	}

	return e.audienceFor(subjectBeat, id)
}

// roleStateAudience is who is told a role's state change: the creature, and
// nobody while a table turn steps it.
func (e *Encounter) roleStateAudience(id MemberID) []MemberID {
	if e.silentSteps {
		return nil
	}

	return []MemberID{id}
}
