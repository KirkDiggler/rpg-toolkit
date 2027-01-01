// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"cmp"
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// SayInput is one status in the author's words, as Compile takes it.
type SayInput struct {
	ID     string
	Status json.RawMessage
	// AllowUnreleased is [CompileInput.AllowUnreleased]: Say refuses a held-back
	// word exactly as Compile does unless the caller works below the line.
	AllowUnreleased bool
	// Game is the game the words name statuses with: a status the words
	// name by its id is said as Game has it ([Game.statusInWords]). Nil is
	// the rulebook's game ([RulebookGame]), so a world status is named by
	// nothing there.
	Game *Game
}

// SaidPart is one row of a status, said.
type SaidPart struct {
	// Path is the row's place in the author's shape: changes[0],
	// when_given[0], maintenance[1] or again.
	Path string
	// Text is the row said with the table's labels.
	Text string
}

// SayOutput is a whole status, said with the table's labels.
type SayOutput struct {
	// Name is the status's name as the author wrote it.
	Name string
	// Sentence is the whole status as one statement.
	Sentence string
	// Parts is one entry per row: the changes, then the when_given acts, then
	// the maintenance rules, then again. A status that holds nothing has its
	// when_given acts only.
	Parts []SaidPart
}

// Say gives the engine's sentence for one status, built from the words
// table's labels and nothing else but the joining words. A status whose words
// refuse is refused the same way, unchanged: the [*Refusal] carries the place
// inside the status. No engine is asked: a word the new shape holds back
// ([CompileStatus] refuses it) is still said.
func Say(in *SayInput) (*SayOutput, error) {
	var compile *CompileInput
	if in != nil {
		compile = &CompileInput{ID: in.ID, Status: in.Status, AllowUnreleased: in.AllowUnreleased}
	}
	compiled, err := read(compile)
	if err != nil {
		return nil, err
	}
	if !compiled.holdsNothing {
		// The words' own refusals (no change, no ending); no engine is asked.
		if _, err := compiled.library(); err != nil {
			return nil, err
		}
	}
	// read accepted it, so every decode below is of a document it judged.
	top, err := allWords.object(in.Status, "the status", PlaceStatus)
	if err != nil {
		return nil, err
	}
	s := sayer{g: in.Game}
	if s.g == nil {
		s.g = RulebookGame()
	}
	out := &SayOutput{Name: compiled.name}
	var changes, given, rules, halves []string
	for _, w := range table {
		if w.writtenIn() != PlaceStatus || w.shape != ShapeList {
			continue
		}
		raw, ok := top[w.word]
		if !ok {
			continue
		}
		items, err := list(raw, w.word)
		if err != nil {
			return nil, err
		}
		for i, item := range items {
			text, err := s.sayRow(w.holds, item)
			if err != nil {
				return nil, err
			}
			out.Parts = append(out.Parts, SaidPart{Path: fmt.Sprintf("%s[%d]", w.word, i), Text: text})
			switch w.word {
			case wordChanges:
				changes = append(changes, text)
			case wordWhenGiven:
				given = append(given, text)
			case wordMaintenance:
				if isHalving(w.holds, item) || isGroup(w.holds, item) || isSaveWhen(w.holds, item) {
					halves = append(halves, text)
					continue
				}
				rules = append(rules, text)
			}
		}
	}
	if compiled.holdsNothing {
		// Only its when_given rows: there is no maintenance and no again to say.
		out.Sentence = out.Name + ": " + upperFirst(strings.Join(given, "; ")) +
			". It holds nothing, so this happens every time it is given."
		return out, nil
	}
	// A place's words stand where a creature's changes do.
	if raw, ok := top[wordObscures]; ok {
		obscures, _ := lookup(PlaceStatus, wordObscures)
		v, err := allWords.oneOf(obscures, raw, wordObscures)
		if err != nil {
			return nil, err
		}
		text := strings.ReplaceAll(obscures.label, "{value}", v.label)
		out.Parts = append(out.Parts, SaidPart{Path: wordObscures, Text: text})
		changes = append(changes, text)
	}
	if raw, ok := top[wordOccupants]; ok {
		text, err := s.sayOccupants(raw)
		if err != nil {
			return nil, err
		}
		out.Parts = append(out.Parts, SaidPart{Path: wordOccupants, Text: text})
		changes = append(changes, text)
	}
	if raw, ok := top[wordKeptBy]; ok {
		kept, _ := lookup(PlaceStatus, wordKeptBy)
		v, err := allWords.oneOf(kept, raw, wordKeptBy)
		if err != nil {
			return nil, err
		}
		out.Parts = append(out.Parts, SaidPart{Path: wordKeptBy, Text: v.label})
	}
	again, _ := lookup(PlaceAgain, wordAgain)
	written, ok := top[wordAgain]
	if !ok {
		// A mark that does not say: a second giving finds it already held.
		written = jsontext.Value(`"` + string(AgainRefused) + `"`)
	}
	v, err := allWords.oneOf(again, written, wordAgain)
	if err != nil {
		return nil, err
	}
	out.Parts = append(out.Parts, SaidPart{Path: wordAgain, Text: v.label})
	var refusedPart string
	if raw, ok := top[wordWhenRefused]; ok {
		var refusedSays string
		if err := jsonv2.Unmarshal(raw, &refusedSays); err != nil {
			return nil, refuse(wordWhenRefused, "when_refused: must be non-empty text")
		}
		refusedWord, _ := lookup(PlaceStatus, wordWhenRefused)
		refusedPart = strings.ReplaceAll(refusedWord.label, "{value}", refusedSays)
		out.Parts = append(out.Parts, SaidPart{Path: wordWhenRefused, Text: refusedPart})
	}
	// The parts follow the table's order of lists; the author's order of rows
	// is changes, when_given, maintenance, again.
	order := map[string]int{wordObscures: 0, wordOccupants: 0, wordChanges: 0, wordWhenGiven: 1, wordMaintenance: 2, wordKeptBy: 3, wordAgain: 4, wordWhenRefused: 5}
	slices.SortStableFunc(out.Parts, func(a, b SaidPart) int {
		return order[partWord(a.Path)] - order[partWord(b.Path)]
	})

	var sentence strings.Builder
	if len(changes) == 0 {
		// A mark (a name and an end): it is held and changes nothing.
		changes = []string{"changes nothing while it is held"}
	}
	sentence.WriteString(out.Name + ": " + strings.Join(changes, "; ") + ". ")
	if len(given) > 0 {
		sentence.WriteString(upperFirst(strings.Join(given, "; ")) + ". ")
	}
	if len(rules) > 0 {
		sentence.WriteString("It " + strings.Join(rules, ", or ") + ". ")
	}
	for _, halve := range halves {
		// Not an ending: said apart from the endings, in a sentence of its own.
		sentence.WriteString(upperFirst(halve) + ". ")
	}
	if _, kept := top[wordKeptBy]; kept {
		sentence.WriteString("It is kept up by the one who gave it: what ends it is its keeper's. ")
	}
	sentence.WriteString(upperFirst(v.label) + ".")
	if refusedPart != "" {
		sentence.WriteString(" " + upperFirst(refusedPart) + ".")
	}
	out.Sentence = sentence.String()
	return out, nil
}

// sayer says a status's words, naming every status they name by its id as
// g has it ([Game.statusInWords]).
type sayer struct {
	g *Game
}

// sayOccupants says an occupants object from the table's labels: when,
// the damage dealt, and the save that softens it, when written.
func (s sayer) sayOccupants(raw jsontext.Value) (string, error) {
	fields, err := allWords.object(raw, wordOccupants, PlaceOccupants)
	if err != nil {
		return "", err
	}
	onEntry, _ := lookup(PlaceOccupants, wordOn)
	var on []string
	if err := jsonv2.Unmarshal(fields[wordOn], &on); err != nil {
		return "", refuse(wordOccupants+"."+wordOn, "%s.%s: must be a list", wordOccupants, wordOn)
	}
	whens := make([]string, 0, len(on))
	for _, word := range on {
		v, ok := onEntry.valueOf(word)
		if !ok {
			return "", refuse(wordOccupants+"."+wordOn, "%s.%s: %q is not one of: %s", wordOccupants, wordOn, word, allWords.valueWords(onEntry))
		}
		whens = append(whens, v.label)
	}
	said := strings.ReplaceAll(onEntry.label, "{value}", strings.Join(whens, ", or "))
	damageEntry, _ := lookup(PlaceOccupants, wordDamage)
	damage, err := s.sayHeld(damageEntry, fields[wordDamage])
	if err != nil {
		return "", err
	}
	said += ", it " + damage
	if raw, ok := fields[wordSave]; ok {
		saveEntry, _ := lookup(PlaceOccupants, wordSave)
		save, err := s.sayHeld(saveEntry, raw)
		if err != nil {
			return "", err
		}
		said += "; " + save
	}
	return said, nil
}

// sayHeld says an object of the words of e's place into e's label, each
// word's value (its value's label, for a closed word) filling its own
// {word}.
func (s sayer) sayHeld(e entry, raw jsontext.Value) (string, error) {
	fields, err := allWords.object(raw, e.word, e.holds)
	if err != nil {
		return "", err
	}
	said := e.label
	for _, inner := range table {
		if inner.place != e.holds {
			continue
		}
		value, ok := fields[inner.word]
		if !ok {
			return "", refuse(e.word, "%s.%s: is missing", e.word, inner.word)
		}
		text, err := s.sayWord(entry{word: inner.word, shape: inner.shape, label: "{value}", values: inner.values, names: inner.names}, value)
		if err != nil {
			return "", err
		}
		said = strings.ReplaceAll(said, "{"+inner.word+"}", text)
	}
	return said, nil
}

// partWord is the word a part's path starts with.
func partWord(path string) string {
	word, _, _ := strings.Cut(path, "[")
	return word
}

// sayRow says one entry of a list: the one word of the place it holds, with
// the narrowing word beside it said after, when there is one.
func (s sayer) sayRow(place Place, raw jsontext.Value) (string, error) {
	var written string
	if jsonv2.Unmarshal(raw, &written) == nil {
		// A word written alone: its label as it is.
		e, ok := lookup(place, written)
		if !ok || e.shape != ShapeAlone {
			return "", refuse("entry", "entry: %q is not a word written alone", written)
		}
		return e.label, nil
	}
	fields, err := allWords.object(raw, "entry", place)
	if err != nil {
		return "", err
	}
	var text string
	for word, value := range fields {
		if narrows(place, word) {
			continue
		}
		e, _ := lookup(place, word)
		if text, err = s.sayWord(e, value); err != nil {
			return "", err
		}
	}
	if raw, ok := fields[wordWhen]; ok && narrows(place, wordWhen) {
		whenEntry, _ := lookup(place, wordWhen)
		said, err := s.sayWhens(whenEntry.holds, raw)
		if err != nil {
			return "", err
		}
		text += ", " + said
	}
	return text, nil
}

// sayWhens says a when object: each when word's value label, in the table's
// order, joined with "and".
func (s sayer) sayWhens(place Place, raw jsontext.Value) (string, error) {
	fields, err := allWords.object(raw, "when", place)
	if err != nil {
		return "", err
	}
	var said []string
	for _, e := range table {
		if e.place != place {
			continue
		}
		value, ok := fields[e.word]
		if !ok {
			continue
		}
		text, err := s.sayWord(e, value)
		if err != nil {
			return "", err
		}
		said = append(said, text)
	}
	return strings.Join(said, " and "), nil
}

// sayWord says one word with its value, by its shape, from the table's labels.
func (s sayer) sayWord(e entry, raw jsontext.Value) (string, error) {
	switch e.shape {
	case ShapeWholeNumber, ShapePositiveWholeNumber:
		var n int
		if err := jsonv2.Unmarshal(raw, &n); err != nil {
			return "", refuse(e.word, "%s: must be a whole number", e.word)
		}
		return strings.ReplaceAll(e.label, "{value}", strconv.Itoa(n)), nil
	case ShapeNumberOrWords:
		var n int
		if jsonv2.Unmarshal(raw, &n) == nil {
			return strconv.Itoa(n), nil
		}
		var phrase string
		if err := jsonv2.Unmarshal(raw, &phrase); err != nil {
			return "", refuse(e.word, "%s: must be a whole number or one of: %s", e.word, allWords.valueWords(e))
		}
		v, ok := e.valueOf(phrase)
		if !ok {
			return "", refuse(e.word, "%s: %q is not one of: %s", e.word, phrase, allWords.valueWords(e))
		}
		return v.label, nil
	case ShapeDice:
		var dice string
		if err := jsonv2.Unmarshal(raw, &dice); err != nil {
			return "", refuse(e.word, "%s: must be dice such as 2d6", e.word)
		}
		return strings.ReplaceAll(e.label, "{value}", dice), nil
	case ShapeText:
		var text string
		if err := jsonv2.Unmarshal(raw, &text); err != nil {
			return "", refuse(e.word, "%s: must be text", e.word)
		}
		if e.names {
			return s.g.statusInWords(e, text), nil
		}
		if e.place == PlaceChange && (e.word == wordBodyDoes || e.word == wordDrawnOn) {
			// An id is said by its last segment: drunken-sway, not dnd5e:activities:drunken-sway.
			text = lastSegment(text)
		}
		return strings.ReplaceAll(e.label, "{value}", text), nil
	case ShapeEntries:
		// An object of the words of the place it holds: each word's value fills
		// its own {word} in the label.
		fields, err := allWords.object(raw, e.word, e.holds)
		if err != nil {
			return "", err
		}
		said := e.label
		unit := wordTurns
		if e.holds == PlaceEndsAfterGiven {
			if _, rounds := fields[wordRounds]; rounds {
				unit = wordRounds
				said = e.roundsLabel
			}
		}
		for _, inner := range table {
			if inner.place != e.holds {
				continue
			}
			if inner.place == PlaceEndsAfterGiven && (inner.word == wordTurns || inner.word == wordRounds) && inner.word != unit {
				continue
			}
			value, ok := fields[inner.word]
			if inner.word == wordWhom {
				whom, err := sayWhom(value, ok)
				if err != nil {
					return "", err
				}
				said = strings.ReplaceAll(said, "{"+inner.word+"}", whom)
				continue
			}
			if !ok {
				return "", refuse(e.word, "%s.%s: is missing", e.word, inner.word)
			}
			text, err := s.sayWord(entry{word: inner.word, shape: inner.shape, label: "{value}", values: inner.values, names: inner.names}, value)
			if err != nil {
				return "", err
			}
			said = strings.ReplaceAll(said, "{"+inner.word+"}", strings.TrimSpace(text))
		}
		return said, nil
	case ShapeOneOf:
		v, err := allWords.oneOf(e, raw, e.word)
		if err != nil {
			return "", err
		}
		return v.label, nil
	case ShapeListOf:
		var words []string
		if err := jsonv2.Unmarshal(raw, &words); err != nil {
			return "", refuse(e.word, "%s: must be a list", e.word)
		}
		said := make([]string, 0, len(words))
		for _, word := range words {
			v, ok := e.valueOf(word)
			if !ok {
				return "", refuse(e.word, "%s: %q is not one of: %s", e.word, word, allWords.valueWords(e))
			}
			said = append(said, v.label)
		}
		return strings.Join(said, " and "), nil
	}
	return "", refuse(e.word, "%s: %s is not a word that says itself", e.word, e.shape)
}

// upperFirst upper-cases the first letter of a sentence.
func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// isHalving reports whether a maintenance entry halves a count rather than
// ending the status.
func isHalving(place Place, raw jsontext.Value) bool {
	fields, err := allWords.object(raw, "entry", place)
	if err != nil {
		return false
	}
	_, turns := fields[wordTurnsHalve]
	_, rounds := fields[wordRoundsHalve]
	return turns || rounds
}

// isGroup reports whether a maintenance entry is the one_at_a_time rule, which
// names a group and does not end the status.
func isGroup(place Place, raw jsontext.Value) bool {
	fields, err := allWords.object(raw, "entry", place)
	if err != nil {
		return false
	}
	_, ok := fields[wordOneAtATime]
	return ok
}

// isSaveWhen reports whether a maintenance entry is the save_when rule, which is
// said apart from the endings in a sentence of its own.
func isSaveWhen(place Place, raw jsontext.Value) bool {
	fields, err := allWords.object(raw, "entry", place)
	if err != nil {
		return false
	}
	_, ok := fields[wordSaveWhen]
	return ok
}

// lastSegment is the last part of an id, which a sentence says it by:
// "drunken-sway" for dnd5e:activities:drunken-sway, and "fast" for an id of
// four parts such as dnd5e:activities:sway:fast.
func lastSegment(id string) string {
	if i := strings.LastIndexByte(id, ':'); i >= 0 {
		return id[i+1:]
	}
	return id
}

// SayGiven says the status id as g has it, for one who gives it by id and
// tells its user what it does: a world status is said from its author's
// words ([Say]), parts and all; a rulebook status, whose words are the
// engine's and no author's, is its title (its id in words, [NameOf],
// when it has none, as a world shape may) as
// Name and its Detail as Sentence, with no parts. It fails on an id g does
// not have and on a world status that does not compile, in the compiler's
// words.
func (g *Game) SayGiven(id string) (*SayOutput, error) {
	t, ok, err := g.lookup(id)
	switch {
	case err != nil:
		return nil, err
	case !ok:
		return nil, errNotOnTheList{id: id}
	case t.quiet:
		return nil, fmt.Errorf("status %q: %w", id, ErrQuiet)
	}
	if g.world != nil {
		if words, ok := g.world.words[id]; ok {
			return Say(&SayInput{ID: id, Status: words, Game: g})
		}
	}
	var read struct {
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(t.text, &read); err != nil {
		return nil, fmt.Errorf("status %q: %w", id, err)
	}
	return &SayOutput{Name: cmp.Or(read.Title, NameOf(id)), Sentence: read.Detail}, nil
}

// sayWhom is a compelled change's whom in words: the one who gave it, when
// whom is not written (written false) or says giver; the one its giving
// names as <name>, for "given <name>"; else the creature's id as written.
func sayWhom(raw jsontext.Value, written bool) (string, error) {
	if !written {
		return "the one who gave it", nil
	}
	whom, err := text(raw, wordCompelled+"."+wordWhom)
	if err != nil {
		return "", err
	}
	_, said, ok := whomOf(whom)
	if !ok {
		return "", refuse(wordCompelled+"."+wordWhom, "%s.%s: %q names no value", wordCompelled, wordWhom, strings.TrimSpace(whom))
	}
	return said, nil
}
