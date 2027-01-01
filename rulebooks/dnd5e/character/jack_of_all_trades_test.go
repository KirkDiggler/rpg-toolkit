// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// JackOfAllTradesSuite is the bard's Jack of All Trades on the sheet
// (rpg-project#1949): the one effect the roll reads, asked by the sheet's
// skills, passive Perception and initiative the same way.
//
// The bard is newBardDraft's human at Charisma 16: Str 9, Dex 15, Con 14,
// Int 11, Wis 13; proficient in Performance, Persuasion and Deception, and
// the Hermit's Medicine and Religion. At level 2 her proficiency bonus is 2
// and half of it 1.
type JackOfAllTradesSuite struct {
	suite.Suite
	ctx context.Context
}

func TestJackOfAllTradesSuite(t *testing.T) { suite.Run(t, new(JackOfAllTradesSuite)) }

func (s *JackOfAllTradesSuite) SetupTest() { s.ctx = context.Background() }

// bard is the bard at level 1, or at level 2 with Healing Word.
func (s *JackOfAllTradesSuite) bard(level int) *Character {
	char, err := newBardDraft(s.T(), 16).ToCharacter(s.ctx, "bard", events.NewEventBus())
	s.Require().NoError(err)
	if level == 2 {
		char.experience = ExperienceThresholdForLevel(2)
		_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage,
			Choices: []choices.ChoiceData{{Category: shared.ChoiceSpells, Source: shared.SourceClass,
				ChoiceID: choices.SpellChoiceID(classes.Bard, 2), SpellSelection: []spells.Spell{spells.HealingWord}}}})
		s.Require().NoError(err)
	}
	return char
}

var jack = status.Sourced{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1}

// Every skill she is not proficient in shows +1 from Jack of All Trades,
// named; every skill she is proficient in is untouched: proficiency and
// Jack never stack.
func (s *JackOfAllTradesSuite) TestEveryUntrainedSkillShowsJackNamed() {
	char := s.bard(2)
	trained := map[skills.Skill]bool{skills.Performance: true, skills.Persuasion: true, skills.Deception: true,
		skills.Medicine: true, skills.Religion: true}
	rows, err := char.SkillChecks()
	s.Require().NoError(err)
	for _, row := range rows {
		mod := char.GetAbilityModifier(skills.Ability(row.Skill))
		if trained[row.Skill] {
			s.Empty(row.Bonuses, "%s is proficient: no Jack", row.Skill)
			s.Equal(mod+2, row.Modifier, row.Skill)
			continue
		}
		s.Equal([]status.Sourced{jack}, row.Bonuses, row.Skill)
		s.Equal(mod+1, row.Modifier, "%s: the ability and half the proficiency bonus", row.Skill)
	}
	s.Equal(-1+1, rows[3].Modifier, "Athletics: Str -1, Jack +1")
	s.Equal(skills.Athletics, rows[3].Skill)
}

// Passive Perception is a Perception check: untrained, 10 + Wis 1 + Jack 1.
func (s *JackOfAllTradesSuite) TestPassivePerceptionCountsJack() {
	s.Equal(12, s.bard(2).PassivePerception())
	s.Equal(11, s.bard(1).PassivePerception(), "level 1 holds no Jack")
}

// Initiative is a Dexterity check no one is proficient in: Dex 2, Jack 1,
// each named.
func (s *JackOfAllTradesSuite) TestInitiativeCountsJack() {
	char := s.bard(2)
	limits, err := char.StatusLimits()
	s.Require().NoError(err)
	out, err := status.InitiativeOf(&status.InitiativeInput{MemberID: "bard", Scores: char.AbilityScores(), Limits: limits})
	s.Require().NoError(err)
	s.Equal(3, out.Total)
	s.Equal("Jack of All Trades", out.Contributions[1].Source)
	s.Equal(1, out.Contributions[1].Amount)
}

// A level 1 bard holds no Jack: nothing is added anywhere.
func (s *JackOfAllTradesSuite) TestLevelOneShowsNothing() {
	rows, err := s.bard(1).SkillChecks()
	s.Require().NoError(err)
	for _, row := range rows {
		s.Empty(row.Bonuses, row.Skill)
	}
}

// The sheet asks the question the roll asks: an ability check with no
// skill is untrained, and Jack adds to it; one that adds her proficiency
// bonus gets nothing.
func (s *JackOfAllTradesSuite) TestABareCheckIsAsked() {
	char := s.bard(2)
	untrained, err := char.CheckBonuses(abilities.STR, false)
	s.Require().NoError(err)
	s.Equal([]status.Sourced{jack}, untrained)
	trained, err := char.CheckBonuses(abilities.CHA, true)
	s.Require().NoError(err)
	s.Empty(trained)
}

// remarkableAthlete is a test fixture shaped like the Champion's
// Remarkable Athlete (half the proficiency bonus on Strength, Dexterity and
// Constitution checks made without proficiency; 2014 rounds it up, which
// a number of its own would say). It is not shipped: it proves that a check
// bonus narrowed by ability is data the sheet shows with no code of its
// own.
var remarkableAthlete = status.Status{
	Name: "remarkable_athlete", Title: "Remarkable Athlete", Again: effects.Ignore,
	Effects: []status.Effect{{
		Name: "athletic checks", On: []effects.Subject{status.Check},
		When: []effects.When{{status.FacetAbility: {status.Str, status.Dex, status.Con}, status.FacetProficient: {status.No}}},
		Do:   []status.Do{status.Bonus{AmountFrom: status.NumberHalfProficiency}},
	}},
}

// A held status adding to Strength, Dexterity and Constitution checks made
// without proficiency shows on exactly those skills, named, with no code of
// its own.
func (s *JackOfAllTradesSuite) TestAnotherCheckBonusIsData() {
	game, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), remarkableAthlete)})
	s.Require().NoError(err)
	given, err := game.Give(&status.GiveInput{ID: "remarkable_athlete"})
	s.Require().NoError(err)
	data, err := status.ToData(given.Status)
	s.Require().NoError(err)
	char := s.bard(1)
	char.ReadStatusesIn(game)
	char.SetStatuses(append(char.Statuses(), data))

	athlete := []status.Sourced{{Status: "remarkable_athlete", Title: "Remarkable Athlete", Amount: 1}}
	rows, err := char.SkillChecks()
	s.Require().NoError(err)
	for _, row := range rows {
		switch skills.Ability(row.Skill) {
		case abilities.STR, abilities.DEX:
			s.Equal(athlete, row.Bonuses, row.Skill)
		default:
			s.Empty(row.Bonuses, row.Skill)
		}
	}
}

// Expertise adds the proficiency bonus twice, so a check with it is
// proficient: a bard expert in Perception gets no Jack on it.
func (s *JackOfAllTradesSuite) TestExpertiseGetsNoJack() {
	char := s.bard(2)
	char.skills[skills.Perception] = shared.Expert
	rows, err := char.SkillChecks()
	s.Require().NoError(err)
	for _, row := range rows {
		if row.Skill == skills.Perception {
			s.Empty(row.Bonuses)
			s.Equal(1+4, row.Modifier, "Wis 1, twice the proficiency bonus")
		}
	}
	s.Equal(15, char.PassivePerception())
}

// A held check bonus the sheet cannot show (gated on whether she is seen,
// or a die beside a flat 1) is not shown, nor is a mode (poisoned's
// disadvantage), and none hides Jack: the sheet never shows a wrong number.
func (s *JackOfAllTradesSuite) TestAnUnshowableBonusHidesNothing() {
	unshowable := []status.Status{
		{Name: "seen_bonus", Title: "Seen Bonus", Again: effects.Ignore, Effects: []status.Effect{{
			Name: "seen checks", On: []effects.Subject{status.Check},
			When: []effects.When{{status.FacetSeen: {status.Yes}}}, Do: []status.Do{status.Bonus{Amount: 2}}}}},
		{Name: "dice_bonus", Title: "Dice Bonus", Again: effects.Ignore, Effects: []status.Effect{{
			Name: "dice checks", On: []effects.Subject{status.Check}, Do: []status.Do{status.Bonus{Amount: 1, Dice: "1d4"}}}}},
	}
	game, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), unshowable...)})
	s.Require().NoError(err)
	char := s.bard(2)
	char.ReadStatusesIn(game)
	for _, st := range unshowable {
		given, err := game.Give(&status.GiveInput{ID: st.Name})
		s.Require().NoError(err)
		data, err := status.ToData(given.Status)
		s.Require().NoError(err)
		char.SetStatuses(append(char.Statuses(), data))
	}
	char.SetStatuses(append(char.Statuses(), status.Data{ID: "poisoned"}))
	rows, err := char.SkillChecks()
	s.Require().NoError(err)
	for _, row := range rows {
		if row.Proficiency == shared.NotProficient {
			s.Equal([]status.Sourced{jack}, row.Bonuses, row.Skill)
		} else {
			s.Empty(row.Bonuses, row.Skill)
		}
	}
	s.Equal(12, char.PassivePerception(), "10, Wis 1, Jack 1: nothing else")
}

// A sheet whose statuses cannot be read at all says so: the skill rows are
// an error, not a row of numbers missing what the statuses add.
func (s *JackOfAllTradesSuite) TestABrokenReadIsAnError() {
	char := s.bard(2)
	char.SetStatuses(append(char.Statuses(), status.Data{ID: "no_such_status"}))
	rows, err := char.SkillChecks()
	s.Require().ErrorIs(err, status.ErrNotInGame)
	s.Nil(rows)
	_, err = char.CheckBonuses(abilities.WIS, false)
	s.Require().ErrorIs(err, status.ErrNotInGame)
}

// A check bonus that cannot be read (a number the sheet lacks) leaves her
// passive Perception unread, zero, as a sheet whose statuses cannot be read
// says it, rather than a number missing what the statuses add.
func (s *JackOfAllTradesSuite) TestAnUnreadableCheckLeavesPassivePerceptionUnread() {
	broken := status.Status{Name: "broken_bonus", Title: "Broken Bonus", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "checks", On: []effects.Subject{status.Check},
			Do: []status.Do{status.Bonus{AmountFrom: "no_such_number"}}}}}
	game, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), broken)})
	s.Require().NoError(err)
	given, err := game.Give(&status.GiveInput{ID: "broken_bonus"})
	s.Require().NoError(err)
	data, err := status.ToData(given.Status)
	s.Require().NoError(err)
	char := s.bard(2)
	char.ReadStatusesIn(game)
	char.SetStatuses(append(char.Statuses(), data))
	s.Equal(0, char.PassivePerception())
	_, err = char.SkillChecks()
	s.Require().Error(err)
}
