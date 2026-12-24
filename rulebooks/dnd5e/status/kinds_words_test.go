// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// WordsSuite covers the words added for the real conditions and the
// author's released words: every new kind and field through Encode and
// Decode, the helpers that read them, and the whole-set check's refusal of
// a kind on an event that can never deliver it.
type WordsSuite struct{ suite.Suite }

func TestWordsSuite(t *testing.T) { suite.Run(t, new(WordsSuite)) }

// on is one effect on subject doing dos.
func on(subject effects.Subject, dos ...status.Do) status.Effect {
	return status.Effect{On: []effects.Subject{subject}, Do: dos}
}

func (s *WordsSuite) TestEveryNewKindRoundTrips() {
	every := status.Status{
		Again: effects.Stack,
		Effects: []status.Effect{
			on(status.Can, status.Cannot{What: []effects.Value{status.CanMove, status.CanSpeak}}),
			on(status.ArmorClass, status.Base{Amount: 10, AmountFrom: []string{"dex_mod", "con_mod"}}),
			on(status.Wield, status.Use{Ability: []effects.Value{status.Dex, status.Wis}, Dice: "1d8",
				DiceBy: &status.Steps{Number: "monk_level", Dice: map[int]string{1: "1d4"}}, Magical: true}),
			on(status.Attack, status.CritRange{From: 19}),
			on(status.DroppedToZero, status.LeaveAt{HP: 1}),
			on(status.FightStart,
				status.Heal{Amount: 5, AmountFrom: "con_mod"},
				status.Pass{Rounds: 3},
				status.Relocate{To: "dnd5e:regions:cellar"},
				status.Show{Screen: status.ScreenFadeOut},
				status.Show{Screen: status.ScreenWords, Words: "You wake in the cellar."},
				status.Show{Screen: status.ScreenFadeIn},
				status.Show{What: "flames"},
			),
			on(status.Appearance, status.Show{Does: "dnd5e:activities:drunken-sway"}, status.Show{Drawn: "dnd5e:visuals:flames"}),
			on(status.Damage,
				status.Bonus{Dice: "1d4", Subtract: true},
				status.Bonus{Dice: "1d4", Type: status.Radiant},
				status.Bonus{WeaponDice: 1, NotDoubled: true,
					By: &status.Steps{Number: "barbarian_level", WeaponDice: map[int]int{9: 1, 13: 2, 17: 3}}},
				status.Reroll{Below: 2, Weapon: true},
			),
		},
	}
	text, err := status.Encode(every)
	s.Require().NoError(err)
	back, err := status.Decode(text)
	s.Require().NoError(err)
	s.Equal(every, back)
}

// The data form of each new kind, as an author or a site saves it.
func (s *WordsSuite) TestTheDataForm() {
	st := decoded(s.T(), `{"again": "replace", "effects": [
	  {"on": ["can"], "do": [{"kind": "cannot", "what": ["move", "act"]}]},
	  {"on": ["armor_class"], "do": [{"kind": "base", "amount": 10, "amount_from": ["dex_mod", "wis_mod"]}]},
	  {"on": ["weapon"], "do": [{"kind": "use", "ability": ["dex"], "dice_by": {"number": "monk_level", "dice": {"1": "1d4", "5": "1d6"}}}]},
	  {"on": ["attack"], "do": [{"kind": "crit_range", "from": 19}]},
	  {"on": ["dropped_to_zero"], "do": [{"kind": "leave_at", "hp": 1}]},
	  {"on": ["relocated"], "do": [{"kind": "heal", "amount": 4}, {"kind": "pass", "rounds": 2}, {"kind": "relocate", "to": "cellar"},
	    {"kind": "show", "screen": "words", "words": "Hic."}]},
	  {"on": ["appearance"], "do": [{"kind": "show", "does": "dnd5e:activities:drunken-sway"}]},
	  {"on": ["damage"], "do": [{"kind": "bonus", "dice": "1d4", "type": "radiant"}, {"kind": "bonus", "dice": "1d4", "subtract": true},
	    {"kind": "bonus", "weapon_dice": 1, "not_doubled": true}, {"kind": "reroll", "below": 2, "weapon": true}]}
	]}`)
	var dos []status.Do
	for _, e := range st.Effects {
		dos = append(dos, e.Do...)
	}
	s.Equal([]status.Do{
		status.Cannot{What: []effects.Value{status.CanMove, status.CanAct}},
		status.Base{Amount: 10, AmountFrom: []string{"dex_mod", "wis_mod"}},
		status.Use{Ability: []effects.Value{status.Dex}, DiceBy: &status.Steps{Number: "monk_level", Dice: map[int]string{1: "1d4", 5: "1d6"}}},
		status.CritRange{From: 19},
		status.LeaveAt{HP: 1},
		status.Heal{Amount: 4}, status.Pass{Rounds: 2}, status.Relocate{To: "cellar"},
		status.Show{Screen: status.ScreenWords, Words: "Hic."},
		status.Show{Does: "dnd5e:activities:drunken-sway"},
		status.Bonus{Dice: "1d4", Type: status.Radiant}, status.Bonus{Dice: "1d4", Subtract: true},
		status.Bonus{WeaponDice: 1, NotDoubled: true}, status.Reroll{Below: 2, Weapon: true},
	}, dos)

	_, err := status.Decode([]byte(`{"again": "replace", "effects": [{"on": ["can"], "do": [{"kind": "cannot", "what": ["move"], "why": "asleep"}]}]}`))
	s.EqualError(err, `effect 0, do 0 (cannot): json: unknown field "why"`)
	_, err = status.Decode([]byte(`{"again": "replace", "effects": [{"on": ["can"], "when": [{"wat": ["move"]}]}]}`))
	s.EqualError(err, `effect 0: unknown fact "wat"`)
}

func (s *WordsSuite) TestTally() {
	t := status.Tally([]status.Bonus{
		{Amount: 2},
		{Dice: "1d4"},
		{Dice: "1d4", Subtract: true},
		{Amount: 1, Subtract: true},
		{Dice: "2d6", NotDoubled: true},
		{WeaponDice: 2},
		{WeaponDice: 1, NotDoubled: true},
		{Dice: "1d4", Type: status.Radiant},
	})
	s.Equal(status.Tallied{
		Amount: 1, Dice: []string{"1d4"}, Kept: []string{"2d6"}, Minus: []string{"1d4"},
		WeaponDice: 2, KeptWeaponDice: 1, Typed: []status.Bonus{{Dice: "1d4", Type: status.Radiant}},
	}, t)

	amount, dice := status.Sum([]status.Bonus{{Amount: 2, Dice: "1d4"}, {Dice: "1d4", Subtract: true}, {Dice: "2d6", NotDoubled: true}, {Dice: "1d8", Type: status.Fire}})
	s.Equal(2, amount)
	s.Equal([]string{"1d4", "2d6"}, dice, "Sum is the dice that add, untyped")
}

func (s *WordsSuite) TestCritFromAndUseOf() {
	s.Equal(20, status.CritFrom(nil))
	s.Equal(19, status.CritFrom([]status.Do{status.CritRange{From: 19}, status.Bonus{Amount: 1}}))
	s.Equal(18, status.CritFrom([]status.Do{status.CritRange{From: 19}, status.CritRange{From: 18}}), "the lowest")

	s.Equal(status.Use{Ability: []effects.Value{status.Dex, status.Wis}, Dice: "1d8", Magical: true}, status.UseOf([]status.Use{
		{Ability: []effects.Value{status.Dex}, Dice: "1d6"},
		{Ability: []effects.Value{status.Wis, status.Dex}, Dice: "1d8", Magical: true},
		{},
	}))
}

func (s *WordsSuite) TestFillTheNewNumbers() {
	filled, err := status.Fill([]status.Do{
		status.Bonus{WeaponDice: 0, By: &status.Steps{Number: "barbarian_level", WeaponDice: map[int]int{9: 1, 13: 2, 17: 3}}, NotDoubled: true},
		status.Heal{AmountFrom: "con_mod"},
		status.Use{Ability: []effects.Value{status.Dex}, DiceBy: &status.Steps{Number: "monk_level", Dice: map[int]string{1: "1d4", 5: "1d6"}}},
	}, map[string]int{"barbarian_level": 13, "con_mod": 3, "monk_level": 6})
	s.Require().NoError(err)
	s.Equal([]status.Do{
		status.Bonus{WeaponDice: 2, NotDoubled: true},
		status.Heal{Amount: 3},
		status.Use{Ability: []effects.Value{status.Dex}, Dice: "1d6"},
	}, filled)

	low, err := status.Fill([]status.Do{status.Bonus{By: &status.Steps{Number: "barbarian_level", WeaponDice: map[int]int{9: 1}}}},
		map[string]int{"barbarian_level": 5})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.Bonus{}}, low, "below the first step: no weapon dice")
}

func (s *WordsSuite) TestCannotAny() {
	answers := []status.Answer{
		{Status: "asleep", State: effects.Applies, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove, status.CanAct}}}},
		{Status: "silenced", State: effects.Applies, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanSpeak}}}},
		{Status: "held", State: effects.DoesNotApply, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove}}}},
		{Status: "asleep", State: effects.Applies, Do: []status.Do{status.Cannot{What: []effects.Value{status.CanMove}}}},
	}
	cannot, by := status.CannotAny(answers, status.CanMove)
	s.True(cannot)
	s.Equal([]string{"asleep"}, by, "each status once; one that does not apply takes nothing")
	cannot, by = status.CannotAny(answers, status.CanNotice)
	s.False(cannot)
	s.Empty(by)
}

func (s *WordsSuite) TestSeenFrom() {
	answers := []status.Answer{
		{Status: "drunk", State: effects.Applies, Do: []status.Do{status.Show{Does: "dnd5e:activities:drunken-sway"}, status.Show{Drawn: "dnd5e:visuals:flushed"}}},
		{Status: "burning", State: effects.Applies, Do: []status.Do{status.Show{Drawn: "dnd5e:visuals:flames"}}},
		{Status: "asleep", State: effects.Applies, Do: []status.Do{status.Show{Does: "dnd5e:activities:sleeping"}, status.Show{Drawn: "dnd5e:visuals:flames"}}},
		{Status: "hidden", State: effects.DoesNotApply, Do: []status.Do{status.Show{Does: "dnd5e:activities:crouch"}}},
	}
	s.Equal(status.Seen{
		Body: []status.SeenDoing{{Activity: "dnd5e:activities:sleeping", Status: "asleep"}, {Activity: "dnd5e:activities:drunken-sway", Status: "drunk"}},
		Drawn: []status.SeenDrawn{
			{Visual: "dnd5e:visuals:flushed", Statuses: []string{"drunk"}},
			{Visual: "dnd5e:visuals:flames", Statuses: []string{"burning", "asleep"}},
		},
	}, status.SeenFrom(answers))
}

func (s *WordsSuite) TestSayDoForTheNewKinds() {
	for _, x := range []struct {
		do   status.Do
		says string
	}{
		{status.Cannot{What: []effects.Value{status.CanMove, status.CanAct}}, "cannot move, act"},
		{status.Base{Amount: 10, AmountFrom: []string{"dex_mod", "con_mod"}}, "armor class 10 + dex_mod + con_mod"},
		{status.Use{Ability: []effects.Value{status.Dex}, Dice: "1d6"}, "may use dex, damage die 1d6"},
		{status.Use{Ability: []effects.Value{status.Wis}, Dice: "1d8", Magical: true}, "may use wis, damage die 1d8, magical"},
		{status.Use{DiceBy: &status.Steps{Number: "monk_level"}}, "damage die by monk_level"},
		{status.CritRange{From: 19}, "critical on 19-20"},
		{status.LeaveAt{HP: 1}, "left at 1 hit points"},
		{status.Heal{Amount: 4}, "heals 4"},
		{status.Heal{AmountFrom: "con_mod"}, "heals con_mod"},
		{status.Pass{Rounds: 3}, "3 rounds pass"},
		{status.Relocate{To: "cellar"}, "moves to cellar"},
		{status.Show{Screen: status.ScreenFadeOut}, "the screen fades out"},
		{status.Show{Screen: status.ScreenWords, Words: "Hic."}, "shows: Hic."},
		{status.Show{Screen: status.ScreenFadeIn}, "the screen fades in"},
		{status.Show{Does: "dnd5e:activities:sleeping"}, "its body does dnd5e:activities:sleeping"},
		{status.Show{Drawn: "dnd5e:visuals:flames"}, "drawn on it: dnd5e:visuals:flames"},
		{status.Bonus{Dice: "1d4", Subtract: true}, "-1d4"},
		{status.Bonus{Amount: 1, Subtract: true}, "-1"},
		{status.Bonus{Dice: "1d4", Type: status.Radiant}, "+1d4 radiant"},
		{status.Bonus{WeaponDice: 1}, "+1 weapon die"},
		{status.Bonus{WeaponDice: 3}, "+3 weapon dice"},
		{status.Reroll{Below: 2, Weapon: true}, "rerolls weapon damage dice of 2 or less"},
	} {
		s.Equal(x.says, status.SayDo(x.do))
	}
}

// A kind on an event that can never deliver it is refused, naming the
// status.
func (s *WordsSuite) TestKindsOnTheWrongEvent() {
	g := siteGame(s.T(), `{
	  "misplaced": {"again": "replace", "effects": [
	    {"on": ["attack"], "do": [{"kind": "base", "amount": 10}, {"kind": "cannot", "what": ["move"]}, {"kind": "use", "ability": ["dex"]},
	      {"kind": "leave_at", "hp": 1}, {"kind": "become", "armor_class": 12}, {"kind": "resistance"}, {"kind": "reroll", "below": 2}]},
	    {"on": ["damage"], "do": [{"kind": "crit_range", "from": 19}, {"kind": "show", "does": "dnd5e:activities:sleeping"}]}
	  ]},
	  "steps on questions": {"again": "replace", "effects": [
	    {"on": ["armor_class", "can"], "do": [{"kind": "heal", "amount": 1}]},
	    {"on": ["appearance"], "do": [{"kind": "show", "screen": "fade_out"}]},
	    {"on": ["weapon"], "do": [{"kind": "cancel"}]}
	  ]},
	  "answers on ends": {"again": "replace", "effects": [
	    {"on": ["ends"], "do": [{"kind": "mode", "toward": "advantage"}, {"kind": "apply", "status": "misplaced", "to": "holder"}]}
	  ]}
	}`)
	s.Equal([]string{
		`answers on ends: effect 0: a mode is an answer, and "ends" asks nothing`,
		`misplaced: effect 0: a base answers only "armor_class", not "attack"`,
		`misplaced: effect 0: a cannot answers only "can", not "attack"`,
		`misplaced: effect 0: a use answers only "weapon", not "attack"`,
		`misplaced: effect 0: a leave_at answers only "dropped_to_zero" or "save_result" or "roll_result" or "choice", not "attack"`,
		`misplaced: effect 0: a become answers only "sheet", not "attack"`,
		`misplaced: effect 0: a resistance answers only "damaged", not "attack"`,
		`misplaced: effect 0: a reroll answers only "damage", not "attack"`,
		`misplaced: effect 1: a crit_range answers only "attack", not "damage"`,
		`misplaced: effect 1: a show with does or drawn answers only "appearance", not "damage"`,
		`steps on questions: effect 0: a heal is a step, and "armor_class" is a question that carries out none`,
		`steps on questions: effect 0: a heal is a step, and "can" is a question that carries out none`,
		`steps on questions: effect 1: a show is a step, and "appearance" is a question that carries out none`,
		`steps on questions: effect 2: a cancel is a step, and "weapon" is a question that carries out none`,
	}, messages(g.Check()))
}

// The same kinds where they belong are sound.
func (s *WordsSuite) TestKindsWhereTheyBelong() {
	g, err := status.NewGame(&status.GameInput{Site: map[string]json.RawMessage{
		"placed": json.RawMessage(`{"again": "replace", "effects": [
		  {"on": ["armor_class"], "do": [{"kind": "base", "amount": 10}, {"kind": "bonus", "amount": 1}]},
		  {"on": ["can"], "do": [{"kind": "cannot", "what": ["move"]}]},
		  {"on": ["weapon"], "do": [{"kind": "use", "ability": ["dex"]}]},
		  {"on": ["attack"], "do": [{"kind": "crit_range", "from": 19}, {"kind": "mode", "toward": "advantage"}]},
		  {"on": ["dropped_to_zero"], "do": [{"kind": "leave_at", "hp": 1}, {"kind": "save", "to": "holder", "ability": "con", "dc": 5, "for": "fortitude"}]},
		  {"on": ["save_result"], "when": [{"for": ["fortitude"], "save": ["passed"]}], "do": [{"kind": "leave_at", "hp": 1}]},
		  {"on": ["appearance"], "do": [{"kind": "show", "drawn": "dnd5e:visuals:flames"}]},
		  {"on": ["leaving_reach"], "do": [{"kind": "cancel"}]},
		  {"on": ["ends"], "do": [{"kind": "show", "screen": "fade_in"}, {"kind": "relocate", "to": "cellar"}]}
		]}`),
	}})
	s.Require().NoError(err)
	s.Empty(g.Check())
}
