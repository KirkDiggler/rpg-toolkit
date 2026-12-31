// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func healingCleric() *character.Data {
	sheet := castingCleric()
	sheet.KnownSpells = []string{refs.Spells.CureWounds().String()}
	sheet.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.SpellSlotLevel1: {Current: 2, Maximum: 2},
	}
	return sheet
}

// lifeCleric makes sheet a Life Domain cleric the way creation does: the
// subclass, and what the domain's rows give at the sheet's level read from
// the creation path itself ([character.StatusesAtLevel]: Disciple of Life,
// a mark a cast reads by its id), so the fixture cannot drift from the rows.
func lifeCleric(t require.TestingT, sheet *character.Data) *character.Data {
	sheet.SubclassID = classes.LifeDomain
	born, err := character.StatusesAtLevel(&character.StatusesAtLevelInput{
		Class: sheet.ClassID, Level: sheet.Level, Subclass: classes.LifeDomain, Scores: sheet.AbilityScores,
	})
	require.NoError(t, err)
	for _, held := range born.Statuses {
		if _, ok := status.Find(sheet.Statuses, held.ID); !ok {
			sheet.Statuses = append(sheet.Statuses, held)
		}
	}
	return sheet
}

// healingResult is a healing activation-result beat's `result`, the fields
// these tests read.
type healingResult struct {
	Kind        string                   `json:"kind"`
	Target      string                   `json:"target"`
	Ref         string                   `json:"ref"`
	Amount      int                      `json:"amount"`
	Requested   int                      `json:"requested"`
	Before      int                      `json:"before"`
	After       int                      `json:"after"`
	Calculation *session.RollCalculation `json:"calculation"`
}

// healOf decodes a healing activation-result beat, failing unless it is one.
func (s *CastSuite) healOf(beat witnessed) healingResult {
	s.T().Helper()
	var body struct {
		Result healingResult `json:"result"`
	}
	beat.decode(s.T(), &body)
	s.Require().Equal(string(encounter.ResultHealingApplied), body.Result.Kind, "a healing result: %s", beat.Payload)
	return body.Result
}

func (s *CastSuite) TestCureWoundsLifeBonusClampingAndStoryReload() {
	sheet := lifeCleric(s.T(), healingCleric())
	patient := armedFighter("patient")
	patient.MaxHitPoints = 20
	s.sceneWithAllies(sheet, []*character.Data{patient}, 4, 5)
	// Wounded after the launch: its first-admission rest would heal her.
	s.characters.byID["patient"].HitPoints = 16
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "cleric", DeclarationID: s.castRow(spells.CureWounds).ID, Targets: []string{"patient"},
	})
	s.Require().NoError(err)
	beats := s.beats(encounter.BeatCast, encounter.BeatActivationResult)
	s.Require().Len(beats, 2)
	heal := s.healOf(beats[1])
	s.Equal(11, heal.Requested)
	s.Equal(4, heal.Amount)
	s.Equal(16, heal.Before)
	s.Equal(20, heal.After)
	s.Equal(refs.Spells.CureWounds().String(), heal.Ref)
	s.Require().NotNil(heal.Calculation)
	s.Require().Len(heal.Calculation.Components, 3)
	s.Equal([]int{5}, heal.Calculation.Components[0].Dice.FinalRolls)
	s.Equal(refs.Abilities.Wisdom().String(), heal.Calculation.Components[1].Source.Ref)
	s.Equal(3, *heal.Calculation.Components[1].Modifier)
	s.Equal(refs.Features.DiscipleOfLife().String(), heal.Calculation.Components[2].Source.Ref)
	s.Equal(3, *heal.Calculation.Components[2].Modifier)
	s.Equal(4, s.dice.next, "three initiative rolls and one healing die")
	for id, data := range s.sessions.byID {
		s.sessions.byID[id], err = copyOf(data)
		s.Require().NoError(err)
	}
	for id, data := range s.encounters.byID {
		s.encounters.byID[id], err = copyOf(data)
		s.Require().NoError(err)
	}
	for id, data := range s.characters.byID {
		s.characters.byID[id], err = copyOf(data)
		s.Require().NoError(err)
	}
	s.mgr, err = newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: brokenDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.Equal(beats, s.beats(encounter.BeatCast, encounter.BeatActivationResult), "the reloaded story replays the same beats")
	s.Equal(20, s.characters.byID["patient"].HitPoints)
	s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
}

func (s *CastSuite) TestCureWoundsRestoresDyingAndStabilizedCharacters() {
	for _, stabilized := range []bool{false, true} {
		s.Run(fmt.Sprint(stabilized), func() {
			s.sceneWithAllies(healingCleric(), []*character.Data{armedFighter("patient")}, 4, 5)
			// Down after the launch: its first-admission rest would stand her up.
			patient := s.characters.byID["patient"]
			patient.HitPoints = 0
			patient.DeathSaveState = &saves.DeathSaveState{Successes: 1, Failures: 1, Stabilized: stabilized}
			s.dice.rolls, s.dice.next = []int{5}, 0 // down characters do not roll initiative
			_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: s.castRow(spells.CureWounds).ID, Targets: []string{"patient"}})
			s.Require().NoError(err)
			s.Equal(8, s.characters.byID["patient"].HitPoints)
			s.Empty(s.characters.byID["patient"].DeathSaveState)
		})
	}
}

func (s *CastSuite) TestCureWoundsUndeadIsPaidNoEffect() {
	s.scene(healingCleric(), 1)
	before := s.storedSkeleton()
	_, err := s.cast(spells.CureWounds)
	s.Require().NoError(err)
	s.Equal(before, s.storedSkeleton())
	s.Equal(2, s.dice.next, "no healing dice on an unaffected recipient")
	s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
	beats := s.beats(encounter.BeatActivationResult)
	s.Require().Len(beats, 1)
	heal := s.healOf(beats[0])
	s.Zero(heal.Requested)
	s.Zero(heal.Amount)
	s.Require().NotNil(heal.Calculation)
	s.Require().NotEmpty(heal.Calculation.Components)
	s.Equal("No effect on undead", heal.Calculation.Components[0].Source.Label)
}

func (s *CastSuite) TestCureWoundsUntypedMonsterSelectionHealingAndReload() {
	for _, tc := range []struct {
		name string
		ref  *core.Ref
	}{
		{name: "missing ref and type"},
		{name: "unknown custom ref", ref: &core.Ref{Module: "custom", Type: "monsters", ID: "patient"}},
	} {
		s.Run(tc.name, func() {
			s.scene(healingCleric(), 1, 5)
			// Reuse the scene's placement and stat bundle as an untyped custom NPC.
			for i := range s.sessions.byID["sess"].NPCs {
				npc := &s.sessions.byID["sess"].NPCs[i]
				if npc.ID == "skeleton" {
					npc.Ref = tc.ref
					npc.CreatureType = ""
					npc.HitPoints = 1
				}
			}
			row := s.castRow(spells.CureWounds)
			candidate, found := castCandidate(s.T(), row, "skeleton")
			s.Require().True(found, "missing classification must not hide the target")
			s.True(candidate.Available)
			_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Targets: []string{"skeleton"}})
			s.Require().NoError(err)
			s.Equal(9, s.storedSkeleton())
			s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
			s.False(s.castRow(spells.CureWounds).Available, "the action was spent")
			s.Equal(3, s.dice.next, "two initiative rolls and one healing die")
			beats := s.beats(encounter.BeatCast, encounter.BeatActivationResult)
			s.Require().Len(beats, 2)
			heal := s.healOf(beats[1])
			s.Equal(8, heal.Requested)
			s.Equal(8, heal.Amount)
			s.Equal(1, heal.Before)
			s.Equal(9, heal.After)
			s.Equal(refs.Spells.CureWounds().String(), heal.Ref)
			for id, data := range s.sessions.byID {
				s.sessions.byID[id], err = copyOf(data)
				s.Require().NoError(err)
			}
			for id, data := range s.encounters.byID {
				s.encounters.byID[id], err = copyOf(data)
				s.Require().NoError(err)
			}
			for id, data := range s.characters.byID {
				s.characters.byID[id], err = copyOf(data)
				s.Require().NoError(err)
			}
			s.mgr, err = newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: brokenDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters})
			s.Require().NoError(err)
			s.Equal(beats, s.beats(encounter.BeatCast, encounter.BeatActivationResult), "reload replays the result without another roll")
			s.Equal(9, s.storedSkeleton())
			s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
			for _, npc := range s.sessions.byID["sess"].NPCs {
				if npc.ID == "skeleton" {
					s.Equal(tc.ref, npc.Ref)
					s.Empty(npc.CreatureType, "healing does not invent classification")
				}
			}
		})
	}
}

func (s *CastSuite) TestCureWoundsInvalidRequestsLeaveDiceSlotsAndHPAlone() {
	for _, targets := range [][]string{nil, {"cleric", "skeleton"}, {"missing"}, {"skeleton"}} {
		s.Run(fmt.Sprint(targets), func() {
			sheet := healingCleric()
			sheet.HitPoints = 2
			s.scene(sheet, 4)
			before, err := copyOf(s.characters.byID["cleric"])
			s.Require().NoError(err)
			_, err = s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: s.castRow(spells.CureWounds).ID, Targets: targets})
			s.Require().Error(err)
			s.JSONEq(storedJSON(s.T(), before), storedJSON(s.T(), s.characters.byID["cleric"]))
			s.Equal(2, s.dice.next)
			s.Empty(s.beats(encounter.BeatCast, encounter.BeatActivationResult))
		})
	}
}

func (s *CastSuite) TestCureWoundsHealsSelfAndPaysOnce() {
	sheet := healingCleric()
	sheet.HitPoints = 2
	s.scene(sheet, 2, 5)
	row := s.castRow(spells.CureWounds)
	s.Require().True(row.Available)
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "cleric", DeclarationID: row.ID, Targets: []string{"cleric"},
	})
	s.Require().NoError(err)
	s.Equal(10, s.characters.byID["cleric"].HitPoints)
	s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
	s.Empty(s.beats(encounter.BeatSaved))
	s.Len(s.beats(encounter.BeatActivationResult), 1)
	s.False(s.castRow(spells.CureWounds).Available, "one action has been spent")
	before := s.dice.next
	_, err = s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Targets: []string{"cleric"}})
	s.ErrorIs(err, session.ErrStaleDeclaration)
	s.Equal(before, s.dice.next)
	s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
	rested, err := resolution.LongRest(context.Background(), &resolution.LongRestInput{Character: s.characters.byID["cleric"], Game: status.RulebookGame()})
	s.Require().NoError(err)
	s.Equal(2, rested.Character.Resources[resources.SpellSlotLevel1].Current)
}

func (s *CastSuite) TestCureWoundsFullHPStillPaysAndReportsZeroApplied() {
	s.scene(healingCleric(), 2, 5)
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: s.castRow(spells.CureWounds).ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	beats := s.beats(encounter.BeatActivationResult)
	s.Require().NotEmpty(beats)
	heal := s.healOf(beats[0])
	s.Equal(8, heal.Requested)
	s.Zero(heal.Amount)
	s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
}

func (s *CastSuite) TestCureWoundsRejectsExhaustedSlotsRemovedAccessAndDeadTargets() {
	for _, why := range []string{"slots", "access", "dead", "modifier changed"} {
		s.Run(why, func() {
			patient := armedFighter("patient")
			s.sceneWithAllies(healingCleric(), []*character.Data{patient}, 4)
			id := s.castRow(spells.CureWounds).ID
			sheet := s.characters.byID["cleric"]
			switch why {
			case "slots":
				pool := sheet.Resources[resources.SpellSlotLevel1]
				pool.Current = 0
				sheet.Resources[resources.SpellSlotLevel1] = pool
			case "access":
				sheet.KnownSpells = nil
			case "dead":
				s.characters.byID["patient"].HitPoints = 0
				s.characters.byID["patient"].DeathSaveState = &saves.DeathSaveState{Dead: true}
			case "modifier changed":
				sheet.AbilityScores[abilities.WIS] = 18
			}
			before, err := copyOf(sheet)
			s.Require().NoError(err)
			_, err = s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: id, Targets: []string{"patient"}})
			s.ErrorIs(err, session.ErrStaleDeclaration)
			s.JSONEq(storedJSON(s.T(), before), storedJSON(s.T(), s.characters.byID["cleric"]))
			s.Equal(3, s.dice.next)
		})
	}
}

func (s *CastSuite) TestCureWoundsCanTouchKnownCreatureInDarkness() {
	s.sceneWithAllies(healingCleric(), []*character.Data{armedFighter("patient")}, 4, 5)
	// Wounded after the launch: its first-admission rest would heal her.
	s.characters.byID["patient"].HitPoints = 1
	for _, world := range s.encounters.byID {
		session.EditSiteForTest(s.T(), world, func(field *encounter.FieldData) {
			for i := range field.Regions {
				dark := 0.0
				field.Regions[i].Lighting = &encounter.LightingData{Intensity: &dark}
			}
		})
	}
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: s.castRow(spells.CureWounds).ID, Targets: []string{"patient"}})
	s.Require().NoError(err)
	s.Equal(9, s.characters.byID["patient"].HitPoints)
}

func (s *CastSuite) TestCureWoundsFailureBoundaries() {
	for _, failure := range []string{"roller", "encounter save", "delivery"} {
		s.Run(failure, func() {
			s.scene(healingCleric(), 2, 5)
			// Wounded after the launch: its first-admission rest would heal her.
			s.characters.byID["cleric"].HitPoints = 2
			id := s.castRow(spells.CureWounds).ID
			config := &session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters}
			fault := errors.New("injected failure")
			switch failure {
			case "roller":
				config.Dice = brokenDice{}
			case "encounter save":
				config.Encounters = &failingEncounters{fakeEncounters: s.encounters, saveErr: fault}
			case "delivery":
				config.Acts = &failingStream{err: fault}
			}
			var err error
			s.mgr, err = newTestManager(config)
			s.Require().NoError(err)
			out, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: id, Targets: []string{"cleric"}})
			if failure == "roller" {
				s.Error(err)
				s.Nil(out)
				s.Equal(2, s.characters.byID["cleric"].HitPoints)
				s.Equal(2, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
				return
			}
			s.Equal(10, s.characters.byID["cleric"].HitPoints)
			s.Equal(1, s.characters.byID["cleric"].Resources[resources.SpellSlotLevel1].Current)
			if failure == "encounter save" {
				s.ErrorIs(err, session.ErrSaveFailed)
				s.Nil(out)
				var saveErr *session.SaveError
				s.Require().ErrorAs(err, &saveErr)
				s.Contains(saveErr.Report.Written, "character:cleric")
				s.Contains(saveErr.Report.Failed, "encounter:sess")
			} else {
				s.Require().NoError(err)
				s.Require().NotNil(out)
				s.Equal([]string{session.DeliveryActs}, out.Delivery.Failed)
				s.Len(s.beats(encounter.BeatCast, encounter.BeatActivationResult), 2,
					"a failed delivery still recorded the cast and its result")
			}
		})
	}
}
