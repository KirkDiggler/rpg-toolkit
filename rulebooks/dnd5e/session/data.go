// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/npc"
	"github.com/KirkDiggler/rpg-toolkit/play/interrupt"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// PlacedWorldNPC pairs a placed member's ID with the NPC content it was
// placed from.
//
// npc.Data carries no instance/member-ID field by its own design — it is
// reusable content, not a placed record (see npc's own package doc) — so
// this wrapper is what makes "who is this, in this session" answerable.
// Unlike monster.Data, which already carries its own instance ID and needs
// no wrapper, npc.Data is the same shape whether it names a demo profile or
// a hundred different placed instances of one.
type PlacedWorldNPC struct {
	// MemberID is the placed member's ID inside the encounter.
	MemberID string `json:"member_id"`

	// NPC is the content this member was placed from.
	NPC npc.Data `json:"npc"`
}

// SessionData is the persistent representation of a session.
//
// It holds only session state. The encounter is referenced by ID rather than
// embedded: clock, intel and record ride inside an encounter because they are
// parts of it with no independent lifetime, but an encounter is something a
// session points at. Wrapping it would weld the encounter's storage strategy
// to the session's and would rewrite every room and member on a save that only
// touched session state.
type SessionData struct {
	// ID identifies this session.
	ID string `json:"id"`

	// Encounter is the ID of the encounter this session plays in.
	Encounter string `json:"encounter"`

	// Dungeon is the content key the world was loaded under, as the host
	// gave it (rpg-project#479).
	//
	// WHICH DUNGEON A SESSION IS PLAYING IS THE RECORD'S FACT, and this is
	// the only place it is written down. The encounter holds the world that
	// was compiled from that entry and has no idea which entry that was; the
	// registry holds the authored file and has no idea who is playing it.
	// The key is what joins them, and a host needs it to fetch the room's
	// appearance — which the engine deliberately no longer carries — from
	// the same bytes the field was compiled from. It reaches a client on
	// [Atlas.DungeonKey].
	//
	// VERBATIM, AND NOTHING READS IT. No verb resolves it, no rule consults
	// it, and this package never asks a registry anything: it is carried
	// from [LaunchInput.DungeonKey] to the atlas and no further. A key
	// that names nothing is a content miss the host discovers when it
	// fetches.
	//
	// A MUTABLE KEY, KNOWINGLY. The file under it can be re-put while this
	// session is live, and then the scene a player sees changes while the
	// geometry stays what was compiled at launch. That is acceptable and
	// visible pre-v1, and the fix when it stops being acceptable is the
	// registry's — an immutable revision, pinned here instead of a key —
	// never the encounter's (design R1).
	//
	// A session written before this field has no dungeon key and unmarshals
	// to empty, which reads as "no key was given" — the same thing every
	// session before this field was.
	Dungeon string `json:"dungeon,omitempty"`

	// Windows is the ledger of open interrupt windows — who has been asked
	// something and what they may answer (play/interrupt).
	//
	// IT IS BACK, AND THIS TIME IT HAS A PRODUCER. The key retired with the
	// walk's perception pose (rpg-toolkit#964 slice 2) because nothing in
	// this package opened a window any more, and a ledger nothing writes is
	// a persisted empty. Wave 5 gives it the first honest one: a monster
	// walking out of a player's reach poses that player a window rather
	// than swinging for them (rpg-project#316 rung 3). See [Manager.React].
	//
	// It needs no migration in either direction. A stored session written
	// while the key was gone unmarshals with a zero LedgerData, which loads
	// as an empty ledger — the same thing "nothing is open" has always
	// meant — and a session written now unmarshals against an older build
	// with the key ignored.
	//
	// THE OTHER HALF OF A PAUSE IS NOT HERE. The interrupted turn itself —
	// which cells are left to walk, what the budget has left — belongs to
	// the encounter and travels in its blob (encounter.EncounterData's
	// Pause, one pause envelope ruling E2). This aggregate holds only the
	// questions, one stored window each.
	Windows interrupt.LedgerData `json:"windows,omitempty"`

	// NPCs are the sheets of members that were instantiated from code rather
	// than loaded from a host repository — monsters, today.
	//
	// They live in the session rather than behind a repository because they
	// are session-scoped: a skeleton spawned into this fight has no existence
	// outside it, and nothing durable to look up. Adding an NPCRepository
	// later is a compatible change; removing one a host had implemented is
	// not, so the reversible direction is to wait until something durable
	// actually exists.
	//
	// They live here rather than in EncounterData for the same reason Windows
	// does, and it is the split the composition already draws: the encounter
	// is the world and holds placement, the session is the table and holds
	// the sheets. A member's position is the encounter's business; its hit
	// points are not.
	//
	// The stored sheet is what gets rehydrated, NOT the ref it was built
	// from. A skeleton that has taken damage is no longer the catalog
	// skeleton, so re-running the constructor on load would silently heal it.
	// monster.Data carries its own Ref, so nothing is lost by storing the
	// instance instead of the recipe.
	//
	// A session written before this field has no npcs key and unmarshals to
	// nil, which reads as "no NPCs" — so older sessions load unchanged.
	NPCs []monster.Data `json:"npcs,omitempty"`

	// WorldNPCs are placed, non-combatant KindWorld members' content — a
	// separate field from NPCs on purpose (N1, rpg-toolkit#1404): NPCs
	// already means spawned monster sheets, and colliding the two names
	// would make "an NPC" ambiguous between a combatant and a bystander.
	//
	// Unlike a monster's sheet, a world NPC's content is never resolved
	// from an in-code catalog by ref — no npcs.ByRef exists or is planned
	// (docs/ideas/dnd5e-npcs/design.md). The caller builds it directly
	// (npcs.NewMerchant, for the first shipped profile) and hands the whole
	// value to PlaceNPC, which records it here before placement.
	//
	// A session written before this field has no world_npcs key and
	// unmarshals to nil, which reads as "no world NPCs" — so older sessions
	// load unchanged.
	WorldNPCs []PlacedWorldNPC `json:"world_npcs,omitempty"`

	// Tables are the run's game tables, one sitting each, in the order the
	// site authored them: the table's settings and everything that changes at
	// it (who sits, the hand, the guards' purses). Filled once at Launch from
	// the compiled site's game tables, and changed only by TableMove and by a
	// member leaving the run. It lives here and not in the encounter because
	// the table is the session's, like NPCs and WorldNPCs: the encounter only
	// records the steps a rulebook reports.
	//
	// A session written before this field has no tables key and unmarshals to
	// nil, which reads as "no tables" — so older sessions load unchanged.
	Tables []tableplay.SittingData `json:"tables,omitempty"`

	// Statuses is NOT a session's: a session saves no statuses, only its
	// world's id ([SessionData.World], rpg-project#1932). It is the field the
	// interim world list ([RunWorldStatuses]) keeps its entries in, by id in
	// the author's words, on the record it saves under its own key
	// ([runWorldStatusesKey]), because the host's session repository is the
	// one store it has. A session record leaves it empty.
	Statuses map[string]json.RawMessage `json:"statuses,omitempty"`

	// Places are the standing places' held statuses, by place id (the
	// encounter's area id; a cast place's is the cast's link), saved as a
	// creature's are (rpg-project#1932). Where a place is and who stands in
	// it is the encounter's ([encounter.SightArea]); what it holds is here,
	// beside the sheets. Every verb hands them to resolution
	// ([resolution.Input].Places) and lands what changed
	// ([resolution.Output].DirtyPlaces); a place left holding nothing is
	// dropped, as its area closes.
	Places map[string][]status.Data `json:"places,omitempty"`

	// PlaceUntil is each open authored place's last world round, by place
	// id: the place closes when the world reaches it ([encounter.PlaceInput].UntilRounds,
	// counted by the host). A place with no count of its own is absent.
	PlaceUntil map[string]int `json:"place_until,omitempty"`

	// WorldRoundHeard is the last world round the places have heard
	// ([resolution.BoundaryInput.WorldRound]): every round the encounter's
	// world clock reached past it is passed to them, one boundary each, when
	// the verb commits ([Manager.passWorldRounds]).
	WorldRoundHeard int `json:"world_round_heard,omitempty"`

	// World is the id of the world the run is played in, as the host gave
	// it at Launch ([LaunchInput.World]): what every verb asks the host's
	// world list by ([Config.WorldStatuses]). An id only: the list itself is
	// never saved here, so an edit to it reaches this game. Empty is no
	// world's list.
	World string `json:"world,omitempty"`
}
