// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package session is the game server's single point of contact with the
// toolkit: a manager that composes composers.
//
// The encounter composition is the world — geometry, placement, perception,
// story, endings. This package is the table: it holds what is not the world,
// wires the pieces together, and gives the host one verb surface to call.
//
// # The loop
//
// The host implements the core repositories and then calls verbs with IDs.
// Optional exploration storage enables automatic discovery. The host never
// holds a domain object:
//
//	mgr, err := session.NewManager(&session.Config{
//	    Sessions:   sessRepo,
//	    Encounters: encRepo,
//	    Characters: charRepo,
//	    Events:          stream,
//	    Dice:            roller,
//	    PresentationIDs: presentationIDs,
//	    TurnDriver:      session.Driver(),
//	})
//
//	out, err := mgr.Move(ctx, &session.MoveInput{Session: s, Member: m, Path: p})
//	// len(out.Steps) < len(p)  =>  something stopped the walk
//	// out.Outcome != nil       =>  and that something was an ending
//	// out.Formed  != nil       =>  and that something was a fight starting
//
// Every verb is load, act, save, return. There is no setup call, no teardown,
// and no ordering for the caller to get wrong.
//
// # Operation coordination
//
// Config.Locker supplies host-owned exclusion for every public operation that
// names a session, from before its first repository read through its final
// save and event delivery. Reads and Launch use the same guard as writes.
// Release is deferred on the public call, so failures and panics release it too.
// The SDK stores no mutex or lock state. A nil Locker means the host serializes
// externally, not that concurrent load-act-save is safe. Managers sharing data
// must share a coordination domain, and callbacks must not synchronously reenter
// the same guarded session. Partial saves remain partial saves.
//
// The same locker holds the CHARACTER guard (rpg-project#542). The character
// verbs — Equip, Unequip, LevelUp — take no session: the character's seat
// (SeatRepository) says which run holds it, and the verb acts under that
// run's session guard, or under the character's own guard while unseated,
// reading the seat again under the guard it took. A seat changes only under
// both guards (Launch, Join, Exit, End, the commit that closes a run). Guards
// are always taken session first, then characters in id order, and no verb
// holds a character's guard while waiting for a session's.
//
// A VERB MAY ANSWER BEFORE ITS SAVE (rpg-project#879 R2). With
// Config.Continuations set, a world-clock Move whose next step pays a round
// answers with the steps before it (MoveOutput.Continues) and hands the rest
// (that step, the raise inside it, the steps after, the save and the
// delivery) to the host's ContinuationRunner with the session guard still
// held. The continuation gives the guard back when it ends, so the next verb
// waits for the world to finish, and delivery still waits for the save. The
// SDK starts no goroutine to run it. Without a runner every verb runs whole
// before it answers.
//
// Every character record a verb reads or writes goes through that verb's one
// sheet store (store.go): one ErrNoCharacter for an absent sheet, every save
// recorded on the verb's report.
//
// # What this package does not hold
//
// It holds no game rules. That is the charter, and it is checkable: read every
// file here and there is no die, no modifier, no threshold, and no decision
// about what any of it means. Verbs load, hand the world what the caller asked
// for, and report what the world says happened.
//
// It got there by giving one away. This package used to decide when an
// encounter begins: a walk read each step's perception delta, and a subject
// seen for the first time stopped the walk and opened a window for the walker
// to answer. That is a rule — and a wrong one twice over, since sight is not
// the only way a fight starts and a walker is not the only one who can see.
// The composition owns it now (rpg-toolkit#964), detecting contact wherever
// sight changes and starting the fight itself; the walk reads the result as
// news and stops because the walker is IN a fight.
//
// Dice are the same principle at the other end. A fight that starts by itself
// needs an order, so a host supplies the randomness (Config.Dice) and the
// RULEBOOK supplies the rule that turns it into an order. Neither the host nor
// this package writes initiative.
//
// # The one question this package answers for the world
//
// The composition asks who is standing, and this package is what answers
// (rpg-toolkit#1079). That looks at first like the charter breaking, and it is
// worth reading closely, because it is the shape every future capability will
// have.
//
// The composition cannot hold hit points — its go.mod cannot import the
// rulebook, by law — so defeat is a fact it can only be TOLD. It takes a
// capability: member IDs in, member IDs out. Something has to implement that,
// and the only layer that both knows what a sheet is and holds every sheet for
// the call in progress is this one.
//
// WHAT THIS PACKAGE CONTRIBUTES IS THE LOOKUP, NOT THE RULE. standing.go finds
// records — a monster's in the session record, a character's behind the host's
// repository — and resolution returns the root rulebook's Participation for
// each. participation.go maps those typed facts to encounter scheduling and the
// session-owned LifeState/DeathSaveProgress projection. It contains no hit-point
// threshold and never asks StatusView for unrelated display data.
//
// Read the files and the charter still holds: no die, no modifier, no threshold.
// Dying retains initiative for an explicit Death Save, Stabilized auto-passes,
// Dead/Defeated leave the turn order, and PartyDefeated is supplied from the
// requested player party. Those are provider answers carried through the seam,
// not rules recreated here.
//
// Downed is this seam's word for zero hit points, and its opposite is up. It is
// deliberately not "down", which also reads as PRONE — a posture condition the
// rulebook tracks and this package never gates on (Kirk's ruling,
// rpg-toolkit#1084). The composition underneath keeps its own "down", which is
// persisted in every stored world; kindOf is where the two meet. See ErrDowned.
//
// # Compiled declarations are the execution trust boundary
//
// Afford is the one current action surface on the turn clock. It compiles the
// member's Attack variants, one Move and EndTurn offer, one Activate offer per
// thing the member carries, and one Cast offer per known cantrip or spell this
// build can cast — known content with no cast definition mints no row at all,
// which is the one absence here that is not about the turn. An active Dying
// character additionally receives one explicit Death Save offer before normal
// downed blockers. It projects only seam-owned values and gives each compiled
// offer an opaque deterministic selector. Attack, Cast, DeathSave, and EndTurn
// require that ID back; Move requires it on the turn clock and requires it
// empty on the world clock, where Afford offers no Move row (free-roam
// movement is undeclared). On the world clock Afford offers Attack, Activate,
// Cast and Speak, priced in rounds of the world (rpg-project#785).
//
// An Activate row is one per thing, and a feature that describes options is
// one row per option ("Step of the Wind: Disengage"), each with its own ID
// (rpg-project#1984). The option is part of the row's identity
// (AbilityRef.Option, beside the giver): the ID the client echoes is what
// names it, and the client never supplies an option itself. Activate compiles
// the selected row from its option and pays it at the door; an option the
// sheet no longer describes is ErrStaleDeclaration, never another option.
//
// A mutating verb reloads current state, regenerates only its own offer, and
// selects the echoed ID before touching dice, movement, storage, or story.
// Turn-clock Move therefore never inherits Attack pricing, target-view, or
// participant-cast dependencies; Afford still compiles all verbs from one actor
// snapshot. Unknown,
// mismatched, now-unavailable, and target-invalid selection is
// ErrStaleDeclaration; omission is ErrNoDeclarationID. IDs are selectors, not
// authorization or idempotency tokens: the host still binds the acting member
// to its authenticated caller.
//
// A compiled Attack, and a compiled Cast that makes a spell attack, also
// carries Declaration.StatusRows: each effect of the actor's statuses
// bearing on the action, with the rulebook's answer (rpg-project#520). Rows
// that read differently by target ride TargetCandidate.StatusRows. Afford
// alone attaches them, after every gate and selector is settled; they never
// grant, refuse or select an action.
//
// Declaration.Information says what the action IS: its noun owner's prose and
// its typed base facts (combat/actions.Describe) rendered once, here, as label
// and value rows the host copies. It is attached in Afford alone, directly
// after status rows, so it never changes Available, Why, ID, Candidates or
// StatusRows. Session authors prose only for the verbs it owns and the
// opportunity attack it names; option and reaction prose rides window payloads
// unchanged through a freeze. The declaration ID hashes an explicit allow-list
// projection of the definition (selector_projection.go), so prose can never
// reach identity, and a test classifies every field of the definition's type
// tree as mechanical or prose (toolkit#1987).
//
// The compiled object never crosses S2. For Attack it privately carries the
// complete priced definition, matching resolution cost/readied payer, shared
// candidate preflight, and one raw participant-data cast. Compilation strictly
// exercises that cast through the same public character/monster load-and-attach
// APIs resolution uses. Execution reuses those exact raw participant values and
// never refetches a participant after selection. EndTurn is intentionally
// clock-only; it does not inherit Attack/Move sheet, standing, or economy gates.
// DeathSave selects before generating its one host-supplied opaque
// PresentationID or rolling. It saves the returned character first, records the
// same typed result second, and exposes only the actor's recipient-local Seq;
// the pending global Story sequence remains an internal append-order assertion.
// Attack mints its own PresentationID at the same point in its order — after
// selection, before the dice — and carries it onto AttackOutput and onto the
// struck/missed beat every witness reads, so one roll is one token at the
// table. An undeclared swing (a monster's strike, a reaction) carries none,
// and so does every attack beat recorded before the field existed; empty
// reads as "no shared presentation" rather than as a defect.
//
// # Concealment, and the numbering that keeps it secret
//
// The living-world slice (rpg-toolkit#1375) added a verb and a law, both in
// the shape this package already had.
//
// Discovery is automatic: a member who comes near hidden content makes the
// check, and there is no verb that searches. Every rule that keeps a secret
// secret stays in encounter; this seam adds only its usual wiring. The two
// capabilities a concealed world refuses to build without are supplied from
// here the way Participation is
// (conceal.go): a check resolver that stages the member's stored record and
// hands it to resolution — which loads the character with the statuses it
// holds, selects the best listed approach, and rolls with the check
// chain firing on its own lawful bus; records in, answers out — and a
// witness answered from the same sight seam the percepts use.
// Member-shaped reads — Atlas,
// Doors — answer from the composition's per-member projections exclusively;
// the unscoped reads are the host's internal whole truth and do not cross
// the boundary for a member-shaped question.
//
// The record's global sequence NEVER crosses this boundary (R30): what a
// member is sent is ordered by the record's own ids, an ordering key and not
// a counter, so no number tells a viewer about a beat they were not sent.
// Verb outputs carry no sequence at all. The per-member dense numbering and
// its persisted cursor left with the v1alpha1 stream (rpg-project#631, R29).
//
// # Automatic discovery and encounter-owned memory
//
// Config.CharacterConfig is a required CharacterConfigReader, keyed by
// character ID; NewManager refuses a Config without one (ErrIncompleteConfig).
// It is the host's character configuration (rpg-project#753 R2): what a
// player chose for the character across every session, written by the host's
// character verbs under the character's own guard. The session reads it and
// never writes it, so no session verb needs a lock wider than its session.
//
// Discoveries and attempt/re-arm state belong to the encounter's own saved
// World and Discovery data. Reloading/rejoining that encounter preserves them;
// a new encounter from the same template and character starts fresh. They are
// never exported to or imported from character configuration.
//
// Sharing is a choice (rpg-project#595, R8). The reader answers nil until the
// character chooses. One resolution reads it: an explicit choice wins, and a
// character who has not chosen is private. A host migrating an older record
// resolves it into that one answer before returning it. Resolution never
// writes, so a default is never saved as a choice.
//
// prepareExploration reads each player's choice at every write verb, stages
// character records and supplies only the resolved private/shared audience to
// RestoreDiscovery or Join, so a choice changed between verbs takes effect at
// the member's next write verb. Encounter owns proximity, eligibility,
// allowance and re-arming; resolution owns the actual check and returns dirty
// character data and sourced arithmetic. The normal first-admission long rest
// remains independent of this encounter-local discovery lifecycle.
//
// A changed choice neither backfills a new recipient nor erases anyone's
// learned knowledge.
// KnowledgeOutput.DiscoverySharing answers from the reader through the same
// resolution, so a changed choice reads back at once, before the encounter's
// copy takes it up at the next write verb; a reader error refuses the read. The `discovery_checked` beat carries the provider's
// actor, applied skill, verdict, total and calculation, never a hidden subject
// or DC. Successful teaching and failed-check narration keep the composition's
// captured audience and the existing dense per-recipient live/Story numbering.
// Reads do not roll, and delivery waits for the persistence reports. Partial
// saves still obey S6 rather than claiming multi-store rollback.
//
// # Observed NPC appearance
//
// Launch carries a compiled placement's optional AppearanceRef into the
// encounter member/reserve record without changing its rules ref or faction.
// PublicMember.AppearanceRef is projected only from the requesting member's
// sight testimony. Never-seen NPCs remain absent; remembered or legacy holdings
// are never enriched from newer live member content or a reloaded dungeon.
// Empty preserves legacy model resolution. This seam does not resolve an asset
// catalog or derive a model path. Knowledge uses the same roster projection.
//
// MaterialChannels follows the same launch and observed-identity path. The host
// owns detached target/channel DTOs, not aliases of encounter internals. Default
// remains absent, Off has no multiplier, and Scale retains its explicit positive
// multiplier, including one. Roster reads never enrich remembered/legacy channel
// values from current member content; no resource catalog or illumination rule
// is consulted.
//
// DefaultActivityRef follows the same launch and captured-identity projection.
// It is the authored presentation default, not a current animation phase or
// gameplay command. PublicMember.DefaultActivityRef remains empty for legacy
// missing observations; the seam never supplies a newer live default instead.
// Activity catalogs, supported clips and playback timing remain consumer-owned.
// StatusActivityRef and StatusVisualRefs are what a held status shows on a
// body: the one activity its statuses say it does (the status given last
// plays) and the visuals drawn on it. The seam answers the encounter's optional
// StatusShows question on the same value it installs as the HeldStatuses seam,
// from each sheet's own SeenAs, and the encounter captures the answer into each
// observer's sight testimony. The roster hands each viewer what THAT viewer
// captured, for creatures and for players, so a member no longer in sight keeps
// what was last seen and a never-seen member has no row. The viewer's own row
// is read from the viewer's own sheet. Both are separate from
// DefaultActivityRef and plain strings; which one a screen plays is the
// screen's.
//
// A TableAnswer may independently carry an ActivityCue captured on its selected
// spoken record: the cue a creature is seen performing as it answers, on the
// pick's own TableAnswer (its words ride the SpeechAct). The seam preserves
// its reference and positive sustain count; it never joins current authored rows
// to an old act. Absent legacy cues stay absent, malformed present cues retain
// the fold's undecoded-data refusal, and playback remains a live-consumer concern.
//
// # Holds and refusal wording
//
// The sheet seam supplies what holds a character or monster from moving,
// speaking, or acting to the encounter. The encounter owns its verb doors;
// the sheet's ledger owns payment. The session words these existing refusals
// for the caller and uses the same sentence in unavailable offers. A hold on
// speaking removes creature choices, not prop options. Checked prop options
// can be refused by a hold on acting. A creature known to be unable to speak
// is not suggested as a listener. An unreadable hold is not a reason to omit
// it: the offer is a hint and the door decides.
//
// The same seam carries holds on noticing to the encounter's speech audience.
// Sight already asks the sheet for its range. Hearing reads the sheet's
// passive Perception: for a creature that holds statuses, this is the answer
// of the sheet already loaded with those statuses; otherwise it is the
// stored stat block's number. Noticing adds no refusals or offers.
//
// # Permitted prop presentation
//
// Atlas.PropPresentations and every reveal body carry the provider's fixed
// render records in the same PropID namespace as prop/placed shapes. Mutable
// PropSighting.Presentation is captured with its observation, never enriched from
// current world/source state when returning memory; observed-empty carries none.
// These SDK-owned DTOs copy canonical pose and visual style, never infer visibility
// or collision. Opening-attached doors stay exclusively in the structural channel.
// The shared reveal decoder refuses malformed/duplicate records and conflicting
// door channels atomically. Missing legacy collections remain absent, not a request
// for an unrestricted authored document. Identity/finite-pose/light validation is
// transport integrity, not another gameplay rule or appearance lookup service.
//
// # Structural layout, on the same fixed-layout grain
//
// The promoted authored walls and doors (rpg-project#169) ride the pipeline the
// package already had. The composition decides which walls, cuts and doors a
// recipient may know — a wall is presented only when its raw static presence
// survives, a bound opening only when its own door identity is independently
// permitted, and a withheld opening is omitted whole so a visible wall carries no
// tell. This seam copies that answer: [Atlas.StructuralWalls] and
// [Atlas.StructuralDoors] carry the permitted records with their canonical-feet
// geometry. A wall also carries FootprintCells, the hexes its blocker
// footprint overlaps in order along the line (fog-of-war R9): fixed geometry,
// the same for every recipient, by which a client grades which stretches of
// the wall the recipient knows through [Atlas.Cells]. The session copies the
// list and never derives it. The cells_revealed and concealment_revealed payloads (and the
// deprecated room_revealed one, for stored stories) introduce full records
// through `structural_walls`/`structural_doors`, and replace a known wall's
// opening list through `structural_wall_openings_replacements`
// (CellsRevealedBody, ConcealmentRevealedBody, RoomRevealedBody). A present
// replacement with an empty/default opening list clears it; absence is a
// no-op. Historical full-row updates retain their whole-record upsert
// semantics.
//
// Wall Sections copy immutable visual spans in canonical feet into seam-owned
// DTOs. They follow the owning wall's already-decided permission, never a new
// prop/door identity or source lookup. Snapshot and complete reveal paths agree;
// malformed section facts refuse the whole reveal, and opening-only replacements
// do not rewrite this component. Absent legacy lists remain absent.
//
// Wall FaceFinishes copy the captured positive-z/negative-z material choices
// without resource lookup or regional mapping. Their lists are detached; reveal
// decoding refuses unknown/duplicate sides and blank refs as one whole body.
// Missing legacy lists stay absent. Opening-only replacements never change them.
//
// MaterialChannels also follows each permitted wall, prop and independent fixed
// frame. Snapshot/live projections agree and detach nested values. Canonical JSON
// presence validation remains with its owner; host reveal decoding refuses an
// invalid channel or duplicate target atomically. Opening-only replacements do
// not change wall channel intent, and frame values need no hidden-parent lookup.
//
// Optional frame spans and door FramePresentation copy the composition's
// independent captured appearance into seam-owned types. Spans, face lists and
// phase pointers are detached. Wrapped phase zero is explicit; absent phase,
// invalid spans and malformed face facts refuse the entire reveal, including
// otherwise-valid siblings. Legacy absence is never filled from a parent wall.
//
// NOTHING IS DECIDED HERE. projectAtlas is a field-for-field copy; the reveal
// decode is a shared helper that refuses a malformed or identity-less row whole
// rather than handing a client a half-applied patch. A fixed row carries no
// mutable state, no private placed id and no parent association, so an unknown
// door state stays unknown instead of turning a known doorway into wall; and a
// replay of an old beat never re-reads a newer world to enrich it. Legacy payloads
// without structural keys decode exactly as before.
//
// # Holdings: LootPreview, Loot, Hold, and the ending on the way out
//
// Slice 2 (rpg-toolkit#1496, ruled on rpg-project#368) adds two verbs and
// changes what a departure says, in the shape the package already had.
//
// [Manager.Loot] passes the target id unchanged; the composition decides
// whether it is a body or a placed thing. [Manager.Hold] takes a prop id.
// The composition owns reach, turn and visibility gates. The seam supplies
// the host's range, translates refusals and delivers item grants to the
// looter's sheet: custom items as stamped copies, rulebook items as
// catalogue inventory stacks. [Manager.Launch] seats body-loot grants for
// surviving authored weapons and explicit template armor, alongside custom
// equipment. These grants are not live sheet equipment. Loot leaves the
// body's one-per-character items the looter already owns and any further
// whole item IDs in [LootInput.Leave]. Held props still move together.
//
// [Manager.LootPreview] answers only the caller, whom the host binds to the
// looker. It returns item IDs, names, total counts, ownership from the looker's
// sheet, and held prop IDs and labels, without saving, telling, or writing a
// record. It uses the encounter's Loot gates except for the turn check; the
// down gate can read roster sheets, but ownership does not.
//
// LOOT'S ANSWER NEVER LEAKS THE QUESTION. Loot is offered on every downed
// member. Its response has no found list, count or flag. Intel reaches
// the looter as `concealment_revealed`, and each item taken off the body is
// a private `taken` beat. The `looted` beat names only looter and body. A looted placement leaves the floor
// without a holder; the encounter tells that beat only to the looter and
// witnesses. [LootAct] names the looter and the source: a member for a body,
// or a prop for a placement. The act carries no item ref or name.
//
// Player Atlas carries discovered fixed geometry; mutable prop and door
// observations arrive through View with current/remembered currency. An unseen
// pickup does not erase another observer's remembered placement. Knowledge
// restores geometry, observations, own carriage, placement and known identities
// from one loaded world with its recipient-local sequence cutoff. Cells-revealed
// events add fixed data; Sighted requests a fresh mutable view. Authoring's
// AtlasOf remains an unscoped world read, never a gameplay fallback.
//
// # Fog of war: seen now and discovery by cell (rpg-project#586)
//
// THE SESSION PROJECTS, NEVER COMPUTES. The composition learns cells one at a
// time and withholds the rest from AtlasFor; this seam copies that atlas.
// [ViewOutput.VisibleCells] is the composition's VisibleCellsFor answer for the
// viewing member alone — what their sight reaches now, a subset of their own
// atlas, never stored and never a party union — carried through View and
// Knowledge unchanged. A placed member's answer always holds its own cell.
//
// Each learning moment reaches its learner alone as a `cells_revealed` beat,
// the composition's per-member delta: partial regions carrying only the newly
// known cells, which a client merges by region id with union.
//
// EXIT SAYS WHAT IT DID NOT SAY BEFORE. The `exited` beat carries what the member
// walked out with and the authored exit they used, both empty for the
// ordinary departure; a departure that did not end the run drops what was
// carried on the cell they stood on (`dropped`); and a departure through a
// scenario's bound exit while holding its artifact fires that scenario's
// ending, which arrives through ExitOutput.Closed exactly as every other
// ending does.
//
// TAKE IS NOT A WORD THIS PACKAGE USES. It is reserved for the act that lands
// a thing in a character's inventory; a holding is run-scoped and writes no
// sheet.
//
// # The suspension spine, and what brought it back
//
// S5 and S7 were laws here through v0.2.0: Pending was the one suspension
// vocabulary, a frozen resolution was data, and an open window froze every
// change verb until it was answered. They went, because their only producer
// was the SDK deciding when a fight starts — and a spine with no producer is
// a shape no caller can reach: Pending always empty, Answer always refusing,
// a freeze branch no test can enter.
//
// NOTHING ABOUT THE CUSTODY DESIGN WAS LOST while it was gone. It lives in
// play/interrupt, whose own suite is that design's home: pose, audience,
// options, one-answer-per-window, and the ledger's persisted shape are all
// tested there, against the module that owns them. What retired was this
// package's ADAPTER to it.
//
// Wave 5 landed the first honest producer (rpg-project#316 rung 3). A monster
// walking out of a player's reach used to swing the player's sword for them;
// now it asks. The four things doc.go promised would come back are back, and
// the reference implementation was this module's own history at the
// rpg-toolkit#964 slice-2 commit:
//
//   - the ledger load in openForWrite, and its reject-never-crash handling of
//     a stored ledger no version of this module wrote;
//   - the verb classification for the freeze — [Manager.openForChange] refuses
//     every change verb with [ErrWindowOpen] while a window is open,
//     [Manager.React] uses openForWrite because a frozen session is exactly
//     the state it exists to operate on, and reads are exempt;
//   - restart survival: SessionData.Windows holds the questions, the
//     encounter's own blob holds the interrupted turn, and the two are written
//     encounter-then-session as every verb writes them;
//   - an answer path, which is NOT the old one, exactly as predicted. A
//     reaction's window has a third-party audience, two different options and
//     a payload that freezes somebody ELSE's step, so [Manager.React] shares
//     nothing with the walk's old Answer but the ledger underneath it.
//
// Three things are deliberately NOT here, and each is a ruling rather than an
// omission (rpg-project#392): only a monster's step asks, because players are
// never hostile to each other in any shipped dungeon; a window has no timer,
// because in playtest a visible freeze costs nobody anything; and every player
// reactor of one step is asked at once rather than serially, because the
// ledger already holds several windows and serial asking would need a memory
// of who had already held.
//
// # Laws
//
// S1 — the manager holds no domain state. Each verb loads what it needs, acts,
// saves, and drops everything. The game is turn-based; this costs little and
// removes an entire class of stale-in-memory bugs, with no sticky sessions.
//
// S2 — no inner type crosses the boundary. Exported signatures reference types
// owned here plus stable value types (spatial.Position), with explicit opaque
// persistence-shape exceptions at repository ports. Never a runtime encounter,
// combat, clock, intel or record object. This is what allows the
// modules underneath to be replaced without the host changing a line, and it
// is enforced by a test rather than by good intentions.
//
// S3 — repositories trade in data, not domain objects. Hydration happens here,
// where the laws are; the host stays storage.
//
// S4 — every verb is load, act, save, return.
//
// S5 and S7 — retired with the spine above, not repealed. When a resolution can
// suspend again they are the laws it suspends under.
//
// S6 — failure names its pieces. A partial save is an error with a populated
// report, never a silent shrug.
//
// S8 — construction is total. The manager refuses to exist without what it
// needs; there is no lazy discovery at call time.
//
// S12 — repositories are key-value. Every operation is get-by-id or put-by-id,
// so the host's store can stay a key-value store forever.
//
// The repositories point OUTWARD: this package calls them, the host implements
// them. That inversion is what lets storage be swapped, mocked, or held in
// memory without this package knowing, and it is the only structural idea here
// worth naming.
//
// S13 — one repository per data type. The seat is its own (SeatRepository):
// a different type with a different lifetime from the session it names.
package session
