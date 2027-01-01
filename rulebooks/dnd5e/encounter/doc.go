// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package encounter implements the free-roam encounter composition.
//
// An encounter is a composition with an outcome (Setup → play → Outcome).
// This module is the courier between play/clock, mind/perception,
// play/record, and tools/spatial: it hands one perception pass the presences
// and the geometry, lets deciders act on their own holdings, and appends the
// story to record.
// Members exit, encounters close; player activity pumps the clock, the world
// thinks on the tick. Participation is supplied by the rulebook: Down writes
// the story beat, Contact decides sides, and Turn independently retains,
// auto-passes, or removes an initiative slot. Removed members keep their map
// placement and roster entry. Party defeat and whether a one-sided bubble must
// retain turn order are likewise supplied group policy, never thresholds
// inferred here; party defeat takes precedence.
//
// LOCATION KNOWLEDGE IS ENCOUNTER-OWNED. mind/perception holds channel-
// sourced testimony opaquely; this composition gives creature sight payloads
// their strict Known(position), Lost(position) or Unknown meaning. Every
// payload is tagged: untagged coordinates are refused rather than read as
// known, and so are malformed, current-unknown and current-lost sight
// testimony on load. Other channels' payloads
// remain uninterpreted.
//
// A fight-time [MonsterView] keeps current sight in Seen, held known
// locations in Remembered, and held lost ones in Lost. Remembered members carry no concealed standing or
// reach fact, are never attackable, and have paths ending on the exact
// remembered cell. Held unknown testimony persists but is not actionable. A
// view is rebuilt after each driven move, so a visible-first driver such as
// behavior.Basic can abandon remembered pursuit for new sight on its next
// call.
//
// No arrival corrects a memory (rpg-toolkit#1691): a creature standing on a
// cell it remembers somebody on keeps the memory, stale and honest. What
// revises a driven creature's own memory is its own decision, and only two
// do (memory.go, rpg-project#668): a [Pass] that names [Pass.Loses] turns a
// remembered enemy LOST — the table's `toward` with nowhere left to walk —
// and a search walk ([Routed.GivesUp]) that ends turns it UNKNOWN. A player's
// memory is never revised.
//
// The composition holds no rules of its own that it could hold instead.
// InitiativeRoller, Participation, and Sight are SUPPLIED at construction and
// consulted during play, never defaulted (rpg-toolkit#1033). The constructor
// fields are Capabilities.Participation and Capabilities.HeldStatuses, each
// refused when nil (ErrNoParticipation, ErrNoHeldStatuses); nothing defaults to
// everyone active or to nobody holding anything. Randomness, life-state
// participation and light remain facts this module asks for rather than facts
// it knows (C1).
//
// Every member is on exactly one clock (R6). The world tick is the default —
// free roam is not a mode, it is where you are when no fight has pulled you
// elsewhere. A fight is a turn bubble: Form pulls its members off the world
// clock into a caller-rolled order (R7 — initiative arrives from outside),
// a straggler joining a fight under way rolls initiative and is placed by the
// join rule (rolled by the initiative seam, placed in the order, recorded on
// the transferred entry), Transfer is the caller-placed verb that moves a
// member in or out at a chosen slot, EndTurn advances the fight, and Dissolve re-homes everyone to the tick. A fight also ENDS ITSELF when a
// supplied Remove leaves it without a Contact side — [ByDefeat], with no
// caller, the mirror of sight starting one. Everyone not in the fight keeps
// free-roaming while it runs; everyone in it is the fight's alone — Step is a
// world-clock verb and will not act for a fight member, and a fight member is
// not on the world clock for the world to think for. Which clock somebody is
// on is always askable, per member, via ClockOf.
//
// # Observed rule context
//
// ObservedContext returns detached current sight facts plus the observer's own
// placement. Distances are measured between those projected positions, not live
// target cells. Pair relationships share BelievedStance's owner and retain the
// original observer. Each sighted member carries the statuses the observer saw
// it holding at the moment of sighting, unfiltered (rpg-project#520 R16). Missing
// observed standing, hands, statuses or relationships remain absent; memories
// and other sensory channels do not supply current sight facts. The read
// consults no live participation, equipment, statuses or sight capability and
// never refreshes perception. Its universe is observations, not all
// participants: it cannot prove no unseen neighbor exists, expose target senses
// or any status state beyond what was seen held, or decide whether a rule
// such as a damage benefit applies.
//
// # Movement passage
//
// CellAt returns the most restrictive contribution on a cell and an error if
// its participation or geometry cannot be read. Nonhostile creatures permit
// passage, not stopping. Living creatures still occupy space when down;
// death frees their space without erasing their position. Blocking terrain,
// props, doors and other occupants still win over a passable body. A pause
// during passage restores both positions without admitting a new arrival.
//
// A route query assesses participation once for its bounded search. A step
// and each new query obtain fresh participation; no assessment survives a
// mutation. Query failures remain errors through route, driven-walk and resume
// callers. An ordinary placement refusal stops a driven walk; a failed query
// requires the caller to discard the encounter without saving.
//
// # The act id (rpg-project#627)
//
// EVERY BEAT OF AN ACT CARRIES THE ACT'S ID as its record correlation, and a
// beat outside any act carries none (act.go). The id is `<verb>:<id>`, minted
// by [Encounter.OpenAct] from the record's own id space, and stamped on every
// beat of the act both as the correlation and as the record tag [ActTag]. The
// open acts are an in-memory stack that is never persisted: a beat carries
// the top of it, a driven creature's intent (`move`, `attack`, `pass`) and
// its world-clock pick (`time`) open their own acts on top of whatever host
// verb drew them, and [Encounter.CloseAct] restores the outer one. A reaction
// reopens its trigger's id rather than minting one (Law 2), and the one act
// that outlives a call — a walk or strike held by a reaction window — travels
// on the pause, where [Encounter.PausedAct] reads it and the resume walks on
// under it. A beat's At is the world clock's high-water in rounds.
//
// E1's `<verb>:<first seq>` form left with the v1alpha1 stream
// (rpg-project#631, R27). [Encounter.ReadRecord] reads the whole retained
// record after an id, every audience included — the debug stream's source.
// The record's ids draw on [SetupInput.IDs], the wall clock by default.
//
// # Behavior diagnostics
//
// Canonical behavior inputs are described by [BeatBehaviorConfig], once per
// member's immutable configuration. [BeatBehaviorDecision] carries actual
// one-pass machine alternatives and composer commit dispositions. It references
// the [BeatAnswered] record containing the selected table's arithmetic; a
// repeated no-candidate answer suppressed from narration keeps its verdict in
// diagnostics instead. [BeatBehaviorWork] separately reports actual partial,
// paused and completed work and retains its decision-record backlink on a pause.
//
// These records have no player audience. They neither teach observations nor
// replace the designated body's state beats; the host gates the debug record
// surface. Configuration symbols contain original bound inputs, never current
// editor source or a second live progress store. A host pruning the record must
// archive its symbols for later inspection; current session captures are unbounded.
// Missing symbols cannot be reconstructed from today's source.
//
// # Time on the world clock (rpg-project#465)
//
// The world clock advances ONLY BECAUSE SOMEBODY ACTS. A walk pays one round
// per PACE — every CellsFromFeet(SpeedFeet) cells of the speed the walker's
// sheet answers through Sheets at that step, the remainder carried on
// the member and persisted. Every verb the turn clock would price as an action
// pays one round for its actor, after its outcome has landed: Speak, Unlock,
// Interact, Loot, RecordCast, RecordActivation. [Encounter.LootPreview] is a
// read, not an action. A fight round wrapping pays one round PER BUBBLE
// MEMBER, each naming itself.
// Standing still is free, said plainly: a party that talks to a goblin and
// waits sees nothing move.
//
// Every advance names its MEMBER as the driver, never a literal "world". The
// leaf accrues by driver as max rather than sum, so four players walking six
// cells together is one round and not four — and a driver called "world" would
// have made a long fight the front runner forever.
//
// When time passes, THE WORLD THINKS inside the call that raised the high-water.
// Canonical behavior instances explicitly subscribe to world `time` or fight
// `turn` opportunities; clock notifications grant neither. The supplied Driver
// runs first, then a Delegated decision selects once through the actor's Composer.
// Empty compositions invent no policy. Only actual execution can complete selected
// work; partial/blocked movement retains it, and a held turn resumes without a
// second roll. A creature walking into opposed sight forms or joins a fight by
// the ordinary path.
//
// # Translating a selected answer
//
// [IntentForAnswer] turns an already-selected behavior answer into the ordinary
// [TurnIntent], using only the supplied observer-local view and its budget. It
// never selects a row or rolls again. Translation is not execution or completion:
// a routed turn ending, or a budget-exhausted Pass, does not prove arrival.
//
// # Hearing
//
// A queued heard occurrence carries its own kind through save/reload and delivery,
// even when another sound arrives before the clock is raised. An absent kind
// remains unknown; delivery never reconstructs it from the latest holdings or
// exposes the private maker as a heard fact.
//
// A deed makes a sound (noise.go, rpg-project#569 R4/R5): an attack recorded
// struck or missed clangs, a door forced by Strength crashes, a cast that
// delivered damage booms, and every line said on an answer row is a voice.
// The sound lands AFTER the deed, on every standing member other than its
// maker whose [SheetFacts.PassivePerception] beats the kind's DC plus five
// per region hop (a closed door on the way is one hop more). Nobody rolls.
// What lands is a kind and a place on the hearer's sounds channel and NEVER
// the maker; a player hearer also gets a [BeatHeard] addressed to them alone.
// A `fact` on a `time` row is taught to the speaker's witnesses AND to the
// hearers of its voice — the one place a fact's audience reaches past sight.
//
// # Discovery by cell (rpg-project#586)
//
// THE CELL IS THE UNIT OF KNOWLEDGE. Ordinary floor is not automatically
// known, and nothing teaches a whole region at once. A member learns a cell
// when the sight pass's [sightReach.reachesCell] answers true for it, when
// they open an edge door on that cell's edge (the door's two edge cells and
// nothing beyond), or when an explicit concealment reveal teaches it; the cell
// they stand on is always learned. A cell whose centre a sight-blocking
// footprint covers — a shut leaf in its own hex, a pillar — is learned when
// that cover's face is seen from a floor neighbour nothing else separates it
// from, and a footprint door so covered is sighted the same way; a cover the
// member has not found teaches nothing. Each learning moment is one per-member
// `known:cells` journal fact, audience that member alone, independent of
// creature testimony, and never forgotten within the run. The fact names its
// cells as axial row runs (q spans per r), the spelling a site's regions use;
// a fact an older save wrote one cell per entry folds to the same cells. A
// retired `known:room:<id>` fact from an older save loads and teaches nothing.
//
// [Encounter.AtlasFor] withholds every unknown cell, and every wall, door,
// doorway, fixed prop, start, exit and placement that touches only unknown
// cells; a door on the edge of a known cell is presented. Unknown floor adds
// no synthesized boundary — only concealment masquerades as wall, and the two
// masks stay separate: a concealed cell can be known (looked at) and still be
// withheld until its secret is found.
//
// SEEN NOW is [Encounter.VisibleCellsFor]: the known cells the member's sight
// reaches at the moment of the read, from the same reachesCell and never a
// party union. A placed member always sees at least their own cell. The live
// read never uses a stored visible set.
//
// A successful unrolled keyed unlock retains a seat's opening sweep and
// held target-door testimony in the developer [Encounter.ReadRecord] as
// `unlock_observation`. The opening look precedes world payment. The look
// at the end of the paid wake, if it has eligible observers, is its own cut.
// When the same door standing open makes a seat learn its concealment, the
// reveal's existing look contributes a later receipt to the same phase,
// after the reveal beat. It cannot add testimony to the earlier cut.
// A skipped floor sweep contributes no visible set and does not clear an
// earlier one. The receipt carries no atlas or attributed action and never
// enters any [Encounter.Story]. Normal save-time Record retention applies.
//
// READS ADVANCE A SHARED FOLD. The known-cells fold is carried forward over
// the append-only journal, so [Encounter.AtlasFor], [Encounter.VisibleCellsFor]
// and every sight pass may write to it while answering. An [Encounter] is
// therefore not safe for concurrent use, reads included: ingress is
// single-command, and a host serves each request from its own freshly loaded
// Encounter.
//
// Initial knowledge comes from the snapshot; every later learning moment that
// changes a member's atlas appends one recipient-scoped [BeatCellsRevealed]
// beat containing fixed data, not live contents: partial regions carrying only
// the newly known cells, merged by union.
//
// THE FLOOR IS DIVIDED TWICE (rpg-project#725, partitions.go). The authored
// regions own presentation: a name, a lighting, what the atlas groups a cell
// under and what [Encounter.RegionAt] answers. The WALL PARTITIONS own
// mechanics: the floor split wherever sight cannot cross — walls, every door
// measured closed, permanent opaque props — derived once per compiled site
// from its regions, walls and doors, never stored in [FieldData] and never
// sent. Hearing hops, the party's seats, where a blocked
// arrival looks for room, presence transfer and the secret-door masquerade
// read the partition ([Encounter.PartitionAt]); an authored region boundary
// decides nothing mechanical. A builder asks [PartitionFloor] for the same
// division before play: permanently occupied opaque footing no partition can
// claim leaves its region for existing scenery, not an undiscoverable region,
// and door and mutable-prop cells are never made permanently unowned by it.
//
// Holdable props, lootable placements, and door states join the creature pass in the same perception
// store. Subjects are qualified by kind, so equal member/prop/door names cannot
// overwrite testimony. Public creature reads retain member IDs; PropSightings
// and DoorSightings expose their respective observations with current currency.
// Loss of sight preserves memory. A prop's remembered placement is disproved
// only when all of its former spatial support is observed empty; omission alone
// never supplies a carrier or destination. Pickups and door changes notify
// actual witnesses, not everybody who remembers the subject.
//
// # Region ground appearance
//
// RegionInput.Ground is optional, opaque appearance: a base ref and explicit
// paint on owned cells. Construction converts paint cells once, captures a
// detached authored copy for persistence, and never derives movement, elevation
// or sight from a ref. Absence preserves the consumer's existing default.
// AtlasFor and every discovery payload restrict paint to their delivered
// region cells; no hidden paint map travels with a partial region. Saved
// appearance is immutable and is not enriched from later source edits.
//
// # Authored member appearance
//
// MemberInput and JoinInput may supply an opaque AppearanceRef, independent of
// rules, faction and position. It persists with the member or reserve record;
// the unscoped Member read does not expose it as a fresh observed fact. Sight
// refresh captures it in SightTestimony, so a held memory and a reload preserve
// the observed choice rather than joining against newer live content. Empty
// means no explicit appearance captured, including legacy testimony. Unknown
// location testimony still carries no facts. This module validates reference
// structure only, never asset-catalog membership or a model path.
//
// MaterialChannels follows that same observed ownership. Each opaque target
// carries optional normal/emissive intent: absent is default, Off is explicit,
// and Scale has a finite positive dimensionless multiplier. Explicit one stays
// explicit. The composition checks shape and copies nested values, never loads
// material resources or derives illumination. Unknown testimony carries none;
// a remembered member never acquires newer live channel values on reload.
//
// DefaultActivityRef follows the same authored/persisted/captured path,
// independently of AppearanceRef. It names an opaque presentation default,
// not a current animation phase or gameplay behavior. Missing legacy values
// remain empty; a memory never acquires a newer live default on load. Unknown
// testimony carries no activity fact. Activity catalogs, supported clips and
// playback timing are outside this module.
//
// What a held status shows on a member is captured beside the authored default,
// never in its place: [StatusShows], an optional question a host's
// [HeldStatuses] may answer, says for each member ONE body activity id and the
// visual ids drawn on it, and every refresh captures them into
// SightTestimony.StatusActivityRef and StatusVisualRefs (wire keys
// status_activity_ref and status_visual_refs, written only when present). They
// are sight facts, delivered to the observer unlike Statuses. A host that
// does not answer changes nothing; a memory keeps what it last saw; a Recheck
// re-captures them with the rest of every watcher's testimony. Ids are checked
// by shape only; the choice of which status's activity plays is the host's.
//
// A spoken Answer may carry a separate counted activity cue. It survives
// table/option persistence and is captured only from the selected leaf on the
// audienced answered record. No animation phase or completion clock is stored;
// gameplay never waits for it. An absent legacy cue remains absent rather than
// being reconstructed from a current content document.
//
// # Permitted ordinary prop appearance
//
// FieldInput.PropPresentations captures only typed appearance facts, not the
// editor document: opaque ref, canonical pose, visual scale/light and an optional
// standalone door binding. Decoration needs no fabricated blocker. AtlasFor
// filters fixed records through the same room/explicit-secret permission as the
// associated prop, or the point's declared-floor support for pure decoration.
// Mutable prop observations capture their presentation with the sighting: reads
// never join remembered shape with a fresh live pose. An observed drop uses the
// existing drop fact's floor placement/elevation; observed-empty carries no art.
// Definitions and captured observations persist with the encounter. No profile
// or runtime source-document fetch supplies a second answer. Opening-attached
// doors remain exclusively in the structural layout channel.
// MaterialOverrides carry nonblank surface/material identities with that same
// captured owner. They never resolve resources or define mechanical substance.
// All input, data and projection lists are detached; an absent list retains
// original authored appearance. Structural walls carry the same opaque choices
// only when their existing permitted-identity projection supplies the wall.
// FaceFinishes separately capture explicit positive-z/negative-z wall-face
// material refs. Known sides are unique, refs are nonblank, and every boundary
// is detached. They persist in the site's FieldData and follow that wall's
// existing projection; opening-only replacements never change them. This
// module neither resolves material resources nor infers regional wall charts.
// MaterialChannels travel with those existing static/observed owners as detached
// typed intent. Fixed door-frame channels are independently captured without a
// parent wall identity; opening-only replacement does not rewrite wall channels.
// Persisted presence is checked: a present null channel or an Off carrying a
// multiplier is not default. Empty legacy lists preserve persisted site identity.
//
// WallSection captures a once-placed visual replacement owned by a structural
// wall: an opaque ref and wall-local identity, centre and width in canonical
// feet. Its spans fit without overlapping each other or opening surrounds.
// Sections never create gameplay openings, contributors or door state. Input,
// site data, Atlas reads and reveal rows are detached; a hidden wall carries
// none, and opening-only replacements leave the captured list unchanged.
// Empty legacy lists preserve existing appearance and site identity.
//
// # Structural walls and their permitted cuts (rpg-project#169)
//
// The placed spans are the MECHANICAL truth — the rectangles a wall blocks
// with. Beside them a field may carry a fixed STRUCTURAL LAYOUT: one authored
// line with its stable placed identity, absolute canonical-feet dimensions and
// its openings, each optionally bound to an existing footprint door. It enters
// through [FieldInput.StructuralWalls], is validated at construction (references
// resolve, geometry is finite and positive, openings fit and do not overlap),
// persists through the site's [FieldData], and leaves as two flat [Atlas] collections:
// [Atlas.StructuralWalls] (a permitted cut list with no nested door metadata)
// and [Atlas.StructuralDoors] (every independently permitted door's actual
// canonical DoorID, ref, opening endpoints and dimensions).
//
// PRESENCE IS THE EXISTING PERMITTED-IDENTITY ANSWER, never a fresh visibility
// policy or a [DoorSighting]. A wall is projected only when its raw static
// presence survives [Encounter.AtlasFor]; a door, when its own raw static
// presence survives AND the existing door-identity concealment answer permits
// its canonical DoorID. A boundary can overlap both known and unknown floor;
// its own positive-area floor coverage permits it from either known side without
// revealing the adjoining interior. Footprint door observation uses that coverage
// with the existing sight evaluator, separately from standing/holding support.
// A permitted wall presents no floor of its own (fog-of-war R9): the cells its
// footprint overlaps ride the wall record as [AtlasStructuralWall.FootprintCells]
// and enter [Atlas.Cells] only as the recipient's sight learns them — the cover
// rule, which learns a closed leaf's threshold from beside its face.
// Explicit unfound floor secrecy remains.
// A hidden parent never conceals an unlisted door — the
// door record is self-contained and carries no parent id — and a hidden door
// leaves no tell, because its whole opening record is omitted. Known identity
// with unknown mutable state keeps the cut and copies no state.
//
// Optional [DoorFramePresentation] captures an aperture-fitted surround's
// visual span and explicit fixed-face looks. Extents enclose the aperture and
// fit without overlapping other visual cuts; they never replace passage width
// or mechanical footprints. Wrapped unitless U phases at the aperture centre
// carry no hidden parent origin. Catalog resources and repeat sizes remain
// outside this module. Input, site data, both Atlas reads and reveal rows are
// detached. The independently permitted door receives its own presentation;
// only a permitted opening receives the visual span, without a door identity.
// Equal copied values do not generate parent-later reintroductions or patches.
// Absence keeps legacy appearance; an empty face list keeps authored materials.
//
// A REVEAL CARRIES THE DIFFERENCE (structural_reveal.go, P2E). The existing
// cells_revealed and concealment_revealed payloads gain optional
// `structural_walls` and `structural_doors`: the new or changed projected rows
// by identity, computed from the same recipient-scoped [Encounter.AtlasFor] on
// both sides of the knowledge moment. A wall whose newly permitted cut changed
// is re-sent under its same id; an independent door the recipient already had
// is not duplicated; both keys are absent when nothing changed. An earlier
// payload is never enriched by a later discovery, and a fixed row carries no
// state, lock or parent association.
//
// # Concealment: the run composes its world (rpg-toolkit#1371, rpg-project#490)
//
// A field may declare CONCEALMENTS — one noun per secret, each with an id,
// the checks that find it, and the cells, doors and props it hides
// ([ConcealmentInput]) — and the composition acts on them. Who knows what is
// a journal of audience-scoped facts folded per member (world v0.3.0's
// journal + graph, seeded from the field at construction, persisted on
// EncounterData.Journal beside the holdings facts, in the order they were
// appended); two more capabilities arrive SUPPLIED, exactly when a
// concealment exists and never defaulted: [CheckResolver] rolls a find check
// when a placed player comes near, [Witness] answers who currently perceives a
// hidden door standing open. The
// laws, each pinned in concealment_test.go, conceal_test.go and
// conceallaw_test.go:
//
//   - DISCOVERY IS AUTOMATIC. Coming within a hex of a secret's hidden content
//     rolls one check per secret rather than per hidden thing, through
//     [CheckResolver.ResolveDiscoveryCheck]; the `discovery_checked` beat
//     carries the roll without naming what it was a roll for, so neither the
//     story nor the blob says whether there was something to find until a
//     check is beaten.
//   - ONE KNOWLEDGE MOMENT. A door carried its own find check and a region
//     its own flag until rpg-project#490, so finding a door revealed the
//     DOOR and the room behind it arrived only on perceiving that door open.
//     A concealment is one noun: finding it gives you its cells, its doors
//     and its props together. The causes are exemplary and not a closed set
//     — a beaten discovery check, an intel record, crossing a member door, stepping onto its
//     floor, perceiving a member door open, perceiving a creature standing
//     on it. PRESENCE PIERCES: an occupant of hidden floor knows it from
//     frame one.
//   - [Encounter.AtlasFor] and [Encounter.DoorsFor] answer as one member
//     under the never-authored yardstick: an unfound hidden door is absent
//     from every list and masked as an ordinary wall, whichever side or
//     sides of it are hidden (at the neighbouring run's height); hidden
//     cells, the props standing on them and the props the secret names are
//     byte-identical to never authored, and a region entry is TRIMMED to
//     what survives rather than dropped. A FOOTPRINT door may be a member:
//     it is withheld like a prop and the cells its rectangle stands on go
//     with it, which is how a rectangle with no crossing to mask keeps its
//     secret. Its BOUNDARY with visible space is not never-authored
//     (rpg-toolkit#1419): every crossing into hidden space — authored wall,
//     hidden door, or bare unwalled seam — reads as an ordinary wall,
//     because a wall a step cannot cross is the ordinary case and floor that
//     ends in nothing is the anomaly. Only a crossing wholly inside hidden
//     space, bordering no visible cell at all, stays withheld.
//   - The PROBE LAW: everywhere a door or prop id is spoken, a hidden one
//     the actor has not found answers not-found, byte-identical to an id
//     that names nothing. The MOVE LAW: a step stopped by one refuses
//     byte-identical to a wall.
//   - Reveals reach members as ONE recipient-scoped beat
//     ([BeatConcealmentRevealed] — the wire's CONCEALMENT_REVEALED), and a
//     hidden door's own state beats go to its actual witnesses. The beat is a
//     PATCH for the recipient's cached atlas, so it carries the secret's own
//     slice AND the walls they did not have a moment ago — the segments
//     newly presented to them, and the cells nobody stands on
//     (rpg-toolkit#1480). A client draws walls from segments, so a reveal
//     without them opens a secret onto a room with no walls. THE FRONTIER
//     STOP (second-round ruling): a step whose destination lies on hidden
//     floor is delivered only to that secret's knowers and the mover — the
//     trail stops at the concealment boundary, resumes on reveal, and is
//     never backfilled. Everything else non-detection stays full data until
//     v1.0 (sight-scoped movement with last-known ghosts is the ruling's own
//     named follow-up).
//   - STATE IS REVERSIBLE; KNOWLEDGE IS NOT (second-round ruling).
//     Concealment never globally ends — there is no [graph.Reveal] in the
//     seeding, only per-member pierces — so a re-closed door is a wall to
//     strangers again, while every member who ever perceived it keeps a
//     visible shut door, and a mapped room stays mapped, forever.
//
// A field that hides nothing requires neither concealment capability. Its
// ordinary cell discovery still uses the same persisted knowledge journal.
//
// # A check an activation made (rpg-project#2028)
//
// [RecordActivationInput.Check] tells the check one activation made as a
// [BeatChecked], right after the activated beat. The check is a fact this
// module carries and never judges: the skill is an opaque word, the pass and
// each verdict are recorded as the rulebook ruled them. Who reads it is the
// caller's to state, because it belongs to the use: [CheckToldChecker] (a
// Hide, a Search for a creature) or [CheckToldTable] (a Medicine check at an
// ally's side). The one rule this module adds is its own — who holds whom: a
// verdict is told, with its watcher's name and DC, only to a checker who holds
// that watcher live when the beat is told ([Encounter.nameIfHeld], the law
// [BeatSnuck] keeps); a verdict against a watcher she cannot see is not told at
// all, and a check told to the table carries no verdicts at all.
//
// # Discovery attempt policy
//
// ConcealmentInput.Attempts authors one policy for the whole discovery check,
// not an allowance per alternative skill approach. ResolveDiscoveryPolicy
// defaults omitted values to one attempt and a three-hex repeat reset
// distance. Explicit nonpositive counts and reset distances within the
// one-hex trigger range are refused. ToData stores the effective policy with
// all defaults resolved, and Load validates it.
// The distance-driven sweep runs in every encounter that declares a
// concealment, through the one [CheckResolver]: one hex triggers an available
// attempt, departure to ResetHexes re-arms an explicitly repeatable check, and
// return uses its next allowance. Counts and armed state persist; loading does
// not roll. The same captured placed-player audience receives the result beat
// and successful discovery when sharing is on. Private checks address the
// actor alone. What a run has found and spent lives in that run's
// EncounterData; nothing is imported from another encounter.
//
// # Sides: the run composes ONE world (rpg-project#375)
//
// One journal and one graph exist from Setup and from Load, whether or not
// anything is concealed (world.go). The graph declares every faction — the
// reserved `party` and `monsters`, and the ones the field authors — every
// member belonging to its faction, and a hostile-to or allied-with edge per
// direction between every pair from the declared and default dispositions
// (disposition.go). [MemberKind] stays a kind; WHO IS OPPOSED is the graph's
// answer: formation, fightIsDecided and surprise ask whether a hostile-to
// edge stands between two members' factions, and under the defaults that is
// exactly "a player and a monster", the whole table this module ran on
// before factions existed. Knowledge is facts with audiences in the same
// journal — `known:door:`, `known:region:`, `holds:`, `known:fact:`, and
// `settled:<stance>:<pair>` — each folded per member; a record may reveal a
// FACT, and the flip a fact causes is the graph's own: a Raise on the fact
// and a pair-settling projection, folded as the mind, so a scout who reads
// the letter changes nothing. A fight whose two sides stopped being sides
// ends with [ByStance]; a member holding the letter standing in the chief's
// region teaches the chief (presence transfer, on the same sweep occupancy
// pierces by). Nothing stores a stance: it is derived on every question and
// every load from the declaration plus the facts. StanceBetween is the one
// authoritative member-pair read — IsHostile and IsAllied are its two halves —
// and a member in no faction answers StanceNone there, never a neutral one; a
// pair naming a non-member is refused (ErrNotMember).
//
// # A pair turns BOTH WAYS, and one law nobody authors (rpg-project#493)
//
// A disposition's `until` is not the hostile-only, fact-only predicate this
// charter once described. It turns a declared pair to THE OTHER of hostile
// and neutral, in whichever direction it was declared: a hostile camp stands
// down when its `until` holds, and a neutral camp turns on you when its own
// does. `until` on `allied` is refused — an allied pair has nothing to
// become — and one disposition carries one `until`, so authoring can never
// oscillate a pair.
//
// FOUR PREDICATE FORMS, TWO GRAINS. `{ fact }` holds when the faction's MIND
// knows it, which is the audience grain above and the only form a mind is
// needed for. `{ down }`, `{ round }` and `{ stance }` are the world's own
// truth, true for everyone the moment they happen, and nobody's mind has to
// learn them (turning.go). A `round` is a FIGHT's round and never holds
// outside one.
//
// THE TURN IS PUBLIC AND IT IS A FACT. `settled:<stance>:<pair>` is what a
// turn writes — one kind per pair per stance, neutral projected before
// hostile so a pair its own `until` stood down can be turned again by an
// attack (the betrayed truce). Stances stay derived: the settled fact joins
// the declaration, it does not replace it, and a blob claiming a turn this
// field cannot produce is refused on load.
//
// AGGRESSION IS A LAW, NOT AN AUTHORED TRIGGER (rpg-project#493 R3, rebound
// by its R5 — not the atomicity rule of the same name below). Hostile
// intent delivered by a member of one faction to a member of a faction it is
// NEUTRAL with turns the pair hostile — faction-wide, publicly, immediately,
// through the same settle and the same `stance` beat an `until` uses. No file
// writes "if attacked, become hostile", and no file can turn it off.
//
// HOSTILE INTENT IS READ OFF THE DELIVERY, NOT THE DOOR (turning.go). An
// attack roll provokes hit or miss; a cast that asks that member for a save
// provokes even when nothing lands, because the attempt is the provocation;
// and a cast that delivers harm with no roll and no save at all — magic
// missile's shape — provokes on what it delivered. A delivery that is wholly
// a kindness provokes through none of them. Every one of them lands
// [DeedAttack] on the recipient, so a creature hurt by a spell testifies to
// it exactly as one hit by a sword does. An ALLIED pair is not
// turned: friendly fire is not betrayal in this cut. Because a turn makes
// strangers enemies where a later sight refresh would report only Refreshed,
// the stance site synthesizes that first contact and feeds it through the one
// formation path — precedence, surprise and straggler-join stay one set of
// rules (turning.go).
//
// A [KindWorld] MEMBER IS NOT A TARGET, THROUGH ANY HOSTILE DOOR
// (rpg-project#493 R4). The verbs refuse one by name, before anything is
// appended, and say how to author a creature that can be attacked instead:
// a swing, a spell attack, a save asked of it and a harmful gateless delivery
// are all refused, while a kindness — healing the merchant — still reaches
// it. A vendor that could hold an `attacked` deed could be provoked into its
// own attack rows, which is the opposite of the ruling.
//
// It is the ref check in the words this module has:
// a `dnd5e:npcs:*` placed by the session becomes a member of Kind world, and
// this composition may not import the rulebook that would name the ref (C1).
// Nothing else is spared — a player may be attacked, and so may every
// monster. A world member is also in no faction, so no pair turns around it.
//
// # Atomicity, and what R5 does and does not promise
//
// Verbs validate before they mutate, and the first validation failure wins
// (R5). That covers the common case completely: a rejected verb never touched
// anything.
//
// It does NOT mean a verb's MUTATE phase is atomic. Join and Exit each perform
// several fallible steps after their first mutation — refreshSight and
// appendBeat both come after placement and member registration — so a failure
// late in a verb can leave the in-memory encounter partially changed.
//
// The clock verbs are the same: Form moves members off the world clock one at a
// time and Dissolve re-homes them one at a time, so a failure mid-verb can
// leave a member between clocks — a state ClockOf reports as a defect rather
// than guessing (see its on-no-clock check).
//
// RecordTrain is the same shape for a reason worth naming, since the verb looks
// atomic: it consults Participation AFTER appending its last unit's beats, because
// those beats are the cause the consult reads (see [Encounter.RecordTrain]). A
// rulebook that cannot answer therefore leaves an outcome recorded and its
// consequences unworked.
//
// That is safe because of how this module is used, not by accident: every
// caller loads, acts, and saves, so a verb returning an error means the
// encounter is DISCARDED UNSAVED and the persisted world is untouched. There
// is no long-lived encounter to repair. Rolling back individual steps would
// buy nothing and would imply an atomicity the mutate phase does not have.
//
// The obligation this places on a caller is the whole of it: on error, drop
// the encounter. Do not save it, and do not keep using it.
//
// Design contract: docs/ideas/encounter/design.md (composition laws C1–C8).
// This is not a play/ leaf: the module composes published pieces and exposes
// one aggregate persistence pair at the host seam.
//
// THE SITE IS CONTENT THE RECORD REFERENCES (rpg-project#879 S5, site.go).
// The field compiles once per content into a [Site], keyed by its
// [SiteHash] and shared read-only by every encounter on that content through
// a [SiteProvider] (nil is [DefaultSites], the in-process default). The
// checkpoint, [EncounterData], names the site by hash and never carries the
// field; a host that stores the site piece ([Site.Data]) apart hands it back
// through [LoadEncounterInput.Site] on a process that does not hold it, and a
// hash nobody can resolve fails closed with [ErrUnknownSite]. What a cell
// sees with no face hidden from its observer is site data too, kept by the
// site per sight key, so a load does not sweep again what a game on the same
// site already swept.
//
// Every cell of a field lives in one dungeon-absolute space (docs/ideas/
// encounter-anchoring/design.md; regions since rpg-project#256, ADR-0044),
// governed by these laws:
//
//   - W1 (one geometry per field) — every field is hex, under ONE declared
//     orientation ([CanvasInput.Orientation], required). The square family
//     left with the room chain (#256): a region is painted on a hex grid,
//     and a second family would be a second frame for every coordinate to
//     be wrong in.
//   - W2 (nothing claims a cell twice) — the floor is the union of the
//     regions' cells and [FieldInput.Scenery], and every cell of it is
//     claimed exactly once. A cell listed twice, in one region, across two,
//     in both a region and the scenery, or twice in the scenery, is refused
//     (ErrRegionOverlap); touching is legal, sharing a cell is not.
//     SCENERY IS THE FLOOR THAT BELONGS TO NOBODY (rpg-project#360): a wall
//     stands on it, a prop sits on it, a sightline crosses it whatever
//     [Void] says, it is in every member's map, and nobody's feet touch it.
//     Standing is what an OWNER grants MINUS what a wall takes away: a cell
//     a wall leaves too little of is in [FieldInput.Sealed], and keeps its
//     region, its lighting and its archetype while losing its feet. So a
//     seat, a step and an ending's trigger cell ask STANDABLE, which is
//     owned-and-not-sealed, rather than merely whether there is ground —
//     and the atlas reports [Atlas.Sealed] because membership in a region
//     stopped implying it.
//   - W3 (a door edge joins two adjacent floor cells) — every crossing
//     handed to this module, wall or door, has both endpoints on the floor —
//     a region's or the scenery's — and adjacent under the declared
//     orientation (ErrEdgeOffFloor, ErrEdgeNotAdjacent).
//     The envelope is implied, never written: a crossing from floor into
//     void is a crossing nobody can make, and [Void] already says whether
//     sight crosses it.
//     THE AUTHOR NO LONGER WRITES THESE (rpg-project#360). A wall is a LINE
//     between two picked positions, and the compiler derives the crossings
//     it blocks, the cells it stands on ([SegmentInput.Footprint]) and the
//     cells it seals. What arrives here is still pairs, because pairs are
//     what a canvas registers; what a client DRAWS is [Atlas.Segments], the
//     lines themselves. Both come from one authored line, so they cannot
//     disagree.
//   - W4 (projection is a read) — RETIRED by #1106, and worth stating as
//     history because the whole shape of this module used to follow from it.
//     Rules and verbs stayed room-local and absolute coordinates appeared
//     only where the module REPORTED a cell; that reporting set grew until
//     it was everything, at which point the room-local frame underneath had
//     no readers left. #1106 compiled the authored rooms into one canvas;
//     #256 deleted the rooms. There is one frame, and ONE conversion into
//     it: every authored [col,row] pair goes through [HexCellAt] exactly
//     once, at construction (compileField), and no caller ever adds an
//     origin — the room-local seam (#1139) ceased to exist rather than
//     getting fixed.
//   - W5 (world facts are construction data) — a region's archetype and
//     lighting are authored, REQUIRED, carried unread, and persisted; an
//     archetype NEVER decides a mechanic (ErrRegionArchetypeMissing,
//     ErrRegionLightingMissing). Validated identically at Setup and Load
//     through the one shared compileField.
//   - W6 (the field is one canvas) — the floor's bounding box fits in a
//     single origin-centred hex grid, which always widens to hold it.
//
// A REGION IS A NAMED SET OF CELLS (#1108, #256). It is how a dungeon is
// AUTHORED — [RegionInput] lists the cells it owns — and what the runtime
// reports a place in (the partition, above, is what it decides outcomes in):
// [Encounter.RegionAt] says which region holds a cell,
// [Encounter.MembersIn] says who is standing in one, and [Encounter.Atlas]
// reports every region's cells, archetype and lighting beside the flat lists
// of props, walls and doorways. Membership is DERIVED from a member's cell
// wherever it is reported, never stored beside it.
//
// AND THE CANVAS ITSELF IS READABLE (#1114). Everything above DESCRIBES the
// map; [Encounter.Canvas] hands out the map, to read. It is the live room
// rather than a snapshot, so it goes out behind a view that refuses every
// write by name — see its own doc for why a copy is not an option and why a
// silent no-op would be worse than a refusal.
//
// Field size is bounded (maxFieldCells): a region is its cells, so the bound
// is on how many a field may list, which is also the size of the owner map
// this package keeps and the list the Atlas hands out.
package encounter
