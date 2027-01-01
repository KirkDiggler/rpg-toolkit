// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
)

// ErrBadStatus is wrapped by every refusal to compile an authored status. The
// message names the path in the author's shape (changes[0].when.skill) and the
// words allowed there.
var ErrBadStatus = errors.New("status: not a status this engine can run")

// Refusal is one refusal to compile an authored status. It wraps
// [ErrBadStatus], and carries the place inside the status the refusal is about
// as data, so a form can mark the row without reading the message.
type Refusal struct {
	// Path is the place inside the status, in the author's shape
	// (changes[0].cannot[1], maintenance, name, again); empty for a refusal
	// about the whole status.
	Path string
	// Says is what is wrong, without the fixed prefix and without the path.
	Says string

	message string
	cause   error
}

// Error is the whole message: the fixed prefix, the path and what is wrong.
func (r *Refusal) Error() string { return r.message }

// Unwrap lets errors.Is find [ErrBadStatus], and the engine's own refusal when
// the status compiled to a definition the engine refused.
func (r *Refusal) Unwrap() []error {
	if r.cause != nil {
		return []error{ErrBadStatus, r.cause}
	}
	return []error{ErrBadStatus}
}

// refuse builds a refusal at path. The text after the fixed prefix is
// formatted from format; Says is that text with a leading "path: " removed.
func refuse(path, format string, args ...any) *Refusal {
	text := fmt.Sprintf(format, args...)
	says := text
	if path != "" {
		says = strings.TrimPrefix(text, path+": ")
	}
	return &Refusal{Path: path, Says: says, message: ErrBadStatus.Error() + ": " + text}
}

// The rounds a status may be given for, both ends included.
const (
	// UntilRoundsMin is the fewest rounds an `until` names.
	UntilRoundsMin = 1
	// UntilRoundsMax is the most rounds an `until` names.
	UntilRoundsMax = 1000
	// UntilTurnsMin is the fewest of its holder's turns an `until` names.
	UntilTurnsMin = 1
	// UntilTurnsMax is the most of its holder's turns an `until` names.
	UntilTurnsMax = 1000
)

// CompileInput is one authored status.
type CompileInput struct {
	// ID is the status's id: the definition's id inside the library, and the
	// id resolution's GiveStatus is asked to give.
	ID string

	// Status is the status in the author's words, as JSON:
	// {"name":…, "changes":[…], "maintenance":[…], "again":…}, with an
	// optional "when_given":[…].
	Status json.RawMessage

	// Until, when set, is how long the status is given for: it ends when those
	// rounds are up, in addition to the endings the status states itself.
	Until *Until

	// AllowUnreleased says this caller works below the line: it accepts the
	// words and values that are built in the rules and not yet released to
	// sites (see [HeldBackWords]). False, which is what a site's caller passes,
	// refuses each of them with a sentence that says why. This module's own
	// tests and the story bench pass true.
	AllowUnreleased bool
}

// Until is a status given for a number of rounds of world time, for a number
// of its holder's own turns, or both: it ends on whichever comes first.
//
// Rounds are counted by whoever gives the status, who tells the holder when
// they are up. Turns are counted by the status itself: it holds the count,
// takes one off at each of its holder's turn ends, and ends at the last.
//
// These are fields only a caller sets, never words a site writes (the session
// sets neither Turns nor Save), so they are NOT held back from sites
// ([HeldBackWords], [CompileInput.AllowUnreleased]).
type Until struct {
	// Rounds is the rounds of world time; zero means no rounds are given, and
	// is refused when Turns is not given either.
	Rounds int
	// Turns is how many of the holder's own turn ends the status lasts; nil
	// means no turns are given. A count given as zero is refused.
	Turns *int
	// Save, when set, lets the holder throw the status off: a saving throw at
	// the end of each of the holder's own turns, and a success ends it. It is in
	// addition to the other endings and to Rounds and Turns: whichever comes
	// first ends it. Nil means no save is given.
	Save *UntilSave
}

// UntilSave is the saving throw a holder may make at the end of each of its
// own turns to throw a status off: an ability, as an author writes it
// (constitution), and a difficulty from 1 to 30.
type UntilSave struct {
	Ability string
	DC      int
}

// The difficulty of an `until` save, both ends included.
const (
	// UntilSaveDCMin is the lowest difficulty an `until` save names.
	UntilSaveDCMin = 1
	// UntilSaveDCMax is the highest difficulty an `until` save names.
	UntilSaveDCMax = 30
)

// Again is what a second giving of a status does, in the words of the table:
// one choice per status (rpg-project#1932). A second giving is one made to
// a creature that already holds a status of that id, whoever gave either.
type Again string

const (
	// AgainRefused is a second giving refused while the status is held: a
	// door a player chose (a thing used, an ability) refuses it in words
	// before anything is paid ([Game.RefusesGiving]); a giving nobody chose
	// (a status's own step, a hit, a creature's state) gives nothing, and
	// the status keeps what it was given with. It is [effects.Ignore].
	AgainRefused Again = "refused"
	// AgainStartsOver is a second giving that is a giving: every copy held
	// ends, whoever gave it, what the status does when given is done again,
	// and its count of rounds is the second giving's. It is
	// [effects.Replace].
	AgainStartsOver Again = "starts over"
	// AgainStacks is a second giving held beside the first: both count. It
	// is [effects.Stack].
	AgainStacks Again = "stacks"
	// AgainOneApplies is a second giving held beside the first, of which
	// only the first given counts; when it ends the next takes over. Two
	// blessings do not add up. It is [effects.Overlap].
	AgainOneApplies Again = "one applies"
)

// WhenGivenKind names one thing a status does when it is given.
type WhenGivenKind string

const (
	// WhenGivenHeal heals the holder by the act's Amount of hit points.
	WhenGivenHeal WhenGivenKind = wordHeal
	// WhenGivenHealTo heals the holder up to the act's Ceiling ([Heal] with
	// a ceiling and no amount).
	WhenGivenHealTo WhenGivenKind = wordHealTo
	// WhenGivenFadeOut fades the holder's screen to black.
	WhenGivenFadeOut WhenGivenKind = wordFadeOut
	// WhenGivenWords shows the holder the act's Text on the faded screen.
	WhenGivenWords WhenGivenKind = wordWords
	// WhenGivenRounds lets the act's Amount of rounds of the world pass.
	WhenGivenRounds WhenGivenKind = wordRounds
	// WhenGivenRelocate sets the holder down in the place the giving names
	// ([PlaceHole]); it is written alone.
	WhenGivenRelocate WhenGivenKind = wordRelocate
	// WhenGivenFadeIn fades the holder's screen back in.
	WhenGivenFadeIn WhenGivenKind = wordFadeIn
)

// WhenGivenAct is one thing a status does when it is given.
type WhenGivenAct struct {
	// Kind is what is done.
	Kind WhenGivenKind
	// Amount is how much: a whole number of one or more. It is heal's hit
	// points and rounds's rounds, and zero for every other kind.
	Amount int
	// Text is what a words act shows; empty for every other kind.
	Text string
	// Ceiling is heal_to's ceiling; nil for every other kind.
	Ceiling *Ceiling
}

// ceilings is the ceiling each heal_to value names.
var ceilings = map[string]Ceiling{"half": {Numerator: 1, Denominator: 2}}

// read is the author's input read and judged for [CompileStatus]: the id, the words (released ones only unless the input
// allows the unreleased), the status, and the input's Until, with every
// refusal they make. The giving's rounds are kept on the compiler. The
// library is not built here.
func read(in *CompileInput) (*compiler, error) {
	if in == nil {
		return nil, refuse("", "no input")
	}
	id := strings.TrimSpace(in.ID)
	if id == "" || id != in.ID {
		return nil, refuse("", "a status needs an id without surrounding spaces")
	}
	lx := lex(in.AllowUnreleased)
	top, err := lx.object(in.Status, "the status", PlaceStatus)
	if err != nil {
		return nil, err
	}
	if !in.AllowUnreleased {
		if err := checkReleased(in.Status); err != nil {
			return nil, err
		}
	}
	c := &compiler{id: id, parts: map[string]any{}, lx: lx}
	if err := c.status(top); err != nil {
		return nil, err
	}
	if in.Until != nil {
		// Rounds left at zero beside a count of turns means rounds were not
		// given; with no turns either, it is refused as it always was.
		roundsGiven := in.Until.Rounds != 0 || (in.Until.Turns == nil && in.Until.Save == nil)
		if roundsGiven && (in.Until.Rounds < UntilRoundsMin || in.Until.Rounds > UntilRoundsMax) {
			return nil, refuse("", "until.rounds must be a whole number of one or more, at most 1000")
		}
		if in.Until.Turns != nil && (*in.Until.Turns < UntilTurnsMin || *in.Until.Turns > UntilTurnsMax) {
			return nil, refuse("", "until.turns must be a whole number of one or more, at most 1000")
		}
		if in.Until.Save != nil {
			ability, err := saveAbility(in.Until.Save)
			if err != nil {
				return nil, err
			}
			c.save = ability
			c.saveDC = in.Until.Save.DC
		}
		if c.holdsNothing {
			return nil, refuse("", "until: a status with no changes holds nothing, so it has no time to last")
		}
		c.timed = roundsGiven
		c.rounds = in.Until.Rounds
		if in.Until.Turns != nil {
			c.turns = *in.Until.Turns
		}
	}
	return c, nil
}

// compiler gathers one status's library pieces.
type compiler struct {
	// lx is which words a refusal may name: the released ones only, unless the
	// caller works below the line.
	lx          lex
	again       Again
	id          string
	name        string
	parts       map[string]any
	benefits    []string
	maintenance []string
	whenGiven   []WhenGivenAct
	// holdsNothing is a status that wrote no changes: it is only its when_given.
	holdsNothing bool
	// mark is a status that wrote only a name and an end: held, changing nothing.
	mark bool
	// edges are the advantage and disadvantage changes read so far, by word, value and when.
	edges                   map[string]*rollEdge
	timed                   bool // given for a number of rounds: carries a lapse part
	rounds                  int  // the giving's rounds, when timed
	turnHalves, roundHalves halvingNames
	kept                    bool   // kept up by its giver: the coordinator is the user
	save                    string // the ability of an until save, as the part writes it (zero: none)
	saveDC                  int
	afterGiven              int // how many ends_after_given rules were read: the key of each
	// concentration is the path of the concentration rule, once one is read.
	concentration string
	// group is the name of the group the status is one of, and groupAt the path of
	// the rule that wrote it.
	group, groupAt string
	// saveWhenAt is the path of the save_when rule, once one is read.
	saveWhenAt string
	// bodyDoesAt is the path of the body_does change, once one is read, and
	// drawnOn the paths of the visuals drawn, by id.
	bodyDoesAt string
	drawnOn    map[string]string
	turns      int // given for this many of its holder's turns (zero: not given): carries a duration part
	// refused is the when_refused words: what a refused second giving is told.
	refused string
	// told is [ToldNever] when the author wrote told: never, and empty
	// otherwise.
	told Telling
	// obscures is the veil a place's status takes from sight (obscures),
	// and occupants what it does to whoever is in it; both empty for a
	// status a creature holds.
	obscures  Veil
	occupants *occupantsRead
}

// occupantsRead is an occupants object as the compiler read it.
type occupantsRead struct {
	// on is the occupant events it is heard on, in the author's order
	// ([Entered], [OccupantTurnStart]).
	on []string
	// dice and damageType are the damage dealt.
	dice, damageType string
	// save is the save that softens it; nil for none.
	save *occupantSave
}

// occupantSave is an occupants' save as the compiler read it.
type occupantSave struct {
	ability string
	dc      int
	half    bool
}

func (c *compiler) status(top map[string]jsontext.Value) error {
	for _, word := range slices.Sorted(maps.Keys(top)) {
		if !isTopWord(word) {
			return refuse(word, "the status: unknown word %s; one of: %s", word, c.lx.topWords())
		}
	}
	// The table says what is required: a word every status writes, and a word
	// that goes with another (maintenance and again go with changes).
	for _, e := range table {
		need := e.required
		if e.requiredWith != "" {
			_, need = top[e.requiredWith]
		}
		if !need {
			continue
		}
		if _, ok := top[e.word]; !ok {
			return refuse(e.word, "the status has no %s", e.word)
		}
	}
	if err := jsonv2.Unmarshal(top[wordName], &c.name); err != nil || strings.TrimSpace(c.name) == "" {
		return refuse(wordName, "name: must be non-empty text")
	}
	if err := notAHole(c.name, wordName); err != nil {
		return err
	}
	_, hasChanges := top[wordChanges]
	_, hasWhenGiven := top[wordWhenGiven]
	if err := placeOnly(top, hasChanges, hasWhenGiven); err != nil {
		return err
	}
	switch {
	case hasChanges:
		if err := c.holds(top); err != nil {
			return err
		}
	case !hasWhenGiven:
		// Only a name and an end (rpg-project#1653): a mark, held until its
		// maintenance ends it, with no changes.
		if _, ok := top[wordMaintenance]; !ok {
			return refuse(wordMaintenance, "a status that changes nothing needs an end: write maintenance, what ends it")
		}
		c.mark = true
		if err := c.holds(top); err != nil {
			return err
		}
	default:
		if err := c.holdsNothingRefusals(top); err != nil {
			return err
		}
		c.holdsNothing = true
	}
	if err := c.placeWords(top); err != nil {
		return err
	}
	if raw, ok := top[wordWhenGiven]; ok {
		givenWord, _ := lookup(PlaceStatus, wordWhenGiven)
		acts, err := list(raw, wordWhenGiven)
		if err != nil {
			return err
		}
		if c.holdsNothing && len(acts) == 0 {
			return refuse(wordWhenGiven, "when_given: a status with no changes does something when given: write at least one act")
		}
		for i, raw := range acts {
			if err := c.act(raw, fmt.Sprintf("%s[%d]", wordWhenGiven, i), givenWord.holds); err != nil {
				return err
			}
		}
		return c.fades()
	}
	return nil
}

// placeOnly refuses what a status a place holds may not write beside its
// place's words (occupants, obscures): changes, which are what a creature
// is under; when_given, which heals, moves or shows a creature; and
// kept_by, since a place's status has no giver to keep it up. Such a
// status is otherwise a mark ([compiler.status]): its maintenance ends it,
// and again, unwritten, is refused.
func placeOnly(top map[string]jsontext.Value, hasChanges, hasWhenGiven bool) error {
	word := ""
	for _, w := range []string{wordOccupants, wordObscures} {
		if _, ok := top[w]; ok {
			word = w
			break
		}
	}
	_, hasKeptBy := top[wordKeptBy]
	switch {
	case word == "":
		return nil
	case hasChanges:
		return refuse(wordChanges, "changes: a status that writes %s is held by a place, and changes are what a creature is under: write one or the other", word)
	case hasWhenGiven:
		return refuse(wordWhenGiven, "when_given: a status that writes %s is held by a place, which is not healed, moved or shown anything: remove when_given", word)
	case hasKeptBy:
		return refuse(wordKeptBy, "kept_by: a status that writes %s is held by a place, and has no giver to keep it up: remove kept_by", word)
	}
	return nil
}

// placeWords reads a place's words: obscures and occupants.
func (c *compiler) placeWords(top map[string]jsontext.Value) error {
	if raw, ok := top[wordObscures]; ok {
		e, _ := lookup(PlaceStatus, wordObscures)
		v, err := c.lx.oneOf(e, raw, wordObscures)
		if err != nil {
			return err
		}
		c.obscures = Veil(v.to)
	}
	if raw, ok := top[wordOccupants]; ok {
		return c.readOccupants(raw)
	}
	return nil
}

// readOccupants reads an occupants object: on and damage, each written,
// and an optional save.
func (c *compiler) readOccupants(raw jsontext.Value) error {
	at := wordOccupants
	fields, err := c.lx.fields(raw, at, PlaceOccupants, wordOccupants)
	if err != nil {
		return err
	}
	hints := map[string]string{wordOn: "entered, turn starts, or both", wordDamage: "{dice, type}"}
	for _, word := range []string{wordOn, wordDamage} {
		if _, ok := fields[word]; !ok {
			return refuse(at+"."+word, "%s.%s: is missing; write %s: <%s>", at, word, word, hints[word])
		}
	}
	o := &occupantsRead{}
	onEntry, _ := lookup(PlaceOccupants, wordOn)
	if o.on, err = c.lx.listOf(onEntry, fields[wordOn], at+"."+wordOn); err != nil {
		return err
	}
	damageAt := at + "." + wordDamage
	hurt, err := c.lx.fields(fields[wordDamage], damageAt, PlaceOccupantDamage, wordDamage)
	if err != nil {
		return err
	}
	for _, word := range []string{wordDice, wordType} {
		if _, ok := hurt[word]; !ok {
			return refuse(damageAt+"."+word, "%s.%s: is missing; write %s: <%s>", damageAt, word, word, map[string]string{wordDice: "dice such as 2d6", wordType: "a type of damage"}[word])
		}
	}
	if o.dice, err = dice(hurt[wordDice], damageAt+"."+wordDice); err != nil {
		return err
	}
	typeEntry, _ := lookup(PlaceOccupantDamage, wordType)
	kind, err := c.lx.oneOf(typeEntry, hurt[wordType], damageAt+"."+wordType)
	if err != nil {
		return err
	}
	o.damageType = kind.to
	if raw, ok := fields[wordSave]; ok {
		if o.save, err = c.readOccupantSave(raw, at+"."+wordSave); err != nil {
			return err
		}
	}
	c.occupants = o
	return nil
}

// readOccupantSave reads an occupants' save: ability, dc and success, each
// written: an author never gets a silent default in what the status is.
func (c *compiler) readOccupantSave(raw jsontext.Value, at string) (*occupantSave, error) {
	fields, err := c.lx.fields(raw, at, PlaceOccupantSave, wordSave)
	if err != nil {
		return nil, err
	}
	hints := map[string]string{wordAbility: "an ability", wordDC: "a number from 1 to 30", wordSuccess: "half or nothing"}
	for _, word := range []string{wordAbility, wordDC, wordSuccess} {
		if _, ok := fields[word]; !ok {
			return nil, refuse(at+"."+word, "%s.%s: is missing; write %s: <%s>", at, word, word, hints[word])
		}
	}
	abilityEntry, _ := lookup(PlaceOccupantSave, wordAbility)
	ability, err := c.lx.oneOf(abilityEntry, fields[wordAbility], at+"."+wordAbility)
	if err != nil {
		return nil, err
	}
	var dc int
	if err := jsonv2.Unmarshal(fields[wordDC], &dc); err != nil || dc < UntilSaveDCMin || dc > UntilSaveDCMax {
		return nil, refuse(at+"."+wordDC, "%s.%s: must be a whole number from %d to %d", at, wordDC, UntilSaveDCMin, UntilSaveDCMax)
	}
	successEntry, _ := lookup(PlaceOccupantSave, wordSuccess)
	success, err := c.lx.oneOf(successEntry, fields[wordSuccess], at+"."+wordSuccess)
	if err != nil {
		return nil, err
	}
	return &occupantSave{ability: ability.to, dc: dc, half: success.to == "half"}, nil
}

// diceWritten is dice as [ShapeDice] takes them.
var diceWritten = regexp.MustCompile(`^([1-9]|1[0-9]|20)d(4|6|8|10|12|20)$`)

// dice reads dice written NdM ([ShapeDice]).
func dice(raw jsontext.Value, path string) (string, error) {
	var written string
	if err := jsonv2.Unmarshal(raw, &written); err != nil || !diceWritten.MatchString(written) {
		return "", refuse(path, "%s: must be dice written NdM: 1 to 20 dice of 4, 6, 8, 10, 12 or 20 sides, such as 2d6", path)
	}
	return written, nil
}

// holdsNothingRefusals refuses what a status with no changes may not write.
// Such a status holds nothing: it needs a when_given to be anything, and has no
// maintenance to end it and no second giving to be told about.
func (c *compiler) holdsNothingRefusals(top map[string]jsontext.Value) error {
	if _, ok := top[wordWhenGiven]; !ok {
		return refuse(wordChanges, "the status has no changes and no when_given: write one or both")
	}
	if _, ok := top[wordMaintenance]; ok {
		return refuse(wordMaintenance, "maintenance: a status with no changes holds nothing, so nothing ends it: remove maintenance")
	}
	if _, ok := top[wordAgain]; ok {
		return refuse(wordAgain, "again: a status with no changes holds nothing, so every giving does its when_given: remove again")
	}
	if _, ok := top[wordKeptBy]; ok {
		return refuse(wordKeptBy, "kept_by: a status with no changes holds nothing, so there is nothing to keep up: remove kept_by")
	}
	if _, ok := top[wordWhenRefused]; ok {
		return refuse(wordWhenRefused, "when_refused: a status with no changes holds nothing, so no giving of it is refused: remove when_refused")
	}
	if _, ok := top[wordTold]; ok {
		return refuse(wordTold, "told: a status with no changes holds nothing, so there is nothing held to tell or keep quiet: remove told")
	}
	return nil
}

// holds reads the changes, maintenance and again of a status that holds
// something.
func (c *compiler) holds(top map[string]jsontext.Value) error {
	again, _ := lookup(PlaceAgain, wordAgain)
	if _, written := top[wordAgain]; written || !c.mark {
		answer, err := c.lx.oneOf(again, top[wordAgain], wordAgain)
		if err != nil {
			return err
		}
		c.again = Again(answer.word)
	} else {
		// A mark that does not say: a second giving finds it already held.
		c.again = AgainRefused
	}
	if raw, ok := top[wordWhenRefused]; ok {
		if c.again != AgainRefused {
			return refuse(wordWhenRefused, "when_refused: only a status whose again is %q is refused a second giving; this one's is %q: remove when_refused", AgainRefused, c.again)
		}
		if err := jsonv2.Unmarshal(raw, &c.refused); err != nil || strings.TrimSpace(c.refused) == "" {
			return refuse(wordWhenRefused, "when_refused: must be non-empty text, the words a refused second giving is told in")
		}
		if err := notAHole(c.refused, wordWhenRefused); err != nil {
			return err
		}
	}
	if raw, ok := top[wordTold]; ok {
		told, _ := lookup(PlaceStatus, wordTold)
		if _, err := c.lx.oneOf(told, raw, wordTold); err != nil {
			return err
		}
		if _, ok := top[wordWhenRefused]; ok {
			return refuse(wordWhenRefused, "when_refused: a status told never is told in no words, a refused second giving's included: remove when_refused")
		}
		if !c.mark {
			return refuse(wordTold, "told: never: a status no player is told of answers nothing, and a change is an answer (it changes a roll or a sheet with no row to say why): write it as a mark, with no changes, that others ask of it (target_holds)")
		}
		c.told = ToldNever
	}
	if raw, ok := top[wordKeptBy]; ok {
		kept, _ := lookup(PlaceStatus, wordKeptBy)
		if _, err := c.lx.oneOf(kept, raw, wordKeptBy); err != nil {
			return err
		}
		c.kept = true
	}
	if !c.mark {
		changesWord, _ := lookup(PlaceStatus, wordChanges)
		changes, err := list(top[wordChanges], wordChanges)
		if err != nil {
			return err
		}
		for i, raw := range changes {
			if err := c.change(raw, fmt.Sprintf("%s[%d]", wordChanges, i), changesWord.holds); err != nil {
				return err
			}
		}
	}
	maintenanceWord, _ := lookup(PlaceStatus, wordMaintenance)
	rules, err := list(top[wordMaintenance], wordMaintenance)
	if err != nil {
		return err
	}
	for i, raw := range rules {
		if err := c.rule(raw, fmt.Sprintf("%s[%d]", wordMaintenance, i), maintenanceWord.holds); err != nil {
			return err
		}
	}
	if c.told == ToldNever && c.saveWhenAt != "" {
		return refuse(c.saveWhenAt, "%s: save_when: a status told never asks its holder nothing, and a saving throw to throw it off tells it of the status: end it another way", c.saveWhenAt)
	}
	return nil
}

// act reads one when_given entry: a word written alone (a string, `- fade_out`)
// or an object of exactly one word that takes a value. Either is one thing done
// when the status is given.
func (c *compiler) act(raw jsontext.Value, path string, place Place) error {
	var written string
	if err := jsonv2.Unmarshal(raw, &written); err == nil {
		e, ok := lookup(place, written)
		if !ok {
			return refuse(path, "%s: %q is not something done when given; one of: %s", path, written, c.lx.wordsAt(place))
		}
		if e.shape != ShapeAlone {
			return refuse(path, "%s: %s takes a value: write %s: <value>", path, written, written)
		}
		c.whenGiven = append(c.whenGiven, WhenGivenAct{Kind: WhenGivenKind(e.word)})
		return nil
	}
	fields, err := c.lx.object(raw, path, place)
	if err != nil {
		return err
	}
	if len(fields) != 1 {
		return refuse(path, "%s: one act per entry; an act is one of: %s", path, c.lx.wordsAt(place))
	}
	for word, value := range fields {
		e, ok := lookup(place, word)
		if !ok {
			return refuse(path+"."+word, "%s.%s: not something done when given; one of: %s", path, word, c.lx.wordsAt(place))
		}
		// The kind IS the word matched: a when_given word names its own act.
		act := WhenGivenAct{Kind: WhenGivenKind(e.word)}
		switch e.shape {
		case ShapeAlone:
			return refuse(path+"."+word, "%s.%s: is written alone, with no value: - %s", path, word, word)
		case ShapeText:
			if act.Text, err = text(value, path+"."+word); err != nil {
				return err
			}
		case ShapeOneOf:
			v, err := c.lx.oneOf(e, value, path+"."+word)
			if err != nil {
				return err
			}
			ceiling := ceilings[v.to]
			act.Ceiling = &ceiling
		default:
			if act.Amount, err = number(e, value, path+"."+word); err != nil {
				return err
			}
		}
		c.whenGiven = append(c.whenGiven, act)
	}
	return nil
}

// fades checks the order the fades keep, after the whole list is read: a
// fade_in closes a fade_out, a fade_out is closed before the next, and words
// are shown only on a faded screen. Each refusal is at the entry that breaks it.
func (c *compiler) fades() error {
	out := -1 // the entry that faded the screen out, while it is out
	for i, act := range c.whenGiven {
		at := fmt.Sprintf("%s[%d]", wordWhenGiven, i)
		switch act.Kind {
		case WhenGivenFadeIn:
			if out < 0 {
				return refuse(at, "%s: %s has no %s before it", at, wordFadeIn, wordFadeOut)
			}
			out = -1
		case WhenGivenFadeOut:
			if out >= 0 {
				return refuse(at, "%s: %s is already in force from %s[%d]; write %s first", at, wordFadeOut, wordWhenGiven, out, wordFadeIn)
			}
			out = i
		case WhenGivenWords:
			if out < 0 {
				return refuse(at, "%s: words are shown on a faded screen: write %s before it and %s after", at, wordFadeOut, wordFadeIn)
			}
		}
	}
	if out >= 0 {
		at := fmt.Sprintf("%s[%d]", wordWhenGiven, out)
		return refuse(at, "%s: %s is never followed by %s, and the screen would stay black", at, wordFadeOut, wordFadeIn)
	}
	return nil
}

// text decodes non-empty text, as an author wrote it. Text that starts
// with "$" is refused ([notAHole]).
func text(raw jsontext.Value, path string) (string, error) {
	var s string
	if err := jsonv2.Unmarshal(raw, &s); err != nil || strings.TrimSpace(s) == "" {
		return "", refuse(path, "%s: must be non-empty text", path)
	}
	return s, notAHole(s, path)
}

// notAHole refuses author text that starts with "$": in the status shape
// such a string is a hole its giving fills, so an author's words would
// leave one by accident. The one place a giving supplies is relocate's,
// which is written alone ([PlaceHole]).
func notAHole(s, path string) error {
	if strings.HasPrefix(strings.TrimSpace(s), "$") {
		return refuse(path, "%s: cannot start with \"$\"", path)
	}
	return nil
}

func (c *compiler) change(raw jsontext.Value, path string, place Place) error {
	fields, err := c.lx.object(raw, path, place)
	if err != nil {
		return err
	}
	var kind string
	for _, word := range slices.Sorted(maps.Keys(fields)) {
		if narrows(place, word) {
			continue
		}
		if _, ok := lookup(place, word); !ok {
			return refuse(path+"."+word, "%s.%s: not a change; a change is one of: %s", path, word, c.lx.changeKinds())
		}
		if kind != "" {
			return refuse(path, "%s: one change per entry, got %s and %s", path, kind, word)
		}
		kind = word
	}
	if kind == "" {
		return refuse(path, "%s: names no change; a change is one of: %s", path, c.lx.changeKinds())
	}
	e, _ := lookup(place, kind)
	at := path + "." + kind
	part := map[string]any{}
	var whenWords []string
	var edge *rollEdge
	switch kind {
	case wordAdvantage, wordDisadvantage:
		v, err := c.lx.oneOf(e, fields[kind], at)
		if err != nil {
			return err
		}
		part["kind"] = kind
		part["params"] = json.RawMessage(v.to)
		whenWords = v.when
		edge = &rollEdge{word: kind, value: v.word}
	case wordResistance:
		types, err := c.lx.listOf(e, fields[kind], at)
		if err != nil {
			return err
		}
		part["kind"] = "resistance"
		part["params"] = map[string]any{"types": types}
		whenWords = changeWhen[kind]
	case wordCannot:
		what, err := c.lx.listOf(e, fields[kind], at)
		if err != nil {
			return err
		}
		if _, ok := fields[wordWhen]; ok {
			return refuse(path+"."+wordWhen, "%s.%s: cannot takes no when; it is in force while held", path, wordWhen)
		}
		part["kind"] = "cannot"
		part["params"] = map[string]any{"what": what}
	case wordBodyDoes, wordDrawnOn:
		id, err := c.seenId(kind, fields[kind], path, at)
		if err != nil {
			return err
		}
		if _, ok := fields[wordWhen]; ok {
			return refuse(path+"."+wordWhen, "%s.%s: %s takes no when; it is in force while held", path, wordWhen, kind)
		}
		part["kind"] = "seen_as"
		if kind == wordBodyDoes {
			part["params"] = map[string]any{"does": id}
		} else {
			part["params"] = map[string]any{"drawn": id}
		}
	case wordCompelled:
		params, err := c.compelled(e, fields[kind], at)
		if err != nil {
			return err
		}
		if _, ok := fields[wordWhen]; ok {
			return refuse(path+"."+wordWhen, "%s.%s: compelled takes no when; it is in force while held", path, wordWhen)
		}
		part["kind"] = wordCompelled
		part["params"] = params
	case wordDamage, wordMaxHP, wordInitiative:
		n, err := number(e, fields[kind], at)
		if err != nil {
			return err
		}
		part["kind"] = changeKind[kind]
		part["amount"] = map[string]any{"fixed": n}
		whenWords = changeWhen[kind]
	}
	if raw, ok := fields[wordWhen]; ok {
		whenEntry, _ := lookup(place, wordWhen)
		guard, err := c.lx.when(raw, path+"."+wordWhen, kind, whenWords, whenEntry.holds)
		if err != nil {
			return err
		}
		part["when"] = guard
	}
	if edge != nil {
		if err := c.cancels(edge, part["when"], path); err != nil {
			return err
		}
	}
	key := fmt.Sprintf("change-%d", len(c.benefits))
	c.parts[key] = part
	c.benefits = append(c.benefits, key)
	return nil
}

// rollEdge is one advantage or disadvantage change, kept to meet its opposite.
type rollEdge struct {
	word, value string
	at          string
}

// cancels refuses a change whose opposite is already in this status with the
// same value and the same when: advantage and disadvantage on one roll cancel
// to one d20, so the pair can never do anything. Two entries of the SAME word
// are not this: they stack as they always did. The refusal is worded to be true
// whichever of the two was written first.
func (c *compiler) cancels(edge *rollEdge, guard any, path string) error {
	raw, err := jsonv2.Marshal(guard, jsonv2.Deterministic(true))
	if err != nil {
		return err
	}
	edge.at = path
	key := edge.value + "|" + string(raw)
	if c.edges == nil {
		c.edges = map[string]*rollEdge{}
	}
	opposite := wordAdvantage
	if edge.word == wordAdvantage {
		opposite = wordDisadvantage
	}
	if other, ok := c.edges[opposite+"|"+key]; ok {
		return refuse(path, "%s: %s: %s cancels %s: %s at %s, which has the same value and the same when: the roll is made with one d20 and neither does anything; remove one of the two entries", path, edge.word, edge.value, opposite, other.value, other.at)
	}
	if _, ok := c.edges[edge.word+"|"+key]; !ok {
		c.edges[edge.word+"|"+key] = edge
	}
	return nil
}

// factTargetHolds is the fact a when's target_holds compiles to, its value
// the status's id; [CompileStatus] makes it [TargetHolds] of the id, Yes.
const factTargetHolds = "target.holds"

// statusID reads a when's target_holds: a status's id, as [CheckID] takes
// one, never a hole. Whether the game has it is asked where the whole
// list is read ([CheckWorld], [CheckAuthored]).
func (l lex) statusID(raw jsontext.Value, path string) (string, error) {
	var id string
	if err := jsonv2.Unmarshal(raw, &id); err != nil || strings.TrimSpace(id) == "" {
		return "", refuse(path, "%s: must be a status's id, such as poisoned", path)
	}
	if err := notAHole(id, path); err != nil {
		return "", err
	}
	if err := CheckID(id); err != nil {
		return "", refuse(path, "%s: %v", path, err)
	}
	return id, nil
}

func (l lex) when(raw jsontext.Value, path, kind string, allowed []string, place Place) (map[string]any, error) {
	fields, err := l.object(raw, path, place)
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return nil, refuse(path, "%s: is empty; leave it out, or name one of: %s", path, l.wordsAt(place))
	}
	words := make([]string, 0, len(fields))
	for word := range fields {
		words = append(words, word)
	}
	slices.Sort(words)
	var facts []map[string]any
	for _, word := range words {
		e, ok := lookup(place, word)
		if !ok {
			return nil, refuse(path+"."+word, "%s.%s: not a when word; one of: %s", path, word, l.wordsAt(place))
		}
		if !slices.Contains(allowed, word) {
			can := "nothing: it takes no when"
			if len(allowed) > 0 {
				can = strings.Join(allowed, ", ")
			}
			return nil, refuse(path+"."+word, "%s.%s: %s cannot be narrowed by %s; it can use %s", path, word, kind, word, can)
		}
		if word == wordTargetHolds {
			id, err := l.statusID(fields[word], path+"."+word)
			if err != nil {
				return nil, err
			}
			facts = append(facts, map[string]any{"fact": map[string]any{"name": factTargetHolds, "op": "eq", "value": id}})
			continue
		}
		v, err := l.oneOf(e, fields[word], path+"."+word)
		if err != nil {
			return nil, err
		}
		switch word {
		case wordAbility:
			facts = append(facts, map[string]any{"fact": map[string]any{"name": "action.ability", "op": "eq", "value": v.to}})
		case wordAttack:
			facts = append(facts, map[string]any{"fact": map[string]any{"name": v.to, "op": "eq", "value": true}})
		}
	}
	if len(facts) == 1 {
		return facts[0], nil
	}
	return map[string]any{"all": facts}, nil
}

func (c *compiler) rule(raw jsontext.Value, path string, place Place) error {
	fields, err := c.lx.object(raw, path, place)
	if err != nil {
		return err
	}
	if len(fields) != 1 {
		return refuse(path, "%s: one rule per entry; a rule is one of: %s", path, c.lx.wordsAt(place))
	}
	for word, value := range fields {
		e, ok := lookup(place, word)
		if !ok {
			return refuse(path+"."+word, "%s.%s: not a maintenance rule; one of: %s", path, word, c.lx.wordsAt(place))
		}
		key := fmt.Sprintf("ends-%d", len(c.maintenance))
		if word == wordTurnsHalve || word == wordRoundsHalve {
			// Halving names belong only to the matching count the giver sets.
			if err := c.halves(value, path, word); err != nil {
				return err
			}
			continue
		}
		if word == wordSaveWhen {
			if err := c.saveWhen(e, value, path); err != nil {
				return err
			}
			continue
		}
		if word == wordOneAtATime {
			if err := c.oneAtATime(value, path); err != nil {
				return err
			}
			continue
		}
		if word == wordConcentration {
			if err := c.concentrates(e, value, path); err != nil {
				return err
			}
			continue
		}
		if e.shape == ShapeText {
			// ends_when_given: the id of what lifts it, which need not exist here.
			given, err := text(value, path+"."+word)
			if err != nil {
				return err
			}
			given = strings.TrimSpace(given)
			if err := c.notItself(given, path+"."+word); err != nil {
				return err
			}
			c.parts[key] = map[string]any{"kind": "end_when_given", "params": map[string]any{"given": given}}
			c.maintenance = append(c.maintenance, key)
			continue
		}
		if e.shape == ShapeEntries {
			if err := c.endsAfterGiven(e, value, path+"."+word); err != nil {
				return err
			}
			continue
		}
		v, err := c.lx.oneOf(e, value, path+"."+word)
		if err != nil {
			return err
		}
		c.parts[key] = map[string]any{"kind": "end_on", "params": map[string]any{"beat": v.to, "reason": v.reason}}
		c.maintenance = append(c.maintenance, key)
	}
	return nil
}

// concentrates reads a concentration rule: the save its keeper makes, which is
// one of the values of the word. It adds the one concentration part to the
// status's maintenance, as a spell's maintenance carries it. The word is
// written once, so a library never meets the second claim first.
func (c *compiler) concentrates(e entry, raw jsontext.Value, path string) error {
	at := path + "." + wordConcentration
	save, err := c.lx.oneOf(e, raw, at)
	if err != nil {
		return err
	}
	if c.concentration != "" {
		return refuse(at, "%s: concentration is already written at %s; a status is kept up by concentration once", at, c.concentration)
	}
	if c.groupAt != "" {
		return refuse(at, "%s: a status is one of one group, and %s is written at %s", at, wordOneAtATime, c.groupAt)
	}
	c.concentration = path
	part := map[string]any{"kind": "concentration"}
	if save.to != string(abilities.CON) {
		// Constitution is what the part asks for when it is told nothing, so it
		// is written as nothing: the library is what it was before another save
		// could be named.
		part["params"] = map[string]any{"ability": save.to}
	}
	c.parts["concentration"] = part
	c.maintenance = append(c.maintenance, "concentration")
	return nil
}

// saveWhen reads a save_when rule: an object of on, ability, dc and ends_on, each
// written. It adds the part that asks for the saving throw, an ending of the
// status, at the place the rule was written.
func (c *compiler) saveWhen(e entry, raw jsontext.Value, path string) error {
	at := path + "." + wordSaveWhen
	if c.saveWhenAt != "" {
		return refuse(at, "%s: %s is already written at %s; a status writes it once", at, wordSaveWhen, c.saveWhenAt)
	}
	fields, err := c.lx.object(raw, at, e.holds)
	if err != nil {
		return err
	}
	written := make([]string, 0, len(fields))
	for word := range fields {
		written = append(written, word)
	}
	slices.Sort(written)
	for _, word := range written {
		if _, ok := lookup(e.holds, word); !ok {
			return refuse(at+"."+word, "%s.%s: not a word of %s; one of: %s", at, word, wordSaveWhen, c.lx.wordsAt(e.holds))
		}
	}
	hints := map[string]string{wordOn: "turn ends or damaged", wordAbility: "an ability", wordDC: "a number from 1 to 30, or half the damage", wordEndsOnAnswer: "success or failure"}
	for _, word := range []string{wordOn, wordAbility, wordDC, wordEndsOnAnswer} {
		if _, ok := fields[word]; !ok {
			return refuse(at+"."+word, "%s.%s: is missing; write %s: <%s>", at, word, word, hints[word])
		}
	}
	onEntry, _ := lookup(e.holds, wordOn)
	on, err := c.lx.oneOf(onEntry, fields[wordOn], at+"."+wordOn)
	if err != nil {
		return err
	}
	abilityEntry, _ := lookup(e.holds, wordAbility)
	ability, err := c.lx.oneOf(abilityEntry, fields[wordAbility], at+"."+wordAbility)
	if err != nil {
		return err
	}
	endsEntry, _ := lookup(e.holds, wordEndsOnAnswer)
	ends, err := c.lx.oneOf(endsEntry, fields[wordEndsOnAnswer], at+"."+wordEndsOnAnswer)
	if err != nil {
		return err
	}
	dcEntry, _ := lookup(e.holds, wordDC)
	params := map[string]any{"ability": ability.to, "on": on.to, "ends_on": ends.to}
	var phrase string
	if jsonv2.Unmarshal(fields[wordDC], &phrase) == nil {
		v, ok := dcEntry.valueOf(phrase)
		if !ok {
			return refuse(at+"."+wordDC, "%s.%s: %q is not one of: %s, or a whole number from 1 to 30", at, wordDC, phrase, c.lx.valueWords(dcEntry))
		}
		if on.to != "damaged" {
			return refuse(at+"."+wordDC, "%s.%s: %s is asked for only when on is damaged", at, wordDC, phrase)
		}
		params["dc_from"] = v.to
	} else {
		var n int
		if err := jsonv2.Unmarshal(fields[wordDC], &n); err != nil || n < UntilSaveDCMin || n > UntilSaveDCMax {
			return refuse(at+"."+wordDC, "%s.%s: must be a whole number from %d to %d, or half the damage", at, wordDC, UntilSaveDCMin, UntilSaveDCMax)
		}
		params["dc"] = n
	}
	c.saveWhenAt = path
	c.parts["save-when"] = map[string]any{"kind": "end_on_save", "params": params}
	c.maintenance = append(c.maintenance, "save-when")
	return nil
}

// seenId reads the id a body_does or drawn_on change names: three segments, with
// the type activities for what the body does and visuals for what is drawn, which
// is the shape a placed creature's default activity is checked by. Nothing here
// knows which activities or visuals exist. A body does one thing, and a visual is
// drawn once.
func (c *compiler) seenId(kind string, raw jsontext.Value, path, at string) (string, error) {
	id, err := text(raw, at)
	if err != nil {
		return "", err
	}
	wantType, what := "activities", "an activity"
	if kind == wordDrawnOn {
		wantType, what = "visuals", "a visual"
	}
	ref, err := core.ParseString(id)
	if err != nil || ref.Type != wantType {
		return "", refuse(at, "%s: %q is not %s id: write module:%s:name, such as dnd5e:%s:%s", at, id, what, wantType, wantType, map[string]string{"activities": "drunken-sway", "visuals": "flames"}[wantType])
	}
	if kind == wordBodyDoes {
		if c.bodyDoesAt != "" {
			return "", refuse(at, "%s: %s is already written at %s; a status says its body does one thing", at, wordBodyDoes, c.bodyDoesAt)
		}
		c.bodyDoesAt = path
		return id, nil
	}
	if first, ok := c.drawnOn[id]; ok {
		return "", refuse(at, "%s: %q is already drawn at %s; write each visual once", at, id, first)
	}
	if c.drawnOn == nil {
		c.drawnOn = map[string]string{}
	}
	c.drawnOn[id] = path
	return id, nil
}

// groupName is what a group may be called: a short id.
var groupName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

// oneAtATime reads a one_at_a_time rule: the name of the group the status is
// one of. It is not an ending, so it adds no maintenance entry here; the part
// that claims the group is added with the rest of the status's own parts.
func (c *compiler) oneAtATime(raw jsontext.Value, path string) error {
	at := path + "." + wordOneAtATime
	name, err := text(raw, at)
	if err != nil {
		return err
	}
	if !groupName.MatchString(name) {
		return refuse(at, "%s: a group is named by a short id of lowercase letters, digits and hyphens, not %q", at, name)
	}
	if name == "concentration" {
		return refuse(at, "%s: the group %q is joined by the concentration word, not by naming it", at, name)
	}
	if strings.HasSuffix(name, KeptSuffix) {
		return refuse(at, "%s: the group %q ends with %q, which names the record a giver keeps (kept_by: giver); choose a name that does not", at, name, KeptSuffix)
	}
	if strings.HasSuffix(name, TouchedSuffix) {
		return refuse(at, "%s: the group %q ends with %q, which names the marker a place gives whoever is in it (occupants); choose a name that does not", at, name, TouchedSuffix)
	}
	if c.groupAt != "" {
		return refuse(at, "%s: %s is already written at %s; a status is one of one group", at, wordOneAtATime, c.groupAt)
	}
	if c.concentration != "" {
		return refuse(at, "%s: a status is one of one group, and concentration is written at %s", at, c.concentration)
	}
	c.group, c.groupAt = name, path
	return nil
}

type halvingNames struct {
	names []string // ids in the author's order
	paths []string // where each id was written, for a refusal
}

// halves reads the id of what halves the giver's count for this unit. Each
// name is written once per unit and need not exist here.
func (c *compiler) halves(raw jsontext.Value, path, word string) error {
	at := path + "." + word
	given, err := text(raw, at)
	if err != nil {
		return err
	}
	given = strings.TrimSpace(given)
	if err := c.notItself(given, at); err != nil {
		return err
	}
	set := &c.turnHalves
	if word == wordRoundsHalve {
		set = &c.roundHalves
	}
	if i := slices.Index(set.names, given); i >= 0 {
		return refuse(at, "%s: %q is already written at %s; write each name once", at, given, set.paths[i])
	}
	set.names = append(set.names, given)
	set.paths = append(set.paths, path)
	return nil
}

// notItself refuses a status that waits to be given itself. It is one sentence
// for every word that waits for a name, and it names the status, not the word.
func (c *compiler) notItself(given, path string) error {
	if given == c.id {
		return refuse(path, "%s: a status cannot wait to be given itself: %q is this status's own id; a second giving of the same status is what again is for", path, given)
	}
	return nil
}

// endsAfterGiven reads an ends_after_given object: the id of what it waits
// for, which need not exist here, and a number in exactly one unit.
func (c *compiler) endsAfterGiven(e entry, raw jsontext.Value, path string) error {
	fields, err := c.lx.object(raw, path, e.holds)
	if err != nil {
		return err
	}
	written := make([]string, 0, len(fields))
	for word := range fields {
		written = append(written, word)
	}
	slices.Sort(written)
	for _, word := range written {
		if _, ok := lookup(e.holds, word); !ok {
			return refuse(path+"."+word, "%s.%s: not a word of %s; one of: %s", path, word, e.word, c.lx.wordsAt(e.holds))
		}
	}
	rawStatus, ok := fields[wordStatus]
	if !ok {
		return refuse(path+"."+wordStatus, "%s.%s: is missing; write %s: <the id of what it waits for>", path, wordStatus, wordStatus)
	}
	_, hasTurns := fields[wordTurns]
	_, hasRounds := fields[wordRounds]
	turnEntry, _ := lookup(e.holds, wordTurns)
	if hasTurns == hasRounds {
		if !c.lx.shows(turnEntry) {
			return refuse(path, "%s: write rounds, a whole number from 1 to 1000, such as rounds: 4", path)
		}
		return refuse(path, "%s: write exactly one of turns and rounds", path)
	}
	countEntry := turnEntry
	if hasRounds {
		countEntry, _ = lookup(e.holds, wordRounds)
	}
	unit := countEntry.word
	unitPath := path + "." + unit
	if !c.lx.shows(countEntry) {
		return refuse(unitPath, heldBackSentence, unitPath, unit)
	}
	given, err := text(rawStatus, path+"."+wordStatus)
	if err != nil {
		return err
	}
	given = strings.TrimSpace(given)
	n, err := number(countEntry, fields[unit], unitPath)
	if err != nil {
		return err
	}
	if err := c.notItself(given, path+"."+wordStatus); err != nil {
		return err
	}
	// The first one's key is after-given, and a later one's names its number, so
	// each count is told apart by its key when a status has several.
	key := "after-given"
	if c.afterGiven > 0 {
		key = fmt.Sprintf("after-given-%d", c.afterGiven+1)
	}
	c.afterGiven++
	c.parts[key] = map[string]any{"kind": "end_after_given", "params": map[string]any{"given": given, unit: n}}
	c.maintenance = append(c.maintenance, key)
	return nil
}

func (c *compiler) library() (json.RawMessage, error) {
	if len(c.benefits) == 0 && !c.mark {
		return nil, refuse(wordChanges, "changes: needs at least one change")
	}
	if len(c.maintenance) == 0 {
		return nil, refuse(wordMaintenance, "maintenance: needs at least one rule, or the status would never end")
	}
	if c.timed {
		// After the check above: the giving's until is in addition to the
		// endings the status states itself, never instead of them.
		part := map[string]any{"kind": "lapse"}
		if len(c.roundHalves.names) > 0 {
			part["params"] = map[string]any{"halved_by": c.roundHalves.names}
		}
		c.parts["lapse"] = part
		c.maintenance = append(c.maintenance, "lapse")
	}
	if c.turns > 0 {
		// The count is the part's own: it is saved with the sheet, and the
		// status ends itself at the holder's last counted turn end.
		params := map[string]any{"turn_ends": c.turns}
		if len(c.turnHalves.names) > 0 {
			// Only when there is a count to halve; left out otherwise, so a status
			// without the word is the bytes it always was.
			params["halved_by"] = c.turnHalves.names
		}
		c.parts["turns"] = map[string]any{"kind": "duration", "params": params}
		c.maintenance = append(c.maintenance, "turns")
	}
	if c.save != "" {
		// The holder's own throw, asked at each of its turn ends: hand-written
		// beside the recipe, ending the giving by its owner being removed.
		c.parts["save"] = map[string]any{"kind": "end_on_save", "params": map[string]any{"ability": c.save, "dc": c.saveDC}}
		c.maintenance = append(c.maintenance, "save")
	}
	if c.group != "" {
		// Not an ending, so after the check above that a status has one: the
		// part only claims the group.
		c.parts["group"] = map[string]any{"kind": "one_at_a_time", "params": map[string]any{"group": c.group}}
		c.maintenance = append(c.maintenance, "group")
	}
	coordinator := "recipient"
	if c.kept {
		// Kept up by its giver: the giving's own record is the giver's, so every
		// ending the author wrote is about its keeper. It ends when its last
		// receiver has left, as a spell's maintenance does, so no record is left
		// on the keeper for a receiver that no longer has anything.
		coordinator = "user"
		c.parts["empty"] = map[string]any{"kind": "until_empty"}
		c.maintenance = append(c.maintenance, "empty")
	}
	maintenance := make([]map[string]string, 0, len(c.maintenance))
	for _, key := range c.maintenance {
		maintenance = append(maintenance, map[string]string{"key": key, "part": key})
	}
	definition := map[string]any{
		"name":        c.name,
		"coordinator": coordinator,
		"maintenance": maintenance,
	}
	library := map[string]any{
		"parts":       c.parts,
		"definitions": map[string]any{c.id: definition},
	}
	if !c.mark {
		// A mark has no benefits: it is held, and it changes nothing.
		library["benefit_sets"] = map[string][]string{wordChanges: c.benefits}
		definition["benefits"] = []map[string]string{{"key": wordChanges, "set": wordChanges}}
	}
	out, err := jsonv2.Marshal(library, jsonv2.Deterministic(true))
	if err != nil {
		return nil, &Refusal{Says: err.Error(), message: ErrBadStatus.Error() + ": " + err.Error(), cause: err}
	}
	return out, nil
}

// object decodes an author's object, refusing anything else and any repeated
// key.
func (l lex) object(raw json.RawMessage, path string, place Place) (map[string]jsontext.Value, error) {
	var fields map[string]jsontext.Value
	if err := jsonv2.Unmarshal(raw, &fields); err != nil || fields == nil {
		words := l.wordsAt(place)
		if place == PlaceStatus {
			words = l.topWords()
		}
		at := path
		if place == PlaceStatus {
			at = ""
		}
		return nil, refuse(at, "%s: must be an object of: %s", path, words)
	}
	return fields, nil
}

// fields decodes an author's object of the words of place, refusing a
// word that is not one of them; word is the word that holds it, for the
// refusal.
func (l lex) fields(raw jsontext.Value, path string, place Place, word string) (map[string]jsontext.Value, error) {
	fields, err := l.object(raw, path, place)
	if err != nil {
		return nil, err
	}
	for _, w := range slices.Sorted(maps.Keys(fields)) {
		if _, ok := lookup(place, w); !ok {
			return nil, refuse(path+"."+w, "%s.%s: not a word of %s; one of: %s", path, w, word, l.wordsAt(place))
		}
	}
	return fields, nil
}

func list(raw jsontext.Value, path string) ([]jsontext.Value, error) {
	var items []jsontext.Value
	if err := jsonv2.Unmarshal(raw, &items); err != nil || items == nil {
		return nil, refuse(path, "%s: must be a list", path)
	}
	return items, nil
}

// number decodes a whole number within its word's shape's bound.
func number(e entry, raw jsontext.Value, path string) (int, error) {
	bound, ok := numberBounds[e.shape]
	if !ok {
		return 0, refuse(path, "%s: %s is not a number word", path, e.word)
	}
	var n int
	if err := jsonv2.Unmarshal(raw, &n); err != nil || n < bound.min || n > bound.max || (n == 0 && !bound.zero) {
		return 0, refuse(path, "%s: %s", path, bound.says)
	}
	return n, nil
}

func (l lex) oneOf(e entry, raw jsontext.Value, path string) (value, error) {
	var word string
	if err := jsonv2.Unmarshal(raw, &word); err != nil {
		return value{}, refuse(path, "%s: must be one of: %s", path, l.valueWords(e))
	}
	v, ok := e.valueOf(word)
	if !ok {
		return value{}, refuse(path, "%s: %q is not one of: %s", path, word, l.valueWords(e))
	}
	return v, nil
}

func (l lex) listOf(e entry, raw jsontext.Value, path string) ([]string, error) {
	var words []string
	if err := jsonv2.Unmarshal(raw, &words); err != nil || len(words) == 0 {
		return nil, refuse(path, "%s: must be a non-empty list of: %s", path, l.valueWords(e))
	}
	out := make([]string, 0, len(words))
	for i, word := range words {
		v, ok := e.valueOf(word)
		if !ok {
			return nil, refuse(fmt.Sprintf("%s[%d]", path, i), "%s[%d]: %q is not one of: %s", path, i, word, l.valueWords(e))
		}
		if slices.Contains(out, v.to) {
			return nil, refuse(fmt.Sprintf("%s[%d]", path, i), "%s[%d]: %q is listed twice", path, i, word)
		}
		out = append(out, v.to)
	}
	return out, nil
}

// narrows reports whether word, written in place, narrows the change beside it
// rather than being a change.
func narrows(place Place, word string) bool {
	e, ok := lookup(place, word)
	return ok && e.word == wordWhen && e.shape == ShapeEntries
}

// saveAbility reads the ability and the difficulty of an until save as the
// author wrote them: the ability by its word (constitution), the difficulty a
// whole number from 1 to 30. The ability is read from the save words'
// list, the six scores: a when's "no ability" is not a save's ability.
func saveAbility(save *UntilSave) (string, error) {
	e, _ := lookup(PlaceSaveWhen, wordAbility)
	v, ok := e.valueOf(save.Ability)
	if !ok {
		return "", refuse("", "until.save.ability: %q is not one of: %s", save.Ability, allWords.valueWords(e))
	}
	if save.DC < UntilSaveDCMin || save.DC > UntilSaveDCMax {
		return "", refuse("", "until.save.dc: must be a whole number from %d to %d", UntilSaveDCMin, UntilSaveDCMax)
	}
	return v.to, nil
}

// compelled reads a compelled change's object: moves, pace and cornered,
// every one required (an author never gets a silent default in what a
// compulsion does), as the [Compelled] data they map to, and whom it
// answers ([compelledWhom]).
func (c *compiler) compelled(e entry, raw jsontext.Value, at string) (map[string]any, error) {
	fields, err := c.lx.fields(raw, at, e.holds, wordCompelled)
	if err != nil {
		return nil, err
	}
	hints := map[string]string{wordMoves: "away or toward", wordPace: "walk or dash", wordCornered: "dodge or stand"}
	params := map[string]any{}
	for _, word := range []string{wordMoves, wordPace, wordCornered} {
		if _, ok := fields[word]; !ok {
			return nil, refuse(at+"."+word, "%s.%s: is missing; write %s: <%s>", at, word, word, hints[word])
		}
		entry, _ := lookup(e.holds, word)
		v, err := c.lx.oneOf(entry, fields[word], at+"."+word)
		if err != nil {
			return nil, err
		}
		params[word] = v.to
	}
	whom, err := compelledWhom(fields, at)
	if err != nil {
		return nil, err
	}
	params[wordWhom] = whom
	return params, nil
}

// compelledWhom is a compelled change's whom as a [Compelled]'s By: the
// giver's hole when whom is not written or says "giver"; "given <name>" as
// the hole name, a value the giving names (an author never writes "$",
// [notAHole]); any other text as a creature's id. An empty whom, or a
// "given" naming nothing, or a "Giver" or "Given" in another case
// ([whomOf]), is refused.
func compelledWhom(fields map[string]jsontext.Value, at string) (string, error) {
	raw, ok := fields[wordWhom]
	if !ok {
		return "$" + GiverHole, nil
	}
	whom, err := text(raw, at+"."+wordWhom)
	if err != nil {
		return "", err
	}
	by, _, why := whomOf(whom)
	if why != "" {
		return "", refuse(at+"."+wordWhom, "%s.%s: %q %s", at, wordWhom, strings.TrimSpace(whom), why)
	}
	return by, nil
}

// whomOf reads an author's whom (written non-empty): the [Compelled] By it
// stands for and how it is said. "giver" is the giver's hole, the one who
// gave it; "given <name>" is the hole name, a value the giving names; any
// other text is a creature's id, said as written. why, when not empty, is
// why whom is refused: a "given" that does not name one value, or a first
// word that is "giver" or "given" in another case ("Giver"). That is
// refused rather than folded: an id is read as written, case and all, so
// "Giver" read as the giver would be the one text whose case is ignored,
// and read as an id it would be a creature the author never meant; a
// refusal says which word to write, and surprises no one.
func whomOf(whom string) (by, said, why string) {
	whom = strings.TrimSpace(whom)
	words := strings.Fields(whom)
	for _, keyword := range []string{"giver", "given"} {
		if words[0] != keyword && strings.EqualFold(words[0], keyword) {
			return "", "", fmt.Sprintf("is written %s: whom's words are lower-case (giver, given <name>); a creature's id is not one of them", keyword)
		}
	}
	switch {
	case whom == "giver":
		return "$" + GiverHole, "the one who gave it", ""
	case words[0] != "given":
		return whom, whom, ""
	case len(words) != 2:
		return "", "", "names no value; write giver, a creature's id, or given <name>"
	}
	return "$" + words[1], "the one its giving names as " + words[1], ""
}
