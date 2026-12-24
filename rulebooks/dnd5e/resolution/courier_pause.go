// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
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
// ask as it is.
func askAt(ask Ask, t *pendingTest) Ask {
	if t == nil || t.Die == nil {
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
// still to carry, and the answers it has gathered so far.
type courierFrame struct {
	Event     courierEvent
	Remaining []sourced
	Joined    []sourced
}

// sourcedData is a sourced do as data: its status and the do as the status
// package writes it ([status.EncodeDos] of the one do).
type sourcedData struct {
	Source heldSource      `json:"source"`
	Do     json.RawMessage `json:"do"`
}

// frozenFrame is a [courierFrame] as data.
type frozenFrame struct {
	Event     courierEvent  `json:"event"`
	Remaining []sourcedData `json:"remaining,omitempty"`
	Joined    []sourcedData `json:"joined,omitempty"`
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
}

// courierPaused is the courier stopping the call for an offer its chooser
// must answer from outside. It is returned as an error through every
// hearing in progress; the door that raised the outermost one freezes it.
type courierPaused struct {
	offer   status.Offer
	by      heldSource
	chooser string
	ask     Ask
	cost    *Cost
}

// Error says who is asked what.
func (p *courierPaused) Error() string {
	return fmt.Sprintf("resolution: %s's %s offers %s to %s", p.by.Holder, p.by.Status, p.offer.For, p.chooser)
}

// offerStep puts the offer s made to each it names. One whose cost cannot be
// paid is not asked, and nothing fires (law 10). A door's chooser answers at
// once if it will, and the yes is paid there and then; otherwise the call
// pauses ([courierPaused]), which a hearing that cannot pause refuses.
//
// Errors: [ErrStepLimit]; [ErrStepNotHere] inside a hearing that cannot
// pause; *courierPaused.
func (c *courier) offerStep(ctx context.Context, s sourced, offer status.Offer, at courierEvent) ([]sourced, error) {
	if err := c.spend(s, at); err != nil {
		return nil, err
	}
	whom, err := c.resolveTo(s, offer.To, at.Parts)
	if err != nil {
		return nil, err
	}
	var out []sourced
	for _, chooser := range whom {
		turn, pool := status.SplitCost(offer.Costs)
		cost := turnCost(chooser, turn)
		payable, err := c.canPay(chooser, cost, pool)
		if err != nil {
			return nil, err
		}
		if !payable {
			continue
		}
		ask := c.askOf(s.source(), chooser, at.Event)
		if c.chooser != nil {
			if answer, ok := c.chooser.Choose(ctx, ask); ok {
				if answer.Taken() && cost != nil {
					if err := payAtTheDoor(ctx, cost, c.cast); err != nil {
						return nil, err
					}
				}
				more, err := c.answer(ctx, s.source(), offer, chooser, answer.Taken(), at)
				if err != nil {
					return nil, err
				}
				out = append(out, more...)
				continue
			}
		}
		if c.sealed > 0 {
			return nil, fmt.Errorf("%w: %s's %s offers %s to %s inside a hearing that cannot pause",
				ErrStepNotHere, s.Holder, s.Status, offer.For, chooser)
		}
		return nil, &courierPaused{offer: offer, by: s.source(), chooser: chooser, ask: ask, cost: cost}
	}
	return out, nil
}

// turnCost is the turn part of an offer's cost as the sheet's economy
// prices it, for chooser to pay; nil when it costs nothing of the turn.
func turnCost(chooser string, turn map[string]int) *Cost {
	if len(turn) == 0 {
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

// canPay says whether chooser can pay an offer: the turn part from its
// sheet's economy, without spending it, and the rest from its held
// statuses, without paying it.
//
// Errors: a turn cost the economy cannot price ([ErrBadCost]).
func (c *courier) canPay(chooser string, cost *Cost, pool generic.Cost) (bool, error) {
	if len(pool) > 0 {
		if _, _, _, err := c.heldBy(chooser).Pay(pool); err != nil {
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
	if mon != nil {
		return combat.CanPay(mon, cost.Profile), nil
	}
	return combat.CanPay(ch, cost.Profile), nil
}

// askOf is the offer by made as a pause puts it to chooser: the offering
// status's ref, title and detail, whose it is, and the roll of the event it
// was made on.
func (c *courier) askOf(by heldSource, chooser string, e generic.Event) Ask {
	ask := Ask{Audience: chooser, Offer: Offer{
		Ref: *status.RefOf(by.Status), Name: c.titleOf(by), SourceID: by.Holder,
	}, Roll: e.Numbers[statusNumberRoll]}
	for _, st := range c.heldBy(by.Holder) {
		if st.Name == by.Status && st.Link == by.Link {
			ask.Offer.Description = st.Detail
			break
		}
	}
	return ask
}

// answer is chooser's answer to the offer by made at at: [status.Choice]
// is fired back at the offering status with at's facts and numbers, and on
// a yes the held part of the cost is then paid ([courier.payPool]). The
// choice is heard before the payment so a status that pays from its own
// pool, and is emptied by it, still hears the answer it was given. What
// both bring back is returned.
func (c *courier) answer(ctx context.Context, by heldSource, offer status.Offer, chooser string, yes bool,
	at courierEvent,
) ([]sourced, error) {
	facts := maps.Clone(at.Event.Facts)
	if facts == nil {
		facts = generic.Facts{}
	}
	facts[status.FacetFor] = offer.For
	facts[status.FacetChoice] = pick(yes, status.Yes, status.No)
	out, err := c.fireBack(ctx, by, generic.Event{Subject: status.Choice, Facts: facts, Numbers: maps.Clone(at.Event.Numbers)}, at.Parts)
	if err != nil {
		return nil, err
	}
	if yes {
		_, pool := status.SplitCost(offer.Costs)
		more, err := c.payPool(ctx, chooser, pool, at.Parts)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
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
	_, steps, err := fillSpoken(payer, ends, spoke)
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
	offer, err := status.EncodeDos([]status.Do{p.offer})
	if err != nil {
		return nil, fmt.Errorf("%w: freeze the offer: %w", ErrBadFrozen, err)
	}
	out := &frozenCourier{Steps: c.steps, Offer: offer, By: p.by, Chooser: p.chooser}
	for _, f := range c.frames {
		remaining, err := encodeSourced(f.Remaining)
		if err != nil {
			return nil, err
		}
		joined, err := encodeSourced(f.Joined)
		if err != nil {
			return nil, err
		}
		out.Frames = append(out.Frames, frozenFrame{Event: f.Event, Remaining: remaining, Joined: joined})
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
	if len(f.Frames) == 0 {
		return nil, fmt.Errorf("%w: a frozen courier with no hearing", ErrBadFrozen)
	}
	offers, err := status.DecodeDos(f.Offer)
	if err != nil || len(offers) != 1 {
		return nil, fmt.Errorf("%w: the frozen offer: %v", ErrBadFrozen, err)
	}
	offer, ok := offers[0].(status.Offer)
	if !ok {
		return nil, fmt.Errorf("%w: the frozen offer is %s", ErrBadFrozen, status.SayDo(offers[0]))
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
		c.frames = append(c.frames, &courierFrame{Event: ff.Event, Remaining: remaining, Joined: joined})
	}
	top := c.top()
	if c.holds(f.By) {
		more, err := c.answer(ctx, f.By, offer, f.Chooser, a.Taken(), top.Event)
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
		outer.Joined = append(outer.Joined, frame.Joined...)
	}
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
		out = append(out, sourcedData{Source: d.source(), Do: raw})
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
		out = append(out, sourced{Holder: d.Source.Holder, Status: d.Source.Status, Link: d.Source.Link, Do: dos[0]})
	}
	return out, nil
}
