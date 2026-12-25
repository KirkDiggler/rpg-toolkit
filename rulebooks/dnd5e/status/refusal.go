// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// refusedWords are the rulebook's own words for a second giving refused
// (written beside each status's text as "refused" when a game is built,
// as an author's when_refused is compiled),
// where a status has words of its own: the old features' ("already
// raging", features/rage.go; "already attacking recklessly",
// features/reckless_attack.go), and the dice a creature holds one of at a
// time: inspired's, guided's and resistance's. Every other refused status is refused as
// "already holding " and its title as written ("already holding Pack
// Tactics"), which reads for any title, a noun's as well as a state's.
var refusedWords = map[string]string{
	"raging":          "already raging",
	"reckless_attack": "already attacking recklessly",
	"inspired":        "already inspired",
	"guided":          "already guided",
	"resistance":      "already holding a Resistance die",
}

// againRead is what [Game.AgainOf] and [Game.RefusesGiving] read of a
// status as it is written.
type againRead struct {
	Title    string        `json:"title"`
	Again    effects.Again `json:"again"`
	Fleeting bool          `json:"fleeting"`
	Refused  string        `json:"refused"`
}

// againOf reads id's title, again and fleeting from the game.
func (g *Game) againOf(id string) (againRead, error) {
	text, ok, err := g.lookup(id)
	switch {
	case err != nil:
		return againRead{}, err
	case !ok:
		return againRead{}, fmt.Errorf("status: the game has no status %q", id)
	}
	var read againRead
	if err := json.Unmarshal(text, &read); err != nil {
		return againRead{}, fmt.Errorf("status %q: %w", id, err)
	}
	return read, nil
}

// AgainOf is what a second giving of the status id does, as the status
// says ([effects.Again]): ignore ("refused", [AgainRefused]), replace
// ("starts over"), stack ("stacks") or overlap ("one applies"). A door
// reads it to know whether a giving to a holder starts over. It fails on
// an id the game does not have.
func (g *Game) AgainOf(id string) (effects.Again, error) {
	read, err := g.againOf(id)
	if err != nil {
		return "", err
	}
	return read.Again, nil
}

// RefusesGiving is the one rule for a second giving a door refuses: giving
// the status id to a creature that holds held (its saved statuses) is
// refused when the status's again is "refused" ([effects.Ignore]) and the
// creature already holds one of that id, whoever gave it. It returns the
// words the refusal is told in: the status's own where it has them (the
// rulebook's, "already raging", or an author's when_refused), else "already holding " and its title as
// written ("already holding Bull's Strength"), else "already holding " and
// its id.
//
// A door a player chose (an ability, a thing used, a cast) asks it BEFORE
// anything is paid and refuses in those words. A giving nobody chose (a
// status's own apply step, a hit's rider, a creature's state, a grant at
// creation) does not ask: the leaf's ignore gives it nothing, silently.
// A fleeting status is never held and is never refused; nor is one whose
// again is anything else, since its second giving is a giving.
//
// It fails on an id the game does not have, and on a status whose written
// form does not read.
func (g *Game) RefusesGiving(held []Data, id string) (string, bool, error) {
	read, err := g.againOf(id)
	if err != nil {
		return "", false, err
	}
	if read.Fleeting || read.Again != effects.Ignore {
		return "", false, nil
	}
	if _, holds := Find(held, id); !holds {
		return "", false, nil
	}
	if read.Refused != "" {
		return read.Refused, true, nil
	}
	if read.Title != "" {
		return "already holding " + read.Title, true, nil
	}
	return "already holding " + id, true, nil
}
