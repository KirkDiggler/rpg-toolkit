// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// loadEncounter is [encounter.LoadEncounter], the one call this package
// stands a stored world up through. A variable only so a test can count the
// loads a verb pays (rpg-project#753, T12): every verb loads its encounter
// exactly once, and lends that instance to every resolution it runs.
var loadEncounter = encounter.LoadEncounter

// AtlasInput asks for a session's static world map, as one member knows it.
type AtlasInput struct {
	// Session is the session whose world to describe.
	Session string

	// Member is whose map it is. Required — the map that crosses this seam
	// for a member-shaped question is the member's own (rpg-toolkit#1375):
	// concealed structure the member has not had revealed is withheld under
	// the composition's never-authored yardstick, and for a world with no
	// concealment the answer is byte-identical to the whole truth.
	//
	// THE HOST MUST BIND Member TO THE AUTHENTICATED CALLER — [Manager.Where]'s
	// own law, and here it guards the map itself: wire a client-supplied
	// member ID through unchecked and any player reads any other's reveals.
	Member string
}

// AtlasOfInput asks for the static map of a compiled dungeon that no session
// holds.
type AtlasOfInput struct {
	// Dungeon is the compiled authored dungeon to preview. Required.
	Dungeon *dungeonspec.Compiled

	// DungeonKey is echoed onto [Atlas.DungeonKey], as [LaunchInput.DungeonKey]
	// reaches the session record [Manager.Atlas] reads it from
	// (rpg-project#479).
	//
	// THE ECHO IS THE POINT. An author previewing an entry it has just
	// compiled gets back the same map a player will get, key included, so
	// one client code path draws both. Nothing is looked up to produce it:
	// this is the caller's own string handed back, and a caller that passes
	// a key naming some other entry is told that key, because this package
	// has no way to know and no business guessing.
	//
	// Optional. Empty means no key was given and the atlas carries none.
	DungeonKey string
}

// StatusInput asks whether a session's encounter is still running.
type StatusInput struct {
	// Session is the session to report on.
	Session string
}

// WhereInput asks where a member stands.
type WhereInput struct {
	// Session is the session to look inside.
	Session string

	// Member is the member whose own placement is being asked for.
	Member string
}

// ViewInput asks what one member currently perceives.
type ViewInput struct {
	// Session is the session to look inside.
	Session string

	// Member is the observer.
	Member string
}

type rosterCharacterRow struct {
	data *character.Data
	err  error
}

// Roster returns self and known creature identities in encounter order. Known
// players' sheets are loaded strictly and only public customization is returned.
// KindWorld members are omitted. Encounter testimony, not another visibility
// algorithm, determines which identities the observer knows.
//
// RosterInput.Player must own the exact requested Member seat; owning some
// other seat does not authorize this view. Otherwise ErrNotSeated is returned.
// Other refusals include ErrNilInput, ErrNoSessionID, ErrNoMemberID,
// ErrNoSession, ErrNoEncounter, ErrNoCharacter, ErrBadCharacter,
// ErrBadRepository, ErrNoSheet, ErrBadNPC, or ErrInvalidWorld.
func (m *Manager) Roster(ctx context.Context, in *RosterInput) (*RosterOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("roster: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Session == "" {
		return nil, fmt.Errorf("roster: %w", ErrNoSessionID)
	}
	if in.Player == "" || in.Member == "" {
		return nil, fmt.Errorf("roster: %w", ErrNoMemberID)
	}

	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("roster: %w", err)
	}
	enc, err := m.loadWorld(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("roster: %w", err)
	}
	return m.rosterFrom(ctx, enc, data, in)
}

func (m *Manager) rosterFrom(ctx context.Context, enc *encounter.Encounter, data *SessionData, in *RosterInput) (*RosterOutput, error) {
	roster, err := enc.Members()
	if err != nil {
		return nil, fmt.Errorf("roster: %w", translate(err))
	}

	// Authorization is deliberately a separate pass. A caller who owns no
	// seat must not learn whether another row is missing or corrupt, while a
	// seated caller must still receive those integrity failures below.
	game, err := m.statusesGame(data)
	if err != nil {
		return nil, fmt.Errorf("roster: %w", err)
	}
	characters := make(map[string]rosterCharacterRow)
	seated := false
	for _, member := range roster {
		if member.Kind != encounter.KindPlayer || string(member.ID) != in.Member {
			continue
		}
		id := string(member.ID)
		stored, fetchErr := m.sheetsFor(nil).load(ctx, "roster", id)
		characters[id] = rosterCharacterRow{data: stored, err: fetchErr}
		if fetchErr == nil && stored.PlayerID == in.Player {
			seated = true
		}
	}
	if !seated {
		return nil, fmt.Errorf("roster: %q: %w", in.Player, ErrNotSeated)
	}

	known := map[string]bool{in.Member: true}
	type observedIdentity struct {
		appearanceRef      string
		defaultActivityRef string
		statusActivityRef  string
		statusVisualRefs   []string
		materialChannels   []MaterialChannelAdjustment
	}
	observedPresentation := make(map[string]observedIdentity)
	holdings, err := enc.View(&encounter.ViewInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, translate(err)
	}
	for _, holding := range holdings {
		if holding.Channel == perception.Sight {
			testimony, valid := encounter.DecodeSightTestimony(holding.Payload)
			if !valid {
				return nil, fmt.Errorf("roster: invalid sight testimony for %q: %w", holding.Subject, ErrInvalidWorld)
			}
			known[string(holding.Subject)] = true
			observedPresentation[string(holding.Subject)] = observedIdentity{
				appearanceRef: testimony.AppearanceRef, defaultActivityRef: testimony.DefaultActivityRef,
				statusActivityRef: testimony.StatusActivityRef, statusVisualRefs: slices.Clone(testimony.StatusVisualRefs),
				materialChannels: projectMaterialChannels(testimony.MaterialChannels),
			}
		}
	}

	npcs, err := indexRosterNPCs(data.NPCs)
	if err != nil {
		return nil, fmt.Errorf("roster: %w", err)
	}

	members := make([]PublicMember, 0, len(roster))
	for _, member := range roster {
		id := string(member.ID)
		if !known[id] {
			continue
		}
		switch member.Kind {
		case encounter.KindPlayer:
			row, cached := characters[id]
			if !cached {
				row.data, row.err = m.sheetsFor(nil).load(ctx, "roster", id)
			}
			if row.err != nil {
				return nil, fmt.Errorf("roster: %w", row.err)
			}
			loaded, err := playCharacter(ctx, row.data, game)
			if err != nil {
				return nil, fmt.Errorf("roster: character %q: %w: %v", id, ErrBadCharacter, err)
			}
			projected := projectRosterCharacter(member, row.data, loaded)
			// What a player's body shows because of what they hold: the viewer's
			// own row reads the viewer's own sheet (you know what you hold);
			// every other player's row reads only what this viewer captured by
			// sight, never the sheet.
			if id == in.Member {
				shown, seenErr := m.ownShown(data, loaded)
				if seenErr != nil {
					return nil, fmt.Errorf("roster: character %q: %w: %v", id, ErrBadCharacter, seenErr)
				}
				projected.StatusActivityRef, projected.StatusVisualRefs = shown.Activity, shown.Visuals
			} else {
				observed := observedPresentation[id]
				projected.StatusActivityRef, projected.StatusVisualRefs = observed.statusActivityRef, observed.statusVisualRefs
			}
			members = append(members, projected)

		case encounter.KindMonster:
			projected, err := projectRosterMonster(member, npcs)
			if err != nil {
				return nil, fmt.Errorf("roster: %w", err)
			}
			observed := observedPresentation[id]
			projected.AppearanceRef = observed.appearanceRef
			projected.DefaultActivityRef = observed.defaultActivityRef
			projected.StatusActivityRef = observed.statusActivityRef
			projected.StatusVisualRefs = observed.statusVisualRefs
			projected.MaterialChannels = observed.materialChannels
			members = append(members, projected)

		case encounter.KindWorld:
			continue

		default:
			return nil, fmt.Errorf("roster: member %q has unknown kind %q: %w", id, member.Kind, ErrInvalidWorld)
		}
	}

	return &RosterOutput{Members: members}, nil
}

// Atlas returns the session's world map AS ONE MEMBER KNOWS IT: one set of
// cells, the ones that block sight, the walls between them, and every
// doorway's kissing pair — with concealed structure the member has not had
// revealed withheld by the composition ([encounter.Encounter.AtlasFor]).
//
// Knowledge truth rather than construction truth now: unchanged by movement,
// joins, exits or endings, and PATCHED by the member's own reveal beats
// (`concealment_revealed`) — the load-once, beat-refreshed
// shape. Ordinary rooms need individual discovery too; an absence of
// concealments is not permission to deliver the whole map.
//
// The unscoped read ([encounter.Encounter.Atlas]) remains the host's internal
// whole truth and deliberately does not cross this seam for a member-shaped
// question (rpg-toolkit#1375); [Manager.AtlasOf] still answers whole for an
// authored world no session holds, which is the author's question, not a
// member's.
//
// AND IT NAMES THE DUNGEON, NOT THE ROOM'S APPEARANCE. [Atlas.DungeonKey]
// carries the content key this session was launched under, read off the
// SESSION RECORD rather than off the map, because the composition was never
// told which authored file its field came from. What the room looks like is
// content served by that key, and this seam stopped carrying the authored
// scene when the engine did (rpg-project#479).
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoSession,
// ErrNoEncounter, or ErrNoMember if the member is not in this encounter.
func (m *Manager) Atlas(ctx context.Context, in *AtlasInput) (*Atlas, error) {
	if in == nil {
		return nil, fmt.Errorf("atlas: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("atlas: %w", ErrNoMemberID)
	}
	enc, data, err := m.openWithRecord(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("atlas: %w", err)
	}

	atlas, err := enc.AtlasFor(encounter.MemberID(in.Member))
	if err != nil {
		return nil, fmt.Errorf("atlas: %w", translate(err))
	}

	projected := projectAtlas(atlas)
	// The key is the RECORD's, not the composition's — which is why this is
	// the one read that opens with its session record in hand. The map says
	// what the floor is; the record says which authored file that floor was
	// compiled from, and a host fetches the room's appearance by it.
	projected.DungeonKey = data.Dungeon
	return &projected, nil
}

// AtlasOf projects the map of a compiled dungeon that no session holds.
//
// The same map [Manager.Atlas] answers for a launched session: the world is
// built by the one builder [Manager.Launch] uses (the same field, the same
// endings), loaded with refusing capabilities because nothing is driven, and
// projected by the same projection. A dungeon registry answers "what does this
// dungeon look like" with it (rpg-api's PutDungeonResponse.atlas,
// rpg-project#256) without starting anything, and because the producer is
// shared, what a builder previews is what the game will play: one world
// builder, two readers, no second geometry to keep in step.
//
// [AtlasOfInput.DungeonKey] is the one thing this read cannot derive: there is
// no session record to ask which entry the dungeon came from, so the caller's
// own key is echoed onto [Atlas.DungeonKey] (rpg-project#479).
//
// Returns ErrNilInput for a nil input, ErrInvalidWorld for a nil dungeon or one
// whose world will not build or load (two bosses, an unknown scenario).
func (m *Manager) AtlasOf(ctx context.Context, in *AtlasOfInput) (*Atlas, error) {
	if in == nil {
		return nil, fmt.Errorf("atlasof: %w", ErrNilInput)
	}
	if in.Dungeon == nil {
		return nil, fmt.Errorf("atlasof: no dungeon: %w", ErrInvalidWorld)
	}
	world, _, err := launchWorld(in.Dungeon, in.DungeonKey, m.sites)
	if err != nil {
		return nil, fmt.Errorf("atlasof: %w", err)
	}
	senders, err := SendersFor(in.Dungeon.GameTables)
	if err != nil {
		return nil, fmt.Errorf("atlasof: %w", err)
	}
	enc, err := m.loadOnSite(ctx, &encounter.LoadEncounterInput{
		Data:         *world,
		Capabilities: encounter.RefusingCapabilities(),
		Senders:      senders,
	})
	if err != nil {
		return nil, fmt.Errorf("atlasof: %w", err)
	}
	atlas, err := enc.Atlas()
	if err != nil {
		return nil, fmt.Errorf("atlasof: %w", translate(err))
	}
	projected := projectAtlas(atlas)
	projected.DungeonKey = in.DungeonKey
	return &projected, nil
}

// Status reports whether the session's encounter is open, how it ended if
// not, and the party's sharing dial it plays at ([Status.Sharing]).
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoSession, or ErrNoEncounter.
func (m *Manager) Status(ctx context.Context, in *StatusInput) (*Status, error) {
	if in == nil {
		return nil, fmt.Errorf("status: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	enc, err := m.open(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("status: %w", err)
	}

	status, err := enc.Status()
	if err != nil {
		return nil, fmt.Errorf("status: %w", translate(err))
	}

	out := projectStatus(status)
	if out != nil {
		out.Sharing = PartySharing(enc.Sharing())
	}
	return out, nil
}

// Where returns the cell a member stands on, in dungeon-absolute space.
//
// A client knows its own cell today only by remembering the last Move it made,
// which holds until the moment it matters: a reconnect, a fresh tab, a second
// device, a response it never received. This is the question asked directly.
//
// ONE MEMBER'S OWN PLACEMENT, and there is deliberately no read that returns
// everybody's. A roster of positions would hand a client the cells of members
// it has never perceived — around a corner, in a room it has not entered,
// behind a door it has not opened — which is the one thing perception exists to
// prevent. Where somebody ELSE is, is View's answer, and View gives it only for
// members the observer actually holds.
//
// THE HOST MUST BIND Member TO THE AUTHENTICATED CALLER. This package cannot
// know who is asking — a verb takes IDs, not identities — so the one check
// that keeps this read self-only is necessarily the host's: wire a
// client-supplied member ID through unchecked and this verb becomes the
// unperceived-position roster it refuses to be, one ID at a time, with
// monster IDs learnable from Story beats. The refusal above is only as good
// as the host's binding.
//
// It is a live read, not a stored one: the position comes from the composition's
// roster, which projects each member's cell through their room's anchor when
// asked. A member who has walked is reported where they are now.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoSession,
// ErrNoEncounter, or ErrNoMember if the member is not in this encounter.
func (m *Manager) Where(ctx context.Context, in *WhereInput) (*WhereOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("where: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("where: %w", ErrNoMemberID)
	}

	if in.Session == "" {
		return nil, fmt.Errorf("where: %w", ErrNoSessionID)
	}
	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("where: %w", err)
	}
	enc, err := m.loadCurrent(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("where: %w", err)
	}

	// The same roster read the walk uses to find its starting cell. Converted
	// once, at the boundary, and compared as the newtype it is — the same
	// direction View and Story take a member id. Comparing the other way, by
	// stringifying the composition's ID, would work today and would stop being
	// checked the moment MemberID means anything more than a string.
	at, err := standsAt(enc, encounter.MemberID(in.Member))
	if err != nil {
		return nil, fmt.Errorf("where: %w", err)
	}
	return &WhereOutput{Position: at}, nil
}

// loadCurrent serves Where, View, Turn, Afford and Tables. Testimony, clocks
// and the world journal are current pieces, not story entries. Never use it for a
// write, a resident copy, or a projection that reads the story.
func (m *Manager) loadCurrent(ctx context.Context, data *SessionData) (*encounter.Encounter, error) {
	if m.current == nil {
		return m.loadWorld(ctx, data)
	}
	driver, err := m.resolveTurnDriver(ctx, data.ID)
	if err != nil {
		return nil, err
	}
	current, err := m.current.GetCurrentEncounter(ctx, data.Encounter)
	world, err := checkedWorld("GetCurrentEncounter", data.Encounter, (*encounter.EncounterData)(current), err)
	if err != nil {
		return nil, err
	}
	enc, _, _, err := m.loadGivenWorld(ctx, data, world, nil, driver)
	return enc, err
}

// View returns one loaded observer view: creature sightings, prop/door
// observations and sight areas. Remembered values are not live-world lookups.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoSession,
// ErrNoEncounter, or ErrNoMember if the member is not in this encounter.
func (m *Manager) View(ctx context.Context, in *ViewInput) (*ViewOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("view: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("view: %w", ErrNoMemberID)
	}
	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("view: %w", err)
	}
	enc, err := m.loadCurrent(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("view: %w", err)
	}
	return projectView(enc, in)
}

func projectView(enc *encounter.Encounter, in *ViewInput) (*ViewOutput, error) {
	holdings, err := enc.View(&encounter.ViewInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("view: %w", translate(err))
	}

	// Names, batched over the whole roster rather than per sighting
	// (rpg-toolkit#1137) — the observer might hold a sighting for anyone in
	// it, live or memory. Standing needs no roster consult of its own any
	// more: it is snapshotted into the sight testimony itself and decoded by
	// projectSightings (rpg-toolkit#1697, #1702) — this read never asks the
	// composition's live Standing capability, so a ghost cannot disclose a
	// standing change it never witnessed.
	roster, err := enc.Members()
	if err != nil {
		return nil, fmt.Errorf("view: %w", translate(err))
	}

	// And what this viewer believes about each of them, asked per viewer
	// because a stance is a fact about the PAIR rather than about the subject
	// (believedStances). This is the read rpg-api fills the sighting's stance
	// from, and the only place it is answered.
	passages, err := enc.ObservedPassages(&encounter.ViewInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("view passage: %w", err)
	}
	// THE DOORS SEEN HOLDERS BAR against this viewer (rpg-project#852, R5),
	// the encounter's answer: its sight testimony keeps the held door and
	// strips it on delivery, so this read is the door's one way out, with
	// memories, allies and doors the viewer has not found already left out.
	// The post's direction and side come with it (rpg-project#857, R6), read
	// from the live post, and a viewer who knows the post's pass is told no
	// hold at all.
	holds, err := enc.ObservedHolds(&encounter.ViewInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("view holds: %w", translate(err))
	}
	stances, err := believedStances(enc, in.Member, roster)
	if err != nil {
		return nil, fmt.Errorf("view stance: %w", err)
	}
	out := projectSightings(holdings, rosterNames(roster), rosterKinds(roster), stances)
	for i := range out {
		if held, ok := holds[encounter.MemberID(out[i].Subject)]; ok {
			out[i].HoldsDoor = string(held.Door)
			out[i].HoldsAgainst = string(held.Against)
			out[i].HoldsSide = slices.Clone(held.Side)
		}
		passage, exists := passages[encounter.MemberID(out[i].Subject)]
		if !exists {
			continue
		}
		switch passage {
		case encounter.PassageBlocked:
			out[i].Passage = PassageBlocked
		case encounter.PassagePassThrough:
			out[i].Passage = PassagePassThrough
		case encounter.PassageStandable:
			out[i].Passage = PassageStandable
		default:
			return nil, fmt.Errorf("view passage: invalid provider answer %d", passage)
		}
	}
	props, doors, err := projectObjectSightings(enc, in.Member)
	if err != nil {
		return nil, err
	}
	// SEEN NOW is the encounter's answer for this viewer, carried as given
	// (rpg-project#586, "the session projects, never computes").
	visible, err := enc.VisibleCellsFor(&encounter.VisibleCellsInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("view visible cells: %w", translate(err))
	}
	// THE RED FLOOR is the encounter's answer for this viewer, carried as
	// given (sneaking R15): the session computes no zone.
	zones, err := enc.WatchZonesFor(&encounter.WatchZonesInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("view watch zones: %w", translate(err))
	}
	return &ViewOutput{
		Sightings: out, Props: props, Doors: doors, Areas: projectAreas(enc, in.Member),
		VisibleCells: visible.Cells,
		// The viewer's own mode, the encounter's answer carried as given.
		Sneaking:   enc.Sneaking(encounter.MemberID(in.Member)),
		WatchZones: projectWatchZones(zones.Zones),
	}, nil
}

// open loads a session and reconstitutes the encounter it points at.
//
// Reads through this full loader never save: S4's save step is simply
// empty for a read, and S1 holds — nothing is retained after the call.
func (m *Manager) open(ctx context.Context, sessionID string) (*encounter.Encounter, error) {
	enc, _, err := m.openWithRecord(ctx, sessionID)
	return enc, err
}

// openWithRecord is [Manager.open] with the session record handed back beside
// the world it points at, for a read whose answer is made of both.
//
// [Manager.Atlas] needs both: the map is the composition's and the
// dungeon key is the record's. Reads needing only the full encounter use
// [Manager.open]; story-independent projections can use [Manager.loadCurrent].
func (m *Manager) openWithRecord(
	ctx context.Context, sessionID string,
) (*encounter.Encounter, *SessionData, error) {
	if sessionID == "" {
		return nil, nil, ErrNoSessionID
	}
	data, err := m.loadSessionData(ctx, sessionID)
	if err != nil {
		return nil, nil, err
	}
	enc, err := m.loadWorld(ctx, data)
	if err != nil {
		return nil, nil, err
	}
	return enc, data, nil
}

// loadSessionData fetches session state, translating the repository's
// ErrNotFound into this package's vocabulary so hosts match on one set of
// sentinels rather than two.
func (m *Manager) loadSessionData(ctx context.Context, sessionID string) (*SessionData, error) {
	data, err := m.sessions.GetSession(ctx, sessionID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%q: %w", sessionID, ErrNoSession)
		}
		return nil, err
	}
	if data == nil {
		// A repository reporting success with no data has broken its contract.
		// Reported as that rather than as a miss, and certainly not
		// dereferenced: a nil here would panic several frames later with
		// nothing pointing back to its origin.
		return nil, fmt.Errorf(
			"%q: GetSession reported success with no data: %w", sessionID, ErrBadRepository)
	}
	if data.ID != sessionID {
		return nil, fmt.Errorf(
			"GetSession(%q) returned session %q: %w", sessionID, data.ID, ErrBadRepository)
	}
	return data, nil
}

// loadWorld fetches and reconstitutes the encounter a session points at.
//
// This full load is for reads only. It also backs loadCurrent when the host
// lacks CurrentEncounterReader. No read drives a turn.
func (m *Manager) loadWorld(ctx context.Context, data *SessionData) (*encounter.Encounter, error) {
	// THIS SESSION'S OWN DRIVER, resolved here because this is where the read
	// path's world is loaded — the read half of "once per verb, for the
	// session the verb is about" ([Manager.resolveTurnDriver]). A read advances
	// no clock, so the driver is never consulted; it is still the session's
	// rather than a stand-in, so that no world this package builds holds a
	// brain that belongs to somebody else.
	driver, err := m.resolveTurnDriver(ctx, data.ID)
	if err != nil {
		return nil, err
	}

	// The plain seam, not a compelled driver, and no scope: a read advances
	// no clock, so the read capabilities refuse every actor, carry no die and
	// stand in for the concealment pair ([Manager.readCapabilities]).
	enc, _, _, err := m.loadWorldWithBaseline(ctx, data, nil, driver)
	return enc, err
}

// loadWorldWithBaseline additionally reports the log's next sequence at load
// time — the boundary between what was already recorded and what this verb is
// about to record.
//
// Read out of the blob that was loaded anyway, so it costs nothing. Anything
// with a sequence at or above the baseline is news, which is how a verb knows
// which beats to fan out without the composition having to report them.
//
// It also returns the standing capability it built, because a verb needs the
// SAME one afterwards — to re-load a world that came back from a resolution
// ([Manager.adopt]), and to ask about one member before letting them act
// ([refuseIfDown]). Built once per verb and handed back rather than rebuilt at
// each use, so there is exactly one answer to "which sheets is this call
// reading" for the whole call.
//
// Sight and Sheets are both answered by the [sheetSeam] built beside that
// same standing capability, so a member [place] classifies mid-verb is one
// whose sheet both can find (sheets.go).
func (m *Manager) loadWorldWithBaseline(
	ctx context.Context, data *SessionData, scope *writeScope, driver encounter.Driver,
) (*encounter.Encounter, uint64, standingSeam, error) {
	world, err := m.fetchWorld(ctx, data.Encounter)
	if err != nil {
		return nil, 0, standingSeam{}, err
	}
	return m.loadGivenWorld(ctx, data, world, scope, driver)
}

// fetchWorld reads one stored world and checks the repository kept its side
// of the contract: ErrNoEncounter when it is absent, ErrBadRepository for a
// success with no data.
func (m *Manager) fetchWorld(ctx context.Context, encID string) (*encounter.EncounterData, error) {
	world, err := m.encounters.GetEncounter(ctx, encID)
	return checkedWorld("GetEncounter", encID, world, err)
}

func checkedWorld(method, encID string, world *encounter.EncounterData, err error) (*encounter.EncounterData, error) {
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%q: %w", encID, ErrNoEncounter)
		}
		return nil, err
	}
	if world == nil {
		return nil, fmt.Errorf("%q: %s reported success with no data: %w", encID, method, ErrBadRepository)
	}
	return world, nil
}

// loadGivenWorld is [Manager.loadWorldWithBaseline] over a world the caller
// already holds rather than one fetched from the repository: Launch builds
// its world in memory and loads it through exactly the seams every write
// verb's world is loaded through.
//
// scope says which capabilities the world carries. A write verb passes its
// scope: the standing is set on it first, then [Manager.writeCapabilities]
// binds every capability to it. A read passes nil and its own driver, and
// gets [Manager.readCapabilities]. driver is read only for a read; a write
// verb's driver is already on its scope.
func (m *Manager) loadGivenWorld(
	ctx context.Context, data *SessionData, world *encounter.EncounterData,
	scope *writeScope, driver encounter.Driver,
) (*encounter.Encounter, uint64, standingSeam, error) {
	encID := data.Encounter

	// Placed AND waiting (reserve.go): an arrival happens mid-verb, and its
	// own sight refresh asks the seams about the newcomer at once.
	standing := m.standingFor(ctx, data, encounterDataKinds(worldMembers(*world)))
	var capabilities encounter.Capabilities
	if scope != nil {
		scope.standing = standing
		capabilities = m.writeCapabilities(ctx, scope)
	} else {
		capabilities = m.readCapabilities(standing, driver)
	}
	// THE TABLE'S WORDS, from the run's own sittings: a stored run carries its
	// games, and a list that states the table as its sender loads only where
	// the table is given.
	senders, err := sendersOfSittings(data.Tables)
	if err != nil {
		return nil, 0, standingSeam{}, fmt.Errorf("%q: %w", encID, err)
	}
	// THE SITE, BY HASH, and the error already ours ([Manager.loadOnSite]).
	enc, err := m.loadOnSite(ctx, &encounter.LoadEncounterInput{
		Data:         *world,
		Capabilities: capabilities,
		Senders:      senders,
	})
	if err != nil {
		return nil, 0, standingSeam{}, fmt.Errorf("%q: %w", encID, err)
	}
	standing.live.enc = enc
	return enc, world.Log.NextSeq, standing, nil
}

// translate maps the composition's sentinels onto this package's own.
//
// The boundary test cannot see this. It reads exported signatures, and a
// sentinel error is not a type in a signature — so an inner package can become
// part of the host's contract through a channel the AST never looks at. If
// hosts matched on encounter.ErrTrimmed, replacing the composition would break
// their error handling exactly as surely as leaking a struct would, and
// nothing in CI would have said a word.
//
// Unrecognised errors pass through UNCHANGED rather than being flattened. This
// function adds nothing to them; the calling verb wraps what comes back with
// its own prefix, which is where "view:" and "move:" come from.
//
// That limit is deliberate rather than an oversight. The default arm carries
// errors that ORIGINATED WITH THE HOST as well as composition ones we did not
// anticipate — a failing Roller comes back out through a composition verb — and
// flattening those would break the host's matching on its own errors to protect
// it from ours. So the guarantee here is that every sentinel this seam can
// reach has an arm, and the mechanical part of that guarantee lives in the
// tests: sentinels_test.go over the refusals a caller can drive, and
// translate_internal_test.go over every arm below (rpg-toolkit#1058).
//
// A translated error carries our sentinel ALONE. Wrapping both — fmt.Errorf(
// "%w: %w", ours, theirs) — reads like generosity and is the leak itself: a
// host can still match on theirs. Where the inner message is worth keeping, the
// call site keeps it with %v, which is text rather than a chain.
func translate(err error) error {
	// NO HELD-DOOR ARM (rpg-project#842): the composition's door verbs answer
	// a held door with output (Refused), never an error, and its typed held
	// error never leaves the composition. The one held refusal this package
	// returns, a paused Unlock answered through React, is built from
	// DoorHeldFor's answer in refuseHeldDoor and never passes through here.
	// HELD BY AN EFFECT (rpg-project#990): the typed refusal, naming what
	// holds the member, is ErrCannotMove.
	var stuck *encounter.CannotMoveError
	if errors.As(err, &stuck) {
		return &CannotMoveError{Member: string(stuck.Member), HeldBy: append([]string(nil), stuck.HeldBy...)}
	}
	var silent *encounter.CannotSpeakError
	if errors.As(err, &silent) {
		return &CannotSpeakError{Member: string(silent.Member), HeldBy: slices.Clone(silent.HeldBy)}
	}
	var unable *encounter.CannotActError
	if errors.As(err, &unable) {
		return &CannotActError{Member: string(unable.Member), HeldBy: slices.Clone(unable.HeldBy)}
	}
	var unanswered *encounter.CannotAnswerError
	if errors.As(err, &unanswered) {
		return &CannotAnswerError{Target: string(unanswered.Target), HeldBy: slices.Clone(unanswered.HeldBy)}
	}
	switch {
	case errors.Is(err, encounter.ErrCannotMove):
		return fmt.Errorf("%w", ErrCannotMove)
	case errors.Is(err, encounter.ErrCannotSpeak):
		return fmt.Errorf("%w", ErrCannotSpeak)
	case errors.Is(err, encounter.ErrCannotAct):
		return fmt.Errorf("%w", ErrCannotAct)
	case errors.Is(err, encounter.ErrCannotAnswer):
		return fmt.Errorf("%w", ErrCannotAnswer)
	case errors.Is(err, encounter.ErrTrimmed):
		return fmt.Errorf("%w", ErrStoryTrimmed)
	case errors.Is(err, encounter.ErrNoMember):
		// The composition's ErrNoMember is only "no member given": an empty
		// id or an empty list. One meaning per refusal (toolkit#1965).
		return fmt.Errorf("%w", ErrNoMemberID)
	case errors.Is(err, encounter.ErrNotMember):
		// A non-empty id the encounter does not hold, refused at every
		// composition door (rpg-project#539) — this package's ErrNoMember.
		return fmt.Errorf("%w", ErrNoMember)
	case errors.Is(err, encounter.ErrDuplicateMember):
		return fmt.Errorf("%w", ErrDuplicateMember)
	case errors.Is(err, encounter.ErrBadMember):
		// A member that cannot be seated as authored. The stored or authored
		// world is the defect, and the repair is upstream of a retry.
		return fmt.Errorf("%w", ErrInvalidWorld)
	case errors.Is(err, encounter.ErrBadReach):
		return fmt.Errorf("%w", ErrBadReach)
	case errors.Is(err, encounter.ErrClosed):
		return fmt.Errorf("%w", ErrClosed)
	case errors.Is(err, encounter.ErrNoEnding):
		return fmt.Errorf("%w", ErrNoEnding)
	case errors.Is(err, encounter.ErrNoIntel):
		// BEFORE the door arm below, because a record naming a door this
		// field lacks refuses with ErrNoDoor and a HOLDER naming a record it
		// lacks refuses with ErrNoIntel — two different mistakes, and the
		// caller can only fix the one they made.
		return fmt.Errorf("%w", ErrNoIntel)
	case errors.Is(err, encounter.ErrNoFaction):
		// A spawn naming a faction the field does not declare, or a mind
		// arriving outside its faction (rpg-project#375) — a naming mistake
		// in the host's forwarding, and it says so.
		return fmt.Errorf("%w", ErrNoFaction)
	case errors.Is(err, encounter.ErrNoDoor),
		errors.Is(err, encounter.ErrBadDoor):
		return fmt.Errorf("%w", ErrNoConnection)
	case errors.Is(err, encounter.ErrLocked):
		// A locked door — the door verb's refusal AND a walk into one, now
		// that the composition names both with its own sentinel
		// (rpg-toolkit#1135). Checked BEFORE ErrBadPlacement below: a locked
		// door is a fiction beat with a DC behind it, and a caller told "bad
		// position" would go looking for arithmetic that is fine.
		return fmt.Errorf("%w", ErrLocked)
	case errors.Is(err, encounter.ErrDoorShut):
		// A merely-shut door in a walk's path — the other half of the same
		// split: shut is a state a caller can change (OpenDoor), not a bad
		// coordinate.
		return fmt.Errorf("%w", ErrDoorShut)
	case errors.Is(err, encounter.ErrBadPlacement):
		return fmt.Errorf("%w", ErrBadPosition)
	case errors.Is(err, encounter.ErrOutOfRange):
		return fmt.Errorf("%w", ErrOutOfRange)
	case errors.Is(err, encounter.ErrBadSince):
		// An appending save asked the encounter for its record from a seq
		// past the story's end (rpg-project#897 leg c). The session reads
		// that seq from the stored record, so the store handed back a record
		// the encounter never wrote: the repository's fault, never the
		// caller's.
		return fmt.Errorf("%w: %v", ErrBadRepository, err)
	case errors.Is(err, encounter.ErrNotDown):
		// Loot's ordinary refusal: the body is up. Nothing to hide, so this
		// says what it means (rpg-project#368 §4.2).
		return fmt.Errorf("%w", ErrNotDown)
	case errors.Is(err, encounter.ErrNotATarget):
		// An attack pointed at a world NPC (rpg-project#493, R4). The
		// composition refuses it at both its own doors — a recorded outcome
		// and a cast carrying an attack roll — and this is the seam's word
		// for the same fact.
		//
		// NO VERB DRIVES THIS ARM TODAY, and that is deliberate rather than
		// unnoticed. Every candidate universe on this side already drops
		// KindWorld members (excludeWorldNPCs), so a swing at a merchant is
		// refused here, by name, before the composition is asked — Attack's
		// own gate, which exists because ErrStaleDeclaration was the wrong
		// sentence for a refusal that can never change. The arm is the same
		// promise the resolution table below makes: an unmapped sentinel is
		// a leak the moment its path opens, and the exclusion above it is a
		// convenience, not a law of this boundary.
		return fmt.Errorf("%w", ErrNotATarget)
	case errors.Is(err, encounter.ErrNoProp):
		// THE PROBE LAW SURVIVES THE SEAM. The composition already answers
		// every refusal about a prop the member cannot see with a bare
		// ErrNoProp, and translate returns OUR sentinel ALONE — no inner
		// text, no wrapped chain — so the four cases stay byte-identical
		// here too, which is what a caller with a guessed id would be
		// comparing.
		//
		// encounter.ErrNoExit deliberately has NO ARM. It is a construction
		// refusal — an exit with no id, a duplicate, one nobody can stand on
		// — and no verb at this seam takes an exit id, so the only way it
		// reaches a caller is through loadWorld, which already carries it as
		// ErrInvalidWorld with the reason as text. An arm for it would have
		// to answer either "no such prop", which is a lie, or ErrInvalidWorld,
		// which is what already happens; both would be a claim this file
		// cannot back with a reachable path.
		return fmt.Errorf("%w", ErrNoProp)
	case errors.Is(err, encounter.ErrNotHoldable):
		return fmt.Errorf("%w", ErrNotHoldable)
	case errors.Is(err, encounter.ErrAlreadyHeld):
		return fmt.Errorf("%w", ErrAlreadyHeld)
	case errors.Is(err, encounter.ErrNotVisible):
		return fmt.Errorf("%w", ErrNotVisible)
	case errors.Is(err, encounter.ErrUnwitnessed):
		return fmt.Errorf("%w", ErrUnwitnessed)
	case errors.Is(err, encounter.ErrNoOption):
		// The composition's door refusing a line this speaker is not offered.
		// Reachable when the world changed between this seam's own read and
		// the composition's — a resumed line whose fact was unlearned — and
		// answered with the same word the seam's own read gives.
		return fmt.Errorf("%w", ErrNoOption)
	case errors.Is(err, encounter.ErrLineWeighed):
		// ANOTHER MEMBER HAS JUST SAID THIS LINE and their roll waits
		// (rpg-project#989): a refusal with the encounter's own sentence, never
		// an internal fault. The encounter's text names the speaker the way
		// the table knows them, so it is kept; only its sentinel's own words,
		// which end it, are dropped.
		return &weighedError{sentence: sentenceOf(err, encounter.ErrLineWeighed), is: ErrLineWeighed}
	case errors.Is(err, encounter.ErrLockWorked):
		// The same for a lock another member is at (rpg-project#989).
		return &weighedError{sentence: sentenceOf(err, encounter.ErrLockWorked), is: ErrLockWorked}
	case errors.Is(err, encounter.ErrStaleOption):
		// A reply from an older revision of what the creature has noted
		// about the speaker (rpg-project#924).
		return fmt.Errorf("%w", ErrStaleOption)
	case errors.Is(err, encounter.ErrTurnPaused):
		// The composition refusing a verb because a driven turn is stopped
		// mid-walk waiting on an answer. This seam's own word for that is
		// ErrWindowOpen, and the two are the same fact seen from either side
		// of the boundary: a window is open, so the fight is waiting.
		//
		// Reachable only when the two aggregates disagree — a half-failed save
		// that landed the encounter's pause and not the session's questions —
		// because openForChange refuses every change verb one layer earlier.
		// That is exactly the case an arm exists for: rare, real, and a leak
		// of the composition's vocabulary if it had none.
		//
		// It arrives as the bare sentinel, without the WindowOpenError detail,
		// because in this state there are no windows to name. encounter's
		// ErrNotPaused deliberately has NO ARM: nothing at this seam calls
		// Resume without first asking Paused, so an arm for it would be a
		// claim about a path this file cannot back.
		return fmt.Errorf("%w", ErrWindowOpen)
	case errors.Is(err, encounter.ErrNoSheets):
		// The sheet capability's answer skipped a member, or none was
		// supplied (rpg-project#538): a member whose speed and reach would
		// have to be invented. The remedy is a sheet this seam failed to read.
		return fmt.Errorf("%w", ErrNoSheet)
	case errors.Is(err, encounter.ErrRefusingSheets):
		// A compile-only world asked to pace, budget or reach a member: it
		// has no sheets behind it and is not a world to play as loaded.
		return fmt.Errorf("%w", ErrInvalidWorld)
	case errors.Is(err, encounter.ErrNoField), errors.Is(err, encounter.ErrInvalidData):
		// Both mean the stored world cannot answer: a field that is defective
		// or does not hold the room somebody stands in, and a blob that cannot
		// be reconstituted at all. One sentinel because the host's remedy is
		// the same either way — this encounter's data is unusable, and the
		// repair is upstream of anything a caller can retry.
		return fmt.Errorf("%w", ErrInvalidWorld)
	case errors.Is(err, encounter.ErrStalePause):
		// The encounter's stored pause was written by another build (ruling
		// E5): the run is reset rather than resumed into a walk it cannot read.
		return fmt.Errorf("%w", ErrStalePause)
	case errors.Is(err, encounter.ErrInBubble):
		return fmt.Errorf("%w", ErrInBubble)
	case errors.Is(err, encounter.ErrSeen):
		// A sneak declared in a watcher's sight (R11). The composition's
		// text names every watcher that sees the mover, including ones the
		// mover cannot see, so it stays behind the seam like every other
		// arm's: the bare sentinel says "you are seen" and names nobody.
		return fmt.Errorf("%w", ErrSeen)
	case errors.Is(err, encounter.ErrNoBubble):
		return fmt.Errorf("%w", ErrNotInFight)
	case errors.Is(err, encounter.ErrNotActive):
		// Two producers, one arm (rpg-toolkit#1169): EndTurn's own refusal for
		// the wrong member, and now Step's — the active-member gate that lets
		// a fight member walk at all. Before this arm existed, EndTurn's
		// refusal reached a caller as the LEAF play/clock.ErrNotActive,
		// unnamed at every boundary it crossed; naming it here closes that
		// for both callers at once rather than leaving Move to rediscover it.
		return fmt.Errorf("%w", ErrNotYourTurn)
	default:
		return err
	}
}

// weighedError is [ErrLineWeighed]'s and [ErrLockWorked]'s detail: the
// encounter's sentence, which names who is at it, kept as written. It is the
// sentinel it stands for to errors.Is.
type weighedError struct {
	sentence string
	is       error
}

// Error is the sentence a player is shown.
func (e *weighedError) Error() string { return e.sentence }

// Unwrap makes errors.Is(err, ErrLineWeighed) or ErrLockWorked true.
func (e *weighedError) Unwrap() error { return e.is }

// sentenceOf is an encounter refusal's own sentence: its text without the
// sentinel's words the encounter appends at the end.
func sentenceOf(err, sentinel error) string {
	return strings.TrimSuffix(err.Error(), ": "+sentinel.Error())
}

// causeOf translates the composition's account of why a fight ended into this
// package's own sealed set.
//
// It exists because the answer must be DERIVED. A fight ends three ways now —
// a party breaking off, a side running out of people standing, and two sides
// ceasing to be sides (rpg-project#375) — so the cause
// on a response has to come from what the world did rather than from what the
// caller said it was doing. Echoing the input back is indistinguishable from
// deriving it right up until the two can disagree, and as of rpg-toolkit#1078
// they can.
//
// Being TOTAL is the point, and it is what earns [ByDefeat] its case here. The
// composition keeps its own sealed set (it cannot import this one; this one
// imports it), so the two are extended at the layer their callers live in, and
// this is the seam between them. A translation that could not name defeat would
// have to report it as something else.
//
// The default arm is a composition NEWER than this build, carrying a cause this
// one has no name for. It is refused rather than flattened onto a cause we do
// know, which is the mistake kindOf's doc warns about one file over: a silent
// mapping onto the wrong value narrates the wrong thing forever, while a
// refusal is noticed the first time it happens. ErrInvalidWorld is the sentinel
// because the remedy is the host's and it is upstream of anything a caller can
// retry — this build cannot read that world.
func causeOf(cause encounter.DissolveCause) (DissolveCause, error) {
	switch cause.Kind() {
	case encounter.DissolveByDecision:
		return ByDecision(), nil
	case encounter.DissolveByDefeat:
		return ByDefeat(), nil
	case encounter.DissolveByStance:
		// The third way a fight ends (rpg-project#375, R1): the stance
		// between its two factions turned, and the world dissolved it in
		// the pass that noticed. Like defeat, nothing a caller can hand in.
		return ByStance(), nil
	default:
		return nil, fmt.Errorf("unknown dissolve cause %q: %w", cause.Kind(), ErrInvalidWorld)
	}
}

// projectWatchZones copies the encounter's zones into the session's own
// shape, field for field: same order, same cells (sneaking R15). Never nil.
func projectWatchZones(zones []encounter.WatchZone) []WatchZone {
	out := make([]WatchZone, 0, len(zones))
	for _, z := range zones {
		out = append(out, WatchZone{Watcher: string(z.Watcher), Cells: z.Cells})
	}
	return out
}

// ownShown is what a player's body shows because of what they hold, read off
// their own sheet: from their statuses ([status.ReadSheet]'s Seen) or their
// conditions, as [readsStatuses] says for the session's game.
func (m *Manager) ownShown(data *SessionData, sheet *character.Character) (encounter.StatusShown, error) {
	game, err := m.statusesGame(data)
	if err != nil {
		return encounter.StatusShown{}, err
	}
	read, err := characterStatuses(sheet, game)
	if err != nil {
		return encounter.StatusShown{}, err
	}
	if read != nil {
		return shownOf(read.read.Seen), nil
	}
	seenAs, err := sheet.SeenAs()
	if err != nil {
		return encounter.StatusShown{}, err
	}
	return statusShownFrom(seenAs), nil
}

// shownOf is how a sheet's statuses say it is seen, as the encounter takes
// it: the activity of the first of Body (the one that plays) and every Drawn
// visual in order, as [statusShownFrom] reads the conditions' answer.
func shownOf(seen status.Seen) encounter.StatusShown {
	var shown encounter.StatusShown
	if len(seen.Body) > 0 {
		shown.Activity = seen.Body[0].Activity
	}
	for _, drawn := range seen.Drawn {
		shown.Visuals = append(shown.Visuals, drawn.Visual)
	}
	return shown
}
