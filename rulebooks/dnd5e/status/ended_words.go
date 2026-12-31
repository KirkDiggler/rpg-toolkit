// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"

	effects "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// EndedWordsInput is one ending to word: the status that ended, why it ended
// (its Gone.Why, a reason this package or the leaf writes), and, for a status
// a giving ended ([ReasonGiven]), the id of the status whose giving ended it.
type EndedWordsInput struct {
	// Status is the id of the status that ended. Required: a status may word
	// a reason its own way ([endedWordsOf]).
	Status string

	// Why is the reason it ended with. Required.
	Why effects.Value

	// GivenBy is the id of the status given that ended it, for Why
	// [ReasonGiven] only; empty when that was not said, which reads the plain
	// line.
	GivenBy string
}

// EndedWordsOutput is an ending's words.
type EndedWordsOutput struct {
	// Words is why the status ended, in the player's words: a clause that
	// reads after "<Title> ended: " for its holder and for anyone who saw
	// it, so it speaks of "its holder" and never "you". Shown as given and
	// never branched on; the reason id stays beside it.
	Words string
}

// endedWords is every reason's line: the rulebook's [reasons] and the
// leaf's own ([leafReasons]). It is the one place an ending's reason is
// worded; a reason with no line here fails [Game.EndedWords] and the sweep
// that holds every reason to a line. A world status ends only with these
// reasons (an author's ends_on words compile to them), so these lines word
// its endings too.
var endedWords = map[effects.Value]string{
	ReasonRunEnded:            "the run ended",
	ReasonRested:              "its holder rested",
	ReasonFightStarted:        "a fight began",
	ReasonFightEnded:          "the fight ended",
	ReasonRelocated:           "its holder was moved elsewhere",
	ReasonNextTurn:            "its holder's next turn began",
	ReasonDroppedToZero:       "its holder dropped to 0 hit points",
	ReasonDamaged:             "its holder took damage",
	ReasonExpired:             "its time ran out",
	ReasonConsumed:            "it was used up",
	ReasonDeparted:            "its holder left the run",
	ReasonRecast:              "a new casting took its place",
	ReasonMembersEmpty:        "nothing it kept up remains",
	ReasonNoCombatActivity:    "its holder neither attacked nor was hurt since their last turn",
	ReasonStoodUp:             "its holder stood up",
	ReasonCured:               "its holder was cured",
	ReasonBroken:              "its holder broke it",
	ReasonGiven:               "something given to its holder ended it",
	ReasonSaved:               "its holder threw it off with a saving throw",
	ReasonSaveFailed:          "its holder failed a saving throw",
	ReasonConcentrationBroken: "the concentration keeping it up ended",
	ReasonLetGo:               "the one keeping it up let go",
	ReasonDoused:              "it was put out with water",

	effects.Emptied:  "what it ran on ran out",
	effects.ByRule:   "it ended by its own rule",
	effects.Ended:    "something ended it",
	effects.Replaced: "a new one took its place",
	effects.Done:     "it did what it does",
}

// endedWordsOf words a reason one rulebook status's own way, where the
// line in [endedWords] would say less: Frenzied ends when nothing else
// carries its link, and the one thing that does is the rage it came with.
// Each key is a rulebook status and each reason one [endedWords] has; the
// tests hold both.
var endedWordsOf = map[string]map[effects.Value]string{
	"frenzied": {ReasonMembersEmpty: "the rage it came with ended"},
}

// EndedWords is why a status ended, in words ([EndedWordsOutput.Words]):
// the status's own line for the reason when it has one ([endedWordsOf]),
// else the reason's line ([endedWords]). A status a giving ended is worded
// from the given status's title as g has it, a world status's author's name
// included ("Feasted was given to its holder"), so no reader builds words
// from an id.
//
// It never falls back to the id. Errors: a nil input; no Status; no Why; a
// Why with no words; a GivenBy on a Why other than [ReasonGiven]; a GivenBy
// g does not have or cannot say ([Game.SayGiven]'s refusal).
func (g *Game) EndedWords(in *EndedWordsInput) (*EndedWordsOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("ended words: no ending to word")
	}
	if in.Status == "" {
		return nil, fmt.Errorf("ended words: no status for reason %q", in.Why)
	}
	if in.Why == "" {
		return nil, fmt.Errorf("ended words: status %q ended with no reason", in.Status)
	}
	if in.GivenBy != "" {
		if in.Why != ReasonGiven {
			return nil, fmt.Errorf("ended words: status %q ended %q, not by a giving, yet names %q as given",
				in.Status, in.Why, in.GivenBy)
		}
		said, err := g.SayGiven(in.GivenBy)
		if err != nil {
			return nil, fmt.Errorf("ended words: status %q ended by giving %q: %w", in.Status, in.GivenBy, err)
		}
		return &EndedWordsOutput{Words: said.Name + " was given to its holder"}, nil
	}
	if words, ok := endedWordsOf[in.Status][in.Why]; ok {
		return &EndedWordsOutput{Words: words}, nil
	}
	words, ok := endedWords[in.Why]
	if !ok {
		return nil, fmt.Errorf("ended words: status %q ended %q, a reason with no words", in.Status, in.Why)
	}
	return &EndedWordsOutput{Words: words}, nil
}
