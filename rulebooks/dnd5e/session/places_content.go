// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// places_content.go is the content check's part for a site's places
// (rpg-project#1932, B4). The session judges only what needs the game: which
// statuses exist, and which are a place's ([status.Game.ForPlaces]). The
// footprint, the opens word, the count and every open_area/close_area
// naming a listed place are dungeonspec's, refused at compile.

// placesGame is the game a site's places are checked against: the rulebook,
// the world's list, and every block the site writes (a launch refuses one
// the list lacks, [refuseUnlisted]; a content check asks before the host
// has written them). A site block whose id
// the world has with other words is the world's check to refuse
// ([authoredRefusals]); the world's words stand here.
func placesGame(dungeon *dungeonspec.Compiled, world map[string]json.RawMessage) (*status.Game, error) {
	joined := maps.Clone(world)
	if joined == nil {
		joined = map[string]json.RawMessage{}
	}
	for _, a := range siteAuthored(dungeon) {
		if _, had := joined[a.ID]; !had && !isRulebookStatus(a.ID) {
			joined[a.ID] = a.Status
		}
	}
	return statusGameOf(joined)
}

// creatureGiving is one status the site gives a creature: by a line's or a
// state's row ([encounter.StatusGrant], at `statuses.<id>`), by a table
// game (`games.<game>.<id>`), or by a thing (`items.<item>`).
type creatureGiving struct {
	id, at string
}

// creatureGivings is every status the site gives a creature, once per id and
// path, rows first in id order, then table games, then things in item order.
func creatureGivings(dungeon *dungeonspec.Compiled, game *status.Game) []creatureGiving {
	var out []creatureGiving
	grants := siteStatusGrants(dungeon)
	for _, id := range sortedGrantIDs(grants) {
		out = append(out, creatureGiving{id: id, at: "statuses." + id})
	}
	games := map[string]creatureGiving{}
	for game, given := range gameStatusGivings(dungeon.GameTables) {
		at := "games." + game + "." + given.Status
		games[at] = creatureGiving{id: given.Status, at: at}
	}
	for _, at := range slices.Sorted(maps.Keys(games)) {
		out = append(out, games[at])
	}
	statusAbility := *refs.Actions.Status()
	items := siteItemGrants(dungeon)
	for _, item := range slices.Sorted(maps.Keys(items)) {
		grant := items[item]
		if _, rulebook := grant.Ref(); rulebook {
			continue
		}
		compiled, err := magicitems.Compile(&magicitems.CompileInput{ID: item, Authored: grant.Item, Statuses: game})
		if err != nil {
			continue // the item check refuses it ([CheckContent]).
		}
		for _, name := range slices.Sorted(maps.Keys(compiled.Description.Grants)) {
			g := compiled.Description.Grants[name]
			if g.Ability != statusAbility {
				continue
			}
			var params features.StatusParameters
			if err := json.Unmarshal(g.Parameters, &params); err != nil || params.ID == "" {
				continue
			}
			out = append(out, creatureGiving{id: params.ID, at: "items." + item})
		}
	}
	return out
}

// placeRefusals is every refusal a site's places draw from the game, each at
// its path: a place holding a status the game lacks (`areas[i].holds`); a
// place holding a creature's status, one that is not a place's
// (`areas[i].holds`); and a place's status given to a creature by a row, a
// state, a table game or a thing (where it is given, [creatureGiving]). A
// status the game has but cannot read (a world entry that does not
// compile) is the world's check's to refuse, and is not refused twice here.
//
// Errors: the game cannot be joined ([statusGameOf]).
func placeRefusals(dungeon *dungeonspec.Compiled, world map[string]json.RawMessage) ([]StatusRefusal, error) {
	game, err := placesGame(dungeon, world)
	if err != nil {
		return nil, err
	}
	var out []StatusRefusal
	for i, place := range dungeon.Field.Places {
		at := fmt.Sprintf("areas[%d].holds", i)
		if !game.Has(place.Holds) {
			out = append(out, StatusRefusal{StatusID: place.Holds, Path: at, Message: fmt.Sprintf(
				"place %q holds %q, and there is no status named %q in the rulebook or the world list", place.ID, place.Holds, place.Holds)})
			continue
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
	for _, given := range creatureGivings(dungeon, game) {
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
