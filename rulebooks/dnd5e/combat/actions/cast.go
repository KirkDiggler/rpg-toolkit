// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// CastTargetRule names the targeting contract a cast's consumer must enforce.
type CastTargetRule string

const (
	// CastTargetTouch selects one creature, including the caster, within touch.
	CastTargetTouch CastTargetRule = "touch"
	// CastTargetSelf is a cast with no target but the caster.
	CastTargetSelf CastTargetRule = "self"

	// CastTargetOneCreature is the existing creature target kind. MinTargets
	// and MaxTargets carry cardinality, including Bane's one-to-three range.
	CastTargetOneCreature CastTargetRule = "one_creature"

	// CastTargetKnownCreature selects known creatures within range and a clear
	// path, without requiring current sight. It includes the caster and
	// dying/stabilized recipients; dead/defeated creatures are not eligible.
	// MinTargets and MaxTargets carry the number selected.
	CastTargetKnownCreature CastTargetRule = "known_creature"

	// CastTargetArea is a cast whose recipients the ENGINE derives, from a
	// shape the content declares. The caller names nobody.
	//
	// A RULE OF ITS OWN rather than a nil-check on [CastProfile.Area], and the
	// cost — arms in three closed switches — is the point. The alternative is
	// precedence between two fields: CastTargetSelf with a non-nil Area, read
	// as "self, except not really". Resolution's self arm rewrites the target
	// list to the caster, so a spell that must never hit the caster would be
	// resolved against them by a rule that looked right. One value meaning two
	// things is how that happens quietly; [CastProfile.Validate] binds the two
	// so neither can appear without the other.
	CastTargetArea CastTargetRule = "area"
)

// CastRecipient names which of a cast's two parties one delivered condition
// lands on.
//
// A cast has at most two parties and a condition lands on one of them. True
// Strike names a creature and puts its condition on the CASTER; Vicious Mockery
// names a creature and puts its condition on the TARGET. Without this field the
// two are indistinguishable in content, and resolution would have to know which
// spell it was holding — exactly the identity dispatch ADR-0045 forbids.
type CastRecipient string

const (
	// CastRecipientCaster puts the condition on whoever cast.
	CastRecipientCaster CastRecipient = "caster"

	// CastRecipientTarget puts the condition on the creature the cast named.
	CastRecipientTarget CastRecipient = "target"
)

// CastProfile declares everything a cast-resolution machine needs, and names no
// spell.
//
// # Nothing here says which spell this is
//
// A warlock's Eldritch Blast, a monster's innate cast, and a bard's cantrip all
// declare a profile rather than asking resolution for a case (ADR-0045). The
// arm resolution reads is [CastProfile.Save]: a profile with a gate is a save
// contested before anything is delivered, and a profile without one delivers
// straight away.
//
// # The price is not here
//
// What a cast costs is [Definition.Cost], compiled by whoever mints the
// declaration, because the same profile is free for a monster's innate cast and
// an action for a player's.
type CastProfile struct {
	// Attack declares a spell attack resolved through the ordinary attack chain.
	// It is exclusive with save/direct delivery. Its damage and on-hit conditions
	// belong to the attack profile, so a miss cannot deliver either.
	Attack *AttackProfile `json:"attack,omitempty"`

	// RecipientBlockedBy names conditions that prevent this cast from reaching
	// a recipient. The restriction is checked before payment, for any caster.
	RecipientBlockedBy []core.Ref `json:"recipient_blocked_by,omitempty"`

	// Casting classifies the spell for same-turn casting rules independently
	// of its price. Nil means unclassified, never an assumed action cantrip.
	// Compiled spell content always supplies it; older hand-built profiles may
	// omit it until their casting-rule consumer is upgraded.
	Casting *combat.SpellCasting `json:"casting,omitempty"`
	// Healing is an immediate HP consequence, never a stored condition.
	Healing *healing.Declaration `json:"healing,omitempty"`
	// HealingExcludes names creature types on which this healing has no effect.
	HealingExcludes []string `json:"healing_excludes,omitempty"`
	// Stabilize declares instantaneous stabilization of one living character
	// at zero HP, including an already-stable character. It leaves HP unchanged
	// and clears death-save progress. This delivery has no save or concentration;
	// consumers must validate recipient eligibility and touch before payment.
	// Monster stabilization and timed natural recovery are not part of this arm.
	Stabilize bool `json:"stabilize,omitempty"`
	// RangeFeet is how far the cast reaches. A self-targeted cast still
	// declares one, because the range is what a UI draws.
	RangeFeet int `json:"range_feet"`

	// Target is what kind of recipient may be named. Cardinality is declared
	// separately so one creature kind can support both single- and multi-target casts.
	Target CastTargetRule `json:"target"`

	// MinTargets and MaxTargets bound the ordered target list. Self-targeted
	// casts declare zero; creature-targeted casts require at least one.
	MinTargets int `json:"min_targets"`
	MaxTargets int `json:"max_targets"`

	// Save is the gate the target contests the whole cast with, or nil for a
	// cast that lands without a roll.
	//
	// Negated is every cast that delivers a condition: you are frightened or
	// you are not. Half arrived with Dissonant Whispers and is permitted only
	// for a cast that deals damage and delivers nothing, because half of a
	// condition is not a smaller condition — it is a number nobody can write
	// down.
	Save *saves.SaveGate `json:"save,omitempty"`

	// Damage is what the cast deals when it lands. Never marked with
	// [damage.AddsAttackAbilityModifier]: no attack roll happens here, so
	// there is no attack ability to add.
	Damage []damage.Damage `json:"damage,omitempty"`

	// DamageIfInjured is what the cast deals INSTEAD, when the resolved
	// saver is missing any of its current hit points at the moment the
	// contest reads them — Toll the Dead's own wording ("If the target is
	// missing any of its hit points, it instead takes..."). Empty is every
	// other cast's answer: a fixed pool that never depends on who is
	// standing in front of it. Declared as a PAIR with Damage rather than a
	// standalone alternate — see Validate — because "not injured" needs its
	// own answer too, and Damage is that answer.
	DamageIfInjured []damage.Damage `json:"damage_if_injured,omitempty"`

	// Effects are what the cast gives when it lands, in the order given:
	// conditions, and the statuses given beside them.
	Effects []CastEffect `json:"effects,omitempty"`

	// Concentrating is the status a concentration spell gives its caster
	// after its Effects' statuses, under the same casting link: the
	// rulebook's concentrating, with the ability its save uses. As it ends
	// it ends everything given under that link. Nil for a spell not held by
	// concentration.
	Concentrating *StatusGiving `json:"concentrating,omitempty"`

	// Lasting is the status a maintained spell gives its caster under the
	// same casting link, beside its Effects' statuses and Concentrating:
	// the rulebook's spell_lasting, With the spell's duration in the
	// caster's turn ends ("turn_ends"). It counts the cast's one duration
	// and ends with the fight or a rest, and as it ends it ends everything
	// given under that link. Nil for a spell with no maintenance.
	Lasting *StatusGiving `json:"lasting,omitempty"`

	// Area is the shape this cast covers, or nil for a cast that names its
	// recipients instead. Non-nil exactly when Target is [CastTargetArea].
	//
	// A pointer because a shape beside a target rule
	// that means nothing unless the rule says "area" is a zero value that
	// lies. Nil is "this cast names its targets"; non-nil is the whole answer.
	Area *CastArea `json:"area,omitempty"`

	// Move declares that this cast MOVES whoever fails its save, or nil for a
	// cast that moves nobody. Non-nil requires [CastProfile.Save]: the move is
	// what a failure costs, and a cast with no gate has no failure to hang it
	// on.
	//
	// A pointer distinguishes absence from a move declaration; it is not a
	// route: see [CastMove].
	Move *CastMove `json:"move,omitempty"`

	// Maintenance declares independent coordinator parts. Concentration, clocks
	// and end policies are composed here, not inferred by the resolver from a
	// spell ref. Empty means no shared maintenance.
	Maintenance []effects.PartDeclaration `json:"maintenance,omitempty"`

	// Options is the menu a cast offers when the spell has one: Command's
	// words. The choice is a cast-time input, the way an aimed cell is: the
	// declaration lists the menu, the request carries one id, and the engine
	// writes it into the parameters of every effect that names an OptionKey.
	// Absent means the spell has no choice, which is every profile before
	// Command.
	//
	// A MENU RATHER THAN A ROW PER WORD. A declaration per word puts the
	// grouping in the client and forecloses every spell with two choices,
	// where the rows become a grid. One row and one input is the shape the
	// aimed cell already proved.
	Options []CastOption `json:"options,omitempty"`
}

// CastOption is one entry on a cast's menu: what the request sends back, and
// what a person reads.
//
// THE LABEL IS AUTHORED, NEVER DERIVED. A client that title-cased the id would
// be writing the spell's words, and the day a word needs two of them —
// "Fall prone" — the derivation is wrong everywhere at once.
type CastOption struct {
	// ID is what the request carries back, and what the engine writes into
	// the parameters. Lowercase, stable, and the content's own word.
	ID string `json:"id"`

	// Label is the word a person reads on the picker.
	Label string `json:"label"`

	// Description explains this choice before commitment. It is content, not
	// selector material or execution input, and survives frozen serialization.
	Description string `json:"description,omitempty"`
}

// HasOption reports whether the profile lists an option with this id.
//
// The door asks before it binds a request's word: an id nobody declared must
// not reach the parameters, because the condition would then be built around a
// word this spell never offered.
func (p CastProfile) HasOption(id string) bool {
	for _, option := range p.Options {
		if option.ID == id {
			return true
		}
	}
	return false
}

// UnmarshalJSON accepts only current cast declarations. Unknown fields are
// errors, so a retired combined concentration field cannot silently lose upkeep.
func (p *CastProfile) UnmarshalJSON(raw []byte) error {
	type current CastProfile
	var decoded current
	if err := jsonv2.Unmarshal(raw, &decoded, jsonv2.RejectUnknownMembers(true)); err != nil {
		return err
	}
	*p = CastProfile(decoded)
	return nil
}

// CastEffect declares one thing a cast gives, and who receives it: a status
// (Status), or a condition of the rules by ref (Ref and Parameters), which
// goes with the conditions. A status effect fills its giving's holes from what
// the cast knows when it lands: CounterpartKey names the hole the other party
// fills, WithByOption what the chosen option adds. The casting's link and who
// gave it are filled by whoever gives it.
type CastEffect struct {
	// IndependentDuration keeps this effect outside the cast's concentration
	// children. Its own condition owns expiry (for example, a recast cooldown).
	IndependentDuration bool `json:"independent_duration,omitempty"`

	// Recipient is which party the status or condition lands on.
	Recipient CastRecipient `json:"recipient"`

	// Ref names the condition to build: a dnd5e:conditions ref, left out
	// (the zero Ref, omitted on the wire) when the effect gives a Status.
	Ref core.Ref `json:"ref,omitzero"`

	// Parameters are the condition's own configuration, opaque here.
	Parameters json.RawMessage `json:"parameters,omitempty"`

	// CounterpartKey names the parameter whoever builds this condition must
	// fill with the cast's OTHER party — the named target when the condition
	// lands on the caster, the caster when it lands on the target. Empty when
	// the condition needs no such binding.
	//
	// Declared rather than inferred because the two conditions this slice
	// ships spell it differently and mean different things by it: True Strike
	// is keyed to the target it grants advantage against ("target_id"),
	// Vicious Mockery records the bard who imposed it ("source_id"). A
	// convention that guessed one key would silently drop the other.
	CounterpartKey string `json:"counterpart_key,omitempty"`

	// SaveDCKey names the parameter that receives the caster's spell save DC
	// when the effect is imposed; empty means the effect keeps no DC.
	//
	// Declared for the reason CounterpartKey is: an effect that is asked for a
	// DC long after the cast — Sanctuary's ward save, rolled by whoever targets
	// the warded creature — must own the number it was cast with. Reading it
	// off the caster's sheet at use time fails the moment the caster leaves the
	// interaction, and a ward nobody can read stalls the table.
	SaveDCKey string `json:"save_dc_key,omitempty"`

	// OptionKey names the parameter the chosen option is written under, the
	// way CounterpartKey names the other party's. Empty means the effect does
	// not read the option. A status effect reads the option through
	// WithByOption instead.
	OptionKey string `json:"option_key,omitempty"`

	// Status is the status this effect gives: a rulebook status by id with
	// the numbers the description knows in its With (blade ward's
	// "turn_ends", sanctuary's "caster_save_dc"). It stands beside Ref, the
	// condition it replaces, and both are given until the condition goes
	// (the root flip); a status alone leaves Ref, Parameters, SaveDCKey,
	// OptionKey and CounterpartKey out.
	Status *StatusGiving `json:"status,omitempty"`

	// CounterpartHole names the status's hole the other party fills, the
	// way CounterpartKey names the condition's parameter (true strike's
	// "target"). Only a status effect has it.
	CounterpartHole string `json:"counterpart_hole,omitempty"`

	// WithByOption is what each of the cast's options adds to the status's
	// With when it is chosen, by option id: command's word, shillelagh's
	// hand and item. When set it covers the cast's options exactly. Only a
	// status effect has it.
	WithByOption map[string]map[string]any `json:"with_by_option,omitempty"`
}

// Validate reports whether the profile declares a reachable range, a known
// target rule, a contestable gate, and at least one consequence.
//
// A cast with no declared consequence is refused rather than resolved into a
// no-op: it would mint a row at the door that delivered nothing, which is the
// affordance-with-nothing-behind-it this stack keeps finding.
func (p CastProfile) Validate() error {
	if _, err := effects.DescribeMaintenance(&effects.DescribeMaintenanceInput{Parts: p.Maintenance}); err != nil {
		return fmt.Errorf("cast maintenance: %w", err)
	}
	if p.Casting != nil {
		if err := p.Casting.Validate(); err != nil {
			return fmt.Errorf("cast classification: %w", err)
		}
	}
	if p.RangeFeet <= 0 {
		return fmt.Errorf("cast must declare a positive range")
	}

	switch p.Target {
	case CastTargetSelf:
		if p.MinTargets != 0 || p.MaxTargets != 0 {
			return fmt.Errorf("self-targeted cast must declare zero targets")
		}
	case CastTargetTouch:
		if p.MinTargets != 1 || p.MaxTargets != 1 || p.RangeFeet != 5 {
			return fmt.Errorf("touch cast must select one creature within five feet")
		}
	case CastTargetOneCreature, CastTargetKnownCreature:
		if p.MinTargets < 1 {
			return fmt.Errorf("creature-targeted cast must require at least one target")
		}
		if p.MaxTargets < p.MinTargets {
			return fmt.Errorf("cast maximum targets must be at least its minimum")
		}
	case CastTargetArea:
		// Zero targets for the same reason a self cast declares zero: these
		// bound what the CALLER may name, and the caller names nobody. Who
		// receives an area cast is a different question, answered by the
		// engine from the shape.
		if p.MinTargets != 0 || p.MaxTargets != 0 {
			return fmt.Errorf("area cast must declare zero targets")
		}
	default:
		return fmt.Errorf("unknown cast target rule %q", p.Target)
	}

	// The two halves are bound in both directions, so neither an area rule with
	// no shape nor a shape no rule reads can reach a machine.
	if p.Target == CastTargetArea && p.Area == nil {
		return fmt.Errorf("area cast must declare an area")
	}
	if p.Target != CastTargetArea && p.Area != nil {
		return fmt.Errorf("cast declares an area but its target rule is %q", p.Target)
	}
	if p.Area != nil {
		if err := p.Area.Validate(); err != nil {
			return fmt.Errorf("cast area is invalid: %w", err)
		}
	}

	if p.Area != nil && p.Area.Place != nil {
		if p.Area.Footprint.Origin != AreaOriginPoint || p.Save != nil || p.Attack != nil || p.Healing != nil ||
			p.Stabilize || len(p.Damage) > 0 || len(p.DamageIfInjured) > 0 || len(p.Effects) > 0 ||
			p.Move != nil || len(p.Options) > 0 || p.Area.Catches != AreaCatchesEveryone {
			return fmt.Errorf("a cast that opens a place requires a footprint at a point and gives nothing else: what the place does is its status's")
		}
		if p.Concentrating == nil && p.Lasting == nil {
			return fmt.Errorf("a cast that opens a place needs concentrating or lasting under its link, or nothing ever closes the place")
		}
	}

	if p.Attack != nil {
		if p.Attack.Category != AttackCategorySpell || p.Save != nil || p.Healing != nil || p.Stabilize || len(p.Damage) > 0 || len(p.DamageIfInjured) > 0 || len(p.Effects) > 0 || len(p.Maintenance) > 0 || p.Area != nil || len(p.HealingExcludes) > 0 {
			return fmt.Errorf("spell attack cast must carry only its attack and optional on-hit movement")
		}
		if p.MinTargets != 1 || p.MaxTargets != 1 || (p.Target != CastTargetOneCreature && p.Target != CastTargetTouch) {
			return fmt.Errorf("spell attack cast requires one creature")
		}
		if err := p.Attack.Validate(); err != nil {
			return fmt.Errorf("cast attack: %w", err)
		}
		if p.Move != nil {
			if err := p.Move.Validate(); err != nil {
				return fmt.Errorf("cast move is invalid: %w", err)
			}
			if p.Move.Pays != PaysNothing || p.Move.Speed || p.Move.Turn || p.Move.Provokes {
				return fmt.Errorf("on-hit movement must be a fixed forced move without payment")
			}
		}
		return p.validateOptions()
	}
	if p.Save != nil {
		// The gate itself refuses a word that is neither Negated nor Half
		// (see saves.SaveGate.Validate), so what is left to say here is the
		// one combination the gate cannot see: half of a delivered condition.
		if p.Save.OnSuccess == saves.Half && len(p.Effects) > 0 {
			return fmt.Errorf(
				"half on a save is only for damage: this cast delivers a condition, and half a condition means nothing")
		}
		if p.Save.Recurrence != saves.RecurrenceNone {
			return fmt.Errorf("cast save must not recur")
		}
		if err := p.Save.Validate(); err != nil {
			return fmt.Errorf("cast save is invalid: %w", err)
		}
	}

	if p.Move != nil {
		// The gate is required in this direction only. A cast may gate and
		// move nobody; a cast that moves somebody needs the moment at which it
		// does, and without a save whoever resolved it would have to invent
		// one — shoving on every cast or never shoving at all, both of them
		// rules nobody wrote.
		if p.Save == nil {
			return fmt.Errorf("a cast that moves its target must declare the save that failure is measured by")
		}
		if err := p.Move.Validate(); err != nil {
			return fmt.Errorf("cast move is invalid: %w", err)
		}
	}

	if p.Healing != nil {
		if p.Save != nil || len(p.Damage) > 0 || len(p.Effects) > 0 ||
			(p.Target != CastTargetTouch && p.Target != CastTargetOneCreature) ||
			p.MinTargets != 1 || p.MaxTargets != 1 {
			return fmt.Errorf("healing delivery requires an unopposed single-creature cast without other effects")
		}
		if err := p.Healing.Validate(); err != nil {
			return fmt.Errorf("cast healing: %w", err)
		}
	} else if len(p.HealingExcludes) > 0 {
		return fmt.Errorf("healing exclusions require healing")
	}
	if p.Stabilize {
		if p.Target != CastTargetTouch || p.Save != nil || p.Healing != nil ||
			len(p.Damage) > 0 || len(p.Effects) > 0 || len(p.Maintenance) > 0 || p.Move != nil {
			return fmt.Errorf("stabilization requires an unopposed touch cast without other effects or concentration")
		}
	}
	if len(p.Damage) == 0 && len(p.DamageIfInjured) == 0 && len(p.Effects) == 0 && p.Healing == nil && !p.Stabilize && (p.Area == nil || p.Area.Place == nil) {
		return fmt.Errorf("cast must declare damage, a delivered condition, healing, or stabilization")
	}
	if len(p.Damage) > 0 {
		if err := damage.Validate(p.Damage); err != nil {
			return fmt.Errorf("cast damage declaration is invalid: %w", err)
		}
		for _, pool := range p.Damage {
			if pool.HasProperty(damage.AddsAttackAbilityModifier) {
				return fmt.Errorf("cast damage must not be marked with the attack ability modifier")
			}
		}
	}
	if len(p.DamageIfInjured) > 0 {
		// A pair, not a standalone alternate: a profile declaring only the
		// injured pool would leave an unhurt target with no answer at all,
		// which is the same affordance-with-nothing-behind-it every other
		// refusal in this function exists to name.
		if len(p.Damage) == 0 {
			return fmt.Errorf("cast declares damage_if_injured but no plain damage for an uninjured target")
		}
		if err := damage.Validate(p.DamageIfInjured); err != nil {
			return fmt.Errorf("cast damage_if_injured declaration is invalid: %w", err)
		}
		for _, pool := range p.DamageIfInjured {
			if pool.HasProperty(damage.AddsAttackAbilityModifier) {
				return fmt.Errorf("cast damage_if_injured must not be marked with the attack ability modifier")
			}
		}
	}

	if err := p.validateOptions(); err != nil {
		return err
	}

	return nil
}

// Clone returns a deep copy of the profile's mutable gate, damage, and effect
// declarations.
func (p CastProfile) Clone() CastProfile {
	clone := p
	if p.Attack != nil {
		attack := p.Attack.Clone()
		clone.Attack = &attack
	}
	if p.Casting != nil {
		casting := *p.Casting
		clone.Casting = &casting
	}
	if p.Healing != nil {
		declaration := p.Healing.Clone()
		clone.Healing = &declaration
	}
	clone.HealingExcludes = append([]string(nil), p.HealingExcludes...)
	clone.RecipientBlockedBy = append([]core.Ref(nil), p.RecipientBlockedBy...)
	if p.Save != nil {
		save := *p.Save
		save.Abilities = append([]abilities.Ability(nil), p.Save.Abilities...)
		clone.Save = &save
	}
	if p.Damage != nil {
		clone.Damage = make([]damage.Damage, len(p.Damage))
		copy(clone.Damage, p.Damage)
		for index := range p.Damage {
			clone.Damage[index].Properties = append([]damage.Property(nil), p.Damage[index].Properties...)
		}
	}
	if p.DamageIfInjured != nil {
		clone.DamageIfInjured = make([]damage.Damage, len(p.DamageIfInjured))
		copy(clone.DamageIfInjured, p.DamageIfInjured)
		for index := range p.DamageIfInjured {
			clone.DamageIfInjured[index].Properties = append([]damage.Property(nil), p.DamageIfInjured[index].Properties...)
		}
	}
	if p.Effects != nil {
		clone.Effects = make([]CastEffect, len(p.Effects))
		for index, effect := range p.Effects {
			clone.Effects[index] = effect.Clone()
		}
	}
	if p.Lasting != nil {
		lasting := p.Lasting.Clone()
		clone.Lasting = &lasting
	}
	if p.Concentrating != nil {
		concentration := p.Concentrating.Clone()
		clone.Concentrating = &concentration
	}
	if p.Area != nil {
		area := *p.Area
		if p.Area.Place != nil {
			place := p.Area.Place.Clone()
			area.Place = &place
		}
		clone.Area = &area
	}
	if p.Move != nil {
		move := p.Move.Clone()
		clone.Move = &move
	}
	if p.Maintenance != nil {
		clone.Maintenance = make([]effects.PartDeclaration, len(p.Maintenance))
		for i, part := range p.Maintenance {
			clone.Maintenance[i] = part
			clone.Maintenance[i].Params = append(json.RawMessage(nil), part.Params...)
		}
	}
	if p.Options != nil {
		clone.Options = append([]CastOption(nil), p.Options...)
	}
	return clone
}

// validate reports whether this effect names a status or a D&D 5e condition, a
// known recipient, and bindings the cast's target rule and menu can actually
// satisfy.
func (e CastEffect) validate(target CastTargetRule, options []CastOption) error {
	hasOptions := len(options) > 0
	switch e.Recipient {
	case CastRecipientCaster, CastRecipientTarget:
	default:
		return fmt.Errorf("unknown cast effect recipient %q", e.Recipient)
	}
	if target == CastTargetSelf {
		if e.Recipient != CastRecipientCaster {
			return fmt.Errorf("a self-targeted cast delivers only to the caster")
		}
		if e.CounterpartKey != "" || e.CounterpartHole != "" {
			return fmt.Errorf("a self-targeted cast has no counterpart to bind")
		}
	}
	if e.Status != nil {
		if err := e.validateStatus(options); err != nil {
			return err
		}
		if e.Ref == (core.Ref{}) {
			return e.statusAlone()
		}
	} else if e.WithByOption != nil || e.CounterpartHole != "" {
		return fmt.Errorf("effect gives a condition, and only a status reads with_by_option or a counterpart hole")
	}
	return e.validateCondition(hasOptions)
}

// validateCondition judges the condition half: a dnd5e condition ref, valid
// parameters, and bindings the cast's menu can satisfy.
func (e CastEffect) validateCondition(hasOptions bool) error {
	// Two bindings naming one parameter would let whichever is written last
	// silently overwrite the other — the counterpart lost under the option,
	// the option under the DC. Every pair of non-empty keys must differ.
	if err := e.bindingsAreDistinct(); err != nil {
		return err
	}
	if err := e.Ref.IsValid(); err != nil {
		return fmt.Errorf("condition ref is invalid: %w", err)
	}
	if e.Ref.Module != dnd5eModule || e.Ref.Type != conditionType {
		return fmt.Errorf("condition ref must use %s:%s, got %s", dnd5eModule, conditionType, e.Ref.String())
	}
	if len(e.Parameters) > 0 && !json.Valid(e.Parameters) {
		return fmt.Errorf("condition parameters must be valid JSON")
	}
	// An option key on a cast with no menu is a parameter nothing can ever
	// fill, so the condition would be built with the field its content
	// promised left empty — which is the quiet half of the binding.
	if e.OptionKey != "" && !hasOptions {
		return fmt.Errorf("effect names option key %q but the cast declares no options", e.OptionKey)
	}
	return nil
}

// statusAlone refuses a condition's words on an effect that gives only a
// status: a status carries its numbers in its With.
func (e CastEffect) statusAlone() error {
	if len(e.Parameters) > 0 || e.SaveDCKey != "" || e.OptionKey != "" || e.CounterpartKey != "" {
		return fmt.Errorf("effect status %q is invalid: a status alone carries its numbers in its with, "+
			"so parameters, save_dc_key, option_key and counterpart_key are left out", e.Status.ID)
	}
	return nil
}

// validateStatus judges the status half: the giving itself, a counterpart
// hole its own With does not already fill, and options read exactly when the
// cast has a menu.
func (e CastEffect) validateStatus(options []CastOption) error {
	if err := e.Status.validate(); err != nil {
		return err
	}
	if _, filled := e.Status.With[e.CounterpartHole]; e.CounterpartHole != "" && filled {
		return fmt.Errorf("effect status %q is invalid: its with already fills %q, the counterpart's hole",
			e.Status.ID, e.CounterpartHole)
	}
	if e.WithByOption == nil {
		return nil
	}
	if len(options) == 0 {
		return fmt.Errorf("effect status %q reads options but the cast declares none", e.Status.ID)
	}
	if len(e.WithByOption) != len(options) {
		return fmt.Errorf("effect status %q must say what each of the cast's options adds", e.Status.ID)
	}
	for _, option := range options {
		with, ok := e.WithByOption[option.ID]
		if !ok {
			return fmt.Errorf("effect status %q says nothing for option %q", e.Status.ID, option.ID)
		}
		for name := range with {
			if name == "" {
				return fmt.Errorf("effect status %q option %q names an empty hole", e.Status.ID, option.ID)
			}
		}
	}
	return nil
}

// bindingsAreDistinct refuses two non-empty binding keys that name the same
// parameter.
func (e CastEffect) bindingsAreDistinct() error {
	bindings := []struct{ name, key string }{
		{"counterpart", e.CounterpartKey}, {"option", e.OptionKey}, {"save DC", e.SaveDCKey},
	}
	for i := range bindings {
		for j := i + 1; j < len(bindings); j++ {
			if bindings[i].key != "" && bindings[i].key == bindings[j].key {
				return fmt.Errorf("effect %s key and %s key both name parameter %q: one binding would overwrite the other",
					bindings[i].name, bindings[j].name, bindings[i].key)
			}
		}
	}
	return nil
}

// Clone returns a deep copy of the effect's opaque parameters, its status and
// what each option adds.
func (e CastEffect) Clone() CastEffect {
	clone := e
	clone.Parameters = append(json.RawMessage(nil), e.Parameters...)
	if e.Status != nil {
		status := e.Status.Clone()
		clone.Status = &status
	}
	if e.WithByOption != nil {
		clone.WithByOption = make(map[string]map[string]any, len(e.WithByOption))
		for id, with := range e.WithByOption {
			clone.WithByOption[id] = cloneWith(with)
		}
	}
	return clone
}

// AllowsRecipient reports the content-authored eligibility of a stored sheet.
// Unreadable condition data is an error, never permission to cast.
func (p CastProfile) AllowsRecipient(stored []json.RawMessage) (bool, error) {
	if len(p.RecipientBlockedBy) == 0 {
		return true, nil
	}
	for _, blob := range stored {
		var condition struct {
			Ref core.Ref `json:"ref"`
		}
		if err := json.Unmarshal(blob, &condition); err != nil {
			return false, fmt.Errorf("read cast recipient condition: %w", err)
		}
		for _, blocked := range p.RecipientBlockedBy {
			if condition.Ref.String() == blocked.String() {
				return false, nil
			}
		}
	}
	return true, nil
}

func (p CastProfile) validateOptions() error {
	seen := make(map[string]struct{}, len(p.Options))
	for index, option := range p.Options {
		if option.ID == "" {
			return fmt.Errorf("cast option %d must declare an id", index)
		}
		if option.Label == "" {
			return fmt.Errorf("cast option %q must declare a label", option.ID)
		}
		if _, already := seen[option.ID]; already {
			return fmt.Errorf("cast declares duplicate option id %q", option.ID)
		}
		seen[option.ID] = struct{}{}
	}

	reads := p.Move != nil && len(p.Move.CellsByOption) > 0
	if reads {
		if len(p.Move.CellsByOption) != len(p.Options) {
			return fmt.Errorf("move options must cover the cast menu exactly")
		}
		for _, option := range p.Options {
			if _, ok := p.Move.CellsByOption[option.ID]; !ok {
				return fmt.Errorf("move has no distance for option %q", option.ID)
			}
		}
	}
	for index, effect := range p.Effects {
		if err := effect.validate(p.Target, p.Options); err != nil {
			return fmt.Errorf("cast effect %d is invalid: %w", index, err)
		}
		if effect.OptionKey != "" || effect.WithByOption != nil {
			reads = true
		}
	}
	if p.Concentrating != nil {
		if err := p.Concentrating.validate(); err != nil {
			return fmt.Errorf("cast concentrating is invalid: %w", err)
		}
	}
	if p.Lasting != nil {
		if err := p.Lasting.validate(); err != nil {
			return fmt.Errorf("cast lasting is invalid: %w", err)
		}
	}
	// The menu and the key are bound in both directions. A menu no effect
	// reads is an affordance with nothing behind it: a client would draw the
	// picker and the answer would land nowhere. The other direction is refused
	// where the effect is validated, because that is where the key is.
	if len(p.Options) > 0 && !reads {
		return fmt.Errorf("cast declares options but no effect reads it")
	}

	return nil
}
