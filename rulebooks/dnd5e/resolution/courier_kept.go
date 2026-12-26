// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// keptRecord is the record of one giving of a status its giver keeps ([status.KeptSuffix]):
// the keeper holds the record (<id>-kept) under the giving's link, and the
// record carries every ending of the giving (its rounds' lapse, a rest,
// the last receiver leaving), and concentration when the status asks for
// it. The receivers' status ends only when the record does. Every door
// that gives such a status keeps it this one way: a giving to receivers
// ([giveStatusMachine]) and any one-receiver door ([courier.giveOne]).
type keptRecord struct {
	keeper, id, link string
}

// keptRecordOf is the record kept for the giving of apply by keeper, when the game keeps
// apply's status by its giver (it has the record).
func (c *courier) keptRecordOf(keeper string, apply status.Apply) (keptRecord, bool) {
	if !c.game.Has(apply.Status + status.KeptSuffix) {
		return keptRecord{}, false
	}
	return keptRecord{keeper: keeper, id: apply.Status, link: apply.Link}, true
}

// with is what the record's giving fills: its keeper as giver, and the
// giving's link.
func (k keptRecord) with() map[string]any {
	return map[string]any{status.GiverHole: k.keeper, status.LinkHole: k.link}
}

// stands is whether the keeper keeps the giving already: it holds the
// record under the giving's link.
func (k keptRecord) stands(c *courier) bool {
	return slices.ContainsFunc(c.heldBy(k.keeper), func(st status.Status) bool {
		return st.Name == k.id+status.KeptSuffix && st.Link == k.link
	})
}

// keep gives the keeper the record once the status landed, as the
// legacy path judged the giving and not the requested set. One record per
// link: a giving whose status starts over has already lifted the record
// the keeper kept ([keptRecord.lift]) before anything was given (remade),
// so the record is given anew and the status is dropped from every holder
// outside receivers ([keptRecord.dropOutside]); one that does not, and
// finds it kept, is not kept twice.
//
// Errors: whatever the courier's giving or ending returns.
func (k keptRecord) keep(ctx context.Context, c *courier, from sourced, remade bool, receivers []string) error {
	if remade {
		if err := k.liftTaken(c); err != nil {
			return err
		}
	}
	if remade || !k.stands(c) {
		at := courierEvent{Holder: k.keeper, Event: generic.Event{Subject: generic.Taken},
			Parts: map[string][]string{"giver": {k.keeper}}}
		apply := status.Apply{Status: k.id + status.KeptSuffix, To: k.keeper, With: k.with(), Link: k.link}
		if _, err := c.give(ctx, from, apply, at); err != nil {
			return err
		}
	}
	if remade {
		return k.dropOutside(ctx, c, receivers)
	}
	return nil
}

// liftTaken takes off the keeper, without ending them, what the record
// gave its keeper under the giving's link as it was taken — the
// concentrating a status kept by concentrating is kept up with — so the
// remade record gives them anew and they start over with it. Given anew
// over the old, they would replace it, and a replaced concentrating lets
// go of everything under the link: the giving that starts over would
// break its own concentration and end what it just gave.
//
// Errors: a record the game cannot give.
func (k keptRecord) liftTaken(c *courier) error {
	record, err := c.game.Give(&status.GiveInput{ID: k.id + status.KeptSuffix, With: k.with()})
	if err != nil {
		return fmt.Errorf("%w: the record of %q: %w", ErrBadAction, k.id, err)
	}
	taken := map[string]bool{}
	for _, e := range record.Status.Effects {
		if !slices.Contains(e.On, generic.Taken) {
			continue
		}
		for _, apply := range status.Of[status.Apply](e.Do) {
			if apply.To == "holder" {
				taken[apply.Status] = true
			}
		}
	}
	c.held[k.keeper] = slices.DeleteFunc(slices.Clone(c.heldBy(k.keeper)), func(st status.Status) bool {
		return taken[st.Name] && st.Link == k.link
	})
	return nil
}

// lift takes the keeper's standing record of the giving off its keeper
// without ending it, before a giving that starts over gives anything: the
// giving gives the record anew ([keptRecord.keep]) and it starts over too
// — what it counts is counted again from its taking ([status.Count] on
// Taken), as the legacy path's restart remade its coordinator. Nothing
// under the link ends, and nothing is told: the giving is remade, not
// lost. Lifted first, the record is not there to hear the giving's own
// replacing of the status it keeps — on the keeper itself, a replaced
// status that empties the link would otherwise let the record go and take
// the new status with it. restore puts the record back where it stood,
// for a giving that then lands on nobody; ok reports whether one stood.
func (k keptRecord) lift(c *courier) (restore func(), ok bool) {
	held := c.heldBy(k.keeper)
	at := slices.IndexFunc(held, func(st status.Status) bool { return st.Name == k.id+status.KeptSuffix && st.Link == k.link })
	if at < 0 {
		return func() {}, false
	}
	record := held[at]
	c.held[k.keeper] = slices.Delete(slices.Clone(held), at, at+1)
	return func() {
		now := c.heldBy(k.keeper)
		c.held[k.keeper] = slices.Insert(slices.Clone(now), min(at, len(now)), record)
	}, true
}

// dropOutside ends the giving's status on every holder of it under the
// giving's link that receivers does not name: a giving that starts over
// is given to exactly its new set. Each is ended with the legacy path's
// word for a benefit the remade giving did not remake ([statusRestarted]),
// and told once ([Output.Ended]). Holders are taken in id order.
//
// Errors: whatever ending returns ([courier.leave]).
func (k keptRecord) dropOutside(ctx context.Context, c *courier, receivers []string) error {
	for _, holder := range slices.Sorted(maps.Keys(c.held)) {
		if slices.Contains(receivers, holder) {
			continue
		}
		mine := func(st status.Status) bool { return st.Name == k.id && st.Link == k.link }
		if !slices.ContainsFunc(c.heldBy(holder), mine) {
			continue
		}
		if err := c.leave(ctx, holder, mine, generic.Value(statusRestarted)); err != nil {
			return err
		}
	}
	return nil
}

// giveOne is a door's giving of one status to one receiver ([courier.give]):
// a status its giver keeps is kept the one way ([keptRecord]), the giver
// (apply's "giver", else from's holder) keeping the record, given once the
// receiver holds the status under the giving's link.
//
// It returns what the giving carried on ([courier.give]). A status's own
// Apply step gives through it too ([courier.carry]), so a status that
// gives a kept status keeps it the same way.
//
// Errors: a kept status given under no link ([ErrBadAction]): its record
// could be neither counted nor emptied, so the status would be held for
// ever; whatever the courier's giving returns.
func (c *courier) giveOne(ctx context.Context, from sourced, apply status.Apply, at courierEvent) ([]sourced, error) {
	kept, isKept := c.keptRecordOf(givenBy(from, apply), apply)
	if isKept && apply.Link == "" {
		return nil, fmt.Errorf("%w: status %q is kept by its giver and is given under no link, so nothing could end it",
			ErrBadAction, apply.Status)
	}
	restore, remade := func() {}, false
	if isKept {
		given, err := c.game.Give(&status.GiveInput{ID: apply.Status, With: apply.With})
		if err != nil {
			return nil, err
		}
		if given.Status.Again == generic.Replace {
			restore, remade = kept.lift(c)
		}
	}
	out, err := c.give(ctx, from, apply, at)
	if err != nil {
		return nil, err
	}
	if !isKept {
		return out, nil
	}
	if !slices.ContainsFunc(c.heldBy(apply.To), func(st status.Status) bool {
		return st.Name == apply.Status && st.Link == apply.Link
	}) {
		restore()
		return out, nil
	}
	return out, kept.keep(ctx, c, from, remade, []string{apply.To})
}
