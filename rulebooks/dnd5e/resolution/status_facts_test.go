// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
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
		status.FacetOpportunity:       status.No,
		status.FacetBy:                status.ByAttackRoll,
		status.FacetAttacker:          heroID,
		status.FacetTarget:            wolfID,
		status.FacetWithin5ft:         status.Yes,
		status.FacetHolderSeen:        status.Yes,
		status.FacetSlot:              "main_hand",
		status.FacetOffHand:           status.No,
		status.FacetUnarmed:           status.No,
		status.FacetWeaponKind:        status.Melee,
		status.FacetMonkWeapon:        status.No,
		status.FacetItem:              generic.Value(weapons.Rapier),
	}, event.Facts)
	s.absent(event.Facts, status.FacetMode, status.FacetSpell, status.FacetType,
		status.FacetYourTurn, status.FacetCritical)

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
	s.absent(event.Facts, status.FacetOtherHand, status.FacetArmored, status.FacetMode)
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
		status.FacetOpportunity:       status.No,
		status.FacetBy:                status.ByAttackRoll,
		status.FacetAttacker:          wolfID,
		status.FacetTarget:            heroID,
		status.FacetWithin5ft:         status.Yes,
		status.FacetHolderSeen:        status.Yes,
		status.FacetOffHand:           status.No,
		status.FacetUnarmed:           status.No,
		status.FacetMonkWeapon:        status.No,
	}, event.Facts)
	s.absent(event.Facts,
		status.FacetAbility, status.FacetHands, status.FacetOtherHand, status.FacetArmored,
		status.FacetMode, status.FacetSpell,
		status.FacetWeaponKind, status.FacetSlot, status.FacetItem, status.FacetYourTurn)
	s.NotContains(event.Numbers, "ability_mod", "a stat block declares no ability")
	s.NotContains(event.Numbers, "level")
	s.Equal(2, event.Numbers["dex_mod"])

	attacked, err := statusAttackedEvent(in)
	s.Require().NoError(err)
	s.Equal(status.Yes, attacked.Facts[status.FacetArmored], "the hero, holding attacked, wears leather")
}

// blow is the hero's longsword landing on the wolf for 6 slashing and a 1d4
// fire rider that came up 3.
func (s *StatusFactsTestSuite) blow(critical bool) (*statusDamageInput, *character.Character) {
	// A morningstar is one-handed and not versatile, so with the other hand
	// empty it is still held in one hand (a versatile weapon with the other
	// hand empty is wielded in both).
	hero := s.hero(weapons.Morningstar, "", "")
	attack := s.mainHandAttack(hero)
	six, three := 6, 3
	return &statusDamageInput{
		Dealt: &dnd5eEvents.DamageChainEvent{
			AttackerID: heroID, TargetID: wolfID, IsCritical: critical,
			Frame: frame(heroID, wolfID, attack, duel()...),
			Components: []dnd5eEvents.DamageComponent{
				{DamageType: damage.Slashing, Roll: dnd5eEvents.RollComponent{Modifier: &six}},
				{DamageType: damage.Fire, Roll: dnd5eEvents.RollComponent{Modifier: &three}},
			},
		},
		Attack: attack, Mode: status.ModeAdvantage, Cast: s.cast(hero),
	}, hero
}

// The dealer hears a blow once, so a two-type weapon does not add a
// dealer's bonus twice: the primary component's type and total.
func (s *StatusFactsTestSuite) TestDamageIsOneEventPerBlow() {
	in, _ := s.blow(false)

	event, err := statusDamageEvent(in)
	s.Require().NoError(err)

	s.Equal(status.Damage, event.Subject)
	s.Equal(status.Slashing, event.Facts[status.FacetType])
	s.Equal(6, event.Numbers["damage"])
	s.Equal(status.No, event.Facts[status.FacetCritical])
	s.Equal(status.ModeAdvantage, event.Facts[status.FacetMode])
	s.Equal(status.ByAttackRoll, event.Facts[status.FacetBy])
	s.Equal(status.Yes, event.Facts[status.FacetWeapon])
	s.Equal(status.Empty, event.Facts[status.FacetOtherHand])
	s.Equal(3, event.Numbers["ability_mod"])
	s.absent(event.Facts, status.FacetSpell)

	critical, _ := s.blow(true)
	event, err = statusDamageEvent(critical)
	s.Require().NoError(err)
	s.Equal(status.Yes, event.Facts[status.FacetCritical])

	critical.Dealt.Components = nil
	_, err = statusDamageEvent(critical)
	s.Require().ErrorIs(err, ErrBadAction)
}

// The target is asked per component, because resistance answers one type.
func (s *StatusFactsTestSuite) TestDamagedIsOneEventPerComponent() {
	in, _ := s.blow(false)

	taking, err := statusDamagedEvents(in)
	s.Require().NoError(err)
	s.Require().Len(taking, 2)
	for i, want := range []struct {
		kind   generic.Value
		amount int
	}{{status.Slashing, 6}, {status.Fire, 3}} {
		s.Equal(status.Damaged, taking[i].Subject)
		s.Equal(want.kind, taking[i].Facts[status.FacetType])
		s.Equal(want.amount, taking[i].Numbers["damage"])
		s.Equal(status.No, taking[i].Facts[status.FacetCritical])
		s.Equal(status.ByAttackRoll, taking[i].Facts[status.FacetBy])
		s.Equal(status.ModeAdvantage, taking[i].Facts[status.FacetMode])
		s.absent(taking[i].Facts, status.FacetOtherHand, status.FacetArmored, status.FacetToZero)
		s.NotContains(taking[i].Numbers, "ability_mod")
	}
}

// Dropped to zero is heard once, after the blow landed: its type only when
// the blow has one type, and the settled total.
func (s *StatusFactsTestSuite) TestDroppedToZeroCarriesTheSettledBlow() {
	in, _ := s.blow(false)
	event, err := statusDroppedToZeroEvent(in, 7)
	s.Require().NoError(err)
	s.Equal(status.DroppedToZero, event.Subject)
	s.Equal(7, event.Numbers["damage"])
	s.absent(event.Facts, status.FacetType)

	in.Dealt.Components = in.Dealt.Components[:1]
	event, err = statusDroppedToZeroEvent(in, 6)
	s.Require().NoError(err)
	s.Equal(status.Slashing, event.Facts[status.FacetType])
}

// Damage no attack roll decided carries no mode, and damage no attack dealt
// is known to have no weapon, so a weapon-damage status answers no, not
// depends.
func (s *StatusFactsTestSuite) TestDamageWithoutAnAttackHasNoModeAndNoWeapon() {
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
	s.absent(events[0].Facts, status.FacetMode, status.FacetWeaponKind, status.FacetSlot, status.FacetItem)
	s.Equal(status.No, events[0].Facts[status.FacetWeapon])
	s.Equal(status.No, events[0].Facts[status.FacetUnarmed])
	s.Equal(status.No, events[0].Facts[status.FacetOffHand])
	s.Equal(status.No, events[0].Facts[status.FacetCritical], "no attack roll dealt it")

	dealing, err := statusDamageEvent(&statusDamageInput{Dealt: dealt, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.Equal(status.No, dealing.Facts[status.FacetWeapon], "the dealer hears it too")

	_, err = statusDamageEvent(&statusDamageInput{Dealt: dealt, Mode: "sideways", Cast: s.cast(hero)})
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
		// The wolf's block lists no Acrobatics, and a bare ability takes no
		// proficiency: the check is asked untrained either way
		// (checkProficient; Jack of All Trades reads it).
		s.Equal(status.CheckFacts(status.Dex, false), event.Facts, approach)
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

func (s *StatusFactsTestSuite) TestAnOpportunityAttackSaysSo() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	framed := frame(heroID, wolfID, attack, duel()...)
	framed.Action.Opportunity = contributions.Known(true)

	event, err := statusAttackEvent(&statusAttackInput{Frame: framed, Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.Equal(status.Yes, event.Facts[status.FacetOpportunity])

	framed.Action.Opportunity = contributions.Unknown[bool]()
	event, err = statusAttackEvent(&statusAttackInput{Frame: framed, Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.absent(event.Facts, status.FacetOpportunity)
}

// A thrown dagger reaches at range, and is a melee weapon whatever its
// delivery.
func (s *StatusFactsTestSuite) TestAThrownDaggerIsAMeleeWeaponAtRange() {
	hero := s.hero(weapons.Dagger, "", "")
	thrown := *s.mainHandAttack(hero)
	thrown.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 60}}

	event, err := statusAttackEvent(&statusAttackInput{Frame: frame(heroID, wolfID, &thrown, duel()...), Attack: &thrown, Cast: s.cast(hero)})
	s.Require().NoError(err)
	s.Equal(status.Ranged, event.Facts[status.FacetReach])
	s.Equal(status.Melee, event.Facts[status.FacetWeaponKind])
	s.Equal(status.Yes, event.Facts[status.FacetMonkWeapon], "a dagger is a simple melee weapon, neither heavy nor two-handed")
}

// An empty hand's strike is unarmed, a melee weapon kind, not a monk weapon,
// and names no item.
func (s *StatusFactsTestSuite) TestAnUnarmedStrike() {
	hero := s.hero(weapons.Rapier, "", "")
	data, err := hero.ToData()
	s.Require().NoError(err)
	data.EquipmentSlots = character.EquipmentSlots{}
	bare, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	attack := s.mainHandAttack(bare)

	event, err := statusAttackEvent(&statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(bare)})
	s.Require().NoError(err)
	s.Equal(status.Yes, event.Facts[status.FacetUnarmed])
	s.Equal(status.Melee, event.Facts[status.FacetWeaponKind])
	s.Equal(status.No, event.Facts[status.FacetMonkWeapon])
	s.absent(event.Facts, status.FacetItem)
}

// A protector hears the attack on another: whether the target is its ally
// and beside it, from the frame; an unknown stance is left out.
func (s *StatusFactsTestSuite) TestOtherAttackedNamesAllyAndDistance() {
	protector := s.hero(weapons.Longsword, string(armor.Shield), "")
	cast := s.cast(protector)
	bitten := bite().Attack
	pairs := []contributions.PairFacts{
		pair(wolfID, statusAllyID, 1, contributions.StanceHostile, true),
		pair(statusAllyID, wolfID, 1, contributions.StanceHostile, true),
		pair(heroID, statusAllyID, 1, contributions.StanceAllied, true),
		pair(statusAllyID, heroID, 1, contributions.StanceAllied, true),
		pair(heroID, wolfID, 2, contributions.StanceHostile, true),
		pair(wolfID, heroID, 2, contributions.StanceHostile, true),
	}
	in := &statusAttackInput{Frame: frame(wolfID, statusAllyID, bitten, pairs...), Attack: bitten, Cast: cast}

	event, err := statusOtherAttackedEvent(in, heroID)
	s.Require().NoError(err)
	s.Equal(status.OtherAttacked, event.Subject)
	s.Equal(status.Yes, event.Facts[status.FacetTargetAlly])
	s.Equal(status.Yes, event.Facts[status.FacetBesideHolder])
	s.Equal(status.Yes, event.Facts[status.FacetSeen], "the protector sees the wolf")
	s.Equal(status.Yes, event.Facts[status.FacetShield])
	s.Equal(generic.Value(statusAllyID), event.Facts[status.FacetTarget])
	s.Equal(1, event.Numbers["fighter_level"], "the protector's own numbers")

	in.Frame.Pairs[2].Stance = contributions.Unknown[contributions.Stance]()
	event, err = statusOtherAttackedEvent(in, heroID)
	s.Require().NoError(err)
	s.absent(event.Facts, status.FacetTargetAlly)

	_, err = statusOtherAttackedEvent(in, wolfID)
	s.Require().ErrorIs(err, ErrNilInput, "the attacker is not a third creature")
}

func (s *StatusFactsTestSuite) TestArmorClassFactsOfACharacterAndAMonster() {
	cast := s.cast(s.hero(weapons.Longsword, string(armor.Shield), armor.ChainMail))

	hero := sheetQuestion(cast, status.ArmorClass, heroID)
	s.Equal(status.ArmorClass, hero.Subject)
	s.Equal(generic.Facts{status.FacetArmored: status.Yes, status.FacetShield: status.Yes}, hero.Facts)

	wolf := sheetQuestion(cast, status.ArmorClass, wolfID)
	s.Equal(generic.Facts{status.FacetShield: status.No}, wolf.Facts)
	s.absent(wolf.Facts, status.FacetArmored)
}

func (s *StatusFactsTestSuite) TestRolledCarriesTheRoll() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	base, err := statusAttackEvent(&statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(hero)})
	s.Require().NoError(err)

	rolled, err := statusRolledEvent(status.RollAttack, base, 14)
	s.Require().NoError(err)
	s.Equal(status.Rolled, rolled.Subject)
	s.Equal(status.RollAttack, rolled.Facts[status.FacetRollKind])
	s.Equal(14, rolled.Numbers["roll"])
	s.Equal(status.Melee, rolled.Facts[status.FacetReach], "the roll's other facts ride along")
	s.NotContains(base.Facts, status.FacetRollKind, "the base event is left alone")
	s.NotContains(base.Numbers, "roll")

	_, err = statusRolledEvent("damage", base, 3)
	s.Require().ErrorIs(err, ErrBadAction)
}

func (s *StatusFactsTestSuite) TestHitCarriesTheTargetsSideAndTheCritical() {
	hero := s.hero(weapons.Rapier, "", "")
	attack := s.mainHandAttack(hero)
	event, err := statusHitEvent(&statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(hero)}, true)
	s.Require().NoError(err)
	s.Equal(status.Hit, event.Subject)
	s.Equal(status.Yes, event.Facts[status.FacetCritical])
	s.Equal(1, event.Numbers["str_mod"], "the wolf's own numbers")
	s.absent(event.Facts, status.FacetOtherHand)
}

func (s *StatusFactsTestSuite) TestTurnEventsSayWhoseTurn() {
	cast := s.cast(s.hero(weapons.Rapier, "", ""))
	own, err := statusTurnEvent(cast, status.TurnStart, heroID, heroID)
	s.Require().NoError(err)
	s.Equal(generic.Facts{status.FacetWhose: heroID, status.FacetYourTurn: status.Yes}, own.Facts)

	other, err := statusTurnEvent(cast, status.OtherTurnEnd, heroID, wolfID)
	s.Require().NoError(err)
	s.Equal(generic.Facts{status.FacetWhose: heroID, status.FacetYourTurn: status.No}, other.Facts)

	_, err = statusTurnEvent(cast, status.TurnStart, heroID, wolfID)
	s.Require().ErrorIs(err, ErrBadAction)
	_, err = statusTurnEvent(cast, status.Attack, heroID, heroID)
	s.Require().ErrorIs(err, ErrBadAction)
}

func (s *StatusFactsTestSuite) TestCastAndReachEvents() {
	cast := s.cast(s.hero(weapons.Rapier, "", ""))
	spell := core.Ref{Module: "dnd5e", Type: "spells", ID: "fire-bolt"}

	casting, err := statusCastEvent(&statusCastInput{CasterID: heroID, Spell: spell, Holder: heroID, Cast: cast})
	s.Require().NoError(err)
	s.Equal(status.Cast, casting.Subject)
	s.Equal(generic.Value("fire-bolt"), casting.Facts[status.FacetSpell])
	s.absent(casting.Facts, status.FacetHarms)

	seen, err := statusCastEvent(&statusCastInput{CasterID: heroID, Spell: spell, Holder: wolfID, Cast: cast})
	s.Require().NoError(err)
	s.Equal(status.CastSeen, seen.Subject)

	leaving, err := statusLeavingReachEvent(cast, heroID, wolfID)
	s.Require().NoError(err)
	s.Equal(status.LeavingReach, leaving.Subject)
	s.Equal(generic.Value(wolfID), leaving.Facts[status.FacetAttacker])

	left, err := statusLeftReachEvent(cast, heroID, wolfID, contributions.Known(true))
	s.Require().NoError(err)
	s.Equal(status.LeftReach, left.Subject)
	s.Equal(generic.Value(heroID), left.Facts[status.FacetTarget], "the mover is the one struck")
	s.Equal(status.Yes, left.Facts[status.FacetSeen])
	s.Equal(1, left.Numbers["str_mod"], "the wolf hears it")

	unseen, err := statusLeftReachEvent(cast, heroID, wolfID, contributions.Unknown[bool]())
	s.Require().NoError(err)
	s.absent(unseen.Facts, status.FacetSeen)

	stood, err := statusStoodUpEvent(cast, heroID)
	s.Require().NoError(err)
	s.Equal(status.StoodUp, stood.Subject)
	_, err = statusStoodUpEvent(cast, "")
	s.Require().ErrorIs(err, ErrNilInput)
}

func (s *StatusFactsTestSuite) TestWieldAsksTheWeaponsFacts() {
	hero := s.hero(weapons.Shortsword, "", "")
	event, err := statusWieldEvent(s.cast(hero), heroID, s.mainHandAttack(hero))
	s.Require().NoError(err)
	s.Equal(status.Wield, event.Subject)
	s.Equal(status.Yes, event.Facts[status.FacetMonkWeapon], "a shortsword is a monk weapon")
	s.Equal(generic.Value(weapons.Shortsword), event.Facts[status.FacetItem])
	s.Equal(generic.Value("main_hand"), event.Facts[status.FacetSlot])
	s.absent(event.Facts, status.FacetTarget, status.FacetOpportunity)
}

// The attacker declares the attack before the target hears it: the same
// facts under declares_attack, and a weapon attack names its die's faces.
func (s *StatusFactsTestSuite) TestDeclaresAttackIsTheAttackBeforeItProceeds() {
	hero := s.hero(weapons.Morningstar, "", "")
	attack := s.mainHandAttack(hero)
	in := &statusAttackInput{Frame: frame(heroID, wolfID, attack, duel()...), Attack: attack, Cast: s.cast(hero)}

	declared, err := statusDeclaresAttackEvent(in)
	s.Require().NoError(err)
	proceeds, err := statusAttackEvent(in)
	s.Require().NoError(err)

	s.Equal(status.DeclaresAttack, declared.Subject)
	s.Equal(proceeds.Facts, declared.Facts)
	s.Equal(proceeds.Numbers, declared.Numbers)
	s.Equal(8, declared.Numbers[status.NumberWeaponDie], "a morningstar's d8")

	attacked, err := statusAttackedEvent(in)
	s.Require().NoError(err)
	s.NotContains(attacked.Numbers, status.NumberWeaponDie, "the target hears no die of its own")
}

// The dealer's blow names the weapon's die; a blow with no weapon die
// leaves it out.
func (s *StatusFactsTestSuite) TestTheBlowNamesTheWeaponDie() {
	in, _ := s.blow(false)
	in.Dealt.WeaponDamageDice = "1d8"
	in.Dealt.WeaponDamageType = damage.Slashing
	event, err := statusDamageEvent(in)
	s.Require().NoError(err)
	s.Equal(8, event.Numbers[status.NumberWeaponDie])

	in.Dealt.WeaponDamageDice = ""
	event, err = statusDamageEvent(in)
	s.Require().NoError(err)
	s.NotContains(event.Numbers, status.NumberWeaponDie)
}

// Hurt is the landed blow, once: its type only for a one-type blow, the
// total taken, by and critical, and whether any part was radiant. Damaged
// carries radiant too.
func (s *StatusFactsTestSuite) TestHurtIsTheWholeBlowOnce() {
	in, _ := s.blow(true)
	event, err := statusHurtEvent(in, 9)
	s.Require().NoError(err)
	s.Equal(status.Hurt, event.Subject)
	s.Equal(9, event.Numbers[status.NumberDamage])
	s.absent(event.Facts, status.FacetType)
	s.Equal(status.ByAttackRoll, event.Facts[status.FacetBy])
	s.Equal(status.Yes, event.Facts[status.FacetCritical])
	s.Equal(generic.Value(heroID), event.Facts[status.FacetAttacker])
	s.Equal(status.No, event.Facts[status.FacetRadiant])

	in.Dealt.Components[1].DamageType = damage.Radiant
	event, err = statusHurtEvent(in, 9)
	s.Require().NoError(err)
	s.Equal(status.Yes, event.Facts[status.FacetRadiant])
	taking, err := statusDamagedEvents(in)
	s.Require().NoError(err)
	for _, e := range taking {
		s.Equal(status.Yes, e.Facts[status.FacetRadiant], "the blow has a radiant part")
	}

	in.Dealt.Components = in.Dealt.Components[:1]
	event, err = statusHurtEvent(in, 6)
	s.Require().NoError(err)
	s.Equal(status.Slashing, event.Facts[status.FacetType])
	s.Equal(status.No, event.Facts[status.FacetRadiant])
}
