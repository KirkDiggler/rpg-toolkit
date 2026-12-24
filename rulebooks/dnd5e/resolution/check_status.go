// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// check_status.go is the check door on the statuses path (courier plan R8):
// [MakeCheck] over a checker or company that holds statuses. The checker
// hears check (the approach's ability), its statuses' Mode, Bonus and
// AutoFail join the test, the die is thrown, the checker hears rolled and an
// offer it takes (Guidance's die, Bardic Inspiration's) joins
// ([courier.throwTest]). The AbilityCheckChain and the check offer chain are
// not published, and the check never poses: an offer goes to
// [CheckInput.Chooser]. What the statuses spent is written back to their
// sheets, which come back dirty.

// makeStatusCheck is [makeCheckOn] on the statuses path, for the attached
// checker. It tears the surface down on every exit.
//
// Errors: an approach the sheet cannot roll ([bestApproach]'s);
// [courier.throwTest]'s; a status that cannot be written back.
func makeStatusCheck(ctx context.Context, in *CheckInput, checker *checker, surf *surface) (*CheckOutput, error) {
	out, err := statusCheck(ctx, in, checker)
	if tearErr := surf.teardown(ctx); tearErr != nil {
		return nil, errors.Join(err, fmt.Errorf("resolution: teardown: %w", tearErr))
	}
	if err != nil {
		return nil, fmt.Errorf("resolution: check for %q: %w", checker.one.ID(), err)
	}
	return out, nil
}

// statusCheck throws the check and builds its output.
func statusCheck(ctx context.Context, in *CheckInput, checker *checker) (*CheckOutput, error) {
	cast, id := checker.cast, checker.one.ID()
	applied, modifier, skill, err := bestApproach(checker.sheet, in.Approaches)
	if err != nil {
		return nil, err
	}
	e, err := statusCheckEvent(&statusCheckInput{CheckerID: id, Approach: applied, Cast: cast})
	if err != nil {
		return nil, err
	}
	ref, name := checkApproachSource(applied, skill)
	c := cast.courier
	t, err := c.throwTest(ctx, &doorTest{
		Kind: status.RollCheck, Roller: id, Event: e, Against: applied.DC,
		Source:   dnd5eEvents.RollSource{Ref: ref, Name: name, SourceID: id},
		Modifier: modifier,
		// The legacy check names its modifier by the approach, as its die.
		ModifierSource: dnd5eEvents.RollSource{Ref: ref, Name: name},
		Granted:        checkSources(in.Granted),
		Imposed:        checkSources(in.Imposed),
		Parts:          map[string][]string{"checker": {id}},
		Dice:           in.Roller, Chooser: c.doorChooser(in.Chooser),
	})
	if err != nil {
		return nil, err
	}
	if err := c.writeBack(cast); err != nil {
		return nil, err
	}
	result := &checks.AbilityCheckResult{
		Roll: t.Die.Face, Total: t.Die.Total, DC: t.Against, Success: t.passed(),
		IsNat1: t.Die.Face == 1, IsNat20: t.Die.Face == 20,
		AutoFailed: c.autoFailed(t), Calculation: t.Die.Calc,
	}
	out := &CheckOutput{Result: result, Applied: applied, Calculation: t.Die.Calc}
	out.DirtyCharacter, out.DirtyCharacters, err = checkDirty(cast, id)
	if err != nil {
		return nil, err
	}
	out.DirtyMonsters = dirtyMonsters(cast)
	return out, nil
}

// checkSources is each of the situation's own sources as a roll's source.
func checkSources(srcs []dnd5eEvents.CheckModifierSource) []dnd5eEvents.RollSource {
	out := make([]dnd5eEvents.RollSource, 0, len(srcs))
	for _, src := range srcs {
		out = append(out, src.RollSource())
	}
	return out
}
