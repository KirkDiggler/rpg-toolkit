// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
)

// THE WORLD'S LIST OF STATUSES (rpg-project#1932).
//
// A game's statuses come from two lists, joined by id in the root
// ([status.RulebookGame], [status.Game.WithWorld]): the rulebook's, never
// saved, a fix reaching every game; and the WORLD'S, the statuses an author
// made, handed in by the host on every verb and never saved, so an edit to
// it reaches running games. A site writes no status words: it names a
// status by id where it gives, holds or reads it (rpg-project#1932).
//
// The session's part is the seam and nothing else: it reads the world id
// saved on the session ([SessionData.World]), asks the host's
// [WorldStatusRepository] once per verb, and hands the author's words to the
// root. It compiles nothing ahead, decides nothing and writes nothing: the
// list is the host's, and so is every write to it.
//
// WHAT THE HOST DOES: it owns a list keyed by world id
// ([Config.WorldStatuses], required); it judges an entry's words when it
// writes them ([status.CheckWorld]); and it names the world at Launch
// ([LaunchInput.World], required). The session is the one judge of the
// site against the world: [CheckContent] and Launch refuse a status id the
// rulebook and the world's list lack, at the first path the site names it
// ([ErrNotOnWorldList]), and a giving of a status that sets its holder down
// where its giving says that names no place, at that giving. The words
// themselves are not judged at launch: the list is live, so an entry can
// break after any launch, and a giving of a broken entry is refused on
// every road in the rules' own words, nothing held and nothing spent.
//
// A THING'S STATUS IS THE WORLD'S. A thing gives a status by id
// ([combatActions.StatusGiving].ID) and carries none of its words, so its
// holder reads it from the world's list, whoever holds the thing now; in a
// world whose list lacks it, the thing has nothing to give.
//
// A HELD WORLD STATUS WHOSE ENTRY IS GONE, CHANGED OR BROKEN loads inert
// in the root ([status.InertOf]): it does nothing, its holder and everyone
// else act as ever, and the sheet's row says why ([StatusRow].Inert).
// Missing is simply missing.

// WorldStatusRepository is the host's world list of statuses, key-value:
// one get, by world id, of the whole list as the author wrote it.
//
// Required ([Config.WorldStatuses]). A world with no list returns an empty
// map and no error. A host may cache it as it likes; the session asks once
// per verb and never writes to it.
type WorldStatusRepository interface {
	// GetWorldStatuses returns the world's statuses by id, each in the
	// author's words (the words [status.CompileStatus] reads), each under
	// its own id. A world with no list returns an empty map and no error.
	GetWorldStatuses(ctx context.Context, world string) (map[string]json.RawMessage, error)
}
