// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// sheetFactsMemo is one verb's sheet facts, each member's read at most once
// (rpg-toolkit#2493).
//
// The encounter asks for every member's sheet facts on its hot path — in the
// castle, every creature that walks in a world round asks — and a read is a
// repository read and a load of the sheet with its held effects. Within one
// verb the sheet does not change unless the verb writes it, so the second ask
// is answered from the first.
//
// # Nothing survives the verb, nothing is saved
//
// [Manager.standingFor] builds a new memo for every verb (S1, S4), exactly as
// it builds the [participationMemo] beside it, and nothing here is written
// anywhere. What follows from a creature's effects is still worked out when
// read (rpg-project#990 comment 7034098169): this keeps one verb from
// working it out twice from the same sheet.
//
// # A sheet written is a sheet re-read
//
// The memo forgets a member at every write of its sheet, through the only two
// doors a verb writes sheets by:
//   - a character record, through the verb's [sheetStore] save, which every
//     character write passes (TestOnlyTheStoreCallsTheCharacterRepository) and
//     which reports into [writeScope.noteSheetTouched], fenced or not;
//   - a monster record, through [writeScope.replaceMonsterSheet].
//
// A hold given by a line, ended by a fight's start or by leaving the run is a
// sheet written through one of them, so the next ask reads it afresh. A read
// that failed is not kept.
//
// A continued walk (a Move that answers before the world runs) keeps its
// memo across the wait for the host, which is safe only because it holds the
// session guard for that whole time: a host writing a record outside the SDK
// in between would break it, as it already breaks the participation memo.
//
// The sneaker's halved speed is NOT here: it is asked of the live encounter
// at every read ([sheetSeam.factsOf]).
type sheetFactsMemo struct {
	kept map[encounter.MemberID]encounter.SheetFacts

	// sight is each member's sight range in feet, as [sheetSeam.Sight] read
	// it: the encounter asks every member's on every step a witness may see
	// (rpg-toolkit#3267), and a range changes only when the sheet or a
	// status on it is written, which forgets it with the facts.
	sight map[encounter.MemberID]int

	// games builds the verb's game ([Manager.statusesGame]); nil builds
	// none, and the verb has no game.
	games func(context.Context, *SessionData) (*status.Game, error)

	// game is the verb's game of statuses, which a sheet's facts are read
	// with: built by games at the first read ([standingSeam.statusGame]) and
	// kept for the verb. Nil until then, and while statuses are not live.
	game *status.Game
}

// newSheetFactsMemo returns an empty memo for one verb, whose game games
// builds (nil: no game).
func newSheetFactsMemo(games func(context.Context, *SessionData) (*status.Game, error)) *sheetFactsMemo {
	return &sheetFactsMemo{
		kept: make(map[encounter.MemberID]encounter.SheetFacts), sight: make(map[encounter.MemberID]int), games: games,
	}
}

// read answers id's facts from the memo, or reads them with fresh and keeps
// them. A nil memo keeps nothing. The caller gets its own copy of the lists.
func (m *sheetFactsMemo) read(
	id encounter.MemberID, fresh func(encounter.MemberID) (encounter.SheetFacts, error),
) (encounter.SheetFacts, error) {
	if m != nil {
		if kept, ok := m.kept[id]; ok {
			return copyFacts(kept), nil
		}
	}
	facts, err := fresh(id)
	if err != nil {
		return encounter.SheetFacts{}, err
	}
	if m != nil {
		m.kept[id] = copyFacts(facts)
	}
	return facts, nil
}

// sightFeet answers id's sight range from the memo, or reads it with fresh
// and keeps it. A nil memo keeps nothing; a failed read is not kept.
func (m *sheetFactsMemo) sightFeet(id encounter.MemberID, fresh func(encounter.MemberID) (int, error)) (int, error) {
	if m != nil {
		if feet, ok := m.sight[id]; ok {
			return feet, nil
		}
	}
	feet, err := fresh(id)
	if err != nil {
		return 0, err
	}
	if m != nil {
		m.sight[id] = feet
	}
	return feet, nil
}

// forget drops what the memo holds for id, its facts and its sight, after
// its sheet was written.
func (m *sheetFactsMemo) forget(id string) {
	if m == nil {
		return
	}
	delete(m.kept, encounter.MemberID(id))
	delete(m.sight, encounter.MemberID(id))
}

// copyFacts is facts with its lists copied.
func copyFacts(facts encounter.SheetFacts) encounter.SheetFacts {
	facts.Actions = slices.Clone(facts.Actions)
	facts.CannotMove = slices.Clone(facts.CannotMove)
	facts.CannotSpeak = slices.Clone(facts.CannotSpeak)
	facts.CannotAct = slices.Clone(facts.CannotAct)
	facts.CannotNotice = slices.Clone(facts.CannotNotice)
	return facts
}
