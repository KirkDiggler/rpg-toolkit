// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// statuses.go says the statuses a site names (rpg-project#1024,
// rpg-project#1932): one statement per status named, and one under each row
// that gives one. A status's words are the world's list's or the rulebook's,
// not the site's, so the read-back says only its id, and a rulebook status's
// name players see ([OfInput.RulebookStatuses]).

// ConnStatus is the kind of a connection to a named status: {status, <id>}.
// A row that gives one carries it with role [RoleGives].
const ConnStatus = "status"

// RoleGives is the role of a row's connection to the status it gives.
const RoleGives = "gives"

// RoleTakes is the role of an item a line's row takes from its speaker
// (rpg-project#1470): the item is handed over, not given.
const RoleTakes = "takes"

// statusShort is a status as a folded line names it: a rulebook status by
// the name players see, any other by its id.
func (b *builder) statusShort(id string) string {
	if name, ok := b.rulebookStatuses[id]; ok && name != "" {
		return said(name)
	}
	return quote(id)
}

// statusWords is a status as a sentence reads it: a rulebook status by the
// name players see with the id beside it (rpg-project#1654), any other by
// its id.
func (b *builder) statusWords(id string) string {
	if name, ok := b.rulebookStatuses[id]; ok {
		return said(name) + " (" + quote(id) + ")"
	}
	return quote(id)
}

// statusStatements is one statement per status the site names
// ([dungeonspec.Compiled].Statuses), in id order, at the first path it is
// named at.
func (b *builder) statusStatements() []Statement {
	if b.c == nil {
		return nil
	}
	out := make([]Statement, 0, len(b.c.Statuses))
	for _, n := range b.c.Statuses {
		if len(n.At) == 0 {
			continue
		}
		whose := "the world's list holds its words"
		if _, ok := b.rulebookStatuses[n.ID]; ok {
			whose = "it is the rulebook's"
		}
		paths := make([]string, len(n.At))
		for i, at := range n.At {
			paths[i] = quote(at)
		}
		s := fmt.Sprintf("The status %s is named by this site at %s; %s, and the host checks that the world has it before the site is launched.",
			b.statusWords(n.ID), strings.Join(paths, ", "), whose)
		out = append(out, b.fstmt(KindStatus, Subject{Kind: ConnStatus, ID: n.ID}, n.At[0], s,
			foldInfo{site: "the status " + quote(n.ID)}))
	}
	return out
}

// withWords is what a giving fills in of the status's holes (rpg-project#1932),
// as a clause: ", filling in `region` with `region-cells`", each hole in name
// order, a value read as its JSON. Empty when the giving fills in nothing.
func withWords(with map[string]any) string {
	if len(with) == 0 {
		return ""
	}
	holes := make([]string, 0, len(with))
	for _, k := range slices.Sorted(maps.Keys(with)) {
		v, ok := with[k].(string)
		if !ok {
			raw, err := json.Marshal(with[k])
			if err != nil {
				raw = []byte(fmt.Sprint(with[k]))
			}
			v = string(raw)
		}
		holes = append(holes, quote(k)+" with "+quote(v))
	}
	return ", filling in " + joinAnd(holes)
}

// RoleReceives is the role of a status grant's connection to who receives
// it: {who, <word>, receives, at: <status id>} (rpg-project#990).
const RoleReceives = "receives"

// statusGrantStatement says a row's `apply_status`: who receives the status,
// in plain words, and the status by name, with a connection to the status
// and one to the who-word that receives it.
func (b *builder) statusGrantStatement(g encounter.StatusGrant, lead, path string, t lineTarget, f foldInfo) Statement {
	name := b.statusShort(g.ID)
	who, short := receiverWords(g.To, t)
	// The ending written where it is given (rpg-project#1080): a clause between
	// the id's closing bracket and the full stop, and "for N rounds" folded.
	var until, foldedFor string
	if g.Until != nil {
		unit, passed := "rounds", "have"
		if g.Until.Rounds == 1 {
			unit, passed = "round", "has"
		}
		until = fmt.Sprintf(" until %d %s of world time %s passed, or sooner if one of the status's own endings comes first",
			g.Until.Rounds, unit, passed)
		foldedFor = fmt.Sprintf(" for %d %s", g.Until.Rounds, unit)
	}
	s := fmt.Sprintf("%s, %s is given the status %s%s%s. The rules apply it to them; a second giving does what the status's "+
		"`again` says.", lead, who, b.statusWords(g.ID), withWords(g.With), until)
	f.text = "gives " + short + " the status " + name + foldedFor
	return b.fstmt(KindLineGrant, t.about, path+".apply_status", s, f,
		Connection{Kind: ConnStatus, ID: g.ID, Role: RoleGives},
		Connection{Kind: ConnWho, ID: g.To, Role: RoleReceives, At: g.ID})
}

// receiverWords is who receives a status, in full and folded: the speaker
// (the one who did it, for a thing done) whether or not anyone sees them;
// the speaker's party the creature spoken to sees; or that creature.
func receiverWords(to string, t lineTarget) (full, short string) {
	switch to {
	case string(encounter.RecognitionSpeaker):
		if t.done {
			return "the one who did it, whether or not anyone sees them,", "the one who did it"
		}
		return "the speaker, whether or not anyone sees them,", "the speaker"
	case string(encounter.RecognitionPartyInSight):
		return fmt.Sprintf("each member of the speaker's party that %s sees at that moment (the speaker too, if seen)", t.name),
			"the speaker's side in its sight"
	case string(encounter.RecognitionSpokenTo):
		return fmt.Sprintf("the one the line is said to, %s,", t.name), "the one spoken to"
	}
	return fmt.Sprintf("%q (a word this build cannot say)", to), fmt.Sprintf("%q", to)
}
