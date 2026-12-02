// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// predicate.go is THE PREDICATE, the designer's noun (rpg-project#375, the
// hold-out design §2): one authorable grammar, used by more than one field.
//
// A disposition's `until` takes one; a placement's `arrives` (step B) takes
// the same one; an authored ending (step B, R10) takes the same one again.
// The second consumer arriving inside the same slice is what earned the
// grammar a type of its own rather than a field per form on each consumer
// (the second-instance law). Four forms today, and the set is CLOSED: it
// grows one form per use case, sealed the way [encounter.Trigger] is — every
// form here compiles to one of those, so the engine has one evaluator and the
// file has one spelling.
//
//	until:   { round: 6 }
//	until:   { down: chief }
//	until:   { fact: saved-wiseman }
//	when:    { stance: { between: [raiders, party], is: neutral } }
//	requires: { not: { fact: caught-in-kitchen } }
//
// # Exactly one key
//
// A predicate that says two things is not two predicates, it is an author who
// has not decided, and it is refused naming both keys rather than read as
// either. A predicate that says nothing is refused too — nothing is defaulted
// (rpg-toolkit#1033), and there is no "until forever".
//
// # Read by hand, refused by name
//
// The decoder's KnownFields does not reach inside a custom unmarshaler, so
// the unknown-key refusal every other hand-read shape in this package makes
// ([PositionSpec], [WallSpec], [DoorSpec], [PlaceSpec]) is made here too, in
// the same words.

// PredicateSpec is one authored predicate: exactly one of the four forms.
//
// Pointers and empty strings mean "not this form"; [PredicateSpec.Form]
// names which one it is. The struct carries every form rather than being
// an interface so a validator can name the field it is about in the file's
// own path (`dispositions[0].until.down`).
type PredicateSpec struct {
	// Round is the `{ round: N }` form: true when any fight in the run has
	// started round N (design R9 — the fight's own clock; outside a fight it
	// never holds). N is at least 1, refused otherwise.
	Round *int

	// Down is the `{ down: <placement id> }` form: true when that member is
	// Down. Must name a MONSTER placement in this file — a prop cannot fall.
	Down string

	// Fact is the `{ fact: <id> }` form: on `until`, true when the faction's
	// mind knows the fact; on `arrives`, when anyone in the run does (design
	// R5 — two grains, one spelling). A fact id is a plain string declared by
	// mention; the dungeon does not require any record to reveal it (R8: the
	// dungeon allows, the scenario refuses).
	Fact string

	// Stance is the `{ stance: { between: [a, b], is: <word> } }` form:
	// true when the pair's stance folds to that value. Both factions must
	// exist (`party` allowed), and the word is one of hostile, neutral,
	// allied.
	Stance *StancePredicateSpec

	// Carries is the `{ carries: <prop id> }` form (rpg-project#569, the
	// word since rpg-project#1005): true when the SPEAKER carries that prop.
	// LEGAL ONLY AS AN OPTION'S `requires` — it reads one character's
	// pockets at the moment they speak, and an until, an arrival or an
	// ending has no speaker, so each refuses it by name ([grammar.predicate]).
	// Must name a placed prop somebody can pick up.
	Carries string

	// RetiredHolds is a `{ holds: <id> }` still written (rpg-project#1005):
	// once carrying a prop, briefly what someone had in mind. It is read only
	// to be refused, naming `carries` or `noted` by what the id is
	// ([holdsRetired]); no `holds` key is legal in a predicate.
	RetiredHolds string

	// Left is the `{ left: <exit id> }` form (rpg-project#716, ruled
	// 2026-10-29): true when the last standing party member has left by
	// that exit. LEGAL ONLY AS AN ENDING'S `when` — leaving is the end of
	// the run, so nothing can turn, arrive or be spoken for after it — and
	// refused by name everywhere else ([grammar.predicate]). Must name an
	// exit this file declares.
	Left string

	// Not is the `{ not: <one predicate> }` form (rpg-project#719): true
	// when the inner predicate does not, judged where and when the inner one
	// is (the engine's [encounter.TriggerNot]). SCOPED BY WHAT IT WRAPS: a
	// `not` of `carries` only on an option's `requires`, of `left` only on an
	// ending's `when`, each refused elsewhere in the inner form's own words.
	// On an until, an arrival or an ending's `when` it is waited for, and a
	// `not` of a fact, a round or a fall holds from the start, so only a
	// `not` of a stance the pair can turn away from is legal there
	// ([grammar.not]). Never a `not` of a `not`.
	Not *PredicateSpec

	// Noted is the `{ noted: <topic> }` form (rpg-project#928, the word
	// since rpg-project#1005): true when THE OTHER PARTY has noted that topic
	// about "me" — on an option's `requires`, the creature spoken to has
	// noted it about the speaker; on a post's `pass`, the post's holder has
	// noted it about the walker ([encounter.TriggerRecognized]). LEGAL ONLY
	// ON A CREATURE'S OPTION'S `requires` AND A POST'S `pass` (and a `not` of
	// it there): a prop notes nothing about anybody, and an until, an
	// arrival or an ending never waits on it. Must name a topic something in
	// the document gives, and not a prop: carrying a prop is `carries`.
	Noted string

	// NotedAs is the value the note must carry (rpg-project#1007): the
	// `as` of `{ noted: { topic: standing, as: warned } }`. Empty asks whether
	// the topic is noted at all, whatever it carries. Non-empty must be a
	// value some give of that topic carries.
	NotedAs string

	// NotedAbout is whom the note is about (rpg-project#989, slice 8i): the
	// `about` of `{ noted: { topic: admitted, about: anyone } }`, one of the
	// who-words the table allows in a line's `requires` ([encounter.WhoInRequires]).
	// Empty and `the_speaker` mean what a plain `noted:` means. `anyone` asks
	// whether the creature spoken to has noted the topic about anybody, the
	// speaker included; it takes no `as`, and is for a line, never a pass.
	NotedAbout string

	// Has is the `{ has: { item: <id> } }` or `{ has: { coins: 5 gp } }` form
	// (rpg-project#1448): true when the SPEAKER has the item, or at least the
	// sum. LEGAL ONLY AS A LINE'S `requires` (and under a `not` there): the
	// encounter looks a key up in what its host says the speaker meets, and
	// an until, an arrival, an ending, a post's pass or a routine's guard has
	// no speaker and no host to ask, so each refuses it by name.
	Has *HasSpec
}

// HasSpec is the `has` form's own object: exactly one of an item the speaker
// carries and a sum they have. The compiler checks an item's id against the
// site's `customItems` and a sum's SHAPE; which words are coins is the rules'
// table, which the encounter may not import.
type HasSpec struct {
	// Item is `item: <id>`, an entry of this site's `customItems`.
	Item string

	// Coins is `coins: 5 gp`, one whole number above zero and its unit.
	Coins string
}

// hasForm is the sentence a `has` is refused with when it is not one of its
// two shapes.
const hasForm = "a has is { item: <id> } or { coins: 5 gp }, exactly one of them"

// UnmarshalYAML reads a has, refusing an unknown key by name and a has that
// says both, or neither, as an author halfway through it.
func (h *HasSpec) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: %s", value.Line, hasForm)
	}
	for i := 0; i+1 < len(value.Content); i += 2 {
		if key := value.Content[i]; key.Value != "item" && key.Value != "coins" {
			return fmt.Errorf("line %d: field %s not found in a has: %s", key.Line, key.Value, hasForm)
		}
	}
	var body struct {
		Item  string `yaml:"item"`
		Coins string `yaml:"coins"`
	}
	if err := value.Decode(&body); err != nil {
		return err
	}
	switch {
	case body.Item != "" && body.Coins != "":
		return fmt.Errorf("line %d: a has says both `item` and `coins`: %s", value.Line, hasForm)
	case body.Item == "" && body.Coins == "":
		return fmt.Errorf("line %d: a has says nothing: %s", value.Line, hasForm)
	}
	h.Item, h.Coins = body.Item, body.Coins

	return nil
}

// Key is what the encounter compares: the item's id, or the sum as written,
// trimmed. The encounter never interprets it.
func (h *HasSpec) Key() encounter.HasKey {
	if h.Item != "" {
		return encounter.HasKey(h.Item)
	}

	return encounter.HasKey(strings.TrimSpace(h.Coins))
}

// StancePredicateSpec is the stance form's own object: the pair, and the
// word the pair's stance must fold to. ONE nested key rather than two flat
// ones, so a predicate stays "exactly one key" for every form.
type StancePredicateSpec struct {
	// Between is the two factions, unordered — the same pair a disposition
	// names. REQUIRED.
	Between [2]string `yaml:"between"`

	// Is is the stance the pair must fold to: hostile, neutral, or allied.
	// REQUIRED.
	Is string `yaml:"is"`
}

// Predicate form names, for a refusal that says which form was meant.
const (
	predicateRound   = "round"
	predicateDown    = "down"
	predicateFact    = "fact"
	predicateStance  = "stance"
	predicateCarries = "carries"
	// predicateRetiredHolds is the retired `holds` key ([PredicateSpec.RetiredHolds]).
	predicateRetiredHolds = "holds"
	predicateLeft         = "left"
	predicateNot          = "not"

	predicateNoted = "noted"
	predicateHas   = "has"
)

// retiredPredicateKeys is every predicate key rpg-project#1005 renamed, with
// the sentence that names the word that replaced it. An old file is refused
// at load, never read under the old meaning.
var retiredPredicateKeys = map[string]string{
	"interaction": requiredInteractionIsRetired,
	"recognized": "`recognized` is now `noted`: write { noted: <topic> } " +
		"(what the creature spoken to, or a post's holder, has noted about the speaker or the walker)",
}

// predicateForms is the one sentence every predicate refusal points at.
const predicateForms = "a predicate is exactly one of { round: N }, { down: <placement id> }, " +
	"{ fact: <id> }, or { stance: { between: [a, b], is: hostile|neutral|allied } }"

// stanceForm is the stance form's own sentence.
const stanceForm = "a stance predicate is { stance: { between: [a, b], is: hostile|neutral|allied } }"

// Form names which of the four forms this predicate is, or "" for one that
// says nothing — which [Validate] refuses; a decoded predicate has exactly
// one, because [PredicateSpec.UnmarshalYAML] refused every other count.
func (p *PredicateSpec) Form() string {
	switch {
	case p == nil:
		return ""
	case p.Round != nil:
		return predicateRound
	case p.Down != "":
		return predicateDown
	case p.Fact != "":
		return predicateFact
	case p.Stance != nil:
		return predicateStance
	case p.Carries != "":
		return predicateCarries
	case p.RetiredHolds != "":
		return predicateRetiredHolds
	case p.Left != "":
		return predicateLeft
	case p.Not != nil:
		return predicateNot
	case p.Noted != "":
		return predicateNoted
	case p.Has != nil:
		return predicateHas
	default:
		return ""
	}
}

// UnmarshalYAML reads a predicate, refusing anything but exactly one of the
// four forms, and any unknown key, by name — for [PositionSpec.UnmarshalYAML]'s
// reason: a custom unmarshaler bypasses the decoder's KnownFields, and a
// typo silently dropped is exactly what Decode's strictness exists to prevent.
func (p *PredicateSpec) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: %s", value.Line, predicateForms)
	}

	var forms []string
	for i := 0; i < len(value.Content); i += 2 {
		key := value.Content[i].Value
		if why, retired := retiredPredicateKeys[key]; retired {
			return fmt.Errorf("line %d: %s", value.Content[i].Line, why)
		}
		switch key {
		case predicateRound, predicateDown, predicateFact, predicateStance, predicateCarries, predicateRetiredHolds, predicateLeft, predicateNot,
			predicateNoted, predicateHas:
			forms = append(forms, key)
		default:
			return fmt.Errorf("line %d: field %s not found in type dungeonspec.PredicateSpec",
				value.Content[i].Line, key)
		}
	}
	switch {
	case len(forms) == 0:
		return fmt.Errorf("line %d: this predicate says nothing — %s", value.Line, predicateForms)
	case len(forms) > 1:
		return fmt.Errorf("line %d: this predicate says both `%s` and `%s` — %s",
			value.Line, forms[0], forms[1], predicateForms)
	}

	var obj struct {
		Round        *int                 `yaml:"round"`
		Down         string               `yaml:"down"`
		Fact         string               `yaml:"fact"`
		Stance       *StancePredicateSpec `yaml:"stance"`
		Carries      string               `yaml:"carries"`
		RetiredHolds string               `yaml:"holds"`
		Left         string               `yaml:"left"`
		Not          *PredicateSpec       `yaml:"not"`

		Noted notedForm `yaml:"noted"`
		Has   *HasSpec  `yaml:"has"`
	}
	if err := value.Decode(&obj); err != nil {
		return err
	}
	*p = PredicateSpec{
		Round: obj.Round, Down: obj.Down, Fact: obj.Fact, Stance: obj.Stance, Carries: obj.Carries, RetiredHolds: obj.RetiredHolds, Left: obj.Left,
		Not: obj.Not, Noted: obj.Noted.Topic, NotedAs: obj.Noted.As, NotedAbout: obj.Noted.About, Has: obj.Has,
	}

	// A form that decoded to its own zero value said the key and nothing
	// else — `{ fact: }` or `{ down: "" }` — which is the same author halfway
	// through as an empty predicate, and refused the same way.
	if p.Form() == "" {
		return fmt.Errorf("line %d: this predicate's `%s` says nothing — %s", value.Line, forms[0], predicateForms)
	}

	return nil
}

// notedForm is what `noted:` is written as (rpg-project#1007): a plain word,
// the topic, or a mapping of exactly `topic` (required) and `as` (optional).
type notedForm struct {
	Topic string
	As    string
	// About is whom the note is about (rpg-project#989); empty when not written.
	About string
}

// notedKeys is every key a noted mapping takes, in the order a refusal lists them.
var notedKeys = []string{"topic", "as", "about"}

// UnmarshalYAML reads a noted as a plain word or a mapping, refusing any other
// key by name and line, and a mapping with no topic as an author halfway
// through it.
func (n *notedForm) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return value.Decode(&n.Topic)
	}
	for i := 0; i+1 < len(value.Content); i += 2 {
		if key := value.Content[i]; !slices.Contains(notedKeys, key.Value) {
			return fmt.Errorf("line %d: field %s not found in a noted: a noted takes %s",
				key.Line, key.Value, strings.Join(notedKeys, ", "))
		}
	}
	var body struct {
		Topic string `yaml:"topic"`
		As    string `yaml:"as"`
		About string `yaml:"about"`
	}
	if err := value.Decode(&body); err != nil {
		return err
	}
	if body.Topic == "" {
		return fmt.Errorf("line %d: a noted names the topic: write `noted: { topic: <topic>, as: <value> }`", value.Line)
	}
	n.Topic, n.As, n.About = body.Topic, body.As, body.About

	return nil
}

// UnmarshalYAML reads the stance form's object, refusing an unknown key and a
// missing half by name — both `between` and `is` are the form, and one
// without the other is an author halfway through it.
func (s *StancePredicateSpec) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: %s", value.Line, stanceForm)
	}
	var sawBetween, sawIs bool
	for i := 0; i < len(value.Content); i += 2 {
		switch key := value.Content[i].Value; key {
		case "between":
			sawBetween = true
		case "is":
			sawIs = true
		default:
			return fmt.Errorf("line %d: field %s not found in type dungeonspec.StancePredicateSpec",
				value.Content[i].Line, key)
		}
	}
	if !sawBetween {
		return fmt.Errorf("line %d: a stance predicate does not say which pair (`between: [a, b]`) — %s",
			value.Line, stanceForm)
	}
	if !sawIs {
		return fmt.Errorf("line %d: a stance predicate does not say which stance (`is: hostile|neutral|allied`) — %s",
			value.Line, stanceForm)
	}
	var obj struct {
		Between [2]string `yaml:"between"`
		Is      string    `yaml:"is"`
	}
	if err := value.Decode(&obj); err != nil {
		return err
	}
	s.Between, s.Is = obj.Between, obj.Is

	return nil
}

// String renders the predicate the way the file spells it, for a refusal
// that quotes it back.
func (p *PredicateSpec) String() string {
	switch p.Form() {
	case predicateRound:
		return fmt.Sprintf("{ round: %d }", *p.Round)
	case predicateDown:
		return fmt.Sprintf("{ down: %s }", p.Down)
	case predicateFact:
		return fmt.Sprintf("{ fact: %s }", p.Fact)
	case predicateStance:
		return fmt.Sprintf("{ stance: { between: [%s], is: %s } }",
			strings.Join(p.Stance.Between[:], ", "), p.Stance.Is)
	case predicateCarries:
		return fmt.Sprintf("{ carries: %s }", p.Carries)
	case predicateRetiredHolds:
		return fmt.Sprintf("{ holds: %s }", p.RetiredHolds)
	case predicateLeft:
		return fmt.Sprintf("{ left: %s }", p.Left)
	case predicateNot:
		return fmt.Sprintf("{ not: %s }", p.Not.String())
	case predicateNoted:
		if p.NotedAbout != "" {
			as := ""
			if p.NotedAs != "" {
				as = ", as: " + p.NotedAs
			}
			return fmt.Sprintf("{ noted: { topic: %s%s, about: %s } }", p.Noted, as, p.NotedAbout)
		}
		if p.NotedAs != "" {
			return fmt.Sprintf("{ noted: { topic: %s, as: %s } }", p.Noted, p.NotedAs)
		}
		return fmt.Sprintf("{ noted: %s }", p.Noted)
	case predicateHas:
		if p.Has.Item != "" {
			return fmt.Sprintf("{ has: { item: %s } }", p.Has.Item)
		}
		return fmt.Sprintf("{ has: { coins: %s } }", p.Has.Coins)
	default:
		return "{ }"
	}
}

// UntilSpec is a disposition's `until` (rpg-project#717): one step written
// as a mapping, or a list of steps. List records which spelling the file
// used, so a refusal names `until` or `until[j]` as the author wrote it.
type UntilSpec struct {
	// Steps is every step, in the file's order. At least one.
	Steps []UntilStepSpec

	// List is whether the file wrote a list, even a list of one.
	List bool
}

// UntilStepSpec is one step: a predicate, and the stance it turns the pair
// to, or empty for the other of hostile and neutral.
type UntilStepSpec struct {
	// Predicate is the step's one predicate ([PredicateSpec]).
	Predicate PredicateSpec

	// Then is `then:`, hostile, neutral or allied, or empty.
	Then string
}

// UnmarshalYAML reads one step written as a mapping or a list of steps, and
// refuses an empty list by name.
func (u *UntilSpec) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.MappingNode:
		var step UntilStepSpec
		if err := step.UnmarshalYAML(value); err != nil {
			return err
		}
		*u = UntilSpec{Steps: []UntilStepSpec{step}}

		return nil
	case yaml.SequenceNode:
		if len(value.Content) == 0 {
			return fmt.Errorf("line %d: this until lists no steps — write a step, or drop the until", value.Line)
		}
		out := UntilSpec{List: true}
		for _, item := range value.Content {
			var step UntilStepSpec
			if err := step.UnmarshalYAML(item); err != nil {
				return err
			}
			out.Steps = append(out.Steps, step)
		}
		*u = out

		return nil
	default:
		return fmt.Errorf("line %d: an until is one step, { <predicate>, then: <stance> }, or a list of them: %s",
			value.Line, predicateForms)
	}
}

// UnmarshalYAML reads one step: its `then:`, and every other key as the
// step's predicate, refused by [PredicateSpec.UnmarshalYAML]'s own rules.
func (s *UntilStepSpec) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: an until step is { <predicate>, then: <stance> }: %s", value.Line, predicateForms)
	}
	rest := *value
	rest.Content = nil
	var then string
	for i := 0; i < len(value.Content); i += 2 {
		if value.Content[i].Value == "then" {
			if err := value.Content[i+1].Decode(&then); err != nil {
				return err
			}
			continue
		}
		rest.Content = append(rest.Content, value.Content[i], value.Content[i+1])
	}
	var pred PredicateSpec
	if err := pred.UnmarshalYAML(&rest); err != nil {
		return err
	}
	*s = UntilStepSpec{Predicate: pred, Then: then}

	return nil
}
