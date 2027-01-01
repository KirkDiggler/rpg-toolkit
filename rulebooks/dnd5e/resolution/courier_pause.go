// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_pause.go is an offer put to its chooser. A door may give a chooser
// that answers at once ([StatusChooser]); otherwise the offer stops the
// call: the courier freezes the stack of hearings being carried (each with
// the steps it has still to carry and the answers it has gathered), the
// door freezes its pending test or blow beside it, and the call returns a
// [Pause] of kind [PauseStatusOffer]. On the resume the chooser's answer is
// fired back at the offering status as [status.Choice], and the frozen
// steps are carried from the innermost hearing out ([courier.resume]).
//
// Law 10: an offer whose cost cannot be paid is put to nobody and nothing
// fires. The cost's turn part (the reserved status "turn") is priced
// through the sheet's one economy and stated as the pause's [Pause.Cost],
// which the door charges at the resume; the rest is paid from the chooser's
// held statuses on a yes.

// StatusChooser answers a status's offer without pausing: an NPC's mind, or
// a test. ok false means it will not answer now, and the call pauses.
type StatusChooser interface {
	// Choose answers ask, the offer as a pause would put it.
	Choose(ctx context.Context, ask Ask) (answer Answer, ok bool)
}

// askAt is ask with the roll t stands at, when its die is thrown: the
// face, the total the offer would join, and the arithmetic so far, as the
// legacy posed window shows it ([Ask.Calculation]). Before the die it is
// ask as it is, and so is an ask that already shows its roll: the courier
// put it on the test it was made on ([courier.offerStep]), a status's save
// inside the door's own test. An ask made on another creature's roll
// shows the face alone ([Ask.FaceOnly]): never its total.
func askAt(ask Ask, t *pendingTest) Ask {
	if t == nil || t.Die == nil || ask.Calculation != nil || ask.FaceOnly {
		return ask
	}
	ask.Roll, ask.Total = t.Die.Face, t.Die.Total
	ask.Calculation = dnd5eEvents.CloneRollCalculation(t.Die.Calc)
	return ask
}

// takeEveryOffer takes every offer put to it, at once. It is no door's
// default (a door with no chooser pauses; the host says who chooses): it
// is the chooser of a swing a moving creature's statuses provoke, which
// takes every offer made during it (decision Q5, [statusMove.swing]).
type takeEveryOffer struct{}

// Choose takes ask.
func (takeEveryOffer) Choose(context.Context, Ask) (Answer, bool) { return Take(""), true }

// courierFrame is one hearing being carried: its event, the steps it has
// still to carry, the answers it has gathered so far, and the save a step
// of it is throwing ([statusSave]), or nil.
type courierFrame struct {
	Event     courierEvent
	Remaining []sourced
	Joined    []sourced
	Save      *statusSave
	// Damage is the DealDamage step being carried in this hearing, the
	// blow where it stands ([statusBlow]), or nil.
	Damage *statusBlow
	// Taking is the taking whose answer this hearing carries out, when it
	// is the hearing of a taken offer's choice; nil otherwise. It is
	// frozen with the frame, so a resume can name it on what it does
	// ([StatusAct.Continues]).
	Taking *ContinuedTaking
	// thawed says the frame was read back from a pause in this call, so
	// its taking was told in an earlier one. Never frozen.
	thawed bool
	// goneFrom is how many endings the call had recorded when this
	// hearing began: an ending at or after it ended in this hearing
	// ([courier.unasked]). Set by [courier.run] when goneSet is false.
	// Never frozen: a thawed hearing counts from the start of the call.
	goneFrom int
	goneSet  bool
}

// sourcedData is a sourced do as data: its status and the do as the status
// package writes it ([status.EncodeDos] of the one do).
type sourcedData struct {
	Source heldSource      `json:"source"`
	Do     json.RawMessage `json:"do"`
	// From is the step's origin ([sourced.From]) as its text
	// ([status.Origin.String]); empty when it has none.
	From string `json:"from,omitempty"`
}

// frozenFrame is a [courierFrame] as data.
type frozenFrame struct {
	Event     courierEvent      `json:"event"`
	Remaining []sourcedData     `json:"remaining,omitempty"`
	Joined    []sourcedData     `json:"joined,omitempty"`
	Save      *frozenStatusSave `json:"save,omitempty"`
	Damage    *frozenStatusBlow `json:"damage,omitempty"`
	Taking    *ContinuedTaking  `json:"taking,omitempty"`
}

// frozenCourier is the courier stopped at an offer: the steps it has
// carried, its stack of hearings (outermost first), the offer, the status
// that made it and who is asked.
type frozenCourier struct {
	Steps   int             `json:"steps"`
	Frames  []frozenFrame   `json:"frames"`
	Offer   json.RawMessage `json:"offer"`
	By      heldSource      `json:"by"`
	Chooser string          `json:"chooser"`
	// Description is the offer's words as the pause put them
	// ([Offer.Description], the offering status's detail), kept with the
	// offer so the frozen payload says what was asked. Never read back: a
	// resume acts on the frozen mechanics, not on prose.
	Description string `json:"description,omitempty"`
}

// PassedReason says why an offer was passed over.
type PassedReason string

// PassedCannotFill is an offer whose yes needs a number neither the moment
// nor the status's giving carries (Wrath of the Storm's save DC, held by
// a creature with no spell save DC and given none): taking it could not
// be carried out, so it is not offered, and nothing is paid.
const PassedCannotFill PassedReason = "what it does cannot be worked out here"

// PassedCannotPause is an offer met inside a hearing that cannot pause (a
// giving's given, a link's ending, standing up, a rest, a departure) that
// no chooser answered at once: it could not be asked there. No rulebook
// status offers at any of those today; an author's may. A blow's
// dropped_to_zero (Undead Fortitude's save) and the hearings inside a
// status's own damage pause like any other where the door can freeze the
// blow (a strike, a cast, a status's DealDamage), and are sealed only
// inside a hearing that is itself sealed.
const PassedCannotPause PassedReason = "could not be asked here"

// PassedNoOneToAnswer is an offer whose yes acts on a part of the
// happening that names no one here: a retort at the attacker of damage a
// place dealt as itself, where nobody made the place and so the hurt has
// no attacker. Taking it could not land, so it is not offered, and
// nothing is paid.
const PassedNoOneToAnswer PassedReason = "what it answers is no one here"

// PassedOffer is a status's offer that was never put, so the call is not
// refused for it: who holds the offering status, the status, the ask as it
// would have been put (its Audience is who would have been asked; its
// Offer the offer's ref, words and choices; its Roll the roll it was made
// on), and why it was passed over. A host tells it or counts it; it is
// never silent.
type PassedOffer struct {
	// Holder is who holds the offering status.
	Holder string
	// Status is the offering status's name.
	Status string
	// Ask is the offer as it would have been asked.
	Ask Ask
	// Why is why it was not.
	Why PassedReason
}

// passedOffers is every offer passed over in this call; a nil courier
// passed none.
func (c *courier) passedOffers() []PassedOffer {
	if c == nil {
		return nil
	}
	return c.passed
}

// courierPaused is the courier stopping the call for an offer its chooser
// must answer from outside. It is returned as an error through every
// hearing in progress; the door that raised the outermost one freezes it.
// offers is what is put to the chooser: one offer, or a status's sibling
// offers posed as one ask whose choices they are ([courier.offerStep]).
type courierPaused struct {
	// kind is the moment the offer is made at ([pauseKindOf]).
	kind    PauseKind
	offers  []status.Offer
	by      heldSource
	chooser string
	ask     Ask
	cost    *Cost
}

// Error says who is asked what.
func (p *courierPaused) Error() string {
	return fmt.Sprintf("resolution: %s's %s offers %s to %s", p.by.Holder, p.by.Status, forsOf(p.offers), p.chooser)
}

// offerStep puts the offer s made to each it names. One whose cost cannot be
// paid is not asked, and nothing fires (law 10). A door's chooser answers at
// once if it will, and the yes is paid there and then; otherwise the call
// pauses ([courierPaused]), which a hearing that cannot pause refuses.
//
// ONE STATUS, ONE QUESTION: the offers the same status makes next to this
// one in the same hearing, to the same audience at the same price from the
// payer's sheet ([courier.siblingOffers]), are put as ONE ask whose [Offer.Choices] are
// each payable offer's For (wrath of the storm: lightning or thunder). The
// answer names the choice; only the chosen offer is answered yes, so only
// its cost is paid and only its effect runs. A no answers each no. An
// offer its chooser cannot pay is not a choice, and a single payable offer
// is asked as an offer alone, with no choices.
//
// An offer no chooser answers inside a hearing that cannot pause is passed
// over: nothing is asked, nothing fires, and it is recorded as a
// [PassedOffer] for the door to tell.
//
// Errors: [ErrStepLimit]; [ErrNotOffered] for a chooser's answer naming no choice it was
// offered; *courierPaused.
func (c *courier) offerStep(ctx context.Context, s sourced, offer status.Offer, at courierEvent) ([]sourced, error) {
	group := append([]status.Offer{offer}, c.siblingOffers(s, offer)...)
	for range group {
		if err := c.spend(s, at); err != nil {
			return nil, err
		}
	}
	whom, err := c.resolveTo(s, offer.To, at.Parts)
	if err != nil {
		return nil, err
	}
	if group = c.fillable(s, group, at); len(group) == 0 {
		return nil, nil
	}
	turn, payer, _ := status.SplitCost(offer.Costs)
	var out []sourced
	for _, chooser := range whom {
		cost := offerCost(chooser, turn, payer)
		var payable []status.Offer
		for _, o := range group {
			_, _, pool := status.SplitCost(o.Costs)
			ok, err := c.canPay(chooser, cost, pool)
			if err != nil {
				return nil, err
			}
			if ok {
				payable = append(payable, o)
			}
		}
		if len(payable) == 0 {
			continue
		}
		if past, err := c.pastTheDC(ctx); err != nil {
			return nil, err
		} else if past {
			continue
		}
		ask := c.askOf(s.source(), chooser, at.Event)
		ask.FaceOnly = at.Event.Subject == status.OtherRolled
		if c.rolled != nil {
			// Made on a roll: the ask shows that roll, a status's save
			// inside a door's test included.
			ask = askAt(ask, c.rolled.open.Test)
		}
		ask.Offer.Choices = choicesOf(payable)
		lone(&ask.Offer, payable)
		ask.Offer.Die = offerDie(payable)
		var answer Answer
		var ok bool
		if c.chooser != nil {
			answer, ok = c.chooser.Choose(ctx, ask)
		} else {
			answer, ok = c.defaultAnswer(chooser)
		}
		if ok {
			chosen, err := chosenOffer(payable, answer)
			if err != nil {
				return nil, fmt.Errorf("%w: %s's %s", err, s.Holder, s.Status)
			}
			if answer.Taken() && cost != nil {
				if err := payAtTheDoor(ctx, cost, c.cast); err != nil {
					return nil, err
				}
			}
			more, err := c.answerOffers(ctx, s.source(), payable, chosen, chooser, answer.Taken(), at)
			if err != nil {
				return nil, err
			}
			out = append(out, more...)
			continue
		}
		if c.sealed > 0 {
			// An offer met where the call cannot pause never refuses the
			// call: it is passed over, and the passing is told as data.
			c.passed = append(c.passed, PassedOffer{Holder: s.Holder, Status: s.Status, Ask: ask, Why: PassedCannotPause})
			continue
		}
		_, _, pool := status.SplitCost(offer.Costs)
		stated := withUses(cost, chooser, statusUses(chooser, pool))
		return nil, &courierPaused{kind: pauseKindOf(at.Event), offers: payable, by: s.source(), chooser: chooser, ask: ask, cost: stated}
	}
	return out, nil
}

// siblingOffers takes off the hearing being carried the offers the status
// that made offer makes straight after it, to the same audience at the same
// price paid from the payer's sheet (the turn part and the payer's pool
// part, [status.SplitCost]), and returns them: they are put with offer as
// one ask, whose one price [offerCost] states.
func (c *courier) siblingOffers(s sourced, offer status.Offer) []status.Offer {
	top := c.top()
	if top == nil {
		return nil
	}
	turn, payer, _ := status.SplitCost(offer.Costs)
	var out []status.Offer
	for len(top.Remaining) > 0 {
		next := top.Remaining[0]
		sibling, ok := next.Do.(status.Offer)
		if !ok || next.source() != s.source() || sibling.To != offer.To {
			break
		}
		if t, p, _ := status.SplitCost(sibling.Costs); !maps.Equal(t, turn) || !maps.Equal(p, payer) {
			break
		}
		out = append(out, sibling)
		top.Remaining = top.Remaining[1:]
	}
	return out
}

// choicesOf is the choices an ask lists for offers, when there is more
// than one; none for an offer alone. Each is the offer's For (the key an
// answer names), its Label to pick it by ([offerLabel]) and its Says as
// its description: the words the root gives the offer, never compiled
// here.
func choicesOf(offers []status.Offer) []Choice {
	if len(offers) < 2 {
		return nil
	}
	out := make([]Choice, 0, len(offers))
	for _, o := range offers {
		out = append(out, Choice{ID: string(o.For), Label: offerLabel(o), Description: o.Says})
	}
	return out
}

// selfTold is whether a yes to the offer by made is told by what it does,
// as chooser's own beat, so that no taking is told ahead of it: the
// offering status, held by chooser, answers the yes ([status.Choice] with
// facts, the answer's For and choice among them) with a
// [status.MakeAttack], which the chooser makes and which is told as its
// own attack (the opportunity attack's swing). It reads the status's
// effects, never its name, and is decided before the yes is fired, so a
// taking that is told rides a pause inside what the yes does.
func (c *courier) selfTold(by heldSource, chooser string, facts generic.Facts) bool {
	if by.Holder != chooser {
		return false
	}
	for _, st := range c.heldBy(by.Holder) {
		if st.Name != by.Status || st.Link != by.Link {
			continue
		}
		for _, e := range st.Effects {
			if !slices.Contains(e.On, status.Choice) || !answersFacts(e.When, facts) {
				continue
			}
			if slices.ContainsFunc(e.Do, func(do status.Do) bool { _, swing := do.(status.MakeAttack); return swing }) {
				return true
			}
		}
		return false
	}
	return false
}

// yesTarget is whom a yes to by's offer acts on: the first creature a step
// of by's answer to the yes ([status.Choice] with facts) names, resolved by
// the event's parts. Empty when no step names one, or the name resolves to
// nobody here.
func (c *courier) yesTarget(by heldSource, facts generic.Facts, parts map[string][]string) string {
	for _, st := range c.heldBy(by.Holder) {
		if st.Name != by.Status || st.Link != by.Link {
			continue
		}
		for _, e := range st.Effects {
			if !slices.Contains(e.On, status.Choice) || !answersFacts(e.When, facts) {
				continue
			}
			for _, do := range e.Do {
				to := stepTo(do)
				if to == "" {
					continue
				}
				whom, err := c.resolveTo(sourced{Holder: by.Holder, Status: by.Status, Link: by.Link, Do: do}, to, parts)
				if err == nil && len(whom) > 0 {
					return whom[0]
				}
			}
		}
		return ""
	}
	return ""
}

// stepTo is the creature a step acting on one names: a save asked, damage
// dealt or an attack made; "" for a step that names none.
func stepTo(do status.Do) string {
	switch d := do.(type) {
	case status.AskSave:
		return d.To
	case status.DealDamage:
		return d.To
	case status.MakeAttack:
		return d.To
	}
	return ""
}

// answersFacts is whether an effect with whens answers facts: it has no
// When, or one of them covers facts.
func answersFacts(whens []generic.When, facts generic.Facts) bool {
	return len(whens) == 0 || slices.ContainsFunc(whens, func(w generic.When) bool { return w.Covers(facts) })
}

// offerLabel is what o is called as a player picks it: its Label, or its
// For when it has none.
func offerLabel(o status.Offer) string {
	if o.Label != "" {
		return o.Label
	}
	return string(o.For)
}

// lone puts an offer alone in its own words: offer, asked by the offering
// status's title and detail ([courier.askOf]), takes the offer's Label and
// Says where it has them. The offer's words are written for the moment it
// is asked; the status's describe what is held, which for a status that
// offers something other than itself is not the question. Several offers
// keep the status's title and detail as the ask's, each choice in its own
// words ([choicesOf]).
func lone(offer *Offer, offers []status.Offer) {
	if len(offers) != 1 {
		return
	}
	if offers[0].Label != "" {
		offer.Name = offers[0].Label
	}
	if offers[0].Says != "" {
		offer.Description = offers[0].Says
	}
}

// defaultAnswer is the answer of a creature nobody plays (courier plan
// decision Q5), heard when the door hands in no chooser: a monster takes
// every offer it can pay, and is never posed. Anyone else has none: their
// offer pauses the call. A door's chooser stands in for it whole, a
// [reactionChooser] falling back on it for what it does not decide.
func (c *courier) defaultAnswer(chooser string) (Answer, bool) {
	if _, monster := c.cast.monsters[chooser]; monster {
		return Take(""), true
	}
	return Answer{}, false
}

// fillable is the offers of group whose yes can be carried out at at:
// what the offering status does on a yes to each ([yesDos]) fills from
// at's numbers, with the holder's beneath and the giving's over them
// ([status.FillFor]). One that does not fill is passed over
// ([PassedCannotFill]), never asked: a yes to it would be paid for and
// then refused. One whose yes acts on a part of the happening that names
// no one (the attacker of a hurt a place dealt as itself) is passed over
// too ([PassedNoOneToAnswer]): a yes to it would be paid for and land on
// nobody. A status the holder no longer holds keeps group as it is.
func (c *courier) fillable(s sourced, group []status.Offer, at courierEvent) []status.Offer {
	var held *status.Status
	for _, st := range c.heldBy(s.Holder) {
		if st.Name == s.Status && st.Link == s.Link {
			held = &st
			break
		}
	}
	if held == nil {
		return group
	}
	numbers := c.numbered(at).Numbers
	kept := group[:0:0]
	for _, o := range group {
		dos := yesDos(*held, o.For)
		why := PassedReason("")
		if _, err := status.FillFor(*held, dos, numbers); err != nil {
			why = PassedCannotFill
		} else if aimsAtNoOne(dos, at.Parts) {
			why = PassedNoOneToAnswer
		}
		if why != "" {
			c.passed = append(c.passed, PassedOffer{Holder: s.Holder, Status: s.Status,
				Ask: c.askOf(s.source(), s.Holder, at.Event), Why: why})
			continue
		}
		kept = append(kept, o)
	}
	return kept
}

// aimsAtNoOne is whether a step of dos acting on a creature ([stepTo])
// names a part of the happening parts holds with no one in it.
func aimsAtNoOne(dos []status.Do, parts map[string][]string) bool {
	for _, do := range dos {
		to := stepTo(do)
		if to == "" {
			continue
		}
		if who, ok := parts[to]; ok && len(who) == 0 {
			return true
		}
	}
	return false
}

// yesDos is what st does on a yes to its offer for: the dos of each effect
// that hears [status.Choice] for that offer with a yes.
func yesDos(st status.Status, offer generic.Value) []status.Do {
	var out []status.Do
	for _, e := range st.Effects {
		if !slices.Contains(e.On, status.Choice) {
			continue
		}
		for _, w := range e.When {
			if slices.Contains(w[status.FacetFor], offer) && slices.Contains(w[status.FacetChoice], status.Yes) {
				out = append(out, e.Do...)
				break
			}
		}
	}
	return out
}

// chosenOffer is the offer of offers a answers, read against the offers
// as they were made (frozen, at a resume: never the pause's copy a host
// holds). A yes naming an option takes the offer whose choice it names,
// an offer alone included; a yes naming none takes the first, as a chooser answering for a creature nobody
// plays takes every offer in the order its status makes them. A no answers
// all of them; it chooses none.
//
// Errors: an option naming none of offers ([ErrNotOffered]).
func chosenOffer(offers []status.Offer, a Answer) (status.Offer, error) {
	if !a.Taken() || a.Option() == "" {
		return offers[0], nil
	}
	for _, o := range offers {
		if string(o.For) == a.Option() {
			return o, nil
		}
	}
	return status.Offer{}, fmt.Errorf("%w: %q is none of %s", ErrNotOffered, a.Option(), forsOf(offers))
}

// answerOffers is chooser's answer to offers by made at at: a yes answers
// chosen yes and no other; a no answers each of them no.
//
// Errors: [courier.answer]'s.
func (c *courier) answerOffers(ctx context.Context, by heldSource, offers []status.Offer, chosen status.Offer,
	chooser string, yes bool, at courierEvent,
) ([]sourced, error) {
	if yes {
		return c.answer(ctx, by, chosen, chooser, true, at)
	}
	var out []sourced
	for _, o := range offers {
		more, err := c.answer(ctx, by, o, chooser, false, at)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// forsOf is what offers are for, as one phrase.
func forsOf(offers []status.Offer) string {
	fors := make([]string, 0, len(offers))
	for _, o := range offers {
		fors = append(fors, string(o.For))
	}
	return strings.Join(fors, " or ")
}

// offerCost is what an offer costs chooser at the door, priced on its
// sheet: the turn part as the sheet's economy prices it (slots and
// movement), and the payer's pool part ([status.PoolCost]) as
// [combat.SpendProfile.Pools], each key a pool on chooser's own sheet.
// Both are checked by [combat.CanPay] and paid by [combat.Pay] together,
// all or none, so a pool is paid nowhere else. Nil when the offer costs
// neither; the held-status part is not here ([courier.payPool]).
func offerCost(chooser string, turn, payer map[string]int) *Cost {
	if len(turn) == 0 && len(payer) == 0 {
		return nil
	}
	profile := &combat.SpendProfile{}
	for name, n := range turn {
		switch name {
		case status.CostAction:
			profile.Slots = addSlot(profile.Slots, coreCombat.ActionStandard, n)
		case status.CostBonusAction:
			profile.Slots = addSlot(profile.Slots, coreCombat.ActionBonus, n)
		case status.CostReaction:
			profile.Slots = addSlot(profile.Slots, coreCombat.ActionReaction, n)
		case status.CostMovement:
			if profile.Capacity == nil {
				profile.Capacity = map[combat.CapacityType]int{}
			}
			profile.Capacity[combat.CapacityMovement] += n
		}
	}
	for key, n := range payer {
		if profile.Pools == nil {
			profile.Pools = map[coreResources.ResourceKey]int{}
		}
		profile.Pools[coreResources.ResourceKey(key)] += n
	}
	return &Cost{PayerID: chooser, Profile: profile}
}

// addSlot is slots with n more of slot.
func addSlot(slots map[coreCombat.ActionType]int, slot coreCombat.ActionType, n int) map[coreCombat.ActionType]int {
	if slots == nil {
		slots = map[coreCombat.ActionType]int{}
	}
	slots[slot] += n
	return slots
}

// canPay says whether chooser can pay an offer: cost, the turn part and
// the payer's pool part ([offerCost]), from its sheet, without spending it
// ([combat.CanPay]: a pool chooser does not hold reads zero, so a monster,
// whose sheet keeps only its kit's pools, cannot pay a cleric's use and is
// not asked); and pool, the held-status part, from its held statuses,
// without paying it. A chooser holding a status that says it
// cannot act cannot pay a turn part that acts ([cannotAct]): its offer is
// passed over, driven or played, as the legacy path passed over a driven
// reactor who could not pay, rather than taken and refused at the door.
// A chooser at 0 hit points is unconscious and pays nothing from its sheet
// ([downAt]): a blow that drops Wrath of the Storm's holder is offered
// nothing, though the storm hears its hurt.
//
// An offer's own cost naming a resource its status does not declare is the
// content being wrong, never the chooser being short: it is refused
// ([ErrBadCost], wrapping the leaf's *pools.Undeclared), not passed over.
//
// Errors: a turn cost the economy cannot price, or an offer's cost naming
// an undeclared resource ([ErrBadCost]); the question cannotAct asks.
func (c *courier) canPay(chooser string, cost *Cost, pool generic.Cost) (bool, error) {
	if len(pool) > 0 {
		if _, _, _, err := c.heldBy(chooser).Pay(pool); err != nil {
			if undeclared := (*pools.Undeclared)(nil); errors.As(err, &undeclared) {
				return false, fmt.Errorf("%w: %s's offer costs %v: %w", ErrBadCost, chooser, pool, err)
			}
			return false, nil
		}
	}
	if cost == nil {
		return true, nil
	}
	if err := cost.Profile.Validate(); err != nil {
		return false, fmt.Errorf("%w: %w", ErrBadCost, err)
	}
	ch, mon, err := payerFor(c.cast, chooser)
	if err != nil {
		return false, err
	}
	if downAt(c.cast, chooser) {
		return false, nil
	}
	if err := cannotAct(c.cast, cost); errors.Is(err, ErrCannotAct) || errors.Is(err, ErrCannotReact) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if mon != nil {
		return combat.CanPay(mon, cost.Profile), nil
	}
	return combat.CanPay(ch, cost.Profile), nil
}

// downAt reports whether member is at 0 hit points on its sheet in cast:
// unconscious, so it takes no action and no reaction. A member with no
// sheet is not down.
func downAt(cast *Participants, member string) bool {
	hp, _, ok := sheetHitPoints(cast, member)
	return ok && hp <= 0
}

// askOf is the offer by made as a pause puts it to chooser: the offering
// status's ref, title and detail, whose it is, and the roll of the event it
// was made on.
func (c *courier) askOf(by heldSource, chooser string, e generic.Event) Ask {
	ask := Ask{Audience: chooser, Offer: Offer{
		Ref: *status.RefOf(by.Status), Origin: c.recordedOrigin(by), Name: c.titleOf(by), SourceID: c.sourceOf(by),
	}, Roll: e.Numbers[statusNumberRoll]}
	for _, st := range c.heldBy(by.Holder) {
		if st.Name == by.Status && st.Link == by.Link {
			ask.Offer.Description = st.Detail
			break
		}
	}
	return ask
}

// offerDie is what the offers add to the roll when taken, in their own
// words ([status.Offer.Adds], the die a player is told, as [status.SayDo]
// says it): the Adds they all share, and empty when they differ or add
// nothing (a choice of what to do, as the storm's).
func offerDie(offers []status.Offer) string {
	if len(offers) == 0 {
		return ""
	}
	die := offers[0].Adds
	for _, o := range offers[1:] {
		if o.Adds != die {
			return ""
		}
	}
	return die
}

// answer is chooser's answer to the offer by made at at: [status.Choice]
// is fired back at the offering status with at's facts and numbers, and on
// a yes the held part of the cost is then paid ([courier.payPool]). The
// choice is heard before the payment so a status that pays from its own
// pool, and is emptied by it, still hears the answer it was given. What
// both bring back is returned.
// A yes is recorded as the reactor's act ([TakenOffer]), ahead of what the
// answer does, unless what it does is itself told as the chooser's own beat
// ([selfTold]); a no is no act.
func (c *courier) answer(ctx context.Context, by heldSource, offer status.Offer, chooser string, yes bool,
	at courierEvent,
) ([]sourced, error) {
	facts := maps.Clone(at.Event.Facts)
	if facts == nil {
		facts = generic.Facts{}
	}
	facts[status.FacetFor] = offer.For
	facts[status.FacetChoice] = pick(yes, status.Yes, status.No)
	if yes && !c.selfTold(by, chooser, facts) {
		taken := &TakenOffer{
			By: chooser, Ref: status.RefOf(by.Status).String(), Origin: c.recordedOrigin(by), Name: c.titleOf(by), For: string(offer.For),
			Label: offerLabel(offer), Target: c.yesTarget(by, facts, at.Parts),
			Spent: cloneCost(offer.Costs),
		}
		c.acts = append(c.acts, StatusAct{Holder: by.Holder, Status: by.Status, Taken: taken})
		c.taking = &ContinuedTaking{Holder: by.Holder, Status: by.Status, Taken: *cloneTaken(taken)}
	}
	out, err := c.fireBack(ctx, by, generic.Event{Subject: status.Choice, Facts: facts, Numbers: maps.Clone(at.Event.Numbers)}, at.Parts)
	c.taking = nil
	if err != nil {
		return nil, err
	}
	if yes {
		_, _, pool := status.SplitCost(offer.Costs)
		more, err := c.payPool(ctx, chooser, pool, at.Parts)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// cloneTaken is a copy of t whose cost is its own.
func cloneTaken(t *TakenOffer) *TakenOffer {
	out := *t
	out.Spent = cloneCost(t.Spent)
	return &out
}

// continuedTaking is the taking the act being carried now continues, when
// it was told in an earlier call ([StatusAct.Continues]): the taking of
// the innermost hearing that carries one, if that hearing was read back
// from a pause. Nil when the taking is this call's, or there is none.
func (c *courier) continuedTaking() *ContinuedTaking {
	for i := len(c.frames) - 1; i >= 0; i-- {
		f := c.frames[i]
		if f.Taking == nil {
			continue
		}
		if !f.thawed {
			return nil
		}
		out := *f.Taking
		out.Taken = *cloneTaken(&f.Taking.Taken)
		return &out
	}
	return nil
}

// cloneCost is a deep copy of cost; nil for none.
func cloneCost(cost generic.Cost) generic.Cost {
	if len(cost) == 0 {
		return nil
	}
	out := make(generic.Cost, len(cost))
	for name, amounts := range cost {
		out[name] = maps.Clone(amounts)
	}
	return out
}

// payPool pays pool from what payer holds ([status.Held.Pay]). A status the
// payment empties ends Emptied: what it does as it ends is carried, and it
// is recorded and its link told.
//
// Errors: a cost the held statuses cannot pay; whatever carrying returns.
func (c *courier) payPool(ctx context.Context, payer string, pool generic.Cost, parts map[string][]string) ([]sourced, error) {
	if len(pool) == 0 {
		return nil, nil
	}
	before := c.heldBy(payer)
	_, after, gone, err := before.Pay(pool)
	if err != nil {
		return nil, fmt.Errorf("%s pays %v: %w", payer, pool, err)
	}
	var spoke []spoken
	for _, g := range gone {
		for _, h := range before {
			if h.Name == g.Status && h.Link == g.Link {
				last, _, _ := status.Held{h}.Leave(func(status.Status) bool { return true }, generic.Emptied)
				spoke = append(spoke, spoken{status: h, dos: last, why: generic.Emptied})
				break
			}
		}
	}
	ends := generic.Event{Subject: generic.Ends, Facts: generic.Facts{generic.Reason: generic.Emptied}, Numbers: statusHolderNumbers(c.cast, payer)}
	_, steps, err := c.fillSpoken(payer, ends, spoke)
	if err != nil {
		return nil, err
	}
	c.held[payer] = after
	c.recordGone(payer, before, gone)
	if err := c.linkEnded(ctx, payer, gone, parts); err != nil {
		return nil, err
	}
	return c.run(ctx, &courierFrame{Event: courierEvent{Holder: payer, Event: ends, Parts: parts}, Remaining: steps})
}

// freeze writes the courier down at the pause p: its step count, its stack
// of hearings and the offer.
//
// Errors: a do the status package cannot write.
func (c *courier) freeze(p *courierPaused) (*frozenCourier, error) {
	dos := make([]status.Do, 0, len(p.offers))
	for _, o := range p.offers {
		dos = append(dos, o)
	}
	offer, err := status.EncodeDos(dos)
	if err != nil {
		return nil, fmt.Errorf("%w: freeze the offer: %w", ErrBadFrozen, err)
	}
	out := &frozenCourier{Steps: c.steps, Offer: offer, By: p.by, Chooser: p.chooser, Description: p.ask.Offer.Description}
	for _, f := range c.frames {
		remaining, err := encodeSourced(f.Remaining)
		if err != nil {
			return nil, err
		}
		joined, err := encodeSourced(f.Joined)
		if err != nil {
			return nil, err
		}
		frozen := frozenFrame{Event: f.Event, Remaining: remaining, Joined: joined, Taking: f.Taking}
		if f.Save != nil {
			if frozen.Save, err = freezeSave(f.Save); err != nil {
				return nil, err
			}
		}
		if f.Damage != nil {
			if frozen.Damage, err = freezeBlow(f.Damage); err != nil {
				return nil, err
			}
		}
		out.Frames = append(out.Frames, frozen)
	}
	return out, nil
}

// resume takes the courier up again from f with the chooser's answer a. The
// yes's turn cost was charged by the door at the resume ([Pause.Cost]).
// When the offering status is no longer held the answer is no and nothing
// is asked of it; otherwise the answer is fired back at it ([courier.answer])
// and joins the innermost hearing. Then each frozen hearing carries the
// steps it had left, innermost first, and hands what it gathered to the one
// outside it. It returns what the outermost hearing gathered, for the door
// to join into its pending test or blow.
//
// Errors: a frozen courier this build cannot read ([ErrBadFrozen]);
// whatever carrying returns, a new pause included.
func (c *courier) resume(ctx context.Context, f *frozenCourier, a Answer) ([]sourced, error) {
	if err := f.checkChooser(); err != nil {
		return nil, err
	}
	dos, err := status.DecodeDos(f.Offer)
	if err != nil || len(dos) == 0 {
		return nil, fmt.Errorf("%w: the frozen offer: %v", ErrBadFrozen, err)
	}
	offers := make([]status.Offer, 0, len(dos))
	for _, d := range dos {
		o, ok := d.(status.Offer)
		if !ok {
			return nil, fmt.Errorf("%w: the frozen offer is %s", ErrBadFrozen, status.SayDo(d))
		}
		offers = append(offers, o)
	}
	chosen, err := chosenOffer(offers, a)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadFrozen, err)
	}
	c.steps = f.Steps
	c.frames = c.frames[:0]
	for _, ff := range f.Frames {
		remaining, err := decodeSourced(ff.Remaining)
		if err != nil {
			return nil, err
		}
		joined, err := decodeSourced(ff.Joined)
		if err != nil {
			return nil, err
		}
		frame := &courierFrame{Event: ff.Event, Remaining: remaining, Joined: joined, Taking: ff.Taking, thawed: true, goneSet: true}
		if ff.Save != nil {
			if frame.Save, err = thawSave(ff.Save); err != nil {
				return nil, err
			}
		}
		if ff.Damage != nil {
			if ff.Save != nil {
				return nil, fmt.Errorf("%w: a frozen hearing carrying a save and a blow", ErrBadFrozen)
			}
			if frame.Damage, err = thawBlow(ff.Damage); err != nil {
				return nil, err
			}
		}
		c.frames = append(c.frames, frame)
	}
	// A status's save frozen at its rolled hearing is watched again while
	// that hearing is carried on ([courier.pastTheDC]), innermost last; each
	// watch ends as its frame is reached.
	watches := map[*courierFrame]func(){}
	for _, f := range c.frames {
		if f.Save != nil && f.Save.Open != nil && f.Save.Open.Stage == stageRolled {
			watches[f] = c.watchRolled(f.Save.Open, f.Save.Open.Base)
		}
	}
	defer func() {
		for i := len(c.frames) - 1; i >= 0; i-- {
			if stop, ok := watches[c.frames[i]]; ok {
				stop()
			}
		}
	}()
	top := c.top()
	if c.holds(f.By) {
		more, err := c.answerOffers(ctx, f.By, offers, chosen, f.Chooser, a.Taken(), top.Event)
		if err != nil {
			return nil, err
		}
		top.Joined = append(top.Joined, more...)
	}
	for {
		frame := c.top()
		if err := c.drain(ctx, frame); err != nil {
			return nil, err
		}
		c.frames = c.frames[:len(c.frames)-1]
		outer := c.top()
		if outer == nil {
			return frame.Joined, nil
		}
		if stop, ok := watches[outer]; ok {
			stop()
			delete(watches, outer)
		}
		if outer.Save != nil {
			if err := c.resumeSave(ctx, outer, frame.Joined); err != nil {
				return nil, err
			}
			continue
		}
		if outer.Damage != nil {
			if err := c.resumeStatusBlow(ctx, outer, frame.Joined); err != nil {
				return nil, err
			}
			continue
		}
		outer.Joined = append(outer.Joined, frame.Joined...)
	}
}

// lands says whether the answer a to the frozen courier f will be heard:
// a yes lands only while its holder still holds the status that offered
// it ([courier.holds]); [courier.resume] hears no other. A door charges a
// yes's price only when it lands, so a reaction is never spent on an offer
// whose status ended while the pause waited.
func (c *courier) lands(f *frozenCourier, a Answer) bool {
	return a.Taken() && f != nil && c.holds(f.By)
}

// payIfLands charges cost at the door ([payAtTheDoor]) when the answer a
// to the frozen courier f lands ([courier.lands]), and charges nothing
// when it does not: every door that resumes a frozen offer pays through
// it.
//
// Errors: [payAtTheDoor]'s.
func payIfLands(ctx context.Context, cost *Cost, f *frozenCourier, a Answer, cast *Participants) error {
	if !cast.courier.lands(f, a) {
		return nil
	}
	return payAtTheDoor(ctx, cost, cast)
}

// holds says whether src's holder still holds src.
func (c *courier) holds(src heldSource) bool {
	for _, st := range c.heldBy(src.Holder) {
		if st.Name == src.Status && st.Link == src.Link {
			return true
		}
	}
	return false
}

// encodeSourced is each of dos as data.
func encodeSourced(dos []sourced) ([]sourcedData, error) {
	out := make([]sourcedData, 0, len(dos))
	for _, d := range dos {
		raw, err := status.EncodeDos([]status.Do{d.Do})
		if err != nil {
			return nil, fmt.Errorf("%w: freeze %s's %s: %w", ErrBadFrozen, d.Holder, d.Status, err)
		}
		one := sourcedData{Source: d.source(), Do: raw}
		if !d.From.IsZero() {
			one.From = d.From.String()
		}
		out = append(out, one)
	}
	return out, nil
}

// decodeSourced is what [encodeSourced] wrote, read back.
func decodeSourced(data []sourcedData) ([]sourced, error) {
	out := make([]sourced, 0, len(data))
	for _, d := range data {
		dos, err := status.DecodeDos(d.Do)
		if err != nil || len(dos) != 1 {
			return nil, fmt.Errorf("%w: thaw %s's %s: %v", ErrBadFrozen, d.Source.Holder, d.Source.Status, err)
		}
		one := sourced{Holder: d.Source.Holder, Status: d.Source.Status, Link: d.Source.Link, Do: dos[0]}
		if d.From != "" {
			from, err := status.ParseOrigin(d.From)
			if err != nil {
				return nil, fmt.Errorf("%w: thaw %s's %s: its origin %q: %w", ErrBadFrozen, d.Source.Holder, d.Source.Status, d.From, err)
			}
			one.From = from
		}
		out = append(out, one)
	}
	return out, nil
}

// checkChooser refuses a frozen courier whose chooser is not who its offer
// is put to: the offering status's holder, for an offer to its holder; one
// of the paused hearing's part, for an offer to a part; the member named,
// for an offer to one. An offer to everyone is checked when it is answered.
// Read before anything is loaded or charged.
//
// Errors: [ErrBadFrozen] for an offer that cannot be read;
// [ErrNotOffered] for a chooser the offer was not put to.
func (f *frozenCourier) checkChooser() error {
	if f == nil || len(f.Frames) == 0 {
		return fmt.Errorf("%w: a frozen courier with no hearing", ErrBadFrozen)
	}
	dos, err := status.DecodeDos(f.Offer)
	if err != nil || len(dos) == 0 {
		return fmt.Errorf("%w: the frozen offer: %v", ErrBadFrozen, err)
	}
	o, ok := dos[0].(status.Offer)
	if !ok {
		return fmt.Errorf("%w: the frozen offer is %s", ErrBadFrozen, status.SayDo(dos[0]))
	}
	var whom []string
	switch to := o.To; to {
	case "", "holder":
		whom = []string{f.By.Holder}
	case "everyone":
		return nil
	default:
		if parts, ok := f.Frames[len(f.Frames)-1].Event.Parts[to]; ok {
			whom = parts
		} else {
			whom = []string{to}
		}
	}
	if !slices.Contains(whom, f.Chooser) {
		return fmt.Errorf("%w: %s's %s was put to %v, not %q", ErrNotOffered, f.By.Holder, f.By.Status, whom, f.Chooser)
	}
	return nil
}

// RefusedStep is a held status's step its holder's sheet refused
// ([Output.Refused]): who holds the status, the status and its link, the
// step as the status package says it ([status.SayDo]), and the sheet's
// refusal in its own words. A status that rode a hit or a failed save and
// was not given because its receiver cannot hold it
// ([courier.riderNotHeld]) is told the same way: its Holder is the
// receiver whose sheet refused it, with no Step, and Why begins "cannot be
// held: ". A refusal is told once, on the output of the
// call that made it: a paused output carries the refusals made before its
// pause, and the resume does not repeat them.
type RefusedStep struct {
	// Holder is who holds the status whose step was refused; for a rider
	// not given, who would have held it.
	Holder string
	// Status is the status's name.
	Status string
	// Name is what a player is shown for the held copy whose step was
	// refused: THIS copy's title ([copyTitle]), as an ending names its
	// status ([encounter.ActivationResult.Name]) and a giving its own
	// ([ActivationEffect.Name], [ImposedEffect.Description]). It is taken
	// from the copy as the refusal is made, never looked up again by id.
	Name string
	// Link is the held copy's link; empty for a status held under none.
	Link string
	// Step is the refused step in words ([status.SayDo]).
	Step string
	// Why is the sheet's refusal, in its words, and only words: it is for
	// a reader to show, not to branch on. No reader tells one refusal from
	// another today ("no attack spends it", "no turn to hold it", "no sheet
	// in this call"); the first that must gets a typed reason beside Why,
	// owned by the sheet that refuses.
	Why string
}

// Words is the refusal as a player reads it: "<Name> <Step>: <Why>"
// ("Shillelagh may use wis, damage die 1d8, magical: weapon_slot is
// missing"), or "<Name>: <Why>" when there is no step to say. A host shows
// these words and builds none of its own.
func (r RefusedStep) Words() string {
	if r.Step == "" {
		return r.Name + ": " + r.Why
	}
	return r.Name + " " + r.Step + ": " + r.Why
}

// RefusalKind is which of the refusals that cost a swing refused it, as
// plain data a host branches on without parsing words: what the strike's
// typed error knew ([status.ErrUseConflict], [status.ErrNoNumber],
// [ErrStatusCannotAnswer]) kept on the row. One row is refused by one
// error, so the kind is the row's, never a step's. Empty for a row not
// refused.
type RefusalKind string

const (
	// RefusedConflict is statuses that disagree over the swing, two
	// competing or one copy disagreeing with itself ([status.ErrUseConflict]):
	// the choice is the player's to make.
	RefusedConflict RefusalKind = "conflict"
	// RefusedNoNumber is a status reading a number its holder does not
	// have ([status.ErrNoNumber]): the status cannot be used by this
	// creature.
	RefusedNoNumber RefusalKind = "no_number"
	// RefusedCannotAnswer is a status whose answer depends on a fact the
	// attack does not carry ([ErrStatusCannotAnswer]): Shillelagh, bound
	// to a hand, asked about a strike made from no hand.
	RefusedCannotAnswer RefusalKind = "cannot_answer"
)

// RefusalKinds is every [RefusalKind], in the order declared: the closed
// set a host's own list of refusals is pinned against. Each call returns a
// new slice.
func RefusalKinds() []RefusalKind {
	return []RefusalKind{RefusedConflict, RefusedNoNumber, RefusedCannotAnswer}
}

// RefusalWords is a refused row as a player reads it: each step's
// [RefusedStep.Words], and steps that share a why said with it once
// ("Martial Arts may use dex, … and Shillelagh may use wis, …: Martial
// Arts and Shillelagh both change how this weapon attacks; …"), for a
// conflict's sentence is each competing copy's why. Groups are joined by
// "; ". Empty for no steps. A host shows these words and builds none.
func RefusalWords(steps []RefusedStep) string {
	var groups []string
	for i := 0; i < len(steps); {
		j := i + 1
		for j < len(steps) && steps[j].Why == steps[i].Why {
			j++
		}
		said := make([]string, 0, j-i)
		for _, step := range steps[i:j] {
			said = append(said, strings.TrimSuffix(step.Words(), ": "+step.Why))
		}
		groups = append(groups, strings.Join(said, " and ")+": "+steps[i].Why)
		i = j
	}
	return strings.Join(groups, "; ")
}

// stepsRefusal is an error that carries how a player reads it: a refused
// row's kind, copies, steps and whys ([refusalOf]).
type stepsRefusal interface {
	error
	refusalKind() RefusalKind
	refusedSteps() []RefusedStep
}

// refusalOf is err as a host reads it, when err is one of the refusals
// that cost a swing and not the caller: two statuses competing over it
// ([useRefused]), a status reading a number its holder does not have
// ([unreadableStatus]), or a status that cannot answer the attack
// ([cannotAnswer]); its kind and its steps. ok is false for any other
// error.
func refusalOf(err error) (kind RefusalKind, steps []RefusedStep, ok bool) {
	var r stepsRefusal
	if !errors.As(err, &r) {
		return "", nil, false
	}
	return r.refusalKind(), slices.Clone(r.refusedSteps()), true
}

// refusedSteps is every step a sheet refused in this call; a nil courier
// refused none.
func (c *courier) refusedSteps() []RefusedStep {
	if c == nil {
		return nil
	}
	return c.refused
}
