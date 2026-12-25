// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// Config carries what a Manager needs from the host. Construct a Manager with
// NewManager; the zero Manager is unusable.
//
// Required fields are those without which no verb can run. Optional ones are
// capabilities: absent, the corresponding behaviour simply does not happen and
// nothing else degrades.
//
// Fields are added over time as waves need them (a character repository arrives
// with entities, for example). That direction is deliberate and safe: adding a
// field here is a compatible change a host adopts when it wants the capability,
// whereas removing one it has already implemented is not. They are therefore
// introduced when something calls them, never in anticipation.
type Config struct {
	// StaleTargetPolicy enables known-creature casts. Empty leaves those
	// offers explicitly unavailable; other spells remain usable. API/SDK
	// setup should choose StaleTargetRefuse unless the host wants paid attempts.
	StaleTargetPolicy StaleTargetPolicy
	// StatusesLive puts the session's game of statuses into play: when true,
	// every verb hands resolution the game ([Manager.statusesGame]), and a
	// call whose participants hold no condition runs on the statuses path.
	// False, the default, hands no verb a game, so every call stays on the
	// legacy path and statuses held are carried untouched. Launch and
	// [Manager.CheckContent] compile and check a site's statuses either way.
	//
	// It is the interim switch of the statuses wave and goes away at the
	// flip, when the game is always in play.
	StatusesLive bool
	// WorldStatuses is the host's world list of statuses (rpg-project#1932):
	// the statuses an author made for things, by world id, asked once per
	// verb by the world id saved on the session ([LaunchInput.World]) and
	// handed to the game, never saved with it, so an edit reaches running
	// games. Optional: nil is the toolkit's interim one over Sessions
	// ([RunWorldStatuses]), which gathers the blocks a site and the things
	// in play write, since a site's statuses are its world's
	// (rpg-project#1932).
	WorldStatuses WorldStatusRepository
	// Sessions persists session state. Required.
	Sessions SessionRepository

	// Logger receives what the session knows and a player must not read: the
	// CAUSE of a change the table's host failed to make (a store down), which the
	// record carries only as a fixed sentence. Optional: nil logs nothing.
	Logger *slog.Logger

	// Locker coordinates complete session operations, including reads and
	// creation. Optional only for hosts that already serialize calls externally.
	// Nil provides no concurrency protection. Managers sharing storage must use
	// the same coordination domain. No lock implementation lives in the SDK.
	Locker SessionLocker

	// Continuations runs the part of a verb that follows its answer
	// (rpg-project#879 R2): a Move answers with the walker's own steps up to
	// the step that pays a world round, and hands the rest to this runner
	// with the session's guard still held. Optional: nil runs every verb
	// whole before it answers, exactly as before. See [ContinuationRunner].
	Continuations ContinuationRunner

	// Sites resolves the compiled site every stored world names by hash
	// (rpg-project#879 S5, sites.go): one site per content, shared by every
	// game on it. Optional: nil is [encounter.DefaultSites], the in-process
	// default, so a test host and a one-process server need nothing. A host
	// that injects one has every load, Launch and resolution go through it,
	// never the process default.
	Sites encounter.SiteProvider

	// Residency keeps each session's write-verb encounter in memory between
	// verbs, as a cache of its stored checkpoint (rpg-project#879 S6,
	// residency.go): the next write verb reads the store's checkpoint
	// version, and on a match runs on the kept copy instead of loading.
	// Optional: nil is [NewResidency] with its defaults, in process. Used
	// only when Encounters carries both [FencedEncounterRepository] and
	// [CheckpointVersionReader]; any other host loads every verb, as before.
	// A host bounds it with its own [NewResidency], or supplies its own.
	Residency Residency

	// ResidencyObserver is told whether each fenced write verb on a stored
	// world ran on the kept copy, and if not, which gate sent it to the
	// store ([MissReason]). Optional: nil observes nothing. Never called for
	// a host without [CheckpointVersionReader].
	ResidencyObserver ResidencyObserver

	// CharacterConfig is the host's character configuration, read at every
	// write verb for each player's discovery-sharing choice (rpg-project#753
	// R2). Required: automatic discovery needs each finder's audience, so a
	// session without one fails NewManager. The session never writes it; the
	// host's character verbs do, under the character's own guard.
	CharacterConfig CharacterConfigReader

	// Encounters persists the world. Required.
	Encounters EncounterRepository

	// Characters persists player characters. Required.
	//
	// Added in the entities wave, when something finally called it. A new
	// REQUIRED Config field is worth a note, because gorelease will call it a
	// compatible change and for a required field that verdict is wrong: it
	// compiles everywhere and fails every existing host at its first
	// NewManager, since construction is total (S8).
	//
	// It is free here only because no host has adopted this package yet. Once
	// one has, a new required field is a silent runtime break wearing a green
	// CI check — so every required field must land at or before the migration
	// wave, and after that the answer is a separately type-asserted capability
	// rather than a Config field.
	Characters CharacterRepository

	// Seats persists which run, if any, holds each character. Required.
	//
	// The seat decides how a character verb runs (Equip, Unequip, LevelUp):
	// a plain sheet verb for an unseated character, the verb inside its run
	// for a seated one (rpg-project#542, R4). Launch and Join write it; Exit,
	// End and the commit that closes a run clear it. See [SeatRepository].
	Seats SeatRepository

	// Record is the live channel for the record stream: every beat the
	// encounter writes, as written, for the debug panel (record.go,
	// rpg-project#628). Required, as Acts is, and for the same reason a nil
	// is refused: use DiscardRecord to say "no record stream".
	Record RecordStream

	// Acts is the live channel for the act stream: each recipient's beats
	// folded into acts (act.go, rpg-project#629) — the story a client
	// renders. Required.
	//
	// Required because a verb's response tells the CALLER about the caller's
	// own action, and that is a small fraction of what a client must render.
	// Monsters acting, the clock advancing, another player crossing a
	// doorway — none of it appears in anyone's return value, and that is as
	// true with one player as with four. Use DiscardActs for tests, headless
	// simulation, or any run that genuinely wants no delivery — an explicit
	// opt-out that reads as a decision, rather than a nil that reads as an
	// oversight.
	Acts ActStream

	// Dice is where random numbers come from. Required.
	//
	// Required rather than optional because a fight now starts on its own, and
	// it starts inside an ordinary Move: absent a source of randomness, the
	// verb a player just called fails. There is no "the capability simply does
	// not happen" version of that — an unorderable fight is a broken world,
	// not a reduced one.
	//
	// The host supplies the dice and nothing else; the rule that turns a d20
	// into an initiative order is the rulebook's. See Roller.
	//
	// It lands at the same moment the composition made its own initiative
	// roller mandatory, and for the same reason: refuse at the door, never
	// guard at the use site.
	Dice Roller

	// PresentationIDs supplies opaque correlation tokens for explicit rolls.
	// Required. The token is shared by response and every story witness while
	// each recipient keeps its own numeric sequence.
	PresentationIDs PresentationIDGenerator

	// TurnDriver is the ONE driver that serves EVERY session this Manager
	// serves. Wire it when the driver is stateless; wire TurnDrivers instead
	// when it is not. Exactly one of the two, and NewManager refuses both or
	// neither.
	//
	// A fight can form — or a turn can end — with the clock landing on a
	// member nobody plays: initiative rolled the monster first, or the human
	// ahead of it just ended their own turn. What that member does is a game
	// rule, so it is asked for rather than assumed, exactly as Dice is
	// (rpg-toolkit#1162).
	//
	// The customers for this field are the drivers that hold nothing:
	// session.Pass{} for v1's whole behavior — every unplayed member's turn
	// ends the moment the clock reaches it — and session.Behavior() for the
	// reference driver. One value answers every session's turns because
	// neither of them remembers anything between two of them.
	//
	// A STATEFUL DRIVER WANTS TurnDrivers. session.Minded(nil) is a game with
	// per-member names and memory, and it is not safe for concurrent use:
	// wired here, one of them would serve every session in the process, and
	// two parties running the same authored dungeon would share a skeleton's
	// assigned mind and names (member ids are authored per dungeon, not minted
	// per run — rpg-api#980's caveat, rpg-toolkit#1734).
	TurnDriver TurnDriver

	// TurnDrivers hands over ONE driver PER SESSION. Wire it when the driver
	// is stateful; wire TurnDriver instead when it is not. Exactly one of the
	// two, and NewManager refuses both or neither.
	//
	// It is asked once per verb, for the session that verb is about, and its
	// answer serves that whole verb — writes and reads alike. An error fails
	// the verb: there is no fallback to a reference driver, because a monster
	// answered by somebody else's brain looks like a design choice rather than
	// the wiring fault it is.
	//
	// The customer is session.Minded(nil) and every authored mind after it.
	// The CACHE BEHIND IT IS THE HOST'S, deliberately: a session's lifetime is
	// the host's (a Redis TTL, a run ending) and this Manager is stateless per
	// verb with no session-end signal to evict on, so a cache here would have
	// no owner. See [TurnDriverSource] and rule A6 in
	// docs/ideas/mind/behavior/adoption.md.
	TurnDrivers TurnDriverSource
}

// Manager is the host's single point of contact with the toolkit.
//
// It holds the host's repositories and stream, and nothing else (S1). Every
// verb loads what it needs, acts, saves, and drops everything, so a Manager is safe to construct once at
// process start, share across goroutines that do not share a verb call, and
// keep for the life of the process. Nothing about a session is cached between
// calls. Concurrent operations on the same stored session still require
// coordination through Config.Locker or external serialization; statelessness
// alone does not prevent lost updates.
type Manager struct {
	// logger is the host's Logger, or nil.
	logger            *slog.Logger
	staleTargetPolicy StaleTargetPolicy
	statusesLive      bool
	// worldStatuses is the host's world list ([Config.WorldStatuses]), or nil.
	worldStatuses   WorldStatusRepository
	sessions        SessionRepository
	locker          SessionLocker
	continuations   ContinuationRunner
	characterConfig CharacterConfigReader
	encounters      EncounterRepository
	// fenced is Encounters' optional fenced capability, or nil when the host's
	// repository is plain (checkpoint.go).
	fenced FencedEncounterRepository
	// appending is Encounters' optional appending capability, or nil when the
	// host's fenced repository rewrites the whole record on every save
	// (checkpoint.go). Never set without fenced: it embeds it.
	appending AppendingEncounterRepository
	// pieces is Encounters' optional pieces capability, or nil when the
	// host's appending repository stores the rest whole (checkpoint.go).
	// Never set without appending: it embeds it.
	pieces  PiecesEncounterRepository
	current CurrentEncounterReader
	// pending is the fenced verbs' unsaved sheets and seats; nil when the
	// repository is plain (checkpoint.go).
	pending *pendingWrites
	// sites is Config.Sites, or [encounter.DefaultSites] when it was nil.
	sites encounter.SiteProvider
	// siteStore is Encounters' optional site capability, or nil when the
	// host keeps its sites in process (sites.go).
	siteStore SiteRepository
	// versions is Encounters' optional version reader, set only beside the
	// fence; nil keeps no resident copy (residency.go).
	versions CheckpointVersionReader
	// residency is Config.Residency, or the in-process default; read only
	// when versions is set.
	residency Residency
	// observer is Config.ResidencyObserver, or nil.
	observer ResidencyObserver
	// staged is each session's copy its final commit staged, kept at the
	// guard's release (residency.go).
	staged          *stagedResidents
	characters      CharacterRepository
	seats           SeatRepository
	record          RecordStream
	acts            ActStream
	presentationIDs PresentationIDGenerator

	// turnDrivers is where a verb's driver comes from, and the Manager holds
	// no driver of its own beside it. A host that wired the stateless
	// Config.TurnDriver gets a [staticTurnDrivers] around it here, so "which
	// driver serves this verb" is one question with one answer and no branch:
	// see [Manager.resolveTurnDriver].
	turnDrivers TurnDriverSource

	// targetPreflight is the one shared target gate used by offer projection
	// and regenerated Attack execution. It is a pure function seam rather than
	// host configuration: production always installs buildTargetPreflight, while
	// an internal mutation test can inject a refusal and prove both callers move
	// together.
	targetPreflight targetPreflightFunc

	// dice is the host's randomness, kept as well as wrapped: the initiative
	// seam needs it wrapped for the composition (built per verb beside that
	// verb's sheets, see [Manager.initiativeFor]), and a resolution machine
	// needs it wrapped for the rulebook. One source, two adapters.
	dice Roller
}

// NewManager returns a Manager wired to what the host supplied.
//
// Construction is total (S8): every required field is checked here, and a
// missing one is named in the error. The alternative — discovering a nil
// dependency at call time — turns a wiring mistake into a panic in the middle
// of a player's turn, in production, instead of a startup failure a deployment
// can catch.
//
// Returns ErrNilConfig for a nil config, and ErrIncompleteConfig naming the
// first absent required field.
func NewManager(cfg *Config) (*Manager, error) {
	if cfg == nil {
		return nil, fmt.Errorf("newmanager: %w", ErrNilConfig)
	}

	// Checked in a fixed order so the reported name is deterministic: a host
	// wiring several at once fixes them one predictable step at a time rather
	// than watching the message change between runs.
	required := []struct {
		name    string
		present bool
	}{
		{"Sessions", cfg.Sessions != nil},
		{"Encounters", cfg.Encounters != nil},
		{"Characters", cfg.Characters != nil},
		{"Seats", cfg.Seats != nil},
		{"CharacterConfig", cfg.CharacterConfig != nil},
		{"Record", cfg.Record != nil},
		{"Acts", cfg.Acts != nil},
		{"Dice", cfg.Dice != nil},
		{"PresentationIDs", cfg.PresentationIDs != nil},
		// ONE ROW FOR THE PAIR, because either one satisfies the requirement
		// and a row naming only the first would send a host that meant to wire
		// the other to the wrong field.
		{"TurnDriver or TurnDrivers", cfg.TurnDriver != nil || cfg.TurnDrivers != nil},
	}
	for _, dep := range required {
		if !dep.present {
			return nil, fmt.Errorf("newmanager: %s: %w", dep.name, ErrIncompleteConfig)
		}
	}

	// EXACTLY ONE OF THE TWO, and the second half of that law is its own
	// refusal rather than a precedence rule. Two wired drivers are two answers
	// to "what does a member with no player do", and picking either silently
	// would leave a host watching the driver it did not mean to wire take
	// every turn in the process.
	if cfg.TurnDriver != nil && cfg.TurnDrivers != nil {
		return nil, fmt.Errorf("newmanager: TurnDriver and TurnDrivers: %w", ErrAmbiguousConfig)
	}

	if cfg.StaleTargetPolicy != "" && cfg.StaleTargetPolicy != StaleTargetRefuse && cfg.StaleTargetPolicy != StaleTargetAttempt {
		return nil, fmt.Errorf("newmanager: invalid StaleTargetPolicy: %w", ErrIncompleteConfig)
	}

	// One source either way: a host that wired the every-session driver gets
	// the static source built around it here, so no verb downstream has to ask
	// which of the two fields was set.
	drivers := cfg.TurnDrivers
	if drivers == nil {
		drivers = staticTurnDrivers{driver: cfg.TurnDriver}
	}

	// The fence is a capability found on the repository the host already
	// wired, never a Config field (the Config rule above Characters).
	fenced, _ := cfg.Encounters.(FencedEncounterRepository)
	// Appending is a refinement of the fence, found the same way: a host
	// that has it saves the record as segments rather than whole.
	appending, _ := cfg.Encounters.(AppendingEncounterRepository)
	// Pieces refines appending the same way: a host that has it stores the
	// rest as pieces and is sent only the ones that moved.
	pieces, _ := cfg.Encounters.(PiecesEncounterRepository)
	current, _ := cfg.Encounters.(CurrentEncounterReader)
	var pending *pendingWrites
	if fenced != nil {
		pending = newPendingWrites()
	}
	// The site piece is a capability of the same repository, found the same
	// way (sites.go); the provider is optional with the in-process default.
	siteStore, _ := cfg.Encounters.(SiteRepository)
	var sites encounter.SiteProvider = encounter.DefaultSites()
	if cfg.Sites != nil {
		sites = cfg.Sites
	}
	// The resident copy needs the fence (the version it is checked against)
	// and the version reader, both found on the repository the host wired.
	var versions CheckpointVersionReader
	if fenced != nil {
		versions, _ = cfg.Encounters.(CheckpointVersionReader)
	}
	residency := cfg.Residency
	if residency == nil {
		residency = NewResidency(nil)
	}

	return &Manager{
		logger:            cfg.Logger,
		staleTargetPolicy: cfg.StaleTargetPolicy,
		statusesLive:      true, // FLIP TRIAL: switch on by default (cfg.StatusesLive ignored)
		worldStatuses:     worldStatusesOrRun(cfg),
		sessions:          cfg.Sessions,
		locker:            cfg.Locker,
		continuations:     cfg.Continuations,
		characterConfig:   cfg.CharacterConfig,
		encounters:        cfg.Encounters,
		fenced:            fenced,
		appending:         appending,
		pieces:            pieces,
		current:           current,
		pending:           pending,
		sites:             sites,
		siteStore:         siteStore,
		versions:          versions,
		residency:         residency,
		observer:          cfg.ResidencyObserver,
		staged:            &stagedResidents{},
		characters:        cfg.Characters,
		seats:             cfg.Seats,
		record:            cfg.Record,
		acts:              cfg.Acts,
		dice:              cfg.Dice,
		turnDrivers:       drivers,
		presentationIDs:   cfg.PresentationIDs,
		targetPreflight:   buildTargetPreflight,
	}, nil
}

// resolveTurnDriver asks the host which driver serves one session, and wraps
// it in the seam the composition speaks.
//
// Called once per verb by [Manager.openForWrite] for a write, or by
// [Manager.loadWorld] or [Manager.loadCurrent] for a read. All
// capabilities inside one call see the same driver.
//
// FAIL CLOSED, BOTH WAYS. A source that errors fails the verb with its own
// error wrapped — never a fallback to the reference driver, which would answer
// a monster's turn with somebody else's brain and read as a design choice. A
// source that reports success and hands over nothing has broken its contract,
// and is refused here rather than wrapped into a seam that would panic several
// frames later, in the middle of somebody's turn.
func (m *Manager) resolveTurnDriver(ctx context.Context, sessionID string) (encounter.Driver, error) {
	driver, err := m.turnDrivers.DriverFor(ctx, sessionID)
	if err != nil {
		return nil, fmt.Errorf("turn driver for session %q: %w", sessionID, err)
	}
	if driver == nil {
		return nil, fmt.Errorf("session %q: %w", sessionID, ErrNoTurnDriver)
	}

	// [Driver] is recognized as the encounter's ordinary behavior marker.
	// Canonical configuration, progress and selected-row arithmetic stay below
	// the host-facing twin; the write scope supplies shared dice and compulsion
	// precedence. Custom drivers retain their projection seam.
	return encounterDriverFor(driver), nil
}

// encounterDice is this session's shared randomness in the shape the
// composition takes.
//
// ONE SOURCE, ONE ADAPTER SHAPE, A FRESH VALUE PER ASK. [diceSeam] remembers
// the first error its caller threw away, which is initiative's need and
// nobody else's; a value shared between the initiative order and a creature's
// table would carry one's failure into the other's account of itself. What is
// shared is the host's Roller underneath, which is the thing that has to be
// shared for a run to replay.
func (m *Manager) encounterDice() *diceSeam {
	return &diceSeam{roller: m.dice}
}

// log is the host's logger, or one that drops everything.
func (m *Manager) log() *slog.Logger {
	if m.logger == nil {
		return slog.New(slog.DiscardHandler)
	}

	return m.logger
}
