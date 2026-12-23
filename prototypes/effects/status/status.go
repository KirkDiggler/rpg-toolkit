// Package status holds what the 5e rulebook brings to the leaf's effects: the
// words for events and facts, and the kinds of thing an effect can do.
//
// Mission: name each thing a 5e effect can do, once, and say how several of
// the same kind combine.
// Goals: a condition, feature or spell is data read by Decode; a caller can
// ask what the dos of one kind come to.
// Anti-goals: no rolling, no sources, no named conditions (tests write
// them as data).
package status

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resources"
)

// The events 5e effects listen to, named from the holder's side.
const (
	Attack   mechanics.Subject = "attack"   // the holder attacks
	Attacked mechanics.Subject = "attacked" // the holder is attacked
	Damage   mechanics.Subject = "damage"   // the holder deals damage
	Damaged  mechanics.Subject = "damaged"  // the holder takes damage
	Save     mechanics.Subject = "save"     // the holder makes a saving throw
	Check    mechanics.Subject = "check"    // the holder makes an ability check

	// A number of the holder's being worked out is an event too.
	AbilityScore mechanics.Subject = "ability_score" // one of the holder's scores
	Speed        mechanics.Subject = "speed"         // the holder's speed

	TurnStart mechanics.Subject = "turn_start" // the holder's turn starts
	TurnEnd   mechanics.Subject = "turn_end"   // the holder's turn ends
)

// The facts 5e names about an event. An event says all that apply; a
// effect's when says only the ones it cares about.
const (
	FacetAbility   mechanics.Facet = "ability"    // an Ability
	FacetReach     mechanics.Facet = "reach"      // Melee or Ranged
	FacetFinesse   mechanics.Facet = "finesse"    // Yes when the weapon has it
	FacetHands     mechanics.Facet = "hands"      // One or Two
	FacetOtherHand mechanics.Facet = "other_hand" // Empty, Shield or Weapon
	FacetType      mechanics.Facet = "type"       // a DamageType

	// FacetMode is how the attack was rolled, once advantage and
	// disadvantage have cancelled: ModeAdvantage, ModeDisadvantage or
	// ModeNormal. A damage event carries its attack's mode.
	FacetMode mechanics.Facet = "mode"
	// FacetEnemyBesideTarget is Yes when another enemy of the creature being
	// attacked is within 5 feet of it and is not incapacitated. The enemy
	// need not be the attacker's ally: anyone hostile to the target counts.
	FacetEnemyBesideTarget mechanics.Facet = "enemy_beside_target"
)

// Ability is one of the six scores. It is a facet value.
type Ability = mechanics.Value

const (
	Str Ability = "str"
	Dex Ability = "dex"
	Con Ability = "con"
	Int Ability = "int"
	Wis Ability = "wis"
	Cha Ability = "cha"
)

// DamageType is a kind of damage. It is a facet value.
type DamageType = mechanics.Value

const (
	Bludgeoning DamageType = "bludgeoning"
	Piercing    DamageType = "piercing"
	Slashing    DamageType = "slashing"
	Fire        DamageType = "fire"
)

// The other facet values 5e uses.
const (
	Melee  mechanics.Value = "melee"
	Ranged mechanics.Value = "ranged"
	Yes    mechanics.Value = "yes"
	No     mechanics.Value = "no"
	One    mechanics.Value = "one"
	Two    mechanics.Value = "two"
	Empty  mechanics.Value = "empty"
	Shield mechanics.Value = "shield"
	Weapon mechanics.Value = "weapon"

	ModeAdvantage    mechanics.Value = "advantage"
	ModeDisadvantage mechanics.Value = "disadvantage"
	ModeNormal       mechanics.Value = "normal"
)

// Do is one thing an effect does: a push of one of 5e's kinds. Only this
// package's types are dos.
type Do interface{ do() }

// Mode pushes a roll toward ModeAdvantage or ModeDisadvantage.
type Mode struct {
	Toward mechanics.Value
}

// Bonus pushes a number up or down by Amount and Dice: a roll, damage, or a
// number of the holder's being worked out. A negative amount pushes down.
// Dice is a bare string ("1d4") for now; the toolkit has a dice type.
type Bonus struct {
	Amount int
	Dice   string
	// AmountFrom names a number of the holder's, such as "con_mod", to use
	// as the amount. It is read each time the effect fires.
	AmountFrom string `json:"amount_from"`
	// By picks the amount or the dice by a number of the holder's, such as
	// a class level. It is read each time the effect fires.
	By *Steps
}

// Steps picks a value by a number: the one written at the highest step
// that is not above the number. {"1": "1d6", "3": "2d6"} at 4 is "2d6".
type Steps struct {
	Number string
	Amount map[int]int
	Dice   map[int]string
}

// String is b as its amount and dice.
func (b Bonus) String() string { return fmt.Sprintf("{%d %s}", b.Amount, b.Dice) }

// Fill is dos with every amount that is named or stepped looked up in
// numbers: the numbers the event carries and the holder's own. It fails if
// a number an effect names is not there.
func Fill(dos []Do, numbers map[string]int) ([]Do, error) {
	out := make([]Do, len(dos))
	for i, do := range dos {
		switch do := do.(type) {
		case Bonus:
			if do.AmountFrom != "" {
				n, ok := numbers[do.AmountFrom]
				if !ok {
					return nil, fmt.Errorf("no number called %q", do.AmountFrom)
				}
				do.Amount, do.AmountFrom = do.Amount+n, ""
			}
			if do.By != nil {
				n, ok := numbers[do.By.Number]
				if !ok {
					return nil, fmt.Errorf("no number called %q", do.By.Number)
				}
				for _, step := range slices.Sorted(maps.Keys(do.By.Amount)) {
					if step <= n {
						do.Amount = do.By.Amount[step]
					}
				}
				for _, step := range slices.Sorted(maps.Keys(do.By.Dice)) {
					if step <= n {
						do.Dice = do.By.Dice[step]
					}
				}
				do.By = nil
			}
			out[i] = do
		case AskSave:
			if do.DCFrom != "" {
				n, ok := numbers[do.DCFrom]
				if !ok {
					return nil, fmt.Errorf("no number called %q", do.DCFrom)
				}
				if do.DCHalf {
					n /= 2
				}
				do.DC, do.DCFrom = max(do.DC, n+do.DCPlus), ""
			}
			out[i] = do
		case DealDamage:
			if do.AmountFrom != "" {
				n, ok := numbers[do.AmountFrom]
				if !ok {
					return nil, fmt.Errorf("no number called %q", do.AmountFrom)
				}
				do.Amount, do.AmountFrom = n, ""
			}
			out[i] = do
		default:
			out[i] = do
		}
	}
	return out, nil
}

// DealDamage deals Amount damage of Type to someone the event names: To is
// "attacker". It does not answer a question about the event; it makes
// something else happen, which the caller carries out.
type DealDamage struct {
	Amount int
	// AmountFrom names a number the event carries, such as "damage", to
	// deal instead of Amount.
	AmountFrom string `json:"amount_from"`
	Type       mechanics.Value
	To         string
}

// String is d as it was written before it could take its amount from the
// event: amount, type, and whom.
func (d DealDamage) String() string { return fmt.Sprintf("{%d %s %s}", d.Amount, d.Type, d.To) }

// Stop stops the thing that is happening: an attack does not land, a spell
// does not take hold. The caller carries it out at the next point where
// the thing could still be stopped.
type Stop struct{}

// AskRoll has someone roll a d20 against a number, with nothing added: To
// is "holder" or a part the event names. The caller rolls, and then fires
// "roll_result" back at the status that asked, with the fact "roll"
// ("passed" or "failed") and the fact "for" set to For.
type AskRoll struct {
	To      string
	Against int
	For     mechanics.Value
}

// Become answers "sheet": while the status is held, the holder's armor
// class, weapon and damage are these, not its own.
type Become struct {
	ArmorClass int `json:"armor_class"`
	Weapon     mechanics.Facts
	Damage     int
}

// Move makes the holder move Feet ("speed" is all it can) away from
// someone the status names: Away is "giver". Like DealDamage, the caller
// carries it out.
type Move struct {
	Away string
	Feet string
}

// Show is something to be seen or heard while the status does its work:
// flames, a glow. The caller passes it on; no rule reads it.
type Show struct {
	What string
}

// Apply gives the status called Status to someone: To is "holder", or a
// part the event names, such as "target" or "targets". With fills the given
// status's holes. Link ties what is given to whatever else carries the same
// link. Like DealDamage, the caller carries it out.
type Apply struct {
	Status string
	To     string
	With   map[string]any
	Link   string
}

// End ends statuses that someone holds: those called Status, or those that
// carry Link, or both. To is "holder", a part the event names, or
// "everyone". Like Apply, the caller carries it out.
type End struct {
	Status string
	Link   string
	To     string
}

// AskSave makes someone roll a saving throw: To is "holder" or a part the
// event names, Ability is what they save with, and DC is what they must
// meet. The caller carries it out, and then fires "save_result" back at the
// status that asked, with the fact "save" ("passed" or "failed") and the
// fact "for" set to For, so the asker's other effects can go on from there.
type AskSave struct {
	To      string
	Ability mechanics.Value
	DC      int
	For     mechanics.Value
	// DCFrom names a number the event carries, such as "damage", to work
	// the DC out from: that number, halved if DCHalf, plus DCPlus, and
	// never below DC. Concentration is DC 10, from the damage, halved.
	DCFrom string `json:"dc_from"`
	DCHalf bool   `json:"dc_half"`
	DCPlus int    `json:"dc_plus"`
}

// Offer asks someone whether they want to do something: To is "holder" or
// a part the event names, and For is what is offered. Costs is what saying
// yes costs them. The caller carries it out: it does not ask someone who
// cannot pay, it takes the cost on a yes, and it fires "choice" back at the
// status that offered, with the fact "choice" ("yes" or "no") and the fact
// "for" set to For.
type Offer struct {
	To    string
	For   mechanics.Value
	Costs mechanics.Cost
}

// MakeAttack has the holder attack someone: To is a part the happening
// names. The caller carries it out, with the holder's own weapon.
type MakeAttack struct {
	To string
}

// Resistance halves the damage the holder takes.
type Resistance struct{}

// Immunity makes the damage the holder takes nothing.
type Immunity struct{}

// Vulnerability doubles the damage the holder takes.
type Vulnerability struct{}

// Reroll answers "damage": a damage die that shows Below or less is rolled
// again, once. The dice are the caller's to roll, so it is the caller's
// to carry out.
type Reroll struct {
	Below int
}

// Taken is damage as the holder takes it, given what its statuses said to
// "damaged": nothing if any said Immunity; otherwise halved, rounding down,
// if any said Resistance, and then doubled if any said Vulnerability.
func Taken(damage int, said []Do) int {
	switch {
	case len(Of[Immunity](said)) > 0:
		return 0
	case len(Of[Resistance](said)) > 0:
		damage /= 2
	}
	if len(Of[Vulnerability](said)) > 0 {
		damage *= 2
	}
	return damage
}

// AutoFail makes the roll fail without rolling.
type AutoFail struct{}

func (Mode) do()          {}
func (Bonus) do()         {}
func (Resistance) do()    {}
func (Immunity) do()      {}
func (Vulnerability) do() {}
func (Reroll) do()        {}
func (AutoFail) do()      {}
func (DealDamage) do()    {}
func (Move) do()          {}
func (Show) do()          {}
func (Apply) do()         {}
func (End) do()           {}
func (AskSave) do()       {}
func (Offer) do()         {}
func (MakeAttack) do()    {}
func (Stop) do()          {}
func (AskRoll) do()       {}
func (Become) do()        {}

// Status is something a creature has in 5e, a condition, feature, spell or item: its resources, and
// effects whose dos are 5e's kinds.
type Status = mechanics.Status[Do]

// Held is the statuses one creature holds.
type Held = mechanics.Held[Do]

// kinds maps each kind's name in data to the reader for its do.
var kinds = map[string]func([]byte) (Do, error){
	"mode":          read[Mode],
	"bonus":         read[Bonus],
	"resistance":    read[Resistance],
	"immunity":      read[Immunity],
	"vulnerability": read[Vulnerability],
	"reroll":        read[Reroll],
	"auto_fail":     read[AutoFail],
	"damage":        read[DealDamage],
	"move":          read[Move],
	"show":          read[Show],
	"apply":         read[Apply],
	"end":           read[End],
	"save":          read[AskSave],
	"offer":         read[Offer],
	"strike":        read[MakeAttack],
	"cancel":        read[Stop],
	"roll":          read[AskRoll],
	"become":        read[Become],
}

// subjects and facets are the words a status may use in an on and in a
// when. A word that is not here is refused when the status is read, so a
// typo cannot load and then never fire. Some have no constant yet: they
// came from examples and nothing in this package reads them.
var (
	subjects = set(Attack, Attacked, Damage, Damaged, Save, Check, AbilityScore, Speed, TurnStart, TurnEnd,
		mechanics.Ends, "armor_class", "cast", "doused", "stood_up", "save_result", "choice", "short_rest", "inspire", "long_rest", "hit", "left_reach", "cast_seen", "roll_result", "sheet", "given", "other_turn_start", "other_turn_end", "link_ended")
	facets = set(FacetAbility, FacetReach, FacetFinesse, FacetHands, FacetOtherHand, FacetType, FacetMode,
		FacetEnemyBesideTarget, "ally_beside_target", "armored", "seen", "weapon", "target_marked",
		"target_hurt", "save", "for", "choice", "roll", "spell", "status", "giver", "whose", mechanics.Reason, "link", "left")
)

// set is the words given, as a set.
func set[W comparable](words ...W) map[W]bool {
	out := map[W]bool{}
	for _, word := range words {
		out[word] = true
	}
	return out
}

// statusData is a status as it is written.
type statusData struct {
	Resources map[string]struct {
		Max   int `json:"max"`
		Start int `json:"start"`
	} `json:"resources"`
	EndsWhenEmpty []string `json:"ends_when_empty"`
	Ends          []struct {
		On     []mechanics.Subject `json:"on"`
		When   []mechanics.When    `json:"when"`
		Unless []mechanics.Subject `json:"unless"`
	} `json:"ends"`
	Again   mechanics.Again `json:"again"`
	Effects []struct {
		OncePer mechanics.Subject            `json:"once_per"`
		On      []mechanics.Subject          `json:"on"`
		When    []mechanics.When             `json:"when"`
		From    string                       `json:"from"`
		Drain   map[string]resources.Amount  `json:"drain"`
		Fill    map[string]resources.Amount  `json:"fill"`
		Do      []map[string]json.RawMessage `json:"do"`
	} `json:"effects"`
}

// Decode reads one status written as data: its "resources" (each with
// "max" and "start"), the resources it "ends_when_empty", what happens when it
// is given "again" ("stack", or nothing to replace), and its "effects"
// (each with "on", "when", "drain", "fill" and "do"). An
// amount drained or filled is a number, "all", or the name of a number the
// event carries. Each do is named by "kind", with that kind's fields beside
// it. It fails on a field no part has, on a do with a missing or unknown
// kind, on an event or fact name the rulebook does not have, and on whatever the leaf's Check refuses.
func Decode(data []byte) (Status, error) {
	var in statusData
	if err := strict(data, &in); err != nil {
		return Status{}, fmt.Errorf("decode status: %w", err)
	}
	out := Status{EndsWhenEmpty: in.EndsWhenEmpty, Again: in.Again}
	for i, ending := range in.Ends {
		for _, subject := range slices.Concat(ending.On, ending.Unless) {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("ending %d: unknown event %q", i, subject)
			}
		}
		if len(ending.On) == 0 {
			return Status{}, fmt.Errorf("ending %d is on no event", i)
		}
		out.Ends = append(out.Ends, mechanics.Ending{On: ending.On, When: ending.When, Unless: ending.Unless})
	}
	for name, r := range in.Resources {
		if out.Resources == nil {
			out.Resources = resources.Pool{}
		}
		out.Resources[name] = resources.Resource{Max: r.Max, Have: r.Start}
	}
	for i, r := range in.Effects {
		for _, subject := range r.On {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("effect %d: unknown event %q", i, subject)
			}
		}
		for _, when := range r.When {
			for _, facet := range slices.Sorted(maps.Keys(when)) {
				if _, own := in.Resources[string(facet)]; !facets[facet] && !own && r.From == "" {
					return Status{}, fmt.Errorf("effect %d: unknown fact %q", i, facet)
				}
			}
		}
		if r.OncePer != "" && !subjects[r.OncePer] {
			return Status{}, fmt.Errorf("effect %d: once per unknown event %q", i, r.OncePer)
		}
		effect := mechanics.Effect[Do]{On: r.On, When: r.When, From: r.From, OncePer: r.OncePer,
			Change: resources.Change{Drain: r.Drain, Fill: r.Fill}}
		for j, rec := range r.Do {
			var kind string
			if err := json.Unmarshal(rec["kind"], &kind); err != nil {
				return Status{}, fmt.Errorf("effect %d, do %d: no kind", i, j)
			}
			readKind, ok := kinds[kind]
			if !ok {
				return Status{}, fmt.Errorf("effect %d, do %d: unknown kind %q", i, j, kind)
			}
			delete(rec, "kind")
			fields, err := json.Marshal(rec)
			if err != nil {
				return Status{}, fmt.Errorf("effect %d, do %d (%s): %w", i, j, kind, err)
			}
			d, err := readKind(fields)
			if err != nil {
				return Status{}, fmt.Errorf("effect %d, do %d (%s): %w", i, j, kind, err)
			}
			effect.Do = append(effect.Do, d)
		}
		out.Effects = append(out.Effects, effect)
	}
	if err := out.Check(); err != nil {
		return Status{}, err
	}
	return out, nil
}

// Book is statuses as they are written, by name.
type Book map[string]json.RawMessage

// Give reads the status called name from b, fills its holes from params,
// and names it. It fails on a name b does not have and on whatever Give
// refuses.
func (b Book) Give(name string, params map[string]any) (Status, error) {
	data, ok := b[name]
	if !ok {
		return Status{}, fmt.Errorf("no status called %q", name)
	}
	out, err := Give(data, params)
	if err != nil {
		return Status{}, fmt.Errorf("%s: %w", name, err)
	}
	out.Name, out.Given = name, params
	return out, nil
}

// Data is a held status as it is stored: not what it is, which the book
// knows, but which one it is and where it has got to.
type Data struct {
	Name string         `json:"name"`
	Link string         `json:"link,omitempty"`
	With map[string]any `json:"with,omitempty"`
	Have map[string]int `json:"have,omitempty"`
	// Marks is what it remembers: once-per effects used, endings put off.
	Marks []string `json:"marks,omitempty"`
}

// ToData is st as it is stored: its name, its link, what it was given with,
// and what each of its resources has left. It fails on a status with no
// name, which did not come from a book and so cannot be found again.
func ToData(st Status) (Data, error) {
	if st.Name == "" {
		return Data{}, fmt.Errorf("a status with no name cannot be saved")
	}
	out := Data{Name: st.Name, Link: st.Link, With: st.Given}
	for name, r := range st.Resources {
		if out.Have == nil {
			out.Have = map[string]int{}
		}
		out.Have[name] = r.Have
	}
	out.Marks = slices.Sorted(maps.Keys(st.Marks))
	return out, nil
}

// Load gives the saved status from b again and puts its resources back
// where they were. b is the book of the game the status was held in: a
// game keeps the book it started with. It fails on whatever Give refuses, on a saved resource
// the status no longer declares, and on an amount outside 0 to its Max.
func (b Book) Load(saved Data) (Status, error) {
	out, err := b.Give(saved.Name, saved.With)
	if err != nil {
		return Status{}, err
	}
	out.Link = saved.Link
	for _, mark := range saved.Marks {
		if out.Marks == nil {
			out.Marks = map[string]bool{}
		}
		out.Marks[mark] = true
	}
	for _, name := range slices.Sorted(maps.Keys(saved.Have)) {
		r, ok := out.Resources[name]
		if !ok {
			return Status{}, fmt.Errorf("%s: saved resource %q is not declared", saved.Name, name)
		}
		r.Have = saved.Have[name]
		out.Resources[name] = r
	}
	if err := out.Check(); err != nil {
		return Status{}, fmt.Errorf("%s: %w", saved.Name, err)
	}
	return out, nil
}

// Give reads a status written with holes and fills them. A hole is a string
// that starts with "$", such as "$ward", anywhere a value goes; it is
// replaced by the param of that name, whatever its type. It fails on a hole
// no param fills, and on whatever Decode refuses once the holes are filled.
func Give(data []byte, params map[string]any) (Status, error) {
	var tree any
	if err := json.Unmarshal(data, &tree); err != nil {
		return Status{}, fmt.Errorf("decode status: %w", err)
	}
	filled, err := fill(tree, params)
	if err != nil {
		return Status{}, err
	}
	out, err := json.Marshal(filled)
	if err != nil {
		return Status{}, err
	}
	return Decode(out)
}

// fill returns v with every hole in it replaced from params.
func fill(v any, params map[string]any) (any, error) {
	switch v := v.(type) {
	case string:
		name, isHole := strings.CutPrefix(v, "$")
		if !isHole {
			return v, nil
		}
		value, ok := params[name]
		if !ok {
			return nil, fmt.Errorf("nothing given for %q", v)
		}
		return value, nil
	case []any:
		for i := range v {
			var err error
			if v[i], err = fill(v[i], params); err != nil {
				return nil, err
			}
		}
	case map[string]any:
		for key := range v {
			var err error
			if v[key], err = fill(v[key], params); err != nil {
				return nil, err
			}
		}
	}
	return v, nil
}

// read decodes one do's fields into E, refusing a field E does not have.
func read[E Do](fields []byte) (Do, error) {
	var e E
	if err := strict(fields, &e); err != nil {
		return nil, err
	}
	return e, nil
}

// strict decodes data into v, refusing a field v does not have.
func strict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// Of picks the dos of kind E out of everything that fired.
func Of[E Do](dos []Do) []E {
	var out []E
	for _, d := range dos {
		if e, ok := d.(E); ok {
			out = append(out, e)
		}
	}
	return out
}

// Cancel is how 5e combines modes: any advantage and any disadvantage
// cancel, however many of each. The answer is a facet value, so the next
// event can carry it as FacetMode.
func Cancel(pushes []Mode) mechanics.Value {
	adv, dis := false, false
	for _, p := range pushes {
		adv = adv || p.Toward == ModeAdvantage
		dis = dis || p.Toward == ModeDisadvantage
	}
	switch {
	case adv && !dis:
		return ModeAdvantage
	case dis && !adv:
		return ModeDisadvantage
	default:
		return ModeNormal
	}
}

// Sum is how 5e combines bonuses: the flat amounts added up, and the dice
// still to roll.
func Sum(pushes []Bonus) (int, []string) {
	amount, dice := 0, []string{}
	for _, p := range pushes {
		amount += p.Amount
		if p.Dice != "" {
			dice = append(dice, p.Dice)
		}
	}
	return amount, dice
}
