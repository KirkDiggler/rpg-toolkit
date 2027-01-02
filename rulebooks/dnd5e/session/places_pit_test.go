// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// A BURNING PIT, PLAYED (rpg-project#1932, B3 and B5). The gift site WRITES
// the pit: it lists `burning`, a status that acts on who stands in it
// (`occupants`: 2d6 fire on stepping in and at each turn's start, a DC 13
// Dexterity save for half, until doused), and a place that holds it from
// launch, south of the party's seats. Beside it, a smoke of the rulebook's
// fog a lever on the shelf opens, and a guard's line that douses the pit.
// Played through the doors: a step in, a turn's start in a fight, world rounds
// by waiting, the lever, the line, a restart mid-run, a hero's concentration
// broken by the fire outside a fight, and a hero's reaction the fire does not
// offer. The dice are scripted in the order the rules ask: the save's d20,
// then the fire's two d6, then a concentration check's d20.
type BurningPitSuite struct {
	suite.Suite
	scene  *giveScene
	stream *fakeStream
	// beforeLaunch, when set, edits the stores after they are built and
	// before the launch reads them.
	beforeLaunch func()
	// launched is the last launch's answer.
	launched *session.LaunchOutput
}

func TestBurningPitSuite(t *testing.T) { suite.Run(t, new(BurningPitSuite)) }

const (
	// pitStatus is the pit's status as the world's list writes it: a site
	// writes no status words (rpg-project#1932).
	pitStatus = "statuses:\n  burning:\n    name: Burning floor\n    occupants:\n" +
		"      on: [entered, turn starts]\n      damage: { dice: 2d6, type: fire }\n" +
		"      save: { ability: dexterity, dc: 13, success: half }\n    maintenance: [ { ends_on: doused } ]\n"
	// pitOnTheRow is the pit on the two cells south of the party's seats,
	// alice's (-4, 11) and bob's (-5, 11).
	pitOnTheRow = "{ r: 12, q: [[-5, -4]] }"
	// pitUnderTheSeats is the pit under both seats.
	pitUnderTheSeats = "{ r: 11, q: [[-5, -4]] }"
	pitLever         = "          - id: pull\n            do: You pull the lever.\n            seen: pulls a lever\n" +
		"            success:\n              - { say: Smoke pours out., open_area: smoke }\n" +
		"          - id: search\n"
	pitDouse = "      - id: douse\n        say: Douse that fire.\n        success:\n" +
		"          - { say: As you wish., close_area: pit }\n      - id: hand-key\n"
	// startingHP is a talking fighter's hit points.
	startingHP = 28
)

// pitPlaces is the site's places, the pit on cells, with more of the pit's
// words (", until: ...") after its own.
func pitPlaces(cells, more string) string {
	return "\nareas:\n" +
		"  - { id: pit, name: Pit, cells: [" + cells + "], holds: burning, opens: launch" + more + " }\n" +
		"  - { id: smoke, name: Smoke, cells: [{ r: 8, q: [[0, 1]] }], holds: fog_cloud, opens: named }\n" +
		"\nroom:\n"
}

// launch launches the pit site with the pit on cells, the guards hostile or
// not, and the dice rolling rolls (then ones).
func (s *BurningPitSuite) launch(cells string, hostile bool, rolls ...int) {
	s.launchPit(cells, "", hostile, rolls...)
}

// launchPit is [BurningPitSuite.launch] with more of the pit's words.
func (s *BurningPitSuite) launchPit(cells, more string, hostile bool, rolls ...int) {
	text := givenSiteText(s.T(), "\nroom:\n", pitPlaces(cells, more),
		"          - id: search\n", pitLever,
		"      - id: hand-key\n", pitDouse)
	if hostile {
		s.Require().Contains(text, "stance: neutral")
		text = strings.Replace(text, "stance: neutral", "stance: hostile", 1)
	}
	s.launchText(text, rolls...)
}

// launchText launches the site text in a world whose list holds the pit's
// status, the dice rolling rolls (then ones).
func (s *BurningPitSuite) launchText(text string, rolls ...int) {
	t := s.T()
	s.scene = &giveScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &giveDice{rolls: rolls}}
	s.scene.chars = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))
	s.scene.repo = &giveSaves{fakeCharacters: s.scene.chars}
	s.stream = &fakeStream{}
	s.restart()
	if s.beforeLaunch != nil {
		s.beforeLaunch()
	}
	compiled, err := dungeonspec.Load([]byte(text))
	s.Require().NoError(err)
	s.launched, err = hostLaunch(s.scene.mgr, context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "gift-site", Dungeon: withWorld(&compiled, worldWords(pitStatus)), Party: []string{"alice", "bob"},
	})
	s.Require().NoError(err)
}

// restart builds the host over the scene's stores, telling acts to the
// suite's stream: called again, it is a restart over the same saved world.
func (s *BurningPitSuite) restart() {
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: s.scene.dice, TurnDriver: session.Pass{}, Sessions: s.scene.sess, Encounters: s.scene.encs,
		Characters: s.scene.repo,
	})
	s.Require().NoError(err)
	s.scene.mgr = mgr
}

func (s *BurningPitSuite) sheet(id string) *character.Data {
	return storedSheet(s.T(), s.scene.chars, id)
}

func (s *BurningPitSuite) hp(id string) int { return s.sheet(id).HitPoints }

// step walks member one cell.
func (s *BurningPitSuite) step(member string, q, r float64) *session.MoveOutput {
	s.T().Helper()
	out, err := s.scene.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: member, Path: []spatial.Position{{X: q, Y: r}},
	})
	s.Require().NoError(err)
	return out
}

func (s *BurningPitSuite) wait() {
	s.T().Helper()
	_, err := s.scene.mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
}

// areas is what alice is shown, by name.
func (s *BurningPitSuite) areas() map[string]session.SightArea {
	s.T().Helper()
	out, err := s.scene.mgr.Areas(context.Background(), &session.ViewInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	byName := map[string]session.SightArea{}
	for _, a := range out {
		byName[a.Name] = a
	}
	return byName
}

// holds says whether the stored sheet of id holds the status.
func (s *BurningPitSuite) holds(id, statusID string) bool {
	_, ok := status.Find(s.sheet(id).Statuses, statusID)
	return ok
}

// toldTo is the bodies of the acts told to recipient, decoded, in order.
func (s *BurningPitSuite) toldTo(recipient string) []map[string]any {
	s.T().Helper()
	var out []map[string]any
	for _, a := range s.stream.published {
		if a.Recipient != recipient {
			continue
		}
		raw, err := json.Marshal(a.Body)
		s.Require().NoError(err)
		var body map[string]any
		s.Require().NoError(json.Unmarshal(raw, &body))
		out = append(out, body)
	}
	return out
}

// Catches a pit that stands without the site's status, or one shown
// without its name or its status's ref.
func (s *BurningPitSuite) TestThePitTheSiteWritesStandsFromLaunch() {
	s.launch(pitOnTheRow, false)
	pit, ok := s.areas()["Pit"]
	s.Require().True(ok, "the pit stands from launch")
	s.Equal(status.RefOf("burning").String(), pit.Ref, "showing the site's status")
	held := s.scene.sess.byID["sess"].Places["pit"]
	s.Require().Len(held, 1)
	s.Equal("burning", held[0].ID)
	s.Equal(startingHP, s.hp("alice"), "standing beside it burns nobody")
}

// Catches a step in that does not burn, a save that does not halve, or a
// step that burns who did not take it.
func (s *BurningPitSuite) TestSteppingInBurnsAndASaveHalves() {
	s.launch(pitOnTheRow, false, 2, 3, 4, 20, 6, 6)
	s.step("alice", -4, 12)
	s.Equal(startingHP-7, s.hp("alice"), "a failed save (2): the full 3 + 4")
	s.True(s.holds("alice", "burning"+status.TouchedSuffix), "she is marked as burned this turn")
	s.Equal(startingHP, s.hp("bob"), "bob stood still")

	s.step("bob", -5, 12)
	s.Equal(startingHP-6, s.hp("bob"), "a save of 20: half of 6 + 6")
	s.Equal(startingHP-7, s.hp("alice"), "bob's step does not burn alice again")
}

// Catches a world round that burns nobody outside a fight, or burns who
// stands outside the pit: two rounds running, each burns once.
func (s *BurningPitSuite) TestEachWorldRoundBurnsWhoStandsInIt() {
	s.launch(pitOnTheRow, false, 2, 1, 1, 2, 2, 2, 2, 3, 3)
	s.step("alice", -4, 12)
	s.Equal(startingHP-2, s.hp("alice"), "stepping in")
	s.wait()
	s.Equal(startingHP-2-4, s.hp("alice"), "the first world round")
	s.wait()
	s.Equal(startingHP-2-4-6, s.hp("alice"), "the second world round")
	s.Equal(startingHP, s.hp("bob"), "bob stands outside it")
}

// A turn's start in a fight burns who stands in the pit, and the fire offers
// no reaction. The pit is under both seats and the guards hostile, in plain
// sight across a floor that hides nobody, so the fight forms at launch. The
// pit is given its status before the launch's one look (rpg-project#2050),
// so alice's first turn's start, which the forming fight begins, burns her.
// She holds Wrath of the Storm from before the launch: the fire offers it no
// reaction and spends no use.
func (s *BurningPitSuite) TestATurnStartInAFightBurnsAndOffersNoReaction() {
	s.beforeLaunch = func() {
		alice := s.scene.chars.byID["alice"]
		alice.Statuses = append(alice.Statuses, status.Data{ID: "wrath_of_the_storm",
			With: map[string]any{"save_dc": 13}})
		// Her one use is the sheet's pool the status's offers cost
		// (rpg-project#1964); the status holds no count.
		if alice.Resources == nil {
			alice.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{}
		}
		alice.Resources[resources.WrathOfTheStorm] = character.RecoverableResourceData{Current: 1, Maximum: 1}
	}
	s.launch(pitUnderTheSeats, true)

	s.Require().NotEmpty(s.launched.Formed, "the fight forms at launch")
	s.Equal("alice", s.launched.Formed[0].Order[0], "alice's turn is first")
	s.Equal(startingHP-2, s.hp("alice"), "her turn's start burns her: a failed save (1), 1 + 1")
	s.Equal(startingHP, s.hp("bob"), "standing in it from launch is no step in, and bob's turn has not begun")
	_, ok := status.Find(s.sheet("alice").Statuses, "wrath_of_the_storm")
	s.Require().True(ok)
	s.Equal(1, s.sheet("alice").Resources[resources.WrathOfTheStorm].Current, "the fire offers no reaction and spends no use")
}

// Catches a lever's open_area or a line's close_area that misses the
// place, or a closed pit that still burns after a restart.
func (s *BurningPitSuite) TestALeverOpensTheSmokeAndALineDousesThePitAcrossARestart() {
	s.launch(pitOnTheRow, false)
	s.NotContains(s.areas(), "Smoke", "the smoke is named, not standing")
	ctx := context.Background()
	revision, err := offeredRevision(ctx, s.scene.mgr, "sess", "alice", "", "shelf", "pull")
	s.Require().NoError(err)
	_, err = s.scene.mgr.Interact(ctx, &session.InteractInput{
		Session: "sess", Actor: "alice", Prop: "shelf", OptionID: "pull", Revision: revision,
	})
	s.Require().NoError(err)
	s.Contains(s.areas(), "Smoke", "the lever opened the smoke")

	s.restart()
	s.Contains(s.areas(), "Smoke", "the smoke stands after a restart")
	s.Require().NoError(s.scene.say("alice", "guard-1", "douse"))
	s.NotContains(s.areas(), "Pit", "the line doused the pit")
	s.NotContains(s.scene.sess.byID["sess"].Places, "pit", "and it holds nothing")

	s.restart()
	s.step("alice", -4, 12)
	s.Equal(startingHP, s.hp("alice"), "a doused pit burns nobody, after a restart too")
}

// Catches a pit that forgets it burns across a save and a load mid-run.
func (s *BurningPitSuite) TestASaveAndLoadMidRunKeepsThePitBurning() {
	s.launch(pitOnTheRow, false, 2, 1, 1, 2, 2, 2)
	s.step("alice", -4, 12)
	s.Equal(startingHP-2, s.hp("alice"))

	s.restart()
	s.Contains(s.areas(), "Pit", "the pit stands after a restart")
	s.wait()
	s.Equal(startingHP-2-4, s.hp("alice"), "and a world round after it burns her")
}

// Catches the pit's damage landing without its concentration check, or a
// check failed that leaves the spell held: the break is read from the fire's
// act, outside a fight.
func (s *BurningPitSuite) TestThePitBreaksAHerosConcentrationOutsideAFight() {
	s.launch(pitOnTheRow, false, 2, 6, 6, 2)
	alice := s.scene.chars.byID["alice"]
	alice.Statuses = append(alice.Statuses, fogConcentration()...)
	s.Require().True(s.holds("alice", status.ConcentratingID), "positive first: she holds Fog Cloud together")

	s.step("alice", -4, 12)
	s.Equal(startingHP-12, s.hp("alice"), "a failed save: the full 6 + 6")
	s.False(s.holds("alice", status.ConcentratingID), "the fire broke her concentration")
	s.False(s.holds("alice", status.SpellLastingID), "and its lasting with it")

	var checked, ended bool
	for _, body := range s.toldTo("alice") {
		if body["Ability"] == "con" {
			roll, _ := body["Roll"].(map[string]any)
			s.Equal(float64(10), roll["Against"], "the check is against half the 12, or 10")
			s.Equal(false, roll["Beaten"], "and a 2 + 2 fails it")
			checked = true
		}
		if body["Change"] == "concentration_ended" {
			conc, _ := body["Concentration"].(map[string]any)
			s.Equal("damaged", conc["Reason"], "ended by the damage")
			ended = true
		}
	}
	s.True(checked, "her concentration check is told")
	s.True(ended, "and its end")
}

// removedFrom is the reasons alice is told the pit's status came off the
// member, in order.
func (s *BurningPitSuite) removedFrom(member string) []string {
	s.T().Helper()
	var out []string
	for _, a := range s.stream.published {
		if a.Recipient != "alice" {
			continue
		}
		raw, err := json.Marshal(a.Body)
		s.Require().NoError(err)
		var body struct {
			Party  struct{ ID string }
			Change string
			Status *struct{ Ref, Reason string }
		}
		s.Require().NoError(json.Unmarshal(raw, &body))
		if body.Change == "status_ended" && body.Party.ID == member && body.Status != nil &&
			body.Status.Ref == status.RefOf("burning").String() {
			out = append(out, body.Status.Reason)
		}
	}
	return out
}

// Catches a place closed for the wrong reason: a row's `close_area` is
// told "closed" ([resolution.PlaceClosedByRow]), the place's own count
// running out is told "expired" ([resolution.PlaceCountRanOut]), to who
// stood in it.
func (s *BurningPitSuite) TestAPitIsToldClosedByARowAndExpiredByItsCount() {
	s.launch(pitUnderTheSeats, false)
	s.Require().NoError(s.scene.say("alice", "guard-1", "douse"))
	s.Equal([]string{"closed"}, s.removedFrom("alice"), "a row's close is told closed")
	s.NotContains(s.areas(), "Pit")

	s.launchPit(pitUnderTheSeats, ", until: { rounds: 1 }", false)
	s.Empty(s.removedFrom("alice"), "positive first: standing, nothing ended")
	s.wait()
	s.NotContains(s.areas(), "Pit", "one round on, its count ran out")
	s.Equal([]string{"expired"}, s.removedFrom("alice"), "and it is told expired")
}

// Catches a place's opening that quietly opens nothing when its world
// entry broke after launch (rpg-project#1932): the pit stands named, the
// lever opens it, and the world's Burning floor is edited to words that do
// not compile while the run goes on. Pulling the lever is refused in the
// rules' own words, and the pit does not stand.
func (s *BurningPitSuite) TestABrokenWorldStatusIsRefusedAtAPlacesOpening() {
	text := givenSiteText(s.T(), "\nroom:\n", strings.NewReplacer("holds: burning, opens: launch", "holds: burning, opens: named",
		"holds: fog_cloud, opens: named", "holds: fog_cloud, opens: launch").Replace(pitPlaces(pitOnTheRow, "")),
		"          - id: search\n", strings.Replace(pitLever, "open_area: smoke", "open_area: pit", 1),
		"      - id: hand-key\n", pitDouse)
	s.launchText(text)
	s.NotContains(s.areas(), "Burning floor", "positive first: the pit is named, not standing")
	worldsOf(s.scene.mgr).put("sess", "burning", brokenWorldWords)

	ctx := context.Background()
	revision, err := offeredRevision(ctx, s.scene.mgr, "sess", "alice", "", "shelf", "pull")
	s.Require().NoError(err)
	_, err = s.scene.mgr.Interact(ctx, &session.InteractInput{
		Session: "sess", Actor: "alice", Prop: "shelf", OptionID: "pull", Revision: revision,
	})
	s.Require().ErrorIs(err, session.ErrUnknownContent, "the opening is refused, loudly")
	s.Require().ErrorIs(err, status.ErrBroken, "as an entry on the list that does not compile")
	s.Contains(err.Error(), brokenWorldSays, "in the rules' own words")
	s.NotContains(s.areas(), "Burning floor", "and the pit does not stand")
	s.NotContains(s.scene.sess.byID["sess"].Places, "pit", "nor is it saved")
}

// shownTo is the words-shown bodies told to recipient, in order.
func (s *BurningPitSuite) shownTo(recipient string) []map[string]any {
	var shown []map[string]any
	for _, body := range s.toldTo(recipient) {
		if body["Show"] == "words" {
			shown = append(shown, body)
		}
	}
	return shown
}

// Catches a passed-over offer told to nobody (tellPassed silent), told to
// someone other than its holder, or told without its offer, its reason or
// its status: a world round cannot pause, so alice's Resistance die, met in
// the pit's save there, is passed over and shown to her alone, once.
func (s *BurningPitSuite) TestAnOfferAWorldRoundCannotAskIsShownToItsHolder() {
	s.launch(pitOnTheRow, false, 2, 1, 1, 2, 2, 2, 2, 3, 3)
	s.step("alice", -4, 12)
	s.Empty(s.shownTo("alice"), "positive first: nothing is passed over before she holds the die")
	alice := s.scene.chars.byID["alice"]
	alice.Statuses = append(alice.Statuses, status.Data{ID: "resistance"})
	s.wait()
	shown := s.shownTo("alice")
	s.Require().Len(shown, 1, "the passed-over die is told once")
	s.Equal("Resistance: "+string(resolution.PassedCannotPause), shown[0]["Words"])
	s.Equal(status.RefOf("resistance").String(), shown[0]["Cause"])
	s.Empty(s.shownTo("bob"), "to its holder alone")
	s.Equal(startingHP-2-4, s.hp("alice"), "the round still burns her: the die was not asked, not spent")
}
