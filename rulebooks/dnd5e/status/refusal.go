// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// refusedWords are the rulebook's own words for a second giving refused
// (written beside each status's text as "refused" when a game is built,
// as an author's when_refused is compiled),
// where a status has words of its own: the old features' ("already
// raging", features/rage.go; "already attacking recklessly",
// features/reckless_attack.go), and the dice a creature holds one of at a
// time: inspired's, guided's and resistance's; and Sanctuary's cooldown,
// told for the sanctuary it stops as for itself. Every other refused status is refused as
// "already holding " and its title as written ("already holding Pack
// Tactics"), which reads for any title, a noun's as well as a state's.
var refusedWords = map[string]string{
	"raging":           "already raging",
	"reckless_attack":  "already attacking recklessly",
	"inspired":         "already inspired",
	"guided":           "already guided",
	"resistance":       "already holding a Resistance die",
	"sanctuary_immune": "cannot receive another Sanctuary yet",
}

// againRead is what [Game.AgainOf] and [Game.RefusesGiving] read of a
// status as it is written.
type againRead struct {
	Title    string        `json:"title"`
	Again    effects.Again `json:"again"`
	Fleeting bool          `json:"fleeting"`
	Refused  string        `json:"refused"`
	// Effects is each effect's On, for [Game.hearsGiven].
	Effects []struct {
		On []effects.Subject `json:"on"`
	} `json:"effects"`
}

// againOf reads id's title, again and fleeting from the game. An id the
// game does not have is refused as [Game.Give] refuses it: in the world
// list's words, [ErrNotInGame] to errors.Is.
func (g *Game) againOf(id string) (againRead, error) {
	t, ok, err := g.lookup(id)
	switch {
	case err != nil:
		return againRead{}, err
	case !ok:
		return againRead{}, errNotOnTheList{id: id}
	}
	var read againRead
	if err := json.Unmarshal(t.text, &read); err != nil {
		return againRead{}, fmt.Errorf("status %q: %w", id, err)
	}
	return read, nil
}

// AgainOf is what a second giving of the status id does, as the status
// says ([effects.Again]): ignore ("refused", [AgainRefused]), replace
// ("starts over"), stack ("stacks"), overlap ("one applies") or deepen
// (the held copy's count goes up; exhaustion's level). No author's word
// writes deepen yet: only a rulebook status says it. A door reads it to
// know whether a giving to a holder starts over or deepens. It fails on
// an id the game does not have.
func (g *Game) AgainOf(id string) (effects.Again, error) {
	read, err := g.againOf(id)
	if err != nil {
		return "", err
	}
	return read.Again, nil
}

// RefusesGiving is the one rule for a giving a door refuses: giving the
// status id to a creature that holds held (its saved statuses) is refused
// when either
//
//   - the status's again is "refused" ([effects.Ignore]) and the creature
//     already holds one of that id, whoever gave it; or
//   - a status the creature holds stops the giving: asked [Given] with
//     only [FacetStatus] id, it answers a [Stop] (sanctuary_immune stops
//     a sanctuary). A Stop whose When needs a fact the door does not
//     know (the giver) does not refuse here; it still stops the giving
//     when the courier asks Given with every fact.
//
// The first is the second written on the status about itself: a status
// that refuses another of its own id. Both are read here so that a door
// has one question to ask.
//
// It returns the words the refusal is told in: [QuietRefusalWords] when
// the refusing status is one no player is told of ([Game.Quiet]), which
// name nothing (the refusal still happens: the door takes no price for a
// giving its holder would ignore); else the refusing status's own
// where it has them (the rulebook's, "already raging", or an author's
// when_refused), else "already holding " and its title as written
// ("already holding Bull's Strength"), else "already holding " and its
// id. For a held status that stops the giving, the refusing status is the
// held one ("cannot receive another Sanctuary yet").
//
// A door a player chose (an ability, a thing used, a cast, a target
// offered) asks it BEFORE anything is paid and refuses in those words. A
// giving nobody chose (a status's own apply step, a hit's rider, a
// creature's state, a grant at creation) does not ask: the leaf's ignore
// gives it nothing, silently, and a holder's Stop stops it where it is
// given. A fleeting status is never held and is never refused for its own
// again; nor is one whose again is anything else, since its second giving
// is a giving: a deepening status (exhaustion) given to a holder deepens
// the held copy and is never refused for being held. Each can still be
// stopped by a status the creature holds.
//
// It fails on an id the game does not have, on a status whose written
// form does not read, and on a held status that listens for Given and
// does not load ([Game.Load]).
func (g *Game) RefusesGiving(held []Data, id string) (string, bool, error) {
	read, err := g.againOf(id)
	if err != nil {
		return "", false, err
	}
	if _, holds := Find(held, id); holds && !read.Fleeting && read.Again == effects.Ignore {
		return g.refusalWords(id, read), true, nil
	}
	given := effects.Event{Subject: Given, Facts: effects.Facts{FacetStatus: effects.Value(id)}}
	for _, d := range held {
		stopper, hears := g.hearsGiven(d.ID)
		if !hears {
			continue
		}
		out, err := g.Load(&LoadInput{Saved: d})
		if err != nil {
			return "", false, fmt.Errorf("status: held status %q does not load: %w", d.ID, err)
		}
		if _, dos, _ := (Held{out.Status}).Preview(given); len(Of[Stop](dos)) > 0 {
			return g.refusalWords(d.ID, stopper), true, nil
		}
	}
	return "", false, nil
}

// hearsGiven is what [Game.RefusesGiving] reads of the held status id as
// written, and whether any of its effects listens for [Given]: only such a
// status can stop a giving, so no other held status is loaded to be asked.
// A status the game does not have, or whose text does not read, loads
// inert ([Game.Load]) and stops nothing.
func (g *Game) hearsGiven(id string) (againRead, bool) {
	read, err := g.againOf(id)
	if err != nil {
		return againRead{}, false
	}
	for _, e := range read.Effects {
		if slices.Contains(e.On, Given) {
			return read, true
		}
	}
	return againRead{}, false
}

// refusalWords are the words a refusal by the status id, read as read,
// is told in ([Game.RefusesGiving]): [QuietRefusalWords] for a status no
// player is told of ([Game.Quiet]), which name nothing.
func (g *Game) refusalWords(id string, read againRead) string {
	switch {
	case g.Quiet(id):
		return QuietRefusalWords
	case read.Refused != "":
		return read.Refused
	case read.Title != "":
		return "already holding " + read.Title
	}
	return "already holding " + NameOf(id)
}
