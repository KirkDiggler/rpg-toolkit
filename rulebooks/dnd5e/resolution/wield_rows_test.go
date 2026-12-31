// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// wield_rows_test.go: the door against the strike, row by row
// (rpg-project#2061). Every class at every level 1 to 5 its advancement
// reaches with no pick, holding every weapon, light pairs and a weapon
// with a shield, plain, raging, under each fighting style and under
// Shillelagh: each attack the sheet can make is wielded by [WieldAttacks]
// and swung by a real strike at a wolf, and the two must say the same die,
// damage type, ability, attack bonus and damage bonus, or refuse in the
// same words.

// WieldRowsTestSuite is the door-against-strike instrument.
type WieldRowsTestSuite struct {
	suite.Suite
	ctx context.Context
}

func TestWieldRowsSuite(t *testing.T) {
	suite.Run(t, new(WieldRowsTestSuite))
}

func (s *WieldRowsTestSuite) SetupSuite() { s.ctx = context.Background() }

// rowClasses is every class in the rulebook.
var rowClasses = []classes.Class{
	classes.Barbarian, classes.Bard, classes.Cleric, classes.Druid, classes.Fighter, classes.Monk,
	classes.Paladin, classes.Ranger, classes.Rogue, classes.Sorcerer, classes.Warlock, classes.Wizard,
}

// rowSheets is class at each level 1 to 5: made through the draft with
// each level-1 question answered by its first options, then advanced with
// each level's questions answered the same way ([rowLevelChoices]), as far
// as those answers are taken.
func (s *WieldRowsTestSuite) rowSheets(class classes.Class) []*character.Data {
	draft, err := character.NewDraft(&character.DraftConfig{ID: string(class) + "-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Pat"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetClass(rowClassInput(s, class)), "%s takes its first options", class)
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 14, abilities.CON: 13,
			abilities.INT: 12, abilities.WIS: 10, abilities.CHA: 8,
		},
		Method: "standard-array",
	}))
	char, err := draft.ToCharacter(s.ctx, heroID, events.NewEventBus())
	s.Require().NoError(err)
	data, err := char.ToData()
	s.Require().NoError(err)
	out := []*character.Data{data}
	for data.Level < 5 {
		next := *data
		next.Experience = character.ExperienceThresholdForLevel(data.Level + 1)
		loaded, err := character.LoadFromData(s.ctx, &next, events.NewEventBus())
		s.Require().NoError(err)
		if _, err := loaded.Advance(s.ctx, &character.AdvanceInput{
			ClassID: class, HitPointMethod: character.HitPointMethodAverage,
			Choices: rowLevelChoices(class, data.Level+1, data),
		}); err != nil {
			s.T().Logf("%s stops at %d: %v", class, data.Level, err)
			break
		}
		data, err = loaded.ToData()
		s.Require().NoError(err)
		out = append(out, data)
	}
	return out
}

// rowLevelChoices answers what class asks at level with the first options
// each question offers that record has not already taken.
func rowLevelChoices(class classes.Class, level int, record *character.Data) []choices.ChoiceData {
	reqs := choices.GetClassRequirementsGainedAtLevel(class, level)
	var out []choices.ChoiceData
	if reqs.Subclass != nil && len(reqs.Subclass.Options) > 0 {
		sub := reqs.Subclass.Options[0]
		out = append(out, choices.ChoiceData{Category: shared.ChoiceSubclass, Source: shared.SourceClass,
			ChoiceID: reqs.Subclass.ID, SubclassSelection: &sub})
	}
	if reqs.FightingStyle != nil {
		style := reqs.FightingStyle.Options[0]
		out = append(out, choices.ChoiceData{Category: shared.ChoiceFightingStyle, Source: shared.SourceClass,
			ChoiceID: reqs.FightingStyle.ID, FightingStyleSelection: &style})
	}
	if reqs.Expertise != nil {
		var picked []skills.Skill
		for skill, rank := range record.Skills {
			if rank == shared.Proficient && len(picked) < reqs.Expertise.Count {
				picked = append(picked, skill)
			}
		}
		out = append(out, choices.ChoiceData{Category: shared.ChoiceExpertise, Source: shared.SourceClass,
			ChoiceID: reqs.Expertise.ID, ExpertiseSelection: picked})
	}
	known := map[spells.Spell]bool{}
	for _, sp := range append(append([]string(nil), record.KnownCantrips...), record.KnownSpells...) {
		known[spells.Spell(sp[strings.LastIndex(sp, ":")+1:])] = true
	}
	pick := func(options []spells.Spell, count int) []spells.Spell {
		var got []spells.Spell
		for _, sp := range options {
			if !known[sp] && len(got) < count {
				got = append(got, sp)
				known[sp] = true
			}
		}
		return got
	}
	if reqs.Cantrips != nil {
		out = append(out, choices.ChoiceData{Category: shared.ChoiceCantrips, Source: shared.SourceClass,
			ChoiceID: reqs.Cantrips.ID, SpellSelection: pick(reqs.Cantrips.Options, reqs.Cantrips.Count)})
	}
	if reqs.Spellbook != nil {
		out = append(out, choices.ChoiceData{Category: shared.ChoiceSpells, Source: shared.SourceClass,
			ChoiceID: reqs.Spellbook.ID, SpellSelection: pick(reqs.Spellbook.Options, reqs.Spellbook.Count)})
	}
	return out
}

// rowClassInput answers class's level-1 questions with the first options
// each offers.
func rowClassInput(s *WieldRowsTestSuite, class classes.Class) *character.SetClassInput {
	reqs := choices.GetClassRequirements(class)
	s.Require().NotNil(reqs, "%s has level-1 requirements", class)
	input := &character.SetClassInput{ClassID: class}
	if reqs.Subclass != nil && len(reqs.Subclass.Options) > 0 {
		input.SubclassID = reqs.Subclass.Options[0]
		reqs = choices.GetClassRequirementsWithSubclass(class, 1, input.SubclassID)
	}
	answer := &input.Choices
	if reqs.Skills != nil {
		answer.Skills = append(answer.Skills, reqs.Skills.Options[:reqs.Skills.Count]...)
	}
	if reqs.Expertise != nil {
		answer.Expertise = answer.Skills[:reqs.Expertise.Count]
	}
	if reqs.FightingStyle != nil {
		answer.FightingStyle = reqs.FightingStyle.Options[0]
	}
	if reqs.Tools != nil {
		for _, tool := range reqs.Tools.Options[:reqs.Tools.Count] {
			answer.Tools = append(answer.Tools, shared.SelectionID(tool))
		}
	}
	if reqs.Cantrips != nil {
		answer.Cantrips = append([]spells.Spell(nil), reqs.Cantrips.Options[:reqs.Cantrips.Count]...)
	}
	if reqs.Spellbook != nil {
		answer.Spells = append([]spells.Spell(nil), reqs.Spellbook.Options[:reqs.Spellbook.Count]...)
	}
	for _, eq := range reqs.Equipment {
		option := eq.Options[0]
		selection := character.EquipmentChoiceSelection{ChoiceID: eq.ID, OptionID: shared.SelectionID(option.ID)}
		for _, category := range option.CategoryChoices {
			for _, item := range category.Options[:category.Choose] {
				selection.CategorySelections = append(selection.CategorySelections, item.ID)
			}
		}
		answer.Equipment = append(answer.Equipment, selection)
	}
	return input
}

// rowHands is one way a sheet holds its hands: main and off are item ids,
// "" for an empty hand; off may be a shield.
type rowHands struct{ main, off string }

// rowHandsAll is empty hands, every weapon alone in the main hand, five
// light pairs and three weapons with a shield.
func rowHandsAll() []rowHands {
	out := []rowHands{{}}
	ids := make([]string, 0, len(weapons.All))
	for id := range weapons.All {
		if id == weapons.UnarmedStrike {
			continue
		}
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, id := range ids {
		out = append(out, rowHands{main: id})
	}
	for _, pair := range [][2]weapons.WeaponID{
		{weapons.Dagger, weapons.Dagger}, {weapons.Shortsword, weapons.Shortsword}, {weapons.Scimitar, weapons.Dagger},
		{weapons.Handaxe, weapons.Handaxe}, {weapons.Club, weapons.LightHammer},
	} {
		out = append(out, rowHands{main: string(pair[0]), off: string(pair[1])})
	}
	for _, main := range []weapons.WeaponID{weapons.Longsword, weapons.Spear, weapons.Club} {
		out = append(out, rowHands{main: string(main), off: string(armor.Shield)})
	}
	return out
}

// held is record holding hands, carried: its slots set to nothing else.
func (h rowHands) held(record *character.Data) *character.Data {
	record.EquipmentSlots = character.EquipmentSlots{}
	for slot, id := range map[character.InventorySlot]string{character.SlotMainHand: h.main, character.SlotOffHand: h.off} {
		if id == "" {
			continue
		}
		kind := shared.EquipmentTypeWeapon
		if id == string(armor.Shield) {
			kind = shared.EquipmentTypeArmor
		}
		record.Inventory = append(record.Inventory, character.InventoryItemData{Type: kind, ID: id, Quantity: 1})
		record.EquipmentSlots[slot] = id
	}
	return record
}

// rowVariant is the statuses a row's sheet holds beside its own.
type rowVariant struct {
	name string
	with func(record *character.Data) *character.Data
}

// rowVariants is a sheet as it is, and, where they apply to it: raging (a
// barbarian), each other fighting style in place of its own (a sheet that
// holds one), and Shillelagh on a main-hand club or quarterstaff.
func rowVariants(record *character.Data, hands rowHands) []rowVariant {
	out := []rowVariant{{name: "plain", with: func(r *character.Data) *character.Data { return r }}}
	if record.ClassID == classes.Barbarian {
		out = append(out, rowVariant{name: "raging", with: func(r *character.Data) *character.Data {
			r.Statuses = append(r.Statuses, status.Data{ID: "raging", With: map[string]any{"damage_bonus": 2}})
			return r
		}})
	}
	own := slices.IndexFunc(record.Statuses, func(d status.Data) bool { return strings.HasPrefix(d.ID, "fighting_style_") })
	if own >= 0 {
		for _, style := range []string{"archery", "dueling", "great_weapon_fighting", "two_weapon_fighting"} {
			id := "fighting_style_" + style
			if record.Statuses[own].ID == id {
				continue
			}
			out = append(out, rowVariant{name: style, with: func(r *character.Data) *character.Data {
				r.Statuses[own] = status.Data{ID: id}
				return r
			}})
		}
	}
	if hands.main == string(weapons.Club) || hands.main == string(weapons.Quarterstaff) {
		item := hands.main
		out = append(out, rowVariant{name: "shillelagh", with: func(r *character.Data) *character.Data {
			r.Statuses = append(r.Statuses, status.Data{ID: "shillelagh",
				With: map[string]any{"slot": string(character.SlotMainHand), "item": item, "ability": "wis"}})
			return r
		}})
	}
	return out
}

// rowDefinitions is every attack record can make as the sheet assembles
// it: each hand's, the two-weapon bonus attack, the Martial Arts bonus
// strike and the bonus melee attack, each when the sheet can make it.
func (s *WieldRowsTestSuite) rowDefinitions(record *character.Data) []combatActions.Definition {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	var out []combatActions.Definition
	if d, err := character.AssembleAttack(sheet, &character.AssembleAttackInput{Slot: character.SlotMainHand}); err == nil && d.Attack != nil {
		out = append(out, d)
	}
	if record.EquipmentSlots.Get(character.SlotOffHand) != "" {
		if d, err := character.AssembleAttack(sheet, &character.AssembleAttackInput{Slot: character.SlotOffHand}); err == nil && d.Attack != nil {
			out = append(out, d)
		}
	}
	if character.CanMakeOffHandAttack(sheet) {
		if price, err := character.CostOfOffHandAttack(sheet); err == nil {
			if d, err := character.AssembleOffHandAttack(sheet, &character.AssembleOffHandAttackInput{Cost: price}); err == nil {
				out = append(out, d)
			}
		}
	}
	if character.CanMakeMartialArtsBonusAttack(sheet) {
		if price, err := character.CostOfMartialArtsBonusAttack(sheet); err == nil {
			if d, err := character.AssembleMartialArtsBonusAttack(sheet, &character.AssembleMartialArtsBonusAttackInput{Cost: price}); err == nil {
				out = append(out, d)
			}
		}
	}
	if character.CanMakeBonusMeleeAttack(sheet) {
		if price, err := character.CostOfBonusMeleeAttack(sheet); err == nil {
			if d, err := character.AssembleBonusMeleeAttack(sheet, &character.AssembleBonusMeleeAttackInput{Cost: price}); err == nil {
				out = append(out, d)
			}
		}
	}
	return out
}

// rowStrike swings definition from record at a wolf (AC 13) in game with
// every d20 a 15 and every other die a 1.
func (s *WieldRowsTestSuite) rowStrike(game *status.Game, record *character.Data, definition combatActions.Definition) (StrikeOutcome, error) {
	return s.rowSwing(game, record, definition, false)
}

// rowSwing is rowStrike, an opportunity attack when opportunity.
func (s *WieldRowsTestSuite) rowSwing(
	game *status.Game, record *character.Data, definition combatActions.Definition, opportunity bool,
) (StrikeOutcome, error) {
	roller := facedRoller{d20: 15, other: 1}
	out, err := Resolve(s.ctx, &Input{Game: game,
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: cloneRecord(s, record)}},
		Machine:      NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: definition, Roller: roller, Opportunity: opportunity}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	})
	if err != nil {
		return StrikeOutcome{}, err
	}
	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	return outcome, nil
}

// cloneRecord is a copy of record sharing nothing with it.
func cloneRecord(s *WieldRowsTestSuite, record *character.Data) *character.Data {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	data, err := sheet.ToData()
	s.Require().NoError(err)
	return data
}

// rowSaid is one row as the door or the strike says it.
type rowSaid struct {
	die, kind   string
	abilityMod  int
	attackBonus int
	damageBonus int
}

// doorSays is the door's row: its definition's primary die, type and
// ability, and the whole attack and damage bonus it reports.
func doorSays(w WieldedAttack) rowSaid {
	attack := w.Definition.Attack
	out := rowSaid{attackBonus: w.AttackBonus(), damageBonus: w.DamageBonus()}
	if p, ok := primaryDamage(attack); ok {
		out.die, out.kind = p.Dice, string(p.Type)
	}
	if attack.Ability != nil {
		out.abilityMod = attack.Ability.Modifier
	}
	return out
}

// strikeSays is the strike's row, read off what it rolled: the weapon
// component's notation and type, the ability modifier its ability
// component adds (the door's own, abilityMod, when the blow adds none: an
// off-hand attack adds no positive modifier), the attack total less the
// d20, and every flat amount a status added to the blow.
func strikeSays(o StrikeOutcome, abilityMod int) rowSaid {
	out := rowSaid{attackBonus: o.Total - o.Roll, abilityMod: abilityMod}
	for _, c := range o.DamageComponents {
		switch c.Source {
		case dnd5eEvents.DamageSourceWeapon:
			if out.die == "" && c.Roll.Dice != nil {
				out.die = fmt.Sprintf("%dd%d", len(c.Roll.Dice.OriginalRolls), c.Roll.Dice.DieSize)
				out.kind = string(c.DamageType)
			}
		case dnd5eEvents.DamageSourceAbility:
			if c.Roll.Modifier != nil && *c.Roll.Modifier != 0 {
				out.abilityMod = *c.Roll.Modifier
			}
		case dnd5eEvents.DamageSourceStatus:
			if c.Roll.Modifier != nil {
				out.damageBonus += *c.Roll.Modifier
			}
		}
	}
	return out
}

// TestTheDoorSaysWhatTheStrikeRolls: across every row, the door and the
// strike agree on the die, the damage type, the attack bonus and the
// damage bonus, or both refuse in the same words; no row's refusal fails
// another's.
func (s *WieldRowsTestSuite) TestTheDoorSaysWhatTheStrikeRolls() {
	game := rulebookGame()
	rows, refused, bonused := 0, 0, 0
	var mismatches []string
	for _, class := range rowClasses {
		sheets := s.rowSheets(class)
		levels := make([]int, 0, len(sheets))
		for _, sheet := range sheets {
			levels = append(levels, sheet.Level)
		}
		s.T().Logf("%s at levels %v", class, levels)
		for _, sheet := range sheets {
			for _, hands := range rowHandsAll() {
				for _, variant := range rowVariants(sheet, hands) {
					record := variant.with(hands.held(cloneRecord(s, sheet)))
					definitions := s.rowDefinitions(record)
					if len(definitions) == 0 {
						continue
					}
					door, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: game, Character: record, Definitions: definitions})
					s.Require().NoError(err, "%s %d %v %s: one row never fails the call", class, sheet.Level, hands, variant.name)
					for i, definition := range definitions {
						rows++
						name := fmt.Sprintf("%s %d %s/%s %s %s", class, sheet.Level, hands.main, hands.off, variant.name, definition.Name)
						outcome, strikeErr := s.rowStrike(game, record, definition)
						if door.Attacks[i].Refused != nil {
							refused++
							if strikeErr == nil || strikeErr.Error() != door.Attacks[i].Refused.Error() &&
								!strings.Contains(strikeErr.Error(), door.Attacks[i].Refused.Error()) {
								mismatches = append(mismatches, fmt.Sprintf("%s: door refuses %q, strike %v", name, door.Attacks[i].Refused, strikeErr))
							}
							continue
						}
						if strikeErr != nil {
							mismatches = append(mismatches, fmt.Sprintf("%s: door wields, strike refuses %v", name, strikeErr))
							continue
						}
						said := doorSays(door.Attacks[i])
						if len(door.Attacks[i].Bonuses) > 0 {
							bonused++
						}
						if rolled := strikeSays(outcome, said.abilityMod); rolled != said {
							mismatches = append(mismatches, fmt.Sprintf("%s: door %+v, strike %+v", name, said, rolled))
						}
					}
				}
			}
		}
	}
	s.T().Logf("%d rows, %d refused alike, %d carrying a status bonus", rows, refused, bonused)
	for i, m := range mismatches {
		if i < 15 {
			s.T().Log(m)
		}
	}
	s.Empty(mismatches, "%d of %d rows disagree", len(mismatches), rows)
	s.Greater(bonused, 0, "the rows include status bonuses")
}
