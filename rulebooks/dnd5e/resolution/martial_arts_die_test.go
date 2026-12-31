// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// MartialArtsDieTestSuite: a monk weapon rolls the Martial Arts die or its
// own, whichever is higher (rpg-project#2036), read where an attack's
// statuses change it ([wieldedAttack]) and proved at both doors that read
// it: the sheet's projection ([ProjectCharacter], its Actions and its
// equipment line) and a rolled strike ([NewStrike]: the die the roller is
// asked for). The monks are made through the draft and advanced level by
// level, so monk_level is the sheet's own.
type MartialArtsDieTestSuite struct {
	suite.Suite

	ctx   context.Context
	monks map[int]*character.Data
}

func TestMartialArtsDieSuite(t *testing.T) {
	suite.Run(t, new(MartialArtsDieTestSuite))
}

func (s *MartialArtsDieTestSuite) SetupSuite() {
	s.ctx = context.Background()
	s.monks = map[int]*character.Data{}
}

// dieLevels are the levels the brief names: 1 to 3 (1d4), and where the
// die grows (5: 1d6, 11: 1d8, 17: 1d10).
var dieLevels = []int{1, 2, 3, 5, 11, 17}

// martialArtsDie is the Martial Arts die at a monk level, as the rule
// table says it (2014 PHB, the Monk table).
func martialArtsDie(level int) string {
	switch {
	case level >= 17:
		return "1d10"
	case level >= 11:
		return "1d8"
	case level >= 5:
		return "1d6"
	default:
		return "1d4"
	}
}

// monkSites are two statuses a world might give, beside the rulebook's:
// heavy_hand sets a held weapon's die to 1d10 (a replacement, as this
// suite's [heavyHandSite]), and keen_edge is a magic weapon's +1: a flat
// bonus to the attack and its damage, no die.
const monkSites = `{
  "heavy_hand": {"again": "replace", "effects": [{"on": ["weapon"], "do": [{"kind": "use", "dice": "1d10"}]}]},
  "keen_edge": {"again": "replace", "effects": [
    {"on": ["attack"], "do": [{"kind": "bonus", "amount": 1}]},
    {"on": ["damage"], "do": [{"kind": "bonus", "amount": 1}]}]}
}`

// game is the rulebook's statuses with [monkSites] in them.
func (s *MartialArtsDieTestSuite) game() *status.Game {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(monkSites), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	return game
}

// monkAt is a human monk (DEX 15, 16 with the human +1: +3) made through the draft and advanced to
// level, empty-handed, its record as saved. The monk's level 3 asks no
// tradition yet, and none of these levels asks anything.
func (s *MartialArtsDieTestSuite) monkAt(level int) *character.Data {
	if saved, ok := s.monks[level]; ok {
		return cloneData(s, saved)
	}
	draft, err := character.NewDraft(&character.DraftConfig{ID: "monk-draft", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Kirin"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	reqs := choices.GetClassRequirements(classes.Monk)
	s.Require().NotNil(reqs)
	answer := character.ClassChoices{
		Skills: append([]skills.Skill(nil), reqs.Skills.Options[:reqs.Skills.Count]...),
		Equipment: []character.EquipmentChoiceSelection{
			{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
			{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackExplorer},
		},
	}
	if reqs.Tools != nil {
		answer.Tools = reqs.Tools.Options[:reqs.Tools.Count]
	}
	s.Require().NoError(draft.SetClass(&character.SetClassInput{ClassID: classes.Monk, Choices: answer}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 12, abilities.DEX: 15, abilities.CON: 13,
			abilities.INT: 10, abilities.WIS: 14, abilities.CHA: 8,
		},
		Method: "standard-array",
	}))
	char, err := draft.ToCharacter(s.ctx, heroID, events.NewEventBus())
	s.Require().NoError(err)
	data, err := char.ToData()
	s.Require().NoError(err)
	for data.Level < level {
		data.Experience = character.ExperienceThresholdForLevel(data.Level + 1)
		loaded, err := character.LoadFromData(s.ctx, data, events.NewEventBus())
		s.Require().NoError(err)
		_, err = loaded.Advance(s.ctx, &character.AdvanceInput{
			ClassID: classes.Monk, HitPointMethod: character.HitPointMethodAverage,
			Choices: s.monkAnswers(loaded),
		})
		s.Require().NoError(err, "level %d", data.Level+1)
		data, err = loaded.ToData()
		s.Require().NoError(err)
	}
	s.Require().Equal(level, data.Level)
	s.monks[level] = data
	return cloneData(s, data)
}

// monkAnswers answers what the monk's next level asks: at level 3 its
// Monastic Tradition, the Way of the Open Hand (rpg-toolkit#3226), and
// nothing at a level that asks nothing. Any other question fails here,
// by name, rather than being answered by a guess.
func (s *MartialArtsDieTestSuite) monkAnswers(monk *character.Character) []choices.ChoiceData {
	reqs := monk.NextLevelRequirements()
	if reqs == nil || reqs.Subclass == nil {
		return nil
	}
	tradition := classes.OpenHand
	s.Require().Contains(reqs.Subclass.Options, tradition, "the Way of the Open Hand is a Monastic Tradition")
	return []choices.ChoiceData{{
		Category: shared.ChoiceSubclass, Source: shared.SourceClass, ChoiceID: reqs.Subclass.ID,
		SubclassSelection: &tradition,
	}}
}

// cloneData is a copy of d that shares nothing with it.
func cloneData(s *MartialArtsDieTestSuite, d *character.Data) *character.Data {
	text, err := json.Marshal(d)
	s.Require().NoError(err)
	var out character.Data
	s.Require().NoError(json.Unmarshal(text, &out))
	return &out
}

// holding is record with main in the main hand ("" for none) and off in
// the off hand ("" for none), carried, and held also holding.
func holding(record *character.Data, main, off weapons.WeaponID, held ...status.Data) *character.Data {
	record.EquipmentSlots = character.EquipmentSlots{}
	for slot, id := range map[character.InventorySlot]weapons.WeaponID{character.SlotMainHand: main, character.SlotOffHand: off} {
		if id == "" {
			continue
		}
		record.Inventory = append(record.Inventory, character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: id, Quantity: 1})
		record.EquipmentSlots[slot] = id
	}
	record.Statuses = append(record.Statuses, held...)
	return record
}

// grip is one way a monk holds its main-hand weapon: alone (versatile
// weapons in two hands), or with a dagger in the off hand (in one).
type grip struct {
	name string
	main weapons.WeaponID
	off  weapons.WeaponID
}

// own is the die the sheet assembles for the main hand in this grip,
// before any status: the weapon's and the grip's alone.
func (s *MartialArtsDieTestSuite) own(record *character.Data) string {
	return s.primaryDice(s.assembled(record).Attack)
}

// assembled is the record's main-hand attack as the sheet assembles it, as
// a host hands it to a strike.
func (s *MartialArtsDieTestSuite) assembled(record *character.Data) combatActions.Definition {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	definition, err := character.AssembleAttack(sheet, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)
	s.Require().NotNil(definition.Attack)
	return definition
}

// primaryDice is attack's primary damage dice.
func (s *MartialArtsDieTestSuite) primaryDice(attack *combatActions.AttackProfile) string {
	s.Require().NotNil(attack)
	for _, pool := range attack.Damage {
		if pool.HasProperty(primaryDamageProperty) {
			return pool.Dice
		}
	}
	s.FailNow("no primary damage", "%+v", attack.Damage)
	return ""
}

// projected is the record's projection in game.
func (s *MartialArtsDieTestSuite) projected(game *status.Game, record *character.Data) *ProjectCharacterOutput {
	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: game, Character: record})
	s.Require().NoError(err)
	return out
}

// mainHand is the projected main-hand attack.
func (s *MartialArtsDieTestSuite) mainHand(out *ProjectCharacterOutput) combatActions.Definition {
	s.Require().NotEmpty(out.Actions)
	s.Require().Empty(out.Unavailable)
	return out.Actions[0]
}

// strike swings record's main-hand attack, as the sheet assembles it, at a
// wolf (AC 13) in game: a d20 of 18 hits, then the damage die the roller
// is asked for is scripted as dieDice with face. It is the strike's
// outcome and every call the roller heard.
func (s *MartialArtsDieTestSuite) strike(game *status.Game, record *character.Data, dieDice string, face int) (StrikeOutcome, []string) {
	return s.strikeWith(game, record, s.assembled(record), dieDice, face)
}

// strikeWith is strike swinging definition, as a host hands it in.
func (s *MartialArtsDieTestSuite) strikeWith(
	game *status.Game, record *character.Data, definition combatActions.Definition, dieDice string, face int,
) (StrikeOutcome, []string) {
	var count, sides int
	_, err := fmt.Sscanf(dieDice, "%dd%d", &count, &sides)
	s.Require().NoError(err, dieDice)
	faces := make([]int, count)
	for i := range faces {
		faces[i] = face
	}
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{18}},
		{count: count, sides: sides, faces: faces},
	}}
	out, err := Resolve(s.ctx, &Input{Game: game,
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: record}},
		Machine:      NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: definition, Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	})
	s.Require().NoError(err, "calls %v", roller.calls)
	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(outcome.Hit, "precondition: the scripted swing lands")
	s.Require().Empty(roller.script, "calls %v", roller.calls)
	return outcome, roller.calls
}

// higher is the die a monk weapon rolls: the Martial Arts die if its
// average is higher than own's, else own (the rulebook's
// [status.Use.DamageDice]; every pair here is one die against one die).
func higher(maDie, own string) string {
	var mSides, oCount, oSides int
	_, _ = fmt.Sscanf(maDie, "1d%d", &mSides)
	_, _ = fmt.Sscanf(own, "%dd%d", &oCount, &oSides)
	if float64(mSides+1)/2 > float64(oCount)*float64(oSides+1)/2 {
		return maDie
	}
	return own
}

// TestAMonksAttacksRollTheHigherDie: at levels 1, 2, 3, 5, 11 and 17, a
// monk's unarmed strike, dagger, shortsword, club and quarterstaff (in
// one hand and in two) are projected with, and roll, the Martial Arts die
// or their own, whichever is higher; the equipment line shows the same
// die. A quarterstaff in two hands is 1d8 until 17's 1d10; a dagger is 1d4
// until 5's 1d6.
func (s *MartialArtsDieTestSuite) TestAMonksAttacksRollTheHigherDie() {
	game := s.game()
	grips := []grip{
		{"unarmed", "", ""},
		{"dagger", weapons.Dagger, ""},
		{"shortsword", weapons.Shortsword, ""},
		{"club", weapons.Club, ""},
		{"quarterstaff in two hands", weapons.Quarterstaff, ""},
		{"quarterstaff in one hand", weapons.Quarterstaff, weapons.Dagger},
	}
	for _, level := range dieLevels {
		for _, g := range grips {
			name := fmt.Sprintf("level %d, %s", level, g.name)
			record := holding(s.monkAt(level), g.main, g.off)
			own := s.own(record)
			want := higher(martialArtsDie(level), own)

			out := s.projected(game, record)
			s.Equal(want, s.primaryDice(s.mainHand(out).Attack), "%s: projected", name)
			if g.main != "" {
				s.Require().NotNil(out.Equipment, name)
				s.Contains(out.Equipment.MainHandDamage, want+" ", "%s: the equipment line shows what is rolled", name)
			} else {
				s.Empty(out.Equipment.MainHandDamage, "%s: an empty hand has no weapon line, as on the sheet", name)
			}

			outcome, calls := s.strike(game, record, want, 3)
			s.Contains(calls, "RollN(1,d"+want[2:]+")", "%s: the strike rolls it", name)
			s.Equal(3+3, outcome.Damage, "%s: the face plus Dexterity", name)
		}
	}
}

// TestTheMatrixMovesWhereTheRuleSays pins the cells the matrix turns on,
// written out, so a wrong [higher] cannot agree with a wrong engine.
func (s *MartialArtsDieTestSuite) TestTheMatrixMovesWhereTheRuleSays() {
	game := s.game()
	for _, c := range []struct {
		level int
		g     grip
		want  string
	}{
		{1, grip{"unarmed", "", ""}, "1d4"},
		{17, grip{"unarmed", "", ""}, "1d10"},
		{3, grip{"dagger", weapons.Dagger, ""}, "1d4"},
		{5, grip{"dagger", weapons.Dagger, ""}, "1d6"},
		{5, grip{"shortsword", weapons.Shortsword, ""}, "1d6"},
		{11, grip{"club", weapons.Club, ""}, "1d8"},
		{3, grip{"quarterstaff in one hand", weapons.Quarterstaff, weapons.Dagger}, "1d6"},
		{11, grip{"quarterstaff in one hand", weapons.Quarterstaff, weapons.Dagger}, "1d8"},
		{11, grip{"quarterstaff in two hands", weapons.Quarterstaff, ""}, "1d8"},
		{17, grip{"quarterstaff in two hands", weapons.Quarterstaff, ""}, "1d10"},
	} {
		record := holding(s.monkAt(c.level), c.g.main, c.g.off)
		s.Equal(c.want, s.primaryDice(s.mainHand(s.projected(game, record)).Attack), "level %d, %s", c.level, c.g.name)
		_, calls := s.strike(game, record, c.want, 1)
		s.Contains(calls, "RollN(1,d"+c.want[2:]+")", "level %d, %s", c.level, c.g.name)
	}
}

// TestANonMonkWeaponIsUntouched: a monk's longsword is not a monk weapon,
// so it rolls its own die at every level, 17 included, in one hand and in
// two.
func (s *MartialArtsDieTestSuite) TestANonMonkWeaponIsUntouched() {
	game := s.game()
	s.Require().False(weapons.IsMonkWeapon(weapons.Longsword))
	for _, level := range dieLevels {
		for _, g := range []grip{
			{"longsword in two hands", weapons.Longsword, ""},
			{"longsword in one hand", weapons.Longsword, weapons.Dagger},
		} {
			record := holding(s.monkAt(level), g.main, g.off)
			own := s.own(record)
			s.Equal(own, s.primaryDice(s.mainHand(s.projected(game, record)).Attack), "level %d, %s", level, g.name)
			_, calls := s.strike(game, record, own, 2)
			s.Contains(calls, "RollN(1,d"+own[2:]+")", "level %d, %s", level, g.name)
		}
	}
	s.Equal("1d10", s.own(holding(s.monkAt(17), weapons.Longsword, "")), "precondition: two hands is the longsword's 1d10")
}

// TestAClubUnderAStatusThatSetsItsDieRollsThatDie: a world status that sets
// a held weapon's die (heavy_hand, 1d10) sets the club's normal damage,
// and the Martial Arts die never beats 1d10: 1d10 at every level, never a
// conflict.
func (s *MartialArtsDieTestSuite) TestAClubUnderAStatusThatSetsItsDieRollsThatDie() {
	game := s.game()
	for _, level := range dieLevels {
		record := holding(s.monkAt(level), weapons.Club, "", status.Data{ID: "heavy_hand"})
		s.Equal("1d10", s.primaryDice(s.mainHand(s.projected(game, record)).Attack), "level %d", level)
		_, calls := s.strike(game, record, "1d10", 7)
		s.Contains(calls, "RollN(1,d10)", "level %d", level)
	}
}

// dexShillelagh is the rulebook's Shillelagh on the main-hand club, swung
// with Dexterity, so its ability agrees with Martial Arts' (with Wisdom
// the two offer different abilities and the club is the player's choice:
// [ProjectionTestSuite.TestCompetingAbilityOffersAreThePlayersChoice]).
func dexShillelagh() status.Data {
	return status.Data{ID: "shillelagh", With: map[string]any{"slot": string(character.SlotMainHand), "item": weapons.Club, "ability": "dex"}}
}

// TestAShillelaghClubRollsTheHigherOfItsDieAndTheMartialArtsDie: a monk's
// Shillelagh club is Shillelagh's 1d8 held to the Martial Arts die: 1d8 at
// levels 1 to 11 (11's 1d8 is a tie, and a tie keeps the 1d8), 1d10 at 17.
func (s *MartialArtsDieTestSuite) TestAShillelaghClubRollsTheHigherOfItsDieAndTheMartialArtsDie() {
	game := s.game()
	for _, level := range dieLevels {
		want := "1d8"
		if level >= 17 {
			want = "1d10"
		}
		record := holding(s.monkAt(level), weapons.Club, "", dexShillelagh())
		out := s.projected(game, record)
		s.Equal(want, s.primaryDice(s.mainHand(out).Attack), "level %d", level)
		s.Equal(want+" bludgeoning damage", out.Equipment.MainHandDamage, "level %d: the line shows what is rolled", level)
		_, calls := s.strike(game, record, want, 5)
		s.Contains(calls, "RollN(1,d"+want[2:]+")", "level %d", level)
	}
}

// TestAMagicWeaponsPlusOneStays: a magic weapon's +1 is a flat bonus, not
// a die, so the Martial Arts die leaves it alone: a level-5 monk's +1
// dagger rolls 1d6 and adds Dexterity and the 1.
func (s *MartialArtsDieTestSuite) TestAMagicWeaponsPlusOneStays() {
	game := s.game()
	record := holding(s.monkAt(5), weapons.Dagger, "", status.Data{ID: "keen_edge"})
	s.Equal("1d6", s.primaryDice(s.mainHand(s.projected(game, record)).Attack))
	outcome, calls := s.strike(game, record, "1d6", 4)
	s.Contains(calls, "RollN(1,d6)")
	s.Equal(4+3+1, outcome.Damage, "the face, Dexterity, and the +1")
}

// fighterWithMartialArts is a level-1 fighter (no monk level) holding a
// dagger in the main hand and a club in the off hand, given Martial Arts.
func (s *MartialArtsDieTestSuite) fighterWithMartialArts() *character.Data {
	record := holding(s.monkAt(1), weapons.Dagger, weapons.Club)
	record.ClassID = classes.Fighter
	for i := range record.Levels {
		record.Levels[i].ClassID = classes.Fighter
	}
	return record
}

// TestMartialArtsWithNoMonkLevelCostsTheAttackNotTheSheet: a creature
// holding Martial Arts with no monk level (a world's gift to a fighter)
// cannot read the die, so each attack Martial Arts answers is listed
// Unavailable in the player's words and the sheet still projects; a
// strike with that weapon is refused in the same words.
func (s *MartialArtsDieTestSuite) TestMartialArtsWithNoMonkLevelCostsTheAttackNotTheSheet() {
	game := s.game()
	record := s.fighterWithMartialArts()
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	s.Require().Zero(sheet.ClassLevel(classes.Monk), "precondition: no monk level")
	s.Require().NotEmpty(record.Statuses)

	out, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Game: game, Character: record})
	s.Require().NoError(err, "the sheet stands")
	s.NotNil(out.ArmorClass)
	s.Require().Len(out.Unavailable, 2, "the dagger and the club are both monk weapons")
	s.Empty(out.Actions)
	for _, refused := range out.Unavailable {
		s.Require().Len(refused.Refused, 1, "one copy refuses it")
		step := refused.Refused[0]
		s.Equal("martial_arts", step.Status)
		s.Equal("Martial Arts", step.Name, "named by the copy's title")
		s.Equal(martialArtsStep, step.Step, "what it would have done, in words")
		s.Equal("cannot be used by this creature", step.Why,
			"player words: no number id, holder id, status id or question")
	}
	said := "Martial Arts " + martialArtsStep + ": cannot be used by this creature"
	s.Equal("main hand unavailable: "+said+" · off-hand unavailable: "+said,
		out.Equipment.MainHandDamage, "a refused hand rolls nothing, so the line says why in its place")

	strikeErr := s.strikeRefused(game, record, s.assembled(record))
	s.ErrorIs(strikeErr, status.ErrNoNumber)
	s.ErrorIs(strikeErr, ErrBadStep, "a strike that cannot read a step is still a bad step")
	s.Equal("Martial Arts cannot be used by this creature", strikeErr.Error())
	var unread *unreadableStatus
	s.Require().ErrorAs(strikeErr, &unread)
	s.ErrorContains(unread.Err, `no number called "monk_level"`, "the number stays on the error, for logs")
	kind, steps, ok := refusalOf(strikeErr)
	s.Require().True(ok)
	s.Equal(out.Unavailable[0].Refused, steps, "the strike is refused in the same steps")
	s.Equal(out.Unavailable[0].RefusedFor, kind, "and of the same kind")
}

// martialArtsStep is Martial Arts' answer to a weapon, in words
// ([status.SayDo]): what a refused row names it doing.
const martialArtsStep = "may use Dexterity, a damage die or the weapon's own, whichever is higher"

// strikeRefused is the error a strike with definition is refused with,
// before any die: it must be [status.ErrNoNumber].
func (s *MartialArtsDieTestSuite) strikeRefused(game *status.Game, record *character.Data, definition combatActions.Definition) error {
	_, strikeErr := Resolve(s.ctx, &Input{Game: game,
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: record}},
		Machine: NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: definition,
			Roller: &interactionRoller{}}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: &interactionRoller{}, Actors: Actors,
		},
	})
	s.Require().ErrorIs(strikeErr, status.ErrNoNumber)
	return strikeErr
}

// TestANonMonkWeaponBesideItStillProjects: the same fighter's longsword is
// not a monk weapon, Martial Arts reads no number for it, and it projects
// beside the refused dagger.
func (s *MartialArtsDieTestSuite) TestANonMonkWeaponBesideItStillProjects() {
	record := s.fighterWithMartialArts()
	record = holding(record, weapons.Longsword, weapons.Dagger)
	out := s.projected(s.game(), record)
	s.Require().Len(out.Unavailable, 1)
	s.Equal(character.SlotOffHand, out.Unavailable[0].Slot)
	s.Require().Len(out.Actions, 1)
	s.Equal(weapons.Longsword, out.Actions[0].Ref.ID)
	s.Equal("1d8 slashing damage · off-hand unavailable: Martial Arts "+martialArtsStep+": cannot be used by this creature",
		out.Equipment.MainHandDamage, "the off hand's refused dagger says why in its place")
}

// asClass is record re-classed as class at every level it has, holding
// only held: a sheet of that class at that level, without the monk's
// statuses.
func asClass(record *character.Data, class classes.Class, held ...status.Data) *character.Data {
	record.ClassID = class
	for i := range record.Levels {
		record.Levels[i].ClassID = class
	}
	record.Statuses = held
	return record
}

// TestTheEquipmentLineIsTheAttackThatIsRolled (rpg-project#2053): a
// druid's club under Shillelagh shows 1d8 on the sheet's equipment line
// and rolls 1d8. The sheet's own line, read without the statuses, still
// says the club's 1d4: the sheet is status-blind, and the projection is
// where the line and the roll become one decision.
func (s *MartialArtsDieTestSuite) TestTheEquipmentLineIsTheAttackThatIsRolled() {
	game := s.game()
	record := holding(asClass(s.monkAt(1), classes.Druid), weapons.Club, "", shillelaghOnTheClub())
	out := s.projected(game, record)
	s.Equal("1d8", s.primaryDice(s.mainHand(out).Attack))
	s.Equal("1d8 bludgeoning damage", out.Equipment.MainHandDamage)
	_, calls := s.strike(game, record, "1d8", 6)
	s.Contains(calls, "RollN(1,d8)")

	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	s.Equal("1d4 bludgeoning damage", sheet.EquipmentView().MainHandDamage, "the sheet's own line is the weapon's")
}

// TestWithNoStatusTheLineIsTheSheetsOwn: with nothing changing a weapon,
// the projected line is word for word the sheet's (both hands, the
// off-hand suffix included), so the two compose one line, never two
// formats.
func (s *MartialArtsDieTestSuite) TestWithNoStatusTheLineIsTheSheetsOwn() {
	for _, g := range []grip{
		{"club", weapons.Club, ""},
		{"longsword in two hands", weapons.Longsword, ""},
		{"shortsword and dagger", weapons.Shortsword, weapons.Dagger},
	} {
		record := holding(asClass(s.monkAt(1), classes.Fighter), g.main, g.off)
		sheet, err := character.Load(s.ctx, record)
		s.Require().NoError(err)
		want := sheet.EquipmentView().MainHandDamage
		s.Require().NotEmpty(want, g.name)
		s.Equal(want, s.projected(s.game(), record).Equipment.MainHandDamage, g.name)
		if g.off != "" {
			s.Contains(want, " · off-hand ", "%s: precondition: the sheet's line names the off hand", g.name)
		}
	}
}

// TestARefusedMainHandSaysWhyAndTheOffHandStays (rpg-project#2053): a
// monk's Shillelagh club swung with Wisdom is the player's choice against
// Martial Arts' Dexterity, so the club is refused; the off hand's dagger
// projects. The main hand rolls nothing, so its part of the line says why,
// in the refusal's words, and the dagger's part stays: never the dagger's
// damage under the club's name, never an empty line over a dagger that
// rolls.
func (s *MartialArtsDieTestSuite) TestARefusedMainHandSaysWhyAndTheOffHandStays() {
	record := holding(s.monkAt(1), weapons.Club, weapons.Dagger, shillelaghOnTheClub())
	out := s.projected(s.game(), record)
	s.Require().Len(out.Unavailable, 1)
	s.Equal(character.SlotMainHand, out.Unavailable[0].Slot)
	s.Require().Len(out.Actions, 1)
	s.Equal(weapons.Dagger, out.Actions[0].Ref.ID)
	s.Equal("main hand unavailable: "+RefusalWords(out.Unavailable[0].Refused)+" · off-hand 1d4 piercing damage", out.Equipment.MainHandDamage)
	s.Contains(out.Equipment.MainHandDamage, "the choice is yours", "precondition: the reason is the conflict's words")
}

// TestAnEmptyMainHandShowsNoLine: a monk with nothing in the main hand and
// a dagger in the off hand has no weapon line, as on the sheet: the line is
// the main hand's, and an off-hand part never stands alone.
func (s *MartialArtsDieTestSuite) TestAnEmptyMainHandShowsNoLine() {
	record := holding(s.monkAt(5), "", weapons.Dagger)
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	s.Require().Empty(sheet.EquipmentView().MainHandDamage, "precondition: the sheet shows none")
	out := s.projected(s.game(), record)
	s.Require().Len(out.Actions, 2, "precondition: both hands project")
	s.Empty(out.Equipment.MainHandDamage)
}
