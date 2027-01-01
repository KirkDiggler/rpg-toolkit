// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
)

// leafAgain is the leaf's again for a. An again not in the table is no
// again; the compiler never writes one.
var leafAgain = map[Again]effects.Again{
	AgainRefused:    effects.Ignore,
	AgainStartsOver: effects.Replace,
	AgainStacks:     effects.Stack,
	AgainOneApplies: effects.Overlap,
}

// ErrStatusGap is wrapped, beside [ErrBadStatus], by a refusal of
// [CompileStatus] for a word the author may write and the new status shape
// cannot yet say. The message names the word's path and the missing piece.
var ErrStatusGap = errors.New("status: the new status shape cannot yet say this")

// KeptSuffix is added to a status's id to name the record its giver keeps
// when the status is `kept_by: giver` (see [CompileStatusOutput]).
//
// The courier's contract: it gives the record (<id>-kept) to the giver
// only after the receiver has taken the status, and only when the receiver
// then holds a status under the giving's link. A giving the receiver did
// not take — a second giving its again ignores, one refused — gives no
// record: a record kept for nothing would hold its keeper's concentration
// or group, and end only by its own endings. The receiver's status is
// given first, then the record, under the one link. The record's marks
// name every holder the status reached ([ReachPrefix], [ReachOf]).
const KeptSuffix = "-kept"

// KeptStatusOf is whether id names the record a giver keeps for a status
// given `kept_by: giver` rather than a status a creature is under, and if
// so the id of the status it keeps ("hex" for "hex-kept"). Ask it of a
// held status's [Data.ID] or [Status.Name]: a record is bookkeeping its
// keeper holds under the giving's link (concentration, a group), never a
// status its keeper is under, and it declares no player is told of it
// ([ToldNever], read by [Game.Quiet]). The answer needs no game: no author's
// id may end with [KeptSuffix] ([CompileStatus] refuses one) and no
// rulebook status's does, so only a record's does. An id that is the
// suffix alone is not a record.
func KeptStatusOf(id string) (string, bool) {
	kept, ok := strings.CutSuffix(id, KeptSuffix)
	if !ok || kept == "" {
		return "", false
	}
	return kept, true
}

// KeptRecordOf is the id of the record a giver keeps for the status id
// ([KeptSuffix]), and whether the game has one: true only for a status
// given `kept_by: giver`, whose giver the courier gives that record under
// the same link. A status the game does not have has no record, and
// neither has a world entry that does not compile: its record is not
// known, and a giving of the entry itself fails ([ErrBroken]).
func (g *Game) KeptRecordOf(id string) (string, bool) {
	record := id + KeptSuffix
	if id == "" || !g.Has(id) || !g.Has(record) {
		return "", false
	}
	return record, true
}

// GroupPrefix is added to a group's name to name the one status a keeper
// holds for the giving of that group it keeps (`one_at_a_time`). Its again
// is replace, so a second giving of the group by the same keeper ends the
// first; as it ends it ends everything that carries its link. Each keeper
// holds its own, so two keepers never compete. [CompileStatus] adds it to
// what every status that writes one_at_a_time compiles to.
const GroupPrefix = "group-"

// GroupOf is whether id names the record a keeper holds for the one giving
// of a group it keeps (one_at_a_time, [GroupPrefix]) rather than a status
// a creature is under, and if so the group's name ("music" for
// "group-music"). Like a kept record ([KeptStatusOf]) it is bookkeeping:
// its ending is the keeper's, and it declares no player is told of it
// ([ToldNever], read by [Game.Quiet]). The
// answer needs no game: [CompileStatus] refuses an author's id that starts
// with GroupPrefix, no rulebook status's does, and a group's name may not
// end with [KeptSuffix], so the two kinds of record never read as each
// other. An id that is the prefix alone is not a record.
func GroupOf(id string) (string, bool) {
	group, ok := strings.CutPrefix(id, GroupPrefix)
	if !ok || group == "" {
		return "", false
	}
	return group, true
}

// TouchedSuffix is added to a place's status's id to name the marker it
// gives whoever is in it when it writes occupants: the marker deals the
// place's damage as it is taken, and is held only to make that once a turn
// (in a fight, until any turn ends) or once a round of the world (outside
// one, until the round's count lapses, [OccupantRound]). Its again is
// refused, so a second giving while it is held gives nothing.
// [CompileStatus] writes it beside the status, as it writes a kept record
// ([KeptSuffix]).
const TouchedSuffix = "-touched"

// TouchedStatusOf is whether id names the marker a place's status gives
// whoever is in it ([TouchedSuffix]) rather than a status a creature is
// under, and if so the id of the place's status ("burning-floor" for
// "burning-floor-touched"). Like a kept record it needs no game: no
// author's id may end with TouchedSuffix ([CompileStatus] refuses one) and
// no rulebook status's does. An id that is the suffix alone is not a
// marker.
func TouchedStatusOf(id string) (string, bool) {
	place, ok := strings.CutSuffix(id, TouchedSuffix)
	if !ok || place == "" {
		return "", false
	}
	return place, true
}

// LinkHole, AbilityHole and PlaceHole are the holes a compiled status may
// leave for its giving to fill: the giving's link (a kept status and a
// status kept by concentration), the ability the concentrating status saves
// with, and the place a relocate sets its holder down in, a region of the
// site the giving is made in, which [Game.Give] requires as non-empty text.
const (
	LinkHole    = "link"
	AbilityHole = "ability"
	PlaceHole   = "place"
)

// The "for" of each saving throw a compiled status asks, which its own
// endings hear back on [SaveResult].
const (
	// ForConcentration is the save the concentrating status asks its keeper.
	ForConcentration effects.Value = "concentration"
	// ForSaveWhen is the save a `save_when` rule asks.
	ForSaveWhen effects.Value = "save_when"
	// ForThrowOff is the save a giving's until save asks at each of its
	// holder's turn ends.
	ForThrowOff effects.Value = "throw_off"
)

// CountRounds is the name of the [Count] a giving's until rounds start,
// which a [Lapsed] with FacetCount "rounds" ends.
const CountRounds = "rounds"

// CompileStatusOutput is an authored status in the new status shape, as a
// world entry compiles to it.
type CompileStatusOutput struct {
	// Name is the status's display name, as the author wrote it; it is also
	// the status's Title.
	Name string
	// Status is the status as the JSON [Decode] reads, holes and all,
	// under the input's ID.
	Status json.RawMessage
	// KeeperID and Keeper are, for a status `kept_by: giver`, the record its
	// giver keeps: every ending the author wrote, about the giver, and as it
	// ends an [End] of everything that carries its link; it ends itself when
	// the last status sharing its link has left. The status under ID then
	// holds the changes only and ends with its link. The giver gives both
	// under one link, each With {"link": <that link>}. Empty for a status
	// that is not kept.
	KeeperID string
	Keeper   json.RawMessage
	// Statuses is every entry above by id, with the group's status
	// ([GroupPrefix]) when it writes one_at_a_time and the marker a place
	// gives whoever is in it ([TouchedSuffix]) when it writes occupants:
	// what a world entry
	// compiles to ([Game.WithWorld]). The concentrating status a status
	// that writes concentration applies is the rulebook's
	// ([ConcentratingID]): these read against [Rulebook].
	Statuses map[string]json.RawMessage
}

// CompileStatus reads a status in an author's words and returns it in the
// status shape: the JSON a world entry compiles to ([Game.WithWorld]). Every
// refusal is a [Refusal]; the status is checked by [Decode]. It also refuses, wrapping [ErrStatusGap], the words the new
// shape cannot yet say: turns_halve_when_given. That word is deferred, not
// forgotten: it is held back from sites and no site uses it, so it gets
// its mechanism when a use case brings one. It would need the leaf's
// pools to drain by half of what a resource has left, an odd number
// rounding down (an amount "half", in a drain only), and an ending on
// given at one turn left, as given.
//
// The words map as follows. name is the Title. again "refused" is
// [effects.Ignore], "starts over" [effects.Replace] (Taken is heard
// again, so when_given acts and a giving's counts start over), "stacks"
// [effects.Stack] and "one applies" [effects.Overlap]. A status
// that holds nothing is Fleeting. when_given is one effect on Taken, its
// acts as [Heal], [Show] on the screen, [Pass] and [Relocate] steps. Each
// change is one effect: advantage and disadvantage a [Mode] on check, save,
// attack or attacked; resistance a [Resistance] on damaged for those types;
// damage a [Bonus] on damage; max_hit_points and initiative a Bonus on
// their questions; cannot a [Cannot] on can; body_does and drawn_on a
// [Show] on appearance; a when's ability and attack the facts ability and
// reach. Each maintenance rule is an ending, with its word's reason:
// ends_on on its event (rest on either rest, damaged on hurt, next turn on
// the holder's turn start, or a one-round count started for a holder
// outside a fight and again when its fight ends: [nextTurnCounts]),
// ends_when_given on given,
// ends_after_given a count that starts on given (turns a resource the
// holder's turn ends drain, ending with its word's reason on the turn end
// that takes the last, rounds a [Count]), rounds_halve_when_given a
// [Count] Halve of the giving's rounds on given (halved to nothing, it
// ends as given), save_when an [AskSave] and
// an ending on its result (saved, or save_failed for one that ends on a
// failure), concentration an [Apply] of the concentrating
// status under the giving's link, one_at_a_time an Apply of the group's
// status ([GroupPrefix]) the same way. Every status that holds something
// ends with the reason expired when a count called [CountRounds] lapses,
// whoever started it: a thing that gives it for a count of rounds starts
// that count itself. The input's Until adds the start of that count of
// rounds ([Count] on Taken), a count of turns (a resource the holder's
// turn ends drain), and a save to throw it off at each turn end (saved).
//
// A place's words make a status a place's ([Game.ForPlaces]); such a
// status writes no changes, when_given or kept_by, and is otherwise a
// mark: maintenance ends it, ends_on doused on [Doused] ([ReasonDoused]).
// obscures heavy is an [Obscures] of [VeilHeavy] on [Sight], and light one
// of [VeilLight] (rpg-project#1932: thin smoke follows the rulebook).
// occupants is one [Apply] of the marker <id>[TouchedSuffix] to
// [PartOccupant] per event in on (entered on [Entered], turn starts on
// [OccupantTurnStart] and [OccupantRound]), and the marker beside it:
// again refused; on Taken a [DealDamage] of the dice and type, or with a
// save an [AskSave] (For the status's id) and the damage on a failure and
// half of it on a success that takes half; and held until any turn ends
// ([TurnEnd], [OtherTurnEnd]), its one-round count for a holder outside a
// fight lapses, or the fight or the run ends.
func CompileStatus(in *CompileInput) (*CompileStatusOutput, error) {
	c, rounds, err := readAuthored(in)
	if err != nil {
		return nil, err
	}
	return c.newShape(rounds)
}

// readAuthored is the author's reading ([read]) and every refusal it
// makes: the compiler with its parts, and the giving's rounds.
func readAuthored(in *CompileInput) (*compiler, int, error) {
	c, err := read(in)
	if err != nil {
		return nil, 0, err
	}
	if err := reserved(c.id); err != nil {
		return nil, 0, err
	}
	if !c.holdsNothing {
		// The library's own refusals (no change, no ending), and the parts
		// it adds last: the giving's counts and save, the group, the keeper.
		if _, err := c.library(); err != nil {
			return nil, 0, err
		}
	}
	return c, c.rounds, nil
}

// reserved refuses an author's status id that a game keeps for its own
// statuses: a rulebook status's id ([Rulebook]; concentrating among them),
// a group's status ([GroupPrefix]), a kept record ([KeptSuffix]), the
// turn's economy ([TurnCost]) and the payer's pools ([PoolCost]).
func reserved(id string) error {
	switch {
	case id == TurnCost:
		return refuse("", "the id %q is the turn's economy (%q); choose another id", id, TurnCost)
	case id == PoolCost:
		return refuse("", "the id %q is the payer's pools in a cost (%q); choose another id", id, PoolCost)
	case strings.HasPrefix(id, GroupPrefix):
		return refuse("", "the id %q starts with %q, which names the status a keeper holds for a group (one_at_a_time); choose an id that does not", id, GroupPrefix)
	case strings.HasSuffix(id, KeptSuffix):
		return refuse("", "the id %q ends with %q, which names the record a giver keeps (kept_by: giver); choose an id that does not", id, KeptSuffix)
	case strings.HasSuffix(id, TouchedSuffix):
		return refuse("", "the id %q ends with %q, which names the marker a place gives whoever is in it (occupants); choose an id that does not", id, TouchedSuffix)
	case RulebookGame().written[id] != nil:
		return refuse("", "the id %q is a rulebook status's id; choose another id", id)
	}
	return nil
}

// gap refuses a word the new shape cannot yet say, at path.
func gap(path, word, missing string) error {
	r := refuse(path, "%s: %s is not yet in the new status shape: %s", path, word, missing)
	r.cause = ErrStatusGap
	return r
}

// newShape is the compiler's status in the new shape; rounds is the
// giving's until rounds.
func (c *compiler) newShape(rounds int) (*CompileStatusOutput, error) {
	if len(c.turnHalves.paths) > 0 {
		return nil, gap(c.turnHalves.paths[0], wordTurnsHalve,
			"deferred until a use case brings it: it needs a drain of half of what a resource has left, an odd number rounding down (pools.Amount is N, All or From)")
	}
	out := &CompileStatusOutput{Name: c.name, Statuses: map[string]json.RawMessage{}}
	held := Status{Title: c.name, Fleeting: c.holdsNothing}
	if !c.holdsNothing {
		held.Again = leafAgain[c.again]
	}
	if acts := c.acts(); len(acts) > 0 {
		held.Effects = append(held.Effects, Effect{Name: wordWhenGiven, On: []effects.Subject{effects.Taken}, Do: acts})
	}
	for _, key := range c.benefits {
		effect, err := changeEffect(key, c.parts[key].(map[string]any))
		if err != nil {
			return nil, err
		}
		held.Effects = append(held.Effects, effect)
	}
	if c.obscures != "" {
		held.Effects = append(held.Effects, Effect{Name: wordObscures, On: []effects.Subject{Sight}, Do: []Do{Obscures{Veil: c.obscures}}})
	}
	if c.occupants != nil {
		held.Effects = append(held.Effects, c.occupants.touches(c.id+TouchedSuffix)...)
	}
	// The status whose endings these are: the keeper's record for a kept
	// status, which keeps its own giving, and the status itself otherwise.
	keeper := &held
	var kept Status
	if c.kept {
		kept = Status{Title: c.name, Again: effects.Overlap}
		keeper = &kept
	}
	for _, key := range c.maintenance {
		if err := c.ending(keeper, key, rounds); err != nil {
			return nil, err
		}
	}
	if !c.holdsNothing {
		c.roundsEnd(keeper)
	}
	add := func(id string, st Status) (json.RawMessage, error) {
		// The status itself is told as its author says; every record
		// written beside it (its keeper's, its group's, its place's
		// marker) is the giving's own keeping, never a status a creature
		// is under, and is never told ([Game.Quiet]).
		with := beside{told: ToldNever}
		if id == c.id {
			with = beside{refused: c.refused, told: c.told}
		}
		text, err := encode(st, with)
		if err != nil {
			return nil, refuse("", "%q compiles to a status that cannot be written: %v", id, err)
		}
		out.Statuses[id] = text
		return text, nil
	}
	var err error
	if out.Status, err = add(c.id, held); err != nil {
		return nil, err
	}
	if c.kept {
		out.KeeperID = c.id + KeptSuffix
		if out.Keeper, err = add(out.KeeperID, kept); err != nil {
			return nil, err
		}
	}
	if c.group != "" {
		if _, err := add(GroupPrefix+c.group, groupKeeper(c.group)); err != nil {
			return nil, err
		}
	}
	if c.occupants != nil {
		if _, err := add(c.id+TouchedSuffix, c.occupants.marker(c.id, c.name)); err != nil {
			return nil, err
		}
	}
	// The rules' own check of what was written, holes and all.
	g, err := RulebookGame().withShapes(out.Statuses)
	if err == nil {
		err = errors.Join(g.checkAsking(slices.Sorted(maps.Keys(out.Statuses)), false)...)
	}
	if err != nil {
		refusal := refuse("", "%q compiles to a status the rules refuse: %v", c.id, err)
		refusal.cause = err
		return nil, refusal
	}
	return out, nil
}

// countTouched is the name of the one-round count a place's marker
// ([TouchedSuffix]) starts for a holder outside a fight.
const countTouched = "touched"

// touches is a place's effects that give its marker to whoever is in it:
// one per occupant event the author wrote, turn starts heard at a turn's
// start in a fight and at each round of the world outside one
// ([OccupantRound]).
func (o *occupantsRead) touches(marker string) []Effect {
	out := make([]Effect, 0, len(o.on))
	for _, on := range o.on {
		subjects := []effects.Subject{effects.Subject(on)}
		if effects.Subject(on) == OccupantTurnStart {
			subjects = append(subjects, OccupantRound)
		}
		out = append(out, Effect{Name: "touches on " + on, On: subjects, Do: []Do{Apply{Status: marker, To: PartOccupant}}})
	}
	return out
}

// marker is the status a place's status id, called title, gives whoever is
// in it ([TouchedSuffix]): as it is taken it deals the damage, or asks the
// save and deals it on a failure and half of it on a success that takes
// half; it is held until any turn ends in a fight, until its one-round
// count lapses outside one, or until the fight or the run ends; and a
// second giving while it is held gives nothing.
func (o *occupantsRead) marker(id, title string) Status {
	hurt := DealDamage{Dice: o.dice, Type: effects.Value(o.damageType), To: "holder"}
	st := Status{Title: title, Again: effects.Ignore}
	if o.save == nil {
		st.Effects = append(st.Effects, Effect{Name: "hurts", On: []effects.Subject{effects.Taken}, Do: []Do{hurt}})
	} else {
		against := effects.Value(id)
		st.Effects = append(st.Effects,
			Effect{Name: "asks", On: []effects.Subject{effects.Taken},
				Do: []Do{AskSave{To: "holder", Ability: effects.Value(o.save.ability), DC: o.save.dc, For: against}}},
			Effect{Name: "hurts", On: []effects.Subject{SaveResult},
				When: []effects.When{{FacetFor: {against}, FacetSave: {Failed}}}, Do: []Do{hurt}})
		if o.save.half {
			half := hurt
			half.Half = true
			st.Effects = append(st.Effects, Effect{Name: "hurts half", On: []effects.Subject{SaveResult},
				When: []effects.When{{FacetFor: {against}, FacetSave: {Passed}}}, Do: []Do{half}})
		}
	}
	st.Effects = append(st.Effects, Effect{Name: countTouched + " starts", On: []effects.Subject{effects.Taken},
		Do: []Do{Count{Name: countTouched, Rounds: 1, OutsideFight: true}}})
	st.Ends = []effects.Ending{
		{Name: "a turn ends", On: []effects.Subject{TurnEnd, OtherTurnEnd}, Why: ReasonExpired},
		{Name: countTouched + " lapses", On: []effects.Subject{Lapsed}, When: []effects.When{{FacetCount: {countTouched}}}, Why: ReasonExpired},
		{Name: "the fight ends", On: []effects.Subject{FightEnd}, Why: ReasonFightEnded},
		{Name: "the run ends", On: []effects.Subject{RunEnd}, Why: ReasonRunEnded},
	}
	return st
}

// roundsEnd adds to st, the status that holds the endings, the ending of
// the giving's count of rounds ([CountRounds]) and each halving of it
// (rounds_halve_when_given), whether or not the input's Until starts
// that count: a thing that gives the status for a count of rounds starts
// the count itself, and the status must still end when it lapses.
func (c *compiler) roundsEnd(st *Status) {
	for _, name := range c.roundHalves.names {
		// rounds_halve_when_given: each giving of name halves what is
		// left of the giving's rounds; halved to nothing, it ends with
		// the giving's reason, ahead of the count's own ending.
		halves := Effect{Name: "lapse halved by " + name, On: []effects.Subject{Given}}
		halves.When = []effects.When{{FacetStatus: {effects.Value(name)}}}
		halves.Do = []Do{Count{Name: CountRounds, Halve: true}}
		st.Effects = append(st.Effects, halves)
	}
	if len(c.roundHalves.names) > 0 {
		st.Ends = append(st.Ends, effects.Ending{Name: "lapse halved away", On: []effects.Subject{Lapsed},
			When: []effects.When{{FacetCount: {CountRounds}, FacetHalved: {Yes}}}, Why: ReasonGiven})
	}
	st.Ends = append(st.Ends, effects.Ending{Name: "lapse", On: []effects.Subject{Lapsed},
		When: []effects.When{{FacetCount: {CountRounds}}}, Why: ReasonExpired})
}

// groupKeeper is the status a keeper holds for the one giving of group it
// keeps (one_at_a_time): a second of the group replaces it; as it ends, for
// any reason, it ends everything on everyone that carries its link; and it
// ends itself when nothing else carries its link.
func groupKeeper(group string) Status {
	return Status{Title: group, Again: effects.Replace,
		Ends:    []effects.Ending{linkEmptied()},
		Effects: []Effect{letsGo(WhyAsEnded)}}
}

// linkEmptied is the ending of a keeper's status whose own link no one
// else holds any more. LinkEnded is heard by every status its holder holds,
// so the ending names its own link: another giving's link emptying is not
// its own.
func linkEmptied() effects.Ending {
	return effects.Ending{Name: "nothing left", On: []effects.Subject{LinkEnded},
		When: []effects.When{{FacetLink: {"$" + LinkHole}, FacetLeft: {"0"}}}, Why: ReasonMembersEmpty}
}

// letsGo is the effect of a keeper's status that, as it ends, ends
// everything on everyone that carries its link, each telling why ([End]).
func letsGo(why effects.Value) Effect {
	return Effect{Name: "lets go", On: []effects.Subject{effects.Ends}, Do: []Do{End{Link: "$" + LinkHole, To: "everyone", Why: why}}}
}

// acts is the when_given acts as steps, in the author's order.
func (c *compiler) acts() []Do {
	var dos []Do
	for _, act := range c.whenGiven {
		switch act.Kind {
		case WhenGivenHeal:
			dos = append(dos, Heal{Amount: act.Amount})
		case WhenGivenHealTo:
			ceiling := *act.Ceiling
			dos = append(dos, Heal{Ceiling: &ceiling})
		case WhenGivenFadeOut:
			dos = append(dos, Show{Screen: ScreenFadeOut})
		case WhenGivenWords:
			dos = append(dos, Show{Screen: ScreenWords, Words: act.Text})
		case WhenGivenRounds:
			dos = append(dos, Pass{Rounds: act.Amount})
		case WhenGivenRelocate:
			dos = append(dos, Relocate{To: "$" + PlaceHole})
		case WhenGivenFadeIn:
			dos = append(dos, Show{Screen: ScreenFadeIn})
		}
	}
	return dos
}

// rollSubjects is the event each advantage and disadvantage value is on,
// by the params the compiler wrote for it.
var rollSubjects = map[string]effects.Subject{
	`{"on":"ability_check"}`:                  Check,
	`{"on":"saving_throw"}`:                   Save,
	`{"on":"attack","side":"by_holder"}`:      Attack,
	`{"on":"attack","side":"against_holder"}`: Attacked,
}

// changeSubjects is the question each amount change answers.
var changeSubjects = map[string]effects.Subject{
	"damage_bonus":      Damage,
	"hit_point_maximum": MaxHitPoints,
	"initiative_bonus":  Initiative,
}

// changeEffect is the change the compiler read as part key, as an effect
// named key.
func changeEffect(key string, part map[string]any) (Effect, error) {
	effect := Effect{Name: key}
	params, _ := part["params"].(map[string]any)
	switch kind, _ := part["kind"].(string); kind {
	case wordAdvantage, wordDisadvantage:
		raw, _ := part["params"].(json.RawMessage)
		on, ok := rollSubjects[string(raw)]
		if !ok {
			return Effect{}, fmt.Errorf("%s: no event for %s", key, raw)
		}
		toward := ModeAdvantage
		if kind == wordDisadvantage {
			toward = ModeDisadvantage
		}
		effect.On, effect.Do = []effects.Subject{on}, []Do{Mode{Toward: toward}}
	case "resistance":
		types := values(params["types"])
		resistance := Resistance{}
		if len(types) == 1 {
			resistance.Type = types[0]
		}
		effect.On, effect.Do = []effects.Subject{Damaged}, []Do{resistance}
		effect.When = []effects.When{{FacetType: types}}
	case "cannot":
		effect.On, effect.Do = []effects.Subject{Can}, []Do{Cannot{What: values(params["what"])}}
	case wordCompelled:
		word := func(w string) effects.Value { v, _ := params[w].(string); return effects.Value(v) }
		effect.On, effect.Do = []effects.Subject{Sheet}, []Do{Compelled{
			By: string(word(wordWhom)), Direction: word(wordMoves), Pace: word(wordPace), Cornered: word(wordCornered),
		}}
	case "seen_as":
		does, _ := params["does"].(string)
		drawn, _ := params["drawn"].(string)
		effect.On, effect.Do = []effects.Subject{Appearance}, []Do{Show{Does: does, Drawn: drawn}}
	case "damage_bonus", "hit_point_maximum", "initiative_bonus":
		amount, _ := part["amount"].(map[string]any)["fixed"].(int)
		effect.On, effect.Do = []effects.Subject{changeSubjects[kind]}, []Do{Bonus{Amount: amount}}
	default:
		return Effect{}, fmt.Errorf("%s: no new shape for the change %q", key, kind)
	}
	if guard, ok := part["when"].(map[string]any); ok {
		if effect.When == nil {
			effect.When = []effects.When{{}}
		}
		facts := []map[string]any{guard}
		if all, ok := guard["all"].([]map[string]any); ok {
			facts = all
		}
		for _, f := range facts {
			fact, _ := f["fact"].(map[string]any)
			switch fact["name"] {
			case "action.ability":
				v, _ := fact["value"].(string)
				effect.When[0][FacetAbility] = []effects.Value{effects.Value(v)}
			case "action.melee":
				effect.When[0][FacetReach] = []effects.Value{Melee}
			case factTargetHolds:
				id, _ := fact["value"].(string)
				effect.When[0][TargetHolds(id)] = []effects.Value{Yes}
			default:
				return Effect{}, fmt.Errorf("%s: no fact for %v", key, fact["name"])
			}
		}
	}
	return effect, nil
}

// values is a list of words the compiler read, as values.
func values(words any) []effects.Value {
	list, _ := words.([]string)
	out := make([]effects.Value, 0, len(list))
	for _, w := range list {
		out = append(out, effects.Value(w))
	}
	return out
}

// endsOn is each ends_on value's events and reason, by the beat the
// compiler wrote for it.
var endsOn = map[string]struct {
	on  []effects.Subject
	why effects.Value
}{
	"run_end":         {[]effects.Subject{RunEnd}, ReasonRunEnded},
	"rest":            {[]effects.Subject{ShortRest, LongRest}, ReasonRested},
	"combat_start":    {[]effects.Subject{FightStart}, ReasonFightStarted},
	"combat_end":      {[]effects.Subject{FightEnd}, ReasonFightEnded},
	"relocated":       {[]effects.Subject{Relocated}, ReasonRelocated},
	"turn_start":      {[]effects.Subject{TurnStart}, ReasonNextTurn},
	"dropped_to_zero": {[]effects.Subject{DroppedToZero}, ReasonDroppedToZero},
	"damage_received": {[]effects.Subject{Hurt}, ReasonDamaged},
	"doused":          {[]effects.Subject{Doused}, ReasonDoused},
}

// ending adds the maintenance part key to st, the status that holds the
// endings (the keeper's record for a kept status); rounds is the giving's
// until rounds.
func (c *compiler) ending(st *Status, key string, rounds int) error {
	part, _ := c.parts[key].(map[string]any)
	params, _ := part["params"].(map[string]any)
	on := func(name string, subjects ...effects.Subject) Effect {
		return Effect{Name: name, On: subjects}
	}
	counter := func(name string, max, have int) {
		if st.Resources == nil {
			st.Resources = pools.Pool{}
		}
		st.Resources[name] = pools.Resource{Max: max, Have: have}
		st.EndsWhenEmpty = append(st.EndsWhenEmpty, name)
		// The turn end that drains the last one ends it, with the word's
		// reason: an ending heard on the same event reads the count before
		// the drain, and its Why is reported in place of the leaf's emptied.
		st.Ends = append(st.Ends, effects.Ending{Name: name + " runs out", On: []effects.Subject{TurnEnd},
			When: []effects.When{{effects.Facet(name): {"1"}}}, Why: ReasonExpired})
		drain := on(name+" counts", TurnEnd)
		drain.When = []effects.When{{effects.Facet(name): {effects.Some}}}
		drain.Change = pools.Change{Drain: map[string]pools.Amount{name: {N: 1}}}
		st.Effects = append(st.Effects, drain)
	}
	switch part["kind"] {
	case "end_on":
		beat, _ := params["beat"].(string)
		e, ok := endsOn[beat]
		if !ok {
			return fmt.Errorf("%s: no event for the beat %q", key, beat)
		}
		st.Ends = append(st.Ends, effects.Ending{Name: key, On: e.on, Why: e.why})
		if beat == "turn_start" {
			// Or after one world round for a holder who takes no turn:
			// outside a fight, or after its fight ends ([nextTurnCounts]).
			st.Effects = append(st.Effects, nextTurnCounts(key)...)
			st.Ends = append(st.Ends, nextTurnLapses(key))
		}
	case "end_when_given":
		given, _ := params["given"].(string)
		st.Ends = append(st.Ends, effects.Ending{Name: key, On: []effects.Subject{Given},
			When: []effects.When{{FacetStatus: {effects.Value(given)}}}, Why: ReasonGiven})
	case "end_after_given":
		given, _ := params["given"].(string)
		if n, ok := params[wordTurns].(int); ok {
			// A count of the holder's turn ends that starts empty and is
			// filled by the first giving of what it waits for; a second,
			// while it counts, changes nothing.
			counter(key, n, 0)
			starts := on(key+" starts", Given)
			starts.When = []effects.When{{FacetStatus: {effects.Value(given)}, effects.Facet(key): {effects.Empty}}}
			starts.Change = pools.Change{Fill: map[string]pools.Amount{key: {All: true}}}
			st.Effects = append(st.Effects, starts)
			return nil
		}
		// A count of world rounds, started by the first giving of what it
		// waits for: a resource of one, filled as the count starts, keeps
		// a second giving from starting it again.
		n, _ := params[wordRounds].(int)
		started := key + " started"
		if st.Resources == nil {
			st.Resources = pools.Pool{}
		}
		st.Resources[started] = pools.Resource{Max: 1}
		starts := on(key+" starts", Given)
		starts.When = []effects.When{{FacetStatus: {effects.Value(given)}, effects.Facet(started): {effects.Empty}}}
		starts.Change = pools.Change{Fill: map[string]pools.Amount{started: {All: true}}}
		starts.Do = []Do{Count{Name: key, Rounds: n}}
		st.Effects = append(st.Effects, starts)
		st.Ends = append(st.Ends, effects.Ending{Name: key, On: []effects.Subject{Lapsed},
			When: []effects.When{{FacetCount: {effects.Value(key)}}}, Why: ReasonExpired})
	case "one_at_a_time":
		// The keeper takes the group's status under the giving's link; a
		// second of the group replaces the first, which ends its link.
		group, _ := params["group"].(string)
		apply := on(key, effects.Taken)
		apply.Do = []Do{Apply{Status: GroupPrefix + group, To: "holder", Link: "$" + LinkHole,
			With: map[string]any{LinkHole: "$" + LinkHole}}}
		st.Effects = append(st.Effects, apply)
	case "concentration":
		ability := string(abilities.CON)
		if a, ok := params["ability"].(string); ok {
			ability = a
		}
		apply := on(key, effects.Taken)
		apply.Do = []Do{Apply{Status: ConcentratingID, To: "holder", Link: "$" + LinkHole,
			With: map[string]any{LinkHole: "$" + LinkHole, AbilityHole: ability,
				ConcentratingSpellRef: RefOf(c.id).String(), ConcentratingSpellName: c.name}}}
		st.Effects = append(st.Effects, apply)
	case "end_on_save":
		ability, _ := params["ability"].(string)
		if key == "save" {
			// The giving's until save: at each of its holder's turn ends,
			// and a success throws it off.
			ask := on(key, TurnEnd)
			ask.Do = []Do{AskSave{To: "holder", Ability: effects.Value(ability), DC: c.saveDC, For: ForThrowOff}}
			if c.turns > 0 {
				// The giving's count of turns runs first: on the turn end
				// that ends it, nothing is left to ask.
				ask.When = []effects.When{{"turns": {"2+"}}}
			}
			st.Effects = append(st.Effects, ask)
			st.Ends = append(st.Ends, effects.Ending{Name: key, On: []effects.Subject{SaveResult},
				When: []effects.When{{FacetFor: {ForThrowOff}, FacetSave: {Passed}}}, Why: ReasonSaved})
			return nil
		}
		save := AskSave{To: "holder", Ability: effects.Value(ability), For: ForSaveWhen}
		if dc, ok := params["dc"].(int); ok {
			save.DC = dc
		} else {
			save.DC, save.DCFrom, save.DCHalf = 10, NumberDamage, true
		}
		subject := TurnEnd
		if params["on"] == "damaged" {
			subject = Hurt
		}
		answer, why := Passed, ReasonSaved
		if params["ends_on"] == "failure" {
			answer, why = Failed, ReasonSaveFailed
		}
		ask := on(key, subject)
		ask.Do = []Do{save}
		st.Effects = append(st.Effects, ask)
		st.Ends = append(st.Ends, effects.Ending{Name: key, On: []effects.Subject{SaveResult},
			When: []effects.When{{FacetFor: {ForSaveWhen}, FacetSave: {answer}}}, Why: why})
	case "lapse":
		// The giving's until rounds: the count starts as it is taken. Its
		// endings are every status's ([compiler.roundsEnd]).
		starts := on(key+" starts", effects.Taken)
		starts.Do = []Do{Count{Name: CountRounds, Rounds: rounds}}
		st.Effects = append(st.Effects, starts)
	case "duration":
		counter(key, c.turns, c.turns)
	case "until_empty":
		// The keeper's record: it ends when the last status sharing its
		// link has left, and as it ends it ends every status that carries
		// its link.
		ending := linkEmptied()
		ending.Name = key
		st.Ends = append(st.Ends, ending)
		lets := letsGo(WhyAsKeptEnded)
		lets.Name = key
		st.Effects = append(st.Effects, lets)
	default:
		return fmt.Errorf("%s: no new shape for the rule %q", key, part["kind"])
	}
	return nil
}
