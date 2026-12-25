// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"sort"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// buildCastOffers compiles one offer per cantrip or leveled spell this member
// knows AND this build can actually cast.
//
// # A known ref with no cast profile mints no row
//
// The sheet's known cantrip and spell lists are what the character CHOSE;
// [spells.CastDefinition] is what this build can DO with each entry. The
// intersection is the row list, and a
// nil answer is skipped rather than turned into a disabled row — fail closed
// (design R9). A row that resolved to nothing would be the lie; a missing row
// is the truth, and the consequence is real: a bard who chose Mage Hand and
// Light is offered no Cast at all.
//
// This is the one place at this seam where an offer can be absent for a reason
// that is not about the turn. Every other verb keeps its row and explains
// itself, because every other verb's absence would be about budget or reach —
// facts that change as the turn goes on. "This build cannot cast Mage Hand"
// never changes, and a permanently disabled row is a menu item that is not a
// choice.
//
// # It compiles and projects the provider price, unlike buildActivationOffers
//
// An activation projects an answer the rulebook already assembled. A cast reads
// its bounds, price, range and effects from the complete rulebook definition,
// with only the caster-specific save DC supplied. So this compiles the same way
// Attack does — a complete priced [combatActions.Definition] whose serialized
// form IS the selector — with the caster's own save DC written into the gate
// before the hash, so a DC that moved makes the offer stale rather than making
// the click resolve against numbers the player never saw.
//
// Healing and stabilization use resolution's distinct eligibility and reach
// answers over known creatures, including the caster. Other creature casts retain
// their attack preflight. The seam does not infer recovery eligibility from it.
func (m *Manager) buildCastOffers(
	ctx context.Context,
	enc *encounter.Encounter,
	session, member, spellTurn string,
	sheet *character.Character,
	roster []encounter.Member,
	positions map[string]spatial.Position,
	holdings []perception.Holding,
	participants []resolution.Participant,
	dependencyFailures []resolutionDependencyFailure,
	game *status.Game,
) ([]compiledOffer, error) {
	known := append(sheet.KnownCantrips(), sheet.KnownSpells()...)
	if len(known) == 0 {
		return nil, nil
	}

	offers := make([]compiledOffer, 0, len(known))
	for _, ref := range known {
		if ref == nil {
			// Fail closed, exactly as buildActivationOffers does for a
			// nameless ability. A spell with no ref cannot be selected,
			// echoed back or executed, and dropping it quietly would leave a
			// button missing from a panel with no trace of why.
			return nil, fmt.Errorf("member %q knows a spell with no ref: %w", member, ErrBadCharacter)
		}

		definition := sheet.CastDefinition(spells.Spell(ref.ID))
		if definition == nil {
			// R9: this build has no cast content for the ref. Not an error,
			// and not a row.
			continue
		}
		if definition.Cast == nil {
			// A cast definition without a cast profile is a content defect
			// the door must not carry: the target rule and the range below
			// are read off it, and a nil here would compile a row nothing
			// could aim.
			return nil, fmt.Errorf("member %q: spell %q compiled no cast profile: %w",
				member, ref.String(), ErrBadCharacter)
		}
		offer, err := m.compileCastOffer(ctx, &compileCastOfferInput{
			Encounter: enc, SessionID: session, Member: member, Sheet: sheet, SpellTurn: spellTurn,
			Definition: *definition, Roster: roster, Positions: positions, Holdings: holdings,
			Participants: participants, DependencyFailures: dependencyFailures, Game: game,
		})
		if err != nil {
			return nil, err
		}
		offers = append(offers, offer)
	}

	// Sorted by the spell's ref rather than by the order the sheet happens to
	// hold the choices in — the same within-verb tiebreak activations keep,
	// for the same reason: the panel's order is a fact about the character.
	sortCastOffers(offers)
	return offers, nil
}

// compileCastOfferInput carries one compiled and priced spell into the
// shared declaration compiler.
type compileCastOfferInput struct {
	Encounter          *encounter.Encounter
	SessionID          string
	SpellTurn          string
	Member             string
	Sheet              *character.Character
	Definition         combatActions.Definition
	Roster             []encounter.Member
	Positions          map[string]spatial.Position
	Holdings           []perception.Holding
	Participants       []resolution.Participant
	DependencyFailures []resolutionDependencyFailure
	// Game is the session's game of statuses, which the target questions
	// load the participants' held statuses from.
	Game *status.Game
}

// spellTurnIdentity scopes the active turn to its table and world. The active
// member distinguishes turns in the same round; combat exit clears the sheet's
// spell history before another fight can reuse a round number. Offers and the
// resolution payment door must use the same identity across repository reloads.
func spellTurnIdentity(sessionID, encounterID string, clock *encounter.ClockOfOutput) string {
	return fmt.Sprintf("%q/%q/%d/%q", sessionID, encounterID, clock.Round, clock.Active)
}

// compileCastOffer applies the shared budget, dependency, candidate, selector
// and projection rules to one spell — the cast twin of compileAttackOffer,
// over a candidate universe the profile's own target rule chooses.
func (m *Manager) compileCastOffer(
	ctx context.Context, input *compileCastOfferInput,
) (compiledOffer, error) {
	definition := input.Definition
	profile := definition.Cast
	slot := slotOf(definition.Cost)

	if profile.Casting == nil {
		return compiledOffer{}, fmt.Errorf("spell %q has no casting metadata: %w", definition.Ref.String(), ErrBadCast)
	}
	paymentErr := input.Sheet.CanPaySpell(character.SpellPayment{
		Turn: input.SpellTurn, Casting: *profile.Casting, Price: definition.Cost,
	})
	budgetOK := paymentErr == nil
	var budgetWhy *Shortfall
	var budgetRefusal error
	if !budgetOK {
		shortfall := shortfallForPay(input.Sheet, definition.Cost, input.Game)
		if errors.Is(paymentErr, combat.ErrBonusActionSpell) {
			shortfall = payShortfall{Shortfall: Shortfall{Reason: ShortfallUnavailable, Text: paymentErr.Error()}}
		} else if combat.CanPay(input.Sheet, definition.Cost) {
			return compiledOffer{}, fmt.Errorf("spell %q: %w: %v", definition.Ref.String(), ErrBadCost, paymentErr)
		}
		budgetWhy, budgetRefusal = &shortfall.Shortfall, shortfall.refusal
	}

	id, variant, err := selectorIDFor(
		input.SessionID, input.Member, VerbCast, slot, nil, &definition, "", "",
	)
	if err != nil {
		return compiledOffer{}, err
	}
	spellRef := SpellRef{Ref: definition.Ref.String(), Name: definition.Name}
	if profile.Target == combatActions.CastTargetKnownCreature {
		id, variant, err = knownCastSelector(input, slot, variant, m.staleTargetPolicy)
		if err != nil {
			return compiledOffer{}, err
		}
	}
	cost, err := castCostComponents(definition.Cost)
	if err != nil {
		return compiledOffer{}, err
	}

	// A SELF-TARGETED CAST PROMPTS FOR NOBODY, and carries no candidates
	// rather than an empty universe that reads as "nobody is reachable" — the
	// same collapse targetKindOfAbility makes for an ability that selects
	// nobody.
	if profile.Target == combatActions.CastTargetSelf {
		declaration := Declaration{
			Verb: VerbCast, Slot: slot, Available: budgetOK, Why: budgetWhy, ID: id,
			Spell: &spellRef, TargetKind: TargetNone, Candidates: []TargetCandidate{},
			MinTargets: profile.MinTargets, MaxTargets: profile.MaxTargets,
			Options: castOptions(profile), Cost: cost,
		}
		return compiledOffer{
			declaration: declaration, spell: &definition, sheet: input.Sheet,
			cast: input.Participants, verb: VerbCast, slot: slot, variant: variant, unreadable: budgetRefusal,
		}, nil
	}

	// AN AREA CAST PROMPTS FOR NOBODY EITHER, and takes its own arm rather than
	// falling into either of the two above.
	//
	// Not the self arm, because TargetKind would then say "this lands on you"
	// about a spell that lands on everyone but. Not the targeted arm below,
	// because that one refuses the whole declaration when nothing is in reach
	// (ShortfallNoTargetInReach) — correct when a player must pick somebody,
	// and wrong here: casting a thunderclap in an empty room is legal, spends
	// the action, and catches nobody, which the beat reports honestly.
	//
	// So availability is the budget alone. The footprint below is copied only
	// for presentation: there is deliberately no "your footprint is empty"
	// verdict and no covered-cell/member preview. A derived cast has no candidate
	// list by construction, because a candidate is something you may CHOOSE and
	// nobody chooses these.
	if profile.Target == combatActions.CastTargetArea {
		declaration := Declaration{
			Verb: VerbCast, Slot: slot, Available: budgetOK, Why: budgetWhy, ID: id,
			Spell: &spellRef, TargetKind: areaTargetKind(profile.Area), Candidates: []TargetCandidate{},
			MinTargets: profile.MinTargets, MaxTargets: profile.MaxTargets,
			Options: castOptions(profile), Cost: cost, Footprint: castFootprint(profile.Area),
		}
		return compiledOffer{
			declaration: declaration, spell: &definition, sheet: input.Sheet,
			cast: input.Participants, verb: VerbCast, slot: slot, variant: variant, unreadable: budgetRefusal,
		}, nil
	}

	// The profile chooses physical touch or the established sight/range path.
	// Both use provider eligibility; world NPCs have no healable sheet.
	var candidates []targetPreflight
	if profile.Target == combatActions.CastTargetKnownCreature && m.staleTargetPolicy == "" {
		return compiledOffer{
			declaration: Declaration{Verb: VerbCast, Slot: slot, ID: id, Spell: &spellRef,
				TargetKind: TargetMember, Candidates: []TargetCandidate{}, MinTargets: profile.MinTargets, MaxTargets: profile.MaxTargets,
				Cost: cost, Why: &Shortfall{Reason: ShortfallUnavailable, Text: missingStaleTargetPolicy}},
			spell: &definition, sheet: input.Sheet, cast: input.Participants, verb: VerbCast, slot: slot, variant: variant,
		}, nil
	}
	if profile.Target == combatActions.CastTargetKnownCreature {
		candidates, err = knownCastCandidates(ctx, input, m.staleTargetPolicy)
	} else if profile.Healing != nil || profile.Stabilize {
		candidates, err = recoveryCandidates(ctx, input)
	} else {
		candidates, err = m.targetPreflight(
			input.Encounter, input.Positions,
			excludeWorldNPCs(input.Holdings, rosterKinds(input.Roster)),
			input.Member, profile.RangeFeet,
		)
		if err != nil {
			return compiledOffer{}, err
		}
		if profile.Target == combatActions.CastTargetTouch {
			// buildTargetPreflight excludes the caster from its own candidate
			// universe by design (offers.go: "A world NPC is never an attack
			// candidate" sits beside the same exclusion for the actor) —
			// correct for an Attack offer, wrong for a touch cast, where self
			// is a legal recipient by the profile's own design (CastTargetSelf
			// is a no-picker mode and cannot stand for "choose yourself among
			// others" — Guidance/Resistance/Cure Wounds's own doc comments).
			// Filtered IN at this call site rather than widening
			// targetPreflightFunc's signature, offers.go's own precedent for
			// exactly this kind of per-caller adjustment (see its comment on
			// filtering world NPCs out, the mirror case).
			candidates = append(candidates, targetPreflight{member: input.Member, available: true})
			sort.Slice(candidates, func(i, j int) bool { return candidates[i].member < candidates[j].member })
		}
		candidates, err = filterAttackTargets(ctx, candidates, input.Participants, input.Game)
		if err != nil {
			return compiledOffer{}, err
		}
	}
	if err != nil {
		return compiledOffer{}, err
	}

	// Dependency failures annotate this offer's own working copy: two spells
	// share the same preflight facts and must not share the mutable
	// annotations, exactly as two Attack variants must not.
	candidates = cloneTargetPreflights(candidates)
	if len(profile.RecipientBlockedBy) > 0 {
		eligibility, err := resolution.CastRecipientEligibility(profile, input.Participants)
		if err != nil {
			return compiledOffer{}, translateResolution(err)
		}
		for i := range candidates {
			if !eligibility[candidates[i].member] {
				candidates[i].available = false
				candidates[i].why = &Shortfall{Reason: ShortfallUnavailable, Text: "Target cannot receive this spell while its cooldown is active"}
			}
		}
	}
	if err := refuseHeldGivings(candidates, profile, input.Participants, input.Game); err != nil {
		return compiledOffer{}, err
	}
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

	// The same precedence Attack keeps: an unreadable dependency outranks a
	// budget refusal, which outranks "nobody in range", and no-one-in-range
	// does not erase the rows.
	anyReachable := anyAvailable(candidates)
	available := dependencyWhy == nil && budgetOK && anyReachable
	var why *Shortfall
	switch {
	case dependencyWhy != nil:
		why = dependencyWhy
	case !budgetOK:
		why, unreadable = budgetWhy, budgetRefusal
	case !anyReachable:
		noTarget := Shortfall{Reason: ShortfallNoTargetInReach, Text: "no target in range"}
		why = &noTarget
	}

	targets := make(map[string]targetPreflight, len(candidates))
	for _, candidate := range candidates {
		targets[candidate.member] = candidate
	}

	return compiledOffer{
		declaration: Declaration{
			Verb: VerbCast, Slot: slot, Available: available, Why: why, ID: id,
			Spell: &spellRef, TargetKind: TargetMember, Candidates: projectCandidates(candidates),
			MinTargets: profile.MinTargets, MaxTargets: profile.MaxTargets,
			Options: castOptions(profile), Cost: cost,
		},
		spell: &definition, targets: targets, refusedTargets: refusedTargetsOf(candidates), sheet: input.Sheet,
		cast: input.Participants, verb: VerbCast, slot: slot, variant: variant,
		unreadable: unreadable,
	}, nil
}

// refuseHeldGivings marks, ahead of the cast, each available candidate the
// rules refuse every giving the spell would make to it, because the
// candidate already holds what it gives ([status.Game.RefusesGiving]):
// "already guided". The candidate is unavailable in the rules' words and
// keeps the refusal ([targetPreflight].refused), so a cast naming only
// such holders is refused in those words with nothing spent. The session
// asks and repeats; the rule, and the cast that names a holder beside one
// who is not (the holder is skipped), are resolution's.
//
// Only a sheet read from its statuses ([readsStatuses]) is asked: a sheet
// read from its conditions, or a game that is not live, refuses nothing
// here. Errors: [status.Game.RefusesGiving]'s.
func refuseHeldGivings(
	candidates []targetPreflight, profile *combatActions.CastProfile, cast []resolution.Participant, game *status.Game,
) error {
	if game == nil {
		return nil
	}
	var gives []string
	for _, effect := range profile.Effects {
		if effect.Recipient == combatActions.CastRecipientTarget && effect.Status.ID != "" {
			gives = append(gives, effect.Status.ID)
		}
	}
	if len(gives) == 0 {
		return nil
	}
	for i := range candidates {
		if !candidates[i].available {
			continue
		}
		held, ok := heldStatusesOf(cast, candidates[i].member, game)
		if !ok {
			continue
		}
		said := ""
		refusedAll := true
		for _, id := range gives {
			words, refuses, err := game.RefusesGiving(held, id)
			if err != nil {
				return fmt.Errorf("cast offer: target %q: %w", candidates[i].member, err)
			}
			if !refuses {
				refusedAll = false
				break
			}
			if said == "" {
				said = words
			}
		}
		if !refusedAll {
			continue
		}
		why := Shortfall{Reason: ShortfallUnavailable, Text: said}
		candidates[i].available = false
		candidates[i].why = &why
		candidates[i].refused = &CannotActivateError{Reason: said,
			cause: fmt.Errorf("%w: %s", resolution.ErrSecondGivingRefused, said)}
	}
	return nil
}

// heldStatusesOf is the statuses a member of cast holds, and whether its
// sheet is read from them ([readsStatuses]); false for a member the cast
// does not carry or one read from its conditions.
func heldStatusesOf(cast []resolution.Participant, member string, game *status.Game) ([]status.Data, bool) {
	for _, p := range cast {
		if p.ID() != member {
			continue
		}
		switch {
		case p.Character != nil:
			return p.Character.Statuses, readsStatuses(game, len(p.Character.Conditions) > 0)
		case p.Monster != nil:
			return p.Monster.Statuses, readsStatuses(game, len(p.Monster.Conditions) > 0)
		}
	}
	return nil, false
}

// castFootprint projects provider-authored area presentation onto the seam's
// own S2-safe twin. Definition validation has already established the closed
// shape/origin pair and positive size before this is called; copying it here
// deliberately adds no second validation or spell-specific mapping table.
func castFootprint(area *combatActions.CastArea) *Footprint {
	if area == nil {
		return nil
	}
	return &Footprint{
		Shape:    FootprintShape(area.Footprint.Shape),
		SizeFeet: area.Footprint.SizeFeet,
		Origin:   FootprintOrigin(area.Footprint.Origin),
	}
}

// castOptions projects the content's menu onto the seam's own twin, in the
// content's order. That order is the only one there is: a picker draws the
// words in the order the spell authored them, and sorting them here would
// invent a ranking no one wrote down.
//
// A fresh slice per row rather than the profile's own, for the reason every
// offer clones its candidate annotations: two compiled rows share the same
// catalog definition and must not share a slice header into it.
func castOptions(profile *combatActions.CastProfile) []CastOption {
	if len(profile.Options) == 0 {
		// Nil, which the omitempty tag on Declaration.Options renders exactly
		// as an empty slice would — the two are the same answer on the wire,
		// and an earlier version of this comment claimed a distinction the
		// encoding does not make. Returning nil allocates nothing for the many
		// rows that offer no choice.
		return nil
	}
	out := make([]CastOption, 0, len(profile.Options))
	for _, option := range profile.Options {
		out = append(out, CastOption{ID: option.ID, Label: option.Label, Description: option.Description})
	}
	return out
}

// castCostComponents projects the executable slot and pool price without
// exposing private pool keys. Pool labels come from the rulebook catalog; an
// unknown key is refused rather than displayed as persistence bytes.
func castCostComponents(profile *combat.SpendProfile) ([]CostComponent, error) {
	if profile == nil {
		return []CostComponent{}, nil
	}
	if len(profile.Capacity) != 0 {
		return nil, fmt.Errorf("%w: cast price contains unprojectable capacity", ErrBadCost)
	}

	out := make([]CostComponent, 0, len(profile.Slots)+len(profile.Pools))
	for _, entry := range []struct {
		key      coreCombat.ActionType
		currency Currency
	}{
		{coreCombat.ActionStandard, CurrencyAction},
		{coreCombat.ActionBonus, CurrencyBonus},
		{coreCombat.ActionReaction, CurrencyReaction},
	} {
		if needed := profile.Slots[entry.key]; needed > 0 {
			out = append(out, CostComponent{Currency: entry.currency, Needed: needed})
		}
	}

	keys := make([]coreResources.ResourceKey, 0, len(profile.Pools))
	for key := range profile.Pools {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, key := range keys {
		needed := profile.Pools[key]
		if needed <= 0 {
			continue
		}
		label, ok := resources.DisplayName(key)
		if !ok {
			return nil, fmt.Errorf("%w: cast price pool has no provider display name", ErrBadCost)
		}
		out = append(out, CostComponent{
			Currency: CurrencyCharges, Needed: needed, Label: label,
		})
	}
	return out, nil
}

// sortCastOffers orders compiled Cast rows by the spell's ref. Ranking across
// verbs is sortDeclarations' job and stays there; this is the within-verb
// tiebreak verb ranking alone cannot provide now that one verb has two rows.
func sortCastOffers(offers []compiledOffer) {
	sort.SliceStable(offers, func(i, j int) bool {
		return offers[i].declaration.Spell.Ref < offers[j].declaration.Spell.Ref
	})
}

// areaTargetKind is which of the two derived shapes this area cast is: one
// settled by the profile alone, or one the caster has to point.
//
// THE ORIGIN IS THE WHOLE QUESTION, and it is the CONTENT's answer rather than
// this seam's. An area anchored on the caster's own edge has a direction and
// nothing in the profile supplies it; every other origin this build knows
// hangs off the caster's cell and is complete the moment it is compiled.
//
// A profile with no area at all falls to [TargetArea], which is what it was
// before this function existed. It is not a case worth an arm: CastProfile's
// own Validate binds the target rule and the shape together, deriveAreaMembers
// refuses the same content at the door, and a shape-less area cast that
// prompted for a cell would ask the player to aim nothing.
func areaTargetKind(area *combatActions.CastArea) TargetKind {
	if area != nil && (area.Footprint.Shape == combatActions.AreaTriangle ||
		area.Footprint.Origin == combatActions.AreaOriginCasterEdge || area.Footprint.Origin == combatActions.AreaOriginPoint) {
		return TargetCell
	}
	return TargetArea
}

// recoveryCandidates projects healing or stabilization provider answers over
// known creatures, including the caster. The provider distinguishes touch from
// ranged sight requirements and supplies the appropriate recipient eligibility.
func recoveryCandidates(ctx context.Context, input *compileCastOfferInput) ([]targetPreflight, error) {
	ids := []string{input.Member}
	seen := map[string]bool{input.Member: true}
	for _, holding := range excludeWorldNPCs(input.Holdings, rosterKinds(input.Roster)) {
		id := string(holding.Subject)
		if _, present := input.Positions[id]; present && !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	sort.Strings(ids)
	room, err := input.Encounter.Canvas()
	if err != nil {
		return nil, err
	}
	targets := resolution.HealingTargetsInput{Room: room, CasterID: input.Member, Candidates: ids, Participants: input.Participants,
		Game: input.Game}
	var answers map[string]bool
	if input.Definition.Cast.Stabilize {
		answers, err = resolution.StabilizationTargets(ctx, &resolution.StabilizationTargetsInput{
			Room: room, CasterID: input.Member, Candidates: ids, Participants: input.Participants, Game: input.Game,
		})
	} else if input.Definition.Cast.Target == combatActions.CastTargetTouch {
		answers, err = resolution.HealingTargets(ctx, &targets)
	} else {
		answers, err = resolution.RangedHealingTargets(ctx, &resolution.RangedHealingTargetsInput{
			HealingTargetsInput: targets, Encounter: input.Encounter, RangeFeet: input.Definition.Cast.RangeFeet,
		})
	}
	if err != nil {
		return nil, translateResolution(err)
	}
	out := make([]targetPreflight, 0, len(answers))
	for _, id := range ids {
		reachable, eligible := answers[id]
		if !eligible {
			continue
		}
		candidate := targetPreflight{member: id, available: reachable}
		if !reachable {
			candidate.why = &Shortfall{Reason: ShortfallTargetOutOfReach, Text: "Target is not within touch"}
			if input.Definition.Cast.Target != combatActions.CastTargetTouch {
				candidate.why.Text = "Target is not within sight and range"
			}
		}
		out = append(out, candidate)
	}
	return out, nil
}
