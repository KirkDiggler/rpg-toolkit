// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// TakenAwayInput is one condition a sheet holds, asked what it takes away
// from its holder.
type TakenAwayInput struct {
	Condition dnd5eEvents.ConditionBehavior
}

// TakenAwayOutput is everything the condition takes away while held, each
// once, in the order its parts list it. Empty means it takes nothing away.
type TakenAwayOutput struct {
	Taken []dndfx.Taken
}

// TakenAway answers what one held condition takes away from its holder: the
// union of its current cannot parts. Nothing is cached; a removed condition is
// simply no longer asked.
//
// Errors: a nil input, a nil condition or a nil ref (CodeInvalidArgument), an
// unregistered ref (wrapping [ErrUnknownCondition]), and a cannot part whose
// list is empty, unknown or repeated.
func TakenAway(in *TakenAwayInput) (*TakenAwayOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "taken away requires input")
	}
	if in.Condition == nil || in.Condition.Ref() == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "taken away requires a condition with a ref")
	}
	if _, err := lookup(in.Condition.Ref().String()); err != nil {
		return nil, err
	}
	_, outputs := heldOutputs(in.Condition)
	out := &TakenAwayOutput{}
	for _, output := range outputs {
		answer, err := dndfx.CannotOf(&dndfx.CannotInput{Output: output})
		if err != nil {
			return nil, err
		}
		for _, what := range answer.Taken {
			if !slices.Contains(out.Taken, what) {
				out.Taken = append(out.Taken, what)
			}
		}
	}
	return out, nil
}

// CannotMoveInput is a creature's held conditions.
type CannotMoveInput struct {
	Conditions []dnd5eEvents.ConditionBehavior
}

// CannotMoveOutput says whether the creature may not move by its own will,
// and what forbids it.
type CannotMoveOutput struct {
	// CannotMove is true when any held condition takes moving away.
	CannotMove bool
	// Sources are the names of the held conditions that take it away, in the
	// order the sheet holds them. Empty when the creature may move.
	Sources []string
}

// CannotMove is the ONE question asked of a creature for whether it may move
// by its own will: every held condition that takes moving away, by name. A
// creature holding nothing may move. It is worked out from the held
// conditions each time it is asked; nothing is stored but the conditions.
//
// It says nothing about moves made ON the creature (a push, a carry): those
// are not its own and are not taken.
//
// Errors: a nil input, or whatever [TakenAway] refuses for a held condition.
func CannotMove(in *CannotMoveInput) (*CannotMoveOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "cannot move requires input")
	}
	sources, err := takenBy(in.Conditions, dndfx.TakenMove)
	if err != nil {
		return nil, err
	}
	return &CannotMoveOutput{CannotMove: len(sources) > 0, Sources: sources}, nil
}

// takenBy is the names of the held conditions that take one thing away, in
// the order the sheet holds them; nil when none does.
func takenBy(held []dnd5eEvents.ConditionBehavior, what dndfx.Taken) ([]string, error) {
	var sources []string
	for _, condition := range held {
		taken, err := TakenAway(&TakenAwayInput{Condition: condition})
		if err != nil {
			return nil, err
		}
		if slices.Contains(taken.Taken, what) {
			name, _ := heldOutputs(condition)
			sources = append(sources, name)
		}
	}
	return sources, nil
}

// CannotActInput is a creature's held conditions.
type CannotActInput struct {
	Conditions []dnd5eEvents.ConditionBehavior
}

// CannotActOutput says whether the creature may not act, and what forbids it.
type CannotActOutput struct {
	// CannotAct is true when any held condition takes acting away: its holder
	// takes no action, bonus action or reaction of its own.
	CannotAct bool
	// Sources are the names of the held conditions that take it away, in the
	// order the sheet holds them. Empty when the creature may act.
	Sources []string
}

// CannotAct is the ONE question asked of a creature for whether it may act:
// every held condition that takes acting away, by name. Moving is separate
// ([CannotMove]). Worked out from the held conditions each time it is asked.
//
// Errors: a nil input, or whatever [TakenAway] refuses for a held condition.
func CannotAct(in *CannotActInput) (*CannotActOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "cannot act requires input")
	}
	sources, err := takenBy(in.Conditions, dndfx.TakenAct)
	if err != nil {
		return nil, err
	}
	return &CannotActOutput{CannotAct: len(sources) > 0, Sources: sources}, nil
}

// CannotNoticeInput is a creature's held conditions.
type CannotNoticeInput struct {
	Conditions []dnd5eEvents.ConditionBehavior
}

// CannotNoticeOutput says whether the creature perceives nothing, and what
// forbids it.
type CannotNoticeOutput struct {
	// CannotNotice is true when any held condition takes noticing away: its
	// holder perceives nothing of what happens around it; it neither sees nor
	// hears.
	CannotNotice bool
	// Sources are the names of the held conditions that take it away, in the
	// order the sheet holds them. Empty when the creature may notice.
	Sources []string
}

// CannotNotice is the ONE question asked of a creature for whether it may
// notice: every held condition that takes noticing away, by name. Worked out
// from the held conditions each time it is asked.
//
// Errors: a nil input, or whatever [TakenAway] refuses for a held condition.
func CannotNotice(in *CannotNoticeInput) (*CannotNoticeOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "cannot notice requires input")
	}
	sources, err := takenBy(in.Conditions, dndfx.TakenNotice)
	if err != nil {
		return nil, err
	}
	return &CannotNoticeOutput{CannotNotice: len(sources) > 0, Sources: sources}, nil
}

// CannotSpeakInput is a creature's held conditions.
type CannotSpeakInput struct {
	Conditions []dnd5eEvents.ConditionBehavior
}

// CannotSpeakOutput says whether the creature may not speak, and what forbids it.
type CannotSpeakOutput struct {
	// CannotSpeak is true when any held condition takes speaking away: its
	// holder cannot say a line and cannot answer one.
	CannotSpeak bool
	// Sources are the names of the held conditions that take it away, in the
	// order the sheet holds them. Empty when the creature may speak.
	Sources []string
}

// CannotSpeak is the ONE question asked of a creature for whether it may
// speak: every held condition that takes speaking away, by name. Worked out
// from the held conditions each time it is asked.
//
// Errors: a nil input, or whatever [TakenAway] refuses for a held condition.
func CannotSpeak(in *CannotSpeakInput) (*CannotSpeakOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "cannot speak requires input")
	}
	sources, err := takenBy(in.Conditions, dndfx.TakenSpeak)
	if err != nil {
		return nil, err
	}
	return &CannotSpeakOutput{CannotSpeak: len(sources) > 0, Sources: sources}, nil
}
