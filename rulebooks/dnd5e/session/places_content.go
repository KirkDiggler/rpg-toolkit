// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// places_content.go is the content check's part for a site's places
// (rpg-project#1932, B4). The session judges only what needs the game: which
// statuses exist, and which are a place's ([status.Game.ForPlaces]). The
// footprint, the opens word, the count and every open_area/close_area
// naming a listed place are dungeonspec's, refused at compile.

// placesGame is the game a site's places are checked against: the rulebook
// and the world's list alone ([statusGameOf]). A site writes no status words
// (rpg-project#1932), so there is nothing of the site's to join.
func placesGame(world map[string]json.RawMessage) (*status.Game, error) {
	return statusGameOf(world)
}

// creatureGiving is one status the site gives a creature: by a line's or a
// state's `apply_status`, a table game's `give`, or a thing's `give`, at
// the path the site writes it.
type creatureGiving struct {
	id, at string
}

// creatureGivings is every status the site gives a creature, once per id
// and path, in id order and each id's paths sorted: the paths
// [dungeonspec.Compiled].Statuses names it at that are a giving (an
// `apply_status.status` or a `give.status`), never a read or a place's
// `holds`.
func creatureGivings(dungeon *dungeonspec.Compiled) []creatureGiving {
	var out []creatureGiving
	for _, named := range dungeon.Statuses {
		for _, at := range named.At {
			if strings.HasSuffix(at, ".apply_status.status") || strings.HasSuffix(at, ".give.status") {
				out = append(out, creatureGiving{id: named.ID, at: at})
			}
		}
	}
	return out
}

// placeRefusals is every refusal a site's places draw from the game, each at
// its path: a place holding a creature's status, one that is not a place's
// (`areas[i].holds`); and a place's status given to a creature by a row, a
// state, a table game or a thing (where it is given, [creatureGiving]). A
// status the game lacks is refused once, at its first path, by
// [unlistedRefusal]; one the game has but cannot read (a world entry that
// does not compile) is refused at its giving; neither is refused again here.
//
// Errors: the game cannot be joined ([statusGameOf]).
func placeRefusals(dungeon *dungeonspec.Compiled, world map[string]json.RawMessage) ([]StatusRefusal, error) {
	game, err := placesGame(world)
	if err != nil {
		return nil, err
	}
	var out []StatusRefusal
	for i, place := range dungeon.Field.Places {
		at := fmt.Sprintf("areas[%d].holds", i)
		if !game.Has(place.Holds) {
			continue // an unknown status is refused at its first path.
		}
		forPlaces, err := game.ForPlaces(place.Holds)
		if err != nil {
			continue
		}
		if !forPlaces {
			out = append(out, StatusRefusal{StatusID: place.Holds, Path: at, Message: fmt.Sprintf(
				"place %q holds %q, a status a creature is under; a place holds only a status that takes sight "+
					"away or acts on who stands in it (occupants, obscures)", place.ID, place.Holds)})
		}
	}
	for _, given := range creatureGivings(dungeon) {
		if !game.Has(given.id) {
			continue // an unknown giving is refused where it is written.
		}
		forPlaces, err := game.ForPlaces(given.id)
		if err != nil || !forPlaces {
			continue
		}
		out = append(out, StatusRefusal{StatusID: given.id, Path: given.at, Message: fmt.Sprintf(
			"%q is a place's status (it takes sight away or acts on who stands in it); a creature is never "+
				"given one: hold it in a place under `areas:`", given.id)})
	}
	return out, nil
}
