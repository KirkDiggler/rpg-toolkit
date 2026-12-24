// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// FromHole is the reserved key of a giving's With that records what the
// status came from, its [Origin] in its text form ([Origin.String]),
// beside [GiverHole], who gave it (rpg-project#1932). Every giving may
// carry it whether or not the status reads it; [Game.Give] refuses one
// that is not an origin. It is saved with the status (in [Data.With]) and
// shown by [View] and [Rows]; read it with [FromOf].
const FromHole = "from"

// OriginKind is what kind of thing a status came from. The set is closed:
// [Game.Give] refuses any other.
type OriginKind string

const (
	// OriginRef is content named by a ref: a thing, feature, spell, class,
	// monster or status. Its ID is the ref's text ("dnd5e:spells:bless").
	OriginRef OriginKind = "ref"
	// OriginProp is a site's prop, whose line gave the status. Its ID is
	// the prop's id as the site names it, verbatim
	// ("the-mad-king/cooks-ledger"): a prop's id need not be a ref's.
	OriginProp OriginKind = "prop"
	// OriginMember is a creature in the encounter: whose line gave the
	// status, or whose machine's state did. Its ID is the member's id,
	// verbatim.
	OriginMember OriginKind = "member"
	// OriginTable is a table game: a session-owned sitting, neither a prop
	// nor a member, that gave the status. Its ID is the table's id
	// (tableplay.Settings.ID), verbatim.
	OriginTable OriginKind = "table"
	// OriginPlace is a place: a site-authored one (a permanent fog bank, a
	// burning pit) whose status gives something to a creature in it. Its
	// ID is the place's id as the site names it, verbatim. A cast place's
	// own status records the spell ([OriginRef]); what that place gives an
	// occupant records the place.
	OriginPlace OriginKind = "place"
)

// originKinds is the closed set of [OriginKind].
var originKinds = map[OriginKind]bool{OriginRef: true, OriginProp: true, OriginMember: true, OriginTable: true, OriginPlace: true}

// Origin is what gave a status: a kind and an id. An origin is not always
// content with a ref (a castle's prop is "wall/gate-wall/span/1"), so it is
// a kind and an id rather than a ref. The zero Origin is none recorded.
type Origin struct {
	Kind OriginKind
	ID   string
}

// OriginOfRef is the origin that is ref: a thing, feature, spell, class,
// monster or status. A nil ref is no origin.
func OriginOfRef(ref *core.Ref) Origin {
	if ref == nil {
		return Origin{}
	}
	return Origin{Kind: OriginRef, ID: ref.String()}
}

// OriginOfProp is the origin that is the site's prop id.
func OriginOfProp(id string) Origin { return Origin{Kind: OriginProp, ID: id} }

// OriginOfMember is the origin that is the encounter's member id.
func OriginOfMember(id string) Origin { return Origin{Kind: OriginMember, ID: id} }

// OriginOfTable is the origin that is the table game's id.
func OriginOfTable(id string) Origin { return Origin{Kind: OriginTable, ID: id} }

// OriginOfPlace is the origin that is the place's id.
func OriginOfPlace(id string) Origin { return Origin{Kind: OriginPlace, ID: id} }

// IsZero is whether o records nothing.
func (o Origin) IsZero() bool { return o == Origin{} }

// String is o's text form, the value [FromHole] holds: its kind, ":", and
// its id verbatim ("prop:the-mad-king/cooks-ledger",
// "ref:dnd5e:spells:bless"). A kind never holds ":", so the first one
// ends it; the id may hold any.
func (o Origin) String() string { return string(o.Kind) + ":" + o.ID }

// Ref is the ref o names, when its kind is [OriginRef]; false for any
// other kind, and for a ref's text that does not parse.
func (o Origin) Ref() (*core.Ref, bool) {
	if o.Kind != OriginRef {
		return nil, false
	}
	ref, err := core.ParseString(o.ID)
	if err != nil {
		return nil, false
	}
	return ref, true
}

// Check refuses an origin whose kind is not one of [OriginKind]'s, whose
// id is empty, or, for [OriginRef], whose id is not a ref's text.
func (o Origin) Check() error {
	if !originKinds[o.Kind] {
		return fmt.Errorf("origin kind %q is not one of %q, %q, %q, %q, %q", o.Kind, OriginRef, OriginProp, OriginMember, OriginTable, OriginPlace)
	}
	if o.ID == "" {
		return fmt.Errorf("origin %q has no id", o.Kind)
	}
	if o.Kind == OriginRef {
		if _, err := core.ParseString(o.ID); err != nil {
			return fmt.Errorf("origin %q is not a ref: %w", o.ID, err)
		}
	}
	return nil
}

// ParseOrigin reads an origin's text form ([Origin.String]) and checks it
// ([Origin.Check]).
func ParseOrigin(text string) (Origin, error) {
	kind, id, ok := strings.Cut(text, ":")
	if !ok {
		return Origin{}, fmt.Errorf("origin %q is not a kind, \":\" and an id", text)
	}
	o := Origin{Kind: OriginKind(kind), ID: id}
	if err := o.Check(); err != nil {
		return Origin{}, err
	}
	return o, nil
}

// FromOf is what the saved status d came from ([FromHole]), and whether
// its giving recorded it at all. It fails on a recorded value that is not
// an origin's text.
func FromOf(d Data) (Origin, bool, error) {
	return fromOf(d.With)
}

// fromOf is the origin with records under [FromHole], and whether it
// records one.
func fromOf(with map[string]any) (Origin, bool, error) {
	v, ok := with[FromHole]
	if !ok {
		return Origin{}, false, nil
	}
	text, ok := v.(string)
	if !ok {
		return Origin{}, true, fmt.Errorf("given %q as %T, not an origin's text", FromHole, v)
	}
	o, err := ParseOrigin(text)
	if err != nil {
		return Origin{}, true, fmt.Errorf("given %q %q: %w", FromHole, text, err)
	}
	return o, true, nil
}

// heldFrom is what the first status called name in held came from; the
// zero Origin when none is held, or it recorded nothing or nothing
// readable.
func heldFrom(held Held, name string) Origin {
	for _, st := range held {
		if st.Name == name {
			o, _, _ := fromOf(st.Given)
			return o
		}
	}
	return Origin{}
}
