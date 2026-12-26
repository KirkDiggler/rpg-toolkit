// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// CastInput casts a spell the member knows.
//
// IT MIRRORS [ActivateInput] FIELD FOR FIELD, minus the one field an
// activation needs and a cast does not: nothing here is rolled against
// observers. The shape is deliberate rather than coincidental — a cast and an
// activation are the same question from a host's side ("run the thing this
// selector names, at this target"), and the two verbs differ underneath rather
// than at the door.
type CastInput struct {
	// Session is the session to act inside.
	Session string

	// Member is who is casting. Required.
	//
	// THE HOST MUST BIND THIS TO THE AUTHENTICATED CALLER, exactly as
	// [Manager.Afford], [Manager.Activate] and [Manager.Where] require and for
	// the same reason: this package cannot tell who is asking, and a
	// client-supplied ID wired through unchecked turns a caller-scoped verb
	// into one that acts for anybody.
	Member string

	// DeclarationID is the opaque selector echoed from [Manager.Afford], and
	// it is also WHICH SPELL this casts: one verb compiles one offer per
	// castable known entry, so the selector names the row rather than the verb.
	// Required.
	//
	// There is deliberately no spell ref on this input. A caller that named
	// the spell itself would be deciding something Afford already decided, and
	// the two could disagree — the same argument [ActivateInput.DeclarationID]
	// makes for an ability.
	DeclarationID string

	// Target is the legacy single-target spelling.
	// Deprecated: use Targets; put a single target in a one-element slice.
	Target string

	// Targets is the canonical ordered target list. Its bounds come from the
	// selected declaration.
	Targets []string

	// Cell is the cell a [TargetCell] cast is aimed at, and nothing else ever
	// carries one. Required for that shape and refused on every other.
	//
	// A REFERENCE, NOT A CALCULATION. The caster points; the shape's geometry
	// is derived from this cell and the caster's own, by the composition that
	// owns placement. Nothing here reads it as a distance, a facing, or a
	// target, and a creature standing on it is not thereby aimed at.
	//
	// NOT THE CASTER'S OWN CELL. A cube anchored on the caster's edge takes
	// its direction from the line between the two, and a cell with no line
	// out of it is not a direction. Refused at the door rather than defaulted
	// to whatever the caster is facing, which is a fact this seam does not
	// hold.
	//
	// A POINTER because absence is the question. spatial.Position's zero value
	// is a real cell somewhere on the canvas, so a missing cell and a cell at
	// the origin must not be the same value.
	Cell *spatial.Position

	// Option is the id of one of the selected declaration's
	// [Declaration.Options] — "approach" for Command. Required when that row
	// lists any, refused when it lists none, refused when it names an id the
	// row did not list.
	//
	// A CHOICE, NOT A SECOND SELECTOR. It is the same kind of input Cell is:
	// the offer says a word is wanted and the caller brings one back, rather
	// than the caller naming a variant the offer never compiled. Nothing here
	// reads what the word MEANS — the engine writes it into the parameters of
	// whichever effect the content said reads it, and the rule that acts on it
	// lives where rules live.
	//
	// A STRING and not a pointer, because the empty string is not a cell at the
	// origin: no menu ever offers an empty id, so "" and "absent" are the same
	// answer and the door refuses both the same way.
	Option string
}

// CastOutput is what a cast produced.
//
// AN ACKNOWLEDGEMENT, by the same ruling [ActivateOutput] carries: it says
// nothing about what the member can do next, because a second declaration
// surface beside [Manager.Afford] would be two reads answering "what can I do"
// and free to disagree. The caller re-reads Afford.
//
// What it does carry is S6's law, which every mutating verb here keeps: a cast
// writes sheets and publishes conditions, so both halves can be half-done, and
// a caller told only "fine" could not tell a durable condition from one that
// never reached disk.
type CastOutput struct {
	// MissedTargets names attempted recipients the cast did not reach, in
	// caller order. Details also appear as `cast_missed` beats.
	MissedTargets []string `json:"missed_targets,omitempty"`
	// WardedTargets names attempted recipients a Sanctuary-style ward
	// stopped before any save or effect ran against them, in caller order.
	// Details also appear as `cast_warded` beats. A different
	// target in the same multi-target cast is unaffected and never appears
	// here.
	WardedTargets []string `json:"warded_targets,omitempty"`
	// Spell is the spell that was cast, echoed back — so a caller that
	// dispatched by selector learns what the selector meant without parsing
	// it.
	Spell SpellRef `json:"spell"`

	// Saved reports the gate's saving throw, or nil for a cast with no gate.
	//
	// NIL IS THE HONEST ZERO. True Strike delivers a condition and rolls
	// nothing, and a report reading 0 against DC 0 would say a roll happened
	// that never did — the same presence law each target result keeps one layer
	// down.
	// Saved is the legacy single-target save projection. It is populated only
	// when exactly one target produced a save.
	Saved *CastSaveReport `json:"saved,omitempty"`

	// Caught are members an area cast's footprint reached that this build could
	// not resolve against — a placed world member with no sheet behind it.
	//
	// REPORTED RATHER THAN DROPPED. Silently omitting them would make "nobody
	// was standing there" and "somebody was standing there and we have nothing
	// to do about it" the same answer, and the second is a missing capability
	// that should stay visible until it is built. Nil when nothing was caught
	// this way, which is every cast that is not an area and most that are.
	Caught []CaughtMember `json:"caught,omitempty"`

	// Persisted names what was written.
	Persisted SaveReport `json:"persisted"`

	// Delivery names what reached the event stream.
	Delivery DeliveryReport `json:"delivery"`

	// Paused reports that a creature this cast sent running STOPPED MID-WALK
	// to ask somebody whether they swing at it, and the table is frozen until
	// they answer.
	//
	// THE CAST ITSELF IS WHOLE. Everything above is final: the save was rolled,
	// the damage landed, the beat is on the story, and the price is paid. What
	// is unfinished is the walk — the creature is standing where the held step
	// was announced from, and the cast beat's own distance is what the route
	// priced rather than what has been taken so far. Answering the open window
	// with [Manager.React] finishes the run and writes the movement beats this
	// call did not.
	//
	// A cast whose push does not provoke never pauses, because nothing is
	// asked; see [Manager.Cast] on why a flee is the one directive that does.
	Paused bool `json:"paused,omitempty"`

	// Posed reports that a target's own saving throw stopped to ask them
	// whether to spend a held offer before the save's verdict is settled —
	// [UnlockOutput.Paused]'s shape, applied to a cast's save instead of a
	// lock check. Every field above Spell and Persisted/Delivery is the zero
	// value while this is true: the price is paid (Cost charges before the
	// door yields its first step, whichever step that turns out to be), but
	// there is no verdict yet, only a question — answered with [Manager.React].
	Posed bool `json:"posed,omitempty"`

	// Roll is the d20 as rolled, present only when Posed. THE SAVE'S DC IS
	// DELIBERATELY NOT SURFACED alongside it, [resolution.Ask]'s
	// reason: a player who could see it would be deciding whether the die
	// closes the gap rather than whether it is worth spending.
	Roll *int `json:"roll,omitempty"`

	// Total is the number the offer would join, present only when Posed.
	Total *int `json:"total,omitempty"`
}

// CastSaveReport is one saving throw a cast's gate produced, as the caster's
// own response carries it: who rolled, what with, the d20 and the number it
// reached, the DC, and whether it beat it.
//
// SUCCEEDED IS A BOOL AND NOT AN OUTCOME WORD, because a save has exactly two
// answers — the same reading [SavedBody] and the composition's own CastSave
// keep, so the response and the beat do not describe one roll two ways.
type CastSaveReport struct {
	Saver       string           `json:"saver"`
	Ability     string           `json:"ability"`
	Roll        int              `json:"roll"`
	Total       int              `json:"total"`
	DC          int              `json:"dc"`
	Succeeded   bool             `json:"succeeded"`
	Calculation *RollCalculation `json:"calculation,omitempty"`
}

// Cast casts a known spell at the ordered targets the offer permits.
//
// # It is Activate's twin everywhere but the door
//
// Same gates in the same order, same regenerate-and-select, same
// adopt/save/record/commit tail. The difference is one field, and it is the
// whole reason this verb exists separately (design R10).
//
// # THIS ONE IS PAID AT THE DOOR
//
// [resolution.Input.Cost] is NON-NIL here, and [Manager.Activate]'s is nil.
// Cast passes the complete provider-authored Definition.Cost — an action for a
// cantrip, and an action plus the level-one pool for Bane — without selecting a
// resource key or pricing a spell itself. The charge lands after pure machine
// preflight and before the first yielded step, and it is all-or-none by the
// gate's construction. A bard with no action or slot left is refused BEFORE
// anything moves: no publish, no roll, no dirty sheet. The price is exactly
// what the Afford row already showed, because the offer this verb regenerates
// is the offer that was priced.
//
// # The rulebook answers whether another cast is legal and affordable
//
// Offers consult the sheet's spell payment gate; resolution pays through that
// same gate using the same explicit turn identity. An unavailable selector is
// refused as stale before payment. Session carries the answer without owning
// the bonus-action spell restriction or treating every second cast as illegal.
//
// # Everyone is in the cast
//
// R3: pass everyone in, exactly as [Manager.Activate] does. A condition a cast
// publishes is applied by the OWNER'S keeper, which is only attached for
// participants, and a participant list trimmed to "whoever this obviously
// affects" would be a rule decided in the one place that cannot see it.
//
// Returns ErrNilInput, ErrNoSessionID, ErrNoMemberID, ErrNoDeclarationID,
// ErrNoSession, ErrNoEncounter, ErrNoMember, ErrNotACharacter, ErrNotYourTurn,
// ErrDowned, ErrStaleDeclaration, ErrNoSheet, ErrNoCharacter, ErrBadCharacter,
// ErrBadRepository, ErrBadCost, ErrCannotAfford, ErrBadCast, ErrBadActivation,
// ErrInvalidWorld,
// ErrClosed, or ErrSaveFailed with a populated report. ErrWindowOpen refuses
// the whole verb while an interrupt window is open anywhere in the fight, the
// freeze every other declaring verb is refused by.
//
// ErrBadCharacter covers a cast member whose sheet will not load — everyone is
// a participant here, so ANY unreadable member refuses the whole cast rather
// than just the caster's own — and ErrInvalidWorld covers a machine that
// returned an outcome this verb has no case for, which is a provider defect
// this fails closed on rather than reporting as a successful cast that did
// nothing.
func (m *Manager) Cast(ctx context.Context, in *CastInput) (*CastOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("cast: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" {
		return nil, fmt.Errorf("cast: %w", ErrNoMemberID)
	}
	targets, err := normalizeCastTargets(in.Target, in.Targets)
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}

	scope, err := m.openForChangeBy(ctx, string(VerbCast), in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}

	roster, err := scope.enc.Members()
	if err != nil {
		return nil, fmt.Errorf("cast: %w", translate(err))
	}
	kind, inRoster := encounter.MemberKind(""), false
	var casterAt spatial.Position
	for _, member := range roster {
		if string(member.ID) == in.Member {
			kind, casterAt, inRoster = member.Kind, member.Position, true
			break
		}
	}
	if !inRoster {
		return nil, fmt.Errorf("cast: member %q: %w", in.Member, ErrNoMember)
	}
	if kind != encounter.MemberKind(KindPlayer) {
		// A monster is in the roster and still cannot declare: an innate cast
		// is driven by behaviour rather than chosen, and its economy belongs
		// to whoever runs its turn. The same line Activate and Attack draw.
		return nil, fmt.Errorf("cast: member %q: %w", in.Member, ErrNotACharacter)
	}

	// NOT YOUR TURN, checked before anything touches character storage — the
	// precedence every declaring verb keeps.
	clock, err := scope.enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, fmt.Errorf("cast: %w", translate(err))
	}
	if ClockKind(clock.Kind) == ClockTurn && string(clock.Active) != in.Member {
		return nil, fmt.Errorf("cast: member %q: %w", in.Member, ErrNotYourTurn)
	}
	// THE WORLD CLOCK IS A PLACE TO ACT (rpg-project#785, R1): the same
	// declaration, selection and resolution as on the turn clock, priced out
	// of the one round the sheet is lent (worldround.go), which is taken back
	// before the sheet is written.
	lendWorldRound(scope, in.Member, clock)

	// Loaded strictly ONCE, so standing and every piece of the regenerated
	// offer come from the same repository snapshot.
	game, err := scope.game()
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}
	actor := m.loadActorSheet(ctx, in.Member, game)
	if actor.downed {
		return nil, fmt.Errorf("cast: member %q: %w", in.Member, ErrDowned)
	}
	if in.DeclarationID == "" {
		return nil, fmt.Errorf("cast: %w", ErrNoDeclarationID)
	}

	// Regenerate and select. compileOffersFor owns identity and availability;
	// selectCompiledOffer refuses a selector that names nothing, names two
	// things, or names an offer that is no longer available — all as
	// ErrStaleDeclaration, because from a client's side they are the same
	// event: you saw an offer and the world moved. A second cast in one turn
	// arrives here, as an offer whose budget gate no longer passes.
	offers, err := m.compileOffersFor(
		ctx, scope.enc, scope.data, scope.session, in.Member, clock, actor, VerbCast,
	)
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}
	selected, err := selectCompiledOffer(offers, VerbCast, in.DeclarationID)
	if err != nil {
		if m.staleTargetPolicy == "" {
			for _, offer := range offers {
				if offer.declaration.ID == in.DeclarationID && offer.spell != nil && offer.spell.Cast.Target == combatActions.CastTargetKnownCreature {
					return nil, fmt.Errorf("cast: %s: %w", missingStaleTargetPolicy, ErrIncompleteConfig)
				}
			}
		}
		// A cast whose every named target holds what it gives answers in
		// the rules' words ("already guided"), with nothing spent: the row
		// is current, the targets are what refuse.
		if refused := castRefusedTargets(offers, in.DeclarationID, targets); refused != nil {
			return nil, refused
		}
		return nil, fmt.Errorf("cast: %w", err)
	}
	if selected.declaration.Spell == nil || selected.spell == nil || selected.sheet == nil {
		// A compiled Cast offer always carries all three. Failing closed here
		// keeps a provider defect from reaching resolution as a nil definition.
		return nil, fmt.Errorf("cast: %w", ErrStaleDeclaration)
	}
	definition := selected.spell
	if definition.Cast.Area != nil && definition.Cast.Area.Footprint.Origin == combatActions.AreaOriginPoint {
		if in.Cell == nil || !scope.enc.PointReachable(casterAt, *in.Cell, definition.Cast.RangeFeet) {
			return nil, fmt.Errorf("cast: %w: selected point is out of range or obstructed", ErrBadCast)
		}
	}

	if err := castOption(definition, in.Option); err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}

	targets, err = castTargets(definition, selected, targets, castAim{cell: in.Cell, casterAt: casterAt})
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}

	// An area cast's recipients are worked out here, from the shape the content
	// declared and the roster the composition placed — never from what the
	// caller sent, which castTargets has just confirmed was nobody.
	var caught *areaCaught
	if definition.Cast != nil && definition.Cast.Target == combatActions.CastTargetArea && definition.Cast.Area.Place == nil {
		caught, err = deriveAreaMembers(scope.enc, definition.Cast, in.Member, roster, in.Cell)
		if err != nil {
			return nil, fmt.Errorf("cast: %w", err)
		}
	}

	actID := scope.enc.CurrentAct()
	if actID == "" {
		return nil, fmt.Errorf("cast: %w: no current act for application identity", ErrInvalidSession)
	}
	machine, err := m.newAction(scope, &resolution.ActionInput{
		// One application per selected cast. The resolver freezes this identity;
		// answering a window never generates another invocation key.
		ApplicationID: actID + "/application/0",
		AreaCenter:    in.Cell,
		Definition:    definition.Clone(),
		AttackerID:    in.Member,
		TargetIDs:     targets,
		// The chosen word, on its way to the parameters of whichever effect the
		// content bound it to. Empty for every spell with no menu, and already
		// refused above if it disagrees with the one this definition declares.
		Option:            in.Option,
		StaleTargetPolicy: resolution.StaleTargetPolicy(m.staleTargetPolicy),
		// Empty for every other arm. Derived recipients travel separately from
		// named ones all the way down, so no gate has to guess which it holds.
		AreaMembers: areaMemberIDs(caught),
		// A machine that rolls carries its own roller (resolution's rule): a
		// gated cast rolls the target's save, and it rolls with the HOST'S
		// dice through the same seam every other roll takes. There is no
		// process-global fallback for this verb to inherit
		// (rpg-toolkit#1427).
		Roller: &diceSeam{roller: m.dice},
	})
	if err != nil {
		// ErrBadAction NAMED HERE rather than left to translateResolution,
		// which Attack also uses and which would have to answer for two verbs
		// with one sentinel. A definition resolution refuses to build a machine
		// from is this verb's own ErrBadCast — and it must be A sentinel rather
		// than resolution's own error travelling out, because no inner type
		// crosses this boundary (S2).
		//
		// It is a BACKSTOP and not the path: castTarget above already refuses a
		// target on a self-cast and a missing one on a cast that needs it, so
		// this arm catches content or wiring the door could not have known was
		// wrong. Reached before anything is charged either way.
		if errors.Is(err, resolution.ErrBadAction) {
			return nil, fmt.Errorf("cast: spell %q: %w: %v",
				definition.Ref.String(), ErrBadCast, err)
		}
		return nil, fmt.Errorf("cast: %w", translateResolution(err))
	}

	// The readied sheet goes into the participants rather than being fetched
	// again: compileOffersFor readied this turn's economy on it, and a second
	// read would hand resolution a ledger that had not been filled.
	readied, err := selected.sheet.ToData()
	if err != nil {
		return nil, fmt.Errorf("cast: caster %q: %w: %v", in.Member, ErrBadCharacter, err)
	}
	participants, failures := m.compileResolutionCast(ctx, scope.data, game, roster, readied)
	if len(failures) > 0 {
		return nil, fmt.Errorf("cast: participant %q: %w: %v",
			failures[0].member, ErrBadCharacter, failures[0].err)
	}

	// THE VERB'S OWN ENCOUNTER, lent: resolution reads it rather than
	// loading a second one from its data (rpg-project#753, T12).
	lent := scope.enc
	out, err := m.resolve(ctx, scope, resolutionAsk{
		Live:         lent,
		Participants: participants,
		Machine:      machine,
		// NON-NIL ON PURPOSE, and the one thing that makes this verb different
		// from Activate — see this verb's own doc. The price is the one
		// compiled into the definition the offer was hashed from, cloned so
		// the selector material and the charge cannot alias.
		Cost: &resolution.Cost{
			PayerID:   in.Member,
			Profile:   combatActions.CloneSpendProfile(definition.Cost),
			SpellTurn: spellTurnIdentity(scope.session, scope.data.Encounter, clock),
			Turn:      &resolution.Turn{Number: clock.Round},
		},
	})
	if err != nil {
		if errors.Is(err, resolution.ErrSecondGivingRefused) {
			// The backstop of the refusal offered ahead: resolution refused
			// the cast whole, before anything was paid.
			return nil, secondGivingRefusal(err)
		}
		return nil, fmt.Errorf("cast: %w", translateResolution(err))
	}

	// THE ATTEMPT STOPPED TO ASK. A target holds something that could join its
	// own saving throw — Resistance is the first — and resolution posed
	// rather than settling. The price above is already paid: [Cost] charges
	// before the door yields its first step, whether or not that step turns
	// out to be this one, so nothing here is refunded or deferred.
	if out.Posed != nil {
		return m.poseCastWindow(ctx, scope, in.Member, *selected.declaration.Spell, areaUnresolved(caught), out)
	}

	return m.finishCast(ctx, scope, in.Member, *selected.declaration.Spell, definition.Ref, areaUnresolved(caught), out)
}

// finishCast is everything a cast does once resolution has a real
// [resolution.CastOutcome] in hand — reached directly by a cast that never
// posed, and by [Manager.answerWindow] once a posed one is answered. A cast is
// ONE told unit: its one beat names every target, the ones resolved before a
// pause included, and is told here and only here. One function rather than
// two, so a beat the fresh path writes cannot drift from the one the resumed
// path writes for the same cast.
//
// A resumed cast does not continue the table on its last answer, unlike every
// other story: a cast's window is posed on its caster's own turn, through
// openForChange, so no turn is paused and no walk is held while it stands.
// The day a cast can pose during somebody else's walk, its resume must call
// [Manager.resumeAfterLastAnswer] too.
//
// caught is already the CALLER-FACING projection ([areaUnresolved]'s own
// output) rather than the internal [areaCaught] a fresh cast computes it
// from: a resumed cast has no footprint left to derive it from (the
// footprint was fixed before any target's save was even rolled) and carries
// this projection through the window payload instead — see
// [windowStory.Caught].
func (m *Manager) finishCast(
	ctx context.Context, scope *writeScope, member string, spell SpellRef, spellRef core.Ref,
	caught []CaughtMember, out *resolution.Output,
) (*CastOutput, error) {
	targetResults, pushes, err := castOutcome(out.Outcome, member, spell)
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}

	// Spell attack dice are presented through the shared struck/missed event.
	// Allocate before adopting any writes, and preserve the token in Story.
	for i := range targetResults {
		if targetResults[i].Attack != nil {
			token := m.presentationIDs.Generate()
			if err := validatePresentationID(token); err != nil {
				return nil, fmt.Errorf("cast: %w", err)
			}
			targetResults[i].Attack.PresentationID = token
		}
	}

	// THE ROUTE IS TAKEN BEFORE THE RECORD AND THE WALK AFTER IT, which is the
	// whole of how a push is ordered here. Route is a pure computation and
	// writes nothing, so the cast's own beat can say the blast moved somebody
	// one cell instead of two; the walk that follows puts the movement beats
	// after the cast beat, which is the order a client animates them in.
	// Thunder, then the slide. See [castPush]. A shove is walked by the
	// record itself, inside the cast landing: see [landingPushes].
	if err := routeCastPushes(scope.enc, sheetsBeside(scope.standing), pushes, targetResults); err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}

	// Record only after the adopted sheets are durable. RecordCast's
	// post-append noticeDown consult must see the same hit points and
	// conditions the cast produced, matching Attack's and Activate's
	// save -> record -> commit path: a skeleton dropped by 1d4 psychic is
	// noticed from the sheet this call already wrote. If that consult fails,
	// the mechanical sheet writes remain durable and are named by
	// reportUnrecorded while this unsaved encounter scope is dropped.
	// THE SHOVES LAND INSIDE THE CAST (rpg-project#785 R3, #831): RecordCast
	// walks them after its own beats and before the deed, which is where a
	// hostile cast from free roam forms its fight. A flee is walked after the
	// record, in Continue. Split once, here, so neither step reads a value the
	// other rewrote. See [landingPushes].
	shoves, flees := landingPushes(pushes)

	toldAtThePause, err := continuedHalf(out.Outcome)
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}
	if toldAtThePause {
		// Every push is walked after the record: the cast's beat, which a
		// shove walks inside, was told at the pause.
		shoves, flees = nil, routedPushes(pushes)
	}

	var paused bool
	result, err := m.land(ctx, scope, out, &landing{
		Record: func(enc *encounter.Encounter, told concentration) error {
			if toldAtThePause {
				return tellContinuedCast(enc, member, spell, targetResults, told)
			}
			_, err := enc.RecordCast(&encounter.RecordCastInput{
				Actor: encounter.MemberID(member),
				Spell: encounter.SpellIdentity{
					Ref:  spell.Ref,
					Name: spell.Name,
				},
				Targets: targetResults,
				// PASSED THROUGH, exactly as the strike passes them: resolution
				// assembled both lists and this seam copies two slice headers. A
				// cast ends a concentration two ways — displacing one by casting
				// again, and breaking somebody else's with its damage — and
				// resolution has already put them in the order they happened.
				ConcentrationChecks: told.Checks,
				ConcentrationBreaks: told.Breaks,
				Pushes:              shoves,
			})
			return err
		},
		Continue: func(enc *encounter.Encounter) error {
			// The pushes the record left ([landingPushes]: a flee), now that
			// the cast beat naming them is on the story.
			// A failure here leaves the cast recorded and the shove untaken,
			// which is the same shape RecordCast's own failure has and is
			// reported the same way: the durable writes are named and this
			// unsaved scope is dropped.
			//
			// A PAUSE IS NOT ONE OF THOSE FAILURES, and telling them apart is
			// the whole of what this does. When a flee provokes and the reactor
			// is a player, the walk stops to ask — and by the time it does, the
			// seam that asked has already written the windows into this scope's
			// session record. Dropping the scope would throw the question away
			// and leave the table waiting on a window nobody can see; so the
			// verb commits, and says on its own output that the walk is
			// unfinished.
			var err error
			paused, err = walkCastPushes(ctx, enc, flees, spellRef)
			return err
		},
	})
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}

	var singleSave *encounter.CastSave
	var missedTargets, wardedTargets []string
	for _, target := range targetResults {
		if target.Missed {
			missedTargets = append(missedTargets, string(target.Target))
		}
		if target.Warded != nil {
			wardedTargets = append(wardedTargets, string(target.Target))
		}
	}
	if len(targetResults) == 1 {
		singleSave = targetResults[0].Save
	}
	return &CastOutput{
		MissedTargets: missedTargets,
		WardedTargets: wardedTargets,
		Spell:         spell,
		Saved:         castSaveReport(singleSave),
		Caught:        caught,
		Paused:        paused,
		Persisted:     result.Saved,
		Delivery:      result.Delivery,
	}, nil
}

// continuedHalf is whether outcome is the Continued half of a spell attack
// whose hit was told at its pause ([resolution.StrikeOutcome.Continued]):
// the cast's one beat is already on the story ([Manager.poseCastWindow]), so
// the resume tells no second one ([tellContinuedCast]).
//
// Errors: a resume holding both a Continued half and a target reached after
// the pause ([ErrInvalidWorld]). That target's strike or save would need a
// unit of its own under the cast told at the pause, and encounter has none
// (one cast, one told unit): refused, never told as a second cast. What is
// missing is an encounter verb that tells a cast's further targets (their
// strike, save and results) with no cast beat, as
// [encounter.Encounter.TellActivationResults] tells an activation's results
// with no activated beat. No spell reaches it today: every spell attack this
// build casts (Thorn Whip, Inflict Wounds, Guiding Bolt) takes one target,
// pinned by TestNoSpellAttackReachesASecondTarget.
func continuedHalf(outcome resolution.Outcome) (bool, error) {
	cast, ok := outcome.(resolution.CastOutcome)
	if !ok {
		return false, nil
	}
	continued, after := 0, 0
	for _, target := range cast.Targets {
		if target.Attack != nil && target.Attack.Continued {
			continued++
		} else {
			after++
		}
	}
	if continued > 0 && after > 0 {
		return false, fmt.Errorf("%w: a cast resumed after a hit told at its pause reached %d target(s) after it, "+
			"which have no unit under the cast already told", ErrInvalidWorld, after)
	}
	return continued > 0, nil
}

// tellContinuedCast tells what the Continued half of a spell attack lands
// on its target as what each thing IS, following the cast beat told at the
// pause, the way a continued strike adds no strike unit: each result (a
// status given, a creature moved) as the cast's result beat, with the
// concentration the resume settled, through the encounter's verb for
// results landing after the call that told their action. A half landing
// nothing tells only that concentration.
func tellContinuedCast(
	enc *encounter.Encounter, member string, spell SpellRef, targets []encounter.CastTargetResult, told concentration,
) error {
	var results []encounter.ActivationResult
	for _, target := range targets {
		results = append(results, target.Results...)
	}
	if len(results) == 0 {
		return tellConcentration(member)(enc, told)
	}
	_, err := enc.TellActivationResults(&encounter.TellActivationResultsInput{
		Actor:               encounter.MemberID(member),
		Ability:             encounter.ActivationIdentity{Ref: spell.Ref, Name: spell.Name},
		Results:             results,
		ConcentrationChecks: told.Checks,
		ConcentrationBreaks: told.Breaks,
	})
	return err
}

// routedPushes is every push with a route, shove or flee, to walk after the
// record ([walkCastPushes]).
func routedPushes(pushes []castPush) []castPush {
	var out []castPush
	for _, push := range pushes {
		if len(push.route) != 0 {
			out = append(out, push)
		}
	}
	return out
}

// poseCastWindow lands a cast that stopped on one target's save and asks the
// question resolution stopped on — reached by a fresh cast and by a resumed
// one that stops on a later target's save.
//
// WHAT SETTLED LANDS AT THE PAUSE: the price already paid, the sheets the
// earlier targets' saves changed, the concentration the cast tested or ended
// (told through [tellConcentration] with the caster as actor), and the areas
// that concentration closed. A cast paused on a save tells its beat only when
// it ends.
//
// A SPELL ATTACK PAUSED AFTER ITS HIT tells its cast at the pause: resolution
// hands the outcome so far (the targets reached before and this one's roll,
// hit and damage), and the cast beat names them with the concentration
// beside it, so a status's take on the resume is told after the blow that
// caused it. The resume tells only what came after ([continuedHalf]).
//
// The encounter is not paused: the window lives entirely in the interrupt
// ledger, and every other member's turn proceeds around it.
func (m *Manager) poseCastWindow(
	ctx context.Context, scope *writeScope, member string, spell SpellRef, caught []CaughtMember,
	out *resolution.Output,
) (*CastOutput, error) {
	pause := *out.Posed
	story := windowStory{Kind: storyCast, Caster: member, Spell: spell, Caught: caught}
	var settledTargets []encounter.CastTargetResult
	if out.Outcome != nil {
		var pushes []castPush
		var err error
		if settledTargets, pushes, err = castOutcome(out.Outcome, member, spell); err != nil {
			return nil, fmt.Errorf("cast: %w", err)
		}
		if len(pushes) != 0 {
			return nil, fmt.Errorf("cast: %w: a paused cast told a push before it ended", ErrInvalidWorld)
		}
		for i := range settledTargets {
			if settledTargets[i].Attack != nil {
				token := m.presentationIDs.Generate()
				if err := validatePresentationID(token); err != nil {
					return nil, fmt.Errorf("cast: %w", err)
				}
				settledTargets[i].Attack.PresentationID = token
			}
		}
	}
	var beat *encounter.RollWindowOutput
	result, err := m.land(ctx, scope, out, &landing{
		Record: func(enc *encounter.Encounter, told concentration) error {
			if out.Outcome == nil {
				return tellConcentration(member)(enc, told)
			}
			_, err := enc.RecordCast(&encounter.RecordCastInput{
				Actor:               encounter.MemberID(member),
				Spell:               encounter.SpellIdentity{Ref: spell.Ref, Name: spell.Name},
				Targets:             settledTargets,
				ConcentrationChecks: told.Checks,
				ConcentrationBreaks: told.Breaks,
			})
			return err
		},
		Window: func(enc *encounter.Encounter) error {
			var err error
			beat, err = openWindow(enc, scope, pause, story)
			if err != nil && !errors.Is(err, errNoWindow) {
				return err
			}
			return nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("cast: %w", err)
	}
	if beat == nil {
		return &CastOutput{Spell: spell, Posed: true, Persisted: result.Saved, Delivery: result.Delivery}, nil
	}

	roll, total := pause.Ask.Roll, pause.Ask.Total
	return &CastOutput{
		Spell:     spell,
		Posed:     true,
		Roll:      &roll,
		Total:     &total,
		Persisted: result.Saved,
		Delivery:  result.Delivery,
	}, nil
}

// normalizeCastTargets resolves the deprecated scalar at the public boundary.
// It always returns independently owned storage and never edits caller slices.
func normalizeCastTargets(target string, targets []string) ([]string, error) {
	if target != "" && len(targets) != 0 {
		return nil, fmt.Errorf("%w: received both Target and Targets", ErrBadCast)
	}
	if target != "" {
		return []string{target}, nil
	}
	return append([]string(nil), targets...), nil
}

// castAim is where the caller pointed this cast, and where they were standing
// when they did.
//
// Both halves travel together because the one refusal that needs them needs
// BOTH: a caster-edge shape takes its direction from the line between the two
// cells, and a line whose ends are the same cell is not a direction. Carried as
// a value rather than read back off the encounter here, so the cell this gate
// judges is the same cell the shape is later derived from.
type castAim struct {
	// cell is the cell a TargetCell cast was aimed at, nil for every other
	// shape.
	cell *spatial.Position

	// casterAt is the caster's own cell, as the composition placed them.
	casterAt spatial.Position
}

// castTargets enforces the profile's own target rule against what the caller
// asked for, and re-enforces the offer's per-candidate gate.
//
// # The rule comes from the content, and the reach from the offer
//
// [combatActions.CastProfile.Target] says whether this cast names anybody;
// the compiled offer says which of the members in sight are actually in range
// and eligible. Both are checked here rather than only at the door, for the
// reason Attack re-enforces reach on execution: a client may echo a selector
// that was compiled a moment ago against a target that has since walked out of
// range, and a verb that trusted the click would resolve a 60-foot cantrip
// across the room.
//
// A populated target on a self-targeted cast is REFUSED rather than ignored.
// Ignoring it would let a client believe True Strike had been pointed at the
// skeleton when the profile never offered that choice.
func castTargets(
	definition *combatActions.Definition, selected compiledOffer, requested []string, aim castAim,
) ([]string, error) {
	profile := definition.Cast

	// ONE GUARD RATHER THAN AN ARM APIECE. A cell belongs to exactly one
	// selector shape, so the refusal is stated once, before the shapes are
	// told apart, and a kind added later cannot quietly start accepting one by
	// forgetting to say no.
	if selected.declaration.TargetKind != TargetCell && aim.cell != nil {
		return nil, fmt.Errorf("%w: spell %q names no cell",
			ErrBadCast, definition.Ref.String())
	}

	if profile.Target == combatActions.CastTargetSelf || profile.Target == combatActions.CastTargetArea {
		// Neither lets the caller name anybody, and a populated list is
		// REFUSED rather than ignored for the same reason in both cases: a
		// client that believed it had pointed the spell somewhere must be told
		// it had not. An area cast's recipients are derived after this, from
		// the shape, and never from what arrived here.
		if len(requested) != 0 {
			return nil, fmt.Errorf("%w: spell %q names no targets",
				ErrBadCast, definition.Ref.String())
		}
		if selected.declaration.TargetKind == TargetCell {
			// THE OFFER SAID A CELL WAS WANTED, so its absence is the caller's
			// omission rather than a shape this door has to guess at. Nothing
			// below can proceed without it: the cube has no direction, and a
			// direction chosen here would be a rule invented at the seam.
			if aim.cell == nil {
				return nil, fmt.Errorf("%w: spell %q needs a cell to aim at",
					ErrBadCast, definition.Ref.String())
			}
			if profile.Area != nil && (profile.Area.Footprint.Origin == combatActions.AreaOriginCasterEdge ||
				profile.Area.Footprint.Shape == combatActions.AreaTriangle) && *aim.cell == aim.casterAt {
				return nil, fmt.Errorf(
					"%w: spell %q cannot be aimed at the caster's own cell, which is no direction",
					ErrBadCast, definition.Ref.String())
			}
		}
		return []string{}, nil
	}

	if len(requested) < profile.MinTargets || len(requested) > profile.MaxTargets {
		return nil, fmt.Errorf("%w: spell %q requires %d..%d targets; got %d",
			ErrBadCast, definition.Ref.String(), profile.MinTargets, profile.MaxTargets, len(requested))
	}
	for _, target := range requested {
		if target == "" {
			return nil, fmt.Errorf("%w: spell %q has an empty target",
				ErrBadCast, definition.Ref.String())
		}
		candidate, offered := selected.targets[target]
		if !offered {
			return nil, fmt.Errorf("%w", ErrStaleDeclaration)
		}
		if candidate.refused != nil {
			// A holder of what the spell gives goes on to resolution, which
			// skips it beside a target that does not hold it; named alone
			// with other holders, it is refused below in the rules' words.
			continue
		}
		if !candidate.available {
			reason := "target is unavailable"
			if candidate.why != nil {
				reason = candidate.why.Text
			}
			return nil, fmt.Errorf("%w: target %q: %s", ErrStaleDeclaration, target, reason)
		}
	}
	if refused := everyRefused(selected.targets, requested); refused != nil {
		return nil, refused
	}
	return append([]string(nil), requested...), nil
}

// everyRefused is the first named target's refusal when every named target
// is a candidate the rules refuse the giving ([targetPreflight].refused),
// or nil when any is not or none is named.
func everyRefused(targets map[string]targetPreflight, named []string) *CannotActivateError {
	var first *CannotActivateError
	for _, target := range named {
		refused := targets[target].refused
		if refused == nil {
			return nil
		}
		if first == nil {
			first = refused
		}
	}
	return first
}

// castRefusedTargets is the refusal of the cast offer selected by id when
// every target named is a candidate the rules refuse the giving
// ([everyRefused]), or nil.
func castRefusedTargets(offers []compiledOffer, id string, named []string) *CannotActivateError {
	for i := range offers {
		if offers[i].verb == VerbCast && offers[i].declaration.ID == id {
			return everyRefused(offers[i].targets, named)
		}
	}
	return nil
}

// castOption enforces the profile's own menu against the id the caller sent,
// the way castTargets enforces its target rule — and for the same reason it is
// stated here rather than left to the layer below: a client that believed it
// had chosen a word must be told when it had not.
//
// BOTH HALVES ARE REFUSED, because each one is a different client bug. A word
// on a spell that offers no menu means something was sent that nothing will
// ever read. No word on a spell that offers one means the effect bound to the
// choice has nothing to write, and a compulsion with no word in it is a
// condition that compels nothing.
//
// The menu comes from the regenerated definition rather than from the compiled
// row, so the words judged here are the words the cast is about to run.
// [Declaration.Options] is the projection of that same menu, which is how the
// caller knew what to send.
//
// # Resolution re-checks this, and the door still belongs here
//
// An offer is a compiled snapshot and a definition is what runs, so the layer
// that runs it makes the same judgement again — deleting this function leaves
// every refusal above still happening, one layer down. What is lost is the
// SENTENCE: a host that sent the wrong word gets this package's own account of
// which spell offered what, in the vocabulary of the declaration it was handed,
// rather than a translated inner error about a definition it never saw. The
// tests pin the sentence for that reason.
func castOption(definition *combatActions.Definition, option string) error {
	profile := definition.Cast
	if profile == nil {
		// A compiled Cast offer always carries one; failing closed here keeps a
		// provider defect from reaching the binding as a silent empty menu.
		return fmt.Errorf("%w: spell %q declares no cast profile",
			ErrBadCast, definition.Ref.String())
	}
	if len(profile.Options) == 0 {
		if option != "" {
			return fmt.Errorf("%w: spell %q offers no options",
				ErrBadCast, definition.Ref.String())
		}
		return nil
	}
	if option == "" {
		return fmt.Errorf("%w: spell %q offers %d options and the cast chose none",
			ErrBadCast, definition.Ref.String(), len(profile.Options))
	}
	if !profile.HasOption(option) {
		return fmt.Errorf("%w: spell %q does not offer the option %q",
			ErrBadCast, definition.Ref.String(), option)
	}
	return nil
}

// castSaveReport projects the composition's save onto the caller's own.
// Nil in, nil out: a cast with no gate rolled nothing, and the absence is the
// answer.
func castSaveReport(save *encounter.CastSave) *CastSaveReport {
	if save == nil {
		return nil
	}
	return &CastSaveReport{
		Saver:       string(save.Saver),
		Ability:     save.Ability,
		Roll:        save.Roll,
		Total:       save.Total,
		DC:          save.DC,
		Succeeded:   save.Succeeded,
		Calculation: sessionRollCalculationFor(save.Calculation),
	}
}
