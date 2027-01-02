// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// Do is one thing an effect does: one of 5e's kinds. A kind is an answer,
// which changes what a question returns (advantage, a bonus, resistance),
// or a step, which the courier carries out (give a status, ask for a save,
// deal damage). Only this package's types are dos. Written as data, a do
// is an object named by "kind" with that kind's fields beside it.
type Do interface{ do() }

// Status is something a creature holds in 5e (a condition, feature, spell
// or item): its pools, the effects whose dos are 5e's kinds, and its
// endings.
type Status = effects.Status[Do]

// Effect is one effect of a [Status].
type Effect = effects.Effect[Do]

// Held is the statuses one creature holds, oldest first.
type Held = effects.Held[Do]

// Answer is what one effect of a held [Status] says to an event.
type Answer = effects.Answer[Do]

// Mode is an answer: it pushes a roll toward ModeAdvantage or
// ModeDisadvantage. [Cancel] combines several. Its kind is "mode".
type Mode struct {
	Toward effects.Value `json:"toward,omitempty"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Bonus is an answer: it pushes a number up or down by Amount and Dice: a
// roll, damage, or a number of the holder's being worked out. A negative
// amount pushes down. Dice is a bare dice expression ("1d4"). [Tally]
// combines several for the courier; [Sum] is the short form. Its kind is
// "bonus".
type Bonus struct {
	Amount int    `json:"amount,omitempty"`
	Dice   string `json:"dice,omitempty"`
	// AmountFrom names a number of the holder's or the event's, such as
	// "con_mod", added to Amount. [Fill] reads it each time the effect
	// fires.
	AmountFrom string `json:"amount_from,omitempty"`
	// By picks the amount, the dice or the count by a number, such as a
	// class level. [Fill] reads it each time the effect fires.
	By *Steps `json:"by,omitempty"`
	// AtLeast floors the amount once AmountFrom is added: two-weapon
	// fighting's off-hand damage adds the modifier only when it is
	// positive (AtLeast 0). [Fill] applies it.
	AtLeast *int `json:"at_least,omitempty"`
	// DieFrom names a number of the event's that is a die size, such as
	// "weapon_die" (12 for a greataxe), and Count is how many of that die:
	// brutal critical is DieFrom "weapon_die" with Count by barbarian
	// level. [Fill] turns them into Dice ("2d12"); a bonus with both Dice
	// and DieFrom cannot be filled.
	DieFrom string `json:"die_from,omitempty"`
	Count   int    `json:"count,omitempty"`
	// Subtract takes the whole bonus away instead of adding it: bane's
	// "minus 1d4" is Dice "1d4" with Subtract. Dice stays an ordinary dice
	// expression, so whoever rolls it needs no signed dice.
	Subtract bool `json:"subtract,omitempty"`
	// Type, on damage, makes the bonus damage of its own type, dealt beside
	// the weapon's (divine favor's radiant 1d4). Empty means the damage's
	// own type.
	Type DamageType `json:"type,omitempty"`
	// NoCrit, on damage, keeps the bonus dice from being doubled on a
	// critical hit. By default a critical doubles bonus dice as it doubles
	// the weapon's (sneak attack, divine favor); brutal critical's extra
	// dice are not.
	NoCrit bool `json:"no_crit,omitempty"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Steps picks a value by a number: the one written at the highest step
// that is not above the number. Dice {1: "1d6", 3: "2d6"} at 4 is "2d6".
type Steps struct {
	// Number names the number the step is read from.
	Number string `json:"number,omitempty"`
	// Amount is the amount at each step.
	Amount map[int]int `json:"amount,omitempty"`
	// Dice is the dice at each step.
	Dice map[int]string `json:"dice,omitempty"`
	// Count is a [Bonus]'s Count at each step.
	Count map[int]int `json:"count,omitempty"`
}

// String is b as its amount and dice, such as "{2 1d4}".
func (b Bonus) String() string { return fmt.Sprintf("{%d %s}", b.Amount, b.Dice) }

// Resistance is an answer to [Damaged]: the holder takes half. See
// [Taken]. Its kind is "resistance".
type Resistance struct {
	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
	// Type is the damage type it answers, when it answers one (a hole,
	// "$type", the giving fills): what tells two of it apart. [SayDo]
	// names it. Empty when it answers more than one type or reads none.
	Type DamageType `json:"type,omitempty"`
}

// Immunity is an answer to [Damaged]: the holder takes none. See [Taken].
// Its kind is "immunity".
type Immunity struct {
	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
	// Type is the damage type it answers, when it answers one (a hole,
	// "$type", the giving fills): what tells two of it apart. [SayDo]
	// names it. Empty when it answers more than one type or reads none.
	Type DamageType `json:"type,omitempty"`
}

// Vulnerability is an answer to [Damaged]: the holder takes double. See
// [Taken]. Its kind is "vulnerability".
type Vulnerability struct {
	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
	// Type is the damage type it answers, when it answers one (a hole,
	// "$type", the giving fills): what tells two of it apart. [SayDo]
	// names it. Empty when it answers more than one type or reads none.
	Type DamageType `json:"type,omitempty"`
}

// AutoFail is an answer: the roll fails without being rolled. Its kind is
// "auto_fail".
type AutoFail struct {
	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Reroll is an answer to [Damage]: a damage die that shows Below or less is
// rolled again, once, and the new face kept. The dice are the courier's to
// roll. Its kind is "reroll".
type Reroll struct {
	Below int `json:"below,omitempty"`
	// Weapon limits it to the weapon's own damage dice (great weapon
	// fighting): bonus dice from other statuses are not rerolled. False
	// rerolls every damage die.
	Weapon bool `json:"weapon,omitempty"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Apply is a step: give the status called Status to someone. To is
// "holder", or a part the event names, such as "target" or "targets". With
// fills the given status's holes; the courier fills "giver" itself when
// With leaves it out. Link ties what is given to whatever else carries the
// same link. WithBy picks a value of With by a number of the giver's, as
// a [Bonus]'s By picks its dice: each key's [Steps] gives that key its
// Dice at the step the number reaches (its Amount when it writes no Dice).
// Song of Rest gives its song a die by the bard's level, 1d6 at bard 2 up
// to 1d12 at 17. [Fill] writes each picked value into With and clears
// WithBy; a key With and WithBy both write is refused when the status is
// read. Only is a condition on who receives it ([OnlyConditions]). Its
// kind is "apply".
type Apply struct {
	Status string `json:"status,omitempty"`
	To     string `json:"to,omitempty"`
	// Only is what each recipient To names must be to receive the giving
	// (call 27a, rpg-project#1949): a [effects.When] over the closed set of
	// recipient facts [OnlyFacts], every fact it names holding, read with
	// [effects.When.Covers]. A fact not known of a recipient is not
	// covered: that recipient is LEFT OUT, never "depends" and never told.
	// A recipient left out is given nothing, as a creature a cast's affects
	// leave out is unaffected. The giver always receives what it gives: no
	// condition leaves it out. Nil gives to everyone To names. The rulebook
	// only declares it: a resolver answers it per recipient at the giving.
	// Song of Rest gives its song to the hearers on the singer's side.
	// What a status says is shared by every giving and never written
	// ([copyStatus]): a resolver reads Only and never writes it.
	Only   effects.When     `json:"only,omitempty"`
	With   map[string]any   `json:"with,omitempty"`
	WithBy map[string]Steps `json:"with_by,omitempty"`
	Link   string           `json:"link,omitempty"`
}

// FacetRecipientAlly is the [Apply.Only] fact of whether a recipient is
// on the giver's side: the giver's stance toward the recipient, as
// [FacetRollerAlly] is the holder's toward the one rolling (in the facts'
// grammar, <who>_ally names the one judged). A resolver answers it per
// recipient, yes, no or not at all: a recipient whose side is not known
// has no answer and is left out (where sides are not known, only the
// giver receives), and a neutral creature answers no. An Only may ask it
// only yes today (call 27a: the giver's allies); asking no is one more
// value the day a use case brings it.
const FacetRecipientAlly effects.Facet = "recipient_ally"

// onlyFacts is the closed set of recipient facts an [Apply.Only] may name,
// each with the values it may ask: what a resolver answers.
var onlyFacts = map[effects.Facet][]effects.Value{FacetRecipientAlly: {Yes}}

// OnlyFacts is the closed set of recipient facts [Apply.Only] may name,
// each with the values it may ask: a copy, so a resolver reads the set
// (and guards that it answers each) and cannot change it. A second fact
// (a creature type, within some feet, perceives the giver) is one more
// key with its values, not a new field.
func OnlyFacts() map[effects.Facet][]effects.Value {
	out := make(map[effects.Facet][]effects.Value, len(onlyFacts))
	for f, vs := range onlyFacts {
		out[f] = slices.Clone(vs)
	}
	return out
}

// checkOnly refuses an [Apply.Only] no resolver answers: an empty one, a
// fact outside [OnlyFacts], a value outside its fact's or named twice, a
// fact asking no value, or any condition on a giving to its holder. The holder is the
// giver when the giving names none, and the giver always receives, so a
// condition there would leave no one out while reading as though it did.
func (d Apply) checkOnly() error {
	if d.Only == nil {
		return nil
	}
	if len(d.Only) == 0 {
		return errors.New("apply's only names no condition: leave it out to give to everyone its part names")
	}
	for _, f := range slices.Sorted(maps.Keys(d.Only)) {
		values, ok := onlyFacts[f]
		if !ok {
			return fmt.Errorf("apply's only %q is not a fact this rulebook reads of a recipient: the facts are %s", f, onlyFactNames())
		}
		if len(d.Only[f]) == 0 {
			return fmt.Errorf("apply's only %q asks no value: name %s", f, joinValues(values))
		}
		for i, v := range d.Only[f] {
			if !slices.Contains(values, v) {
				return fmt.Errorf("apply's only %q cannot be %q: it takes only %s today", f, v, joinValues(values))
			}
			if slices.Contains(d.Only[f][:i], v) {
				return fmt.Errorf("apply's only %q names %q twice", f, v)
			}
		}
	}
	if d.To == "holder" {
		return errors.New(`apply's only picks among those a part names, and "holder" is the one who gives it, whom only never leaves out: give to a part, or leave only out`)
	}
	return nil
}

// onlyFactNames is [OnlyFacts]'s facts in order, joined for a refusal.
func onlyFactNames() string {
	names := make([]string, 0, len(onlyFacts))
	for _, f := range slices.Sorted(maps.Keys(onlyFacts)) {
		names = append(names, string(f))
	}
	return strings.Join(names, ", ")
}

// joinValues is values joined with "or" for a refusal.
func joinValues(values []effects.Value) string {
	words := make([]string, len(values))
	for i, v := range values {
		words[i] = string(v)
	}
	return strings.Join(words, " or ")
}

// onlySaid is each [OnlyFacts] value in a player's words, after the part
// a giving names. The test holds every fact and value to an entry.
var onlySaid = map[effects.Facet]map[effects.Value]string{
	FacetRecipientAlly: {Yes: "on the giver's side"},
}

// onlyWords is who an [Apply.Only] lets receive, in a player's words,
// after the part it names: "on the giver's side". Empty for nil.
func onlyWords(only effects.When) string {
	if len(only) == 0 {
		return ""
	}
	said := onlySaid
	var words []string
	for _, f := range slices.Sorted(maps.Keys(only)) {
		var either []string
		for _, v := range only[f] {
			w, ok := said[f][v]
			if !ok {
				w = fmt.Sprintf("with %s %s", f, v)
			}
			either = append(either, w)
		}
		words = append(words, strings.Join(either, " or "))
	}
	return " " + strings.Join(words, " and ")
}

// End is a step: end statuses that someone holds: those called Status, or
// those that carry Link, or both. To is "holder", a part the event names,
// or "everyone". Why is the reason the statuses it ends report, as their
// Gone.Why and the [effects.Reason] fact on their Ends: one of the reasons
// an ending may write ([ReasonConcentrationBroken], [ReasonLetGo]),
// [WhyAsEnded] for the reason the status whose step it is ended with,
// [WhyAsKeptEnded] for that reason when it is a time or an occasion and
// [ReasonLetGo] otherwise, or empty for [effects.Ended]. The courier reads it with [End.Reason]. Its
// kind is "end".
type End struct {
	Status string        `json:"status,omitempty"`
	Link   string        `json:"link,omitempty"`
	To     string        `json:"to,omitempty"`
	Why    effects.Value `json:"why,omitempty"`
}

// WhyAsEnded is an [End]'s Why that passes on the reason the status whose
// step it is ended with: a lasting spell whose duration ran out ends its
// targets' statuses as expired, and one ended by a rest as rested.
const WhyAsEnded effects.Value = "as_ended"

// WhyAsKeptEnded is the Why of an author's kept record's [End]: its
// receivers end as the record did when it ended by a time or an occasion
// that ends the giving for all of them alike ([keptPassesOn]: a count run
// out, the keeper's next turn starting, a rest, a fight's start or end, the
// run's end, the keeper departing), and as [ReasonLetGo] when it was ended
// by anything else (a giving that ends it, a replacement, an End, its
// keeper damaged or downed): then the one who kept it up let go.
const WhyAsKeptEnded effects.Value = "as_kept_ended"

// keptPassesOn are the reasons a kept record's receivers end with as it
// did ([WhyAsKeptEnded]): the times (a count run out, the keeper's next
// turn starting, so a giver's clock tells its receivers the time) and the
// occasions (a rest, a fight's start or end, the run's end, the keeper
// departing).
var keptPassesOn = map[effects.Value]bool{
	ReasonExpired: true, ReasonNextTurn: true,
	ReasonRested: true, ReasonFightEnded: true, ReasonFightStarted: true, ReasonRunEnded: true, ReasonDeparted: true,
}

// Reason is the reason the statuses d ends report, given ended, the reason
// the status whose step d is ended with (its Gone.Why; empty when d is not
// a step of an ending): d's Why, ended for [WhyAsEnded], ended or
// [ReasonLetGo] for [WhyAsKeptEnded], and [effects.Ended] when d names none
// or passes on none.
func (d End) Reason(ended effects.Value) effects.Value {
	why := d.Why
	switch why {
	case WhyAsEnded:
		why = ended
	case WhyAsKeptEnded:
		why = ReasonLetGo
		if keptPassesOn[ended] {
			why = ended
		}
	}
	if why == "" {
		return effects.Ended
	}
	return why
}

// AskSave is a step: someone rolls a saving throw. To is "holder" or a part
// the event names, Ability is what they save with, and DC is what they must
// meet. The courier carries it out, then fires [SaveResult] back at the
// status that asked, with FacetSave (Passed or Failed) and FacetFor set to
// For. Its kind is "save".
type AskSave struct {
	To      string        `json:"to,omitempty"`
	Ability effects.Value `json:"ability,omitempty"`
	DC      int           `json:"dc,omitempty"`
	For     effects.Value `json:"for,omitempty"`
	// DCFrom names a number the event carries, such as "damage", to work
	// the DC out from: that number, halved (rounding down) if DCHalf, plus
	// DCPlus, and never below DC. Concentration is DC 10, from the damage,
	// halved. [Fill] works it out.
	DCFrom string `json:"dc_from,omitempty"`
	DCHalf bool   `json:"dc_half,omitempty"`
	DCPlus int    `json:"dc_plus,omitempty"`
}

// AskRoll is a step: someone rolls a d20 against a number, with nothing
// added. To is "holder" or a part the event names. The courier rolls, then
// fires [RollResult] back at the status that asked, with FacetRoll (Passed
// or Failed) and FacetFor set to For. Its kind is "roll".
type AskRoll struct {
	To      string        `json:"to,omitempty"`
	Against int           `json:"against,omitempty"`
	For     effects.Value `json:"for,omitempty"`
}

// Offer is a step: ask someone whether they want to do something. To is
// "holder" or a part the event names, For is what is offered, and Costs is
// what saying yes costs them. The courier does not ask someone who cannot
// pay, takes the cost on a yes, and fires [Choice] back at the status that
// offered, with FacetChoice (Yes or No) and FacetFor set to For. Costs may
// name [TurnCost] for the turn's economy and [PoolCost] for pools on the
// payer's sheet (see [SplitCost]). When the
// event that offered is still pending (a roll on [Rolled] or
// [OtherRolled], an attack on [OtherAttacked]), the answers that Choice
// returns apply to that event, whoever offered: guidance's +1d4 joins the
// check it was offered on, and Cutting Words' subtracted die the roll of
// the creature it was offered against. A cost that empties
// one of the offering status's own EndsWhenEmpty resources ends it at the
// payment, before the yes is heard: such a status drains on its Choice
// instead, and [Game.Check] refuses the other form. Its kind is "offer".
type Offer struct {
	To    string        `json:"to,omitempty"`
	For   effects.Value `json:"for,omitempty"`
	Costs effects.Cost  `json:"costs,omitempty"`
	// Label is what the option is called, short, as a player picks it
	// ("Lightning", "Warding Flare"): the button beside its sentence. For
	// is the status's own key for the choice and is never shown. [SayDo]
	// names the offer by it; empty, by For.
	Label string `json:"label,omitempty"`
	// Says is the sentence the chooser reads when the offer is put to them
	// ("Use your reaction to impose disadvantage on the attack?"). [SayDo]
	// shows it after the Label. Every rulebook offer carries both, and a
	// status with more than one offer must (each option is told apart by
	// its words, not its For).
	Says string `json:"says,omitempty"`
	// Adds is what taking the offer adds to the roll, as a player needs to
	// see it before choosing: dice ("1d4") or a number, or a hole ("$die")
	// the giving fills. [SayDo] shows it beside the Label. Empty when the
	// offer adds nothing to a roll.
	Adds string `json:"adds,omitempty"`
}

// MakeAttack is a step: the holder attacks someone. To is a part the event
// names. Its kind is "strike".
//
// The courier's contract: it carries the attack out with the holder's own
// weapon, as one attack outside the turn's attacks. Reach, when set
// ("melee" or "ranged", the FacetReach values), is how the swing must
// reach: [Melee] allows only a melee attack (a melee weapon, or unarmed
// when none is wielded), and a holder that cannot make one makes none.
// Opportunity marks an opportunity attack. The [Attack] and [Attacked]
// events of that swing carry FacetReach as the swing reaches and
// FacetOpportunity Yes when Opportunity is set and No otherwise, so a
// status that reads "opportunity: no" (reckless attack) leaves it alone.
type MakeAttack struct {
	To          string        `json:"to,omitempty"`
	Reach       effects.Value `json:"reach,omitempty"`
	Opportunity bool          `json:"opportunity,omitempty"`
}

// DealDamage is a step: deal Amount damage, plus Dice rolled when it is
// carried out, of Type to someone the event names, such as "attacker" or
// "holder". Half halves the total, rounded down: a save for half damage is
// two [SaveResult] effects, the failed one dealing Dice and the passed one
// the same Dice with Half (wrath of the storm's 2d8). The courier rolls the
// dice; a status never does. Its kind is "damage".
type DealDamage struct {
	Amount int `json:"amount,omitempty"`
	// AmountFrom names a number the event carries, such as "damage", to
	// deal instead of Amount. [Fill] reads it.
	AmountFrom string `json:"amount_from,omitempty"`
	// Dice is rolled when the step is carried out and added to Amount
	// ("2d8").
	Dice string `json:"dice,omitempty"`
	// Half halves the total dealt, rounded down.
	Half bool          `json:"half,omitempty"`
	Type effects.Value `json:"type,omitempty"`
	To   string        `json:"to,omitempty"`
}

// String is d as amount, dice, type and whom, such as "{5 cold attacker}"
// or "{0+2d8/2 thunder saver}".
func (d DealDamage) String() string {
	amount := fmt.Sprint(d.Amount)
	if d.Dice != "" {
		amount += "+" + d.Dice
	}
	if d.Half {
		amount += "/2"
	}
	return fmt.Sprintf("{%s %s %s}", amount, d.Type, d.To)
}

// Stop is a step: stop what is happening. An attack does not land; a
// status being given does not take hold. The courier carries it out at the
// next point where the thing can still be stopped. Its kind is "cancel".
type Stop struct{}

// Move is a step: the holder moves Feet ("speed" is all it can be) away
// from someone the status names: Away is "giver". Its kind is "move".
type Move struct {
	Away string `json:"away,omitempty"`
	Feet string `json:"feet,omitempty"`
}

// Show is something to be seen or heard. Its kind is "show".
//
// As a step, it is What (free words, such as "flames", passed on to whoever
// draws the scene) or a Screen act on the holder's own screen: ScreenFadeOut,
// ScreenWords (showing Words) or ScreenFadeIn. The courier passes the step
// to the holder's client in the order the dos came; an author's when_given
// fades and words are these steps.
//
// As a standing answer on [Appearance], it is Does (an activity id, what
// the holder's body does, such as "dnd5e:activities:drunken-sway") or
// Drawn (a visual id drawn on the body, such as "dnd5e:visuals:flames").
// [SeenFrom] combines them. Does and Drawn are answers only on Appearance,
// and What, Screen and Words are steps never on Appearance; [Game.Check]
// refuses either written in the other place.
type Show struct {
	What   string `json:"what,omitempty"`
	Screen Screen `json:"screen,omitempty"`
	Words  string `json:"words,omitempty"`
	Does   string `json:"does,omitempty"`
	Drawn  string `json:"drawn,omitempty"`
}

// Check is what is wrong with s, in words, or nil: a show is how its holder
// is seen (Does, Drawn) or a step (What, Screen, Words), never both. One
// with both would be an answer to [RoleOf] and a step to a reader that
// files steps by its step fields, so it is refused at decode.
func (s Show) Check() error {
	look := s.Does != "" || s.Drawn != ""
	step := s.What != "" || s.Screen != "" || s.Words != ""
	if look && step {
		return fmt.Errorf("a show is how its holder is seen (does, drawn) or a step (what, screen, words), never both")
	}
	return nil
}

// Screen is an act on the holder's own screen, a [Show] step's Screen.
type Screen string

// The screen acts.
const (
	// ScreenFadeOut fades the holder's screen to black.
	ScreenFadeOut Screen = "fade_out"
	// ScreenWords shows the Show's Words on the faded screen.
	ScreenWords Screen = "words"
	// ScreenFadeIn fades the holder's screen back in.
	ScreenFadeIn Screen = "fade_in"
)

// Cannot is an answer on [Can]: while the status is held the holder cannot
// do What (CanMove, CanAct, CanNotice, CanSpeak). The courier asks Can with
// FacetWhat set and takes the thing away when any answer that applies
// names it; [CannotAny] does the reading. Its kind is "cannot".
type Cannot struct {
	What []effects.Value `json:"what,omitempty"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Compelled is an answer on [Sheet], read by whoever drives the holder's
// turn: what the holder's turn is compelled to be, as By commanded.
// [CompelledBy] picks the one that drives the turn. Its kind is
// "compelled".
//
// THE COMPULSION'S SHAPE IS DATA (rpg-project#1949, call 21b): whom
// (By), which way (Direction), how fast (Pace) and what it does when it
// can get no farther (Cornered). One general driver reads it, so a
// world's author writes a compulsion ("cowed": away, walking, standing
// when cornered) without a word anyone must teach a driver:
//
//   - By is whom it is measured from: the giver ("$giver", filled by the
//     courier) or a named creature (an id, or a hole the giving fills).
//   - Direction is [CompelToward] or [CompelAway]: toward By, or as far
//     from By as the holder can get. Empty is no walk.
//   - Pace is [PaceWalk] (its speed) or [PaceDash] (its action spent to
//     Dash). It says nothing without a Direction.
//   - Cornered is [CorneredDodge] (its action spent to Dodge) or
//     [CorneredStand] (it stands, its turn done), when it can get no
//     farther. It says nothing without a Direction.
//
// THE RULE: a Direction drives the turn; without one, the Word is an act.
//
// Word is an ACT that is more than a walk, one of a closed set the
// rulebook names ([CompelGrovel], commanded's: it falls prone), which
// resolution carries out. Until resolution and session read the data,
// every shipped walk keeps its old Word beside it as a bridge ("approach",
// "flee", "turned"; see compelWalkWords), so nothing they do changes.
//
// [Compelled.Check] is the ONE rule for a compulsion's shape, read by
// [Game.Check], at the giving (on what a giving fills) and on the author's
// path alike, and by a driver on what it is handed, so a shape is refused
// where it is written and never first at the turn.
type Compelled struct {
	Word      string        `json:"word,omitempty"`
	By        string        `json:"by,omitempty"`
	Direction effects.Value `json:"direction,omitempty"`
	Pace      effects.Value `json:"pace,omitempty"`
	Cornered  effects.Value `json:"cornered,omitempty"`
}

// CompelGrovel is the one act a [Compelled] Word names today (commanded's
// "grovel": the holder falls prone and ends its turn), which resolution
// carries out.
const CompelGrovel = "grovel"

// compelActs is the closed set of acts a Word without a Direction may
// name, in the order a refusal lists them: what a driver carries out.
var compelActs = []string{CompelGrovel}

// CompelActs is the closed set of acts [Compelled.Check] lets a Word with
// no Direction name, in the order a refusal lists them: a copy, so a
// driver reads the set (and guards that it carries out each) and cannot
// change it.
func CompelActs() []string { return slices.Clone(compelActs) }

// Check is the one rule for a compulsion's shape ([Compelled]), in the
// rulebook's words; nil when a driver can carry it out. It refuses:
//
//   - one that compels nothing (no Word, no Direction);
//   - a Direction, Pace or Cornered outside its set;
//   - a Pace or Cornered with no Direction;
//   - a Word with no Direction that is not an act ([compelActs]): a bridge
//     word ("approach") is a walk, read from a Direction it does not have,
//     and any other word is an act nothing carries out;
//   - an act, or a Direction, with no By (whom it answers, or whom the way
//     is measured from);
//   - a Direction without both its Pace and its Cornered (no silent
//     default, as an author's compelled change);
//   - an act word beside a Direction, and a bridge word whose Direction is
//     not its own.
//
// A hole ("$direction") is open: it is checked when the giving fills it.
// Once resolution and session read the data, the bridge words go and Check
// refuses any Word beside a Direction (the follow-on, rulebook step).
func (d Compelled) Check() error {
	one := func(field string, v effects.Value, set ...effects.Value) error {
		if !open(v) && !slices.Contains(set, v) {
			return fmt.Errorf("%s cannot be %q", field, v)
		}
		return nil
	}
	if d.Word == "" && d.Direction == "" {
		return errors.New("compelled compels nothing: it names no word and no direction")
	}
	if err := one("direction", d.Direction, CompelToward, CompelAway); err != nil {
		return fmt.Errorf("%w: toward or away", err)
	}
	if err := one("pace", d.Pace, PaceWalk, PaceDash); err != nil {
		return fmt.Errorf("%w: walk or dash", err)
	}
	if err := one("cornered", d.Cornered, CorneredDodge, CorneredStand); err != nil {
		return fmt.Errorf("%w: dodge or stand", err)
	}
	nobody := strings.TrimSpace(d.By) == ""
	if d.Direction == "" {
		if d.Pace != "" || d.Cornered != "" {
			return fmt.Errorf("compelled says a pace (%q) or what it does cornered (%q) and no direction to go in", d.Pace, d.Cornered)
		}
		return d.checkAct(nobody)
	}
	if nobody {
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

// checkAct refuses a compulsion with no Direction whose Word is not an act
// a driver carries out, or that names nobody it answers.
func (d Compelled) checkAct(nobody bool) error {
	word := effects.Value(d.Word)
	switch _, walks := compelWalkWords[d.Word]; {
	case open(word):
	case walks:
		return fmt.Errorf("compelled's word %q is a walk and it says no direction: a walk is read from its direction (toward or away), its pace and what it does cornered", d.Word)
	case !slices.Contains(compelActs, d.Word):
		return fmt.Errorf("compelled's word %q is not an act this rulebook carries out: the acts are %s, or give a direction", d.Word, strings.Join(compelActs, ", "))
	}
	if nobody {
		return fmt.Errorf("compelled to %s by nobody: an act names whom it answers (by: $giver, or a creature)", d.Word)
	}
	return nil
}

// compelWalkWords are the bridge words: a shipped compulsion's old Word for
// a walk, kept beside its data until resolution reads the data, each with
// the one Direction its data may take. Any other Word beside a Direction
// is an act and refused. The follow-on empties this list.
var compelWalkWords = map[string]effects.Value{
	"approach": CompelToward,
	"flee":     CompelAway,
	"turned":   CompelAway,
}

// The words of a [Compelled]'s data.
const (
	// CompelToward is a Direction: toward the one it is measured from.
	CompelToward effects.Value = "toward"
	// CompelAway is a Direction: as far from the one it is measured from
	// as the holder can get.
	CompelAway effects.Value = "away"
	// PaceWalk is a Pace: the holder's own speed.
	PaceWalk effects.Value = "walk"
	// PaceDash is a Pace: the holder's action spent to Dash.
	PaceDash effects.Value = "dash"
	// CorneredDodge is a Cornered: with nowhere farther to go, the holder
	// spends its action to Dodge.
	CorneredDodge effects.Value = "dodge"
	// CorneredStand is a Cornered: with nowhere farther to go, the holder
	// stands, its turn done.
	CorneredStand effects.Value = "stand"
)

// Base is an answer on [ArmorClass]: a whole armor class formula, not a
// bonus: Amount plus each number named in AmountFrom ("dex_mod",
// "con_mod"). Unarmored defense is Base{10, [dex_mod, con_mod]}. The
// courier takes the highest of the sheet's own armor class and every Base
// that applies, then adds the [Bonus] amounts; [ArmorClassOf] does it. Its
// kind is "base".
type Base struct {
	Amount     int      `json:"amount,omitempty"`
	AmountFrom []string `json:"amount_from,omitempty"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Scale is an answer on [Speed]: the speed is multiplied by Num/Den, after
// every [Bonus] on it is added ([SpeedOf] writes the order once). On
// [HitDice] it multiplies what spent hit dice heal the same way, after
// every bonus (a Periapt of Wound Closure's doubling is Scale{2, 1}).
// Exhaustion's second level is Scale{1, 2}; a speed of 0 (grappled,
// restrained) is Scale{0, 1}, which no addition outlasts. Den is at least
// 1 and Num at least 0. Its kind is "scale".
type Scale struct {
	Num int `json:"num"`
	Den int `json:"den"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Use is an answer on [Wield], given while the holder's weapon attack is
// assembled, before anything is rolled. Its kind is "use".
//
// Ability offers abilities the attack and its damage may use: the courier
// takes the one with the highest modifier among these and the weapon's own
// (martial arts' dex, shillelagh's spellcasting ability). Dice, or the dice
// DiceBy picks at the holder's number (the monk level), replaces the
// weapon's own damage dice on its primary damage, the pool its ability
// modifier is added to (shillelagh's 1d8): it is a replacement, the
// weapon's normal damage from then on. DiceAtLeast, or the dice
// DiceAtLeastBy picks, is the "at least": the weapon rolls it or its
// normal damage (its own, or the replacement), whichever is higher
// (martial arts' die on an unarmed strike or a monk weapon). The two are
// stages of one attack, not rivals: a monk's Shillelagh club is held to
// the Martial Arts die. Which dice a weapon rolls is decided in one place,
// [Use.DamageDice]. Magical makes that damage magical. When several Uses
// apply, [UseOf] folds them.
type Use struct {
	Ability []effects.Value `json:"ability,omitempty"`
	Dice    string          `json:"dice,omitempty"`
	DiceBy  *Steps          `json:"dice_by,omitempty"`
	Magical bool            `json:"magical,omitempty"`

	// DiceAtLeast is kept apart from Dice so a host that has not learned
	// it changes nothing, rather than replacing a die that should stay.
	DiceAtLeast   string `json:"dice_at_least,omitempty"`
	DiceAtLeastBy *Steps `json:"dice_at_least_by,omitempty"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// DamageDice is the dice a weapon whose own primary damage is own rolls
// under this Use (rpg-project#2036), in two stages: Dice, when set,
// replaces own as the weapon's normal damage (smaller or not); then
// DiceAtLeast, when set, is rolled instead if it is higher than that
// normal damage by average, the normal damage kept on a tie. A level-17
// monk's Shillelagh club is Shillelagh's 1d8 held to Martial Arts' 1d10,
// and rolls 1d10. It is the one place this is decided: the attack assembly
// that swings and the sheet that shows the attack both ask it. The higher
// die is the DEFAULT, not the whole rule: Martial Arts says the monk "can"
// roll its die in place of the weapon's, so the choice is the player's
// (rpg-project#2041's wield preference is where it would be said); with
// no choice made, the higher is taken.
//
// Errors: the normal damage or DiceAtLeast is not dice this reads ("NdM").
func (u Use) DamageDice(own string) (string, error) {
	if u.Dice != "" {
		own = u.Dice
	}
	if u.DiceAtLeast == "" {
		return own, nil
	}
	return higherDice(own, u.DiceAtLeast)
}

// higherDice is the higher of kept and other by average, kept on a tie
// (2d4 against 1d9 keeps 2d4).
//
// Errors: kept or other is not "NdM".
func higherDice(kept, other string) (string, error) {
	theirs, err := diceTwiceAverage(other)
	if err != nil {
		return "", err
	}
	mine, err := diceTwiceAverage(kept)
	if err != nil {
		return "", err
	}
	if theirs > mine {
		return other, nil
	}
	return kept, nil
}

// diceTwiceAverage is twice the average roll of dice "NdM" (N(M+1)), an
// integer that orders dice as their averages do.
//
// Errors: dice is not "NdM" with N and M at least 1.
func diceTwiceAverage(dice string) (int, error) {
	count, sides, ok := strings.Cut(dice, "d")
	n, errN := strconv.Atoi(count)
	m, errM := strconv.Atoi(sides)
	if !ok || errN != nil || errM != nil || n < 1 || m < 1 {
		return 0, fmt.Errorf("status: %q is not dice (NdM)", dice)
	}
	return n * (m + 1), nil
}

// CritRange is an answer on [Attack]: a natural roll of From or more is a
// critical hit. [CritFrom] takes the lowest that applies. FromNumber names
// a number to take From from instead ("crit_from", given with the status
// and read through [FillFor]); [Fill] reads it. Its kind is "crit_range".
type CritRange struct {
	From       int    `json:"from,omitempty"`
	FromNumber string `json:"from_number,omitempty"`

	// Label is the words a player is shown for this answer's source, when
	// the status names its cases more finely than its title; see [LabelOf].
	Label string `json:"label,omitempty"`
}

// Count is a step: start a count of Rounds world rounds for the status
// that carries it, called Name. RoundsFrom names a number to take Rounds
// from instead ("rounds"); [Fill] reads it. The host counts the
// rounds from now, in or out of a fight, and when they run out fires
// [Lapsed] with FacetCount Name at that status (by its name and link);
// nothing is fired if the status is gone. It is how a status lasts "N
// rounds from when it was given": Count on [effects.Taken], and an ending
// on Lapsed when count is Name. Its kind is "count".
//
// With Halve set it starts nothing: the count called Name the host is
// already running for that status is halved, an odd number rounding down
// (5 rounds left become 2). A count halved to nothing lapses at once, and
// that Lapsed carries FacetHalved Yes (every other Lapsed carries it No),
// so an ending can tell a count run out from one halved away. With no
// such count running, a halving does nothing. A halving writes no Rounds.
//
// With OutsideFight set the count is started only for a holder outside a
// fight: on the world clock, not in a fight's turn order. For a holder in
// a fight it starts nothing. Whoever keeps world time knows which clock
// the holder is on when the step is carried, so it is the host's to
// decide, not a fact the status is told. It is how a status that ends at
// its holder's next turn start is let go after a round by a holder who
// takes no turns ([nextTurnCounts]).
type Count struct {
	Name         string `json:"name,omitempty"`
	Rounds       int    `json:"rounds,omitempty"`
	RoundsFrom   string `json:"rounds_from,omitempty"`
	Halve        bool   `json:"halve,omitempty"`
	OutsideFight bool   `json:"outside_fight,omitempty"`
}

// nextTurnCounts are the effects that let a status ending at its holder's
// next turn start ([TurnStart]) go after one world round for a holder who
// takes no turn, as the old engine did: a one-round count called name,
// started as it is taken only for a holder outside a fight (OutsideFight),
// and started again when the holder's fight ends with it still held. In a
// fight the holder's turn ends it; a count armed there would lapse at the
// round's wrap before that turn when the status is given after the
// holder's turn in the round. [nextTurnLapses] is the ending the count
// lapsing writes.
func nextTurnCounts(name string) []Effect {
	return []Effect{
		{Name: name + " starts", On: []effects.Subject{effects.Taken},
			Do: []Do{Count{Name: name, Rounds: 1, OutsideFight: true}}},
		{Name: name + " after the fight", On: []effects.Subject{FightEnd},
			Do: []Do{Count{Name: name, Rounds: 1}}},
	}
}

// countNextTurn is the name of the [nextTurnCounts] count of a rulebook
// status that ends at its holder's next turn start.
const countNextTurn = "next turn"

// nextTurnLapses is the ending of a status whose [nextTurnCounts] count
// called name runs out, with the next turn's reason.
func nextTurnLapses(name string) effects.Ending {
	return effects.Ending{Name: name + " lapses", On: []effects.Subject{Lapsed},
		When: []effects.When{{FacetCount: {effects.Value(name)}}}, Why: ReasonNextTurn}
}

// LeaveAt is an answer: the holder is left at HP hit points instead of
// what the pending blow would leave (undead fortitude's 1); the lowest HP
// of several wins. It answers [DroppedToZero], heard with the blow pending
// before it is applied, and [Damaged], asked per component before the blow
// lands (FacetToZero Yes when it would drop the holder to 0). The blow is
// pending while the steps of that hearing are carried out, so a LeaveAt
// among the answers of a [SaveResult], [RollResult] or [Choice] fired back
// while it is pending (undead fortitude's Constitution save, asked on
// DroppedToZero) applies to it too. Its kind is "leave_at".
type LeaveAt struct {
	HP int `json:"hp,omitempty"`
}

// Heal is a step: the holder regains Amount hit points, or the number
// AmountFrom names if it is set (see [Fill]), never above its maximum, and
// never above Ceiling when it is set. A heal with a ceiling and no amount
// heals up to the ceiling: an author's shrine that mends to half (the
// author's when_given heal_to). [Heal.Regains] is how many hit points it
// gives; whoever carries the step out gives that. Its kind is "heal".
type Heal struct {
	Amount     int      `json:"amount,omitempty"`
	AmountFrom string   `json:"amount_from,omitempty"`
	Ceiling    *Ceiling `json:"ceiling,omitempty"`
}

// Regains is how many hit points a holder with current of maximum regains
// from this heal, its AmountFrom already filled ([Fill]): Amount, or the
// room under Ceiling when Amount is zero; never more than the room to its
// maximum, nor to its ceiling; never below zero.
func (h Heal) Regains(current, maximum int) int {
	room := maximum - current
	amount := h.Amount
	if h.Ceiling != nil {
		room = min(room, h.Ceiling.Room(current, maximum))
		if amount == 0 {
			amount = room
		}
	}
	return max(0, min(amount, room))
}

// Ceiling is how high a heal may bring its recipient: Numerator over
// Denominator of its hit point maximum, rounded down. A cast's heal carries
// one ([healing.Declaration], the Life cleric's Preserve Life: "no higher
// than half its hit point maximum", 2014 PHB p.60), and so does a status's
// heal step ([Heal], an author's shrine that mends to half). It lives here
// so both can: healing imports status (through events), and status cannot
// import healing.
type Ceiling struct {
	Numerator   int `json:"numerator"`
	Denominator int `json:"denominator"`
}

// Validate reports whether c is a fraction below the whole: a numerator of
// at least one, smaller than a positive denominator. A ceiling at the whole
// maximum is every heal's, so it is left out rather than written.
func (c Ceiling) Validate() error {
	if c.Numerator < 1 || c.Denominator < 1 || c.Numerator >= c.Denominator {
		return fmt.Errorf("healing ceiling %d/%d must be a fraction below the whole maximum: leave it out for a heal to the maximum",
			c.Numerator, c.Denominator)
	}
	return nil
}

// Room is how many hit points a recipient with current of maximum may regain
// under c: up to c of its maximum, rounded down, less what it has, and zero
// once it has that much.
func (c Ceiling) Room(current, maximum int) int {
	return max(0, maximum*c.Numerator/c.Denominator-current)
}

// Words is the ceiling as an author and a player read it: "half its hit
// point maximum", or "3/4 of its hit point maximum".
func (c Ceiling) Words() string {
	if c.Numerator == 1 && c.Denominator == 2 {
		return "half its hit point maximum"
	}
	return fmt.Sprintf("%d/%d of its hit point maximum", c.Numerator, c.Denominator)
}

// Pass is a step: Rounds rounds of the world pass for the holder, as the
// host keeps world time (an author's when_given "rounds"). Its kind is
// "pass".
type Pass struct {
	Rounds int `json:"rounds,omitempty"`
}

// Relocate is a step: the holder is moved to the place To names, a region
// id of the site, which the host checks. An author's relocate leaves To the
// giving's [PlaceHole]; [Decode] refuses an empty To. [Move] stays a push
// away from a creature. Its kind is "relocate".
type Relocate struct {
	To string `json:"to,omitempty"`
}

// Obscures is an answer on [Sight], asked of a place (see the package doc): the
// place takes Veil away from sight. A creature sees through it only as far
// as a [SeesThrough] it holds counters Veil ([ReadVeils]); Fog Cloud is
// [VeilHeavy], and nothing but [VeilAny] counters it. [VeilLight] takes
// nothing away: it dims what is in the place ([Veils.Dims]). Veil is never
// VeilAny. Its kind is "obscures".
type Obscures struct {
	Veil Veil `json:"veil,omitempty"`
}

// SeesThrough is an answer on [Sight], asked of a creature: the holder
// sees through Veil for Feet feet, or through every veil when Veil is
// [VeilAny] (blindsight, which perceives without sight). Darkvision is
// {VeilDarkness, 60}, and so sees nothing through a Darkness spell's
// [VeilMagicalDarkness]; that is data alone ([ReadVeils]). Its kind is
// "sees_through". FeetFrom names a number to take Feet from instead
// ([NumberFeet], given with a sense: [DarkvisionID]); [Fill] reads it.
type SeesThrough struct {
	Veil     Veil   `json:"veil,omitempty"`
	Feet     int    `json:"feet,omitempty"`
	FeetFrom string `json:"feet_from,omitempty"`
}

// Grant is a step: the holder's turn gains capacity, a count of each
// capacity named, in the same vocabulary a price's Grants uses (package
// capacity): "while you hold this, you have one more X". Frenzy's bonus
// melee weapon attack is one bonus melee attack granted on [TurnStart];
// Great Weapon Master's attack after a critical hit or a kill is the same
// grant on that event. Grants add: two statuses that each grant one leave
// two.
//
// It names a capacity spent as part of an action or a bonus action (an
// attack, an off-hand, Martial Arts or bonus melee attack, a flurry
// strike). A grant of the turn's own capacities (movement, the object
// interaction, the death save) is not built, not impossible: a price
// already banks movement (Dash), and a status that gives movement each turn
// (a haste-like speed boost) would grant it, once a use case brings it. Until
// then it is refused, as are an unknown capacity and a count below one
// ([Grant.Check]).
//
// A grant lasts the turn it is made in: the next turn's seed empties it. So
// it belongs on [TurnStart], heard after that turn's seed, or on an event in
// the holder's own turn; heard on another creature's turn, it is gone before
// the holder can spend it. On [TurnStart] it also gives "on each of your
// turns after this one" for free: a status taken mid-turn first hears
// TurnStart on its holder's next turn.
//
// Not built: a grant heard when an action is taken. Dread Ambusher's one
// more weapon attack comes only as part of the Attack action; granted on
// TurnStart, it could be spent with the action still unspent. It needs a
// grant on the event of taking the Attack action, which no subject names
// yet. Its kind is "grant".
type Grant struct {
	Capacity map[capacity.Type]int `json:"capacity,omitempty"`
}

// Check is what is wrong with g, in words, or nil: a grant of nothing, a
// capacity that is no capacity or that only a turn's seed gives, or a count
// below one. Each capacity is checked in the order a person reads them
// ([capacity.Types]), then any unknown one by name.
func (g Grant) Check() error {
	if len(g.Capacity) == 0 {
		return fmt.Errorf("grants nothing: name a capacity and how many")
	}
	for _, key := range grantKeys(g) {
		switch n := g.Capacity[key]; {
		case !capacity.Is(key):
			return fmt.Errorf("%q is no capacity", key)
		case capacity.IsRecord(key):
			return fmt.Errorf("%q is a record, never a grant: it says what was done this turn, and only doing it banks one", key)
		case !grantBuilt(key):
			return fmt.Errorf("%q is not built as a grant: no status grants the turn's own capacity (movement, the object interaction, a death save) yet, as a status giving movement each turn, like Haste's doubled speed, would", key)
		case n < 1:
			return fmt.Errorf("grants %d of %q: a grant is a whole number above zero", n, key)
		}
	}
	return nil
}

// grantBuilt reports whether a grant of key is built: today exactly the
// capacities spent as part of an action ([capacity.IsActionBanked]). It is
// its own predicate because the reasons differ: IsActionBanked says whether
// a holder who cannot act loses the capacity, and this says what a status
// may grant. A grant of movement or the object interaction is not built, not
// impossible ([Grant]), and joins here when a use case brings it.
func grantBuilt(key capacity.Type) bool {
	return capacity.IsActionBanked(key)
}

// Words is what g gives, as a person reads it: "1 bonus melee attack",
// "2 attacks and 1 off-hand attack", in the order of [capacity.Types].
func (g Grant) Words() string {
	var parts []string
	for _, key := range grantKeys(g) {
		if said := capacity.Words(key, g.Capacity[key]); said != "" {
			parts = append(parts, said)
		}
	}
	return strings.Join(parts, " and ")
}

// grantKeys is g's capacities in the order of [capacity.Types], then any
// that is no capacity, sorted.
func grantKeys(g Grant) []capacity.Type {
	var keys, unknown []capacity.Type
	for _, key := range capacity.Types() {
		if _, ok := g.Capacity[key]; ok {
			keys = append(keys, key)
		}
	}
	for key := range g.Capacity {
		if !capacity.Is(key) {
			unknown = append(unknown, key)
		}
	}
	slices.Sort(unknown)
	return append(keys, unknown...)
}

// Veil is what a place's [Obscures] takes away from sight and what a
// creature's [SeesThrough] counters. It is a fact's value.
type Veil = effects.Value

// The veils.
const (
	// VeilHeavy is a heavily obscured place: fog, dense foliage (Fog
	// Cloud). Only [VeilAny] counters it.
	VeilHeavy Veil = "heavy"
	// VeilLight is a lightly obscured place: thin smoke, moderate foliage.
	// It does not take sight away; a Wisdom (Perception) check that relies
	// on sight, of something in it, is made at disadvantage ([Veils.Dims],
	// [Veils.Notice]). Only [VeilAny] counters it:
	// darkvision is about darkness, not smoke.
	VeilLight Veil = "light"
	// VeilDarkness is natural darkness, what darkvision counters. The
	// light model (R10) will say where it lies; until then only a place
	// that says it obscures it holds it.
	VeilDarkness Veil = "darkness"
	// VeilMagicalDarkness is the Darkness spell's: darkvision does not
	// counter it; devil's sight and truesight do.
	VeilMagicalDarkness Veil = "magical_darkness"
	// VeilAny is only a [SeesThrough]'s: perceiving without sight
	// (blindsight), which counters every veil. A place never obscures it.
	VeilAny Veil = "any"
)

func (Mode) do()          {}
func (Bonus) do()         {}
func (Resistance) do()    {}
func (Immunity) do()      {}
func (Vulnerability) do() {}
func (AutoFail) do()      {}
func (Reroll) do()        {}
func (Apply) do()         {}
func (End) do()           {}
func (AskSave) do()       {}
func (AskRoll) do()       {}
func (Offer) do()         {}
func (MakeAttack) do()    {}
func (DealDamage) do()    {}
func (Stop) do()          {}
func (Move) do()          {}
func (Show) do()          {}
func (Cannot) do()        {}
func (Base) do()          {}
func (Scale) do()         {}
func (Use) do()           {}
func (CritRange) do()     {}
func (LeaveAt) do()       {}
func (Heal) do()          {}
func (Pass) do()          {}
func (Relocate) do()      {}
func (Compelled) do()     {}
func (Count) do()         {}
func (Obscures) do()      {}
func (SeesThrough) do()   {}
func (Grant) do()         {}

// kind is one kind's name in data, its reader, how to tell a do is one, and
// who handles a do of it ([Role]).
type kind struct {
	name string
	read func([]byte) (Do, error)
	is   func(Do) bool
	// role is who handles d, a do of this kind. Most kinds play one role;
	// a show's is by what it has ([showRole]).
	role func(Do) Role
	// roles is every role a do of this kind can play, for [Kinds].
	roles []Role
	// heardOnly marks an answer read only where an event is heard
	// ([Kind.HeardOnly]).
	heardOnly bool
}

// kindOf makes the kind called name, for dos of type E, every one of which
// plays role. A kind cannot be made without its role, so none is added
// unclassified.
func kindOf[E Do](name string, role Role) kind {
	return kind{name: name, read: readKind[E], is: func(d Do) bool { _, ok := d.(E); return ok },
		role: func(Do) Role { return role }, roles: []Role{role}}
}

// heard is k marked as an answer read only where an event is heard.
func (k kind) heard() kind {
	k.heardOnly = true
	return k
}

// kinds is every kind a do can be, each with who handles it.
var kinds = []kind{
	kindOf[Mode]("mode", RoleAnswer),
	kindOf[Bonus]("bonus", RoleAnswer),
	kindOf[Resistance]("resistance", RoleAnswer),
	kindOf[Immunity]("immunity", RoleAnswer),
	kindOf[Vulnerability]("vulnerability", RoleAnswer),
	kindOf[AutoFail]("auto_fail", RoleAnswer),
	kindOf[Reroll]("reroll", RoleAnswer),
	kindOf[Apply]("apply", RoleStep),
	kindOf[End]("end", RoleStep),
	kindOf[AskSave]("save", RoleStep),
	kindOf[AskRoll]("roll", RoleStep),
	kindOf[Offer]("offer", RoleStep),
	kindOf[MakeAttack]("strike", RoleStep),
	kindOf[DealDamage]("damage", RoleStep),
	kindOf[Stop]("cancel", RoleAnswer).heard(),
	kindOf[Move]("move", RoleStep),
	{name: "show", read: readKind[Show], is: func(d Do) bool { _, ok := d.(Show); return ok },
		role: showRole, roles: []Role{RoleStep, RoleAnswer}},
	kindOf[Cannot]("cannot", RoleAnswer),
	kindOf[Base]("base", RoleAnswer),
	kindOf[Scale]("scale", RoleAnswer),
	kindOf[Use]("use", RoleAnswer),
	kindOf[CritRange]("crit_range", RoleAnswer),
	kindOf[LeaveAt]("leave_at", RoleAnswer),
	kindOf[Heal]("heal", RoleStep),
	kindOf[Pass]("pass", RoleStep),
	kindOf[Relocate]("relocate", RoleStep),
	kindOf[Compelled]("compelled", RoleAnswer),
	kindOf[Count]("count", RoleStep),
	kindOf[Obscures]("obscures", RoleAnswer),
	kindOf[SeesThrough]("sees_through", RoleAnswer),
	kindOf[Grant]("grant", RoleStep),
}

// Role is who handles a do. It is the rulebook's own answer, so whoever
// carries statuses out asks here ([RoleOf]) rather than keep a list of its
// own.
type Role string

const (
	// RoleStep is a do the courier carries out: give a status, roll a
	// save, deal damage, bank capacity. Nobody reads it as an answer.
	RoleStep Role = "step"
	// RoleAnswer is a do whoever asked or heard the event reads: a mode or
	// a bonus on a roll, a resistance to damage, a cancel that stops what
	// is happening. The courier carries nothing out for it.
	RoleAnswer Role = "answer"
)

// RoleOf is who handles d: [RoleStep] or [RoleAnswer]. Every kind has a
// role (a kind cannot be made without one), and a [Show] plays both: an
// answer when it is how the holder is seen (Does or Drawn) and a step
// otherwise. It fails on a do of no kind, such as nil, so a reader fails
// closed rather than file it as either.
func RoleOf(d Do) (Role, error) {
	for _, k := range kinds {
		if k.is(d) {
			return k.role(d), nil
		}
	}
	return "", fmt.Errorf("status: %v is not a kind, so it is neither a step nor an answer", d)
}

// showRole is a show's role: an answer when it has Does or Drawn, a step
// otherwise.
func showRole(d Do) Role {
	if show, ok := d.(Show); ok && (show.Does != "" || show.Drawn != "") {
		return RoleAnswer
	}
	return RoleStep
}

// Kind is one kind a do can be: its name in data and every role a do of it
// can play ([RoleOf] says which for one do).
type Kind struct {
	// Name is the kind's name in data ("grant").
	Name string
	// Roles is every role a do of the kind can play: one, or for "show"
	// both, a step first.
	Roles []Role
	// HeardOnly is true for an answer read only where an event is heard,
	// never on a question: a cancel stops an attack, a giving or a move as
	// it happens, and a question has nothing happening to stop. It is not a
	// third role: whoever reads a cancel reads it as it reads any answer.
	// It says where the answer may be written, the same axis as an answer's
	// home, and [Game.Check] refuses it on a question.
	HeardOnly bool
}

// Kinds is every kind a do can be, in the order the rulebook lists them,
// for a reader that walks them all (a test that every kind is placed).
func Kinds() []Kind {
	out := make([]Kind, len(kinds))
	for i, k := range kinds {
		out[i] = Kind{Name: k.name, Roles: slices.Clone(k.roles), HeardOnly: k.heardOnly}
	}
	return out
}

// heardOnly reports whether the kind called name is an answer read only
// where an event is heard ([Kind.HeardOnly]).
func heardOnly(name string) bool {
	for _, k := range kinds {
		if k.name == name {
			return k.heardOnly
		}
	}
	return false
}

// answersQuestions reports whether a do of the kind called name may answer
// a question: an answer that is not read only where an event is heard. A
// show is placed by its own fields, not here. [Game.Check] places by it.
func answersQuestions(name string) bool {
	k, ok := kindNamed(name)
	return ok && name != "show" && !k.heardOnly && k.roles[0] == RoleAnswer
}

// LabelOf is the words a player is shown for the source of the answer d,
// or "" when it names none and the status's title stands. An answer names
// a source on a roll's mode, a bonus, a damage multiplier, an automatic
// failure, a reroll, an armor class base, a wield, a critical range or a
// thing taken away, or a speed scaled ([Mode], [Bonus], [Resistance],
// [Immunity], [Vulnerability], [AutoFail], [Reroll], [Base], [Use],
// [CritRange], [Cannot], [Scale]); each carries a Label for a status that names its cases more
// finely than its title (prone's "Prone target within 5 feet"). Every
// other do is "".
func LabelOf(d Do) string {
	if l, ok := d.(interface{ label() string }); ok {
		return l.label()
	}
	return ""
}

func (d Mode) label() string          { return d.Label }
func (d Bonus) label() string         { return d.Label }
func (d Resistance) label() string    { return d.Label }
func (d Immunity) label() string      { return d.Label }
func (d Vulnerability) label() string { return d.Label }
func (d AutoFail) label() string      { return d.Label }
func (d Reroll) label() string        { return d.Label }
func (d Base) label() string          { return d.Label }
func (d Scale) label() string         { return d.Label }
func (d Use) label() string           { return d.Label }
func (d CritRange) label() string     { return d.Label }
func (d Cannot) label() string        { return d.Label }

// kindNamed is the kind called name.
func kindNamed(name string) (kind, bool) {
	for _, k := range kinds {
		if k.name == name {
			return k, true
		}
	}
	return kind{}, false
}

// nameOf is the name in data of d's kind.
func nameOf(d Do) (string, bool) {
	for _, k := range kinds {
		if k.is(d) {
			return k.name, true
		}
	}
	return "", false
}

// readKind decodes one do's fields into E, refusing a field E does not
// have.
func readKind[E Do](fields []byte) (Do, error) {
	var e E
	if err := strict(fields, &e); err != nil {
		return nil, err
	}
	return e, nil
}

// Of picks the dos of kind E out of dos, in order.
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
// cancel, however many of each. The answer is a fact value, so the next
// event can carry it as FacetMode: ModeAdvantage, ModeDisadvantage or
// ModeNormal.
func Cancel(pushes []Mode) effects.Value {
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

// Sum is the short form of [Tally] for a roll or a number: the flat
// amounts added up (a Subtract bonus's taken away), and the dice still to
// roll that add, in order. Dice a Subtract bonus takes away, typed bonus
// damage is not in it; the courier uses Tally for those.
// It never returns nil dice.
func Sum(pushes []Bonus) (int, []string) {
	dice := []string{}
	for _, p := range pushes {
		if p.Type == "" && !p.Subtract && p.Dice != "" {
			dice = append(dice, p.Dice)
		}
	}
	return Tally(pushes).Amount, dice
}

// Taken is damage as the holder takes it, given what its statuses said to
// [Damaged]: nothing if any said [Immunity]; otherwise halved, rounding
// down, if any said [Resistance], and then doubled if any said
// [Vulnerability].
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
