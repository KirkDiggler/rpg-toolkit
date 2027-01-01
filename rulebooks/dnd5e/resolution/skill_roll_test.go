// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// skillRoller hands back scripted faces and counts every die it is asked
// for, so a test can say a die was or was not thrown.
type skillRoller struct {
	single int
	pair   []int
	calls  int
}

func (r *skillRoller) Roll(_ context.Context, _ int) (int, error) {
	r.calls++
	return r.single, nil
}

func (r *skillRoller) RollN(_ context.Context, _, _ int) ([]int, error) {
	r.calls++
	return r.pair, nil
}

// scoreSeeker is STR 16 (+3), WIS 14 (+2), proficiency +2, proficient in
// Athletics (+5) and Perception (+4).
func scoreSeeker(t *testing.T, held ...status.Data) *character.Data {
	t.Helper()
	return &character.Data{
		ID: seekerID, PlayerID: "player-1", Name: "Vex", Level: 1,
		ClassID: classes.Barbarian, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 14, abilities.CHA: 8,
		},
		HitPoints: 14, MaxHitPoints: 14, ProficiencyBonus: 2,
		Skills: map[skills.Skill]shared.ProficiencyLevel{
			skills.Athletics:  shared.Proficient,
			skills.Perception: shared.Proficient,
		},
		Statuses: held,
	}
}

func scoreGuard(t *testing.T) *monster.Data {
	t.Helper()
	m, err := monster.FromTemplate(&monster.FromTemplateInput{
		ID:  guardID,
		Ref: &core.Ref{Module: "test", Type: "monsters", ID: "guard"},
		Template: monster.Template{
			Base:      refs.Monsters.Human(),
			Abilities: map[abilities.Ability]int{abilities.WIS: 14, abilities.CHA: 12},
			Skills:    []skills.Skill{skills.Perception, skills.Deception},
			Actions:   []weapons.WeaponID{weapons.Mace},
		},
		Base: monsters.Human,
	})
	require.NoError(t, err)
	return m.ToData()
}

func rollPerception(t *testing.T, roller *skillRoller, imposed, granted []dnd5eEvents.CheckModifierSource) *SkillRollOutput {
	t.Helper()
	out, err := RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Skill: skills.Perception, Roller: roller,
		Imposed: imposed, Granted: granted,
	})
	require.NoError(t, err)
	return out
}

func TestRollSkillReturnsATotalWithNoDifficulty(t *testing.T) {
	roller := &skillRoller{single: 11}
	out := rollPerception(t, roller, nil, nil)

	require.Equal(t, 11, out.Roll)
	require.Equal(t, 15, out.Total, "11 + WIS 2 + trained 2")
	require.False(t, out.IsNat1)
	require.False(t, out.IsNat20)
	require.Equal(t, "1d20", dieOf(t, out.Calculation).Notation)
	require.NoError(t, dnd5eEvents.ValidateRollCalculation(out.Calculation))

	typ := reflect.TypeOf(SkillRollOutput{})
	for _, name := range []string{"Success", "DC"} {
		_, has := typ.FieldByName(name)
		require.False(t, has, "an output with a %s is a check, not a roll for a score", name)
	}
	_, has := typ.FieldByName("Total")
	require.True(t, has, "the same lookup finds a field that is there")
}

func TestRollSkillForAMonsterReadsItsStatBlock(t *testing.T) {
	roller := &skillRoller{single: 3}
	out, err := RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(),
		Monster: scoreGuard(t), Skill: skills.Perception, Roller: roller,
	})
	require.NoError(t, err)
	require.Equal(t, 7, out.Total, "3 + WIS 2 + trained 2")
}

func TestRollSkillTakesTheSituation(t *testing.T) {
	roller := &skillRoller{single: 11, pair: []int{14, 6}}
	out := rollPerception(t, roller, []dnd5eEvents.CheckModifierSource{situation("Watching and cheating at once", seekerID)}, nil)

	die := dieOf(t, out.Calculation)
	require.Equal(t, "2d20", die.Notation)
	require.Equal(t, []int{14, 6}, die.FinalRolls)
	require.Equal(t, 6, out.Roll, "the lower face is kept")
	require.NotNil(t, die.Keep)
	require.Equal(t, dnd5eEvents.KeepDisadvantage, die.Keep.Rule)
	require.Len(t, die.Keep.Imposed, 1)
	require.Equal(t, "Watching and cheating at once", die.Keep.Imposed[0].Name)
}

func TestRollSkillFiresTheChain(t *testing.T) {
	roller := &skillRoller{single: 3, pair: []int{3, 18}}

	out, err := RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t, raging("rage-1")), Skill: skills.Athletics, Roller: roller,
	})
	require.NoError(t, err)

	die := dieOf(t, out.Calculation)
	require.NotNil(t, die.Keep)
	require.Equal(t, dnd5eEvents.KeepAdvantage, die.Keep.Rule)
	require.Equal(t, "Raging", die.Keep.Granted[0].Name)
	require.Equal(t, 18+5, out.Total, "athletics is STR +3 with proficiency +2")
}

func TestRollSkillRefusesAnUnknownSkillBeforeAnyDie(t *testing.T) {
	roller := &skillRoller{single: 11}
	rollPerception(t, roller, nil, nil)
	require.Equal(t, 1, roller.calls, "a known skill throws its die")

	for _, skill := range []string{"underwater-basket-weaving", "str", ""} {
		_, err := RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(),
			Character: scoreSeeker(t), Skill: skill, Roller: roller,
		})
		require.ErrorIs(t, err, ErrBadCheck, skill)
	}
	require.Equal(t, 1, roller.calls, "and no refusal threw one")
}

func TestRollSkillRefusesBothCheckersAndNone(t *testing.T) {
	roller := &skillRoller{single: 11}
	_, err := RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(),
		Character: scoreSeeker(t), Skill: skills.Perception, Roller: roller,
	})
	require.NoError(t, err, "one checker rolls")

	both := &SkillRollInput{Game: rulebookGame(), Character: scoreSeeker(t), Monster: scoreGuard(t), Skill: skills.Perception, Roller: roller}
	_, err = RollSkill(context.Background(), both)
	require.ErrorIs(t, err, ErrBadParticipant)

	_, err = RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(), Skill: skills.Perception, Roller: roller})
	require.ErrorIs(t, err, ErrBadParticipant)
}

func TestRollSkillRefusesNoRollerAndNoInput(t *testing.T) {
	_, err := RollSkill(context.Background(), nil)
	require.ErrorIs(t, err, ErrNilInput)
	_, err = RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(), Character: scoreSeeker(t), Skill: skills.Perception})
	require.ErrorIs(t, err, ErrNoRoller)
}

func worsenSource() dnd5eEvents.CheckModifierSource {
	return situation("Turned a die while watching", seekerID)
}

func TestWorsenAddsADieAndKeepsTheLower(t *testing.T) {
	standing := rollPerception(t, &skillRoller{single: 14}, nil, nil)
	require.Equal(t, []int{14}, dieOf(t, standing.Calculation).FinalRolls, "the standing trace held one face")
	require.Equal(t, 18, standing.Total)

	roller := &skillRoller{single: 6}
	out, err := WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
		Roll: standing, Imposed: worsenSource(), Roller: roller,
	})
	require.NoError(t, err)

	die := dieOf(t, out.Calculation)
	require.Equal(t, []int{14, 6}, die.FinalRolls)
	require.Equal(t, []int{1}, die.KeptIndices)
	require.Equal(t, dnd5eEvents.KeepDisadvantage, die.Keep.Rule)
	require.Equal(t, "Turned a die while watching", die.Keep.Imposed[0].Name)
	require.Equal(t, 6, out.Roll)
	require.Equal(t, standing.Total-8, out.Total)
	require.Equal(t, 1, roller.calls)
	require.Equal(t, []int{14}, dieOf(t, standing.Calculation).FinalRolls, "the standing roll is not edited")
}

func TestWorsenKeepsTheStandingFaceWhenTheNewOneIsHigher(t *testing.T) {
	standing := rollPerception(t, &skillRoller{single: 5}, nil, nil)
	out, err := WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
		Roll: standing, Imposed: worsenSource(), Roller: &skillRoller{single: 17},
	})
	require.NoError(t, err)
	require.Equal(t, []int{5, 17}, dieOf(t, out.Calculation).FinalRolls)
	require.Equal(t, 5, out.Roll)
	require.Equal(t, standing.Total, out.Total)
}

func TestWorsenOnADisadvantageRollAddsTheSourceOnly(t *testing.T) {
	standing := rollPerception(t, &skillRoller{pair: []int{14, 6}},
		[]dnd5eEvents.CheckModifierSource{situation("First", seekerID)}, nil)

	roller := &skillRoller{single: 1}
	out, err := WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
		Roll: standing, Imposed: worsenSource(), Roller: roller,
	})
	require.NoError(t, err)

	imposed := dieOf(t, out.Calculation).Keep.Imposed
	require.Len(t, imposed, 2)
	require.Equal(t, "Turned a die while watching", imposed[1].Name)
	require.Equal(t, standing.Total, out.Total)
	require.Equal(t, 0, roller.calls)
}

func TestWorsenRefusesARollAtAdvantage(t *testing.T) {
	roller := &skillRoller{single: 1}
	straight := rollPerception(t, &skillRoller{single: 14}, nil, nil)
	_, err := WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
		Roll: straight, Imposed: worsenSource(), Roller: roller,
	})
	require.NoError(t, err, "a straight roll is re-made")
	require.Equal(t, 1, roller.calls)

	advantaged := rollPerception(t, &skillRoller{pair: []int{3, 18}}, nil,
		[]dnd5eEvents.CheckModifierSource{situation("Watched", seekerID)})
	_, err = WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
		Roll: advantaged, Imposed: worsenSource(), Roller: roller,
	})
	require.ErrorIs(t, err, ErrBadCheck)

	cancelled := rollPerception(t, &skillRoller{single: 9},
		[]dnd5eEvents.CheckModifierSource{situation("Cheated", seekerID)},
		[]dnd5eEvents.CheckModifierSource{situation("Watched", seekerID)})
	_, err = WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
		Roll: cancelled, Imposed: worsenSource(), Roller: roller,
	})
	require.ErrorIs(t, err, ErrBadCheck)
	require.Equal(t, 1, roller.calls, "neither refusal threw a die")
}

func TestWorsenRefusesWhatItCannotRead(t *testing.T) {
	standing := rollPerception(t, &skillRoller{single: 14}, nil, nil)
	roller := &skillRoller{single: 6}
	ok := &SkillRollWorsenInput{Roll: standing, Imposed: worsenSource(), Roller: roller}
	_, err := WorsenSkillRoll(context.Background(), ok)
	require.NoError(t, err)

	_, err = WorsenSkillRoll(context.Background(), nil)
	require.ErrorIs(t, err, ErrNilInput)
	_, err = WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{Roll: standing, Imposed: worsenSource()})
	require.ErrorIs(t, err, ErrNoRoller)
	_, err = WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{Roll: &SkillRollOutput{}, Imposed: worsenSource(), Roller: roller})
	require.ErrorIs(t, err, ErrBadCheck)
	noEntity := worsenSource()
	noEntity.EntityID = ""
	_, err = WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{Roll: standing, Imposed: noEntity, Roller: roller})
	require.ErrorIs(t, err, ErrBadCheck)
	require.Equal(t, 1, roller.calls, "only the good call threw a die")
}

func TestWorsenOnADisadvantageRollLeavesTheStandingRollUntouched(t *testing.T) {
	standing := rollPerception(t, &skillRoller{pair: []int{14, 6}},
		[]dnd5eEvents.CheckModifierSource{situation("First", seekerID)}, nil)

	out, err := WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
		Roll: standing, Imposed: worsenSource(), Roller: &skillRoller{single: 1},
	})
	require.NoError(t, err)
	require.Len(t, dieOf(t, out.Calculation).Keep.Imposed, 2, "the answer gained the source")

	require.Len(t, dieOf(t, standing.Calculation).Keep.Imposed, 1, "the standing roll did not")
	require.Equal(t, "First", dieOf(t, standing.Calculation).Keep.Imposed[0].Name)
}

func TestWorsenReadsNaturalsFromTheFaceThatStands(t *testing.T) {
	worsen := func(standingFace, newFace int) (standing, worsened *SkillRollOutput) {
		standing = rollPerception(t, &skillRoller{single: standingFace}, nil, nil)
		worsened, err := WorsenSkillRoll(context.Background(), &SkillRollWorsenInput{
			Roll: standing, Imposed: worsenSource(), Roller: &skillRoller{single: newFace},
		})
		require.NoError(t, err)
		return standing, worsened
	}

	standing, worsened := worsen(20, 7)
	require.True(t, standing.IsNat20, "the standing roll was a natural 20")
	require.Equal(t, 7, worsened.Roll)
	require.False(t, worsened.IsNat20, "the 7 that stands is not")
	require.False(t, worsened.IsNat1)

	standing, worsened = worsen(12, 1)
	require.False(t, standing.IsNat1)
	require.Equal(t, 1, worsened.Roll)
	require.True(t, worsened.IsNat1, "the 1 that stands is a natural 1")
	require.False(t, worsened.IsNat20)
}

// TestAMonsterJackOfAllTradesReadsItsStatBlockTraining is the skill roll's
// door for a monster: a guard made to hold Jack of All Trades adds
// "Jack of All Trades +1" to Insight, which its block does not list, and
// nothing to Perception, which its block lists with a bonus. Stealth
// listed at +0 adds nothing to the roll, so it is no proficiency and Jack
// joins (#3307 review m2). Catches: the proficient fact read from a
// character's skills alone, so every monster check is untrained (Jack on
// Perception too), or any listing read as training (no Jack on Stealth).
func TestAMonsterJackOfAllTradesReadsItsStatBlockTraining(t *testing.T) {
	for _, tc := range []struct {
		skill skills.Skill
		total int
		jack  []int
	}{
		{skills.Insight, 3 + 2 + 1, []int{1}},
		{skills.Perception, 3 + 2 + 2, nil},
		{skills.Stealth, 3 + 0 + 1, []int{1}},
	} {
		t.Run(string(tc.skill), func(t *testing.T) {
			guard := scoreGuard(t)
			guard.Statuses = append(guard.Statuses, status.Data{ID: "jack_of_all_trades"})
			guard.Proficiencies = append(guard.Proficiencies, monster.ProficiencyData{Skill: string(skills.Stealth), Bonus: 0})
			out, err := RollSkill(context.Background(), &SkillRollInput{Game: rulebookGame(),
				Monster: guard, Skill: string(tc.skill), Roller: &skillRoller{single: 3},
			})
			require.NoError(t, err)
			require.Equal(t, tc.total, out.Total)
			require.Equal(t, tc.jack, jackModifiers(out.Calculation))
		})
	}
}
