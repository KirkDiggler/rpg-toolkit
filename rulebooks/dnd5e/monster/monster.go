package monster

import (
	"context"
	"errors"
	"maps"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/kits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Monster represents a hostile creature for combat encounters.
// This is the runtime representation with event bus wiring.
type Monster struct {
	creatureType string
	// Identity
	id   string
	name string
	ref  *core.Ref // Type reference (e.g., refs.Monsters.Skeleton())

	// Stats
	hp            int
	maxHP         int
	ac            int
	abilityScores shared.AbilityScores
	speed         SpeedData
	senses        SensesData

	// Actions are inert shared definitions interpreted by resolution.
	actions []combatActions.Definition

	// statuses are the held statuses as saved, carried unchanged from load
	// to save. See [Data.Statuses].
	statuses []status.Data

	// statusGame is the game the host gave the live sheet to read its
	// statuses in ([Monster.ReadStatusesIn]); runtime only, never saved.
	statusGame *status.Game

	// Proficiencies
	proficiencyBonus int            // Base proficiency bonus (CR-based)
	proficiencies    map[string]int // skill -> bonus

	// experience is what this monster is worth on its fall. See
	// [Data.Experience]; zero means worth nothing, and nothing defaults it.
	experience int

	// wallet is the coin this monster carries, in copper. See [Data.Wallet].
	wallet currency.Money

	// AI behavior
	targeting TargetingStrategy

	// economy is what is left of this monster's turn. See [Data.Economy]; nil
	// is a full turn. Every write to it goes through the ledger methods in
	// ledger.go, the reaction's doors below, or the keeper's turn start.
	economy *combat.ActionEconomy

	// kit is what this creature can use and the pools it keeps for itself; nil
	// is a creature with none. See [Data.Kit]. It is a copy: it shares nothing
	// with a Data.
	kit *kits.Kit
	// left is what is left in each of the kit's pools. See [Data.Left].
	//
	// NOTHING REFILLS A COUNT. A turn start gives back the turn and leaves
	// these alone, and no rest names a creature, so none is wired here: a
	// creature's count is spent for the fight and the sheet's life. A reader
	// looking for the rest that refills it will not find one (the story:
	// rpg-project#1131). The pool's restore_on is carried for the day a rest
	// can name a creature.
	left map[string]int

	// Event bus wiring
	bus             events.EventBus
	subscriptionIDs []string
	keeper          *SheetKeeper

	// Dirty tracking for persistence
	dirty bool
}

// Config provides initialization values for creating a monster
type Config struct {
	CreatureType     string
	ID               string
	Name             string
	Ref              *core.Ref // Type reference (e.g., refs.Monsters.Skeleton())
	HP               int
	AC               int
	AbilityScores    shared.AbilityScores
	ProficiencyBonus int // CR-based proficiency bonus (default 2 if not set)
	Experience       int // Authored experience worth; 0 means worth nothing

	// Proficiencies are the skills the block is trained in, each with the
	// bonus it adds. Absent means none.
	Proficiencies []ProficiencyData

	// Senses are the block's passive Perception. Absent means a passive
	// Perception of 0 — a hand-built constructor states it; [FromTemplate]
	// derives it. The senses the block lists are statuses it holds
	// ([SensesData]).
	Senses SensesData
}

// New creates a new monster with the specified configuration
func New(config Config) *Monster {
	profBonus := proficiencyBonusOf(config.ProficiencyBonus)
	return &Monster{
		creatureType:     config.CreatureType,
		id:               config.ID,
		name:             config.Name,
		ref:              config.Ref,
		hp:               config.HP,
		maxHP:            config.HP,
		ac:               config.AC,
		abilityScores:    config.AbilityScores,
		proficiencyBonus: profBonus,
		experience:       config.Experience,
		senses:           config.Senses,
		proficiencies:    proficienciesOf(config.Proficiencies),
	}
}

// proficienciesOf indexes authored proficiencies by skill, the shape the sheet
// holds them in. Both constructors use it so a Config and a Data agree.
func proficienciesOf(authored []ProficiencyData) map[string]int {
	out := make(map[string]int, len(authored))
	for _, prof := range authored {
		out[prof.Skill] = prof.Bonus
	}
	return out
}

// proficiencyBonusOf is the "absent means 2" rule both constructors apply —
// [New] from a [Config] and loadMonster from a [Data]. One statement of it
// rather than two, so a blob and the sheet loaded from it cannot disagree
// about what an unstated proficiency bonus means.
func proficiencyBonusOf(authored int) int {
	if authored == 0 {
		return 2
	}

	return authored
}

// GetID implements core.Entity
func (m *Monster) GetID() string {
	return m.id
}

// GetType implements core.Entity
func (m *Monster) GetType() core.EntityType {
	return dnd5e.EntityTypeMonster
}

// Name returns the monster's name
func (m *Monster) Name() string {
	return m.name
}

// Ref returns the monster's type reference (e.g., refs.Monsters.Skeleton())
func (m *Monster) Ref() *core.Ref {
	return m.ref
}

// Initiative is everything the monster adds to initiative, with each source:
// the rules every creature has (Dexterity), read from its stat block's
// ability scores, then each held status's flat bonus, read over the game
// [Monster.ReadStatusesIn] gave it, by the status's ref and title
// ([status.InitiativeOf]).
//
// Errors: whatever [status.InitiativeOf] refuses; a held status the reading
// game does not have ([status.ErrNotInGame]).
func (m *Monster) Initiative() (*status.InitiativeOutput, error) {
	limits, err := m.statusLimits()
	if err != nil {
		return nil, err
	}
	return status.InitiativeOf(&status.InitiativeInput{MemberID: m.id, Scores: m.abilityScores, Limits: limits})
}

// CannotMove says whether the monster may not move by its own will, and the
// names of the held statuses that take moving away. Worked out from its
// statuses each time it is asked (over the game [Monster.ReadStatusesIn]
// gave it); nothing about it is stored.
//
// Errors: a held status the reading game does not have
// ([status.ErrNotInGame]).
func (m *Monster) CannotMove() (*status.CannotMoveOutput, error) {
	limits, err := m.statusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotMoveOf(limits), nil
}

// CannotAct says whether the monster may not act (no action, bonus action or
// reaction of its own), and names the held statuses that take acting away
// (read over the game [Monster.ReadStatusesIn] gave it).
//
// Errors: a held status the reading game does not have, wrapping
// [status.ErrNotInGame]: "cannot read" rather than "cannot act", which
// [Monster.SlotsLeft] takes as cannot.
func (m *Monster) CannotAct() (*status.CannotActOutput, error) {
	limits, err := m.statusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotActOf(limits), nil
}

// CannotNotice says whether the monster perceives nothing of what happens
// around it, and names the held statuses that take noticing away
// ([Monster.ReadStatusesIn]).
//
// Errors: a held status the reading game does not have
// ([status.ErrNotInGame]).
func (m *Monster) CannotNotice() (*status.CannotNoticeOutput, error) {
	limits, err := m.statusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotNoticeOf(limits), nil
}

// canNotice fails closed for the two sense reads, without changing the sheet.
func (m *Monster) canNotice() bool {
	cannot, err := m.CannotNotice()
	return err == nil && !cannot.CannotNotice
}

// CannotSpeak says whether the monster may not say a line or answer one, and
// names the held statuses that take speaking away ([Monster.ReadStatusesIn]).
//
// Errors: a held status the reading game does not have
// ([status.ErrNotInGame]).
func (m *Monster) CannotSpeak() (*status.CannotSpeakOutput, error) {
	limits, err := m.statusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotSpeakOf(limits), nil
}

// HP returns current hit points
func (m *Monster) HP() int {
	return m.hp
}

// MaxHP returns the effective hit point maximum: the stored base plus what
// every held status raises it by. See [Monster.GetMaxHitPoints].
func (m *Monster) MaxHP() int {
	return m.GetMaxHitPoints()
}

// GetHitPoints returns current HP.
// Implements combat.Combatant interface.
func (m *Monster) GetHitPoints() int {
	return m.hp
}

// GetMaxHitPoints returns the effective hit point maximum: the stored base
// (what the stat block set and ToData persists) plus what every held
// status raises it by, summed at each read with no cache.
// Implements combat.Combatant interface.
//
// A held status the reading game does not have falls back to the base; the
// readers that can return an error (healing) do.
func (m *Monster) GetMaxHitPoints() int {
	maximum, err := m.effectiveMaxHP()
	if err != nil {
		return m.maxHP
	}
	return maximum
}

// effectiveMaxHP is the stored base plus every held status's raise
// ([Monster.ReadStatusesIn]); a status the reading game does not have is an
// error, and
// [Monster.GetMaxHitPoints] falls back to the base. Every READ of the
// maximum goes through here; every WRITE touches only the base.
func (m *Monster) effectiveMaxHP() (int, error) {
	maximum := m.maxHP
	limits, err := m.statusLimits()
	if err != nil {
		return 0, err
	}
	for _, raise := range limits.MaxHitPoints {
		maximum += raise.Amount
	}
	return maximum, nil
}

// ApplyDamage reduces the monster's HP by the damage amount(s).
// HP cannot go below 0. Returns the result of the damage application.
//
// This method directly mutates the monster's HP. The caller is responsible
// for persisting the updated monster state.
//
// Implements combat.Combatant interface.
//
//nolint:revive // ctx is unused but kept for interface consistency and future use
func (m *Monster) ApplyDamage(_ context.Context, input *combat.ApplyDamageInput) *combat.ApplyDamageResult {
	if input == nil {
		return &combat.ApplyDamageResult{
			CurrentHP:  m.hp,
			PreviousHP: m.hp,
		}
	}

	previousHP := m.hp
	totalDamage := 0

	// Sum all damage instances
	for _, instance := range input.Instances {
		totalDamage += instance.Amount
	}

	// Apply damage (minimum HP is 0)
	m.hp -= totalDamage
	if m.hp < 0 {
		m.hp = 0
	}

	m.dirty = true // Mark dirty when HP changes

	return &combat.ApplyDamageResult{
		TotalDamage:   totalDamage,
		CurrentHP:     m.hp,
		DroppedToZero: m.hp == 0 && previousHP > 0,
		PreviousHP:    previousHP,
	}
}

// AC returns the stat block's authored armour class: the base the monster's
// fold starts from. A fight asks the fold, [Monster.EffectiveAC].
func (m *Monster) AC() int {
	return m.ac
}

var _ combat.SightHolder = (*Monster)(nil)

// SightFeet answers the named sight question ([combat.SightHolder]). It returns
// zero when the monster cannot notice or its held statuses cannot be read,
// and otherwise [combat.DefaultSightFeet], the same range a character
// answers. A sense the block lists is a status it holds, never a range:
// darkvision sees through darkness ([status.ReadVeils]) rather than
// narrowing sight, and blindsight that is blind beyond its radius
// (status.BlindsightOnlyID) takes seeing away, so a host that reads the
// creature's statuses asks [status.SheetRead.SightFeet] with this number and
// is answered the blindsight's feet.
func (m *Monster) SightFeet() int {
	if !m.canNotice() {
		return 0
	}
	return combat.DefaultSightFeet
}

// ClassLevels answers the frame's class-levels fact for a monster: known, and
// empty. A stat block holds no class levels, which is an answer rather than
// an unknown — a class-scaled rule held by a monster refuses rather than
// reading level one. Resolution fills [contributions.Frame.ActorClassLevels]
// with it for a monster actor.
func (m *Monster) ClassLevels() contributions.ClassLevels {
	return contributions.KnownClassLevels()
}

// EffectiveAC folds temporary protection over the authored stat-block AC.
// As with characters, an attached sheet is required: folding a chain on no
// bus is refused rather than answered.
func (m *Monster) EffectiveAC(ctx context.Context) (*combat.ACBreakdown, error) {
	if m.bus == nil {
		return nil, rpgerr.New(rpgerr.CodePrerequisiteNotMet, "effective AC needs an attached monster")
	}
	event := &combat.ACChainEvent{CharacterID: m.id, Breakdown: m.SheetAC()}
	staged := events.NewStagedChain[*combat.ACChainEvent](combat.ModifierStages)
	modified, err := combat.ACChain.On(m.bus).PublishWithChain(ctx, event, staged)
	if err != nil {
		return nil, rpgerr.Wrap(err, "publish monster AC chain")
	}
	result, err := modified.Execute(ctx, event)
	if err != nil {
		return nil, rpgerr.Wrap(err, "fold monster AC chain")
	}
	return result.Breakdown, nil
}

// SheetAC is this monster's armor class from the stat block alone: one base
// component of the armor class its author wrote, which already holds any
// armor, shield and Dexterity the creature has. It is the breakdown
// [Monster.EffectiveAC] builds before it folds [combat.ACChain], so it needs
// no bus and cannot fail. Whatever arrives on that chain is deliberately left
// out: the courier adds the held statuses on top of this number. Each call returns a new breakdown.
func (m *Monster) SheetAC() *combat.ACBreakdown {
	breakdown := &combat.ACBreakdown{}
	breakdown.AddComponent(combat.ACComponent{Type: combat.ACSourceBase, Value: m.ac})
	return breakdown
}

// HasShieldEquipped answers FALSE, always, and the constant is the rule rather
// than a stub. Implements combat.Combatant interface.
//
// A monster has no equipment slots. Whatever defence a shield gives one is
// already inside the stat block AC returned above — the author wrote a number,
// not a loadout — so there is nothing here to read and nothing further for a
// rule to add. The feature that asks (Fighting Style (Protection)'s reaction)
// is a character feature, so a monster answering false is that question
// correctly answered, not one deferred.
//
// The day monsters carry real equipment this stops being a constant, and the
// question is already in the right place for that to be the only edit.
func (m *Monster) HasShieldEquipped() bool {
	return false
}

// CanReact reports whether this monster still has its reaction.
//
// THIS USED TO BE AN UNCONDITIONAL TRUE, argued at length as the truthful
// answer rather than a stub: a monster carried no action economy, so nothing
// here could say no, and the reacting condition's own once-per-turn flag was
// the only meter. Kirk reversed it on 2026-09-11 — "monsters should have
// reaction and it should replace that used once hack" — because Dissonant
// Whispers spends a monster's reaction from OUTSIDE any condition the monster
// carries. A flag living on one reactor cannot meter a spell that never asks
// that reactor anything, so the meter moved to the creature.
//
// On 2026-11-26 (rpg-project#1131) the one bool became one of three slots of
// the sheet's [Data.Economy], because an NPC's turn is owned by its sheet as a
// player's is. This is now "a reaction is left" in that account, and the sheet
// is a [combat.Ledger] (see ledger.go). Implements [combat.Member].
func (m *Monster) CanReact() bool {
	return m.SlotsLeft(coreCombat.ActionReaction) > 0
}

// ErrReactionSpent is returned by [Monster.SpendReaction] when the monster's
// one reaction is already spent.
var ErrReactionSpent = errors.New("monster: reaction already spent")

// SpendReaction spends this monster's one reaction. It refuses an already
// spent one with [ErrReactionSpent] and marks the sheet dirty on success.
//
// Its caller is resolution's one door (payAtTheDoor), which bills a reaction
// once the machine has actually run it.
func (m *Monster) SpendReaction() error {
	if !m.CanReact() {
		return ErrReactionSpent
	}

	m.SpendSlots(coreCombat.ActionReaction, 1)

	return nil
}

// onSpendRequested pays a reaction when one is requested of this monster.
//
// Only a reaction is requested this way today: its one publisher is Fighting
// Style: Protection. An action or a bonus action is paid at the gate
// ([combat.Pay]) rather than by a request, so a request that names one is left
// alone, not guessed at — answering it by emptying the reaction would spend a
// reaction nobody asked for. (Until 2026-11-26 the reason was that a monster
// had no action and no bonus action to run out of; rpg-project#1131 gave it
// both, and the reason became where they are paid.)
func (m *Monster) onSpendRequested(_ context.Context, event dnd5eEvents.SpendRequestedEvent) error {
	if event.MemberID != m.id || event.ActionType != coreCombat.ActionReaction || !m.CanReact() {
		return nil
	}

	m.SpendSlots(coreCombat.ActionReaction, 1)

	return nil
}

// onTurnStart gives the whole turn back at the start of this monster's own
// turn: its action, its bonus action and its reaction.
//
// TURN START, NOT TURN END. A reaction is spent on somebody else's turn, so a
// meter cleared at the end of its holder's turn would be full again for the
// whole window it governs. 2014 PHB: "you regain a spent reaction at the start
// of each of your turns."
//
// A keeper subscribing to turn start is new — a character's economy is
// reseeded by a verb the session calls, and a monster has no such verb — and
// it is the least wiring there is: the composition's boundary already
// publishes a turn start for every crossing, monsters included. The handler
// only drops the account, so the attach-time context this hears under (see
// resolution/truth.go) cannot bite it.
//
// Only when the account actually moved (it is not nil), because a boundary
// runs for every participant of every round: marking unconditionally would
// flag every monster in the fight dirty on every turn of it.
//
// THE ONLY RESET. The flag this meter replaced also cleared on a long rest,
// and that arm is deliberately not carried over: the only publishers of
// RestEvent are Character.LongRest and Character.ShortRest, and both name a
// character, so nothing in this rulebook can send a rest that a monster's id
// would match. A row for it would be wiring with no caller. If a rest that can
// name a monster is ever written, this is where its arm goes.
func (m *Monster) onTurnStart(_ context.Context, event dnd5eEvents.TurnStartEvent) error {
	if event.SubjectID != m.id || m.economy == nil {
		return nil
	}

	m.economy = nil
	m.dirty = true

	return nil
}

// IsDirty returns true if the monster has been modified since last save.
// Implements combat.Combatant interface.
func (m *Monster) IsDirty() bool {
	return m.dirty
}

// AbilityScores returns the monster's ability scores (implements Combatant interface)
func (m *Monster) AbilityScores() shared.AbilityScores {
	return m.abilityScores
}

// ProficiencyBonus returns the monster's proficiency bonus (implements Combatant interface)
func (m *Monster) ProficiencyBonus() int {
	return m.proficiencyBonus
}

// Experience returns what this monster is worth in experience points, as its
// stat block authored it. Zero is a monster worth nothing.
//
// The division among the party is not this sheet's business: it hands over the
// whole worth and the rule that splits it lives with the roster.
func (m *Monster) Experience() int {
	return m.experience
}

// GetSavingThrowModifier returns the monster's modifier for a saving throw.
func (m *Monster) GetSavingThrowModifier(ability abilities.Ability) int {
	return m.abilityScores.Modifier(ability)
}

// GetSkillModifier is the monster's modifier for a skill check: the skill's
// ability modifier, plus the bonus its stat block trains the skill at. A skill
// the block does not train adds nothing: no skill just means no plus
// (rpg-project#569). It reads the stored proficiencies, so a block assembled
// by FromTemplate answers with its proficiency bonus and a hand-built block
// with whatever bonus it states. It applies no rule: what a condition does to
// the check is the check chain's, in resolution.
func (m *Monster) GetSkillModifier(skill skills.Skill) int {
	return m.GetAbilityModifier(skills.Ability(skill)) + m.proficiencies[string(skill)]
}

// PassivePerception returns the monster's passive Perception score from its
// stored Senses, or zero when the monster cannot notice or its held statuses
// cannot be read. Implements combat.Combatant.
// A host that reads the creature's statuses asks [status.SheetRead.PassivePerception]
// with this number: a status that takes noticing away is read there.
func (m *Monster) PassivePerception() int {
	if !m.canNotice() {
		return 0
	}
	return m.senses.PassivePerception
}

// TakeDamage reduces HP (returns actual damage taken)
func (m *Monster) TakeDamage(amount int) int {
	if amount < 0 {
		amount = 0
	}
	previousHP := m.hp
	m.hp -= amount
	if m.hp < 0 {
		m.hp = 0
	}
	return previousHP - m.hp
}

// IsAlive returns true if HP > 0
func (m *Monster) IsAlive() bool {
	return m.hp > 0
}

// HPPercent returns current HP as a percentage of max HP
func (m *Monster) HPPercent() int {
	maximum := m.GetMaxHitPoints()
	if maximum == 0 {
		return 0
	}
	return (m.hp * 100) / maximum
}

// Speed returns the monster's movement speeds
func (m *Monster) Speed() SpeedData {
	return m.speed
}

// SetSpeed sets the monster's movement speeds
func (m *Monster) SetSpeed(speed SpeedData) {
	m.speed = speed
}

// Senses returns the monster's sensory capabilities
func (m *Monster) Senses() SensesData {
	return m.senses
}

// Actions returns deep copies of the monster's shared action definitions.
func (m *Monster) Actions() []combatActions.Definition {
	definitions := make([]combatActions.Definition, len(m.actions))
	for index, definition := range m.actions {
		definitions[index] = definition.Clone()
	}
	return definitions
}

// AddAction validates and stores a deep copy of a shared action definition.
func (m *Monster) AddAction(definition combatActions.Definition) error {
	if err := definition.Validate(); err != nil {
		return rpgerr.Wrap(err, "invalid monster action")
	}
	m.actions = append(m.actions, definition.Clone())
	return nil
}

// AddStatus adds one status this monster holds, as it is saved (see
// [Data.Statuses]), after any it already holds. A copy is kept. Nothing is
// checked here: a creator gives the status from the rulebook's statuses
// first (status.Game.Give, then status.ToData), so a giving the rulebook
// refuses fails where the monster is made. A monster may hold one id twice
// with different fillings — animated armor's two immunities are two
// holdings of "immunity". A status whose giving recorded nothing it came from
// ([status.FromHole]) records the monster's own ref: its stat block gave it.
func (m *Monster) AddStatus(held status.Data) {
	added := cloneStatuses([]status.Data{held})
	if _, said := added[0].With[status.FromHole]; !said && m.ref != nil {
		if added[0].With == nil {
			added[0].With = map[string]any{}
		}
		added[0].With[status.FromHole] = status.OriginOfRef(m.ref).String()
	}
	m.statuses = append(m.statuses, added...)
}

// LoadFromData creates a Monster from persistent data and wires it to the bus.
//
// It is [Load] followed by the monster's own [SheetKeeper], with one
// difference: LoadFromData drops the condition blobs in d, and Load refuses
// them ([ErrHoldsCondition]).
func LoadFromData(ctx context.Context, d *Data, bus events.EventBus) (*Monster, error) {
	if bus == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "event bus is required")
	}

	m, err := loadMonster(d, dropConditions)
	if err != nil {
		return nil, err
	}

	if err := m.SheetKeeper().Apply(ctx, bus); err != nil {
		return nil, rpgerr.Wrapf(err, "failed to subscribe to events")
	}

	return m, nil
}

// onDamageReceived handles damage events
func (m *Monster) onDamageReceived(_ context.Context, event dnd5eEvents.DamageReceivedEvent) error {
	if event.TargetID != m.id {
		return nil
	}
	m.TakeDamage(event.Amount)

	// HP is persisted, and ApplyDamage marks dirty for the same reason: a
	// monster that took damage and did not go dirty is a monster whose new HP
	// never gets written down.
	m.dirty = true

	return nil
}

// onHealingReceived handles healing events and publishes the actual post-clamp
// result after updating the monster's sheet.
func (m *Monster) onHealingReceived(
	ctx context.Context, bus events.EventBus, event dnd5eEvents.HealingReceivedEvent,
) error {
	if event.TargetID != m.id {
		return nil
	}

	if event.Amount < 0 {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "healing amount cannot be negative")
	}

	// A calculation-bearing publisher must agree with itself before this sheet
	// moves: the trace is validated and the requested amount must equal the
	// calculation's authoritative total. Both checks precede every mutation so
	// invalid input leaves HP and the dirty mark untouched.
	if event.Calculation != nil {
		if err := dnd5eEvents.ValidateRollCalculation(event.Calculation); err != nil {
			return rpgerr.WrapWithCode(err, rpgerr.CodeInvalidArgument, "healing calculation is invalid")
		}
		if event.Amount != event.Calculation.Total {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"healing amount %d does not match calculation total %d",
				event.Amount, event.Calculation.Total)
		}
	}

	// Healing caps at the effective maximum: a held raise is room to heal into.
	maximum, err := m.effectiveMaxHP()
	if err != nil {
		return err
	}

	hpBefore := m.hp
	m.hp += event.Amount
	if m.hp > maximum {
		m.hp = maximum
	}

	// The mutation and dirty mark precede publication so a failing observer
	// cannot erase the landed heal.
	m.dirty = true

	var sourceRef *core.Ref
	if event.SourceRef != nil {
		clone := *event.SourceRef
		sourceRef = &clone
	}

	// Legacy publishers (Hit Dice) carry their roll facts as scalars with no
	// calculation. The owner mirrors them onto the applied fact only then: a
	// calculation-bearing request leaves both scalars zero, because the
	// calculation clone is the roll record and the two never coexist.
	var appliedRoll, appliedModifier int
	if event.Calculation == nil {
		appliedRoll, appliedModifier = event.Roll, event.Modifier
	}

	return dnd5eEvents.HealingAppliedTopic.On(bus).Publish(ctx, dnd5eEvents.HealingAppliedEvent{
		TargetID:    m.id,
		Requested:   event.Amount,
		Applied:     m.hp - hpBefore,
		HPBefore:    hpBefore,
		HPAfter:     m.hp,
		Roll:        appliedRoll,
		Modifier:    appliedModifier,
		SourceRef:   sourceRef,
		SourceName:  event.SourceName,
		Calculation: dnd5eEvents.CloneRollCalculation(event.Calculation),
	})
}

// capHPAtMaximum lowers current hit points to the effective maximum, marking
// the sheet changed when it moves them.
func (m *Monster) capHPAtMaximum() error {
	maximum, err := m.effectiveMaxHP()
	if err != nil {
		return err
	}
	if m.hp > maximum {
		m.hp = maximum
		m.dirty = true
	}
	return nil
}

// ToData converts the monster to its persistent data form
func (m *Monster) ToData() *Data {
	data := &Data{
		CreatureType:     m.creatureType,
		ID:               m.id,
		Name:             m.name,
		Ref:              m.ref,
		HitPoints:        m.hp,
		MaxHitPoints:     m.maxHP,
		ArmorClass:       m.ac,
		AbilityScores:    m.abilityScores,
		ProficiencyBonus: m.proficiencyBonus,
		Experience:       m.experience,
		Wallet:           m.wallet,
		Speed:            m.speed,
		Senses:           m.senses,
		Statuses:         cloneStatuses(m.statuses),
		Targeting:        m.targeting,
		Economy:          copyEconomy(m.economy),
		Actions:          make([]combatActions.Definition, len(m.actions)),
		Proficiencies:    make([]ProficiencyData, 0, len(m.proficiencies)),
	}

	for index, definition := range m.actions {
		data.Actions[index] = definition.Clone()
	}

	// Convert proficiencies
	for skill, bonus := range m.proficiencies {
		data.Proficiencies = append(data.Proficiencies, ProficiencyData{
			Skill: skill,
			Bonus: bonus,
		})
	}

	// Sort proficiencies for deterministic output
	sort.Slice(data.Proficiencies, func(i, j int) bool {
		return data.Proficiencies[i].Skill < data.Proficiencies[j].Skill
	})

	// The kit and its counts are copies: the sheet and the Data share nothing.
	if m.kit != nil {
		data.Kit = cloneKit(m.kit)
		data.Left = maps.Clone(m.left)
	}

	return data
}

// Cleanup unsubscribes from all events
func (m *Monster) Cleanup(ctx context.Context) error {
	if m.bus == nil {
		return nil
	}

	for _, subID := range m.subscriptionIDs {
		if err := m.bus.Unsubscribe(ctx, subID); err != nil {
			return rpgerr.Wrapf(err, "failed to unsubscribe")
		}
	}
	m.subscriptionIDs = nil
	return nil
}
