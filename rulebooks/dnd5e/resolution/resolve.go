// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monstertraits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// Participant is one member's sheet on the way in. Exactly one of Character or
// Monster is set.
//
// A union rather than two slices so that "everyone in the interaction" is one
// ordered list — which is what R4's sorted attach order and R3's pass-everyone-in
// are both statements about.
type Participant struct {
	// Character is a player's sheet, loaded from the host's repository.
	Character *character.Data

	// Monster is a monster's sheet, either instantiated from the catalog or
	// loaded from the host's repository.
	Monster *monster.Data
}

// ID returns the participant's identity, or "" when the participant is empty.
func (p Participant) ID() string {
	switch {
	case p.Character != nil:
		return p.Character.ID
	case p.Monster != nil:
		return p.Monster.ID
	default:
		return ""
	}
}

func (p Participant) validate() error {
	if p.Character != nil && p.Monster != nil {
		// Both IDs, not p.ID() — which reads the character branch and would
		// silently hide the monster's when the two differ.
		return fmt.Errorf("%w: one participant carries character %q and monster %q",
			ErrBadParticipant, p.Character.ID, p.Monster.ID)
	}

	if p.Character == nil && p.Monster == nil {
		return fmt.Errorf("%w: neither a character nor a monster", ErrBadParticipant)
	}

	if p.ID() == "" {
		return fmt.Errorf("%w: no id", ErrBadParticipant)
	}

	return nil
}

// Input is everything one interaction needs. All of it is data (R2).
type Input struct {
	// World is the encounter the interaction happens in, as the host stored it.
	// Resolve loads it: the reload path, kept for a caller that holds no live
	// instance. Exactly one of World and [Input.Live] is set.
	World encounter.EncounterData

	// Live is the encounter the interaction happens in, as the host already
	// holds it loaded. Exactly one of [Input.World] and Live is set.
	//
	// A HOST THAT HOLDS THE ENCOUNTER LENDS IT rather than handing over its
	// data to be loaded a second time. Loading is the expensive half of an
	// interaction on a large site (rpg-project#753: a one-cell Move on the 10k
	// keep loaded the whole encounter twice, the second time here), and the
	// host's instance is the very world the data describes, post-whatever the
	// host just did to it.
	//
	// IT IS READ, NEVER WRITTEN, and its type says so: [LiveWorld] is the
	// read surface this package uses, nothing more. So [Output.World] comes
	// back empty for a lent world: nothing was done to it here that the host
	// does not already hold.
	//
	// The capabilities still validate as for World, and the Roller is still
	// the one this package reads. A lent world carries the capabilities the
	// host built it with; the ones on this input are not rebound onto it.
	Live LiveWorld

	// Sites resolves [Input.World]'s site hash (rpg-project#879 S5: THE SITE
	// IS CONTENT THE RECORD REFERENCES). The host's site provider, handed to
	// the load exactly as supplied, so a host that injected one never has
	// its world resolved against a process default behind its back. Optional:
	// nil is [encounter.DefaultSites], the in-process default. A lent world
	// is not loaded here and never asks it.
	Sites encounter.SiteProvider

	// Site is the site piece [Input.World] names by hash, for a host that
	// stores it apart from the checkpoint and a provider that may not hold
	// the hash yet: handed to the load, compiled on a provider miss and
	// refused unless it hashes to the world's site. Optional; nil resolves
	// by hash alone, and a hash the provider cannot resolve fails closed with
	// [encounter.ErrUnknownSite]. Refused beside a lent world, which loads
	// nothing.
	Site *encounter.SiteData

	// Participants are the sheets of everyone in the interaction. Pass everyone
	// (R3) — applicability is the effect's predicate, not the caller's guess.
	Participants []Participant

	// Places are the standing places' held statuses, as the host saves them
	// beside the sheets (rpg-project#1932): each place by the id of the
	// encounter's area it stands as. On the statuses path each is a holder
	// in the courier (courier_places.go); on the legacy path they are
	// carried untouched. Pass every standing place, as every sheet.
	Places []Place

	// Machine is the interaction to run.
	Machine Machine

	// Cost is what this interaction costs the actor who declared it. NIL IS A
	// FREE ACTION and is the common case today — only a caller that compiled a
	// price passes one.
	//
	// It is paid HERE, after pure machine preflight and before execution, and the machine is never told:
	// it cannot tell a swing that cost an action from one that cost nothing,
	// which is the ignorance the ruling asks for, because what an action costs
	// was already answered by whoever compiled the profile. See [Cost], and
	// "The door pays" in this package's doc.
	Cost *Cost

	// Budget is a second budget for the cost of THIS interaction, one the
	// payer does not own, such as an item's uses. The pools it owns are paid
	// from it; every other part of Cost is the payer's. Nil means the payer
	// pays everything, as before. It is the host's live thing for this call,
	// like Live, and is never part of a Cost, which is data. Only the opening
	// payment can use it; a spell's cost and a monster payer refuse it, and a
	// budget with no Cost is refused by Validate.
	Budget combat.PoolSource

	// Capabilities is every capability the encounter asks of its host,
	// handed to the world exactly as supplied. [encounter.Capabilities] is
	// the one list; resolution copies, defaults and swaps none of it.
	//
	// Carried, never consulted. This package loads the world, runs one
	// interaction and reads the world back out as data. It calls no encounter
	// verb: no EndTurn, form, Transfer, Exit, walk, search or sight refresh,
	// so no initiative, standing, sight, equipment, sheets, driver, check
	// resolver, witness or actor is ever asked. The encounter still refuses to
	// load without them, and an answer invented here would be this package
	// deciding a rule it holds none of: the caller that owns the sheets owns
	// the answers. Use [Actors] for the three actors a resolution never calls.
	//
	// Roller is the one member this package reads. It reconstitutes runtime
	// dice dependencies for effects that roll when triggered rather than when
	// loaded, such as Great Weapon Fighting and Undead Fortitude, and
	// resolution offers it to every attach path. It is REQUIRED here
	// ([ErrNoRoller]) although the encounter treats it as optional. It is not
	// the machine's roller: a machine that rolls carries its own.
	//
	// CheckResolver and Witness are required exactly when World carries
	// concealed structure, which the load door decides by reading the blob.
	encounter.Capabilities

	// Game is the game's statuses, built by the host's session from the
	// rulebook's and the site's. With it and no participant holding a
	// condition the call is on the statuses path ([callOnStatuses]): each
	// held status is loaded from it, worked on as a copy, and written back to
	// its sheet only when the call succeeds or pauses. Otherwise the call runs
	// legacy and held statuses are carried untouched.
	Game *status.Game
}

// Validate reports whether this input describes a resolvable interaction.
func (in *Input) Validate() error {
	if in == nil {
		return ErrNilInput
	}

	if in.Machine == nil {
		return ErrNoMachine
	}

	// ONE WORLD. Two would leave this package choosing which one is true, and
	// a lent encounter beside stale data is exactly the mismatch that choice
	// would hide. (None is refused where the world is taken: see world.)
	if !isNil(in.Live) && !reflect.ValueOf(in.World).IsZero() {
		return fmt.Errorf("%w: both a lent world and world data", ErrBadWorld)
	}
	// A site piece is the source of a world this package LOADS; beside a lent
	// world it describes nothing, and carrying it would hide which site the
	// host thinks is in play.
	if !isNil(in.Live) && in.Site != nil {
		return fmt.Errorf("%w: a lent world and a site piece to load it with", ErrBadWorld)
	}

	if err := checkBudgetHasCost(in.Cost, in.Budget); err != nil {
		return err
	}

	if err := in.validateDrivenDash(); err != nil {
		return err
	}
	if err := in.validateOnlyItsPrice(); err != nil {
		return err
	}

	// CAPABILITIES ARE SUPPLIED, NEVER DEFAULTED. The encounter owns the one
	// presence check and its sentinels; the sentinel is wrapped with %w so
	// errors.Is reaches it. The Roller is the one capability this package asks
	// for beyond that list, because its machines roll.
	//nolint:staticcheck // explicit: Validate checks capabilities only
	if err := in.Capabilities.Validate(); err != nil {
		return fmt.Errorf("resolution input: %w", err)
	}
	if in.Roller == nil {
		return ErrNoRoller
	}

	seen := make(map[string]struct{}, len(in.Participants))
	for _, p := range in.Participants {
		if err := p.validate(); err != nil {
			return err
		}

		if _, dup := seen[p.ID()]; dup {
			// Two sheets under one ID would attach twice and be written back
			// once, so the second load silently wins. Refusing is the only
			// honest answer.
			return fmt.Errorf("%w: %q appears twice", ErrBadParticipant, p.ID())
		}
		seen[p.ID()] = struct{}{}
	}
	// Last, because it is the only clause that talks about somebody in the cast
	// above: a cost names a payer, and whether the cast is one-sheet-per-ID is
	// the question that has to be settled before naming anybody in it.
	return in.Cost.validate()
}

// Output is everything the interaction produced. All of it is data (R2).
// [Output.StatusRoundCountChanges] and [Output.NextTurnsAwaited] report
// distinct facts from its bus; resolution does not keep world time.
type Output struct {
	// OpenedAreas are the runtime areas this interaction opened — a cast whose
	// area obscures sight opens one — in the shape the encounter opens them
	// with. Resolution does not open them: [Output.World] carries the area set
	// it was handed, and the host applies these to the live encounter with
	// encounter.AddSightArea, AFTER closing [Output.ClosedAreas], so the
	// encounter tells who is inside. Empty is the ordinary case.
	OpenedAreas []encounter.SightAreaInput

	// ClosedAreas are the sources whose runtime areas end: a caster whose
	// concentration ended during this interaction while an area it opened
	// stands. The host ends them with encounter.RemoveSightArea BEFORE opening
	// [Output.OpenedAreas] — a recast ends the old area under the id the new
	// one reuses. Membership is never written anywhere: a member is inside an
	// area exactly when the encounter says so.
	ClosedAreas []string

	// World is the encounter after the interaction, ready to be stored.
	// EMPTY when the host lent its encounter ([Input.Live]): the host's
	// instance is the world, and nothing here wrote to it.
	//
	// It round-trips even when the interaction never reads it. That is
	// deliberate: without it, Resolve is a saving throw with extra steps, and
	// load-act-save is asserted rather than demonstrated.
	World encounter.EncounterData

	// DirtyCharacters and DirtyMonsters are the sheets that changed, and only
	// those. A host writes back exactly what it is handed.
	DirtyCharacters []*character.Data
	DirtyMonsters   []*monster.Data

	// DirtyPlaces are the places whose held statuses changed, and only
	// those, each with what it holds now: a place this call opened (a cast
	// place), and one whose statuses were given, spent or ended. A place
	// holding nothing is gone: its area is also in [Output.ClosedAreas],
	// and the host drops what it stored for it.
	DirtyPlaces []Place
	// PlacesEnded is every status a place held that ended in this call,
	// told as the place's ([PlaceEnded]) and never as a member's ending.
	PlacesEnded []PlaceEnded

	// UsedUp is every thing a character's own spend used up during this call:
	// no slot, nothing left in any pool, and no pool that refills, so it left the
	// character's items. Each entry names the character it was used up by, as
	// [Output.DirtyCharacters] names a sheet, and the thing as that character
	// reported it. It is the saying of the character that paid, passed on: nobody
	// compares two inventories. The thing is already gone from the payer's
	// entry in [Output.DirtyCharacters]. Empty is the ordinary case.
	//
	// A cost is charged at the door, before any pause, so the output in which
	// the payment happened tells it; a [Resume] of that pause loads its
	// characters fresh and does not repeat it.
	UsedUp []UsedUpItem

	// DueStatuses is every status a use ran to its end owing: an ability whose
	// effect is a status an author defined is paid like any ability and gives
	// NOTHING here. This list says the status is now due, so the session gives
	// it later down the one road a line's status takes; there is no second way
	// to give a status. Filled only when the use was paid and ran to its end: a
	// refused use, or one that failed before its end, owes nothing and the call
	// returns no output at all. Empty is the ordinary case.
	DueStatuses []DueStatus

	// Outcome is every unit this call settled. With [Output.Posed] set it is
	// what settled before the pause, or nil when nothing did.
	//
	// A unit of the story is told in exactly one output: the one in which it
	// settled. A paused output tells what happened before the pause; the
	// resume tells only what happened after it.
	Outcome Outcome

	// Posed is what waits, or nil. The world, the dirty sheets, the hooks and
	// the concentration above are all still true — everything up to the pause
	// happened, and the cost was charged at the door before any of it.
	//
	// A caller stores the pause, asks its audience, and calls [Resume] with
	// the answer to finish what this one started.
	Posed *Pause

	// Hooks is every subscription resolution granted, in the order granted.
	// It is the pre-execution picture of what was attached, the record of which
	// effect attached what, and the proof that an effect attached nothing.
	Hooks []Registration

	// ConcentrationChecks are the checks a caster MADE during this interaction
	// — the spell they kept, and the roll that kept it.
	//
	// Apart from ConcentrationBreaks because the record keeps them apart: a
	// failed check rides the break it caused, and a made one has no break to
	// ride. Empty is the ordinary case.
	ConcentrationChecks []encounter.ConcentrationCheck

	// ConcentrationBreaks are the holds that ended during this interaction, in
	// the order the rulebook ended them, ready for the record verb the caller
	// already makes.
	//
	// # Why this is on Output and not on an outcome
	//
	// Because it is not one machine's answer. A hold ends seven ways and only
	// the failed check is a machine's doing; the other six are the condition's,
	// and they land in whatever interaction happened to be running — a boundary
	// that ended the fight, a rest, a blow that dropped the caster. An outcome
	// field would be a field every machine had to carry and only two could ever
	// fill.
	//
	// EMPTY IS THE ORDINARY CASE, and it is most interactions.
	ConcentrationBreaks []encounter.ConcentrationBreak

	// Ended is every authored status that came off a member during this
	// interaction, whichever machine ran, that the machine's own outcome does
	// not already carry: a cure inside a giving, a hit that wakes, a failed save
	// on a hit, a spell's damage that wakes a sleeper. Each is one entry per
	// holder, named by the status's own name with the reason it ended for, in
	// the order they ended.
	//
	// An ending the outcome itself carries is not in this list: an
	// activation's removal effects, and what a cast, a contest, a strike's
	// on-hit conditions and retaliation, a sequence's strikes, a movement's
	// reactions, a giving and an obeyed word impose or replace
	// ([carriedRemovals]). They are matched by the removed condition's address,
	// and a linked status by its holder and application, because an owner's
	// removal takes the holder's own binding off under another address. One
	// status on one holder that ends twice in one interaction is therefore told
	// once, by the machine's own list with its reason.
	//
	// A concentration that ended is told on [Output.ConcentrationBreaks] (a
	// sequence carries its breaks on its steps and a movement on its reactions),
	// with what came off with it, and is not in this list. A boundary tells its
	// own list on [BoundaryOutcome.Ended] and leaves this one empty. Empty is
	// the ordinary case.
	Ended []encounter.ActivationResult

	// Acts is every act a held status's step asked for, in order: a fade,
	// words, rounds passing, a relocation or a move for the host to carry
	// out, and a heal already done. Empty is the ordinary case.
	Acts []StatusAct

	// Passed is every status's offer passed over in this call, in order: an
	// offer met inside a hearing that cannot pause (a turn boundary, a
	// damage hearing …) that no chooser answered at once. The call goes on
	// without it; this says who would have been asked what, and why not.
	// Empty is the ordinary case.
	Passed []PassedOffer

	// Saved is every non-concentration follow-up save rolled in this interaction,
	// once each and in roll order. A boundary tells its own list on
	// [BoundaryOutcome.Saved] and leaves this one empty, as it does for Ended.
	Saved []SaveToTell

	// StatusRoundCountChanges lists every count that began or was scaled on
	// this interaction's bus, in publication order, including at a boundary.
	// The caller arms or scales its timers as described by [StatusRoundCountChange].
	// Empty when no count changed. An error returns no output or count facts.
	StatusRoundCountChanges []StatusRoundCountChange

	// NextTurnsAwaited lists next-turn waits announced in this interaction,
	// including at a boundary, in publication order. It does not arm a count.
	// A status may have ended later in this interaction, in which case a count
	// armed for it lapses with nothing to end. Empty when none were announced.
	NextTurnsAwaited []NextTurnAwaited
}

// Participants is the loaded cast of an interaction: the sheets after they were
// reconstituted and attached, addressable by ID.
//
// A machine reads rules off these. It is what "step machines over data" means
// in practice — the machine gets the entities, never the bus.
type Participants struct {
	applications *conditions.ApplicationBinding
	characters   map[string]*character.Character
	monsters     map[string]*monster.Monster
	order        []string

	// heard holds removals recorded from the interaction's bus and the names
	// they were read by ([endedHere]). Nil until [Resolve] subscribes.
	heard *endingsHeard

	// saved holds the follow-ups to tell from this call only, collected as
	// they are rolled rather than from nested or flattened outcomes.
	saved []SaveToTell

	// counts are the round counts the courier's Count steps asked of the host
	// in this call, in the order carried ([courier.count]).
	counts []StatusRoundCountChange

	// courier holds the statuses this call's participants hold, loaded from
	// the input's game. Nil when the call was given no game.
	courier *courier
}

// Character returns the loaded character with this ID.
func (p *Participants) Character(id string) (*character.Character, bool) {
	c, ok := p.characters[id]
	return c, ok
}

// Monster returns the loaded monster with this ID.
func (p *Participants) Monster(id string) (*monster.Monster, bool) {
	m, ok := p.monsters[id]
	return m, ok
}

// IDs returns every participant's ID, in the order they were attached.
func (p *Participants) IDs() []string {
	out := make([]string, len(p.order))
	copy(out, p.order)

	return out
}

// Resolve runs one interaction and returns what it produced.
//
// The body is ADR-0038's loop in its order: create the bus, load the world,
// attach every participant through an instrumented surface in sorted order,
// run the machine, tear everything down, hand back data. Nothing survives the
// call — not the bus, not a loaded sheet, not a subscription.
func Resolve(ctx context.Context, in *Input) (*Output, error) {
	// R1: one bus for this interaction, shared by everyone in it. Created here
	// and nowhere else, which is the whole claim this package makes.
	return resolveOn(ctx, in, newSurface(events.NewEventBus()))
}

// resolveOn is Resolve with the surface handed in, so a test can hold the bus
// underneath and check what is left on it afterwards. Unexported because a
// caller supplying its own bus would be a caller keeping one alive, which is
// the thing this package exists to prevent.
func resolveOn(ctx context.Context, in *Input, surf *surface) (*Output, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}

	roller := in.Roller

	enc, stored, err := world(in)
	if err != nil {
		return nil, err
	}

	// The map the encounter itself runs on — its own room, handed over to be
	// read (rpg-toolkit#1114). Not a reconstruction of it: this package used to
	// build a room out of the encounter's persisted description, with its own
	// copy of grid construction and a comment promising the two would be kept in
	// step, and no walls in it at all. What the rules read now is what the
	// composition enforces, because they are the same object.
	//
	// It is READ-ONLY: the composition refuses a write through it by name, and
	// this package has no business making one. Moving somebody is a verb of the
	// encounter's, and it is a different interaction.
	room, err := enc.Canvas()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadWorld, err)
	}

	// Subscribe before attachment and through teardown: collect what the bus
	// carries, not a summary of what any particular machine did.
	var counts []StatusRoundCountChange
	countSub, err := dnd5eEvents.StatusRoundCountChangedTopic.On(surf.inner).Subscribe(ctx,
		func(_ context.Context, e dnd5eEvents.StatusRoundCountChangedEvent) error {
			counts = append(counts, StatusRoundCountChange{
				Member: e.SubjectID, ApplicationID: e.ApplicationID, CountName: e.CountName,
				Rounds: e.Rounds, Numerator: e.Numerator, Denominator: e.Denominator,
				RoundDown: e.RoundDown, Cause: e.Cause,
			})
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("watch status round counts: %w", err)
	}
	var nextTurns []NextTurnAwaited
	nextTurnSub, err := dnd5eEvents.NextTurnAwaitedTopic.On(surf.inner).Subscribe(ctx,
		func(_ context.Context, e dnd5eEvents.NextTurnAwaitedEvent) error {
			nextTurns = append(nextTurns, NextTurnAwaited{
				Member: e.SubjectID, ApplicationID: e.ApplicationID, CountName: e.CountName,
			})
			return nil
		})
	if err != nil {
		return nil, errors.Join(fmt.Errorf("watch next-turn waits: %w", err), surf.inner.Unsubscribe(ctx, countSub))
	}
	teardown := func() error {
		return errors.Join(surf.teardown(ctx), surf.inner.Unsubscribe(ctx, nextTurnSub), surf.inner.Unsubscribe(ctx, countSub))
	}

	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants: in.Participants,
		Roller:       roller,
		Game:         in.Game,
		Places:       in.Places,
		// DropUnreadable is not set, and its absence is the statement: this
		// entry hands back sheets to be persisted, so it refuses a blob it
		// cannot read rather than writing one back without it.
	})
	if err != nil {
		// Tear down whatever did attach before giving up: a half-attached bus
		// is about to be garbage either way, but leaving revocation to the
		// error path's silence is how leaks become normal.
		_ = teardown()
		return nil, err
	}
	// INSTALL THE TRUTH, through the one door. Every ambient fact this
	// interaction can be asked about goes in here, in one call, on the only path
	// there is: the room the encounter compiled, the cast attachAll just loaded,
	// and the readiness derived from that cast. What goes in, why each of them is
	// unconditional, and why the order reads the way it does are all in
	// installTruth — this line's job is to be the only place it is called from.
	ctx = installTruth(ctx, room, cast, enc)

	// One collector for the whole interaction, opened before anything runs and
	// closed with it. A concentration that ends does so wherever the rules end
	// it — inside the blow, the recast, the boundary, the rest — and the
	// interaction is the only scope that spans all of them. See
	// [concentrationCollector].
	breaks, err := collectConcentrationEnds(ctx, surf.inner)
	if err != nil {
		return nil, errors.Join(err, teardown())
	}

	// Record what the machine ends on the interaction bus, for the same reason
	// as the collector above: the machine only publishes; the interaction owns the bus.
	heard, err := hearEndings(ctx, surf.inner, cast)
	if err != nil {
		return nil, errors.Join(err, breaks.stop(ctx), teardown())
	}
	cast.heard = heard

	// Start is pure preflight and runs before payment. Invalid participant,
	// delivery, or condition declarations therefore consume nothing.
	first, startErr := start(ctx, in.Machine, cast)
	if startErr != nil {
		return nil, errors.Join(startErr, heard.close(ctx), teardown())
	}

	// Costed casts also validate classification and record same-turn history.
	if payErr := payForMachine(ctx, in.Cost, in.Budget, in.Machine, cast); payErr != nil {
		return nil, errors.Join(payErr, heard.close(ctx), teardown())
	}

	outcome, posed, runErr := driveStep(ctx, surf, first, cast)
	// A paused run reports what settled before the pause as its outcome,
	// and concentration is attributed to it exactly as to a finished one.
	if posed != nil {
		outcome = posed.settled
	}

	if giving, ok := outcome.(GiveStatusOutcome); ok {
		breaks.facts = giving.withoutRestartBreak(breaks.facts)
		if machine, ok := in.Machine.(*giveStatusMachine); ok {
			machine.finishReceivers(cast, &giving)
			outcome = giving
		}
	}

	// The areas this interaction opens and closes, reported for the host to
	// apply through the encounter's own verbs. A concentration that ended
	// closes the areas its caster opened; the encounter's current area set
	// says whether there are any.
	// A cast can open an area without ending concentration. Only closures
	// need the standing set; avoid copying the world and its log otherwise.
	keepers := append(maintainersOf(breaks.facts), cast.courier.keepersGone()...)
	var standing []encounter.SightAreaData
	if len(keepers) > 0 {
		standing = enc.WorldView().SightAreas
	}
	opened, closed := interactionAreas(standing, keepers, outcome)
	places, closedPlaces, placesErr := cast.courier.placesBack()
	if placesErr == nil {
		closed = append(closed, closedPlaces...)
	}

	// R5: revoke everything granted, whether or not the machine succeeded.
	tearErr := errors.Join(breaks.stop(ctx), heard.close(ctx), teardown())

	if runErr != nil {
		// The machine's error leads, but a teardown failure on this path is
		// the one that must not be masked — it means subscriptions outlived a
		// failed interaction. Join keeps both reachable by errors.Is and drops
		// a nil tearErr. No extra prefix: the package's sentinels and its
		// machines' errors already name themselves, and re-wrapping here was
		// yielding "resolution: resolution: ...".
		return nil, errors.Join(runErr, tearErr)
	}
	if tearErr != nil {
		return nil, fmt.Errorf("resolution: teardown: %w", tearErr)
	}
	if placesErr != nil {
		return nil, placesErr
	}

	outcome, statusesEnded, err := heard.told(outcome, breaks.facts)
	if err != nil {
		return nil, err
	}
	saved := cast.saved
	courierEnded := cast.courier.endedResults()
	if boundary, ok := outcome.(BoundaryOutcome); ok {
		boundary.Saved = saved
		boundary.Ended = append(boundary.Ended, courierEnded...)
		outcome, saved, courierEnded = boundary, nil, nil
	}

	// Everything that settled before a pause is attributed to this output:
	// the settled units' follow-ups, and the checks a pause carries that no
	// told unit does (a cast's, which tells its targets only when it ends).
	followUps := followUpsOf(outcome)
	if posed != nil {
		followUps = append(followUps, posed.followUps...)
	}
	ended, err := breaksFrom(breaks.facts, followUps)
	if err != nil {
		return nil, err
	}
	kept, err := breaks.checksFrom(cast, followUps)
	if err != nil {
		return nil, err
	}
	statusKept, statusEnded, err := cast.courier.concentrationRecord()
	if err != nil {
		return nil, err
	}
	kept, ended = append(kept, statusKept...), append(ended, statusEnded...)

	// A SEQUENCE RECORDS PER SWING (Kirk's ruling, 2026-09-20). A
	// concentration check is a roll a defender made against ONE blow, so it
	// belongs on that blow's beat rather than folded onto the end of the
	// action — and a hold that broke on the first swing was already gone when
	// the second landed, which a record written at the end cannot show.
	//
	// The interaction-level lists are then EMPTIED rather than left beside
	// the per-step ones: two copies of one save is two places for a consumer
	// to read it, and the failure that causes is a defender's single roll
	// appearing twice in the story.
	if sequence, isSequence := outcome.(SequenceOutcome); isSequence {
		attributed, attrErr := breaks.attributeToSteps(cast, sequence)
		if attrErr != nil {
			return nil, attrErr
		}
		outcome = attributed.withStatusConcentration(statusKept, statusEnded)
		ended, kept = nil, nil
	}

	if moved, ok := outcome.(MovementOutcome); ok {
		attributed, e := breaks.attributeToReactions(cast, moved)
		if e != nil {
			return nil, e
		}
		outcome = attributed.withStatusConcentration(statusKept, statusEnded)
		ended, kept = nil, nil
	}
	dirty, err := dirtyCharacters(cast)
	if err != nil {
		return nil, err
	}
	usedUp, err := usedUpItems(cast)
	if err != nil {
		return nil, err
	}

	return &Output{
		World:                   stored(),
		OpenedAreas:             opened,
		ClosedAreas:             closed,
		DirtyCharacters:         dirty,
		DirtyMonsters:           dirtyMonsters(cast),
		DirtyPlaces:             places,
		PlacesEnded:             cast.courier.placesEnded(),
		UsedUp:                  usedUp,
		DueStatuses:             dueStatuses(in.Machine),
		Outcome:                 outcome,
		Posed:                   posed,
		Hooks:                   surf.registrations(),
		ConcentrationChecks:     kept,
		ConcentrationBreaks:     ended,
		Ended:                   append(statusesEnded, courierEnded...),
		Acts:                    cast.courier.statusActs(),
		Passed:                  cast.courier.passedOffers(),
		Saved:                   saved,
		StatusRoundCountChanges: append(counts, cast.counts...),
		NextTurnsAwaited:        nextTurns,
	}, nil
}

// DueStatus is one status a use owes its user: everything the session needs to
// give it, as the definition carried it. Nothing here has been given; the
// session compiles Defined, gives it under ApplicationID and lands it. All of
// it is data (R2).
//
// What the session adds itself: the source it gives it as is the definition it
// handed in, and the one who gave it is CharacterID, the user.
type DueStatus struct {
	// CharacterID is the user, the participant the status is due to.
	CharacterID string
	// ID is the status's id, the one its block is held under.
	ID string
	// Defined is the status's whole block, byte for byte as the definition
	// carried it.
	Defined json.RawMessage
	// Rounds is how many rounds the giving lasts; 0 when the giving has no
	// count.
	Rounds int
	// ApplicationID is the one the session handed in on
	// [ActionInput.StatusApplicationID], never made or changed here.
	ApplicationID string
	// Name is the definition's name, for whoever tells it.
	Name string
}

// UsedUpItem is one thing a character's spend used up: who it was used up by,
// the item's instance id on that character's sheet, and its player-facing name,
// exactly as the character reported them. All of it is data (R2).
type UsedUpItem struct {
	// CharacterID is the participant whose spend used the thing up, the id
	// [Output.DirtyCharacters] identifies that sheet by.
	CharacterID string
	// ItemID is the item's id on the sheet, the one it was owned under.
	ItemID string
	// Name is what a player sees, "Healing draught".
	Name string
}

// LiveWorld is the read surface of an encounter this package uses: the room
// the rules read, who stands with whom, who sees and holds whom, and the area
// set. A
// host lends one as [Input.Live]; *encounter.Encounter satisfies it.
//
// READ-ONLY BY TYPE. Nothing here moves, records, refreshes or ends anything,
// because resolution calls no encounter verb; the room is read-only by
// construction. A method that writes does not belong on this interface.
type LiveWorld interface {
	// Canvas is the encounter's own room, handed over to be read.
	Canvas() (spatial.Room, error)
	// IsHostile, IsAllied and StanceBetween are the faction graph's answers.
	IsHostile(a, b encounter.MemberID) (hostile, known bool)
	IsAllied(a, b encounter.MemberID) (allied, known bool)
	StanceBetween(a, b encounter.MemberID) (encounter.Stance, error)
	// SeesWithin is the live visibility and reach answer.
	SeesWithin(observer, subject encounter.MemberID, rangeFeet int) (bool, bool)
	// View is what a member holds of the others: its perception.
	View(in *encounter.ViewInput) ([]perception.Holding, error)
	// BelievedAim is where a caster believes a known creature stands.
	BelievedAim(in *encounter.BelievedAimInput) (encounter.BelievedAimOutput, error)
	// WorldView is the encounter as data, read for its area set.
	WorldView() encounter.EncounterData
	// PlacesAt and PlacesAtCell are the standing places a member stands in,
	// and the places that hold a cell: what the occupant events ask
	// (courier_places.go). Geometry only; neither consults anything.
	PlacesAt(member encounter.MemberID) []string
	PlacesAtCell(cell spatial.Position) []string
}

// compile-time proof the encounter is a world this package can be lent.
var _ LiveWorld = (*encounter.Encounter)(nil)

// readOf is enc as the read surface, and nil — an absent world, not a typed
// nil inside an interface — when there is no encounter.
func readOf(enc *encounter.Encounter) LiveWorld {
	if enc == nil {
		return nil
	}
	return enc
}

// isNil reports whether a lent world is absent in substance: a nil interface,
// or an interface holding a nil pointer. The natural host holds a concrete
// *encounter.Encounter, and a nil one assigned to [Input.Live] is a non-nil
// interface whose first read dereferences nil. Counting it as absent makes a
// nil encounter "no lent world", so [Input.Validate] and world refuse it with
// [ErrBadWorld] instead of panicking. Reflection runs only for a pointer kind;
// any other dynamic value is present.
func isNil(live LiveWorld) bool {
	if live == nil {
		return true
	}
	v := reflect.ValueOf(live)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// world is the world this interaction reads, and the data an output hands
// back for it: the host's own world and nothing when it lent one, otherwise
// the encounter loaded from its data and that encounter's data after the
// interaction.
func world(in *Input) (LiveWorld, func() encounter.EncounterData, error) {
	if !isNil(in.Live) {
		return in.Live, func() encounter.EncounterData { return encounter.EncounterData{} }, nil
	}
	// NO WORLD AT ALL: refused by name rather than handed to the loader to
	// fail on as malformed data. An interaction happens somewhere.
	if reflect.ValueOf(in.World).IsZero() {
		return nil, nil, fmt.Errorf("%w: neither a lent world nor world data", ErrBadWorld)
	}
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data:         in.World,
		Capabilities: in.Capabilities,
		Sites:        in.Sites,
		Site:         in.Site,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("resolution: load world: %w", err)
	}
	return enc, enc.ToData, nil
}

// attachAllLocal supports read-only/local projections, including the existing
// lenient character inspection policy. Mutable entries use attachAll's complete
// pure-load, graph-binding, then behavior-attachment sequence instead.
func attachAllLocal(ctx context.Context, surf *surface, in *attachAllInput) (*Participants, error) {
	ordered := make([]Participant, len(in.Participants))
	copy(ordered, in.Participants)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID() < ordered[j].ID() })

	cast := &Participants{
		characters: make(map[string]*character.Character),
		monsters:   make(map[string]*monster.Monster),
		order:      make([]string, 0, len(ordered)),
	}

	for _, p := range ordered {
		id := p.ID()

		// Every sheet gets its own view of the one bus, so a subscription can
		// be traced back to whose sheet was being read when it was made.
		view := surf.forParticipant(id)

		switch {
		case p.Character != nil:
			ch, err := attachCharacter(ctx, view, p.Character, in.Roller, in.DropUnreadable, in.Game)
			if err != nil {
				if in.Refusals == nil {
					return nil, fmt.Errorf("resolution: attach character %q: %w", id, err)
				}
				*in.Refusals = append(*in.Refusals, ParticipantRefusal{Member: id, Reason: err})

				continue
			}
			cast.characters[id] = ch

		case p.Monster != nil:
			// No policy here, and none is available: the monster branch loads
			// every blob through conditions.LoadJSON, which refuses a ref
			// nothing registers and what it cannot read.
			//
			// This used to add that a lenient monster was unreachable BECAUSE
			// the only lenient entry built character participants and never
			// monster ones. That premise is gone — Participation sets
			// DropUnreadable and takes monsters — while the conclusion holds
			// for a different and more durable reason: the flag is read on the
			// character branch above and never reaches this one. A caller that
			// asks to read leniently still gets a refusal from a monster whose
			// trait blob will not parse.
			//
			// So DropUnreadable is honestly a CHARACTER policy, and the day a
			// lenient monster loader exists this branch is where it is wired,
			// not another entry.
			m, err := attachMonster(ctx, view, p.Monster, in.Roller, in.Game)
			if err != nil {
				if in.Refusals == nil {
					return nil, fmt.Errorf("resolution: attach monster %q: %w", id, err)
				}
				*in.Refusals = append(*in.Refusals, ParticipantRefusal{Member: id, Reason: err})

				continue
			}
			cast.monsters[id] = m
		}

		cast.order = append(cast.order, id)
	}

	if err := loadCourierCollecting(cast, in.Game, in.Refusals); err != nil {
		return nil, err
	}
	if cast.courier != nil {
		cast.courier.roller, cast.courier.bus = in.Roller, surf.inner
		cast.courier.carriesDamage = true
	}
	return cast, nil
}

// attachCharacter loads a sheet and puts it on this participant's view of the
// bus — two calls, and the split between them is the point. The supplied roller
// reconstitutes runtime dice dependencies for any Character condition that
// accepts one; resolution neither chooses those conditions nor switches on refs.
//
// character.Load is data → sheet: no bus, no subscriptions, nothing applied.
// character.AttachWithRoller is the loop this package used to delegate: the
// sheet's own keeper first, then each condition through a bus scoped to the ref
// its loader routed on. The view implements dnd5eEvents.EffectScoper, so that
// scoping is what fills the registration list — attribution by construction,
// and now by construction *here*, rather than inside a constructor two modules
// away (rpg-toolkit#985).
//
// Loading strictly is the behaviour change that comes with it: a condition blob
// that will not parse fails the resolution, naming the blob, where the legacy
// path logged and carried on. Resolution is the wrong place to be forgiving —
// it hands back sheets to be persisted, so an effect quietly dropped on the way
// in is an effect deleted on the way out (rpg-toolkit#948).
func attachCharacter(
	ctx context.Context, view *surface, data *character.Data, roller dice.Roller, dropUnreadable bool, game *status.Game,
) (*character.Character, error) {
	// The lenient half is character.LoadFromDataWithRoller, which is the same
	// two calls with the other policy — loadSheet then AttachWithRoller, onto
	// this same view, so attribution and runtime dice binding are made here
	// either way. It is called rather than reimplemented: the two halves of one
	// loader must not disagree about what a failure means, and there is exactly
	// one place that decides.
	if dropUnreadable {
		return loadCharacterLenientIn(ctx, data, view, roller, game)
	}

	ch, err := loadCharacterIn(ctx, data, game)
	if err != nil {
		return nil, err
	}

	if err := character.AttachWithRoller(ctx, ch, view, roller); err != nil {
		return nil, err
	}

	return ch, nil
}

// attachMonster is the same two calls, over the composition that knows what a
// whole monster is.
//
// monstertraits.LoadMonster is the pure composition entry point for the sheet,
// its directly loaded action definitions, and persisted trait blobs. Calling it
// here keeps the load/attach path uniform for every monster participant.
//
// The trait blobs ride on the loaded monster rather than being passed alongside
// it, so the assembly's other old failure — writing a monster back without the
// conditions a skipped call would have restored — is unreachable too. And a
// failed attach is a no-op: the blobs go back, whatever was applied comes off,
// and nothing half-attached survives the error this returns.
func attachMonster(
	ctx context.Context, view *surface, data *monster.Data, roller dice.Roller, game *status.Game,
) (*monster.Monster, error) {
	m, err := loadMonsterIn(ctx, data, game)
	if err != nil {
		return nil, err
	}

	if err := monstertraits.AttachMonster(ctx, m, view, roller); err != nil {
		return nil, err
	}

	return m, nil
}

// dirtyCharacters snapshots the characters that changed.
//
// Cleanup is never called first (R7): its first statement nils the conditions
// that ToData is about to serialize, so a "tidy" snapshot is a lossy one.
//
// Errors: a sheet that cannot be written whole — the resolution fails rather
// than hand back a record that silently lost an effect.
func dirtyCharacters(cast *Participants) ([]*character.Data, error) {
	if err := cast.courier.writeBack(cast); err != nil {
		return nil, err
	}
	var out []*character.Data
	for _, id := range cast.order {
		ch, ok := cast.characters[id]
		if !ok || !ch.IsDirty() {
			continue
		}
		data, err := ch.ToData()
		if err != nil {
			return nil, fmt.Errorf("resolution: write %q: %w", id, err)
		}
		out = append(out, data)
	}

	return out, nil
}

// usedUpItems asks every character this call loaded which things its own
// spends used up, in the order the cast was attached. It is the saying of the
// character that paid, passed on as data: nothing is worked out by comparing
// sheets, and a character that used nothing up adds nothing.
//
// Errors: a character that cannot answer fails the resolution.
func usedUpItems(cast *Participants) ([]UsedUpItem, error) {
	var out []UsedUpItem
	for _, id := range cast.order {
		ch, ok := cast.characters[id]
		if !ok {
			continue
		}
		asked, err := ch.UsedUpItems(&character.UsedUpItemsInput{})
		if err != nil {
			return nil, fmt.Errorf("resolution: ask %q what it used up: %w", id, err)
		}
		for _, item := range asked.Items {
			out = append(out, UsedUpItem{CharacterID: id, ItemID: item.ID, Name: item.Name})
		}
	}

	return out, nil
}

// owing is a machine that can say which statuses its use ran to its end owing.
type owing interface {
	dueStatuses() []DueStatus
}

// dueStatuses asks the machine that ran what its use owes. It is asked after
// the charge and the run, so a refused or failed use (which returns no output)
// never reaches it. A machine that owes nothing, which is almost every machine,
// adds nothing.
func dueStatuses(machine Machine) []DueStatus {
	owes, ok := machine.(owing)
	if !ok {
		return nil
	}

	return owes.dueStatuses()
}

// dirtyMonsters snapshots the monsters that changed.
//
// A call holding statuses writes them back in [dirtyCharacters], which every
// entry with a courier runs first; this cannot fail, so it does not.
func dirtyMonsters(cast *Participants) []*monster.Data {
	var out []*monster.Data
	for _, id := range cast.order {
		m, ok := cast.monsters[id]
		if !ok || !m.IsDirty() {
			continue
		}
		out = append(out, m.ToData())
	}

	return out
}

// attachAllInput is everything one attach needs. All of it is data.
//
// An input struct rather than a fourth and fifth positional argument, which is
// the house rule for a reason this function reached the moment it grew a
// policy: `attachAll(ctx, surf, participants, roller, dropUnreadable)` reads as
// three anonymous values at the call site, and the one that decides whether a
// character's conditions can be silently discarded is a bare true at the end of
// a line.
type attachAllInput struct {
	// LocalProjection attaches only local behavior for a read-only projection.
	// It must never be selected by a mutating entry to evade complete link validation.
	LocalProjection bool
	// Participants are the sheets to reconstitute, in any order — the attach
	// sorts them, because two attaches over identical data must grant identical
	// registrations in an identical order.
	Participants []Participant

	// Refusals, when non-nil, turns the attach from ABORTING into COLLECTING:
	// a participant that will not attach is appended here and the loop carries
	// on to the next, so the cast comes back holding everyone who did attach.
	//
	// NIL IS THE ZERO VALUE AND IT ABORTS, which is right for every entry that
	// goes on to DO something: an interaction with an unreadable participant
	// does not happen, and computing the rest of it is work nobody asked for.
	// The one entry that asks to collect is [Preflight], whose whole question
	// is "which of these would be refused" — an offer menu carries a verdict
	// per row, so a caller told only that somebody is unreadable would have to
	// grey out the whole menu or guess which row to blame.
	//
	// Collecting here rather than in the caller is what keeps the ORDERING RULE
	// in one place. Preflight used to sort its participants and call this once
	// each, which worked and was two copies of R4 that had to agree. A sink is
	// what lets it hand over the whole cast instead.
	//
	// It buys no behaviour. Everyone landed on the same surface either way, and
	// nothing observes a cast during attach — no entry installs game context
	// before attaching, so there is no cast to observe. An earlier version of
	// Preflight's doc claimed otherwise and was wrong; see it for the record.
	Refusals *[]ParticipantRefusal

	// Game is the game the participants' held statuses are loaded from; nil,
	// or a participant holding a condition, builds no courier and the call
	// runs legacy ([callOnStatuses]).
	Game *status.Game

	// Places are the standing places, loaded into the courier as holders
	// beside the participants ([courier.loadPlaces]); with no courier they
	// are carried untouched.
	Places []Place

	// Roller reconstitutes effects that roll when they are triggered rather
	// than when they are loaded. The same value reaches Character conditions
	// and Monster traits; this attach only carries it and never chooses which
	// effects bind one or switches on their refs.
	//
	// REQUIRED WHENEVER A PARTICIPANT MAY NEED RUNTIME DICE, and unlike
	// DropUnreadable below it has no safe zero value to fall back on: a nil can
	// surface at whatever later moment an effect first rolls, which is a long
	// way from the call that omitted it. An entry that expects no roll says so
	// by passing refusingRoller, which turns a path believed unreachable into a
	// named refusal rather than a panic if the belief is ever wrong.
	Roller dice.Roller

	// DropUnreadable keeps whatever parsed when a persisted blob will not load,
	// instead of failing the attach and naming the blob.
	//
	// FALSE IS THE SAFE ANSWER AND IT IS THE ZERO VALUE, deliberately. An entry
	// that can write must refuse: a sheet loaded past a condition it silently
	// dropped is a sheet that, written back, has had that condition deleted by
	// a verb that merely moved somebody (rpg-toolkit#948). So refusing is what
	// a call site GETS, and dropping is what a call site must ask for in
	// writing — a new entry added by somebody who never read this comment
	// inherits the answer that cannot destroy anything.
	//
	// The one entry that asks is participation, and it is safe there for a
	// reason that is about WHAT IT ANSWERS rather than about loading: its
	// answer reads no condition at all. Life state comes from hit points and
	// the sheet's death-save state, and attack-target eligibility follows from
	// life state, so a dropped condition cannot move any number it returns —
	// while refusing would put one unreadable blob between a player and the
	// game. "Nothing writes back" is NOT the reason: session turns the answer
	// into party defeat and turn removal, which encounter persists. The day a
	// condition-sensitive field joins ParticipantParticipation, this drop stops
	// being safe (TestParticipationIgnoresAnUnreadableCondition trips first).
	// The projection used to ask too, and stopped when a dropped condition
	// changed the AC its callers write back. The drop is not silent — the
	// loader warns by name — which is D10: fail loudly means OBSERVABLE, not
	// refused.
	//
	// ONE ATTACH MECHANISM, policy per entry. Both entries reach this same
	// function, and the difference between them is this field rather than a
	// second path — a second path is how the two halves of one loader come to
	// disagree about what a failure means.
	DropUnreadable bool
}

// validateDrivenDash refuses a driven Dash that carries no payment. A driven
// Dash lands nothing on the sheet (see [activationMachine.startDriven]), so the
// charge at the door is the whole of it, and one sent without it would report
// success for an interaction that did nothing. It runs in Validate, before the
// world is loaded and before anything is charged, for the reason the old
// "a driven activation carries no cost" refusal stood here: Start never sees
// the cost. A driven Disengage is unchanged and may carry a cost or none.
func (in *Input) validateDrivenDash() error {
	m, ok := in.Machine.(*activationMachine)
	if !ok || !m.driven || m.cast != nil || m.ability == nil ||
		m.ability.String() != refs.CombatAbilities.Dash().String() {
		return nil
	}
	if in.Cost == nil || in.Cost.Profile == nil {
		return fmt.Errorf("%w: a driven Dash is only its payment and carries none", ErrBadActivation)
	}
	if !chargesSomething(in.Cost.Profile) {
		return fmt.Errorf("%w: a driven Dash is only its payment and its price charges nothing", ErrBadActivation)
	}
	if in.Cost.PayerID != m.member {
		return fmt.Errorf("%w: a driven Dash is paid by the one who runs: %q runs, %q was named to pay",
			ErrBadActivation, m.member, in.Cost.PayerID)
	}
	return nil
}

// chargesSomething reports whether a profile spends a slot, a capacity or a
// pool. The rules' own test, combat.SpendProfile's movesNothing, is unexported,
// so the three spend maps are read here; Grants and Requires are not a price,
// so a profile that only grants is no payment (and neither is one that only
// gives a turn slot, [combat.SpendProfile.GrantSlots]). Validate has run first and
// refused a negative or non-slot amount, so a positive amount is a charge.
func chargesSomething(p *combat.SpendProfile) bool {
	for _, n := range p.Slots {
		if n > 0 {
			return true
		}
	}
	for _, n := range p.Capacity {
		if n > 0 {
			return true
		}
	}
	for _, n := range p.Pools {
		if n > 0 {
			return true
		}
	}
	return false
}
