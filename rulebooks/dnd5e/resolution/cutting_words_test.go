// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// cutting_words_test.go is the after-the-roll moment a bystander hears
// (rpg-toolkit#3312, rpg-project#1949): other_rolled, raised after an
// attack's d20 beside the roller's own rolled, through the strike door.
// The hero strikes the ally; two Lore bards of a camp hostile to the party
// stand by; a summon the encounter does not place is a creature whose
// stance, sight and distance the world cannot give.

const (
	// loreOneID and loreTwoID are the camp's two Lore bards.
	loreOneID = "lore-1"
	loreTwoID = "lore-2"
	// summonID is a creature resolution holds a sheet of and the
	// encounter does not place: nothing the world answers reaches it.
	summonID = "summon"
	// loreCamp is the bards' faction: hostile to the party.
	loreCamp encounter.FactionID = "lore"
)

// guardianSite is a bystander's status narrowed by the stance the strike
// carries on other_attacked (Protection's fact, and no other), imposing
// disadvantage on the attack: a summon the encounter does not place has
// no stance to anyone, so it cannot answer.
const guardianSite = `"guardian": {"again": "replace", "effects": [
    {"on": ["other_attacked"], "when": [{"target_ally": ["yes"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]},
  "hushed": {"again": "replace", "ends": [{"on": ["other_rolled"], "why": "expired"}]},
  "vigil": {"again": "replace", "ends": [{"name": "vigil", "on": ["other_rolled"], "unless": ["other_attacked"], "why": "expired"}]},
  `

// CuttingWordsTestSuite drives other_rolled through the strike door.
type CuttingWordsTestSuite struct {
	strikeScenes
	// pos moves a bard from where the scene stands it.
	pos map[string]spatial.Position
	// deaf wraps the world so no roller hears anyone (known no).
	deaf bool
	// blind wraps the world so the first bard cannot see the hero, while
	// the hero still sees it (known no, one way).
	blind bool
	// neutral declares the lore camp neutral to the party.
	neutral bool
	// partyBards stands the two bards in the party, allies of the hero.
	partyBards bool
	// heard is every (listener, speaker) the voice read was asked.
	heard [][2]string
	// asked counts the world's reads by name: stance, sight and voice.
	asked map[string]int
}

func TestCuttingWordsSuite(t *testing.T) {
	suite.Run(t, new(CuttingWordsTestSuite))
}

func (s *CuttingWordsTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, guardianSite+`"watchful":`, 1))
	s.pos = map[string]spatial.Position{}
	s.deaf, s.blind, s.neutral, s.partyBards = false, false, false, false
	s.heard = nil
	s.asked = map[string]int{}
}

// capabilities are the scene's: sheets that answer, so the encounter's
// voice read can be worked out.
func (s *CuttingWordsTestSuite) capabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
		Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
		Sheets: standStillSheets{}, Roller: s.roller, Actors: Actors,
	}
}

// room is the hero (1,1) and the ally (1,2) of the party, the two bards
// at (3,1) and (4,1) unless moved, and the summon unplaced.
func (s *CuttingWordsTestSuite) room() encounter.EncounterData {
	at := func(id string, x, y float64) spatial.Position {
		if p, ok := s.pos[id]; ok {
			return p
		}
		return spatial.Position{X: x, Y: y}
	}
	camp, bard := loreCamp, encounter.KindMonster
	if s.partyBards {
		camp, bard = "", encounter.KindPlayer
	}
	caps := s.capabilities()
	caps.Roller = nil
	caps.Actors = encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room-1", 0, 20, 4)},
			Factions:     []encounter.FactionInput{{ID: loreCamp}},
			Dispositions: s.dispositions(),
		},
		Members: []encounter.MemberInput{
			{ID: heroID, Kind: encounter.KindPlayer, Position: at(heroID, 1, 1)},
			{ID: allyID, Kind: encounter.KindPlayer, Position: at(allyID, 1, 2)},
			{ID: loreOneID, Kind: bard, Faction: camp, Position: at(loreOneID, 3, 1)},
			{ID: loreTwoID, Kind: bard, Faction: camp, Position: at(loreTwoID, 4, 1)},
		},
		Endings:      []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: caps,
	})
	s.Require().NoError(err)
	return enc.ToData()
}

// dispositions are the room's declared stances: the lore camp neutral to
// the party when neutral is set, else none (the default, hostile).
func (s *CuttingWordsTestSuite) dispositions() []encounter.DispositionInput {
	if !s.neutral {
		return nil
	}
	return []encounter.DispositionInput{{Between: [2]encounter.FactionID{loreCamp, encounter.FactionParty}, Stance: encounter.StanceNeutral}}
}

// voiceWorld is the scene's encounter, lent, with its voice read watched:
// every ask is kept, and when deaf it answers a known no.
type voiceWorld struct {
	LiveWorld
	s *CuttingWordsTestSuite
}

// HearsVoiceOf keeps the ask and answers the encounter's, or no when deaf.
func (w *voiceWorld) HearsVoiceOf(listener, speaker encounter.MemberID) (bool, bool) {
	w.s.heard = append(w.s.heard, [2]string{string(listener), string(speaker)})
	w.s.asked["HearsVoiceOf"]++
	if w.s.deaf {
		return false, true
	}
	return w.LiveWorld.HearsVoiceOf(listener, speaker)
}

// SeesWithin is the encounter's sight, less the first bard's of the hero
// when blind.
func (w *voiceWorld) SeesWithin(observer, subject encounter.MemberID, rangeFeet int) (bool, bool) {
	w.s.asked["SeesWithin"]++
	if w.s.blind && observer == loreOneID && subject == heroID {
		return false, true
	}
	return w.LiveWorld.SeesWithin(observer, subject, rangeFeet)
}

// StanceBetween is the encounter's stance, counted.
func (w *voiceWorld) StanceBetween(a, b encounter.MemberID) (encounter.Stance, error) {
	w.s.asked["StanceBetween"]++
	return w.LiveWorld.StanceBetween(a, b)
}

// VoiceHearers is the encounter's, counted.
func (w *voiceWorld) VoiceHearers(speaker encounter.MemberID) ([]encounter.MemberID, bool) {
	w.s.asked["VoiceHearers"]++
	return w.LiveWorld.VoiceHearers(speaker)
}

// resolveOver resolves machine over cast in the lent room.
func (s *CuttingWordsTestSuite) resolveOver(machine Machine, cast ...Participant) (*Output, error) {
	caps := s.capabilities()
	live, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: s.room(), Capabilities: caps})
	s.Require().NoError(err)
	return s.recordable(Resolve(s.ctx, &Input{
		Live: &voiceWorld{LiveWorld: live, s: s}, Participants: cast, Machine: machine, Game: s.game, Capabilities: caps,
	}))
}

// lore is id as a level-3 College of Lore bard holding Cutting Words, a
// reaction to spend and uses Bardic Inspiration uses, holding held too.
func (s *CuttingWordsTestSuite) lore(id string, uses int, held ...status.Data) Participant {
	p := s.reacting(id, append([]status.Data{{ID: "cutting_words"}}, held...)...)
	p.Character.ClassID = classes.Bard
	p.Character.Level, p.Character.Levels = 3, syntheticLevels(classes.Bard, 3, 8, 5)
	return pooled(p, resources.Inspiration, uses)
}

// cast is the hero (holding hero), the ally, and the bards given.
func (s *CuttingWordsTestSuite) cast(hero []status.Data, bards ...Participant) []Participant {
	return append([]Participant{s.member(heroID, hero...), s.member(allyID)}, bards...)
}

// strikeWith is the hero's dagger at the ally, chosen by chooser (nil
// pauses at an offer).
func (s *CuttingWordsTestSuite) strikeWith(chooser StatusChooser) *StrikeInput {
	in := s.strike()
	in.Chooser = chooser
	return in
}

// audiences is who each ask was put to, in order.
func audiences(asks []Ask) []string {
	out := []string{}
	for _, a := range asks {
		out = append(out, a.Audience)
	}
	return out
}

// subtracted is calc's subtracted dice as source id → subtotal.
func subtracted(calc *dnd5eEvents.RollCalculation) map[string]int {
	out := map[string]int{}
	if calc == nil {
		return out
	}
	for _, c := range calc.Components {
		if c.SubtractDice && c.Dice != nil {
			out[c.Source.SourceID+" "+c.Source.Name] += c.Dice.Subtotal
		}
	}
	return out
}

// plainTotal is the hero's dagger on face with no bystander holding
// anything: the total a cut is measured from.
func (s *CuttingWordsTestSuite) plainTotal(face int) int {
	s.roll(face, 3)
	out, err := s.resolveOver(NewStrike(s.strikeWith(takeEveryOffer{})), s.cast(nil, s.member(loreOneID))...)
	s.Require().NoError(err)
	return s.outcomeOf(out).Total
}

// TestABystanderThatCannotAnswerIsRefusedAloneAndTheStrikeGoesOn is hard
// condition 1 (door: the strike). The summon, placed nowhere the encounter
// knows, has no stance to anyone: its Guardian (other_attacked, narrowed
// by target_ally) and its Cutting Words (other_rolled, narrowed by
// roller_ally, seen, within_60ft, holder_heard) cannot answer. Each is
// refused for the summon alone, told on the output in the status's words,
// naming no creature; the hero's strike is rolled and settled, and the
// placed bard beside it is still asked and cuts. Catches: a bystander's
// Depends failing the roller's whole action (as other_attacked did).
func (s *CuttingWordsTestSuite) TestABystanderThatCannotAnswerIsRefusedAloneAndTheStrikeGoesOn() {
	plain := s.plainTotal(8)
	rec := &askRecorder{}
	summon := s.lore(summonID, 1, status.Data{ID: "guardian"})
	s.roll(8, 4)
	out, err := s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(nil, s.lore(loreOneID, 1), summon)...)
	s.Require().NoError(err, "a bystander that cannot answer never fails the strike")
	o := s.outcomeOf(out)
	s.Equal(8, o.Roll)
	s.Equal(plain-4, o.Total, "the placed bard's cut still lands")
	s.Equal([]string{loreOneID}, audiences(rec.asks), "the summon is asked nothing")

	refused := map[string]RefusedStep{}
	for _, r := range out.Refused {
		s.Equal(summonID, r.Holder, "only the summon's firing is refused")
		refused[r.Status] = r
	}
	s.Require().Contains(refused, "guardian")
	s.Equal("Depends on whether the target is your ally", refused["guardian"].Why)
	s.Require().Contains(refused, "cutting_words")
	s.True(strings.HasPrefix(refused["cutting_words"].Why, "Depends on "), refused["cutting_words"].Why)
	for _, r := range out.Refused {
		for _, id := range []string{heroID, allyID, loreOneID} {
			s.NotContains(r.Words(), id, "the words name no creature")
		}
	}
	s.Equal(-1, reactionsOf(out, summonID), "the summon's sheet is not touched")
}

// TestCuttingWordsSubtractsItsDieBeforeTheOutcome (door: the strike): the
// hero's 8 (+5) would hit the ally's 12; the bard, asked after the roll
// with its face only, takes, and its 1d6 (a 4) is subtracted before the
// outcome: 9 misses. The calculation names the die subtracted and whose;
// the bard's reaction and use are spent. Catches: other_rolled not raised;
// a yes not reaching the ROLLER's roll; the ask showing the total.
func (s *CuttingWordsTestSuite) TestCuttingWordsSubtractsItsDieBeforeTheOutcome() {
	plain := s.plainTotal(8)
	rec := &askRecorder{}
	s.roll(8, 4)
	out, err := s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(nil, s.lore(loreOneID, 1))...)
	s.Require().NoError(err)
	o := s.outcomeOf(out)
	s.Equal(plain-4, o.Total)
	s.False(o.Hit, "9 misses 12: decided after the cut")
	s.Equal(map[string]int{loreOneID + " Cutting Words": 4}, subtracted(o.Calculation), "the record names what was subtracted and by whom")

	s.Require().Equal([]string{loreOneID}, audiences(rec.asks))
	ask := rec.asks[0]
	s.True(ask.FaceOnly, "an ask on another creature's roll")
	s.Equal(8, ask.Roll, "the d20's face")
	s.Zero(ask.Total, "never the total")
	s.Nil(ask.Calculation, "nor the arithmetic behind it")
	s.Equal(0, reactionsOf(out, loreOneID), "the reaction is spent")
	s.Equal(0, poolLeft(out, loreOneID, resources.Inspiration), "and a use")
}

// TestASecondOfferIsPutWhetherTheRollPassesOrFails is hard condition 2
// (door: the strike). The hero holds Bardic Inspiration; two Lore bards
// stand by. On a 19 (a hit before anything) and on a 2 (a miss), the same
// three asks are put, in the same order: the roller's own, then each bard,
// whose asks show the face and nothing of the total. Catches: a stop rule
// skipping an offer once the roll passes, which would tell the bard the
// outcome by the offer's absence.
func (s *CuttingWordsTestSuite) TestASecondOfferIsPutWhetherTheRollPassesOrFails() {
	inspired := []status.Data{{ID: "inspired", With: map[string]any{"die": "1d6"}}}
	for _, face := range []int{19, 2} {
		rec := &askRecorder{}
		s.roll(face, 1, 1, 1, 3)
		out, err := s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(inspired, s.lore(loreOneID, 1), s.lore(loreTwoID, 1))...)
		s.Require().NoError(err, "face %d", face)
		s.Equal([]string{heroID, loreOneID, loreTwoID}, audiences(rec.asks), "face %d: every offer is put", face)
		s.False(rec.asks[0].FaceOnly, "the roller's own ask is its own")
		for _, a := range rec.asks[1:] {
			s.True(a.FaceOnly)
			s.Equal(face, a.Roll)
			s.Zero(a.Total, "face %d: a bard sees no total", face)
		}
		s.Equal(map[string]int{loreOneID + " Cutting Words": 1, loreTwoID + " Cutting Words": 1},
			subtracted(s.outcomeOf(out).Calculation), "face %d: both cuts land", face)
	}
}

// TestAnOfferTheBardCannotPayIsNeverPut is hard condition 3 (door: the
// strike): a bard with no use left, one with no reaction, and one holding
// turned (it cannot react) are asked nothing and spend nothing; the bard
// beside them who can pay is asked and cuts. Catches: an unpayable offer
// put to its chooser.
func (s *CuttingWordsTestSuite) TestAnOfferTheBardCannotPayIsNeverPut() {
	noReaction := func() Participant {
		p := s.lore(loreOneID, 1)
		p.Character.ActionEconomy.ReactionsRemaining = 0
		return p
	}
	for name, unpaid := range map[string]func() Participant{
		"no use left": func() Participant { return s.lore(loreOneID, 0) },
		"no reaction": noReaction,
		"turned":      func() Participant { return s.lore(loreOneID, 1, turnedBy(allyID)) },
	} {
		s.Run(name, func() {
			rec := &askRecorder{}
			s.roll(8, 4, 3)
			out, err := s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(nil, unpaid(), s.lore(loreTwoID, 1))...)
			s.Require().NoError(err)
			s.Equal([]string{loreTwoID}, audiences(rec.asks), "only the bard who can pay is asked")
			s.Equal(map[string]int{loreTwoID + " Cutting Words": 4}, subtracted(s.outcomeOf(out).Calculation))
			s.Equal(-1, reactionsOf(out, loreOneID), "the bard who cannot pay is not touched")
		})
	}
}

// TestNoChooserPausesAfterTheRollWithTheFaceOnly (door: the strike, its
// pause and resume): with no chooser the strike pauses at the bard's
// offer as a post-roll pause whose ask shows the face and no total; taken
// on the resume, the die is subtracted and the miss decided then.
// Catches: the pause's ask filled with the roller's total; a resume that
// loses its place among the bystanders.
func (s *CuttingWordsTestSuite) TestNoChooserPausesAfterTheRollWithTheFaceOnly() {
	plain := s.plainTotal(8)
	cast := func() []Participant { return s.cast(nil, s.member(loreTwoID), s.lore(loreOneID, 1)) }
	s.roll(8)
	out, err := s.resolveOver(NewStrike(s.strikeWith(nil)), cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "paused at the bard's offer")
	s.Equal(PausePostRoll, out.Posed.Kind)
	s.Equal(loreOneID, out.Posed.Ask.Audience)
	s.True(out.Posed.Ask.FaceOnly)
	s.Equal(8, out.Posed.Ask.Roll)
	s.Zero(out.Posed.Ask.Total)
	s.Nil(out.Posed.Ask.Calculation)

	s.roll(4)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.resolveOver(m, cast()...)
	s.Require().NoError(err)
	o := s.outcomeOf(out)
	s.Equal(plain-4, o.Total)
	s.False(o.Hit)
}

// TestTheFactsOtherRolledCarries (door: the strike): the bard is offered
// only as Cutting Words reads the facts the world gives — not by the
// roller's ally; not 65 feet off, though at 60 feet exactly; not when the
// roller does not hear her; not when she does not see the roller, though
// it sees her — and holder_heard asks whether the ROLLER hears HER. A
// NEUTRAL roller is no ally, and is offered: 2014 Cutting Words needs no
// enemy ("a creature that you can see within 60 feet of you").
// Catches: a fact filled from the wrong pair or the wrong direction, a
// distance not measured or measured loose, a stance read as no, a
// neutral counted as an ally.
func (s *CuttingWordsTestSuite) TestTheFactsOtherRolledCarries() {
	for _, tc := range []struct {
		name    string
		set     func() Participant
		offered bool
	}{
		{"an enemy bard in earshot", func() Participant { return s.lore(loreOneID, 1) }, true},
		{"60 feet off", func() Participant {
			s.pos[loreOneID] = spatial.Position{X: 13, Y: 1}
			return s.lore(loreOneID, 1)
		}, true},
		{"65 feet off", func() Participant {
			s.pos[loreOneID] = spatial.Position{X: 14, Y: 1}
			return s.lore(loreOneID, 1)
		}, false},
		{"a neutral roller", func() Participant { s.neutral = true; return s.lore(loreOneID, 1) }, true},
		{"unheard", func() Participant { s.deaf = true; return s.lore(loreOneID, 1) }, false},
		{"unseen", func() Participant { s.blind = true; return s.lore(loreOneID, 1) }, false},
	} {
		s.Run(tc.name, func() {
			s.pos, s.deaf, s.blind, s.neutral, s.heard = map[string]spatial.Position{}, false, false, false, nil
			bard := tc.set()
			rec := &askRecorder{}
			s.roll(8, 4, 3)
			_, err := s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(nil, bard)...)
			s.Require().NoError(err)
			s.Equal(tc.offered, len(rec.asks) > 0)
			s.Contains(s.heard, [2]string{heroID, loreOneID}, "the roller is the listener, the bard the speaker")
			s.NotContains(s.heard, [2]string{loreOneID, heroID})
		})
	}
	s.Run("the roller's ally", func() {
		s.pos, s.deaf = map[string]spatial.Position{loreTwoID: {X: 2, Y: 1}}, false
		rec := &askRecorder{}
		s.roll(8, 3)
		// The ally, of the hero's party, is the Lore bard; the hero
		// strikes the camp's second bard.
		in := s.strikeWith(rec)
		in.TargetID = loreTwoID
		_, err := s.resolveOver(NewStrike(in), s.member(heroID), s.lore(allyID, 1), s.member(loreTwoID))
		s.Require().NoError(err)
		s.Empty(rec.asks, "the roller is her ally: not offered")
	})
}

// TestOtherRolledLeavesOutWhatTheWorldCannotGive (door: the event maker,
// in a call with no world: MakeCheck's): roll_kind and roller are
// carried, and the d20's face as roll; the stance, the sight, the distance
// and the voice are left out, never guessed, and no total is carried. A
// kind that is no roll, and a hearer that is the roller, are refused.
func (s *CuttingWordsTestSuite) TestOtherRolledLeavesOutWhatTheWorldCannotGive() {
	cast := &Participants{}
	ctx := installTruth(s.ctx, nil, cast, nil)
	e, err := statusOtherRolledEvent(ctx, cast, status.RollCheck, heroID, loreOneID, 7)
	s.Require().NoError(err)
	s.Equal(status.OtherRolled, e.Subject)
	s.Equal(generic.Facts{status.FacetRollKind: status.RollCheck, status.FacetRoller: heroID}, e.Facts)
	s.Equal(map[string]int{statusNumberRoll: 7}, e.Numbers, "the face, and no total")

	_, err = statusOtherRolledEvent(ctx, cast, "damage", heroID, loreOneID, 7)
	s.ErrorIs(err, ErrBadAction)
	_, err = statusOtherRolledEvent(ctx, cast, status.RollCheck, heroID, heroID, 7)
	s.ErrorIs(err, ErrNilInput)
	_, err = statusOtherRolledEvent(ctx, cast, status.RollCheck, heroID, "", 7)
	s.ErrorIs(err, ErrNilInput)
}

// TestBystandersWhoDoNotListenCostTheWorldNothing (door: the strike; the
// reviewer's four-member room, S2 of review 6582027792): two bystanders
// holding statuses that do not listen on either bystander moment (focus,
// and Bardic Inspiration held to spend on their own rolls) cost the
// world exactly what two bystanders holding nothing cost: no voice read,
// and no stance or sight read past the strike's own frame. A listening
// holder is still read: a status ending on the moment (hushed), and the
// Lore bard, offered. Catches: a bystander's event built, and the world
// asked, for anyone who holds anything; a listener's ending not counted as
// listening.
func (s *CuttingWordsTestSuite) TestBystandersWhoDoNotListenCostTheWorldNothing() {
	strikeOver := func(bards ...Participant) map[string]int {
		s.asked = map[string]int{}
		s.roll(8, 3)
		_, err := s.resolveOver(NewStrike(s.strikeWith(takeEveryOffer{})), s.cast(nil, bards...)...)
		s.Require().NoError(err)
		return s.asked
	}
	bare := strikeOver(s.member(loreOneID), s.member(loreTwoID))
	idle := strikeOver(s.member(loreOneID, status.Data{ID: "focus", Link: "L"}),
		s.member(loreTwoID, status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}}))
	s.Equal(bare, idle, "holding what does not listen asks the world nothing more")
	s.Zero(idle["HearsVoiceOf"], "no voice read")

	s.asked = map[string]int{}
	s.roll(8, 3)
	out, err := s.resolveOver(NewStrike(s.strikeWith(takeEveryOffer{})), s.cast(nil, s.member(loreOneID, status.Data{ID: "hushed"}))...)
	s.Require().NoError(err)
	s.Contains(endedReasons(out), [3]string{loreOneID, "dnd5e:statuses:hushed", "expired"}, "an ending on the moment listens too")
	s.Equal(1, s.asked["HearsVoiceOf"], "and is read")

	s.roll(8, 4)
	rec := &askRecorder{}
	s.asked = map[string]int{}
	_, err = s.resolveOver(NewStrike(s.strikeWith(rec)), s.cast(nil, s.lore(loreOneID, 1), s.member(loreTwoID, status.Data{ID: "focus", Link: "L"}))...)
	s.Require().NoError(err)
	s.Equal(1, s.asked["HearsVoiceOf"], "the listening bard alone is read")
	s.Equal([]string{loreOneID}, audiences(rec.asks))
}

// TestOnlyTheBystandersOwnRefusalIsToldAndGoneOn (door: [ownRefusal], the
// rule [courier.hearBystander] keeps): a refusal is the bystander's to
// tell and go on past only when it is hers AND on the moment she hears.
// Another creature's on that moment, or hers on another subject (made
// deeper, by what a taken offer set going), is not, and fails the call.
// Pinned on the rule itself: no door today carries such a refusal up
// through a bystander, so none can be staged. Catches: the holder or the
// subject check dropped (review 6582027792, M2 and M13).
func (s *CuttingWordsTestSuite) TestOnlyTheBystandersOwnRefusalIsToldAndGoneOn() {
	refused := func(holder string, subject generic.Subject) error {
		return fmt.Errorf("deeper: %w", &cannotAnswer{Holder: holder, Status: "cutting_words", Subject: string(subject)})
	}
	got, own := ownRefusal(refused(loreOneID, status.OtherRolled), loreOneID, status.OtherRolled)
	s.True(own, "hers, on her moment")
	s.Require().NotNil(got)
	s.Equal(loreOneID, got.Holder)
	_, own = ownRefusal(refused(loreTwoID, status.OtherRolled), loreOneID, status.OtherRolled)
	s.False(own, "another creature's")
	_, own = ownRefusal(refused(loreOneID, status.Rolled), loreOneID, status.OtherRolled)
	s.False(own, "hers, on another subject")
	_, own = ownRefusal(errors.New("no refusal"), loreOneID, status.OtherRolled)
	s.False(own, "no refusal at all")
}

// TestWhatListensIsReadFromTheStatusesOwnDeclarations (door: [heldListens],
// the gate before a bystander's event is built): a status listens on a
// moment when an effect is on it, when an effect is counted once per it
// (its mark is reset there, so it must be heard), when an ending is on
// it, or when an ending is put off by it (Unless: its kept mark is set
// there); a status on other moments does not. Catches: an effect counted
// once per the moment, or an ending it puts off, not counted as listening
// (the mark never reset, or never kept).
func (s *CuttingWordsTestSuite) TestWhatListensIsReadFromTheStatusesOwnDeclarations() {
	on := status.Status{Effects: []generic.Effect[status.Do]{{On: []generic.Subject{status.OtherRolled}}}}
	oncePer := status.Status{Effects: []generic.Effect[status.Do]{{Name: "steady", On: []generic.Subject{status.Rolled}, OncePer: []generic.Subject{status.OtherRolled}}}}
	ends := status.Status{Ends: []generic.Ending{{On: []generic.Subject{status.OtherRolled}}}}
	putOff := status.Status{Ends: []generic.Ending{{Name: "vigil", On: []generic.Subject{status.Rolled}, Unless: []generic.Subject{status.OtherRolled}}}}
	deaf := status.Status{Effects: []generic.Effect[status.Do]{{On: []generic.Subject{status.Rolled}}}}
	s.True(heldListens(status.Held{deaf, on}, status.OtherRolled), "an effect on it")
	s.True(heldListens(status.Held{oncePer}, status.OtherRolled), "an effect once per it")
	s.True(heldListens(status.Held{ends}, status.OtherRolled), "an ending on it")
	s.True(heldListens(status.Held{putOff}, status.OtherRolled), "an ending put off by it")
	s.False(heldListens(status.Held{deaf}, status.OtherRolled), "only other moments")
	s.False(heldListens(nil, status.OtherRolled), "nothing held")
}

// TestAnEndingPutOffByABystanderMomentIsPutOff (door: the strike; review
// 6582212972, B1): the first bard, a bystander, holds a vigil that ends on
// other_rolled unless other_attacked came first. The strike's
// other_attacked keeps the vigil's mark, so its other_rolled puts the
// ending off, and the vigil stands. Catches: a status listening only by
// an ending's Unless gated out of other_attacked, never told, and ended.
func (s *CuttingWordsTestSuite) TestAnEndingPutOffByABystanderMomentIsPutOff() {
	s.roll(8, 3)
	out, err := s.resolveOver(NewStrike(s.strikeWith(takeEveryOffer{})), s.cast(nil, s.member(loreOneID, status.Data{ID: "vigil"}))...)
	s.Require().NoError(err)
	s.NotContains(endedReasons(out), [3]string{loreOneID, "dnd5e:statuses:vigil", "expired"}, "the vigil was put off, not ended")
}

// TestTheListensGateReadsEverySubjectAStatusDeclares is the guard that
// keeps [heldListens] a faithful reading of what a held status hears
// (review 6582212972: the gate is a second reading of what
// [generic.Held.Hear] consumes, and it missed Unless once). It walks every
// field of the Status shape, at any depth, whose type names subjects, and
// for each builds a status declaring only that field with the moment, and
// asks the gate: every such field must make its holder listen. A field
// added upstream in a place this guard cannot build (a new nested shape)
// fails it too, so the gate and the guard learn it together.
func (s *CuttingWordsTestSuite) TestTheListensGateReadsEverySubjectAStatusDeclares() {
	moment := []generic.Subject{status.OtherRolled}
	subjects := reflect.TypeOf(moment)
	subject := subjects.Elem()
	statusType := reflect.TypeOf(status.Status{})
	effectType := reflect.TypeOf(generic.Effect[status.Do]{})
	endingType := reflect.TypeOf(generic.Ending{})
	seen := map[reflect.Type]bool{}
	fields := 0
	var walk func(t reflect.Type)
	walk = func(t reflect.Type) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Array || t.Kind() == reflect.Map {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct || seen[t] {
			return
		}
		seen[t] = true
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			ft := f.Type
			for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice || ft.Kind() == reflect.Array {
				ft = ft.Elem()
			}
			if ft != subject {
				walk(f.Type)
				continue
			}
			fields++
			name := t.String() + "." + f.Name
			s.Require().Equal(subjects, f.Type, "%s names subjects in a shape this guard cannot build", name)
			var st status.Status
			switch t {
			case statusType:
				reflect.ValueOf(&st).Elem().Field(i).Set(reflect.ValueOf(moment))
			case effectType:
				var e generic.Effect[status.Do]
				reflect.ValueOf(&e).Elem().Field(i).Set(reflect.ValueOf(moment))
				st.Effects = []generic.Effect[status.Do]{e}
			case endingType:
				var e generic.Ending
				reflect.ValueOf(&e).Elem().Field(i).Set(reflect.ValueOf(moment))
				st.Ends = []generic.Ending{e}
			default:
				s.Failf("a new place names subjects", "%s: teach heldListens and this guard", name)
				continue
			}
			s.True(heldListens(status.Held{st}, status.OtherRolled), "%s names the moment and heldListens does not read it", name)
		}
	}
	walk(statusType)
	s.Positive(fields, "the walk found the subject fields")
}
