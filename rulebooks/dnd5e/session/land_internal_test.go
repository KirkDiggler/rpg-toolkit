// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/interrupt"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// landProbe hears the repositories a landing writes through, so a test can
// tell which step ran when. Silent until armed.
type landProbe struct {
	armed bool
	hear  func(event string)
}

func (p *landProbe) heard(event string) {
	if p.armed && p.hear != nil {
		p.hear(event)
	}
}

type probedCharacters struct {
	*strikeCharacters
	probe *landProbe
	saved map[string]int
}

func (c *probedCharacters) GetCharacter(ctx context.Context, id string) (*character.Data, error) {
	c.probe.heard("read")
	return c.strikeCharacters.GetCharacter(ctx, id)
}

func (c *probedCharacters) SaveCharacter(ctx context.Context, data *character.Data) error {
	c.probe.heard("sheets")
	c.saved[data.ID]++
	return c.strikeCharacters.SaveCharacter(ctx, data)
}

type probedEncounters struct {
	*strikeEncounters
	probe *landProbe
}

func (e *probedEncounters) SaveEncounter(ctx context.Context, id string, data *encounter.EncounterData) error {
	e.probe.heard("commit")
	return e.strikeEncounters.SaveEncounter(ctx, id, data)
}

// LandSuite drives [Manager.land] directly inside one write scope, over an
// output built by hand so that every field it carries is one the test chose.
type LandSuite struct {
	suite.Suite

	probe      *landProbe
	sessions   *strikeSessions
	encounters *strikeEncounters
	characters *probedCharacters
	mgr        *Manager
	scope      *writeScope
}

func TestLandSuite(t *testing.T) { suite.Run(t, new(LandSuite)) }

func (s *LandSuite) SetupTest() {
	ctx := context.Background()
	s.probe = &landProbe{}
	s.sessions = &strikeSessions{byID: map[string]*SessionData{}}
	s.encounters = &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	s.characters = &probedCharacters{
		strikeCharacters: &strikeCharacters{byID: map[string]*character.Data{
			"fighter": strikeFixtureFighter("fighter"),
		}},
		probe: s.probe,
		saved: map[string]int{},
	}
	mgr, err := newTestManager(&Config{Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: &scriptedDice{rolls: []int{10, 10, 10, 10, 10, 10}}, TurnDriver: Pass{},
		Sessions: s.sessions, Encounters: &probedEncounters{strikeEncounters: s.encounters, probe: s.probe},
		Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	sc := scene{
		Field: encounter.FieldInput{
			Canvas:  pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("tomb", 0, 0, 12, 6)},
		},
		Endings: []encounter.EndingInput{{Key: "withdraw", Trigger: encounter.TriggerExternal{}}},
	}
	sc.Party = []sceneSeat{seatAt("fighter", 2, 0)}
	sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("goblin", refs.Monsters.Goblin().String(), 3, 0)}
	launchScene(s.T(), mgr, sc)
	onStatusesInternal(s.characters.byID, s.sessions, "sess")

	s.scope, err = s.mgr.openForChange(ctx, "recheck", "sess")
	s.Require().NoError(err)
	// The area the output will close, open before the landing.
	s.Require().NoError(s.scope.enc.AddSightArea(&encounter.SightAreaInput{
		ID: "fog", SourceID: "fighter", Name: "Fog Cloud",
		Center: encounter.HexCellAt(encounter.HexesArePointyTop(), 8, 3), RadiusFeet: 10,
	}))
	s.sessions.saves, s.encounters.saves, s.characters.saves = 0, 0, 0
	s.characters.saved = map[string]int{}
}

// fullOutput is one output carrying one of everything a landing lands: a
// world marked by the goblin's name, one dirty character, one dirty monster,
// one closed and one opened area, and one concentration check and break.
func (s *LandSuite) fullOutput() *resolution.Output {
	fighter, err := s.characters.strikeCharacters.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	fighter.HitPoints = 3
	var goblin *monster.Data
	for i := range s.scope.data.NPCs {
		if s.scope.data.NPCs[i].ID == "goblin" {
			copied := s.scope.data.NPCs[i]
			goblin = &copied
		}
	}
	s.Require().NotNil(goblin)
	goblin.HitPoints = 1
	spell := encounter.SpellIdentity{Ref: refs.Spells.FogCloud().String(), Name: "Fog Cloud"}
	return &resolution.Output{
		DirtyCharacters: []*character.Data{fighter},
		DirtyMonsters:   []*monster.Data{goblin},
		ClosedAreas:     []string{"fighter"},
		OpenedAreas: []encounter.SightAreaInput{{
			ID: "cloud", SourceID: "goblin", Name: "Fog Cloud",
			Center: encounter.HexCellAt(encounter.HexesArePointyTop(), 6, 3), RadiusFeet: 10,
		}},
		ConcentrationChecks: []encounter.ConcentrationCheck{{Spell: spell}},
		ConcentrationBreaks: []encounter.ConcentrationBreak{{Caster: "fighter", Spell: spell}},
	}
}

func (s *LandSuite) TestCountWithoutAnApplicationRecordIsRefused() {
	out := &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{{
		Member: "fighter", ApplicationID: "lost:application", CountName: "coffee", Rounds: 4,
	}}}
	_, err := s.mgr.land(context.Background(), s.scope, out, &landing{Live: s.scope.enc})
	s.Require().ErrorContains(err, `status round count for "fighter", application "lost:application": no site status record at that application address`)
	s.Empty(s.scope.enc.ToData().Lapses)
}

// A nested result can end one count before its outer landing has armed it.
// The nested clear must cancel precisely that count, not another start on the
// same holder and not the replacement of a count cleared in the same output.
func (s *LandSuite) TestNestedClearCancelsOnlyTheEarlierCountStart() {
	ctx := context.Background()
	const holder, lasting, other = "fighter", "cast:lasting", "cast:other"
	staged, err := s.mgr.sheetsFor(s.scope).load(ctx, "test holder", holder)
	s.Require().NoError(err)
	staged.Statuses = append(staged.Statuses,
		status.Data{ID: status.SpellLastingID, Link: lasting},
		status.Data{ID: status.SpellLastingID, Link: other},
	)
	begin := func(link string) resolution.StatusRoundCountChange {
		return resolution.StatusRoundCountChange{Member: holder, ApplicationID: link, CountName: "lasting", Rounds: 10}
	}
	clear := func(link string) resolution.StatusRoundCountChange {
		return resolution.StatusRoundCountChange{Member: holder, ApplicationID: link, CountName: "lasting", Cleared: true}
	}
	out := &resolution.Output{
		DirtyCharacters:         []*character.Data{staged},
		StatusRoundCountChanges: []resolution.StatusRoundCountChange{begin(lasting), clear(other), begin(other)},
	}
	_, err = s.mgr.land(ctx, s.scope, out, &landing{
		Live: s.scope.enc,
		Record: func(enc *encounter.Encounter, _ concentration) error {
			remaining, loadErr := s.mgr.sheetsFor(s.scope).load(ctx, "test holder", holder)
			s.Require().NoError(loadErr)
			remaining.Statuses = remaining.Statuses[:len(remaining.Statuses)-2]
			remaining.Statuses = append(remaining.Statuses, status.Data{ID: status.SpellLastingID, Link: other})
			_, nestedErr := s.mgr.land(ctx, s.scope, &resolution.Output{
				DirtyCharacters:         []*character.Data{remaining},
				StatusRoundCountChanges: []resolution.StatusRoundCountChange{clear(lasting)},
			}, &landing{Live: enc})
			return nestedErr
		},
	})
	s.Require().NoError(err)
	lapses := s.scope.enc.ToData().Lapses
	s.Require().Len(lapses, 1)
	s.Equal(other, lapses[0].Application)
	s.Equal("lasting", lapses[0].Count)
}

func (s *LandSuite) TestNestedClearDoesNotExcuseAMissingApplicationAtCreation() {
	ctx := context.Background()
	const application = "never-created"
	out := &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{{
		Member: "fighter", ApplicationID: application, CountName: "lasting", Rounds: 10,
	}}}
	_, err := s.mgr.land(ctx, s.scope, out, &landing{
		Live: s.scope.enc,
		Record: func(enc *encounter.Encounter, _ concentration) error {
			_, nestedErr := s.mgr.land(ctx, s.scope, &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{{
				Member: "fighter", ApplicationID: application, CountName: "lasting", Cleared: true,
			}}}, &landing{Live: enc})
			return nestedErr
		},
	})
	s.Require().ErrorContains(err, `status round count for "fighter", application "never-created": no site status record at that application address`)
	s.Empty(s.scope.enc.ToData().Lapses)
}

func (s *LandSuite) TestMissingApplicationAtCreationIsNotRepairedByNestedLanding() {
	ctx := context.Background()
	const application = "created-later"
	out := &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{{Member: "fighter", ApplicationID: application, CountName: "lasting", Rounds: 10}}}
	_, err := s.mgr.land(ctx, s.scope, out, &landing{Live: s.scope.enc, Record: func(enc *encounter.Encounter, _ concentration) error {
		sheet, loadErr := s.mgr.sheetsFor(s.scope).load(ctx, "holder", "fighter")
		s.Require().NoError(loadErr)
		sheet.Statuses = append(sheet.Statuses, status.Data{ID: status.SpellLastingID, Link: application})
		_, nestedErr := s.mgr.land(ctx, s.scope, &resolution.Output{DirtyCharacters: []*character.Data{sheet}}, &landing{Live: enc})
		return nestedErr
	}})
	s.Require().ErrorContains(err, `status round count for "fighter", application "created-later": no site status record at that application address`)
	s.Empty(s.scope.enc.ToData().Lapses)
}

func (s *LandSuite) TestNestedMismatchedClearDoesNotCancelStart() {
	for _, tc := range []struct{ name, member, application, count string }{
		{"member", "goblin", "cast:lasting", "lasting"},
		{"application", "fighter", "cast:other", "lasting"},
		{"count", "fighter", "cast:lasting", "other"},
	} {
		s.Run(tc.name, func() {
			s.SetupTest()
			ctx := context.Background()
			staged, err := s.mgr.sheetsFor(s.scope).load(ctx, "test holder", "fighter")
			s.Require().NoError(err)
			staged.Statuses = append(staged.Statuses, status.Data{ID: status.SpellLastingID, Link: "cast:lasting"})
			out := &resolution.Output{DirtyCharacters: []*character.Data{staged}, StatusRoundCountChanges: []resolution.StatusRoundCountChange{{Member: "fighter", ApplicationID: "cast:lasting", CountName: "lasting", Rounds: 10}}}
			_, err = s.mgr.land(ctx, s.scope, out, &landing{Live: s.scope.enc, Record: func(enc *encounter.Encounter, _ concentration) error {
				remaining, loadErr := s.mgr.sheetsFor(s.scope).load(ctx, "test holder", "fighter")
				s.Require().NoError(loadErr)
				remaining.Statuses = remaining.Statuses[:len(remaining.Statuses)-1]
				_, nestedErr := s.mgr.land(ctx, s.scope, &resolution.Output{DirtyCharacters: []*character.Data{remaining}, StatusRoundCountChanges: []resolution.StatusRoundCountChange{{Member: tc.member, ApplicationID: tc.application, CountName: tc.count, Cleared: true}}}, &landing{Live: enc})
				return nestedErr
			}})
			s.Require().ErrorContains(err, `status round count for "fighter", application "cast:lasting": no site status record at that application address`)
			s.Empty(s.scope.enc.ToData().Lapses)
		})
	}
}

// Three active landings keep their own pending starts. A grandchild's clear
// reaches the outer start without cancelling the middle landing's start.
func (s *LandSuite) TestGrandchildClearCancelsGrandparentStart() {
	ctx := context.Background()
	sheet, err := s.mgr.sheetsFor(s.scope).load(ctx, "holder", "fighter")
	s.Require().NoError(err)
	sheet.Statuses = append(sheet.Statuses, status.Data{ID: status.SpellLastingID, Link: "outer"}, status.Data{ID: status.SpellLastingID, Link: "middle"})
	start := func(link string) resolution.StatusRoundCountChange {
		return resolution.StatusRoundCountChange{Member: "fighter", ApplicationID: link, CountName: "lasting", Rounds: 10}
	}
	_, err = s.mgr.land(ctx, s.scope, &resolution.Output{DirtyCharacters: []*character.Data{sheet}, StatusRoundCountChanges: []resolution.StatusRoundCountChange{start("outer")}}, &landing{Live: s.scope.enc, Record: func(enc *encounter.Encounter, _ concentration) error {
		_, nestedErr := s.mgr.land(ctx, s.scope, &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{start("middle")}}, &landing{Live: enc, Record: func(enc *encounter.Encounter, _ concentration) error {
			remaining, loadErr := s.mgr.sheetsFor(s.scope).load(ctx, "holder", "fighter")
			s.Require().NoError(loadErr)
			remaining.Statuses = append(remaining.Statuses[:len(remaining.Statuses)-2], status.Data{ID: status.SpellLastingID, Link: "middle"})
			_, clearErr := s.mgr.land(ctx, s.scope, &resolution.Output{DirtyCharacters: []*character.Data{remaining}, StatusRoundCountChanges: []resolution.StatusRoundCountChange{{Member: "fighter", ApplicationID: "outer", CountName: "lasting", Cleared: true}}}, &landing{Live: enc})
			return clearErr
		}})
		return nestedErr
	}})
	s.Require().NoError(err)
	lapses := s.scope.enc.ToData().Lapses
	s.Require().Len(lapses, 1)
	s.Equal("middle", lapses[0].Application)
	s.Nil(s.scope.statusRoundStarts, "completed landings restore the scope")
}

// Coffee both halves the existing round and starts the after-given count.
// A one-round duration lapses synchronously while applying the scale.
func (s *LandSuite) TestScaleLapseClearsLaterStart() {
	ctx := context.Background()
	drunk := json.RawMessage(`{"name":"Drunk","changes":[{"disadvantage":"saves"}],"maintenance":[{"ends_on":"rest"},{"rounds_halve_when_given":"coffee"},{"ends_after_given":{"status":"coffee","rounds":4}}],"again":"refused"}`)
	s.mgr.worldStatuses = fixedWorldStatuses{"sess": {"drunk": drunk}}
	s.scope.forgetGame()
	grant := encounter.GrantedStatus{Member: "fighter", Grant: encounter.StatusGrant{ID: "drunk", Until: &encounter.StatusUntil{Rounds: 1}}, From: encounter.StatusOrigin{Kind: encounter.StatusOriginMember, ID: "fighter"}}
	s.Require().NoError(s.mgr.giveStatuses(ctx, s.scope, "fighter", []encounter.GrantedStatus{grant}))
	lapses := s.scope.enc.ToData().Lapses
	s.Require().Len(lapses, 1)
	application := lapses[0].Application
	out := &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{
		{Member: "fighter", ApplicationID: application, CountName: status.CountRounds, Numerator: 1, Denominator: 2, RoundDown: true, Cause: "coffee"},
		{Member: "fighter", ApplicationID: application, CountName: "after-given", Rounds: 4},
	}}
	_, err := s.mgr.land(ctx, s.scope, out, &landing{Live: s.scope.enc})
	s.Require().NoError(err)
	s.Empty(s.scope.enc.ToData().Lapses, "the lapsed status cannot leave its later count armed")
}

func (s *LandSuite) countScaleFixture() resolution.StatusRoundCountChange {
	const application = "test:ten-round-count"
	s.Require().NoError(s.scope.enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
		Member: "fighter", Status: "drunk", Application: application, Rounds: 10,
	}))
	return resolution.StatusRoundCountChange{Member: "fighter", ApplicationID: application, Numerator: 1, Denominator: 2, RoundDown: true}
}

func (s *LandSuite) TestCountScaleThatDoesNotRoundDownRefusesTheList() {
	scale := s.countScaleFixture()
	unsupported := scale
	unsupported.RoundDown = false
	out := &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{scale, unsupported}}
	before := s.scope.enc.ToData().Lapses
	_, err := s.mgr.land(context.Background(), s.scope, out, &landing{Live: s.scope.enc})
	s.ErrorContains(err, `status round count for "fighter", application "test:ten-round-count": a scale must round down`)
	s.Equal(before, s.scope.enc.ToData().Lapses, "neither the valid nor the unsupported scale touched the world clock")
}

func (s *LandSuite) TestCountListIsConsumedAfterOneLanding() {
	scale := s.countScaleFixture()
	out := &resolution.Output{StatusRoundCountChanges: []resolution.StatusRoundCountChange{scale}}
	want := s.scope.enc.ToData().Lapses
	s.Require().Len(want, 1)
	want[0].At -= 5
	l := &landing{Live: s.scope.enc}
	_, err := s.mgr.land(context.Background(), s.scope, out, l)
	s.Require().NoError(err)
	s.Equal(want, s.scope.enc.ToData().Lapses, "the first landing halves ten rounds to five")
	s.Empty(out.StatusRoundCountChanges, "the applied list has been consumed")
	_, err = s.mgr.land(context.Background(), s.scope, out, l)
	s.Require().NoError(err)
	s.Equal(want, s.scope.enc.ToData().Lapses, "landing the same output again cannot halve five to two")
}

// TestScaleInBatchCannotWriteBackAnEndedBenefit hands the same grants a
// state delivers to giveStatuses: the keeper gets a cup, then the receiver
// gets an unrelated mark. The latter must read the sheet the lapse wrote.
func (s *LandSuite) TestScaleInBatchCannotWriteBackAnEndedBenefit() {
	ctx := context.Background()
	const keeper, receiver = "goblin", "fighter"
	drunk := json.RawMessage(`{"name":"Drunk","kept_by":"giver","changes":[{"disadvantage":"saves"}],` +
		`"maintenance":[{"ends_on":"rest"},{"rounds_halve_when_given":"coffee"}],"again":"refused"}`)
	const mark = `{"name":%q,"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	coffee, second := json.RawMessage(fmt.Sprintf(mark, "Coffee")), json.RawMessage(fmt.Sprintf(mark, "Second"))
	// The three statuses are the world's, as a site writing them makes them.
	s.mgr.worldStatuses = fixedWorldStatuses{"sess": {"drunk": drunk, "coffee": coffee, "second": second}}
	s.scope.forgetGame()
	byKeeper := encounter.StatusOrigin{Kind: encounter.StatusOriginMember, ID: keeper}
	grant := encounter.GrantedStatus{Member: receiver, Grant: encounter.StatusGrant{
		ID: "drunk", Until: &encounter.StatusUntil{Rounds: 1},
	}, From: byKeeper}
	s.Require().NoError(s.mgr.giveStatuses(ctx, s.scope, keeper, []encounter.GrantedStatus{grant}))
	holdings := func() map[string]string {
		data, err := s.mgr.sheetsFor(s.scope).load(ctx, "receiver", receiver)
		s.Require().NoError(err)
		game, err := s.scope.game()
		s.Require().NoError(err)
		copies, ok := statusCopies(game, data.Statuses)
		s.Require().True(ok)
		got := map[string]string{}
		for _, held := range copies {
			if held.id == "drunk" || held.id == "coffee" || held.id == "second" {
				got[held.id] = held.giver
			}
		}
		return got
	}
	s.Require().Contains(holdings(), "drunk")
	batch := []encounter.GrantedStatus{
		{Member: keeper, Grant: encounter.StatusGrant{ID: "coffee", Until: &encounter.StatusUntil{Rounds: 1}}, From: byKeeper},
		{Member: receiver, Grant: encounter.StatusGrant{ID: "second"}, From: byKeeper},
	}
	s.Require().NoError(s.mgr.giveStatuses(ctx, s.scope, keeper, batch))
	s.Equal(map[string]string{"second": keeper}, holdings(), "the next grant cannot resurrect the expired benefit")
	entries, err := s.scope.enc.Story(&encounter.StoryInput{Audience: receiver})
	s.Require().NoError(err)
	reasons := map[string][]string{}
	for _, e := range entries {
		if peekBeat(e.Payload) != encounter.BeatActivationResult {
			continue
		}
		var body struct{ Result resultFields }
		s.Require().NoError(json.Unmarshal(e.Payload, &body))
		if body.Result.Kind == string(encounter.ResultStatusEnded) && body.Result.Name == "Drunk" {
			reasons[body.Result.Target] = append(reasons[body.Result.Target], body.Result.Reason)
		}
	}
	// On statuses the keeper's record is bookkeeping, no holding, and is not
	// told; the benefit it kept is let go by it (status.ReasonLetGo), the
	// courier's word for a kept giving its record ends.
	s.Equal(map[string][]string{receiver: {"let_go"}}, reasons,
		"one ending of the benefit, let go by the keeper's record, not a duplicate")
}

// poseOpen opens one window on the scope's ledger for a landing to answer.
func (s *LandSuite) poseOpen() interrupt.Window {
	posed, err := s.scope.ledger.Pose(&interrupt.PoseInput{
		Audience: core.EntityID("fighter"),
		Options:  []interrupt.Option{ledgerTake, ledgerDecline},
		Payload:  []byte(`{}`),
		At:       s.scope.baseline,
	})
	s.Require().NoError(err)
	return posed.Window
}

func areaIDs(enc *encounter.Encounter) map[string]bool {
	ids := map[string]bool{}
	for _, area := range enc.WorldView().SightAreas {
		ids[area.ID] = true
	}
	return ids
}

func (s *LandSuite) isOpen(id interrupt.WindowID) bool {
	open, err := s.scope.ledger.Open()
	s.Require().NoError(err)
	for _, w := range open {
		if w.ID == id {
			return true
		}
	}
	return false
}

// TestEveryOutputFieldLandsOnce: every field of one output lands exactly once,
// in the one order.
//
// The order is read off what each step leaves behind, probed at every point
// the landing calls out of itself: each repository read and write, and the
// Record, Window and Continue closures. adopt shows as the scope's roster
// kinds being re-read off the lent encounter and the areas as the area set
// changing; each is logged the first
// time a probe sees it. The window a resume answered was consumed before the
// resume, so a landing answers nothing.
func (s *LandSuite) TestEveryOutputFieldLandsOnce() {
	ctx := context.Background()
	before := s.scope.enc
	out := s.fullOutput()
	wantChecks, wantBreaks := out.ConcentrationChecks, out.ConcentrationBreaks
	// A stale roster, so the adopt step's re-read is visible.
	s.scope.standing.kinds = map[string]encounter.MemberKind{}

	var order []string
	seen := map[string]bool{}
	observe := func() {
		note := func(step string, happened bool) {
			if happened && !seen[step] {
				seen[step] = true
				order = append(order, step)
			}
		}
		note("adopt", len(s.scope.standing.kinds) > 0)
		areas := areaIDs(s.scope.enc)
		note("areas", areas["cloud"] && !areas["fog"])
	}
	s.probe.hear = func(event string) {
		observe()
		if event != "read" {
			order = append(order, event)
		}
	}

	records, windows, continues := 0, 0, 0
	var posedID interrupt.WindowID
	var told concentration
	var recordedOn *encounter.Encounter
	s.probe.armed = true
	result, err := s.mgr.land(ctx, s.scope, out, &landing{
		Record: func(enc *encounter.Encounter, c concentration) error {
			observe()
			order = append(order, "record")
			records++
			told, recordedOn = c, enc
			return nil
		},
		Window: func(*encounter.Encounter) error {
			observe()
			order = append(order, "window")
			windows++
			posedID = s.poseOpen().ID
			return nil
		},
		Continue: func(*encounter.Encounter) error {
			observe()
			order = append(order, "continue")
			continues++
			return nil
		},
	})
	s.probe.armed = false
	s.Require().NoError(err)
	s.Require().NotNil(result)

	s.Same(before, s.scope.enc, "the verb lent its encounter: nothing is loaded in its place")
	s.Equal(encounterDataKinds(worldMembers(before.WorldView())), s.scope.standing.kinds,
		"the roster is re-read off the lent encounter")
	s.Same(s.scope.enc, recordedOn, "a verb's landing records on the encounter it lent")
	s.Equal(1, s.characters.saved["fighter"], "the dirty character is saved once")
	s.Equal(3, s.characters.byID["fighter"].HitPoints)
	goblinHP := -1
	for _, npc := range s.scope.data.NPCs {
		if npc.ID == "goblin" {
			goblinHP = npc.HitPoints
		}
	}
	s.Equal(1, goblinHP, "the dirty monster is folded into the session record")
	s.Equal(1, records)
	s.Equal(wantChecks, told.Checks, "Record received exactly the output's checks")
	s.Equal(wantBreaks, told.Breaks, "Record received exactly the output's breaks")
	areas := areaIDs(s.scope.enc)
	s.True(areas["cloud"], "the opened area landed")
	s.False(areas["fog"], "the closed area ended")
	s.Equal(1, windows)
	s.True(s.isOpen(posedID), "the posed window is open")
	s.Equal(s.scope.ledger.ToData(), s.scope.data.Windows, "the session record carries the ledger")
	s.Equal(1, continues)
	s.Equal(1, s.encounters.saves, "the encounter is saved once")
	s.Equal(1, s.sessions.saves, "the session is saved once")
	s.Equal([]string{"adopt", "sheets", "record", "areas", "window", "continue", "commit"}, order)
}

// TestASeamLandingAdoptsAndCommitsNothing: a Live landing records on the
// encounter that called the seam, writes the sheets, and neither adopts nor
// commits — the calling verb does.
func (s *LandSuite) TestASeamLandingAdoptsAndCommitsNothing() {
	live := s.scope.enc
	out := s.fullOutput()
	var recordedOn *encounter.Encounter
	result, err := s.mgr.land(context.Background(), s.scope, out, &landing{
		Live: live,
		Record: func(enc *encounter.Encounter, _ concentration) error {
			recordedOn = enc
			return nil
		},
	})
	s.Require().NoError(err)
	s.Equal(&landed{}, result)
	s.Same(live, s.scope.enc, "a seam's landing adopts nothing")
	s.Same(live, recordedOn, "Record received Live")
	s.Equal(1, s.characters.saved["fighter"], "the sheets are still written")
	s.Zero(s.encounters.saves, "nothing commits the encounter")
	s.Zero(s.sessions.saves, "nothing commits the session")
}

// TestAnOutputCarryingAWorldIsRefused: every resolution here is lent the
// encounter (rpg-project#753, T12), so a world on the output came from one that
// loaded its own. Landing it would drop that world; it is refused, and nothing
// is written.
func (s *LandSuite) TestAnOutputCarryingAWorldIsRefused() {
	out := s.fullOutput()
	out.World = s.scope.enc.WorldView()
	_, err := s.mgr.land(context.Background(), s.scope, out, &landing{Record: func(*encounter.Encounter, concentration) error {
		s.Fail("a refused landing records nothing")
		return nil
	}})
	s.Require().ErrorIs(err, ErrInvalidWorld)
	s.Zero(s.characters.saved["fighter"], "no sheet is written")
	s.Zero(s.encounters.saves)
	s.Zero(s.sessions.saves)
}

// TestALandingWithNoRecordStepTellsTheConcentrationItIsHanded: a landing that
// declares no record step tells the break it is handed through the encounter's
// verb for it, as a boundary does, and commits. No landing refuses a break and
// none drops one.
func (s *LandSuite) TestALandingWithNoRecordStepTellsTheConcentrationItIsHanded() {
	out := s.fullOutput()
	out.ConcentrationChecks = nil
	out.ConcentrationBreaks[0].Reason = "damage"
	_, err := s.mgr.land(context.Background(), s.scope, out, &landing{})
	s.Require().NoError(err)
	s.Equal(1, s.encounters.saves, "the landing commits")
	entries, err := s.scope.enc.Story(&encounter.StoryInput{Audience: "fighter"})
	s.Require().NoError(err)
	told := 0
	for _, e := range entries {
		if strings.Contains(string(e.Payload), `"beat":"`+encounter.BeatConcentrationEnded+`"`) {
			told++
		}
	}
	s.Equal(1, told, "the break is told once")
}

// TestALandingSkipsSavesAfterItsRecordClosesTheRun uses the same live landing
// twice: first to tell a save, then with the record step firing an ending.
func (s *LandSuite) TestALandingSkipsSavesAfterItsRecordClosesTheRun() {
	enc := s.scope.enc
	source := encounter.SpellIdentity{Ref: "site:statuses:dazed", Name: "Dazed"}
	out := &resolution.Output{Saved: []resolution.SaveToTell{{
		Source: source,
		Save: encounter.CastSave{Saver: "fighter", Ability: "con", Roll: 3, Total: 3, DC: 10,
			Calculation: &encounter.RollCalculation{Total: 3, Components: []encounter.RollComponent{{
				Source: encounter.RollSource{Ref: source.Ref, Name: source.Name, SourceID: "fighter"},
				Dice: &encounter.DiceTrace{Notation: "1d20", DieSize: 20,
					OriginalRolls: []int{3}, FinalRolls: []int{3}, Subtotal: 3},
			}}}},
	}}}
	closeRun := false
	land := &landing{Live: enc, Record: func(enc *encounter.Encounter, _ concentration) error {
		if !closeRun {
			return nil
		}
		_, err := enc.End(&encounter.EndInput{Ending: "withdraw"})
		return err
	}}
	read := func() []string {
		entries, err := enc.Story(&encounter.StoryInput{Audience: "fighter"})
		s.Require().NoError(err)
		var beats []string
		for _, e := range entries {
			if beat := peekBeat(e.Payload); beat == encounter.BeatSaved || beat == encounter.BeatEnded {
				beats = append(beats, beat)
			}
		}
		return beats
	}
	_, err := s.mgr.land(context.Background(), s.scope, out, land)
	s.Require().NoError(err)
	s.Require().Equal([]string{encounter.BeatSaved}, read())

	closeRun = true
	_, err = s.mgr.land(context.Background(), s.scope, out, land)
	s.Require().NoError(err)
	s.Equal([]string{encounter.BeatSaved, encounter.BeatEnded}, read())
}

// TestALandingThatCanNeverCarryConcentrationRefusesItAloud: a strike paused
// before its roll and a movement with no outcome settle nothing for
// concentration to follow, so handed some they refuse with their own sentence
// rather than tell it through the default or drop it.
func (s *LandSuite) TestALandingThatCanNeverCarryConcentrationRefusesItAloud() {
	for name, tc := range map[string]struct {
		landing func(out *resolution.Output) *landing
		want    string
	}{
		"a strike paused before its roll": {
			landing: func(out *resolution.Output) *landing {
				return s.mgr.attackLanding(s.scope, nil, windowStory{}, out, nil)
			},
			want: "1 concentration checks and 1 breaks handed to a strike paused before its roll, which carries none",
		},
		"a movement with no outcome": {
			landing: func(out *resolution.Output) *landing {
				l, _, err := s.mgr.stepLanding(s.scope, nil, windowStory{}, out)
				s.Require().NoError(err)
				return l
			},
			want: "1 concentration checks and 1 breaks handed to a movement with no outcome, which carries none",
		},
	} {
		s.Run(name, func() {
			out := s.fullOutput()
			out.ConcentrationBreaks[0].Reason = "damage"
			_, err := s.mgr.land(context.Background(), s.scope, out, tc.landing(out))
			s.Require().ErrorIs(err, ErrInvalidWorld)
			s.Contains(err.Error(), tc.want)
		})
	}
}

// TestTheAreasLandBeforeTheWindow pins the area step before the window step:
// a window that fails finds the areas already landed, and the failure reports
// the sheets that landed before it (R10).
func (s *LandSuite) TestTheAreasLandBeforeTheWindow() {
	out := s.fullOutput()
	var areasAtWindow map[string]bool
	_, err := s.mgr.land(context.Background(), s.scope, out, &landing{
		Record: func(*encounter.Encounter, concentration) error { return nil },
		Window: func(enc *encounter.Encounter) error {
			areasAtWindow = areaIDs(enc)
			return fmt.Errorf("%w: refused", ErrInvalidSession)
		},
	})
	s.Require().ErrorIs(err, ErrInvalidSession)
	var saveErr *SaveError
	s.Require().ErrorAs(err, &saveErr, "a failure after the sheets landed reports them")
	s.Contains(saveErr.Report.Written, "character:fighter")
	s.True(areasAtWindow["cloud"], "the areas landed before the window was posed")
	s.False(areasAtWindow["fog"])
	s.Zero(s.encounters.saves, "a failed landing commits nothing")
}

// shownTo is the words shown to who in the scope's encounter, in order.
func (s *LandSuite) shownTo(who string) []string {
	entries, err := s.scope.enc.Story(&encounter.StoryInput{Audience: encounter.MemberID(who)})
	s.Require().NoError(err)
	var words []string
	for _, e := range entries {
		var p struct{ Beat, Words string }
		s.Require().NoError(json.Unmarshal(e.Payload, &p))
		if p.Beat == encounter.BeatShown && p.Words != "" {
			words = append(words, p.Words)
		}
	}
	return words
}

// TestAStepASheetRefusedIsToldToItsHolder is rpg-toolkit#3205's session
// half: a grant the fighter's sheet refused (no turn to bank into) is told
// to the fighter alone, the held copy's name (never its id), the step and
// the sheet's words; a
// refusal held by a place (no member, no screen) is told to nobody and
// fails nothing. Why is shown as given. Mutants: land never telling
// Refused; the place's refusal failing the landing.
func (s *LandSuite) TestAStepASheetRefusedIsToldToItsHolder() {
	out := &resolution.Output{Refused: []resolution.RefusedStep{
		{Holder: "fighter", Status: "frenzied", Name: "Frenzied", Link: "rage:1", Step: "grants one bonus melee attack", Why: "no turn to hold it"},
		{Holder: "cellar", Status: "restful", Name: "Restful", Step: "grants one bonus melee attack", Why: "cellar has no sheet in this call"},
	}}
	_, err := s.mgr.land(context.Background(), s.scope, out, &landing{Live: s.scope.enc})
	s.Require().NoError(err)
	s.Equal([]string{"Frenzied grants one bonus melee attack: no turn to hold it"}, s.shownTo("fighter"))
	s.Empty(s.shownTo("goblin"), "the holder alone is told")
}

// TestAStepOfAStatusNoPlayerIsToldOfIsToldNowhere: a refused step names its
// status to its holder ([resolution.RefusedStep.Name]), and resolution hands
// a quiet status's refused step back as any (rpg-toolkit#3294 quiets its
// givings and endings, not its refusals). The landing asks the verb's game
// ([status.Game.Quiet]) and tells neither the rulebook's quiet yet_to_act
// nor a world status declared told never, while a told status's refusal
// beside them is still told. Mutants: tellRefused not asking quietness; the
// landing asking the rulebook's game alone (the world's told-never status
// then told).
func (s *LandSuite) TestAStepOfAStatusNoPlayerIsToldOfIsToldNowhere() {
	ctx := context.Background()
	watched := json.RawMessage(`{"name":"Watched","told":"never","maintenance":[{"ends_on":"rest"}],"again":"refused"}`)
	s.mgr.worldStatuses = fixedWorldStatuses{"sess": {"watched": watched}}
	s.scope.forgetGame()
	game, err := s.scope.game()
	s.Require().NoError(err)
	s.Require().True(game.Quiet("watched"), "fixture: the world's status declares told never")
	s.Require().True(game.Quiet("yet_to_act"), "fixture: the rulebook's yet_to_act is quiet")

	out := &resolution.Output{Refused: []resolution.RefusedStep{
		{Holder: "fighter", Status: "watched", Name: "Watched", Why: "cannot be held: no"},
		{Holder: "fighter", Status: "yet_to_act", Name: "Yet To Act", Why: "cannot be held: no"},
		{Holder: "fighter", Status: "frenzied", Name: "Frenzied", Step: "grants one bonus melee attack", Why: "no turn to hold it"},
	}}
	_, err = s.mgr.land(ctx, s.scope, out, &landing{Live: s.scope.enc})
	s.Require().NoError(err)
	s.Equal([]string{"Frenzied grants one bonus melee attack: no turn to hold it"}, s.shownTo("fighter"),
		"the told status alone is shown; neither quiet one is named")
}

// TestACheckStepOfAStatusNoPlayerIsToldOfIsToldNowhere is the check path's
// half of the test above: a check's refusals (resolution.CheckOutput.Refused)
// are held on the verb's scope and told at its commit
// ([writeScope.tellHeldTakes]), asking the verb's world game, so a world
// status declared told never is named nowhere there either. Mutant: the
// held refusals told with the rulebook's game alone.
func (s *LandSuite) TestACheckStepOfAStatusNoPlayerIsToldOfIsToldNowhere() {
	watched := json.RawMessage(`{"name":"Watched","told":"never","maintenance":[{"ends_on":"rest"}],"again":"refused"}`)
	s.mgr.worldStatuses = fixedWorldStatuses{"sess": {"watched": watched}}
	s.scope.forgetGame()
	s.scope.heldRefused = []resolution.RefusedStep{
		{Holder: "fighter", Status: "watched", Name: "Watched", Step: "offers", Why: "Depends on whether the one rolling is within 60 feet of you"},
		{Holder: "fighter", Status: "frenzied", Name: "Frenzied", Step: "offers", Why: "Depends on whether the one rolling is within 60 feet of you"},
	}
	s.Require().NoError(s.scope.tellHeldTakes())
	s.Equal([]string{"Frenzied offers: Depends on whether the one rolling is within 60 feet of you"}, s.shownTo("fighter"),
		"the told status alone is shown; the world's told-never status is not named")
	s.Empty(s.scope.heldRefused, "told once")
}

// TestARefusedStepWithNoNameIsRefusedNotShownByItsID: the words a refused
// step is shown in name the held copy as a player sees it
// ([resolution.RefusedStep.Name]); a refusal naming nothing is a malformed
// answer, refused, and its id is never shown in its place.
func (s *LandSuite) TestARefusedStepWithNoNameIsRefusedNotShownByItsID() {
	err := tellRefused(s.scope.enc, nil, []resolution.RefusedStep{
		{Holder: "fighter", Status: "frenzied", Step: "grants one bonus melee attack", Why: "no turn to hold it"},
	})
	s.Require().ErrorIs(err, ErrInvalidWorld)
	s.Empty(s.shownTo("fighter"), "nothing is shown")
}

// TestAFirstRestCarriesWhatItsSheetsRefused: a first admission's long rest
// hears a status whose step grants turn capacity; a rest has no turn, so the
// sheet refuses it, and the rest hands the refusal back for the admitting
// verb to tell once its rester stands ([tellRefused]). No word a host can
// author says a grant yet, so the status is joined to the verb's game in the
// rules' own shape. Mutant: the rest's Refused dropped.
func (s *LandSuite) TestAFirstRestCarriesWhatItsSheetsRefused() {
	const restful = "restful"
	game, err := s.scope.game()
	s.Require().NoError(err)
	shaped, err := game.WithShapes(map[string]json.RawMessage{restful: json.RawMessage(
		`{"again":"replace","effects":[{"on":["long_rest"],"do":[{"kind":"grant","capacity":{"bonus_melee_attack":1}}]}]}`)})
	s.Require().NoError(err)
	s.scope.standing.facts.game = shaped
	record, err := s.characters.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	record.Statuses = append(record.Statuses, status.Data{ID: restful})

	_, told, err := s.mgr.restOnFirstAdmission(context.Background(), s.scope, record)
	s.Require().NoError(err)
	refused := told.refused
	s.Require().Len(refused, 1, "the rest's refusal is handed back, not dropped")
	s.Equal("fighter", refused[0].Holder)
	s.Equal(restful, refused[0].Status)
	s.NotEmpty(refused[0].Why)
}

// givenToldTo is the names of the status-given results told to who.
func (s *LandSuite) givenToldTo(who string) []string {
	entries, err := s.scope.enc.Story(&encounter.StoryInput{Audience: encounter.MemberID(who)})
	s.Require().NoError(err)
	var names []string
	for _, e := range entries {
		var p struct {
			Beat   string
			Result struct{ Kind, Name string }
		}
		s.Require().NoError(json.Unmarshal(e.Payload, &p))
		if p.Beat == encounter.BeatActivationResult && p.Result.Kind == string(encounter.ResultStatusGiven) {
			names = append(names, p.Result.Name)
		}
	}
	return names
}

// TestAStatusGivenOnACheckRollIsHeldAndToldAtTheCommit: a check runs inside
// an encounter call ([checkSeam]), so a status a held status's step gives
// on its roll ([resolution.CheckOutput.Given]) is held on the verb's scope
// and told when the verb tells its held takes, at its commit, to whoever
// sees the holder. No rulebook status and no word a host can author gives
// on a roll, so the status is joined to the verb's game in the rules' own
// shape, and the check is resolved through the seam's one door
// ([Manager.resolveStagedCheck]). Mutants: the check's Given not held; the
// held givings not told.
func (s *LandSuite) TestAStatusGivenOnACheckRollIsHeldAndToldAtTheCommit() {
	const wearying = "wearying"
	game, err := s.scope.game()
	s.Require().NoError(err)
	shaped, err := game.WithShapes(map[string]json.RawMessage{wearying: json.RawMessage(
		`{"title":"Wearying","again":"stack","effects":[{"on":["rolled"],"do":[{"kind":"apply","status":"exhaustion","to":"holder"}]}]}`)})
	s.Require().NoError(err)
	s.scope.standing.facts.game = shaped
	record, err := s.characters.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	record.Statuses = append(record.Statuses, status.Data{ID: wearying})
	s.Require().NoError(s.characters.SaveCharacter(context.Background(), record))
	s.Require().NoError(s.mgr.stageCheck(context.Background(), s.scope, "member", "fighter"))

	verdict, err := s.mgr.resolveStagedCheck(s.scope, "fighter", []encounter.CheckApproach{{Ability: "str", DC: 1}}, nil)
	s.Require().NoError(err)
	s.Require().True(verdict.Beaten)
	s.Empty(s.givenToldTo("fighter"), "nothing is told inside the encounter's call")

	s.Require().NoError(s.scope.tellHeldTakes())
	s.Equal([]string{"Exhaustion"}, s.givenToldTo("fighter"), "the roll's exhaustion is told to its holder, once")
	s.Require().NoError(s.scope.tellHeldTakes())
	s.Equal([]string{"Exhaustion"}, s.givenToldTo("fighter"), "and not again")
}

// TestALeaverWhoRejoinedInTheSameVerbKeepsItsEconomy: the departure clearing
// reads each member's LAST move in the commit's settlement
// ([Manager.exitDepartedCombatants], rpg-project#2074): left and then joined
// again inside one verb is in a fight, its economy kept; joined and then
// left is cleared. No door walks a member out of a fight and back in within
// one verb today, so the settlement is handed in. Mutant: clearing on any
// leave.
func (s *LandSuite) TestALeaverWhoRejoinedInTheSameVerbKeepsItsEconomy() {
	ctx := context.Background()
	economy := func() *character.ActionEconomyData {
		record, err := s.mgr.sheetsFor(s.scope).load(ctx, "member", "fighter")
		s.Require().NoError(err)
		return record.ActionEconomy
	}
	s.Require().NotNil(economy(), "precondition: the fighter's turn holds an economy")

	s.Require().NoError(s.mgr.exitDepartedCombatants(ctx, s.scope, &encounter.SettlementOutput{
		LeftFights:   []encounter.MemberLeftFight{{Seq: 5, Member: "fighter"}},
		JoinedFights: []encounter.MemberJoinedFight{{Seq: 7, Member: "fighter"}},
	}))
	s.NotNil(economy(), "out and back in: in a fight, the economy kept")

	s.Require().NoError(s.mgr.exitDepartedCombatants(ctx, s.scope, &encounter.SettlementOutput{
		JoinedFights: []encounter.MemberJoinedFight{{Seq: 7, Member: "fighter"}},
		LeftFights:   []encounter.MemberLeftFight{{Seq: 5, Member: "fighter"}, {Seq: 9, Member: "fighter"}},
	}))
	s.Nil(economy(), "in and out again: the last move is a leave, cleared")
}
