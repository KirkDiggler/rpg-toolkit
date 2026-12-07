// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// sender_words.go is the world's wording of its own typed rows, in full and
// folded: what a row DOES, as a clause that follows the creature. A reader
// composes it with the generic parts (the row's `when`, its fact, its weight,
// a group's rows); it does not decide what a world word means.

// Words says a world row's deeds: "says “Halt” and attacks the enemy". The
// clause is empty for a row that does nothing, which the reader says.
func (worldSender) Words(in *RowWordsInput) (*RowWords, error) {
	if in == nil || in.Row == nil {
		return nil, ErrNilInput
	}
	a := in.Row
	if len(a.Host) > 0 {
		return nil, fmt.Errorf("a row that carries a sender's answer is not one of the world's words: %w", ErrBadAnswer)
	}
	var full, folded []string
	both := func(s string) { full, folded = append(full, s), append(folded, s) }
	if a.Say != "" {
		full = append(full, fmt.Sprintf("%s %s (at %s: its words reach %s)", SpeechVerb(a.Loudness), saidWords(a.Say),
			quoteWord(LoudnessWord(a.Loudness)), ReachWords(a.Loudness, in.Who)))
		folded = append(folded, SpeechVerb(a.Loudness)+" "+saidWords(a.Say))
	}
	if a.Activity != nil {
		full = append(full, fmt.Sprintf("plays the activity %s %d times", quoteWord(a.Activity.Ref), a.Activity.Cycles))
		folded = append(folded, fmt.Sprintf("plays %s %d times", quoteWord(a.Activity.Ref), a.Activity.Cycles))
	}
	if a.Attack != nil {
		full = append(full, "attacks "+selectorWords(a.Attack, in.Who, in.Actor))
		folded = append(folded, "attacks "+shortSelectorWords(a.Attack, in.Actor))
	}
	if a.Toward != nil {
		full = append(full, "walks toward "+selectorWords(a.Toward, in.Who, in.Actor))
		folded = append(folded, "walks to "+shortSelectorWords(a.Toward, in.Actor))
	}
	if a.Dash != nil {
		full = append(full, "runs (dashes) toward "+selectorWords(a.Dash, in.Who, in.Actor))
		folded = append(folded, "runs to "+shortSelectorWords(a.Dash, in.Actor))
	}
	if a.Activate != "" {
		full = append(full, "activates "+saidWords(a.Activate)+", when it has that ability and can pay for it")
		folded = append(folded, "activates "+saidWords(a.Activate))
	}
	if a.Play != "" {
		full = append(full, "plays the way "+saidWords(a.Play)+" when a table asks how it plays")
		folded = append(folded, "plays "+quoteWord(a.Play))
	}
	if a.Away != nil {
		full = append(full, "moves away from "+selectorWords(a.Away, in.Who, in.Actor))
		folded = append(folded, "moves away from "+shortSelectorWords(a.Away, in.Actor))
	}
	if a.Flee {
		both("flees")
	}
	if a.Hold {
		both("holds where it stands")
	}
	if a.Search != nil {
		both(fmt.Sprintf("searches %d cells on, heading %s", a.Search.Distance, quoteWord(string(a.Search.Heading))))
	}

	return &RowWords{Full: joinWords(full, "and"), Folded: joinWords(folded, "and")}, nil
}

func quoteWord(id string) string { return "`" + id + "`" }

func saidWords(s string) string { return "“" + s + "”" }

func cellWords(p spatial.Position) string { return fmt.Sprintf("q %d, r %d", int(p.X), int(p.Y)) }

// LoudnessWord is an authored loudness word, empty read as speak.
func LoudnessWord(word string) string {
	if word == "" {
		return "speak"
	}
	return word
}

// SpeechVerb is the verb a creature says a row's line with, by loudness.
func SpeechVerb(word string) string {
	switch LoudnessWord(word) {
	case "whisper":
		return "whispers"
	case "shout":
		return "shouts"
	case "scream":
		return "screams"
	}
	return "says"
}

// ReachWords is where a line's words reach at this loudness, in rooms, said
// about who speaks it: a room is a wall partition, joined to the next by
// doors, and a closed door on the way counts as one room more.
func ReachWords(word, who string) string {
	const addressed = ", and whoever it is said to, wherever they stand"
	switch LoudnessWord(word) {
	case "whisper":
		return "only the one it is said to, and only from beside them"
	case "shout":
		return "everyone in " + who + "'s room and the next room over (a closed door on the way counts as a room)" + addressed
	case "scream":
		return "everyone up to two rooms beyond " + who + "'s (a closed door on the way counts as a room)" + addressed
	}
	return fmt.Sprintf("everyone in %s's room (the wall partition %s stands in), and anyone in the next room within %d feet"+
		" of %s by the way through an open doorway (a closed door stops them)", who, who, SpeechCarryFeet, who) + addressed
}

// shortSelectorWords says where a move goes, tersely.
func shortSelectorWords(s *behavior.Selector, actor string) string {
	if s.At != nil {
		return cellWords(*s.At)
	}
	return selectorWords(s, "it", actor)
}

// selectorWords says where a move goes. actor is who `actor` names for the
// row's deed.
func selectorWords(s *behavior.Selector, who, actor string) string {
	switch {
	case s.At != nil:
		return "the cell " + cellWords(*s.At)
	case len(s.Path) > 0:
		stops := make([]string, len(s.Path))
		for i, p := range s.Path {
			stop := cellWords(p)
			var extra []string
			if i < len(s.Waits) && s.Waits[i] > 0 {
				extra = append(extra, fmt.Sprintf("waits %d round", s.Waits[i]))
			}
			if i < len(s.Facings) && s.Facings[i] != nil {
				extra = append(extra, fmt.Sprintf("facing %g°", *s.Facings[i]))
			}
			if len(extra) > 0 {
				stop += " (" + strings.Join(extra, ", ") + ")"
			}
			stops[i] = stop
		}
		return "the route " + strings.Join(stops, " → ") + ", then round again"
	}
	switch s.Word {
	case behavior.SelectorEnemy:
		return "the enemy"
	case behavior.SelectorAttacker:
		return "whoever attacked " + who
	case behavior.SelectorActor:
		return actor
	case behavior.SelectorSound:
		return "the sound " + who + " heard"
	case behavior.SelectorAlly:
		return "the nearest ally of " + who
	}
	return quoteWord(string(s.Word))
}
