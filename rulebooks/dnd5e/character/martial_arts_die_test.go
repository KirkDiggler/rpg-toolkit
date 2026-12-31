// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"slices"
	"sort"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// MartialArtsDieSuite: a monk's unarmed strike and every monk weapon roll
// the Martial Arts die or their own, whichever is higher (rpg-project#2036),
// read the way the attack is assembled: the sheet's weapon and grip
// ([AssembleAttack]), then what its held statuses answer for that hand
// ([status.ReadWield], [status.UseOf]), decided by [status.Use.DamageDice].
type MartialArtsDieSuite struct {
	suite.Suite
	ctx context.Context
}

func TestMartialArtsDieSuite(t *testing.T) { suite.Run(t, new(MartialArtsDieSuite)) }

func (s *MartialArtsDieSuite) SetupTest() { s.ctx = context.Background() }

// monkAt is a monk created through the draft and advanced to level, taking
// the Way of the Open Hand when level 3 asks for a tradition.
func (s *MartialArtsDieSuite) monkAt(level int) *Character {
	char, err := levelOneDraftOf(s.T(), classes.Monk).ToCharacter(s.ctx, "monk-1", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(level)
	for char.GetLevel() < level {
		var answers []choices.ChoiceData
		if char.NextLevelRequirements().Subclass != nil {
			answers = append(answers, monasticTradition(classes.OpenHand))
		}
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage, Choices: answers})
		s.Require().NoError(err, "level %d", char.GetLevel()+1)
	}
	return char
}

// holding is char saved and loaded with weapon in the main hand ("" for
// none) and, when shield, a shield in the off hand.
func (s *MartialArtsDieSuite) holding(char *Character, weapon weapons.WeaponID, shield bool) *Character {
	data := mustToData(s.T(), char)
	data.EquipmentSlots = EquipmentSlots{}
	if weapon != "" {
		data.Inventory = append(data.Inventory, InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: weapon, Quantity: 1})
		data.EquipmentSlots[SlotMainHand] = weapon
	}
	if shield {
		data.Inventory = append(data.Inventory, InventoryItemData{Type: shared.EquipmentTypeArmor, ID: armor.Shield, Quantity: 1})
		data.EquipmentSlots[SlotOffHand] = armor.Shield
	}
	loaded, err := Load(s.ctx, data)
	s.Require().NoError(err)
	return loaded
}

// rolled is the dice char's main-hand attack rolls on its primary damage,
// its numbers' monk level read as monkLevel.
func (s *MartialArtsDieSuite) rolled(char *Character, monkLevel int) string {
	return s.rolledIn(status.RulebookGame(), char, monkLevel)
}

// rolledIn is rolled with char's statuses and also given read in game.
func (s *MartialArtsDieSuite) rolledIn(game *status.Game, char *Character, monkLevel int, given ...status.Data) string {
	definition, err := AssembleAttack(char, &AssembleAttackInput{Slot: SlotMainHand})
	s.Require().NoError(err)
	own := ""
	for _, pool := range definition.Attack.Damage {
		if pool.HasProperty(damage.AddsAttackAbilityModifier) {
			own = pool.Dice
		}
	}
	s.Require().NotEmpty(own)
	facts := status.WieldFacts{Slot: string(SlotMainHand), Unarmed: true}
	if wielded := char.Wielded(); len(wielded) > 0 {
		facts = wielded[0]
	}
	numbers := char.Numbers()
	numbers["monk_level"] = monkLevel
	held, err := game.LoadHeld(append(slices.Clone(char.Statuses()), given...))
	s.Require().NoError(err)
	uses, err := status.ReadWield(held, facts, numbers)
	s.Require().NoError(err)
	use, err := status.UseOf(uses)
	s.Require().NoError(err)
	dice, err := use.DamageDice(own)
	s.Require().NoError(err)
	return dice
}

// monkWeapons is every monk weapon, by the weapon's own data, in id order.
func monkWeapons() []weapons.WeaponID {
	var out []weapons.WeaponID
	for id := range weapons.All {
		if weapons.IsMonkWeapon(id) {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ownDice is a weapon's own primary dice in one hand, or in two.
func ownDice(id weapons.WeaponID, twoHands bool) string {
	weapon, _ := weapons.GetByID(id)
	primary, _ := weapon.PrimaryDamage()
	if twoHands && weapon.HasProperty(weapons.PropertyVersatile) {
		return weapons.VersatileTwoHandedDamage(primary.Dice)
	}
	return primary.Dice
}

// Door: the attack assembly, at levels 1 to 3. The Martial Arts die is 1d4
// and every monk weapon's own die is at least that, so each rolls its own,
// in one hand and, when versatile, in two; the unarmed strike rolls 1d4.
func (s *MartialArtsDieSuite) TestEveryMonkWeaponAtLevelsOneToThree() {
	s.Require().NotEmpty(monkWeapons())
	for level := 1; level <= 3; level++ {
		monk := s.monkAt(level)
		s.Equal("1d4", s.rolled(s.holding(monk, "", false), level), "unarmed, level %d", level)
		for _, id := range monkWeapons() {
			s.Equal(ownDice(id, false), s.rolled(s.holding(monk, id, true), level), "%s in one hand, level %d", id, level)
			s.Equal(ownDice(id, true), s.rolled(s.holding(monk, id, false), level), "%s, other hand empty, level %d", id, level)
		}
	}
}

// Door: the attack assembly. As the die grows it overtakes a monk weapon's
// own, and never adds to it: a dagger rolls 1d6 at 5; a quarterstaff in two
// hands keeps its 1d8 at 5 and at 11 (a tie keeps the weapon's) and rolls
// 1d10 at 17. The growth is the status's data; the monk level is read from
// the numbers so later levels need not be built.
func (s *MartialArtsDieSuite) TestTheDieOvertakesAWeaponsOwnAsItGrows() {
	monk := s.monkAt(1)
	dagger := s.holding(monk, weapons.Dagger, false)
	staff := s.holding(monk, weapons.Quarterstaff, false)
	unarmed := s.holding(monk, "", false)
	for level, want := range map[int][3]string{
		5:  {"1d6", "1d8", "1d6"},
		11: {"1d8", "1d8", "1d8"},
		17: {"1d10", "1d10", "1d10"},
	} {
		s.Equal(want[0], s.rolled(dagger, level), "a dagger, level %d", level)
		s.Equal(want[1], s.rolled(staff, level), "a quarterstaff in two hands, level %d", level)
		s.Equal(want[2], s.rolled(unarmed, level), "unarmed, level %d", level)
	}
}

// Door: the attack assembly. A weapon that is not a monk weapon keeps its
// own die whatever the monk level.
func (s *MartialArtsDieSuite) TestAWeaponThatIsNotAMonkWeaponKeepsItsOwn() {
	monk := s.monkAt(1)
	for _, id := range []weapons.WeaponID{weapons.Greatclub, weapons.Longsword, weapons.LightCrossbow} {
		s.Require().False(weapons.IsMonkWeapon(id))
		s.Equal(ownDice(id, false), s.rolled(s.holding(monk, id, true), 17), "%s", id)
	}
}

// worldGame is the rulebook's statuses and two a world might give: one
// that sets only a weapon's die (heavy_hand, 1d10, as the resolution
// suite's), and a Shillelagh whose ability agrees with Martial Arts
// (dex_shillelagh: a club rolls 1d8 with Dexterity, magical).
func (s *MartialArtsDieSuite) worldGame() *status.Game {
	shapes := map[string]status.Status{
		"heavy_hand": {Title: "Heavy hand", Again: effects.Ignore,
			Effects: []status.Effect{{Name: "die", On: []effects.Subject{status.Wield},
				Do: []status.Do{status.Use{Dice: "1d10"}}}}},
		"dex_shillelagh": {Title: "Shillelagh", Again: effects.Ignore,
			Effects: []status.Effect{{Name: "club", On: []effects.Subject{status.Wield},
				When: []effects.When{{status.FacetItem: {effects.Value(weapons.Club)}}},
				Do:   []status.Do{status.Use{Ability: []effects.Value{status.Dex}, Dice: "1d8", Magical: true}}}}},
	}
	site := map[string]json.RawMessage{}
	for id, st := range shapes {
		text, err := status.Encode(st)
		s.Require().NoError(err, id)
		site[id] = text
	}
	game, err := status.RulebookGame().WithShapes(site)
	s.Require().NoError(err)
	s.Require().Empty(game.Check())
	return game
}

// Door: the attack assembly (review of rpg-project#2036, finding 1). A
// status that sets a weapon's die sets its normal damage, and the Martial
// Arts die is held to that: a monk's club under heavy_hand rolls 1d10 at
// every level, as it did before the die reached monk weapons, never a
// conflict.
func (s *MartialArtsDieSuite) TestADieSetByAnotherStatusIsTheNormalDamage() {
	game := s.worldGame()
	monk := s.monkAt(1)
	club := s.holding(monk, weapons.Club, true)
	for _, level := range []int{1, 2, 3, 5, 11, 17} {
		s.Equal("1d10", s.rolledIn(game, club, level, status.Data{ID: "heavy_hand"}), "level %d", level)
	}
}

// Door: the attack assembly (review of rpg-project#2036, finding 1). A
// monk's Shillelagh club whose ability agrees with Martial Arts rolls
// Shillelagh's 1d8 until the Martial Arts die is higher: 1d8 at levels 1
// to 11 (a tie keeps the 1d8) and 1d10 at 17.
func (s *MartialArtsDieSuite) TestAShillelaghClubTakesTheHigherDie() {
	game := s.worldGame()
	monk := s.monkAt(1)
	club := s.holding(monk, weapons.Club, true)
	for level, want := range map[int]string{1: "1d8", 2: "1d8", 3: "1d8", 5: "1d8", 11: "1d8", 17: "1d10"} {
		s.Equal(want, s.rolledIn(game, club, level, status.Data{ID: "dex_shillelagh"}), "level %d", level)
	}
}

// Door: status.ReadWield (review of rpg-project#2036, finding 2). A
// creature with no monk level holding Martial Arts (a world's gift to a
// fighter) cannot read the die on a dagger: the refusal is ErrNoNumber, so
// the projection can refuse that one attack and keep the sheet.
func (s *MartialArtsDieSuite) TestMartialArtsWithoutAMonkLevelIsErrNoNumber() {
	fighter, err := levelOneDraftOf(s.T(), classes.Fighter).ToCharacter(s.ctx, "fighter-1", events.NewEventBus())
	s.Require().NoError(err)
	armed := s.holding(fighter, weapons.Dagger, false)
	held, err := status.RulebookGame().LoadHeld(append(slices.Clone(armed.Statuses()), status.Data{ID: "martial_arts"}))
	s.Require().NoError(err)
	wielded := armed.Wielded()
	s.Require().NotEmpty(wielded)
	_, err = status.ReadWield(held, wielded[0], armed.Numbers())
	s.Require().ErrorIs(err, status.ErrNoNumber)
	s.Contains(err.Error(), `no number called "monk_level"`)
}
