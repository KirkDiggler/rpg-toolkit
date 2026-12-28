// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// depart_status.go is a departure's release on the statuses path (courier
// plan R9, round 2), the statuses half of [release]. After the leaver's run
// has ended ([hearAtEntry] raised [status.RunEnd], so what ends with the run
// has ended by its own rule), every status the leaver still holds under a
// link ends with [status.ReasonDeparted]: a link is what ties a status to
// someone else in the run. What each does as it ends is carried, and its
// link is told, so the rest follows from the statuses themselves —
// concentrating, ending, ends everything of its link on everyone; a
// receiver's status leaving lets its keeper's record (<id>-kept) end by
// members_empty once nothing else shares its link; a departing keeper's
// record ends everything it kept. A status with no link is the leaver's
// own and stays on the sheet, as an unlinked condition does.

// releaseStatuses ends the leaver's linked statuses with ReasonDeparted and
// writes what changed back to the sheets. A call with no courier, or a
// leaver holding no linked status, ends nothing.
//
// Errors: whatever carrying the endings returns, naming the leaver; a
// status that cannot be saved.
func releaseStatuses(ctx context.Context, cast *Participants, leaverID string) error {
	c := cast.courier
	if c == nil {
		return nil
	}
	linked := func(h status.Status) bool { return h.Link != "" }
	if err := c.leave(ctx, leaverID, linked, status.ReasonDeparted); err != nil {
		return fmt.Errorf("resolution: depart %q: %w", leaverID, err)
	}
	return c.writeBack(cast)
}

// leave ends what holder holds that match matches, with why, as
// [courier.end] ends what an End step names: what each does as it ends is
// carried with holder as holder, every one is recorded with why, and each
// link is told. The hearings cannot pause.
//
// Errors: a step that cannot be filled ([ErrBadStep]); whatever carrying
// returns.
func (c *courier) leave(ctx context.Context, holder string, match func(status.Status) bool, why generic.Value) error {
	before := c.heldBy(holder)
	var spoke []spoken
	for _, h := range before {
		if match(h) {
			last, _, _ := status.Held{h}.Leave(func(status.Status) bool { return true }, why)
			spoke = append(spoke, spoken{status: h, dos: last, why: why})
		}
	}
	if len(spoke) == 0 {
		return nil
	}
	_, after, gone := before.Leave(match, why)
	ends := generic.Event{Subject: generic.Ends, Facts: generic.Facts{generic.Reason: why}, Numbers: statusHolderNumbers(c.cast, holder)}
	_, steps, err := c.fillSpoken(holder, ends, spoke)
	if err != nil {
		return err
	}
	c.held[holder] = after
	c.recordGone(holder, before, gone)
	c.sealed++
	defer func() { c.sealed-- }()
	if err := c.linkEnded(ctx, holder, gone, nil); err != nil {
		return err
	}
	_, err = c.run(ctx, &courierFrame{Event: courierEvent{Holder: holder, Event: ends}, Remaining: steps})
	return err
}
