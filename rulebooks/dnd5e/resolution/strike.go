// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/rolls"
)

// criticalThreshold is the roll at or above which an attack crits. A flat 20
// here rather than a field: nothing in slice 1 lowers it, and the attack chain
// carries the number so an effect that does will be read from the folded event
// rather than from this constant.
const criticalThreshold = 20

// StrikeInput describes one attack over an inert shared definition.
type StrikeInput struct {
	AttackerID string
	TargetID   string
	Definition combatActions.Definition

	// Imposed are disadvantage sources the CALLER brings to this swing,
	// folded onto the attack chain beside the ones this machine finds for
	// itself.
	//
	// ONE CALLER TODAY: a sequence's second step, carrying the reason its own
	// definition declared ("second attack of a multiattack"). Sources rather
	// than a flag, for [rolls.RollD20]'s reason — a keep record names the
	// rules that met, and a boolean cannot (rpg-project#462).
	//
	// They join the chain BEFORE the fold, so an effect that grants advantage
	// cancels this disadvantage exactly as it cancels the long-range source
	// this machine appends itself. A caller that added them afterwards would
	// be imposing a penalty nothing in the game could answer.
	Imposed []dnd5eEvents.AttackModifierSource

	// Opportunity marks this swing as an opportunity attack — the reaction a
	// creature makes as another leaves its reach. It is not on the assembled
	// profile, because the same weapon swings both ways; the caller that
	// raises the reaction knows it, and the frame carries it to the rules
	// that read it.
	Opportunity bool

	// Chooser answers a status's offer made during this strike without
	// pausing (courier plan decision Q5): a creature nobody plays answers
	// with the default chooser, which takes every offer it can pay. Nil
	// pauses the strike at the first offer ([PauseStatusOffer]). Read only
	// on the statuses path.
	Chooser StatusChooser

	Roller dice.Roller
}

// StrikeOutcome is what an attack produced, in enough detail to explain it.
//
// A bare "hit for 6" cannot answer the question a player actually asks, which
// is why: what made it hit, what the target's AC was, which effects granted
// advantage, and — when the blow carried a rider — whether the save that gated
// it succeeded. All of that is here, and the miss case carries the same
// breakdown rather than an empty struct.
type StrikeOutcome struct {
	// Retaliation is the optional save and damage produced after this strike.
	Retaliation *RetaliationOutcome

	// AttackerID and TargetID name the two sides.
	AttackerID string
	TargetID   string

	// Roll is the d20 as rolled, after advantage or disadvantage was applied.
	Roll int

	// Total is the settled sourced calculation total.
	Total int

	// Calculation is the complete sourced d20, fixed bonus, and selected dice contributions.
	Calculation *dnd5eEvents.RollCalculation

	// TargetAC is what the total had to reach.
	TargetAC int

	// Hit is whether it landed. A natural 1 never does and a natural 20
	// always does, whatever the arithmetic says.
	Hit bool

	// Critical is whether the roll was a natural 20.
	Critical bool

	// Folded is the attack chain after every subscriber had its say — the
	// record of which effects granted advantage or imposed disadvantage. Its
	// Frame is always zero here: the execution frame the rules read stays
	// inside resolution. Zero on the statuses path, which folds no chain:
	// the advantage there is named on Calculation's d20.
	Folded dnd5eEvents.AttackChainEvent

	// Damage is what was dealt. Zero on a miss.
	Damage int

	// DamageInstances are the typed amounts that landed: the target step's
	// settlement, one per damage type taken above zero. Empty on a miss.
	DamageInstances []damage.Instance

	// DamageComponents are the damage trace, the same shape a contest's
	// [ImposedEffect.Components] carries: the dealt components, the target's
	// reductions, and one line per multiplied type naming the rule that
	// decided it. They total what the target step settled on; no line carries
	// a multiplier factor. Empty on a miss.
	DamageComponents []dnd5eEvents.DamageComponent

	// Conditions records each declared on-hit application in declaration order.
	Conditions []ConditionOutcome

	// FollowUps are the checks the damage came back with, in append order —
	// a concentrating defender's Constitution check and what failing it ended.
	// Empty on a miss and on a hit against nobody holding an ongoing rule.
	FollowUps []FollowUpOutcome

	// Continued marks the half of a strike reported after a post-hit pause:
	// AttackerID, TargetID and Retaliation are set and every hit field is
	// zero, because the hit was told in the output that paused.
	Continued bool

	// StatusDamage is the damage a status's own step dealt during this
	// strike, in the order it was dealt: wrath of the storm's lightning at
	// the attacker, say. Statuses path only; empty on the old path and when
	// no status dealt any.
	StatusDamage []StatusDamage

	// Warded is set when the target's Sanctuary ward stopped this attack
	// before any roll — the attacker failed a Wisdom save against the
	// warding caster. Every other field above stays zero: there was no d20,
	// no AC comparison, no damage. Nil when no ward applied or every ward
	// the target held was cleared.
	Warded *WardOutcome
}

// ConditionOutcome records whether one declared on-hit condition landed.
type ConditionOutcome struct {
	// Imposed preserves authoritative application and replacement addresses.
	Imposed []ImposedEffect `json:"imposed,omitempty"`
	Ref     core.Ref        `json:"ref"`
	Contest *ContestOutcome `json:"contest,omitempty"`
	Applied bool            `json:"applied"`
}

func (StrikeOutcome) isOutcome() {}

// NewStrike returns the machine for one attack: fold the attack chain, roll it
// against AC, and on a hit deal damage and contest whatever rider the action
// declared.
//
// Linear, and re-enterable by construction rather than by intent. Every phase
// boundary is a yielded step, so the machine's own fields are the only state
// there is and nothing accumulates on the Go stack between phases — which is
// what the reaction windows of ADR-0027 will need, and why they can be added
// without rebuilding this. They are not here: reactions are wave 5.
func NewStrike(in *StrikeInput) Machine {
	return newStrikeMachine(in)
}

// newStrikeMachine builds the machine with the production damage seam
// installed. Both entries — a fresh strike and a resumed one — come through
// here, which is what keeps combat.Combatant named in this file alone
// (TestOnlyStrikeNamesTheKeeperSurface).
func newStrikeMachine(in *StrikeInput) *strikeMachine {
	return &strikeMachine{in: in, applyDamage: applyToSheet}
}

// applyDamageFunc is the one target-application boundary: the target step
// applies what it settled through it. Keeping it as a dependency lets tests
// count calls while delegating to the real combatant.
type applyDamageFunc func(context.Context, combat.Combatant, *combat.ApplyDamageInput) *combat.ApplyDamageResult

// applyToSheet is the production application: the target's own sheet.
func applyToSheet(
	ctx context.Context, target combat.Combatant, input *combat.ApplyDamageInput,
) *combat.ApplyDamageResult {
	return target.ApplyDamage(ctx, input)
}

type strikeMachine struct {
	in *StrikeInput

	// applyDamage is the target step's application seam; NewStrike always
	// installs [applyToSheet].
	applyDamage applyDamageFunc

	// cast is the sheets this interaction attached, kept because a phase after
	// the first needs them and a step's closure is handed only a bus.
	cast *Participants

	attack    *combatActions.AttackProfile
	sourceRef *core.Ref
	prepared  []preparedCondition

	// target and longRange are what preflight found, kept because the first
	// step is built after it rather than inside it.
	target    combat.Combatant
	longRange bool

	// resume is the frozen half and the answer to a pause this machine
	// already made, or nil for a fresh strike. See [Resume].
	resume *strikeResume

	// whole makes a post-hit resume report the whole strike rather than its
	// continued half. Set by a cast resuming its inner strike: a cast is one
	// told unit, and told nothing at its pause.
	whole bool

	// rollFrame is the attack-roll frame, built once before the attack chain
	// folds. See [strikeMachine.attackRollFrame].
	rollFrame *contributions.Frame

	// frame is the post-fold frame — rollFrame with Advantage settled —
	// built once on first use and read by every rule asked after the fold.
	// See [strikeMachine.executionFrame].
	frame *contributions.Frame

	// outcome accumulates across phases. It is the machine's whole state, and
	// the reason a suspension between any two phases would need nothing else.
	outcome StrikeOutcome

	// status is the statuses path's own state ([strikeMachine.statusStart]);
	// nil on the old path, and on a fresh strike until it starts.
	status *statusStrike
}

// Start validates the profile and produces the first post-payment resolution step.
//
// A RESUMED machine takes the same preflight and a different first step: the
// attack chain has already been folded and the d20 has already been rolled, so
// re-folding would be a second fold with side effects — a subscriber that
// records an attempt would record two — and re-rolling would throw away the
// number the player was asked about.
func (m *strikeMachine) Start(ctx context.Context, cast *Participants) (Step, error) {
	if callShape(cast) == shapeStatuses {
		return m.statusStart(ctx, cast)
	}
	if err := m.legacyOnHitCarried(cast); err != nil {
		return nil, err
	}
	if m.resume != nil && m.resume.postHit != nil {
		m.cast = cast
		m.outcome = m.resume.postHit.Outcome
		m.outcome.FollowUps = nil
		return m.answerPostHit(ctx)
	}
	if err := m.preflight(ctx, cast); err != nil {
		return nil, err
	}
	if m.resume != nil {
		if m.resume.beforeRoll != nil {
			return m.answerBeforeRoll(), nil
		}
		return m.resumeStep(), nil
	}
	return m.sanctuaryStep(cast), nil
}

// sanctuaryStep runs before the effective-AC/roll steps: it ends the
// attacker's OWN Sanctuary first if they hold one — RAW's self-break,
// unconditional for a Strike, which is always an attack — then works
// through every Sanctuary ward the target holds that the attacker is not
// already immune to. See docs/ideas/cleric/plan.md's Sanctuary section for
// why this lives here rather than as a subscription on the condition
// itself, and why the self-break fires on the attempt regardless of
// whether THIS attack is itself warded off.
//
// The strike's attack-roll frame is built here, after the self-break and
// before ward selection, so the wards are chosen by the held rule from the
// same frame the attack chain and the damage fold read (rpg-project#520).
// A held rule that cannot answer fails the strike (R13).
func (m *strikeMachine) sanctuaryStep(cast *Participants) Step {
	next := m.effectiveACStep(m.target, m.longRange)
	return Gather{
		name: "sanctuary self-break",
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			if err := endSanctuaryIfHeld(ctx, bus, cast, m.in.AttackerID); err != nil {
				return nil, err
			}
			frame, err := m.attackRollFrame(ctx)
			if err != nil {
				return nil, err
			}
			pending, err := strikeWards(frame, cast, m.in.TargetID)
			if err != nil {
				return nil, err
			}
			return m.wardCheckStep(cast, pending, 0, next)
		},
	}
}

// wardCheckStep works through pending Sanctuary wards one at a time as
// nested saving throws, [requestSave]'s own shape. A save can itself be
// posed (an attacker holding a Resistance die, say); this step sets no
// onPause, so a colliding offer surfaces as [Request]'s existing "a
// requester cannot be suspended" refusal — a named error, not silent
// corruption — rather than a freeze/resume shape for this new interruption
// point. Documented as a known gap, not assumed absent.
//
// Errors: [ErrWardUnreadable] from [wardSaveDC] — the strike fails rather than
// skipping the ward.
func (m *strikeMachine) wardCheckStep(
	cast *Participants, pending []*conditions.SanctuaryCondition, index int, next Step,
) (Step, error) {
	if index >= len(pending) {
		return next, nil
	}
	ward := pending[index]
	dc, err := wardSaveDC(m.in.TargetID, ward)
	if err != nil {
		return nil, err
	}
	return requestSave(wardSaveInput(m.in.AttackerID, ward, dc, m.in.Roller),
		func(_ context.Context, out SaveOutcome) (Step, error) {
			if !out.Result.Success {
				m.outcome = StrikeOutcome{
					AttackerID: m.in.AttackerID, TargetID: m.in.TargetID,
					Warded: &WardOutcome{SourceID: ward.SourceID, Ability: abilities.WIS, Save: out.Result},
				}
				return Done{Outcome: m.reported()}, nil
			}
			return m.wardCheckStep(cast, pending, index+1, next)
		}), nil
}

// preflight is everything both a fresh and a resumed strike need before
// anything is published: the profile read off the definition, both combatants
// found in the cast, and the on-hit riders prepared.
func (m *strikeMachine) preflight(ctx context.Context, cast *Participants) error {
	if m.in == nil {
		return ErrNilInput
	}
	if m.in.AttackerID == "" || m.in.TargetID == "" {
		return fmt.Errorf("%w: a strike needs an attacker and a target", ErrNilInput)
	}
	if m.in.Roller == nil {
		return fmt.Errorf("%w: an attack rolls with no roller", ErrNoRoller)
	}
	if err := m.in.Definition.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrBadAction, err)
	}

	m.cast = cast
	m.attack = m.in.Definition.Attack
	// The weapon identity is CLONED at install, both shapes of it: the
	// definition's own ref and the profile's weapon-context ref. m.in is the
	// caller's retained StrikeInput and m.attack is the caller's shared profile
	// pointer, so an uncloned ref would let a caller mutation after Resolve
	// rewrite what the folded events and the outcome already report.
	m.sourceRef = cloneCoreRef(&m.in.Definition.Ref)
	if m.attack.Weapon != nil && m.attack.Weapon.Ref != nil {
		m.sourceRef = cloneCoreRef(m.attack.Weapon.Ref)
	}

	if _, err := combatantFor(cast, m.in.AttackerID); err != nil {
		return err
	}

	target, err := combatantFor(cast, m.in.TargetID)
	if err != nil {
		return err
	}
	m.target = target

	// Asked on a resume too, and deliberately: the reach that was true when
	// the question was posed is the reach the answer is resolved at, and the
	// freeze upstream is what makes those the same. A target who somehow moved
	// out of range during the pause is refused here rather than swung at.
	longRange, err := deliveryRangeState(ctx, m.in.AttackerID, m.in.TargetID, m.attack.Delivery)
	if err != nil {
		return err
	}
	m.longRange = longRange

	m.prepared = make([]preparedCondition, len(m.attack.OnHit))
	for index, application := range m.attack.OnHit {
		if application.Save != nil {
			// The zero shape, and every field of it is the statement: an
			// on-hit rider IS a condition, so it is not damage-only and it
			// declares no damage pools at all.
			//
			// The Half arm it implies is UNREACHABLE from here, and that is
			// worth saying rather than leaving as a claim: Definition.Validate
			// above refuses a halving rider first, because half of a condition
			// is not a smaller condition. What still reaches this call is a
			// gate content admits and this module cannot execute — a recurring
			// one. The shape is passed honestly anyway, so the day a rider may
			// declare damage of its own, this line already answers correctly
			// instead of being the one that was never updated.
			if gateErr := validateGate(application.Save, contestShape{}); gateErr != nil {
				return fmt.Errorf("validate on-hit condition %s: %w", application.Ref.String(), gateErr)
			}
		}
		if application.CounterpartKey != "" {
			bound, bindErr := writeParameter(application.Ref, application.Parameters, application.CounterpartKey, m.in.AttackerID)
			if bindErr != nil {
				return bindErr
			}
			application.Parameters = bound
		}
		prepared, prepareErr := prepareCondition(application, m.in.TargetID, m.in.Definition.Ref.String())
		if prepareErr != nil {
			return prepareErr
		}
		m.prepared[index] = prepared
	}

	return nil
}

// effectiveACStep performs the first event-backed work only after the door has
// accepted payment, then builds the attack event from that folded AC.
//
// It takes a [combat.Member] because asking a target for its AC is a read, and
// the parameter should say so. The target still arrives as a combatant from
// combatantFor and still IS the live sheet; narrowing here is the signature
// declining a power the body never uses, and the compiler agreeing.
func (m *strikeMachine) effectiveACStep(target combat.Member, longRange bool) Gather {
	return Gather{
		name: "effective AC",
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			// The AC the target actually has — armor worn and every effect folded onto
			// the AC chain — rather than the flat number the sheet happens to carry.
			//
			// combat.GetEffectiveAC is bus-free at its signature and dispatches on the
			// sheet: a character folds combat.ACChain, a monster has no such method and
			// falls through to its stat block's AC, which is correct for a stat block.
			//
			// The character's fold rides the bus parked on the sheet, and under Resolve
			// that bus IS this interaction's participant view — Attach was handed it —
			// so the fold runs among the same subscribers everything else in this strike
			// folds among. Running that read inside this first Gather is load-bearing:
			// Start is pure preflight, and an action the door refuses publishes nothing.
			//
			// THE CHAIN EVENT'S COPY IS THE ONE THAT MATTERS. afterAttackChain compares
			// against the FOLDED event and then assigns m.outcome.TargetAC from it, so
			// the event's number both decides the hit and replaces whatever the outcome
			// was built with. Setting only the outcome would report the effective AC
			// and roll against the flat one — a strike that tells the truth and does
			// something else. Pinned by TestTheFoldedACDecidesTheHitNotJustTheReport.
			// A target that cannot report its AC stops the strike rather than
			// being swung at with a guess. combat.GetEffectiveAC used to fall
			// back to the flat sheet number whenever the fold could not run,
			// which meant an unattached or broken defender was attacked at base
			// armour and the log said nothing — the strike would report a
			// TargetAC it had not actually derived (rpg-toolkit#1276).
			effectiveAC, err := combat.GetEffectiveAC(ctx, target)
			if err != nil {
				return nil, fmt.Errorf("effective AC for target %s: %w", m.in.TargetID, err)
			}

			m.outcome = StrikeOutcome{
				AttackerID: m.in.AttackerID,
				TargetID:   m.in.TargetID,
				TargetAC:   effectiveAC,
			}

			frame, err := m.attackRollFrame(ctx)
			if err != nil {
				return nil, err
			}
			event := dnd5eEvents.AttackChainEvent{
				AttackerID:        m.in.AttackerID,
				TargetID:          m.in.TargetID,
				AttackBonus:       m.attack.AttackBonus,
				TargetAC:          effectiveAC,
				CriticalThreshold: criticalThreshold,
				Frame:             frame,
			}
			if longRange {
				// Cloned like the weapon identity: the folded event must survive the
				// caller mutating the retained strike input's definition afterward.
				event.DisadvantageSources = append(event.DisadvantageSources, dnd5eEvents.AttackModifierSource{
					SourceRef: cloneCoreRef(&m.in.Definition.Ref),
					SourceID:  m.in.AttackerID,
					Reason:    "target is beyond normal range",
				})
			}
			// The caller's own, cloned for the same reason and appended after
			// the machine's so a strike that is both far away and a second
			// swing reports them in that order.
			for _, imposed := range m.in.Imposed {
				event.DisadvantageSources = append(event.DisadvantageSources, dnd5eEvents.AttackModifierSource{
					SourceRef: cloneCoreRef(imposed.SourceRef),
					SourceID:  imposed.SourceID,
					Reason:    imposed.Reason,
				})
			}

			if err := applySightAttackModifiers(frame, &event, m.in.AttackerID, m.in.TargetID, m.sourceRef); err != nil {
				return nil, err
			}
			return gatherAttack(event, m.afterAttackChain), nil
		},
	}
}

// reported is the outcome as it leaves this machine: a copy, with the folded
// attack chain's Frame zeroed. The frame is the authoritative execution frame
// — every member's conditions and sight — built for the rules this strike
// asked; nothing above resolution reads it, and handing it out would hand the
// host every member's hidden state (rpg-toolkit#1958 item 11).
func (m *strikeMachine) reported() StrikeOutcome {
	out := m.outcome
	out.Folded.Frame = contributions.Frame{}
	if m.status != nil && m.cast != nil && m.cast.courier != nil {
		out.StatusDamage = append([]StatusDamage(nil), m.cast.courier.dealt...)
	}
	return out
}

// afterAttackChain rolls the die the fold decided the shape of, and decides
// whether the blow lands.
//
// The advantage rules are 5e's and are mirrored from combat.ResolveAttackHit
// rather than invented: advantage and disadvantage cancel exactly, a natural 1
// always misses, a natural 20 always hits. Rolling here rather than calling
// combat is not a preference — every exported attack entry point in that
// package requires an event bus, and there is no bus-free roll to call.
//
// Slice 2 left it that way on purpose. Exporting a bus-free attack roll would
// be a second divestment with its own evidence to produce, and the old attack
// path is the one that would have to give it up; it retires with #966, which
// is when this stops being a mirror and starts being the only copy.
func (m *strikeMachine) afterAttackChain(ctx context.Context, folded dnd5eEvents.AttackChainEvent) (Step, error) {
	m.outcome.TargetAC = folded.TargetAC
	m.outcome.Folded = folded
	if folded.IsCancelled() {
		return Done{Outcome: m.reported()}, nil
	}

	if len(folded.BeforeRollOffers) > 0 {
		return m.poseBeforeRoll(folded)
	}

	if m.in.Roller == nil {
		return nil, fmt.Errorf("%w: an attack rolls with no roller", ErrNoRoller)
	}
	roller := m.in.Roller

	hasAdvantage := len(folded.AdvantageSources) > 0
	hasDisadvantage := len(folded.DisadvantageSources) > 0
	// The frame every rule this strike asks reads, built here — after the
	// fold, before anything is rolled or offered — and reused by the damage
	// fold.
	frame, err := m.executionFrame(ctx)
	if err != nil {
		return nil, err
	}
	rollContributions, err := describeRollContributions(m.cast, m.in.AttackerID, dnd5eEvents.RollKindAttack)
	if err != nil {
		return nil, fmt.Errorf("describe attack contributions: %w", err)
	}
	if err := rolls.ValidateContributions(rollContributions); err != nil {
		return nil, fmt.Errorf("validate attack contributions: %w", err)
	}
	// ONE D20 ROLLER for the rulebook. The fold's own source records go
	// through as the rules that granted and imposed, so the keep record can
	// name Reckless Attack or Pack Tactics instead of a boolean losing it —
	// and the d20 is the ATTACKER's die, not the weapon definition's
	// (rpg-project#462 R7).
	d20Source := dnd5eEvents.RollSource{
		Ref: cloneCoreRef(&m.in.Definition.Ref), Name: m.in.Definition.Name, SourceID: m.in.AttackerID,
	}
	d20, err := rolls.RollD20(ctx, &rolls.RollD20Input{
		Roller:  roller,
		Source:  d20Source,
		Granted: attackRollSources(folded.AdvantageSources),
		Imposed: attackRollSources(folded.DisadvantageSources),
	})
	if err != nil {
		return nil, fmt.Errorf("roll attack: %w", err)
	}
	roll := d20.Face
	resolved, err := rolls.ResolveContributions(ctx, &rolls.ResolveContributionsInput{
		Roller: roller, Contributions: rollContributions,
	})
	if err != nil {
		return nil, fmt.Errorf("resolve attack contributions: %w", err)
	}
	bonus := folded.AttackBonus
	components := make([]dnd5eEvents.RollComponent, 0, 2+len(resolved.Components))
	components = append(components,
		dnd5eEvents.RollComponent{Source: d20Source, Dice: d20.Trace},
		dnd5eEvents.RollComponent{
			Source:   dnd5eEvents.RollSource{Ref: cloneCoreRef(&m.in.Definition.Ref), Name: m.in.Definition.Name},
			Modifier: &bonus,
		},
	)
	components = append(components, resolved.Components...)
	calculation := dnd5eEvents.NewRollCalculation(components)
	if err := dnd5eEvents.ValidateRollCalculation(calculation); err != nil {
		return nil, fmt.Errorf("attack calculation: %w", err)
	}

	m.outcome.Roll = roll
	m.outcome.Total = calculation.Total
	m.outcome.Calculation = dnd5eEvents.CloneRollCalculation(calculation)

	// A natural 20 is the only automatic hit and a natural 1 the only
	// automatic miss; everything between is arithmetic. The crit range is
	// not a hit range: an effect that widens CriticalThreshold to 19–20
	// widens which HITS crit, never which rolls hit — a 19 that cannot
	// reach the AC is still a miss.
	m.settleHit(roll, folded)

	// THE OFFER BOUNDARY, and it is here rather than after the post-roll chain
	// on purpose (rpg-project#398 R2). Shield subscribes to
	// PostAttackRollChain and reads WouldHit; a window opened after that chain
	// would let Shield react to a total an offered die had not yet joined, and
	// WouldHit would be answered twice with two different answers.
	//
	// A roll nobody offers anything on folds an empty chain and continues
	// exactly as it did before this existed.
	offerEvent := &dnd5eEvents.PostRollOfferEvent{
		AttackerID:  m.outcome.AttackerID,
		TargetID:    m.outcome.TargetID,
		Roll:        roll,
		AttackBonus: folded.AttackBonus,
		Total:       m.outcome.Total,
		Frame:       frame,
	}
	return gatherPostRollOffers(offerEvent, func(_ context.Context, offers []dnd5eEvents.Offer) (Step, error) {
		if len(offers) == 0 {
			return m.afterOffers(folded, roll, hasAdvantage, hasDisadvantage), nil
		}
		return m.pose(folded, roll, offers)
	}), nil
}

// settleHit decides whether the blow lands, from a d20 and the fold it was
// rolled under.
//
// Extracted because a RESUMED strike has to answer the same question against a
// total the offered die joined, and answering it twice in two places is how
// the natural 1 and the natural 20 would eventually disagree with themselves.
// The crit range is not a hit range: an effect that widens CriticalThreshold
// to 19-20 widens which HITS crit, never which rolls hit.
func (m *strikeMachine) settleHit(roll int, folded dnd5eEvents.AttackChainEvent) {
	switch roll {
	case 20:
		m.outcome.Hit = true
	case 1:
		m.outcome.Hit = false
	default:
		m.outcome.Hit = m.outcome.Total >= folded.TargetAC
	}
	m.outcome.Critical = m.outcome.Hit && roll >= folded.CriticalThreshold
}

// afterOffers is the rest of the strike once the offer question is settled —
// nobody offered anything, or somebody answered. It publishes the post-roll
// chain ONCE, whichever of those two happened.
func (m *strikeMachine) afterOffers(
	folded dnd5eEvents.AttackChainEvent, roll int, hasAdvantage, hasDisadvantage bool,
) Step {
	// PostAttackRollChain is the reaction boundary for both hits and misses.
	// Shield and rage-attempt subscribers need the actual d20 result before
	// phase two can decide damage, so publish it before the miss short-circuit.
	postRoll := &dnd5eEvents.PostAttackRollEvent{
		AttackerID:          m.outcome.AttackerID,
		TargetID:            m.outcome.TargetID,
		OriginalAC:          folded.TargetAC,
		AttackRoll:          roll,
		AttackBonus:         folded.AttackBonus,
		TotalAttack:         m.outcome.Total,
		WouldHit:            m.outcome.Hit,
		IsNaturalTwenty:     roll == 20,
		IsNaturalOne:        roll == 1,
		HasAdvantage:        hasAdvantage,
		HasDisadvantage:     hasDisadvantage,
		AdvantageSources:    attackModifierRefs(folded.AdvantageSources),
		DisadvantageSources: attackModifierRefs(folded.DisadvantageSources),
	}

	return publishPostAttackRoll(postRoll, func(nextCtx context.Context) (Step, error) {
		if !m.outcome.Hit {
			// A miss ends the strike here: no damage, and no save. The rider the
			// action declares is gated on the blow landing, so a bite that misses
			// rolls no save (rpg-toolkit#962's residual).
			return Done{Outcome: m.reported()}, nil
		}

		return m.rollDamage(nextCtx, m.in.Roller)
	})
}

// attackRollSources maps the fold's own source records onto the calculation's
// sourced-fact type — SourceRef->Ref, Reason->Name, SourceID->SourceID — so
// the keep record on the d20 names the same rules the fold recorded, and
// cannot drift from them.
func attackRollSources(sources []dnd5eEvents.AttackModifierSource) []dnd5eEvents.RollSource {
	if len(sources) == 0 {
		return nil
	}

	mapped := make([]dnd5eEvents.RollSource, len(sources))
	for i, source := range sources {
		mapped[i] = source.RollSource()
	}
	return mapped
}

// attackModifierRefs projects the richer attack-chain source records onto the
// post-roll snapshot's established reference-only narration contract. The
// strike fold owns source reasons/IDs; the older post-roll event intentionally
// exposes only refs, so no source metadata is duplicated across that boundary.
func attackModifierRefs(sources []dnd5eEvents.AttackModifierSource) []*core.Ref {
	refs := make([]*core.Ref, 0, len(sources))
	for _, source := range sources {
		refs = append(refs, source.SourceRef)
	}
	return refs
}

// rollDamage rolls the action's damage dice and yields the fold that lets
// effects modify it (ADR-0026's Resolve).
func (m *strikeMachine) rollDamage(ctx context.Context, roller dice.Roller) (Step, error) {
	if len(m.attack.Damage) == 0 {
		return m.nextCondition(0)
	}
	// The same frame the offers read — or, on a resumed strike, one built from
	// current truth and the frozen fold — settled before any damage die is
	// thrown. Its advantage is the fold's effective answer, so the event's flag
	// and the frame cannot disagree.
	frame, err := m.executionFrame(ctx)
	if err != nil {
		return nil, err
	}
	event, _, err := m.rollBlow(ctx, roller, frame)
	if err != nil {
		return nil, err
	}
	return foldDamage(targetStepInput{
		Dealt:      event,
		Cast:       m.cast,
		IsCritical: m.outcome.Critical,
		Apply:      m.applyDamage,
		Cause:      m.damageCause(),
		Roller:     m.in.Roller,
		Received:   m.receivedBlow,
		FollowUp: func(followUp FollowUpOutcome) {
			m.outcome.FollowUps = append(m.outcome.FollowUps, followUp)
		},
		Then: func(context.Context) (Step, error) { return m.nextCondition(0) },
	}), nil
}

// receivedBlow records what the target received on the outcome.
func (m *strikeMachine) receivedBlow(received receivedDamage) {
	m.outcome.DamageInstances = received.Instances
	m.outcome.DamageComponents = received.Trace
	m.outcome.Damage = received.Applied.TotalDamage
}

// rollBlow rolls the action's damage under frame: one component per
// declared pool, in order, and the ability modifier as a component of its
// own with the primary's type when it participates. It returns the dealt
// event (not published) and the index of the weapon's own component, or -1
// when the attack has none.
//
// Errors: a pool that is not pure NdM ([ErrBadAttack]); the roller's; a
// frame that leaves the base damage facts unknown.
func (m *strikeMachine) rollBlow(
	ctx context.Context, roller dice.Roller, frame contributions.Frame,
) (*dnd5eEvents.DamageChainEvent, int, error) {
	components := make([]dnd5eEvents.DamageComponent, 0, len(m.attack.Damage)+1)
	var primary *damage.Damage
	primaryIndex := -1
	for i := range m.attack.Damage {
		declared := &m.attack.Damage[i]
		component, err := m.rollDamageComponent(ctx, roller, *declared)
		if err != nil {
			return nil, -1, err
		}
		components = append(components, component)

		if declared.HasProperty(primaryDamageProperty) {
			primary = declared
			primaryIndex = len(components) - 1
		}
	}

	// The two-weapon bonus attack omits a positive ability modifier from
	// base damage. A negative modifier remains part of the base rule; the
	// Two-Weapon Fighting style may restore a positive one during the fold.
	// Which ability, its modifier and whether this is the off-hand swing are
	// the frame's action facts — the ones the damage rules read — so base
	// damage and the fold cannot disagree about the swing.
	//
	// The ability component's identity is the canonical ability ref and the
	// display authority's name; the modifier pointer is PRESENT even when the
	// compiled modifier is zero — a present zero is a real zero, and nil is
	// reserved for "the modifier did not participate". The ref is cloned:
	// refs.Abilities hands back shared singletons, and the outcome's mutable
	// component graph must never alias one.
	ability, modifier, offHand, err := baseDamageFacts(frame.Action)
	if err != nil {
		return nil, -1, err
	}
	if primary != nil && damage.IncludesAbilityModifier(damage.AbilityModifierInput{Modifier: modifier, OffHand: offHand}) {
		components = append(components, dnd5eEvents.DamageComponent{
			Source: dnd5eEvents.DamageSourceAbility,
			Roll: dnd5eEvents.RollComponent{
				Source: dnd5eEvents.RollSource{
					Ref:  cloneCoreRef(attackAbilityRef(ability)),
					Name: ability.Display(),
				},
				Modifier: &modifier,
			},
			DamageType: primary.Type,
			IsCritical: false,
		})
	}

	var weaponDamageDice string
	var weaponDamageType damage.Type
	if primary != nil {
		weaponDamageDice = primary.Dice
		weaponDamageType = primary.Type
	}

	return dnd5eEvents.NewDamageChainEvent(dnd5eEvents.DamageChainInput{
		AttackerID:       m.in.AttackerID,
		TargetID:         m.in.TargetID,
		Components:       components,
		IsCritical:       m.outcome.Critical,
		WeaponDamageDice: weaponDamageDice,
		WeaponDamageType: weaponDamageType,
		// Which ability swung, whether it was melee, the off-hand and
		// two-handed facts: all ride the frame's Action, the one place a
		// damage rule reads them (rpg-toolkit#1958).
		Frame: frame,
	}), primaryIndex, nil
}

// primaryDamageProperty marks the attack's own (weapon) damage pool: the one
// the ability modifier joins.
const primaryDamageProperty = damage.AddsAttackAbilityModifier

// baseDamageFacts reads the swing's ability, its modifier and whether it is
// the off-hand attack off the frame. Errors: any of the three unknown,
// wrapping [contributions.ErrRuleCannotAnswer] — the profile always sets
// them, so an unknown here is a frame built wrong, and base damage is never
// guessed (R13).
func baseDamageFacts(action contributions.ActionFacts) (abilities.Ability, int, bool, error) {
	ability, abilityKnown := action.Ability.Get()
	modifier, modifierKnown := action.AbilityModifier.Get()
	offHand, offHandKnown := action.OffHandAttack.Get()
	if !abilityKnown || !modifierKnown || !offHandKnown {
		return "", 0, false, fmt.Errorf("base damage: %w: the frame leaves the ability, its modifier or the off hand unknown",
			contributions.ErrRuleCannotAnswer)
	}
	return ability, modifier, offHand, nil
}

func (m *strikeMachine) rollDamageComponent(
	ctx context.Context, roller dice.Roller, declared damage.Damage,
) (dnd5eEvents.DamageComponent, error) {
	pool, err := dice.ParseNotation(declared.Dice)
	if err != nil {
		return dnd5eEvents.DamageComponent{}, fmt.Errorf(
			"%w: damage dice %q: %w", ErrBadAttack, declared.Dice, err)
	}

	result := pool.RollContext(ctx, roller)
	if result.Error() != nil {
		return dnd5eEvents.DamageComponent{}, fmt.Errorf("roll damage: %w", result.Error())
	}

	// Per-die, not summed: downstream rerolls address dice by index. Intrinsic
	// arithmetic stays in Roll.Modifier and is therefore never part of a critical
	// hit's second roll.
	rolls := flattenDice(result.Rolls())
	isCritical := m.outcome.Critical && !declared.HasProperty(damage.DoesNotCrit)
	if isCritical {
		again := pool.RollContext(ctx, roller)
		if again.Error() != nil {
			return dnd5eEvents.DamageComponent{}, fmt.Errorf("roll critical damage: %w", again.Error())
		}
		rolls = append(rolls, flattenDice(again.Rolls())...)
	}

	dieSize, err := parseDieSize(declared.Dice)
	if err != nil {
		return dnd5eEvents.DamageComponent{}, fmt.Errorf(
			"%w: damage dice %q: %w", ErrBadAttack, declared.Dice, err)
	}

	// The trace records the pool AS ROLLED — for a critical, the doubled pool —
	// under the notation that describes the faces it carries, in the dice
	// package's normalized physical form (one die is "d6", not "1d6"). This is
	// exactly the notation root and encounter validation replay the trace
	// against: SimplePool(len(faces), die size).
	subtotal := 0
	for _, face := range rolls {
		subtotal += face
	}
	notation := dice.SimplePool(len(rolls), dieSize, 0).Notation()

	source := dnd5eEvents.DamageSourceWeapon
	if m.attack.Category == combatActions.AttackCategorySpell {
		source = dnd5eEvents.DamageSourceSpell
	}

	// Provider identity: the compiled definition is the provenance PAIR —
	// Definition.Ref with its own Definition.Name — exactly as compiled, even
	// when the profile's weapon context names a different (valid) ref. The
	// weapon ref keeps its separate job: the frame's Action.Weapon fact is
	// what the weapon predicates read. The ref is cloned because the
	// definition (and the refs package) owns the original.
	component := dnd5eEvents.DamageComponent{
		Source: source,
		Roll: dnd5eEvents.RollComponent{
			Source: dnd5eEvents.RollSource{
				Ref:  cloneCoreRef(&m.in.Definition.Ref),
				Name: m.in.Definition.Name,
				// The damage dice are the WIELDER's, the same way the d20 is
				// the attacker's: the ref and name say which weapon or spell
				// threw them, the id says who (rpg-project#462 R7).
				SourceID: m.in.AttackerID,
			},
			Dice: &dnd5eEvents.DiceTrace{
				Notation:      notation,
				DieSize:       dieSize,
				OriginalRolls: append([]int(nil), rolls...),
				FinalRolls:    append([]int(nil), rolls...),
				Subtotal:      subtotal,
			},
		},
		DamageType: declared.Type,
		Properties: append([]damage.Property(nil), declared.Properties...),
		IsCritical: isCritical,
	}
	if declared.FlatBonus != 0 {
		bonus := declared.FlatBonus
		component.Roll.Modifier = &bonus
	}
	return component, nil
}

func attackAbilityRef(ability abilities.Ability) *core.Ref {
	switch ability {
	case abilities.STR:
		return refs.Abilities.Strength()
	case abilities.DEX:
		return refs.Abilities.Dexterity()
	case abilities.CON:
		return refs.Abilities.Constitution()
	case abilities.INT:
		return refs.Abilities.Intelligence()
	case abilities.WIS:
		return refs.Abilities.Wisdom()
	case abilities.CHA:
		return refs.Abilities.Charisma()
	default:
		return nil
	}
}

// damageCause says what dealt the damage and who swung it.
//
// TRIGGER IS DELIBERATELY EMPTY. The vocabulary is a SAVE trigger — spell,
// trap, feature, environment — and a weapon swing is none of them: this fact
// is not a save, it is what a save may be appended TO. Whoever appends a
// follow-up states its own trigger, which is what the concentrating condition
// does when it names SaveTriggerConcentration and its own spell. Naming one
// here would be a rule written in the wrong place, and a wrong one.
func (m *strikeMachine) damageCause() dnd5eEvents.SaveCause {
	cause := dnd5eEvents.SaveCause{
		EffectRef:    cloneCoreRef(m.sourceRef),
		InstigatorID: m.in.AttackerID,
	}
	if m.cast != nil {
		if _, ok := m.cast.Character(m.in.AttackerID); ok {
			cause.InstigatorType = "character"
		} else if _, ok := m.cast.Monster(m.in.AttackerID); ok {
			cause.InstigatorType = "monster"
		}
	}

	return cause
}

func (m *strikeMachine) nextCondition(index int) (Step, error) {
	if index >= len(m.prepared) {
		if m.status != nil {
			// The statuses path publishes no post-hit chain: wrath of the
			// storm is a status, heard on hit. What the hit gives is given
			// last ([strikeMachine.statusOnHit]).
			return Gather{name: "on hit, given", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
				return m.statusOnHit(ctx)
			}}, nil
		}
		if !m.outcome.Hit {
			return Done{Outcome: m.reported()}, nil
		}
		return collectPostHitOffers(m.outcome.AttackerID, m.outcome.TargetID, func(_ context.Context, offers []dnd5eEvents.PostHitOffer) (Step, error) {
			if len(offers) == 0 {
				return Done{Outcome: m.reported()}, nil
			}
			return m.posePostHit(offers[0])
		}), nil
	}
	prepared := m.prepared[index]
	application := prepared.declaration
	if application.Save == nil {
		return publishPreparedCondition(
			prepared, m.cast, m.in.TargetID, dnd5eEvents.ConditionSourceDamage,
			func(replaced []ImposedEffect) (Step, error) {
				imposed := replaced
				imposed = append(imposed, prepared.atStake(m.in.TargetID))
				m.outcome.Conditions = append(m.outcome.Conditions, ConditionOutcome{
					Ref: application.Ref, Applied: true, Imposed: imposed,
				})
				return m.nextCondition(index + 1)
			},
		), nil
	}

	return requestContest(&ContestInput{
		Gate:        application.Save,
		SaverID:     m.in.TargetID,
		Application: application,
		DamageTaken: m.outcome.Damage,
		Roller:      m.in.Roller,
		prepared:    &prepared,
	}, func(_ context.Context, contest ContestOutcome) (Step, error) {
		m.outcome.Conditions = append(m.outcome.Conditions, ConditionOutcome{
			Ref: application.Ref, Contest: &contest, Applied: !contest.Succeeded, Imposed: contest.Imposed,
		})
		return m.nextCondition(index + 1)
	}), nil
}

// combatantFor finds a participant's sheet as something that can be hit.
func combatantFor(cast *Participants, id string) (combat.Combatant, error) {
	if character, ok := cast.Character(id); ok {
		return character, nil
	}
	if monster, ok := cast.Monster(id); ok {
		return monster, nil
	}

	return nil, fmt.Errorf("%w: %q", ErrNoCombatant, id)
}

// gatherAttack builds the step that folds the attack chain.
//
// A genuine fold, and the phase where prone's range predicate fires: it reads
// both combatants' positions out of the room this interaction installed, and
// answers advantage from within five feet, disadvantage from beyond.
func gatherAttack(
	event dnd5eEvents.AttackChainEvent,
	next func(context.Context, dnd5eEvents.AttackChainEvent) (Step, error),
) Gather {
	return Gather{
		name: "attack chain",
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			chain := events.NewStagedChain[dnd5eEvents.AttackChainEvent](combat.ModifierStages)

			modified, err := dnd5eEvents.AttackChain.On(bus).PublishWithChain(ctx, event, chain)
			if err != nil {
				return nil, fmt.Errorf("publish attack chain: %w", err)
			}

			folded, err := modified.Execute(ctx, event)
			if err != nil {
				return nil, fmt.Errorf("execute attack chain: %w", err)
			}

			return next(ctx, folded)
		},
	}
}

// publishPostAttackRoll runs the post-roll reaction chain on the interaction's
// bus. It deliberately executes for misses as well as hits: subscribers such
// as Rage record an attack attempt, while Shield simply ignores misses.
func publishPostAttackRoll(
	event *dnd5eEvents.PostAttackRollEvent,
	next func(context.Context) (Step, error),
) Gather {
	return Gather{
		name: "post attack roll",
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			chain := events.NewStagedChain[*dnd5eEvents.PostAttackRollEvent](combat.ModifierStages)
			modified, err := dnd5eEvents.PostAttackRollChain.On(bus).PublishWithChain(ctx, event, chain)
			if err != nil {
				return nil, fmt.Errorf("publish post attack roll: %w", err)
			}
			if _, err := modified.Execute(ctx, event); err != nil {
				return nil, fmt.Errorf("execute post attack roll: %w", err)
			}
			return next(ctx)
		},
	}
}

// pureNdMNotation matches the pure NdM shape damage.Validate guarantees for a
// declared pool's dice — in either letter case, the same `[dD]` the dice
// package's own notation grammar accepts ("1D6" and "1d6" are one notation).
var pureNdMNotation = regexp.MustCompile(`^(\d*)[dD](\d+)$`)

// parseDieSize extracts the die size from a pure NdM damage-pool notation
// (e.g., "2d6" -> 6). The dice trace records it so a sourced reroll can name
// the die it replaced. damage.Validate already refused anything but pure NdM
// (either case); the error path exists for the impossible case and names the
// notation.
func parseDieSize(notation string) (int, error) {
	matches := pureNdMNotation.FindStringSubmatch(notation)
	if matches == nil {
		return 0, fmt.Errorf("dice notation %q is not pure NdM", notation)
	}
	dieSize, err := strconv.Atoi(matches[2])
	if err != nil {
		return 0, fmt.Errorf("dice notation %q has an unparsable die size: %w", notation, err)
	}
	return dieSize, nil
}

// cloneCoreRef returns an independently owned copy of ref, nil-safe. The refs
// package hands back shared singletons and callers hand in their own mutable
// structs; a component the strike publishes must never alias either.
func cloneCoreRef(ref *core.Ref) *core.Ref {
	if ref == nil {
		return nil
	}
	clone := *ref
	return &clone
}

// flattenDice collapses a pool's grouped rolls into one per-die list, in roll
// order. Per-die rather than summed because the dice trace's original and
// final faces are a per-die contract — downstream rerolls address dice by index.
func flattenDice(groups [][]int) []int {
	var dice []int
	for _, group := range groups {
		dice = append(dice, group...)
	}

	return dice
}

// requestContest builds the Request step for a contested rider, typed so the
// requester resumes with a ContestOutcome.
func requestContest(in *ContestInput, next func(context.Context, ContestOutcome) (Step, error)) Request {
	return Request{
		name:    "contest",
		machine: NewContest(in),
		next: func(ctx context.Context, out Outcome) (Step, error) {
			contest, ok := out.(ContestOutcome)
			if !ok {
				return nil, fmt.Errorf("%w: contest produced %T", ErrBadStep, out)
			}

			return next(ctx, contest)
		},
	}
}

func collectPostHitOffers(attackerID, targetID string, next func(context.Context, []dnd5eEvents.PostHitOffer) (Step, error)) Gather {
	return Gather{name: "post hit reactions", run: func(ctx context.Context, bus events.EventBus) (Step, error) {
		event := &dnd5eEvents.PostHitEvent{AttackerID: attackerID, TargetID: targetID}
		chain := events.NewStagedChain[*dnd5eEvents.PostHitEvent](combat.ModifierStages)
		modified, err := dnd5eEvents.PostHitChain.On(bus).PublishWithChain(ctx, event, chain)
		if err != nil {
			return nil, err
		}
		if _, err := modified.Execute(ctx, event); err != nil {
			return nil, err
		}
		return next(ctx, event.Offers)
	}}
}
