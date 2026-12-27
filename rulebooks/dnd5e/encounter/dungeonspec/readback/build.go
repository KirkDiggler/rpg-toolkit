// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"fmt"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// builder holds what every section reads: the authored spec (for paths and
// names), the compiled result (what will run) and the authored tree.
type builder struct {
	spec *dungeonspec.SingleRoomSpec

	// rulebookStatuses is the rulebook's readable statuses, said by their names.
	rulebookStatuses dungeonspec.RulebookStatusNames
	// tools is the rulebook's tool names, said for a way's tool.
	tools dungeonspec.ToolNames
	// itemNames is the rulebook's item names, said for a placed thing.
	itemNames dungeonspec.ItemNames
	c         *dungeonspec.Compiled
	doc       document

	names     map[string]string // member id → "Guard (gate-1)"
	monsters  map[string]*dungeonspec.MonsterPlacement
	declIndex map[string]int
	factions  map[string]int // faction id → index in factions[]

	// hubs collects every statement that grants, asks for, teaches or wakes
	// on a topic or a fact, for the hub sections.
	hubs []Statement

	// unsaid is what a section found it could not say.
	unsaid []Unsaid

	// bundleSaid is, for the folded form, where each bundle's rows (with
	// their parameters) were first said in full; routineNow is the routine
	// being said.
	bundleSaid map[string]string
	routineNow string

	// senders is who a list may answer to besides the world; nil is the world
	// only. listSender is the sender of the list being said ("" is the world's):
	// a row's words are asked of it ([builder.leafWords]).
	senders    encounter.SenderSet
	listSender encounter.SenderName

	// convCarriers is, by conversation, every carrier that uses it
	// (rpg-project#1025); convLines and convLinePaths are its compiled lines
	// and their authored paths, read off convFrom, the first carrier that
	// compiled them.
	convCarriers  map[string][]Connection
	convLines     map[string][]encounter.Option
	convLinePaths map[string][]string

	// lineOf is the connections a line's grants carry while its rows are
	// said: which line they are of, and which conversation it is written in.
	lineOf   []Connection
	convFrom map[string]string

	// doorHolders is, by door, every creature with a post on it, in the
	// order the file places them.
	doorHolders map[string][]string
}

func newBuilder(spec *dungeonspec.SingleRoomSpec, c *dungeonspec.Compiled, raw []byte) *builder {
	b := &builder{
		spec: spec, c: c, doc: newDocument(raw),
		names: map[string]string{}, monsters: map[string]*dungeonspec.MonsterPlacement{},
		declIndex: map[string]int{}, factions: map[string]int{},
		bundleSaid: map[string]string{}, doorHolders: map[string][]string{},
		convCarriers: map[string][]Connection{}, convLines: map[string][]encounter.Option{},
		convLinePaths: map[string][]string{}, convFrom: map[string]string{},
	}
	for i, f := range spec.Factions {
		b.factions[f.ID] = i
	}
	for i, d := range spec.Room.Gameplay.MonsterDeclarations {
		b.declIndex[d.ID] = i
		b.names[d.ID] = fmt.Sprintf("%s (%s)", b.kindName(d.Ref), d.ID)
	}
	for i := range c.Monsters {
		m := &c.Monsters[i]
		b.monsters[m.MemberID] = m
		if _, ok := b.names[m.MemberID]; !ok {
			b.names[m.MemberID] = fmt.Sprintf("%s (%s)", b.kindName(m.Ref), m.MemberID)
		}
	}
	for _, d := range spec.Room.Gameplay.MonsterDeclarations {
		m := b.monsters[d.ID]
		if m == nil {
			continue
		}
		for _, state := range sortedKeys(m.Posts) {
			door := b.unqualify(string(m.Posts[state].Door))
			if !contains(b.doorHolders[door], d.ID) {
				b.doorHolders[door] = append(b.doorHolders[door], d.ID)
			}
		}
	}
	b.indexConversations()
	return b
}

// kindName is the display name a ref gives a creature: the name of the
// stat block the file authors for it, else the ref's last word.
func (b *builder) kindName(ref string) string {
	id := ref[strings.LastIndex(ref, ":")+1:]
	if t, ok := b.spec.Templates[id]; ok && t.Name != "" {
		return t.Name
	}
	return capitalize(id)
}

// creature is a member's display name with its id.
func (b *builder) creature(id string) string {
	if n, ok := b.names[id]; ok {
		return n
	}
	return quote(id)
}

// shortName is the folded form's name for a member: its kind in lower case
// with "the" ("the guard", "the guard captain").
func (b *builder) shortName(id string) string {
	n, ok := b.names[id]
	if !ok {
		return quote(id)
	}
	if i := strings.LastIndex(n, " ("); i > 0 {
		n = n[:i]
	}
	n = strings.TrimPrefix(n, "The ")
	return "the " + strings.ToLower(n)
}

// creatures names several members.
func (b *builder) creatures(ids []string) string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = b.creature(id)
	}
	return joinAnd(out)
}

// unqualify strips the site key a compiled id carries (`key/door`).
func (b *builder) unqualify(id string) string {
	return strings.TrimPrefix(id, b.c.Key+"/")
}

// regionAt is the authored region whose rows hold the axial cell, and its
// display words.
func (b *builder) regionAt(q, r int) string {
	if id := b.specRegionAt(q, r); id != "" {
		return b.regionWords(id)
	}
	return "no authored region"
}

// regionName is a region's name alone, for the folded form.
func (b *builder) regionName(id string) string {
	for _, reg := range b.spec.Room.Gameplay.Regions {
		if reg.ID == id {
			return reg.Name
		}
	}
	return quote(id)
}

// regionWords is a region's name with its id.
func (b *builder) regionWords(id string) string {
	for _, reg := range b.spec.Room.Gameplay.Regions {
		if reg.ID == id {
			return fmt.Sprintf("%s (%s)", reg.Name, reg.ID)
		}
	}
	return quote(id)
}

// stmt makes a statement and, when it touches a topic or a fact, keeps it
// for that hub.
func (b *builder) stmt(kind Kind, about Subject, path, sentence string, conns ...Connection) Statement {
	return b.fstmt(kind, about, path, sentence, foldInfo{}, conns...)
}

// dedupe drops repeated connections, keeping the first.
func dedupe(conns []Connection) []Connection {
	if len(conns) == 0 {
		return nil
	}
	seen := map[Connection]bool{}
	out := make([]Connection, 0, len(conns))
	for _, c := range conns {
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// build says the whole encounter.
func (b *builder) build() *ReadBack {
	rb := &ReadBack{Key: b.c.Key, Name: b.spec.Room.Name}
	rb.Sections = append(rb.Sections,
		Section{Title: "The place", Groups: b.place()},
		Section{Title: "Sides", Groups: b.sides()},
		Section{Title: "Creatures", Groups: b.creatureGroups()},
		Section{Title: "Conversations", Groups: b.sharedLineGroups()},
		Section{Title: "Routines", Groups: b.routines()},
	)
	// THE JOINS, under the place but said last of the sections above: a
	// passage is read off the rows that relocate, which the creatures', the
	// props' and the sides' lines say (rpg-project#971).
	place := &rb.Sections[0]
	joins := b.joins(rb.Statements())
	place.Groups = append(place.Groups[:1], append([]Group{joins}, place.Groups[1:]...)...)
	// The hubs last, from every statement above that touches them.
	said := rb.Statements()
	rb.Sections = append(rb.Sections,
		Section{Title: "Topics", Groups: b.hubGroups("topic")},
		Section{Title: "Facts", Groups: b.hubGroups("fact")},
		Section{Title: "Records", Groups: b.threadGroups("record", said)},
		Section{Title: "Secrets", Groups: b.threadGroups("concealment", said)},
	)
	rb.NotYetSaid = b.notYetSaid()
	return rb
}

// sortedKeys is a map's keys in order.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// statesInOrder is a recipe's states, the initial one first, then by name.
func statesInOrder(r machine.Recipe) []string {
	out := []string{}
	if _, ok := r.States[r.Initial]; ok {
		out = append(out, r.Initial)
	}
	for _, s := range sortedKeys(r.States) {
		if s != r.Initial {
			out = append(out, s)
		}
	}
	return out
}
