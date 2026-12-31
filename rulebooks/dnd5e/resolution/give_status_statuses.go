// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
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
// given it again, StartedOver, when the status's again is replace. A
// receiver holding a status that deepens (exhaustion) under another link
// is given it, and the courier deepens the held copy: the answer is
// Deepened, the leaf's report, at the held copy's address
// ([GiveStatusReceiverOutcome.Deepened]).
//
// A status kept by its giver follows [status.KeptSuffix]'s contract: each
// receiver's status is given With {"link": <the link>}, then, once, when a
// receiver took it and still holds a status under the link, the keeper's
// record (<id>-kept) to the giver under the same link. The record ends
// itself when the last status sharing its link has left, which is how a
// departing receiver releases it ([releaseStatuses]).

// statusStart is Start on the statuses path, and the legacy path's refusal
// of a giving with no library: the preflight, then one step that gives.
//
// Errors: [ErrBadAction] for a legacy word on this path, more than one receiver
// of a status not kept by its giver, or a giving the Game refuses;
// [ErrUnknownStatus] for an id the Game does not have (for a world id gone
// from the world's list, with [status.ErrNotInGame] and its words; a world
// entry there that does not compile is [ErrBadAction] with the compiler's
// words); [ErrBadParticipant]
// for a receiver not in the run; [ErrNoStatusKeeperSheet] (with
// [ErrBadAction]) for a kept status whose giver has no sheet.
func (m *giveStatusMachine) statusStart(cast *Participants) (Step, error) {
	in := m.in
	refuse := func(word string) error {
		return fmt.Errorf("%w: status %q: %s is the legacy path's; on the statuses path an author's statuses come from the world's list in the Game",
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
	reads, err := m.readsLink(game)
	if err != nil {
		if !game.Has(in.StatusID) {
			return nil, fmt.Errorf("%w: %w", ErrUnknownStatus, err)
		}
		return nil, fmt.Errorf("%w: %w", ErrBadAction, err)
	}
	m.linked = kept || reads
	given, err := game.Give(&status.GiveInput{ID: in.StatusID, With: m.statusWith(m.linked)})
	if err != nil {
		if !game.Has(in.StatusID) {
			// not on the world's list: the root's words say so
			return nil, fmt.Errorf("%w: %w", ErrUnknownStatus, err)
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
		if err := admitGivingReceiver(cast, r, in.StatusID); err != nil {
			return nil, err
		}
	}
	refused, err := m.refusedReceivers(cast.courier, receivers)
	if err != nil {
		return nil, err
	}
	startsOver := given.Status.Again == generic.Replace
	if kept && !startsOver && m.kept().stands(cast.courier) {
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
		if _, err := game.Give(&status.GiveInput{ID: keeperID, With: m.keeperWith()}); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrBadAction, err)
		}
		if admitStatusReceiver(cast, in.SourceID) != nil {
			return nil, fmt.Errorf("%w: status %q is kept by %q, who has no sheet here: %w",
				ErrBadAction, in.StatusID, in.SourceID, ErrNoStatusKeeperSheet)
		}
	}
	return Gather{name: "give " + in.StatusID, run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		return m.statusGive(ctx, cast, receivers, kept, refused)
	}}, nil
}

// refusedReceivers is the receivers a second giving is refused to
// ([status.Game.RefusesGiving]: the status's again is "refused" and they
// hold it, whoever gave it), asked before anything is given. The leaf
// would give them nothing; the giving answers each AlreadyHeld and gives
// them nothing, so no answer reads as a fresh giving. A chosen giving
// ([GiveStatusInput.Chosen]) refused to every receiver is refused whole;
// one nobody chose is never refused.
//
// Errors: [SecondGivingRefusedError] in the reader's words when a chosen
// giving is refused to every receiver; [ErrBadAction] for a held status
// that does not save, or a status the game cannot read.
func (m *giveStatusMachine) refusedReceivers(c *courier, receivers []string) (map[string]bool, error) {
	refused := map[string]bool{}
	var words string
	for _, r := range receivers {
		said, refuses, err := c.refusesGiving(r, m.in.StatusID)
		if err != nil {
			return nil, err
		}
		if refuses {
			refused[r] = true
			if words == "" {
				words = said
			}
		}
	}
	if m.in.Chosen && len(refused) == len(receivers) {
		return nil, &SecondGivingRefusedError{Words: words}
	}
	return refused, nil
}

// refusesGiving is [status.Game.RefusesGiving] of a giving of id to
// holder, as the courier holds them: whether it is refused, and in what
// words. A door a player chose asks it before anything is paid.
//
// Errors: [ErrBadAction] for a held status that does not save, or a status
// the game cannot read.
func (c *courier) refusesGiving(holder, id string) (string, bool, error) {
	held, err := heldData(c.heldBy(holder))
	if err != nil {
		return "", false, fmt.Errorf("%w: %q: %w", ErrBadAction, holder, err)
	}
	said, refuses, err := c.game.RefusesGiving(held, id)
	if err != nil {
		return "", false, fmt.Errorf("%w: %w", ErrBadAction, err)
	}
	return said, refuses, nil
}

// readsLink is whether the status given leaves a hole for the giving's
// link, as the game reads its text ([status.Game.ReadsLink]): one at a
// time, which a site writes on a status its holder keeps up, or one whose
// steps name the link. A giving with no link has none to fill.
//
// Errors: the game's, for a status it does not have or cannot read.
func (m *giveStatusMachine) readsLink(game *status.Game) (bool, error) {
	if m.in.ApplicationID == "" {
		return false, nil
	}
	return game.ReadsLink(m.in.StatusID)
}

// kept is the giving as one its giver keeps ([keptRecord]): the giver
// keeps the record under the giving's link.
func (m *giveStatusMachine) kept() keptRecord {
	return keptRecord{keeper: m.in.SourceID, id: m.in.StatusID, link: m.in.ApplicationID}
}

// statusWith is what each giving of the status fills: the giver, the
// link when the status reads it (one kept by its giver, whose receivers'
// statuses leave a hole for it, or one that keeps itself up), and the
// giving's place when it names one ([GiveStatusInput.Place]).
func (m *giveStatusMachine) statusWith(linked bool) map[string]any {
	with := map[string]any{status.GiverHole: m.in.SourceID}
	if linked {
		with[status.LinkHole] = m.in.ApplicationID
	}
	if m.in.Place != "" {
		with[status.PlaceHole] = m.in.Place
	}
	return with
}

// keeperWith is what the keeper's record of a kept giving fills: the
// giver and the link. The place is its receivers' statuses', never the
// record's.
func (m *giveStatusMachine) keeperWith() map[string]any {
	return map[string]any{status.GiverHole: m.in.SourceID, status.LinkHole: m.in.ApplicationID}
}

// statusGive gives the status to each receiver in order, then the
// keeper's record, and answers each receiver. A receiver in refused (one
// who holds a status whose second giving is refused,
// [giveStatusMachine.refusedReceivers]) is answered AlreadyHeld and given
// nothing; a giving that lands on nobody keeps no record. A giving the
// courier recorded as deepening the receiver's held copy
// ([givenRecord.Deepened]) is answered with that report, at that copy's
// address, since this giving's application is held nowhere.
//
// Errors: whatever the courier's giving returns.
func (m *giveStatusMachine) statusGive(ctx context.Context, cast *Participants, receivers []string, kept bool, refused map[string]bool) (Step, error) {
	c := cast.courier
	in := m.in
	mark := len(c.given)
	from := sourced{Holder: in.SourceID, Status: in.StatusID, From: in.origin()}
	var out GiveStatusOutcome
	landed := false
	restore, remade := func() {}, false
	if kept {
		again, err := c.game.Give(&status.GiveInput{ID: in.StatusID, With: m.statusWith(m.linked)})
		if err != nil {
			return nil, err
		}
		if again.Status.Again == generic.Replace {
			restore, remade = m.kept().lift(c)
		}
	}
	for _, r := range receivers {
		answer := GiveStatusReceiverOutcome{Member: r}
		if refused[r] {
			answer.AlreadyHeld = true
			answer.Address = m.heldAddress(c, r)
			out.Receivers = append(out.Receivers, answer)
			continue
		}
		if m.statusHeld(c, r) {
			answer.AlreadyHeld = true
			given, err := c.game.Give(&status.GiveInput{ID: in.StatusID, With: m.statusWith(m.linked)})
			if err != nil {
				return nil, err
			}
			if given.Status.Again != generic.Replace {
				answer.Address = m.heldAddress(c, r)
				out.Receivers = append(out.Receivers, answer)
				continue
			}
			answer.StartedOver = true
		}
		before, given := len(c.acts), len(c.given)
		at := courierEvent{Holder: in.SourceID, Event: generic.Event{Subject: generic.Taken},
			Parts: map[string][]string{"giver": {in.SourceID}, "receiver": {r}}}
		if _, err := c.give(ctx, from, status.Apply{Status: in.StatusID, To: r, With: m.statusWith(m.linked), Link: in.ApplicationID}, at); err != nil {
			return nil, err
		}
		answer.WhenGiven = statusWhenGiven(c.acts[before:], r, in.StatusID)
		if report := deepenedFor(c.given[given:], r, in.StatusID); report != nil {
			landed = true
			answer.Deepened = report
			answer.Address = status.Address{Holder: r, Status: in.StatusID, Link: report.Link}
		} else if m.statusHeld(c, r) {
			landed = true
			answer.Address = status.Address{Holder: r, Status: in.StatusID, Link: in.ApplicationID}
		}
		out.Receivers = append(out.Receivers, answer)
	}
	switch {
	case kept && landed:
		if err := m.kept().keep(ctx, c, from, remade, receivers); err != nil {
			return nil, err
		}
	case kept:
		restore()
	}
	out.Effects = appliedStatuses(c, mark)
	if len(receivers) == 1 {
		answer := out.Receivers[0]
		out.AlreadyHeld, out.StartedOver, out.WhenGiven = answer.AlreadyHeld, answer.StartedOver, answer.WhenGiven
		out.Deepened = answer.Deepened
	}
	return Done{Outcome: out}, nil
}

// deepenedFor is the leaf's report of the giving of id to member among
// given that deepened the copy member already held ([givenRecord.Deepened]),
// or nil when none did: the courier's record, read, never worked out again.
func deepenedFor(given []givenRecord, member, id string) *generic.Deepened {
	for _, g := range given {
		if g.Holder == member && g.Status == id && g.Deepened != nil {
			return g.Deepened
		}
	}
	return nil
}

// standingAnswer is a giving its keeper already keeps, whose again is not
// to start over, answered as the legacy path answers it: nothing is given
// to anyone; a receiver who holds the status already holds it, and one who
// does not is told the standing giving is not given again.
func (m *giveStatusMachine) standingAnswer(c *courier, receivers []string) GiveStatusOutcome {
	var out GiveStatusOutcome
	for _, r := range receivers {
		held := m.statusHeld(c, r)
		answer := GiveStatusReceiverOutcome{Member: r, AlreadyHeld: held, NotGivenGivingStands: !held}
		if held {
			answer.Address = m.heldAddress(c, r)
		}
		out.Receivers = append(out.Receivers, answer)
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

// heldAddress is the record member holds of the giving's status, as a
// receiver's [GiveStatusReceiverOutcome.Address] names it: the status held
// under this giving's application when member holds that one, else the
// first held under another (the copy that refused this giving by name).
// It is zero when member holds none.
func (m *giveStatusMachine) heldAddress(c *courier, member string) status.Address {
	var other *status.Address
	for _, st := range c.heldBy(member) {
		if st.Name != m.in.StatusID {
			continue
		}
		address := status.Address{Holder: member, Status: st.Name, Link: st.Link}
		if st.Link == m.in.ApplicationID {
			return address
		}
		if other == nil {
			other = &address
		}
	}
	if other != nil {
		return *other
	}
	return status.Address{}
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
