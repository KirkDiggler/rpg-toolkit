// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// castle_gate_roll_kept_test.go holds the castle scene's stored moment,
// restored into fresh stores by the tests that start from one.

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// castleStores is one stored moment of a castle scene.
type castleStores struct {
	sessions   map[string]*session.SessionData
	encounters map[string]*encounter.EncounterData
	characters map[string]*character.Data
	seats      map[string]session.SeatData
}

// restoreInto copies stored stores into a castle's fresh fakes.
func restoreInto(c *freeRoamCastle, from castleStores) error {
	for id, data := range from.sessions {
		copied, err := copyOf(data)
		if err != nil {
			return err
		}
		c.sessions.byID[id] = copied
	}
	for id, data := range from.encounters {
		copied, err := copyOf(data)
		if err != nil {
			return err
		}
		c.encounters.byID[id] = copied
	}
	for id, data := range from.characters {
		copied, err := copyOf(data)
		if err != nil {
			return err
		}
		c.characters.byID[id] = copied
	}
	for id, data := range from.seats {
		c.seats.byID[id] = data
	}
	return nil
}
