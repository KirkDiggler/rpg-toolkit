// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SongOfRestTestSuite proves Song of Rest at the short-rest door
// ([ShortRest], rpg-toolkit#3308's hard conditions): a bard's short rest
// gives the song to everyone who hears her, herself among them, before
// anyone's hit dice are rolled, and the song ends as its holder's rest is
// finished.
type SongOfRestTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestSongOfRestSuite(t *testing.T) {
	suite.Run(t, new(SongOfRestTestSuite))
}

func (s *SongOfRestTestSuite) SetupTest() {
	s.ctx = context.Background()
}

const singingBardID = "singing-bard"

// bard is a level-2 bard with CON 14 (+2), hurt, with two hit dice left,
// holding Song of Rest.
func (s *SongOfRestTestSuite) bard() *character.Data {
	return &character.Data{
		ID: singingBardID, PlayerID: "bard-player", Name: "Singing Bard",
		Level: 2, ProficiencyBonus: 2, RaceID: races.Human, ClassID: classes.Bard,
		Levels: syntheticLevels(classes.Bard, 2, 8, 6),
		AbilityScores: shared.AbilityScores{
			abilities.STR: 8, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 16,
		},
		HitPoints: 3, MaxHitPoints: 30,
		Resources: map[coreResources.ResourceKey]character.RecoverableResourceData{
			resources.HitDice: {Current: 2, Maximum: 2},
		},
		Statuses: []status.Data{{ID: "song_of_rest"}},
	}
}

// songLines is every line of the healing named Song of Rest: the song's
// die, each with its giver.
func songLines(out *ShortRestOutput) []string {
	var got []string
	if out == nil || out.Result.Healing == nil {
		return got
	}
	for _, c := range out.Result.Healing.Components {
		if c.Source.Name == "Song of Rest" {
			got = append(got, c.Source.SourceID)
		}
	}
	return got
}

// voices is a stand-in encounter's voice read: who hears each speaker,
// and whether that can be told. asked counts the questions.
type voices struct {
	hearers map[string][]string
	unknown bool
	asked   int
}

// VoiceHearers answers from hearers.
func (v *voices) VoiceHearers(speaker encounter.MemberID) ([]encounter.MemberID, bool) {
	v.asked++
	if v.unknown {
		return nil, false
	}
	var out []encounter.MemberID
	for _, id := range v.hearers[string(speaker)] {
		out = append(out, encounter.MemberID(id))
	}
	return out, true
}

// heldSong is the rest_song rec holds, if any.
func heldSong(rec *character.Data) (status.Data, bool) {
	for _, held := range rec.Statuses {
		if held.ID == status.RestSongID {
			return held, true
		}
	}
	return status.Data{}, false
}

// Door: ShortRest. A level-2 bard resting alone sings to herself: the
// encounter hears her alone, and she heals her hit die, CON, and her own
// song's die, one line named Song of Rest sourced to her. Her song is given
// before her hit dice are rolled (else no line) and ends only after (else no
// line either): the song is gone from her record after the rest.
func (s *SongOfRestTestSuite) TestALevel2BardsShortRestSingsToHerself() {
	heard := &voices{hearers: map[string][]string{singingBardID: {singingBardID}}}
	out, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard,
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID}, songLines(out), "one song, sourced to the bard who sang it")
	s.Equal(5+2+4, out.Result.Healing.Total, "the hit die, CON, and the song's die")
	_, still := heldSong(out.Character)
	s.False(still, "the song ends as her rest is finished")
	s.Equal(1, heard.asked, "the encounter is asked once who hears her")
	s.Equal([]string{singingBardID}, songGivenTo(out), "one giving to her, though she is in the encounter's answer too")
}

// songGivenTo is every recipient of a rest_song giving out tells, in order.
func songGivenTo(out *ShortRestOutput) []string {
	var got []string
	for _, g := range out.Given {
		if g.Ref != nil && g.Ref.ID == status.RestSongID {
			got = append(got, g.RecipientID)
		}
	}
	return got
}

// Door: ShortRest. The encounter's answer may leave the bard out; she hears
// herself all the same, and the song's die is still hers.
func (s *SongOfRestTestSuite) TestTheBardHearsHerselfWhenTheEncounterLeavesHerOut() {
	out, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: &voices{},
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID}, songLines(out))
}

// Door: ShortRest. A bard's song with nobody to ask who hears her refuses
// the rest in words, before a die is rolled; so does an encounter that
// cannot tell. Guessing "the bard alone" would silently take the song from
// every ally a host forgot to wire.
func (s *SongOfRestTestSuite) TestASongWithNoOneToAskWhoHearsRefusesTheRest() {
	for name, v := range map[string]VoiceHearing{
		"no encounter":        nil,
		"encounter can't say": &voices{unknown: true},
	} {
		s.Run(name, func() {
			roller := &sequenceRoller{pair: []int{5, 4}}
			out, err := ShortRest(s.ctx, &ShortRestInput{
				Game: rulebookGame(), Character: s.bard(), HitDice: 1, Roller: roller, Voices: v,
			})
			s.Require().ErrorIs(err, ErrUnknownHearers)
			s.Contains(err.Error(), "song_of_rest gives to everyone who hears singing-bard")
			s.Nil(out)
			s.Equal([]int{5, 4}, roller.pair, "no die was rolled")
		})
	}
}

// Door: ShortRest. A rest no held status sings in never asks the encounter,
// and needs none: a fighter's rest with an encounter that cannot tell still
// rests.
func (s *SongOfRestTestSuite) TestARestWithNoSongNeverAsksWhoHears() {
	fighter := (&ShortRestTestSuite{}).rester()
	heard := &voices{unknown: true}
	out, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: fighter, HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5}}, Voices: heard,
	})
	s.Require().NoError(err)
	s.Empty(songLines(out))
	s.Zero(heard.asked)
}

// hummingShape is a status that gives, as its holder's short rest passes,
// only to its holder: a rest step that names no hearers.
const hummingShape = `{"humming": {"title": "Humming", "again": "ignore", "effects": [
  {"on": ["short_rest"], "do": [{"kind": "apply", "status": "hummed", "to": "holder"}]}]},
 "hummed": {"title": "Hummed", "again": "ignore", "effects": []}}`

// Door: ShortRest. A status that gives at the rest to its holder alone
// names no hearers, so the encounter is not asked: it gives, and the rest
// goes on with an encounter that cannot tell.
func (s *SongOfRestTestSuite) TestARestStepNamingNoHearersNeverAsksWhoHears() {
	shapes := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(hummingShape), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	fighter := (&ShortRestTestSuite{}).rester()
	fighter.Statuses = []status.Data{{ID: "humming"}}
	heard := &voices{unknown: true}

	out, err := ShortRest(s.ctx, &ShortRestInput{Game: game, Character: fighter, Voices: heard})
	s.Require().NoError(err)
	s.Zero(heard.asked)
	s.Contains(statusIDs(out.Character), "hummed", "the rest step gave to its holder")
}

// statusIDs is every status id rec holds, in order.
func statusIDs(rec *character.Data) []string {
	var ids []string
	for _, held := range rec.Statuses {
		ids = append(ids, held.ID)
	}
	return ids
}

// Door: ShortRest, twice: the party's rest, the bard first. Her rest gives
// the song to her ally too (the ally's sheet comes back dirty holding it,
// sourced to her); her own song pays and ends. The shared link
// "song_of_rest" does not tie the ally's song to hers: when hers ends the
// ally's is still held, and the ally's own rest later pays it, a line
// sourced to the bard, and then ends it.
func (s *SongOfRestTestSuite) TestTheBardsSongEndingLeavesHerAllysSongToPay() {
	heard := &voices{hearers: map[string][]string{singingBardID: {singingBardID, shortResterID}}}
	ally := (&ShortRestTestSuite{}).rester()

	sung, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard,
		Others: []Participant{{Character: ally}},
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID}, songLines(sung), "her own song paid on her roll")
	s.Equal([]string{singingBardID, shortResterID}, songGivenTo(sung), "the song went to her and to her ally")
	_, still := heldSong(sung.Character)
	s.False(still, "her song ended with her rest")

	var allyAfter *character.Data
	for _, dirty := range sung.DirtyCharacters {
		if dirty.ID == shortResterID {
			allyAfter = dirty
		}
	}
	s.Require().NotNil(allyAfter, "the ally's sheet changed: it holds the song")
	song, held := heldSong(allyAfter)
	s.Require().True(held, "her song ending did not end her ally's")
	s.Equal(singingBardID, song.With[status.GiverHole], "the ally's song is the bard's")

	rested, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: allyAfter, HitDice: 1,
		Roller: &sequenceRoller{pair: []int{6, 3}}, Voices: heard,
		Others: []Participant{{Character: sung.Character}},
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID}, songLines(rested), "the ally's song pays, sourced to the bard")
	s.Equal(6+2+3, rested.Result.Healing.Total)
	_, still = heldSong(rested.Character)
	s.False(still, "the ally's song ends with the ally's rest")
}

// Door: ShortRest. A hearer neither handed in nor named not handed in
// refuses the rest, naming the song and who is missing; one named not
// handed in (a seated monster with no sheet) holds nothing and is passed
// over.
func (s *SongOfRestTestSuite) TestAHearerNotHandedInRefusesUnlessNamed() {
	heard := &voices{hearers: map[string][]string{singingBardID: {singingBardID, "goblin-1"}}}

	out, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard,
	})
	var missing *HolderNotHandedInError
	s.Require().ErrorAs(err, &missing)
	s.Equal([]string{"goblin-1"}, missing.Missing)
	s.Equal("song_of_rest", missing.Status)
	s.Nil(out)

	out, err = ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard,
		NotHandedIn: []HolderNotHandedIn{{ID: "goblin-1", Reason: NotHandedInNoSheet}},
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID}, songLines(out))
}
