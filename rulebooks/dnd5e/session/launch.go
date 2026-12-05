// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/scenarios"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// Launch (rpg-project#542, "Launch", R7).
//
// One call builds the whole board, seats the party and lets the fight form,
// in one load-act-save under the session's guard and each party character's
// guard. It is the one host verb that starts a run; Join stays for a
// rejoin, and PlaceNPC for the demo vendor until authored world NPCs (R11).
//
// # What the host hands over, and what it no longer does
//
// The session id (the host mints it), the dungeon the toolkit's compiler
// produced (monster member ids already minted by the compile), the key the
// host registered it under, and the party in seat order. The host
// re-projects nothing: the authored cells, the endings the dungeon declares,
// the scenarios it binds and the boss it names are read here, off the
// compiled dungeon.
//
// # The order is the law
//
//  1. Everything that can be refused is refused before anything is written:
//     a party bigger than the seats, an id claimed twice, a character another
//     run holds, any sheet or monster that cannot be resolved — and, through
//     the encounter's ValidateBoard (Board's own validation, placing nobody),
//     every faction, cell or temper the encounter would refuse.
//  2. Each party character's first-admission long rest is saved, then its
//     seat: the rested and seated sheets land before the board is placed, so
//     every consult the placement makes reads the rested truth, and before
//     the run that holds them (seats.go says why that order).
//  3. The whole board — the party in seat order, then the monsters in
//     authored order, so the party is on the board to hear what a monster's
//     placement tells — is placed by the encounter's Board in one call: everyone stands,
//     then one look and one formation pass, so every fight that forms holds
//     everyone it should.
//  4. The run is saved; one report names every aggregate written or failed.

// Ending keys every launched run declares beside the dungeon's own.
const (
	// EndingWithdrawn is the party withdrawing: an external ending a host
	// fires with End.
	EndingWithdrawn = "withdrawn"

	// EndingBossDown fires when the dungeon's one boss placement goes down.
	// Declared only for a dungeon that names a boss.
	EndingBossDown = "boss-down"
)

// LaunchInput starts a run of an authored dungeon with a party.
type LaunchInput struct {
	// Session is the run's id, minted by the host. The run's world is stored
	// under the same id.
	Session string

	// DungeonKey is the key the host registered the dungeon under, written
	// on the session record so a client can fetch the room's appearance from
	// the same registry entry.
	DungeonKey string

	// Dungeon is the authored dungeon as the toolkit's compiler produced it,
	// monster member ids already minted. Shared vocabulary the host holds
	// from its registry, not a persistence shape.
	Dungeon *dungeonspec.Compiled

	// Party is the party's character ids in seat order: the first takes the
	// dungeon's first seat. Each is also the character's member id.
	Party []string
}

// LaunchOutput reports the launched run.
type LaunchOutput struct {
	// Session is the launched run's id.
	Session string

	// Members is every member placed on the board — the party in seat
	// order, then the monsters in authored order. A monster held in reserve is not
	// on the board and not here.
	Members []Member

	// Discovered is what each member first saw when the board was placed.
	Discovered map[string]Discovery

	// Formed is every fight the board's one look started, each holding
	// everyone in contact. Each Seq is in the delivered numbering of the
	// first party member, in seat order, that the fight holds.
	Formed []*Formed

	// Saved names every aggregate written: each party character, each seat,
	// the run's world and its session record.
	Saved SaveReport

	// Delivery names what reached the event stream.
	Delivery DeliveryReport
}

// launchMonster is one compiled placement resolved into what placing it needs.
type launchMonster struct {
	placement dungeonspec.MonsterPlacement
	sheet     *monster.Data
	temper    encounter.Temper
}

// Launch starts a run: the whole board, the party seated and rested, the fight
// formed last, one load-act-save (see the top of this file).
//
// Returns ErrNilInput, ErrNoSessionID, ErrInvalidWorld (no dungeon, a dungeon
// whose world or scenarios cannot be built, a party bigger than the seats, an
// authored template the rulebook cannot assemble), ErrNoMemberID,
// ErrDuplicateMember (an id claimed twice), ErrSessionExists,
// ErrSeatedElsewhere, ErrNoCharacter, ErrBadCharacter, ErrNoRef, ErrBadRef,
// ErrNoLoader, ErrUnknownContent, ErrShadowedRef (an authored template named
// for a rulebook monster), ErrNoFaction, ErrBadPosition, or ErrSaveFailed
// with a populated report.
func (m *Manager) Launch(ctx context.Context, in *LaunchInput) (*LaunchOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("launch: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Session == "" {
		return nil, fmt.Errorf("launch: %w", ErrNoSessionID)
	}
	if err := validateLaunch(in); err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	if err := m.refuseExistingSession(ctx, in.Session); err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}

	monsters, err := resolveLaunchMonsters(in.Dungeon)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	// EVERY STATUS A LINE CAN GIVE COMPILES (rpg-project#1024): the content
	// check, asked before anything is written, so a status the rules refuse
	// is a launch refused rather than a line that fails when it lands.
	if err := refuseLaunchContent(in.Dungeon); err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	tables, err := launchTables(ctx, in.Dungeon)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	world, site, err := launchWorld(in.Dungeon, in.DungeonKey, m.sites)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}

	data := &SessionData{ID: in.Session, Encounter: in.Session, Dungeon: in.DungeonKey, Tables: tables}
	scope, err := m.openScope(ctx, data, world, in.Party...)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	scope.touched = true

	// EACH PARTY CHARACTER'S GUARD, after the session's, in id order.
	releaseParty, err := m.acquireCharactersFor(ctx, scope, in.Party...)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	defer releaseParty()

	// 1. Refused before anything is written: every sheet resolves, nobody is
	// seated elsewhere, and each first-admission rest resolves (in memory).
	sheets := m.sheetsFor(scope)
	// EACH REST IS HANDED THE REST OF THE PARTY (rpg-project#989): a rest ends
	// what another member's cast keeps up on the rester and breaks the
	// rester's own concentration, so every party member goes down beside the
	// rester, and every sheet a rest changes is held, newest record per
	// character, until the whole board is accepted.
	held := &pendingSheets{}
	for _, id := range in.Party {
		if err := m.refuseSeatedElsewhere(ctx, in.Session, id); err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		if _, err := held.load(ctx, sheets, "party member", id); err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
	}
	for _, id := range in.Party {
		record, err := held.load(ctx, sheets, "party member", id)
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		var others []resolution.Participant
		for _, other := range in.Party {
			if other == id {
				continue
			}
			peer, err := held.load(ctx, sheets, "party member", other)
			if err != nil {
				return nil, fmt.Errorf("launch: %w", err)
			}
			others = append(others, resolution.Participant{Character: peer})
		}
		resolved, err := firstAdmissionRest(ctx, record, others)
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		held.hold(resolved.Character)
		for _, peer := range resolved.DirtyCharacters {
			held.hold(peer)
		}
	}
	rested := held.ordered()
	names := make([]string, 0, len(in.Party))
	for _, id := range in.Party {
		projected, err := projectCharacter(ctx, id, held.byID[id])
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		names = append(names, projected.Sheet.Name)
	}

	// 2. The whole board, the party in seat order then the monsters in authored
	// order, as one placement — and validated by the encounter's own Board
	// validation before anything is written.
	orientation := in.Dungeon.Field.Canvas.Orientation
	board := make([]encounter.JoinInput, 0, len(monsters)+len(in.Party))
	for i, id := range in.Party {
		seat := in.Dungeon.PartyStart[i].At
		join, err := joinInputFor(scope, id, KindPlayer, names[i],
			encounter.HexCellAt(orientation, int(seat.X), int(seat.Y)), false, nil, "", nil, socialPlacement{})
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		// Every seat looks the start's way (sneaking R13): the compile lowered
		// the author's compass word, and nil leaves the composition's rule
		// bearing of 180.
		join.Facing = in.Dungeon.StartFacingDegrees
		board = append(board, join)
	}
	for _, monster := range monsters {
		scope.data.NPCs = append(scope.data.NPCs, *monster.sheet)
		at := monster.placement.At
		join, err := joinInputFor(scope, monster.placement.MemberID, KindMonster, monster.sheet.Name,
			encounter.HexCellAt(orientation, int(at.X), int(at.Y)),
			false, monster.placement.Holds, monster.placement.Faction, monster.placement.Arrives,
			socialPlacement{
				Options:   monster.placement.Options,
				Behaviors: monster.placement.Behaviors, Temper: monster.temper,
			})
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		// THE HOLDABLE PROPS IT STARTS HOLDING (rpg-project#1448, #1494): the
		// binding's `holds:` ids that name a holdable prop of the site, in its
		// hands and on no map from the first moment, converted at the boundary
		// as `Holds` is (a []string in, the composition's own PropID out).
		// Dropped here, a launched creature would hold nothing and its key
		// would lie on the floor.
		for _, prop := range monster.placement.HoldsProps {
			join.HoldsProps = append(join.HoldsProps, encounter.PropID(prop))
		}
		join.AppearanceRef = monster.placement.AppearanceRef
		join.DefaultActivityRef = monster.placement.DefaultActivityRef
		join.MaterialChannels = monster.placement.MaterialChannels
		// Physical bindings name states on the designated behavior instance,
		// never an unrelated role's private progress. Carry the compiled names.
		join.BlockingStates = monster.placement.BlockingStates
		// The doors those states hold (rpg-project#852, R5, the author's
		// `holds`): carried beside the blocking states, or a posted guard
		// holds his one cell and the party steps through the opening beside
		// him. Nil holds nothing.
		join.Posts = monster.placement.Posts
		// What a state gives on entering it (rpg-project#989, #1106): bound
		// beside the posts, from the same compiled creature. Dropped here, no
		// launched creature would ever note what its machine gives, and a
		// line requiring that topic would refuse the launch, the engine
		// seeing a required topic nothing gives. Nil gives nothing.
		join.Outcomes = monster.placement.Outcomes
		// What a creature's OTHER routines give on entering their states
		// (rpg-project#989, encounter v0.279.0): copied beside the body's, from
		// the same compiled creature. Dropped here, a second routine's states
		// would give nothing, and a line requiring what it gives would refuse
		// the launch. Nil gives nothing.
		join.RoleOutcomes = monster.placement.RoleOutcomes
		// The custom items the author says it has equipped (rpg-project#850,
		// #1169), carried unread: the encounter keeps them on the creature so
		// that looting its body can take them. Nil carries none.
		join.Equipment = monster.placement.Equipment
		// The author's facing, lowered to a bearing by the compile (sneaking
		// R13); nil leaves the composition's rule bearing of 180.
		join.Facing = monster.placement.FacingDegrees
		board = append(board, join)
	}
	if err := scope.enc.ValidateBoard(&encounter.BoardInput{Members: board}); err != nil {
		return nil, fmt.Errorf("launch: %w", translate(err))
	}

	// 2b. The site piece, before anything that names it is written (sites.go):
	// the only place a site is first compiled from authored content, so the
	// only place it is stored. Content-addressed, so a launch that fails
	// after this leaves nothing wrong behind.
	if err := m.storeSite(ctx, site); err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}

	// 3. Rested, then seated: both land before the board is placed, so every
	// standing and sheet consult the placement makes reads the rested truth,
	// and before the run that holds them is saved.
	for _, record := range rested {
		if err := sheets.save(ctx, record); err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
	}
	for _, id := range in.Party {
		if err := m.writeSeat(ctx, scope, id, in.Session); err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
	}

	// 4. One placement, one look, one formation pass: every fight that forms
	// holds everyone it should.
	placed, err := scope.enc.Board(&encounter.BoardInput{Members: board})
	if err != nil {
		return nil, fmt.Errorf("launch: %w", saveErrorAfterWrites(scope, "", translate(err)))
	}
	var members []Member
	for _, joined := range placed.Joined {
		if !joined.Reserved {
			members = append(members, projectMember(joined.Member))
		}
	}

	// 5. The run.
	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	formed := make([]*Formed, 0, len(placed.Formed))
	for _, bubble := range placed.Formed {
		formed = append(formed, projectFormed(bubble))
	}
	return &LaunchOutput{
		Session:    in.Session,
		Members:    members,
		Discovered: projectDiscoveries(placed.IntelDeltas),
		Formed:     formed,
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// validateLaunch refuses a launch that is wrong in itself, before any read: no
// dungeon, no party, a party bigger than the seats, an empty id, or an id
// claimed twice across the party and the compiled monsters.
func validateLaunch(in *LaunchInput) error {
	if in.Dungeon == nil {
		return fmt.Errorf("no dungeon: %w", ErrInvalidWorld)
	}
	if len(in.Party) == 0 {
		return fmt.Errorf("no party: %w", ErrNoMemberID)
	}
	// THE PARTY'S SHARING DIAL (rpg-project#935): a stop the engine has not
	// built is refused HERE, where a run is started for players, and nowhere
	// else — AtlasOf builds the same dungeon to preview it, and a run that
	// exists was launched past this line.
	if err := encounter.LaunchableSharing(in.Dungeon.Field.Sharing); err != nil {
		if errors.Is(err, encounter.ErrSharedKnowledgeNotBuilt) {
			return fmt.Errorf("%s: %w", strings.TrimSuffix(err.Error(), ": "+encounter.ErrSharedKnowledgeNotBuilt.Error()), ErrSharingNotBuilt)
		}
		return fmt.Errorf("%w: %v", ErrInvalidWorld, err)
	}
	if len(in.Party) > len(in.Dungeon.PartyStart) {
		return fmt.Errorf("a party of %d and a dungeon that seats %d: %w",
			len(in.Party), len(in.Dungeon.PartyStart), ErrInvalidWorld)
	}
	claimed := make(map[string]string, len(in.Party)+len(in.Dungeon.Monsters))
	claim := func(id, who string) error {
		if id == "" {
			return fmt.Errorf("%s has no id: %w", who, ErrNoMemberID)
		}
		if prev, taken := claimed[id]; taken {
			return fmt.Errorf("member id %q is claimed twice, by %s and by %s: %w", id, prev, who, ErrDuplicateMember)
		}
		claimed[id] = who
		return nil
	}
	for i, id := range in.Party {
		if err := claim(id, fmt.Sprintf("party member %d", i)); err != nil {
			return err
		}
	}
	for _, placement := range in.Dungeon.Monsters {
		if err := claim(placement.MemberID, fmt.Sprintf("monster %s", placement.Ref)); err != nil {
			return err
		}
	}
	return nil
}

// refuseExistingSession refuses a session id already in use: the id names a
// game in progress.
func (m *Manager) refuseExistingSession(ctx context.Context, id string) error {
	existing, err := m.sessions.GetSession(ctx, id)
	switch {
	case err == nil && existing != nil:
		return fmt.Errorf("%q: %w", id, ErrSessionExists)
	case err == nil:
		return fmt.Errorf("%q: GetSession reported success with no data: %w", id, ErrBadRepository)
	case errors.Is(err, ErrNotFound):
		return nil
	default:
		return fmt.Errorf("checking for an existing session: %w", err)
	}
}

// resolveLaunchMonsters builds every compiled placement's sheet, folds its
// table and resolves its temper, refusing the first that cannot be resolved —
// all before the world exists, so nothing is placed for a launch that fails.
func resolveLaunchMonsters(dungeon *dungeonspec.Compiled) ([]launchMonster, error) {
	out := make([]launchMonster, 0, len(dungeon.Monsters))
	for _, placement := range dungeon.Monsters {
		sheet, err := instantiateWithActionAugments(placement.MemberID, placement.Ref, placement.Actions,
			placement.AddActions, placement.DropActions, templateFor(dungeon.Templates, placement.Ref))
		if err != nil {
			return nil, fmt.Errorf("monster %q: %w", placement.MemberID, err)
		}
		if len(placement.Table) != 0 || placement.Machine != nil {
			return nil, fmt.Errorf("monster %q: use canonical behaviors, not legacy table/machine input: %w", placement.MemberID, ErrInvalidWorld)
		}
		temper, err := resolvedTemper(placement.Temper)
		if err != nil {
			return nil, fmt.Errorf("monster %q: %w", placement.MemberID, err)
		}
		out = append(out, launchMonster{placement: placement, sheet: sheet, temper: temper})
	}
	return out, nil
}

// launchWorld builds the run's empty world from the compiled field and the
// endings the dungeon declares: the party withdrawing, the boss going down
// when it names one, every scenario it binds, and its own authored endings.
// Nobody is on it yet. Its field compiles into sites once per content
// (rpg-project#879 S5), and the compiled site comes back beside the world
// that names it by hash.
func launchWorld(
	dungeon *dungeonspec.Compiled, key string, sites encounter.SiteProvider,
) (*encounter.EncounterData, *encounter.Site, error) {
	endings, err := launchEndings(dungeon)
	if err != nil {
		return nil, nil, err
	}
	// WHAT THE RUN IS A RUN OF (rpg-project#1001): the key the host launched
	// it under and the hash of the compiled dungeon, on the record's
	// scene_content. A hash that cannot be taken is left off, never wrong:
	// the run still launches.
	content, err := dungeon.ContentHash()
	if err != nil {
		content = ""
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Key:          key,
		Content:      content,
		Field:        dungeon.Field,
		Endings:      endings,
		Retention:    encounter.RetentionUnbounded,
		Capabilities: encounter.RefusingCapabilities(),
		Sites:        sites,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrInvalidWorld, err)
	}
	data := enc.ToData()
	return &data, enc.Site(), nil
}

// launchEndings is every ending a launched run declares, in a fixed order.
func launchEndings(dungeon *dungeonspec.Compiled) ([]encounter.EndingInput, error) {
	endings := []encounter.EndingInput{{Key: EndingWithdrawn, Trigger: encounter.TriggerExternal{}}}

	var boss string
	for _, placement := range dungeon.Monsters {
		if !placement.Boss {
			continue
		}
		if boss != "" {
			return nil, fmt.Errorf("the dungeon names two bosses, %q and %q: %w",
				boss, placement.MemberID, ErrInvalidWorld)
		}
		boss = placement.MemberID
	}
	if boss != "" {
		endings = append(endings, encounter.EndingInput{
			Key: EndingBossDown, Trigger: encounter.TriggerMemberDown{Member: encounter.MemberID(boss)},
		})
	}

	ids := make([]string, 0, len(dungeon.Scenarios))
	for id := range dungeon.Scenarios {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	facts := scenarios.FactsFrom(dungeon.Field)
	for _, id := range ids {
		scenario, known := scenarios.Lookup(id)
		if !known {
			return nil, fmt.Errorf("scenario %q: none by that name: %w", id, ErrInvalidWorld)
		}
		declared, err := scenario.New(dungeon.Scenarios[id], facts)
		if err != nil {
			return nil, fmt.Errorf("scenario %q: %w: %v", id, ErrInvalidWorld, err)
		}
		endings = append(endings, declared.Endings...)
	}
	return append(endings, dungeon.Endings...), nil
}

// launchTables builds every authored table's sitting, in authored order. The
// coins the author wrote are read here, by the host that knows the unit; the
// rules of the game are tableplay's to judge, and its refusal of the settings
// is told in this package's word without its own sentinel.
func launchTables(ctx context.Context, dungeon *dungeonspec.Compiled) ([]tableplay.SittingData, error) {
	var out []tableplay.SittingData
	placed := make(map[string]bool, len(dungeon.Monsters))
	for _, monster := range dungeon.Monsters {
		placed[monster.MemberID] = true
	}
	for _, table := range dungeon.GameTables {
		stake, err := currency.ParseCost(table.Stake)
		if err != nil {
			return nil, fmt.Errorf("%w: table %q stake %q: %v", ErrUnknownContent, table.ID, table.Stake, err)
		}
		if table.Pay != "pot" {
			return nil, fmt.Errorf("table %q pays %q, and only the pot is built: %w", table.ID, table.Pay, ErrInvalidWorld)
		}
		var low bool
		switch table.Game.Wins {
		case "low":
			low = true
		case "high":
		default:
			return nil, fmt.Errorf("table %q: game %q wins %q: %w", table.ID, table.Game.ID, table.Game.Wins, ErrInvalidWorld)
		}
		seats := make([]tableplay.GuardSeat, 0, len(table.Seats))
		for _, seat := range table.Seats {
			if !placed[seat.Member] {
				return nil, fmt.Errorf("table %q seats %q, no placed creature: %w", table.ID, seat.Member, ErrInvalidWorld)
			}
			purse, err := currency.ParseCost(seat.Purse)
			if err != nil {
				return nil, fmt.Errorf("%w: table %q seat %q purse %q: %v",
					ErrUnknownContent, table.ID, seat.Member, seat.Purse, err)
			}
			seats = append(seats, tableplay.GuardSeat{Member: seat.Member, Purse: purse})
		}
		ways, err := tableWaysOf(table.ID, table.Game.Ways)
		if err != nil {
			return nil, err
		}
		cheats := make([]tableplay.Cheat, 0, len(table.Game.Cheats))
		for _, cheat := range table.Game.Cheats {
			cheats = append(cheats, tableplay.Cheat{
				Name: cheat.Name, Kind: cheat.Kind, Skill: cheat.Skill, UsesPerHand: cheat.UsesPerHand,
			})
		}
		settings := tableplay.Settings{
			ID: table.ID, Name: table.Name, Stake: stake, Seats: seats,
			Cheats: slices.Clone(table.Cheats), Sharing: table.Sharing, CaughtTopic: table.CaughtTopic,
			Game: tableplay.Game{
				ID: table.Game.ID, Name: table.Game.Name, Slots: slices.Clone(table.Game.Slots),
				RollBeatSeconds: table.Game.RollBeatSeconds, Cheats: nilIfNoCheats(cheats),
				Ways: ways,
				Rules: tablegame.Rules{
					Dice: table.Game.Dice, Sides: table.Game.Sides, KeepAtLeast: table.Game.KeepAtLeast,
					FaceScores: slices.Clone(table.Game.FaceScores), Low: low,
				},
			},
		}
		made, err := tableplay.NewSitting(ctx, &tableplay.NewSittingInput{Settings: settings})
		if err != nil {
			return nil, fmt.Errorf("table %q: %w: %v", table.ID, ErrInvalidWorld, err)
		}
		out = append(out, made.Data)
	}
	return out, nil
}

// tableWaysOf maps a compiled game's authored ways (rpg-project#1562) onto the
// table's own: a built-in keep rule by name, or the author's faces, and when the
// way watches. nil for a game that defines none, so a sitting without ways is
// stored as it always was. A watch's pot is the author's coins ("4 sp"), read
// by the same call a stake is, so an unknown unit is refused at launch in the
// stake's words.
// EVERY FIELD OF A COMPILED WAY IS MAPPED OR JUSTIFIED in
// TestEveryFieldOfACompiledWayIsMapped: a field a later encounter adds fails it
// until it is carried here, so it cannot be silently dropped.
func tableWaysOf(table string, ways map[string]dungeonspec.CompiledWay) (map[tableplay.Way]tableplay.WayDef, error) {
	var out map[tableplay.Way]tableplay.WayDef
	for name, way := range ways {
		if out == nil {
			out = make(map[tableplay.Way]tableplay.WayDef, len(ways))
		}
		def := tableplay.WayDef{Keep: tableplay.Way(way.Keep), KeepFaces: slices.Clone(way.KeepFaces), Turn: way.Turn}
		if way.Watch != nil {
			def.Watch = &tableplay.WatchDef{Always: way.Watch.Always}
			if way.Watch.PotAtLeast != "" {
				pot, err := currency.ParseCost(way.Watch.PotAtLeast)
				if err != nil {
					return nil, fmt.Errorf("%w: table %q way %q watches at a pot of %q: %v",
						ErrUnknownContent, table, name, way.Watch.PotAtLeast, err)
				}
				def.Watch.PotAtLeast = pot.Copper
			}
		}
		out[tableplay.Way(name)] = def
	}

	return out, nil
}

// nilIfNoCheats keeps a game that defines no cheat exactly as it was before
// cheats existed: no empty list in the stored sitting.
func nilIfNoCheats(cheats []tableplay.Cheat) []tableplay.Cheat {
	if len(cheats) == 0 {
		return nil
	}

	return cheats
}
