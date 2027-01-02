// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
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
	live := s.camp([]string{singingBardID, shortResterID}, nil)

	sung, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard, Live: live,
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
		Roller: &sequenceRoller{pair: []int{6, 3}}, Voices: heard, Live: live,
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

// Door: ShortRest. A hearer who does not rest now holds the song, and the
// song's hour is handed to the host on the rest's output: a count of 600
// rounds under the song's link, begun for the hearer. The bard's own song,
// begun, paid and ended in her rest, hands out only its clearing: a later
// clear drops the begin of its count ([NetRoundCounts]).
func (s *SongOfRestTestSuite) TestAHearerWhoDoesNotRestHasTheSongsHourHandedOut() {
	heard := &voices{hearers: map[string][]string{singingBardID: {singingBardID, shortResterID}}}
	sung, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: s.bard(), HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard,
		Live:   s.camp([]string{singingBardID, shortResterID}, nil),
		Others: []Participant{{Character: (&ShortRestTestSuite{}).rester()}},
	})
	s.Require().NoError(err)
	s.Contains(sung.StatusRoundCountChanges, StatusRoundCountChange{
		Member: shortResterID, ApplicationID: "song_of_rest", CountName: "song of rest", Rounds: 600,
	}, "the ally's song starts its hour")
	var bards []StatusRoundCountChange
	for _, c := range sung.StatusRoundCountChanges {
		if c.Member == singingBardID {
			bards = append(bards, c)
		}
	}
	s.Equal([]StatusRoundCountChange{
		{Member: singingBardID, ApplicationID: "song_of_rest", CountName: "song of rest", Cleared: true},
	}, bards, "her own spent song asks for no count, only its clearing")
}

// heldRestSong is a song the bard gave, held under its link.
func heldRestSong() status.Data {
	return status.Data{ID: status.RestSongID, Link: "song_of_rest",
		With: map[string]any{"die": "1d6", status.GiverHole: singingBardID}}
}

// Door: LongRest. A song still held when its holder long rests ends,
// rested, and its hour is cleared on the rest's output, in the same shape
// a Resolve hands out.
func (s *SongOfRestTestSuite) TestALongRestEndsAHeldSongAndClearsItsHour() {
	ally := (&ShortRestTestSuite{}).rester()
	ally.Statuses = []status.Data{heldRestSong()}
	out, err := LongRest(s.ctx, &LongRestInput{
		Game: rulebookGame(), Character: ally, Others: []Participant{{Character: s.bard()}},
	})
	s.Require().NoError(err)
	_, still := heldSong(out.Character)
	s.False(still, "the song ends on a long rest")
	s.Contains(out.StatusRoundCountChanges, StatusRoundCountChange{
		Member: shortResterID, ApplicationID: "song_of_rest", CountName: "song of rest", Cleared: true,
	})
}

// longHumShape is a status that would give to the rest's hearers at a
// long rest: no status does, and the long rest is heard with no hearers.
const longHumShape = `{"long_hum": {"title": "Long Hum", "again": "ignore", "effects": [
  {"on": ["long_rest"], "do": [{"kind": "apply", "status": "hummed", "to": "hearers"}]}]},
 "hummed": {"title": "Hummed", "again": "ignore", "effects": []}}`

// Door: LongRest. A long rest asks no encounter who hears: a step giving
// to its hearers is refused in words, never given to nobody.
func (s *SongOfRestTestSuite) TestALongRestHasNoHearers() {
	shapes := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(longHumShape), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	rester := (&ShortRestTestSuite{}).rester()
	rester.Statuses = []status.Data{{ID: "long_hum"}}
	out, err := LongRest(s.ctx, &LongRestInput{Game: game, Character: rester})
	s.Require().ErrorIs(err, ErrBadStep)
	s.ErrorContains(err, `long_hum names "hearers", who is not here`)
	s.Nil(out)
}

// waryShape is a status whose short-rest step depends on a fact the rest
// does not carry: it cannot answer the rest.
const waryShape = `{"wary_hum": {"title": "Wary Hum", "again": "ignore", "effects": [
  {"on": ["short_rest"], "when": [{"seen": ["yes"]}], "do": [{"kind": "apply", "status": "hummed", "to": "hearers"}]}]},
 "hummed": {"title": "Hummed", "again": "ignore", "effects": []}}`

// Door: GivesAtShortRest. The read a host sorts its resters by: a level-2
// bard gives at her short rest; a fighter does not; a status that gives to
// its holder alone does not; a status that cannot answer the rest is the
// error, in words; no record and no game are refused.
func (s *SongOfRestTestSuite) TestGivesAtShortRestNamesTheSingers() {
	gives, err := GivesAtShortRest(s.ctx, rulebookGame(), s.bard())
	s.Require().NoError(err)
	s.True(gives, "a level-2 bard sings at her short rest")

	gives, err = GivesAtShortRest(s.ctx, rulebookGame(), (&ShortRestTestSuite{}).rester())
	s.Require().NoError(err)
	s.False(gives, "a fighter does not")

	hums := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(hummingShape), &hums))
	game, err := shapesGame(hums, nil)
	s.Require().NoError(err)
	humming := (&ShortRestTestSuite{}).rester()
	humming.Statuses = []status.Data{{ID: "humming"}}
	gives, err = GivesAtShortRest(s.ctx, game, humming)
	s.Require().NoError(err)
	s.False(gives, "a rest step naming no hearers gives to none")

	wary := map[string]json.RawMessage{}
	s.Require().NoError(json.Unmarshal([]byte(waryShape), &wary))
	game, err = shapesGame(wary, nil)
	s.Require().NoError(err)
	rester := (&ShortRestTestSuite{}).rester()
	rester.Statuses = []status.Data{{ID: "wary_hum"}}
	gives, err = GivesAtShortRest(s.ctx, game, rester)
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.ErrorContains(err, "seen is missing")
	s.False(gives)

	_, err = GivesAtShortRest(s.ctx, rulebookGame(), nil)
	s.Require().ErrorIs(err, ErrNilInput)
	_, err = GivesAtShortRest(s.ctx, nil, s.bard())
	s.Require().ErrorIs(err, ErrNoGame)
}

// Door: GivesAtShortRest then ShortRest: a party [fighter, bard] sorted
// by the read (givers first, stable) rests the bard first, and the
// fighter's rest pays her song.
func (s *SongOfRestTestSuite) TestAPartySortedByTheReadGivesEveryoneTheSong() {
	heard := &voices{hearers: map[string][]string{singingBardID: {singingBardID, shortResterID}}}
	party := []*character.Data{(&ShortRestTestSuite{}).rester(), s.bard()}
	var givers, rest []*character.Data
	for _, rec := range party {
		gives, err := GivesAtShortRest(s.ctx, rulebookGame(), rec)
		s.Require().NoError(err)
		if gives {
			givers = append(givers, rec)
		} else {
			rest = append(rest, rec)
		}
	}
	order := append(givers, rest...)
	s.Require().Equal(singingBardID, order[0].ID)

	live := s.camp([]string{singingBardID, shortResterID}, nil)
	sung, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: order[0], HitDice: 1,
		Roller: &sequenceRoller{pair: []int{5, 4}}, Voices: heard, Live: live,
		Others: []Participant{{Character: order[1]}},
	})
	s.Require().NoError(err)
	var fighter *character.Data
	for _, dirty := range sung.DirtyCharacters {
		if dirty.ID == shortResterID {
			fighter = dirty
		}
	}
	s.Require().NotNil(fighter, "the fighter holds the song before he rolls")
	rested, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: fighter, HitDice: 1,
		Roller: &sequenceRoller{pair: []int{6, 3}}, Voices: heard, Live: live,
		Others: []Participant{{Character: sung.Character}},
	})
	s.Require().NoError(err)
	s.Equal([]string{singingBardID}, songLines(rested), "the fighter, rested second, is paid the bard's song")
}

// party is a party's sheets as a host holds them between rests: each
// rest's dirty sheets replace what it held.
type party struct {
	characters map[string]*character.Data
	monsters   map[string]*monster.Data
	order      []string
	// live is the encounter the party rests in, lent to every rest.
	live LiveWorld
}

// others is every sheet but id's, as participants.
func (p *party) others(id string) []Participant {
	var out []Participant
	for _, other := range p.order {
		if other == id {
			continue
		}
		if c, ok := p.characters[other]; ok {
			out = append(out, Participant{Character: c})
		} else {
			out = append(out, Participant{Monster: p.monsters[other]})
		}
	}
	return out
}

// rest rests id with one hit die and keeps what the rest wrote back.
func (s *SongOfRestTestSuite) rest(p *party, id string, heard VoiceHearing, dice []int) *ShortRestOutput {
	out, err := ShortRest(s.ctx, &ShortRestInput{
		Game: rulebookGame(), Character: p.characters[id], HitDice: 1,
		Roller: &sequenceRoller{pair: dice}, Voices: heard, Others: p.others(id), Live: p.live,
	})
	s.Require().NoError(err)
	p.characters[id] = out.Character
	for _, dirty := range out.DirtyCharacters {
		p.characters[dirty.ID] = dirty
	}
	for _, dirty := range out.DirtyMonsters {
		p.monsters[dirty.ID] = dirty
	}
	return out
}

// songHolders is every member of p holding a song, in p's order.
func (p *party) songHolders() []string {
	var out []string
	for _, id := range p.order {
		held := p.characters[id]
		var statuses []status.Data
		if held != nil {
			statuses = held.Statuses
		} else {
			statuses = p.monsters[id].Statuses
		}
		for _, st := range statuses {
			if st.ID == status.RestSongID {
				out = append(out, id)
			}
		}
	}
	return out
}

// begun is every member a count list begins a count for, in order.
func begun(changes []StatusRoundCountChange) []string {
	var out []string
	for _, c := range changes {
		if c.Rounds > 0 {
			out = append(out, c.Member)
		}
	}
	return out
}

// Door: ShortRest, then NetRoundCounts over the party's lists. [bard,
// fighter], sorted: the bard's list begins the fighter's song, the
// fighter's later list clears it. Joined in rest order and netted, the
// party's list begins no count: nobody holds a song after both rests. Each
// list alone still begins the fighter's, which a host landing it after
// the saves would find gone.
func (s *SongOfRestTestSuite) TestThePartysListsNetToTheSongsStillHeld() {
	heard := &voices{hearers: map[string][]string{singingBardID: {singingBardID, shortResterID}}}
	p := &party{
		characters: map[string]*character.Data{singingBardID: s.bard(), shortResterID: (&ShortRestTestSuite{}).rester()},
		monsters:   map[string]*monster.Data{}, order: []string{singingBardID, shortResterID},
		live: s.camp([]string{singingBardID, shortResterID}, nil),
	}
	sung := s.rest(p, singingBardID, heard, []int{5, 4})
	s.Equal([]string{shortResterID}, begun(sung.StatusRoundCountChanges), "the bard's list begins the fighter's song")
	rested := s.rest(p, shortResterID, heard, []int{6, 3})

	joined := NetRoundCounts(append(slices.Clone(sung.StatusRoundCountChanges), rested.StatusRoundCountChanges...)...)
	s.Empty(p.songHolders(), "both songs were spent")
	s.Empty(begun(joined), "the party's netted list begins no count")
}

// Door: the same, over bard 1, bard 2 and a fighter resting in that order,
// while an idle member and a friendly guard hear and do not rest. Netted, the party's
// list begins exactly the songs still held: the idle member's, the
// guard's, and bard 1's (bard 2's song to a bard who had already rested).
func (s *SongOfRestTestSuite) TestAPartyWithTwoBardsAndListenersNetsToTheSongsStillHeld() {
	const bardTwo, idleID, guardID = "bard-two", "idle-one", "guard-1"
	everyone := []string{singingBardID, bardTwo, shortResterID, idleID, guardID}
	heard := &voices{hearers: map[string][]string{singingBardID: everyone, bardTwo: everyone}}
	second := s.bard()
	second.ID, second.Name = bardTwo, "Bard Two"
	idle := (&ShortRestTestSuite{}).rester()
	idle.ID, idle.Name = idleID, "Idle One"
	p := &party{
		characters: map[string]*character.Data{
			singingBardID: s.bard(), bardTwo: second, shortResterID: (&ShortRestTestSuite{}).rester(), idleID: idle,
		},
		monsters: map[string]*monster.Data{guardID: monsters.NewSkeleton(guardID).ToData()},
		order:    everyone,
		// The guard is a friend of the party: on the singers' side, so the
		// songs reach it (a guard of no friendly side is left out:
		// TestASongReachesOnlyTheSingersSide).
		live: s.camp([]string{singingBardID, bardTwo, shortResterID, idleID},
			map[string]encounter.FactionID{guardID: friendsCamp}),
	}
	var lists []StatusRoundCountChange
	for _, id := range []string{singingBardID, bardTwo, shortResterID} {
		lists = append(lists, s.rest(p, id, heard, []int{5, 4}).StatusRoundCountChanges...)
	}
	s.Equal([]string{singingBardID, idleID, guardID}, p.songHolders(), "who still holds a song")
	joined := NetRoundCounts(lists...)
	got := begun(joined)
	slices.Sort(got)
	want := p.songHolders()
	slices.Sort(want)
	s.Equal(want, got, "the party's netted list begins exactly the songs still held")
}
