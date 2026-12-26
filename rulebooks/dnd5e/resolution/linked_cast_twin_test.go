// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// linked_cast_twin_test.go is the statuses twin of linked_cast_test.go: a
// cast's link holds across a pause, a frozen pause keeps it, a concentration
// save hears the caster's own blessing before the break takes it off, and a
// rest ends every holder's share. On the statuses path a cast's "linked
// application" is the link its statuses are given under.

// twinBaneLink is the link the twins' Bane is cast under.
const twinBaneLink = "cast-pause-1"

// twinHeldUnder is every member of party holding a status under link.
func twinHeldUnder(party []Participant, link string) []string {
	var who []string
	for _, p := range party {
		if p.Character == nil {
			continue
		}
		for _, d := range p.Character.Statuses {
			if d.Link == link {
				who = append(who, p.Character.ID)
				break
			}
		}
	}
	return who
}

// twinNext is party with each sheet out wrote back in its place.
func twinNext(out *Output, party []Participant) []Participant {
	next := append([]Participant(nil), party...)
	for i, p := range next {
		for _, sheet := range out.DirtyCharacters {
			if sheet.ID == p.ID() {
				next[i] = Participant{Character: sheet}
			}
		}
	}
	return next
}

// TestTwinCastSealReloadAndExactRemoval twins
// TestCastSealReloadAndExactRemoval: Bane at the ally and then the hero, who
// holds Resistance, pauses at the hero's save; the ally's Bane is written
// back while the hero answers, under the cast's link; a frozen pause that
// lost its link is refused; the answered cast lands on both; and a broken
// concentration takes every status of that link off everyone.
func (s *CastStatusTestSuite) TestTwinCastSealReloadAndExactRemoval() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 1, other: 1}
	party := s.party(nil)
	party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
	machine, err := NewAction(&ActionInput{ApplicationID: twinBaneLink, Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{allyID, heroID}, Roller: roller})
	s.Require().NoError(err)

	paused, err := s.scenes.resolveWith(machine, roller, party...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	s.Equal(heroID, paused.Posed.Ask.Audience)
	s.Equal(twinBaneLink, links(statusesOf(paused, allyID))["baned"],
		"the earlier Bane is durable, under the cast's link, while another target answers")
	saved := twinNext(paused, party)

	s.Run("a frozen link cannot disappear", func() {
		header, err := readFrozen(paused.Posed.Frozen)
		s.Require().NoError(err)
		var state frozenCastStatus
		s.Require().NoError(decodeState(header, &state))
		state.Link = ""
		changed := *paused.Posed
		changed.Frozen, err = writeFrozen(header.Machine, header.Kind, state)
		s.Require().NoError(err)
		_, err = Resume(&ResumeInput{Pause: changed, Answer: Decline(), Roller: roller})
		s.Require().ErrorIs(err, ErrBadFrozen)
	})

	resumed, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Decline(), Roller: roller})
	s.Require().NoError(err)
	finished, err := s.scenes.resolveWith(resumed, roller, saved...)
	s.Require().NoError(err)
	s.Nil(finished.Posed)
	saved = twinNext(finished, saved)
	s.ElementsMatch([]string{heroID, allyID, courierClericID}, twinHeldUnder(saved, twinBaneLink),
		"both targets and the keeper hold the cast's link")

	saved[2].Character.Statuses = append(saved[2].Character.Statuses, status.Data{ID: "breaker"})
	broken, err := s.scenes.resolve(&courierProbe{at: doused(courierClericID)}, saved...)
	s.Require().NoError(err)
	s.Empty(twinHeldUnder(twinNext(broken, saved), twinBaneLink), "nobody holds anything of the cast's link")
}

// TestTwinSelfBlessConcentrationUsesDieBeforeCleanup twins
// TestSelfBlessConcentrationUsesDieBeforeCleanup: the cleric blesses herself
// and the hero; the hero's blow brings one concentration save, which hears
// the cleric's own Bless die before the break takes both blessings off, and
// the damage is applied once.
func (s *CastStatusTestSuite) TestTwinSelfBlessConcentrationUsesDieBeforeCleanup() {
	cast, err := s.castIn(spells.Bless, "self-bless", []string{courierClericID, heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(cast)
	before := party[2].Character.HitPoints

	// The blessed hero swings: d20 18, Bless's d4 1, the dagger's d4 3; the
	// cleric saves: d20 1, her own Bless d4 4.
	struck := s.strikeTheCleric(party, 18, 1, 3, 1, 4)

	s.Empty(struck.ConcentrationChecks)
	s.Require().Len(struck.ConcentrationBreaks, 1, "two recipients still bring one concentration save")
	broke := struck.ConcentrationBreaks[0]
	s.Require().NotNil(broke.Save)
	s.Equal(1, broke.Save.Roll)
	s.Require().NotNil(broke.Save.Calculation)
	var blessDice []int
	for _, c := range broke.Save.Calculation.Components {
		if c.Source.Ref == ref("blessed") && c.Dice != nil {
			blessDice = append(blessDice, c.Dice.FinalRolls...)
		}
	}
	s.Equal([]int{4}, blessDice, "the cleric's own Bless die joins the save, evaluated before cleanup")
	s.Len(broke.Removed, 2, "both blessings come off with the break")
	outcome, ok := struck.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().Positive(outcome.Damage)
	s.Equal(before-outcome.Damage, dirty(struck, courierClericID).HitPoints, "the strike applies damage once")
	s.NotContains(links(statusesOf(struck, heroID)), "blessed")
}

// TestTwinLongRestPersistsEveryAffectedHolder twins
// TestLongRestPersistsEveryAffectedHolder: the cleric's Bane holds the hero
// and the ally; her long rest alone is refused naming both (her hold's
// reach, marked as the cast landed), and with both handed in it
// ends the cast and hands both back to be saved, emptied, while the sheet
// handed in is unchanged.
func (s *CastStatusTestSuite) TestTwinLongRestPersistsEveryAffectedHolder() {
	roller := facedRoller{d20: 1, other: 1}
	cast, err := s.castIn(spells.Bane, "rest-application", []string{heroID, allyID}, "", roller, s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(cast)
	cleric := party[2].Character
	s.Require().ElementsMatch([]string{heroID, allyID, courierClericID}, twinHeldUnder(party, "rest-application"))

	out, err := LongRest(s.ctx, &LongRestInput{Character: cleric, Others: party[:2], Game: s.scenes.game})
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	saved := map[string][]status.Data{}
	for _, sheet := range out.DirtyCharacters {
		saved[sheet.ID] = sheet.Statuses
	}
	s.Contains(saved, heroID)
	s.Contains(saved, allyID)
	s.NotContains(links(saved[heroID]), "baned")
	s.NotContains(links(saved[allyID]), "baned")
	s.Equal("rest-application", links(cleric.Statuses)[status.ConcentratingID], "input custody is unchanged")

	refused, err := LongRest(s.ctx, &LongRestInput{Character: cleric, Game: s.scenes.game})
	s.Require().ErrorIs(err, ErrHolderNotHandedIn, "the cast remembers whom it reached")
	var missing *HolderNotHandedInError
	s.Require().ErrorAs(err, &missing)
	s.ElementsMatch([]string{heroID, allyID}, missing.Missing)
	s.Equal([]string{courierClericID}, missing.Givers)
	s.Equal("rest-application", missing.Link)
	s.Nil(refused)
}

// TestTwinUnfinalizedActualDeliveryCannotLeaveASuccessfulInteraction twins
// TestUnfinalizedActualDeliveryCannotLeaveASuccessfulInteraction (in
// LinkedApplicationSuite): a source that applies a prepared application and
// never finalizes it must not hand back a saveable output. The statuses path
// has no prepared application and no finalization to omit: the courier gives
// a status in one step under its link, so no machine can reach Done with a
// delivery half made. There is nothing here to break.
func (s *CastStatusTestSuite) TestTwinUnfinalizedActualDeliveryCannotLeaveASuccessfulInteraction() {
	s.T().Skip("FINDING (no counterpart): the claim is about the legacy two-phase delivery " +
		"(conditions.PrepareApplication, then finalization); a statuses-path giving is one courier step, " +
		"so no source can leave a delivery unfinalized. The claim dies with the legacy path")
}

// TestAFrozenCastsChangedLinkIsRefused: a link swapped for another, not
// emptied, disagrees with what the cast already landed under its own.
func (s *CastStatusTestSuite) TestAFrozenCastsChangedLinkIsRefused() {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 1, other: 1}
	party := s.party(nil)
	party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
	machine, err := NewAction(&ActionInput{ApplicationID: twinBaneLink, Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{allyID, heroID}, Roller: roller})
	s.Require().NoError(err)
	paused, err := s.scenes.resolveWith(machine, roller, party...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	header, err := readFrozen(paused.Posed.Frozen)
	s.Require().NoError(err)
	var state frozenCastStatus
	s.Require().NoError(decodeState(header, &state))
	state.Link = "another-bane"
	changed := *paused.Posed
	changed.Frozen, err = writeFrozen(header.Machine, header.Kind, state)
	s.Require().NoError(err)
	_, err = Resume(&ResumeInput{Pause: changed, Answer: Decline(), Roller: roller})
	s.ErrorIs(err, ErrBadFrozen)
}
