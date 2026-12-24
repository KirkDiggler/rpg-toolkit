// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// statusAllyID is a third member who stands where a test puts it.
const statusAllyID = "ally"

// StatusFactsTestSuite pins the facts maker: what an attack, a damage
// component, a save and a check carry to a held status, and — as firmly —
// what each leaves out because the real code cannot say it.
type StatusFactsTestSuite struct {
	suite.Suite
	ctx context.Context
}

func TestStatusFactsSuite(t *testing.T) {
	suite.Run(t, new(StatusFactsTestSuite))
}

func (s *StatusFactsTestSuite) SetupTest() {
	s.ctx = context.Background()
}

// hero is the action hero (strike_test.go) holding mainHand in the main hand
// and offHand in the off hand ("" for empty), wearing body ("" for none),
// wounded to 15 of 20 hit points.
func (s *StatusFactsTestSuite) hero(mainHand weapons.WeaponID, offHand string, body armor.ArmorID) *character.Character {
	data := actionHero()
	data.HitPoints = 15
	data.WeaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial}
	data.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: string(mainHand), Quantity: 1}}
	data.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: string(mainHand)}
	switch offHand {
	case "":
	case string(armor.Shield):
		data.Inventory = append(data.Inventory, character.InventoryItemData{Type: shared.EquipmentTypeArmor, ID: offHand, Quantity: 1})
		data.EquipmentSlots[character.SlotOffHand] = offHand
	default:
		data.Inventory = append(data.Inventory, character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: offHand, Quantity: 1})
		data.EquipmentSlots[character.SlotOffHand] = offHand
	}
	if body != "" {
		data.Inventory = append(data.Inventory, character.InventoryItemData{Type: shared.EquipmentTypeArmor, ID: string(body), Quantity: 1})
		data.EquipmentSlots[character.SlotArmor] = string(body)
	}
	sheet, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	return sheet
}

// wolf is a stat-block wolf at full hit points.
func (s *StatusFactsTestSuite) wolf() *monster.Monster {
	wolf, err := monster.LoadFromData(s.ctx, monsters.NewWolf(wolfID).ToData(), events.NewEventBus())
	s.Require().NoError(err)
	return wolf
}

// cast is a participants set of the hero and the wolf.
func (s *StatusFactsTestSuite) cast(hero *character.Character) *Participants {
	return &Participants{
		characters: map[string]*character.Character{heroID: hero},
		monsters:   map[string]*monster.Monster{wolfID: s.wolf()},
		order:      []string{heroID, wolfID},
	}
}

// mainHandAttack is the hero's main-hand attack as its sheet assembles it,
// which names the hand.
func (s *StatusFactsTestSuite) mainHandAttack(hero *character.Character) *combatActions.AttackProfile {
	definition, err := character.AssembleAttack(hero, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)
	s.Require().NotNil(definition.Attack)
	return definition.Attack
}

// pair is a known pair.
func pair(from, to string, cells float64, stance contributions.Stance, sees bool) contributions.PairFacts {
	return contributions.PairFacts{
		From: from, To: to,
		DistanceCells: contributions.Known(cells), Stance: contributions.Known(stance), Sees: contributions.Known(sees),
	}
}

// frame is an execution-style frame for actor attacking target with attack,
// over the given complete pairs.
func frame(actor, target string, attack *combatActions.AttackProfile, pairs ...contributions.PairFacts) contributions.Frame {
	return contributions.Frame{
		Actor:    actor,
		Target:   contributions.Known(target),
		Action:   attackActionFacts(attack, false),
		Pairs:    pairs,
		Complete: true,
	}
}

// duel is the hero beside the wolf, each seeing the other, nobody else there.
func duel() []contributions.PairFacts {
	return []contributions.PairFacts{
		pair(heroID, wolfID, 1, contributions.StanceHostile, true),
		pair(wolfID, heroID, 1, contributions.StanceHostile, true),
	}
}

// absent asserts facts carries none of facets.
func (s *StatusFactsTestSuite) absent(facts generic.Facts, facets ...generic.Facet) {
	for _, facet := range facets {
		s.NotContains(facts, facet, "%s cannot be established here and is left out", facet)
	}
}

func (s *StatusFactsTestSuite) TestAMeleeFinesseAttackByACharacterOnAMonster() {
	hero := s.hero(weapons.Rapier, string(armor.Shield), armor.Leather)
	attack := s.mainHandAttack(hero)
	in := &statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(hero)}

	event, err := statusAttackEvent(in)
	s.Require().NoError(err)

	s.Equal(status.Attack, event.Subject)
	s.Equal(generic.Facts{
		status.FacetAbility:           status.Str,
		status.FacetReach:             status.Melee,
		status.FacetFinesse:           status.Yes,
		status.FacetHands:             status.One,
		status.FacetWeapon:            status.Yes,
		status.FacetOtherHand:         status.Shield,
		status.FacetArmored:           status.Yes,
		status.FacetSeen:              status.Yes,
		status.FacetEnemyBesideTarget: status.No,
		status.FacetAllyBesideTarget:  status.No,
		status.FacetTargetHurt:        status.No,
	}, event.Facts)
	s.absent(event.Facts, status.FacetTargetMarked, status.FacetMode, status.FacetSpell, status.FacetType)

	s.Equal(2, event.Numbers["dex_mod"])
	s.Equal(3, event.Numbers["str_mod"])
	s.Equal(1, event.Numbers["fighter_level"])
	s.Equal(1, event.Numbers["level"])
	s.Equal(3, event.Numbers["ability_mod"], "a finesse rapier swung with the better Strength")
}

func (s *StatusFactsTestSuite) TestTheAttackedSideCarriesItsOwnHolderFacts() {
	hero := s.hero(weapons.Rapier, string(armor.Shield), armor.Leather)
	attack := s.mainHandAttack(hero)
	pairs := []contributions.PairFacts{
		pair(heroID, wolfID, 1, contributions.StanceHostile, true),
		pair(wolfID, heroID, 1, contributions.StanceHostile, false),
	}
	in := &statusAttackInput{Frame: frame(heroID, wolfID, attack, pairs...), Attack: attack, Cast: s.cast(hero)}

	event, err := statusAttackedEvent(in)
	s.Require().NoError(err)

	s.Equal(status.Attacked, event.Subject)
	s.Equal(status.No, event.Facts[status.FacetSeen], "the wolf cannot see its attacker")
	s.Equal(status.Melee, event.Facts[status.FacetReach])
	s.absent(event.Facts, status.FacetOtherHand, status.FacetArmored, status.FacetTargetMarked, status.FacetMode)
	s.NotContains(event.Numbers, "level", "a wolf has no level")
	s.NotContains(event.Numbers, "ability_mod", "the target's numbers carry no attack modifier")
	s.Equal(1, event.Numbers["str_mod"], "the wolf's own Strength")
}

func (s *StatusFactsTestSuite) TestARangedAttack() {
	hero := s.hero(weapons.Shortbow, "", "")
	attack := s.mainHandAttack(hero)
	in := &statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(hero)}

	event, err := statusAttackEvent(in)
	s.Require().NoError(err)

	s.Equal(status.Ranged, event.Facts[status.FacetReach])
	s.Equal(status.No, event.Facts[status.FacetFinesse])
	s.Equal(status.No, event.Facts[status.FacetArmored], "nothing in the armor slot")
	s.Equal(status.Two, event.Facts[status.FacetHands], "a bow is held in two hands")
	s.absent(event.Facts, status.FacetOtherHand)
}

func (s *StatusFactsTestSuite) TestATwoHandedWeapon() {
	hero := s.hero(weapons.Greatsword, "", armor.Leather)
	attack := s.mainHandAttack(hero)
	in := &statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(hero)}

	event, err := statusAttackEvent(in)
	s.Require().NoError(err)

	s.Equal(status.Two, event.Facts[status.FacetHands])
	s.Equal(status.Str, event.Facts[status.FacetAbility])
	s.Equal(status.No, event.Facts[status.FacetFinesse])
	s.absent(event.Facts, status.FacetOtherHand)
}

func (s *StatusFactsTestSuite) TestAnEmptyOtherHandAndAWeaponInIt() {
	empty := s.hero(weapons.Rapier, "", "")
	event, err := statusAttackEvent(&statusAttackInput{
		Frame: frame(heroID, wolfID, s.mainHandAttack(empty), duel()...), Attack: s.mainHandAttack(empty), Cast: s.cast(empty),
	})
	s.Require().NoError(err)
	s.Equal(status.Empty, event.Facts[status.FacetOtherHand])

	armed := s.hero(weapons.Rapier, string(weapons.Dagger), "")
	event, err = statusAttackEvent(&statusAttackInput{
		Frame: frame(heroID, wolfID, s.mainHandAttack(armed), duel()...), Attack: s.mainHandAttack(armed), Cast: s.cast(armed),
	})
	s.Require().NoError(err)
	s.Equal(status.Weapon, event.Facts[status.FacetOtherHand])
}

func (s *StatusFactsTestSuite) TestAnAllyBesideTheTarget() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	beside := append(duel(),
		pair(heroID, statusAllyID, 1, contributions.StanceAllied, true),
		pair(statusAllyID, heroID, 1, contributions.StanceAllied, true),
		pair(statusAllyID, wolfID, 1, contributions.StanceHostile, true),
		pair(wolfID, statusAllyID, 1, contributions.StanceHostile, true),
	)

	event, err := statusAttackEvent(&statusAttackInput{Frame: frame(heroID, wolfID, attack, beside...), Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.Equal(status.Yes, event.Facts[status.FacetAllyBesideTarget])
	s.Equal(status.Yes, event.Facts[status.FacetEnemyBesideTarget], "the ally is the wolf's enemy, beside it")
}

func (s *StatusFactsTestSuite) TestNoAllyBesideTheTarget() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	far := append(duel(),
		pair(heroID, statusAllyID, 4, contributions.StanceAllied, true),
		pair(statusAllyID, heroID, 4, contributions.StanceAllied, true),
		pair(statusAllyID, wolfID, 5, contributions.StanceHostile, true),
		pair(wolfID, statusAllyID, 5, contributions.StanceHostile, true),
	)

	event, err := statusAttackEvent(&statusAttackInput{Frame: frame(heroID, wolfID, attack, far...), Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.Equal(status.No, event.Facts[status.FacetAllyBesideTarget])
	s.Equal(status.No, event.Facts[status.FacetEnemyBesideTarget])
}

// A partial frame never proves nobody is there: both beside facts are left
// out, as Sneak Attack answers Depends.
func (s *StatusFactsTestSuite) TestAnIncompleteFrameLeavesBesideOut() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	partial := frame(heroID, wolfID, attack, duel()...)
	partial.Complete = false

	event, err := statusAttackEvent(&statusAttackInput{Frame: partial, Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.absent(event.Facts, status.FacetAllyBesideTarget, status.FacetEnemyBesideTarget)

	unknown := frame(heroID, wolfID, attack, append(duel(), contributions.PairFacts{
		From: wolfID, To: statusAllyID, DistanceCells: contributions.Known(1.0), Stance: contributions.Unknown[contributions.Stance](),
	})...)
	event, err = statusAttackEvent(&statusAttackInput{Frame: unknown, Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.absent(event.Facts, status.FacetEnemyBesideTarget)
}

func (s *StatusFactsTestSuite) TestATargetTheAttackerCannotSee() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	pairs := []contributions.PairFacts{
		pair(heroID, wolfID, 1, contributions.StanceHostile, false),
		pair(wolfID, heroID, 1, contributions.StanceHostile, true),
	}

	event, err := statusAttackEvent(&statusAttackInput{Frame: frame(heroID, wolfID, attack, pairs...), Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.Equal(status.No, event.Facts[status.FacetSeen])

	unanswered := frame(heroID, wolfID, attack, pairs...)
	unanswered.Pairs[0].Sees = contributions.Unknown[bool]()
	event, err = statusAttackEvent(&statusAttackInput{Frame: unanswered, Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.absent(event.Facts, status.FacetSeen)
}

func (s *StatusFactsTestSuite) TestAMonsterAttacker() {
	hero := s.hero(weapons.Rapier, string(armor.Shield), armor.Leather)
	bitten := bite().Attack
	in := &statusAttackInput{Frame: frame(wolfID, heroID, bitten, duel()...), Attack: bitten, Cast: s.cast(hero)}

	event, err := statusAttackEvent(in)
	s.Require().NoError(err)

	s.Equal(generic.Facts{
		status.FacetReach:             status.Melee,
		status.FacetFinesse:           status.No,
		status.FacetWeapon:            status.Yes,
		status.FacetSeen:              status.Yes,
		status.FacetEnemyBesideTarget: status.No,
		status.FacetAllyBesideTarget:  status.No,
		status.FacetTargetHurt:        status.Yes,
	}, event.Facts)
	s.absent(event.Facts,
		status.FacetAbility, status.FacetHands, status.FacetOtherHand, status.FacetArmored,
		status.FacetTargetMarked, status.FacetMode, status.FacetSpell)
	s.NotContains(event.Numbers, "ability_mod", "a stat block declares no ability")
	s.NotContains(event.Numbers, "level")
	s.Equal(2, event.Numbers["dex_mod"])

	attacked, err := statusAttackedEvent(in)
	s.Require().NoError(err)
	s.Equal(status.Yes, attacked.Facts[status.FacetArmored], "the hero, holding attacked, wears leather")
}

func (s *StatusFactsTestSuite) TestDamageIsOneEventPerComponent() {
	hero := s.hero(weapons.Rapier, string(armor.Shield), "")
	attack := s.mainHandAttack(hero)
	five, three := 5, 3
	dealt := &dnd5eEvents.DamageChainEvent{
		AttackerID: heroID, TargetID: wolfID,
		Frame: frame(heroID, wolfID, attack, duel()...),
		Components: []dnd5eEvents.DamageComponent{
			{DamageType: damage.Piercing, Roll: dnd5eEvents.RollComponent{Modifier: &five}},
			{DamageType: damage.Radiant, Roll: dnd5eEvents.RollComponent{Modifier: &three}},
		},
	}
	in := &statusDamageInput{Dealt: dealt, Attack: attack, Mode: status.ModeAdvantage, Cast: s.cast(hero)}

	dealing, err := statusDamageEvents(in)
	s.Require().NoError(err)
	s.Require().Len(dealing, 2)
	for i, want := range []struct {
		kind   generic.Value
		amount int
	}{{status.Piercing, 5}, {status.Radiant, 3}} {
		s.Equal(status.Damage, dealing[i].Subject)
		s.Equal(want.kind, dealing[i].Facts[status.FacetType])
		s.Equal(status.ModeAdvantage, dealing[i].Facts[status.FacetMode])
		s.Equal(status.Yes, dealing[i].Facts[status.FacetWeapon])
		s.Equal(status.Shield, dealing[i].Facts[status.FacetOtherHand])
		s.Equal(want.amount, dealing[i].Numbers["damage"])
		s.Equal(3, dealing[i].Numbers["ability_mod"])
		s.absent(dealing[i].Facts, status.FacetTargetMarked, status.FacetSpell)
	}

	taking, err := statusDamagedEvents(in)
	s.Require().NoError(err)
	s.Require().Len(taking, 2)
	s.Equal(status.Damaged, taking[1].Subject)
	s.Equal(status.Radiant, taking[1].Facts[status.FacetType])
	s.Equal(3, taking[1].Numbers["damage"])
	s.absent(taking[1].Facts, status.FacetOtherHand, status.FacetArmored, status.FacetTargetMarked)
	s.NotContains(taking[1].Numbers, "ability_mod")
}

// Damage no attack roll decided carries no mode, and damage no attack dealt
// says nothing of a weapon.
func (s *StatusFactsTestSuite) TestDamageWithoutAnAttackLeavesModeAndWeaponOut() {
	hero := s.hero(weapons.Rapier, "", "")
	four := 4
	dealt := &dnd5eEvents.DamageChainEvent{
		AttackerID: heroID, TargetID: wolfID,
		Frame:      frame(heroID, wolfID, s.mainHandAttack(hero), duel()...),
		Components: []dnd5eEvents.DamageComponent{{DamageType: damage.Fire, Roll: dnd5eEvents.RollComponent{Modifier: &four}}},
	}
	events, err := statusDamagedEvents(&statusDamageInput{Dealt: dealt, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.Require().Len(events, 1)
	s.Equal(status.Fire, events[0].Facts[status.FacetType])
	s.absent(events[0].Facts, status.FacetMode, status.FacetWeapon)

	_, err = statusDamageEvents(&statusDamageInput{Dealt: dealt, Mode: "sideways", Cast: s.cast(hero)})
	s.Require().ErrorIs(err, ErrBadAction)
}

func (s *StatusFactsTestSuite) TestTheAttackModeIsTheStrikesCancelling() {
	source := []dnd5eEvents.AttackModifierSource{{}}
	s.Equal(status.ModeAdvantage, statusAttackMode(&dnd5eEvents.AttackChainEvent{AdvantageSources: source}))
	s.Equal(status.ModeDisadvantage, statusAttackMode(&dnd5eEvents.AttackChainEvent{DisadvantageSources: source}))
	s.Equal(status.ModeNormal, statusAttackMode(&dnd5eEvents.AttackChainEvent{AdvantageSources: source, DisadvantageSources: source}))
	s.Equal(status.ModeNormal, statusAttackMode(&dnd5eEvents.AttackChainEvent{}))
}

func (s *StatusFactsTestSuite) TestAStrengthSave() {
	event, err := statusSaveEvent(&statusSaveInput{SaverID: heroID, Ability: abilities.STR, Cast: s.cast(s.hero(weapons.Rapier, "", ""))})
	s.Require().NoError(err)

	s.Equal(status.Save, event.Subject)
	s.Equal(generic.Facts{status.FacetAbility: status.Str}, event.Facts)
	s.absent(event.Facts, status.FacetSeen)
	s.Equal(3, event.Numbers["str_mod"])

	_, err = statusSaveEvent(&statusSaveInput{SaverID: heroID, Ability: "luck", Cast: s.cast(s.hero(weapons.Rapier, "", ""))})
	s.Require().ErrorIs(err, ErrBadParticipant)
}

func (s *StatusFactsTestSuite) TestADexterityCheck() {
	cast := s.cast(s.hero(weapons.Rapier, "", ""))
	for _, approach := range []string{"dex", "acrobatics"} {
		event, err := statusCheckEvent(&statusCheckInput{CheckerID: wolfID, Approach: encounter.CheckApproach{Ability: approach, DC: 10}, Cast: cast})
		s.Require().NoError(err, approach)
		s.Equal(status.Check, event.Subject)
		s.Equal(generic.Facts{status.FacetAbility: status.Dex}, event.Facts, approach)
		s.Equal(2, event.Numbers["dex_mod"])
	}

	_, err := statusCheckEvent(&statusCheckInput{CheckerID: wolfID, Approach: encounter.CheckApproach{Ability: "luck", DC: 10}, Cast: cast})
	s.Require().ErrorIs(err, ErrBadCheck)
}

func (s *StatusFactsTestSuite) TestRefusals() {
	_, err := statusAttackEvent(nil)
	s.Require().ErrorIs(err, ErrNilInput)
	noTarget := frame(heroID, wolfID, bite().Attack)
	noTarget.Target = contributions.Unknown[string]()
	_, err = statusAttackedEvent(&statusAttackInput{Frame: noTarget, Attack: bite().Attack, Cast: &Participants{}})
	s.Require().ErrorIs(err, ErrNilInput)
	_, err = statusDamagedEvents(&statusDamageInput{})
	s.Require().ErrorIs(err, ErrNilInput)
}
