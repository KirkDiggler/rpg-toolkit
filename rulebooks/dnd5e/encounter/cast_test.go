// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	castBard     encounter.MemberID = "bard"
	castFighter  encounter.MemberID = "cast-fighter"
	castSkeleton encounter.MemberID = "cast-skeleton"
)

// viciousMockery and trueStrike are the two halves of every cantrip: one rolls
// a save to see whether it delivers, one just delivers.
var (
	viciousMockery = encounter.SpellIdentity{
		Ref: "dnd5e:spells:vicious-mockery", Name: "Vicious Mockery",
	}
	trueStrike = encounter.SpellIdentity{
		Ref: "dnd5e:spells:true-strike", Name: "True Strike",
	}
)

// RecordCastSuite pins the encounter-owned transaction that turns one cast,
// the save its gate rolled, and the effects it delivered into durable story.
type RecordCastSuite struct {
	suite.Suite
}

func TestRecordCastSuite(t *testing.T) {
	suite.Run(t, new(RecordCastSuite))
}

func (s *RecordCastSuite) TestHealingInCombatRefreshesWitnessesBeforeAnotherAction() {
	standing := &downList{down: []encounter.MemberID{castFighter}}
	sight := &sightList{reach: map[encounter.MemberID]int{}, fallback: unlimitedSight}
	caps := headingCapabilities()
	caps.Participation, caps.Sight, caps.Sheets = standing, sight, zeroSheets{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Retention: encounter.RetentionUnbounded,
		Field:     encounter.FieldInput{Canvas: openAir(), Regions: []encounter.RegionInput{rectRegion("yard", 0, 0, 12, 12)}},
		Members: []encounter.MemberInput{
			player(castBard, 1, 1), player(castFighter, 2, 1),
			{ID: castSkeleton, Kind: encounter.KindMonster, Position: spatial.Position{X: 4, Y: 1}},
		},
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: caps,
	})
	s.Require().NoError(err)
	for _, who := range []encounter.MemberID{castBard, castSkeleton} {
		s.Require().Equal(true, *seenBy(s.T(), enc, who, castFighter).Down)
	}
	// The spell restores the sheet without a step. The skeleton no longer sees the target.
	sight.reach[castSkeleton] = 0
	standing.down = nil
	spell := encounter.SpellIdentity{Ref: "dnd5e:spells:healing-word", Name: "Healing Word"}
	heal := healingWithTotal(castFighter, spell.Ref, spell.Name, 5, 4, 1)
	heal.Before, heal.After = 0, 5
	out, err := enc.RecordCast(&encounter.RecordCastInput{Actor: castBard, Spell: spell,
		Targets: []encounter.CastTargetResult{{Target: castFighter, Results: []encounter.ActivationResult{heal}}},
	})
	s.Require().NoError(err)
	s.False(*seenBy(s.T(), enc, castBard, castFighter).Down)
	s.Require().NotNil(out.IntelDeltas[castBard])
	s.Contains(out.IntelDeltas[castBard].Changed, castFighter)
	data, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var saved encounter.EncounterData
	s.Require().NoError(json.Unmarshal(data, &saved))
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: saved, Capabilities: caps})
	s.Require().NoError(err)
	s.False(*seenBy(s.T(), loaded, castBard, castFighter).Down)
	s.True(*seenBy(s.T(), loaded, castSkeleton, castFighter).Down, "lost sight must not learn the recovery")
}

func (s *RecordCastSuite) TestMixedMissAndDeliveryRecordsInOrderAndSurvivesReload() {
	enc := s.scene(everyoneStanding{})
	spell := encounter.SpellIdentity{Ref: "dnd5e:spells:bless", Name: "Bless"}
	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: spell,
		Targets: []encounter.CastTargetResult{
			{Target: castSkeleton, Missed: true},
			{Target: castFighter, Results: []encounter.ActivationResult{{
				Kind: encounter.ResultStatusGiven, Name: "Blessed",
				Address: &encounter.StatusAddress{MemberID: castFighter, StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:blessed", Link: string(castBard)}},
			}}},
			{Target: castBard, Missed: true},
		},
	})
	s.Require().NoError(err)
	before := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{encounter.BeatCast, encounter.BeatCastMissed, "status-given", encounter.BeatCastMissed}, s.beatNames(before))
	s.JSONEq(`{"beat":"cast_missed","actor":"bard","target":"cast-skeleton","spell":{"ref":"dnd5e:spells:bless","name":"Bless"}}`, string(before[1].Payload))
	s.JSONEq(`{"beat":"cast_missed","actor":"bard","target":"bard","spell":{"ref":"dnd5e:spells:bless","name":"Bless"}}`, string(before[3].Payload))
	// Round-trip the persisted world, not just the live instance.
	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	reloaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data,
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	after := s.storyEntries(reloaded, castBard, out.Seqs)
	s.Equal(before, after)
}

func (s *RecordCastSuite) TestAllMissCastHasNoInventedSaveOrEffect() {
	standing := &countingStanding{}
	enc := s.scene(standing)
	before := standing.calls
	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: trueStrike,
		Targets: []encounter.CastTargetResult{{Target: castFighter, Missed: true}, {Target: castSkeleton, Missed: true}},
	})
	s.Require().NoError(err)
	s.Equal(before+3, standing.calls,
		"one consult for the transaction itself, and two more for the round of the world it pays for")
	s.Equal([]string{encounter.BeatCast, encounter.BeatCastMissed, encounter.BeatCastMissed}, s.beatNames(s.storyEntries(enc, castBard, out.Seqs)))
}

func (s *RecordCastSuite) TestContradictoryLaterMissRejectsWholeTransaction() {
	for _, withSave := range []bool{false, true} {
		s.Run(map[bool]string{false: "results", true: "save"}[withSave], func() {
			enc := s.scene(everyoneStanding{})
			before := enc.WorldView().Log
			target := encounter.CastTargetResult{Target: castSkeleton, Missed: true}
			if withSave {
				target.Save = failedSave()
			} else {
				target.Results = []encounter.ActivationResult{psychicDamage()}
			}
			out, err := enc.RecordCast(&encounter.RecordCastInput{
				Actor: castBard, Spell: viciousMockery,
				Targets: []encounter.CastTargetResult{{Target: castFighter, Missed: true}, target},
			})
			s.ErrorIs(err, encounter.ErrInvalidData)
			s.Nil(out)
			s.Equal(before, enc.WorldView().Log)
		})
	}
}

// scene keeps the skeleton behind a wall so first light does not form a fight;
// cast tests need only a roster, a record, and an observable Standing.
func (s *RecordCastSuite) scene(standing encounter.Participation) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Retention: encounter.RetentionUnbounded,
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion("cast-yard", 0, 0, 12, 12)},
			Props:   wallRow(6, 4, 8),
		},
		Members: []encounter.MemberInput{
			{ID: castBard, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 2}},
			{ID: castFighter, Kind: encounter.KindPlayer, Position: spatial.Position{X: 5, Y: 2}},
			{ID: castSkeleton, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 10}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: standing,
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

func (s *RecordCastSuite) storyEntries(
	enc *encounter.Encounter, who encounter.MemberID, seqs []uint64,
) []record.Entry {
	story, err := enc.Story(&encounter.StoryInput{Audience: who})
	s.Require().NoError(err)

	bySeq := make(map[uint64]record.Entry, len(story))
	for _, entry := range story {
		bySeq[entry.Seq] = entry
	}
	out := make([]record.Entry, 0, len(seqs))
	for _, seq := range seqs {
		entry, ok := bySeq[seq]
		s.Require().True(ok, "%s did not receive seq %d", who, seq)
		out = append(out, entry)
	}
	return out
}

func (s *RecordCastSuite) beatNames(entries []record.Entry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		var beat struct {
			Beat   string `json:"beat"`
			Result struct {
				Kind string `json:"kind"`
			} `json:"result"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat.Result.Kind != "" {
			names = append(names, beat.Result.Kind)
			continue
		}
		names = append(names, beat.Beat)
	}
	return names
}

// psychicDamage is Vicious Mockery's 1d4 landing on the skeleton: the face is
// 3, the requested damage is 3, and the sheet applied all of it.
func psychicDamage() encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind:       encounter.ResultDamageApplied,
		Target:     castSkeleton,
		Ref:        viciousMockery.Ref,
		Name:       viciousMockery.Name,
		Amount:     3,
		Requested:  3,
		Before:     7,
		After:      4,
		DamageType: "psychic",
		Calculation: &encounter.RollCalculation{
			Components: []encounter.RollComponent{
				{
					Source: encounter.RollSource{Ref: viciousMockery.Ref, Name: viciousMockery.Name, SourceID: "hero-1"},
					Dice: &encounter.DiceTrace{
						Notation:      "1d4",
						DieSize:       4,
						OriginalRolls: []int{3},
						FinalRolls:    []int{3},
						Subtotal:      3,
					},
				},
			},
			Total: 3,
		},
	}
}

func mockedStatus() encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind: encounter.ResultStatusGiven,
		Address: &encounter.StatusAddress{
			MemberID:  castSkeleton,
			StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:mocked"},
		},
		Name: "Mocked",
	}
}

func saveCalculation(source encounter.SpellIdentity, ability string, roll, total int) *encounter.RollCalculation {
	modifier := total - roll
	return &encounter.RollCalculation{
		Components: []encounter.RollComponent{
			{
				Source: encounter.RollSource{Ref: source.Ref, Name: source.Name, SourceID: "hero-1"},
				Dice: &encounter.DiceTrace{Notation: "1d20", DieSize: 20,
					OriginalRolls: []int{roll}, FinalRolls: []int{roll}, Subtotal: roll},
			},
			{
				Source:   encounter.RollSource{Ref: "dnd5e:abilities:" + ability, Name: ability},
				Modifier: &modifier,
			},
		},
		Total: total,
	}
}

func failedSave() *encounter.CastSave {
	return &encounter.CastSave{
		Saver: castSkeleton, Ability: "wisdom", Roll: 6, Total: 8, DC: 13, Succeeded: false,
		Calculation: saveCalculation(viciousMockery, "wisdom", 6, 8),
	}
}

// wardedSave is the CASTER's own failed save against a Sanctuary-style
// ward — the inversion [encounter.WardedDetail] documents: Saver is castBard
// (who attempted the cast), never the warded recipient.
func wardedSave() encounter.CastSave {
	return encounter.CastSave{
		Saver: castBard, Ability: "wisdom", Roll: 6, Total: 8, DC: 15, Succeeded: false,
		Calculation: saveCalculation(viciousMockery, "wisdom", 6, 8),
	}
}

// TestAWardedTargetReachesTheStoryAndRejectsMismatches is BeatCastWarded's
// whole contract: the beat round-trips through the story verbatim, is
// mutually exclusive with Missed/Save/Results, and refuses a save whose
// Saver is the target instead of the actor.
func (s *RecordCastSuite) TestAWardedTargetReachesTheStoryAndRejectsMismatches() {
	enc := s.scene(everyoneStanding{})
	warded := &encounter.WardedDetail{Source: castFighter, Save: wardedSave()}

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Warded: warded}},
	})
	s.Require().NoError(err)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{encounter.BeatCast, encounter.BeatCastWarded}, s.beatNames(entries))

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(entries[1].Payload, &beat))
	s.Equal(encounter.BeatCastWarded, beat["beat"])
	s.Equal(string(castBard), beat["actor"])
	s.Equal(string(castSkeleton), beat["target"])
	s.Equal(string(castFighter), beat["source"])
	s.Equal("wisdom", beat["ability"])
	s.Equal(float64(6), beat["roll"])
	s.Equal(float64(15), beat["dc"])

	s.Run("mutually exclusive with missed", func() {
		_, err := enc.RecordCast(&encounter.RecordCastInput{
			Actor: castBard, Spell: viciousMockery,
			Targets: []encounter.CastTargetResult{{Target: castSkeleton, Missed: true, Warded: warded}},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("mutually exclusive with save", func() {
		_, err := enc.RecordCast(&encounter.RecordCastInput{
			Actor: castBard, Spell: viciousMockery,
			Targets: []encounter.CastTargetResult{{Target: castSkeleton, Save: failedSave(), Warded: warded}},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("save must belong to the actor, not the target", func() {
		inverted := &encounter.WardedDetail{Source: castFighter, Save: *failedSave()} // Saver: castSkeleton
		_, err := enc.RecordCast(&encounter.RecordCastInput{
			Actor: castBard, Spell: viciousMockery,
			Targets: []encounter.CastTargetResult{{Target: castSkeleton, Warded: inverted}},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("a succeeded save is not a ward", func() {
		succeeded := wardedSave()
		succeeded.Succeeded = true
		_, err := enc.RecordCast(&encounter.RecordCastInput{
			Actor: castBard, Spell: viciousMockery,
			Targets: []encounter.CastTargetResult{{
				Target: castSkeleton, Warded: &encounter.WardedDetail{Source: castFighter, Save: succeeded},
			}},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})
}

// TestAWardedCastOutlivesTheCasterWhoLeft is BeatCastWarded's half of
// [OutcomeTestSuite.TestAWardOutlivesTheCasterWhoLeft]: a ward whose caster
// has Exited still stops a spell, and the beat still names who cast it. An id
// this encounter never held stays refused.
func (s *RecordCastSuite) TestAWardedCastOutlivesTheCasterWhoLeft() {
	enc := s.scene(everyoneStanding{})
	_, err := enc.Exit(&encounter.ExitInput{Member: castFighter})
	s.Require().NoError(err)

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{
			Target: castSkeleton, Warded: &encounter.WardedDetail{Source: castFighter, Save: wardedSave()},
		}},
	})
	s.Require().NoError(err, "the ward's caster left; the ward did not")

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{encounter.BeatCast, encounter.BeatCastWarded}, s.beatNames(entries))
	var beat map[string]any
	s.Require().NoError(json.Unmarshal(entries[1].Payload, &beat))
	s.Equal(string(castFighter), beat["source"], "the beat still names the caster who left")
	s.Equal(float64(15), beat["dc"], "the DC as the rulebook gave it")

	s.Run("a source this encounter never held is still nobody", func() {
		_, err := enc.RecordCast(&encounter.RecordCastInput{
			Actor: castBard, Spell: viciousMockery,
			Targets: []encounter.CastTargetResult{{
				Target: castSkeleton, Warded: &encounter.WardedDetail{Source: "nobody", Save: wardedSave()},
			}},
		})
		s.Require().ErrorIs(err, encounter.ErrNotMember)
		s.NotErrorIs(err, encounter.ErrNoMember, "a non-empty id is not refused as empty")
	})
}

func viciousMockeryCast() *encounter.RecordCastInput {
	return &encounter.RecordCastInput{
		Actor: castBard,
		Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{
			Target: castSkeleton, Save: failedSave(),
			Results: []encounter.ActivationResult{psychicDamage(), mockedStatus()},
		}},
	}
}

// TestAGatedCastReadsCastSaveDamageStatus is the whole slice in one scene,
// and it is the walk's own log: the order the table reads is the order the
// beats land in.
func (s *RecordCastSuite) TestAGatedCastReadsCastSaveDamageStatus() {
	standing := &countingStanding{}
	enc := s.scene(standing)
	callsBefore := standing.calls

	out, err := enc.RecordCast(viciousMockeryCast())
	s.Require().NoError(err)
	s.Require().Len(out.Seqs, 4)
	for i := 1; i < len(out.Seqs); i++ {
		s.Less(out.Seqs[i-1], out.Seqs[i], "beat %d precedes beat %d", i-1, i)
	}
	s.Equal(callsBefore+4, standing.calls,
		"one consult for the transaction itself, one for the fight the harm starts (rpg-project#2066: who is in contact), and two more for the round of the world it pays for (rpg-project#465): the percept rebuild and the notice pass")

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{"cast", "saved", "damage-applied", "status-given"}, s.beatNames(entries))
}

// TestTheCastAndSavedPayloads pins both new bodies exactly, key for key. The
// save carries the roll, the total, the DC and the answer, and names the spell
// it was against.
func (s *RecordCastSuite) TestTheCastAndSavedPayloads() {
	enc := s.scene(everyoneStanding{})

	out, err := enc.RecordCast(viciousMockeryCast())
	s.Require().NoError(err)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal(
		`{"beat":"cast","actor":"bard",`+
			`"spell":{"ref":"dnd5e:spells:vicious-mockery","name":"Vicious Mockery"},`+
			`"targets":["cast-skeleton"]}`,
		string(entries[0].Payload),
	)
	s.Equal(
		`{"beat":"saved","saver":"cast-skeleton","ability":"wisdom","roll":6,"total":8,"dc":13,`+
			`"succeeded":false,"calculation":{"components":[`+
			`{"source":{"ref":"dnd5e:spells:vicious-mockery","name":"Vicious Mockery","source_id":"hero-1"},`+
			`"dice":{"notation":"1d20","die_size":20,"original_rolls":[6],"final_rolls":[6],"subtotal":6}},`+
			`{"source":{"ref":"dnd5e:abilities:wisdom","name":"wisdom"},"modifier":2}],"total":8},`+
			`"source":{"ref":"dnd5e:spells:vicious-mockery","name":"Vicious Mockery"}}`,
		string(entries[1].Payload),
	)
	s.Equal("outcome", entries[0].Tags["tag"])
	s.Equal("outcome", entries[1].Tags["tag"])
}

// TestTheDamageCarriesItsAmountAndItsFace is why damage is shaped like
// healing: the player is owed the die that was rolled, not just the number
// that was subtracted.
func (s *RecordCastSuite) TestTheDamageCarriesItsAmountAndItsFace() {
	enc := s.scene(everyoneStanding{})

	out, err := enc.RecordCast(viciousMockeryCast())
	s.Require().NoError(err)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal(
		`{"beat":"activation-result","actor":"bard","result":{"kind":"damage-applied",`+
			`"target":"cast-skeleton","amount":3,"requested":3,"before":7,"after":4,`+
			`"calculation":{"components":[{"source":{"ref":"dnd5e:spells:vicious-mockery",`+
			`"name":"Vicious Mockery","source_id":"hero-1"},"dice":{"notation":"1d4","die_size":4,`+
			`"original_rolls":[3],"final_rolls":[3],"subtotal":3}}],"total":3},`+
			`"ref":"dnd5e:spells:vicious-mockery","name":"Vicious Mockery",`+
			`"damage_type":"psychic"}}`,
		string(entries[2].Payload),
	)
}

// TestAGivenStatusStillRefusesRollFacts — widening damage did not open the door
// for every other kind. A condition has no roll behind it and may carry none.
func (s *RecordCastSuite) TestAGivenStatusStillRefusesRollFacts() {
	enc := s.scene(everyoneStanding{})

	withCalculation := mockedStatus()
	withCalculation.Calculation = psychicDamage().Calculation
	_, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Results: []encounter.ActivationResult{withCalculation}}},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.Contains(err.Error(), "record cast: target 0: result 0 status-given forbids calculation")

	withAmount := mockedStatus()
	withAmount.Amount = 3
	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Results: []encounter.ActivationResult{withAmount}}},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.Contains(err.Error(), "forbids amount")
}

// TestDamageIsHeldToHealingsLaw — the calculation is required and its total
// must equal the requested damage, exactly as a healing's does. A damage
// number with no roll behind it is not writable.
func (s *RecordCastSuite) TestDamageIsHeldToHealingsLaw() {
	enc := s.scene(everyoneStanding{})

	noCalculation := psychicDamage()
	noCalculation.Calculation = nil
	_, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Save: failedSave(), Results: []encounter.ActivationResult{noCalculation}}},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.Contains(err.Error(), "damage-applied requires a calculation")

	disagreeing := psychicDamage()
	disagreeing.Requested = 4
	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Save: failedSave(), Results: []encounter.ActivationResult{disagreeing}}},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.Contains(err.Error(), "calculation total 3 does not equal the requested 4")
}

// TestTheDamageTypeIsRequiredAndNobodyElseMayCarryOne — the type is what the
// psychic 1d4 IS, so damage without one is not writable; and it belongs to
// damage alone, so a condition carrying one is a field filled in by mistake.
func (s *RecordCastSuite) TestTheDamageTypeIsRequiredAndNobodyElseMayCarryOne() {
	enc := s.scene(everyoneStanding{})

	untyped := psychicDamage()
	untyped.DamageType = ""
	_, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Save: failedSave(), Results: []encounter.ActivationResult{untyped}}},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.Contains(err.Error(), "record cast: target 0: result 0 damage-applied damage type")

	typedCondition := mockedStatus()
	typedCondition.DamageType = "psychic"
	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Results: []encounter.ActivationResult{typedCondition}}},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.Contains(err.Error(), "status-given forbids damage type")

	typedHealing := encounter.ActivationResult{
		Kind: encounter.ResultHealingApplied, Target: castBard,
		Ref: "dnd5e:spells:cure-wounds", Name: "Cure Wounds",
		DamageType: "psychic",
	}
	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Results: []encounter.ActivationResult{typedHealing}}},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.Contains(err.Error(), "healing-applied forbids damage type", "healing is damage's twin and still refuses one")
}

// TestAnUngatedCastAppendsNoSavedBeat is True Strike: no roll happened, so no
// beat says one did. A saved beat reading 0 against DC 0 would be a lie.
func (s *RecordCastSuite) TestAnUngatedCastAppendsNoSavedBeat() {
	enc := s.scene(everyoneStanding{})

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard,
		Spell: trueStrike,
		Targets: []encounter.CastTargetResult{{
			Target: castSkeleton,
			Results: []encounter.ActivationResult{{
				Kind: encounter.ResultStatusGiven,
				Address: &encounter.StatusAddress{
					MemberID:  castBard,
					StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:true-strike"},
				},
				Name: "True Strike",
			}},
		}},
	})
	s.Require().NoError(err)
	s.Require().Len(out.Seqs, 2)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{"cast", "status-given"}, s.beatNames(entries))
	s.Equal(
		`{"beat":"cast","actor":"bard","spell":{"ref":"dnd5e:spells:true-strike","name":"True Strike"},"targets":["cast-skeleton"]}`,
		string(entries[0].Payload),
		"the spell's ordered target list names its selected creature",
	)
}

// TestASuccessfulSaveIsACompleteCast — the save happened and nothing followed,
// and the record says exactly that.
func (s *RecordCastSuite) TestASuccessfulSaveIsACompleteCast() {
	enc := s.scene(everyoneStanding{})

	save := failedSave()
	save.Roll = 18
	save.Total = 20
	save.Calculation = saveCalculation(viciousMockery, "wisdom", 18, 20)
	save.Succeeded = true

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: castSkeleton, Save: save}},
	})
	s.Require().NoError(err)
	s.Require().Len(out.Seqs, 2)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{"cast", "saved"}, s.beatNames(entries))

	var beat struct {
		Succeeded bool `json:"succeeded"`
		Total     int  `json:"total"`
	}
	s.Require().NoError(json.Unmarshal(entries[1].Payload, &beat))
	s.True(beat.Succeeded)
	s.Equal(20, beat.Total)
}

// TestEverybodyReadsEveryBeat is the pre-v1 full-data rule: the audience is
// today's full sorted roster, the save's numbers included.
func (s *RecordCastSuite) TestEverybodyReadsEveryBeat() {
	enc := s.scene(everyoneStanding{})

	out, err := enc.RecordCast(viciousMockeryCast())
	s.Require().NoError(err)

	wantAudience := []string{"bard", "cast-fighter", "cast-skeleton"}
	for _, who := range []encounter.MemberID{castBard, castFighter, castSkeleton} {
		entries := s.storyEntries(enc, who, out.Seqs)
		s.Require().Len(entries, 4)
		for i, entry := range entries {
			got := make([]string, 0, len(entry.Audience))
			for _, id := range entry.Audience {
				got = append(got, string(id))
			}
			s.Equal(wantAudience, got, "%s at transaction offset %d", who, i)
		}
	}
}

// TestTheCastSurvivesAReload — the beats are durable story, not a live-object
// convenience. What the table read before the save is what it reads after.
func (s *RecordCastSuite) TestTheCastSurvivesAReload() {
	enc := s.scene(everyoneStanding{})

	out, err := enc.RecordCast(viciousMockeryCast())
	s.Require().NoError(err)
	before := s.storyEntries(enc, castBard, out.Seqs)

	reloaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: enc.ToData(),
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	after := s.storyEntries(reloaded, castBard, out.Seqs)
	s.Require().Len(after, len(before))
	var damage struct {
		Result struct {
			DamageType string `json:"damage_type"`
		} `json:"result"`
	}
	s.Require().NoError(json.Unmarshal(after[2].Payload, &damage))
	s.Equal("psychic", damage.Result.DamageType, "the damage type survives the blob")
	for i := range before {
		s.Equal(string(before[i].Payload), string(after[i].Payload), "beat %d", i)
		s.Equal(before[i].Tags["tag"], after[i].Tags["tag"], "beat %d tag", i)
		s.Equal(before[i].Audience, after[i].Audience, "beat %d audience", i)
	}
	s.Equal(
		[]string{"cast", "saved", "damage-applied", "status-given"},
		s.beatNames(after),
	)
}

// TestItNarratesWhileATurnIsPaused is the ruling this file makes explicit.
// RecordCast is a RECORD verb: it appends story and moves no clock, exactly as
// RecordActivation and RecordRollWindow do. A cast narrated while a driven
// monster waits mid-walk is the post-roll case, not a malfunction — and only
// the verbs that advance the clock refuse a pause.
func (s *RecordCastSuite) TestItNarratesWhileATurnIsPaused() {
	inner := &PauseTestSuite{}
	inner.SetT(s.T())
	enc := inner.walkingScene(&pausingMover{pauseAt: map[int]bool{1: true}}, &downList{})

	_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	s.Require().True(enc.Paused(), "the fixture must actually be holding a paused walk")

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: encounter.MemberID(alice), Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{
			Target: encounter.MemberID(goblin),
			Save: &encounter.CastSave{
				Saver: encounter.MemberID(goblin), Ability: "wisdom", Roll: 4, Total: 5, DC: 13,
				Calculation: saveCalculation(viciousMockery, "wisdom", 4, 5),
			},
		}},
	})
	s.Require().NoError(err)
	s.Require().Len(out.Seqs, 2)

	s.True(enc.Paused(), "narrating a cast neither resumes nor clears the paused walk")
	s.Equal(encounter.MemberID(goblin), enc.PausedMember(), "the walking monster still holds the slot")
}

// TestItRefusesWhatItCannotNarrate — fail closed, every way in.
func (s *RecordCastSuite) TestItRefusesWhatItCannotNarrate() {
	enc := s.scene(everyoneStanding{})

	_, err := enc.RecordCast(nil)
	s.Require().ErrorIs(err, encounter.ErrNilInput)

	_, err = enc.RecordCast(&encounter.RecordCastInput{Spell: viciousMockery})
	s.Require().ErrorIs(err, encounter.ErrNoMember)

	_, err = enc.RecordCast(&encounter.RecordCastInput{Actor: "nobody", Spell: viciousMockery})
	s.Require().ErrorIs(err, encounter.ErrNotMember)

	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{Target: "nobody"}},
	})
	s.Require().ErrorIs(err, encounter.ErrNotMember)

	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: encounter.SpellIdentity{Name: "Vicious Mockery"},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)

	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: encounter.SpellIdentity{Ref: viciousMockery.Ref},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)

	for _, tc := range []struct {
		name string
		save encounter.CastSave
		want error
	}{
		{"no saver", encounter.CastSave{Ability: "wisdom", Roll: 6, DC: 13}, encounter.ErrNoMember},
		{
			"unknown saver",
			encounter.CastSave{Saver: "nobody", Ability: "wisdom", Roll: 6, DC: 13},
			encounter.ErrNotMember,
		},
		{
			"no ability",
			encounter.CastSave{Saver: castSkeleton, Roll: 6, DC: 13},
			encounter.ErrInvalidData,
		},
		{
			"roll is not a d20",
			encounter.CastSave{Saver: castSkeleton, Ability: "wisdom", Roll: 21, DC: 13},
			encounter.ErrInvalidData,
		},
		{
			"no dc",
			encounter.CastSave{Saver: castSkeleton, Ability: "wisdom", Roll: 6},
			encounter.ErrInvalidData,
		},
	} {
		save := tc.save
		_, saveErr := enc.RecordCast(&encounter.RecordCastInput{
			Actor: castBard, Spell: viciousMockery,
			Targets: []encounter.CastTargetResult{{Target: castSkeleton, Save: &save}},
		})
		s.Require().ErrorIs(saveErr, tc.want, tc.name)
	}
}

// TestNothingLandsWhenAnythingIsRefused is the transaction boundary: a bad
// second result must not leave the cast and the save in the story.
func (s *RecordCastSuite) TestNothingLandsWhenAnythingIsRefused() {
	enc := s.scene(everyoneStanding{})

	storyBefore, err := enc.Story(&encounter.StoryInput{Audience: castBard})
	s.Require().NoError(err)

	_, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{
			Target: castSkeleton, Save: failedSave(),
			Results: []encounter.ActivationResult{
				psychicDamage(),
				{Kind: encounter.ResultStatusGiven, Address: &encounter.StatusAddress{MemberID: "nobody", StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:unknown"}}, Name: "n"},
			},
		}},
	})
	s.Require().ErrorIs(err, encounter.ErrNotMember)

	storyAfter, err := enc.Story(&encounter.StoryInput{Audience: castBard})
	s.Require().NoError(err)
	s.Len(storyAfter, len(storyBefore), "a refused cast appends nothing at all")
}

// TestRecordCastClosedShapes keeps the cast's carriers limited to primitives,
// as the activation's are, rather than importing or embedding root D&D types.
func (s *RecordCastSuite) TestRecordCastClosedShapes() {
	s.Equal([]string{"Ref", "Name"}, structFieldNames(encounter.SpellIdentity{}))
	s.Equal(
		[]string{"Saver", "Ability", "Roll", "Total", "DC", "Calculation", "Succeeded"},
		structFieldNames(encounter.CastSave{}),
	)
	s.Equal([]string{"Attack", "Target", "Missed", "Save", "Warded", "Results"}, structFieldNames(encounter.CastTargetResult{}))
	s.Equal(
		[]string{"Actor", "Spell", "Targets", "ConcentrationBreaks", "ConcentrationChecks", "Pushes"},
		structFieldNames(encounter.RecordCastInput{}),
	)
	s.Equal([]string{"Mover", "Route"}, structFieldNames(encounter.CastPush{}))
	s.Equal(
		[]string{"Caster", "Spell", "Reason", "Description", "Save", "Removed"},
		structFieldNames(encounter.ConcentrationBreak{}),
	)
	s.Equal([]string{"Spell", "Save"}, structFieldNames(encounter.ConcentrationCheck{}))
	s.Equal([]string{"Seqs", "IntelDeltas"}, structFieldNames(encounter.RecordCastOutput{}))
}

// TestAClosedEncounterRecordsNothing — the door every record verb keeps.
func (s *RecordCastSuite) TestAClosedEncounterRecordsNothing() {
	enc := s.scene(everyoneStanding{})
	_, err := enc.End(&encounter.EndInput{Ending: "withdrawn"})
	s.Require().NoError(err)

	_, err = enc.RecordCast(viciousMockeryCast())
	s.Require().ErrorIs(err, encounter.ErrClosed)
}

// TestAnOrderedThreeTargetCastRecordsOneCastAndEachTargetsAnswer pins the
// canonical list-shaped cast record. Target order is caller order: each save
// sits immediately before only that target's delivered results.
func (s *RecordCastSuite) TestMalformedOrderedTargetDataAppendsNothing() {
	for name, targets := range map[string][]encounter.CastTargetResult{
		"duplicate target": {
			{Target: castSkeleton}, {Target: castSkeleton},
		},
		"save belongs to another target": {
			{Target: castSkeleton, Save: func() *encounter.CastSave {
				save := failedSave()
				save.Saver = castFighter
				return save
			}()},
		},
		"scalar-only save": {
			{Target: castSkeleton, Save: &encounter.CastSave{
				Saver: castSkeleton, Ability: "wisdom", Roll: 6, Total: 8, DC: 13,
			}},
		},
	} {
		s.Run(name, func() {
			enc := s.scene(everyoneStanding{})
			before := enc.WorldView().Log
			_, err := enc.RecordCast(&encounter.RecordCastInput{
				Actor: castBard, Spell: viciousMockery, Targets: targets,
			})
			s.Require().ErrorIs(err, encounter.ErrInvalidData)
			s.Equal(before, enc.WorldView().Log)
		})
	}
}

func (s *RecordCastSuite) TestAnOrderedThreeTargetCastRecordsOneCastAndEachTargetsAnswer() {
	enc := s.scene(everyoneStanding{})
	third := encounter.MemberID("third-cast-target")
	_, err := enc.Join(&encounter.JoinInput{
		Member: third, Kind: encounter.KindPlayer, Cell: spatial.Position{X: 4, Y: 2},
	})
	s.Require().NoError(err)

	makeSave := func(target encounter.MemberID, roll, modifier, penalty int, succeeded bool) *encounter.CastSave {
		fixed := modifier
		return &encounter.CastSave{
			Saver: target, Ability: "charisma", Roll: roll,
			Total: roll + modifier - penalty, DC: 13, Succeeded: succeeded,
			Calculation: &encounter.RollCalculation{
				Components: []encounter.RollComponent{
					{
						Source: encounter.RollSource{Ref: viciousMockery.Ref, Name: viciousMockery.Name, SourceID: "hero-1"},
						Dice: &encounter.DiceTrace{Notation: "1d20", DieSize: 20,
							OriginalRolls: []int{roll}, FinalRolls: []int{roll}, Subtotal: roll},
					},
					{
						Source:   encounter.RollSource{Ref: "dnd5e:abilities:charisma", Name: "Charisma"},
						Modifier: &fixed,
					},
					{
						Source: encounter.RollSource{Ref: "dnd5e:spells:generic-penalty", Name: "Generic Penalty", SourceID: string(castBard)},
						Dice: &encounter.DiceTrace{Notation: "1d4", DieSize: 4,
							OriginalRolls: []int{penalty}, FinalRolls: []int{penalty}, Subtotal: penalty},
						SubtractDice: true,
					},
				},
				Total: roll + modifier - penalty,
			},
		}
	}
	condition := func(target encounter.MemberID) encounter.ActivationResult {
		return encounter.ActivationResult{
			Kind: encounter.ResultStatusGiven,
			Address: &encounter.StatusAddress{
				MemberID:  target,
				StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:generic-penalty", Link: string(castBard)},
			},
			Name: "Generic Penalty",
		}
	}

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard,
		Spell: encounter.SpellIdentity{Ref: "dnd5e:spells:generic-penalty", Name: "Generic Penalty"},
		Targets: []encounter.CastTargetResult{
			{Target: castSkeleton, Save: makeSave(castSkeleton, 11, 2, 2, false), Results: []encounter.ActivationResult{condition(castSkeleton)}},
			{Target: castFighter, Save: makeSave(castFighter, 17, 2, 1, true)},
			{Target: third, Save: makeSave(third, 10, 1, 3, false), Results: []encounter.ActivationResult{condition(third)}},
		},
	})
	s.Require().NoError(err)
	s.Require().Len(out.Seqs, 6)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{"cast", "saved", "status-given", "saved", "saved", "status-given"}, s.beatNames(entries))
	s.JSONEq(`{"beat":"cast","actor":"bard","spell":{"ref":"dnd5e:spells:generic-penalty","name":"Generic Penalty"},"targets":["cast-skeleton","cast-fighter","third-cast-target"]}`, string(entries[0].Payload))
	s.Contains(string(entries[1].Payload), `"saver":"cast-skeleton"`)
	s.Contains(string(entries[3].Payload), `"saver":"cast-fighter"`)
	s.Contains(string(entries[4].Payload), `"saver":"third-cast-target"`)
	s.Contains(string(entries[2].Payload), `"link":"bard"`)
	s.Contains(string(entries[5].Payload), `"link":"bard"`)
}

// --- ResultMoved: the projection of an imposed move --------------------------

// thunderwave is the spell that pushes. It has no profile in this module and
// never will — a SpellIdentity is two strings this composition carries and does
// not read (C1) — but the scenes below need a spell whose whole point is that
// it moves somebody.
var thunderwave = encounter.SpellIdentity{
	Ref: "dnd5e:spells:thunderwave", Name: "Thunderwave",
}

// slidTwoCells is a clean push: the save failed, the blast moved the skeleton
// the whole two cells it paid for, and nothing stopped it.
func slidTwoCells() encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind:   encounter.ResultMoved,
		Target: castSkeleton,
		Ref:    thunderwave.Ref,
		Name:   thunderwave.Name,
		Moved:  2,
	}
}

// TestAMovedResultRecordsHowFarAndWhatStoppedIt.
//
// The whole reason this kind exists. A creature that was PUSHED is somewhere
// else now, and the two things a reader wants are how far it went and what it
// hit — the pillar, in the scene this was built for.
func (s *RecordCastSuite) TestAMovedResultRecordsHowFarAndWhatStoppedIt() {
	enc := s.scene(everyoneStanding{})

	stopped := slidTwoCells()
	stopped.Moved = 1
	stopped.StoppedBy = "is blocked by dnd5e:props:pillar"

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: thunderwave,
		Targets: []encounter.CastTargetResult{{
			Target: castSkeleton, Save: failedSave(),
			Results: []encounter.ActivationResult{psychicDamage(), stopped},
		}},
	})
	s.Require().NoError(err)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{"cast", "saved", "damage-applied", "moved"}, s.beatNames(entries),
		"the damage lands and then the push, in the order the rulebook produced them")
	s.JSONEq(
		`{"beat":"activation-result","actor":"bard","result":{"kind":"moved","target":"cast-skeleton",`+
			`"ref":"dnd5e:spells:thunderwave","name":"Thunderwave","moved":1,`+
			`"stopped_by":"is blocked by dnd5e:props:pillar"}}`,
		string(entries[3].Payload),
	)
}

// TestAPushThatWentTheWholeWayNamesNothing.
//
// stopped_by is absent when nothing stopped it, rather than present and empty:
// a reader asking what got in the way should find no answer, not a blank one.
// The distance is NOT omitted, because zero cells is a real outcome — a
// creature pinned against a wall is pushed nowhere, and a beat that dropped the
// number would read as a push that never happened.
func (s *RecordCastSuite) TestAPushThatWentTheWholeWayNamesNothing() {
	enc := s.scene(everyoneStanding{})

	out, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: thunderwave,
		Targets: []encounter.CastTargetResult{{
			Target: castSkeleton, Save: failedSave(),
			Results: []encounter.ActivationResult{slidTwoCells()},
		}},
	})
	s.Require().NoError(err)

	entries := s.storyEntries(enc, castBard, out.Seqs)
	s.NotContains(string(entries[2].Payload), "stopped_by")
	s.Contains(string(entries[2].Payload), `"moved":2`)

	pinned := slidTwoCells()
	pinned.Moved = 0
	pinned.StoppedBy = "is blocked by dnd5e:props:pillar"
	out, err = enc.RecordCast(&encounter.RecordCastInput{
		Actor: castBard, Spell: thunderwave,
		Targets: []encounter.CastTargetResult{{
			Target: castSkeleton, Save: failedSave(),
			Results: []encounter.ActivationResult{pinned},
		}},
	})
	s.Require().NoError(err)
	entries = s.storyEntries(enc, castBard, out.Seqs)
	s.Contains(string(entries[2].Payload), `"moved":0`, "pushed nowhere is a fact, not an absence")
}

// TestAMovedResultRefusesEveryFieldOutsideItsShape.
//
// The closed-shape law, applied to the new kind. A moved result is a target, a
// spell, a distance and a reason it stopped; anything else on it is a caller
// that built the wrong result and must hear so rather than watch the field be
// dropped on the floor.
func (s *RecordCastSuite) TestAMovedResultRefusesEveryFieldOutsideItsShape() {
	enc := s.scene(everyoneStanding{})

	cases := map[string]func(*encounter.ActivationResult){
		"a damage calculation": func(r *encounter.ActivationResult) {
			r.Calculation = psychicDamage().Calculation
			r.Requested = 3
		},
		"a condition address": func(r *encounter.ActivationResult) {
			r.Target = ""
			r.Address = &encounter.StatusAddress{
				MemberID:  castSkeleton,
				StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:prone"},
			}
		},
		"a damage type": func(r *encounter.ActivationResult) { r.DamageType = "thunder" },
		"a description": func(r *encounter.ActivationResult) { r.Description = "shoved" },
		"a reason":      func(r *encounter.ActivationResult) { r.Reason = "failed the save" },
		"an amount":     func(r *encounter.ActivationResult) { r.Amount = 2 },
	}
	for name, spoil := range cases {
		s.Run(name, func() {
			result := slidTwoCells()
			spoil(&result)
			_, err := enc.RecordCast(&encounter.RecordCastInput{
				Actor: castBard, Spell: thunderwave,
				Targets: []encounter.CastTargetResult{{
					Target: castSkeleton, Save: failedSave(),
					Results: []encounter.ActivationResult{result},
				}},
			})
			s.ErrorIs(err, encounter.ErrInvalidData)
		})
	}
}

// TestEveryOtherKindRefusesTheMoveFacts is the same law pointed the other way,
// and it is the half that is easy to forget. A damage result carrying a
// distance is a caller who filled in the wrong struct, and silently discarding
// the number would make a push vanish out of a story that reported it.
func (s *RecordCastSuite) TestEveryOtherKindRefusesTheMoveFacts() {
	enc := s.scene(everyoneStanding{})

	for name, spoil := range map[string]func(*encounter.ActivationResult){
		"a distance": func(r *encounter.ActivationResult) { r.Moved = 2 },
		"a stopped-by": func(r *encounter.ActivationResult) {
			r.StoppedBy = "is blocked by dnd5e:props:pillar"
		},
	} {
		s.Run(name, func() {
			result := psychicDamage()
			spoil(&result)
			_, err := enc.RecordCast(&encounter.RecordCastInput{
				Actor: castBard, Spell: thunderwave,
				Targets: []encounter.CastTargetResult{{
					Target: castSkeleton, Save: failedSave(),
					Results: []encounter.ActivationResult{result},
				}},
			})
			s.ErrorIs(err, encounter.ErrInvalidData)
		})
	}
}

// TestAMovedResultRequiresTheSpellThatMovedThem.
//
// Same law as healing's and damage's identity: a creature that was pushed was
// pushed by SOMETHING, and a result that cannot say what is the shove the
// directive's own beat cause exists to prevent, arriving one layer up.
func (s *RecordCastSuite) TestAMovedResultRequiresTheSpellThatMovedThem() {
	enc := s.scene(everyoneStanding{})

	for _, strip := range []func(*encounter.ActivationResult){
		func(r *encounter.ActivationResult) { r.Ref = "" },
		func(r *encounter.ActivationResult) { r.Name = "" },
		func(r *encounter.ActivationResult) { r.Target = "" },
	} {
		result := slidTwoCells()
		strip(&result)
		_, err := enc.RecordCast(&encounter.RecordCastInput{
			Actor: castBard, Spell: thunderwave,
			Targets: []encounter.CastTargetResult{{
				Target: castSkeleton, Save: failedSave(),
				Results: []encounter.ActivationResult{result},
			}},
		})
		s.Require().Error(err)
	}
}

func (s *RecordCastSuite) TestAttackCastRecordsRollBeforeLightAndReplays() {
	enc := s.scene(everyoneStanding{})
	spell := encounter.SpellIdentity{Ref: "dnd5e:spells:guiding-bolt", Name: "Guiding Bolt"}
	attack := &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: castBard, Targets: []encounter.MemberID{castSkeleton},
		Attack:      &encounter.AttackIdentity{Ref: spell.Ref, Name: spell.Name, DamageType: "radiant"},
		Values:      map[encounter.OutcomeValue]int{encounter.ValueRoll: 17, encounter.ValueTotal: 22, encounter.ValueAgainst: 13, encounter.ValueAmount: 8},
		Calculation: attackCalculation(17, 5, 0),
	}
	input := &encounter.RecordCastInput{Actor: castBard, Spell: spell, Targets: []encounter.CastTargetResult{{Target: castSkeleton, Attack: attack,
		Results: []encounter.ActivationResult{{Kind: encounter.ResultStatusGiven, Name: "Guiding Bolt", Address: &encounter.StatusAddress{MemberID: castSkeleton, StatusKey: encounter.StatusKey{StatusRef: "dnd5e:conditions:guiding_bolt", Link: string(castBard)}}}},
	}}}
	beforeSeq, err := enc.NextStorySeq()
	s.Require().NoError(err)
	attack.Actor = castFighter
	_, err = enc.RecordCast(input)
	s.Error(err)
	afterSeq, seqErr := enc.NextStorySeq()
	s.Require().NoError(seqErr)
	s.Equal(beforeSeq, afterSeq, "invalid attack leaves no partial cast")
	attack.Actor = castBard
	out, err := enc.RecordCast(input)
	s.Require().NoError(err)
	before := s.storyEntries(enc, castBard, out.Seqs)
	s.Equal([]string{encounter.BeatCast, "struck", "status-given"}, s.beatNames(before))
	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data,
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	s.Equal(before, s.storyEntries(loaded, castBard, out.Seqs))
	attack.Kind = encounter.OutcomeMissed
	input.Targets[0].Results = nil
	delete(attack.Values, encounter.ValueAmount)
	out, err = loaded.RecordCast(input)
	s.Require().NoError(err)
	s.Equal([]string{encounter.BeatCast, "missed"}, s.beatNames(s.storyEntries(loaded, castBard, out.Seqs)))
}
