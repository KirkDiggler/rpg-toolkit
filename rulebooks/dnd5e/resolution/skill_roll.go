// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SkillRollInput is one character or monster rolling a skill for its total.
type SkillRollInput struct {
	// Character is the roller's sheet as the host stored it, when the roller
	// is a character. Exactly one of Character and Monster is set; both, or
	// neither, is refused (ErrBadParticipant).
	Character *character.Data

	// Monster is the roller when it is a monster.
	Monster *monster.Data

	// Others are the other participants of the scene, as [CheckInput.Others].
	Others []Participant

	// Skill is a rulebook skill id ("perception", "sleight-of-hand"). Anything
	// else, a bare ability included, is refused (ErrBadCheck) before any die.
	Skill string

	// Granted are the advantage sources the situation brings, as
	// [CheckInput.Granted].
	Granted []dnd5eEvents.CheckModifierSource

	// Imposed are the disadvantage sources the situation brings, as
	// [CheckInput.Imposed].
	Imposed []dnd5eEvents.CheckModifierSource

	// Roller rolls the d20. REQUIRED, never defaulted (ErrNoRoller).
	Roller dice.Roller

	// Game is the game's statuses, as [CheckInput.Game]: with it and no
	// condition held the roll is on the statuses path, where what the
	// roller holds (a Bless another member keeps up) is heard; otherwise it
	// runs legacy and held statuses are carried untouched.
	Game *status.Game

	// Places are the standing places' held statuses, as the host saves them
	// ([Input.Places]): a place's status hears and ends here as a
	// participant's does (a link that ends takes the place's status with it).
	Places []Place
}

// SkillRollOutput is the roll and its total. There is no DC and no success:
// the caller compares the total with whatever it stands against.
type SkillRollOutput struct {
	// Roll is the kept d20 face.
	Roll int

	// Total is the roll plus the skill's modifier and any chain bonuses.
	Total int

	// IsNat1 and IsNat20 are read off the kept face.
	IsNat1, IsNat20 bool

	// Calculation is the sourced arithmetic: the d20 with every face and its
	// keep record, then the modifier, then the chain's bonuses.
	Calculation *dnd5eEvents.RollCalculation

	// DirtyCharacters is every character sheet the roll changed.
	DirtyCharacters []*character.Data

	// DirtyMonsters is every monster sheet the roll changed.
	DirtyMonsters []*monster.Data

	// DirtyPlaces are the places whose held statuses changed
	// ([Output.DirtyPlaces]); one now holding nothing is here with no
	// statuses, and its area ends.
	DirtyPlaces []Place
	// PlacesEnded is every status a place held that ended in this call,
	// told as the place's ([PlaceEnded]) and never as a member's ending.
	PlacesEnded []PlaceEnded
}

// RollSkill rolls a skill for its total, with no difficulty. It is made on the
// same chain and through the same door as [MakeCheck], for a character or a
// monster, and takes the situation's Granted and Imposed sources; what it
// returns is a number for the caller to compare, never a pass or a fail.
//
// It gathers no offers. A held offer on a roll for a score (Guidance) is not
// ruled: the pause machinery carries a DC, and a roll with none has nothing to
// pause on. The roll finishes in this call.
func RollSkill(ctx context.Context, in *SkillRollInput) (*SkillRollOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Roller == nil {
		return nil, fmt.Errorf("%w: a skill roll rolls a d20", ErrNoRoller)
	}
	skill, err := skills.GetByID(in.Skill)
	if err != nil {
		return nil, fmt.Errorf("%w: %q is not a rulebook skill", ErrBadCheck, in.Skill)
	}
	ref := skillRef(skill)
	if ref == nil {
		return nil, fmt.Errorf("%w: %q has no skill ref", ErrBadCheck, in.Skill)
	}

	surf := newSurface(events.NewEventBus())
	checker, err := attachChecker(ctx, surf, in.Character, in.Monster, in.Others, in.Game, in.Places)
	if err != nil {
		return nil, err
	}
	one, cast, sheet := checker.one, checker.cast, checker.sheet

	// The door, once and unconditionally, as [makeCheckOn] calls it.
	ctx = installTruth(ctx, nil, cast, nil)
	if callShape(cast) == shapeStatuses {
		return rollSkillOnStatuses(ctx, in, skill, ref, checker, surf)
	}

	route := dnd5eEvents.RollSource{Ref: ref, Name: skills.Display(skill)}
	result, rollErr := checks.MakeAbilityCheck(ctx, &checks.AbilityCheckInput{
		Roller:         in.Roller,
		EventBus:       surf,
		CheckerID:      one.ID(),
		Skill:          skill,
		DC:             0,
		Modifier:       sheet.GetSkillModifier(skill),
		D20Source:      route,
		ModifierSource: route,
		Granted:        in.Granted,
		Imposed:        in.Imposed,
	})
	if rollErr != nil {
		return nil, errors.Join(
			fmt.Errorf("resolution: skill roll for %q: %w", one.ID(), rollErr),
			surf.teardown(ctx),
		)
	}

	if tearErr := surf.teardown(ctx); tearErr != nil {
		return nil, fmt.Errorf("resolution: teardown: %w", tearErr)
	}

	out := &SkillRollOutput{
		Roll:        result.Roll,
		Total:       result.Total,
		IsNat1:      result.IsNat1,
		IsNat20:     result.IsNat20,
		Calculation: result.Calculation,
	}
	_, out.DirtyCharacters, err = checkDirty(cast, one.ID())
	if err != nil {
		return nil, err
	}
	out.DirtyMonsters = dirtyMonsters(cast)

	return out, nil
}

// SkillRollWorsenInput re-makes a roll already made, at disadvantage.
type SkillRollWorsenInput struct {
	// Roll is the standing roll. Its Calculation is required.
	Roll *SkillRollOutput

	// Imposed is the source that imposes the disadvantage. Its ref, name and
	// entity are required.
	Imposed dnd5eEvents.CheckModifierSource

	// Roller rolls the one more d20. REQUIRED (ErrNoRoller).
	Roller dice.Roller
}

// WorsenSkillRoll re-makes a roll already made at disadvantage: it rolls one
// more d20 and keeps the lower face, with the same modifier, and the record
// shows both dice. It works on the standing calculation alone: no sheet is
// loaded and no chain is fired again.
//
//   - A straight single die becomes two faces with the lower kept, and a keep
//     record naming Imposed.
//   - A roll already at disadvantage gains Imposed in its keep record and
//     rolls nothing.
//   - A roll at advantage, or one whose advantage and disadvantage cancelled,
//     is refused (ErrBadCheck): re-making it is not ruled.
//
// The standing roll is not changed; the answer is a new output.
func WorsenSkillRoll(ctx context.Context, in *SkillRollWorsenInput) (*SkillRollOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Roller == nil {
		return nil, fmt.Errorf("%w: a worsened skill roll may roll a d20", ErrNoRoller)
	}
	if in.Roll == nil || in.Roll.Calculation == nil || len(in.Roll.Calculation.Components) == 0 ||
		in.Roll.Calculation.Components[0].Dice == nil {
		return nil, fmt.Errorf("%w: the standing roll has no d20 to worsen", ErrBadCheck)
	}
	source := in.Imposed.RollSource()
	if source.Ref == nil || source.Name == "" || source.SourceID == "" {
		return nil, fmt.Errorf("%w: the source that imposes disadvantage needs a ref, a name and an entity", ErrBadCheck)
	}

	calculation := dnd5eEvents.CloneRollCalculation(in.Roll.Calculation)
	d20 := calculation.Components[0].Dice
	switch {
	case d20.Keep == nil && len(d20.FinalRolls) == 1 && len(d20.Rerolls) == 0:
		face, err := in.Roller.Roll(ctx, 20)
		if err != nil {
			return nil, fmt.Errorf("resolution: worsen skill roll: %w", err)
		}
		if face < 1 || face > 20 {
			return nil, fmt.Errorf("resolution: worsen skill roll: d20 face is %d outside 1..20", face)
		}
		faces := []int{d20.FinalRolls[0], face}
		kept := 0
		if faces[1] < faces[0] {
			kept = 1
		}
		calculation.Components[0].Dice = &dnd5eEvents.DiceTrace{
			Notation:      "2d20",
			DieSize:       20,
			OriginalRolls: append([]int(nil), faces...),
			FinalRolls:    append([]int(nil), faces...),
			KeptIndices:   []int{kept},
			Subtotal:      faces[kept],
			Keep:          &dnd5eEvents.DiceKeep{Rule: dnd5eEvents.KeepDisadvantage, Imposed: []dnd5eEvents.RollSource{source}},
		}
	case d20.Keep != nil && d20.Keep.Rule == dnd5eEvents.KeepDisadvantage:
		d20.Keep.Imposed = append(d20.Keep.Imposed, source)
	default:
		return nil, fmt.Errorf("%w: a roll at advantage is not re-made here", ErrBadCheck)
	}

	calculation = dnd5eEvents.NewRollCalculation(calculation.Components)
	if err := dnd5eEvents.ValidateRollCalculation(calculation); err != nil {
		return nil, fmt.Errorf("resolution: worsened skill roll is invalid: %w", err)
	}

	d20 = calculation.Components[0].Dice
	roll := d20.FinalRolls[0]
	if len(d20.KeptIndices) == 1 {
		roll = d20.FinalRolls[d20.KeptIndices[0]]
	}
	return &SkillRollOutput{
		Roll:        roll,
		Total:       calculation.Total,
		IsNat1:      roll == 1,
		IsNat20:     roll == 20,
		Calculation: calculation,
	}, nil
}
