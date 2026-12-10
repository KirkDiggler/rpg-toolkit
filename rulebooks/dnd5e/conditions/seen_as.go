// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// SeenAsInput is a creature's held conditions, in the order they were given.
type SeenAsInput struct {
	Conditions []dnd5eEvents.ConditionBehavior
}

// SeenDoing is one thing a held status says its holder's body does: the activity
// id and the name of the status that says so.
type SeenDoing struct {
	Activity string
	Source   string
}

// SeenDrawn is one thing drawn on the holder's body: the visual id and the names
// of every held status that draws it, in the order they were given.
type SeenDrawn struct {
	Visual  string
	Sources []string
}

// SeenAsOutput is how a creature is seen, from everything it holds.
type SeenAsOutput struct {
	// Body is every held status that says what the body does, the one that plays
	// first: the one given LAST. When it ends, the next one plays again, so the
	// rest wait behind it in the order they would play. Empty when no held
	// status says what the body does.
	Body []SeenDoing
	// Drawn is everything drawn on the body, each visual once, naming the
	// statuses that draw it, in the order first given. Empty when nothing is.
	Drawn []SeenDrawn
}

// SeenAs answers how a creature is seen, from the conditions it holds: the one
// thing its body does (the status given last plays; when it ends the earlier one
// plays again) and everything drawn on it (each once, naming the statuses). The
// held list is in the order conditions were given, kept through a save and a
// load, so the order is read from it and nothing is stored but the conditions.
// It is worked out each time it is asked.
//
// Errors: a nil input, a nil condition or ref (CodeInvalidArgument), an
// unregistered ref (wrapping [ErrUnknownCondition]), and a seen_as part that is
// not exactly one valid kind.
func SeenAs(in *SeenAsInput) (*SeenAsOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "seen as requires input")
	}
	out := &SeenAsOutput{}
	var given []SeenDoing
	for _, condition := range in.Conditions {
		if condition == nil || condition.Ref() == nil {
			return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "seen as requires a condition with a ref")
		}
		if _, err := lookup(condition.Ref().String()); err != nil {
			return nil, err
		}
		name, outputs := heldOutputs(condition)
		for _, output := range outputs {
			answer, err := dndfx.SeenAsOf(&dndfx.SeenAsInput{Output: output})
			if err != nil {
				return nil, err
			}
			if answer.Does != "" {
				given = append(given, SeenDoing{Activity: answer.Does, Source: name})
			}
			if answer.Drawn != "" {
				out.Drawn = drawn(out.Drawn, answer.Drawn, name)
			}
		}
	}
	// The one given last plays first.
	slices.Reverse(given)
	out.Body = given
	return out, nil
}

// drawn adds one drawing, once per visual, naming each status that draws it once.
func drawn(all []SeenDrawn, visual, source string) []SeenDrawn {
	for i := range all {
		if all[i].Visual == visual {
			if !slices.Contains(all[i].Sources, source) {
				all[i].Sources = append(all[i].Sources, source)
			}
			return all
		}
	}
	return append(all, SeenDrawn{Visual: visual, Sources: []string{source}})
}
