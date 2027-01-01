// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// recordable_test.go is the guard that every roll a call hands back can be
// recorded: encounter refuses, when it records a beat, any roll component
// whose source has no ref or no name, any dice pool with no source id, and
// any calculation whose parts do not add up to its total
// ([encounter.ValidateRollCalculation], the one validator it exports; the
// d20-first and damage checks it applies on recording are unexported, so
// [unrecordable] states them itself). A part the statuses path leaves
// anonymous is refused by the host only when the beat is written, after the
// call has spent its dice; this finds it where the part is made.

var (
	eventsCalcType      = reflect.TypeOf(dnd5eEvents.RollCalculation{})
	eventsComponentType = reflect.TypeOf(dnd5eEvents.RollComponent{})
	encounterCalcType   = reflect.TypeOf(encounter.RollCalculation{})
	encounterCompType   = reflect.TypeOf(encounter.RollComponent{})
	encounterSaveType   = reflect.TypeOf(encounter.CastSave{})
	strikeType          = reflect.TypeOf(StrikeOutcome{})
	askType             = reflect.TypeOf(Ask{})
	savingThrowType     = reflect.TypeOf(saves.SavingThrowResult{})
)

// unrecordable is every reason encounter would refuse a roll the call
// handed back on out (an [*Output] or a [*CheckOutput]): its outcome, the
// saves it tells, its concentration checks and every other field it returns
// but the world and the sheets, which are written back rather than
// recorded. Each reason is named by the path to the field that carries it.
//
//   - Every calculation passes [encounter.ValidateRollCalculation], and a
//     calculation whose first part is a d20 keeps it additive.
//   - Every roll component outside a calculation (a damage line) names a
//     parseable ref and a name, as encounter's damage check does.
//   - Every save encounter is told ([encounter.CastSave]) and every strike
//     agrees with its calculation: the roll is the d20's subtotal and the
//     total its total.
//   - Every saving throw an outcome carries ([saves.SavingThrowResult]: a
//     ward's save, a target's) carries its calculation and agrees with it,
//     as encounter's warded record requires of the ward's.
//   - A posed pause that asks about a roll shows its arithmetic: an
//     [Ask] with a roll or a total carries a calculation that agrees
//     with them (a host refuses to open a posed roll's window without one).
//     A face-only ask ([Ask.FaceOnly], another creature's roll) is the
//     one exception, and it must show no total and no calculation.
func unrecordable(out any) []string {
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil
	}
	v = v.Elem()
	var problems []string
	for i := 0; i < v.NumField(); i++ {
		switch f := v.Type().Field(i); f.Name {
		case "World", "DirtyCharacter", "DirtyCharacters", "DirtyMonsters":
			continue
		default:
			if f.IsExported() {
				walkRecordable(v.Field(i), v.Type().Name()+"."+f.Name, map[uintptr]bool{}, &problems)
			}
		}
	}
	return problems
}

// checkAsk is the reason a posed ask about a roll would not show its
// arithmetic, or "".
func checkAsk(ask Ask) string {
	if ask.Roll == 0 && ask.Total == 0 {
		return ""
	}
	if ask.FaceOnly {
		if ask.Total != 0 || ask.Calculation != nil {
			return fmt.Sprintf("a face-only ask of a roll of %d shows a total %d or a calculation", ask.Roll, ask.Total)
		}
		return ""
	}
	if ask.Calculation == nil {
		return fmt.Sprintf("asks about a roll of %d (total %d) and shows no calculation", ask.Roll, ask.Total)
	}
	if ask.Calculation.Total != ask.Total {
		return fmt.Sprintf("total %d, calculation %d", ask.Total, ask.Calculation.Total)
	}
	return ""
}

// walkRecordable checks v at path and everything it holds.
func walkRecordable(v reflect.Value, path string, seen map[uintptr]bool, problems *[]string) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || seen[v.Pointer()] {
			return
		}
		seen[v.Pointer()] = true
		walkRecordable(v.Elem(), path, seen, problems)
		return
	case reflect.Interface:
		if !v.IsNil() {
			walkRecordable(v.Elem(), path, seen, problems)
		}
		return
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walkRecordable(v.Index(i), fmt.Sprintf("%s[%d]", path, i), seen, problems)
		}
		return
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			walkRecordable(iter.Value(), fmt.Sprintf("%s[%v]", path, iter.Key()), seen, problems)
		}
		return
	case reflect.Struct:
	default:
		return
	}

	switch v.Type() {
	case askType:
		if problem := checkAsk(v.Interface().(Ask)); problem != "" {
			*problems = append(*problems, path+": "+problem)
		}
	case eventsCalcType:
		calc := v.Interface().(dnd5eEvents.RollCalculation)
		checkCalculation(encounterRollCalculation(&calc), path, problems)
		return
	case encounterCalcType:
		calc := v.Interface().(encounter.RollCalculation)
		checkCalculation(&calc, path, problems)
		return
	case eventsComponentType:
		c := v.Interface().(dnd5eEvents.RollComponent)
		ref := ""
		if c.Source.Ref != nil {
			ref = c.Source.Ref.String()
		}
		checkSource(ref, c.Source.Name, path, problems)
		return
	case encounterCompType:
		c := v.Interface().(encounter.RollComponent)
		checkSource(c.Source.Ref, c.Source.Name, path, problems)
		return
	case encounterSaveType:
		save := v.Interface().(encounter.CastSave)
		if save.Calculation == nil {
			*problems = append(*problems, path+": a save told with no calculation")
		} else {
			checkAgreement(save.Calculation, save.Roll, save.Total, path, problems)
		}
	case savingThrowType:
		thrown := v.Interface().(saves.SavingThrowResult)
		if thrown.Calculation == nil {
			*problems = append(*problems, path+": a saving throw with no calculation")
		} else {
			checkAgreement(encounterRollCalculation(thrown.Calculation), thrown.Roll, thrown.Total, path, problems)
		}
	case strikeType:
		if struck := v.Interface().(StrikeOutcome); struck.Calculation != nil {
			checkAgreement(encounterRollCalculation(struck.Calculation), struck.Roll, struck.Total, path, problems)
		}
	}
	for i := 0; i < v.NumField(); i++ {
		if !v.Type().Field(i).IsExported() {
			continue
		}
		walkRecordable(v.Field(i), path+"."+v.Type().Field(i).Name, seen, problems)
	}
}

// checkCalculation is encounter's own validator on calc, and the d20-first
// rule it applies when a recorded calculation leads with a d20.
func checkCalculation(calc *encounter.RollCalculation, path string, problems *[]string) {
	if err := encounter.ValidateRollCalculation(calc); err != nil {
		*problems = append(*problems, fmt.Sprintf("%s: %v", path, err))
		return
	}
	if first := calc.Components[0]; first.Dice != nil && first.Dice.DieSize == 20 && first.SubtractDice {
		*problems = append(*problems, path+": the d20 is subtracted")
	}
}

// checkAgreement is encounter's rule for a recorded d20 roll: the
// calculation leads with an additive d20 whose subtotal is roll, and its
// total is total.
func checkAgreement(calc *encounter.RollCalculation, roll, total int, path string, problems *[]string) {
	if len(calc.Components) == 0 {
		return
	}
	first := calc.Components[0]
	switch {
	case first.Dice == nil || first.Dice.DieSize != 20 || first.SubtractDice:
		*problems = append(*problems, path+": first component must be an additive d20 pool")
	case first.Dice.Subtotal != roll || calc.Total != total:
		*problems = append(*problems, fmt.Sprintf("%s: roll %d total %d, calculation says %d and %d",
			path, roll, total, first.Dice.Subtotal, calc.Total))
	}
}

// checkSource is encounter's rule for a recorded component's source: a ref
// that parses and a name.
func checkSource(ref, name, path string, problems *[]string) {
	if ref == "" {
		*problems = append(*problems, path+": source: ref is required")
		return
	}
	if _, err := core.ParseString(ref); err != nil {
		*problems = append(*problems, fmt.Sprintf("%s: source: ref %q is invalid: %v", path, ref, err))
	}
	if strings.TrimSpace(name) == "" {
		*problems = append(*problems, path+": source: name is required")
	}
}

// RecordableTestSuite holds the guard itself to the defect it was written
// for: the statuses path's attack roll named the sheet's bonus "modifier"
// with no ref, and encounter refused the struck beat.
type RecordableTestSuite struct {
	suite.Suite
}

func TestRecordableSuite(t *testing.T) {
	suite.Run(t, new(RecordableTestSuite))
}

// TestAnAnonymousPartIsRefusedWhereEncounterRefusesIt is the guard finding
// what encounter refused, and passing what it records.
func (s *RecordableTestSuite) TestAnAnonymousPartIsRefusedWhereEncounterRefusesIt() {
	ten, five := 10, 5
	d20 := dnd5eEvents.RollComponent{
		Source: dnd5eEvents.RollSource{Ref: refs.Weapons.Longsword(), Name: "Longsword", SourceID: "alice"},
		Dice: &dnd5eEvents.DiceTrace{
			Notation: "1d20", DieSize: 20, OriginalRolls: []int{ten}, FinalRolls: []int{ten}, Subtotal: ten,
		},
	}
	anonymous := StrikeOutcome{Roll: 10, Total: 15, Calculation: dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{
		d20, {Source: dnd5eEvents.RollSource{Name: "modifier", SourceID: "alice"}, Modifier: &five},
	})}
	s.Equal([]string{"Output.Outcome.Calculation: roll component 1: source: ref is required"},
		unrecordable(&Output{Outcome: anonymous}))

	named := StrikeOutcome{Roll: 10, Total: 15, Calculation: dnd5eEvents.NewRollCalculation([]dnd5eEvents.RollComponent{
		d20, {Source: dnd5eEvents.RollSource{Ref: refs.Weapons.Longsword(), Name: "Longsword"}, Modifier: &five},
	})}
	s.Empty(unrecordable(&Output{Outcome: named}))
}

// TestAPosedRollWithNoArithmeticIsRefused: a pause asking about a roll
// with no calculation is a window the host refuses to open.
func (s *RecordableTestSuite) TestAPosedRollWithNoArithmeticIsRefused() {
	out := &Output{Posed: &Pause{Kind: PauseStatusOffer, Ask: Ask{Audience: "a", Roll: 8, Total: 10}}}
	s.Require().Len(unrecordable(out), 1)
	s.Contains(unrecordable(out)[0], "shows no calculation")

	out.Posed.Ask.Roll, out.Posed.Ask.Total = 0, 0
	s.Empty(unrecordable(out), "an ask before any die shows nothing to add up")
}

// meantUnknown are the ids a test holds knowing no game has them, each
// with why: an inert load proved on purpose. Any other held id the game
// does not have is a typo the root's inert load would hide
// ([status.Game.Unknown]): a scene that holds one fails [unknownHeld].
var meantUnknown = map[string]string{
	"nope":              "an id nobody has loads inert (courier_held_test.go)",
	"nobody_wrote_this": "every entry loads an id nobody has inert (entries_game_test.go)",
	"no_such_status":    "the projection loads an id nobody has inert (courier_armor_test.go)",
	worldDazed:          "a world status gone from the list (inert_status_test.go)",
	worldMoved:          "a world status gone from the list (inert_status_test.go)",
	worldToughened:      "a world status gone from the list (inert_status_test.go, origin_test.go)",
}

// unknownHeld is every status a scene's participants and places hold that
// game does not have and no test said it means ([meantUnknown]), named by
// holder. A nil game reads nothing.
func unknownHeld(game *status.Game, cast []Participant, places []Place) []string {
	if game == nil {
		return nil
	}
	var problems []string
	check := func(holder string, saved []status.Data) {
		for _, id := range game.Unknown(saved) {
			if _, meant := meantUnknown[id]; !meant {
				problems = append(problems, fmt.Sprintf("%s holds %q, which the game does not have", holder, id))
			}
		}
	}
	for _, p := range cast {
		switch {
		case p.Character != nil:
			check(p.Character.ID, p.Character.Statuses)
		case p.Monster != nil:
			check(p.Monster.ID, p.Monster.Statuses)
		}
	}
	for _, p := range places {
		check(p.ID, p.Statuses)
	}
	return problems
}
