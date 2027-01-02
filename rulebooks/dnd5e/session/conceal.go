// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// conceal.go is THE SEAM'S HALF OF CONCEALMENT (living-world slice 1, wave 1b
// — rpg-toolkit#1375; ruled on rpg-project#350 and #351): the two capabilities
// a concealed field refuses to build without, implemented from things this
// package already owns. The composition owns every rule about what concealment
// MEANS; what it cannot know is how a check resolves against a character
// (checkSeam — answered by handing the stored record to resolution, the one
// layer that lawfully loads sheets and folds chains) and how far the host's
// light-and-sight truth reaches (witnessSeam). Both are the
// [encounter.Standing] move again: the lookup lives here, the rule lives
// where the rules live.

// stagedCheck is one member's stored character record, staged for check
// resolution, with the verb's own context.
//
// STAGED BY THE VERB, BEFORE THE COMPOSITION ACTS, and that ordering is a
// secrecy law rather than a convenience. The composition consults
// [encounter.CheckResolver] from the sweep that runs when a member comes near
// hidden content, and only then — so a resolver that fetched the record
// lazily, at consult time, would fail a member with no loadable character in
// exactly and only the places with something to find, and the refusal itself
// would tell that member something was there. Staging up front makes "who
// can roll checks" decided identically wherever a member stands, near a
// secret or not — and the record is VALIDATED at staging for the same reason:
// a sheet that will not load must refuse here, uniformly, not at a consult
// whose very occurrence depends on what is nearby.
//
// WHAT IS STAGED IS A RECORD, NOT A SHEET. Check resolution moved behind
// resolution's door (resolution v0.27.0's MakeCheck, toolkit#1380; re-ruled
// on rpg-project#351): resolution loads the character, attaches their
// conditions, selects the best listed approach, and rolls with the
// AbilityCheckChain firing on its own lawful bus — this seam holds no sheet
// at roll time, no bus ever (TestNoBusLivesInThisModule), and no rule.
// Records in, answers out.
type stagedCheck struct {
	// ctx is the staging verb's own context, carried because the
	// composition's capability interface takes none — the consult happens
	// inside the verb's own synchronous call, so its lifetime is exactly
	// this context's.
	ctx context.Context

	data *character.Data
}

// stageCheck fetches one member's character record, proves it loads, and
// stages it on the scope for [checkSeam] to find.
//
// Characters are the only finders in v1 (rpg-project#351): a seated player
// with no loadable character is refused here, uniformly, before the
// composition ever sweeps. See [stagedCheck] for why the refusal
// must not wait for the consult. The loaded sheet is deliberately discarded:
// it exists to make ErrBadCharacter fire at the same uniform point
// ErrNoCharacter does, and the sheet resolution rolls is the one RESOLUTION
// loads, inside its own interaction.
func (m *Manager) stageCheck(ctx context.Context, scope *writeScope, role, member string) error {
	data, err := m.sheetsFor(nil).load(ctx, role, member)
	if err != nil {
		return err
	}
	if _, err := character.Load(ctx, data); err != nil {
		return fmt.Errorf("%s %q: %w: %v", role, member, ErrBadCharacter, err)
	}

	if scope.checks == nil {
		scope.checks = make(map[string]*stagedCheck, 1)
	}
	scope.checks[member] = &stagedCheck{ctx: ctx, data: data}
	return nil
}

// checkSeam is this package's [encounter.CheckResolver], bound to the live
// write scope the way [strikerSeam] is and for the same chicken-and-egg
// reason: LoadEncounter needs the capability to construct the very
// *encounter.Encounter whose concealment sweep later consults it, so the seam reads
// scope AT CALL TIME, well after openForWrite has settled the fields.
type checkSeam struct {
	m     *Manager
	scope *writeScope
}

// compile-time proof the seam satisfies what it is handed to.
var _ encounter.CheckResolver = checkSeam{}

// ResolveCheck resolves one authored check for one member through
// [Manager.resolveStagedCheck] — shared with [Manager.Unlock] so the two
// verbs that resolve checks cannot drift.
func (c checkSeam) ResolveCheck(in *encounter.ResolveCheckInput) (*encounter.ResolveCheckOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("resolve check: %w", ErrNilInput)
	}
	return c.m.resolveStagedCheck(c.scope, string(in.Member), in.Approaches, checkNoticeOf(in.Notice))
}

// checkNoticeOf is the encounter's [encounter.NoticeContext] as the
// courier's [resolution.CheckNotice], carried field for field and judged
// there: who notices, whether passively, the places what is noticed stands
// in, and how far off. Nil (no notice by sight) stays nil. The observer and
// every place it names are handed in beside it by the one roster and place
// list a check already carries ([Manager.checkOthers], [placesOf]); one
// missing is the courier's refusal, never filled in here.
func checkNoticeOf(notice *encounter.NoticeContext) *resolution.CheckNotice {
	if notice == nil {
		return nil
	}
	return &resolution.CheckNotice{
		Observer: string(notice.Observer),
		Passive:  notice.Passive,
		In:       slices.Clone(notice.In),
		Feet:     notice.Feet,
	}
}

// ResolveDiscoveryCheck resolves one automatic attempt, made when a member
// comes near hidden content, through the same [Manager.resolveStagedCheck]
// as ResolveCheck. The only difference is the sheet it reads: the staged
// record precedes the verb's own writes, so it is refreshed first.
func (c checkSeam) ResolveDiscoveryCheck(in *encounter.ResolveCheckInput) (*encounter.ResolveCheckOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("resolve discovery check: %w", ErrNilInput)
	}
	staged := c.scope.checks[string(in.Member)]
	if staged == nil {
		return nil, ErrNoSheet
	}
	if c.scope.walker != nil && c.scope.walker.ID == string(in.Member) {
		staged.data = c.scope.walker
	} else {
		// Staging precedes the verb's own writes, not only other requests.
		// Join, for example, stages the incoming member and then persists a
		// LongRest before placement triggers this check. Reusing that staged
		// record would reattach pre-rest effects (such as Rage). The session
		// guard does not make the old record current after an in-verb save.
		// The walker above is the exception: its unpaid/in-flight movement
		// state lives on the scope and must not be replaced from storage.
		fresh, err := c.m.sheetsFor(nil).load(staged.ctx, "discovery observer", string(in.Member))
		if err != nil {
			return nil, err
		}
		staged.data = fresh
	}
	return c.ResolveCheck(in)
}

// stagedCheckOutcome is one check's result on the way out of resolution,
// before this seam has decided what to do with a pose: either a finished
// verdict, or the question resolution stopped on. Exactly one is set, the
// same presence law [resolution.Output.Posed] keeps.
type stagedCheckOutcome struct {
	Verdict *encounter.ResolveCheckOutput
	Posed   *resolution.Pause
	// Takes are the offers the check took on its way (a Guidance an unseated
	// cleric gave at once), in order, for the verb to tell ahead of the
	// beat the check lands or the window it poses ([recordTakes]).
	Takes []statusTelling
}

// resolveStagedCheckPoseable is THE ONE PLACE A CHECK CROSSES TO RESOLUTION
// at this seam: the staged record goes down, [resolution.MakeCheck] loads
// the character with their conditions attached, selects the best listed
// approach (net pricing — the member's modifier against each route's own
// DC — ties to authored order; the mechanism ruling that briefly lived here,
// now resolution's own pin), rolls it with the AbilityCheckChain firing on
// resolution's bus, and the verdict — or the pose — comes back as data.
//
// [Manager.Unlock] calls this directly and can honour a pose.
// [resolveStagedCheck] wraps it for [checkSeam], which cannot: see that
// function's own doc.
//
// A member with no staged record is a wiring fault: the verb that reached
// the composition without staging its actor is this package's own bug, and
// the error says so at the point of failure rather than rolling a check for
// nobody.
//
// EVERY SHEET THE CHECK CHANGED is written back through the same
// save-and-report path a swing's dirty sheets use ([Manager.saveCheckDirty]),
// on a posed outcome too, and every other member of the run is handed in
// ([Manager.checkOthers]) so a cast on another sheet that keeps up the die
// this check spends is told of it and saved.
//
// REACH DROPPED: a seated monster with no stat block is passed over and
// named to the courier ([reachOf]); a reach the courier lets go of through
// it is told to the host's log, one Warn line per drop
// ([Manager.logReachDropped]).
func (m *Manager) resolveStagedCheckPoseable(
	scope *writeScope, member string, approaches []encounter.CheckApproach, notice *resolution.CheckNotice,
) (*stagedCheckOutcome, error) {
	staged, ok := scope.checks[member]
	if !ok {
		return nil, fmt.Errorf("resolve check for %q: no record was staged for this verb: %w",
			member, ErrNoSheet)
	}

	others, passed, err := m.checkOthers(staged.ctx, scope, member)
	if err != nil {
		return nil, err
	}
	game, err := scope.game()
	if err != nil {
		return nil, err
	}
	out, err := resolution.MakeCheck(staged.ctx, &resolution.CheckInput{
		Game:        game,
		Character:   staged.data,
		Others:      others,
		Approaches:  approaches,
		Roller:      &diceSeam{roller: m.dice},
		Chooser:     m.statusChooser(scope),
		Places:      placesOf(scope.data),
		NotHandedIn: notHandedIn(staged.data, others, placesOf(scope.data), passed),
		Notice:      notice,
		Live:        liveWorld(scope.enc),
	})
	switch {
	case holderNotHandedIn(err) != nil:
		return nil, fmt.Errorf("member %q: %w", member, holderNotHandedIn(err))
	case errors.Is(err, resolution.ErrBadCheck):
		// A check the rulebook cannot judge — a route naming no rulebook
		// skill or ability, an empty approach list — is a CONTENT defect:
		// the world that authored it is unusable, and the host matches the
		// same sentinel it matches for every other unreadable world.
		// Resolution's own account rides as text so the message still names
		// the offending ref (never a silent -5 from an unknown key).
		return nil, fmt.Errorf("member %q: %w: %v", member, ErrInvalidWorld, err)
	case err != nil:
		// Anything else is foreign (rpgerr): carried as text, never wrapped
		// into our chain (translate's own law).
		return nil, fmt.Errorf("member %q: check failed: %v", member, err)
	}

	// EVERY ACT A HELD STATUS ASKED FOR IS LANDED OR REFUSED ([checkActs]):
	// a check carries out no giving, so only its takes pass.
	takes, err := checkActs(whenGivenCarried{}, out.Acts)
	if err != nil {
		return nil, err
	}
	if err := m.saveCheckDirty(staged.ctx, scope, out); err != nil {
		return nil, err
	}
	if out.Posed != nil {
		return &stagedCheckOutcome{Posed: out.Posed, Takes: takes}, nil
	}

	// THE CALCULATION CROSSES WITH THE VERDICT. This seam used to narrow the
	// check to {Beaten, Applied, Total}, and everything the rules package had
	// recorded about the roll — both d20 faces, which one was kept, the rule
	// that decided it — died right here (rpg-project#462).
	return &stagedCheckOutcome{Verdict: &encounter.ResolveCheckOutput{
		Beaten:      out.Result.Success,
		Applied:     out.Applied,
		Total:       out.Result.Total,
		Calculation: rollCalculationFor(out.Calculation),
		Dimmed:      dimmedFor(out.Dimmed),
	}, Takes: takes}, nil
}

// dimmedFor is the courier's [resolution.CheckDimmed] as the encounter's
// [encounter.Dimmed], field for field: why a noticing was harder. Source is
// the place's status by its ref ("dnd5e:statuses:thin_smoke"), as a sight
// area names the status it shows ([SightArea].Ref). Nil (nothing dimmed it)
// stays nil.
func dimmedFor(dimmed *resolution.CheckDimmed) *encounter.Dimmed {
	if dimmed == nil {
		return nil
	}
	return &encounter.Dimmed{
		Source:       rollSourceFor(dimmed.Source).Ref,
		Disadvantage: dimmed.Disadvantage,
		PassiveShift: dimmed.PassiveShift,
	}
}

// checkOthers is every other member of the run, loaded fresh at this moment,
// for a check to attach beside its checker (rpg-project#989): a resolution
// loads everyone its outcome can touch. It is the roster a rest and a
// departure hand in ([Manager.othersOf]).
//
// It returns who it passed over beside them ([Manager.othersPassing]), for
// the check to name to the courier ([reachOf]).
func (m *Manager) checkOthers(
	ctx context.Context, scope *writeScope, checker string,
) ([]resolution.Participant, map[status.Origin]resolution.NotHandedInReason, error) {
	return m.othersPassing(ctx, scope, m.sheetsFor(nil), &pendingSheets{}, checker)
}

// saveCheckDirty writes back every sheet a check changed, the checker's and
// any other's, through the verb's store, and keeps the staged records and the
// walker's own sheet current with what was saved (rpg-project#989). What a
// held status's step gave on the roll ([resolution.CheckOutput.Given]) is
// held for the verb's commit ([writeScope.holdGiven]), with the steps it
// refused (CheckOutput.Refused, told to their holders): every check crosses
// here, and one inside an encounter call cannot append to that encounter.
func (m *Manager) saveCheckDirty(ctx context.Context, scope *writeScope, out *resolution.CheckOutput) error {
	scope.holdGiven(out.Given)
	scope.heldRefused = append(scope.heldRefused, out.Refused...)
	for _, data := range out.DirtyCharacters {
		if data == nil {
			continue
		}
		if err := m.sheetsFor(scope).save(ctx, data); err != nil {
			return err
		}
		if staged, ok := scope.checks[data.ID]; ok {
			staged.data = data
		}
		if scope.walker != nil && scope.walker.ID == data.ID {
			scope.walker = data
		}
	}
	// A PLACE THE CHECK CHANGED is stored, and one whose ending emptied it closes its
	// area (rpg-project#1932).
	return scope.landPlacesClosing(out.DirtyPlaces, out.PlacesEnded)
}

// requireCalculation is the PRODUCER HALF of rpg-project#462's carrier rule.
//
// The beat's Calculation field is nil-able, and has to be: a payload written
// before the field existed carries none, and a decoder that refused those
// would delete history that happened. That leniency is exactly what makes a
// producer's omission invisible — a missing optional field on a new beat looks
// identical to an old beat — so every verb in this build that ROLLED a check
// refuses to write the beat without the roll behind it.
//
// verb and subject name the refusal so a host reading the message knows which
// verb lost it and for whom. A verb that rolled NOTHING never calls this:
// opening an unlocked door faces no DC, and nil there is the truth.
func requireCalculation(verb, subject string, calculation *encounter.RollCalculation) error {
	if calculation != nil {
		return nil
	}

	return fmt.Errorf("%s: %w: the check for %q settled with no roll behind its total",
		verb, ErrNoCalculation, subject)
}

// requirePosedCalculation is [requireCalculation] for the window that ASKS.
// The paused window is where a roll is first seen, and the player is about to
// decide with it in front of them (rpg-project#462 R5), so a question posed
// without it is refused rather than asked.
func requirePosedCalculation(verb, subject string, calculation *dnd5eEvents.RollCalculation) error {
	if calculation != nil {
		return nil
	}

	return fmt.Errorf("%s: %w: the paused check for %q asks with no roll behind it",
		verb, ErrNoCalculation, subject)
}

// resolveStagedCheck is [checkSeam]'s [encounter.CheckResolver] entry —
// discovery's find checks land here. [encounter.CheckResolver]'s own signature
// has no way to carry a pose (that seam is a different module and this
// slice does not touch it; see docs/ideas/cleric/plan.md), so a checker
// holding an offer here has it silently KEPT: this seam asks
// [resolution.ResumeCheck] to decline on the checker's behalf, exactly the
// answer that costs nothing, rather than spend a die nobody was asked about
// or refuse the whole check. [Manager.Unlock] uses
// [resolveStagedCheckPoseable] directly instead, and can pose for real.
//
// REACH DROPPED: a seated monster with no stat block is passed over and
// named to the courier ([reachOf]); a reach the courier lets go of through
// it is told to the host's log, one Warn line per drop
// ([Manager.logReachDropped]).
func (m *Manager) resolveStagedCheck(
	scope *writeScope, member string, approaches []encounter.CheckApproach, notice *resolution.CheckNotice,
) (*encounter.ResolveCheckOutput, error) {
	outcome, err := m.resolveStagedCheckPoseable(scope, member, approaches, notice)
	if err != nil {
		return nil, err
	}
	scope.holdTakes(outcome.Takes)
	if outcome.Verdict != nil {
		return outcome.Verdict, nil
	}
	return m.declineStagedOffer(scope, member, *outcome.Posed)
}

// declineStagedOffer finishes a posed check by declining whatever was offered,
// for a caller that cannot ask the question ([resolveStagedCheck]'s own
// reason). Nothing is re-rolled and nothing is re-folded — the seam's own
// small [resolution.ResumeCheck] caller, [Manager.answerCheck]'s
// sibling for the answer this seam gives instead of asking.
func (m *Manager) declineStagedOffer(
	scope *writeScope, member string, pause resolution.Pause,
) (*encounter.ResolveCheckOutput, error) {
	staged, ok := scope.checks[member]
	if !ok {
		return nil, fmt.Errorf("resolve check for %q: no record was staged for this verb: %w",
			member, ErrNoSheet)
	}

	others, passed, err := m.checkOthers(staged.ctx, scope, member)
	if err != nil {
		return nil, err
	}
	game, err := scope.game()
	if err != nil {
		return nil, err
	}
	out, err := resolution.ResumeCheck(staged.ctx, &resolution.CheckResumeInput{
		Game:        game,
		Pause:       pause,
		Answer:      resolution.Decline(),
		Character:   staged.data,
		Others:      others,
		Roller:      &diceSeam{roller: m.dice},
		Chooser:     m.statusChooser(scope),
		Places:      placesOf(scope.data),
		NotHandedIn: notHandedIn(staged.data, others, placesOf(scope.data), passed),
		Live:        liveWorld(scope.enc),
	})
	if invalid := holderNotHandedIn(err); invalid != nil {
		return nil, fmt.Errorf("member %q: %w", member, invalid)
	}
	if err != nil {
		return nil, fmt.Errorf("member %q: resume check failed: %v", member, err)
	}
	m.logReachDropped("check", out.ReachDropped)
	takes, err := checkActs(whenGivenCarried{}, out.Acts)
	if err != nil {
		return nil, err
	}
	if err := m.saveCheckDirty(staged.ctx, scope, out); err != nil {
		return nil, err
	}
	scope.holdTakes(takes)

	return &encounter.ResolveCheckOutput{
		Beaten:      out.Result.Success,
		Applied:     out.Applied,
		Total:       out.Result.Total,
		Calculation: rollCalculationFor(out.Calculation),
		Dimmed:      dimmedFor(out.Dimmed),
	}, nil
}

// witnessSeam is this package's [encounter.Witness]: who currently perceives
// a hidden door standing open, answered FROM THE ONE SIGHT SEAM.
//
// The consistency obligation (review-1373, on the record): Sight and Witness
// must agree, because a Sight that sees through an open hidden door while
// Witness denies perception would deliver a hidden-floor percept with no
// reveal. This seam earns the agreement structurally rather than by promise —
// the three predicates below are [encounter]'s own percept predicates,
// answered by the same instruments:
//
//   - reach comes from the SAME sheet seam the live encounter asks
//     (sheetsBeside(scope.standing) — it shares the verb's roster-kind
//     snapshot, so a member placed by this very verb is already known to it);
//   - line of sight is asked of the encounter's own canvas
//     ([encounter.Encounter.Canvas]), the same geometry rebuildPercepts
//     walks;
//   - the range test is rebuildPercepts's own strictly-greater cut ("a
//     member exactly at the edge of your sight is inside it"), applied
//     through [encounter.Encounter.Distance] — the same grid metric.
//
// # Either geometry, one question (rpg-project#490, E7)
//
// A door stands in exactly one of two geometries and the composition fills
// exactly one of [encounter.PerceiversInput]'s two lists to say which: Edges
// for a door on a crossing, Cells for a footprint door's rectangle. BOTH ARE
// READ HERE, and they collapse into one question — "which cells would a
// perceiver have to see?" — because the answer is the same for both: an
// edge's two endpoints are cells, and a rectangle's footprint is cells, and
// the three predicates above take a cell either way.
//
// Reading only Edges would be the failure this module refuses everywhere
// else. A footprint door fills Cells and leaves Edges empty, so an
// Edges-only loop would fall through and answer "nobody" — a secret that
// could never be perceived by anyone, silently, no matter who stood in front
// of it. Hence a shared helper rather than a second loop: a rule written
// twice is a rule that drifts, and the drift would be invisible.
//
// A member perceives the door when they see ANY ONE of those cells. For an
// edge door that is the pre-existing law ("either endpoint of any crossing")
// unchanged, and for a footprint door it is the same reach the composition's
// own derivation and probe law ask of a rectangle.
//
// Calling back into the live encounter from inside its own verb is the
// established reentrancy pattern ([strikerSeam] reads Members and Records
// from inside a driven turn); everything read here is read-only.
type witnessSeam struct {
	scope *writeScope
}

// compile-time proof the seam satisfies what it is handed to.
var _ encounter.Witness = witnessSeam{}

// perceptibleCells is the cells a perceiver would have to see for this door,
// whichever geometry it stands in: both endpoints of every crossing for an
// edge door, the rectangle's own cells for a footprint door.
//
// The composition fills exactly one of the two lists ([encounter.PerceiversInput]),
// so in practice exactly one branch contributes — but nothing here depends on
// that, which is deliberate: a door that somehow arrived with both would be
// answered about both rather than half-answered about one.
func perceptibleCells(in *encounter.PerceiversInput) []spatial.Position {
	out := make([]spatial.Position, 0, 2*len(in.Edges)+len(in.Cells))
	for _, edge := range in.Edges {
		out = append(out, edge.From, edge.To)
	}
	out = append(out, in.Cells...)

	return out
}

// Perceivers reports which members currently perceive the door. See the
// type's own doc for where each predicate comes from.
func (w witnessSeam) Perceivers(in *encounter.PerceiversInput) ([]encounter.MemberID, error) {
	if in == nil {
		return nil, fmt.Errorf("perceivers: %w", ErrNilInput)
	}
	enc := w.scope.enc

	roster, err := enc.Members()
	if err != nil {
		return nil, err
	}
	canvas, err := enc.Canvas()
	if err != nil {
		return nil, err
	}
	reach, err := sheetsBeside(w.scope.standing).Sight(rosterIDs(roster))
	if err != nil {
		return nil, err
	}

	want := perceptibleCells(in)

	var out []encounter.MemberID
	for _, member := range roster {
		feet := reach[member.ID]
		for _, cell := range want {
			if enc.Distance(member.Position, cell) <= float64(feet) &&
				!canvas.IsLineOfSightBlocked(member.Position, cell) {
				out = append(out, member.ID)
				break
			}
		}
	}
	return out, nil
}
