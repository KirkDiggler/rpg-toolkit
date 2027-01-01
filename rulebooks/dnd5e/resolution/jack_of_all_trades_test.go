// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// jack_of_all_trades_test.go proves the check question's proficient fact
// (rpg-toolkit#3305's hard condition) at each check door: a level-2 bard
// holding Jack of All Trades adds half her proficiency bonus, named "Jack of
// All Trades", to a check that does not already carry her proficiency
// bonus, and nothing to one that does. The test sheet is the courier's
// barbarian made a level-2 bard: STR 16 (+3), DEX 14 (+2), proficiency
// bonus 2, so Jack is +1.

// jackTitle is the status's title, the name the sheet and the roll both
// give its bonus.
const jackTitle = "Jack of All Trades"

// bardOf makes p's sheet a level-2 bard holding Jack of All Trades (beside
// whatever p held), proficient in trained and nothing else.
func bardOf(p Participant, trained ...skills.Skill) Participant {
	p.Character.ClassID = classes.Bard
	p.Character.Level, p.Character.Levels = 2, syntheticLevels(classes.Bard, 2, 8, 6) // 8 + 6 = the sheet's 14
	p.Character.ProficiencyBonus = 2
	p.Character.Skills = map[skills.Skill]shared.ProficiencyLevel{}
	for _, sk := range trained {
		p.Character.Skills[sk] = shared.Proficient
	}
	p.Character.Statuses = append(p.Character.Statuses, status.Data{ID: "jack_of_all_trades"})
	return p
}

// jackModifiers is every modifier calc names Jack of All Trades, in order:
// one [1] when Jack joined the roll once, none when it did not.
func jackModifiers(calc *dnd5eEvents.RollCalculation) []int {
	var got []int
	if calc == nil {
		return got
	}
	for _, c := range calc.Components {
		if c.Source.Name == jackTitle && c.Modifier != nil {
			got = append(got, *c.Modifier)
		}
	}
	return got
}

// sheetRow is skill's row on p's own sheet ([character.Character.SkillChecks]):
// the modifier it shows and the bonuses it names.
func (s *CheckCourierTestSuite) sheetRow(p Participant, skill skills.Skill) character.SkillCheck {
	c, err := character.Load(context.Background(), p.Character)
	s.Require().NoError(err)
	rows, err := c.SkillChecks()
	s.Require().NoError(err)
	for _, row := range rows {
		if row.Skill == skill {
			return row
		}
	}
	s.FailNow("no sheet row", "skill %s", skill)
	return character.SkillCheck{}
}

// TestJackOfAllTradesJoinsAnUntrainedCheckByName is the check door
// (MakeCheck → check_status.go): her untrained Athletics check carries
// "Jack of All Trades +1"; a trained one does not; a bare Strength check,
// which no proficiency adds to, does. Catches: the proficient fact left
// off the check question (the status refuses to answer, and the check
// errors), filled always Yes (no Jack anywhere), or always No (Jack on the
// trained check too).
func (s *CheckCourierTestSuite) TestJackOfAllTradesJoinsAnUntrainedCheckByName() {
	for _, tc := range []struct {
		name    string
		trained []skills.Skill
		route   string
		total   int
		jack    []int
	}{
		{"untrained athletics", nil, string(skills.Athletics), 10 + 3 + 1, []int{1}},
		{"trained athletics", []skills.Skill{skills.Athletics}, string(skills.Athletics), 10 + 3 + 2, nil},
		{"bare strength", []skills.Skill{skills.Athletics}, string(abilities.STR), 10 + 3 + 1, []int{1}},
	} {
		s.Run(tc.name, func() {
			bard := bardOf(s.h.member(heroID), tc.trained...)
			out, err := MakeCheck(s.h.ctx, &CheckInput{
				Character: bard.Character, Approaches: []encounter.CheckApproach{route(tc.route, 10)},
				Roller: &d20Script{d20s: []int{10}}, Game: s.h.game, Chooser: takeEveryOffer{},
			})
			s.Require().NoError(err)
			s.Require().NotNil(out.Result)
			s.Empty(unrecordable(out), "encounter would refuse to record the check's roll")
			s.Equal(tc.total, out.Result.Total)
			s.Equal(tc.jack, jackModifiers(out.Calculation))
		})
	}
}

// TestTheSheetAndTheRollAgreeOnJack: for the same bard, the number her
// sheet shows for a skill ([character.Character.SkillChecks]) is the
// number the check door adds to the die, untrained and trained, and the
// sheet names Jack where the roll does. Catches: the roll asking Check
// with a proficient fact the sheet does not (trained or expert read as untrained, or
// the reverse), which shows one number and rolls another.
func (s *CheckCourierTestSuite) TestTheSheetAndTheRollAgreeOnJack() {
	bard := bardOf(s.h.member(heroID), skills.Perception)
	// Persuasion expert (a level-3 bard's Expertise, rpg-toolkit#3297): an
	// expert check carries her proficiency bonus twice and no Jack, on the
	// sheet and on the roll (#3307 review m1).
	bard.Character.Skills[skills.Persuasion] = shared.Expert
	for _, skill := range []skills.Skill{skills.Athletics, skills.Perception, skills.Stealth, skills.Persuasion} {
		s.Run(string(skill), func() {
			row := s.sheetRow(bard, skill)
			out, err := MakeCheck(s.h.ctx, &CheckInput{
				Character: bard.Character, Approaches: []encounter.CheckApproach{route(string(skill), 10)},
				Roller: &d20Script{d20s: []int{10}}, Game: s.h.game, Chooser: takeEveryOffer{},
			})
			s.Require().NoError(err)
			s.Require().NotNil(out.Result)
			s.Equal(row.Modifier, out.Result.Total-10, "the sheet's number is the roll's")
			var sheetJack []int
			for _, b := range row.Bonuses {
				if b.Title == jackTitle {
					sheetJack = append(sheetJack, b.Amount)
				}
			}
			s.Equal(sheetJack, jackModifiers(out.Calculation), "the sheet names what the roll names")
			if skill == skills.Perception || skill == skills.Persuasion {
				s.Empty(jackModifiers(out.Calculation), "trained or expert: no Jack")
			}
		})
	}
}

// TestJackOfAllTradesJoinsAnUntrainedSkillRoll is the table skill roll's
// door (RollSkill → roll_status.go): her untrained Athletics roll carries
// "Jack of All Trades +1", a trained one does not. Catches: the skill roll
// asking Check without the proficient fact, or with the wrong one.
func (s *RollStatusTestSuite) TestJackOfAllTradesJoinsAnUntrainedSkillRoll() {
	for _, tc := range []struct {
		name    string
		trained []skills.Skill
		total   int
		jack    []int
	}{
		{"untrained", nil, 10 + 3 + 1, []int{1}},
		{"trained", []skills.Skill{skills.Athletics}, 10 + 3 + 2, nil},
	} {
		s.Run(tc.name, func() {
			out, err := RollSkill(s.ctx, &SkillRollInput{
				Character: bardOf(s.h.member(heroID), tc.trained...).Character, Skill: string(skills.Athletics),
				Roller: &d20Script{d20s: []int{10}}, Game: s.game,
			})
			s.Require().NoError(err)
			s.Equal(tc.total, out.Total)
			s.Equal(tc.jack, jackModifiers(out.Calculation))
		})
	}
}

// TestJackOfAllTradesJoinsAnUntrainedGateCheck is the effect's check door
// (a Hide effect's Stealth gate → effect_check.go): the ally, a bard,
// hides on a 9 with DEX +2; untrained, Jack's +1 makes 12 and is named;
// trained, her proficiency makes 13 and Jack is not there. Catches: the
// gate's check asking Check without the proficient fact, or with the wrong
// one.
func (s *CheckGateTestSuite) TestJackOfAllTradesJoinsAnUntrainedGateCheck() {
	for _, tc := range []struct {
		name    string
		trained []skills.Skill
		total   int
		jack    []int
	}{
		{"untrained", nil, 9 + 2 + 1, []int{1}},
		{"trained", []skills.Skill{skills.Stealth}, 9 + 2 + 2, nil},
	} {
		s.Run(tc.name, func() {
			cast := s.watched()
			cast[0] = fighting(bardOf(s.member(allyID, status.Data{ID: "marker"}), tc.trained...))
			out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{9}, nil, cast...)
			s.Require().NoError(err)
			m := s.made(out)
			s.Equal(tc.total, m.Total)
			s.Equal(tc.jack, jackModifiers(m.Calculation))
		})
	}
}

// TestTheSameBardsInitiativeCarriesJack: resolution rolls no initiative
// (session's initiative seam asks the sheet, session/initiative.go), so
// this is the sheet's own answer for the very bard the check doors above
// roll: her initiative names "Jack of All Trades +1" beside her DEX +2,
// even though she is proficient in a skill. Catches: a fixture whose Jack
// the rulebook does not read (the check tests above would then prove
// nothing about this bard's initiative).
func (s *CheckCourierTestSuite) TestTheSameBardsInitiativeCarriesJack() {
	bard := bardOf(s.h.member(heroID), skills.Perception)
	c, err := character.Load(context.Background(), bard.Character)
	s.Require().NoError(err)
	answer, err := c.Initiative()
	s.Require().NoError(err)
	var jack []int
	for _, got := range answer.Contributions {
		if got.Source == jackTitle {
			jack = append(jack, got.Amount)
		}
	}
	s.Equal([]int{1}, jack)
	s.Equal(2+1, answer.Total, "DEX +2 and Jack +1")
}
