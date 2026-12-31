// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// concentration_status.go is concentration in the record on the statuses
// path: the checks a keeper made and the holds that broke, in the shape the
// legacy path gives them ([encounter.ConcentrationCheck],
// [encounter.ConcentrationBreak]), read off what the courier carried.
//
// The spell is the one `concentrating` names ([status.ConcentratingOn]). A
// check is a concentration save the keeper made, its spell read from the
// status still held (or, when it ended later in the call, from its ending).
// A break is a `concentrating` that ended: its reason in the legacy words
// ([concentrationBreakWord]), the failed save that ended it when it was
// damaged, and every other status that ended under its link as a removal.
// A concentration save is told on its check or its break, not on
// [Output.Saved] as well ([courier.recordSave]).

// The legacy words a concentration break's Reason is told in
// ([encounter.ConcentrationBreak.Reason]): the condition path's, kept as
// that field's vocabulary so a host reading it reads what it always read.
const (
	// breakDamage is a hold broken by a failed concentration save.
	breakDamage = "damage"
	// breakCasterDown is a hold broken by its keeper dropping to zero.
	breakCasterDown = "caster_down"
	// breakRecast is a hold replaced by a new concentration.
	breakRecast = "recast"
	// breakDuration is a hold whose spell ran out.
	breakDuration = "duration"
	// breakCombatEnd is a hold ended with the fight.
	breakCombatEnd = "combat_end"
	// breakMembersEmpty is a hold whose spell has nobody left to hold it.
	breakMembersEmpty = "members_empty"
)

// concentrationWords are the legacy words for why a hold ended, by the
// statuses' reason: what `concentrating` ends with, and, when it is ended
// through its link, what ended the link ([concentrationBreakWord]).
var concentrationWords = map[generic.Value]string{
	status.ReasonDamaged:       breakDamage,
	status.ReasonDroppedToZero: breakCasterDown,
	generic.Replaced:           breakRecast,
	status.ReasonRecast:        breakRecast,
	status.ReasonExpired:       breakDuration,
	status.ReasonFightEnded:    breakCombatEnd,
	// A rest's break is told "rested", the word the statuses it ends are
	// told: one word for one thing (the legacy maintenance said "rest").
	status.ReasonRested:       string(status.ReasonRested),
	status.ReasonMembersEmpty: breakMembersEmpty,
	status.ReasonDeparted:     DepartedReason,
}

// concentrationBreakWord is the legacy word for why the hold gone ended. A
// hold ended through its link with a reason that only passes it down
// ([passedDown]: the spell's lasting ran out and let it go, a kept record
// let it go) takes the word of what ended first under that link for a
// reason of its own; any other reason is its own. A hold another status ended outright
// (an End step naming it), with nothing under its link ending first, has
// no legacy word and is told as the statuses tell it, "ended".
//
// Errors: a reason with no legacy word ([ErrBadStep]).
func concentrationBreakWord(gone goneRecord, all []goneRecord) (string, error) {
	why := gone.Gone.Why
	if why == status.ReasonMembersEmpty {
		if own, ok := ownSpellGone(gone, all); ok {
			return endedReason(own), nil
		}
		if word, ok := keeperEnded(gone, all); ok {
			return word, nil
		}
	}
	if passedDown(why) {
		cause, ok := linkCause(gone, all)
		if !ok {
			return string(generic.Ended), nil
		}
		if word, ok := concentrationWords[cause.Gone.Why]; ok {
			return word, nil
		}
		return endedReason(cause), nil
	}
	word, ok := concentrationWords[why]
	if ok {
		return word, nil
	}
	if passed, ok := passedOn(gone, all); ok {
		return endedReason(passed), nil
	}
	return "", fmt.Errorf("%w: %q's concentration ended %q, which has no word in the record",
		ErrBadStep, gone.Holder, why)
}

// passedOn is the status under gone's link whose ending ended the hold and
// passed it its reason ([courier.endingWhy]): a keeper's record of a giving
// it keeps, ended (a giving of the status it ends on, its keeper's next
// turn), ends everything under its link with its own reason. The break is
// told as that status's ending is ("given_<status>", "next_turn").
func passedOn(gone goneRecord, all []goneRecord) (goneRecord, bool) {
	for _, other := range all {
		if other.Gone.Link == gone.Gone.Link && other.Gone.Status != gone.Gone.Status && other.Gone.Why == gone.Gone.Why {
			return other, true
		}
	}
	return goneRecord{}, false
}

// ownSpellGone is the status the hold gone kept up, when it is its keeper's
// own and ended under the hold's link in this call: a status that keeps
// itself up by concentrating (a world status with concentration among its
// maintenance). Its keeper's hold ends members_empty because that status
// ended, so the break is told with that status's own reason (the giving
// that ended it, "given_<status>"; its rounds, "expired"), not with the
// hold's. A hold whose spell is held by others, or names a spell rather
// than a status, has no such status.
func ownSpellGone(gone goneRecord, all []goneRecord) (goneRecord, bool) {
	if gone.Saved == nil {
		return goneRecord{}, false
	}
	ref, _, ok := status.ConcentratingOn(*gone.Saved)
	if !ok {
		return goneRecord{}, false
	}
	for _, other := range all {
		if other.Holder == gone.Holder && other.Gone.Link == gone.Gone.Link &&
			other.Gone.Status != gone.Gone.Status && status.RefOf(other.Gone.Status).String() == ref {
			return other, true
		}
	}
	return goneRecord{}, false
}

// keeperEnded is the word of what ended the hold gone through its keeper's
// own status under its link: the spell's lasting, ended in this call for a
// reason that ends a hold of itself (a rest, the fight's end, its turns run
// out). The rest may reach the lasting before the hold, and the link it
// empties ends the hold members_empty; the hold is still ended by the rest,
// whatever else held its link. A target's status ending (a save made, a
// departure) is not its keeper's, and the hold keeps members_empty.
func keeperEnded(gone goneRecord, all []goneRecord) (string, bool) {
	for _, other := range all {
		if other.Holder != gone.Holder || other.Gone.Link != gone.Gone.Link || other.Gone.Status == gone.Gone.Status {
			continue
		}
		if word, ok := concentrationWords[other.Gone.Why]; ok && other.Gone.Why != status.ReasonMembersEmpty {
			return word, true
		}
	}
	return "", false
}

// passedDown reports whether why says only that a keeper let a status go
// (an End naming no reason, concentrating's concentration_broken, a kept
// record's let_go), not what ended the keeper.
func passedDown(why generic.Value) bool {
	return why == generic.Ended || why == status.ReasonConcentrationBroken || why == status.ReasonLetGo
}

// linkCause is the first status that ended under gone's link for a reason
// of its own ([passedDown] is none): what ended the link.
func linkCause(gone goneRecord, all []goneRecord) (goneRecord, bool) {
	for _, other := range all {
		if other.Gone.Link == gone.Gone.Link && !passedDown(other.Gone.Why) && other.Gone.Status != gone.Gone.Status {
			return other, true
		}
	}
	return goneRecord{}, false
}

// keptSpell is the spell saved keeps up, as the record names it.
//
// Errors: a status that names no spell, or one the record cannot name
// ([ErrBadStep], [nativeMaintenanceHold]'s).
func keptSpell(holder string, saved *status.Data) (encounter.SpellIdentity, error) {
	if saved == nil {
		return encounter.SpellIdentity{}, fmt.Errorf("%w: %q's concentration ended unsaved, naming no spell", ErrBadStep, holder)
	}
	ref, name, ok := status.ConcentratingOn(*saved)
	if !ok {
		return encounter.SpellIdentity{}, fmt.Errorf("%w: %q's concentration names no spell", ErrBadStep, holder)
	}
	parsed, err := core.ParseString(ref)
	if err != nil {
		return encounter.SpellIdentity{}, fmt.Errorf("%w: %q's concentration names %q: %v", ErrBadStep, holder, ref, err)
	}
	return nativeMaintenanceHold(*parsed, name)
}

// isConcentrationSave reports whether thrown is a save `concentrating`
// asked of its keeper.
func isConcentrationSave(thrown savedThrow) bool {
	return thrown.By.Status == status.ConcentratingID
}

// toldSave is thrown as the record takes a save.
func toldSave(thrown savedThrow) *encounter.CastSave {
	t := thrown.Test
	return &encounter.CastSave{
		Saver: encounter.MemberID(thrown.Saver), Ability: string(thrown.Ability), Roll: t.Die.Face, Total: t.Die.Total,
		DC: t.Against, Calculation: encounterRollCalculation(t.Die.Calc), Succeeded: t.passed(),
	}
}

// concentrationRecord is the checks and breaks of concentration the
// courier carried in this call, in the order they happened, less those a
// status's damage caused, which are told with its act
// ([StatusAct.ConcentrationChecks]). A nil courier carried none.
//
// Errors: [courier.concentrationFor]'s.
func (c *courier) concentrationRecord() ([]encounter.ConcentrationCheck, []encounter.ConcentrationBreak, error) {
	if c == nil {
		return nil, nil, nil
	}
	return c.concentrationFor(0)
}

// concentrationFor is the checks and breaks of concentration the courier
// carried in this call that act caused (one past its index in the call's
// acts), or that no act caused when act is 0, in the order they happened.
//
// Errors: a hold that names no spell, or ended for a reason with no word
// ([keptSpell], [concentrationBreakWord]); a removal the record
// cannot name.
func (c *courier) concentrationFor(act int) ([]encounter.ConcentrationCheck, []encounter.ConcentrationBreak, error) {
	return c.concentrationIn(act, recordMark{}, c.mark())
}

// recordMark is how far the courier's record of saves and endings had
// run at one moment of the call: what came after it is what happened
// since ([courier.concentrationIn]).
type recordMark struct{ saves, gone int }

// mark is where the courier's record stands now; a nil courier's is the
// start.
func (c *courier) mark() recordMark {
	if c == nil {
		return recordMark{}
	}
	return recordMark{saves: len(c.saves), gone: len(c.gone)}
}

// concentrationIn is [courier.concentrationFor] over what happened between
// from and to: the checks thrown and the holds ended in that stretch of the
// call, so a multiattack tells each swing's behind its own blow. A nil
// courier carried none.
//
// Errors: [courier.concentrationFor]'s.
func (c *courier) concentrationIn(act int, from, to recordMark) ([]encounter.ConcentrationCheck, []encounter.ConcentrationBreak, error) {
	if c == nil {
		return nil, nil, nil
	}
	var checks []encounter.ConcentrationCheck
	for _, thrown := range c.saves[from.saves:to.saves] {
		if thrown.act != act || !isConcentrationSave(thrown) || !thrown.Test.passed() {
			continue
		}
		spell, err := c.spellKeptBy(thrown.By)
		if err != nil {
			return nil, nil, err
		}
		checks = append(checks, encounter.ConcentrationCheck{Spell: spell, Save: *toldSave(thrown)})
	}

	var breaks []encounter.ConcentrationBreak
	used := make([]bool, len(c.saves))
	for _, gone := range c.gone[from.gone:to.gone] {
		if gone.act != act || gone.Gone.Status != status.ConcentratingID {
			continue
		}
		spell, err := keptSpell(gone.Holder, gone.Saved)
		if err != nil {
			return nil, nil, err
		}
		word, err := concentrationBreakWord(gone, c.gone)
		if err != nil {
			return nil, nil, err
		}
		broke := encounter.ConcentrationBreak{Caster: encounter.MemberID(gone.Holder), Spell: spell, Reason: word}
		if gone.Gone.Why == status.ReasonDamaged {
			for i := len(c.saves) - 1; i >= 0; i-- {
				thrown := c.saves[i]
				if used[i] || !isConcentrationSave(thrown) || thrown.Test.passed() ||
					thrown.By.Holder != gone.Holder || thrown.By.Link != gone.Gone.Link {
					continue
				}
				used[i] = true
				broke.Save = toldSave(thrown)
				break
			}
		}
		if broke.Removed, err = c.removedUnder(gone); err != nil {
			return nil, nil, err
		}
		breaks = append(breaks, broke)
	}
	return checks, breaks, nil
}

// spellKeptBy is the spell the concentrating status by keeps up: as it is
// still held, or as it was when it ended later in this call.
//
// Errors: [keptSpell]'s.
func (c *courier) spellKeptBy(by heldSource) (encounter.SpellIdentity, error) {
	for _, st := range c.held[by.Holder] {
		if st.Name != status.ConcentratingID || st.Link != by.Link {
			continue
		}
		d, err := status.ToData(st)
		if err != nil {
			return encounter.SpellIdentity{}, fmt.Errorf("%w: %q's concentration: %v", ErrBadStep, by.Holder, err)
		}
		return keptSpell(by.Holder, &d)
	}
	for _, gone := range c.gone {
		if gone.Holder == by.Holder && gone.Gone.Status == status.ConcentratingID && gone.Gone.Link == by.Link {
			return keptSpell(by.Holder, gone.Saved)
		}
	}
	return encounter.SpellIdentity{}, fmt.Errorf("%w: %q made a concentration check while holding nothing this call can name",
		ErrBadStep, by.Holder)
}

// removedUnder is every status that ended under gone's link, other than
// the keeper's own (concentrating and spell_lasting), a place's (told as
// [PlaceEnded], never as a member's removal) and what no one is told
// ([goneRecord.untold]: a keeper's or a group's bookkeeping record
// among them), as the record's removals ([courier.removal]). Each keeps
// the reason it ended by, as the status's own ending names it
// ([status.End.Reason]: expired, next_turn, fight_ended, rested, let_go),
// never the break's word: the break says why the hold ended, each row why
// that status did. Each is told here and left out of the call's Ended
// ([courier.underBreak]): one removal, told once.
//
// Errors: [courier.removal]'s, an ending no one can word.
func (c *courier) removedUnder(gone goneRecord) ([]encounter.ActivationResult, error) {
	removed := make([]encounter.ActivationResult, 0)
	for _, other := range c.gone {
		if other.Gone.Link != gone.Gone.Link || other.untold() || other.place ||
			other.Gone.Status == status.ConcentratingID || other.Gone.Status == status.SpellLastingID {
			continue
		}
		row, err := c.removal(other)
		if err != nil {
			return nil, err
		}
		removed = append(removed, row)
	}
	return removed, nil
}

// withStatusConcentration is moved with the statuses path's checks and
// breaks on its last reaction: the courier does not say which reaction a
// concentration save answered, so they ride the last one, where "by the end
// of this movement" is true.
func (moved MovementOutcome) withStatusConcentration(
	checks []encounter.ConcentrationCheck, breaks []encounter.ConcentrationBreak,
) MovementOutcome {
	if len(moved.Reactions) == 0 || (len(checks) == 0 && len(breaks) == 0) {
		return moved
	}
	reactions := append(moved.Reactions[:0:0], moved.Reactions...)
	last := len(reactions) - 1
	reactions[last].ConcentrationChecks = append(reactions[last].ConcentrationChecks, checks...)
	reactions[last].ConcentrationBreaks = append(reactions[last].ConcentrationBreaks, breaks...)
	moved.Reactions = reactions
	return moved
}
