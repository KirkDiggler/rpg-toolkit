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

	// Inert is why the status that ended was held inert ([InertOf]), for a
	// held world status whose entry left the list, changed, broke, or whose
	// name the rulebook took: such a status keeps its link, so it still
	// truly ends (its holder departs, the concentration keeping its link up
	// breaks), though the game may no longer have it. Empty for a status
	// that plays.
	Inert InertReason

	// Told is what the copy that ended carries of being told
	// ([TellingOf]): [ToldNever] for a copy of a status no player is told
	// of, which is never worded. Read for a copy held inert whose entry no
	// longer plays it (gone, broken, clashing), which only the copy can
	// say; a status that plays, and a changed one, is asked of g
	// ([Game.Quiet]). Empty, or ToldNever.
	Told Telling
}

// EndedWordsOutput is an ending's words.
type EndedWordsOutput struct {
	// Words is why the status ended, in the player's words: a clause that
	// reads after "<Title> ended: " for its holder and for anyone who saw
	// it, so it speaks of "its holder" and never "you". Shown as given and
	// never branched on; the reason id stays beside it.
	Words string
}

// endedWords is every reason's line: the rulebook's [reasons], the
// host's ([hostReasons]) and the leaf's own ([leafReasons]). It is the one
// place an ending's reason is worded; a reason with no line here fails
// [Game.EndedWords] and the sweep that holds every reason to a line. A
// world status ends only with these reasons (an author's ends_on words
// compile to them), so these lines word its endings too.
//
// A reason one status hands on to the statuses it ends (a lasting spell's
// [WhyAsEnded], a kept record's [keptPassesOn]) is read on its targets, so
// its line names no holder: "a rest ended it" is true of the caster who
// rested and of the ally whose Bless went with the spell. next_turn is a
// holder's next turn in a fight, one world round outside one, and a
// keeper's next turn on a kept record's receivers: "a round passed" is
// true of all three.
var endedWords = map[effects.Value]string{
	ReasonRunEnded:            "the run ended",
	ReasonRested:              "a rest ended it",
	ReasonFightStarted:        "a fight began",
	ReasonFightEnded:          "the fight ended",
	ReasonLeftFight:           "its holder was out of the fight",
	ReasonRelocated:           "its holder was moved elsewhere",
	ReasonNextTurn:            "a round passed",
	ReasonDroppedToZero:       "its holder dropped to 0 hit points",
	ReasonDamaged:             "its holder took damage",
	ReasonExpired:             "its time ran out",
	ReasonConsumed:            "it was used up",
	ReasonDeparted:            "the one holding or keeping it left the run",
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

	ReasonClosed:    "its place was closed",
	ReasonRestarted: "its giving was made again, leaving its holder out",

	effects.Emptied:  "what it ran on ran out",
	effects.ByRule:   "it ended by its own rule",
	effects.Ended:    "something ended it",
	effects.Replaced: "a new one took its place",
	effects.Done:     "it did what it does",
}

// endedWordsOf words a reason one rulebook status's own way, where the
// line in [endedWords] would say less or would not be true of it:
//   - Frenzied ends when nothing else carries its link, and the one thing
//     that does is the rage it came with;
//   - concentrating's "lost" ending writes damaged but fires on a failed
//     concentration save, so damage alone did not end it;
//   - hidden and helped are used up by their holder's attack (Help's
//     attack form: helped is given only by it today, and Help's ability
//     check form would need its own line);
//   - surprised's turn end is its holder's first turn ending, not a time
//     running out, and yet_to_act's turn start is that first turn, not a
//     round passing.
//
// Each key is a rulebook status and each reason one [endedWords] has; the
// tests hold both.
var endedWordsOf = map[string]map[effects.Value]string{
	"frenzied":      {ReasonMembersEmpty: "the rage it came with ended"},
	"concentrating": {ReasonDamaged: "its holder failed to keep concentrating"},
	"hidden":        {ReasonConsumed: "its holder attacked"},
	"surprised":     {ReasonExpired: "its holder's first turn ended"},
	"helped":        {ReasonConsumed: "its holder attacked"},
}

// EndedWords is why a status ended, in words ([EndedWordsOutput.Words]):
// the status's own line for the reason when it has one ([endedWordsOf]),
// else the reason's line ([endedWords]). A status a giving ended is worded
// from the given status's title as g has it, a world status's author's name
// included ("Feasted was given to its holder"), so no reader builds words
// from an id.
//
// A status held inert ([EndedWordsInput.Inert]) is worded by the reason's
// line alone: a status's own line is the rulebook status's, and an inert
// copy plays none of it, so it takes none of its words. The name it is
// shown under is its holder's to say: an inert status is titled by its id
// ([Game.Load]), as [WhyNoLongerKnown] names it.
//
// A status no player is told of ([Game.Quiet]; for a copy held inert,
// what it carries, handed in as Told) is never worded: it fails with
// [ErrQuiet], and a host asks [Game.QuietHeld] of the copy first. One that ended
// because such a status was given is worded by the reason's line, without
// the given status's name.
//
// It never falls back to the id. Errors: a nil input; no Status; a Status g
// does not have and that is not held inert ([Game.Has]: a typo would lose
// the status's own line); an Inert that is no [InertReason]; no
// Why; a Why with no words; a GivenBy on a Why other than [ReasonGiven]; a
// GivenBy g does not have, cannot say, or that has no title.
func (g *Game) EndedWords(in *EndedWordsInput) (*EndedWordsOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("ended words: no ending to word")
	}
	if in.Status == "" {
		return nil, fmt.Errorf("ended words: no status for reason %q", in.Why)
	}
	if in.Told != "" && in.Told != ToldNever {
		return nil, fmt.Errorf("ended words: status %q: told cannot be %q: it is %q or left out", in.Status, in.Told, ToldNever)
	}
	if in.Inert != "" {
		if _, ok := inertDetails[in.Inert]; !ok {
			return nil, fmt.Errorf("ended words: status %q is held inert for %q, no reason a status loads inert", in.Status, in.Inert)
		}
	} else if !g.Has(in.Status) {
		return nil, fmt.Errorf("ended words: status %q is not one this game has, nor held inert", in.Status)
	}
	if g.endedQuiet(in) {
		return nil, fmt.Errorf("ended words: status %q: %w", in.Status, ErrQuiet)
	}
	if in.Why == "" {
		return nil, fmt.Errorf("ended words: status %q ended with no reason", in.Status)
	}
	if in.GivenBy != "" && in.Why != ReasonGiven {
		return nil, fmt.Errorf("ended words: status %q ended %q, not by a giving, yet names %q as given",
			in.Status, in.Why, in.GivenBy)
	}
	// A giving of a status no player is told of is said by the reason's
	// line alone: its name would tell it.
	if in.GivenBy != "" && !g.Quiet(in.GivenBy) {
		title, err := g.titleOf(in.GivenBy)
		if err != nil {
			return nil, fmt.Errorf("ended words: status %q ended by giving %q: %w", in.Status, in.GivenBy, err)
		}
		return &EndedWordsOutput{Words: title + " was given to its holder"}, nil
	}
	if words, ok := endedWordsOf[in.Status][in.Why]; ok && in.Inert == "" {
		return &EndedWordsOutput{Words: words}, nil
	}
	words, ok := endedWords[in.Why]
	if !ok {
		return nil, fmt.Errorf("ended words: status %q ended %q, a reason with no words", in.Status, in.Why)
	}
	return &EndedWordsOutput{Words: words}, nil
}

// endedQuiet is whether the status that ended, as in says it, is one no
// player is told of: [Game.QuietHeld]'s answer, from the copy's Inert and
// Told in place of the copy.
func (g *Game) endedQuiet(in *EndedWordsInput) bool {
	switch {
	case in.Inert == "" || in.Inert == InertChanged:
		return g.Quiet(in.Status)
	case in.Told == ToldNever:
		return true
	}
	return in.Inert == InertGone && recordName(in.Status)
}

// titleOf is the status id's title as g says it to one who gives it
// ([Game.SayGiven]'s Name: a world status's author name, a rulebook
// status's Title, an untitled shape's id in words).
func (g *Game) titleOf(id string) (string, error) {
	said, err := g.SayGiven(id)
	if err != nil {
		return "", err
	}
	return said.Name, nil
}
