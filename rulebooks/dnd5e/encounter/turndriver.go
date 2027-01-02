// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// Driver decides what a member with no player does when it is given time:
// its turn in a fight, or a round of the world (worldtime.go).
//
// # ONE SEAM, CONSULTED ON BOTH CLOCKS (rpg-project#465, ADR-0043 amended)
//
// There were two. `Decider` answered "what does an unplayed member do" in
// free roam with a vocabulary of two words — move to a cell, or hold — and
// this interface answered a turn's own questions, attacking, targeting and
// the action economy. The ADR's reason for keeping them apart was exactly
// that thinness: "Decider's Intent vocabulary answers WHERE TO BE, and a turn
// asks a different question".
//
// That reason has lapsed, because Decider is deleted. A creature's policy is
// its authored table now (table.go), the same table on both clocks, and the
// only difference between having a turn and having a round of the world is
// the budget in the view. Two seams would be two places for one policy to be
// consulted, which is the drift this rename ends.
//
// # Required, never defaulted
//
// A member the clock lands on with no driver stalls the ENTIRE bubble,
// forever, for every member in it — the exact defect rpg-toolkit#1162 exists
// to close. So it is required at construction like Standing, Sight and
// Initiative, and for the identical reason: a nil answer here would be this
// module guessing a rule instead of asking for one.
//
// # One capability, not one per member
//
// The same driver instance answers for every unplayed member the clock lands
// on, keying its own decision off View.Self and whatever View tells it.
// [TableDriver] reads [MonsterView.Table], which this composition no longer
// fills (rpg-toolkit#3120); nothing yet requires a second capability shape at
// this seam.
type Driver interface {
	// Act decides what a member with no player does with its time, given
	// everything this composition is willing to tell it about its own
	// situation (view) — or returns an error that aborts the caller's whole
	// verb: see EndTurn, form and [Encounter.wake], all of which
	// consult this synchronously and persist nothing until the caller's own
	// commit, so a driver failure here costs nothing but the retry.
	//
	// A Go error here is a DRIVER MALFUNCTION — compare [ErrBadIntent],
	// which a syntactically valid but unexecutable TurnIntent earns
	// instead, and which does NOT abort the caller (see
	// [Encounter.driveMonsterTurns]).
	//
	// A PROBLEM THAT WOULD REPEAT IS NOT AN ERROR (Kirk's ruling 26a,
	// stand.go). A driver that knows it cannot work this creature's turn out
	// and would fail the same way every time it is asked returns the stand
	// instead: a [Pass] naming Cause, Why (the table's sentence) and
	// Diagnostic (the host's). Returning an error for it would fail every
	// retry and wedge the fight. A fault — a store that cannot be read, no
	// dice — is still an error, and still fails the verb.
	Act(view MonsterView) (Decision, error)
}

// Decision is what a [Driver] answers with: the intent, and the roll that
// chose it when one was rolled.
//
// THE PICK TRAVELS SO THE ENCOUNTER CAN NARRATE IT. A driver that rolled a
// creature's table knows the whole arithmetic — every eligible entry, its
// authored weight, the temperament's factor, the face — and the encounter
// owns the story log. Returning the numbers rather than appending the beat
// keeps the driver a decision and not a writer, which is what lets a test
// drive one with no log at all.
//
// A NIL PICK IS A DECISION NOBODY ROLLED, and says so by being nil:
// [PassDriver] and the compelled-turn driver both answer that way, and the
// encounter appends no answer beat for them. It is not "the pick was lost".
type Decision struct {
	// Intent is what this member does.
	Intent TurnIntent

	// Pick is the roll that chose it, or nil when nothing was rolled.
	Pick *Pick
}

type MonsterView struct {
	// HitPoints and MaxHitPoints are this member's own hit points now and at
	// most, its [Sheets] answer of the moment this view was built
	// ([SheetFacts.HitPoints]), on either clock: they are not part of a turn's
	// economy. A `hit_points` row reads both through [Facts].
	HitPoints    int
	MaxHitPoints int

	// Self is who this view is for.
	Self MemberID

	// Key is the table key this turn rolls (rpg-project#766 S4): empty for
	// `time`, the creature's turn; an authored key (`alert`, `march`) when
	// the state its machine stands in picks one ([Encounter.runPick]).
	Key AnswerKey

	// Position is where this member stands, DUNGEON-ABSOLUTE — the same
	// frame every SeenMember.Position and every Move path cell speaks.
	Position spatial.Position

	// Actions are what this member can attack with — its [Sheets] answer
	// of the moment this view was built ([SheetFacts.Actions]), verbatim.
	// An [Attack] intent must name one of these.
	Actions []ActionView

	// Targeting is this member's target-selection strategy, in the
	// rulebook's own words — its [Sheets] answer of the moment this view
	// was built ([SheetFacts.Targeting]). Opaque here (C1): a
	// driver that cares what "closest" means already knows, because the
	// rulebook that authored the string is the one reading it.
	Targeting string

	// Table is RETIRED (rpg-toolkit#3120): this composition never fills it.
	// A member holds no table of its own — its policy is its behaviors — so
	// the view a driver is handed carries an empty table. [TableDriver]
	// still reads it; removing the field and that driver is a separate
	// decision.
	Table Table

	// Temper is the temperament loading this member's die — the word it goes
	// by and the percent profile that word means. The zero value is a
	// soldier, which is every factor 100.
	//
	// ALREADY DEALT. A faction's authored mix is resolved once, at Join,
	// through the world's dice with the faction as the die's entity; what a
	// driver sees is the word this member came out as.
	Temper Temper

	// Deeds is every deed this member holds that was done TO IT, decoded
	// from Holdings below — what a `when: { attacked: { within: N } }`
	// condition reads. Projected here rather than left to the driver so the
	// deeds channel's payload shape stays this module's business (C1) and
	// every driver ages a deed the same way.
	Deeds []HeldDeed

	// AllyDeeds and OwnDeeds are the two readings beside Deeds
	// (rpg-toolkit#1883): the blows that landed on this member's own side,
	// and the deeds this member did. A `when` asks for one of the three by
	// scope, so all three travel together — a driver handed only Deeds could
	// answer `on: ally` or `as: actor` with an empty list, which reads as
	// "nothing happened" rather than "this projection did not fill it".
	AllyDeeds []HeldDeed
	OwnDeeds  []HeldDeed

	// Sounds is every sound this member holds — a kind, a place and when,
	// never a maker (rpg-project#569 R4) — decoded from Holdings below, for
	// Deeds' reason: the sounds channel's payload stays this module's
	// business, and `heard` and the `sound` selector read the same list.
	Sounds []Sound

	// Known is every fact id this member knows, sorted — what a
	// `when: { fact }` condition reads (R6). Not on Holdings: knowledge of a
	// fact is the run's journal, folded per member, and this is that fold.
	Known []string

	// Holdings is everything this member holds, on every channel, as values
	// — the raw testimony Seen and Remembered are decoded from, plus what
	// they drop (a deeds-channel holding, for one). A mind that reads
	// testimony itself reads it here; the store stays the encounter's
	// (rule A1), and nothing on this slice reaches it.
	//
	// STORED FORM, NOT DELIVERED FORM: a sight payload here carries the
	// statuses the creature saw ([SightTestimony.Statuses]), which this
	// module strips from every payload it hands a host to relay. These are
	// for the mind; a host must never forward them to a client.
	Holdings []perception.Holding

	// At is the clock's high-water when this view was built: the stamp a
	// mind subtracts each holding's Confirmed from to age it. The holdings
	// above were landed on this same CLOCK, not at this same MOMENT — a
	// holding is stamped when it happened and never restamped, so a
	// round-one deed reads as two units old in a round-three view. A sight
	// MEMORY is stamped with the last look its subject was still in view at,
	// even when that look did not include the watcher, because a watcher a
	// look leaves out saw nothing change (rpg-project#762,
	// [Encounter.reconfirm]); a CURRENT sighting's Confirmed may be older
	// than At, and it is still perceived now.
	At uint64

	// Seen are the OTHER members this monster currently, actively holds
	// sight intel on — Status == [intel.Current] only. Current sight keeps
	// its existing standing, reach, and reach-aware path meaning. Held
	// testimony never appears here: held known positions project separately
	// into Remembered, while held unknown locations are not actionable.
	Seen []SeenMember

	// Remembered are the OTHER members this monster knows only through its own
	// held sight testimony (Status == [intel.Held]). These are plain knowledge
	// data: they are never attackable, contain no standing or reach fact, and
	// never expose the subject's concealed current position. Position and Path
	// are the remembered cell and an exact-cell route to that cell, if one is
	// reachable through this composition's geometry. Held unknown testimony
	// persists in Intel but produces no entry. The view is rebuilt after each
	// driven move, so new current sight is available on the next Act call and a
	// visible-first driver can interrupt remembered pursuit immediately.
	Remembered []RememberedMember

	// Lost are the OTHER members this monster held as remembered and then
	// went looking for: it stood on the remembered cell, or found no route
	// to it, and they were not there (rpg-project#668 R3). Never in Seen or
	// Remembered at the same time. What `search` walks on from.
	Lost []LostMember

	// Budget is what remains of this member's turn.
	Budget TurnBudget

	// SpeedFeet is this monster's sheet speed, asked when the view is built
	// ([SheetFacts.SpeedFeet]): what a `dash` ADDS to the turn's movement
	// (rpg-project#671, RAW Dash). The facts that say what a run buys, the
	// cut the driver makes, and the charge the encounter takes all read this
	// one number. Zero, a hand-built view's value, is a run that buys nothing.
	SpeedFeet int

	// CannotMove is the sheet's [SheetFacts.CannotMove], asked when the view
	// is built: the names of what holds this member so that it cannot move
	// under its own power, empty when it may move. A driver may read it to
	// choose something else; one that picks a [Move] or a [Routed] walk of
	// any kind, own or compelled, anyway does not walk — the member stays where it is, a stayed beat says
	// why, and its turn ends (rpg-project#990).
	CannotMove []string

	// Statuses is what a `status` word reads of the member: the sheet's [SheetFacts.Statuses] and its [SheetFacts.HeldStatuses] (rpg-project#1654), asked when the view is
	// built: the site statuses this member itself holds, empty when none. A
	// table's `status` condition reads it through [Facts.Statuses].
	Statuses []string

	// Abilities is what this member can use on its turn, beyond its attacks:
	// its sheet's [SheetFacts.Abilities], asked when the view was built, with
	// each [AbilityView.Payable] made true only when the whole ask can be
	// carried out (rpg-toolkit ADR-0051). Nil, not empty, for a member whose
	// sheet lists none.
	//
	// PAYABLE HERE IS THE SHEET'S AND A TURN AND A WIRED [Activator]: false
	// for every ability on the world clock, where a round carries no action
	// economy at all, and false for every ability when no Activator is wired,
	// because nobody could run it.
	Abilities []AbilityView

	// Clock is which clock this time is on — [ClockTurn] for a turn in a
	// fight, [ClockWorld] for a round of the world — set where the view is
	// asked for ([Encounter.runIntents]). What it decides is whether a run
	// still has its action to spend ([factsFromView]): on a turn only while
	// the swing is unspent, on the world clock always, since there is no swing
	// there to forfeit.
	Clock ClockKind

	// Round is the fight's own round counter (see play/clock's Turn.Round),
	// carried through so a driver that wants to vary behaviour by round — a
	// monster that flees only after round 2, say — has the fact without
	// this composition growing a second capability to answer it.
	Round int

	// Dwelling is whether this member stands out a patrol waypoint's wait now
	// (dwell.go, rpg-project#624): it arrived on the waypoint and its turns
	// there are not spent. The table driver's patrol row holds while it is
	// true; nothing else reads it.
	Dwelling bool

	// Threats is, for every opposed member this monster holds placed — in
	// sight and standing, or remembered — where it could strike from on its
	// next turn ([ThreatZone], rpg-project#671). Filled ONLY when this
	// monster's `time` table names a `threat` condition somewhere, because
	// it costs a flood per foe and nothing else reads it; nil otherwise.
	Threats []ThreatZone
}

// BehaviorRouteDriver is an optional promise by a Driver wrapping canonical
// behavior. Return true only when the wrapper and anything it calls need no
// remembered paths beyond those the member's behavior tables can read.
// Other drivers retain the existing view-wide route projection.
type BehaviorRouteDriver interface {
	Driver
	UsesOnlyBehaviorRoutes() bool
}

// RememberedMember is one other member's last-known position, projected from
// this monster's own held sight testimony. It is stale knowledge only: the
// entry cannot be used as an attack target and carries no hidden standing or
// reach fact. Path is an exact-cell route from the monster's position to the
// remembered cell, excluding the starting cell and including the destination;
// it is empty when that cell is unreachable (or already occupied by the
// monster).
type RememberedMember struct {
	// ID is the remembered member's identifier.
	ID MemberID

	// Kind is whether the remembered member is a player or monster.
	Kind MemberKind

	// Opposed is whether the stance graph puts this remembered member on the
	// other side right now — [SeenMember.Opposed]'s twin, and the fact
	// `enemy: remembered` reads.
	//
	// ASKED NOW, NOT REMEMBERED. Where the member stands is stale by
	// definition; whose side they are on is the graph's answer at this
	// instant, because a truce made while the goblin was not looking is
	// still a truce.
	Opposed bool

	// Allied is whether this remembered member is on a side this monster's
	// own faction is allied with — [SeenMember.Allied]'s twin, asked now for
	// Opposed's reason, and what `ally` follows when nobody allied is in
	// sight (rpg-project#717).
	Allied bool

	// Position is the remembered, possibly stale, DUNGEON-ABSOLUTE cell.
	Position spatial.Position

	// DistanceCells is the grid distance from the monster's own current cell to
	// the remembered cell.
	DistanceCells float64

	// Path is the exact-cell shortest route to Position. It contains no live
	// standing or reach information and is nil when Position is unreachable,
	// and may be nil for a canonical driver when no row can read this route.
	// An enemy selector needs no path to a neutral memory. A member with
	// no authored behavior keeps routes for its opaque host driver.
	Path []spatial.Position

	// ReachTail is how many of Path's LAST cells a walk may leave untaken and
	// still end with Position inside the reach of one of this monster's own
	// actions (rpg-project#671): the route walks onto the remembered cell,
	// and reach stops short of it. len(Path) when the monster already stands
	// in reach. So `len(Path) - ReachTail` is the walk that brings the
	// memory into reach, which is what `enemy: walk | dash | far` measure.
	//
	// ZERO, A HAND-BUILT VIEW'S VALUE, READS AS THE WHOLE PATH: the
	// conservative answer, never a reach the monster does not have.
	ReachTail int
}

// ThreatZone is where one opposed member this monster holds placed could
// strike from on ITS next turn (rpg-project#671, R18): every cell within its
// reach of a cell it can walk to (Walk), and of a cell only a dash brings it
// to (Dash, excluding Walk's cells). Measured from where this monster
// BELIEVES it stands — its current sighting or its memory, never a live read
// — through this composition's own walls, at that member's sheet speed, and
// with its longest-reaching action as its reach. What `threat:` reads off a
// row's landing cell ([factsFromView]).
//
// CELLS, NOT A FUNCTION, for [MonsterView]'s reason: a view stays data. Both
// lists are in scan order (X, then Y) so the same view is the same bytes.
type ThreatZone struct {
	// Member is the opposed member this zone is about.
	Member MemberID

	// Walk is every cell that member could strike on its next turn with a
	// walk and its swing.
	Walk []spatial.Position

	// Dash is every cell it could strike only after a dash: inside the dash
	// reach and not in Walk.
	Dash []spatial.Position
}

// LostMember is one member this monster lost: its own testimony, marked lost,
// and the trail a search walks from it.
type LostMember struct {
	// ID is the lost member's identifier.
	ID MemberID

	// Opposed is the stance graph's answer now, [RememberedMember.Opposed]'s
	// twin: `enemy: lost` reads only an opposed one.
	Opposed bool

	// Position is the cell the monster last saw them on, DUNGEON-ABSOLUTE.
	Position spatial.Position

	// DistanceCells is the grid distance from the monster's own cell to
	// Position, which is how the nearest lost member is chosen.
	DistanceCells float64

	// Trails is, for every heading word a `search` may name, the straight
	// line of cells walked on from Position along that heading, nearest
	// first, ending where the next cell along it cannot be stepped to
	// (rpg-project#668 R4, rpg-project#679 R10). Each word reads the
	// testimony ([searchHeadings]): `went` the subject's last seen step,
	// `faced` its seen facing, `left` and `right` a quarter turn off the
	// held one, each falling back to the monster's own facing when the
	// testimony holds nothing. A trail is empty when its very first step is
	// blocked. A `search: { distance: N, heading: H }` walks to the Nth cell
	// of Trails[H], or its last.
	Trails map[SearchHeading][]spatial.Position
}

// SeenMember is one other member this monster currently holds active sight
// intel on, projected for a turn's own questions.
type SeenMember struct {
	// ID is the seen member's identifier.
	ID MemberID

	// Kind is whether they are a player or a monster.
	Kind MemberKind

	// Opposed is whether the stance graph puts this sighting on the other
	// side right now — `opposed(self, them)`, projected onto what this
	// member can see (design §2).
	//
	// PROJECTED, NOT DERIVED BY THE DRIVER. A driver has no graph to ask and
	// must not get one: opposition is a fact about factions and dispositions
	// that only the encounter holds, and a driver reading kinds instead
	// would make every monster hostile to every player forever — which is
	// exactly what kept the neutral front-room goblin from being possible.
	//
	// False for a member in no faction, a world NPC included: "nobody is
	// against them" is the honest answer, and it is what makes a table's
	// `enemy: none` true in a room full of vendors.
	Opposed bool

	// Allied is whether the stance graph puts this sighting on a side this
	// monster's own faction is ALLIED WITH, through a disposition
	// ([Encounter.alliedAcross], rpg-project#717): what `ally` names. Its
	// own faction's members are kin, not allies, so a turned captain follows
	// the party and not the next guard. Projected for Opposed's reason: a
	// driver has no graph to ask.
	//
	// AN ALLY IS NEVER IN REACH. Its InReach is empty and its Path ends
	// beside it, because a mind is never handed an ally to strike and
	// following is walking up to somebody, not into range of them.
	Allied bool

	// Standing is false when this composition's last standing consult found
	// them down (see [Standing]) — a driver should not target a body, and
	// [Encounter.driveMonsterTurns] refuses an Attack naming one
	// ([ErrBadIntent]).
	Standing bool

	// Position is where they were last actively sighted, DUNGEON-ABSOLUTE.
	Position spatial.Position

	// DistanceCells is the grid distance from this monster's OWN position
	// to this sighting, in CELLS — the same unit [Encounter.Distance]
	// answers in, computed once so a driver never needs to ask the
	// encounter for it directly.
	DistanceCells float64

	// InReach maps each of THIS MONSTER'S OWN action refs (see
	// [MonsterView.Actions]) to whether this sighting is within that
	// action's reach right now — precomputed so a driver never converts
	// feet to cells itself (see [ActionView.RangeFeet]'s doc for why that
	// conversion belongs here, once, rather than on every driver).
	InReach map[core.Ref]bool

	// Path is the shortest route from this monster's OWN position toward
	// this sighting, computed against this composition's own walls, doors
	// and floor — the same geometry [Encounter.Step] enforces —
	// DUNGEON-ABSOLUTE, first element the first step to take.
	//
	// ENDS ON THE NEAREST CELL (to this member's own position — the fewest
	// steps, never one more than necessary) FROM WHICH THIS SIGHTING IS
	// WITHIN REACH of this member's own longest-reaching action (Kirk,
	// rpg-project#254 review): NEVER the sighting's own occupied cell, and
	// never farther than the shortest route needs. A driver moving along
	// Path therefore never has to separately check InReach before issuing
	// a Move — Path itself already stops exactly where InReach would turn
	// true. Empty in three cases a caller does not need to tell apart: no
	// walkable route exists, this member is already within reach without
	// moving at all (Distance already <= its own best reach), or the
	// member's canonical behavior tables have no row that reads a route
	// ([memberRecord.behaviorRoutes], rpg-project#879 S3). A member with
	// no authored behavior always gets it.
	//
	// DATA, NOT A LIVE CAPABILITY (supersedes an earlier closure-based
	// design this PR shipped and walked back): MonsterView must stay
	// loggable, replayable and fixture-buildable (rpg-project#235's Debug
	// Feed journey; the monster-ai brainstorm's "perception is data, the
	// decision layer never reaches live state") — a func field breaks all
	// three. Computed once per Seen member, per Act call, for a table that
	// can read it — ONE BFS PER SIGHTING, not one for the chosen target
	// alone; noted here as the acknowledged cost of keeping this a plain
	// value rather than a lazy callback.
	Path []spatial.Position

	// AwayPath is one step that puts more of the board between this member
	// and the seen one — the encounter's own routeAway answer, budget one
	// cell — or nil when every step leads closer or nowhere. A driver that
	// keeps its distance reads it rather than reaching for the canvas
	// (rule A2): fleeing into a corner is not fleeing, and the board is
	// what knows where the corners are. Nil, like Path, when none of the
	// member's canonical behavior tables reads a route; no authored behavior
	// keeps all routes.
	AwayPath []spatial.Position
}

// AbilityView is one ability a driver may name in an [Activate] intent: a copy
// of the sheet's [AbilityFacts], with [AbilityView.Payable] already judged
// against the clock and the host (see [MonsterView.Abilities]).
type AbilityView struct {
	// Word is the ability as an author writes it in a row; an [Activate]
	// intent names it.
	Word string
	// Name is how the story names it.
	Name string
	// Payable is whether activating it can be asked right now.
	Payable bool
}

// TurnBudget is what remains of a member's turn, as a [Driver] sees it.
//
// ONLY MOVEMENT IS THIS MODULE'S. The two counts of the economy are the
// creature's sheet's ([SheetFacts.Turn], rpg-project#1131): they are read each
// time a view is built and are never counted down here.
type TurnBudget struct {
	// AttacksLeft is how many actions this member can still pay for this turn,
	// read from its sheet as this view was built ([SheetFacts.Turn]; one when
	// the sheet keeps no account). Zero on the world clock, where a round
	// carries no action economy at all. An [Attack] intent needs one.
	AttacksLeft int

	// MovementFeet is how much further this member may move this turn, in
	// FEET (Kirk, rpg-project#254 review — see [ActionView.RangeFeet]'s doc
	// for the feet/cells split) — the sheet's [SheetFacts.SpeedFeet] asked at
	// the start of the turn, decremented by 5 feet per cell as [Move]
	// intents execute. Once handed to the turn it is the turn's own value.
	MovementFeet int

	// BonusActions is how many bonus actions this member can still pay for this
	// turn, read from its sheet as this view was built ([SheetFacts.Turn]; one
	// when the sheet keeps no account). Zero on the world clock.
	//
	// The one thing that asks for one is the composition's own Disengage before
	// a walk out of a hostile's reach, for a member whose sheet says
	// [SheetFacts.BonusDisengage]; the host's [Disengager] spends it, on the
	// sheet. A driver does not spend it and there is no intent that does; it is
	// on the view so a driver can see what is left.
	BonusActions int
}

// TurnIntent is a sealed vocabulary (unexported marker method) — a
// [Driver]'s decision for one Act call.
//
// NAMED FOR THE TURN AND USED ON BOTH CLOCKS. It was one of two vocabularies:
// the retired Decider's Intent said WHERE TO BE in free roam and this one said
// what a turn does. It is deleted (rpg-project#465) and this vocabulary is now
// the only one — a world round is a turn's worth of doing with no attack in
// the budget, so it needed no words of its own. The name is kept because
// renaming a sealed vocabulary every caller switches on buys nothing.
//
// FIVE CASES, following this repo's practice for sealed vocabularies at
// this seam (ADR-0038's rule for Gather | Pose | Request | Done): Pass,
// Attack, Move, Routed, Activate. The doc here used to say three and that a
// fourth "should probably earn its own ADR rather than being added quietly".
// It did: [Routed] arrived with Command, and the design that argues for it is
// the ADR (rpg-project, ideas/spells/command). The fifth did too: [Activate]
// is argued in ADR-0051, and a sixth should expect the same.
type TurnIntent interface {
	isTurnIntent()
}

// Pass ends this member's turn immediately: the clock advances and a beat
// is recorded, with no other effect. Returned by a driver with nothing left
// to do — an empty [MonsterView.Seen], an exhausted [MonsterView.Budget], or
// simply a decision to do nothing — and the only intent [PassDriver] ever
// returns.
//
// A PASS THAT NAMES A CAUSE TRIED AND COULD NOT (rpg-toolkit#2001). The zero
// Pass is a creature with nothing to do, and the story says nothing more
// than that its turn ended. A Pass carrying a Cause is a word the driver
// carried out that turned out to need no doing — `toward` a creature already
// in reach — and the encounter tells it as a [BeatStayed] naming Cause and
// Why, so a reader can tell "it was already there" from "nobody asked it".
// Still the fourth case's sibling, not a fifth: the turn ends exactly as a
// zero Pass ends it.
type Pass struct {
	// Cause is the word that did nothing, as a [core.Ref] — the table's
	// `toward`, for the one driver that writes one today. Zero means a
	// silent pass; a non-zero Cause that is not a valid Ref is a malformed
	// intent and aborts the caller's verb with [ErrNoCause], as [Routed]'s
	// does.
	Cause core.Ref

	// Why is the sentence the stayed beat carries ("already in reach").
	// Read only when Cause is set.
	Why string

	// Diagnostic is the HOST's sentence for a stand the creature's turn could
	// not be worked out for (rpg-project#1949, Kirk's ruling 26a): what went
	// wrong, in the author's and the engine's own words — the member, the
	// table entry, the field. Why stays the table's, in plain words. It is
	// written to a record entry told to nobody ([BeatStandDiagnostic]), after
	// the stayed beat. A Diagnostic with no Cause or no Why is a stand the
	// table cannot be told, and aborts the verb with [ErrNoCause]. Empty for
	// every other pass.
	Diagnostic string

	// Loses names a member this creature REMEMBERED and went after, and found
	// nothing left to walk to: it stands on the remembered cell, or no route
	// reaches it (rpg-project#668 R3). The encounter turns the creature's own
	// held testimony of that member LOST — same cell, same heading, no
	// longer a place to go. A member it holds no remembered testimony of
	// (seen now, unknown, or never seen) is left alone. Empty for every
	// other pass.
	Loses MemberID
}

// isTurnIntent marks Pass as a TurnIntent.
func (Pass) isTurnIntent() {}

// Attack declares a strike against Target using Action — one of this
// member's own [ActionView.Ref] values, from [MonsterView.Actions].
//
// Refused with [ErrBadIntent] — the turn simply ends, see
// [Encounter.driveMonsterTurns] — unless: Target names a member currently in
// [MonsterView.Seen] AND [SeenMember.Standing]; Action names one of this
// member's own [MonsterView.Actions]; [SeenMember.InReach] says Target is in
// reach for Action; and [TurnBudget.AttacksLeft] (the sheet's actions left) is greater than zero.
//
// A REFUSED ATTACK IS TOLD, whoever drove it (rpg-toolkit#2000): the turn
// ends with a [BeatStayed] naming the reason — nobody named, no attack left,
// target not in sight, target down, target out of reach — because a turn
// that went from `answered … attack` straight to `turn-ended` could not be
// told apart from a creature that chose to stand. An empty Target is how a
// driver says its attack selected nobody.
type Attack struct {
	// Target is who this member is attacking.
	Target MemberID

	// Action is which of this member's own actions is doing the attacking.
	Action core.Ref
}

// isTurnIntent marks Attack as a TurnIntent.
func (Attack) isTurnIntent() {}

// Move declares a step-by-step path this member intends to walk this turn,
// cell by cell, DUNGEON-ABSOLUTE.
//
// Each cell executes exactly as [Encounter.Step] would for a player — the
// same refusals, the same walls, the same doors — via [Encounter.stepTo],
// and a step the canvas refuses simply stops the walk there, precisely as it
// would for a player mid-corridor: the turn does not end because of it, and
// whatever cells DID succeed are kept. One thing happens BEFORE the first
// step: the walk drops any tail its walker could not stop on — an ally's
// cell, or cells past one the step would refuse — so a path cut to a budget
// never leaves a creature standing on its friend ([Encounter.standableEnd],
// rpg-toolkit#2030). What DOES end the turn with
// [ErrBadIntent] is a Move this member cannot even afford: an empty Path, or
// one whose length in cells exceeds [TurnBudget.MovementFeet] converted via
// [CellsFromFeet] — a driver asking for more than its own budget allows is a
// bad decision, not a wall in the way.
type Move struct {
	// Path is the sequence of cells this member intends to step through, in
	// travel order.
	Path []spatial.Position

	// Target is the member this walk closes on, when it closes on one — the
	// table's `toward` a member. Optional: empty is a walk to a place, a
	// patrol leg. When set, a walk that finishes ends with the walker FACING
	// the target's cell as the walker holds it in [MonsterView.Seen] or
	// [MonsterView.Remembered] (rpg-project#582, design R13). It moves
	// nothing and changes no refusal.
	Target MemberID

	// Pause is the waypoint this walk is walking to and what its author
	// stated for the pause there (rpg-project#624), or nil. A walk that ENDS
	// standing on Pause.Cell pauses there ([WaypointPause]): it faces the
	// stated facing and stands out the stated wait. Any other end ignores it
	// (Kirk, 2026-10-19: the facing applies only while paused on the
	// waypoint). It moves nothing. A facing outside [0, 360) or a negative
	// wait is a malformed intent ([ErrBadIntent]).
	Pause *WaypointPause

	// Dash says this walk is a RUN (rpg-project#671, R17): the table's
	// `dash`, which spends the turn's swing for its movement twice over.
	// The encounter charges it before the first step
	// ([Encounter.refuseUnpaidDash]): on a turn the creature's sheet pays the
	// action, through the host's [Dasher], and the creature's speed is added to
	// the movement left; on the world clock there is no swing to forfeit and
	// nobody is asked. A run
	// after the swing is never offered ([behavior.Facts.CanDash]). So Path
	// may be up to the movement left plus the speed, in cells. Every step's beat names the cause
	// `encounter:table:dash`.
	Dash bool
}

// isTurnIntent marks Move as a TurnIntent.
func (Move) isTurnIntent() {}

// Routed asks the encounter to find the path and walk it, then end the turn.
// Where [Move] hands the encounter a path the driver already knows, Routed
// hands it a POLICY and an ANCHOR: "toward that member, as far as this turn's
// movement reaches." The encounter routes with the same [Encounter.Route]
// every directive uses, walks the cells one at a time through the same step
// every Move uses (so the walk provokes, pauses for a player's window, and
// resumes by [Encounter.Resume]), and ends the turn when the walk stops
// for any reason.
//
// TERMINAL because its customers are: a commanded creature's turn IS the
// walk, and a fleeing monster that stops running has nothing else to do with
// the turn. A driver that wants to walk and then act hands a path to [Move],
// as today.
//
// This is the fourth case the sealed vocabulary's doc said should earn its own
// ADR; the ADR is the Command design (rpg-project ideas/spells/command).
//
// Refused with [ErrBadIntent] — the turn simply ends, as [Pass] would — when
// Anchor names nobody on the map, or when neither (or both) of Anchor and
// AnchorAt is set. A Policy this composition does not carry out
// is [ErrUnsupportedPolicy] and a missing Cause is [ErrNoCause], and both of
// those abort the caller's verb rather than ending the turn: they are the
// malformed intent the `default` arm already treats that way, not a decision
// that cannot be carried out.
type Routed struct {
	// Policy is how the route is measured — [MoveToward] or [MoveAway].
	Policy MovePolicy

	// Anchor is the member the policy is measured from: the thing being
	// approached, or the thing being fled. Their cell is read off the canvas
	// at execution, not carried, for [Encounter.placementOf]'s reason.
	//
	// EXACTLY ONE OF Anchor AND AnchorAt. A Routed with both, or neither, is
	// a malformed intent ([ErrBadIntent]).
	Anchor MemberID

	// AnchorAt is a CELL the policy is measured from instead of a member —
	// what `toward: { at: [col, row] }` compiles to (rpg-project#465), the
	// waypoint a patrol knocked off its route goes back to, or where a heard
	// sound rang for
	// `toward: sound` and `away: sound` (rpg-project#569). Dungeon-absolute.
	// Toward it is an exact-cell walk; away from it is [MoveAway]'s own
	// answer, measured from the cell.
	//
	// A SECOND FIELD RATHER THAN A SECOND CASE, because nothing else about
	// the walk differs: the route, the budget, the step, the pause and the
	// terminal end are identical, and only WHERE the cell comes from
	// changes. A cell is not read off the canvas at execution for the reason
	// a member's is — it cannot move.
	AnchorAt *spatial.Position

	// Heard says AnchorAt is where a sound this walker HOLDS rang — what
	// `toward: sound` compiles to (rpg-project#569) — and so a TARGET, not a
	// place: a walk toward it ends facing that cell (rpg-toolkit#2076, design
	// R13), where a walk to an authored cell or a waypoint ends facing along
	// its last step. The cell is the sound's place in the walker's own
	// holdings ([MonsterView.Sounds]), never a live read of who made it.
	//
	// Only with AnchorAt: a Heard Routed that names a member is a malformed
	// intent ([ErrBadIntent]). Away from a sound faces nothing, as every
	// flight does.
	Heard bool

	// Cause is the effect that routed them, and it travels on every beat this
	// walk appends. REQUIRED ([ErrNoCause]), exactly as [DirectInput.Cause]
	// is and for the identical reason: a creature whose whole turn was spent
	// walking somewhere it did not choose, narrated with no cause, is an
	// observer being told it walked away of its own accord.
	//
	// It is why this walk carries a cause where a [Move] intent's does not.
	// A Move is the member's own decision; a Routed is somebody else's.
	Cause core.Ref

	// Pause is [Move.Pause] for a routed walk: the table driver's walk BACK
	// to a patrol's nearest waypoint carries that waypoint's facing, so a
	// creature that regains its route on a waypoint pauses there as the
	// author said. Nil for every other routed walk.
	Pause *WaypointPause

	// GivesUp names the member a SEARCH is looking for (rpg-project#668 R5):
	// when this walk has nowhere left to go — it already stands on AnchorAt,
	// or no route brings it nearer — or it ends standing on AnchorAt, the
	// walker's own testimony of GivesUp becomes unknown, and the search is
	// over. Only with AnchorAt and [MoveToward]; empty for every other
	// routed walk.
	GivesUp MemberID

	// Dash is [Move.Dash] for a routed walk — the table's `dash` at a cell,
	// a sound, or back to a route: the walk is routed for the added
	// movement the run buys, and costs what a dashing Move costs.
	Dash bool

	// Cornered is what the walker does when its route has no step — the
	// compulsion's own answer (rpg-project#1949, call 21b): [CorneredDodge]
	// or [CorneredStand]. The zero value stands, as every routed walk did
	// before it had an answer. See [CorneredAnswer] for what "cornered"
	// means and what a Dodge costs.
	Cornered CorneredAnswer

	// Kind is how this walk moves the body ([MoveKind]), and the zero value
	// is own: a table chase, a search, a patrol rejoin is the creature's own
	// walk however it was routed. Only a compulsion's intent (Command, the
	// session's compelled driver) names [MoveCompelled]. A turn walks on its
	// own legs, so [MoveDisplaced] is refused ([ErrBadMoveKind]). The kind
	// is never read off [Routed.Cause]: a cause names what moved the body,
	// not how.
	Kind MoveKind
}

// CorneredAnswer is what a [Routed] walker does when it is CORNERED: when it
// has movement to spend and its route still has no step, because no cell it
// can reach and stand on this turn is strictly farther from whom it flees
// ([MoveAway]) or nearer whom it approaches ([MoveToward]). A walker that gets
// ANY distance is not cornered, however short of its reach it stops (Kirk's
// 21x: ending farther away is enough for now).
//
// TWO EMPTY ROUTES ARE NOT CORNERED, and stand whatever the answer
// ([Encounter.whyStill]): a walker sent toward its anchor that is already
// beside it (or on its authored cell) has ARRIVED, and has obeyed; and a
// walker with no movement this turn (a speed of nothing: grappled,
// restrained) CANNOT MOVE. 2014's turned creature that is grappled tries to
// escape before it Dodges; that escape is a named gap, not built, and it
// stands. The answer is the compulsion's data, handed in by the host
// (rpg-project#1949, call 21b); this module decides only that the walker is
// cornered, because only the board knows the room.
type CorneredAnswer string

const (
	// CorneredStand stands: the stayed beat names the cause and the route's
	// own sentence, and the turn ends. The zero value answers the same.
	CorneredStand CorneredAnswer = "stand"

	// CorneredDodge takes the Dodge: on a turn the walker's sheet pays an
	// action for it through the host's [Dodger], ask, then spend, then tell,
	// as a run is paid through the [Dasher]; the stayed beat then says it
	// dodged. A Dodge the turn cannot pay for (no action left, or no Dodger
	// wired) is refused in words and the walker stands. On the world clock a
	// cornered walker stands whatever its answer: a round of the world carries
	// no action to pay with and no swing to dodge.
	CorneredDodge CorneredAnswer = "dodge"
)

// known is whether this composition carries the answer out.
func (c CorneredAnswer) known() bool {
	return c == "" || c == CorneredStand || c == CorneredDodge
}

// isTurnIntent marks Routed as a TurnIntent.
func (Routed) isTurnIntent() {}

// Activate asks the encounter to have the member USE A NAMED ABILITY, and
// then asks the driver again: it is NOT terminal, so one turn can use an
// ability and still swing (ADR-0051).
type Activate struct {
	// Ability is the ability's word, as [AbilityView.Word] gives it.
	Ability string
}

// isTurnIntent marks Activate as a TurnIntent.
func (Activate) isTurnIntent() {}

// PassDriver is a [Driver] that always passes — the same v1 answer every
// unplayed member's turn used to get automatically before this capability
// existed, now available as an explicit, reusable supply (rpg-toolkit#1167)
// rather than every caller hand-rolling one. A hosting seam with nothing
// smarter to offer yet — or a scene with no monsters at all — can supply
// this and get exactly the behaviour a fight had before a real driver
// (rulebooks/dnd5e/behavior's Basic, or a caller's own) existed.
type PassDriver struct{}

// Act always returns Pass and no pick: nothing was rolled, so there is
// nothing for the encounter to narrate.
func (PassDriver) Act(MonsterView) (Decision, error) {
	return Decision{Intent: Pass{}}, nil
}

// RefusingStriker is a Striker for construction-only worlds: an encounter
// built to hold members and geometry but never actually driven through a
// turn — rpg-api's placement probes, a template's own acceptance test, any
// scene a host constructs only to inspect. Calling Strike on one is a HOST
// BUG, not a legal outcome a caller should ever see recover: a driven turn
// that reaches this means some [Driver] decided to attack in a world with
// nothing that can carry it out, and the honest answer is a named error
// rather than a silently fabricated hit — the same reasoning [PassDriver]'s
// own doc gives for existing at all (rpg-toolkit#1167), one capability over.
type RefusingStriker struct{}

// Strike always fails with ErrRefusingStriker.
func (RefusingStriker) Strike(context.Context, *Encounter, MemberID, MemberID, core.Ref) error {
	return ErrRefusingStriker
}

// RefusingMover is a Mover for construction-only worlds — the exact twin of
// [RefusingStriker], and for the identical reason. A world built to hold
// members and geometry but never driven through a turn cannot walk anybody,
// so reaching this is a HOST BUG rather than a legal outcome.
type RefusingMover struct{}

// Move always fails with ErrRefusingMover.
func (RefusingMover) Move(context.Context, *Encounter, MoveStep) error {
	return ErrRefusingMover
}

// BoundaryKind names a temporal boundary a clock verb crossed.
//
// SIX KINDS: a turn's two edges ([TurnStarted], [TurnEnded]) and a fight's two
// edges ([CombatEnded], [CombatStarted]), which a clock verb crosses, and two
// that are not clock boundaries at all ([StatusLapsed], [MemberRelocated]).
// play/clock also
// reports RoundStarted, and this composition translates it to nothing — losing nothing,
// because clock.Turn.End increments the round BEFORE stamping the TurnStarted
// that follows a wrap. The round advancing is therefore already visible as a
// changed Round on the next turn boundary, and a second way to say it would be
// a second way to disagree.
//
// Nor is a round boundary merely unpublished-for-now. 5e measures durations in
// rounds and resolves every one of them on a turn — "until the start of your
// next turn", "at the end of its turn" — so the round is a COORDINATE rather
// than a trigger. Kirk ruled it 2026-08-27: "rage is from my turn to my turn.
// If I am last in initiative I keep rage until the end of my next turn. what
// would need round end?" Nothing did. The day something does, the kind arrives
// with its publisher and its first subscriber together.
//
// The WORLD's round is another matter, and it did arrive that way: a place
// that burns burns once each round of world time, so [WorldRoundPassed] is
// told with the host's burning place as its first subscriber. It is not a
// fight round's start or end.
type BoundaryKind string

const (
	// TurnStarted marks Subject's turn beginning.
	TurnStarted BoundaryKind = "turn_started"
	// TurnEnded marks Subject's turn ending.
	TurnEnded BoundaryKind = "turn_ended"

	// CombatEnded marks the fight Subject was in ending, by either cause.
	//
	// ONE PER MEMBER, unlike the turn kinds which are about one member by
	// nature. A fight ends once and ends for everybody it held, so this kind
	// arrives as a run of boundaries rather than a single one — see
	// combatEndBoundaries for why the fan-out lives in this module, and
	// dnd5e/events.CombatEndEvent for why a subject-less ending would expire
	// nothing at all.
	CombatEnded BoundaryKind = "combat_ended"

	// CombatStarted marks a fight Subject is in starting for them: the fight
	// formed with them in its order, or they joined one already under way
	// ([Encounter.Transfer] into the bubble). ONE PER MEMBER, like
	// [CombatEnded], and exactly once per member per fight; no start boundary
	// names a member outside the fight. At formation every member's start is announced
	// BEFORE the fight's first turn starts, so an effect that ends when its
	// holder's fight starts is gone before anybody acts (rpg-project#990).
	// Round is the fight's round at that moment.
	CombatStarted BoundaryKind = "combat_started"

	// StatusLapsed marks one status timer coming due, either by the world
	// reaching its deadline or by [Encounter.ScaleStatusLapse] leaving no
	// rounds. It names one holder, one application and one count.
	//
	// THIS IS NOT A ROUND BOUNDARY. Its Round is 0, because a world round
	// is not a fight round. A timer that came due on a world round carries
	// that round as WorldRound and arrives just before that round's
	// [WorldRoundPassed]; one [Encounter.ScaleStatusLapse] ended at once
	// carries none. A count held by an authored place names the place in
	// Place and has no Subject.
	StatusLapsed BoundaryKind = "status_lapsed"

	// WorldRoundPassed marks one round of world time passing: the world
	// clock's high-water reaching WorldRound. ONE PER ROUND RAISED, in order,
	// whatever raised it: a walk pacing, a fight round wrapping, a member
	// passing rounds, a rest's jump. Each round's timers that came due
	// ([StatusLapsed]) come just before it, so a host reads a round as "what
	// lapsed, then the round" and anything armed during the round is due a
	// later one. Every round raised in one verb step is in one Announce call,
	// even a long rest's, and the round is told when nothing is due.
	//
	// ABOUT NOBODY: its Subject is empty. It is not a fight round either:
	// its Round is 0.
	WorldRoundPassed BoundaryKind = "world_round_passed"

	// MemberRelocated marks Subject having been set down somewhere else
	// (rpg-project#1336), so the host can end what ends when its holder is
	// moved (a status that says `ends_on: relocated`, rpg-project#1335). ONE
	// PER MEMBER MOVED, in the order the moves were asked, all in one
	// Announce call. Announced by EVERY relocation, whoever asked for it: the
	// exported [Encounter.Relocate], a secret passage's grant. A relocation that is refused announces nothing.
	//
	// THIS IS NOT A ROUND BOUNDARY: its Round is 0. It is told before the
	// relocation's rounds are paid.
	//
	// THE COST: a relocation that paid no rounds reached no host before this;
	// now every relocation makes one Announce call. A host whose resolver does
	// not know the kind must pin both together.
	MemberRelocated BoundaryKind = "relocated"
)

// Boundary is one temporal boundary this composition crossed, in this
// composition's own vocabulary.
//
// A translation of [clock.Milestone] rather than a re-export of it, for the
// reason every other clock report here is translated: the leaf speaks
// core.EntityID and this module speaks MemberID, and a host must never come to
// name an inner type.
type Boundary struct {
	// Kind is which boundary was crossed.
	Kind BoundaryKind

	// Subject is who it is about. Empty only for [WorldRoundPassed], which
	// is about nobody, and for a [StatusLapsed] whose count a place holds
	// (Place). Every other kind is about somebody, [CombatEnded] included —
	// a fight ends for each of its members, and the only subscriber that
	// exists asks whether an ending is its own.
	Subject MemberID

	// Round is which round of the fight the boundary belongs to — for
	// [CombatEnded], the round it ended on; for a [StatusLapsed] whose holder
	// is in a fight, the fight's round its count came due on (its count runs
	// on that fight's rounds, status_lapse.go).
	//
	// A COORDINATE, and one that does not survive its fight: play/clock's
	// Turn.Dissolve sets the round back to zero, because round numbers are
	// per-fight and there is no session-global counter. Anything storing a
	// round to compare against a later one is only sound if it cannot outlive
	// the clock the number came from — which is what CombatEnded is for.
	Round int

	// Application is the application whose rounds are up: the host's id for
	// one status on one holder, as armed. Set for [StatusLapsed] only; empty
	// for every other kind.
	Application string
	// Count is the host's opaque count name, set for [StatusLapsed] only.
	// Empty on a lapse means the giving's own count.
	Count string
	// Cause is the host's optional explanation, set only on a [StatusLapsed]
	// announced immediately by [Encounter.ScaleStatusLapse].
	Cause string
	// WorldRound is the world round a [WorldRoundPassed] marks, and the round
	// a [StatusLapsed] on the world clock came due on. Zero for every other
	// kind, for a lapse whose holder's count ran on a fight's rounds (Round
	// says when), and for a lapse [Encounter.ScaleStatusLapse] announced at
	// once.
	WorldRound uint64
	// Place is the authored place ([PlaceInput]) holding the count a
	// [StatusLapsed] is about, when a place holds it; empty otherwise.
	Place string

	// Surprised says Subject entered this fight unaware: the formation's own
	// verdict ([FormInput.Surprised], [FormedBubble.Surprised]) carried to the
	// one boundary that is about how Subject entered. Set on a [CombatStarted]
	// at formation for each member the fight surprised; false for every other
	// member, for every other kind, and for a member who JOINED a fight under
	// way — surprise is decided once, when a fight forms (rpg-project#2066).
	//
	// What it MEANS to a creature (it cannot act, it has not yet acted) is the
	// rulebook's to say, by a status its subscriber gives; this module only
	// tells who it decided was unaware, so a subscriber need not read the
	// story's fight-started beat to learn it.
	Surprised bool
}

// Announcer publishes the composition's temporal boundaries as they happen.
//
// SUPPLIED, NEVER DEFAULTED (rpg-toolkit#1033), like every other
// rulebook-facing capability on this module and for the same reason: this
// module's go.mod cannot import the rulebook (C1), so it cannot know what a
// turn boundary MEANS to a status. What it can do is notice the boundary —
// which is its job, since "the composition is the first layer allowed to have
// an opinion about the game" — and hand it to something that can.
//
// # Why a capability rather than a return value
//
// This is the whole reason this type exists instead of another output field.
//
// [Encounter.EndTurn] drives every consecutive unplayed member forward inside
// one call (rpg-toolkit#1162), and those members ATTACK during the drive,
// through [Striker]. Boundaries merely returned and published afterwards would
// put every driven member's turn-start AFTER that member had already swung.
//
// Today that is invisible: nothing on a monster's sheet subscribes to a turn
// boundary. Which is exactly the shape of defect worth refusing to build —
// correct by coincidence, silent the moment the coincidence ends. So the
// boundary is announced AT the crossing, before the member the clock landed on
// acts, and an implementation gets the live *Encounter for the same reason
// Striker does.
//
// # Required, never defaulted
//
// A nil Announcer is not "boundaries are switched off". It is "every status
// scoped to a turn silently never expires" — which is the bug this capability
// was introduced to fix, and it went unnoticed for months precisely because
// nothing said anything. Refused at the door, exactly as [Driver],
// [Striker], Standing and Sight are.
type Announcer interface {
	// Announce publishes the boundaries of one operation, in the causal
	// order given, before the next member acts.
	//
	// An error here is an ANNOUNCER MALFUNCTION and aborts the caller's
	// whole verb, exactly as [Driver.Act] and [Striker.Strike] errors
	// do. Nothing is persisted until the caller's own commit, so a failure
	// costs the retry and nothing else.
	//
	// EXCEPT [ErrAnnouncePaused]: a hearing of crossed stopped to ask
	// somebody, and the Announcer holds that window and every crossing of
	// crossed after it. The encounter keeps a [PauseBoundary], the verb
	// succeeds with nothing after the crossing done, and every later
	// announcement waits on the pause. Once the window is answered (the
	// Announcer's held crossings heard), [Encounter.Resume] goes on: the
	// later announcements come here then, in order, never crossed again.
	Announce(ctx context.Context, enc *Encounter, crossed []Boundary) error
}

// RefusingAnnouncer is an Announcer for construction-only worlds — the exact
// twin of [RefusingStriker], and for the identical reason.
//
// A clock cannot advance on a world built only to be inspected: rpg-api's
// placement probes, a template's acceptance test, resolution's own reconstructed
// snapshot (which never calls EndTurn or form, so no boundary can be crossed
// inside one). Reaching this is therefore a HOST BUG.
//
// NOT A NO-OP, and the difference is the whole point. A silently-succeeding
// default would be indistinguishable from a boundary nobody published — which
// is the defect this capability exists to end. The test for an absent value is
// not "is it harmless" but "does it say what the author meant".
type RefusingAnnouncer struct{}

// Announce always fails with ErrRefusingAnnouncer.
func (RefusingAnnouncer) Announce(context.Context, *Encounter, []Boundary) error {
	return ErrRefusingAnnouncer
}

// Striker resolves and records one member's attack against another.
//
// SUPPLIED, NEVER DEFAULTED (rpg-toolkit#1033), for the same reason every
// other rulebook-facing capability on this module is: this module's go.mod
// cannot import the rulebook (C1), so it cannot roll to hit, apply damage,
// or decide what a "shortsword" is. What it CAN do is hand the capability
// everything it needs to decide for itself and act — including the live
// *Encounter, so a successful strike can call [Encounter.RecordTrain] itself,
// the same public verb any other caller uses to put a struck/missed beat in
// the story (and, through it, the same [Encounter.noticeDown] consult every
// other route to a beat already runs).
//
// REQUIRED AT CONSTRUCTION, exactly as [Driver] is and for the same
// reason (ADR-0043): a monster's driver can decide to attack the moment a
// fight forms, so an encounter that cannot resolve one would stall — or
// worse, silently drop the swing — before its caller does anything.
type Striker interface {
	// Strike resolves attacker's attack against target using action — one
	// of attacker's own [ActionView.Ref] values — and records the outcome
	// itself via [Encounter.RecordTrain]. Errors here are STRIKER MALFUNCTIONS
	// (a resolution failure, a corrupt sheet) and abort the caller's whole
	// verb exactly as a [Driver.Act] error does; a miss is not an
	// error — it is an ordinary [OutcomeMissed] recorded the same as a hit.
	Strike(ctx context.Context, enc *Encounter, attacker, target MemberID, action core.Ref) error
}

// Disengager makes one member Disengage as a bonus action — the ask the
// composition makes before a driven walk any step of which leaves the melee
// reach of a standing hostile, for a member whose sheet names a
// [SheetFacts.BonusDisengage] trait and whose turn still holds a bonus action
// (rpg-toolkit#2032).
//
// THE DECISION IS THE COMPOSITION'S, THE RULE IS THE SHEET'S. This module
// knows where everybody stands, so it decides when to ask; what is left of the
// turn is the sheet's ([SheetFacts.Turn]), and the sheet spends the bonus
// action in answering. It cannot import the rulebook (C1), so what
// "Disengaging" means — that a walk provokes no opportunity attack — is the
// implementation's to apply. A dnd5e host applies the existing Disengaging
// status to the member, the same one a player's Disengage applies; the
// walk that follows is then announced to the [Mover] exactly as before and the
// rules that react to it see the status. Nothing here changes provocation.
//
// THE IMPLEMENTATION RECORDS NOTHING. The composition tells the story itself,
// after a successful ask and before the walk: ONE [BeatActivated] beat whose
// actor is the member and whose ability is the sheet's BonusDisengage
// identity. An implementation that also recorded would tell it twice.
//
// OPTIONAL, unlike [Striker] and [Mover]. A nil Disengager skips the ask: no
// bonus action is spent, no beat is told, and the walk provokes exactly as any
// walk does. That is a true account of a host that never wired the trait — the
// creature walks without disengaging — not an invented answer.
type Disengager interface {
	// Disengage makes member Disengage. An error is a MALFUNCTION (a corrupt
	// or missing sheet) and aborts the caller's whole verb, as a [Striker]'s
	// does; the walk it was asked for does not happen.
	Disengage(ctx context.Context, enc *Encounter, member MemberID) error
}

// Dasher has one member's sheet pay for a run — the ask the composition makes
// when a driven creature's [Move] says [Move.Dash] on a turn and its sheet
// still has an action to pay with ([SheetFacts.Turn]).
//
// THE DECISION IS THE COMPOSITION'S, THE PRICE IS THE SHEET'S. This module
// knows the creature wants to run and judges it against what the sheet says is
// left; it cannot know what a run costs in the rules (C1), so the action is
// spent by the implementation, on the sheet, exactly as a [Disengager] spends
// the bonus action. The FEET stay this module's: the speed is added to the
// movement left here, once the ask has succeeded.
//
// ASK, THEN SPEND, THEN TELL. A Dasher that fails aborts the caller's whole
// verb with nothing added and nothing told.
//
// THE IMPLEMENTATION RECORDS NOTHING. The walk's steps name the run as their
// cause (`encounter:table:dash`); an implementation that also recorded would
// tell it twice.
//
// OPTIONAL, like [Disengager]. A nil Dasher refuses the run on a turn: a
// stayed beat names `encounter:table:dash` and says nobody can be paid for it,
// the creature does not run and its turn ends. A host that never wired the
// run has not spent an action, and this module will not invent that it did.
type Dasher interface {
	// Dash has member's sheet pay for a run. An error is a MALFUNCTION and
	// aborts the caller's whole verb, as a [Disengager]'s does.
	Dash(ctx context.Context, enc *Encounter, member MemberID) error
}

// Dodger has one member's sheet take the Dodge — the ask the composition makes
// when a compelled [Routed] walker is cornered and its answer is
// [CorneredDodge] (rpg-project#1949, call 21b), on a turn whose sheet still has
// an action to pay with ([SheetFacts.Turn]).
//
// THE DECISION IS THE COMPOSITION'S, THE PRICE AND THE STATUS ARE THE SHEET'S,
// as a [Dasher]'s are. This module knows the walker is cornered; it cannot
// know what a Dodge costs or what it does in the rules (C1), so the
// implementation spends the action and gives the dodging status, on the sheet.
//
// ASK, THEN SPEND, THEN TELL. A Dodger that fails aborts the caller's whole
// verb with nothing told. The implementation records nothing: the stayed beat
// says the walker dodged.
//
// OPTIONAL, like [Dasher]. A nil Dodger refuses the Dodge on a turn, in words,
// and the walker stands.
type Dodger interface {
	// Dodge has member's sheet take the Dodge. An error is a MALFUNCTION and
	// aborts the caller's whole verb, as a [Dasher]'s does.
	Dodge(ctx context.Context, enc *Encounter, member MemberID) error
}

// Activator has one member use a named ability and tells what it did.
//
// THE DECISION IS THE DRIVER'S, THE RULE AND THE PRICE ARE THE SHEET'S. This
// module knows a row named the ability and that the sheet said it could be
// paid for; it cannot know what the ability costs or does (C1). The
// implementation resolves it at the rules' one door, where the price is
// charged before anything lands.
//
// THE IMPLEMENTATION RECORDS, as a [Striker] does: this module cannot tell
// what an ability did, so the implementation tells it, by
// [Encounter.RecordActivation], with the beats a player's activation tells.
//
// OPTIONAL, like [Dasher], and not checked by [Capabilities.Validate]. With
// none wired no ability is ever payable in a driver's view, so no row that
// activates is on any table, and an [Activate] intent from any other driver
// ends the turn with a stayed beat that says nobody can run it.
type Activator interface {
	// Activate has member use the ability with that word. An error is a
	// MALFUNCTION and aborts the caller's whole verb, as a [Striker]'s does.
	Activate(ctx context.Context, enc *Encounter, member MemberID, ability string) error
}

// Mover announces one member's step before this composition takes it.
//
// THE SECOND CAPABILITY OF ITS KIND, and it exists because a step is not the
// inert thing it looks like. Something may be waiting to react to it: an
// opportunity attack when a mover leaves a threatened square, and — the test of
// whether this was built right — a trap, a hazard aura, a Sentinel feat, none
// of which need this module to learn anything new. This module cannot know any
// of that (C1), so it does what it does for [Striker]: hands over everything
// needed to decide, and takes the step afterwards.
//
// # Announce, THEN step
//
// The order is a contract, not an implementation detail. A reactor's swing is
// checked for reach against where the mover still IS; a composition that
// stepped first would hand the reaction a departed target, the strike would
// refuse as out of range, and the reaction would be lost. So Move is called
// with the mover still standing on From, and only then does the cell change.
//
// # Required at construction
//
// SUPPLIED, NEVER DEFAULTED (rpg-toolkit#1033), exactly as [Striker] and
// [Driver] are: an unplayed member's driver can decide to walk the moment a
// fight forms. A nil Mover is not "reactions are switched off" — it is every
// walk silently unobservable again, which is the state rpg-project#316 exists
// to end and precisely the shape [Announcer]'s doc warns about, one capability
// over. Refused at both doors (ErrNoMover).
type Mover interface {
	// Move announces one step and resolves whatever reacts to it, recording
	// any resulting beats itself via [Encounter.RecordTrain] — the same way
	// [Striker.Strike] records its own. What the step IS, including why it is
	// happening, is [MoveStep].
	//
	// Errors here are MOVER MALFUNCTIONS (a resolution failure, a corrupt
	// sheet) and abort the caller's whole verb exactly as a [Striker.Strike]
	// error does. A reaction that simply did not fire is not an error — it is
	// the ordinary case, and says so by returning nil having recorded
	// nothing.
	//
	// # One error is news instead: ErrStepPaused
	//
	// A reactor may be a PLAYER, who has to be asked. Returning a
	// [StepPausedError] (which wraps [ErrStepPaused]) says "somebody is being
	// asked about this step; do not take it yet". The composition then stops
	// the walk with the mover still standing on from, stores the rest of the
	// turn, narrates a [BeatWindowOpened] beat, and reports the turn as
	// paused rather than over — see [Encounter.Resume], which is the only
	// thing that starts it again.
	//
	// A Mover returning it must have recorded nothing for that step. It is
	// the one error that does not abort the caller's verb, and the reason it
	// travels as an error at all is that this interface has no other channel:
	// widening it would make every implementation and every construction site
	// carry a second return they never use.
	Move(ctx context.Context, enc *Encounter, step MoveStep) error
}

// MoveStep is one announced step: who, from where to where, and why.
//
// # The zero value is a walk somebody chose
//
// That is the whole reason this is a struct rather than more parameters, and
// the reason the field is a [MoveKind] whose zero value is own. Every field left
// unset describes the ordinary case — a creature walking of its own accord,
// which provokes opportunity attacks and has no cause to name. A [Mover] that
// reads a field nobody filled in gets the LEAST permissive answer, so nothing
// can switch a reaction off by forgetting something ("zero values tell the
// truth", and the inverse flag would have made forgetting into suppression).
type MoveStep struct {
	// Mover is who is stepping.
	Mover MemberID

	// From is where the mover STILL STANDS when this is called; To is where
	// this composition is about to put them. Both are dungeon-absolute, the
	// frame every position on this module already speaks.
	//
	// The order is a contract: announce, then step. See this interface's own
	// doc for what a composition that stepped first would break.
	From, To spatial.Position

	// Cause is the effect that moved this creature, when something did — a
	// directive from [Encounter.Direct]. The zero Ref means nobody moved
	// them; they walked.
	//
	// Opaque here, like every other [core.Ref] this composition carries (C1).
	// It is passed on so a [Mover] can attribute what it resolves — a
	// suppression the fold reads has to name what is suppressing it, and
	// "something" is not a name.
	Cause core.Ref

	// Kind is how the body moved ([MoveKind]): the zero value and [MoveOwn]
	// are a walk the creature chose, [MoveCompelled] its legs under an order,
	// [MoveDisplaced] a body moved without its legs. Only a displaced step
	// leaves nobody's reach by choice, so only [MoveKind.Displaced] may
	// switch a reaction off.
	//
	// It is a fact about the step, not an instruction. What a [Mover] does
	// with it is the rules layer's — today, seeding the movement chain with a
	// prevention source naming [MoveStep.Cause] for a displaced step so the
	// existing fold drops the triggers. This module cannot know that and does
	// not.
	Kind MoveKind
}
