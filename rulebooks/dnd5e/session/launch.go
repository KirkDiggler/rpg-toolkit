// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"slices"
	"sort"
	"strings"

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

	// World is the id of the world the run is played in: the key of the
	// host's world list of statuses ([Config.WorldStatuses]), saved on the
	// session as an id only ([SessionData.World]). Empty is a world of the
	// run's own, keyed by the session's id: what the site writes is gathered
	// into it ([RunWorldStatuses]), so an author's edit reaches only runs
	// launched afterwards.
	World string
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
	equipment []encounter.ItemGrant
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
	// THE SITE'S STATUSES ARE ITS WORLD'S (rpg-project#1932): the world is
	// the host's by id, or the run's own when none is passed. Every status
	// block the site writes is checked against the world's list with the
	// one check a studio's save shares ([CheckContent], before anything is
	// written, so a status the rules refuse is a launch refused rather than
	// a line that fails when it lands), then gathered into the list. Only
	// the world's id is saved with the session.
	worldID := in.World
	if worldID == "" {
		worldID = in.Session
	}
	worldStatuses, err := m.worldStatusesOf(ctx, &SessionData{World: worldID})
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	if err := refuseLaunchContent(in.Dungeon, worldStatuses); err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	tables, err := launchTables(ctx, in.Dungeon)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	if err := m.gatherWorld(ctx, worldID, worldEntriesOfAuthored(siteAuthored(in.Dungeon))); err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}
	world, site, err := launchWorld(in.Dungeon, in.DungeonKey, m.sites)
	if err != nil {
		return nil, fmt.Errorf("launch: %w", err)
	}

	data := &SessionData{ID: in.Session, Encounter: in.Session, Dungeon: in.DungeonKey, Tables: tables, World: worldID}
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
		record, err := held.load(ctx, sheets, "party member", id)
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		// A THING CARRIED IN BRINGS ITS STATUS to the world's list, before
		// the verb's game is first built.
		if err := m.gatherWorld(ctx, worldID, worldEntriesOfSheet(record)); err != nil {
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
		game, err := scope.game()
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		// No place stands before the run is placed: none is handed in. Nor
		// does Launch pass a party member over (it refuses one it cannot
		// load), so it names nobody not handed in: a reach out of the party
		// (a copy given in another run) refuses the launch.
		resolved, err := firstAdmissionRest(ctx, record, others, game, nil)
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
		game, err := scope.game()
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
		projected, err := projectCharacter(ctx, id, held.byID[id], game)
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
	purses := seatPurses(tables)
	for _, monster := range monsters {
		// A GUARD'S COIN IS ON HIS OWN SHEET (rpg-project#1616): the site's
		// `purse` becomes his wallet, in copper, and every payment to or from him
		// is made through the table's door against it.
		if purse, seated := purses[monster.placement.MemberID]; seated {
			monster.sheet.Wallet = currency.FromCopper(purse)
		}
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
		// The encounter keeps the authored equipment grants until body loot.
		// They do not arm or equip the monster's live sheet.
		join.Equipment = monster.equipment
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

	// 4b. THE PLACES THAT STAND FROM LAUNCH hold their statuses, given
	// through the courier once everyone is placed ([Manager.giveLaunchPlaces]);
	// the encounter stood them up at Setup.
	if err := m.giveLaunchPlaces(ctx, scope, in.Dungeon.Field.Places); err != nil {
		return nil, fmt.Errorf("launch: %w", saveErrorAfterWrites(scope, "", err))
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
		template := templateFor(dungeon.Templates, placement.Ref)
		sheet, err := instantiateWithWeaponAugments(placement.MemberID, placement.Ref, placement.Weapons,
			placement.AddWeapons, placement.RemoveWeapons, template)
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
		equipment, err := bodyEquipment(placement, template, sheet)
		if err != nil {
			return nil, fmt.Errorf("monster %q body equipment: %w", placement.MemberID, err)
		}
		out = append(out, launchMonster{placement: placement, sheet: sheet, temper: temper, equipment: equipment})
	}
	return out, nil
}

// bodyEquipment keeps custom grants and adds one of each surviving authored
// weapon and the template's authored armor. The finished sheet supplies the
// result of replacement and removal; the written lists only tell which refs
// are authored, so inherited weapons are not mistaken for loot.
func bodyEquipment(placement dungeonspec.MonsterPlacement, template *dungeonspec.TemplateSpec, sheet *monster.Data) ([]encounter.ItemGrant, error) {
	authored := make(map[string]struct{})
	mark := func(weaponRefs []string) {
		for _, ref := range weaponRefs {
			authored[ref] = struct{}{}
		}
	}
	mark(placement.Weapons)
	mark(placement.AddWeapons)
	if template != nil {
		mark(template.Weapons)
		mark(template.AddWeapons)
	}

	var itemRefs []string
	for _, action := range sheet.Actions {
		ref := action.Ref.String()
		if _, written := authored[ref]; written {
			itemRefs = append(itemRefs, ref)
			delete(authored, ref) // a weapon may be written twice, but one is given
		}
	}
	if template != nil && template.Armor != "" {
		itemRefs = append(itemRefs, template.Armor)
	}

	grants := slices.Clone(placement.Equipment)
	for _, ref := range itemRefs {
		item, err := rulebookItemByRef(ref)
		if err != nil {
			return nil, err
		}
		grants = append(grants, encounter.ItemGrant{ID: ref, Name: item.EquipmentName()})
	}
	return grants, nil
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
	senders, err := SendersFor(dungeon.GameTables)
	if err != nil {
		return nil, nil, err
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		GameStatuses: gameStatusesOf(dungeon.GameTables),
		Senders:      senders,
		Key:          key,
		Content:      content,
		Field:        placesField(dungeon.Field),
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
		// A GAME THAT NAMES NO POT takes no stake and pays no pot out: its table
		// may leave `stake` and `payout` empty. The built rules say whether the game
		// names a pot, the one answer every layer reads; a stake written on such a
		// table is parsed as any is, and the table refuses it by name.
		game, gameErr := gameOf(table)
		noPot := gameErr == nil && game.Authored != nil && game.Authored.PotName() == ""
		stake := currency.FromCopper(0)
		if table.Stake != "" || !noPot {
			parsed, err := currency.ParseCost(table.Stake)
			if err != nil {
				return nil, fmt.Errorf("%w: table %q stake %q: %v", ErrUnknownContent, table.ID, table.Stake, err)
			}
			stake = parsed
		}
		if table.Payout != "pot" && (!noPot || table.Payout != "") {
			return nil, fmt.Errorf("table %q pays %q, and only the pot is built: %w", table.ID, table.Payout, ErrInvalidWorld)
		}
		if gameErr != nil {
			return nil, gameErr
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
		settings := tableplay.Settings{
			ID: table.ID, Name: table.Name, Stake: stake, Seats: seats,
			Sharing: table.Sharing, CaughtTopic: table.CaughtTopic,
			Game: game, // a table plays its game as written: it lists no cheat
		}
		made, err := tableplay.NewSitting(ctx, &tableplay.NewSittingInput{Settings: settings, Host: readHost()})
		if err != nil {
			return nil, fmt.Errorf("table %q: %w: %v", table.ID, ErrInvalidWorld, err)
		}
		out = append(out, made.Data)
	}
	return out, nil
}

// seatPurses is each guard's purse across the tables, in copper, by member. The
// site compiler refuses one creature in two seats, so each member appears once
// and nothing is chosen between purses.
func seatPurses(tables []tableplay.SittingData) map[string]int {
	out := map[string]int{}
	for _, table := range tables {
		for _, seat := range table.Settings.Seats {
			out[seat.Member] = seat.Purse.Copper
		}
	}

	return out
}

// gameOf is the rulebook's game a compiled table plays: the game its author wrote in
// keys. There is no other: a site names no game it does not write.
func gameOf(table dungeonspec.CompiledGameTable) (tableplay.Game, error) {
	// A WRITTEN GAME is the author's keys, as the site compiled them: the table
	// reads them as JSON, because the rulebook's table package imports no
	// compiler, and judges what it can play (rpg-project#1681).
	if table.Game.Written == nil {
		return tableplay.Game{}, fmt.Errorf("table %q: game %q writes no game: %w", table.ID, table.Game.ID, ErrInvalidWorld)
	}
	raw, err := json.Marshal(table.Game.Written)
	if err != nil {
		return tableplay.Game{}, fmt.Errorf("table %q: game %q: %w: %v", table.ID, table.Game.ID, ErrInvalidWorld, err)
	}
	built, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: table.Game.ID, Name: table.Game.Name, Written: raw})
	if err != nil {
		return tableplay.Game{}, fmt.Errorf("table %q: game %q: %w: %v", table.ID, table.Game.ID, ErrInvalidWorld, err)
	}

	return built, nil
}

// gameStatusesOf is the statuses the site's games give, each once in the order
// first met: the run carries them so the one walk that finds a row's status finds
// them ([encounter.SetupInput.GameStatuses]). Two tables playing one game give one.
func gameStatusesOf(tables []dungeonspec.CompiledGameTable) []encounter.StatusGrant {
	var out []encounter.StatusGrant
	seen := map[string]bool{}
	for _, given := range gameStatusGivings(tables) {
		if seen[given.Status] {
			continue
		}
		seen[given.Status] = true
		out = append(out, encounter.StatusGrant{ID: given.Status, Status: slices.Clone(given.Block)})
	}

	return out
}

// gameStatusGivings walks each written game's effects once, even when several
// tables play the same game. Unlike gameStatusesOf, it preserves the giver.
func gameStatusGivings(tables []dungeonspec.CompiledGameTable) iter.Seq2[string, *dungeonspec.CompiledGive] {
	return func(yield func(string, *dungeonspec.CompiledGive) bool) {
		seen := map[string]bool{}
		for _, table := range tables {
			game := table.Game
			if game.Written == nil || seen[game.ID] {
				continue
			}
			seen[game.ID] = true
			for _, effect := range game.Written.On {
				if effect.Give != nil && !yield(game.ID, effect.Give) {
					return
				}
			}
		}
	}
}
