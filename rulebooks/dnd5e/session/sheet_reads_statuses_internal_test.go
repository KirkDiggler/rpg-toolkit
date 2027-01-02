// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/initiative"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// sheet_reads_statuses_internal_test.go is session-plan P3, READING SHEETS:
// a sheet is read from its statuses (status.ReadSheet, Find, View).

// sheetReadsKneeling is a site status that shows on the body: it kneels,
// and a halo is drawn on it.
const sheetReadsKneeling = `{"name":"Kneeling","changes":[{"body_does":"dnd5e:activities:kneel"},{"drawn_on":"dnd5e:visuals:halo"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`

// SheetReadsStatusesSuite reads sheets against the castle's statuses, a world's list.
type SheetReadsStatusesSuite struct {
	suite.Suite
	ctx  context.Context
	game *status.Game
	site map[string]json.RawMessage
}

func TestSheetReadsStatusesSuite(t *testing.T) { suite.Run(t, new(SheetReadsStatusesSuite)) }

func (s *SheetReadsStatusesSuite) SetupTest() {
	s.ctx = context.Background()
	docs := map[string]string{"warmed-up": statusesGameCastle["warmed-up"], "held": statusesGameCastle["held"], "kneeling": sheetReadsKneeling,
		"dazed": `{"name":"Dazed","changes":[{"cannot":["act"]}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
		"hale":  `{"name":"Hale","changes":[{"max_hit_points":5}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`}
	s.site = map[string]json.RawMessage{}
	for id, doc := range docs {
		s.site[id] = json.RawMessage(doc)
	}
	s.Require().Empty(status.CheckAuthored(s.site, nil), "the castle's statuses are a world the rules take")
	game, err := statusGameOf(s.site)
	s.Require().NoError(err)
	s.game = game
}

// inspiredStatus is a held Bardic Inspiration d6, the rulebook's status.
var inspiredStatus = status.Data{ID: refs.Statuses.Inspired().ID, With: map[string]any{"die": "1d6"}}

// fighter is alice, holding saved and no condition.
func (s *SheetReadsStatusesSuite) fighter(saved ...status.Data) *character.Data {
	alice := strikeFixtureFighter("alice")
	alice.Statuses = saved
	return alice
}

// TestHeldConditionsAndStatusesSplitByOwner: a site's statuses are read as
// statuses and the rulebook's as held conditions, and what takes moving away
// is named by its title.
func (s *SheetReadsStatusesSuite) TestHeldConditionsAndStatusesSplitByOwner() {
	alice := s.fighter(status.Data{ID: "held"}, inspiredStatus, status.Data{ID: "warmed-up"})

	_, reads, err := characterHeldReads(s.ctx, "alice", alice, s.game)
	s.Require().NoError(err)
	s.Equal([]string{"held", "warmed-up"}, reads.statuses)
	s.Equal([]string{refs.Statuses.Inspired().ID}, reads.heldConditions)
	s.Equal([]string{"Held"}, reads.cannotMove)
	s.Empty(reads.cannotSpeak)
}

// TestAWarmedUpMemberRollsInitiativePlusOne: a status's flat initiative bonus
// is the sheet's own contribution, sourced by the status's ref and title, and
// the session's modifiers carry it exactly once ([modifiersFor] over the
// played sheet's [character.Character.Initiative]).
func (s *SheetReadsStatusesSuite) TestAWarmedUpMemberRollsInitiativePlusOne() {
	alice := s.fighter(status.Data{ID: "warmed-up"})
	warmed := func(game *status.Game) []initiative.Modifier {
		sheet, err := playCharacter(s.ctx, alice, game)
		s.Require().NoError(err)
		answer, err := sheet.Initiative()
		s.Require().NoError(err)
		var found []initiative.Modifier
		for _, m := range modifiersFor(answer.Contributions) {
			if m.Source.Ref != nil && *m.Source.Ref == *status.RefOf("warmed-up") {
				found = append(found, m)
			}
		}
		return found
	}

	got := warmed(s.game)
	s.Require().Len(got, 1, "the status is counted once")
	s.Equal(1, got[0].Amount)
	s.Equal("Warmed up", got[0].Source.Name)
}

// TestTheSheetsStatusRowsCarryStatusRefs: each row the sheet shows names its
// status by ref and title, in the order held.
func (s *SheetReadsStatusesSuite) TestTheSheetsStatusRowsCarryStatusRefs() {
	rows, err := sheetStatusRows(s.game, []status.Data{{ID: "warmed-up"}, inspiredStatus})
	s.Require().NoError(err)
	s.Require().Len(rows, 2)
	s.Equal("dnd5e:statuses:warmed-up", rows[0].Ref)
	s.Equal("Warmed up", rows[0].Title)
	s.Equal(status.RefOf(refs.Statuses.Inspired().ID).String(), rows[1].Ref)
}

// TestAnUnknownFactIsLeftUnsaid: a monster's sheet does not know whether it
// wears armor, and the read leaves that unsaid rather than answering no; a
// status that needs the fact is refused by the rules, naming it.
func (s *SheetReadsStatusesSuite) TestAnUnknownFactIsLeftUnsaid() {
	ogre := &monster.Data{ID: "ogre-1", Name: "Ogre", HitPoints: 20, MaxHitPoints: 20, ArmorClass: 11}
	sheet, err := loadMonsterForSheet(s.ctx, ogre)
	s.Require().NoError(err)
	s.Equal(status.Unsaid, sheet.SheetFacts().Armored, "precondition: a monster does not say")

	ogre.Statuses = []status.Data{{ID: "held"}}
	reads, err := monsterHeldReads(s.ctx, "ogre-1", ogre, s.game)
	s.Require().NoError(err, "a status that needs no unsaid fact reads")
	s.Equal([]string{"Held"}, reads.cannotMove)
}

// TestAnInspiredAllyIsFoundAmongItsStatuses: the die is the inspired status
// among a sheet's statuses, and a commanded or turned one compels.
func (s *SheetReadsStatusesSuite) TestAnInspiredAllyIsFoundAmongItsStatuses() {
	inspired := s.fighter(inspiredStatus)
	_, held := status.Find(inspired.Statuses, refs.Statuses.Inspired().ID)
	s.True(held)

	fleeWith := commandedWith("flee")
	fleeWith["giver"], fleeWith[status.NumberTurnEnds] = "cleric-1", 1
	commanded := status.Data{ID: refs.Statuses.Commanded().ID, With: fleeWith}
	turned := status.Data{ID: "turned", With: map[string]any{status.GiverHole: "cleric-1"}}
	s.True(compelledHeld(s.ctx, resolution.Participant{Character: s.fighter(commanded)}, s.game))
	s.True(compelledHeld(s.ctx, resolution.Participant{Character: s.fighter(turned)}, s.game), "any compulsion, not one id")
	s.False(compelledHeld(s.ctx, resolution.Participant{Character: s.fighter()}, s.game))
}

// TestACommandedSheetObeysItsStatusesWord: the compulsion is the word and the
// caster the commanded status was given.
func (s *SheetReadsStatusesSuite) TestACommandedSheetObeysItsStatusesWord() {
	with := commandedWith("flee")
	with["giver"], with[status.NumberTurnEnds] = "cleric-1", 1
	alice := s.fighter(status.Data{ID: refs.Statuses.Commanded().ID, With: with})
	sheet, err := character.Load(s.ctx, alice)
	s.Require().NoError(err)
	read, err := readStatuses(s.game, alice.Statuses, sheet.SheetFacts())
	s.Require().NoError(err)
	s.Require().NotNil(read.read.Compelled)
	s.Equal("flee", read.read.Compelled.Word)
	s.Equal("cleric-1", read.read.Compelled.By)
}

// TestAViewerSeesTheirOwnStatusShown: what a player's own body shows is read
// off the statuses their sheet holds, the activity that plays and every
// visual drawn.
func (s *SheetReadsStatusesSuite) TestAViewerSeesTheirOwnStatusShown() {
	alice := s.fighter(status.Data{ID: "kneeling"})
	sheet, err := character.Load(s.ctx, alice)
	s.Require().NoError(err)
	world := fixedWorldStatuses{"castle": s.site}
	mgr := &Manager{worldStatuses: world}

	game, err := mgr.statusesGame(s.ctx, &SessionData{World: "castle"})
	s.Require().NoError(err)
	shown, err := ownShown(game, sheet)
	s.Require().NoError(err)
	s.Equal(encounter.StatusShown{Activity: "dnd5e:activities:kneel", Visuals: []string{"dnd5e:visuals:halo"}}, shown)
}

// TestAStatusThatTakesActingAwayExplainsTheRefusal: a slot refusal is
// explained by the status that takes acting away, named by its title.
func (s *SheetReadsStatusesSuite) TestAStatusThatTakesActingAwayExplainsTheRefusal() {
	sheet, err := character.Load(s.ctx, s.fighter(status.Data{ID: "dazed"}))
	s.Require().NoError(err)

	refusal := wordActShortfall(sheet, s.game)
	s.Require().NotNil(refusal)
	s.Equal([]string{"Dazed"}, refusal.HeldBy)
	// With no game the sheet's holds cannot be read at all: it fails closed,
	// never naming a hold it may not be under.
	off := wordActShortfall(sheet, nil)
	s.Require().NotNil(off, "a sheet whose holds cannot be read cannot act")
	s.Empty(off.HeldBy)
	s.Require().ErrorIs(off.Unread, ErrInvalidSession)
	s.Require().ErrorIs(off, ErrCannotAct)
}

// TestASiteStatusRaisingMaxHitPointsShowsOnThePlayedSheet: the sheet the one
// loader builds for play ([playCharacter]) reads its statuses over the
// verb's game, so Hale, a site status, raises its maximum by 5; the same
// record handed no game reads them over the rulebook's alone, where Hale is
// not, and keeps its base (the root fails that read closed).
func (s *SheetReadsStatusesSuite) TestASiteStatusRaisingMaxHitPointsShowsOnThePlayedSheet() {
	bare, err := playCharacter(s.ctx, s.fighter(), s.game)
	s.Require().NoError(err)
	base := bare.GetMaxHitPoints()
	s.Require().Positive(base)

	hale, err := playCharacter(s.ctx, s.fighter(status.Data{ID: "hale"}), s.game)
	s.Require().NoError(err)
	s.Equal(base+5, hale.GetMaxHitPoints(), "the played sheet reads Hale over the session's game")

	unplayed, err := playCharacter(s.ctx, s.fighter(status.Data{ID: "hale"}), nil)
	s.Require().NoError(err)
	s.Equal(base, unplayed.GetMaxHitPoints(), "with no game Hale is not the rulebook's, and does not count")
}

// TestAPlayedMonsterSheetCountsItsSlotsOverTheGame: the saved stat block the
// NPC drive reads ([playMonsterData]) holding Warmed up, a site status that
// takes nothing away, has its action over the session's game; handed no
// game it cannot read Warmed up and has none (fails closed); held, a site
// status that takes acting away, it has none over the game either. The
// stored sheet is not changed.
func (s *SheetReadsStatusesSuite) TestAPlayedMonsterSheetCountsItsSlotsOverTheGame() {
	warmed := &monster.Data{ID: "ogre-1", Name: "Ogre", HitPoints: 20, MaxHitPoints: 20, ArmorClass: 11,
		Statuses: []status.Data{{ID: "warmed-up"}}}
	s.Equal(1, playMonsterData(warmed, s.game).SlotsLeft(coreCombat.ActionStandard), "warmed, it may act")
	s.Zero(playMonsterData(warmed, nil).SlotsLeft(coreCombat.ActionStandard), "no game reads no site status")

	dazed := &monster.Data{ID: "ogre-1", Name: "Ogre", HitPoints: 20, MaxHitPoints: 20, ArmorClass: 11,
		Statuses: []status.Data{{ID: "dazed"}}}
	s.Zero(playMonsterData(dazed, s.game).SlotsLeft(coreCombat.ActionStandard), "dazed, it may not act")
	s.Zero(warmed.SlotsLeft(coreCombat.ActionStandard), "the stored sheet itself was not handed the game")
}
