// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// statusData is a status as it is written, read by Decode and written by
// Encode.
type statusData struct {
	Title    string        `json:"title,omitempty"`
	Detail   string        `json:"detail,omitempty"`
	Fleeting bool          `json:"fleeting,omitempty"`
	Again    effects.Again `json:"again,omitempty"`
	// Deepens is what a second giving fills on the held copy, written only
	// beside "again": "deepen".
	Deepens *deepenData `json:"deepens,omitempty"`
	// Refused is the words a refused second giving is told in, read by
	// [Game.RefusesGiving] from the text. A [Status] does not carry it:
	// [Decode] reads past it.
	Refused string `json:"refused,omitempty"`
	// Told is [ToldNever] for a status a player is never told of, and empty
	// for every other ([Game.Quiet]). A [Status] does not carry it: [Decode]
	// reads past it, once it has checked it, and refuses beside it refused
	// words, an offer, an answer and a show (each would tell a player of
	// it). Every copy a game gives of it carries it as a mark
	// ([TellingOf]).
	Told          Telling                 `json:"told,omitempty"`
	Resources     map[string]resourceData `json:"resources,omitempty"`
	EndsWhenEmpty []string                `json:"ends_when_empty,omitempty"`
	Ends          []endingData            `json:"ends,omitempty"`
	Effects       []effectData            `json:"effects,omitempty"`
}

// resourceData is one resource as it is written: its max and where it
// starts.
type resourceData struct {
	Max   int    `json:"max"`
	Start int    `json:"start"`
	From  string `json:"from,omitempty"`
}

// endingData is one ending as it is written.
type endingData struct {
	Name   string            `json:"name,omitempty"`
	On     []effects.Subject `json:"on,omitempty"`
	When   []effects.When    `json:"when,omitempty"`
	Unless []effects.Subject `json:"unless,omitempty"`
	Grace  bool              `json:"grace,omitempty"`
	Why    effects.Value     `json:"why,omitempty"`
}

// effectData is one effect as it is written.
type effectData struct {
	Name    string                       `json:"name,omitempty"`
	OncePer subjectList                  `json:"once_per,omitempty"`
	On      []effects.Subject            `json:"on,omitempty"`
	When    []effects.When               `json:"when,omitempty"`
	From    string                       `json:"from,omitempty"`
	Drain   map[string]amountData        `json:"drain,omitempty"`
	Fill    map[string]amountData        `json:"fill,omitempty"`
	Do      []map[string]json.RawMessage `json:"do,omitempty"`
}

// deepenData is a status's [effects.Deepening] as it is written: the
// "resource" a second giving fills on the held copy and "by" how much, an
// amount as a drain or fill writes it (the leaf's check takes only a
// number of at least 1).
type deepenData struct {
	Resource string     `json:"resource,omitempty"`
	By       amountData `json:"by"`
}

// amountData is a pool amount as it is written: a number, "all", or the
// name of a number the event carries.
type amountData pools.Amount

// UnmarshalJSON reads a number, "all", or any other text as the name of a
// number the event carries. It fails on anything else.
func (a *amountData) UnmarshalJSON(data []byte) error {
	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		*a = amountData{N: n}
		return nil
	}
	var word string
	if err := json.Unmarshal(data, &word); err != nil {
		return fmt.Errorf("an amount is a number, \"all\" or a name, not %s", data)
	}
	if word == "all" {
		*a = amountData{All: true}
		return nil
	}
	*a = amountData{From: word}
	return nil
}

// subjectList is an effect's once_per as it is written: one event as a
// string, or a list of them.
type subjectList []effects.Subject

// UnmarshalJSON reads a single string or a list of strings, and fails on
// anything else.
func (ss *subjectList) UnmarshalJSON(data []byte) error {
	var one effects.Subject
	if err := json.Unmarshal(data, &one); err == nil {
		*ss = subjectList{one}
		return nil
	}
	var list []effects.Subject
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("once_per is an event or a list of them, not %s", data)
	}
	*ss = list
	return nil
}

// MarshalJSON writes one subject as a string and any other number as a
// list.
func (ss subjectList) MarshalJSON() ([]byte, error) {
	if len(ss) == 1 {
		return json.Marshal(string(ss[0]))
	}
	return json.Marshal([]effects.Subject(ss))
}

// MarshalJSON writes a as a number, "all", or a name.
func (a amountData) MarshalJSON() ([]byte, error) {
	switch {
	case a.All:
		return json.Marshal("all")
	case a.From != "":
		return json.Marshal(a.From)
	}
	return json.Marshal(a.N)
}

// Decode reads the status called name, written as data: its "title" and "detail" (what
// players call it and what it says of itself), whether it is "fleeting"
// (never held: it does what it does on "taken" and is gone), what happens
// when it is given "again" ("replace", "stack", "overlap", "ignore" or
// "deepen"; it must be written), what a "deepen" giving "deepens" (the
// "resource" it fills on the held copy and "by" how much), its "resources" (each with "max" and "start", or
// "from", the name of the giving's number that is both, which [Game.Give]
// resolves; a resource may start empty), the resources it "ends_when_empty", its
// "ends" (each with "name", "on", "when", "unless", "grace" and "why", a
// reason such as [ReasonRested]), and its
// "effects" (each with "name", "on", "when", "from", "drain", "fill",
// "once_per", an event or a list of them, and "do"). An amount drained or filled is a
// number, "all", or the name of a number the event carries. Each do is
// named by "kind", with that kind's fields beside it.
//
// It fails on a field no part has, on a value a closed fact or field
// cannot take (see [Values]; a hole filled with "poisn" for a damage type
// is refused here, so [Game.Give] refuses it too; a hole not yet filled,
// "$type", is let through, as a Go value's encoding still holds it), on a do with a missing or unknown kind,
// on an event or fact name this package does not have (a "when" may also
// name one of the status's own resources, and anything at all under
// "from"), and on whatever [effects.Status.Check] refuses. The status it
// returns is named name, which the leaf's check needs before anything else:
// a status is told apart by its name.
func Decode(name string, data []byte) (Status, error) {
	var in statusData
	if err := strict(data, &in); err != nil {
		return Status{}, fmt.Errorf("decode status: %w", err)
	}
	if in.Told != "" && in.Told != ToldNever {
		return Status{}, fmt.Errorf("told cannot be %q: it is %q or left out", in.Told, ToldNever)
	}
	if in.Told == ToldNever && in.Refused != "" {
		return Status{}, fmt.Errorf("a status told %q has no refused words: they would tell a player of it", ToldNever)
	}
	out := Status{Title: in.Title, Detail: in.Detail, Fleeting: in.Fleeting, EndsWhenEmpty: in.EndsWhenEmpty, Again: in.Again}
	if in.Deepens != nil {
		out.Deepens = effects.Deepening{Resource: in.Deepens.Resource, By: pools.Amount(in.Deepens.By)}
	}
	for i, ending := range in.Ends {
		if err := checkValues(ending.When); err != nil {
			return Status{}, fmt.Errorf("ending %d: %w", i, err)
		}
		for _, subject := range slices.Concat(ending.On, ending.Unless) {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("ending %d: unknown event %q", i, subject)
			}
		}
		if len(ending.On) == 0 {
			return Status{}, fmt.Errorf("ending %d is on no event", i)
		}
		if ending.Why != "" && !reasons[ending.Why] && !leafReasons[ending.Why] {
			return Status{}, fmt.Errorf("ending %d: unknown reason %q", i, ending.Why)
		}
		if err := holdsOnSubjects(slices.Concat(ending.On, ending.Unless), ending.When); err != nil {
			return Status{}, fmt.Errorf("ending %d %w", i, err)
		}
		out.Ends = append(out.Ends, effects.Ending{Name: ending.Name, On: ending.On, When: ending.When, Unless: ending.Unless,
			Grace: ending.Grace, Why: ending.Why})
	}
	for name, r := range in.Resources {
		if out.Resources == nil {
			out.Resources = pools.Pool{}
		}
		out.Resources[name] = pools.Resource{Max: r.Max, Have: r.Start, From: r.From}
	}
	for i, r := range in.Effects {
		for _, subject := range r.On {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("effect %d: unknown event %q", i, subject)
			}
		}
		for _, when := range r.When {
			for _, facet := range slices.Sorted(maps.Keys(when)) {
				if _, own := in.Resources[string(facet)]; !knownFacet(facet) && !own && r.From == "" {
					return Status{}, fmt.Errorf("effect %d: unknown fact %q", i, facet)
				}
			}
		}
		if err := checkValues(r.When); err != nil {
			return Status{}, fmt.Errorf("effect %d: %w", i, err)
		}
		if err := holdsOnSubjects(r.On, r.When); err != nil {
			return Status{}, fmt.Errorf("effect %d %w", i, err)
		}
		for _, subject := range r.OncePer {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("effect %d: once per unknown event %q", i, subject)
			}
		}
		effect := Effect{Name: r.Name, On: r.On, When: r.When, From: r.From, OncePer: []effects.Subject(r.OncePer),
			Change: pools.Change{Drain: amounts(r.Drain), Fill: amounts(r.Fill)}}
		for j, rec := range r.Do {
			d, err := decodeDo(rec)
			if err != nil {
				return Status{}, fmt.Errorf("effect %d, do %d%w", i, j, err)
			}
			if err := checkDoValues(d); err != nil {
				return Status{}, fmt.Errorf("effect %d, do %d (%s): %w", i, j, rec["kind"], err)
			}
			if _, asks := d.(Offer); asks && in.Told == ToldNever {
				return Status{}, fmt.Errorf("effect %d, do %d (offer): a status told %q asks its holder nothing: an offer shows it its label and words", i, j, ToldNever)
			}
			if _, shows := d.(Show); shows && in.Told == ToldNever {
				return Status{}, fmt.Errorf("effect %d, do %d (show): a status told %q shows nothing: words or a screen act before its holder, or a sight before whoever draws the scene, would tell of it", i, j, ToldNever)
			}
			if in.Told == ToldNever && isAnswer(d) {
				return Status{}, fmt.Errorf("effect %d, do %d (%s): a status told %q answers nothing: what it answers would change a roll or a sheet with no row to say why; only its steps run", i, j, rec["kind"], ToldNever)
			}
			effect.Do = append(effect.Do, d)
		}
		out.Effects = append(out.Effects, effect)
	}
	out.Name = name
	if err := out.Check(); err != nil {
		return Status{}, err
	}
	return out, nil
}

// decodeDo reads one do by its "kind". Its error starts with what goes
// after "do <n>" in Decode's message.
func decodeDo(rec map[string]json.RawMessage) (Do, error) {
	var name string
	if err := json.Unmarshal(rec["kind"], &name); err != nil {
		return nil, errors.New(": no kind")
	}
	k, ok := kindNamed(name)
	if !ok {
		return nil, fmt.Errorf(": unknown kind %q", name)
	}
	fields := maps.Clone(rec)
	delete(fields, "kind")
	text, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf(" (%s): %w", name, err)
	}
	d, err := k.read(text)
	if err != nil {
		return nil, fmt.Errorf(" (%s): %w", name, err)
	}
	return d, nil
}

// amounts is written amounts as the pool reads them; nil stays nil.
func amounts(written map[string]amountData) map[string]pools.Amount {
	if written == nil {
		return nil
	}
	out := make(map[string]pools.Amount, len(written))
	for name, a := range written {
		out[name] = pools.Amount(a)
	}
	return out
}

// Encode writes st as data, the form [Decode] reads: its definition only
// (title, detail, fleeting, again, what it deepens, resources, endings and effects), never its Name, Link, Given or
// Marks, which belong to one giving. Decode of what Encode writes is st's
// definition again. It is how a status written as a Go value joins a
// [Game], and how an authored status is compiled ([CompileStatus]). It
// fails on a nil do.
func Encode(st Status) ([]byte, error) {
	return encode(st, beside{})
}

// beside is what a status is written with that a [Status] does not carry:
// the words a refused second giving is told in ("refused") and whether a
// player is ever told of it ("told").
type beside struct {
	refused string
	told    Telling
}

// encode is [Encode] with what a [Status] does not carry written beside
// it ([beside]): the words a refused second giving is told in ("refused")
// and [ToldNever] ("told"), each when it is not empty.
func encode(st Status, with beside) ([]byte, error) {
	out := statusData{Title: st.Title, Detail: st.Detail, Fleeting: st.Fleeting, Again: st.Again, EndsWhenEmpty: st.EndsWhenEmpty,
		Refused: with.refused, Told: with.told}
	if st.Deepens != (effects.Deepening{}) {
		out.Deepens = &deepenData{Resource: st.Deepens.Resource, By: amountData(st.Deepens.By)}
	}
	for name, r := range st.Resources {
		if out.Resources == nil {
			out.Resources = map[string]resourceData{}
		}
		out.Resources[name] = resourceData{Max: r.Max, Start: r.Have, From: r.From}
	}
	for _, ending := range st.Ends {
		out.Ends = append(out.Ends, endingData{Name: ending.Name, On: ending.On, When: ending.When, Unless: ending.Unless,
			Grace: ending.Grace, Why: ending.Why})
	}
	for i, effect := range st.Effects {
		written := effectData{Name: effect.Name, OncePer: subjectList(effect.OncePer), On: effect.On, When: effect.When,
			From: effect.From, Drain: writtenAmounts(effect.Drain), Fill: writtenAmounts(effect.Fill)}
		for j, d := range effect.Do {
			rec, err := encodeDo(d)
			if err != nil {
				return nil, fmt.Errorf("effect %d, do %d: %w", i, j, err)
			}
			written.Do = append(written.Do, rec)
		}
		out.Effects = append(out.Effects, written)
	}
	return json.Marshal(out)
}

// encodeDo writes d as an object with its "kind" beside its fields.
func encodeDo(d Do) (map[string]json.RawMessage, error) {
	name, ok := nameOf(d)
	if !ok {
		return nil, fmt.Errorf("%T is not a kind", d)
	}
	text, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	rec := map[string]json.RawMessage{}
	if err := json.Unmarshal(text, &rec); err != nil {
		return nil, err
	}
	rec["kind"], err = json.Marshal(name)
	return rec, err
}

// writtenAmounts is pool amounts as they are written; nil stays nil.
func writtenAmounts(in map[string]pools.Amount) map[string]amountData {
	if in == nil {
		return nil
	}
	out := make(map[string]amountData, len(in))
	for name, a := range in {
		out[name] = amountData(a)
	}
	return out
}

// strict decodes data into v, refusing a field v does not have.
func strict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// leafReasons are the leaf's own reasons. An ending that writes one is let
// through to effects.Status.Check, which refuses it with its own words.
var leafReasons = map[effects.Value]bool{
	effects.Emptied: true, effects.ByRule: true, effects.Ended: true, effects.Replaced: true, effects.Done: true,
}

// valueSets are the facts and kind fields whose values are a closed set,
// by the name of the set. A value outside its set is refused; an empty
// value (a hole standing in, in the whole-set check) and an unfilled hole
// ("$type") are let through.
var (
	damageTypes = wordSet(Acid, Bludgeoning, Cold, Fire, Force, Lightning, Necrotic, Piercing, Poison, Psychic,
		Radiant, Slashing, Thunder)
	// abilityScores is the six scores: what a field that is rolled or
	// looked up by its ability ([AskSave], [Use]) can take.
	abilityScores = wordSet(Str, Dex, Con, Int, Wis, Cha)
	yesNo         = wordSet(Yes, No)
	// closedFacts' [FacetAbility] is the six and [NoAbility]: what an event
	// can be true of, and so what a When can name.
	closedFacts = map[effects.Facet]map[effects.Value]bool{
		FacetType: damageTypes, FacetAbility: wordSet(Str, Dex, Con, Int, Wis, Cha, NoAbility),
		FacetReach: wordSet(Melee, Ranged), FacetWeaponKind: wordSet(Melee, Ranged),
		FacetSave: wordSet(Passed, Failed), FacetChoice: yesNo,
		FacetMode:     wordSet(ModeAdvantage, ModeDisadvantage, ModeNormal),
		FacetRollKind: wordSet(RollAttack, RollSave, RollCheck),
		FacetWhat:     wordSet(CanMove, CanAct, CanReact, CanNotice, CanSee, CanSpeak, CanUnequip),
		FacetBy:       wordSet(ByAttackRoll, BySave),
		FacetCritical: yesNo, FacetOpportunity: yesNo, FacetOffHand: yesNo, FacetUnarmed: yesNo,
		FacetMonkWeapon: yesNo, FacetShield: yesNo, FacetWithin5ft: yesNo, FacetWithin30ft: yesNo, FacetHalved: yesNo, FacetHolderSeen: yesNo,
		FacetTargetAlly: yesNo, FacetBesideHolder: yesNo, FacetHarms: yesNo, FacetToZero: yesNo,
		FacetRadiant: yesNo, FacetYourTurn: yesNo, FacetForced: yesNo, FacetProficient: yesNo,
		FacetRollerAlly: yesNo, FacetWithin60ft: yesNo, FacetHolderHeard: yesNo,
		FacetSpends: spentCapacities(),
	}
)

// spentCapacities is [FacetSpends]' values: every action-banked capacity
// and [NoCapacity].
func spentCapacities() map[effects.Value]bool {
	set := map[effects.Value]bool{NoCapacity: true}
	for _, key := range capacity.Types() {
		if capacity.IsActionBanked(key) {
			set[effects.Value(key)] = true
		}
	}
	return set
}

// Values is the closed set of values the fact can take, and false when
// its values are open (a status name, an id, a "for").
func Values(fact effects.Facet) ([]effects.Value, bool) {
	set, ok := closedFacts[fact]
	if !ok {
		return nil, false
	}
	return slices.Sorted(maps.Keys(set)), true
}

// open is a value no set holds it to: empty, or an unfilled "$" hole.
func open(v effects.Value) bool { return v == "" || strings.HasPrefix(string(v), "$") }

// checkValues refuses a when value its fact cannot take.
func checkValues(whens []effects.When) error {
	for _, when := range whens {
		for _, facet := range slices.Sorted(maps.Keys(when)) {
			set, ok := closedFacts[facet]
			if _, holds := HoldsAsked(facet); holds {
				set, ok = yesNo, true
			}
			if !ok {
				continue
			}
			for _, v := range when[facet] {
				if !open(v) && !set[v] {
					return fmt.Errorf("%q cannot be %q", facet, v)
				}
			}
		}
	}
	return nil
}

// checkDoValues refuses a kind field written with a value outside its set.
func checkDoValues(d Do) error {
	one := func(field string, v effects.Value, set map[effects.Value]bool) error {
		if !open(v) && !set[v] {
			return fmt.Errorf("%s cannot be %q", field, v)
		}
		return nil
	}
	switch d := d.(type) {
	case Grant:
		return d.Check()
	case Show:
		return d.Check()
	case Bonus:
		return one("type", d.Type, damageTypes)
	case DealDamage:
		return one("type", d.Type, damageTypes)
	case AskSave:
		return one("ability", d.Ability, abilityScores)
	case Mode:
		return one("toward", d.Toward, wordSet(ModeAdvantage, ModeDisadvantage))
	case MakeAttack:
		return one("reach", d.Reach, closedFacts[FacetReach])
	case End:
		if d.Why == "" || d.Why == WhyAsEnded || d.Why == WhyAsKeptEnded || d.Why == effects.Ended || reasons[d.Why] {
			return nil
		}
		return fmt.Errorf("why cannot be %q: an ending's reason, %q, %q or %q", d.Why, WhyAsEnded, WhyAsKeptEnded, effects.Ended)
	case Use:
		for _, a := range d.Ability {
			if err := one("ability", a, abilityScores); err != nil {
				return err
			}
		}
	case Cannot:
		for _, w := range d.What {
			if err := one("what", w, closedFacts[FacetWhat]); err != nil {
				return err
			}
		}
	case Scale:
		if d.Den < 1 || d.Num < 0 {
			return fmt.Errorf("scale %d/%d: den must be at least 1 and num at least 0", d.Num, d.Den)
		}
	case Heal:
		if d.Ceiling != nil {
			return d.Ceiling.Validate()
		}
	case Relocate:
		if strings.TrimSpace(d.To) == "" {
			return errors.New("relocate names no place")
		}
	case Compelled:
		return checkCompelled(d, one)
	case Obscures:
		return one("veil", d.Veil, wordSet(VeilHeavy, VeilLight, VeilDarkness, VeilMagicalDarkness))
	case SeesThrough:
		if d.Feet < 0 {
			return fmt.Errorf("feet cannot be %d", d.Feet)
		}
		if d.Feet != 0 && d.FeetFrom != "" {
			return fmt.Errorf("feet %d and feet_from %q cannot both be set", d.Feet, d.FeetFrom)
		}
		return one("veil", d.Veil, wordSet(VeilHeavy, VeilDarkness, VeilMagicalDarkness, VeilAny))
	}
	return nil
}

// checkCompelled refuses a compulsion that cannot be carried out, in words
// ([Compelled]): one that compels nothing; a way with nobody to measure it
// from; a pace or a cornered with no way; a way with no pace or no
// cornered; an act word beside a way; a walk word whose way is the other
// one; a word outside its set. A hole ("$direction") is open, filled and
// checked at the giving.
func checkCompelled(d Compelled, one func(string, effects.Value, map[effects.Value]bool) error) error {
	if d.Word == "" && d.Direction == "" {
		return errors.New("compelled compels nothing: it names no word and no direction")
	}
	if err := one("direction", d.Direction, wordSet(CompelToward, CompelAway)); err != nil {
		return fmt.Errorf("%w: toward or away", err)
	}
	if err := one("pace", d.Pace, wordSet(PaceWalk, PaceDash)); err != nil {
		return fmt.Errorf("%w: walk or dash", err)
	}
	if err := one("cornered", d.Cornered, wordSet(CorneredDodge, CorneredStand)); err != nil {
		return fmt.Errorf("%w: dodge or stand", err)
	}
	if d.Direction == "" {
		if d.Pace != "" || d.Cornered != "" {
			return fmt.Errorf("compelled says a pace (%q) or what it does cornered (%q) and no direction to go in", d.Pace, d.Cornered)
		}
		return nil
	}
	if strings.TrimSpace(d.By) == "" {
		return fmt.Errorf("compelled goes %s nobody: it names no one to measure from (by: $giver, or a creature)", d.Direction)
	}
	if d.Pace == "" || d.Cornered == "" {
		return fmt.Errorf("compelled goes %s and does not say both its pace (%q) and what it does cornered (%q): a direction needs both (pace: walk or dash; cornered: dodge or stand)",
			d.Direction, d.Pace, d.Cornered)
	}
	word, direction := effects.Value(d.Word), d.Direction
	if open(word) || open(direction) {
		return nil
	}
	goes, walks := compelWalkWords[d.Word]
	if !walks {
		return fmt.Errorf("compelled's word %q is an act and it also goes %s: a direction drives the turn, so an act takes none", d.Word, direction)
	}
	if goes != direction {
		return fmt.Errorf("compelled's word %q goes %s and its direction says %s: the word and the data must agree", d.Word, goes, direction)
	}
	return nil
}
