// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// check_status.go is the check door on the statuses path (courier plan R8):
// [MakeCheck] over a checker or company that holds statuses. The checker
// hears check (the approach's ability), its statuses' Mode, Bonus and
// AutoFail join the test, the die is thrown, the checker hears rolled and an
// offer it takes (Guidance's die, Bardic Inspiration's) joins
// ([courier.carryTest]). The AbilityCheckChain and the check offer chain are
// not published. An offer goes to [CheckInput.Chooser]; one it does not
// answer, or any with no chooser, pauses the check ([CheckOutput.Posed],
// [PauseStatusOffer]) and [ResumeCheck] carries it on with the answer. What
// the statuses spent is written back to their sheets, which come back
// dirty.

// makeStatusCheck is [makeCheckOn] on the statuses path, for the attached
// checker. It tears the surface down on every exit.
//
// Errors: an approach the sheet cannot roll ([bestApproach]'s);
// [courier.throwTest]'s; a status that cannot be written back.
func makeStatusCheck(ctx context.Context, in *CheckInput, checker *checker, surf *surface) (*CheckOutput, error) {
	out, err := statusCheck(ctx, in, checker)
	if err == nil {
		witnessCheck(checker.cast.courier, nil, out)
	}
	if tearErr := surf.teardown(ctx); tearErr != nil {
		return nil, errors.Join(err, fmt.Errorf("resolution: teardown: %w", tearErr))
	}
	if err != nil {
		return nil, fmt.Errorf("resolution: check for %q: %w", checker.one.ID(), err)
	}
	return out, nil
}

// machineCheckStatus is the check door on the statuses path frozen at a
// status's offer. It is resumed by [ResumeCheck], not by [Resume]: a check
// is not a [Machine].
const machineCheckStatus = "check.status_offer"

// frozenCheckStatus is a check on the statuses path stopped at an offer:
// the checker, the route it rolls, the die's and the modifier's sources and
// the modifier, the test where it stands, the turn's price of a yes, and
// the frozen courier. The route is stored rather than chosen again, so a
// sheet edited during the pause does not change what was asked.
type frozenCheckStatus struct {
	CheckerID      string                  `json:"checker_id"`
	Applied        encounter.CheckApproach `json:"applied"`
	Source         dnd5eEvents.RollSource  `json:"source"`
	ModifierSource dnd5eEvents.RollSource  `json:"modifier_source"`
	Modifier       int                     `json:"modifier"`
	Open           *openTest               `json:"open"`
	Cost           *Cost                   `json:"cost,omitempty"`
	Courier        *frozenCourier          `json:"courier"`
	Dimmed         *CheckDimmed            `json:"dimmed,omitempty"`
}

// door is f's check as the courier throws it, with roller and chooser.
//
// Errors: the check event's.
func (f *frozenCheckStatus) door(cast *Participants, roller dice.Roller, chooser StatusChooser) (*doorTest, error) {
	e, err := statusCheckEvent(&statusCheckInput{CheckerID: f.CheckerID, Approach: f.Applied, Cast: cast})
	if err != nil {
		return nil, err
	}
	return &doorTest{
		Kind: status.RollCheck, Roller: f.CheckerID, Event: e, Against: f.Applied.DC,
		Source: f.Source, Modifier: f.Modifier, ModifierSource: f.ModifierSource,
		Parts: map[string][]string{"checker": {f.CheckerID}}, Dice: roller, Chooser: chooser,
	}, nil
}

// statusCheck throws the check, and builds its output or, at an offer no
// chooser answers, pauses it ([CheckOutput.Posed], [PauseStatusOffer]).
func statusCheck(ctx context.Context, in *CheckInput, checker *checker) (*CheckOutput, error) {
	cast, id := checker.cast, checker.one.ID()
	applied, modifier, check, err := bestApproach(checker.sheet, in.Approaches)
	if err != nil {
		return nil, err
	}
	skill := check.Skill
	var dimmed *CheckDimmed
	read, isDimmed, err := noticeDimmed(cast.courier, id, in, skill)
	if err != nil {
		return nil, err
	}
	if isDimmed {
		dimmed = &read
		applied.DC += dimmed.PassiveShift
	}
	ref, name := checkApproachSource(applied, skill)
	f := &frozenCheckStatus{Dimmed: dimmed,
		CheckerID: id, Applied: applied, Modifier: modifier,
		Source: dnd5eEvents.RollSource{Ref: ref, Name: name, SourceID: id},
		// The legacy check names its modifier by the approach, as its die.
		ModifierSource: dnd5eEvents.RollSource{Ref: ref, Name: name},
	}
	door, err := f.door(cast, in.Roller, in.Chooser)
	if err != nil {
		return nil, err
	}
	door.Granted, door.Imposed = checkSources(in.Granted), checkSources(in.Imposed)
	if dimmed != nil && dimmed.Disadvantage {
		door.Imposed = append(door.Imposed, dimmed.Source)
	}
	door.Imposed = append(door.Imposed, checker.sheet.CheckImposed(check)...)
	f.Open = newOpenTest(door)
	c := cast.courier
	if err := c.carryTest(ctx, door, f.Open, nil); err != nil {
		return statusCheckPose(cast, f, err)
	}
	return statusCheckDone(cast, f)
}

// statusCheckDone is the output of f's settled check: the result, the route,
// and every sheet the statuses changed, written back.
//
// Errors: a status that cannot be written back; the dirty sheets'.
func statusCheckDone(cast *Participants, f *frozenCheckStatus) (*CheckOutput, error) {
	c, t := cast.courier, f.Open.Test
	if err := c.writeBack(cast); err != nil {
		return nil, err
	}
	result := &checks.AbilityCheckResult{
		Roll: t.Die.Face, Total: t.Die.Total, DC: t.Against, Success: t.passed(),
		IsNat1: t.Die.Face == 1, IsNat20: t.Die.Face == 20,
		AutoFailed: c.autoFailed(t), Calculation: t.Die.Calc,
	}
	out := &CheckOutput{Result: result, Applied: f.Applied, Dimmed: f.Dimmed, Calculation: t.Die.Calc, Acts: c.statusActs()}
	var err error
	out.DirtyCharacter, out.DirtyCharacters, err = checkDirty(cast, f.CheckerID)
	if err != nil {
		return nil, err
	}
	out.DirtyMonsters = dirtyMonsters(cast)
	if out.DirtyPlaces, err = dirtyPlaces(cast); err != nil {
		return nil, err
	}
	if out.PlacesEnded, err = cast.courier.placesEnded(); err != nil {
		return nil, err
	}
	out.ReachDropped = cast.courier.reachDrops()
	out.Given = cast.courier.untoldGivings()
	out.Refused = cast.courier.refusedSteps()
	out.Unaffected = cast.courier.unaffectedRecipients()
	return out, nil
}

// statusCheckPose freezes f when err is the courier stopping for an offer:
// the output carries the pause and every sheet the statuses changed before
// it, written back. Every other error is returned as it is.
//
// Errors: err; a state that cannot be written ([ErrBadFrozen]); a status
// that cannot be written back.
func statusCheckPose(cast *Participants, f *frozenCheckStatus, err error) (*CheckOutput, error) {
	var stop *courierPaused
	if !errors.As(err, &stop) {
		return nil, err
	}
	c := cast.courier
	fc, err := c.freeze(stop)
	if err != nil {
		return nil, err
	}
	f.Cost, f.Courier = stop.cost, fc
	raw, err := writeFrozen(machineCheckStatus, stop.kind, f)
	if err != nil {
		return nil, err
	}
	ask := askAt(stop.ask, f.Open.Test)
	if err := c.writeBack(cast); err != nil {
		return nil, err
	}
	out := &CheckOutput{
		Posed:   &Pause{Kind: stop.kind, Ask: ask, Cost: stop.cost, Frozen: raw},
		Applied: f.Applied, Acts: c.statusActs(),
	}
	out.DirtyCharacter, out.DirtyCharacters, err = checkDirty(cast, f.CheckerID)
	if err != nil {
		return nil, err
	}
	out.DirtyMonsters = dirtyMonsters(cast)
	if out.DirtyPlaces, err = dirtyPlaces(cast); err != nil {
		return nil, err
	}
	if out.PlacesEnded, err = cast.courier.placesEnded(); err != nil {
		return nil, err
	}
	out.ReachDropped = cast.courier.reachDrops()
	out.Given = cast.courier.untoldGivings()
	out.Refused = cast.courier.refusedSteps()
	out.Unaffected = cast.courier.unaffectedRecipients()
	return out, nil
}

// readStatusCheck reads a check the statuses path froze, before anything
// attaches.
//
// Errors: a state that cannot be read, or a price that is not the pause's
// ([ErrBadFrozen]).
func readStatusCheck(h frozenHeader, cost *Cost) (*frozenCheckStatus, error) {
	var f frozenCheckStatus
	if err := decodeState(h, &f); err != nil {
		return nil, err
	}
	if f.CheckerID == "" || f.Open == nil || f.Open.Test == nil || f.Courier == nil {
		return nil, fmt.Errorf("%w: invalid check continuation", ErrBadFrozen)
	}
	if err := f.Open.Test.checkFrozen(); err != nil {
		return nil, err
	}
	if err := f.Courier.checkChooser(); err != nil {
		return nil, err
	}
	if err := samePrice(f.Cost, cost); err != nil {
		return nil, err
	}
	return &f, nil
}

// resumeStatusCheck is [ResumeCheck] for a check the statuses path froze,
// the checker attached and the truth installed ([resumeCheckOn]): the
// turn's price of a yes that lands paid at the door ([payIfLands]), the frozen test carried on with
// the answer; it finishes or pauses again. It tears the surface down on
// every exit.
//
// Errors: a call that is not on the statuses path ([ErrBadFrozen]); the
// price's; [courier.resumeTest]'s.
func resumeStatusCheck(
	ctx context.Context, in *CheckResumeInput, f *frozenCheckStatus, cast *Participants, surf *surface,
) (*CheckOutput, error) {
	out, err := func() (*CheckOutput, error) {
		if err := payIfLands(ctx, f.Cost, f.Courier, in.Answer, cast); err != nil {
			return nil, err
		}
		door, err := f.door(cast, in.Roller, in.Chooser)
		if err != nil {
			return nil, err
		}
		if err := cast.courier.resumeTest(ctx, door, f.Open, f.Courier, in.Answer); err != nil {
			return statusCheckPose(cast, f, err)
		}
		return statusCheckDone(cast, f)
	}()
	if err == nil {
		witnessCheck(cast.courier, in.Pause.Frozen, out)
	}
	if tearErr := surf.teardown(ctx); tearErr != nil {
		return nil, errors.Join(err, fmt.Errorf("resolution: teardown: %w", tearErr))
	}
	if err != nil {
		return nil, fmt.Errorf("resolution: check for %q: %w", f.CheckerID, err)
	}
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

// noticeBySight is whether a notice ([CheckNotice]) relies on sight, the
// one place this module says so: the rulebook leaves it to the caller
// ([status.NoticeInput].BySight) and dims only a Wisdom (Perception) check
// made by sight. The host sets a notice only at its two sight notices, so a
// passive notice (a sneak's watcher's passive Perception, its watch zone
// sight) is by sight, and a rolled one is by sight when its approach is
// Perception; any other skill (Investigation is deduction from clues, not
// noticing) is not.
func noticeBySight(passive bool, skill skills.Skill) bool {
	return passive || skill == skills.Perception
}

// noticeDimmed asks the rulebook what the places do to in's notice
// ([CheckInput.Notice]), the checker rolling skill: false for no notice or
// nothing dimmed, else true with the first place of In that dims it for the
// observer at that distance, the status there that lightly obscures it,
// and the rulebook's answer (a roll at disadvantage, or the passive shift).
//
// Errors, before anything is rolled: a passive notice over other than one
// approach ([ErrBadCheck]); an observer that is neither the checker nor
// handed in, or a place in In not handed in ([ErrBadParticipant], naming
// it); what the places or the observer hold that cannot be read with no
// facts ([ErrBadCheck], naming it).
func noticeDimmed(c *courier, checkerID string, in *CheckInput, skill skills.Skill) (CheckDimmed, bool, error) {
	n := in.Notice
	if n == nil {
		return CheckDimmed{}, false, nil
	}
	if n.Passive && len(in.Approaches) != 1 {
		return CheckDimmed{}, false, fmt.Errorf("%w: a passive notice by %q is one approach's DC, and the check lists %d",
			ErrBadCheck, n.Observer, len(in.Approaches))
	}
	if n.Observer != checkerID && !slices.Contains(c.cast.order, n.Observer) {
		return CheckDimmed{}, false, fmt.Errorf("%w: the notice's observer %q is neither the checker nor handed in", ErrBadParticipant, n.Observer)
	}
	places := map[string]status.Held{}
	for _, p := range n.In {
		if !c.isPlace(p) {
			return CheckDimmed{}, false, fmt.Errorf("%w: what %q notices stands in %q, which is not handed in", ErrBadParticipant, n.Observer, p)
		}
		places[p] = c.heldBy(p)
	}
	veils, err := status.ReadVeils(map[string]status.Held{n.Observer: c.heldBy(n.Observer)}, places)
	if err != nil {
		return CheckDimmed{}, false, fmt.Errorf("%w: what %q notices through: %w", ErrBadCheck, n.Observer, err)
	}
	bySight := noticeBySight(n.Passive, skill)
	for _, p := range n.In {
		read := veils.Notice(&status.NoticeInput{Observer: n.Observer, Passive: n.Passive, In: []string{p}, Feet: n.Feet, BySight: bySight})
		if !read.Disadvantage && read.PassiveShift == 0 {
			continue
		}
		source, err := dimmingSource(p, places[p])
		if err != nil {
			return CheckDimmed{}, false, err
		}
		return CheckDimmed{Source: source, Disadvantage: read.Disadvantage, PassiveShift: read.PassiveShift}, true, nil
	}
	return CheckDimmed{}, false, nil
}

// dimmingSource is the status place holds that lightly obscures what is
// in it, as a roll's source: its ref and title, the place as its SourceID.
// Each held status is asked alone ([status.ReadVeils]), so the rulebook,
// not this module, says which one dims.
//
// Errors: a status that cannot be read with no facts ([ErrBadCheck]); a
// place the rulebook said dims holding no status that does ([ErrBadStep]).
func dimmingSource(place string, held status.Held) (dnd5eEvents.RollSource, error) {
	for _, st := range held {
		alone, err := status.ReadVeils(nil, map[string]status.Held{place: {st}})
		if err != nil {
			return dnd5eEvents.RollSource{}, fmt.Errorf("%w: %s's %s: %w", ErrBadCheck, place, st.Name, err)
		}
		if alone.Dimmed[place] {
			return dnd5eEvents.RollSource{Ref: status.RefOf(st.Name), Name: st.Title, SourceID: place, Origin: status.OriginOf(st)}, nil
		}
	}
	return dnd5eEvents.RollSource{}, fmt.Errorf("%w: %q dims what is in it, and no status it holds does", ErrBadStep, place)
}
