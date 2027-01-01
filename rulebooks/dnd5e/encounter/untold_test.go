// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// untold_test.go is A TARGET THE CASTER CANNOT PERCEIVE (Kirk's ruling 22a,
// 2027-01-01, rpg-project#1949; the first slice of rpg-toolkit#940): the
// deed lands and the telling leaves it out. An untold target's faction turns
// and its mind holds the attack exactly as any target's; the cast beat every
// watcher is told neither names nor counts it, its own save and results are
// told to it alone, and the record keeps them.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/deed"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const utGhouls = "ghouls"

var (
	utGhoul = core.EntityID("ghoul")
	utScout = core.EntityID("scout")
	utBurst = encounter.SpellIdentity{Ref: "dnd5e:spells:word-of-radiance", Name: "Word of Radiance"}
)

type UntoldSuite struct{ suite.Suite }

func TestUntoldSuite(t *testing.T) { suite.Run(t, new(UntoldSuite)) }

// yard opens the plain yard: alice casting, bob watching, a scout of a
// neutral goblin camp and a ghoul whose stance toward the party is ghouls.
func (s *UntoldSuite) yard(ghouls encounter.Stance) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:   openAir(),
			Regions:  []encounter.RegionInput{rectRegion("yard", 0, 0, 8, 8)},
			Factions: []encounter.FactionInput{{ID: bwGoblins}, {ID: utGhouls}},
			Dispositions: []encounter.DispositionInput{
				{Between: [2]encounter.FactionID{bwGoblins, encounter.FactionParty}, Stance: encounter.StanceNeutral},
				{Between: [2]encounter.FactionID{utGhouls, encounter.FactionParty}, Stance: ghouls},
			},
		},
		Members: []encounter.MemberInput{
			player(alice, 0, 1), player(bob, 0, 2),
			monster(utScout, bwGoblins, 4, 3), monster(utGhoul, utGhouls, 4, 1),
		},
		Endings:   []encounter.EndingInput{withdrawn()},
		Retention: encounter.RetentionUnbounded,
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: &downList{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			CheckResolver: findsNothing{},
			Witness:       nobodyPerceives{},
			Actors:        encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	return enc
}

// caught is target's failed Constitution save and the radiant damage it let
// through, told or not.
func caught(target core.EntityID, untold bool) encounter.CastTargetResult {
	return encounter.CastTargetResult{
		Target: target, Untold: untold,
		Save: &encounter.CastSave{
			Saver: target, Ability: "constitution", Roll: 4, Total: 5, DC: 13,
			Calculation: saveCalculation(utBurst, "constitution", 4, 5),
		},
		Results: []encounter.ActivationResult{{
			Kind: encounter.ResultDamageApplied, Target: target, Ref: utBurst.Ref, Name: utBurst.Name,
			Amount: 4, Requested: 4, Before: 9, After: 5, DamageType: "radiant",
			Calculation: &encounter.RollCalculation{
				Components: []encounter.RollComponent{{
					Source: encounter.RollSource{Ref: utBurst.Ref, Name: utBurst.Name, SourceID: string(alice)},
					Dice: &encounter.DiceTrace{
						Notation: "1d6", DieSize: 6, OriginalRolls: []int{4}, FinalRolls: []int{4}, Subtotal: 4,
					},
				}},
				Total: 4,
			},
		}},
	}
}

// cast records alice's Word of Radiance on targets.
func (s *UntoldSuite) cast(enc *encounter.Encounter, targets ...encounter.CastTargetResult) *encounter.RecordCastOutput {
	out, err := enc.RecordCast(&encounter.RecordCastInput{Actor: alice, Spell: utBurst, Targets: targets})
	s.Require().NoError(err)
	return out
}

// told is who's entries among seqs, as that member is told them.
func (s *UntoldSuite) told(enc *encounter.Encounter, who core.EntityID, seqs []uint64) []record.Entry {
	story, err := enc.Story(&encounter.StoryInput{Audience: who})
	s.Require().NoError(err)
	want := make(map[uint64]bool, len(seqs))
	for _, seq := range seqs {
		want[seq] = true
	}
	var out []record.Entry
	for _, entry := range story {
		if want[entry.Seq] {
			entry.ID = "" // a fresh id per append; every other field is the telling
			out = append(out, entry)
		}
	}
	return out
}

// names is whether any of entries names id anywhere in its payload.
func (s *UntoldSuite) names(entries []record.Entry, id core.EntityID) bool {
	for _, entry := range entries {
		var anything any
		s.Require().NoError(json.Unmarshal(entry.Payload, &anything))
		if mentions(anything, string(id)) {
			return true
		}
	}
	return false
}

func mentions(v any, id string) bool {
	switch v := v.(type) {
	case string:
		return v == id
	case []any:
		for _, x := range v {
			if mentions(x, id) {
				return true
			}
		}
	case map[string]any:
		for _, x := range v {
			if mentions(x, id) {
				return true
			}
		}
	}
	return false
}

// castBeat is the one cast beat among entries.
func (s *UntoldSuite) castBeat(entries []record.Entry) map[string]any {
	for _, entry := range entries {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == encounter.BeatCast {
			return beat
		}
	}
	s.Fail("no cast beat")
	return nil
}

// (1) A hidden neutral ghoul caught by a hostile cast turns hostile to the
// caster and holds the attack, and no watcher is told of it by the cast.
func (s *UntoldSuite) TestTheDeedLandsAndTheCastTellsNobody() {
	enc := s.yard(encounter.StanceNeutral)
	out := s.cast(enc, caught(utGhoul, true))

	s.Run("its faction turned on the caster", func() {
		stance, err := enc.Stance(utGhouls, encounter.FactionParty)
		s.Require().NoError(err)
		s.Equal(encounter.StanceHostile, stance)
	})
	s.Run("its own mind holds the attack", func() {
		held, ok := untoldHolding(s, enc, utGhoul, deed.Subject(alice, encounter.DeedAttack))
		s.Require().True(ok)
		saw, err := deed.Decode(held.Payload)
		s.Require().NoError(err)
		s.Equal(utGhoul, saw.Target)
	})
	s.Run("no watcher holds a deed naming it", func() {
		for _, who := range []core.EntityID{alice, bob, utScout} {
			_, ok := untoldHolding(s, enc, who, deed.Subject(alice, encounter.DeedAttack))
			s.False(ok, "%s holds no attack deed of this cast", who)
		}
	})
	s.Run("no watcher's telling of the cast names or counts it", func() {
		for _, who := range []core.EntityID{alice, bob, utScout} {
			entries := s.told(enc, who, out.Seqs)
			s.Len(entries, 1, "%s is told the cast beat alone", who)
			s.False(s.names(entries, utGhoul), who)
			s.NotContains(s.castBeat(entries), "targets", "an empty list is left out, as a cast that caught nobody is")
		}
	})
	s.Run("its own train is told to it, and kept", func() {
		entries := s.told(enc, utGhoul, out.Seqs)
		s.Require().Len(entries, 3, "the cast beat, its save and its damage")
		for _, entry := range entries[1:] {
			s.Equal([]core.EntityID{utGhoul}, entry.Audience, "told to it alone")
		}
		s.Len(out.Seqs, 3, "the record keeps every beat")
	})
}

// (2) A cast with one told and one untold target reads, to every watcher,
// exactly as a cast with only the told one: same entries, same seqs, same
// payloads, same audiences.
func (s *UntoldSuite) TestOneUntoldTargetReadsAsIfItWereNotThere() {
	withGhoul := s.yard(encounter.StanceHostile)
	a := s.cast(withGhoul, caught(utGhoul, true), caught(utScout, false))
	scoutOnly := s.yard(encounter.StanceHostile)
	b := s.cast(scoutOnly, caught(utScout, false))

	for _, who := range []core.EntityID{alice, bob, utScout} {
		s.Equal(s.told(scoutOnly, who, b.Seqs), s.told(withGhoul, who, a.Seqs), who)
	}
}

// (3) Every target untold: what is told is the cast alone, naming nobody, as
// a cast that caught nothing is told. The caster still cast.
func (s *UntoldSuite) TestEveryTargetUntoldTellsACastThatCaughtNobody() {
	enc := s.yard(encounter.StanceHostile)
	out := s.cast(enc, caught(utGhoul, true), caught(utScout, true))
	nobody := s.yard(encounter.StanceHostile)
	empty := s.cast(nobody)
	for _, who := range []core.EntityID{alice, bob} {
		s.Equal(s.told(nobody, who, empty.Seqs), s.told(enc, who, out.Seqs), who)
	}
}

// (4) The untold target itself: told its own save and damage, which name
// the caster and the spell, and nothing of the other targets' trains.
func (s *UntoldSuite) TestTheUntoldTargetIsToldItsOwnTrainOnly() {
	enc := s.yard(encounter.StanceHostile)
	out := s.cast(enc, caught(utGhoul, true), caught(utScout, false))
	entries := s.told(enc, utGhoul, out.Seqs)
	s.Require().Len(entries, 5, "the cast beat, the scout's save and damage, its own save and damage")
	var kinds []string
	for _, entry := range entries {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		kinds = append(kinds, beat["beat"].(string))
	}
	s.Equal([]string{encounter.BeatCast, encounter.BeatSaved, encounter.BeatActivationResult,
		encounter.BeatSaved, encounter.BeatActivationResult}, kinds, "its own train last")
	s.Equal([]any{string(utScout)}, s.castBeat(entries)["targets"], "the cast beat it is told names the told target only")
}

// (6) The record keeps the truth: an untold beat is a telling, not a
// deletion. It is saved and loads as it was.
func (s *UntoldSuite) TestTheRecordKeepsTheUntoldTrainAcrossALoad() {
	enc := s.yard(encounter.StanceHostile)
	out := s.cast(enc, caught(utGhoul, true))
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: enc.ToData(),
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: &downList{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			CheckResolver: findsNothing{},
			Witness:       nobodyPerceives{},
			Actors:        encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	s.Equal(s.told(enc, utGhoul, out.Seqs), s.told(loaded, utGhoul, out.Seqs))
	s.Equal(s.told(enc, bob, out.Seqs), s.told(loaded, bob, out.Seqs))
	s.Len(s.told(loaded, utGhoul, out.Seqs), 3)
}

// An untold target is one the caster did not aim at: an attack roll, a miss
// or a ward is the caster's own roll against it, told to her, and is refused
// with untold before anything is appended.
func (s *UntoldSuite) TestUntoldIsOnlyForASaveOrAResult() {
	enc := s.yard(encounter.StanceHostile)
	n := storyLen(s.T(), enc, bob)
	for name, target := range map[string]encounter.CastTargetResult{
		"missed": {Target: utGhoul, Untold: true, Missed: true},
		"warded": {Target: utGhoul, Untold: true, Warded: &encounter.WardedDetail{}},
		"attack": {Target: utGhoul, Untold: true, Attack: &encounter.RecordInput{Kind: encounter.OutcomeMissed, Actor: alice}},
	} {
		_, err := enc.RecordCast(&encounter.RecordCastInput{Actor: alice, Spell: utBurst, Targets: []encounter.CastTargetResult{target}})
		s.Require().ErrorIs(err, encounter.ErrInvalidData, name)
		s.Contains(err.Error(), "an untold target carries only a save and results", name)
	}
	s.Equal(n, storyLen(s.T(), enc, bob), "nothing appended")
}

// untoldHolding is observer's holding of subject, from its own view.
func untoldHolding(s *UntoldSuite, enc *encounter.Encounter, observer, subject core.EntityID) (perception.Holding, bool) {
	holdings, err := enc.View(&encounter.ViewInput{Member: observer})
	s.Require().NoError(err)
	for _, h := range holdings {
		if h.Subject == subject {
			return h, true
		}
	}
	return perception.Holding{}, false
}

// (7) A told target's deed is exactly as before: every witness holds it,
// the caster included.
func (s *UntoldSuite) TestAToldTargetsDeedLandsOnEveryWitness() {
	enc := s.yard(encounter.StanceHostile)
	s.cast(enc, caught(utScout, false))
	for _, who := range []core.EntityID{alice, bob, utScout, utGhoul} {
		held, ok := untoldHolding(s, enc, who, deed.Subject(alice, encounter.DeedAttack))
		s.Require().True(ok, who)
		saw, err := deed.Decode(held.Payload)
		s.Require().NoError(err)
		s.Equal(utScout, saw.Target, who)
	}
}
