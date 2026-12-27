// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"slices"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// reach_status.go is the spell that remembers who it reached
// (rpg-project#1932): every status a giver holds under a link (its
// concentrating, its spell_lasting, a kept record) carries a mark naming
// each other holder, member or place, a status under that link landed on
// ([status.ReachPrefix]). The courier writes the mark as the status lands
// ([courier.landReach], from take), takes it away when that holder's last
// status under the link is gone ([courier.releaseReach], from linkEnded),
// counts a reached holder that was not handed in as still holding
// ([courier.absentReach]) and refuses, by name, any ending that would have
// to reach one ([courier.reachAll], [HolderNotHandedInError]).

// HolderNotHandedInError is a call refused because an ending it would
// carry has to reach a holder that was not handed in, neither passed in
// nor named in NotHandedIn: a hold letting go of its link while a holder
// its spell reached is absent, or a receiver's status ending while its
// giver is absent (whose reach could not be told). Nothing is written.
// It matches [ErrHolderNotHandedIn] with errors.Is.
type HolderNotHandedInError struct {
	// Missing is every id the ending must reach that was not handed in,
	// sorted.
	Missing []string
	// Givers is who gave under the link, sorted: the holder of the hold
	// that lets go; the givers of the receiver's statuses that ended (one
	// in every ordinary case: a link is one cast's); or the giver of a
	// giving that would land with its giver absent.
	Givers []string
	// Link is the link whose ending was refused.
	Link string
	// Status is the status whose ending was refused: the hold letting go,
	// or the receiver's status.
	Status string
}

// Error names the missing holders, the status, its link and its giver.
func (e *HolderNotHandedInError) Error() string {
	return fmt.Sprintf("%s: %s under link %q (given by %s) must reach %s",
		ErrHolderNotHandedIn, e.Status, e.Link, strings.Join(e.Givers, ", "), strings.Join(e.Missing, ", "))
}

// Is matches [ErrHolderNotHandedIn].
func (e *HolderNotHandedInError) Is(target error) bool { return target == ErrHolderNotHandedIn }

// NotHandedInReason is why the host cannot hand a holder in. The one
// reason is [NotHandedInNoSheet]; a second is added when a host has one.
type NotHandedInReason string

// NotHandedInNoSheet is a member with no sheet (a seated monster the host
// keeps no sheet for): it holds nothing.
const NotHandedInNoSheet NotHandedInReason = "no_sheet"

// HolderNotHandedIn is a holder the host affirms it cannot hand in, and
// why. The courier counts it as holding nothing: a hold reaching it ends
// over the rest, a receiver whose giver it is ends without a giver to
// tell, and each mark that names it and goes is told ([ReachDrop]).
type HolderNotHandedIn struct {
	// ID is the member's id (or a place's).
	ID string
	// Reason is why it cannot be handed in.
	Reason NotHandedInReason
}

// ReachDrop is one reach let go of because a holder was not handed in
// ([HolderNotHandedIn]): Holder is the holder the spell reached (or the
// receiver whose giver was not handed in), Giver who gave under Link,
// Status the status whose ending let it go (the hold, or the receiver's
// copy), and Reason why the holder (or the giver) was not handed in.
type ReachDrop struct {
	Holder string
	Giver  string
	Link   string
	Status string
	Reason NotHandedInReason
}

// takeNotHandedIn sets the call's holders that were not handed in.
//
// Errors: [ErrBadParticipant] for an empty id, an id named twice, a reason
// that is not [NotHandedInNoSheet], and an
// id that was also handed in (a participant or a place): it cannot be both.
func (c *courier) takeNotHandedIn(missing []HolderNotHandedIn) error {
	for _, m := range missing {
		switch {
		case m.ID == "":
			return fmt.Errorf("%w: a holder not handed in has no id", ErrBadParticipant)
		case m.Reason != NotHandedInNoSheet:
			return fmt.Errorf("%w: %q is not handed in for no known reason (%q)", ErrBadParticipant, m.ID, m.Reason)
		case slices.Contains(c.cast.order, m.ID) || c.isPlace(m.ID):
			return fmt.Errorf("%w: %q is handed in and named as not handed in", ErrBadParticipant, m.ID)
		}
		if _, twice := c.notHandedIn[m.ID]; twice {
			return fmt.Errorf("%w: %q is named twice as not handed in", ErrBadParticipant, m.ID)
		}
		if c.notHandedIn == nil {
			c.notHandedIn = map[string]NotHandedInReason{}
		}
		c.notHandedIn[m.ID] = m.Reason
	}
	return nil
}

// holderOrigin is holder as a reach names it: a place's origin when it is
// a place the courier holds for, a member's otherwise.
func (c *courier) holderOrigin(holder string) status.Origin {
	if c.isPlace(holder) {
		return status.OriginOfPlace(holder)
	}
	return status.OriginOfMember(holder)
}

// handedIn is whether the holder o names was handed in: a participant of
// the call, or a place the courier holds for.
func (c *courier) handedIn(o status.Origin) bool {
	if o.Kind == status.OriginPlace {
		return c.isPlace(o.ID)
	}
	return slices.Contains(c.cast.order, o.ID)
}

// giverOf is the giver st was given with ([status.GiverHole]), "" when it
// names none.
func giverOf(st status.Status) string {
	giver, _ := st.Given[status.GiverHole].(string)
	return giver
}

// givenByNoHolder is whether giver, as the giving's origin records it
// ([status.FromHole] in given), is a prop or a table game: a giver that
// holds no statuses, so it has no reach to write and nothing to tell when
// a copy it gave ends. The kind is the origin's, and the origin must name
// giver itself: a member giving through a prop is still a member. A
// giving that records no origin, or another kind (a member, a place, a
// ref a member cast), is a holder's.
func givenByNoHolder(giver string, given map[string]any) bool {
	o, ok := originNaming(giver, given)
	return ok && (o.Kind == status.OriginProp || o.Kind == status.OriginTable)
}

// givenByNoOneToTell is whether a copy giver gave needs no giver handed in
// when it ends: a prop or a table game ([givenByNoHolder]), or a place
// that gave it as itself (its origin the place, naming giver). A place
// does hold statuses, and writes its reach as it gives ([courier.landReach]),
// so a hold letting go of its link still reaches every occupant it gave
// to; but it is no one to tell when one of those copies ends (a marker
// ending at its holder's turn end, the place closed or not handed in). A
// member giving through a place is still a member.
func givenByNoOneToTell(giver string, given map[string]any) bool {
	if givenByNoHolder(giver, given) {
		return true
	}
	o, ok := originNaming(giver, given)
	return ok && o.Kind == status.OriginPlace
}

// originNaming is the giving's origin, as given records it
// ([status.FromHole]), when it parses and names giver itself.
func originNaming(giver string, given map[string]any) (status.Origin, bool) {
	text, _ := given[status.FromHole].(string)
	o, err := status.ParseOrigin(text)
	if err != nil || o.ID != giver {
		return status.Origin{}, false
	}
	return o, true
}

// landReach marks, on every status giver holds under link, each other
// holder that holds a status under link given by giver: the holder a
// status just landed on, and every one already there, so a giver's own
// status landing after its targets' (a cast gives its targets first, its
// concentrating last) starts out knowing its reach. What the giver's
// statuses already name is kept and shared among them. A giver that holds
// nothing under link is marked nothing.
//
// A giver not handed in cannot be marked, and its hold would later end
// without knowing to (rpg-project#1932): the giving is refused, unless the
// giver is named in NotHandedIn, when the status lands and the reach not
// written is told ([ReachDrop], Status the status given). A giver that is
// a prop or a table game ([givenByNoHolder]) holds nothing to mark: the
// status lands, and nothing is dropped.
//
// Errors: [HolderNotHandedInError] for a giver neither handed in nor named
// in NotHandedIn; a holder whose origin will not check ([status.AddReach]).
func (c *courier) landReach(to string, st status.Status, giver string) error {
	name, link := st.Name, st.Link
	if link == "" || giver == "" || givenByNoHolder(giver, st.Given) {
		return nil
	}
	if !slices.Contains(c.cast.order, giver) && !c.isPlace(giver) {
		reason, named := c.notHandedIn[giver]
		if !named {
			return &HolderNotHandedInError{Missing: []string{giver}, Givers: []string{giver}, Link: link, Status: name}
		}
		c.tellDrop(ReachDrop{Holder: to, Giver: giver, Link: link, Status: name, Reason: reason})
		return nil
	}
	held := c.heldBy(giver)
	if !slices.ContainsFunc(held, func(st status.Status) bool { return st.Link == link }) {
		return nil
	}
	var reach []status.Origin
	add := func(o status.Origin) {
		if !slices.Contains(reach, o) {
			reach = append(reach, o)
		}
	}
	for _, st := range held {
		if st.Link == link {
			for _, o := range status.ReachOf(st) {
				add(o)
			}
		}
	}
	for _, id := range c.holders() {
		if id == giver {
			continue
		}
		if slices.ContainsFunc(c.heldBy(id), func(st status.Status) bool { return st.Link == link && giverOf(st) == giver }) {
			add(c.holderOrigin(id))
		}
	}
	marked := slices.Clone(held)
	for i, st := range marked {
		if st.Link != link {
			continue
		}
		marks := st.Marks
		for _, o := range reach {
			next, err := status.AddReach(marks, o)
			if err != nil {
				return fmt.Errorf("%s's %s reaches %s: %w", giver, st.Name, o, err)
			}
			marks = next
		}
		marked[i].Marks = marks
	}
	c.held[giver] = marked
	return nil
}

// releaseReach is what a holder's status g ending under its link does to
// the reach: when holder holds nothing under the link any more, every
// giver of a status it held under the link that ended in this call (other
// than holder itself) is told, and no status held under the link names
// holder as reached any more. A giver not handed in but named in
// NotHandedIn has no statuses to tell, and the drop is told ([ReachDrop]);
// a prop, a table game or a place that gave it as itself
// ([givenByNoOneToTell]) is no one to tell, and nothing is dropped; a
// place emptied is one more holder whose last status went.
//
// Errors: [HolderNotHandedInError] naming every such giver neither handed
// in nor named in NotHandedIn, with g's status and link.
func (c *courier) releaseReach(holder string, g generic.Gone) error {
	if slices.ContainsFunc(c.heldBy(holder), func(st status.Status) bool { return st.Link == g.Link }) {
		return nil
	}
	var missing []string
	var drops []ReachDrop
	for _, r := range c.gone {
		if r.Holder != holder || r.Gone.Link != g.Link || r.Saved == nil {
			continue
		}
		giver, _ := r.Saved.With[status.GiverHole].(string)
		if giver == "" || giver == holder || slices.Contains(missing, giver) ||
			slices.Contains(c.cast.order, giver) || c.isPlace(giver) || givenByNoOneToTell(giver, r.Saved.With) {
			continue
		}
		reason, named := c.notHandedIn[giver]
		if !named {
			missing = append(missing, giver)
			continue
		}
		drops = append(drops, ReachDrop{Holder: holder, Giver: giver, Link: g.Link, Status: r.Gone.Status, Reason: reason})
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return &HolderNotHandedInError{Missing: missing, Givers: missing, Link: g.Link, Status: g.Status}
	}
	for _, d := range drops {
		c.tellDrop(d)
	}
	reached := c.holderOrigin(holder)
	for _, id := range c.holders() {
		held := c.heldBy(id)
		if !slices.ContainsFunc(held, func(st status.Status) bool {
			return st.Link == g.Link && slices.Contains(status.ReachOf(st), reached)
		}) {
			continue
		}
		dropped := slices.Clone(held)
		for i, st := range dropped {
			if st.Link == g.Link {
				dropped[i].Marks = status.DropReach(st.Marks, reached)
			}
		}
		c.held[id] = dropped
	}
	return nil
}

// linkReach is every holder the statuses held under link name as reached,
// in the order first named.
func (c *courier) linkReach(link string) []status.Origin {
	var out []status.Origin
	for _, id := range c.holders() {
		for _, st := range c.heldBy(id) {
			if st.Link != link {
				continue
			}
			for _, o := range status.ReachOf(st) {
				if !slices.Contains(out, o) {
					out = append(out, o)
				}
			}
		}
	}
	return out
}

// absentReach is how many holders the statuses held under link reach that
// were not handed in and are not named in NotHandedIn: each counts as
// still holding the link ([courier.linkEnded]'s left), since what it
// holds cannot be told. One named in NotHandedIn holds nothing.
func (c *courier) absentReach(link string) int {
	n := 0
	for _, o := range c.linkReach(link) {
		if _, named := c.notHandedIn[o.ID]; !c.handedIn(o) && !named {
			n++
		}
	}
	return n
}

// reachAll is the check before an ending aimed at everyone under link (a
// hold letting go) runs: every holder the link's statuses reach, with what
// the status s that lets go named as it ended, must be handed in. Each
// named in NotHandedIn is let go of and told ([ReachDrop]).
//
// Errors: [HolderNotHandedInError] naming every reached holder neither
// handed in nor named in NotHandedIn.
func (c *courier) reachAll(s sourced, link string) error {
	reach := c.linkReach(link)
	if saved := c.goneSaved(s.Holder, s.Status, s.Link); saved != nil {
		marks := map[string]bool{}
		for _, m := range saved.Marks {
			marks[m] = true
		}
		for _, o := range status.ReachOf(status.Status{Marks: marks}) {
			if !slices.Contains(reach, o) {
				reach = append(reach, o)
			}
		}
	}
	var missing []string
	var drops []ReachDrop
	for _, o := range reach {
		if c.handedIn(o) {
			continue
		}
		reason, named := c.notHandedIn[o.ID]
		if !named {
			missing = append(missing, o.ID)
			continue
		}
		drops = append(drops, ReachDrop{Holder: o.ID, Giver: s.Holder, Link: link, Status: s.Status, Reason: reason})
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return &HolderNotHandedInError{Missing: missing, Givers: []string{s.Holder}, Link: link, Status: s.Status}
	}
	for _, d := range drops {
		c.tellDrop(d)
	}
	return nil
}

// goneSaved is the status holder held as name under link as it was saved
// when it ended in this call, the latest such; nil when it did not end
// here, or could not be saved.
func (c *courier) goneSaved(holder, name, link string) *status.Data {
	for i := len(c.gone) - 1; i >= 0; i-- {
		r := c.gone[i]
		if r.Holder == holder && r.Gone.Status == name && r.Gone.Link == link {
			return r.Saved
		}
	}
	return nil
}

// tellDrop records d once: the same holder let go of under the same link
// by the same giver is told once, whichever of the giver's statuses let go
// first.
func (c *courier) tellDrop(d ReachDrop) {
	if slices.ContainsFunc(c.reachDropped, func(had ReachDrop) bool {
		return had.Holder == d.Holder && had.Giver == d.Giver && had.Link == d.Link
	}) {
		return
	}
	c.reachDropped = append(c.reachDropped, d)
}

// reachDrops is every reach this call let go of because a holder was not
// handed in, in the order let go; nil for a nil courier.
func (c *courier) reachDrops() []ReachDrop {
	if c == nil {
		return nil
	}
	return slices.Clone(c.reachDropped)
}
