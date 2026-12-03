// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"github.com/KirkDiggler/rpg-toolkit/world/journal"
)

// holdings.go is WHO HAS WHAT (rpg-project#368, design §5 and P5 — "one
// mechanism for who has what").
//
// One noun answers it: a HOLDING. The captain holds the way to a door; a
// member who picked the artifact up holds the artifact; a fallen holder's body
// holds it still, and [Encounter.Loot] takes it back. The parchment shelf
// (design §9) is this same noun with an item in it, which is why it is a
// noun rather than two special cases.
//
// # An append-only journal, folded on every question
//
// Four fact kinds, and present state is what they fold to — never a second
// copy of the answer stored beside them:
//
//   - holds:prop:<id>     — Actor now carries that prop.
//   - holds:intel:<id>    — Actor now carries that intel RECORD.
//   - held:<id>           — that prop has been picked up off the floor.
//   - dropped:<id>@<x>,<y> — that prop is back on the floor, at that cell.
//
// A fold in Seq order is the whole rule. Nothing is ever edited and nothing
// is ever removed, which is the [journal.Journal]'s own contract and the
// reason the answer cannot disagree with the record.
//
// # A prop MOVES; intel COPIES
//
// The two kinds of holding fold differently, because they are different
// kinds of thing:
//
//   - A PROP IS AN OBJECT. One of it exists, one person has it, and a later
//     holds:prop fact supersedes the earlier one — looting a body takes the
//     thing off the body.
//   - INTEL IS KNOWLEDGE. Two monsters may be authored knowing one door, two
//     players may loot the same body, and neither takes anything from
//     anyone. So intel folds to a SET of holders per door, and a transfer
//     ADDS one rather than replacing it.
//
// Design §9 is where this stops being true, and says so: the parchment shelf
// makes loot "yield an ITEM that carries the intel instead of the intel
// itself", at which point the intel becomes a prop and inherits the prop
// rule above with nothing here to change. Until then, taking the knowledge
// of a door off a corpse the way you take a coin off it would mean the
// SECOND player to loot the captain learns nothing — which is not a rule
// anybody wrote, and reads at the table as a bug.
//
// # Two prefixes, not one namespace
//
// A prop id and a door id are both plain strings, so each holding kind
// carries its own prefix rather than trusting the two vocabularies never to
// collide — the same call [doorEntityID] makes one file over, for the same
// reason. Design §5 writes the kind as `holds:<placement id>`; splitting it
// into `holds:prop:` and `holds:intel:door:` is that shape with the
// collision closed by construction, so no id needs a shape rule to make the
// fold safe.
//
// # One journal with the knowledge facts (rpg-project#375)
//
// These facts live in THE ONE WORLD's journal (world.go), beside the
// `known:*` facts concealment and factions write — the run has one record of
// what happened, and readers fold the kinds they are about. Every `holds:`
// fact is audienced to its holder, so "who knows what" and "who has what"
// fold the same way. At the storage boundary the one journal stays one list:
// this file's kinds and the knowledge kinds are written together on
// [EncounterData.Journal], in the order they were appended, so a reload
// assigns every fact the sequence number it had. Load sorts the facts by kind
// only to hand each to the validator that owns it.
//
// # Nothing here is ever projected
//
// Design P3. The affordance must not say which monster carries intel: Loot
// is offered on every downed member, and a body with nothing to give must be
// indistinguishable from the captain. So no atlas, no percept, no beat and
// no verb output reads a `holds:` fact — the ONLY observable consequence of
// one is what its transfer causes, which for intel is the ordinary
// DOOR_REVEALED beat a search would have produced, and for a prop is the
// prop's own presence on the floor. `held` and `dropped` are different in
// kind and deliberately so: where a thing physically IS folds on the truth
// grain, the same for everybody (ruled 2026-09-01).

// PropID is the author's name for one placed prop — [PropInput.ID].
//
// An alias rather than a defined type, matching [DoorID] and [RegionID]: an
// id at this seam is a string the author wrote, and the composition carries
// it without interpreting it.
type PropID = string

// ExitID is the author's name for one way out — [FieldExit.ID].
type ExitID = string

// holdsPropKind mints the fact kind recording that somebody carries a prop.
func holdsPropKind(id PropID) journal.Kind { return journal.Kind("holds:prop:" + id) }

// holdsIntelKind mints the fact kind recording that somebody carries an
// intel record.
//
// THE RECORD, NOT WHAT IT REVEALS (rpg-project#372, design §3). The fact
// names the thing that was placed; what it means is read from the field's
// intel table when it changes hands. That is the whole indirection: this one
// fact kind serves a door today and every later [RevealTargets] field
// without a single stored fact changing shape, and a saved run written
// before a new target existed keeps meaning exactly what it meant.
func holdsIntelKind(id IntelID) journal.Kind { return journal.Kind("holds:intel:" + id) }

// heldKind mints the fact kind recording that a prop has left the floor.
func heldKind(id PropID) journal.Kind { return journal.Kind("held:" + id) }

// droppedKind mints the fact kind recording that a prop is back on the floor
// at a cell. The cell is IN THE KIND rather than in the outcome, so a fold
// reads it from the one field [journal.Fact] guarantees is never empty, and
// a second drop of the same prop at a different cell is a different kind —
// which is exactly what supersession has to be able to tell apart.
func droppedKind(id PropID, at spatial.Position) journal.Kind {
	return journal.Kind(fmt.Sprintf("dropped:%s@%g,%g", id, at.X, at.Y))
}

// holdingsPrefix and friends are the parse side of the four minters above.
const (
	holdsPropPrefix  = "holds:prop:"
	holdsIntelPrefix = "holds:intel:"
	heldPrefix       = "held:"
	droppedPrefix    = "dropped:"
)

// holdings is the run's answer to who has what: a READER over the one
// journal, and nothing else. Present state is folded from it on every
// question; the facts it writes land in the same log the world's knowledge
// does.
type holdings struct {
	log *journal.Journal

	// The last fold and the journal length it was taken at (rpg-project#879
	// S3b): the journal is append-only, so the same length is the same fold,
	// and every caller only reads the answer. Before this the whole journal
	// was copied on every question of who holds what.
	foldedAt      int
	folded        bool
	foldedProps   map[PropID]MemberID
	foldedRecords map[IntelID]map[MemberID]bool
}

// newHoldings returns the holdings reader over the one journal.
func newHoldings(log *journal.Journal) *holdings { return &holdings{log: log} }

// seedIntel writes the author's knowledge links as the holdings they are
// (design P1): the monster carries the way to each door it was declared to
// know.
//
// Called when a member ENTERS THE WORLD, and only then — at construction
// ([MemberInput.Holds]) or on arrival ([JoinInput.Holds]), which are the two
// ways in. NEVER AT LOAD: see [MemberInput.Holds] on why Load replays this
// journal instead of re-seeding it, which would hand a looted captain back
// the intel somebody already took off them.
//
// This comment said "construction only" until Join became the second caller,
// which is the kind of stale guarantee a reader trusts (caught on
// toolkit-wave1c's probe/join-knows, e82da54).
//
// Audience is THE HOLDER (rpg-project#375, design §3.3): a holding is
// something that happened to the one holding it, and in the one journal it
// folds beside the knowledge facts that are audienced the same way. Nothing
// else witnessed it — what a member carries is never projected (P3).
func (h *holdings) seedIntel(member MemberID, records []IntelID) error {
	for _, id := range records {
		if _, err := h.log.Append(journal.Fact{
			Kind:     holdsIntelKind(id),
			Actor:    journal.EntityID(member),
			Subject:  journal.EntityID("intel:" + id),
			Audience: journal.Audience{journal.EntityID(member)},
			Outcome:  journal.Outcome{Detail: "authored"},
		}); err != nil {
			return fmt.Errorf("seed intel %q for %q: %w", id, member, err)
		}
	}
	return nil
}

// seedProps puts the props an author says a member starts the run holding into
// its hands (rpg-project#1494): the SAME two facts a pick-up writes, [takeProp]'s
// markHeld and holdProp, with the cause "authored" ([seedIntel]'s), and no beat,
// because nobody saw it picked up. Setup and Join only; a load replays the journal.
func (h *holdings) seedProps(member MemberID, props []PropID) error {
	for _, id := range props {
		if err := h.markHeld(member, id); err != nil {
			return fmt.Errorf("seed prop %q for %q: %w", id, member, err)
		}
		if err := h.holdProp(member, id, "authored"); err != nil {
			return fmt.Errorf("seed prop %q for %q: %w", id, member, err)
		}
	}
	return nil
}

// holdProp records that member now carries the prop.
func (h *holdings) holdProp(member MemberID, id PropID, cause string) error {
	_, err := h.log.Append(journal.Fact{
		Kind:     holdsPropKind(id),
		Actor:    journal.EntityID(member),
		Subject:  journal.EntityID("prop:" + id),
		Audience: journal.Audience{journal.EntityID(member)},
		Outcome:  journal.Outcome{Detail: cause},
	})
	return err
}

// holdIntel records that member now carries the intel record.
func (h *holdings) holdIntel(member MemberID, id IntelID, cause string) error {
	_, err := h.log.Append(journal.Fact{
		Kind:     holdsIntelKind(id),
		Actor:    journal.EntityID(member),
		Subject:  journal.EntityID("intel:" + id),
		Audience: journal.Audience{journal.EntityID(member)},
		Outcome:  journal.Outcome{Detail: cause},
	})
	return err
}

// holdsRecord reports whether a member currently holds an intel record — the
// idempotence check presence transfer makes before copying one.
func (h *holdings) holdsRecord(member MemberID, id IntelID) bool {
	_, records := h.fold()
	return records[id][member]
}

// isHoldingsKind reports whether a fact kind is one this file mints — the
// split the storage boundary makes over the one journal. An arrival
// (reserve.go) is of this family: where a thing physically is, on the truth
// grain, beside `held:` and `dropped:`.
func isHoldingsKind(kind string) bool {
	return strings.HasPrefix(kind, holdsIntelPrefix) || strings.HasPrefix(kind, holdsPropPrefix) ||
		strings.HasPrefix(kind, heldPrefix) || strings.HasPrefix(kind, droppedPrefix) ||
		strings.HasPrefix(kind, arrivedPrefix) || strings.HasPrefix(kind, relocatedPrefix)
}

// markHeld records that the prop has left the floor.
func (h *holdings) markHeld(member MemberID, id PropID) error {
	_, err := h.log.Append(journal.Fact{
		Kind:    heldKind(id),
		Actor:   journal.EntityID(member),
		Subject: journal.EntityID("prop:" + id),
	})
	return err
}

// dropProp records that the prop is back on the floor at a cell.
func (h *holdings) dropProp(member MemberID, id PropID, at spatial.Position) error {
	_, err := h.log.Append(journal.Fact{
		Kind:    droppedKind(id, at),
		Actor:   journal.EntityID(member),
		Subject: journal.EntityID("prop:" + id),
	})
	return err
}

// holding is one thing a body carries, in the fold's own terms.
type holding struct {
	// prop is the prop id when this holding is a thing; empty otherwise.
	prop PropID

	// record is the intel record id when this holding is knowledge; empty
	// otherwise. Exactly one of prop and record is set.
	record IntelID
}

// holdingsOf folds one member's present holdings, in a deterministic order:
// intel first by record id, then props by prop id.
//
// SUPERSESSION IS BY SUBJECT, IN SEQ ORDER. The last member to be recorded
// holding a thing is the one holding it, and a prop dropped after that is
// held by nobody. Computed fresh on every question — there is no second copy
// of "who has what" anywhere to disagree with this one.
func (h *holdings) holdingsOf(member MemberID) []holding {
	props, records := h.fold()

	out := make([]holding, 0, len(props)+len(records))
	recordIDs := make([]IntelID, 0, len(records))
	for id, holders := range records {
		if holders[member] {
			recordIDs = append(recordIDs, id)
		}
	}
	sort.Strings(recordIDs)
	for _, id := range recordIDs {
		out = append(out, holding{record: id})
	}

	propIDs := make([]PropID, 0, len(props))
	for id, holder := range props {
		if holder == member {
			propIDs = append(propIDs, id)
		}
	}
	sort.Strings(propIDs)
	for _, id := range propIDs {
		out = append(out, holding{prop: id})
	}
	return out
}

// fold walks the journal once in Seq order and returns who holds what: each
// prop to its ONE holder, and each record to the SET of members who hold
// it — the move/copy split this file's doc comment states. A prop
// nobody holds is absent from the first map, because a dropped thing is held
// by nobody.
//
// ONE WALK, TWO ANSWERS, because every question here needs the same walk and
// two of them would be two chances to fold differently.
func (h *holdings) fold() (props map[PropID]MemberID, records map[IntelID]map[MemberID]bool) {
	if h.folded && h.foldedAt == h.log.Len() {
		return h.foldedProps, h.foldedRecords
	}
	defer func() {
		h.folded, h.foldedAt, h.foldedProps, h.foldedRecords = true, h.log.Len(), props, records
	}()
	props = map[PropID]MemberID{}
	records = map[IntelID]map[MemberID]bool{}
	for _, f := range h.log.All() {
		kind := string(f.Kind)
		switch {
		case strings.HasPrefix(kind, holdsIntelPrefix):
			id := strings.TrimPrefix(kind, holdsIntelPrefix)
			if records[id] == nil {
				records[id] = map[MemberID]bool{}
			}
			records[id][MemberID(f.Actor)] = true
		case strings.HasPrefix(kind, holdsPropPrefix):
			props[strings.TrimPrefix(kind, holdsPropPrefix)] = MemberID(f.Actor)
		case strings.HasPrefix(kind, droppedPrefix):
			// A dropped prop is on the floor and held by nobody. The cell
			// lives in the kind and is read by propPlacements, not here.
			id, _, ok := parseDropped(kind)
			if ok {
				delete(props, id)
			}
		}
	}
	return props, records
}

// propPlacement is where one prop physically is, folded on the truth grain —
// the same answer for every member (ruled 2026-09-01).
type propPlacement struct {
	// gone is whether the prop has been picked up off the floor. When true, At
	// is meaningless.
	gone bool

	// at is where a dropped prop now lies, or where an arrived one landed.
	// Meaningful only when moved.
	at spatial.Position

	// moved is whether the prop stands somewhere other than where the author
	// placed it — dropped there, or arrived there (reserve.go: an arrival
	// lands on the authored cell only when it is free).
	moved bool

	// arrived is whether a prop authored with an arrival predicate has
	// entered the run. STICKY: a later hold or drop does not unsay it — the
	// thing came, and then somebody carried it. False for every prop with no
	// predicate, which Atlas never asks about; false for one still in reserve,
	// which Atlas withholds (reserve.go).
	arrived bool

	// arrivedAt is the cell it arrived on — the cell its canvas entity stands
	// at for the rest of the run, as an unreserved prop's stands at its
	// authored cell — kept apart from at, which a later drop moves.
	arrivedAt spatial.Position

	// dropped is whether the LAST thing that happened to this prop was
	// somebody putting it down. Narrower than moved, which an arrival also
	// sets, and the difference is only visible for a PLACED footprint
	// (rpg-toolkit#1854): an arrival leaves a rectangle exactly where its
	// author drew it, and a drop is the one event that moves one. A cell
	// prop reads At for both, so nothing here changes for it.
	dropped bool
}

// propPlacements folds where every prop physically is: arrived at a cell,
// picked up off the floor, dropped at a cell, or exactly where the author put
// it (absent from the map). The LAST fact about a prop wins, so a thing picked
// up, dropped and picked up again is gone; arrival alone is sticky, because a
// prop that came and was then carried has still come.
//
// An arrived fact is read by its SUBJECT as well as its kind: a member and a
// prop may share a bare id at this seam, and only the `prop:` subject is a
// prop's arrival.
func (h *holdings) propPlacements() map[PropID]propPlacement {
	out := map[PropID]propPlacement{}
	for _, f := range h.log.All() {
		kind := string(f.Kind)
		switch {
		case strings.HasPrefix(kind, arrivedPrefix):
			id, at, ok := parseArrived(kind)
			if !ok || f.Subject != propSubject(id) {
				continue
			}
			out[id] = propPlacement{at: at, moved: true, arrived: true, arrivedAt: at}
		case strings.HasPrefix(kind, heldPrefix):
			id := strings.TrimPrefix(kind, heldPrefix)
			prev := out[id]
			out[id] = propPlacement{gone: true, arrived: prev.arrived, arrivedAt: prev.arrivedAt}
		case strings.HasPrefix(kind, droppedPrefix):
			if id, at, ok := parseDropped(kind); ok {
				prev := out[id]
				out[id] = propPlacement{
					at: at, moved: true, dropped: true,
					arrived: prev.arrived, arrivedAt: prev.arrivedAt,
				}
			}
		}
	}
	return out
}

// arrivedProps is every prop that has entered the run from reserve, to the
// cell it arrived on — what a reloaded canvas places (compileCanvas), folded
// from the same facts every atlas folds.
func (h *holdings) arrivedProps() map[PropID]spatial.Position {
	out := map[PropID]spatial.Position{}
	for id, p := range h.propPlacements() {
		if p.arrived {
			out[id] = p.arrivedAt
		}
	}
	return out
}

// parseDropped reads a dropped fact's kind back into the prop and the cell
// it names. Reports false for a kind this build did not mint — the trust
// boundary for persisted bytes is [LoadEncounter], and this stays total so a
// fold can never panic on one that slipped through.
func parseDropped(kind string) (PropID, spatial.Position, bool) {
	rest, ok := strings.CutPrefix(kind, droppedPrefix)
	if !ok {
		return "", spatial.Position{}, false
	}
	// The prop id is everything before the LAST '@': a cell never contains
	// one, and an id conceivably could.
	i := strings.LastIndex(rest, "@")
	if i < 0 {
		return "", spatial.Position{}, false
	}
	id, coords := rest[:i], rest[i+1:]
	x, y, ok := strings.Cut(coords, ",")
	if !ok {
		return "", spatial.Position{}, false
	}
	var at spatial.Position
	if _, err := fmt.Sscanf(x, "%g", &at.X); err != nil {
		return "", spatial.Position{}, false
	}
	if _, err := fmt.Sscanf(y, "%g", &at.Y); err != nil {
		return "", spatial.Position{}, false
	}
	return id, at, true
}

// exitAt is the authored exit standing on a cell, or empty when none does.
// Compiled cells compared by EQUALITY, which is [compileEndings]' own rule
// for a positional trigger: one conversion at construction, one comparison at
// play, and no second projection anywhere to disagree with the first.
func (f *field) exitAt(cell spatial.Position) ExitID {
	for _, ex := range f.exits {
		if f.exitCells[ex.ID] == cell {
			return ex.ID
		}
	}
	return ""
}

// HeldProps returns the member's own carried prop IDs, sorted. This is the
// owner's carriage, not an observation of what somebody else is holding.
// Returns ErrNilInput or ErrNotMember for an invalid observer.
func (e *Encounter) HeldProps(in *ViewInput) ([]PropID, error) {
	if in == nil {
		return nil, fmt.Errorf("held props: %w", ErrNilInput)
	}
	if _, ok := e.members[in.Member]; !ok {
		return nil, fmt.Errorf("held props: %w", ErrNotMember)
	}
	return e.heldPropsOf(in.Member), nil
}

// carrierOf is the member who carries prop now, if anybody does: a prop on the
// floor, dropped or never taken, has none.
func (h *holdings) carrierOf(prop PropID) (MemberID, bool) {
	props, _ := h.fold()
	carrier, ok := props[prop]
	return carrier, ok
}

// heldPropsOf is the prop ids a member is carrying, sorted — the half of
// their holdings that is a PHYSICAL thing, and therefore the half a
// departure can leave on the floor.
//
// INTEL IS NOT HERE, DELIBERATELY. Knowing where a door is is not an object;
// it goes with the person, and a member who leaves takes what they learned
// with them ([ExitOutput.Carry] already carries their percepts out for the
// campaign). Dropping knowledge on a floor tile would be a thing this game
// does not have.
func (e *Encounter) heldPropsOf(member MemberID) []PropID {
	out := []PropID{}
	for _, item := range e.holdings.holdingsOf(member) {
		if item.prop != "" {
			out = append(out, item.prop)
		}
	}
	return out
}

// departureMatch is what one departure ends: the declared ending that fires,
// or none (fired nil). A stated value, so "no ending" is never two nils.
type departureMatch struct {
	// fired is the ending this departure ends the run on, or nil.
	fired *declaredEnding
}

// departureEnding reports which declared ending one departure fires, in ONE
// PASS IN DECLARATION ORDER over every ending a departure can fire
// (rpg-project#716, D9: the first ending whose conditions are true fires). Each
// asks its own question:
//
//   - a [TriggerExitedHolding]: the member stood on its exit cell holding
//     its item;
//   - a [TriggerLeft]: the member stood on its exit cell, no standing player
//     is left inside (the last one out), and its `if` holds as world truth.
//
// ONE PASS, NOT ONE MATCHER AFTER ANOTHER. Asking the holding endings first
// let an exited-holding ending outrank a `left` ending declared before it at
// the same door, and the run ended on the ending the author listed second
// (rpg-toolkit#2155 review). Who is down, and so whether this was the last
// one out, is asked once, and only when a `left` ending names this exit.
//
// A PURE MATCH, deliberately, and this is the fix for rpg-toolkit#1507. It
// used to close the encounter as well, which meant [Encounter.Exit] could
// not know whether the departure carried anything out until after it had
// already narrated that it had. Separating the decision from its consequence
// lets the beat tell the truth and leaves design §6's beat order untouched:
// the caller narrates the departure, then closes. The roster it reads is the
// roster after the departure, so the one leaving is not in it.
//
// "They left from no exit" and "they carried nothing" need no guard: an
// ending names a real exit and a real item, and neither matches an empty
// answer. Errors are the [Participation] capability's, asked for who is down.
func (e *Encounter) departureEnding(through ExitID, carried []PropID) (departureMatch, error) {
	holding := make(map[PropID]bool, len(carried))
	for _, id := range carried {
		holding[id] = true
	}

	var down map[MemberID]bool
	lastOut, asked := false, false
	for i := range e.endings {
		inner, negated := unwrapNot(e.endings[i].trigger)
		switch trigger := inner.(type) {
		case TriggerExitedHolding:
			if negated {
				continue // never built: the door refuses a not of anything but a left here
			}
			if trigger.Exit == through && holding[trigger.Item] {
				return departureMatch{fired: &e.endings[i]}, nil
			}
		case TriggerLeft:
			// `{ not: { left: gate } }` (rpg-project#719) is judged at the
			// same departure as `{ left: gate }` and answers the opposite:
			// the last one out went by any other door.
			if (trigger.Exit == through) == negated {
				continue
			}
			if !asked {
				var err error
				if down, err = e.downNow(); err != nil {
					return departureMatch{}, fmt.Errorf("left: %w", err)
				}
				lastOut, asked = e.noStandingPlayer(down), true
			}
			if !lastOut {
				continue
			}
			holds, err := e.truthHolds(e.endings[i].cond, down)
			if err != nil {
				return departureMatch{}, err
			}
			if holds {
				return departureMatch{fired: &e.endings[i]}, nil
			}
		}
	}

	return departureMatch{}, nil
}

// dropCarried puts everything a departing member was carrying back on the
// floor at the cell they stood on, each with a `dropped` beat to everyone
// present (design R9).
//
// # Why this is not conditioned on which exit
//
// The rule is about the RUN, not about the door: a departure that did not end
// the run drops what the member carried, wherever they left from. An exit no
// ending names is not a way to walk the artifact out of a run that is still
// going — that is the same hole leaving through the lobby would be, and R9's
// stated reason ("otherwise a carrier who leaves... takes the only win out of
// the run with them") is about the hole rather than about the cell. A
// departure that DID end the run drops nothing, because there is no longer a
// run for anybody to be denied.
//
// The dropped prop reappears exactly as the holdable prop it was: same id,
// same ref, same flags, at the drop cell — a fold over the atlas, not a new
// kind of thing (holdings.go).
func (e *Encounter) dropCarried(
	member MemberID, carried []PropID, at spatial.Position, clock uint64, audience []MemberID,
) error {
	for _, id := range carried {
		if err := e.holdings.dropProp(member, id, at); err != nil {
			return fmt.Errorf("drop %q: %w", id, err)
		}
		payload, err := json.Marshal(map[string]interface{}{
			"beat":     BeatDropped,
			"member":   string(member),
			"prop":     string(id),
			"position": at,
		})
		if err != nil {
			return fmt.Errorf("drop %q: marshal beat: %w", id, err)
		}
		if _, err := e.appendBeat(&record.AppendInput{
			At:       clock,
			Audience: audience,
			Tags:     map[string]string{"tag": "drop"},
			Payload:  payload,
		}); err != nil {
			return fmt.Errorf("drop %q: append beat: %w", id, err)
		}
	}
	return nil
}

// validateHoldsProps refuses a member's starting things nobody could author on
// purpose (rpg-project#1494): a party member's, a prop the field does not have
// or nobody can pick up or that says `arrives:`, one named twice, and one
// another holds already (heldBy says who). Each is [ErrBadMember].
func (f *field) validateHoldsProps(member MemberID, kind MemberKind, props []PropID, heldBy func(PropID) (MemberID, bool)) error {
	if len(props) > 0 && kind == KindPlayer {
		return fmt.Errorf("member %q is a party member: a party member's starting things are not this field's to say: %w", member, ErrBadMember)
	}
	seen := map[PropID]bool{}
	for _, id := range props {
		switch {
		case seen[id]:
			return fmt.Errorf("member %q holds the prop %q twice: %w", member, id, ErrBadMember)
		case f.propIndexOf(id) < 0 && f.placedIndexOf(id) < 0:
			return fmt.Errorf("member %q holds the prop %q, which names no prop of this field: %w", member, id, ErrBadMember)
		case !f.holdable[id]:
			return fmt.Errorf("member %q holds the prop %q, which nobody can pick up: %w", member, id, ErrBadMember)
		case f.waitsToArrive(id):
			return fmt.Errorf("member %q holds the prop %q, which says arrives: a thing in someone's hands is not waiting to arrive: %w",
				member, id, ErrBadMember)
		}
		if other, held := heldBy(id); held {
			return fmt.Errorf("member %q holds the prop %q, which %q already holds: a thing is one object and has one holder: %w",
				member, id, other, ErrBadMember)
		}
		seen[id] = true
	}

	return nil
}

// waitsToArrive is whether a prop of the field says `arrives:`.
func (f *field) waitsToArrive(id PropID) bool {
	if i := f.propIndexOf(id); i >= 0 {
		return f.props[i].Arrives != nil
	}
	if i := f.placedIndexOf(id); i >= 0 {
		return f.placed[i].arrives != nil
	}

	return false
}

// propsInHeldOrder is the props a member carries, in the order they came to
// hold them: by the last holding fact written for each. A loot tells them in
// that order.
func (h *holdings) propsInHeldOrder(member MemberID) []PropID {
	props, _ := h.fold()
	last := map[PropID]int{}
	for i, f := range h.log.All() {
		kind := string(f.Kind)
		if strings.HasPrefix(kind, holdsPropPrefix) && MemberID(f.Actor) == member {
			last[strings.TrimPrefix(kind, holdsPropPrefix)] = i
		}
	}
	out := []PropID{}
	for id, holder := range props {
		if holder == member {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return last[out[i]] < last[out[j]] })

	return out
}
