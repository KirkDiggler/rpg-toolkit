// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// COMPILE-TIME PROOF that the one sheet seam answers the composition's sight
// question as well as its sheet question (sheets.go).
var _ encounter.Sight = sheetSeam{}

// Sight reports how far each member can see, in cells — asked of each
// member's own sheet through [combat.SightHolder], converted once via
// encounter.CellsFromFeet (rpg-project#538, R6, R12).
//
// THE DEFAULT IS THE SHEET'S, NOT OURS. A character answers from its race
// table and a monster from its stat block's senses; a sheet that states no
// range answers the rulebook's stated default itself ([combat.DefaultSightFeet]),
// so silence means the same for both kinds and this seam holds no number of
// its own. A world NPC's content states no senses at all and is not a
// combatant sheet the rulebook can load, so it is answered the same stated
// default directly — the rulebook's number, read from the rulebook.
//
// A MEMBER THE VERB HOLDS NO SHEET FOR IS REFUSED, never answered with a
// default. A default applied to a missing row is a sight range nobody stated
// for a member nobody can read, and the percept it builds would be a guess
// dressed as a fact.
//
// READ ONCE PER VERB, FORGOTTEN ON WRITE (rpg-project#892's rule, its
// [sheetFactsMemo]): the encounter asks every member's range on every step
// a witness may see (rpg-toolkit#3267), and a range changes only when the
// member's sheet or a status on it is written, which forgets it.
//
// A SHEET sees as far as its statuses leave it ([status.SheetRead.SightFeet]
// over the sheet's own range): nowhere when one takes noticing away.
//
// STILL LOS-BOUNDED: this answers RANGE alone. The composition's own
// rebuildPercepts walls off anything a wall or door blocks.
func (s sheetSeam) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		feet, err := s.facts.sightFeet(id, s.sightFeetOf)
		if err != nil {
			return nil, err
		}
		out[id] = encounter.CellsFromFeet(feet)
	}

	return out, nil
}

// sightFeetOf asks one member's sheet how far it sees, in feet.
func (s sheetSeam) sightFeetOf(id encounter.MemberID) (int, error) {
	held, err := s.sheetOf(id)
	if err != nil {
		return 0, err
	}

	game, err := standingSeam(s).statusGame()
	if err != nil {
		return 0, err
	}
	switch {
	case held.character != nil:
		loaded, loadErr := playCharacter(s.ctx, held.character, game)
		if loadErr != nil {
			return 0, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, loadErr)
		}
		read, readErr := readStatuses(game, held.character.Statuses, loaded.SheetFacts())
		if readErr != nil {
			return 0, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, readErr)
		}
		return read.read.SightFeet(loaded.SightFeet()), nil
	case held.monster != nil:
		loaded, loadErr := playMonster(s.ctx, held.monster, game)
		if loadErr != nil {
			return 0, fmt.Errorf("monster %q: %w", id, loadErr)
		}
		read, readErr := readStatuses(game, held.monster.Statuses, loaded.SheetFacts())
		if readErr != nil {
			return 0, fmt.Errorf("monster %q: %w: %v", id, ErrBadNPC, readErr)
		}
		return read.read.SightFeet(loaded.SightFeet()), nil
	default:
		// A placed world NPC: its content states no senses (sheetOf found
		// its record, so this is a sheet that states none, not a missing one).
		return combat.DefaultSightFeet, nil
	}
}

// COMPILE-TIME PROOF that the sheet seam also answers the second half of the
// sight question: how each standing place bears on it.
var _ encounter.Veils = sheetSeam{}

// Veils reports how each standing place bears on sight and how many feet of
// it each member sees through, read by the rules over what the place holds
// and what each member holds ([status.ReadVeils], rpg-project#1932).
//
// THE SESSION READS NOTHING ITSELF. A place's statuses are the session's
// ([SessionData.Places]); whether they veil sight, and what in a member's
// statuses counters which veil and how far, is the rules' answer.
//
// EVERY PLACE THE SESSION KNOWS, IT SPEAKS FOR (rpg-project#2050). A place it
// holds statuses for is read over them; one that holds nothing veils
// nothing. A place standing from launch is given its status before the
// launch's one look ([Manager.giveLaunchPlaces]), so it is read like any
// other. A place it cannot read is UNSAID ([encounter.PlaceVeil.Unsaid]): an area the legacy
// path opened (it gives its place no status and authors no hold), or any
// place while statuses are not live. The encounter reads an unsaid place as
// veiling everyone for what an observer is shown, and as unknown for a rule.
// A member read from its conditions holds no status that counters a veil,
// and sees nothing through one.
//
// Errors: the game cannot be built; a member's sheet cannot be read
// ([sheetSeam.sheetOf]'s refusals); a status the rules cannot load or read
// with no facts, naming the holder.
func (s sheetSeam) Veils(members []encounter.MemberID, places []string) (map[string]encounter.PlaceVeil, error) {
	game, err := standingSeam(s).statusGame()
	if err != nil {
		return nil, err
	}
	out := make(map[string]encounter.PlaceVeil, len(places))
	held := map[string]status.Held{}
	for _, id := range places {
		saved, ok := s.placeStatuses(id)
		if game == nil || !ok {
			out[id] = encounter.PlaceVeil{Unsaid: true}
			continue
		}
		loaded, loadErr := game.LoadHeld(saved)
		if loadErr != nil {
			return nil, fmt.Errorf("place %q: %w: %v", id, ErrInvalidSession, loadErr)
		}
		held[id] = loaded
	}
	if len(held) == 0 {
		return out, nil
	}
	observers := make(map[string]status.Held, len(members))
	for _, id := range members {
		observer, heldErr := s.sightStatusesOf(game, id)
		if heldErr != nil {
			return nil, heldErr
		}
		observers[string(id)] = observer
	}
	veils, err := status.ReadVeils(observers, held)
	if err != nil {
		return nil, fmt.Errorf("veils: %w: %v", ErrInvalidSession, err)
	}
	for id := range held {
		_, veiled := veils.Through("", id)
		answer := encounter.PlaceVeil{Veiled: veiled, Feet: map[encounter.MemberID]int{}}
		for _, m := range members {
			if feet, _ := veils.Through(string(m), id); feet > 0 {
				answer.Feet[m] = feet
			}
		}
		out[id] = answer
	}
	return out, nil
}

// placeStatuses is what place id holds as the session saved it, and whether
// the session holds statuses for it at all.
func (s sheetSeam) placeStatuses(id string) ([]status.Data, bool) {
	if s.data == nil {
		return nil, false
	}
	saved, ok := s.data.Places[id]
	return saved, ok
}

// sightStatusesOf is what member holds, loaded, for the rules to read what
// counters a veil: nil for a world NPC, whose content holds no statuses.
func (s sheetSeam) sightStatusesOf(game *status.Game, id encounter.MemberID) (status.Held, error) {
	sheet, err := s.sheetOf(id)
	if err != nil {
		return nil, err
	}
	var saved []status.Data
	switch {
	case sheet.character != nil:
		saved = sheet.character.Statuses
	case sheet.monster != nil:
		saved = sheet.monster.Statuses
	default:
		return nil, nil
	}
	loaded, err := game.LoadHeld(saved)
	if err != nil {
		return nil, fmt.Errorf("member %q: %w: %v", id, ErrInvalidSession, err)
	}
	return loaded, nil
}
