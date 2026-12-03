// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// has_requirements.go is WHAT A RUNNING ENCOUNTER'S LINES REQUIRE A MEMBER TO
// HAVE (rpg-project#1448, #1465). A line may require an item or a sum
// ([TriggerHas]); the encounter never works it out, its host hands in which
// keys a member meets ([SpeakInput.Has]). To do that the host must know which
// keys the lines ask about, and a host holds the compiled site only at launch:
// a running encounter, and one loaded from its saved form, says it itself.

import (
	"slices"
	"sort"
	"strings"
)

// HasRequirement is one `has` requirement some line asks, for a host to
// answer: what it reads off a sheet.
type HasRequirement struct {
	// Key is what the host hands back, among the keys it meets, to a door
	// that weighs a line ([SpeakInput.Has], [Encounter.OptionsForHaving]).
	Key HasKey

	// Item is the item's id, for a requirement of an item; empty for a sum.
	Item string

	// Coins is the amount as written, "5 gp", for a requirement of a sum; the
	// host reads the unit and refuses one it does not know. Empty for an item.
	Coins string
}

// HasRequirementsIn is the distinct `has` requirements of lines, sorted by key,
// once each however many lines ask it: THE ONE PLACE the list is built, read
// by a compiled site and by a running encounter alike, so they cannot
// disagree. A `not` of a `has` asks the same key. A sum has a space in its key
// (`5 gp`) and an id has none: the compiler held both to it. Nil when no line
// asks.
func HasRequirementsIn(lines ...[]Option) []HasRequirement {
	seen := map[HasKey]bool{}
	var out []HasRequirement
	var visit func(t Trigger)
	visit = func(t Trigger) {
		switch v := t.(type) {
		case TriggerNot:
			visit(v.Inner)
		case TriggerHas:
			if seen[v.Key] {
				return
			}
			seen[v.Key] = true
			if strings.Contains(string(v.Key), " ") {
				out = append(out, HasRequirement{Key: v.Key, Coins: string(v.Key)})
			} else {
				out = append(out, HasRequirement{Key: v.Key, Item: string(v.Key)})
			}
		}
	}
	for _, options := range lines {
		for _, o := range options {
			for _, r := range o.Requires {
				visit(r)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })

	return out
}

// HasRequirements is the distinct `has` requirements of every line this
// encounter carries, sorted by key, an item or a sum each: the roster's
// lines, the lines of a member held in reserve, and the cell props' and placed
// props' — the same list a compiled site gives for the same site
// ([dungeonspec.Compiled.HasRequirements]), plus a joiner's lines and minus a
// leaver's. It reads only, and is cheap to call on every offer: it is worked
// out on the first call and kept, and the keep is dropped where the set of
// lines changes (a join, an arrival from reserve, an exit). The keep is not
// saved. Nil when no line asks.
func (e *Encounter) HasRequirements() []HasRequirement {
	if !e.hasKept {
		lines := make([][]Option, 0, len(e.members)+len(e.reserve)+len(e.field.props)+len(e.field.placed))
		for _, m := range e.members {
			lines = append(lines, m.Options)
		}
		for _, r := range e.reserve {
			lines = append(lines, r.record.Options)
		}
		for i := range e.field.props {
			lines = append(lines, e.field.props[i].Options)
		}
		for i := range e.field.placed {
			lines = append(lines, e.field.placed[i].options)
		}
		e.hasListed, e.hasKept = HasRequirementsIn(lines...), true
	}

	return slices.Clone(e.hasListed)
}

// forgetHasRequirements drops the kept list where the set of lines changes: a
// join, an arrival from reserve, an exit. The next read works it out again.
func (e *Encounter) forgetHasRequirements() {
	e.hasListed, e.hasKept = nil, false
}
