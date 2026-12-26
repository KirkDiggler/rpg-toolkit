// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// world_of_test.go is the host's one door to the world a character's sheet
// is read over outside a verb ([session.Manager.WorldOf], rpg-project#1932):
// the seat names the run, the run names its world, the world's list is the
// host's (or the interim one). The host joins it to the rulebook's in the
// root and sets it on the sheet; these pin that the list it is given is the
// run's own, and what a read over it shows.

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type WorldOfSuite struct {
	suite.Suite
	scene *statusScene
}

func TestWorldOfSuite(t *testing.T) { suite.Run(t, new(WorldOfSuite)) }

// SetupTest launches the thing-gives-a-status site in its own world, over
// the interim list, and has alice drink the tonic: she holds the world's
// Bull's strength.
func (s *WorldOfSuite) SetupTest() {
	s.scene = launchWorldScene(s.T(), nil, fighter("alice", 40), fighter("bob", 40))
	s.scene.givenBy("alice", "give-tonic")
	s.scene.activate("alice", s.scene.rowsNamed("alice", tonicRow)[0].ID)
	s.Require().Equal([]string{worldBulls}, s.scene.heldIDs("alice"), "control: she holds the world's status")
}

func (s *WorldOfSuite) worldOf(mgr *session.Manager, character string) *session.WorldOfOutput {
	s.T().Helper()
	out, err := mgr.WorldOf(context.Background(), &session.WorldOfInput{Character: character})
	s.Require().NoError(err)
	s.Require().NotNil(out.Statuses, "never nil")
	return out
}

// read is the host's read of member's stored sheet over the list it was
// given: the root's game of the rulebook and that list, set on the sheet,
// and the sheet's own row for the world's status ([character.Character.HeldStatusView],
// the read a host makes).
func (s *WorldOfSuite) read(member string, list map[string]json.RawMessage) status.StatusRow {
	s.T().Helper()
	game, err := status.RulebookGame().WithWorld(list)
	s.Require().NoError(err)
	sheet, err := character.Load(context.Background(), s.scene.stored(member))
	s.Require().NoError(err)
	sheet.ReadStatusesIn(game)
	_, err = sheet.StatusLimits()
	s.Require().NoError(err, "the sheet reads in the game it is given")
	view, err := sheet.HeldStatusView(&character.HeldStatusViewInput{})
	s.Require().NoError(err, "the sheet's rows read in the game it is given")
	for _, row := range view.Statuses {
		if row.Ref.ID == worldBulls {
			return row
		}
	}
	s.FailNow("no row for the world's status")
	return status.StatusRow{}
}

// Catches a door that reads a list other than the run's: the seated
// character is given the run, its world, and exactly the list a verb plays,
// and her held world status reads as playing over it.
func (s *WorldOfSuite) TestASeatedCharacterIsGivenHerRunsWorld() {
	out := s.worldOf(s.scene.mgr, "alice")
	s.Equal("sess", out.Session)
	s.Equal("sess", out.World, "launched in the world of the run's own id")
	verbs, err := session.RunWorldStatuses(s.scene.sess).GetWorldStatuses(context.Background(), "sess")
	s.Require().NoError(err)
	s.Equal(verbs, out.Statuses, "the list a verb plays")
	s.Contains(out.Statuses, worldBulls)
	s.Empty(s.read("alice", out.Statuses).Inert, "Bull's strength plays in her run's game")
}

// Catches a read that fails closed for want of a game: with no game set, a
// world status the rulebook lacks refuses the read; with the run's set it
// reads (the reason the host must always set one).
func (s *WorldOfSuite) TestTheSheetNeedsTheGameItIsGiven() {
	sheet, err := character.Load(context.Background(), s.scene.stored("alice"))
	s.Require().NoError(err)
	_, err = sheet.StatusLimits()
	s.Require().ErrorIs(err, status.ErrNotInGame, "control: over the rulebook alone it fails closed")
	_, err = sheet.HeldStatusView(&character.HeldStatusViewInput{})
	s.Require().ErrorIs(err, status.ErrNotInGame, "and so do the sheet's rows")
}

// Catches a gone run read as an error, or as some other run's list: a seat
// naming a run that is gone gives no world, and her held world status reads
// inert "gone" over the rulebook's game.
func (s *WorldOfSuite) TestASeatOnARunThatIsGoneHasNoWorld() {
	delete(s.scene.sess.byID, "sess")
	out := s.worldOf(s.scene.mgr, "alice")
	s.Empty(out.Session)
	s.Empty(out.World)
	s.Empty(out.Statuses)
	s.Equal(status.InertGone, s.read("alice", out.Statuses).Inert)
}

// Catches an unseated character refused: one who holds no seat has no
// world, and no error.
func (s *WorldOfSuite) TestAnUnseatedCharacterHasNoWorld() {
	out := s.worldOf(s.scene.mgr, "carol")
	s.Empty(out.Session)
	s.Empty(out.World)
	s.Empty(out.Statuses)
}

// fixedWorlds is a host's own world list: one list per world id.
type fixedWorlds map[string]map[string]json.RawMessage

func (w fixedWorlds) GetWorldStatuses(_ context.Context, world string) (map[string]json.RawMessage, error) {
	if w[world] == nil {
		return map[string]json.RawMessage{}, nil
	}
	return w[world], nil
}

// failingWorlds is a host's world list that fails.
type failingWorlds struct{}

func (failingWorlds) GetWorldStatuses(context.Context, string) (map[string]json.RawMessage, error) {
	return nil, errors.New("the world store is down")
}

// manager is a second manager over the scene's stores (its seats live in
// the session it launched, so the same run is found), with worlds as the
// host's world list.
func (s *WorldOfSuite) manager(worlds session.WorldStatusRepository) *session.Manager {
	s.T().Helper()
	mgr, err := session.NewManager(&session.Config{
		WorldStatuses: worlds, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: s.scene.seats, CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.scene.sess, Encounters: s.scene.encs, Characters: s.scene.chars,
	})
	s.Require().NoError(err)
	return mgr
}

// Catches the interim list read when the host has its own: a host's list
// is the one given, by the run's world id.
func (s *WorldOfSuite) TestAHostsOwnListIsTheOneGiven() {
	own := map[string]json.RawMessage{"host-only": json.RawMessage(`{"title":"Host only"}`)}
	out := s.worldOf(s.manager(fixedWorlds{"sess": own}), "alice")
	s.Equal("sess", out.Session)
	s.Equal(own, out.Statuses)
}

// Catches a failing world list swallowed: the host's list failing fails
// the door, naming the character.
func (s *WorldOfSuite) TestAFailingListFailsTheDoor() {
	_, err := s.manager(failingWorlds{}).WorldOf(context.Background(), &session.WorldOfInput{Character: "alice"})
	s.Require().Error(err)
	s.ErrorContains(err, "the world store is down")
	s.ErrorContains(err, `"alice"`)
}

func (s *WorldOfSuite) TestNilInputAndNoCharacterAreRefused() {
	_, err := s.scene.mgr.WorldOf(context.Background(), nil)
	s.ErrorIs(err, session.ErrNilInput)
	_, err = s.scene.mgr.WorldOf(context.Background(), &session.WorldOfInput{})
	s.ErrorIs(err, session.ErrNoCharacter)
}
