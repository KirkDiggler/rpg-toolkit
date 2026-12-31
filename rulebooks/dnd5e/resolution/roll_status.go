// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// roll_status.go is [RollSave] and [RollSkill] on the statuses path: the
// roller hears the save or the check as the save and check doors raise it,
// what its statuses answer joins (a Bless another member keeps up), and the
// die is thrown with the roll's own roller. A roll for a score has no DC
// and does not pause, so an offer is declined ([declineEveryOffer]), as
// the legacy roll gathered none. What the statuses spent is written back.

// declineEveryOffer answers every offer no: a roll for a score takes none.
type declineEveryOffer struct{}

// Choose declines ask.
func (declineEveryOffer) Choose(context.Context, Ask) (Answer, bool) { return Decline(), true }

// rolled is a settled roll for a score, and the sheets it changed.
type rolled struct {
	t        *pendingTest
	dirty    []*character.Data
	monsters []*monster.Data
	places   []Place
	// placesEnded are the places' endings ([PlaceEnded]).
	placesEnded []PlaceEnded
	// reachDropped is the call's [ReachDrop]s.
	reachDropped []ReachDrop
}

// rollOnStatuses throws door for checker's score, writes back what the
// statuses changed, and tears the surface down on every exit.
//
// Errors: [courier.throwTest]'s; a status that cannot be written back.
func rollOnStatuses(ctx context.Context, checker *checker, surf *surface, door *doorTest) (*rolled, error) {
	out, err := func() (*rolled, error) {
		c := checker.cast.courier
		t, err := c.throwTest(ctx, door)
		if err != nil {
			return nil, err
		}
		if err := c.writeBack(checker.cast); err != nil {
			return nil, err
		}
		_, dirty, err := checkDirty(checker.cast, checker.one.ID())
		if err != nil {
			return nil, err
		}
		places, err := dirtyPlaces(checker.cast)
		if err != nil {
			return nil, err
		}
		placesEnded, err := checker.cast.courier.placesEnded()
		if err != nil {
			return nil, err
		}
		return &rolled{t: t, dirty: dirty, monsters: dirtyMonsters(checker.cast), places: places,
			placesEnded: placesEnded, reachDropped: checker.cast.courier.reachDrops()}, nil
	}()
	if tearErr := surf.teardown(ctx); tearErr != nil {
		return nil, errors.Join(err, fmt.Errorf("resolution: teardown: %w", tearErr))
	}
	return out, err
}

// rollSaveOnStatuses is [RollSave] on the statuses path.
//
// Errors: the save event's; [rollOnStatuses]'.
func rollSaveOnStatuses(ctx context.Context, in *SaveRollInput, checker *checker, surf *surface) (*SaveRollOutput, error) {
	id := checker.one.ID()
	door, err := checker.cast.courier.saveTest(ctx, &doorSave{
		Saver: id, Ability: in.Ability,
		Source: dnd5eEvents.RollSource{Ref: attackAbilityRef(in.Ability), Name: in.Ability.Display(), SourceID: id},
		Parts:  map[string][]string{"saver": {id}}, Dice: in.Roller, Chooser: declineEveryOffer{},
	})
	if err != nil {
		return nil, errors.Join(err, surf.teardown(ctx))
	}
	r, err := rollOnStatuses(ctx, checker, surf, door)
	if err != nil {
		return nil, fmt.Errorf("resolution: saving throw roll for %q: %w", id, err)
	}
	return &SaveRollOutput{Roll: r.t.Die.Face, Total: r.t.Die.Total, IsNat1: r.t.Die.Face == 1, IsNat20: r.t.Die.Face == 20,
		Calculation: r.t.Die.Calc, DirtyCharacters: r.dirty, DirtyMonsters: r.monsters, DirtyPlaces: r.places, PlacesEnded: r.placesEnded,
		ReachDropped: r.reachDropped}, nil
}

// rollSkillOnStatuses is [RollSkill] on the statuses path: the check its
// skill's ability raises, the skill's modifier, and the situation's
// sources.
//
// Errors: the check event's; [rollOnStatuses]'.
func rollSkillOnStatuses(ctx context.Context, in *SkillRollInput, skill skills.Skill, ref *core.Ref,
	checker *checker, surf *surface,
) (*SkillRollOutput, error) {
	id, cast := checker.one.ID(), checker.cast
	e, err := statusCheckEvent(&statusCheckInput{CheckerID: id, Approach: encounter.CheckApproach{Ability: string(skill)}, Cast: cast})
	if err != nil {
		return nil, errors.Join(err, surf.teardown(ctx))
	}
	route := dnd5eEvents.RollSource{Ref: ref, Name: skills.Display(skill)}
	die := route
	die.SourceID = id
	door := &doorTest{
		Kind: status.RollCheck, Roller: id, Event: e,
		Source: die, Modifier: checker.sheet.GetSkillModifier(skill), ModifierSource: route,
		Parts: map[string][]string{"checker": {id}}, Dice: in.Roller, Chooser: declineEveryOffer{},
		Granted: checkSources(in.Granted), Imposed: checkSources(in.Imposed),
	}
	r, err := rollOnStatuses(ctx, checker, surf, door)
	if err != nil {
		return nil, fmt.Errorf("resolution: skill roll for %q: %w", id, err)
	}
	return &SkillRollOutput{Roll: r.t.Die.Face, Total: r.t.Die.Total, IsNat1: r.t.Die.Face == 1, IsNat20: r.t.Die.Face == 20,
		Calculation: r.t.Die.Calc, DirtyCharacters: r.dirty, DirtyMonsters: r.monsters, DirtyPlaces: r.places, PlacesEnded: r.placesEnded,
		ReachDropped: r.reachDropped}, nil
}
