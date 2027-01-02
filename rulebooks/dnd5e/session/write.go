// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/npc"
	"github.com/KirkDiggler/rpg-toolkit/play/interrupt"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// JoinInput places a member into a session's encounter.
type JoinInput struct {
	// Session is the session to join.
	Session string

	// Member is the joining player's character ID, which is also the ID they
	// are known by inside the encounter.
	//
	// There is no ref here, and its absence is the point. A ref names the
	// package that can load some data; no toolkit package can load a player
	// character, because the host owns it and only the host's repository can
	// produce it. A "dnd5e:characters:..." ref would claim otherwise.
	Member string

	// Position is the cell to place them on, in dungeon-absolute space —
	// the same coordinates the Atlas and every other verb speak. Which room
	// owns that cell is worked out here; a caller places somebody on the map,
	// not in a chamber (rpg-project#227).
	Position spatial.Position
}

// JoinOutput reports the join and what it revealed.
type JoinOutput struct {
	// Member is the joined member's placement.
	Member Member

	// Character is the joined character's state, derived after loading.
	//
	// Always populated: Join is players only, and a player with no loadable
	// character does not join at all.
	Character *CharacterState

	// Discovered is what changed in each observer's perception, keyed by
	// observer. Absent observers saw nothing new.
	Discovered map[string]Discovery

	// Outcome is present if an ending fired on the join.
	Outcome *Outcome

	// Formed is present if arriving put the newcomer in sight of the other
	// side and a fight started around them.
	Formed *Formed

	// Saved names what was persisted.
	Saved SaveReport

	// Delivery names what reached the event stream.
	Delivery DeliveryReport
}

// PlaceNPCInput places a caller-supplied world NPC into a session's
// encounter (rpg-toolkit#1404).
//
// NPC IS CALLER-SUPPLIED, NOT RESOLVED FROM A REF — the one place this
// verb's shape diverges from a launched monster's, deliberately. instantiate()
// resolves a monster's ref through monsters.ByRef, a real toolkit-shipped catalog of
// code-built stat blocks; no NPC equivalent exists or is planned
// (docs/ideas/dnd5e-npcs/design.md already ruled out a NewBlacksmith-style
// toolkit archetype). So where a monster placement takes a Ref string and the
// launch builds the content itself, PlaceNPC takes the already-built content directly — the
// caller decided default-vs-explicit (npcs.NewMerchant's nil-vs-config
// signal) before this verb is ever called, and this verb does not
// re-interpret that decision a second time.
type PlaceNPCInput struct {
	// Session is the session to place into.
	Session string

	// Member is the ID the new member is known by inside the encounter.
	Member string

	// Position is the cell to place it on, in dungeon-absolute space. See
	// JoinInput.Position.
	Position spatial.Position

	// NPC is the already-built content this member is placed from. Required
	// — nil is refused with ErrNoRef, the same sentinel a monster placement
	// uses for an empty Ref: the same shape of caller mistake, the same error.
	NPC *npc.Data
}

// PlaceNPCOutput reports the placement and what it revealed.
type PlaceNPCOutput struct {
	// Member is the new member's placement.
	Member Member

	// Discovered is what changed in each observer's perception, keyed by
	// observer. Absent observers saw nothing new.
	Discovered map[string]Discovery

	// Outcome is present if an ending fired on the placement.
	Outcome *Outcome

	// Formed is present if the placed NPC arrived in sight of both sides and
	// a fight started around it. In the MVP this should never actually
	// happen — KindWorld is on neither side of sidesInContactOrder,
	// structurally — but the field exists so this verb reports what
	// encounter.Join actually returned rather than assuming a shape.
	Formed *Formed

	// Saved names what was persisted.
	Saved SaveReport

	// Delivery names what reached the event stream.
	Delivery DeliveryReport
}

// ExitInput removes a member from a session's encounter.
type ExitInput struct {
	// Session is the session to leave.
	Session string

	// Member is the departing member.
	Member string

	// At is the time of the exit. THE HOST MUST SET IT FROM ITS OWN CLOCK, as
	// it binds Member; a time a client sent is never read. It stamps the cup of
	// a guard whose roll the departure puts down, so his wait is the same
	// length as after any other move (a deal, a keep and a leave need it too).
	At time.Time
}

// ExitOutput reports the departure and what the member took with them.
type ExitOutput struct {
	// Outcome is the member's final placement.
	Outcome MemberOutcome

	// Carry is what the member knew on the way out — the knowledge that
	// leaves with them rather than staying with the encounter.
	Carry []Sighting

	// Discovered is what changed in remaining observers' perception.
	Discovered map[string]Discovery `json:"discovered,omitempty"`

	// Closed is present if the encounter auto-closed because the last member
	// left.
	Closed *Outcome

	// Saved names what was persisted.
	Saved SaveReport

	// Delivery names what reached the event stream.
	Delivery DeliveryReport
}

// EndInput closes a session's encounter through a declared external ending.
type EndInput struct {
	// Session is the session to close.
	Session string

	// Ending is the key of the declared external ending to fire.
	Ending string
}

// EndOutput reports how the encounter closed.
type EndOutput struct {
	// Outcome is the final state: which ending fired and where everyone stood.
	Outcome Outcome

	// Saved names what was persisted.
	Saved SaveReport

	// Delivery names what reached the event stream.
	Delivery DeliveryReport
}

// Join brings a PLAYER into the session's encounter and reports what came into
// view as a result.
//
// Players only. Content that lives in code — monsters — enters through Launch,
// and the split is by where the data comes from rather than by what the thing
// is: a character is loaded from the host's repository, a monster is built from
// a ref. That distinction survives contact with the future, where "player or
// monster" does not — a durable NPC would be a monster you load.
//
// The character is loaded BEFORE the placement, which is the point of loading
// at join at all: a session that accepted a player with no character would look
// healthy until the first verb that needed a sheet, and would then fail
// somewhere with no visible connection to the join that caused it.
//
// On the character's first-ever admission to this encounter, Join resolves a
// normal long rest from the persisted record and immediately saves it before
// projection or placement. That early write makes the repository authoritative
// for every standing, cast, and driven-turn callback placement may trigger. A
// later failure leaves the valid between-runs rest durable and reports it in a
// SaveError. EverMembers is the durable admission record, so a current
// duplicate and an exit/rejoin never rest or save again.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoSession,
// ErrNoEncounter, ErrNoCharacter, ErrBadCharacter, ErrBadAttack if the
// character's own main-hand weapon cannot be compiled into their member
// record's static Actions fact, ErrBadPosition if no room owns the cell they
// were placed on, ErrClosed if the encounter has already ended, or
// ErrSaveFailed with a populated report.
//
// ErrBadAttack WENT AWAY AND CAME BACK, which is worth a line because the
// record should not read as though it never left. When the compiling moved into
// resolution's projection, that entry reported the failure as a bad participant
// and this seam could translate it only one way, so a broken loadout arrived as
// a corrupt character. The projection reports the finer failure under its own
// sentinel now and [projectionSentinel] reads it to choose this package's word.
// A host can tell "this player's weapon is broken" from "this player's sheet is
// corrupt" again.
func (m *Manager) Join(ctx context.Context, in *JoinInput) (*JoinOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("join: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("join: %w", ErrNoMemberID)
	}

	scope, err := m.openForChange(ctx, "join", in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("join: %w", err)
	}

	// THE SEAT CHANGES UNDER BOTH GUARDS: the session's is held, the
	// character's is taken here, session first (seats.go). A character
	// another run holds is refused before anything is written.
	releaseCharacter, err := m.acquireCharactersFor(ctx, scope, in.Member)
	if err != nil {
		return nil, fmt.Errorf("join: %w", err)
	}
	defer releaseCharacter()
	if err := m.refuseSeatedElsewhere(ctx, in.Session, in.Member); err != nil {
		return nil, fmt.Errorf("join: %w", err)
	}

	// Read the durable admission record BEFORE encounter.Join can add this
	// member to it. Current membership is deliberately not the gate: Exit keeps
	// EverMembers, which is what makes a later Join a rejoin rather than another
	// launch rest.
	persisted := scope.enc.ToData()
	everAdmitted := make(map[string]bool, len(persisted.EverMembers))
	for _, member := range persisted.EverMembers {
		everAdmitted[string(member)] = true
	}

	record, err := m.sheetsFor(scope).load(ctx, "character", in.Member)
	if err != nil {
		return nil, fmt.Errorf("join: %w", err)
	}
	scope.forgetGame()
	var told restTold
	if !everAdmitted[in.Member] {
		if record, told, err = m.restOnFirstAdmission(ctx, scope, record); err != nil {
			return nil, fmt.Errorf("join: %w", err)
		}
	}

	// ONE QUESTION, ONE ANSWER. The record goes down and everything this verb
	// needs about the character comes back: the folded armour class, the static
	// facts, and the main-hand attack. Join used to load a sheet of its own and
	// read three of those off it; what it holds now is a record on the way in
	// and numbers on the way out.
	//
	// Asked BEFORE the placement because the placement needs the name. On
	// first admission the rest is already durable, so every failure from here
	// through commit must carry scope.written in its SaveError rather than
	// masquerade as a no-write refusal.
	game, err := scope.game()
	if err != nil {
		return nil, fmt.Errorf("join: %w", saveErrorAfterWrites(scope, "", err))
	}
	projected, err := projectCharacter(ctx, in.Member, record, game)
	if err != nil {
		return nil, fmt.Errorf("join: %w", saveErrorAfterWrites(scope, "", err))
	}

	// No faction named: a player is in the reserved `party` by the
	// composition's own rule (rpg-project#375, R4), and nothing about the
	// players' side is authorable — see MonsterPlacement.Faction.
	//
	// NO SPEED, SIGHT OR ATTACK IS HANDED OVER (rpg-project#538): the
	// composition asks the character's sheet for each at the moment it uses
	// one, through the sheet seam, so a weapon swapped or a level gained after
	// this Join is read at the next ask rather than frozen here.
	placed, err := place(scope, in.Member, KindPlayer, projected.Sheet.Name, in.Position,
		false, nil, "", nil,
		// A PLAYER IS NOT SPOKEN TO in this build: a line is an authored
		// option on a binding, and a joining character has no binding.
		socialPlacement{})
	if err != nil {
		return nil, fmt.Errorf("join: %w", saveErrorAfterWrites(scope, "", err))
	}
	// WHAT THE FIRST REST GAVE AND ITS SHEETS REFUSED is told once the
	// joiner stands on the board to be shown it ([restTold]).
	if err := told.tell(scope); err != nil {
		return nil, fmt.Errorf("join: %w", saveErrorAfterWrites(scope, "", err))
	}

	// Seated BEFORE the run that holds the member is saved (seats.go).
	if err := m.seatIn(ctx, scope, in.Member); err != nil {
		return nil, fmt.Errorf("join: %w", saveErrorAfterWrites(scope, "", err))
	}

	state := characterStateFrom(projected)
	if state.Statuses, err = sheetStatusRows(game, record.Statuses); err != nil {
		return nil, fmt.Errorf("join: %w", saveErrorAfterWrites(scope, "",
			fmt.Errorf("character %q: %w: %v", in.Member, ErrBadCharacter, err)))
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("join: %w", err)
	}

	return &JoinOutput{
		Member:     projectMember(placed.Member),
		Character:  state,
		Discovered: projectDiscoveries(placed.IntelDeltas),
		Outcome:    projectOutcome(placed.Outcome),
		Formed:     projectFormed(placed.Formed),
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// restOnFirstAdmission is the first-admission rule, ONE rule shared by Launch
// and Join (rpg-project#542, "Rest"): a character's first admission to a run
// is a normal long rest, resolved from the persisted record and saved before
// the board is touched. The caller decides "first" from the run's durable
// admission record (EverMembers), so an exit and rejoin never rests again.
//
// Saved before any projection or placement callback: placing a member can
// consult standing, form a fight and drive a monster action, each of which
// reads the character store, so saving here gives all of them the rested
// truth, and any later driven write is newer than this one rather than
// overwritten by it. A later failure leaves the valid between-runs rest
// durable and names it in the verb's SaveError.
//
// Returns the rested record and what its steps gave and its sheets refused,
// for the caller to tell once the rester stands on the board ([restTold]),
// ErrBadCharacter when the rest cannot be resolved (resolution's own reason
// kept as text), ErrInvalidSession for a holder not handed in, or the
// store's SaveError.
func (m *Manager) restOnFirstAdmission(
	ctx context.Context, scope *writeScope, record *character.Data,
) (*character.Data, restTold, error) {
	// EVERYONE THE REST CAN TOUCH IS HANDED IN (rpg-project#989): a rest ends
	// what another member's cast keeps up on the rester and breaks the
	// rester's own concentration, so the run's other members go down beside
	// them and every sheet the rest changed is saved.
	others, err := m.othersOf(ctx, scope, m.sheetsFor(scope), &pendingSheets{}, record.ID)
	if err != nil {
		return nil, restTold{}, err
	}
	game, err := scope.game()
	if err != nil {
		return nil, restTold{}, err
	}
	resolved, err := firstAdmissionRest(ctx, record, others, game, placesOf(scope.data))
	if err != nil {
		return nil, restTold{}, err
	}
	if err := m.sheetsFor(scope).save(ctx, resolved.Character); err != nil {
		return nil, restTold{}, err
	}
	for _, peer := range resolved.DirtyCharacters {
		if err := m.sheetsFor(scope).save(ctx, peer); err != nil {
			return nil, restTold{}, err
		}
	}
	// A place the rest changed is stored, and one whose ending emptied it closes its
	// area (rpg-project#1932).
	if err := scope.landPlacesClosing(resolved.DirtyPlaces, resolved.PlacesEnded); err != nil {
		return nil, restTold{}, err
	}
	return resolved.Character, restTold{given: resolved.Given, refused: resolved.Refused}, nil
}

// firstAdmissionRest resolves the first-admission long rest without saving
// it: Join saves at once ([Manager.restOnFirstAdmission]); Launch, which must
// refuse a whole board before it writes anything, saves every party member's
// later, still before the party is placed. others are every other holder the
// rest can touch; the output's DirtyCharacters are the peers it changed.
// places are the run's standing places ([placesOf]); the output's
// DirtyPlaces are those it changed, for the caller to land. It names
// nobody as not handed in: a joiner was never in this run, so nothing the
// joiner holds reaches or was given by a holder Join passes over, and
// Launch passes nobody over.
//
// Errors: [ErrInvalidSession] naming them for an ending that must reach a
// holder not handed in ([holderNotHandedIn]: a copy from outside the run);
// [ErrBadCharacter] for every other refusal of the rest.
func firstAdmissionRest(
	ctx context.Context, record *character.Data, others []resolution.Participant, game *status.Game,
	places []resolution.Place,
) (*resolution.LongRestOutput, error) {
	resolved, err := resolution.LongRest(ctx, &resolution.LongRestInput{Character: record, Others: others, Game: game,
		Places: places})
	if invalid := holderNotHandedIn(err); invalid != nil {
		return nil, fmt.Errorf("character %q: long rest: %w", record.ID, invalid)
	}
	if err != nil {
		return nil, fmt.Errorf("character %q: %w: long rest: %v", record.ID, ErrBadCharacter, err)
	}
	if resolved == nil || resolved.Character == nil {
		return nil, fmt.Errorf("character %q: %w: long rest returned no character data",
			record.ID, ErrBadCharacter)
	}
	return resolved, nil
}

// discoveryStanding batches a down-check over the WHOLE roster this scope's
// encounter now holds — who is down RIGHT NOW, for a caller that needs to
// act on it mid-verb: a reaction that felled the mover stops a walk
// (runWalk) or holds the remaining reaction windows (react.go) rather than
// continuing to ask a body that cannot answer.
//
// It used to also feed Discovery/Sighting's Seen.Standing (rpg-toolkit#1137)
// — asked once per verb rather than once per report — but that projection
// now reads standing out of the sight testimony itself (rpg-toolkit#1702),
// so callers whose only use was that projection ask this for nothing and
// have stopped calling it. What is left is the live behavioral question:
// this consult must never be reached from a projection that is supposed to
// answer "what was seen", only from code deciding what happens next.
//
// Fetched BEFORE the encounter commit, deliberately: a failure here must not
// persist the local encounter mutation. A first-admission Join may already have
// persisted its independently valid rest; its caller wraps this failure with
// the durable character identity rather than claiming nothing was written.
func discoveryStanding(scope *writeScope) (map[string]bool, error) {
	roster, err := scope.enc.Members()
	if err != nil {
		return nil, translate(err)
	}
	return standingSet(scope.standing, rosterIDs(roster))
}

// PlaceNPC places a caller-supplied world NPC into the session's encounter
// (rpg-toolkit#1404). See PlaceNPCInput's own doc for why this takes
// already-built content rather than resolving a ref, the one place its
// shape diverges from a launched monster's.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoRef (a nil NPC),
// ErrBadNPC (npc.Data with an empty or unrecognized MovementPolicy — see
// that sentinel's own doc for why this seam cannot trust npc.New's
// validation to have already run), ErrNoSession, ErrNoEncounter,
// ErrBadPosition if no room owns the cell, ErrClosed, or ErrSaveFailed with
// a populated report.
func (m *Manager) PlaceNPC(ctx context.Context, in *PlaceNPCInput) (*PlaceNPCOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("place npc: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("place npc: %w", ErrNoMemberID)
	}
	if in.NPC == nil {
		// ErrNoRef's own text is "empty ref" — accurate for a placement's empty
		// Ref string, misleading here where the whole NPC pointer is nil,
		// not a Ref field within it. Kept as the wrapped sentinel (Copilot,
		// PR #1414 review) so errors.Is(err, ErrNoRef) still matches; only
		// the message changes.
		return nil, fmt.Errorf("place npc: NPC is required: %w", ErrNoRef)
	}

	// PlaceNPC takes already-built content directly (PlaceNPCInput's own
	// doc) rather than resolving it through npc.New, so nothing upstream of
	// this seam guarantees MovementPolicy was validated — a caller who
	// builds npc.Data by hand can still reach here with an empty or
	// unrecognized value. Checked before openForWrite, with every other
	// input-shape rejection, rather than discovered mid-write (rpg-toolkit#1434).
	blocksMovement, err := in.NPC.MovementPolicy.BlocksMovement()
	if err != nil {
		return nil, fmt.Errorf("place npc: %w: %w", ErrBadNPC, err)
	}

	scope, err := m.openForChange(ctx, "place_npc", in.Session)
	if err != nil {
		return nil, fmt.Errorf("place npc: %w", err)
	}

	// THE CONTENT IS RECORDED BEFORE THE PLACEMENT — an exception
	// to "ordering against persistence is free only before the commit".
	// Arriving refreshes sight, and every sight refresh asks
	// who is standing; a member placed before its record exists is asked
	// about while the record still has nothing to say. A non-combatant
	// world NPC has no standing question to answer, but the ordering stays
	// identical to a launched monster's on purpose — one placement shape, not
	// two, for the same reason `place()` itself is shared rather than duplicated.
	scope.data.WorldNPCs = append(scope.data.WorldNPCs, PlacedWorldNPC{
		MemberID: in.Member,
		NPC:      *in.NPC,
	})
	scope.touched = true

	// A world NPC is stationary and non-acting by construction (design.md
	// N4): its recorded content is what the sheet seam answers speed,
	// actions and sight from, and it carries no mind. encounter enforces the
	// one real rule (no decider) itself; place() never sets one.
	// No faction: a world NPC is never a side (rpg-toolkit#1404), and the
	// composition puts a member of this kind in no faction at all.
	placed, err := place(scope, in.Member, KindWorld, in.NPC.DisplayName, in.Position,
		blocksMovement, nil, "", nil,
		// A world NPC carries no authored option.
		socialPlacement{})
	if err != nil {
		return nil, fmt.Errorf("place npc: %w", err)
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("place npc: %w", err)
	}

	return &PlaceNPCOutput{
		Member:     projectMember(placed.Member),
		Discovered: projectDiscoveries(placed.IntelDeltas),
		Outcome:    projectOutcome(placed.Outcome),
		Formed:     projectFormed(placed.Formed),
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// place puts a member into the encounter.
//
// ONE placement path, shared by every entry verb. Join, Launch and PlaceNPC differ in
// where a sheet comes from and in nothing else — the same validation, the same
// adjacency rules, the same perception refresh, the same story beat. Two copies
// of this would be free to drift, and the drift would be invisible until a rule
// added to one silently failed to apply to the other.
//
// The composition already settled this argument in the anchoring wave, where
// Setup and Load were made to share one validator so that a single mutation
// kills the pins on both. Same reasoning, one layer up.
func place(
	scope *writeScope, id string, kind MemberKind, name string, at spatial.Position, blocksMovement bool,
	holds []string, faction string, arrives encounter.Trigger, social socialPlacement,
) (*encounter.JoinOutput, error) {
	// This used to resolve the cell to a room first, because the composition's
	// verbs were room-local by law and somebody had to say which chamber owned
	// an absolute cell. That law is gone (rpg-toolkit#1059 and the world-model
	// wave): the composition speaks one map, so the cell goes straight in and
	// the chamber that owns it is nobody's business at this seam.
	//
	// The refusal moved with it. Join validates the cell itself — owned by no
	// region, off the grid, not an integral cell — and translate() turns that
	// into ErrBadPosition, so a caller matches on the same sentinel as before
	// and the composition's account still crosses as TEXT rather than as a
	// chain a host could match on (the S2 leak, rpg-toolkit#1058).
	//
	// The same ordering applies to participation kind: Join can assess the
	// newcomer during its own sight/contact refresh, so the shared kind snapshot
	// must learn the authoritative declared kind first. The sheet seam reads
	// the same snapshot, so this one line is also what lets the newcomer's own
	// sight refresh find its sheet: each verb records the sheet (the host's
	// character store, a placement's stat block, PlaceNPC's content) before placing.
	in, err := joinInputFor(scope, id, kind, name, at, blocksMovement, holds, faction, arrives, social)
	if err != nil {
		return nil, err
	}
	placed, err := scope.enc.Join(&in)
	if err != nil {
		return nil, translate(err)
	}
	return placed, nil
}

// joinInputFor is the one placement input every entry verb builds — Join
// and PlaceNPC one member at a time through [place], Launch a whole board at
// once through the encounter's Board. It registers the member's
// authoritative kind on the verb's shared snapshot first, so the newcomer's
// own sight refresh finds its sheet.
func joinInputFor(
	scope *writeScope, id string, kind MemberKind, name string, at spatial.Position, blocksMovement bool,
	holds []string, faction string, arrives encounter.Trigger, social socialPlacement,
) (encounter.JoinInput, error) {
	if scope.standing.kinds == nil {
		return encounter.JoinInput{}, fmt.Errorf("placing member %q without participation kinds: %w", id, ErrInvalidWorld)
	}
	scope.standing.kinds[id] = encounter.MemberKind(kind)

	return encounter.JoinInput{
		// Resolved by prepareExploration; a missing entry is private.
		PrivateDiscoveries: !scope.explorationSharing[id],
		Member:             encounter.MemberID(id),
		Kind:               encounter.MemberKind(kind),
		Name:               name,
		Cell:               at,
		BlocksMovement:     blocksMovement,
		// The author's placed records, converted at the boundary and nowhere
		// else — a []string in, the composition's own IntelID out (S2: no
		// inner type crosses this seam's exported surface).
		Holds: intelIDs(holds),
		// The author's side, forwarded as the word it was written
		// (rpg-project#375): a FactionID is a string at the composition's
		// seam too, so nothing converts and nothing defaults — an empty
		// faction reaches Join empty, and Join alone decides what that
		// means for this kind of member.
		Faction: faction,
		// The author's predicate in the composition's own Trigger, converted
		// carried straight off the compiled placement (Launch); nil stays nil.
		Arrives: arrives,
		// The lines a character can say to this creature (rpg-project#569),
		// already in the composition's Option: carried off the compiled
		// placement by Launch. Nil stays nil.
		Options: social.Options,
		// The compiler's canonical policy crosses unchanged. An absent list
		// stays absent; session invents no ordinary actor behavior.
		Behaviors: social.Behaviors,
		// And what loads its die, with the word's meaning already filled in
		// from the rulebook. A faction's MIX crosses intact: the composition
		// deals one word from it at this very door, through the world's dice
		// with the faction as the die's entity, and writes the beat that says
		// which goblin came out the coward.
		Temper: social.Temper,
	}, nil
}

// memberActionsOf projects every executable definition directly into the
// composition's opaque action view, for a monster's stat block and for a
// character's compiled attacks alike, in AUTHOR ORDER — which is what a
// driver reads, so a stat block listing Multiattack first is a monster that
// reaches for its Multiattack first.
func memberActionsOf(definitions []combatActions.Definition) []encounter.ActionView {
	views := make([]encounter.ActionView, 0, len(definitions))
	for _, definition := range definitions {
		switch {
		case definition.Attack != nil:
			views = append(views, encounter.ActionView{
				Ref: definition.Ref, Name: definition.Name,
				RangeFeet: definition.Attack.Delivery.MaxRangeFeet(),
				Kind:      deliveryKind(definition.Attack.Delivery),
			})
		case definition.Sequence != nil:
			view, projectable := sequenceActionView(definition, definitions)
			if projectable {
				views = append(views, view)
			}
		}
	}
	return views
}

// sequenceActionView projects a multiattack the way the composition asks a
// single swing to be projected: one maximum range, one kind.
//
// # The range is the SMALLEST step's, not the largest
//
// RangeFeet is what [encounter.SeenMember.InReach] answers with, and a driver
// that took a Multiattack because ONE of its steps could reach would send the
// other step out of range — where the strike machine refuses, and a refusal
// from a Striker aborts the caller's whole verb. Every step has to land, so
// the binding distance is the shortest one.
//
// # The kind is melee only when every step is
//
// Kind is the rulebook's own word and the composition never branches on it,
// so what matters is that it does not lie. A script mixing a bite and a
// thrown spear is not a melee action, and calling it one would be this seam
// picking a word off the first step and hoping.
//
// A sequence whose steps this monster does not carry is left OUT, which is the
// projection saying what resolution would say: it is not executable. That
// cannot happen for content in this repository — a registry-wide test in the
// rulebook resolves every authored sequence — so this is the door refusing
// data from somewhere else rather than a case with a use.
func sequenceActionView(
	definition combatActions.Definition, repertoire []combatActions.Definition,
) (encounter.ActionView, bool) {
	components, err := combatActions.ResolveSequence(definition, repertoire)
	if err != nil {
		return encounter.ActionView{}, false
	}

	rangeFeet := 0
	melee := true
	for index, component := range components {
		if component.Definition.Attack == nil {
			return encounter.ActionView{}, false
		}
		delivery := component.Definition.Attack.Delivery
		if index == 0 || delivery.MaxRangeFeet() < rangeFeet {
			rangeFeet = delivery.MaxRangeFeet()
		}
		if !delivery.IsMelee() {
			melee = false
		}
	}

	kind := "ranged"
	if melee {
		kind = "melee"
	}

	return encounter.ActionView{
		Ref: definition.Ref, Name: definition.Name, RangeFeet: rangeFeet, Kind: kind,
	}, true
}

func deliveryKind(delivery combatActions.AttackDelivery) string {
	if delivery.IsMelee() {
		return "melee"
	}
	return "ranged"
}

// Exit removes a member from the session's encounter, returning what they knew
// on the way out.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrBadTableMove (no
// time: the host's clock stamps a guard's cup), ErrNoSession,
// ErrNoEncounter, ErrNoMember, ErrClosed, or ErrSaveFailed with a populated
// report.
func (m *Manager) Exit(ctx context.Context, in *ExitInput) (*ExitOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("exit: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("exit: %w", ErrNoMemberID)
	}
	// THE TIME IS ASKED FIRST, as a leave's is, whether or not the member sits at
	// a table: an exit puts a guard's roll under his cup when the one leaving was
	// on the go, and the host's own clock stamps it.
	if in.At.IsZero() {
		return nil, fmt.Errorf("exit: %w", tableRefusal(ErrBadTableMove, wordsNoTimeForTheMove))
	}

	scope, err := m.openForChange(ctx, "exit", in.Session)
	if err != nil {
		return nil, fmt.Errorf("exit: %w", err)
	}

	// A departing PLAYER gives up its seat after the run is saved; the seat
	// changes under both guards, and clearSeats takes the character's under
	// the session's this verb already holds.
	player := scope.standing.kinds[in.Member] == encounter.KindPlayer

	// THE LEAVER TAKES WHAT WAS HELD ON THEM WITH THEM (depart.go): every
	// effect another's concentration held on them comes off, and every hold
	// they were concentrating on ends. TWO PHASES, Rest's shape: resolved in
	// memory, the exit told with every removal (the encounter validates before
	// its first write), and only then the changed sheets saved.
	departed, err := m.depart(ctx, scope, []string{in.Member})
	if err != nil {
		return nil, fmt.Errorf("exit: %w", err)
	}

	if err := m.leaveTables(ctx, scope, []string{in.Member}, departed.changed, true, in.At); err != nil {
		return nil, fmt.Errorf("exit: %w", err)
	}

	if err := departed.tell(scope); err != nil {
		return nil, fmt.Errorf("exit: %w", translate(err))
	}
	left, err := scope.enc.Exit(&encounter.ExitInput{
		Member: encounter.MemberID(in.Member), Ended: departed.all(departed.members()),
	})
	if err != nil {
		return nil, fmt.Errorf("exit: %w", translate(err))
	}
	if err := departed.save(ctx, m.sheetsFor(scope)); err != nil {
		return nil, fmt.Errorf("exit: %w", err)
	}
	if player {
		if err := m.exitCombatOfLeavers(ctx, scope, []string{in.Member}); err != nil {
			return nil, fmt.Errorf("exit: %w", err)
		}
	}
	if err := departed.closePlaces(scope); err != nil {
		return nil, fmt.Errorf("exit: %w", err)
	}

	roster, err := scope.enc.Members()
	if err != nil {
		return nil, fmt.Errorf("exit: %w", translate(err))
	}

	// Fenced, the leaver's seat is cleared inside the commit's one save
	// (rpg-toolkit#2332); plain, after it, below.
	if player && scope.fence.held {
		scope.seatClears = append(scope.seatClears, in.Member)
	}
	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("exit: %w", err)
	}
	if player && !scope.fence.held {
		if err := m.clearSeats(ctx, scope, []string{in.Member}); err != nil {
			return nil, fmt.Errorf("exit: %w", err)
		}
		report.Written = mergeReportIdentities(report.Written, scope.written)
	}

	return &ExitOutput{
		Outcome: projectMemberOutcome(left.Outcome),
		// NO STANCES ON WHAT A DEPARTING MEMBER CARRIES OUT. The member has
		// just left, so the composition answers known=false for every pair
		// they were in and every stance would be empty anyway — passing nil
		// says that on purpose rather than asking a question whose answer is
		// already settled. What they carry is memory, and a stance is about a
		// relationship they no longer have.
		Carry:      projectSightings(left.Carry, rosterNames(roster), rosterKinds(roster), nil),
		Discovered: projectDiscoveries(left.IntelDeltas),
		Closed:     projectOutcome(left.Closed),
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// End closes the session's encounter through a declared external ending.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoSession, ErrNoEncounter,
// ErrNoEnding if the key names no declared external ending, ErrClosed if the
// encounter has already ended, or ErrSaveFailed with a populated report.
func (m *Manager) End(ctx context.Context, in *EndInput) (*EndOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("end: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()

	scope, err := m.openForChangeBy(ctx, "end", in.Session, anyWaitingRoll)
	if err != nil {
		return nil, fmt.Errorf("end: %w", err)
	}

	// EVERY PLAYER LEAVES WITH THE RUN (depart.go), and what came off each
	// member is told on the ended beat under that member.
	roster, err := scope.enc.Members()
	if err != nil {
		return nil, fmt.Errorf("end: %w", translate(err))
	}
	var players []string
	for _, member := range roster {
		if member.Kind == encounter.KindPlayer {
			players = append(players, string(member.ID))
		}
	}
	departed, err := m.depart(ctx, scope, players)
	if err != nil {
		return nil, fmt.Errorf("end: %w", err)
	}
	var endedBy map[encounter.MemberID][]encounter.ActivationResult
	for _, member := range departed.members() {
		if endedBy == nil {
			endedBy = map[encounter.MemberID][]encounter.ActivationResult{}
		}
		endedBy[encounter.MemberID(member)] = departed.removedFrom[member]
	}

	if err := m.leaveTables(ctx, scope, players, departed.changed, true, time.Time{}); err != nil {
		return nil, fmt.Errorf("end: %w", err)
	}

	if err := departed.tell(scope); err != nil {
		return nil, fmt.Errorf("end: %w", translate(err))
	}
	// The ending is accepted (or refused, writing nothing) before any
	// departed sheet is saved.
	ended, err := scope.enc.End(&encounter.EndInput{Ending: in.Ending, Ended: endedBy})
	if err != nil {
		return nil, fmt.Errorf("end: %w", translate(err))
	}
	if err := departed.save(ctx, m.sheetsFor(scope)); err != nil {
		return nil, fmt.Errorf("end: %w", err)
	}
	if err := m.exitCombatOfLeavers(ctx, scope, players); err != nil {
		return nil, fmt.Errorf("end: %w", err)
	}
	scope.departedAtClose = true

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("end: %w", err)
	}

	outcome := projectOutcome(&ended.Outcome)
	return &EndOutput{Outcome: *outcome, Saved: report, Delivery: delivery}, nil
}

// openForWrite loads a session's encounter and also returns the encounter's ID,
// which a write verb needs in order to save it back.
//
// A read verb has no use for the ID, so it uses open instead. Splitting them
// keeps a read from carrying a value it cannot act on, and keeps the "which ID
// do I save under" question answered in exactly one place.
//
// IT DOES NOT FREEZE, and that is the whole point of its twin. [Manager.React]
// must reach a session with an open window — it is the only thing that can
// close one — so the freeze lives in [Manager.openForChange] instead, and
// every other write verb picks it up by picking that opener. Forgetting the
// freeze therefore requires choosing the one React uses rather than merely
// omitting a line (rpg-project#316 rung 3, restoring the #964 slice-2 split).
func (m *Manager) openForWrite(ctx context.Context, sessionID string, extraMembers ...string) (*writeScope, error) {
	if sessionID == "" {
		return nil, ErrNoSessionID
	}
	data, err := m.loadSessionData(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return m.openScope(ctx, data, nil, extraMembers...)
}

// openScope builds a write scope over a session record: the stored world
// when world is nil, or the world the caller built when it is not (Launch's
// fresh board, which no repository holds yet).
func (m *Manager) openScope(
	ctx context.Context, data *SessionData, world *encounter.EncounterData, extraMembers ...string,
) (*writeScope, error) {
	sessionID := data.ID

	// REJECT, NEVER CRASH. A stored ledger LoadLedger refuses is a blob no
	// version of this module wrote, so the honest answer is that the session
	// record is unreadable — not to repair it into something plausible and
	// then resume a turn against questions that were never asked.
	ledger, err := interrupt.LoadLedger(data.Windows)
	if err != nil {
		return nil, fmt.Errorf("session %q: %w: %v", sessionID, ErrInvalidSession, err)
	}

	// THE VERB'S DRIVER, RESOLVED ONCE, BEFORE ANYTHING CAN ASK FOR IT. It
	// goes on the scope below, and every capability this verb builds reads it
	// from there — including the compelled wrapper, whose `next` must be the
	// same driver the rest of the verb is using. Resolved before the load
	// rather than during it because a host that cannot name this session's
	// driver has a wiring fault, and discovering that halfway through
	// reconstituting a world would report it as a broken world.
	driver, err := m.resolveTurnDriver(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// scope is allocated here, with its Session/Encounter/Data half filled,
	// BEFORE the load that needs to hand a Striker to the very *Encounter
	// this scope will go on to hold — the chicken-and-egg [strikerSeam]
	// exists to solve (rpg-project#254). strikerSeam reads scope.enc only
	// from inside Strike, which nothing can call until this function has
	// already returned it, so backfilling enc/baseline/standing below, after
	// the load, is safe: by the time a driven turn ever reaches Strike,
	// every field it reads is set.
	scope := &writeScope{
		session:   sessionID,
		encounter: data.Encounter,
		data:      data,
		ledger:    ledger,
		driver:    driver,
	}
	// THE RESIDENT COPY (residency.go): taken out of the residency on every
	// fenced open, Launch's included, so a copy in use is in no map; used
	// only for a stored world whose version still matches it, and dropped
	// otherwise. A copy that cannot be rebound is dropped and the world
	// loads.
	if m.residentOn() {
		if world != nil {
			m.residency.Take(sessionID)
		} else if m.residentScope(ctx, data, scope) {
			return m.openedScope(ctx, scope, extraMembers...)
		}
	}

	switch {
	case world != nil:
		// Launch's fresh board. Fenced, no checkpoint exists yet, so its
		// first save lands only on a store that holds none (a racing Launch
		// fails closed); plain, the fence stays unheld.
		// The store holds no record either, so an appending save sends the
		// whole of it: since seq 1. Nor does it hold a piece, so the marks
		// stay nil and a pieces save sends every piece.
		scope.fence = checkpointFence{held: m.fenced != nil, recordNext: 1}
	case m.fenced != nil:
		if world, scope.fence, err = m.fetchFencedWorld(ctx, data.Encounter); err != nil {
			return nil, err
		}
	default:
		if world, err = m.fetchWorld(ctx, data.Encounter); err != nil {
			return nil, err
		}
	}
	// Every capability bound to this scope ([Manager.writeCapabilities]): the
	// seams, the compelled driver over the driver resolved above, and THE
	// SESSION'S SHARED DICE, because this verb can advance a clock and a clock
	// that advances gives creatures time (rpg-project#465). Every write verb
	// loads through here, so there is one answer to "can a table be rolled on
	// this world" and it is yes for every write and no for every read.
	enc, baseline, standing, err := m.loadGivenWorld(ctx, data, world, scope, nil)
	if err != nil {
		return nil, err
	}
	scope.enc = enc
	scope.baseline = baseline
	scope.standing = standing
	return m.openedScope(ctx, scope, extraMembers...)
}

// openedScope finishes a scope whose world is bound, loaded or kept: what
// the world's status was at the open, and the exploration the verb prepares.
func (m *Manager) openedScope(ctx context.Context, scope *writeScope, extraMembers ...string) (*writeScope, error) {
	status, err := scope.enc.Status()
	if err != nil {
		return nil, translate(err)
	}
	scope.openAtLoad = status.Open
	if err := m.prepareExploration(ctx, scope, extraMembers...); err != nil {
		return nil, err
	}
	return scope, nil
}

// openForChange is openForWrite plus the freeze: a verb that would change the
// world is refused while an interrupt window is open.
//
// THE SPLIT IS STRUCTURAL ON PURPOSE. [Manager.React] must reach a frozen
// session — it is the only thing that can unfreeze one — so the check cannot
// live inside openForWrite. Putting it in a differently named opener means a
// new verb picks its policy by picking its opener, and the failure mode
// becomes "chose the wrong one", which a reviewer can see, rather than
// "omitted a line", which nobody can.
//
// READS ARE EXEMPT and use m.open / m.loadWorld. Looking at a fight nobody may
// change is exactly what a player waiting on somebody else's answer does, and
// refusing it would blank the screen of every member at the table for the one
// who has to decide.
//
// THE VERB IS ONE ACT (rpg-project#627, design R3). verb names it in
// snake_case, and every beat the verb appends — its consequences, the
// creatures it gives time to, the settlements commit runs — carries the
// act's id, `<verb>:<first seq>`, until commit closes it.
func (m *Manager) openForChange(
	ctx context.Context, verb string, sessionID string, extraMembers ...string,
) (*writeScope, error) {
	scope, err := m.openForWrite(ctx, sessionID, extraMembers...)
	if err != nil {
		return nil, err
	}
	if err := scope.frozen(); err != nil {
		return nil, err
	}
	if err := scope.openAct(verb, ""); err != nil {
		return nil, err
	}
	return scope, nil
}

// anyWaitingRoll is the actor [Manager.openForChangeBy] is handed by a verb
// that acts on the whole table rather than one member — a rest, which
// passes everyone's time, and End and Dissolve, which close the run or a
// member's part in it under a question nobody could then answer — so it
// waits on every waiting roll, not on one member's.
const anyWaitingRoll = ""

// openForChangeBy is [Manager.openForChange] for a verb one member acts in,
// refused while THAT MEMBER'S OWN ROLL WAITS (rpg-project#924, #989).
//
// A waiting check in free roam does not freeze the table
// ([writeScope.frozen], [freezesTable]), so its member is held here instead:
// refused [ErrWindowOpen], naming their waiting window, for every verb that
// opens through this door. A second checked line, an Unlock, a swing or a
// cast could each pose a second question to a member already being asked one,
// and an action taken between the roll and its verdict is an action taken
// inside somebody's decision. Their walk ([Manager.Move]) and exit
// ([Manager.Exit]) open through [Manager.openForChange] and are not refused,
// and the answer ([Manager.React]) is outside the freeze. A verb that moves
// the table's time (a rest) passes [anyWaitingRoll] and waits on every waiting
// roll, as do End and Dissolve. A window that does freeze the table has
// already refused everyone by the time this asks.
func (m *Manager) openForChangeBy(ctx context.Context, verb, sessionID, actor string) (*writeScope, error) {
	scope, err := m.openForChange(ctx, verb, sessionID)
	if err != nil {
		return nil, err
	}
	if err := scope.rollWaitsOn(actor); err != nil {
		return nil, err
	}
	return scope, nil
}

// rollWaitsOn reports the open windows asking actor — every open window for
// [anyWaitingRoll] — as a [WindowOpenError], or nil when none is. Called
// after [writeScope.frozen] passed, so every window it can find is a waiting
// free-roam check, held by its member alone.
func (s *writeScope) rollWaitsOn(actor string) error {
	open, err := s.ledger.Open()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSession, err)
	}
	detail := &WindowOpenError{}
	for _, w := range open {
		if actor != anyWaitingRoll && string(w.Audience) != actor {
			continue
		}
		detail.Windows = append(detail.Windows, windowIDString(w.ID))
		detail.Audiences = append(detail.Audiences, string(w.Audience))
	}
	if len(detail.Windows) == 0 {
		return nil
	}
	return detail
}

// openAct opens this verb's act on the scope's encounter: verb minted when
// act is empty, act (`<verb>:<id>`) reopened otherwise. A scope holds at
// most one act of its own, which commit closes.
func (s *writeScope) openAct(verb, act string) error {
	if s.act != "" {
		return fmt.Errorf("%w: act %q is already open on this verb", ErrInvalidSession, s.act)
	}
	out, err := s.enc.OpenAct(&encounter.OpenActInput{Verb: verb, Act: act})
	if err != nil {
		return translate(err)
	}
	s.act = out.Act
	return nil
}

// frozen reports every open window that freezes the table as a
// [WindowOpenError], or nil while the world is running. A waiting check asked
// of a member on the world clock does not count ([freezesTable]).
//
// EVERY window rather than the oldest one, which is where this differs from
// the value it replaces. One step can ask several players at once (ruling R3)
// and the freeze lifts only when the LAST of them answers, so naming one would
// tell a refused caller the fight is one answer away when it is three.
func (s *writeScope) frozen() error {
	open, err := s.ledger.Open()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSession, err)
	}
	// A WAITING CHECK IN FREE ROAM HOLDS ONLY THE MEMBER IT ASKS
	// (rpg-project#989): it is not counted here, and its member is held by
	// [Manager.openForChangeBy] and the panel instead.
	open = tableFreezers(s.enc, open)
	if len(open) == 0 {
		return nil
	}
	detail := &WindowOpenError{
		Windows:   make([]string, 0, len(open)),
		Audiences: make([]string, 0, len(open)),
	}
	for _, w := range open {
		detail.Windows = append(detail.Windows, windowIDString(w.ID))
		detail.Audiences = append(detail.Audiences, string(w.Audience))
	}
	return detail
}

// writeScope is everything a write verb needs to act, save, and fan out: the
// live encounter, the session record, the IDs to save and address them under,
// and the sequence boundary separating what was already recorded from what this
// verb records.
type writeScope struct {
	// statusRoundStarts links active landings whose timers have yet to arm.
	statusRoundStarts *pendingStatusRoundStarts

	// heldTakes are the offers a check took, kept until the verb tells them
	// ahead of the beat the check lands ([writeScope.holdTakes]).
	heldTakes []statusTelling
	// heldGiven are the statuses a held status's step gave on a check's
	// roll ([resolution.CheckOutput.Given]), kept and told with heldTakes.
	heldGiven []resolution.ImposedEffect
	// heldRefused are the bystanders' steps a check could not hear
	// ([resolution.CheckOutput.Refused]: a status reading how far off the
	// checker is, cast with no world), kept and told after heldGiven.
	heldRefused []resolution.RefusedStep
	// explorationSharing is each staged member's resolved discovery audience,
	// written once by prepareExploration from the host's character
	// configuration and read by joinInputFor. A missing entry is private.
	explorationSharing map[string]bool
	// The already-paid remainder is frozen only if a direct walk poses.
	walkContinuation []spatial.Position

	session   string
	encounter string
	data      *SessionData

	// reopenedBy is the window whose answer reopened this verb's act, empty
	// for an act the verb minted; occurrences counts the deepening givings
	// this verb asked, by their per-giver id. Both name a giving's
	// occurrence ([writeScope.givingApplicationID]).
	reopenedBy  string
	occurrences map[string]int

	enc      *encounter.Encounter
	baseline uint64

	// committed is the commit cursor: the first record seq the verb's last
	// landed commit did not hold, or 0 before any commit landed. A verb that
	// commits more than once (a continued walk's pace commits,
	// rpg-project#879 R7) settles, saves and delivers each commit's delta
	// from here, never again from the baseline; see [writeScope.deltaFrom].
	// The baseline keeps its meaning, the act's start.
	committed uint64

	// savedThrough is the newest record id the verb's landed commits hold,
	// "" before one lands: where a continuation that failed after a commit
	// tells its host the store stops ([ContinuationReport.SavedThrough]).
	savedThrough string

	// fence is the checkpoint version this verb loaded when the host's
	// repository is fenced, and persist saves against it (checkpoint.go).
	// The baseline above is NOT the fence: a beatless verb does not advance
	// it. Unheld when the repository is plain. The fence also carries what
	// record the store holds (recordNext), which is NOT the baseline either:
	// the baseline is this act's delta boundary and stays put.
	fence checkpointFence

	// seatClears is the players whose seats a fenced verb clears in its
	// commit, beside a closed run's (Exit's leaver). Empty on the plain path,
	// which clears after the save.
	seatClears []string

	// act is the id of the act this verb opened on enc ([writeScope.openAct]),
	// or "" for a scope that opened none: `<verb>:<id>`. commit closes it.
	act string

	// ledger is the session's open interrupt windows, loaded beside data
	// because it IS part of the session record (SessionData.Windows) and a
	// verb that poses or answers one has to read and write it in the same
	// breath as the aggregate it travels in.
	//
	// Never nil: LoadLedger on a zero LedgerData is an empty ledger, which
	// is what "nothing is open" has always meant.
	ledger *interrupt.Ledger

	// standing is who-is-down, answered from the sheets this call holds.
	//
	// Kept on the scope because it is needed twice after the load: to rebuild
	// the world a resolution handed back (adopt), and to refuse a verb whose
	// actor has fallen (refuseIfDown). Rebuilding it at each use would compile
	// and would quietly allow two capabilities reading different sheets within
	// one verb.
	standing standingSeam

	// sheetsWritten is every character this verb saved, by member ID — the
	// members [Manager.recheckChangedConditions] treats as touched. Recorded
	// by [writeScope.noteCharacterWritten] beside the report's own entry, so
	// the report's text is never read back as an event.
	sheetsWritten map[encounter.MemberID]bool

	// npcSheetsReplaced is every monster whose sheet this verb replaced —
	// recorded by [writeScope.replaceMonsterSheet], and only for the
	// monsters this verb wrote, so a verb that touches no monster keys none.
	// See [Manager.recheckChangedConditions] and, for what changed on it for
	// the creature's own machine, [Manager.landStatusChanges]
	// (rpg-project#1656).
	npcSheetsReplaced map[encounter.MemberID]bool

	// statusSeen is, per monster, the holdings (what the status word reads,
	// copy by copy: [statusCopies]) the creature has been told of in this
	// verb: one pass per verb, across commits ([writeScope.noteStatusSeen]).
	statusSeen map[encounter.MemberID]map[string]heldCopy

	// driver is THIS VERB's turn driver, resolved once by
	// [Manager.resolveTurnDriver] before the world was loaded and read by
	// every capability on this call that has to consult a brain — the
	// compelled wrapper's `next` included.
	//
	// It rides the scope for standing's reason and one more. Rebuilding it at
	// each use would compile, and would let a host's per-session source be
	// asked several times within one verb: with a source that builds on first
	// sight that is merely wasteful, but with one that could ever answer
	// differently it is two capabilities in one call driving turns with two
	// different brains. Resolved once, carried, and the answer is the verb's.
	driver encounter.Driver

	// touched marks the session record as changed by this verb — a spawned
	// sheet, today — so a verb that changed only the world writes only the
	// world. Writes stay proportional to what actually changed.
	touched bool

	// checks is the sheets this verb staged for check resolution, keyed by
	// member — [stageCheck] writes it, [checkSeam] reads it at consult time.
	// Nil for the many verbs that roll no checks.
	checks map[string]*stagedCheck

	// walker is the walking member's OWN readied sheet, put here by
	// [Manager.Move] before the walk and kept current by [Manager.saveDirty]
	// for as long as the walk runs.
	//
	// IT EXISTS BECAUSE A WALK CAN NOW HURT ITS WALKER. Every step is offered
	// to the rules ([moverSeam]), a reaction can strike the mover, and the
	// sheet that strike lands on must be the one this verb already charged for
	// the walk — otherwise the walk's movement spend and the reaction's damage
	// are two edits to two copies of one character, and whichever is written
	// second silently erases the other.
	//
	// Nil for every verb but Move, and nil for a free-roam walk, which spends
	// nothing and so has no earlier edit to preserve.
	walker *character.Data

	// walkerDirtied reports that an interaction during this verb changed
	// [writeScope.walker] and saveDirty wrote it. Move reads it to know that
	// the walker's sheet is already durable in a NEWER state than the one it
	// holds, and that saving its own copy afterwards would undo a blow.
	walkerDirtied bool

	// written names what this verb made durable BEFORE reaching persist —
	// character sheets, today, which are the only aggregate a verb writes on
	// its own (see [Manager.saveDirty]).
	//
	// It rides the scope for the same reason touched does: it is a fact the
	// verb discovered on the way to the commit, and persist is the one place
	// that turns facts into a report. Threading it through commit as a
	// parameter would put a nil at every other call site — none of which
	// writes a sheet — which reads as ceremony rather than as a decision.
	//
	// A verb that writes nothing early leaves this empty and its report is
	// unchanged — the entries are added by whoever wrote, never by persist on
	// their behalf.
	written []string

	// faults are the non-fatal faults this verb's commits absorbed
	// ([SaveReport.Faults]), in the order met.
	faults []string

	// heldCharacters are the character guards this verb holds beside its
	// session's (Launch's party, a seat a closing commit clears), so a guard
	// is never asked for twice within one verb. See
	// [Manager.acquireCharactersFor].
	heldCharacters map[string]func()

	// openAtLoad reports that the run was still open when this verb loaded
	// it, so commit can tell a run this verb closed — whose seats it clears —
	// from one that was already closed.
	openAtLoad bool

	// departedAtClose reports that every player of the run has been put
	// through [Manager.depart] already (End does it before the ending), so the
	// commit does not do it again.
	departedAtClose bool

	// worldActor is the member acting on the world clock in this verb, whose
	// sheet was lent one round's economy to price and pay with
	// ([readyForClock]). [Manager.saveDirty] takes the round back before the
	// sheet is written ([returnWorldRound]). Empty on the turn clock and for
	// every verb that declares nothing.
	worldActor string
}

// noteCharacterWritten records that this verb made a character's sheet
// durable: once in the report ([writeScope.written]), and once as a touched
// member ([writeScope.sheetsWritten]).
//
// A second save of the SAME sheet — a killing swing's own saveDirty, then the
// sheet readied and saved again for something later in the same verb — writes
// the newer state but must not duplicate the NAME in the report: a caller
// reading Written to know what landed should see one entry per aggregate, not
// a count of how many times it was touched (Copilot's own finding on PR
// #1222).
func (s *writeScope) noteCharacterWritten(id string) {
	s.noteSheetTouched(id)
	s.noteWritten("character:" + id)
}

// noteSheetTouched records a member whose sheet this verb changed, without
// naming it on the report: a fenced verb's sheet is named when its fenced
// save lands (checkpoint.go).
func (s *writeScope) noteSheetTouched(id string) {
	if s.sheetsWritten == nil {
		s.sheetsWritten = make(map[encounter.MemberID]bool)
	}
	s.sheetsWritten[encounter.MemberID(id)] = true
	// The sheet changed: what the verb read of it is about a sheet that no
	// longer exists (sheetFactsMemo).
	s.standing.facts.forget(id)
}

// noteWritten records one aggregate this verb made durable before persist,
// once however many times it was written.
func (s *writeScope) noteWritten(aggregate string) {
	for _, written := range s.written {
		if written == aggregate {
			return
		}
	}
	s.written = append(s.written, aggregate)
}

// replaceMonsterSheet puts a monster's changed sheet into the session record
// and marks the record touched. The first time a verb replaces a given
// monster's sheet, the conditions it held until then are fingerprinted, so
// commit can tell whether this verb changed them.
//
// Errors: [ErrInvalidSession] for a sheet the record does not hold, naming
// the monster. Only a monster the run holds can have been resolved, so a
// changed sheet for any other is a broken run, refused rather than dropped:
// a write nobody saves would be a change nobody sees. Nothing is replaced.
func (s *writeScope) replaceMonsterSheet(dirty *monster.Data) error {
	for i := range s.data.NPCs {
		if s.data.NPCs[i].ID != dirty.ID {
			continue
		}
		id := encounter.MemberID(dirty.ID)
		if !s.npcSheetsReplaced[id] {
			if s.npcSheetsReplaced == nil {
				s.npcSheetsReplaced = make(map[encounter.MemberID]bool)
			}
			s.npcSheetsReplaced[id] = true
			s.seeStatusesBefore(id, &s.data.NPCs[i])
		}
		s.data.NPCs[i] = *dirty
		// The sheet changed: the verb's kept participation answer for it is
		// about a sheet that no longer exists (participationMemo).
		s.standing.memo.forget(dirty.ID)
		s.standing.facts.forget(dirty.ID)
		s.touched = true
		return nil
	}
	return fmt.Errorf("changed sheet for monster %q, which the session record does not hold: %w",
		dirty.ID, ErrInvalidSession)
}

// adopt makes the encounter a verb lent to a resolution the scope's world
// again, once the resolution returns.
//
// IT LOADS NOTHING (rpg-project#753, T12). A verb lends resolution the
// encounter it holds ([resolution.Input.Live]) and resolution reads it without
// writing to it, so the instance the verb lent is already the world the
// interaction ran in. This used to load a third encounter from the data a
// resolution handed back, itself loaded from the data the verb handed in: an
// Attack on the 10k keep built the whole field three times.
//
// THE ROSTER IS RE-READ. PLACED AND WAITING (reserve.go, worldMembers): the
// outcome recorded on this encounter a moment later may be the blow that
// fells the member the reserve waits on, and the arrivals happen INSIDE that
// record — the newcomers are assessed and sighted before this verb returns.
// Seams seeded from the placed roster alone refused the first zombie by name
// (Kirk's walk 4, 2026-09-05: "participation member reinforcement-1 has no
// roster kind"), and the character's readied sheet was already written, so the
// fighter's action was spent on a blow nobody was told. So the kinds are
// replaced from the encounter as it stands now, before anything is recorded on
// it, exactly as they were replaced from the world a resolution returned.
//
// READ OFF THE INSTANCE, NOT A SNAPSHOT. The placed kinds come from the
// encounter's own roster read ([encounter.Encounter.Members]); a WorldView
// snapshot here walked every member and serialised the field on the 10k keep
// for one map of kinds. The encounter offers no read of the waiting reserve
// short of a snapshot, so the waiting kinds are kept from the scope's map,
// which was seeded from placed AND waiting at the load and gains every member
// the verb placed (joinInputFor). That is sound because a waiting member only
// ever leaves the reserve by arriving: it moves to the placed roster with the
// kind it waited with, and no verb removes a member from the encounter before
// it lands, so a kept entry is never stale.
//
// Errors: the encounter's roster read (ErrNoField when a member's cell cannot
// be resolved), returned as it is.
//
// THE INVARIANT, unchanged: record only after adopt — the outcome is a
// consequence of the interaction, so its beat belongs on the world the
// interaction ran in, in that order. The act the verb opened, the capabilities
// bound to this scope, and the standing seam's encounter all carry over
// because they were never replaced.
func (m *Manager) adopt(scope *writeScope) error {
	placed, err := scope.enc.Members()
	if err != nil {
		return fmt.Errorf("adopting the lent world: %w", err)
	}
	kinds := encounterRosterKinds(placed)
	for id, kind := range scope.standing.kinds {
		if _, ok := kinds[id]; !ok {
			kinds[id] = kind
		}
	}
	scope.standing.kinds = kinds
	return nil
}

// persist writes the mutated aggregates back and reports the result.
//
// The encounter is written first and the session second, and the order is a
// correctness decision rather than a style one. Both orders can fail halfway;
// they fail differently:
//
//   - Encounter lands, session does not: the world holds what happened and the
//     session record does not know about it — a spawned monster standing in a
//     room with no sheet. Every persisted fact is true and the caller is told
//     which half failed, so the damage is bounded and describable.
//   - Session lands, encounter does not: the session holds a sheet for a
//     monster that is not in any room. A record that looks healthy, describing
//     a world that never happened.
//
// The first is visible wreckage; the second is corruption that looks like
// progress. So the aggregate that records what happened goes first, and the one
// that describes it goes second.
//
// NOTE WHAT THIS DOES NOT PROMISE. Retrying the verb does not repair the first
// case: an entry verb is not idempotent, and a second attempt is refused because
// the member ID is already in the world. The caller
// is told exactly which aggregate is missing — that is S6's whole job — and
// repairing it needs a decision, not a retry. Making the entry verbs idempotent
// for this case is the fix, and it is not this wave's.
//
// A FENCED HOST HAS NEITHER HALF-STATE. When the encounter repository carries
// [FencedEncounterRepository], the world and the touched session record go in
// one save, in one transaction, fenced on the checkpoint version this verb
// loaded: both land or neither does, and a stale fence lands nothing and
// unwraps to [ErrStaleCheckpoint]. commit delivers only after persist reports
// success, so a stale verb also tells nobody anything.
//
// THE WORLD IS TAKEN HERE, at the storage boundary: ToData for a plain or a
// whole-record fenced host, ToCheckpoint for an appending one, which never
// copies the record's older entries (rpg-project#897 leg c).
func (m *Manager) persist(ctx context.Context, scope *writeScope) (SaveReport, error) {
	// The report opens with what the verb already made durable rather than
	// starting from nothing, which is the whole of rpg-toolkit#1056: a swing
	// writes the damaged sheet before it gets here, so a world save that fails
	// leaves a report claiming nothing landed while the damage is on disk. The
	// host reads that as "safe to retry", retries, and the damage applies a
	// second time. Copied rather than aliased so appending below cannot reach
	// back into the scope.
	report := SaveReport{Written: append([]string(nil), scope.written...)}

	// A fenced host takes both aggregates in one transaction fenced on the
	// version this verb loaded; a stale save writes nothing (checkpoint.go).
	if scope.fence.held {
		world, err := m.fencedWorldOf(scope)
		if err != nil {
			report.Failed = append(report.Failed, "encounter:"+scope.encounter)
			return report, &SaveError{Report: report, Err: fmt.Errorf("saving world: %w", translate(err))}
		}
		return m.persistFenced(ctx, scope, world, report)
	}

	data := scope.enc.ToData()

	if err := m.encounters.SaveEncounter(ctx, scope.encounter, &data); err != nil {
		report.Failed = []string{"encounter:" + scope.encounter}
		return report, &SaveError{
			Report: report,
			Err:    fmt.Errorf("saving world: %w", err),
		}
	}
	report.Written = append(report.Written, "encounter:"+scope.encounter)

	if !scope.touched {
		return report, nil
	}

	if err := m.sessions.SaveSession(ctx, scope.data); err != nil {
		// The encounter is already durable, so the report names both what landed
		// and what did not (S6). A bare error here would leave the caller unable
		// to tell a total failure from a half one, which is the difference
		// between "retry the verb" and "the world moved but its record did not".
		report.Failed = append(report.Failed, "session:"+scope.session)
		return report, &SaveError{
			Report: report,
			Err:    fmt.Errorf("saving session: %w", err),
		}
	}
	report.Written = append(report.Written, "session:"+scope.session)
	return report, nil
}

// commit saves the mutated world and then fans out what it recorded.
//
// The order is the law (S9): publish only after the save lands. Announcing a
// fact that failed to persist is the one mistake with no recovery — a client
// told the ogre died, a world in which it did not, and no sequence gap to
// betray the difference.
//
// The commit-time settlements — exitDissolvedCombatants, then
// settleExperience — run FIRST, before the save: a sheet either of them writes
// must land in the SAME persist this verb already makes, never a second write
// cycle a failure between the two could leave half-done. Both read the act's
// own delta, because what they settle is noticed by the composition at
// whatever sight refresh caught it rather than declared by a verb — and they
// read it from ONE encounter read, [encounter.Encounter.Settlement] bounded by
// the commit cursor ([writeScope.deltaFrom]: the act's baseline, unless a
// pace commit of this verb already landed), so the economy reset and the
// experience grant can never disagree about what this commit settled.
func (m *Manager) commit(ctx context.Context, scope *writeScope) (SaveReport, DeliveryReport, error) {
	return m.commitAt(ctx, scope, true)
}

// commitPace is a commit at a pace boundary inside a verb that goes on
// (rpg-project#879 R7): a continued walk commits after each step that paid a
// world round, so the raise's beats are saved and delivered at once instead
// of after the walk's remaining steps. It is [Manager.commit] with the act
// left open and the fence's saved flag left down: the steps after it still
// write the walker's sheet and append to the same act, and the next commit,
// pace or final, takes them.
func (m *Manager) commitPace(ctx context.Context, scope *writeScope) (SaveReport, DeliveryReport, error) {
	return m.commitAt(ctx, scope, false)
}

// commitAt is one commit of a verb's delta: everything recorded from the
// scope's commit cursor ([writeScope.deltaFrom]), which is the act's baseline
// until a pace commit lands and the record's next seq after it. Settlement,
// the record batch and the act batch all read from that one cursor, so a verb
// that commits twice settles, saves and delivers each beat exactly once. The
// cursor advances only once the save lands: a refused save leaves it where it
// was, and nothing after it is delivered.
//
// final closes the act and, under the fence, marks the verb's save as landed
// (checkpointFence.saved); a pace commit does neither.
func (m *Manager) commitAt(ctx context.Context, scope *writeScope, final bool) (SaveReport, DeliveryReport, error) {
	// AN OFFER A CHECK TOOK INSIDE AN ENCOUNTER CALL ([checkSeam]) is told
	// now, never dropped: the seam answers mid-call and cannot append to the
	// encounter that called it ([writeScope.holdTakes]).
	if err := scope.tellHeldTakes(); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}
	// NO WAITING ROLL OUTLIVES WHAT IT ASKED ABOUT (rpg-project#989): each open
	// check window is asked again of the encounter, and one that lost reach or
	// sight settles now, kept, while one that can no longer land is closed with
	// no verdict ([Manager.settleCheckWindows]). First, so what it writes is in
	// the delta the settlements below read and the one save this verb makes.
	if err := m.settleCheckWindows(ctx, scope); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}
	// A FIGHT AT A TABLE CALLS ITS HAND OFF (rpg-project#1617), here, with the
	// verb that formed it: its refunds and its told steps ride this commit's
	// one save.
	if err := m.callOffTablesInFights(ctx, scope); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}
	// WHAT A CREATURE'S MACHINE MADE DUE IS GIVEN FIRST (rpg-project#989, slice
	// 6j), before the settlements and the save: the sheets it writes land in
	// the one persist this verb makes, and what is due lives on the live
	// encounter only, so a save with a giving still due would lose it.
	//
	// THEN A CREATURE'S MACHINE RECEIVES ITS SHEET'S STATUS CHANGES
	// (rpg-project#1656): after the givings, so a status another creature's
	// machine gave in this verb is on the sheet it compares; and what that
	// landing's answers made due is given once more, then taken in as seen, so no
	// status lands twice in a verb and a give-land-give chain ends here: one pass
	// per verb.
	for pass := 0; pass < 2; pass++ {
		if _, err := m.giveDueStatuses(ctx, scope); err != nil {
			report := SaveReport{Written: append([]string(nil), scope.written...)}
			return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
		}
		if pass == 0 {
			m.landStatusChanges(ctx, scope)
		}
	}
	m.absorbStatusChanges(scope)
	// THE PLACES A MACHINE'S STATE OPENED OR CLOSED (rpg-project#1932),
	// before the save: what is due lives on the live encounter only.
	if err := m.landDuePlaces(ctx, scope); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}
	if scope.enc.HasDueStatuses() {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "",
			fmt.Errorf("commit: a creature's state gave a status that was not taken, and a save would lose it"))
	}
	from := scope.deltaFrom()
	settled, err := scope.enc.Settlement(&encounter.SettlementInput{FromSeq: from})
	if err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", fmt.Errorf("settlement: %w", translate(err)))
	}

	if err := m.exitDissolvedCombatants(ctx, scope, settled); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}
	if err := m.exitDepartedCombatants(ctx, scope, settled); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}

	// Settlement, before numbering: the beat it records is this act's, so it
	// must be numbered and delivered on this act's own fan-out rather than
	// waiting for whatever verb comes next. It runs AFTER
	// exitDissolvedCombatants for no ordering law of its own — the two touch
	// different fields of different sheets — but reading them in one place,
	// in one order, is what keeps "what commit settles" a list somebody can
	// read rather than a search.
	if err := m.settleExperience(ctx, scope, settled); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}

	// A RUN THAT CLOSES KEEPS NOTHING UP (rpg-project#989): when this verb
	// closed the run, every member leaves it as Exit makes them leave, in
	// this commit and before the seats clear, so no cast outlives the run on
	// a stored sheet.
	if err := m.departClosedRun(ctx, scope); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}

	// Freshness (R19), after every settlement that can write a sheet and
	// before numbering, so the re-look's beats are this act's own.
	if err := m.recheckChangedConditions(scope); err != nil {
		report := SaveReport{Written: append([]string(nil), scope.written...)}
		return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", err)
	}

	// BUILD the delivery batches BEFORE the FINAL save-point ToData, from a
	// pure RosterView and the live Story — the ordering
	// retention-at-the-storage-boundary makes load-bearing. Join's earlier
	// ToData reads only the already-persisted EverMembers before that verb
	// appends anything; it cannot trim the current verb's delta. (encounter
	// v0.43.0, #1381/#1385): ToData trims, so a verb whose delta outgrew the
	// retention window would lose its own early beats to any read that came
	// after it. Delivery still WAITS for the save (S9): built here, handed
	// to the streams only after persist reports the world durable.
	// THE ACT CLOSES HERE (rpg-project#627): every beat this verb and its
	// settlements appended is in, and nothing after this line appends. A
	// pace commit leaves it open: the walk's remaining steps are the same
	// act, and the final commit closes it.
	if final && scope.act != "" {
		if err := scope.enc.CloseAct(); err != nil {
			report := SaveReport{Written: append([]string(nil), scope.written...)}
			return report, DeliveryReport{}, saveErrorAfterWrites(scope, "", translate(err))
		}
		scope.act = ""
	}

	view := scope.enc.RosterView()
	recorded, next, newest := commitRecord(scope, from)
	acts := commitActs(ctx, scope, m.acts, view.EverMembers, rosterParty(scope.enc.Sharing(), view.Members), from)

	// FENCED, THE SEATS CLEAR INSIDE THE SAVE (rpg-toolkit#2332). The plain
	// order below, clears after the run is durable, would leave a fenced
	// clear with no save to ride. Under the fence there is no "after": the
	// clears and the run land in one transaction or not at all, so they are
	// written first, and the character guards they take are held across it.
	if scope.fence.held {
		players, err := m.closedRunPlayers(scope)
		if err != nil {
			return SaveReport{Written: append([]string(nil), scope.written...)}, DeliveryReport{}, err
		}
		release, err := m.clearSeatsHeld(ctx, scope, append(players, scope.seatClears...))
		defer release()
		if err != nil {
			return SaveReport{Written: append([]string(nil), scope.written...)}, DeliveryReport{}, err
		}
	}

	// THE final storage boundary is persist's ToData (or, appending, its
	// ToCheckpoint): it runs after the verb's complete delta has been
	// numbered and projected. Everything before it read that whole delta;
	// everything after reads only what storage keeps.
	report, err := m.persist(ctx, scope)
	if err != nil {
		return report, DeliveryReport{}, err
	}
	// LANDED: the cursor moves past what this save holds, so the next commit
	// settles and delivers only what came after it. Only the final commit
	// marks the fenced save as the verb's last: after a pace commit the
	// walk's next steps still write the walker's sheet, and those writes
	// ride the next save rather than being refused.
	scope.committed = next
	m.logStands(recorded)
	if newest != "" {
		scope.savedThrough = newest
	}
	if final && scope.fence.held {
		scope.fence.saved = true
	}

	// THE RUN THIS VERB CLOSED RELEASES ITS SEATS, after the run that no
	// longer holds anyone is durable (seats.go says why that order). The
	// clear is reported on the same report: its aggregates join what persist
	// already wrote. A fenced run's seats were cleared inside its save.
	if !scope.fence.held {
		if err := m.clearSeatsOfAClosedRun(ctx, scope); err != nil {
			return report, DeliveryReport{}, err
		}
	}
	report.Written = mergeReportIdentities(report.Written, scope.written)
	report.Faults = append([]string(nil), scope.faults...)
	var delivery DeliveryReport
	if err := m.deliverRecord(ctx, recorded); err != nil {
		delivery.Failed = append(delivery.Failed, DeliveryRecord)
	}
	if err := m.deliverActs(ctx, acts); err != nil {
		delivery.Failed = append(delivery.Failed, DeliveryActs)
	}
	// THE VERB'S WORLD, STAGED TO STAY RESIDENT (residency.go), once its
	// final save landed and its batches went to the streams: the guard's
	// release keeps it. A pace commit stages nothing; the walk goes on.
	if final {
		m.stageResident(scope)
	}
	return report, delivery, nil
}

// DeliveryReport says whether this commit's batches reached the live
// streams, the record ([RecordStream]) and the acts ([ActStream]).
//
// Separate from SaveReport because they answer different questions and have
// different consequences. A failed save means the world did not change; a
// failed delivery means it did, and some clients have not heard yet.
// Conflating them would leave a host unable to tell "retry this" from "this
// happened, tell them again."
//
// Delivery is best effort (S10): it runs only after the save has landed
// (S9), and a failure is reported here while the verb still succeeds,
// because the record remains the truth and a client that missed something
// catches up with [Manager.Acts] or [Manager.Record] after the last id it
// holds. Failing the verb instead would roll back nothing — the world has
// already changed.
type DeliveryReport struct {
	// Failed names each stream that refused this commit's batch, in
	// delivery order ([DeliveryRecord], [DeliveryActs]); empty when both
	// landed. The verb still succeeded. Named rather than a flag because a
	// host's retry differs per stream: a missed record is caught up with
	// [Manager.Record], missed acts with [Manager.Acts].
	Failed []string `json:"failed,omitempty"`
}

// The streams a [DeliveryReport] names.
const (
	// DeliveryRecord is the record stream ([RecordStream]).
	DeliveryRecord = "record"
	// DeliveryActs is the act stream ([ActStream]).
	DeliveryActs = "acts"
)

// departClosedRun puts every player of a run this verb closed through
// [Manager.depart], once, and holds the changed sheets for the commit's save
// (rpg-project#989). A run closed by End has already departed everyone, and a
// run still open or closed before this verb departs nobody here. Resolved in
// memory first: a refusal writes nothing. The removals are not told as beats,
// nor what the leaving's steps gave or refused: the encounter has closed and
// no longer takes them.
func (m *Manager) departClosedRun(ctx context.Context, scope *writeScope) error {
	if scope.departedAtClose {
		return nil
	}
	players, err := m.closedRunPlayers(scope)
	if err != nil || len(players) == 0 {
		return err
	}
	departed, err := m.depart(ctx, scope, players)
	if err != nil {
		return err
	}
	if err := m.leaveTables(ctx, scope, players, departed.changed, false, time.Time{}); err != nil {
		return err
	}
	if err := departed.save(ctx, m.sheetsFor(scope)); err != nil {
		return err
	}
	if err := m.exitCombatOfLeavers(ctx, scope, players); err != nil {
		return err
	}
	scope.departedAtClose = true
	return nil
}

// clearSeatsOfAClosedRun clears every player's seat when this verb closed the
// run — an ending fired, End was called, or the last member left. A run that
// was already closed when the verb loaded it, or is still open, clears
// nothing.
func (m *Manager) clearSeatsOfAClosedRun(ctx context.Context, scope *writeScope) error {
	players, err := m.closedRunPlayers(scope)
	if err != nil {
		return err
	}
	return m.clearSeats(ctx, scope, players)
}

// closedRunPlayers is every player whose seat this verb's closing of the run
// releases: none when the run was already closed at load or is still open.
func (m *Manager) closedRunPlayers(scope *writeScope) ([]string, error) {
	if !scope.openAtLoad {
		return nil, nil
	}
	status, err := scope.enc.Status()
	if err != nil {
		return nil, saveErrorAfterWrites(scope, "", translate(err))
	}
	if status.Open || status.Outcome == nil {
		return nil, nil
	}
	var players []string
	for _, member := range status.Outcome.Members {
		if scope.standing.kinds[string(member.ID)] == encounter.KindPlayer {
			players = append(players, string(member.ID))
		}
	}
	return players, nil
}

// exitDissolvedCombatants clears the action economy of every player whose
// fight THIS CALL just dissolved — the other half of [resolution.ReadyForTurn]'s own
// ignition (economy.go). StartTurn lights a cold sheet the first time an
// actor on the fight clock acts; nothing anywhere in this module ever put the
// light back out. grep -rn ExitCombat rulebooks/dnd5e/session
// rulebooks/dnd5e/encounter turns up only [character.Character.ExitCombat]'s
// own definition — no caller.
//
// Left unlit, [character.Character.InCombat] answers true forever after a
// member's first-ever combat turn in a session, so [resolution.ReadyForTurn]'s
// `!sheet.InCombat()` branch — the one that unconditionally reseeds via
// StartTurn — can never fire again for that character. Every later fight
// falls to RefreshForTurn instead, which is a deliberate no-op whenever the
// new fight's round happens to equal whatever TurnNumber was left on the
// sheet — and since every bubble's own round counter starts fresh at 1
// ([play/clock]'s Turn is per-bubble, never global to the session), a round-1
// collision with a stale round-1 economy from an earlier, unrelated fight is
// the common case, not a rare one. rpg-project#253 (Kirk, live, two
// browsers): a member recruited into a running fight started their own first
// turn in it with 5 of 30 feet left — exactly the number their PREVIOUS
// fight left on their sheet when it ended by defeat, mid-turn, with no
// EndTurn ever called (encounter/dissolve.go's ByDefeat: "the composition
// NOTICES defeat, never something a caller declares").
//
// Read off the encounter's own settlement facts ([encounter.Encounter.Settlement])
// bounded by the commit cursor ([writeScope.deltaFrom]): every fight that
// ended in this commit's delta, with
// the members it held when it ended. The composition writes that fact in one
// place, shared by an explicit [Manager.Dissolve] and the composition noticing
// defeat on its own, so this one read covers both without knowing which
// produced it — and it covers every audience, because a fight that ended
// where no player could see it ended all the same. Nothing here reads a story
// or decodes a payload; the beat's format is the composition's
// (rpg-project#539, "What a verb settles").
//
// A SETTLEMENT THAT CANNOT BE READ FAILS THE VERB ([Manager.commit] makes the
// read), and so does any error for a member the read DID name: a monster ID is filtered out by the roster's
// kind before any fetch, and any OTHER error — a repository outage, a sheet
// that will not load, a failed save — is returned. The reason is durability,
// not caution: this call runs BEFORE [Manager.persist], so a failure here
// means nothing about this call's own dissolution has landed yet — a caller
// who retries the whole verb finds this cleanup still pending against the
// SAME baseline. Letting it fail silently instead would let the dissolve beat
// persist while the sheet it named stays stale, and — because the next call's
// own baseline moves past that beat — never retried again (Copilot's own
// finding on PR #1222).
func (m *Manager) exitDissolvedCombatants(
	ctx context.Context, scope *writeScope, settled *encounter.SettlementOutput,
) error {
	if len(settled.FightsEnded) == 0 {
		return nil
	}
	roster := scope.enc.RosterView()

	// Kind, from the ENCOUNTER's own authoritative roster — never inferred
	// from whether an ID happens to load out of the character repository
	// (Copilot's own finding on PR #1222). An entry verb's only uniqueness guard is
	// "not a CURRENT member of this encounter"; nothing stops a monster ID
	// from colliding with a real character ID belonging to a different
	// session entirely. Asking the character store "does this load" would
	// answer yes for that collision and reset a stranger's sheet. Asking the
	// roster "is this a player" cannot be fooled by an ID that merely
	// resembles one.
	kindByID := make(map[string]encounter.MemberKind, len(roster.Members))
	for _, member := range roster.Members {
		kindByID[string(member.ID)] = member.Kind
	}

	seen := map[encounter.MemberID]bool{}
	for _, fight := range settled.FightsEnded {
		for _, id := range fight.Members {
			if seen[id] || kindByID[string(id)] != encounter.KindPlayer {
				continue
			}
			seen[id] = true
			if err := m.exitCombatIfPlayer(ctx, scope, string(id)); err != nil {
				return fmt.Errorf("exit combat for dissolved member %q: %w", id, err)
			}
		}
	}

	return nil
}

// exitDepartedCombatants clears the action economy of every player who left
// a fight that goes on in this commit (rpg-project#2064): a member the turn
// clock let go of — dropped out of it when down, stepped out of it when
// opposed to nobody, moved out by a transfer — holds no turn economy on the
// stored sheet, the way a member of a fight that ended holds none
// ([Manager.exitDissolvedCombatants]). Otherwise the next fight they join
// starts from the numbers the last one left.
//
// THE ENCOUNTER'S OWN SETTLEMENT FACTS ARE THE EVIDENCE
// ([encounter.SettlementOutput.LeftFights] and JoinedFights, rpg-project#2074),
// read from the same one Settlement read the dissolved exits and the
// experience take. Each member's LAST move in the commit's delta, by seq,
// decides: a member who left and then joined again inside one verb is in a
// fight and keeps its economy; one whose last move is a leave is cleared.
// Only a player still on the roster is touched: a player who leaves the run
// leaves the roster, and her door clears her ([Manager.exitCombatOfLeavers]).
// Runs before the save, so the cleared sheet
// rides the one persist; a failure fails the verb, for
// exitDissolvedCombatants' reason.
func (m *Manager) exitDepartedCombatants(
	ctx context.Context, scope *writeScope, settled *encounter.SettlementOutput,
) error {
	if len(settled.LeftFights) == 0 {
		return nil
	}
	type move struct {
		seq  uint64
		left bool
	}
	last := make(map[encounter.MemberID]move, len(settled.LeftFights))
	note := func(id encounter.MemberID, seq uint64, left bool) {
		if prior, ok := last[id]; !ok || seq > prior.seq {
			last[id] = move{seq: seq, left: left}
		}
	}
	for _, left := range settled.LeftFights {
		note(left.Member, left.Seq, true)
	}
	for _, joined := range settled.JoinedFights {
		note(joined.Member, joined.Seq, false)
	}
	players := make(map[encounter.MemberID]bool)
	for _, member := range scope.enc.RosterView().Members {
		players[member.ID] = member.Kind == encounter.KindPlayer
	}
	for _, left := range settled.LeftFights {
		id := left.Member
		if !players[id] || !last[id].left || last[id].seq != left.Seq {
			continue
		}
		if err := m.exitCombatIfPlayer(ctx, scope, string(id)); err != nil {
			return fmt.Errorf("exit combat for departed member %q: %w", id, err)
		}
	}
	return nil
}

// exitCombatOfLeavers clears the action economy of every player a door
// takes out of the run (Exit, End, a run an ending closed), through the one
// clearing every leaving door uses ([Manager.exitCombatIfPlayer]). A player
// who leaves the run leaves any fight she was in, and the settlement reads
// that commit-time clearing relies on cannot find her: she is off the
// roster, and leaving the run is no transfer. Called after the departure's
// sheets are staged, so the cleared sheet is the departed one; a player out
// of combat does nothing.
func (m *Manager) exitCombatOfLeavers(ctx context.Context, scope *writeScope, players []string) error {
	for _, id := range players {
		if err := m.exitCombatIfPlayer(ctx, scope, id); err != nil {
			return fmt.Errorf("exit combat for member %q leaving the run: %w", id, err)
		}
	}
	return nil
}

// exitCombatIfPlayer clears one member's action economy. The caller has
// already confirmed this ID is a PLAYER on the encounter's own roster
// (exitDissolvedCombatants) — a monster ID never reaches here at all, so an
// ErrNoCharacter from [sheetStore.load] below would be a real
// inconsistency (a roster naming a player the character store does not
// hold), not the ordinary case it would be without that filter, and is
// returned rather than swallowed for the same reason every other fetch
// error is: a repository outage or corrupt data must not masquerade as
// nothing-to-clear (Copilot's own finding on PR #1222). A player whose
// sheet is already out of combat does nothing, but that is
// [character.Character.InCombat] answering false, not an error.
//
// Saved through [Manager.saveWalker] — move.go's own name for "save one
// sheet and mark the scope written", generic despite it, and the same
// mechanism a walk's own spend already uses. Its error is returned rather
// than discarded (Copilot's own finding on PR #1222): a save that silently
// failed here would report success while the stale economy it was
// supposed to clear stayed exactly as stale as it started.
func (m *Manager) exitCombatIfPlayer(ctx context.Context, scope *writeScope, id string) error {
	data, err := m.sheetsFor(nil).load(ctx, "member", id)
	if err != nil {
		return err
	}
	sheet, err := scope.playCharacter(ctx, data)
	if err != nil {
		return fmt.Errorf("member %q: %w: %v", id, ErrBadCharacter, err)
	}
	if !sheet.InCombat() {
		return nil
	}
	if _, err := sheet.ExitCombat(ctx, &character.ExitCombatInput{}); err != nil {
		return err
	}
	return m.saveWalker(ctx, scope, sheet)
}

// settleExperience pays the party for every monster that fell in this act and
// records one beat per fall (rpg-project#496, R2/R4/R5).
//
// IT RUNS AT COMMIT TIME, beside [Manager.exitDissolvedCombatants] and for the
// same reason: a fall is noticed by the composition at whatever sight refresh
// happened to catch it, never by the verb that caused it, so there is no verb
// to hang this off. Commit is the one place that sees the whole act, and the
// sheets this writes must land in the SAME persist the verb already makes —
// never a second write cycle a failure between the two could leave half-done.
//
// WHAT IT READS is the act's own falls, from the settlement facts
// [Manager.commit] reads once per commit ([encounter.Encounter.Settlement]
// from the commit cursor, [writeScope.deltaFrom]): each fall names the
// member, the kind the roster held at the fall, and its sequence. That bound
// is also the idempotence: the composition tells a fall once and the cursor
// moves past it with the landed save, so a fall settles once and the next
// commit, of this verb or the next, sees nothing to settle.
//
// A PACE COMMIT SETTLES ITS OWN FALLS (rpg-project#879 R7): a fall a world
// round's raise caused is paid in the save that persists it, never deferred
// to the walk's final commit. A fall saved without its grant would be past
// every later cursor, so a crash between the two commits would lose the grant
// for good.
//
// WHO IS A MONSTER comes from the ENCOUNTER, never from whether an ID
// happens to load out of a store — exitDissolvedCombatants' doc has the ID
// collision that rule exists for, and it cuts the same way here: paying the
// party for a "monster" that is really somebody's character would be the same
// mistake wearing a credit instead of a reset. The kind is the one the fall
// carries, so a monster that fell and then left the roster in the same act is
// still paid for: its fall happened, and the grant follows the fall. A player
// going down pays nothing (R2 divides a MONSTER's worth), and neither does a
// KindWorld member.
//
// WHO IS PAID is every KindPlayer on the CURRENT roster — Members, not
// EverMembers — at settlement time, whatever their life state. RAW pays
// everyone who took part and a dying character took part (R2). Somebody who
// already exited the run is not on the roster and is not paid; that is the
// same "at that moment" the ruling names.
//
// THE ORDER IS THE LAW (R5, and Death Save's character-first ordering at
// [sheetStore.save]): every sheet is saved BEFORE the beat that
// promises its total is recorded. A beat claiming a total the store does not
// hold is the lie this refuses to tell, so a save failure fails the verb with
// no beat written rather than announcing a grant that is not there.
//
// A FAILURE IS THE VERB'S FAILURE, not a skip. A fallen monster with no sheet
// in the session record, a player on the roster the character store does not
// hold, a save that will not land — each is a real inconsistency and each
// returns, for exitCombatIfPlayer's own reason: this runs BEFORE
// [Manager.persist], so nothing of the act has landed yet and a caller who
// retries the whole verb finds the settlement still pending against the SAME
// baseline. Swallowing it would let the fall persist while the grant it owed
// never happened, and — because the next act's baseline moves past that down
// beat — never be retried again.
//
// ONE WEDGE, NAMED RATHER THAN PATCHED, and it is the one [Manager.persist]
// already admits for a swing's own damage (rpg-toolkit#1056): the sheets are
// durable before persist runs, so a world save that fails afterwards leaves
// the party paid for a fall the encounter never recorded. A retry of the verb
// re-notices the fall against the unchanged baseline and pays again. The
// report names every character written, which is what lets a host tell that
// apart from nothing having happened; making the entry verbs idempotent is
// the fix, it is the same fix that wedge already wants, and it is not this
// slice's.
//
// NOTHING HERE IS FREE FOR AN ACT WITH NO FALL: the settlement read is the one
// exitDissolvedCombatants already uses, and an act with no fall records
// nothing, saves nothing and returns nil.
func (m *Manager) settleExperience(
	ctx context.Context, scope *writeScope, settled *encounter.SettlementOutput,
) error {
	fallen := fallenMonsters(settled)
	if len(fallen) == 0 {
		return nil
	}
	view := scope.enc.RosterView()

	players := make([]string, 0, len(view.Members))
	for _, member := range view.Members {
		if member.Kind == encounter.KindPlayer {
			players = append(players, string(member.ID))
		}
	}
	// Sorted so the sheets are written, and the save report reads, in the same
	// order for the same input (C8). The composition sorts the grants on the
	// beat itself; this sorts what happens before the beat.
	sort.Strings(players)

	for _, id := range fallen {
		if err := m.settleOneFall(ctx, scope, id, players); err != nil {
			return fmt.Errorf("settle experience for fallen member %q: %w", id, err)
		}
	}

	return nil
}

// fallenMonsters is every monster that fell in this act, in the order the
// falls happened (C8), so two monsters falling in one act are paid — and
// narrated — in the order they fell.
//
// ONCE PER MONSTER. The settlement lists a member who fell, recovered and fell
// again inside the bound twice, because both falls happened; a body is worth
// its experience once, so only its first fall here is paid.
func fallenMonsters(settled *encounter.SettlementOutput) []string {
	seen := make(map[encounter.MemberID]bool, len(settled.Falls))
	fallen := make([]string, 0, len(settled.Falls))
	for _, fall := range settled.Falls {
		if fall.Kind != encounter.KindMonster || seen[fall.Member] {
			continue
		}
		seen[fall.Member] = true
		fallen = append(fallen, string(fall.Member))
	}

	return fallen
}

// settleOneFall divides one monster's authored worth among the players, writes
// every sheet, and then records the beat.
//
// THE WORTH IS READ OFF THE SESSION'S OWN RECORD, not recomputed from the
// catalog: [SessionData.NPCs] is where a spawned monster's sheet lives and
// where every verb that damages one writes back, so it is the sheet this
// session actually played with — a builder variant's inherited worth included
// (R1). A monster on the roster with no sheet there is an inconsistency of the
// same family exitCombatIfPlayer refuses, and it returns.
//
// A WORTH OF NOTHING PAYS NOTHING AND SAYS NOTHING (R1): no grant, no beat, no
// error. A monster nobody valued is worth nothing and an encounter that held
// one simply has no experience beat in it. The same silence covers a share
// that floors to zero — more players than points — because
// [character.AddExperience] refuses a grant of nothing by design and the
// caller, not the sheet, is the place that decides whether nothing is worth
// reporting.
func (m *Manager) settleOneFall(ctx context.Context, scope *writeScope, fallen string, players []string) error {
	// ErrInvalidSession rather than a repository error: the repository kept
	// its contract, and what is wrong is that this session record and the
	// encounter's roster disagree about a member. That is the record being in
	// a state this module could not have written, which is exactly what that
	// sentinel says — and it sends whoever debugs it at the session blob
	// rather than at the store.
	sheet, ok := npcSheet(scope.data, fallen)
	if !ok {
		return fmt.Errorf("monster %q on the roster has no stored sheet: %w", fallen, ErrInvalidSession)
	}

	share := character.ExperienceShare(sheet.Experience, len(players))
	if share <= 0 {
		return nil
	}

	grants := make([]encounter.ExperienceGrant, 0, len(players))
	for _, id := range players {
		data, err := m.sheetsFor(nil).load(ctx, "member", id)
		if err != nil {
			return err
		}
		paid, err := scope.playCharacter(ctx, data)
		if err != nil {
			return fmt.Errorf("member %q: %w: %v", id, ErrBadCharacter, err)
		}
		if err := paid.AddExperience(share); err != nil {
			return fmt.Errorf("member %q: %w", id, err)
		}
		// SAVED BEFORE THE BEAT IS RECORDED, every one of them: the beat
		// carries each character's new total, and a total the store does not
		// hold is the one thing this settlement must never publish.
		if err := m.saveWalker(ctx, scope, paid); err != nil {
			return err
		}
		grants = append(grants, encounter.ExperienceGrant{
			Character: id, Amount: share, Total: paid.Experience(),
		})
	}

	// The fallen monster is the beat's actor as well as its cause — the
	// composition names an actor on every beat and this one has no other
	// candidate, the fall being anonymous by ruling (rpg-toolkit#959, R3).
	// A body that fell and then left the roster in the same act is still the
	// actor: the composition accepts a former member on this one kind. No
	// targets: the composition adds every grantee to the beat's subjects
	// itself.
	if _, err := scope.enc.RecordTrain(&encounter.RecordTrainInput{Units: []encounter.TrainUnit{{
		Outcome: &encounter.RecordInput{
			Kind:  encounter.OutcomeExperienceGained,
			Actor: encounter.MemberID(fallen),
			Experience: &encounter.ExperienceDetail{
				Member: fallen, Grants: grants,
			},
		},
	}}}); err != nil {
		return translate(err)
	}

	return nil
}

// Recheck tells the session that something an observer could SEE about these
// members has changed outside it, so that everyone watching them is told to
// look again.
//
// # The trigger the snapshot model was missing
//
// What a member is holding is read off a character sheet through the
// composition's Equipment capability, and only ever at the moment sight
// refreshes. A swap made while two people stand still watching each other
// therefore changes nothing anybody can see until somebody takes a step. This
// is the call that closes that, and it is the host's to make: the session
// cannot watch a character store and must not poll one.
//
// EQUIPITEM STAYS THE SINGLE WRITER (Kirk, 2026-09-11: "I do not want two
// paths for 1 thing"). This verb writes no equipment and reads no sheet
// directly — the sheet is changed in one place, by the host, and the session
// is TOLD afterwards.
//
// # It names who, never what
//
// Members names the creatures whose appearance moved. It does not say a
// longsword was put away, and there is deliberately nowhere on this input to
// put that. Each watcher re-reads their OWN view and sees what they are
// entitled to see — the only shape in which one of them can be wrong, and the
// reason an illusion is expressible at all.
//
// # Not everybody hears it
//
// Who is told is worked out per observer by the composition, from what each
// of them can actually see on this pass. A member across the map hears
// nothing; so does one holding the subject only as a GHOST, whose testimony
// is a memory that must not acquire news they never witnessed.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoSession, ErrNoEncounter,
// ErrNoMemberID for an empty list or an empty name in it, ErrNotMember for a
// name the encounter does not have, ErrClosed for a finished encounter, or
// ErrSaveFailed with a populated report.
func (m *Manager) Recheck(ctx context.Context, in *RecheckInput) (*RecheckOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("recheck: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if len(in.Members) == 0 {
		return nil, fmt.Errorf("recheck: %w", ErrNoMemberID)
	}
	// CHECKED BEFORE THE SESSION IS EVEN OPENED. An empty name in the list is
	// the host's mistake and needs no world loaded to say so.
	members := make([]encounter.MemberID, 0, len(in.Members))
	for _, id := range in.Members {
		if id == "" {
			return nil, fmt.Errorf("recheck: %w", ErrNoMemberID)
		}
		members = append(members, encounter.MemberID(id))
	}

	scope, err := m.openForChange(ctx, "recheck", in.Session)
	if err != nil {
		return nil, fmt.Errorf("recheck: %w", err)
	}

	rechecked, err := scope.enc.Recheck(&encounter.RecheckInput{Members: members})
	if err != nil {
		return nil, fmt.Errorf("recheck: %w", translate(err))
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("recheck: %w", err)
	}

	return &RecheckOutput{
		Discovered: projectDiscoveries(rechecked.IntelDeltas),
		Saved:      report,
		Delivery:   delivery,
	}, nil
}

// deltaFrom is where the next commit's delta starts: the commit cursor once a
// commit has landed in this verb, the act's baseline before.
func (s *writeScope) deltaFrom() uint64 {
	if s.committed > s.baseline {
		return s.committed
	}
	return s.baseline
}
