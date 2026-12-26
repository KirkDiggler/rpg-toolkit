// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
)

// THE WORLD'S LIST OF STATUSES (rpg-project#1932).
//
// A game's statuses come from three lists, joined by id in the root
// ([status.NewGame]): the rulebook's, never saved, a fix reaching every
// game; the site's, compiled at Launch and saved with the session
// ([SessionData.Statuses]); and the WORLD'S, the statuses an author made for
// things, handed in by the host on every verb and never saved, so an edit
// to it reaches running games. There are no site statuses: what a site
// writes is the world's, under its own id (rpg-project#1932); a world id
// the rulebook has is refused where it is written ([status.CheckAuthored]).
//
// The session's part is the seam and nothing else: it reads the world id
// saved on the session ([SessionData.World]), asks the host's
// [WorldStatusRepository] once per verb, and hands the author's words to the
// root as [status.GameInput].World. It compiles nothing, decides nothing and
// writes nothing: the list is the host's, and so is every write to it.
//
// WHAT THE HOST DOES BEFORE A LAUNCH CAN SUCCEED: it owns a list keyed by
// world id ([Config.WorldStatuses], required); it writes every status a site
// lists into that world's list itself, before launching the site (a studio
// save or a site import, checked by [CheckContent]); and it names the world
// at Launch ([LaunchInput.World], required). A launch whose site lists a
// status the world's list lacks is refused, naming it
// ([ErrNotOnWorldList]); one whose site writes a status otherwise than the
// list does is refused by the world's check ([status.CheckAuthored]).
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
