// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

var (
	// ErrNilInput is returned when a verb is called with a nil input struct.
	ErrNilInput = errors.New("nil input")

	// ErrNilConfig is returned by NewManager when the config itself is nil.
	// Distinct from ErrIncompleteConfig: a nil config is a caller mistake at the
	// call site, while an incomplete one is an unfinished wiring decision.
	ErrNilConfig = errors.New("nil config")

	// ErrIncompleteConfig is returned by NewManager when a required repository
	// is absent. The wrapped message names which one.
	//
	// Named for the condition rather than the category of the missing thing: a
	// name like "missing repository" would be accurate only for as long as
	// every required dependency happens to be one, and renaming an exported
	// error later is a breaking change.
	//
	// Construction is total (S8): the manager refuses to exist rather than
	// discovering a nil dependency three verbs later, at which point the
	// failure surfaces as a panic in the middle of a player's turn instead of
	// at process start where a deployment can catch it.
	ErrIncompleteConfig = errors.New("incomplete config")

	// ErrAmbiguousConfig is returned by NewManager when one question has been
	// answered twice — today, when both Config.TurnDriver and
	// Config.TurnDrivers are wired. The wrapped message names which pair.
	//
	// Distinct from ErrIncompleteConfig for the reason that one is distinct
	// from ErrNilConfig: the three send whoever reads them to different work.
	// A nil config is a mistake at the call site, an incomplete one is wiring
	// somebody has not finished, and an ambiguous one is wiring somebody
	// finished twice — where the fix is to delete a line rather than add one.
	//
	// Refusing rather than picking is the whole point. A precedence rule would
	// leave a host watching the driver it did not mean to wire take every turn
	// in the process, with nothing anywhere saying which one won.
	ErrAmbiguousConfig = errors.New("ambiguous config")

	// ErrNoTurnDriver is returned when a host's TurnDriverSource reports
	// success for a session and hands over no driver.
	//
	// A broken contract on the host's side, named as one: ErrBadRepository's
	// case, one capability over. It is refused at the point of resolution
	// because the alternative is a nil inside the seam that translates a
	// driver's answer, which panics several frames down in the middle of
	// somebody's turn — the failure S8's total construction exists to prevent,
	// now that a driver arrives per verb rather than at NewManager.
	ErrNoTurnDriver = errors.New("no turn driver for this session")

	// ErrUnlandedAct is returned by a verb whose resolution asked for an act of
	// a held status that session has no way to carry out: a move a status
	// directs (a creature driven away from someone), or what a status does when
	// given ([resolution.WhenGivenDone]) from a giving whose verb does not carry
	// those acts out. The verb is refused and nothing it did is saved: an act
	// silently dropped would leave the table wrong with nothing said (a creature
	// that "simply does not move", words nobody is shown).
	ErrUnlandedAct = errors.New("a held status asked for an act this game cannot carry out")

	// ErrStatusCannotAnswer is returned by a verb at which a held status's
	// answer depends on a fact the moment did not carry: an effect's or an
	// ending's when reading something this event leaves out. The rules
	// refuse rather than read the fact as false, so nothing was heard,
	// nothing was taken and nothing changed; the message names the holder,
	// the status and the fact. Content or wiring being wrong, not a player's
	// choice: a host reports it as a fault. The translation of record for
	// the courier's refusal (S2). An Afford row whose ending depends on such
	// a fact is not this error: it is shown as a "may end" row (state
	// depends).
	ErrStatusCannotAnswer = errors.New("a held status cannot answer here")

	// ErrGivingRefused is a status the rules refuse to give: its receiver
	// cannot hold it (a step reads a number the receiver's sheet does not
	// have, [status.Holdable]), or the giving does not supply what the
	// status needs. The giving was not written, and the verb that gave it
	// wrote nothing, except at Launch: a launch saves the party's rested
	// sheets and seats before it places the board, so a giving refused by
	// the turn its fight begins also answers ErrSaveFailed, the report
	// naming those writes (and no run). The message names the receiver, the
	// status and what is missing. A refusal of the rules, never stale:
	// asking again gives the same answer. The translation of record for
	// resolution's refusal (S2).
	ErrGivingRefused = errors.New("the status cannot be given")

	// ErrNotFound is what a repository returns when the requested ID does not
	// exist. Implementations must return an error satisfying errors.Is against
	// this sentinel — the manager distinguishes "no such session" (a clean
	// rejection the host can turn into a 404) from "the store is broken" (a
	// retryable failure), and it cannot make that distinction from an opaque
	// error string.
	ErrNotFound = errors.New("not found")

	// ErrBadRepository is returned when a repository violates its contract —
	// most concretely, reporting success while returning no data.
	//
	// Named separately rather than folded into a "not found" because the two
	// send whoever debugs it to different places: one is a caller asking for
	// something absent, the other is an implementation bug in the host's own
	// storage layer. Guessing which one it is, in either direction, is worse
	// than saying plainly that the contract was broken.
	ErrBadRepository = errors.New("repository violated its contract")

	// ErrNoSession is returned when a verb names a session that does not
	// exist. This is the manager's own rejection, translated from a
	// repository's ErrNotFound so hosts match on one vocabulary rather than
	// two.
	ErrNoSession = errors.New("no such session")

	// ErrNoEncounter is returned when a session references an encounter the
	// encounter repository does not hold. Distinct from ErrNoSession: the
	// session exists and is readable, but the world it points at is missing,
	// which is a data-integrity problem on the host's side rather than a bad
	// request.
	ErrNoEncounter = errors.New("no such encounter")

	// ErrNoCharacter is returned when a player joins naming a character the
	// character repository does not hold.
	//
	// Distinct from ErrNoMember, which is about the encounter's roster: this
	// one fires before anyone is placed, and it is the whole point of loading
	// at join time. A session that accepted a player with no character would
	// look fine until the first verb that needed a sheet, and would fail then
	// in a place with no obvious connection to the join that caused it.
	ErrNoCharacter = errors.New("no such character")

	// ErrBadCharacter is returned when a character's stored data exists but
	// cannot be reconstituted into a usable character, or when a loaded sheet
	// cannot be written back whole (character.ToData refuses rather than drop
	// an effect).
	//
	// Separate from ErrNoCharacter for the same reason ErrBadRepository is
	// separate from ErrNotFound: absent and corrupt send whoever debugs it to
	// different places. This is also the boundary at which hostile or stale
	// stored bytes are refused rather than carried into a resolution.
	ErrBadCharacter = errors.New("character data could not be loaded")

	// ErrNoRef is returned when a monster placement carries an empty ref.
	//
	// A launch instantiates content that lives in code, and the ref is how that
	// content is named. There is no default worth guessing at.
	ErrNoRef = errors.New("empty ref")

	// ErrBadRef is returned when a ref is not a well-formed module:type:id.
	ErrBadRef = errors.New("malformed ref")

	// ErrBadNPC is returned when stored npc.Data cannot be used as given:
	// PlaceNPC rejects a MovementPolicy that is empty or unrecognized, and
	// Interact rejects a stored Inventory whose bytes are present but
	// malformed.
	//
	// Separate from ErrNoRef for the same reason ErrBadCharacter is separate
	// from ErrNoCharacter: PlaceNPC takes already-built content directly
	// rather than resolving it from a ref, so nothing upstream of this seam
	// validates it the way npc.New does for a caller who went through that
	// constructor — a caller who builds npc.Data by hand can still reach
	// this seam with a malformed value, and it must be named as itself
	// rather than folded into ErrNoRef's "nil NPC" meaning.
	ErrBadNPC = errors.New("npc data could not be used")

	// ErrNoLoader is returned when a ref is well-formed but names a module or
	// type this build cannot load — "homebrew:monsters:mind-flayer" in a build
	// with no homebrew content registered.
	//
	// Distinct from ErrUnknownContent because the remedies are different: this
	// one says the caller needs a build that knows that content, while the
	// other says the content itself is missing from a catalog we do own. A
	// single error would send whoever debugs it to the wrong place half the
	// time.
	ErrNoLoader = errors.New("no loader for that ref")

	// ErrUnknownContent is returned when a ref routes to a catalog we own but
	// names nothing in it.
	//
	// This is a live case rather than a theoretical one: several canonical
	// monster refs have no constructor yet, so they parse, route correctly,
	// and still cannot be built. Saying so plainly beats reporting them as
	// malformed.
	ErrUnknownContent = errors.New("no such content")

	// ErrShadowedRef is returned when a dungeon's authored template takes the
	// id of a rulebook monster, so one ref would name two stat blocks
	// (rpg-project#555 R2).
	//
	// Refused rather than resolved either way. Letting the template win would
	// silently replace the rulebook's goblin in this dungeon; letting the
	// rulebook win would silently ignore what the author wrote. Authoring
	// refuses it first; launch refuses it again because a compiled dungeon
	// can reach this seam without passing through that check, and the remedy
	// is the author's: rename the template.
	ErrShadowedRef = errors.New("template shadows a rulebook monster")

	// ErrNoMemberID is returned when a verb is given an empty member ID.
	ErrNoMemberID = errors.New("empty member id")

	// ErrNoDeclarationID is returned when Attack, Activate, Death Save, or
	// EndTurn omits the opaque selector echoed from Afford, or when a turn-clock
	// Move omits it. A world-clock Move is the deliberate exception: Afford
	// offers no world-clock Move row, so its selector must be empty.
	ErrNoDeclarationID = errors.New("empty declaration id")

	// ErrStaleDeclaration is returned when an echoed selector does not name the
	// verb's one current compiled offer, when that offer is now unavailable, or
	// when Attack's selected target is absent or unavailable in its current
	// candidate set. It is a current-world refusal: callers refresh Turn and
	// Afford and never retry the mutation automatically.
	ErrStaleDeclaration = errors.New("declaration is stale")

	// ErrNoMember is returned when a verb names a member the encounter does
	// not hold.
	ErrNoMember = errors.New("no such member")

	// ErrNotSeated is returned when an authenticated principal owns no current
	// player seat in the requested session.
	ErrNotSeated = errors.New("player is not seated in this session")

	// ErrStoryTrimmed is returned when a read asks for story the retention
	// window has already trimmed — the composition's ErrTrimmed in this
	// package's words. The caller must resync from zero rather than resume:
	// a short answer would be indistinguishable from a complete one.
	//
	// This package's own sentinel rather than the composition's, and the
	// distinction matters more than it looks. The boundary test reads exported
	// signatures, and a sentinel is not a type in a signature — so if hosts
	// matched on the inner package's error value, replacing that package would
	// break their error handling exactly as surely as leaking a struct would,
	// through a channel no test is watching.
	ErrStoryTrimmed = errors.New("story range trimmed")

	// ErrClosed is returned when a verb would change an encounter that has
	// already ended. A closed encounter is a record, not a game.
	ErrClosed = errors.New("encounter closed")

	// ErrNoEnding is returned by End when the key names no declared external
	// ending. Endings are declared when a world is authored, so this is a
	// caller naming something that was never on the menu.
	ErrNoEnding = errors.New("no such ending")

	// ErrEmptyPath is returned by Move when no cells were given. A walk to
	// nowhere is a caller mistake rather than a no-op: silently succeeding
	// would hide a route computation that produced nothing.
	ErrEmptyPath = errors.New("empty path")

	// ErrBrokenPath is returned by Move when consecutive cells are not
	// adjacent, or the first cell is not adjacent to where the member stands.
	//
	// Rejected whole rather than walked up to the gap: a caller who
	// mis-computed a route wants none of it, not an arbitrary prefix that
	// leaves the party somewhere nobody chose.
	ErrBrokenPath = errors.New("path is not a walk")

	// ErrLocked is returned when a door refuses to open because it is locked.
	//
	// A fiction beat, not a defect: the party found the way and the way is
	// shut, which is a thing to tell a player and a reason to go looking for a
	// key or roll against the DC. It earns a sentinel of its own for that
	// reason — a host that could only see "bad position" would have nothing to
	// say and would send somebody hunting a bug in coordinates that are fine.
	//
	// Raised for the door verb's refusal AND for a walk INTO a locked door —
	// the composition names both with its own sentinel now
	// (rpg-toolkit#1135), so a blocked step no longer hides behind
	// ErrBadPosition.
	ErrLocked = errors.New("door is locked")

	// ErrDoorShut is returned when a walk crosses a door that is merely
	// closed — shut but not locked. The other half of the rpg-toolkit#1135
	// split: the cell is real and the way is shut, a fiction beat whose
	// remedy is OpenDoor, not different coordinates.
	ErrDoorShut = errors.New("door is shut")

	// ErrDoorHeld is returned when a paused Unlock is answered through React
	// after a holder came to bar the door (rpg-project#852, R7): a posted
	// body standing on its post holds the door against anyone not allied
	// with it. A fact about the game, not a defect: the same call succeeds
	// once the holder leaves its post, is cowed, turned or downed. The detail
	// is [DoorHeldError], whose Reason a host renders.
	//
	// The live door verbs (OpenDoor, CloseDoor, Unlock) no longer return it
	// (rpg-project#842): their attempt is the bump the holder hears, and
	// their output carries [DoorRefusal] instead.
	ErrDoorHeld = errors.New("door is held")

	// ErrNoIntel is the translation of a composition-side refusal about an
	// intel record: a spawn naming a record the dungeon does not declare
	// (rpg-project#372).
	//
	// A CALLER'S MISTAKE, and the one worth making loud: a host forwarding
	// the AUTHOR's raw record id instead of the compiled `<key>/<id>`
	// dungeonspec mints gets this, rather than a monster that arrives
	// holding nothing and is looted for an empty answer. It is NOT
	// ErrNoConnection — that one is about crossing a doorway and would send
	// a caller looking at geometry for a naming problem.
	ErrNoIntel = errors.New("no such intel record")

	// ErrNoFaction is the translation of a composition-side refusal about a
	// faction: a spawn naming a faction the dungeon does not declare, or
	// the mind of a declared faction arriving in some other one
	// (rpg-project#375).
	//
	// A CALLER'S MISTAKE, and the one worth making loud, for ErrNoIntel's
	// reason one line up: a host forwarding a faction the file never
	// declared gets this, rather than a monster that quietly arrives on the
	// wrong side and a camp that can never turn.
	ErrNoFaction = errors.New("no such faction")

	// ErrNoConnection is the translation of a composition-side refusal to cross
	// a doorway.
	//
	// No verb takes a connection id any more (rpg-toolkit#1048): a caller names
	// cells, and this package finds the doorway joining them in the Atlas. So
	// this can no longer be a caller's mistake — if it appears, this package
	// derived a crossing the composition then rejected, which is a defect here
	// rather than in the call. It stays as the translation of record so that an
	// inner sentinel never crosses the boundary (S2).
	ErrNoConnection = errors.New("no such connection")

	// ErrBadPosition is returned when a target cell is out of bounds, is not a
	// legal cell of its grid family, or is the cell the walker is already
	// standing on.
	//
	// That last case shares the sentinel rather than earning its own because
	// the remedy is the same one: the caller named a cell that cannot be
	// stepped to, and must fix the cell. It is emphatically NOT ErrBrokenPath —
	// a broken path has a gap in it, and whoever read "not a walk" about a
	// zero-distance step would go hunting for arithmetic that is perfectly
	// fine (rpg-toolkit#1060).
	ErrBadPosition = errors.New("bad position")

	// ErrOutOfRange is returned when a target stands beyond what the verb
	// reaches, on every verb but a swing (rpg-project#539): Interact's plain
	// cell distance (default: adjacent, one cell), a door's reach, a cast's
	// or a heal's range, and a known creature with no believed point in range
	// on a clear line. It is the host-seam twin of both encounter.ErrOutOfRange
	// and resolution.ErrOutOfRange. Distinct from ErrOutOfReach, which is
	// Attack's own refusal for a delivery that cannot reach.
	ErrOutOfRange = errors.New("target out of range")

	// ErrBadReach is returned when a verb forwards a reach the composition
	// refuses as malformed — a negative range on Interact, Hold, Loot or a
	// believed aim — the host-seam twin of encounter.ErrBadReach. A caller
	// defect, never a fact about the world: distinct from ErrOutOfRange,
	// which answers a well-formed reach that does not get there.
	ErrBadReach = errors.New("invalid reach")

	// ErrNotVisible is Interact's refusal when the target is not in the
	// actor's current sight — the host-seam twin of encounter.ErrNotVisible.
	ErrNotVisible = errors.New("target not visible")

	// ErrUnwitnessed is [Manager.Speak]'s refusal when the target did
	// not witness the actor — the host-seam twin of
	// encounter.ErrUnwitnessed.
	//
	// THE OTHER DIRECTION FROM ErrNotVisible, and its own sentinel for the
	// reason the composition's is: a threat has to be seen BY the one being
	// threatened, sight range is per member, and "I can see you" and "you
	// can see me" are two different answers. A caller narrating the refusal
	// needs the right one.
	//
	// NOT ErrOutOfReach, which is a DISTANCE. Attack's reach refusal means
	// "get closer"; this one does not, because a threat has no range cap
	// beyond sight and closing on somebody through a wall changes nothing.
	// Telling a player to walk toward a goblin that cannot see them is the
	// wrong instruction, which is what merging the two would produce.
	ErrUnwitnessed = errors.New("target did not witness the actor")

	// ErrNoOption is [Manager.Speak]'s refusal for a line the target does not
	// offer this speaker (rpg-project#569, R1/R2/R9) — the host-seam twin of
	// encounter.ErrNoOption. ONE SENTINEL for an unknown option id, an option
	// whose `requires` the speaker does not meet, and a target with no
	// options at all: a line the speaker was never offered and a line that
	// does not exist are the same thing from where they stand, and telling
	// them apart would confirm a line the author hid behind a fact.
	//
	// THE DOOR AGREES WITH THE OFFER. Afford lists exactly the lines this
	// read allows and reports ShortfallNoOption when nothing is listed. This
	// sentinel is what a STALE client gets — one echoing a line from before
	// the world changed — so the two answers are the same answer, and it is
	// returned before anything is charged, rolled or appended.
	//
	// NOT ErrNoMember, which is a creature that is not there at all, and not
	// ErrUnwitnessed, which is a creature that is there and did not see you.
	ErrNoOption = errors.New("no such option for this speaker")

	// ErrStaleOption is [Manager.Speak]'s refusal for a reply sent at an
	// older revision than the one the line reads now (rpg-project#924,
	// operator 2026-11-11: "yeah we can refuse that"; rpg-project#989). The
	// host-seam twin of encounter.ErrStaleOption. It is refused when what the
	// one spoken to has noted about the speaker changed since the menu was
	// read. A reply is NEVER re-read against the state as it is now, because the same line can
	// carry different stakes from different states.
	//
	// A reply that carries no revision is judged as things are now: a roll
	// already made is never refused as stale (ruled 2026-11-30), and a line
	// paused on its speaker's roll decision is answered without one.
	//
	// Returned BEFORE anything is charged, rolled or recorded. A client
	// refreshes the panel and shows the words; it is not an error the player
	// made.
	ErrStaleOption = errors.New("They see you differently than when you looked; look again.") //nolint:staticcheck // the player's sentence

	// ErrLineWeighed is the refusal for a checked line another member has just
	// said while their roll still waits (rpg-project#989, operator
	// 2026-12-02: the words are heard when they are said). The line is not
	// offered to a second member at those who caught it, and saying it anyway is
	// refused. The host-seam twin of encounter.ErrLineWeighed, carrying the
	// encounter's sentence ("...is being weighed: alice has just said it"). It
	// is a refusal, never an internal fault; the line is offered again by its
	// ordinary rules once the first roll's question closes.
	ErrLineWeighed = errors.New("that line is being weighed")

	// ErrLockWorked is the refusal for an Unlock of a lock another member is
	// at while their roll waits (rpg-project#989). No other member is offered
	// that lock, and trying it is refused before any roll is made. The
	// host-seam twin of encounter.ErrLockWorked, carrying the sentence ("that
	// lock is being worked: alice is at it"). A refusal, never an internal
	// fault; the lock follows its ordinary rules once the question closes.
	ErrLockWorked = errors.New("that lock is being worked")

	// ErrLockNeedsKey is the refusal for an Unlock of a lock that lists no check
	// and whose key the member does not carry (rpg-project#1448): the lock opens
	// only to its key. It is refused before a die is staged, anything is spent
	// or anything is written, and arrives as a sentence a host can show
	// ("the lock on \"gate\" opens only to its key"), a refusal and never an
	// internal fault.
	ErrLockNeedsKey = errors.New("that lock opens only to its key")

	// ErrLockNeedsTool is the refusal for an Unlock of a lock that has rolled
	// ways, every one of them naming a `tool:` the member's sheet does not hold
	// (rpg-project#1823): a rulebook tool, or an item the site declares. It is
	// refused before a die is staged, anything is spent or anything is written,
	// and arrives as a sentence a host can show ("picking the lock on
	// \"storeroom\" needs Thieves' Tools"), a refusal and never an internal
	// fault.
	ErrLockNeedsTool = errors.New("that lock needs a tool")

	// ErrCannotMove is a member a held effect holds trying to move under
	// their own power (rpg-project#990): a step or a dash, or a cast whose
	// landing would carry the caster off. It arrives as a [CannotMoveError]
	// naming what holds them, whose text is the sentence the player is shown:
	// "You are Held; you cannot move." Nothing of the move happened.
	//
	// Speaking, sneaking and attacking stay open, and a fight the member is
	// in starting ends a hold written to end then. Leaving the run is never
	// refused.
	ErrCannotMove = errors.New("you cannot move")

	// ErrSavedByOlderVersion is a saved game this build can no longer load
	// (rpg-project#990): it was saved before a change to what a game carries
	// — today, a line's status effect that did not say who receives it. It
	// arrives as a [SavedByOlderVersionError], whose text is the sentence the
	// player is shown: "This game was saved by an older version of the game
	// and can no longer be loaded. Start a new game." It is also
	// [ErrInvalidWorld]: the stored world is unusable. Every entry that loads
	// a saved game returns it — each read and each write verb, through the
	// one load ([Manager.loadOnSite]). No default and no migration:
	// pre-release, a game saved across such a change is started again.
	ErrSavedByOlderVersion = errors.New("this game was saved by an older version of the game")

	// ErrNoRoom is a line said or a thing done refused whole because its
	// verdict would set somebody down where there is no room for them now:
	// a passage's far end full (rpg-project#958), or the cells a jail
	// marches the party to too full to take them (rpg-project#925). Nothing
	// is said, done, stepped or moved. Its text is the sentence the player
	// is shown, neutral because the encounter's refusal does not say which
	// (rpg-toolkit#2429 item 1).
	ErrNoRoom = errors.New("There is no room for you there now.") //nolint:staticcheck // the player's sentence

	// ErrNotDown is Loot's refusal for a body that is still standing — the
	// host-seam twin of encounter.ErrNotDown (rpg-project#368 §4.2).
	//
	// AN ORDINARY REFUSAL, deliberately: a body is visible, and whether it is
	// down is not a secret. That is the opposite of the four prop refusals
	// below, and the difference is exactly whether the asker could have
	// learned the answer by looking.
	ErrNotDown = errors.New("member is not down")

	// ErrNoProp is a prop this dungeon does not have, named by Hold — the
	// host-seam twin of encounter.ErrNoProp.
	//
	// A PROBE ANSWERS NOTHING (the law slice 1 set for doors). For a prop
	// standing in space the member cannot see, EVERY refusal is this one:
	// "no such prop", "not holdable", "already held" and "out of range" all
	// arrive here, byte-identical to the answer for an id that names nothing
	// at all, so a guessed id cannot map a room nobody has found. The
	// composition hoists that gate above its whole validation order and this
	// seam inherits it — translate is what keeps the bytes identical, since
	// a sentinel carries no inner text.
	//
	// A prop the member CAN see refuses by name with one of the three below:
	// there is no secret in a pillar.
	ErrNoProp = errors.New("no such prop")

	// ErrNotHoldable is a prop nobody declared holdable, reached by Hold —
	// the host-seam twin of encounter.ErrNotHoldable. A thing nobody said
	// could be picked up stays scenery. Reachable only for a prop the member
	// can see; see ErrNoProp.
	ErrNotHoldable = errors.New("prop is not holdable")

	// ErrAlreadyHeld is a prop that has already left the floor — somebody is
	// carrying it, or carried it out. The host-seam twin of
	// encounter.ErrAlreadyHeld. Reachable only for a prop the member can see;
	// see ErrNoProp.
	ErrAlreadyHeld = errors.New("prop is already held")

	// ErrNoWorld is returned when Launch is given no world id
	// ([LaunchInput.World]): every run plays in a world the host names, whose
	// list of statuses the host keeps.
	ErrNoWorld = errors.New("no world id")

	// ErrNotOnWorldList is returned when Launch is given a site naming a
	// status neither the rulebook nor the world's list has: a site names
	// statuses without their words (rpg-project#1932), and the host writes
	// the words into its world's list before launching it. The error names
	// the world, the status and the first path the site names it at.
	ErrNotOnWorldList = errors.New("status not on the world's list")

	// ErrNoSessionID is returned when a verb is given an empty session ID.
	ErrNoSessionID = errors.New("empty session id")

	// ErrNoEncounterID is returned when a verb is given an empty encounter ID.
	ErrNoEncounterID = errors.New("empty encounter id")

	// ErrSessionExists is returned by Launch when the ID is already in
	// use.
	//
	// Starting over an existing session must never be silent: the ID names a
	// game in progress, and overwriting it would destroy a party's state
	// because someone reused a string. A host that genuinely wants to restart
	// deletes first, deliberately.
	ErrSessionExists = errors.New("session already exists")

	// ErrSeatedElsewhere is returned when a character another run already
	// holds is launched or joined into this one. A character is seated in at
	// most one session (rpg-project#542, "The seat"); it leaves one run
	// before it enters the next.
	ErrSeatedElsewhere = errors.New("character is seated in another session")

	// ErrNoSeat is returned by [Manager.Seat] when the character holds no live
	// seat: it was never seated, or a run has cleared its seat (an Exit, an
	// End, or the commit that closed the run). The two are one answer, because
	// a cleared seat is stored as a record with no session and a caller has
	// no use for the difference. A host maps it to NotFound.
	ErrNoSeat = errors.New("character holds no seat")

	// ErrBadEquip is returned when an equipment change is one the sheet
	// cannot make: no slot named, an item the inventory does not hold, an
	// item that does not fit the slot. A request that is wrong, distinct from
	// ErrCannotAfford (a right request the turn cannot pay for) and from
	// ErrArmorInFight (a right request a fight forbids).
	ErrBadEquip = errors.New("invalid equipment change")

	// ErrArmorInFight is returned when a character in a fight asks to put on
	// or take off body armour. Body armour cannot change in a fight; a shield
	// can, for the action (R6).
	ErrArmorInFight = errors.New("body armour cannot change in a fight")

	// ErrBadRest is returned when a rest request is one a run does not take:
	// a long rest (R13 — the long rest is the first-admission rest only), no
	// resters, a rester named twice, or more hit dice than the rester has.
	// The rulebook's own reason rides along as text.
	ErrBadRest = errors.New("invalid rest request")

	// ErrDuplicateMember is returned when one member id is claimed twice: by
	// Launch for two party characters, two compiled monsters, or one of each,
	// refused before anything is written and naming both claimants; and by
	// Join for a member the encounter already holds. Every member of a run
	// needs an id of its own. Distinct from ErrNoMember, a member that is not
	// there at all.
	ErrDuplicateMember = errors.New("member id claimed twice")

	// ErrInvalidWorld is returned when the dungeon handed to Launch or
	// AtlasOf cannot be built or loaded.
	//
	// Validated by loading it before anything is written, so a world that
	// cannot be reconstituted is rejected at the door rather than persisted
	// and discovered on the next verb — at which point the session would exist
	// and be permanently unusable.
	//
	// It is also the TRANSLATION OF RECORD for a composition-side complaint
	// about the world itself — a blob that cannot be loaded, or a field that
	// does not hold the room somebody is standing in — for the reason
	// ErrNoConnection is the translation of record for a refused crossing: an
	// inner sentinel must never cross the boundary (S2). One sentinel covers
	// both because the host's remedy is the same either way. The stored world
	// is unusable, and the repair is upstream of anything a caller can retry.
	ErrInvalidWorld = errors.New("invalid encounter data")

	// ErrSharingNotBuilt is returned by Launch for a dungeon whose party's
	// sharing dial is set to a stop the engine has not built — shared
	// knowledge (rpg-project#937). The dungeon is valid: it compiles, it is
	// previewed and saved (AtlasOf builds it), and the error's sentence says
	// which stop and why. It is a PRECONDITION the author can change, not a
	// broken world, so a host maps it apart from [ErrInvalidWorld]. The rule
	// and its words are the encounter's ([encounter.LaunchableSharing]).
	ErrSharingNotBuilt = errors.New("the party's sharing is not built yet")

	// ErrNoCalculation is returned when a verb that rolled a check reached the
	// beat with no sourced arithmetic behind its total.
	//
	// THE CARRIER IS OPTIONAL; THE PRODUCER IS NOT. The beat's Calculation
	// field is nil-able because a payload written before the field existed has
	// none, and a decoder that refused those would delete history. But a verb
	// in THIS build that rolls a d20 and then writes a beat without the roll
	// behind it is a seam that has quietly gone back to publishing one number
	// — the exact failure rpg-project#462 exists to end, and one that no test
	// downstream can see, because a missing optional field looks like an old
	// beat. So it is refused loudly here, where it is still a bug rather than
	// a story.
	//
	// It is NOT returned for a verb that rolled nothing: opening an unlocked
	// door faces no DC, and nil there is the truth.
	ErrNoCalculation = errors.New("check produced no calculation")

	// ErrInBubble is returned when a verb requires its member NOT be in a
	// running bubble and they are.
	//
	// NOT MOVE'S OWN REFUSAL ANY MORE (rpg-toolkit#1169): the active member of
	// a fight may walk on the turn clock now, priced and gated by whose turn
	// it is (ErrNotYourTurn) rather than refused outright. What survives here
	// are the composition's own Form/Transfer-shaped refusals translated
	// unchanged — naming a member already in a fight, or attempting to enter
	// one that is already running (#963's one-bubble-per-encounter policy).
	//
	// It became reachable with rpg-toolkit#964: a fight now starts by itself,
	// so a walk could end with the walker in one and (then) the very next Move
	// was refused by it. Before that a member could only enter a fight by a
	// caller deciding to start one, which nothing in this package ever did —
	// the sentinel had no path to a host and so did not exist.
	ErrInBubble = errors.New("member is in a fight")

	// ErrSeen is returned when a player declares sneaking while somebody
	// already sees them: a watcher holds them live, or has their cell in its
	// watch zone (the-world-runs R11, rpg-project#768: "if anyone can see you
	// you cannot go into sneaking"). Nothing changed, nothing was rolled,
	// nothing was written. The remedy is a place out of sight, then declare
	// again; turning sneaking OFF is never refused with it.
	//
	// The same family as ErrInBubble: a well-formed declaration the world's
	// present state refuses. SetSneaking returns it as a [SeenError] naming
	// the watchers the player can see.
	ErrSeen = errors.New("member is seen")

	// ErrNotInFight is returned when a verb needs the member to be in a fight
	// and they are not — ending a turn while free-roaming, most obviously.
	//
	// The mirror of ErrInBubble, and both exist because a member is always in
	// exactly one kind of time: the two errors are how a caller learns which
	// one they guessed wrong about.
	ErrNotInFight = errors.New("member is not in a fight")

	// ErrNotYourTurn is returned when a verb needs its member to be the
	// CURRENT active member of the fight they are in, and they are not.
	//
	// TWO VERBS SHARE THIS REFUSAL (rpg-toolkit#1169): EndTurn naming someone
	// whose turn it is not, and Move asking a bubble member who is not the one
	// the clock is waiting on to walk. Translated from the composition's own
	// encounter.ErrNotActive rather than left to cross the boundary unnamed
	// (S2) — see translate. Distinct from ErrNotInFight: this member IS in the
	// fight, just not up right now.
	ErrNotYourTurn = errors.New("not your turn")

	// ErrNoCause is returned when a verb that must say WHY is not told.
	//
	// Ending a fight is the one that has it: a fight ends either because
	// somebody chose to leave or because the world noticed something, and a
	// caller that will not say which is asking for an effect without an
	// account of it.
	ErrNoCause = errors.New("no cause given")

	// ErrNotACharacter is returned when a verb needs a character and was
	// given a member that is not one.
	//
	// Attack has it: v1 compiles character attackers only, because a
	// monster's action can declare a save gate and the rider that gate
	// resolves has no recorded vocabulary yet. Scope, not oversight — the
	// case arrives with the behavior work that calls for it.
	ErrNotACharacter = errors.New("member is not a character")

	// ErrNoSheet is returned when a member has no stored sheet to resolve
	// against — an authored monster standing in a world nobody spawned.
	//
	// Distinct from ErrNoCharacter, which is about a player's sheet being
	// missing from the host's repository: this one is about content the
	// session itself never recorded.
	ErrNoSheet = errors.New("member has no stored sheet")

	// ErrDowned is returned when a verb asks a DOWNED member to ACT: one at zero
	// hit points, out of the fight. The opposite state is UP.
	//
	// DOWNED IS NOT PRONE, and the two must not be read as the same word.
	// Prone is a posture condition the rulebook tracks — knocked flat, still in
	// the fight, still acting, with its own effects on attack rolls — and this
	// package never gates on it. Downed is the hit point total reaching zero.
	// A bare "down" reads as either, which is why this seam says downed
	// (Kirk's ruling, rpg-toolkit#1084).
	//
	// A downed member is still a member — on the map, in the roster, recordable
	// against, readable by Where and View (ruled fork (a) on rpg-toolkit#959) —
	// so this is not "no such member" and must never be mistaken for it. It is
	// narrower than that and narrower than ErrClosed: the world is fine, the
	// member is there, and this particular member cannot do this particular
	// thing.
	//
	// It reaches Attack and Move, which are the two verbs where a downed member
	// could still act. Inside a fight the swing already stops because the TURN
	// ORDER stops (the composition splices them out of it), but free roam has
	// no turn order — so a downed character could walk, and could initiate,
	// which is rpg-toolkit#845's shape reproduced on the new stack. The
	// composition deliberately did not invent this refusal
	// (rpg-toolkit#1077); it is ruled here, where the sheets are.
	//
	// NOT returned by the reads, and not by recording a blow ABOUT a downed
	// member. Reading where a downed member fell, and writing down the killing
	// stroke, are both things that must stay legal, and gating them would be a
	// different ruling that nobody made.
	//
	// WHAT A PLAYER EXPERIENCES. Zero hit points has no exit in v1 — there are
	// no death saves yet (ruled fork (b) on rpg-toolkit#959) — so a character
	// who drops is refused these verbs for the rest of the session, with no way
	// back up. That is the honest state of the game rather than an oversight,
	// and it stops being permanent when saves arrive, additively, without this
	// sentinel changing meaning.
	ErrDowned = errors.New("member is downed")

	// ErrCannotActivate is returned when an ability could have run and said
	// no: the charges are gone, the barbarian is already raging, the fighter is
	// at full hit points.
	//
	// THE PLAYER-FACING ONE, and it is separate from ErrBadActivation for the
	// reason ErrCannotAfford is separate from ErrBadCost: an actor who cannot
	// do this right now wants a different verb, and wiring that is wrong wants
	// a developer. A single sentinel would send the first one looking at the
	// wrong sheet. The ability's own words ride along as text, so the message
	// still names what ran out.
	ErrCannotActivate = errors.New("ability cannot be activated")

	// ErrBadActivation is returned when an activation nobody could run reaches
	// this seam — no ability named, a target on an ability that takes none, a
	// member the interaction never received. Content or wiring being wrong.
	ErrBadActivation = errors.New("activation is invalid")

	// ErrBadCast is returned when a cast nobody could run reaches this seam —
	// a target named on a spell that takes none, a spell that takes one and
	// was given none, or a compiled definition whose cast profile is missing.
	// Content or wiring being wrong, and [ErrBadActivation]'s twin for the
	// other verb.
	//
	// It is NOT what a target that has walked out of range comes back as: an
	// offer that was true and is no longer is [ErrStaleDeclaration], because
	// from a client's side that is the same event as any other offer the world
	// moved out from under.
	ErrBadCast = errors.New("cast is invalid")

	// ErrBadAttack is returned when an attack cannot be compiled from the
	// attacker's own sheet or shared persisted definition — an empty hand,
	// malformed declared action, or a weapon the strike has no semantics for.
	ErrBadAttack = errors.New("attack cannot be made")

	// ErrConflictingOffers is returned when two of the attacker's statuses
	// each change how the same swing attacks and none was picked (a
	// [SwingRefusedError] of kind [SwingRefusedConflict], wrapped
	// beside it). The offer blocks Attack as
	// unavailable, and naming it as the verb's refusal lets a caller tell this
	// state from an unreadable sheet.
	ErrConflictingOffers = errors.New("competing attack offers for one swing")

	// ErrBadInformation is returned by Afford when an offer's action
	// information cannot be stated: the rulebook refused to describe a
	// compiled definition, or a fact carries a value this seam has no word
	// for (a new save outcome, area shape or recipient). Afford fails closed
	// rather than shipping a card with a guessed or missing row. A condition
	// with no display catalogue entry is [ErrUnknownContent] instead, because
	// the remedy is the catalogue, not this seam.
	ErrBadInformation = errors.New("action information cannot be stated")

	// ErrOutOfReach is Attack's final defensive resolution validation when a
	// target is further away than the selected definition's delivery permits:
	// one cell for ordinary melee, two for Reach weapons (rpg-toolkit#1010),
	// and beyond long range for a supported ranged weapon.
	//
	// Normal execution refuses reach changes earlier as ErrStaleDeclaration:
	// Afford projects the shared preflight as candidate availability, and Attack
	// regenerates and selects that current candidate before resolution. When no
	// candidate is in reach, Afford still answers once — a single unavailable
	// Attack declaration with Why.Reason ShortfallNoTargetInReach — rather than
	// an empty list a client could mistake for "nothing to ask about yet."
	ErrOutOfReach = errors.New("no target in reach")

	// ErrNotATarget is Attack's refusal for a member that can never be one:
	// a world-kind member — an npc — is not something you can attack; author
	// it as a monster to make it a target (rpg-project#493, R4). The
	// host-seam twin of encounter.ErrNotATarget.
	//
	// NOT ErrStaleDeclaration, which is what this used to be and is the
	// reason the sentinel exists. "Stale" tells a host to re-read the offers
	// and try again, and re-reading answers the same thing forever: a
	// merchant is never in the candidate universe (excludeWorldNPCs) and
	// nothing a player does changes that. The one thing that does is
	// authoring the creature as a monster with a disposition, and the
	// refusal has to say so rather than send the caller round a loop.
	//
	// NOT ErrOutOfReach either, for the reason ErrUnwitnessed is not: this
	// is not a distance, and telling a player to walk closer to a merchant
	// they may already be standing beside is the wrong instruction.
	ErrNotATarget = errors.New("target cannot be attacked")

	// ErrCannotAfford is returned when the final payment door cannot pay for
	// what an actor declared. Move reaches it when the selected path is longer
	// than the turn's remaining movement (rpg-toolkit#1169). Attack normally
	// exposes exhaustion in Afford and rejects the now-unavailable selector as
	// ErrStaleDeclaration; this remains its defensive resolution translation.
	//
	// THIS IS A FACT ABOUT THE GAME, not about the code, and that is the whole
	// reason it is separate from ErrBadCost. A player who has run out of actions
	// has done nothing wrong and needs to hear a different sentence from the one
	// a developer needs to hear, so the two are never merged — E2 split them at
	// the door for the same reason and this seam keeps the split rather than
	// flattening it on the way out (rpg-toolkit#1097).
	//
	// The message NAMES THE CURRENCY that ran out — "action: 1 needed, 0 left" —
	// because a refusal a client cannot explain is a refusal that reads as a bug.
	// A host may show it or match the sentinel and say it in its own words.
	// Move's own refusal composes its own "ft"-suffixed text rather than
	// [combat.SpendProfile]'s unitless one — see [movementShortfall] — but the
	// YES/NO answer both come from is the same [combat.Pay] call either way.
	//
	// It is a FIGHT's refusal. The action economy exists only in combat, so a
	// member on the world clock is charged nothing and can never see this.
	ErrCannotAfford = errors.New("action cannot be paid for")

	// ErrBadCost is returned when a price could not be charged to anybody: a
	// profile keyed to a currency no ledger holds, or a cost naming a payer this
	// cast cannot charge.
	//
	// The programmer-facing half of the split ErrCannotAfford describes. This one
	// means content or wiring is wrong — the remedy is to go and look at the
	// code, not at a player's sheet — and reporting it as "out of actions" would
	// send whoever debugs it to exactly the wrong place.
	//
	// Not reachable from a well-formed call today: this package compiles the only
	// prices it charges, and it names the attacker, who is always in the cast. It
	// exists so that the day something else compiles one, the failure has a name
	// that is not a lie. Its translation is pinned in translate_internal_test.go
	// rather than in sentinels_test.go for exactly that reason.
	ErrBadCost = errors.New("cost cannot be charged")

	// ErrWindowOpen refuses a change verb while somebody is being asked
	// something. It is the freeze: a monster's walk stopped mid-step to ask
	// a player whether they react, and until that answer arrives the world
	// must not move underneath the question (rpg-project#316 rung 3).
	//
	// IT IS THE SUCCESSOR TO ErrFrozen, renamed rather than restored. The
	// old one described a walker's own suspended resolution; this one
	// describes a THIRD PARTY being asked about somebody else's step, which
	// is a different fact with a different audience.
	//
	// [Manager.React] is the one verb that reaches a frozen session, and it
	// picks that policy by picking its opener rather than by omitting a
	// line — see openForChange. Reads are exempt: looking at a fight nobody
	// may change is exactly what a player waiting on somebody else does.
	//
	// It arrives as a [WindowOpenError], which names the open windows and
	// who each is waiting on, so a host can say WHO the table is waiting
	// for rather than only that it is waiting.
	ErrWindowOpen = errors.New("an interrupt window is open")

	// ErrNoWindow is returned when a declaration id names no open window —
	// it was answered already, it belongs to a fight that has moved on, or
	// it was never a window declaration at all.
	//
	// A STALE ANSWER, not a malformed one. The id is opaque and a client
	// echoes it back verbatim, so the honest reading of one that matches
	// nothing open is "you are answering a question that is no longer
	// being asked" — which is what a second click on a REACT button after
	// somebody else's answer resumed the turn produces.
	ErrNoWindow = errors.New("no such open window")

	// ErrNotAudience is returned when a member answers a window that was
	// posed to somebody else. Two fighters can be asked about one step
	// (ruling R3), and each may answer only their own.
	//
	// DISTINCT FROM ErrNoWindow on purpose: the window exists and is open,
	// and the caller is simply not the one being asked. A host maps this to
	// a permission refusal and the other to a stale one.
	ErrNotAudience = errors.New("member is not this window's audience")

	// ErrNotOffered is returned when an answer is not one this window
	// accepts: the zero [Answer], a [Take] whose option the offer does not
	// list (or that names none when the offer lists some, or one when it
	// lists none), or a [Decline] carrying an option.
	ErrNotOffered = errors.New("choice is not offered by this window")

	// ErrStalePause is returned when an open window was posed by another
	// build: its stored version is not this build's, or the frozen machine
	// inside it was written by another build, or the encounter's stored pause
	// was (one pause envelope, ruling E5). The window is lost rather than
	// answered — a table caught mid-reaction across a deploy is reset, which
	// pre-release is accepted. Nothing was loaded or charged when it is
	// returned.
	ErrStalePause = errors.New("window was posed by another build")

	// ErrInvalidSession is returned when stored session state is not a state
	// this module could have written — a hand-edited or corrupted blob.
	//
	// It is deliberately distinct from ErrInvalidWorld. A caller who sees this
	// knows the encounter is fine and only the session record is suspect, which
	// is the difference between "the tomb is unreadable" and "an open window
	// refers to a resolution that cannot be real".
	ErrInvalidSession = errors.New("invalid session data")

	// ErrBadRecordID is returned by [Manager.Record] for an AfterID that is
	// not a record id (26 upper-case Crockford base32 characters). The
	// request is wrong; it is never read as "caught up" (R28).
	ErrBadRecordID = errors.New("not a record id")

	// ErrSaveFailed is returned when an operation fails after persistence is
	// involved. Usually an aggregate could not be saved. A first-admission Join
	// can instead have saved its independently valid rest before a later local
	// refusal; then SaveReport.Written is populated while Failed is empty. In
	// both cases the report preserves S6's distinction between a safe retry and
	// durable progress rather than returning an unqualified failure.
	ErrSaveFailed = errors.New("save failed")

	// ErrBadTurnOutcome is returned when a TurnDriver's Act answers with a
	// TurnOutcome the seam that translates it to the composition does not
	// recognise.
	//
	// Reachable, not merely defensive: TurnOutcome is this package's own
	// vocabulary, and the day it grows a second case, an internal adapter
	// that has not been updated to translate it hits this rather than
	// silently treating the new outcome as Pass.
	ErrBadTurnOutcome = errors.New("turn driver returned an unrecognised outcome")

	// ErrInvalidTradeOffer is returned when Trade's input does not match
	// exactly one of its two known shapes: neither Give.Items nor
	// Receive.Items populated (nothing to trade), both populated (barter,
	// not this wave), the populated side is not exactly one entry, that
	// entry has an empty ID or a nonpositive quantity, or the side that
	// must stay empty of currency (Receive on a buy, Give on a sell)
	// carries some. One sentinel covers all of these: each is a caller
	// defect in the request's shape, not a smaller-but-legal input — the
	// same convention encounter.Interact already applies to a negative
	// Range.
	//
	// ErrGiveNotSupported lived here through rpg-toolkit#1534: giving items
	// was unconditionally refused before Sell existed to give it a legal
	// meaning. Retired rather than left dead once no code path could
	// return it any more (rpg-toolkit#1537) — this pre-v1.0 workspace's own
	// rule (docs CLAUDE.md, "How We Ship"): APIs change freely, the
	// per-module version pin is the compatibility mechanism, not a
	// permanently unreachable sentinel.
	ErrInvalidTradeOffer = errors.New("invalid trade offer")

	// ErrNotAVendor is returned when Trade's target has no
	// npc.CapabilityVendor. Player-to-player trade needs a consent
	// mechanic this verb does not have; a non-vendor world NPC has nothing
	// to sell.
	ErrNotAVendor = errors.New("target is not a vendor")

	// ErrOutOfStock is returned when Trade's target vendor cannot fulfill
	// the requested item — it never carried it, or a limited row does not
	// hold enough of it. Wraps npcs.ErrOutOfStock, the same double-wrap
	// convention worldNPCDescriptor already applies for ErrBadNPC: a host
	// matching on this seam's own vocabulary needs only this sentinel, but
	// the inner npcs error rides along for anyone who already depends on
	// that package too.
	ErrOutOfStock = errors.New("vendor cannot fulfill this trade")

	// ErrNotInInventory is returned when an actor does not own at least as
	// many units of an item as a verb needs to remove — Trade's selling
	// actor against Give, or Unpack's actor against the pack it names
	// (rpg-toolkit#1544). Wraps the character package's own
	// rpgerr.CodeNotFound with %v rather than %w — that package uses
	// rpgerr codes rather than package-level sentinels (AddInventoryItem's
	// own convention), so there is no inner sentinel to chain, only a
	// message worth keeping.
	ErrNotInInventory = errors.New("actor does not own enough of this item")

	// ErrWrongPrice is returned when Trade's Give.Currency does not exactly
	// equal the server-computed price of what Receive names.
	//
	// Distinct from ErrInsufficientFunds on purpose: this is a caller
	// offering the wrong AMOUNT (whether by client bug or by a client
	// attempting to name its own price), not a caller who named the right
	// amount and simply cannot cover it. A host matching on the two
	// separately can tell a player "that's not the price" from "you can't
	// afford that" — the price is never trusted from the caller, only
	// checked against it (Kirk, 2026-09-05: server-side price validation,
	// no exceptions).
	ErrWrongPrice = errors.New("offered price does not match the required price")

	// ErrInsufficientFunds is returned when Trade's actor cannot afford the
	// (already price-verified) cost. Wraps currency.ErrInsufficientFunds,
	// the same double-wrap convention ErrOutOfStock already applies for
	// npcs.ErrOutOfStock.
	ErrInsufficientFunds = errors.New("actor cannot afford this trade")

	// ErrNoTable is returned by TableMove when the run holds no table by the
	// id named, or none was named.
	ErrNoTable = errors.New("no such table")

	// ErrBadTableMove is returned by TableMove for a move that cannot be made
	// now: a kind it does not know, picks on a move that takes none, or a
	// roll, keep or pick the table's rules refuse at this point of the hand.
	ErrBadTableMove = errors.New("that move cannot be made at this table now")

	// ErrAlreadyAtTable is returned by TableMove when a member who is already
	// seated at the table sits again.
	ErrAlreadyAtTable = errors.New("already seated at this table")

	// ErrNotAtTable is returned by TableMove when a member who is not seated
	// at the table, or whose seat is a guard's, makes a move that needs a seat.
	ErrNotAtTable = errors.New("not seated at this table")

	// ErrTableFull is returned by TableMove when a member sits at a table
	// that has no seat left.
	ErrTableFull = errors.New("the table is full")

	// ErrHandOpen is returned by TableMove when a member deals while a hand is
	// still being played.
	ErrHandOpen = errors.New("a hand is already being played")

	// ErrFightAtTable is returned by TableMove when a member deals while any
	// creature seated at the table is in a fight (rpg-project#1617, ruling 32
	// on rpg-project#851). Nothing about the fight is stored on the table: it
	// is asked of the encounter each time, so the deal is possible again the
	// moment the fight is over.
	ErrFightAtTable = errors.New("a fight is going on at the table")

	// ErrNoHand is returned by TableMove when a member rolls or keeps and no
	// hand is open.
	ErrNoHand = errors.New("no hand is being played")

	// ErrNotEnoughSeats is returned by TableMove when a deal would seat fewer
	// than two.
	ErrNotEnoughSeats = errors.New("too few seats can be dealt in")

	// ErrNoCup is returned by TableMove when a member shows a roll and has
	// none under the cup.
	ErrNoCup = errors.New("no roll under the cup")

	// ErrBeatNotPassed is returned by TableMove when a roll is shown before
	// the game's beat has passed.
	ErrBeatNotPassed = errors.New("the beat has not passed")

	// ErrNotShown is returned by TableMove when a member rolls or keeps while
	// their roll is still under the cup.
	ErrNotShown = errors.New("the roll under the cup is not shown yet")

	// ErrAlreadyWatching is returned by TableMove when a member who is already
	// watching this hand watches again.
	ErrAlreadyWatching = errors.New("already watching this hand")

	// ErrAlreadyTurned is returned by TableMove when a member who has turned a
	// die this hand turns another.
	ErrAlreadyTurned = errors.New("already turned a die this hand")

	// ErrCheatNotAllowed is returned by TableMove when a member turns a die at
	// a table that allows no such cheat.
	ErrCheatNotAllowed = errors.New("cheat not allowed at this table")

	// ErrBarred is returned by TableMove when a member the table has barred
	// asks to sit.
	ErrBarred = errors.New("member barred")

	// ErrTableClosed is returned by TableMove when a member sits at, or deals,
	// a table that is closed.
	ErrTableClosed = errors.New("table closed to play")

	// ErrTableFromBeforeTheChange is returned by TableMove and Tables for a
	// table whose sitting was saved before the table held its guards' coin on
	// their sheets (the old shape, which is never migrated and never reset).
	// The rest of the run works.
	ErrTableFromBeforeTheChange = errors.New("table saved before the table changed")

	// ErrCannotCover is returned by TableMove when the dealer cannot be dealt
	// in: their coins do not cover the stake, or they are sitting out.
	ErrCannotCover = errors.New("the stake is not covered")

	// ErrCannotPayAtTable is returned by TableMove when the table's Door
	// refuses a payment the table could not go on without: a stake or a fine
	// the wallet cannot cover after the deal asked and was told yes, or a
	// cheat's use the player has none left of. Nothing is saved.
	ErrCannotPayAtTable = errors.New("the table cannot be paid")

	// ErrInvalidUnpackRequest is returned when Unpack's ItemID is empty or
	// its Quantity is nonpositive — a caller defect in the request's shape,
	// the same convention ErrInvalidTradeOffer already applies to Trade.
	ErrInvalidUnpackRequest = errors.New("invalid unpack request")

	// ErrNotAPack is returned when Unpack's ItemID does not name a pack.
	// Wraps equipment.ResolvePackContents' own (value, false, nil) —
	// "doesn't apply," not an error there, the same npcs.VendorInventoryFromNPCData
	// convention — into this seam's own sentinel.
	ErrNotAPack = errors.New("item is not a pack")

	// ErrBadPackContents is returned when Unpack's target IS a pack but one
	// of its own Contents lines does not resolve against the catalog — a
	// content-authoring defect rather than a caller mistake. Every pack in
	// the current catalog is verified clean (equipment's own
	// pack_contents_test.go); reachable only if a future pack ships broken.
	ErrBadPackContents = errors.New("pack contents do not resolve against the catalog")

	// ErrLevelNotOffered is returned when THIS BUILD cannot put a level in
	// front of a player: the level's requirement row asks for a kind this
	// seam was never taught to offer, or one of its spell options is an id
	// the ref catalog cannot name.
	//
	// PROGRAMMER- AND CONTENT-FACING, which is why it is separate from
	// ErrBadLevelRequest below — the same split ErrCannotAfford and ErrBadCost
	// keep. Nothing the player did produced it and nothing they can do will
	// clear it; a host should say "this level cannot be taken here yet"
	// rather than "your request was wrong", and whoever debugs it should be
	// sent to the rulebook rather than to a client.
	//
	// It is raised by [Manager.NextLevel] as well as [Manager.LevelUp], and
	// THAT is the point: refusing at the READ is what keeps a client from
	// being shown a confirmation the write would refuse. A seam that offered
	// the level minus the part it could not translate would hand the player a
	// menu whose missing row looks exactly like a row that was never there —
	// the invisible failure the package charter names for every producer.
	//
	// The message names what could not be offered: the requirement kind
	// ("subclass") or the spell id with no canonical ref.
	ErrLevelNotOffered = errors.New("this build cannot offer that level")

	// ErrBadLevelRequest is returned when the LEVEL-UP REQUEST is wrong: a hit
	// point method this verb does not offer, a submission naming a choice the
	// level never asked for, a selection that is not a canonical ref for a
	// spell this build carries, a subclass or fighting style choice that is
	// not exactly one canonical ref of its kind, or anything the rulebook's
	// own Advance reports as an invalid argument — a count that does not
	// match, an option that is not on the list (a subclass or style it does
	// not offer), a spell the character already knows.
	//
	// The caller-facing half of the split described on ErrLevelNotOffered, and
	// the one a host maps to InvalidArgument. The rulebook's own words ride
	// along as TEXT rather than as a wrapped error, for the reason
	// translateResolution gives: a host matching on rpgerr's codes would be
	// coupled to a module this seam exists to keep replaceable (S2).
	ErrBadLevelRequest = errors.New("invalid level-up request")

	// ErrCannotAdvance is returned when the character MAY NOT take a level
	// right now: its experience has not earned one, it is in a fight, its
	// stored record cannot be advanced from, or the level names a class that
	// is not its own.
	//
	// A fact about the game rather than a defect, which is why it is not
	// ErrBadLevelRequest: the request was well formed and the answer is no,
	// and the same request succeeds once the character earns the experience or
	// the fight ends. A host maps it to FailedPrecondition.
	ErrCannotAdvance = errors.New("character cannot take a level now")
)

// SeenError is [ErrSeen]'s detail: the watchers the player can see among
// those that see them (the-world-runs R11, rpg-project#768).
//
// FILTERED THROUGH THE PLAYER'S OWN SIGHTINGS. The composition refuses with
// every watcher that sees the mover, and a watcher may see the mover while
// staying hidden from it: a zone-only watcher, or a sight that is not
// mutual. The intel law is testimony per observer, so the player learns
// only what their own sightings hold: a watcher is named here only while the
// player sights it live. When none are, Watchers is empty and the refusal
// says only that the player is seen, with no name and no count.
type SeenError struct {
	// Watchers are the member ids of the watchers that see the player and
	// that the player sights live, sorted by id. Empty when the player sees
	// none of them.
	Watchers []string
}

// Error says the member is seen, and by whom when the player can see them.
func (e *SeenError) Error() string {
	if len(e.Watchers) == 0 {
		return ErrSeen.Error()
	}
	return fmt.Sprintf("%s by %s", ErrSeen, strings.Join(e.Watchers, ", "))
}

// Unwrap makes errors.Is(err, ErrSeen) true for this detail type.
func (e *SeenError) Unwrap() error { return ErrSeen }

// DoorHeldError is [ErrDoorHeld]'s detail: who bars the door, as the
// refused member sees it (rpg-project#852, R7).
//
// THE COMPOSITION'S PUBLIC REASON, CARRIED AS WRITTEN. The encounter names
// the nearest holder the member observes ("the Guard bars the door") and
// otherwise no one ("someone bars the door"); the session decides nothing
// about who may be named.
type DoorHeldError struct {
	// Reason is the sentence a host shows the player.
	Reason string
}

// Error is the reason, or the bare refusal when there is none.
func (e *DoorHeldError) Error() string {
	if e.Reason == "" {
		return ErrDoorHeld.Error()
	}
	return e.Reason
}

// Unwrap makes errors.Is(err, ErrDoorHeld) true for this detail type.
func (e *DoorHeldError) Unwrap() error { return ErrDoorHeld }

// CannotMoveError is [ErrCannotMove]'s detail: who tried to move and what
// holds them, by the names their sheet gives (rpg-project#990). It is
// [ErrCannotMove] to errors.Is.
type CannotMoveError struct {
	// Member is who tried to move.
	Member string
	// HeldBy is what holds them, in the order their sheet holds it.
	HeldBy []string
}

// Error is the sentence the held player is shown: "You are Held; you cannot
// move.", naming every hold ("You are Held and Snared; ...").
func (e *CannotMoveError) Error() string {
	switch n := len(e.HeldBy); n {
	case 0:
		return "You cannot move."
	case 1:
		return "You are " + e.HeldBy[0] + "; you cannot move."
	default:
		return "You are " + strings.Join(e.HeldBy[:n-1], ", ") + " and " + e.HeldBy[n-1] + "; you cannot move."
	}
}

// Unwrap makes errors.Is(err, ErrCannotMove) true for this detail type.
func (e *CannotMoveError) Unwrap() error { return ErrCannotMove }

// ErrCannotSpeak is returned when a hold prevents a member from speaking.
var ErrCannotSpeak = errors.New("cannot speak")

// ErrCannotAct is returned when a hold prevents a member from acting.
var ErrCannotAct = errors.New("cannot act")

// ErrCannotAnswer is returned when a hold prevents a creature from answering.
var ErrCannotAnswer = errors.New("cannot answer")

// CannotSpeakError names the member and what keeps them from speaking.
// It is [ErrCannotSpeak] to errors.Is.
type CannotSpeakError struct {
	// Member is who tried to speak.
	Member string
	// HeldBy names the holds in their sheet's order.
	HeldBy []string
}

// Error is the sentence the speaker is shown.
func (e *CannotSpeakError) Error() string {
	return heldSentence("You", "you", "speak", e.HeldBy)
}

// Unwrap exposes the refusal's sentinel.
func (e *CannotSpeakError) Unwrap() error { return ErrCannotSpeak }

// CannotActError names the member and what keeps them from acting.
// It is [ErrCannotAct] to errors.Is.
type CannotActError struct {
	// Member is who tried to act.
	Member string
	// HeldBy names the holds in their sheet's order.
	HeldBy []string
	// Unread is why what holds the member could not be read, when it could
	// not: a sheet whose holds cannot be read cannot act (it fails closed),
	// and it is told why rather than as a hold it may not be under. Nil
	// when HeldBy answers.
	Unread error
}

// Error is the sentence the acting member is shown: what holds them, or, when
// that could not be read, why (a status this game does not have,
// [status.ErrNotInGame], is said so).
func (e *CannotActError) Error() string {
	switch {
	case e.Unread == nil:
		return heldSentence("You", "you", "act", e.HeldBy)
	case errors.Is(e.Unread, status.ErrNotInGame):
		return "You hold a status this game does not have; you cannot act."
	default:
		return "What holds you cannot be read; you cannot act."
	}
}

// Unwrap exposes the refusal's sentinel.
func (e *CannotActError) Unwrap() error { return ErrCannotAct }

// CannotAnswerError names the creature addressed and what keeps it from answering.
// It is [ErrCannotAnswer] to errors.Is.
type CannotAnswerError struct {
	// Target is the creature addressed.
	Target string
	// HeldBy names the holds in its sheet's order.
	HeldBy []string
}

// Error is the sentence the speaker is shown when the target cannot answer.
func (e *CannotAnswerError) Error() string {
	return heldSentence("They", "they", "answer", e.HeldBy)
}

// Unwrap exposes the refusal's sentinel.
func (e *CannotAnswerError) Unwrap() error { return ErrCannotAnswer }

func heldSentence(subject, lowerSubject, verb string, holds []string) string {
	if len(holds) == 0 {
		return subject + " cannot " + verb + "."
	}
	names := holds[0]
	if last := len(holds) - 1; last > 0 {
		names = strings.Join(holds[:last], ", ") + " and " + holds[last]
	}
	return subject + " are " + names + "; " + lowerSubject + " cannot " + verb + "."
}

// SavedByOlderVersionError is [ErrSavedByOlderVersion]'s detail: the
// sentence a player is shown, and why, for whoever reads the logs. It is
// [ErrSavedByOlderVersion] and [ErrInvalidWorld] to errors.Is.
//
// A CALLER SHOWS ITS Error(), found with errors.As: the verb's own wrapping
// (the encounter's id, the verb's name) is in front of it in the chain's
// text, which is for logs. Why stays as TEXT ([SavedByOlderVersionError.Why]),
// never as a chain a host could match the composition's sentinels on.
type SavedByOlderVersionError struct {
	// Why is the composition's account of what it could not load, for logs.
	Why string
}

// Error is the sentence the player is shown.
func (e *SavedByOlderVersionError) Error() string {
	return "This game was saved by an older version of the game and can no longer be loaded. Start a new game."
}

// Unwrap makes errors.Is(err, ErrSavedByOlderVersion) and
// errors.Is(err, ErrInvalidWorld) true for this detail type.
func (e *SavedByOlderVersionError) Unwrap() []error {
	return []error{ErrSavedByOlderVersion, ErrInvalidWorld}
}

// RestUnheardError is a short rest refused because a rester's song gives
// to everyone who hears them and the run's encounter cannot tell who does
// (resolution.ErrUnknownHearers, rpg-toolkit#3314). Nothing is spent and
// nothing is written. It is [ErrInvalidSession] to errors.Is: the run, not
// the request or a sheet, is at fault.
//
// A CALLER SHOWS ITS Error(), found with errors.As, as it shows
// [SavedByOlderVersionError]'s: the verb's wrapping in front of it is for
// logs. The sentence names no one, because whose song it is may be a member
// the reader does not know; Rester and Why are for whoever reads the logs.
// The encounter gives no cause ([encounter.Encounter.VoiceHearers] answers
// only "cannot tell"), so Why cannot say what it could not read.
type RestUnheardError struct {
	// Rester is the member whose song could not be heard out.
	Rester string
	// Why is the resolution's account, for logs.
	Why string
}

// Error is the sentence the player is shown.
func (e *RestUnheardError) Error() string {
	return "Who hears the song cannot be told here, so nobody rests."
}

// Unwrap makes errors.Is(err, ErrInvalidSession) true for this detail type.
func (e *RestUnheardError) Unwrap() error { return ErrInvalidSession }

// WindowOpenError is [ErrWindowOpen]'s detail: which windows are open and who
// each of them is waiting on.
//
// A LIST, NOT THE OLDEST ONE. The old FrozenError named a single window
// because the walk posed one at a time; a step can now ask every player
// reactor at once (ruling R3), and telling a refused caller about one of
// three would make the freeze look like it was about to lift twice before it
// did. Ordered by window id, which is pose order and is persisted, so a
// caller who asks twice is told the same thing twice.
type WindowOpenError struct {
	// Windows are the open windows' ids, in pose order. Same ids the REACT
	// declarations encode; a host may match them up.
	Windows []string

	// Audiences are who is being asked, one per entry of Windows and in the
	// same order. Kept parallel rather than paired into a struct because
	// this is a refusal a host renders, not a shape it acts on.
	Audiences []string
}

// Error names the freeze and who it is waiting on.
func (e *WindowOpenError) Error() string {
	if len(e.Audiences) == 0 {
		return "an interrupt window is open"
	}
	return fmt.Sprintf("an interrupt window is open: waiting on %s", strings.Join(e.Audiences, ", "))
}

// Unwrap makes errors.Is(err, ErrWindowOpen) true for this detail type.
func (e *WindowOpenError) Unwrap() error { return ErrWindowOpen }
