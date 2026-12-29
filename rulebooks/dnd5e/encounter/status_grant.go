// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// status_grant.go is A LINE THAT GIVES A STATUS (rpg-project#1024): a line's
// row may give a status effect an author wrote — "Warmed up" to the speaker
// after helping the cook, "Held" to the speaker's party a guard sees
// (rpg-project#990).
//
// THE ENCOUNTER DOES NOT APPLY IT, AND CANNOT (C1): a status is a rules
// object, and this module may not import the rules. The grant names the
// status by its id and carries nothing of it: the status itself, in the
// author's words, is listed once by its site, and the host puts it in the
// world's list, where the rules find it by that id. When its row lands the encounter returns it — "this member was given
// this status" — on the verb's output ([SpeakOutput.Statuses],
// [InteractOutput.Statuses]). The session hands it to the rules to compile and
// give, and saves what that changed. Returned, not acted on: there is nothing
// in the encounter's own state for a status to change.

// StatusGrant is a status a line's row gives: the status's id in its site,
// who receives it, and for how long. It carries no copy of the status: the
// one copy is the site's listed status of that id, which the world owns.
//
// WHO RECEIVES IT is a who-word written at [WhoInApplyStatusTo], resolved when
// the row lands by the same resolver `give` uses ([Encounter.whoNow]):
//
//   - `speaker` is the line's speaker, UNCONDITIONALLY — seen or not, on a
//     thing's row as on a creature's;
//   - `party_in_sight` is the speaker's party the creature spoken to sees at
//     that moment, the speaker included only if seen — `give`'s reading;
//   - `spoken_to` is the creature the line was said to.
//
// A row of a thing has nobody spoken to, so its `party_in_sight` and
// `spoken_to` resolve to nobody. Each member the word resolves to is returned
// once ([GrantedStatus]).
//
// `spoken_to` ALWAYS HAS A SHEET TODAY because only authored creatures carry
// lines — a world NPC is placed with none — so no line is ever said to one; if
// world NPCs ever get authored lines, that change must refuse `to: spoken_to`
// on them.
//
// EVERY MEMBER THE WORD RESOLVES TO IS RETURNED, sheet or no sheet: the
// encounter does not know which members the rules hold a sheet for, and does
// not guess. A receiver the rules cannot give the status to fails that give,
// and the whole line is refused, as any failed give is — all or nothing.
// Never add a silent skip here: a status dropped without a word is a rule
// that did not happen.
type StatusGrant struct {
	// ID is the status's id in the world's list or the rulebook's
	// (rpg-project#1932); the same id is the same status.
	ID string `json:"id"`

	// To is who receives it: a word of [WhoInApplyStatusTo]. REQUIRED, and
	// never defaulted (rpg-project#990): a grant with none — a run saved by
	// an engine from before this field — is refused when it is set up or
	// loaded, saying the run must be started again.
	To string `json:"to,omitzero"`

	// Until is how long the status lasts when it is given for a time
	// (rpg-project#1080): a number of rounds of world time, written where
	// the status is given. Nil is a status with no time of its own. Read here
	// and never inside the status: the number is on the giving,
	// which is this module's content, so the encounter can read it without
	// reading inside a status.
	Until *StatusUntil `json:"until,omitzero"`

	// With is what the giving fills the status's holes with, by name
	// without the "$" (rpg-project#1932). A site fills one hole today,
	// `place`: the region a relocating status sets its holder down in,
	// written where the status is given because a status's own words live
	// once in the world's list and cannot know the site it is given in
	// (dungeonspec checks the region). The encounter carries it unread (C1)
	// and the host hands it to the rules with the status's id; whether the
	// status needs a hole filled is the rules'. Nil fills nothing. A blank
	// name is refused; every value is one JSON can write.
	With map[string]any `json:"with,omitempty"`
}

// StatusUntil is how long a status given here lasts, in rounds of world
// time, in or out of a fight; any of the status's own endings may end it
// sooner. Immutable once built, so a copy of a pointer to it is a copy.
type StatusUntil struct {
	// Rounds is how many rounds, 1 to 1000.
	Rounds int `json:"rounds"`
}

// GrantedStatus is a status a landed row gave: who was given it, and what.
type GrantedStatus struct {
	// Member is who was given it: one member the grant's [StatusGrant.To]
	// resolved to when the row landed.
	Member MemberID

	// Grant is the status given, as authored.
	Grant StatusGrant

	// From is what gave it (rpg-project#1932): the line's owner, the prop or
	// the creature it was said to or done to, for a line's grant; the
	// creature whose machine's state gave it, for a state's.
	From StatusOrigin
}

// StatusOriginKind is the kind of thing a [StatusOrigin] names: a site's
// prop or member. It matches the rules' origin kinds ("prop", "member"),
// which a host maps one to one.
type StatusOriginKind string

const (
	// StatusOriginProp is a prop: a line said to or done to a thing.
	StatusOriginProp StatusOriginKind = "prop"
	// StatusOriginMember is a member: a line said to a creature, or the
	// creature whose machine's state gave the status.
	StatusOriginMember StatusOriginKind = "member"
)

// StatusOrigin is what gave a status: a kind and the id, verbatim.
type StatusOrigin struct {
	Kind StatusOriginKind
	ID   string
}

// String is the origin's text, "<kind>:<id>" with the id verbatim
// ("prop:altar", "member:guard-1"): the rules' origin text, and the key
// a line's once-to-each rule names its owner by. Empty for the zero value.
func (o StatusOrigin) String() string {
	if o.Kind == "" {
		return ""
	}
	return string(o.Kind) + ":" + o.ID
}

// validateStatusGrant refuses a status grant nobody could author on purpose:
// no id, no receiver, a receiver no word names, or a time out of range.
// Whether the game has a status of that id is the host's to check.
func validateStatusGrant(what string, g StatusGrant) error {
	return validateStatusGrantAt(what, g, WhoInApplyStatusTo)
}

// validateStatusGrantAt is [validateStatusGrant] told the place g.To is read
// at: a line's row ([WhoInApplyStatusTo]) or a machine's state
// ([WhoInStateApplyStatusTo]).
func validateStatusGrantAt(what string, g StatusGrant, place string) error {
	if g.ID == "" {
		return fmt.Errorf("%s gives a status with no id", what)
	}
	if g.To == "" {
		// A PLAYER'S REFUSAL, BY NAME: the one way to get here is a game
		// saved before the receiver was always stated — an author's site is
		// refused first by the compiler, at their path, with what to write.
		return fmt.Errorf("%s gives status %q with no receiver: %w", what, g.ID, ErrSavedByOlderVersion)
	}
	if _, ok := WhoWordAt(place, g.To); !ok {
		return fmt.Errorf("%s gives status %q to %q: who receives it is one of %q",
			what, g.ID, g.To, WhoWordsIn(place))
	}
	if g.Until != nil {
		if why := StatusUntilRefusal(g.Until.Rounds); why != "" {
			return fmt.Errorf("%s gives status %q: %s: %w", what, g.ID, why, ErrInvalidData)
		}
	}
	if why := StatusWithRefusal(g.With); why != "" {
		return fmt.Errorf("%s gives status %q: %s: %w", what, g.ID, why, ErrInvalidData)
	}
	return nil
}

// StatusWithRefusal is why a giving's `with` cannot be carried, or "" when
// it can: a blank name, or a value JSON cannot write (a NaN, an infinity, a
// map keyed by something other than text). The compiler and the encounter
// ask the same question, so an author and a host hear one sentence.
func StatusWithRefusal(with map[string]any) string {
	for _, name := range slices.Sorted(maps.Keys(with)) {
		if strings.TrimSpace(name) == "" {
			return "`with` names a hole with a blank name"
		}
		if _, err := json.Marshal(with[name]); err != nil {
			return fmt.Sprintf("`with.%s` is not a value JSON can write", name)
		}
	}
	return ""
}

// cloneWith is a copy of a giving's `with` that shares no map or list with
// it; nil stays nil.
func cloneWith(with map[string]any) map[string]any {
	if with == nil {
		return nil
	}
	out := make(map[string]any, len(with))
	for k, v := range with {
		out[k] = cloneWithValue(v)
	}
	return out
}

// cloneWithValue is one value of a `with`, deep-copied.
func cloneWithValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		return cloneWith(x)
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = cloneWithValue(item)
		}
		return out
	default:
		return v
	}
}

// DueStatus is a status a creature's machine state gave, waiting for the
// host to give it (rpg-project#989). The encounter never applies a status.
type DueStatus struct {
	By     MemberID      // the creature whose machine entered the state
	State  string        // the state it entered
	Status GrantedStatus // who receives it, and the status
}

// TakeDueStatuses hands the host every status a machine's state gave since
// the last take, in the order they came due, and forgets them. The host gives
// each with the rules. It is empty when none is due.
//
// WHAT IS DUE LIVES ON THE LIVE ENCOUNTER ONLY. It is not part of the saved
// form ([Encounter.ToData] and its load): a host takes what is due before it
// saves, and a save with givings still due loses them. [Encounter.HasDueStatuses]
// lets a host assert it took them. Taking changes nothing else: no clock, no
// sight, no record entry; the pieces of a status write their own entries when
// the host carries them out.
func (e *Encounter) TakeDueStatuses() []DueStatus {
	due := e.dueStatuses
	e.dueStatuses = nil

	return due
}

// HasDueStatuses is whether a machine's state has given a status the host has
// not taken yet ([Encounter.TakeDueStatuses]).
func (e *Encounter) HasDueStatuses() bool { return len(e.dueStatuses) > 0 }

// dueStatusFrom records one status grant a machine's state gave as due: one
// [DueStatus] for each member its word resolves to now, none twice for the
// same status from the same creature and state in this batch. Nobody named
// records nothing and is not an error.
func (e *Encounter) dueStatusFrom(m *memberRecord, state string, g StatusGrant, line recognitionLine, batch *[]DueStatus) error {
	// The words mean what they mean at `state.give.about`, said of a receiver
	// (the table's entries at [WhoInStateApplyStatusTo] say the same).
	receivers, err := e.landingOf(line).whoNow(WhoInStateGiveAbout, g.To)
	if err != nil {
		return err
	}
	for _, member := range receivers {
		if slices.ContainsFunc(*batch, func(d DueStatus) bool {
			return d.Status.Member == member && d.Status.Grant.ID == g.ID
		}) {
			continue
		}
		*batch = append(*batch, DueStatus{By: m.ID, State: state, Status: GrantedStatus{
			Member: member, Grant: cloneStatusGrant(g), From: StatusOrigin{Kind: StatusOriginMember, ID: string(m.ID)},
		}})
	}

	return nil
}

// cloneStatusGrant is a copy of g that shares no [StatusUntil] and no
// `with` with it.
func cloneStatusGrant(g StatusGrant) StatusGrant {
	if g.Until != nil {
		until := *g.Until
		g.Until = &until
	}
	g.With = cloneWith(g.With)

	return g
}
