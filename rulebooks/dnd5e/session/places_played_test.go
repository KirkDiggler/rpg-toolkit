// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// AN AUTHOR'S PLACES, PLAYED (rpg-project#1932, B3). The gift site with two
// places of the rulebook's fog, both in the party's sight and neither over it
// (a seat inside heavy fog sees nothing, the shelf included): smoke standing
// from launch, and a cloud a lever on the shelf opens, a guard's line clears,
// and that lasts two rounds once open. Played through the doors: launch, the
// lever, the line, world rounds by waiting, and a restart mid-run. Fog hurts
// nobody, so what a round heard at a place DOES is played with a burning pit
// once the root releases its occupant words.
type PlacesPlayedSuite struct {
	suite.Suite
	scene *giveScene
}

func TestPlacesPlayedSuite(t *testing.T) { suite.Run(t, new(PlacesPlayedSuite)) }

const (
	placesWritten = "\nplaces:\n" +
		"  - { id: smoke, name: Smoke, cells: [{ r: 12, q: [[-9, -8]] }], holds: fog_cloud, opens: launch }\n" +
		"  - { id: cloud, name: Cloud, cells: [{ r: 8, q: [[0, 1]] }], holds: fog_cloud, opens: named, until: { rounds: 2 } }\n" +
		"\nroom:\n"
	leverWritten = "          - id: pull\n            do: You pull the lever.\n            seen: pulls a lever\n" +
		"            success:\n              - { say: Smoke pours out., open_place: cloud }\n" +
		"          - id: search\n"
	clearWritten = "      - id: clear-air\n        say: Clear the air.\n        success:\n" +
		"          - { say: As you wish., close_place: cloud }\n      - id: hand-key\n"
)

func (s *PlacesPlayedSuite) SetupTest() {
	t := s.T()
	scene := &giveScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &giveDice{}}
	scene.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))
	scene.repo = &giveSaves{fakeCharacters: scene.chars}
	scene.manager()
	compiled, err := dungeonspec.Load([]byte(givenSiteText(t,
		"\nroom:\n", placesWritten,
		"          - id: search\n", leverWritten,
		"      - id: hand-key\n", clearWritten)))
	s.Require().NoError(err)
	_, err = scene.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "gift-site", Dungeon: &compiled, Party: []string{"alice", "bob"},
	})
	s.Require().NoError(err)
	lookAgainLive(t, scene.mgr, scene.repo.fakeCharacters, scene.sess, "sess")
	s.scene = scene
}

// areas is the places alice is shown, by name.
func (s *PlacesPlayedSuite) areas() map[string]session.SightArea {
	s.T().Helper()
	out, err := s.scene.mgr.Areas(context.Background(), &session.ViewInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	byName := map[string]session.SightArea{}
	for _, a := range out {
		byName[a.Name] = a
	}
	return byName
}

// held is what the saved session says the place holds.
func (s *PlacesPlayedSuite) held(place string) []status.Data {
	return s.scene.sess.byID["sess"].Places[place]
}

func (s *PlacesPlayedSuite) pull() {
	s.T().Helper()
	ctx := context.Background()
	revision, err := offeredRevision(ctx, s.scene.mgr, "sess", "alice", "", "shelf", "pull")
	s.Require().NoError(err)
	_, err = s.scene.mgr.Interact(ctx, &session.InteractInput{
		Session: "sess", Actor: "alice", Prop: "shelf", OptionID: "pull", Revision: revision,
	})
	s.Require().NoError(err)
}

func (s *PlacesPlayedSuite) wait() {
	s.T().Helper()
	_, err := s.scene.mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
}

// Catches a launch place that stands without its status, or one shown
// without its name or its status's ref.
func (s *PlacesPlayedSuite) TestASmokeOpenAtLaunchHoldsItsStatusAndIsShown() {
	smoke, ok := s.areas()["Smoke"]
	s.Require().True(ok, "the smoke stands from launch")
	s.Equal(status.RefOf(status.FogCloudID).String(), smoke.Ref)
	s.NotEmpty(smoke.Cells)
	held := s.held("smoke")
	s.Require().Len(held, 1, "the smoke holds its status")
	s.Equal(status.FogCloudID, held[0].ID)
	s.Equal("place:smoke", held[0].Link)
	s.NotContains(s.areas(), "Cloud", "the cloud is named, not standing")
}

// Catches a lever's open_place or a line's close_place that changes only one
// of the place's two owners, or a place that does not survive a restart.
func (s *PlacesPlayedSuite) TestALeverOpensTheCloudAndALineClosesItAcrossARestart() {
	s.pull()
	s.Contains(s.areas(), "Cloud", "the lever opened the cloud")
	s.Len(s.held("cloud"), 1, "and the cloud holds its status")

	s.scene.manager() // a restart over the same saved world
	s.Contains(s.areas(), "Cloud", "the cloud stands after a restart")
	s.Contains(s.areas(), "Smoke")

	s.Require().NoError(s.scene.say("alice", "guard-1", "clear-air"))
	s.NotContains(s.areas(), "Cloud", "the line closed the cloud")
	s.Empty(s.held("cloud"), "and it holds nothing")
	s.NotContains(s.scene.sess.byID["sess"].PlaceUntil, "cloud", "its count is gone")
	s.Contains(s.areas(), "Smoke", "the smoke is untouched")

	s.scene.manager()
	s.NotContains(s.areas(), "Cloud", "a place closed in a run stays closed on load")
}

// Catches a place's own count that never runs out, or runs out early.
func (s *PlacesPlayedSuite) TestTheCloudClosesWhenItsTwoRoundsRunOut() {
	s.pull()
	s.wait()
	s.Contains(s.areas(), "Cloud", "one round in, the cloud stands")
	s.wait()
	s.NotContains(s.areas(), "Cloud", "two rounds in, it is gone")
	s.Empty(s.held("cloud"))
	s.Contains(s.areas(), "Smoke", "the smoke has no count of its own")
}

// Catches world rounds outside a fight that the places stop following.
func (s *PlacesPlayedSuite) TestWorldRoundsOutsideAFightAreHeardAtThePlaces() {
	before := s.scene.sess.byID["sess"].WorldRoundHeard
	s.wait()
	s.wait()
	enc, err := s.scene.mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	s.Equal(enc.WorldRound(), s.scene.sess.byID["sess"].WorldRoundHeard, "every round the world reached is heard")
	s.Greater(s.scene.sess.byID["sess"].WorldRoundHeard, before)
}
