// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// Host is the one seam the table asks its host through. Everything the table
// needs from the rulebook is a request of a KIND the host lists: a roll, a
// passive score, the coin a seat holds (each a READ, which changes nothing), and
// a payment or a status given (each a CHANGE, which is asked "would you?" before
// any roll of the move and "do it" after). The table holds no hand-built seam for
// any of them.
//
// Requests come from two places: a move or an effect in the game's definition
// (the ask a move waits on, the status its failing gives), and the table's own
// rules (the stake, a cheat's use, the catch's passive score, the re-made watch,
// the coin a guard holds). Both go through here.
type Host interface {
	// Kinds is what the host answers, each a read or a change. The table refuses,
	// by name, a game that names a kind not listed.
	Kinds() []KindInfo
	// Read answers a read kind: a roll's total and working, a passive score, the
	// coin held. It changes nothing.
	Read(ctx context.Context, in *Request) (*Reading, error)
	// Would answers, for a change kind, whether the host would make it now, and
	// changes nothing. It is asked before any roll of the move, so a refusal hands
	// nobody a second roll.
	Would(ctx context.Context, in *Request) (*Verdict, error)
	// Do makes a change. A DO IS PROVISIONAL UNTIL THE VERB RETURNS: the host holds
	// it, applies it only when the verb returns without error, and drops it when the
	// verb returns an error (the contract a Door's Pay always had).
	Do(ctx context.Context, in *Request) (*Done, error)
}

// Lister is what a view needs of a host: the kinds it answers. A Host is one.
type Lister interface {
	Kinds() []KindInfo
}

// KindInfo is one kind a host answers, and whether it changes the world.
type KindInfo struct {
	Kind    string
	Changes bool
}

// Request is one thing the table asks its host. Body is the rulebook's own shape
// for the kind where one exists (a save's ability, a skill id, a cost profile, a
// status by id), and the table never reads a body a game wrote: it hands it on as
// written.
type Request struct {
	Kind   string
	Member string
	Body   json.RawMessage
	// Others are the other members of the run, in table order, whose sheets the
	// answer may need (a Bless another member cast). EVERY REQUEST CARRIES THEM,
	// whatever its kind: a roll, a payment or a status given.
	Others []string
	// Why is, on a change, the reason in words: the game and the move behind it.
	Why string
	// Budget is, on a payment made from the game's own pools (a cheat's use), the
	// pools the game owns and the payer does not; the host spends them through
	// SpendPool. In-process only: it is never written.
	Budget combat.PoolSource `json:"-"`
}

// Reading is a read's answer: a total, and the working the host wrote for it,
// which the table never reads.
type Reading struct {
	Total int
	Roll  json.RawMessage
}

// Verdict is a "would you?" answer. Refused is empty for yes, and otherwise the
// reason, in words, from the host.
type Verdict struct {
	Refused string
}

// Done is a change's answer. Refused is empty when it was made, and otherwise
// the reason, in words, from the host.
type Done struct {
	Refused string
}

// lists says whether the host lists the kind.
func lists(h Lister, kind string) bool {
	if h == nil {
		return false
	}

	return slices.ContainsFunc(h.Kinds(), func(k KindInfo) bool { return k.Kind == kind })
}

// others is every seat but member, in table order: the other sheets of the run.
func (w *work) others(member string) []string {
	out := make([]string, 0, len(w.data.Seats))
	for _, seat := range w.data.Seats {
		if string(seat) != member {
			out = append(out, string(seat))
		}
	}

	return out
}

// req builds a request for a member with the run's other sheets on it.
func (w *work) req(kind, member string, body any) (*Request, error) {
	r := &Request{Kind: kind, Member: member, Others: w.others(member)}
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("tableplay: the body of a %s request: %w", kind, err)
		}
		r.Body = raw
	}

	return r, nil
}

// read asks the host a read kind.
func (w *work) read(ctx context.Context, r *Request) (*Reading, error) {
	got, err := w.host.Read(ctx, r)
	if err != nil {
		return nil, err
	}
	if got == nil {
		return nil, fmt.Errorf("the host answered nothing to %s", r.Kind)
	}

	return got, nil
}

// resolve is the Host a verb asks through, and whether the caller handed it in as
// one. A caller that holds the old seams has them bridged into one; a seam it
// left nil answers no kind.
func resolve(h Host, c Checker, d Door, s Statuses) (Host, bool) {
	if h != nil {
		_, bridge := h.(*legacyHost) // made of the old seams: judged as they were
		return h, !bridge
	}

	return &legacyHost{checker: c, door: d, statuses: s}, false
}

// missingDoor is whether a verb was handed nothing to pay or read coin with: no
// Host, and no Door.
func missingDoor(h Host, d Door) bool {
	if l, ok := h.(*legacyHost); ok {
		return l.door == nil
	}

	return h == nil && d == nil
}

// missingChecker is whether a verb was handed nothing to roll with: no Host, and
// no Checker.
func missingChecker(h Host, c Checker) bool {
	if l, ok := h.(*legacyHost); ok {
		return l.checker == nil
	}

	return h == nil && c == nil
}

// canRead is whether the host answers the rolls a guard's go may need.
func (w *work) canRead() bool { return lists(w.host, KindSkillCheck) }

// rollSkill asks the host for a roll of a skill, for its total and working.
func (w *work) rollSkill(ctx context.Context, in *SkillAsk) (*Reading, error) {
	r, err := w.req(KindSkillCheck, in.Member, skillBody{Skill: in.Skill, Imposed: in.Imposed})
	if err != nil {
		return nil, err
	}

	return w.read(ctx, r)
}

// passiveOf asks the host for a seat's passive Perception: the table's own rule
// for the catch.
func (w *work) passiveOf(ctx context.Context, member string) (int, error) {
	r, err := w.req(KindPassive, member, passiveBody{Skill: askWatch})
	if err != nil {
		return 0, err
	}
	got, err := w.read(ctx, r)
	if err != nil {
		return 0, err
	}

	return got.Total, nil
}

// remake asks the host to make a standing roll again under a situation: the
// table's own rule for a watch and a cheat made at once.
func (w *work) remake(ctx context.Context, member string, standing Score, situation Situation) (*Reading, error) {
	r, err := w.req(KindRemake, member, remakeBody{Standing: standing, Situation: situation})
	if err != nil {
		return nil, err
	}

	return w.read(ctx, r)
}
