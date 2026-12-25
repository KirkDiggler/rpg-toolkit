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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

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
	return m.statusStart(ctx, cast)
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

// reported is the outcome as it leaves this machine: a copy, with the folded
// attack chain's Frame zeroed. The frame is the authoritative execution frame
// — every member's conditions and sight — built for the rules this strike
// asked; nothing above resolution reads it, and handing it out would hand the
// host every member's hidden state (rpg-toolkit#1958 item 11).
func (m *strikeMachine) reported() StrikeOutcome {
	out := m.outcome
	out.Folded.Frame = contributions.Frame{}
	if m.cast != nil && m.cast.courier != nil {
		out.StatusDamage = append([]StatusDamage(nil), m.cast.courier.dealt...)
	}
	return out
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
		// No post-hit chain is published: wrath of the storm is a status,
		// heard on hit. What the hit gives is given last
		// ([strikeMachine.statusOnHit]).
		return Gather{name: "on hit, given", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			return m.statusOnHit(ctx)
		}}, nil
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
