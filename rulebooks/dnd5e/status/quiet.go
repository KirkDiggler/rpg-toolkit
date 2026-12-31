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
// g has under id declares [ToldNever]. A door that tells of a status by
// its id asks it: a host's list of givings and endings, a refusal's words.
//
// Quiet asks the game, by id alone; a door holding the copy asks
// [Game.QuietHeld], which also hears what the copy carries when its entry
// is gone or broken. An id g does not have is quiet only when it names a
// compiled record whose world entry has left the list ([recordName]): the
// reserved name is what is left of the declaration for a door with no
// copy (an id-only ending's words, a host with only an id). Any other id
// g does not have is told, as gone ([InertGone]).
func (g *Game) Quiet(id string) bool {
	t, ok, _ := g.lookup(id)
	if ok && t != nil {
		return t.quiet
	}
	if ok {
		// A world entry that does not compile: told, as the refusal it is.
		return false
	}
	return recordName(id)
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

// toldNeverMark is the mark every copy of a status that declares
// [ToldNever] carries ([TellingOf]): the copy's own word that no player is
// told of it, as its Title is its own name. The leaf's Status has no field
// for it, so it rides in Marks, as a giver's reach does ([ReachPrefix]):
// saved in [Data.Marks] and put back by every load, inert loads included.
// A giving writes it from the status as written; a load that plays drops
// the saved one and lets the giving write it again, so the live entry
// decides, as it decides the live title.
const toldNeverMark = "told never"

// TellingOf is what the held copy st carries of being told: [ToldNever]
// when it is a copy of a status that declared it when it was given or
// saved, and empty otherwise (a copy saved before copies carried it
// included). It is what a host hands [Game.EndedWords] for a copy loaded
// inert, whose entry may no longer say.
func TellingOf(st Status) Telling {
	if st.Marks[toldNeverMark] {
		return ToldNever
	}
	return ""
}

// QuietHeld is whether a player is told of st, a held copy: [Game.Quiet]
// of its id while its entry plays it (a copy that plays, or one loaded
// inert as changed, whose entry compiles and is read live, title and
// all), and otherwise what the copy carries ([TellingOf]): a copy whose
// entry left the world's list, stopped compiling, or lost its name to the
// rulebook keeps its quietness as it keeps its title. A gone copy of a
// compiled record is quiet by its reserved name too, which a record saved
// before copies carried their quietness still has. Every door that lists
// or tells a held copy asks it: [Game.View], [Game.Rows].
func (g *Game) QuietHeld(st Status) bool {
	why, inert := InertOf(st)
	switch {
	case !inert || why == InertChanged:
		return g.Quiet(st.Name)
	case TellingOf(st) == ToldNever:
		return true
	}
	return why == InertGone && recordName(st.Name)
}

// recordName is whether id is a compiled record's ([KeptStatusOf],
// [TouchedStatusOf], [GroupOf]): a name no author may take ([CheckWorld]
// and [CompileStatus] refuse it), written by the compiler alone beside an
// entry it declares [ToldNever] for.
func recordName(id string) bool {
	_, kept := KeptStatusOf(id)
	_, touched := TouchedStatusOf(id)
	_, group := GroupOf(id)
	return kept || touched || group
}
