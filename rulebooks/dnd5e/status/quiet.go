// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
)

// quiet.go is the one place that decides whether a player is told of a
// held status (rpg-project#2066): the status declares it, as it is
// written ("told": "never"), and [Game.Quiet] reads the declaration.

// Telling is what a status declares of being told: [ToldNever], or empty
// for a status that is listed and told as every status is.
type Telling string

// ToldNever is a status no player is ever told of: no sheet lists it, no
// row says it, no giving or ending of it is told ([Game.Quiet]). It is
// held, and a when asks it of a target ([TargetHolds]) as any status. It
// answers nothing ([Decode] refuses an answer on it): what it answered
// would change a roll or a sheet with no row to say why. The records a
// compiled status writes beside it (its keeper's record, its group's and
// its place's marker) declare it; so do the rulebook statuses in
// [untoldStatuses]; an author writes it as told: never.
const ToldNever Telling = "never"

// untoldStatuses is the rulebook statuses that declare [ToldNever], by id,
// written beside them as [refusedWords] are: yet_to_act, which is how the
// game knows a target has taken no turn, and nothing a creature is under.
var untoldStatuses = map[string]Telling{
	standardYetToAct.Name: ToldNever,
}

// Quiet is whether a player is told of the status id: true when the status
// g has under id declares [ToldNever]. Every door that lists or tells a
// held status asks it: a sheet's rows ([Game.View]), a moment's rows
// ([Game.Rows]), a host's list of givings and endings.
//
// An id g does not have is quiet only when it names a compiled record
// ([KeptStatusOf], [TouchedStatusOf], [GroupOf]) whose world entry has left
// the list: such an id is written by the compiler alone, beside an entry
// it declares [ToldNever] for (no author may take the name: [CheckWorld]
// and [CompileStatus] refuse it), so the reserved name is what is left of
// the declaration. Any other id g does not have is told, as gone
// ([InertGone]).
func (g *Game) Quiet(id string) bool {
	t, ok, _ := g.lookup(id)
	if ok && t != nil {
		return t.quiet
	}
	if ok {
		// A world entry that does not compile: told, as the refusal it is.
		return false
	}
	_, kept := KeptStatusOf(id)
	_, touched := TouchedStatusOf(id)
	_, group := GroupOf(id)
	return kept || touched || group
}

// AsksHolding is every status id a status of g asks the target holds
// ([TargetHolds]), in order, each once; nil when none asks. It is what an
// event's facts answer for ([TargetHoldsFacts]): the rulebook's statuses
// and every entry on g's world list, each compiled to be read. An entry
// that does not compile asks nothing: it cannot be given.
func (g *Game) AsksHolding() []string {
	asks := map[string]bool{}
	for _, t := range g.written {
		for _, id := range t.asks {
			asks[id] = true
		}
	}
	if g.world != nil {
		for _, id := range slices.Sorted(maps.Keys(g.world.words)) {
			for _, at := range g.world.ids(id) {
				t, ok, err := g.lookup(at)
				if !ok || err != nil {
					continue
				}
				for _, asked := range t.asks {
					asks[asked] = true
				}
			}
		}
	}
	if len(asks) == 0 {
		return nil
	}
	return slices.Sorted(maps.Keys(asks))
}

// declarations is whether text declares [ToldNever], and every id its
// whens ask the target holds ([asksOf]). Text that does not read declares
// nothing.
func declarations(text json.RawMessage) (bool, []string) {
	var w written
	if err := json.Unmarshal(text, &w); err != nil {
		return false, nil
	}
	return w.Told == ToldNever, asksOf(w)
}

// QuietRefusalWords are the words a refused giving is told in when the
// status that refuses it is one no player is told of ([Game.RefusesGiving]):
// they name nothing. A host or a log tells a quiet refusal apart by them.
const QuietRefusalWords = "it cannot be given now"

// ErrQuiet is a door asked to word a status no player is told of
// ([Game.Quiet]): its ending ([Game.EndedWords]) or what it does
// ([Game.SayGiven]). A host asks Quiet first and words nothing.
var ErrQuiet = errors.New("status: no player is told of it")
