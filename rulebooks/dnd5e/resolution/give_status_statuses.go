// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// give_status_statuses.go is [GiveStatus] on the statuses path (courier
// plan R9, round 2). A site's status is already in the call's Game
// ([status.CompileStatus] put it there, with its keeper's record
// <id>-kept when it is kept_by giver), so the giving names it by
// [GiveStatusInput.StatusID] and nothing else: Library, HoldsNothing,
// WhenGiven and a non-zero Again are the legacy path's words for what the
// Game's status already says, and each is refused by name rather than
// silently dropped.
//
// Each receiver, in request order, is given the status by the courier
// from [GiveStatusInput.SourceID] under [GiveStatusInput.ApplicationID]
// (the giving's one link): it hears given first, then takes it, and what
// it does on taken (a heal, words for the caller) is its own. A receiver
// already holding the status under that link is answered AlreadyHeld, and
// given it again, StartedOver, when the status's again is replace.
//
// A status kept by its giver follows [status.KeptSuffix]'s contract: each
// receiver's status is given With {"link": <the link>}, then, once, when a
// receiver took it and still holds a status under the link, the keeper's
// record (<id>-kept) to the giver under the same link. The record ends
// itself when the last status sharing its link has left, which is how a
// departing receiver releases it ([releaseStatuses]).

// perCallShape marks the giving as running on the call's path
// ([callShape]).
func (m *giveStatusMachine) perCallShape() {}

// statusStart is Start on the statuses path, and the legacy path's refusal
// of a giving with no library: the preflight, then one step that gives.
//
// Errors: [ErrBadStatusLibrary] for no library on the legacy path;
// [ErrBadAction] for a legacy word on this path, more than one receiver
// of a status not kept by its giver, or a giving the Game refuses;
// [ErrUnknownStatus] for an id the Game does not have; [ErrBadParticipant]
// for a receiver not in the run; [ErrNoStatusKeeperSheet] (with
// [ErrBadAction]) for a kept status whose giver has no sheet.
func (m *giveStatusMachine) statusStart(cast *Participants) (Step, error) {
	in := m.in
	if callShape(cast) != shapeStatuses {
		return nil, fmt.Errorf("%w: status %q names no library to give it from", ErrBadStatusLibrary, in.refusalName())
	}
	refuse := func(word string) error {
		return fmt.Errorf("%w: status %q: %s is the legacy path's; on the statuses path a site's statuses come from the Game",
			ErrBadAction, in.refusalName(), word)
	}
	switch {
	case len(in.Library) > 0:
		return nil, refuse("Library")
	case in.HoldsNothing:
		return nil, refuse("HoldsNothing")
	case len(in.WhenGiven) > 0:
		return nil, refuse("WhenGiven")
	case in.Again != "":
		return nil, refuse("Again")
	case strings.TrimSpace(in.StatusID) == "":
		return nil, fmt.Errorf("%w: a giving names no status", ErrBadAction)
	}
	game := cast.courier.game
	keeperID := in.StatusID + status.KeptSuffix
	kept := game.Has(keeperID)
	m.linked = kept || m.readsLink(game)
	given, err := game.Give(&status.GiveInput{ID: in.StatusID, With: m.statusWith(m.linked)})
	if err != nil {
		if !game.Has(in.StatusID) {
			return nil, fmt.Errorf("%w: %q", ErrUnknownStatus, in.StatusID)
		}
		return nil, fmt.Errorf("%w: %w", ErrBadAction, err)
	}
	receivers := in.Members
	if len(receivers) == 0 {
		receivers = []string{in.Member}
	}
	if len(receivers) > 1 && !kept {
		return nil, fmt.Errorf("%w: status %q is given to %d members, and only a status kept by its giver is given to several",
			ErrBadAction, in.StatusID, len(receivers))
	}
	for _, r := range receivers {
		if err := admitStatusReceiver(cast, r); err != nil {
			return nil, err
		}
	}
	startsOver := given.Status.Again == generic.Replace
	if kept && !startsOver && m.statusStands(cast.courier) {
		return Done{Outcome: m.standingAnswer(cast.courier, receivers)}, nil
	}
	if heals(given.Status) {
		for _, r := range receivers {
			if m.statusHeld(cast.courier, r) && !startsOver {
				continue
			}
			if _, err := healable(cast, r); err != nil {
				return nil, fmt.Errorf("give status %q to %q: %w", in.StatusID, r, err)
			}
		}
	}
	if kept {
		if _, err := game.Give(&status.GiveInput{ID: keeperID, With: m.statusWith(true)}); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrBadAction, err)
		}
		if admitStatusReceiver(cast, in.SourceID) != nil {
			return nil, fmt.Errorf("%w: status %q is kept by %q, who has no sheet here: %w",
				ErrBadAction, in.StatusID, in.SourceID, ErrNoStatusKeeperSheet)
		}
	}
	return Gather{name: "give " + in.StatusID, run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		return m.statusGive(ctx, cast, receivers, kept)
	}}, nil
}

// readsLink is whether the status given leaves a hole for the giving's
// link: one kept by concentration (its concentrating is given under the
// link) or one at a time, which a site writes on a status its holder
// keeps up. The game refuses a key the status has no use for, so a giving
// with the link that the game takes is one that reads it. A giving with no
// link has none to fill, and the status's own refusal names the hole.
func (m *giveStatusMachine) readsLink(game *status.Game) bool {
	if m.in.ApplicationID == "" {
		return false
	}
	_, err := game.Give(&status.GiveInput{ID: m.in.StatusID, With: m.statusWith(true)})
	return err == nil
}

// statusWith is what each giving fills: the giver, and the link when the
// status reads it: one kept by its giver (its record and its receivers'
// statuses leave a hole for it) or one that keeps itself up.
func (m *giveStatusMachine) statusWith(linked bool) map[string]any {
	with := map[string]any{status.GiverHole: m.in.SourceID}
	if linked {
		with[status.LinkHole] = m.in.ApplicationID
	}
	return with
}

// statusGive gives the status to each receiver in order, then the
// keeper's record, and answers each receiver.
//
// Errors: whatever the courier's giving returns.
func (m *giveStatusMachine) statusGive(ctx context.Context, cast *Participants, receivers []string, kept bool) (Step, error) {
	c := cast.courier
	in := m.in
	mark := len(c.given)
	from := sourced{Holder: in.SourceID, Status: in.Source.ID}
	var out GiveStatusOutcome
	landed := false
	for _, r := range receivers {
		answer := GiveStatusReceiverOutcome{Member: r}
		if m.statusHeld(c, r) {
			answer.AlreadyHeld = true
			given, err := c.game.Give(&status.GiveInput{ID: in.StatusID, With: m.statusWith(m.linked)})
			if err != nil {
				return nil, err
			}
			if given.Status.Again != generic.Replace {
				out.Receivers = append(out.Receivers, answer)
				continue
			}
			answer.StartedOver = true
		}
		before, gone := len(c.acts), len(c.gone)
		at := courierEvent{Holder: in.SourceID, Event: generic.Event{Subject: generic.Taken},
			Parts: map[string][]string{"giver": {in.SourceID}, "receiver": {r}}}
		if _, err := c.give(ctx, from, status.Apply{Status: in.StatusID, To: r, With: m.statusWith(m.linked), Link: in.ApplicationID}, at); err != nil {
			return nil, err
		}
		if answer.StartedOver {
			m.renew(c, r, gone)
		}
		answer.WhenGiven = statusWhenGiven(c.acts[before:], r, in.StatusID)
		if m.statusHeld(c, r) {
			landed = true
			answer.Address = dnd5eEvents.ConditionAddress{MemberID: r, ConditionRef: status.RefOf(in.StatusID).String(), SourceID: in.ApplicationID}
		}
		out.Receivers = append(out.Receivers, answer)
	}
	if kept && landed {
		// One record per link: a giving whose status starts over remakes
		// the record its keeper keeps ([giveStatusMachine.remakeRecord]),
		// whichever receivers held it before, as the legacy path judged
		// the giving and not the requested set; one that does not, and
		// finds it kept, is not kept twice.
		again, err := c.game.Give(&status.GiveInput{ID: in.StatusID, With: m.statusWith(m.linked)})
		if err != nil {
			return nil, err
		}
		remade := again.Status.Again == generic.Replace && m.remakeRecord(c)
		if remade || !m.statusStands(c) {
			at := courierEvent{Holder: in.SourceID, Event: generic.Event{Subject: generic.Taken},
				Parts: map[string][]string{"giver": {in.SourceID}}}
			apply := status.Apply{Status: in.StatusID + status.KeptSuffix, To: in.SourceID, With: m.statusWith(true), Link: in.ApplicationID}
			if _, err := c.give(ctx, from, apply, at); err != nil {
				return nil, err
			}
		}
		if remade {
			if err := m.dropOutside(ctx, c, receivers); err != nil {
				return nil, err
			}
		}
	}
	out.Effects = appliedStatuses(c, mark)
	if len(receivers) == 1 {
		answer := out.Receivers[0]
		out.AlreadyHeld, out.StartedOver, out.WhenGiven = answer.AlreadyHeld, answer.StartedOver, answer.WhenGiven
	}
	return Done{Outcome: out}, nil
}

// remakeRecord takes the keeper's standing record of the giving off its
// keeper without ending it, so the giving that starts over gives it anew
// and it starts over too: what it counts is counted again from its
// taking ([status.Count] on Taken), as the legacy path's restart remade
// its coordinator. Nothing under the link ends, and nothing is told: the
// giving is remade, not lost. It reports whether a record stood.
func (m *giveStatusMachine) remakeRecord(c *courier) bool {
	keeper, id := m.in.SourceID, m.in.StatusID+status.KeptSuffix
	held := c.heldBy(keeper)
	at := slices.IndexFunc(held, func(st status.Status) bool { return st.Name == id && st.Link == m.in.ApplicationID })
	if at < 0 {
		return false
	}
	c.held[keeper] = slices.Delete(slices.Clone(held), at, at+1)
	return true
}

// dropOutside ends the giving's status on every holder of it under the
// giving's link that receivers does not name: a giving that starts over
// is given to exactly its new set. Each is ended with the legacy path's
// word for a benefit the remade giving did not remake ([statusRestarted]),
// and told once ([Output.Ended]). Holders are taken in id order.
//
// Errors: whatever ending returns ([courier.leave]).
func (m *giveStatusMachine) dropOutside(ctx context.Context, c *courier, receivers []string) error {
	holders := slices.Sorted(maps.Keys(c.held))
	for _, holder := range holders {
		if slices.Contains(receivers, holder) {
			continue
		}
		mine := func(st status.Status) bool { return st.Name == m.in.StatusID && st.Link == m.in.ApplicationID }
		if !slices.ContainsFunc(c.heldBy(holder), mine) {
			continue
		}
		if err := c.leave(ctx, holder, mine, generic.Value(statusRestarted)); err != nil {
			return err
		}
	}
	return nil
}

// renew marks what the giving's start-over replaced on receiver, among the
// endings from mark on, as renewed: the giving's own status, ended
// [generic.Replaced] and held again in its place. The giving tells it
// started over ([GiveStatusOutcome.StartedOver]), and the legacy path's
// restart is no ending to report either ([GiveStatusOutcome] renewed).
func (m *giveStatusMachine) renew(c *courier, receiver string, mark int) {
	for i := mark; i < len(c.gone); i++ {
		g := &c.gone[i]
		if g.Holder == receiver && g.Gone.Status == m.in.StatusID && g.Gone.Why == generic.Replaced {
			g.Renewed = true
		}
	}
}

// statusStands is whether the giver keeps the giving already: it holds
// the keeper's record (<id>-kept) under the giving's link.
func (m *giveStatusMachine) statusStands(c *courier) bool {
	for _, st := range c.heldBy(m.in.SourceID) {
		if st.Name == m.in.StatusID+status.KeptSuffix && st.Link == m.in.ApplicationID {
			return true
		}
	}
	return false
}

// standingAnswer is a giving its keeper already keeps, whose again is not
// to start over, answered as the legacy path answers it: nothing is given
// to anyone; a receiver who holds the status already holds it, and one who
// does not is told the standing giving is not given again.
func (m *giveStatusMachine) standingAnswer(c *courier, receivers []string) GiveStatusOutcome {
	var out GiveStatusOutcome
	for _, r := range receivers {
		held := m.statusHeld(c, r)
		out.Receivers = append(out.Receivers, GiveStatusReceiverOutcome{Member: r, AlreadyHeld: held, NotGivenGivingStands: !held})
	}
	if len(receivers) == 1 {
		out.AlreadyHeld = out.Receivers[0].AlreadyHeld
	}
	return out
}

// heals is whether st heals its receiver as it is taken.
func heals(st status.Status) bool {
	for _, e := range st.Effects {
		if !slices.Contains(e.On, generic.Taken) {
			continue
		}
		for _, do := range e.Do {
			if _, ok := do.(status.Heal); ok {
				return true
			}
		}
	}
	return false
}

// statusHeld is whether member holds the giving's status under its link.
func (m *giveStatusMachine) statusHeld(c *courier, member string) bool {
	for _, st := range c.heldBy(member) {
		if st.Name == m.in.StatusID && st.Link == m.in.ApplicationID {
			return true
		}
	}
	return false
}

// statusWhenGiven is what id did on taken for member among acts, as a
// giving reports its own acts.
func statusWhenGiven(acts []StatusAct, member, id string) []WhenGivenDone {
	var out []WhenGivenDone
	for _, act := range acts {
		if act.Holder == member && act.Status == id && act.Move == nil {
			out = append(out, act.Done)
		}
	}
	return out
}
