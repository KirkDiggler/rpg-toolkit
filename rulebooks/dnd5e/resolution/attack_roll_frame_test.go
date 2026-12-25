// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/weaponattack"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// handaxe is the dagger's swing made by THROWING a handaxe: ranged delivery,
// with a weapon that is a melee weapon and neither finesse nor of a ranged
// category — the law's own example of an attack that is not melee made with
// a weapon that is not a ranged weapon.
func handaxe() combatActions.Definition {
	definition := dagger()
	weapon := *refs.Weapons.Handaxe()
	definition.Ref = weapon
	definition.Name = "Handaxe"
	definition.Attack.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 60}}
	definition.Attack.Weapon = &combatActions.WeaponContext{Ref: &weapon, Slot: "main_hand"}
	definition.Attack.Damage = []damage.Damage{{
		Dice: "1d6", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier},
	}}
	return definition
}

// watchAttackFrames records the frames the strike hands the attack chain.
func (s *FrameTestSuite) watchAttackFrames(bus events.EventBus) *[]contributions.Frame {
	var frames []contributions.Frame
	_, err := dnd5eEvents.AttackChain.On(bus).SubscribeWithChain(s.ctx,
		func(_ context.Context, e dnd5eEvents.AttackChainEvent,
			c chain.Chain[dnd5eEvents.AttackChainEvent],
		) (chain.Chain[dnd5eEvents.AttackChainEvent], error) {
			frames = append(frames, e.Frame.Clone())
			return c, nil
		})
	s.Require().NoError(err)
	return &frames
}

func (s *FrameTestSuite) TestAttackActionFactsReadTheWeapon() {
	facts := attackActionFacts(dagger().Attack, false)

	s.Equal(contributions.Known(refs.Weapons.Dagger().String()), facts.Weapon)
	s.Equal(contributions.Known(true), facts.Finesse)
	s.Equal(contributions.Known(false), facts.RangedWeapon)
	s.Equal(contributions.Unknown[string](), facts.WeaponSlot, "the fixture names no hand, so none was read")
	s.Equal(contributions.Unknown[bool](), facts.TwoHanded, "no hand read, no grip read")
	s.Equal(contributions.Unknown[bool](), facts.OffHandWeapon, "no hand read, no other hand read")
	s.Equal(contributions.Known(false), facts.OffHandAttack)
	s.Equal(contributions.Known(3), facts.AbilityModifier)
	s.Equal(contributions.Known(false), facts.Opportunity)

	s.Equal(contributions.Known(true), attackActionFacts(dagger().Attack, true).Opportunity,
		"opportunity is the caller's, not the profile's")
}

// TestAttackActionFactsThrownWeaponIsNotARangedWeapon: a thrown handaxe is not
// melee and is not a ranged weapon — the weapon's category, never its
// delivery, says which.
func (s *FrameTestSuite) TestAttackActionFactsThrownWeaponIsNotARangedWeapon() {
	thrown := attackActionFacts(handaxe().Attack, false)

	s.Equal(contributions.Known(false), thrown.Melee, "precondition: the handaxe is thrown")
	s.Equal(contributions.Known(false), thrown.Finesse)
	s.Equal(contributions.Known(false), thrown.RangedWeapon, "a handaxe is a melee weapon, thrown or not")
	s.Equal(contributions.Known("main_hand"), thrown.WeaponSlot)
}

// TestMonsterWeaponLeavesTheHandsUnread: a stat-block wielder names no hand,
// so its grip and other hand were never read and stay unknown, never false.
func (s *FrameTestSuite) TestMonsterWeaponLeavesTheHandsUnread() {
	scimitar, err := weapons.GetByID(weapons.Scimitar)
	s.Require().NoError(err)
	definition, err := weaponattack.Assemble(&weaponattack.Input{Wielder: monsters.NewWolf(wolfID), Weapon: &scimitar})
	s.Require().NoError(err)

	facts := attackActionFacts(definition.Attack, false)

	s.Equal(contributions.Known(refs.Weapons.Scimitar().String()), facts.Weapon)
	s.Equal(contributions.Known(true), facts.Finesse)
	s.Equal(contributions.Unknown[string](), facts.WeaponSlot)
	s.Equal(contributions.Unknown[bool](), facts.TwoHanded)
	s.Equal(contributions.Unknown[bool](), facts.OffHandWeapon)
}

func (s *FrameTestSuite) TestAttackActionFactsReadTheGrip() {
	other := *refs.Weapons.Dagger()
	held := dagger()
	held.Attack.IsOffHandAttack = true
	held.Attack.Weapon.Slot = "off_hand" // a character's assembly names its hands
	held.Attack.Weapon.TwoHanded = true
	held.Attack.Weapon.OffHandWeaponRef = &other

	facts := attackActionFacts(held.Attack, false)

	s.Equal(contributions.Known("off_hand"), facts.WeaponSlot)
	s.Equal(contributions.Known(true), facts.TwoHanded)
	s.Equal(contributions.Known(true), facts.OffHandWeapon)
	s.Equal(contributions.Known(true), facts.OffHandAttack)
}

func (s *FrameTestSuite) TestAttackActionFactsRangedWeapon() {
	bow := *refs.Weapons.Shortbow()
	profile := dagger().Attack
	profile.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 80, LongFeet: 320}}
	profile.Weapon = &combatActions.WeaponContext{Ref: &bow}

	facts := attackActionFacts(profile, false)

	s.Equal(contributions.Known(true), facts.RangedWeapon)
	s.Equal(contributions.Known(false), facts.Finesse)
}

// TestAttackActionFactsNoWeaponIsKnownNone: an attack with no weapon context
// honestly has no weapon, so the weapon's facts are known zero — but whether
// the other hand holds a weapon was never read.
func (s *FrameTestSuite) TestAttackActionFactsNoWeaponIsKnownNone() {
	facts := attackActionFacts(bite().Attack, false)

	s.Equal(contributions.Known(""), facts.Weapon)
	s.Equal(contributions.Known(""), facts.WeaponSlot)
	s.Equal(contributions.Known(false), facts.Finesse)
	s.Equal(contributions.Known(false), facts.RangedWeapon)
	s.Equal(contributions.Known(false), facts.TwoHanded)
	s.Equal(contributions.Unknown[bool](), facts.OffHandWeapon)
	s.Equal(contributions.Known(0), facts.AbilityModifier, "a stat block names no ability")
}

// TestAttackActionFactsUnreadableWeaponIsUnknown: a weapon context whose ref
// is missing, or names a weapon the catalogue does not hold, is never read as
// a plain weapon.
func (s *FrameTestSuite) TestAttackActionFactsUnreadableWeaponIsUnknown() {
	profile := dagger().Attack
	profile.Weapon = &combatActions.WeaponContext{}
	facts := attackActionFacts(profile, false)
	s.Equal(contributions.Unknown[string](), facts.Weapon)
	s.Equal(contributions.Unknown[bool](), facts.Finesse)
	s.Equal(contributions.Unknown[bool](), facts.RangedWeapon)

	homebrew := core.Ref{Module: "homebrew", Type: "weapons", ID: "moon-blade"}
	profile.Weapon = &combatActions.WeaponContext{Ref: &homebrew}
	facts = attackActionFacts(profile, false)
	s.Equal(contributions.Known(homebrew.String()), facts.Weapon)
	s.Equal(contributions.Unknown[bool](), facts.Finesse)
	s.Equal(contributions.Unknown[bool](), facts.RangedWeapon)
}

// TestHandaxeStrikeDoesNotSneakAttack is the execution half of rpg-toolkit#1929
// at the interaction: the same scene that sneak attacks with the dagger does
// not with a handaxe, whichever ability swings it.
func (s *FrameTestSuite) TestHandaxeStrikeDoesNotSneakAttack() {
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{15}},
		{count: 1, sides: 6, faces: []int{3}},
	}}

	out, err := s.resolveCamp(events.NewEventBus(),
		&StrikeInput{AttackerID: holdOutRogue, TargetID: holdOutScout, Definition: handaxe(), Roller: roller})
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(outcome.Hit)
	s.False(sneakAttackFired(outcome), "components: %+v", outcome.DamageComponents)
	s.Empty(roller.script)
	s.Equal(abilities.DEX, handaxe().Attack.Ability.Ability, "precondition: the swing uses Dexterity")
}

// frozenOpportunity reads a frozen strike's opportunity flag off its state.
func (s *FrameTestSuite) frozenOpportunity(frozen json.RawMessage) any {
	h, err := readFrozen(frozen)
	s.Require().NoError(err)
	var blob map[string]any
	s.Require().NoError(json.Unmarshal(h.State, &blob))
	return blob["opportunity"]
}

// refusesAsAnEarlierBuild rewrites a frozen strike as the version-3 build
// wrote it — no header version this build accepts, no opportunity flag — and
// asserts the resume refuses it as stale, rather than reading the missing flag
// as a swing on its own turn.
func (s *FrameTestSuite) refusesAsAnEarlierBuild(pause Pause) {
	h, err := readFrozen(pause.Frozen)
	s.Require().NoError(err)
	var blob map[string]any
	s.Require().NoError(json.Unmarshal(h.State, &blob))
	delete(blob, "opportunity")
	state, err := json.Marshal(blob)
	s.Require().NoError(err)
	old, err := json.Marshal(frozenHeader{V: 3, Machine: h.Machine, Kind: h.Kind, State: state})
	s.Require().NoError(err)
	pause.Frozen = old
	_, err = Resume(&ResumeInput{Pause: pause, Answer: Decline(), Roller: &actionRoller{}})
	s.Require().ErrorIs(err, ErrStalePause, "an earlier build's strike cannot resume as Opportunity Known(false)")
}

// TestInformationOpportunityIsKnownFalse: information answers for an attack
// the actor declares, which is never an opportunity attack — known false,
// not unknown, or Reckless Attack's row would depend on every declaration.
func (s *FrameTestSuite) TestInformationOpportunityIsKnownFalse() {
	out, err := informationFrame(&informationFrameInput{
		Observed:         &encounter.ObservedContextOutput{Observer: encounter.MemberID(holdOutRogue)},
		Attack:           dagger().Attack,
		Target:           holdOutScout,
		ActorClassLevels: contributions.KnownClassLevels(),
	})
	s.Require().NoError(err)

	s.Equal(contributions.Known(false), out.Frame.Action.Opportunity)
}

// TestBaseDamageReadsTheFrame: base damage takes the ability, its modifier
// and the off hand from the frame's action facts, and refuses a frame that
// leaves any of them unknown rather than guessing.
func (s *FrameTestSuite) TestBaseDamageReadsTheFrame() {
	held := validMeleeDefinition()
	held.Attack.Ability = &combatActions.AbilityContribution{Ability: abilities.DEX, Modifier: 3}
	held.Attack.IsOffHandAttack = true
	action := attackActionFacts(held.Attack, false)

	ability, modifier, offHand, err := baseDamageFacts(action)
	s.Require().NoError(err)
	s.Equal(abilities.DEX, ability)
	s.Equal(3, modifier)
	s.True(offHand)

	action.OffHandAttack = contributions.Unknown[bool]()
	_, _, _, err = baseDamageFacts(action)
	s.ErrorIs(err, contributions.ErrRuleCannotAnswer)
}
