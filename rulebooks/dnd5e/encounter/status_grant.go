// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// status_grant.go is A LINE THAT GIVES A STATUS (rpg-project#1024): a line's
// row may give a status effect an author wrote — "Warmed up" to the speaker
// after helping the cook, "Held" to the speaker's party a guard sees
// (rpg-project#990).
//
// THE ENCOUNTER DOES NOT APPLY IT, AND CANNOT (C1): a status is a rules
// object, and this module may not import the rules. The grant carries the
// status in the AUTHOR's words as opaque JSON that nothing here reads inside,
// and when its row lands the encounter returns it — "this member was given
// this status" — on the verb's output ([SpeakOutput.Statuses],
// [InteractOutput.Statuses]). The session hands it to the rules to compile and
// give, and saves what that changed. Returned, not acted on: there is nothing
// in the encounter's own state for a status to change.

// StatusGrant is a status a line's row gives: the status's id in its site,
// its authored block, carried unread, and who receives it.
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
	// ID is the status's id in its site's `statuses:`; the same id is the
	// same status.
	ID string `json:"id"`

	// Status is the authored block — {name, changes, maintenance, again[, when_given]} —
	// as canonical JSON. The encounter never reads inside it.
	Status json.RawMessage `json:"status"`

	// To is who receives it: a word of [WhoInApplyStatusTo]. REQUIRED, and
	// never defaulted (rpg-project#990): a grant with none — a run saved by
	// an engine from before this field — is refused when it is set up or
	// loaded, saying the run must be started again.
	To string `json:"to,omitzero"`

	// Until is how long the status lasts when it is given for a time
	// (rpg-project#1080): a number of rounds of world time, written where
	// the status is given. Nil is a status with no time of its own. Read here
	// and never inside [StatusGrant.Status]: the number is on the giving,
	// which is this module's content, so the encounter can read it without
	// reading inside a status.
	Until *StatusUntil `json:"until,omitzero"`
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
// ("prop:the-mad-king/cooks-ledger"): the rules' origin text, and the key
// a line's once-to-each rule names its owner by. Empty for the zero value.
func (o StatusOrigin) String() string {
	if o.Kind == "" {
		return ""
	}
	return string(o.Kind) + ":" + o.ID
}

// validateStatusGrant refuses a status grant nobody could author on purpose:
// no id, or a status that is not a JSON object. What the object holds is the
// rules' to judge, not this module's.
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
	trimmed := bytes.TrimSpace(g.Status)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return fmt.Errorf("%s gives status %q, whose authored block is not a JSON object", what, g.ID)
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
	return nil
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
		grant := g
		grant.Status = append(json.RawMessage(nil), g.Status...)
		*batch = append(*batch, DueStatus{By: m.ID, State: state, Status: GrantedStatus{
			Member: member, Grant: grant, From: StatusOrigin{Kind: StatusOriginMember, ID: string(m.ID)},
		}})
	}

	return nil
}

// validateGameStatuses refuses a status only a game gives that nobody could
// author on purpose: no id, a block that is not a JSON object, a receiver or a
// time (a game's status has the member and the end the game gives it), or the
// same id twice. What the block holds is the rules' to judge.
func validateGameStatuses(statuses []StatusGrant) error {
	seen := make(map[string]bool, len(statuses))
	for _, g := range statuses {
		if g.ID == "" {
			return fmt.Errorf("a game's status has no id")
		}
		trimmed := bytes.TrimSpace(g.Status)
		if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
			return fmt.Errorf("a game's status %q: its authored block is not a JSON object", g.ID)
		}
		if g.To != "" {
			return fmt.Errorf("a game's status %q has a receiver %q: a game's status has no receiver of its own, the member is the game's", g.ID, g.To)
		}
		if g.Until != nil {
			return fmt.Errorf("a game's status %q has a time: a game's status has no time of its own, it lasts until its own end", g.ID)
		}
		if seen[g.ID] {
			return fmt.Errorf("a game's status %q is given twice", g.ID)
		}
		seen[g.ID] = true
	}

	return nil
}

// cloneGameStatuses is a deep copy that keeps a nil list nil.
func cloneGameStatuses(statuses []StatusGrant) []StatusGrant {
	if len(statuses) == 0 {
		return nil
	}
	out := make([]StatusGrant, len(statuses))
	for i, g := range statuses {
		out[i] = StatusGrant{ID: g.ID, Status: bytes.Clone(g.Status), To: g.To}
		if g.Until != nil {
			until := *g.Until
			out[i].Until = &until
		}
	}

	return out
}
