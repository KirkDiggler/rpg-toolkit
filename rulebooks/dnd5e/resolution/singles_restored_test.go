// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// Restored from adddf575, one test each from protection_strike_test,
// strike_test, projection_facts_test, character_roller_binding_test,
// and check_monster_test, their condition fixtures ported to
// statuses.

const statusProtectorID = "protector-1"

// statusProtector is a fighter holding fighting_style_protection, a shield
// in the off hand and its reaction unspent: placement alone decides.
func statusProtector() *character.Data {
	return &character.Data{
		ID: statusProtectorID, PlayerID: "player-2", Name: "Protector", Level: 1, ClassID: "fighter", RaceID: "human",
		AbilityScores: shared.AbilityScores{"str": 16, "dex": 12, "con": 14, "int": 10, "wis": 12, "cha": 8},
		HitPoints:     12, MaxHitPoints: 12, ProficiencyBonus: 2,
		Inventory:      []character.InventoryItemData{{Type: shared.EquipmentTypeArmor, ID: armor.Shield, Quantity: 1}},
		EquipmentSlots: character.EquipmentSlots{character.SlotOffHand: armor.Shield},
		Statuses:       []status.Data{{ID: "fighting_style_protection"}},
		ActionEconomy: &character.ActionEconomyData{
			TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
		},
	}
}

// statusProtectionWorld places the wolf and the hero side by side and, when
// asked, the protector beside the hero.
func statusProtectionWorld(t *testing.T, placeProtector bool) encounter.EncounterData {
	t.Helper()
	members := []encounter.MemberInput{
		{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 1, Y: 1}},
		{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
	}
	if placeProtector {
		members = append(members, encounter.MemberInput{ID: statusProtectorID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 1}})
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:   encounter.FieldInput{Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room", 0, 10, 4)}},
		Members: members,
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	require.NoError(t, err)
	return enc.ToData()
}

// wolfBitesBesideStatusProtector is the wolf biting the hero with the
// protector in the cast, placed or not.
func wolfBitesBesideStatusProtector(t *testing.T, placeProtector bool, roller *actionRoller) *Output {
	t.Helper()
	out, err := Resolve(context.Background(), &Input{Game: rulebookGame(),
		World:        statusProtectionWorld(t, placeProtector),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: actionHero()}, {Character: statusProtector()}},
		Machine:      NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	})
	require.NoError(t, err)
	return out
}

// statusProtectorReactions is the protector's reactions as the call left
// them.
func statusProtectorReactions(out *Output) int {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == statusProtectorID && sheet.ActionEconomy != nil {
			return sheet.ActionEconomy.ReactionsRemaining
		}
	}
	return statusProtector().ActionEconomy.ReactionsRemaining
}

// TestAnUnplacedProtectorDoesNotProtect: a protector in the cast but not
// on the map stands beside nobody, so the attack goes ahead without
// Protection — not offered — and its reaction is not spent.
func TestAnUnplacedProtectorDoesNotProtect(t *testing.T) {
	out := wolfBitesBesideStatusProtector(t, false, &actionRoller{singles: []int{15}, damage: [][]int{{3}}})
	require.Nil(t, out.Posed, "nobody is asked about Protection")
	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.Equal(t, 15, outcome.Roll, "one die, no disadvantage from an unplaced protector (the script holds no pair)")
	require.Equal(t, 1, statusProtectorReactions(out), "nothing was spent")
}

// TestAPlacedProtectorBesideTheTargetImposesDisadvantage is the control:
// placed beside the hero, the protector is offered Protection; taking it
// imposes disadvantage and spends the reaction.
func TestAPlacedProtectorBesideTheTargetImposesDisadvantage(t *testing.T) {
	paused := wolfBitesBesideStatusProtector(t, true, &actionRoller{})
	require.NotNil(t, paused.Posed, "the protector is asked")
	require.Equal(t, statusProtectorID, paused.Posed.Ask.Audience)

	machine, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(""),
		Roller: &actionRoller{pairs: [][]int{{15, 4}}, damage: [][]int{{3}}}})
	require.NoError(t, err)
	out, err := Resolve(context.Background(), &Input{Game: rulebookGame(),
		World:        statusProtectionWorld(t, true),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: actionHero()}, {Character: statusProtector()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	})
	require.NoError(t, err)
	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.Equal(t, 4, outcome.Roll, "Protection imposes disadvantage: the lower of the pair")
	require.Equal(t, 0, statusProtectorReactions(out), "the reaction was spent")
}

// TestKnockingDownAnAlreadyProneTargetLeavesOneProne: a claw that knocks
// down an already-prone target leaves ONE prone, not two records.
func TestKnockingDownAnAlreadyProneTargetLeavesOneProne(t *testing.T) {
	definition := validMeleeDefinition()
	definition.Attack.Damage = nil
	definition.Attack.OnHitStatuses = []combatActions.StatusGiving{{ID: "prone"}}
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "prone"}}

	out, err := resolveHeroStrike(t, hero, NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID,
		Definition: definition, Roller: &actionRoller{pairs: [][]int{{20, 20}}}}))
	require.NoError(t, err)
	var after *character.Data
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == heroID {
			after = sheet
		}
	}
	require.NotNil(t, after, "the hero came back to be saved")
	assert.Len(t, twinHeld(after.Statuses, "prone"), 1, "one prone, not two records sharing an address")
}

// monkWithAClub is a level-1 monk (STR 16, DEX 14, WIS 12: +3, +2, +1)
// holding a club in the main hand, holding held.
func (s *ProjectionTestSuite) monkWithAClub(held ...status.Data) *character.Data {
	record := s.barbarian(held...)
	record.ClassID = classes.Monk
	record.WeaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponSimple}
	record.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: weapons.Club, Quantity: 1}}
	record.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: weapons.Club}
	return record
}

// shillelaghOnTheClub is Shillelagh on the main-hand club, swung with
// Wisdom.
func shillelaghOnTheClub() status.Data {
	return status.Data{ID: "shillelagh", With: map[string]any{"slot": string(character.SlotMainHand), "item": weapons.Club, "ability": "wis"}}
}

// TestCompetingAbilityOffersAreThePlayersChoice: a monk holding a
// Shillelagh club has Martial Arts (Dexterity) and Shillelagh (Wisdom,
// 1d8) both changing how the club attacks. Competing offers on one attack
// are the player's choice and are never resolved by the sheet (design
// ruling R22): with no pick made, the swing is refused with the conflict
// ([status.UseConflict], naming both), never [ErrBadAttack]. The sheet
// still projects: the club is listed Unavailable from the main hand in the
// strike's own words, the off hand's dagger (which only Martial Arts
// answers) projects, and so do armor class and the sheet.
func (s *ProjectionTestSuite) TestCompetingAbilityOffersAreThePlayersChoice() {
	record := s.monkWithAClub(status.Data{ID: "martial_arts"}, shillelaghOnTheClub())
	record.Inventory = append(record.Inventory, character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: weapons.Dagger, Quantity: 1})
	record.EquipmentSlots[character.SlotOffHand] = weapons.Dagger

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: rulebookGame(), Character: record})
	s.Require().NoError(err, "one hand's conflict does not refuse the sheet")
	s.Require().Len(out.Unavailable, 1)
	refused := out.Unavailable[0]
	s.Equal(character.SlotMainHand, refused.Slot)
	s.Equal(weapons.Club, refused.Action.ID)
	s.Require().Len(refused.Refused, 2, "one step per competing copy")
	s.Equal([]string{"Martial Arts", "Shillelagh"}, []string{refused.Refused[0].Name, refused.Refused[1].Name})
	for _, step := range refused.Refused {
		s.Equal("Martial Arts and Shillelagh both change how this weapon attacks; the choice is yours and none was made", step.Why)
	}
	s.Require().Len(out.Actions, 1, "the off hand's dagger projects")
	s.Equal(weapons.Dagger, out.Actions[0].Ref.ID)
	s.NotNil(out.ArmorClass)
	s.Equal(projectedHeroID, out.Sheet.ID)

	record.ID = heroID
	loaded, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	club, err := character.AssembleAttack(loaded, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)
	roller := &facesRoller{faces: []int{15, 3}}
	_, strikeErr := Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: record}},
		Machine:      NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: club, Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	})
	s.Require().ErrorIs(strikeErr, status.ErrUseConflict, "the swing is refused: no pick was made")
	s.NotErrorIs(strikeErr, ErrBadAttack)
	var struck *status.UseConflict
	s.Require().ErrorAs(strikeErr, &struck)
	s.Equal(refused.Refused[0].Why, struck.Error(), "the same refusal, in the same words")
	kind, steps, ok := refusalOf(strikeErr)
	s.Require().True(ok)
	s.Equal(heldAs(refused.Refused, heroID), steps, "the strike is refused in the same steps")
	s.Equal(refused.RefusedFor, kind)
}

// heavyHandSite is a world status that sets a held weapon's die to 1d10,
// to meet Shillelagh's 1d8 on one club.
const heavyHandSite = `{"heavy_hand": {"again": "replace", "effects": [{"on": ["weapon"], "do": [{"kind": "use", "dice": "1d10"}]}]}}`

// heavyHandGame is the rulebook's game with [heavyHandSite] in it.
func (s *ProjectionTestSuite) heavyHandGame() *status.Game {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(heavyHandSite), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	return game
}

// TestTwoStatusesSettingDifferentDiceAreRefusedByName: a monk's club under
// Shillelagh (1d8) and a status that sets it to 1d10 cannot be both. The
// sheet still projects (one hand's conflict is not the sheet's): the club
// is left out of Actions and listed Unavailable, from the main hand, with
// a [status.UseConflict] naming both statuses and that the choice is the
// player's (the player's words), never [ErrBadAttack].
func (s *ProjectionTestSuite) TestTwoStatusesSettingDifferentDiceAreRefusedByName() {
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: s.heavyHandGame(),
		Character: s.monkWithAClub(shillelaghOnTheClub(), status.Data{ID: "heavy_hand"})})
	s.Require().NoError(err, "one hand's conflict does not refuse the sheet")
	s.Empty(out.Actions, "the club is not offered")
	s.Require().Len(out.Unavailable, 1)
	refused := out.Unavailable[0]
	s.Equal(character.SlotMainHand, refused.Slot)
	s.Equal(weapons.Club, refused.Action.ID)
	s.Require().Len(refused.Refused, 2, "one step per competing copy")
	s.Equal([]string{"Shillelagh", "heavy_hand"}, []string{refused.Refused[0].Name, refused.Refused[1].Name})
	s.Equal("Shillelagh and heavy_hand both change how this weapon attacks; the choice is yours and none was made",
		refused.Refused[1].Why)
}

// TestTheOtherHandStillProjectsBesideAConflictedOne: the same monk holds a
// dagger in the off hand, which only the 1d10 status sets: the dagger
// projects (at 1d10) while the club is listed Unavailable, and the sheet's
// armor class and facts project as they would.
func (s *ProjectionTestSuite) TestTheOtherHandStillProjectsBesideAConflictedOne() {
	record := s.monkWithAClub(shillelaghOnTheClub(), status.Data{ID: "heavy_hand"})
	record.Inventory = append(record.Inventory, character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: weapons.Dagger, Quantity: 1})
	record.EquipmentSlots[character.SlotOffHand] = weapons.Dagger

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: s.heavyHandGame(), Character: record})
	s.Require().NoError(err)
	s.Require().Len(out.Unavailable, 1)
	s.Equal(character.SlotMainHand, out.Unavailable[0].Slot)
	s.Require().Len(out.Actions, 1, "the off hand's dagger projects")
	s.Equal(weapons.Dagger, out.Actions[0].Ref.ID)
	s.Require().NotEmpty(out.Actions[0].Attack.Damage)
	s.Equal("1d10", out.Actions[0].Attack.Damage[0].Dice, "set by the one status that answers it")
	s.NotNil(out.ArmorClass)
	s.Equal(projectedHeroID, out.Sheet.ID)
}

// TestTheListedReasonIsTheStrikesRefusal: the reason the projection lists
// for the club is the error a strike with that club is refused with.
func (s *ProjectionTestSuite) TestTheListedReasonIsTheStrikesRefusal() {
	record := s.monkWithAClub(shillelaghOnTheClub(), status.Data{ID: "heavy_hand"})
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: s.heavyHandGame(), Character: record})
	s.Require().NoError(err)
	s.Require().Len(out.Unavailable, 1)

	record.ID = heroID
	loaded, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	club, err := character.AssembleAttack(loaded, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)
	roller := &facesRoller{faces: []int{15, 3}}
	_, strikeErr := Resolve(s.ctx, &Input{Game: s.heavyHandGame(),
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: record}},
		Machine:      NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: club, Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	})
	s.Require().ErrorIs(strikeErr, status.ErrUseConflict, "the strike is refused")
	kind, steps, ok := refusalOf(strikeErr)
	s.Require().True(ok)
	s.Equal(heldAs(out.Unavailable[0].Refused, heroID), steps, "the same refusal, in the same steps")
	s.Equal(out.Unavailable[0].RefusedFor, kind)
}

// TestNoConflictListsNothingUnavailable: the monk's club under Shillelagh
// alone projects, and nothing is listed Unavailable.
func (s *ProjectionTestSuite) TestNoConflictListsNothingUnavailable() {
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: s.heavyHandGame(),
		Character: s.monkWithAClub(shillelaghOnTheClub())})
	s.Require().NoError(err)
	s.Empty(out.Unavailable)
	s.NotEmpty(out.Actions)
}

// TestResolveBindsOneRollerToTheMachineAndTheStatus: one caller-authored
// script feeds every random decision — the attack, the weapon pool, then
// the Great Weapon Fighting reroll the status asks for.
func TestResolveBindsOneRollerToTheMachineAndTheStatus(t *testing.T) {
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{15}},
		{count: 2, sides: 6, faces: []int{1, 5}},
		{count: 1, sides: 6, faces: []int{4}},
	}}
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "fighting_style_great_weapon_fighting"}}

	out, err := Resolve(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: hero}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine:      NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: greatswordDefinition(), Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	})
	require.NoError(t, err)
	assert.Equal(t, []string{"Roll(d20)", "RollN(2,d6)", "Roll(d6)"}, roller.calls)
	assert.Empty(t, roller.script, "the interaction consumed the complete caller-authored script")
	outcome, ok := out.Outcome.(StrikeOutcome)
	require.True(t, ok)
	require.True(t, outcome.Hit)
	assert.Equal(t, 12, outcome.Damage, "GWF subtotal 9 plus Strength 3")
}

// TestAMonsterIsNeverPosed: a monster's check never pauses on its own
// Guidance: a creature nobody plays answers with the default chooser,
// which takes it (finding 15; the legacy test also asked the bus was torn
// down — a bus subject, dropped).
func (s *MonsterCheckTestSuite) TestAMonsterIsNeverPosed() {
	guided := status.Data{ID: "guided", With: map[string]any{status.GiverHole: "cleric-1"}}
	s.roller.pair = []int{2} // the guidance d4, thrown as a group of one
	out, err := s.check(s.guard(guided), route(skills.Perception, 5))
	s.Require().NoError(err)
	s.Nil(out.Posed, "a monster is never posed")
	s.Equal(9, out.Result.Total, "3 + WIS 2 + trained 2 + the guidance's 2: the default chooser took it")
}

// TestACastPauseTellsItsConcentrationAtThePause, restored from adddf575
// pause_scenes_test.go: Thunderclap catches the concentrating hero first
// and the resistance-holding ally second. The hero's check — made, or
// failed with the break it caused — is told on the PAUSED output with its
// roll, once; the resume tells none of it again.
func (s *CastTwinTestSuite) TestACastPauseTellsItsConcentrationAtThePause() {
	for name, tc := range map[string]struct {
		d20  int
		made bool
	}{
		"a made check":   {d20: 10, made: true},
		"a failed check": {d20: 5},
	} {
		s.Run(name, func() {
			hero := s.fixtures.saver(40)
			hero.Statuses = heldBaneConcentration()
			ally := s.fixtures.saver(40)
			ally.ID = allyID
			ally.Statuses = []status.Data{{ID: "resistance", With: map[string]any{status.GiverHole: "cleric-1"}}}
			cast := []Participant{{Character: hero}, {Character: ally}, {Character: s.fixtures.bard(1)}, {Monster: s.fixtures.wolfData()}}
			roller := &facedRoller{d20: tc.d20, other: 4}
			machine, err := NewAction(&ActionInput{
				Definition: *thunderclapDefinition(), AttackerID: bardID,
				AreaMembers: []string{heroID, allyID}, Roller: roller,
			})
			s.Require().NoError(err)

			room := s.fixtures.worldWith(encounter.MemberInput{ID: allyID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 2}})
			paused, err := s.resolveIn(room, machine, roller, castCost(), cast...)
			s.Require().NoError(err)
			s.Require().NotNil(paused.Posed, "the ally's save is offered its die")
			s.Nil(paused.Outcome, "a cast is one told unit")
			if tc.made {
				s.Require().Len(paused.ConcentrationChecks, 1, "the made check is told at the pause")
				s.Equal(encounter.MemberID(heroID), paused.ConcentrationChecks[0].Save.Saver)
				s.Equal(tc.d20, paused.ConcentrationChecks[0].Save.Roll, "with its roll")
				s.Empty(paused.ConcentrationBreaks)
			} else {
				s.Empty(paused.ConcentrationChecks, "a failed check is told as the break it caused")
				s.Require().Len(paused.ConcentrationBreaks, 1, "the break is told at the pause")
				s.Require().NotNil(paused.ConcentrationBreaks[0].Save, "with the roll that failed")
			}

			resumeMachine, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Decline(), Roller: roller})
			s.Require().NoError(err)
			resumed, err := s.resolveIn(room, resumeMachine, roller, nil, cast...)
			s.Require().NoError(err)
			s.Empty(resumed.ConcentrationChecks, "the resume tells no check again")
			s.Empty(resumed.ConcentrationBreaks, "nor the break")
		})
	}
}
