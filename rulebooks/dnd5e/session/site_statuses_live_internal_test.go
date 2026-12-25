// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// site_statuses_live_internal_test.go is A SITE'S STATUS GIVEN AS A STATUS
// (statuses-are-data, session plan P1): with statuses live and no creature
// holding a condition, a line's status reaches its receiver through
// resolution's GiveStatus on the verb's game, under the giving's application
// as its link; a second giving follows the status's own again; its rounds are
// one count the rules report; and a lapse ends it by that link.

// siteLiveStatuses are the statuses the cook's lines give, as the author
// wrote them, by id.
var siteLiveStatuses = map[string]string{
	"warmed-up": `{"name":"Warmed up","changes":[{"initiative":1}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
	"renewed":   `{"name":"Renewed","changes":[{"initiative":1}],"maintenance":[{"ends_on":"run"}],"again":"starts over"}`,
	"gust":      `{"name":"Gust","changes":[{"initiative":1}],"maintenance":[{"ends_on":"next turn"}],"again":"refused"}`,
	"quick":     `{"name":"Quick","changes":[{"initiative":1}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
	"chorus":    `{"name":"Chorus","kept_by":"giver","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
	"marched-to-the-cells": `{"name":"Marched to the cells","when_given":["fade_out",` +
		`{"words":"The guards march you to the cells."},{"rounds":5},{"relocate":"region-cells"},"fade_in"]}`,
}

// siteLiveRounds is how many rounds a line's `quick` lasts.
const siteLiveRounds = 2

// SiteStatusesLiveSuite gives site statuses on the statuses path.
type SiteStatusesLiveSuite struct {
	suite.Suite
	ctx      context.Context
	sessions *strikeSessions
	chars    *strikeCharacters
	encs     *strikeEncounters
	mgr      *Manager
}

func TestSiteStatusesLiveSuite(t *testing.T) { suite.Run(t, new(SiteStatusesLiveSuite)) }

func (s *SiteStatusesLiveSuite) SetupTest() {
	s.ctx = context.Background()
	s.sessions = &strikeSessions{byID: map[string]*SessionData{}}
	s.chars = &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	s.encs = &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{rolls: []int{10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10}}, TurnDriver: Pass{},
		Sessions: s.sessions, Encounters: s.encs, Characters: s.chars,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	s.launch(true)
}

// launch is alice and bob beside a neutral cook whose lines give each of
// [siteLiveStatuses] to the speaker ("give-<id>"), with a cells region to
// the south. Nobody holds a condition, so every call takes the statuses path.
//
// With strip false the cook keeps its sheet's conditions, so a call whose
// cast includes it stays on the legacy path.
func (s *SiteStatusesLiveSuite) launch(strip bool) {
	cook := monsterAt("cook", refs.Monsters.Goblin().String(), 4, 0)
	cook.Faction = "kitchen"
	for id, doc := range siteLiveStatuses {
		line := statusesGameLine("give-"+id, id, doc)
		if id == "quick" {
			line.Grants[0].Consequence.ApplyStatus.Until = &encounter.StatusUntil{Rounds: siteLiveRounds}
		}
		cook.Options = append(cook.Options, line)
	}
	launchScene(s.T(), s.mgr, scene{
		Field: encounter.FieldInput{
			Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("kitchen", 0, 0, 8, 4), rectRegion("region-cells", 0, 6, 4, 4)},
			Factions:     []encounter.FactionInput{{ID: "kitchen"}},
			Dispositions: []encounter.DispositionInput{{Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral}},
		},
		Endings:  []encounter.EndingInput{{Key: "withdraw", Trigger: encounter.TriggerExternal{}}},
		Party:    []sceneSeat{seatAt("alice", 2, 0), seatAt("bob", 3, 1)},
		Monsters: []dungeonspec.MonsterPlacement{cook},
	})
	for id, sheet := range s.chars.byID {
		s.Require().Empty(sheet.Conditions, "precondition: %s holds no condition", id)
	}
	// The cook is stripped to statuses only, as the flip will leave it: its
	// sheet's conditions (its traits and reactions) are dropped, so a giving
	// whose cast includes it takes the statuses path.
	npcs := s.sessions.byID["sess"].NPCs
	for i := range npcs {
		if !strip {
			break
		}
		npcs[i].Conditions = nil
	}
}

// say is alice saying the cook's line that gives id.
func (s *SiteStatusesLiveSuite) say(id string) {
	_, err := s.mgr.Speak(s.ctx, &SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "give-" + id})
	s.Require().NoError(err)
}

// held is every status alice's stored sheet holds under id.
func (s *SiteStatusesLiveSuite) held(id string) []status.Data {
	var out []status.Data
	for _, d := range s.chars.byID["alice"].Statuses {
		if d.ID == id {
			out = append(out, d)
		}
	}
	return out
}

// lapses is the saved run's timers for application.
func (s *SiteStatusesLiveSuite) lapses(application string) []encounter.StatusLapseData {
	var out []encounter.StatusLapseData
	for _, l := range s.encs.byID["sess"].Lapses {
		if l.Application == application {
			out = append(out, l)
		}
	}
	return out
}

// TestAGivingCarriesItsLink: alice is given `warmed-up` as a status, held
// under the giving's application as its link, and holds no condition for it.
func (s *SiteStatusesLiveSuite) TestAGivingCarriesItsLink() {
	s.say("warmed-up")

	held := s.held("warmed-up")
	s.Require().Len(held, 1, "alice holds the status")
	s.Equal(statusApplicationID("sess", "warmed-up", "alice", "cook"), held[0].Link, "under the giving's application")
	s.Empty(s.chars.byID["alice"].Conditions, "and no condition: the legacy giving did not run")
}

// TestTheRoundCountIsArmedOnce: a line's `quick` lasting two rounds arms one
// timer, the count the rules report on taken, under the giving's
// application; the legacy arm-or-clear arms no second.
func (s *SiteStatusesLiveSuite) TestTheRoundCountIsArmedOnce() {
	s.say("quick")

	application := statusApplicationID("sess", "quick", "alice", "cook")
	s.Require().Len(s.held("quick"), 1)
	armed := s.lapses(application)
	s.Require().Len(armed, 1, "one timer for the giving")
	s.Equal(status.CountRounds, armed[0].Count, "the status's own count, not the giving's unnamed one")
	s.Equal(encounter.MemberID("alice"), armed[0].Member)
}

// TestALapseEndsItByLink: two waits run `quick`'s rounds out; the lapse ends
// the status held under that link, and its timer is gone.
func (s *SiteStatusesLiveSuite) TestALapseEndsItByLink() {
	s.say("quick")
	s.say("warmed-up")
	application := statusApplicationID("sess", "quick", "alice", "cook")
	s.Require().Len(s.held("quick"), 1)

	for i := 0; i < siteLiveRounds; i++ {
		_, err := s.mgr.Wait(s.ctx, &WaitInput{Session: "sess", Member: "alice"})
		s.Require().NoError(err)
	}

	s.Empty(s.held("quick"), "the lapse ended the status under its link")
	s.Empty(s.lapses(application), "and no timer is left for it")
	s.Len(s.held("warmed-up"), 1, "a status under another link is untouched")
}

// TestASiteStatusGivenTwiceFollowsItsAgain: a second giving of an ignored
// status leaves the one holding; a second giving of a starts-over status
// starts it over, still one holding under the same link.
func (s *SiteStatusesLiveSuite) TestASiteStatusGivenTwiceFollowsItsAgain() {
	s.say("warmed-up")
	s.say("warmed-up")
	s.Len(s.held("warmed-up"), 1, "ignored: the second giving changes nothing")

	asked := s.ask("renewed")
	s.True(asked.given(), "a first giving is given")
	s.say("renewed")
	again := s.ask("renewed")
	s.True(again.answer.AlreadyHeld, "the second giving finds it held")
	s.True(again.answer.StartedOver, "and starts it over, as its again says")
	s.Require().NotNil(again.landing, "a started-over giving lands")
	s.Require().Len(again.landing.told, 1)
	s.Equal(&encounter.ConditionAddress{MemberID: "alice", ConditionKey: encounter.ConditionKey{
		ConditionRef: status.RefOf("renewed").String(), SourceID: statusApplicationID("sess", "renewed", "alice", "cook"),
	}}, again.landing.told[0].Address, "told at the address the rules name, not one read from conditions (heldAddress)")
	s.Len(s.held("renewed"), 1, "still one holding")
	s.Equal(statusApplicationID("sess", "renewed", "alice", "cook"), s.held("renewed")[0].Link)
}

// ask asks, and does not land, a giving of id to alice by the cook, the way
// a line's giving asks.
func (s *SiteStatusesLiveSuite) ask(id string) askedStatus {
	scope, err := s.mgr.openForChange(s.ctx, "speak", "sess")
	s.Require().NoError(err)
	g := encounter.GrantedStatus{Member: "alice", Grant: encounter.StatusGrant{ID: id, Status: json.RawMessage(siteLiveStatuses[id])}}
	roster, err := scope.enc.Members()
	s.Require().NoError(err)
	asked, refusal, err := s.mgr.askStatus(s.ctx, scope, "cook", roster, g, statusFromLine)
	s.Require().NoError(err)
	s.Require().NoError(refusal)
	s.True(asked.landing == nil || asked.landing.onStatuses, "the giving took the statuses path")
	return asked
}

// TestAKeptStatusGivesTheKeepersRecordOnlyWhenTaken: the cook's `chorus` is
// kept by its giver; alice taking it gives the cook the keeper's record under
// the same link, and a second giving, ignored, gives no second record.
func (s *SiteStatusesLiveSuite) TestAKeptStatusGivesTheKeepersRecordOnlyWhenTaken() {
	application := keptStatusApplicationID("sess", "chorus", "cook")
	s.say("chorus")
	s.say("chorus")

	held := s.held("chorus")
	s.Require().Len(held, 1, "alice holds the chorus once")
	s.Equal(application, held[0].Link, "under the giver's application")
	keeper, ok := npcSheet(s.sessions.byID["sess"], "cook")
	s.Require().True(ok)
	var records []status.Data
	for _, d := range keeper.Statuses {
		if d.ID == "chorus"+status.KeptSuffix {
			records = append(records, d)
		}
	}
	s.Require().Len(records, 1, "the keeper's record, once, only for the giving that was taken")
	s.Equal(application, records[0].Link)
}

// TestActsArriveInTheOrderWritten: marched to the cells answers its acts in
// the order written (fade out, words, five rounds, relocate, fade in) and is
// carried out: alice ends in the cells.
func (s *SiteStatusesLiveSuite) TestActsArriveInTheOrderWritten() {
	asked := s.ask("marched-to-the-cells")
	var kinds []status.WhenGivenKind
	for _, piece := range callerPieces(asked.answer.WhenGiven) {
		kinds = append(kinds, piece.Kind)
	}
	s.Equal([]status.WhenGivenKind{status.WhenGivenFadeOut, status.WhenGivenWords, status.WhenGivenRounds,
		status.WhenGivenRelocate, status.WhenGivenFadeIn}, kinds)

	s.say("marched-to-the-cells")
	enc, err := s.mgr.LoadWorldForTest(s.ctx, "sess")
	s.Require().NoError(err)
	members, err := enc.Members()
	s.Require().NoError(err)
	for _, m := range members {
		if m.ID == "alice" {
			region, ok := enc.RegionAt(m.Position)
			s.Require().True(ok)
			s.Equal(encounter.RegionID("region-cells"), region, "the relocation was carried out: alice is in the cells")
		}
	}
}

// TestAConditionHolderIsGivenOnTheLegacyPath: live, but the cook still holds
// its conditions, so the giving stays on the legacy path: alice is given the
// status as a condition and holds no status, and never both.
func (s *SiteStatusesLiveSuite) TestAConditionHolderIsGivenOnTheLegacyPath() {
	// SetupTest launched a stripped run; this one is launched anew, unstripped.
	delete(s.sessions.byID, "sess")
	delete(s.encs.byID, "sess")
	s.chars.byID["alice"] = strikeFixtureFighter("alice")
	s.launch(false)
	// LEGACY SUBJECT: the legacy giving for a condition holder. The mint
	// writes no condition blob, so the cook is given one, as a sheet from
	// before the flip held it; the test goes with that path.
	reaction, err := conditions.NewOpportunityAttackCondition("cook").ToJSON()
	s.Require().NoError(err)
	for i := range s.sessions.byID["sess"].NPCs {
		if s.sessions.byID["sess"].NPCs[i].ID == "cook" {
			s.sessions.byID["sess"].NPCs[i].Conditions = append(s.sessions.byID["sess"].NPCs[i].Conditions, reaction)
		}
	}

	s.say("quick")

	s.Empty(s.held("quick"), "no status: the legacy giving ran")
	s.NotEmpty(s.chars.byID["alice"].Conditions, "the status was given as a condition")
	s.Len(s.lapses(legacyStatusApplicationID("sess", "quick", "alice")), 1, "armed once, by the legacy arm-or-clear")
}

// TestACountIsLabelledByTheOneDecision: a sheet read by its statuses has its
// count labelled by the status held under the link, and nothing held there
// is no status at that application; a sheet that still holds a condition is
// read by its conditions alone, even with a status held under that link.
func (s *SiteStatusesLiveSuite) TestACountIsLabelledByTheOneDecision() {
	s.say("warmed-up")
	application := statusApplicationID("sess", "warmed-up", "alice", "cook")
	scope, err := s.mgr.openForChange(s.ctx, "wait", "sess")
	s.Require().NoError(err)

	label, err := s.mgr.statusIDAtApplication(s.ctx, scope, "alice", application)
	s.Require().NoError(err)
	s.Equal("warmed-up", label, "the status held under the link")
	_, err = s.mgr.statusIDAtApplication(s.ctx, scope, "alice", "no-such-giving")
	s.True(errors.Is(err, errNoStatusAtApplication), "nothing held under that link")

	alice := s.chars.byID["alice"]
	alice.Conditions = append(alice.Conditions, json.RawMessage(`{"ref":"dnd5e:conditions:opportunity_attack","member_id":"alice"}`))
	scope, err = s.mgr.openForChange(s.ctx, "wait", "sess")
	s.Require().NoError(err)
	_, err = s.mgr.statusIDAtApplication(s.ctx, scope, "alice", application)
	s.True(errors.Is(err, errNoStatusAtApplication), "a condition holder is read by its conditions, never its statuses")
}

// TestANextTurnStatusAwaitsNoTurnOnTheStatusesPath: a status ending at its
// holder's next turn, given on the statuses path, reports no next-turn wait:
// only a condition announces one, so [Manager.ruleWaitAt], which reads
// conditions, is never asked on this path.
func (s *SiteStatusesLiveSuite) TestANextTurnStatusAwaitsNoTurnOnTheStatusesPath() {
	asked := s.ask("gust")
	s.Require().True(asked.given())
	s.Require().NotNil(asked.landing)
	s.Require().NotNil(asked.landing.resolved)
	s.Empty(asked.landing.resolved.NextTurnsAwaited, "no condition attached, so no wait announced")
}

// TestACreatureHearsAStatusItIsGivenOnTheStatusesPath: the cook, read by its
// statuses, is replaced by a sheet that holds `warmed-up` beside the
// `prayed` it held before; the landing compares statuses, so what the
// creature has seen is both, with the giver read from the giving, and a
// keeper's record is not a holding.
func (s *SiteStatusesLiveSuite) TestACreatureHearsAStatusItIsGivenOnTheStatusesPath() {
	npcs := s.sessions.byID["sess"].NPCs
	npcs[0].Statuses = []status.Data{{ID: "prayed", Link: "before"}}
	scope, err := s.mgr.openForChange(s.ctx, "speak", "sess")
	s.Require().NoError(err)
	cook, ok := npcSheet(scope.data, "cook")
	s.Require().True(ok)
	dirty := *cook
	dirty.Statuses = []status.Data{
		{ID: "prayed", Link: "before"},
		{ID: "warmed-up", Link: "now", With: map[string]any{status.GiverHole: "alice"}},
		{ID: "chorus" + status.KeptSuffix, Link: "kept"},
	}
	scope.replaceMonsterSheet(&dirty)
	s.Equal([]heldCopy{{id: "prayed"}}, copiesOf(scope.statusSeen["cook"]), "what it held before is taken as seen")

	s.mgr.landStatusChanges(s.ctx, scope)

	s.Empty(scope.faults)
	s.Equal([]heldCopy{{id: "prayed"}, {id: "warmed-up", giver: "alice"}}, copiesOf(scope.statusSeen["cook"]),
		"the giving is heard with its giver, and the keeper's record is no holding")
}

// copiesOf is held's holdings in key order.
func copiesOf(held map[string]heldCopy) []heldCopy {
	out := make([]heldCopy, 0, len(held))
	for _, key := range heldKeys(held) {
		out = append(out, held[key])
	}
	return out
}
