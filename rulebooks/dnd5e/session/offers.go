// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// compiledOffer is the internal, per-verb declaration Afford builds and each
// mutating verb regenerates before execution. It never crosses the host
// boundary: only its [Declaration] projection does.
//
// ONE COMPILED OFFER PER ACTION/SPEND VARIANT — never one per verb. Activate
// contributes one offer per carried ability. Attack always contributes its
// main-hand swing and, while one granted bonus-attack capacity remains,
// contributes either Martial Arts' Unarmed Strike or the two-weapon off-hand
// variant with a distinct slot and definition, and, beside either, the bonus
// melee attack a held status banked. The collision guard keys every
// variant apart by selector material.
//
// The [targets] map is the shared, target-specific gate result Attack enforces
// against a chosen target before executing: it carries each candidate's
// reach verdict keyed by member ID, independent of the declaration's global
// turn/economy gate. It is populated for VerbAttack only.
type compiledOffer struct {
	// declaration is the public projection a host reads. Its ID is the
	// selector for this compiled offer, empty on a blocker.
	declaration Declaration
	// attack is the complete validated action definition for VerbAttack.
	// Non-nil for a compiled Attack, nil for Move/EndTurn and every blocker.
	attack *combatActions.Definition
	// wielded is attack as the actor's statuses wield it, the way the strike
	// will ([resolution.WieldAttacks], rpg-project#2061), and wieldRefused
	// why they refuse it, nil when wielded. Set by [wieldAttackOffers] on
	// Afford's path alone; the rows a player reads are described from them,
	// and execution reads attack, which the strike wields itself.
	wielded      *combatActions.Definition
	wieldRefused error
	// spell is the complete validated, priced action definition for VerbCast
	// — the cast profile with this caster's own save DC already written into
	// its gate. Non-nil for a compiled Cast and nil for every other verb.
	// Cast execution hands this exact definition to resolution rather than
	// recompiling one, so the offer's numbers and the machine's are the same
	// numbers.
	spell *combatActions.Definition
	// abilityDescription is the activated ability's own prose, copied from
	// the sheet's AvailableAbility (its combat ability or feature authored
	// it). Read only by attachInformation; empty for every other verb.
	abilityDescription string
	// targets is the per-candidate reach verdict for VerbAttack, keyed by
	// candidate member ID. Empty for Move/EndTurn and every blocker. Execution
	// looks a chosen target up here to re-enforce reach before resolving.
	targets map[string]targetPreflight
	// sheet is the already-loaded, turn-readied actor used to compile this
	// offer. Attack and Move execution reuse it rather than selecting one
	// definition and independently loading or pricing another. Nil for EndTurn
	// and blockers.
	sheet *character.Character
	// price is the exact Attack price compiled into attack.Cost and handed to
	// resolution. Nil for Move, EndTurn, and blockers.
	price *swingPrice
	// cast is the one raw resolution-participant snapshot gathered and strictly
	// preflighted while this Attack offer was compiled. Selected execution hands
	// these exact data pointers to resolution and never refetches a participant.
	// Empty for Move, EndTurn, and blockers.
	cast []resolution.Participant
	// verb and slot are the selector material the declaration ID is derived
	// from, kept here so the collision guard can compare offers by selector
	// material rather than candidate state.
	verb Verb
	slot Slot
	// variant is the canonical selector-variant bytes the declaration ID is
	// derived from — a sealed string for Move/EndTurn, the marshaled
	// definition for Attack. Equality compares these bytes so two offers
	// with the same selector material are recurrence, not a collision.
	variant json.RawMessage
	// unreadable is why this offer is blocked when the cause is a named
	// refusal rather than a stale selector, in this package's own vocabulary:
	// the first sheet a resolution participant needs and nobody can read, or
	// the attacker's competing attack offers (ErrConflictingOffers), or a
	// Move a held effect takes away ([CannotMoveError], rpg-project#990). Nil
	// otherwise. Selecting a blocked offer reports it rather than calling the
	// selector stale — the selector is current; the sheet or the unpicked
	// offer is what refuses (rpg-project#538).
	unreadable error
	// refusedTargets is, by member, each candidate the rules refuse a
	// second giving to ([targetPreflight].refused); nil when none is.
	refusedTargets map[string]*CannotActivateError
}

// targetPreflight is the shared, target-specific gate result for one
// candidate. Reused by Attack's execution enforcement: the executor looks a
// chosen target up by member ID and refuses when available is false, echoing
// why verbatim. Never crosses the host boundary.
type targetPreflightFunc func(
	enc *encounter.Encounter,
	positions map[string]spatial.Position,
	holdings []perception.Holding,
	member string,
	maxRangeFeet int,
) ([]targetPreflight, error)

type targetPreflight struct {
	// member is the candidate member ID.
	member string
	// available is the target-specific reach verdict, independent of the
	// declaration's global turn/economy gate.
	available bool
	// why is present if and only if available is false. Carries a
	// candidate-level reason (ShortfallTargetOutOfReach today); global
	// turn/economy reasons are never copied here.
	why *Shortfall
	// approach is the cell the actor's own walk this turn ends on within
	// reach of an out-of-reach candidate ([approachCandidates]), nil
	// otherwise.
	approach *spatial.Position
	// refused is, for a candidate unavailable because the rules refuse a
	// second giving to them (a die they already hold), that refusal in the
	// rules' words: choosing them anyway is answered with it, never as a
	// stale row ([refusedTargetOf]). Nil otherwise.
	refused *CannotActivateError
}

// refusedTargetOf is the refusal the rules gave target as a candidate of
// the verb's offer selected by id ([targetPreflight].refused), or nil: a
// row unavailable because its one ally holds what it would give is
// answered in the rules' words, as the resolution refuses it, not as stale.
func refusedTargetOf(offers []compiledOffer, verb Verb, id, target string) *CannotActivateError {
	for i := range offers {
		if offers[i].verb != verb || offers[i].declaration.ID != id {
			continue
		}
		if refused, ok := offers[i].refusedTargets[target]; ok {
			return refused
		}
	}
	return nil
}

// compileOffersFor builds only the requested compiled offers for one member on
// either clock (the world clock readies one lent round, worldround.go), applying the same per-verb blocker matrix. [Manager.Afford]
// requests all five verbs from one actor snapshot; Move and Attack each request
// only their own offer before selecting an echoed ID. EndTurn execution keeps
// its direct clock-only builder.
//
// BUILD ORDER FOLLOWS THE BLOCKER MATRIX. EndTurn is built first from the
// clock alone — it is governed solely by its clock/turn gate, so it stays
// compiled through Downed and an unreadable character. Move and Attack both
// use the one strict actorSheet supplied by the caller: combat.IsDown on that
// sheet blocks both, an unreadable character (ErrBadCharacter) blocks both, and
// a bad Attack compilation (ErrBadAttack) blocks Attack alone while Move
// continues off the readied sheet. Actor blocking and turn readying happen once
// regardless of how many verbs were requested. NotYourTurn is handled before
// actor loading.
//
// Every compiled Attack, turn-clock Move, and EndTurn receives a selector ID
// through [declarationID]; blockers carry an empty ID, no AttackRef, and an
// empty candidate slice. The collision guard fails closed when two
// non-identical compiled offers share an ID — offer equality compares selector
// material (verb, slot, variant), never candidate state.
func (m *Manager) compileOffersFor(
	ctx context.Context,
	enc *encounter.Encounter,
	data *SessionData,
	sessionID string,
	member string,
	clock *encounter.ClockOfOutput,
	actor actorSheet,
	verbs ...Verb,
) ([]compiledOffer, error) {
	requested := make(map[Verb]bool, len(verbs))
	for _, verb := range verbs {
		requested[verb] = true
	}

	var endTurn compiledOffer
	if requested[VerbEndTurn] {
		var err error
		endTurn, err = m.buildEndTurnOffer(sessionID, member)
		if err != nil {
			return nil, err
		}
	}

	// UNREADABLE CHARACTER: actor is the strict load Attack and Move execute
	// from. The caller performs that load exactly once, so standing and offer
	// compilation cannot observe different repository snapshots. ErrBadCharacter
	// blocks Attack and Move while EndTurn, already built from the clock alone,
	// continues.
	if actor.err != nil {
		why := Shortfall{
			Reason: ShortfallUnreadable,
			Text:   fmt.Errorf("member %q: %w: %v", member, ErrBadCharacter, actor.err).Error(),
		}
		return finishRequestedOffers(requested,
			blockedCompiledOffer(VerbAttack, TargetMember, why),
			blockedCompiledOffer(VerbMove, TargetPath, why),
			blockedCompiledOffer(VerbActivate, TargetNone, why),
			blockedCompiledOffer(VerbCast, TargetNone, why),
			blockedCompiledOffer(VerbSpeak, TargetMember, why),
			endTurn,
		)
	}

	sheet := actor.sheet
	if sheet == nil {
		why := Shortfall{
			Reason: ShortfallUnreadable,
			Text:   fmt.Errorf("member %q: %w", member, ErrBadCharacter).Error(),
		}
		return finishRequestedOffers(requested,
			blockedCompiledOffer(VerbAttack, TargetMember, why),
			blockedCompiledOffer(VerbMove, TargetPath, why),
			blockedCompiledOffer(VerbActivate, TargetNone, why),
			blockedCompiledOffer(VerbCast, TargetNone, why),
			blockedCompiledOffer(VerbSpeak, TargetMember, why),
			endTurn,
		)
	}

	// Death Save is compiled before the generic downed blocker: Dying is the
	// one provider state where being down disables normal actions and enables
	// this explicit roll. Stabilized, Dead, and Conscious actors produce no
	// Death Save offer.
	var deathSave compiledOffer
	if requested[VerbDeathSave] && actor.downed {
		// Dying actors do not reach the normal-action readying below, but their
		// once-per-turn Death Save capacity is granted by that same provider
		// operation. Ready this ephemeral snapshot before asking eligibility;
		// Afford never saves it, while execution hands this exact readied record
		// to resolution for charge-and-save.
		if err := readyForClock(ctx, sheet, clock); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrBadCost, err)
		}
	}
	if requested[VerbDeathSave] && character.CanMakeDeathSave(sheet) {
		var err error
		deathSave, err = m.buildDeathSaveOffer(sessionID, member, sheet)
		if err != nil {
			return nil, err
		}
	}

	if actor.downed {
		why := Shortfall{Reason: ShortfallDowned, Text: "member is downed"}
		return finishRequestedOffers(requested,
			blockedCompiledOffer(VerbAttack, TargetMember, why),
			blockedCompiledOffer(VerbMove, TargetPath, why),
			blockedCompiledOffer(VerbActivate, TargetNone, why),
			blockedCompiledOffer(VerbCast, TargetNone, why),
			blockedCompiledOffer(VerbSpeak, TargetMember, why),
			deathSave,
			endTurn,
		)
	}

	// Ready the sheet for the turn: Move reads CapacityLeft off the readied
	// sheet, and Attack's price is the same readying's CostOfSwing. One
	// readying serves both — priceSwing below re-readies idempotently, a
	// no-op once the economy is filed under this turn. On the world clock the
	// turn is one fresh round lent to this action (worldround.go,
	// rpg-project#785 R1), so every verb prices exactly as it does in a fight
	// and nothing of the round survives the action.
	if err := readyForClock(ctx, sheet, clock); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadCost, err)
	}

	// ONE blocker row for Activate on the early paths above, and N compiled
	// rows here. That asymmetry is the same one Attack already has between a
	// blocker and a compiled offer, scaled by a verb that compiles more than
	// one: a member whose sheet will not load has no abilities to enumerate,
	// so there is nothing to emit N of.
	// The roster, its positions, and this member's own sighted holdings —
	// hoisted here because BOTH Attack and Activate need them now: Attack for
	// its candidate universe, Help for its own (rpg-project#300).
	//
	// GUARDED, so EndTurn stays clock-only. That property is documented and
	// tested ("EndTurn remains clock-only when that actor is downed or
	// unreadable"), and reading a roster it does not need would quietly end it.
	var (
		roster    []encounter.Member
		positions map[string]spatial.Position
		holdings  []perception.Holding
	)
	if requested[VerbAttack] || requested[VerbActivate] || requested[VerbCast] {
		var err error
		if roster, err = enc.Members(); err != nil {
			return nil, badCostUnlessSheet(translate(err))
		}
		positions = rosterPositions(roster)
		if holdings, err = enc.View(&encounter.ViewInput{Member: encounter.MemberID(member)}); err != nil {
			return nil, badCostUnlessSheet(translate(err))
		}
	}

	// The verb's game: what the member's and the roster's holds are read with
	// and what resolution is handed.
	game, err := m.statusesGame(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("member %q: %w", member, err)
	}

	var activations []compiledOffer
	if requested[VerbActivate] {
		var err error
		activations, err = m.buildActivationOffers(
			ctx, enc, m.standingFor(ctx, data, encounterRosterKinds(roster)),
			sessionID, member, sheet, roster, positions, holdings,
			ClockKind(clock.Kind) == ClockTurn, game,
		)
		if err != nil {
			return nil, err
		}
	}

	// BUILT BEFORE THE ATTACK ASSEMBLY, because a line needs no weapon.
	// The ErrBadAttack path below returns early with Attack blocked and
	// everything else still standing, and talk belongs on the standing side:
	// a fighter whose weapon will not compile can still tell a goblin what is
	// going to happen to it.
	var speaks []compiledOffer
	if requested[VerbSpeak] {
		// WHAT THE SPEAKER HAS (rpg-project#1448): a line that requires a thing
		// is listed for who holds it. One sheet read, and none when the run's
		// lines require nothing.
		has, err := hasKeys(ctx, m.sheetsFor(nil), enc, data.Dungeon, member, game)
		if err != nil {
			return nil, err
		}
		menu, err := m.readSpeakMenu(ctx, enc, data, member, has, game)
		if err != nil {
			return nil, err
		}
		if speaks, err = buildSpeakOffers(menu, sessionID, member, sheet); err != nil {
			return nil, err
		}
	}

	// ONE resolution cast, compiled at most once and shared by Attack and
	// Cast. Both need the same participation verdict over the same
	// participants — who may be targeted at all — and two compilations would
	// be two repository reads free to disagree about who is still standing.
	//
	// The readied sheet is what goes in: compileOffersFor readied this turn's
	// economy above, and a second read would hand resolution a ledger that had
	// not been filled.
	var (
		resolutionCast     []resolution.Participant
		dependencyFailures []resolutionDependencyFailure
	)
	if requested[VerbAttack] || requested[VerbCast] {
		readied, err := sheet.ToData()
		if err != nil {
			return nil, fmt.Errorf("member %q: %w: %v", member, ErrBadCharacter, err)
		}
		resolutionCast, dependencyFailures = m.compileResolutionCast(ctx, data, game, roster, readied)
	}

	var casts []compiledOffer
	if requested[VerbCast] {
		var err error
		casts, err = m.buildCastOffers(
			ctx, enc, sessionID, member, spellTurnIdentity(sessionID, data.Encounter, clock), sheet,
			roster, positions, holdings, resolutionCast, dependencyFailures, game,
		)
		if err != nil {
			return nil, err
		}
	}

	var move compiledOffer
	if requested[VerbMove] {
		var err error
		move, err = buildMoveOffer(sessionID, member, sheet, game)
		if err != nil {
			return nil, err
		}
	}
	if !requested[VerbAttack] {
		return finishRequestedOffers(requested,
			append(append([]compiledOffer{move, deathSave, endTurn}, activations...), casts...)...)
	}

	// Price BEFORE assembly. The complete Definition is selector material, so
	// compiling a costless weapon and merely pricing beside it would let two
	// different executable prices hash to the same offer. AssembleAttack clones
	// this actual profile into Definition.Cost; the resolution Cost receives a
	// second clone so selector material and execution data cannot alias.
	price, err := m.priceSwing(ctx, clock, member, sheet)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadCost, err)
	}
	// price.cost is never nil: priceSwing prices on either clock, against the
	// economy readyForClock readied above.
	pricedProfile := combatActions.CloneSpendProfile(price.cost.Profile)

	// BAD ATTACK COMPILATION: a sheet that loads fine but names a weapon
	// this build cannot compile blocks Attack only — Move and EndTurn
	// continue, because Move reads the readied sheet's movement capacity and
	// EndTurn reads only the clock.
	definition, err := character.AssembleAttack(sheet, &character.AssembleAttackInput{
		Slot: character.SlotMainHand,
		Cost: pricedProfile,
	})
	if err != nil {
		attackBlocker := blockedCompiledOffer(VerbAttack, TargetMember, Shortfall{
			Reason: ShortfallUnreadable,
			Text:   fmt.Errorf("member %q: %w: %v", member, ErrBadAttack, err).Error(),
		})
		standing := append([]compiledOffer{attackBlocker, move, endTurn}, speaks...)
		return finishRequestedOffers(requested, append(standing, activations...)...)
	}
	// COMPETING STATUSES OVER THE SWING (design ruling R22): two statuses
	// each change how this weapon attacks and the pick is the player's, so
	// the actor's projection lists the hand refused with the rulebook's own
	// words. The same state as two competing offers: Attack alone is
	// unavailable, naming them, and the verb refuses with
	// ErrConflictingOffers; Move and End Turn go on.
	if refused := actor.refusedSwing(character.SlotMainHand); refused != nil {
		conflict := fmt.Errorf("member %q: %w: %w", member, ErrConflictingOffers, refused)
		attackBlocker := blockedCompiledOffer(VerbAttack, TargetMember, Shortfall{
			Reason: ShortfallUnavailable,
			Text:   conflict.Error(),
		})
		attackBlocker.unreadable = conflict
		standing := append([]compiledOffer{attackBlocker, move, endTurn}, speaks...)
		return finishRequestedOffers(requested, append(standing, activations...)...)
	}
	price.cost.Profile = combatActions.CloneSpendProfile(definition.Cost)

	// The raw resolution cast, compiled once above and shared with Cast. Every
	// Attack variant reuses this exact participant snapshot; selection never
	// triggers a second repository read.
	cast := resolutionCast

	// A world NPC is never an attack candidate (design.md N4, rpg-toolkit#1404).
	// buildTargetPreflight itself has no kind gate at all — visibility and
	// range only — so the exclusion happens here, at the one call site that
	// feeds it Attack's candidate universe. Filtering the holdings rather
	// than widening targetPreflightFunc's signature keeps that seam (and its
	// test doubles) untouched; helpCandidates needs no equivalent filter,
	// since it already requires a candidate's kind to match the actor's own.
	candidates, err := m.targetPreflight(
		enc, positions, excludeWorldNPCs(holdings, rosterKinds(roster)), member, definition.Attack.Delivery.MaxRangeFeet(),
	)
	if err != nil {
		return nil, err
	}
	// Sight and reach establish the candidate universe first. The root
	// participation provider then removes only states it marks ineligible as an
	// AttackTarget: Dying and Stabilized remain; Dead and Defeated do not. The
	// executor regenerates this same offer, so it needs no second target rule.
	candidates, err = filterAttackTargets(ctx, candidates, cast, game)
	if err != nil {
		return nil, err
	}
	// Where a walk this turn closes an out-of-reach candidate's gap
	// (rpg-project#872 D4): one bounded read, after the universe is final.
	candidates, err = approachCandidates(enc, clock, member, sheet, candidates, definition.Attack.Delivery.MaxRangeFeet())
	if err != nil {
		return nil, err
	}
	mainAttack, err := compileAttackOffer(&compileAttackOfferInput{
		SessionID: sessionID, Member: member, Sheet: sheet,
		Definition: definition, Price: price, Candidates: candidates,
		Cast: cast, DependencyFailures: dependencyFailures, Game: game,
	})
	if err != nil {
		return nil, err
	}
	attacks := []compiledOffer{mainAttack}

	// A GRANTED BONUS ATTACK IS A ROW OF ITS OWN, compiled the one way every
	// granted attack capacity is: the capacity left is the evidence, the
	// rulebook's own check says the sheet can make it, and the rulebook prices
	// and assembles the definition ([grantedAttack]). G7 (rpg-project#2017):
	// each capacity is still one `if` here; a rulebook table keyed by
	// capacity would make the next one data. This seam only wires the
	// inert cost and definition through the same Attack declaration path.
	granted := func(a grantedAttack) error {
		cost, err := a.cost(sheet)
		if err != nil {
			return fmt.Errorf("%w: %v", ErrBadCost, err)
		}
		definition, err := a.assemble(sheet, cost)
		if err != nil {
			return fmt.Errorf("member %q: %w: %v", member, ErrBadAttack, err)
		}
		offer, err := compileAttackOffer(&compileAttackOfferInput{
			SessionID: sessionID, Member: member, Sheet: sheet,
			Definition: definition, Price: grantedSwingPrice(price, definition), Candidates: candidates,
			Cast: cast, DependencyFailures: dependencyFailures, Game: game,
		})
		if err != nil {
			return err
		}
		attacks = append(attacks, offer)
		return nil
	}

	// Martial Arts' Unarmed Strike OR the two-weapon off-hand attack: the
	// rulebook revalidates the current sheet before compiling either, and
	// equipment is rechecked before an off-hand definition is projected, so
	// changing either weapon makes an old selector stale instead of executing
	// against a declaration that is no longer true.
	if sheet.CapacityLeft(combat.CapacityMartialArtsBonusAttack) > 0 &&
		character.CanMakeMartialArtsBonusAttack(sheet) {
		if err := granted(grantedAttack{
			cost: character.CostOfMartialArtsBonusAttack,
			assemble: func(c *character.Character, cost *combat.SpendProfile) (combatActions.Definition, error) {
				return character.AssembleMartialArtsBonusAttack(c, &character.AssembleMartialArtsBonusAttackInput{Cost: cost})
			},
		}); err != nil {
			return nil, err
		}
	} else if sheet.CapacityLeft(combat.CapacityOffHandAttack) > 0 && character.CanMakeOffHandAttack(sheet) {
		if err := granted(grantedAttack{
			cost: character.CostOfOffHandAttack,
			assemble: func(c *character.Character, cost *combat.SpendProfile) (combatActions.Definition, error) {
				return character.AssembleOffHandAttack(c, &character.AssembleOffHandAttackInput{Cost: cost})
			},
		}); err != nil {
			return nil, err
		}
	}
	// THE BONUS MELEE ATTACK a held status banked (rpg-project#2017) is its
	// own `if`, never a link of the chain above: a two-weapon fighter who
	// also holds one sees both rows.
	if sheet.CapacityLeft(combat.CapacityBonusMeleeAttack) > 0 && character.CanMakeBonusMeleeAttack(sheet) {
		if err := granted(grantedAttack{
			cost: character.CostOfBonusMeleeAttack,
			assemble: func(c *character.Character, cost *combat.SpendProfile) (combatActions.Definition, error) {
				return character.AssembleBonusMeleeAttack(c, &character.AssembleBonusMeleeAttackInput{Cost: cost})
			},
		}); err != nil {
			return nil, err
		}
	}

	offers := append(attacks, move, deathSave, endTurn)
	offers = append(offers, speaks...)
	offers = append(offers, activations...)
	return finishRequestedOffers(requested, append(offers, casts...)...)
}

// compileAttackOfferInput carries one fully assembled and priced Attack
// variant into the shared declaration compiler.
type compileAttackOfferInput struct {
	SessionID          string
	Member             string
	Sheet              *character.Character
	Definition         combatActions.Definition
	Price              *swingPrice
	Candidates         []targetPreflight
	Cast               []resolution.Participant
	DependencyFailures []resolutionDependencyFailure
	// Game is the verb's game, what the attacker's holds are read with.
	Game *status.Game
}

// compileAttackOffer applies the shared budget, dependency, candidate,
// selector, and projection rules to one Attack variant.
func compileAttackOffer(input *compileAttackOfferInput) (compiledOffer, error) {
	definition := input.Definition
	slot := slotOf(definition.Cost)

	budgetOK := combat.CanPay(input.Sheet, definition.Cost)
	var budgetWhy *Shortfall
	var budgetRefusal error
	if !budgetOK {
		shortfall := shortfallForPay(input.Sheet, definition.Cost, input.Game)
		budgetWhy, budgetRefusal = &shortfall.Shortfall, shortfall.refusal
	}

	// Each offer gets an independent working copy. Dependency failures annotate
	// candidates, and every main/bonus variant must share the same preflight
	// facts without sharing those mutable annotations.
	candidates := cloneTargetPreflights(input.Candidates)
	var dependencyWhy *Shortfall
	var unreadable error
	for _, failure := range input.DependencyFailures {
		if unreadable == nil {
			unreadable = dependencyRefusal(failure)
		}
		why := Shortfall{
			Reason: ShortfallUnreadable,
			Text:   fmt.Sprintf("resolution participant %q is unreadable: %v", failure.member, failure.err),
		}
		if dependencyWhy == nil {
			copied := why
			dependencyWhy = &copied
		}
		for i := range candidates {
			if candidates[i].member == failure.member {
				candidates[i].available = false
				candidateWhy := why
				candidates[i].why = &candidateWhy
				break
			}
		}
	}

	anyAvailable := false
	for _, candidate := range candidates {
		if candidate.available {
			anyAvailable = true
			break
		}
	}
	available := dependencyWhy == nil && budgetOK && anyAvailable
	var why *Shortfall
	switch {
	case dependencyWhy != nil:
		why = dependencyWhy
	case !budgetOK:
		why, unreadable = budgetWhy, budgetRefusal
	case !anyAvailable:
		noTarget := Shortfall{Reason: ShortfallNoTargetInReach, Text: "no target in reach"}
		why = &noTarget
	}

	attackRef := attackRefFor(definition)
	id, variant, err := selectorIDFor(input.SessionID, input.Member, VerbAttack, slot, &definition, nil, "", "")
	if err != nil {
		return compiledOffer{}, err
	}
	targets := make(map[string]targetPreflight, len(candidates))
	for _, candidate := range candidates {
		targets[candidate.member] = candidate
	}

	return compiledOffer{
		declaration: Declaration{
			Verb: VerbAttack, Slot: slot, Available: available, Why: why, ID: id,
			Attack: &attackRef, TargetKind: TargetMember, Candidates: projectCandidates(candidates),
		},
		attack: &definition, targets: targets, sheet: input.Sheet,
		price: input.Price, cast: input.Cast, verb: VerbAttack, slot: slot, variant: variant,
		unreadable: unreadable,
	}, nil
}

// dependencyRefusal names one unreadable resolution participant in this
// package's vocabulary. A NAMED member whose failure carries a sheet sentinel
// (ErrNoSheet, ErrNoCharacter, ErrBadCharacter, ... — directly, or as
// translateResolution's word for a preflight refusal) is that sheet's refusal.
// Anything else is translateResolution's answer as it stands: a failure with
// no member is a cast this package built wrongly, and naming a sheet for it
// would send a host to repair one that is fine.
func dependencyRefusal(failure resolutionDependencyFailure) error {
	translated := translateResolution(failure.err)
	if failure.member != "" {
		own := sheetRefusal(failure.err)
		if own == nil {
			own = sheetRefusal(translated)
		}
		if own != nil {
			return fmt.Errorf("resolution participant %q: %w: %v", failure.member, own, failure.err)
		}
	}
	return translated
}

// finishRequestedOffers filters candidate offers to the requested verbs and
// runs every compiled selector through the collision guard. Zero-value
// candidates are ignored; blockers are retained by their declaration verb.
func finishRequestedOffers(requested map[Verb]bool, candidates ...compiledOffer) ([]compiledOffer, error) {
	// len(requested) is a floor rather than a count: Activate and Attack can
	// each contribute multiple rows for one requested verb.
	offers := make([]compiledOffer, 0, len(requested))
	for _, offer := range candidates {
		if requested[offer.declaration.Verb] {
			offers = append(offers, offer)
		}
	}
	if err := guardOfferCollisions(offers); err != nil {
		return nil, err
	}
	return offers, nil
}

// actorSheet is one strict repository snapshot for Attack and turn-clock Move.
// Its error is carried into compileOffersFor so Afford can project an Unreadable
// blocker while execution can still select against exactly the same compiled
// shape. A successful result always has a non-nil sheet.
type actorSheet struct {
	sheet *character.Character
	// record is the stored sheet the actor was loaded from, nil when the
	// load failed: what [resolution.WieldAttacks] reads.
	record *character.Data
	downed bool
	err    error
	// unavailable is each attack the actor's statuses refuse as they stand,
	// by hand, as the actor's projection lists it
	// ([resolution.ProjectCharacterOutput.Unavailable]): two statuses
	// competing over how a weapon attacks, the pick the player's.
	unavailable []resolution.ActionRefusal
}

// loadActorSheet performs the one strict actor load shared by the downed gate,
// offer compilation, pricing, and execution. combat.IsDown is evaluated once
// on that sheet so callers and compileOffersFor reuse one verdict as well as one
// repository snapshot. The sheet reads its statuses over game ([playCharacter]).
//
// The actor's projection is asked alongside, over the same record, for the
// attacks its statuses refuse ([actorSheet.unavailable]); a projection that
// refuses is the sheet that cannot be read, but for a weapon that will not
// compile, which blocks Attack alone.
func (m *Manager) loadActorSheet(ctx context.Context, member string, game *status.Game) actorSheet {
	record, sheet, err := m.loadAttackRecord(ctx, member, game)
	if err != nil || sheet == nil {
		return actorSheet{sheet: sheet, err: err}
	}
	loaded := actorSheet{sheet: sheet, record: record, downed: combat.IsDown(sheet)}
	projected, err := projectCharacter(ctx, member, record, game)
	switch {
	case errors.Is(err, ErrBadAttack):
		// A weapon this build cannot compile blocks Attack alone, which the
		// offer compiler finds for itself (ErrBadAttack); the rest of the
		// sheet stands.
		return loaded
	case err != nil:
		return actorSheet{err: err}
	}
	loaded.unavailable = projected.Unavailable
	return loaded
}

// refusedSwing is the actor's refusal of the attack swung from slot
// ([actorSheet.unavailable]), or nil when it is not refused.
func (a actorSheet) refusedSwing(slot character.InventorySlot) error {
	for _, refused := range a.unavailable {
		if refused.Slot == slot {
			return refused.Reason
		}
	}
	return nil
}

// buildEndTurnOffer builds the compiled EndTurn declaration from the clock
// alone. EndTurn is governed solely by its clock/turn gate; the caller has
// already ruled out NotYourTurn, so EndTurn is available here. Downed and an
// unreadable character do not reach it — it carries no sheet, no candidates,
// and no currency.
func (m *Manager) buildEndTurnOffer(session, member string) (compiledOffer, error) {
	id, variant, err := selectorIDFor(session, member, VerbEndTurn, SlotNone, nil, nil, "", "")
	if err != nil {
		return compiledOffer{}, err
	}
	return compiledOffer{
		declaration: Declaration{
			Verb:       VerbEndTurn,
			Slot:       SlotNone,
			Available:  true,
			ID:         id,
			TargetKind: TargetNone,
			Candidates: []TargetCandidate{},
		},
		verb:    VerbEndTurn,
		slot:    SlotNone,
		variant: variant,
	}, nil
}

// buildDeathSaveOffer builds the one capacity-gated explicit saving throw.
// Eligibility is checked by the root provider before this helper is called.
func (m *Manager) buildDeathSaveOffer(
	session, member string, sheet *character.Character,
) (compiledOffer, error) {
	id, variant, err := selectorIDFor(session, member, VerbDeathSave, SlotNone, nil, nil, "", "")
	if err != nil {
		return compiledOffer{}, err
	}
	return compiledOffer{
		declaration: Declaration{
			Verb: VerbDeathSave, Slot: SlotNone, Available: true, ID: id,
			DeathSave:  &DeathSaveRef{Name: "Death Saving Throw"},
			TargetKind: TargetNone, Candidates: []TargetCandidate{},
		},
		sheet: sheet, verb: VerbDeathSave, slot: SlotNone, variant: variant,
	}, nil
}

// buildMoveOffer builds the compiled Move declaration off the readied sheet.
// Move has no fixed price until a path is chosen, so Available answers only
// whether ANY step at all is still possible — one cell, five feet, the
// smallest unit this grid has — and Remaining is the actual feet left.
//
// What holds the member is read from its statuses ([characterStatuses]).
func buildMoveOffer(session, member string, sheet *character.Character, game *status.Game) (compiledOffer, error) {
	id, variant, err := selectorIDFor(session, member, VerbMove, SlotNone, nil, nil, "", "")
	if err != nil {
		return compiledOffer{}, err
	}
	left := sheet.CapacityLeft(combat.CapacityMovement)
	decl := Declaration{
		Verb:       VerbMove,
		Slot:       SlotNone,
		Remaining:  &left,
		ID:         id,
		TargetKind: TargetPath,
		Candidates: []TargetCandidate{},
	}
	// HELD (rpg-project#990): what a held effect takes away is unavailable
	// whatever the budget says, and says what holds them, in the verb's own
	// sentence.
	heldBy, err := cannotMoveOf(sheet, game)
	if err != nil {
		return compiledOffer{}, fmt.Errorf("move offer %q: %w: %v", member, ErrBadCharacter, err)
	}
	if len(heldBy) > 0 {
		refusal := &CannotMoveError{Member: member, HeldBy: heldBy}
		why := Shortfall{Reason: ShortfallHeld, Text: refusal.Error()}
		decl.Why = &why
		// Selecting it anyway is refused with the hold, not as stale.
		return compiledOffer{declaration: decl, sheet: sheet, verb: VerbMove, slot: SlotNone, variant: variant,
			unreadable: refusal}, nil
	}
	if left >= 5 {
		decl.Available = true
		return compiledOffer{declaration: decl, sheet: sheet, verb: VerbMove, slot: SlotNone, variant: variant}, nil
	}
	why := Shortfall{
		Reason:   ShortfallNoBudget,
		Currency: CurrencyMovement,
		// Needed names the smallest step this grid has (five feet, one cell)
		// rather than a specific request's cost: unlike Attack's fixed
		// action price, a walk's cost is a fact about a PATH this read is
		// never given, so "needed" can only say how much the least possible
		// move would take.
		Needed: 5,
		Left:   left,
		Text:   fmt.Sprintf("movement: %d ft left", left),
	}
	decl.Why = &why
	return compiledOffer{declaration: decl, sheet: sheet, verb: VerbMove, slot: SlotNone, variant: variant}, nil
}

// buildSpeakOffers compiles THE SOCIAL ROWS on the turn clock — Speak,
// carrying the menu of every line this speaker is offered right now
// (rpg-project#569), PRICED BY THE LINE (rpg-project#785 R5: "the check is the
// action… speaking with no check would be a free action").
//
// # Two rows, because a line has one of two prices
//
// A line that rolls a check ([encounter.Option.Checked]) is the standard
// action; a plain line costs nothing. A declaration has ONE [Slot], so one row
// cannot say both honestly: priced at the action it would refuse a greeting to
// a fighter who has swung, and priced at nothing it would offer a threat the
// actor cannot pay for. So the menu is split by price into two rows, each with
// its own candidates and its own selector (the slot is selector material):
//
//   - the FREE row, [SlotNone], carries the plain lines, and is compiled only
//     when there is one. It has no price to fall short of.
//   - the ACTION row, [SlotAction], carries the checked lines and keeps the
//     price shortfall it always had. It is compiled when there is a checked
//     line, AND when there is no line at all — so a speaker with nothing to
//     say still gets the one row that says why ([speakShortfall]).
//
// Both are the active member's alone: the turn gate is Afford's, not the
// price's (talking out of turn is a later ruling).
//
// ITS CANDIDATES ARE THE WITNESSES WITHIN REACH WHO OFFER A LINE AT THAT
// PRICE, and the direction is the point. Every other member-targeting row here
// asks who the ACTOR can see; a line only reaches somebody who can see who is
// saying it, so this asks the composition the question the verb itself will
// ask ([encounter.Encounter.Witnesses]). Of those, only the ones with a line
// for THIS speaker are candidates ([linesOffered]) — the same read the verb
// refuses by, so the row cannot offer a creature the door would turn away.
//
// THE MENU IS [Declaration.SpeakOptions]: one row per (target, line) pair,
// props included. A target with no line at a row's price is not listed on it.
//
// WITHIN REACH ONLY (rpg-project#753 R4). The menu is read within
// [InteractionReach], so a target farther off is not a row at all rather than
// an unavailable one: every candidate is available and none carries a
// ShortfallTargetOutOfReach. A far target is approached first.
func buildSpeakOffers(
	menu speakMenu, session, member string, sheet *character.Character,
) ([]compiledOffer, error) {
	menu, speechHold := menu.forSpeaker(sheet)
	plain, checked := menu.byPrice()

	var out []compiledOffer
	if len(plain.lines) > 0 {
		free, err := compileSpeakRow(plain, session, member, sheet, SlotNone, nil, speechHold)
		if err != nil {
			return nil, err
		}
		out = append(out, free)
	}
	if len(checked.lines) > 0 || len(plain.lines) == 0 {
		profile, err := speakCost(sheet)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrBadCost, err)
		}
		action, err := compileSpeakRow(checked, session, member, sheet, SlotAction, profile, speechHold)
		if err != nil {
			return nil, err
		}
		out = append(out, action)
	}
	return out, nil
}

// compileSpeakRow is one priced Speak row over one part of the menu. A nil
// profile is a row with no price: the free row, whose shortfall order skips
// the price arm ([speakShortfall]).
func compileSpeakRow(
	menu speakMenu, session, member string, sheet *character.Character,
	slot Slot, profile *combat.SpendProfile, speechHold *CannotSpeakError,
) (compiledOffer, error) {
	id, variant, err := selectorIDFor(session, member, VerbSpeak, slot, nil, nil, "", "")
	if err != nil {
		return compiledOffer{}, err
	}

	decl := Declaration{
		Verb: VerbSpeak, Slot: slot, ID: id,
		TargetKind: TargetMember, Candidates: projectCandidates(menu.targets),
		SpeakOptions:    menu.projectRows(nil),
		InteractOptions: menu.projectInteractRows(nil),
	}
	availability := speakShortfall(menu, sheet, profile, speechHold)
	decl.Why = availability.why
	decl.Available = availability.why == nil

	targets := make(map[string]targetPreflight, len(menu.targets))
	for _, candidate := range menu.targets {
		targets[candidate.member] = candidate
	}

	return compiledOffer{
		declaration: decl, sheet: sheet, targets: targets, unreadable: availability.refusal,
		verb: VerbSpeak, slot: slot, variant: variant,
	}, nil
}

// speakAvailability has no shortfall for a usable row, and carries a typed
// refusal when the reason for an unusable row has one.
type speakAvailability struct {
	why     *Shortfall
	refusal error
}

// speakShortfall is why the Speak row is not available, or the zero value when it is —
// the one place the two clocks agree about the ORDER of the three reasons.
//
// A PRICE, when there is one, comes first — a member who cannot pay could
// not say anything to anybody. THE AUDIENCE COMES BEFORE THE OPTIONS: an
// actor nobody can see and who has no prop to read is told nobody can see
// them, because the audience is the first thing missing and naming the
// second would answer a question the player has not reached yet. Otherwise a
// menu with nothing on it is [ShortfallNoOption].
//
// The speaking hold explains an empty menu, not a price the remaining
// options have to pay. A nil profile has no turn price.
func speakShortfall(
	menu speakMenu, sheet *character.Character, profile *combat.SpendProfile, speechHold *CannotSpeakError,
) speakAvailability {
	switch {
	case len(menu.lines) == 0 && speechHold != nil:
		why := heldShortfall(speechHold)
		return speakAvailability{why: &why, refusal: speechHold}
	case sheet != nil && profile != nil && !combat.CanPay(sheet, profile):
		why := shortfallForPay(sheet, profile, menu.game)
		return speakAvailability{why: &why.Shortfall, refusal: why.refusal}
	case len(menu.lines) > 0:
		return speakAvailability{}
	case len(menu.witnesses) == 0:
		why := Shortfall{Reason: ShortfallNoTargetInReach, Text: "nobody within reach can see you to be spoken to"}
		return speakAvailability{why: &why}
	default:
		why := Shortfall{Reason: ShortfallNoOption, Text: "nothing here has a line for you"}
		return speakAvailability{why: &why}
	}
}

// speakMenu is every line one speaker is offered right now, and who it can
// be said to — read ONCE per Afford.
type speakMenu struct {
	// witnesses is every creature within reach who can see the speaker,
	// minus the speaker.
	witnesses []string

	// targets is the witnesses who offer at least one line, as the row's
	// member candidates.
	targets []targetPreflight

	// lines is the menu, in target order and then authored order.
	lines []speakLine

	// game is the game the speaker's and the creatures' holds are read with.
	game *status.Game
}

// speakLine is one (target, option) pair on the menu.
type speakLine struct {
	target string
	prop   string
	option encounter.OfferedOption
}

// forSpeaker keeps prop options even when the member cannot address a creature.
// The hold only explains a row if there is nothing left to offer. What holds
// the speaker is read from its statuses over the menu's game.
func (m speakMenu) forSpeaker(sheet *character.Character) (speakMenu, *CannotSpeakError) {
	if sheet != nil {
		if heldBy, err := cannotSpeakOf(sheet, m.game); err == nil && len(heldBy) > 0 {
			props := speakMenu{witnesses: m.witnesses, game: m.game}
			for _, line := range m.lines {
				if line.prop != "" {
					props.lines = append(props.lines, line)
				}
			}
			return props, &CannotSpeakError{Member: sheet.GetID(), HeldBy: heldBy}
		}
	}
	return m, nil
}

// checkWhy marks a checked world-clock option on a row that can also hold
// plain options. On the turn clock the declaration itself carries the price.
func (l speakLine) checkWhy(checkedHold *Shortfall) *Shortfall {
	if l.option.Checked() && checkedHold != nil {
		why := *checkedHold
		return &why
	}
	return nil
}

// projectRows is the menu as the seam's exported rows. Non-nil, so a row
// with nothing on it says so with an empty list.
//
// A listed line keeps the revision the composition says; this seam never
// recomputes it. A line whose `requires` the speaker does
// not meet is not listed at all — listing it unavailable would confirm a line
// the author hid behind a fact (R9) — and a creature that cannot see the
// speaker is not a target. On the world clock a checked option can have a
// hold of its own while the plain options are still usable.
func (m speakMenu) projectRows(checkedHold *Shortfall) []SpeakOptionRow {
	out := make([]SpeakOptionRow, 0, len(m.lines))
	for _, l := range m.lines {
		if l.option.Does() {
			continue // a thing to do rides [speakMenu.projectInteractRows]
		}
		why := l.checkWhy(checkedHold)
		row := SpeakOptionRow{
			Target: l.target, Prop: l.prop,
			OptionID: l.option.ID, Line: l.option.Say,
			Available: why == nil, Why: why,
			Revision: l.option.Revision,
		}
		out = append(out, row)
	}
	return out
}

// projectInteractRows is the menu's things to do (rpg-project#959): each
// prop option whose kind is to do, as the composition offered it — the
// probe law and the revision all its own —
// in the menu's order, and nothing a line is. Nil when there are none.
func (m speakMenu) projectInteractRows(checkedHold *Shortfall) []InteractOptionRow {
	var out []InteractOptionRow
	for _, l := range m.lines {
		if !l.option.Does() {
			continue
		}
		why := l.checkWhy(checkedHold)
		row := InteractOptionRow{
			Prop: l.prop, OptionID: l.option.ID, Do: l.option.Do,
			Available: why == nil, Why: why,
			Revision: l.option.Revision,
		}
		out = append(out, row)
	}
	return out
}

// byPrice splits the menu by what a line costs (rpg-project#785 R5): the
// plain lines, which roll nothing, and the checked lines, which are the
// action. Each part keeps every witness (the shortfall's audience arm reads
// them) and the menu's game (a part's price reads the speaker's holds with
// it), and lists as targets only the creatures with a line at its price, in
// the menu's own order.
func (m speakMenu) byPrice() (plain, checked speakMenu) {
	plain.witnesses, checked.witnesses = m.witnesses, m.witnesses
	plain.game, checked.game = m.game, m.game
	plainBy := map[string]bool{}
	checkedBy := map[string]bool{}
	for _, l := range m.lines {
		if l.option.Checked() {
			checked.lines = append(checked.lines, l)
			checkedBy[l.target] = true
			continue
		}
		plain.lines = append(plain.lines, l)
		plainBy[l.target] = true
	}
	for _, t := range m.targets {
		if plainBy[t.member] {
			plain.targets = append(plain.targets, t)
		}
		if checkedBy[t.member] {
			checked.targets = append(checked.targets, t)
		}
	}
	return plain, checked
}

// InteractionReach is how near, in cells, a creature or prop must stand for
// its lines to be offered to a member and for a line said to it to be heard
// (rpg-project#753, ruling R4: "interaction is offered automatically within a
// set reach in hexes, melee to about three"). Measured by the encounter's one
// distance ([encounter.Encounter.Distance], cube hex distance on a hex grid),
// so the menu read within it ([encounter.Encounter.WithinReach]) and the door
// that refuses beyond it ([encounter.SpeakInput.Range]) cannot disagree.
//
// THE SESSION OWNS THE NUMBER; the composition has none. Every read and every
// door that measures interaction passes this constant, because the
// composition's zero means adjacent. The web mirrors it as INTERACTION_REACH.
const InteractionReach = 3

// readSpeakMenu reads the lines this member is offered by what stands WITHIN
// REACH of them ([InteractionReach], rpg-project#753 R4), through
// [linesOffered], the read the door refuses by. Nothing farther is asked
// about, so the read costs the cells within reach rather than the map.
//
// THE UNIVERSE IS [encounter.Encounter.WithinReach]: the creatures the member
// sights now and the props on a cell the member sees now, both within reach.
// A thing the member CARRIES is within reach too — a scroll in your hand is
// as near as anything gets — so the member's own held props join the props
// (WithinReach leaves them out; the door admits them).
//
// A CREATURE IS OFFERED ONLY IF IT WITNESSES THE MEMBER: a line reaches
// somebody who can see who is saying it, the question the door asks
// ([encounter.Encounter.Witnesses]). The witness test runs per creature
// within reach; a creature farther off is never asked about.
//
// PROPS ARE STILL JUDGED BY THE COMPOSITION under the probe law
// ([encounter.Encounter.PropOptionsFor]): a prop that answers ErrNoProp is
// simply not on the menu, so the offer never names a thing the door would
// refuse.
//
// A CREATURE THE COMPOSITION CANNOT ANSWER FOR FAILS THE READ rather than
// being skipped: that would mean its sight and its roster disagree about who
// is in the room, which is a defect to surface, not to paper over.
func (m *Manager) readSpeakMenu(
	ctx context.Context, enc *encounter.Encounter, data *SessionData, member string, has []encounter.HasKey,
	game *status.Game,
) (speakMenu, error) {
	near, props, err := speakUniverse(enc, member)
	if err != nil {
		return speakMenu{}, err
	}
	// game is the verb's, which a creature's hold is read with.
	witnesses, err := enc.Witnesses(encounter.MemberID(member))
	if err != nil {
		return speakMenu{}, badCostUnlessSheet(translate(err))
	}

	menu := speakMenu{
		game:      game,
		witnesses: make([]string, 0, len(near)),
		targets:   make([]targetPreflight, 0, len(near)),
	}
	positions := map[string]spatial.Position{}
	if len(near) > 0 {
		roster, err := enc.Members()
		if err != nil {
			return speakMenu{}, badCostUnlessSheet(translate(err))
		}
		positions = rosterPositions(roster)
	}
	for _, id := range near {
		// WithinReach never lists the member themselves (talking yourself
		// round is not a shenanigan), so only the witness test remains.
		if !slices.Contains(witnesses, id) {
			continue
		}
		menu.witnesses = append(menu.witnesses, string(id))
		offered, err := linesOffered(enc, member, string(id), "", has)
		if err != nil {
			return speakMenu{}, badCostUnlessSheet(err)
		}
		// A LINE IS OFFERED ONLY FROM WHERE IT MAY BE SAID (rpg-project#933,
		// R10): a whisper only from beside whom it is said to. The reach is
		// the composition's one rule ([encounter.Option.SaidWithin]), the
		// distance its one measure, so the menu never offers a line its door
		// would refuse.
		distance := enc.Distance(positions[member], positions[string(id)])
		lines := offered[:0:0]
		for _, o := range offered {
			if distance <= float64(o.SaidWithin(InteractionReach)) {
				lines = append(lines, o)
			}
		}
		if len(lines) == 0 || cannotAnswerHint(ctx, data, string(id), game) {
			continue
		}
		menu.targets = append(menu.targets, targetPreflight{member: string(id), available: true})
		for _, o := range lines {
			menu.lines = append(menu.lines, speakLine{target: string(id), option: o})
		}
	}

	for _, prop := range props {
		lines, err := linesOffered(enc, member, "", string(prop), has)
		switch {
		case errors.Is(err, ErrNoProp):
			continue
		case err != nil:
			return speakMenu{}, badCostUnlessSheet(err)
		}
		for _, o := range lines {
			menu.lines = append(menu.lines, speakLine{prop: string(prop), option: o})
		}
	}

	return menu, nil
}

// Only authored creatures carry lines. The door is the rule; the offer is a
// hint. If we cannot read this creature's hold, keep its lines in the offer
// and let the door answer when a line is tried.
func cannotAnswerHint(ctx context.Context, data *SessionData, id string, game *status.Game) bool {
	record, ok := npcSheet(data, id)
	if !ok {
		return false
	}
	held, err := monsterHeldReads(ctx, id, record, game)
	return err == nil && len(held.cannotSpeak) != 0
}

// speakUniverse is what a member may speak to from where they stand: the
// creatures and props [encounter.Encounter.WithinReach] lists within
// [InteractionReach], plus the props the member carries, sorted and without
// repeats. It is the menu's universe and the door's reach test for a prop.
func speakUniverse(enc *encounter.Encounter, member string) ([]encounter.MemberID, []encounter.PropID, error) {
	near, props, err := enc.WithinReach(encounter.MemberID(member), InteractionReach)
	if err != nil {
		return nil, nil, badCostUnlessSheet(translate(err))
	}
	held, err := enc.HeldProps(&encounter.ViewInput{Member: encounter.MemberID(member)})
	if err != nil {
		return nil, nil, badCostUnlessSheet(translate(err))
	}
	props = append(props, held...)
	slices.Sort(props)

	return near, slices.Compact(props), nil
}

// blockedCompiledOffer is the compiledOffer shape every early per-verb
// blocker emits: an empty selector ID, no AttackRef, an empty candidate
// slice, and the fixed target kind for the verb. It carries no selector
// material — a blocker has not compiled an offer — so it is skipped by the
// collision guard.
func blockedCompiledOffer(verb Verb, kind TargetKind, why Shortfall) compiledOffer {
	return compiledOffer{
		declaration: blockedDeclaration(verb, kind, why),
	}
}

// excludeWorldNPCs drops any holding whose subject is a KindWorld member —
// Attack's own candidate-universe gate, since buildTargetPreflight itself
// has none. A subject missing from kinds (an internal inconsistency
// buildTargetPreflight's own fail-closed law would catch downstream) is
// left in rather than silently dropped here; this function's only job is
// the one exclusion it is named for.
func excludeWorldNPCs(holdings []perception.Holding, kinds map[string]MemberKind) []perception.Holding {
	out := make([]perception.Holding, 0, len(holdings))
	for _, h := range holdings {
		if kinds[string(h.Subject)] == KindWorld {
			continue
		}
		out = append(out, h)
	}
	return out
}

// buildTargetPreflight enumerates the ruled candidate universe for one
// compiled Attack: every currently-sustained holding except the actor,
// exactly once, sorted by member ID. Stale memories (Current false) and
// the actor are excluded. A live candidate whose position is missing from the
// roster is an internal inconsistency this read fails closed on rather than
// silently omitting.
//
// Each candidate's availability is the target-specific reach gate,
// independent of the declaration's global turn/economy gate: in range
// carries available true, out of range carries available false with a
// ShortfallTargetOutOfReach why. The declaration-level NoTargetInReach
// reason is decided by the caller from whether any candidate is available,
// not here.
func buildTargetPreflight(
	enc *encounter.Encounter,
	positions map[string]spatial.Position,
	holdings []perception.Holding,
	member string,
	maxRangeFeet int,
) ([]targetPreflight, error) {
	// Collect the live candidate universe first, sorted by member ID so the
	// projection is deterministic regardless of holding iteration order.
	candidateIDs := make([]string, 0, len(holdings))
	for _, h := range holdings {
		subject := string(h.Subject)
		// SIGHT, named. This loop applies no roster filter of its own, so
		// it is the one place a holding from another channel would reach
		// the candidate universe unchallenged. Targeting is a sight
		// question; something merely heard is not a target.
		if subject == member || !h.CurrentOn(perception.Sight) {
			continue
		}
		candidateIDs = append(candidateIDs, subject)
	}
	sort.Strings(candidateIDs)

	from, ok := positions[member]
	if !ok {
		// The actor's own position is missing: this is an internal
		// inconsistency the same law applies to — a live candidate without a
		// position fails closed, and so does the actor the candidates are
		// measured from.
		return nil, fmt.Errorf("attack offers: actor %q has no position in the roster", member)
	}

	out := make([]targetPreflight, 0, len(candidateIDs))
	for _, id := range candidateIDs {
		to, ok := positions[id]
		if !ok {
			// A live candidate the encounter no longer places is never
			// silently omitted: it fails the read so the inconsistency is
			// surfaced rather than hidden as a missing row.
			return nil, fmt.Errorf("attack offers: live candidate %q has no position in the roster", id)
		}
		if inRange(enc, from, to, maxRangeFeet) {
			out = append(out, targetPreflight{member: id, available: true})
			continue
		}
		why := Shortfall{Reason: ShortfallTargetOutOfReach, Text: "target out of reach"}
		out = append(out, targetPreflight{member: id, available: false, why: &why})
	}
	return out, nil
}

func filterAttackTargets(
	ctx context.Context, candidates []targetPreflight, cast []resolution.Participant, game *status.Game,
) ([]targetPreflight, error) {
	participation, err := resolution.Participation(ctx, &resolution.ParticipationInput{Participants: cast, Game: game})
	if err != nil {
		return nil, fmt.Errorf("attack target participation: %w", translateResolution(err))
	}
	eligible := make(map[string]bool, len(participation.Members))
	known := make(map[string]bool, len(participation.Members))
	for _, member := range participation.Members {
		known[member.Member] = true
		eligible[member.Member] = member.Participation.AttackTarget
	}

	out := make([]targetPreflight, 0, len(candidates))
	for _, candidate := range candidates {
		// A missing raw cast record remains so the existing Unreadable path can
		// explain it. Only an authoritative provider answer may omit a target.
		if known[candidate.member] && !eligible[candidate.member] {
			continue
		}
		out = append(out, candidate)
	}
	return out, nil
}

func cloneTargetPreflights(in []targetPreflight) []targetPreflight {
	out := make([]targetPreflight, len(in))
	for i, candidate := range in {
		out[i] = candidate
		if candidate.why != nil {
			why := *candidate.why
			out[i].why = &why
		}
		if candidate.approach != nil {
			cell := *candidate.approach
			out[i].approach = &cell
		}
	}
	return out
}

// projectCandidates copies the internal preflight slice into the public
// candidate slice, preserving the sorted order buildTargetPreflight fixed.
func projectCandidates(candidates []targetPreflight) []TargetCandidate {
	out := make([]TargetCandidate, 0, len(candidates))
	for _, c := range candidates {
		var why *Shortfall
		if c.why != nil {
			copied := *c.why
			why = &copied
		}
		var approach *spatial.Position
		if c.approach != nil {
			cell := *c.approach
			approach = &cell
		}
		out = append(out, TargetCandidate{
			Member:    c.member,
			Available: c.available,
			Why:       why,
			Approach:  approach,
		})
	}
	return out
}

// selectCompiledOffer returns the one current, available offer named by an
// echoed selector. Empty IDs are invalid input; every other miss — unknown ID,
// wrong verb, collision-shaped ambiguity, or an offer whose current global gate
// is false — is stale current-world state.
func selectCompiledOffer(offers []compiledOffer, verb Verb, id string) (compiledOffer, error) {
	if id == "" {
		return compiledOffer{}, ErrNoDeclarationID
	}

	var selected *compiledOffer
	for i := range offers {
		if offers[i].verb != verb || offers[i].declaration.ID != id {
			continue
		}
		if selected != nil {
			return compiledOffer{}, ErrStaleDeclaration
		}
		selected = &offers[i]
	}
	if selected == nil {
		// A blocker has no selector to echo, so a conflict is found by its
		// verb: the attacker's competing offers refuse the verb by name.
		for i := range offers {
			if offers[i].declaration.Verb == verb && errors.Is(offers[i].unreadable, ErrConflictingOffers) {
				return compiledOffer{}, offers[i].unreadable
			}
		}
	}
	if selected != nil && !selected.declaration.Available && selected.unreadable != nil {
		return compiledOffer{}, selected.unreadable
	}
	if selected == nil || !selected.declaration.Available {
		return compiledOffer{}, ErrStaleDeclaration
	}
	return *selected, nil
}

// selectorIDFor computes both the declaration selector ID and the canonical
// selector-variant bytes for one compiled offer. The variant is kept on the
// compiledOffer so the collision guard can compare offers by selector
// material rather than candidate state. For Move and EndTurn the variant is
// a sealed string; for Attack it is the marshaled, validated definition.
func selectorIDFor(
	session, member string, verb Verb, slot Slot,
	attack, cast *combatActions.Definition, ability, window string,
) (id string, variant json.RawMessage, err error) {
	variant, err = selectorVariant(verb, attack, cast, ability, window)
	if err != nil {
		return "", nil, err
	}
	variant, err = canonicalSelectorVariant(variant)
	if err != nil {
		return "", nil, err
	}
	id, err = declarationID(declarationIDInput{
		Session: session,
		Member:  member,
		Verb:    verb,
		Slot:    slot,
		Attack:  attack,
		Cast:    cast,
		Ability: ability,
		Window:  window,
	})
	if err != nil {
		return "", nil, err
	}
	return id, variant, nil
}

// guardOfferCollisions runs the compiled offers with non-empty selector IDs
// through the collision guard. Blockers carry empty IDs and are skipped —
// they are distinct by verb by construction and hold no selector material.
// Two non-identical compiled offers sharing an ID fail closed as an internal
// provider defect; a recurring offer (same selector material) is not a
// collision.
func guardOfferCollisions(offers []compiledOffer) error {
	idx := newIndexCompiledOffers(
		func(o compiledOffer) (string, error) { return o.declaration.ID, nil },
		offerSelectorEqual,
	)
	for _, o := range offers {
		if o.declaration.ID == "" {
			continue
		}
		if err := idx.add(o); err != nil {
			return err
		}
	}
	return nil
}

// offerSelectorEqual reports whether two compiled offers share selector
// material — verb, slot, and the RFC 8785 canonical variant bytes the
// declaration ID is derived from. Candidate and raw-cast state are deliberately
// excluded: two offers with the same selector but different current world data
// are the same offer recurring, not a collision.
func offerSelectorEqual(a, b compiledOffer) bool {
	if a.verb != b.verb || a.slot != b.slot {
		return false
	}
	aVariant, err := canonicalSelectorVariant(a.variant)
	if err != nil {
		return false
	}
	bVariant, err := canonicalSelectorVariant(b.variant)
	if err != nil {
		return false
	}
	return bytes.Equal(aVariant, bVariant)
}

// verbRank orders declarations in the deterministic output order the seam
// promises: Attack, Move, Activate, Cast, Speak, Death Save,
// then EndTurn — the order a turn panel renders its controls. Assertions may rely on
// this order; it never depends on candidate state.
func verbRank(v Verb) int {
	switch v {
	case VerbAttack:
		return 0
	case VerbMove:
		return 1
	case VerbActivate:
		return 2
	// CAST SITS BESIDE ACTIVATE, after it, because a panel draws the things
	// the character carries before the things they know: both are lists of
	// named rows a player scans, and the swing and the walk come first.
	case VerbCast:
		return 3
	// SPEAK SITS WITH THE SWING, after the lists, in the slot Intimidate
	// held: it is a turn's own control like Attack and Move, aimed at
	// somebody in the room, and a panel draws the things you DO to a creature
	// near each other. It replaced Intimidate and Persuade (rpg-project#569),
	// so the rank it holds is the first of theirs and the panel does not
	// reorder around it.
	case VerbSpeak:
		return 4
	case VerbDeathSave:
		return 6
	case VerbEndTurn:
		return 7
	// REACT IS LAST, and it is the only row that can appear on a turn that is
	// not the member's own. A panel draws the turn's controls first and the
	// question underneath them, because the question is the thing that is
	// about to change and the controls are the thing that is greyed out.
	case VerbReact:
		return 8
	default:
		return 8
	}
}

// sortDeclarations orders the projected declarations by the seam's
// documented verb rank, so [Manager.Afford]'s output is deterministic
// regardless of the build order compileOffersFor happens to use.
func sortDeclarations(decls []Declaration) {
	sort.SliceStable(decls, func(i, j int) bool {
		if verbRank(decls[i].Verb) != verbRank(decls[j].Verb) {
			return verbRank(decls[i].Verb) < verbRank(decls[j].Verb)
		}
		// Main-hand and banked swings precede a bonus-action attack. Slot is
		// authored on each declaration, so this order is a server fact
		// rather than the order two builders happened to append their rows.
		if decls[i].Verb == VerbAttack && decls[i].Slot != decls[j].Slot {
			return attackSlotRank(decls[i].Slot) < attackSlotRank(decls[j].Slot)
		}
		// Activate rows sort by the ability ref the character carries.
		if decls[i].Ability != nil && decls[j].Ability != nil {
			return abilityRowLess(decls[i].Ability, decls[j].Ability)
		}
		// Cast rows sort by the spell ref, the same within-verb tiebreak and
		// for the same reason: one verb, several rows, and the panel's order
		// should be a fact about the character rather than about the order
		// two slices happened to be concatenated in.
		if decls[i].Spell != nil && decls[j].Spell != nil {
			return decls[i].Spell.Ref < decls[j].Spell.Ref
		}
		return false
	})
}

func attackSlotRank(slot Slot) int {
	switch slot {
	case SlotAction:
		return 0
	case SlotNone:
		return 1
	case SlotBonus:
		return 2
	case SlotReaction:
		return 3
	default:
		return 4
	}
}

// cannotMoveOf is what takes moving away from the character, by name, in
// the order held, from its statuses. Empty when it may move.
func cannotMoveOf(sheet *character.Character, game *status.Game) ([]string, error) {
	read, err := characterStatuses(sheet, game)
	if err != nil {
		return nil, err
	}
	return read.heldReads().cannotMove, nil
}

// cannotSpeakOf is what takes speaking away from the character, by name, in
// the order held, read as [cannotMoveOf] reads moving.
func cannotSpeakOf(sheet *character.Character, game *status.Game) ([]string, error) {
	read, err := characterStatuses(sheet, game)
	if err != nil {
		return nil, err
	}
	return read.heldReads().cannotSpeak, nil
}

// grantedAttack is how the rulebook prices and assembles one granted attack
// capacity's definition. Errors from either are the rulebook's refusal:
// [ErrBadCost] for the price, [ErrBadAttack] for the definition.
type grantedAttack struct {
	cost     func(*character.Character) (*combat.SpendProfile, error)
	assemble func(*character.Character, *combat.SpendProfile) (combatActions.Definition, error)
}

// grantedSwingPrice is a granted attack's price: the main swing's payer and
// turn, at the definition's own cost.
func grantedSwingPrice(main *swingPrice, definition combatActions.Definition) *swingPrice {
	return &swingPrice{
		cost: &resolution.Cost{
			PayerID: main.cost.PayerID,
			Profile: combatActions.CloneSpendProfile(definition.Cost),
			Turn:    main.cost.Turn,
		},
		payer: main.payer,
	}
}
