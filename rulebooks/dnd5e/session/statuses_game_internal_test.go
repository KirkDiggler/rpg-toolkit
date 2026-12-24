// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// statuses_game_internal_test.go is THE GAME PER VERB (statuses-are-data,
// session task S1): a launch compiles the site's statuses once and saves them
// with the run; every verb builds its game from the rulebook's statuses as
// they are now and the site's as they were saved; and every resolution entry
// a verb reaches is handed that game.

// statusesGamePrayed is the castle's prayer, as the author wrote it.
const statusesGamePrayed = `{"name":"Prayed","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`

// statusesGameCastle is the five statuses of the castle (rpg-api
// content/the-mad-king.yaml, as status's compile_status_castle_test.go
// transcribes them), by id.
var statusesGameCastle = map[string]string{
	"marched-to-the-cells": `{"name":"Marched to the cells","when_given":["fade_out",{"words":"The guards march you to the cells."},{"rounds":5},{"relocate":"region-cells"},"fade_in"]}`,
	"warmed-up":            `{"name":"Warmed up","changes":[{"initiative":1}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
	"feasted":              `{"name":"Feasted","changes":[{"max_hit_points":2}],"when_given":[{"heal":2}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
	"prayed":               statusesGamePrayed,
	"held":                 `{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"relocated"},{"ends_on":"fight starts"},{"ends_on":"run"}],"again":"refused"}`,
}

// StatusesGameSuite pins the game per verb.
type StatusesGameSuite struct {
	suite.Suite
	ctx      context.Context
	sessions *strikeSessions
	chars    *strikeCharacters
	encs     *strikeEncounters
	mgr      *Manager
}

func TestStatusesGameSuite(t *testing.T) { suite.Run(t, new(StatusesGameSuite)) }

func (s *StatusesGameSuite) SetupTest() {
	s.ctx = context.Background()
	s.sessions = &strikeSessions{byID: map[string]*SessionData{}}
	s.chars = &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"), "bob": strikeFixtureFighter("bob"),
	}}
	s.encs = &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	s.mgr = s.manager()
}

// manager is a Manager over the suite's stores, so a second one reads what
// the first saved (its sessions and encounters), with statuses live ([Config.StatusesLive]): the suite is
// about the game a verb hands resolution.
func (s *StatusesGameSuite) manager() *Manager {
	return s.managerLive(true)
}

// managerLive is [StatusesGameSuite.manager] with statuses live or not.
func (s *StatusesGameSuite) managerLive(live bool) *Manager {
	mgr, err := NewManager(&Config{StatusesLive: live, Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{rolls: []int{10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10}}, TurnDriver: Pass{},
		Sessions: s.sessions, Encounters: s.encs,
		Characters: s.chars,
	})
	s.Require().NoError(err)
	return mgr
}

// kitchen is alice and bob beside a neutral cook whose lines give each of
// statuses, by id, one line per status named "give-<id>".
func (s *StatusesGameSuite) kitchen(statuses map[string]string) scene {
	cook := monsterAt("cook", refs.Monsters.Goblin().String(), 4, 0)
	cook.Faction = "kitchen"
	for id, doc := range statuses {
		cook.Options = append(cook.Options, statusesGameLine("give-"+id, id, doc))
	}
	return scene{
		Field: encounter.FieldInput{
			Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("kitchen", 0, 0, 8, 4), rectRegion("region-cells", 0, 6, 4, 4)},
			Factions:     []encounter.FactionInput{{ID: "kitchen"}},
			Dispositions: []encounter.DispositionInput{{Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral}},
		},
		Endings:  []encounter.EndingInput{{Key: "withdraw", Trigger: encounter.TriggerExternal{}}},
		Party:    []sceneSeat{seatAt("alice", 2, 0), seatAt("bob", 3, 1)},
		Monsters: []dungeonspec.MonsterPlacement{cook},
	}
}

// statusesGameLine is a plain line of the cook's that gives statusID, as
// the author wrote it in doc, to the speaker.
func statusesGameLine(id, statusID, doc string) encounter.Option {
	return encounter.Option{
		ID: id, Say: "Can I help?",
		Success: []encounter.Answer{{Weight: 1, Say: "Here, have some."}},
		Grants: []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{
			ApplyStatus: &encounter.StatusGrant{ID: statusID, Status: json.RawMessage(doc), To: "speaker"},
		}}},
	}
}

// compiled is the dungeonspec.Compiled a scene stands for, as launchScene
// builds it.
func (s *StatusesGameSuite) compiled(sc scene) *dungeonspec.Compiled {
	seats := make([]dungeonspec.Seat, 0, len(sc.Party))
	for _, seat := range sc.Party {
		seats = append(seats, dungeonspec.Seat{At: seat.At})
	}
	return &dungeonspec.Compiled{Field: sc.Field, PartyStart: seats, Monsters: sc.Monsters, Endings: sc.Endings}
}

// saved is the run's session record as the store holds it.
func (s *StatusesGameSuite) saved() *SessionData {
	data, ok := s.sessions.byID["sess"]
	s.Require().True(ok, "the run is saved")
	return data
}

// TestLaunchSavesTheSitesStatusesCompiled: every testdata site that gives a
// status compiles at launch, its saved statuses hold each status it gives,
// and the game over them checks clean.
func (s *StatusesGameSuite) TestLaunchSavesTheSitesStatusesCompiled() {
	paths, err := filepath.Glob("testdata/*.yaml")
	s.Require().NoError(err)
	sites := 0
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		s.Require().NoError(err)
		dungeon, err := dungeonspec.Load(raw)
		if err != nil {
			continue // a fixture of a refusal, or one that needs its loader's input
		}
		grants, _ := siteStatusesOf(&dungeon)
		if len(grants) == 0 {
			continue
		}
		sites++
		saved, err := launchStatuses(&dungeon, nil)
		s.Require().NoError(err, path)
		for id := range grants {
			s.Contains(saved, id, "%s: status %q is saved", path, id)
		}
		game, err := statusGameOf(&SessionData{Statuses: saved}, nil)
		s.Require().NoError(err, path)
		s.Empty(game.Check(), path)
	}
	s.GreaterOrEqual(sites, 6, "the testdata sites that give statuses are read")

	// And through Launch itself: what is saved with the run.
	launchScene(s.T(), s.mgr, s.kitchen(map[string]string{"prayed": statusesGamePrayed}))
	s.Contains(s.saved().Statuses, "prayed")
	_, err = statusGameOf(s.saved(), nil)
	s.Require().NoError(err)
}

// TestARunningGameKeepsItsStatusesAfterTheSiteChanges: a run launched before
// the author edited `prayed` keeps the `prayed` it started with, through a
// verb; a run launched after takes the edit (law 19).
func (s *StatusesGameSuite) TestARunningGameKeepsItsStatusesAfterTheSiteChanges() {
	launchScene(s.T(), s.mgr, s.kitchen(map[string]string{"prayed": statusesGamePrayed}))
	before := append(json.RawMessage(nil), s.saved().Statuses["prayed"]...)

	edited := strings.Replace(statusesGamePrayed, `"name":"Prayed"`, `"name":"Prayed twice"`, 1)
	later, err := launchStatuses(s.compiled(s.kitchen(map[string]string{"prayed": edited})), nil)
	s.Require().NoError(err)
	s.NotEqual(string(before), string(later["prayed"]), "the edit compiles to another status")

	_, err = s.mgr.Speak(s.ctx, &SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: "give-prayed"})
	s.Require().NoError(err)
	s.JSONEq(string(before), string(s.saved().Statuses["prayed"]), "a verb never writes the saved statuses")

	game, err := statusGameOf(s.saved(), nil)
	s.Require().NoError(err)
	given, err := game.Give(&status.GiveInput{ID: "prayed"})
	s.Require().NoError(err)
	s.Equal("Prayed", given.Status.Title, "the running game gives the prayer it started with")

	game, err = statusGameOf(&SessionData{Statuses: later}, nil)
	s.Require().NoError(err)
	given, err = game.Give(&status.GiveInput{ID: "prayed"})
	s.Require().NoError(err)
	s.Equal("Prayed twice", given.Status.Title, "a run launched after the edit gives the edit")
}

// TestARulebookFixReachesARunningGame: no rulebook status is saved with a
// run, so the game a verb builds reads each from status.Rulebook as it is
// now.
func (s *StatusesGameSuite) TestARulebookFixReachesARunningGame() {
	launchScene(s.T(), s.mgr, s.kitchen(map[string]string{"prayed": statusesGamePrayed}))
	for id := range s.saved().Statuses {
		s.False(isRulebookStatus(id), "rulebook status %q is not saved with the run", id)
	}
	game, err := statusGameOf(s.saved(), nil)
	s.Require().NoError(err)
	given, err := game.Give(&status.GiveInput{ID: "prone"})
	s.Require().NoError(err, "the rulebook's prone is in the running game")
	for _, st := range status.Rulebook() {
		if st.Name == "prone" {
			s.Equal(st.Title, given.Status.Title, "as the rulebook writes it now")
		}
	}
}

// TestCheckContentAndLaunchRefuseAlike: a site status that takes a rulebook
// status's id, and one the game refuses to join, are refused by the content
// check and by a launch in the same words, naming the status and its path.
func (s *StatusesGameSuite) TestCheckContentAndLaunchRefuseAlike() {
	for _, id := range []string{"prone", status.TurnCost} {
		s.Run(id, func() {
			dungeon := s.compiled(s.kitchen(map[string]string{id: statusesGamePrayed}))
			checked, err := CheckContent(&CheckContentInput{Dungeon: dungeon})
			s.Require().NoError(err)
			s.Require().NotEmpty(checked.Refusals)
			r := checked.Refusals[0]
			s.Equal(id, r.StatusID)
			s.Equal("statuses."+id, r.Path)

			_, err = s.mgr.Launch(s.ctx, &LaunchInput{Session: "sess-" + id, Dungeon: dungeon, Party: []string{"alice", "bob"}})
			s.Require().ErrorIs(err, ErrUnknownContent)
			s.Contains(err.Error(), r.Message)
			s.Contains(err.Error(), r.Path)

			_, err = launchStatuses(dungeon, nil)
			s.Require().ErrorIs(err, ErrUnknownContent)
			s.Contains(err.Error(), r.Message)
		})
	}
	s.Contains(rulebookIDRefusal("prone", "statuses.prone").Message, "is a condition of the rules",
		"the refusal keeps the words of the condition-id refusal it replaces")
}

// TestTheCastleCompilesAtLaunch: the castle's five statuses compile as one
// site, are all saved, and the game over them checks clean.
func (s *StatusesGameSuite) TestTheCastleCompilesAtLaunch() {
	dungeon := s.compiled(s.kitchen(statusesGameCastle))
	checked, err := CheckContent(&CheckContentInput{Dungeon: dungeon})
	s.Require().NoError(err)
	s.Empty(checked.Refusals)
	saved, err := launchStatuses(dungeon, nil)
	s.Require().NoError(err)
	for id := range statusesGameCastle {
		s.Contains(saved, id)
	}
	game, err := statusGameOf(&SessionData{Statuses: saved}, nil)
	s.Require().NoError(err)
	s.Empty(game.Check())
}

// statusesGameUnknown is a status id no game has: a sheet holding it is
// refused by name when a call loads its statuses from a game, and nowhere
// else, since a call given no game reads conditions and ignores statuses.
const statusesGameUnknown = "no-such-status"

// TestEveryResolutionEntryIsGivenTheGame: a call takes the statuses path only
// when it is handed a game and no participant holds a condition. alice and
// bob hold no condition and nobody else is in the run, so when alice holds a
// status no game has, every verb that hands its resolution entry the game is
// refused by that status's name. A verb that handed none would read alice's
// conditions, ignore the status, and go on.
func (s *StatusesGameSuite) TestEveryResolutionEntryIsGivenTheGame() {
	byName := func(verb string, err error) {
		s.Require().Error(err, "%s loads alice's statuses from the game", verb)
		s.Contains(err.Error(), statusesGameUnknown, "%s is refused by the status's name", verb)
	}
	party := s.kitchen(nil)
	party.Monsters = nil
	launchScene(s.T(), s.mgr, party)
	s.chars.byID["alice"].Statuses = []status.Data{{ID: statusesGameUnknown}}

	// Afford: the sheet facts and projection, the participation reads.
	_, err := s.mgr.Afford(s.ctx, &AffordInput{Session: "sess", Member: "alice"})
	byName("afford", err)

	// Move: a step (Resolve, the same door every swing, cast and activation
	// goes through: [Manager.resolve]).
	_, err = s.mgr.Move(s.ctx, &MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{{X: 2, Y: 1}}})
	byName("move", err)

	// Rest: a short rest (ShortRest).
	_, err = s.mgr.Rest(s.ctx, &RestInput{Session: "sess", Kind: RestShort, Resters: []Rester{{Member: "alice"}}})
	byName("rest", err)

	// Exit: the leaver departs (Depart).
	_, err = s.mgr.Exit(s.ctx, &ExitInput{Session: "sess", Member: "alice", At: time.Now()})
	byName("exit", err)

	// Launch: the first admission's long rest and the sheet projection, for
	// a fighter who holds the status before the run starts.
	s.chars.byID["carol"] = strikeFixtureFighter("carol")
	s.chars.byID["carol"].Statuses = []status.Data{{ID: statusesGameUnknown}}
	again := s.kitchen(nil)
	again.Monsters = nil
	again.Party = []sceneSeat{seatAt("carol", 2, 0)}
	_, err = s.mgr.Launch(s.ctx, &LaunchInput{Session: "sess-again", Dungeon: s.compiled(again), Party: []string{"carol"}})
	byName("launch", err)
}

// statusesOnlyParty is the kitchen with alice and bob alone, alice holding
// a status no game has: a verb handed the game is refused by its name, and one
// on the legacy path carries it untouched.
func (s *StatusesGameSuite) statusesOnlyParty() scene {
	party := s.kitchen(nil)
	party.Monsters = nil
	return party
}

// TestNoGameIsPassedWhileStatusesAreOff: with statuses not live, the
// default, no verb hands resolution a game, so alice, holding no condition
// and a status no game has, stays on the legacy path, where the status is
// carried untouched. Launch still checks the site's statuses.
func (s *StatusesGameSuite) TestNoGameIsPassedWhileStatusesAreOff() {
	off := s.managerLive(false)
	launchScene(s.T(), off, s.statusesOnlyParty())
	s.chars.byID["alice"].Statuses = []status.Data{{ID: statusesGameUnknown}}

	scope, err := off.openForChange(s.ctx, "afford", "sess")
	s.Require().NoError(err)
	game, err := scope.game()
	s.Require().NoError(err)
	s.Nil(game, "no verb has a game while statuses are off")
	_, err = off.Afford(s.ctx, &AffordInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err, "the legacy path carries the status untouched")

	bad := s.kitchen(map[string]string{"prone": statusesGamePrayed})
	_, err = off.Launch(s.ctx, &LaunchInput{Session: "sess-bad", Dungeon: s.compiled(bad), Party: []string{"bob"}})
	s.Require().Error(err, "a launch still checks the site's statuses")
	s.Contains(err.Error(), "prone")
}

// TestTheGameIsPassedWhenStatusesAreLive: live, the same verb is handed the
// game, and alice's call takes the statuses path, refused by the status's
// name.
func (s *StatusesGameSuite) TestTheGameIsPassedWhenStatusesAreLive() {
	launchScene(s.T(), s.mgr, s.statusesOnlyParty())
	s.chars.byID["alice"].Statuses = []status.Data{{ID: statusesGameUnknown}}

	_, err := s.mgr.Afford(s.ctx, &AffordInput{Session: "sess", Member: "alice"})
	s.Require().Error(err)
	s.Contains(err.Error(), statusesGameUnknown, "refused by the status's name")
}

// TestAGameWithAConditionHolderTakesTheLegacyPath: live, a call whose
// participant holds a condition stays on the legacy path under the courier's
// interim rule, game or no game, so alice's unknown status is carried
// untouched.
func (s *StatusesGameSuite) TestAGameWithAConditionHolderTakesTheLegacyPath() {
	launchScene(s.T(), s.mgr, s.statusesOnlyParty())
	alice := s.chars.byID["alice"]
	alice.Statuses = []status.Data{{ID: statusesGameUnknown}}
	held, err := conditions.NewMartialArtsCondition(conditions.MartialArtsInput{MemberID: "alice"}).ToJSON()
	s.Require().NoError(err)
	alice.Conditions = append(alice.Conditions, held)

	_, err = s.mgr.Afford(s.ctx, &AffordInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err, "a condition holder's call is legacy, and the status is carried untouched")
}

// TestTheVerbsGameIsBuiltOnce: a scope builds its game at the first ask and
// hands the same game to every later ask, and the resolution input a verb
// builds carries it.
func (s *StatusesGameSuite) TestTheVerbsGameIsBuiltOnce() {
	launchScene(s.T(), s.mgr, s.kitchen(map[string]string{"prayed": statusesGamePrayed}))
	scope, err := s.mgr.openForChange(s.ctx, "speak", "sess")
	s.Require().NoError(err)
	first, err := scope.game()
	s.Require().NoError(err)
	s.Require().NotNil(first, "statuses are live in this suite")
	again, err := scope.game()
	s.Require().NoError(err)
	s.Same(first, again)
	seam, err := scope.standing.statusGame()
	s.Require().NoError(err)
	s.Same(first, seam, "the verb and its seams share one game")
	in, err := s.mgr.gameInput(s.ctx, scope, resolutionAsk{Live: scope.enc})
	s.Require().NoError(err)
	s.Same(first, in.Game)
}

// BenchmarkStatusGameOf is the cost of a verb's game over the castle's
// statuses (session-plan Q6).
func BenchmarkStatusGameOf(b *testing.B) {
	site := map[string]json.RawMessage{}
	for id, doc := range statusesGameCastle {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(doc)})
		if err != nil {
			b.Fatal(err)
		}
		for k, v := range out.Site {
			site[k] = v
		}
	}
	data := &SessionData{Statuses: site}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := statusGameOf(data, nil); err != nil {
			b.Fatal(err)
		}
	}
}

// TestAGivingByIDNamesARulebookStatus: a use whose status giving carries no
// definition (rage's `raging`) is accepted when the rulebook's statuses have
// that id, and refused by name when they do not.
func (s *StatusesGameSuite) TestAGivingByIDNamesARulebookStatus() {
	s.Require().NoError(refuseRulebookGiving("raging"))
	err := refuseRulebookGiving(statusesGameUnknown)
	s.Require().ErrorIs(err, ErrUnknownContent)
	s.Contains(err.Error(), statusesGameUnknown)
}
