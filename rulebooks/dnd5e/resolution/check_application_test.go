// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// CheckApplicationTestSuite proves a check loads and saves everyone its
// outcome touches. Every cast here is a REAL Guidance cast through this
// module's own door ([NewAction] and [Resolve]), so the caster's sheet holds
// the coordinator and the target's holds the condition exactly as the engine
// writes them; nothing is written onto a sheet by hand but Inspired, which
// has no cast in this build's fixtures.
type CheckApplicationTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestCheckApplicationSuite(t *testing.T) {
	suite.Run(t, new(CheckApplicationTestSuite))
}

func (s *CheckApplicationTestSuite) SetupTest() { s.ctx = context.Background() }

func (s *CheckApplicationTestSuite) fixtures() *ContestDamageTestSuite {
	f := &ContestDamageTestSuite{}
	f.SetT(s.T())
	f.ctx = s.ctx

	return f
}

// adjacentWorld is the fixtures' world with the wolf taken out of the way, so
// the bard stands within a touch of the hero.
func (s *CheckApplicationTestSuite) adjacentWorld() encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room-1", 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: bardID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)

	return enc.ToData()
}

// cast has the bard cast Guidance on the target and returns both sheets as the
// cast left them.
func (s *CheckApplicationTestSuite) cast(target string) (bard, hero *character.Data) {
	f := s.fixtures()
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Guidance})
	machine, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()), Definition: *d, AttackerID: bardID,
		TargetIDs: []string{target}, StaleTargetPolicy: StaleTargetRefuse,
		Roller: facedRoller{d20: 10, other: 2},
	})
	s.Require().NoError(err)

	out, err := Resolve(s.ctx, &Input{
		World:        s.adjacentWorld(),
		Participants: []Participant{{Character: baneCaster(1)}, {Character: f.saver(14)}},
		Machine:      machine,
		Cost:         &Cost{PayerID: bardID, Profile: d.Cost, SpellTurn: "scene/round-1/bard"},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	})
	s.Require().NoError(err)

	return f.sheet(out, bardID), f.sheet(out, heroID)
}

// castOnSelf has the bard keep Guidance on herself; the hero is untouched.
func (s *CheckApplicationTestSuite) castOnSelf() *character.Data {
	f := s.fixtures()
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Guidance})
	machine, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()), Definition: *d, AttackerID: bardID,
		TargetIDs: []string{bardID}, StaleTargetPolicy: StaleTargetRefuse,
		Roller: facedRoller{d20: 10, other: 2},
	})
	s.Require().NoError(err)

	out, err := Resolve(s.ctx, &Input{
		World:        s.adjacentWorld(),
		Participants: []Participant{{Character: baneCaster(1)}, {Character: f.saver(14)}},
		Machine:      machine,
		Cost:         &Cost{PayerID: bardID, Profile: d.Cost, SpellTurn: "scene/round-1/bard"},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	})
	s.Require().NoError(err)

	return f.sheet(out, bardID)
}

// failingCheck is the hero's Perception check against DC 10: a 3 and WIS +1,
// which a Guidance die (at most 4) cannot lift to a pass.
func (s *CheckApplicationTestSuite) failingCheck(hero *character.Data, others ...*character.Data) (*CheckOutput, error) {
	return MakeCheck(s.ctx, &CheckInput{
		Character: hero, Others: participantsOf(others),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Roller:     &scriptedRoller{single: 3},
	})
}

func participantsOf(sheets []*character.Data) []Participant {
	var out []Participant
	for _, sheet := range sheets {
		out = append(out, Participant{Character: sheet})
	}

	return out
}

func (s *CheckApplicationTestSuite) answer(
	pause Pause, answer Answer, hero *character.Data, others ...*character.Data,
) *CheckOutput {
	out, err := ResumeCheck(s.ctx, &CheckResumeInput{
		Pause: pause, Answer: answer, Character: hero, Others: participantsOf(others),
		Roller: &scriptedRoller{single: 2},
	})
	s.Require().NoError(err)

	return out
}

func (s *CheckApplicationTestSuite) saved(out *CheckOutput, id string) *character.Data {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == id {
			return sheet
		}
	}

	return nil
}

// after is the sheet the host holds once the check is done: the one the check
// handed back to be saved, or, when it handed back none, the one the host
// already had.
func (s *CheckApplicationTestSuite) after(out *CheckOutput, before *character.Data) *character.Data {
	if saved := s.saved(out, before.ID); saved != nil {
		return saved
	}
	if out.DirtyCharacter != nil && out.DirtyCharacter.ID == before.ID {
		return out.DirtyCharacter
	}

	return before
}

// bindsTogether loads the sheets fresh and attaches them together, as the next
// command that touches either would.
func (s *CheckApplicationTestSuite) bindsTogether(sheets ...*character.Data) *Participants {
	surf := newSurface(events.NewEventBus())
	cast, err := attachAll(s.ctx, surf, &attachAllInput{
		Participants: participantsOf(sheets), Roller: refusingRoller{},
	})
	s.Require().NoError(err)
	s.Require().NoError(surf.teardown(s.ctx))

	return cast
}

func (s *CheckApplicationTestSuite) holds(sheet *character.Data, ref string) bool {
	for _, held := range storedRefs(s.T(), sheet.Conditions) {
		if held == ref {
			return true
		}
	}

	return false
}

// TestSpendingACastsDieLeavesBothSheetsBindable is the fault from the walk: the
// fighter spends the die a cleric's cast keeps up, and afterwards both sheets
// attach together without "requires missing member".
func (s *CheckApplicationTestSuite) TestSpendingACastsDieLeavesBothSheetsBindable() {
	caster, hero := s.cast(heroID)
	posed, err := s.failingCheck(hero, caster)
	s.Require().NoError(err)
	s.Require().NotNil(posed.Posed)

	out := s.answer(*posed.Posed, Take(""), hero, caster)

	s.Require().NotNil(out.Result)
	s.bindsTogether(s.after(out, hero), s.after(out, caster))
}

// TestSpendingTheDieEndsTheCastAndSavesTheCaster: the caster's sheet comes back
// with no coordinator and no hold, and the hero's with no Guidance.
func (s *CheckApplicationTestSuite) TestSpendingTheDieEndsTheCastAndSavesTheCaster() {
	caster, hero := s.cast(heroID)
	s.Require().True(s.holds(caster, refs.Conditions.LinkedEffects().String()), "the cast left its coordinator")
	posed, err := s.failingCheck(hero, caster)
	s.Require().NoError(err)

	out := s.answer(*posed.Posed, Take(""), hero, caster)

	savedCaster := s.saved(out, bardID)
	s.Require().NotNil(savedCaster, "the caster's sheet changed, so it comes back to be saved")
	s.False(s.holds(savedCaster, refs.Conditions.LinkedEffects().String()), "no coordinator for the ended cast")
	cast := s.bindsTogether(savedCaster, s.saved(out, heroID))
	held, err := concentrationHeldBy(cast, bardID)
	s.Require().NoError(err)
	s.False(held.Held, "the caster is no longer concentrating")
	s.False(s.holds(s.saved(out, heroID), refs.Conditions.Guided().String()), "the fighter's die is spent")
	s.Equal(out.DirtyCharacter, s.saved(out, heroID), "DirtyCharacter is still the checker's own sheet")
}

// TestKeepingTheDieChangesNeitherSheet: nothing is spent, so nothing is saved.
func (s *CheckApplicationTestSuite) TestKeepingTheDieChangesNeitherSheet() {
	caster, hero := s.cast(heroID)
	posed, err := s.failingCheck(hero, caster)
	s.Require().NoError(err)

	out := s.answer(*posed.Posed, Decline(), hero, caster)

	s.Require().NotNil(out.Result)
	s.Nil(s.saved(out, bardID), "the caster's cast is untouched")
	s.Empty(out.DirtyCharacters)
}

// TestACheckThatPosesNothingTouchesNobodyElse: the caster keeps Guidance on
// herself, the hero holds nothing, and the hero's check finishes at once.
func (s *CheckApplicationTestSuite) TestACheckThatPosesNothingTouchesNobodyElse() {
	caster := s.castOnSelf()
	hero := s.fixtures().saver(14)

	out, err := s.failingCheck(hero, caster)
	s.Require().NoError(err)

	s.Nil(out.Posed)
	s.Require().NotNil(out.Result)
	s.Nil(s.saved(out, bardID))
	s.Empty(out.DirtyCharacters)
}

// TestTwoQuestionsInTurnLeaveBothSheetsRight: a test-only die is asked first
// and Guidance from the cast second, with the caster handed in at both
// resumes. (A real Inspired is not offered on a check in the pinned
// rulebooks/dnd5e; see the gap on rpg-project#1422.)
func (s *CheckApplicationTestSuite) TestTwoQuestionsInTurnLeaveBothSheetsRight() {
	caster, hero := s.cast(heroID)
	first := offerDouble{ref: refs.Conditions.Inspired(), chainID: "double_a", checker: heroID}
	var taken []dnd5eEvents.OfferTakenEvent
	surf := newSurface(events.NewEventBus())
	s.Require().NoError(subscribeDoubles(s.ctx, surf, &taken, first))
	posed, err := makeCheckOn(s.ctx, &CheckInput{
		Character: hero, Others: participantsOf([]*character.Data{caster}),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Roller:     &scriptedRoller{single: 3},
	}, surf)
	s.Require().NoError(err)
	s.Equal(first.ref.String(), posed.Posed.Ask.Offer.Ref.String())

	surf = newSurface(events.NewEventBus())
	s.Require().NoError(subscribeDoubles(s.ctx, surf, &taken, first))
	one, err := resumeCheckOn(s.ctx, &CheckResumeInput{
		Pause: *posed.Posed, Answer: Take(""), Character: hero,
		Others: participantsOf([]*character.Data{caster}), Roller: &scriptedRoller{single: 2},
	}, surf)
	s.Require().NoError(err)
	s.Require().NotNil(one.Posed, "3+1+2=6 still misses DC 10, so Guidance is asked")
	s.Equal(refs.Conditions.Guided().String(), one.Posed.Ask.Offer.Ref.String())
	s.Require().Len(taken, 1)

	surf = newSurface(events.NewEventBus())
	s.Require().NoError(subscribeDoubles(s.ctx, surf, &taken, first))
	savedHero, savedCaster := s.after(one, hero), s.after(one, caster)
	two, err := resumeCheckOn(s.ctx, &CheckResumeInput{
		Pause: *one.Posed, Answer: Take(""), Character: savedHero,
		Others: participantsOf([]*character.Data{savedCaster}), Roller: &scriptedRoller{single: 2},
	}, surf)
	s.Require().NoError(err)

	s.Require().NotNil(two.Result)
	endHero, endCaster := s.after(two, savedHero), s.after(two, savedCaster)
	s.bindsTogether(endHero, endCaster)
	s.False(s.holds(endCaster, refs.Conditions.LinkedEffects().String()), "the cast ended with its last die")
	s.False(s.holds(endHero, refs.Conditions.Guided().String()))
}
