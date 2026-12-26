// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CastLastingSuite is a cast's lasting and concentration on the statuses
// path (session-plan P9): statuses live, creatures holding statuses and no
// condition. Session counts and ends nothing itself; the courier does
// (spell_lasting and concentrating under the cast's link), and session
// passes the link and the game and carries what ended.
//
// Declarations are compiled the way execution compiles them, as
// [StatusesOnlyRunSuite] does: Afford's preview rows on the statuses path are
// session-plan P5's.
type CastLastingSuite struct {
	suite.Suite
	ctx        context.Context
	chars      *strikeCharacters
	encounters *strikeEncounters
	sessions   *strikeSessions
	mgr        *Manager
	// rolls, when set before launch, are the dice the run is given.
	rolls []int
}

func TestCastLastingSuite(t *testing.T) { suite.Run(t, new(CastLastingSuite)) }

func (s *CastLastingSuite) SetupTest() {
	s.ctx = context.Background()
	s.rolls = []int{10, 10, 10, 10, 10, 10, 10, 10}
}

// lastingCleric is a level-one cleric who knows Bless, with two first-level
// slots.
func lastingCleric() *character.Data {
	return &character.Data{
		ID: "cleric", PlayerID: "player-cleric", Name: "Cleric", Level: 1,
		ClassID: classes.Cleric, RaceID: "human",
		AbilityScores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 10, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 16, abilities.CHA: 8,
		},
		HitPoints: 10, MaxHitPoints: 10, ProficiencyBonus: 2,
		KnownSpells: []string{refs.Spells.Bless().String()},
		Resources: map[coreResources.ResourceKey]character.RecoverableResourceData{
			resources.SpellSlotLevel1: {Current: 2, Maximum: 2, ResetType: coreResources.ResetLongRest},
		},
	}
}

// launch launches the cleric and a fighter in a hall, statuses live, and
// strips both stored sheets of conditions so every call takes the statuses
// path. With fight, the two are in a fight, the cleric's turn up.
func (s *CastLastingSuite) launch(fight bool) {
	s.T().Helper()
	s.chars = &strikeCharacters{byID: map[string]*character.Data{
		"cleric": lastingCleric(), "ally": strikeFixtureFighter("ally"),
	}}
	s.encounters = &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	s.sessions = &strikeSessions{byID: map[string]*SessionData{}}
	dice := s.rolls
	if fight {
		// The launch rolls the three's initiative (d20 each), which the
		// authored clock below then replaces: those three are spent first.
		dice = append([]int{10, 10, 10}, dice...)
	}
	mgr, err := newTestManager(&Config{StaleTargetPolicy: StaleTargetRefuse,
		Record: DiscardRecord{}, Acts: Told(DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{rolls: dice}, TurnDriver: Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.chars,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 6)}},
		Party: []sceneSeat{seatAt("cleric", 1, 1), seatAt("ally", 2, 1)},
	}
	if fight {
		// A hostile keeps the fight standing: two allies alone are no sides.
		sc.Monsters = []dungeonspec.MonsterPlacement{monsterAt("skeleton", refs.Monsters.Skeleton().String(), 6, 1)}
	}
	launchScene(s.T(), s.mgr, sc)
	if fight {
		authorTurnClock(s.T(), s.encounters.byID["sess"], []string{"cleric", "ally", "skeleton"}, 0)
	}
}

// declaration is member's available offer for verb, as execution compiles it.
func (s *CastLastingSuite) declaration(member string, verb Verb) Declaration {
	s.T().Helper()
	data, err := s.mgr.loadSessionData(s.ctx, "sess")
	s.Require().NoError(err)
	enc, err := s.mgr.loadWorld(s.ctx, data)
	s.Require().NoError(err)
	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
	s.Require().NoError(err)
	offers, err := s.mgr.compileOffersFor(s.ctx, enc, data, "sess", member, clock, s.mgr.loadActorSheet(s.ctx, member, mustStatusesGame(s.T(), s.mgr, data)), verb)
	s.Require().NoError(err)
	for _, offer := range offers {
		d := offer.declaration
		if d.Verb == verb && d.Available && (verb != VerbCast || d.Spell != nil && d.Spell.Ref == refs.Spells.Bless().String()) {
			return d
		}
	}
	s.FailNow("no available offer", "%s has no %s offer", member, verb)
	return Declaration{}
}

// bless has the cleric cast Bless on itself and the ally.
func (s *CastLastingSuite) bless() { s.blessOn("cleric", "ally") }

// blessOn has the cleric cast Bless on targets.
func (s *CastLastingSuite) blessOn(targets ...string) {
	s.T().Helper()
	_, err := s.mgr.Cast(s.ctx, &CastInput{Session: "sess", Member: "cleric",
		DeclarationID: s.declaration("cleric", VerbCast).ID, Targets: targets})
	s.Require().NoError(err)
}

// endTurn ends member's turn.
func (s *CastLastingSuite) endTurn(member string) {
	s.T().Helper()
	_, err := s.mgr.EndTurn(s.ctx, &EndTurnInput{Session: "sess", Member: member,
		DeclarationID: s.declaration(member, VerbEndTurn).ID})
	s.Require().NoError(err)
}

// given is what member's stored sheet was given beyond birth: every status
// it holds except the free reactions every combatant is born holding (the
// ids [status.FreeReactions] yields), which a fixture holds as a created
// character does and no duration here gives or ends.
func (s *CastLastingSuite) given(member string) []status.Data {
	born := map[string]bool{}
	for _, free := range status.FreeReactions() {
		born[free.ID] = true
	}
	out := make([]status.Data, 0)
	for _, d := range s.chars.byID[member].Statuses {
		if !born[d.ID] {
			out = append(out, d)
		}
	}
	return out
}

// held is the sorted ids of what member's stored sheet was given beyond
// birth ([CastLastingSuite.given]).
func (s *CastLastingSuite) held(member string) []string {
	ids := make([]string, 0)
	for _, d := range s.given(member) {
		ids = append(ids, d.ID)
	}
	slices.Sort(ids)
	return ids
}

// lasting is the cleric's stored spell_lasting, or nil.
func (s *CastLastingSuite) lasting() *status.Data {
	for _, d := range s.chars.byID["cleric"].Statuses {
		if d.ID == status.SpellLastingID {
			return &d
		}
	}
	return nil
}

// lastingLapse is the encounter's armed count for the cleric's lasting, or
// nil: the rounds count the caster's clock runs down.
func (s *CastLastingSuite) lastingLapse() *encounter.StatusLapseData {
	for _, l := range s.encounters.byID["sess"].Lapses {
		if l.Member == "cleric" && l.Count == "lasting" {
			return &l
		}
	}
	return nil
}

// fightRound is the fight's round on the cleric's clock.
func (s *CastLastingSuite) fightRound() int {
	s.T().Helper()
	turn, err := s.mgr.Turn(s.ctx, &TurnInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Require().Equal(ClockTurn, turn.Clock)
	return turn.Round
}

// passRound ends every turn until the fight's round moves on.
func (s *CastLastingSuite) passRound() {
	s.T().Helper()
	start := s.fightRound()
	for _, member := range []string{"cleric", "ally"} {
		if s.fightRound() != start {
			return
		}
		s.endTurn(member)
	}
	s.Require().NotEqual(start, s.fightRound(), "the round moved on (the skeleton's turn passes)")
}

// concentratingRow is the cleric's turn row's Concentrating.
func (s *CastLastingSuite) concentratingRow() bool {
	s.T().Helper()
	turn, err := s.mgr.Turn(s.ctx, &TurnInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	for _, p := range turn.Participants {
		if p.Member == "cleric" {
			return p.Concentrating
		}
	}
	s.FailNow("the cleric has no turn row")
	return false
}

func (s *CastLastingSuite) TestACastGivesItsLastingAndConcentrationUnderItsLink() {
	s.launch(true)
	s.bless()
	s.Equal([]string{"blessed", status.ConcentratingID, status.SpellLastingID}, s.held("cleric"))
	s.Equal([]string{"blessed"}, s.held("ally"))
	s.Require().NotNil(s.lasting())
	link := s.lasting().Link
	s.NotEmpty(link)
	for _, member := range []string{"cleric", "ally"} {
		for _, d := range s.given(member) {
			s.Equal(link, d.Link, "%s's %s is under the cast's link", member, d.ID)
		}
	}
}

// Catches a lasting that still drains on turn ends, or one whose count is
// never armed: Bless gives its caster ten rounds on the encounter's clock
// (rpg-project#1932: the caster's clock runs a spell down), and ending a
// turn changes neither the count nor the stored lasting.
func (s *CastLastingSuite) TestACastsDurationIsTenRoundsOnTheCastersClock() {
	s.launch(true)
	s.bless()
	s.Require().NotNil(s.lasting())
	s.EqualValues(10, s.lasting().With[status.NumberRounds], "Bless's minute is ten rounds")
	s.Empty(s.lasting().Have["turns"], "no turn pool to drain")
	armed := s.lastingLapse()
	s.Require().NotNil(armed, "the count is armed on the encounter")
	due := armed.At

	s.endTurn("cleric")
	s.Require().NotNil(s.lastingLapse())
	s.Equal(due, s.lastingLapse().At, "her turn end changes nothing")
	s.Equal([]string{"blessed", status.ConcentratingID, status.SpellLastingID}, s.held("cleric"))
}

// Catches a lapse that does not reach the courier, or one that ends the
// caster's status alone: when the fight's tenth round comes, the lasting
// lapses and its link takes concentration and both blessings.
func (s *CastLastingSuite) TestALapseOfTheLastingEndsTheCastOnEveryone() {
	s.launch(true)
	start := s.fightRound()
	s.bless()
	for round := start + 1; round < start+10; round++ {
		s.passRound()
		s.Require().Equal(round, s.fightRound())
		s.Equal([]string{"blessed"}, s.held("ally"), "held at round %d", round)
	}
	s.passRound()
	s.Equal(start+10, s.fightRound())
	s.Empty(s.held("cleric"), "the lasting lapsed, and its link took concentration and the cleric's bless")
	s.Empty(s.held("ally"), "and the ally's bless")
}

// Catches a fight's end still ending a minute's spell: Bless outlasts the
// fight it was cast in, its count carried onto the world's clock.
func (s *CastLastingSuite) TestAFightsEndKeepsTheCastsLasting() {
	s.launch(true)
	s.bless()
	_, err := s.mgr.Dissolve(s.ctx, &DissolveInput{Session: "sess", Member: "cleric", Cause: ByDecision()})
	s.Require().NoError(err)
	s.Equal([]string{"blessed", status.ConcentratingID, status.SpellLastingID}, s.held("cleric"),
		"the fight's end keeps the lasting and everything under its link")
	s.Equal([]string{"blessed"}, s.held("ally"))
	s.NotNil(s.lastingLapse(), "its count still runs")
}

func (s *CastLastingSuite) TestASecondConcentrationEndsTheFirst() {
	s.launch(true)
	s.bless()
	first := s.lasting().Link
	s.endTurn("cleric")
	s.endTurn("ally")
	s.bless()
	for _, member := range []string{"cleric", "ally"} {
		for _, d := range s.chars.byID[member].Statuses {
			s.NotEqual(first, d.Link, "%s holds nothing of the first cast", member)
		}
	}
	s.Equal([]string{"blessed", status.ConcentratingID, status.SpellLastingID}, s.held("cleric"), "the second cast is whole")
	s.Equal([]string{"blessed"}, s.held("ally"))
}

func (s *CastLastingSuite) TestARestEndsALasting() {
	s.launch(false)
	s.bless()
	s.Require().NotNil(s.lasting())
	_, err := s.mgr.Rest(s.ctx, &RestInput{Session: "sess", Kind: RestShort, Resters: []Rester{{Member: "cleric"}}})
	s.Require().NoError(err)
	s.Empty(s.held("cleric"), "a rest ends the lasting, and its link everything under it")
	s.Empty(s.held("ally"))
}

func (s *CastLastingSuite) TestTheTurnRowReadsConcentrationFromTheStatuses() {
	s.launch(true)
	s.False(s.concentratingRow())
	s.bless()
	s.True(s.concentratingRow(), "concentrating is held on the statuses path; no condition says so")
}

// fogHeld gives the cleric a Fog Cloud it holds together: its lasting and
// concentration under one link, and the area standing in the encounter
// under the cleric as its source (the source a break closes).
func (s *CastLastingSuite) fogHeld() {
	s.T().Helper()
	link := "cast:fog/application/0"
	cleric := s.chars.byID["cleric"]
	cleric.Statuses = append(cleric.Statuses,
		status.Data{ID: status.SpellLastingID, Link: link,
			With: map[string]any{"giver": "cleric", "link": link, status.NumberRounds: 600}},
		status.Data{ID: status.ConcentratingID, Link: link,
			With: map[string]any{"giver": "cleric", "link": link, "ability": "con",
				"spell_ref": refs.Spells.FogCloud().String(), "spell_name": "Fog Cloud"}},
	)
	stored := s.encounters.byID["sess"]
	stored.SightAreas = append(stored.SightAreas, encounter.SightAreaData{
		ID: "fog-cleric", SourceID: "cleric", Name: "Fog Cloud",
		Cells: []encounter.PositionData{{X: 5, Y: 4}},
	})
	s.Require().Len(s.areas("ally"), 1, "the fog stands")
}

// areas is the sight areas member is shown.
func (s *CastLastingSuite) areas(member string) []SightArea {
	s.T().Helper()
	out, err := s.mgr.Areas(s.ctx, &ViewInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out
}

// allyStrikesCleric has the ally swing at the cleric.
func (s *CastLastingSuite) allyStrikesCleric() {
	s.T().Helper()
	_, err := s.mgr.Attack(s.ctx, &AttackInput{Session: "sess", Attacker: "ally", Target: "cleric",
		DeclarationID: s.declaration("ally", VerbAttack).ID})
	s.Require().NoError(err)
}

// concentrationEnded is the concentration-ended beats the run told.
func (s *CastLastingSuite) concentrationEnded() []string {
	s.T().Helper()
	data, err := s.mgr.loadSessionData(s.ctx, "sess")
	s.Require().NoError(err)
	enc, err := s.mgr.loadWorld(s.ctx, data)
	s.Require().NoError(err)
	entries, err := enc.Story(&encounter.StoryInput{Audience: "ally"})
	s.Require().NoError(err)
	out := []string{}
	for _, e := range entries {
		if strings.Contains(string(e.Payload), `"beat":"`+encounter.BeatConcentrationEnded+`"`) {
			out = append(out, string(e.Payload))
		}
	}
	return out
}

// passToAlly ends the cleric's turn, so the ally may swing.
func (s *CastLastingSuite) passToAlly() { s.endTurn("cleric") }

func (s *CastLastingSuite) TestABreakByDamageWritesTheBeatNamingTheSpell() {
	// After the launch's initiative: the ally's d20 18 hits, 5 on the
	// longsword; the cleric's CON save rolls 1, plus 1 on Bless's d4 and 2
	// for CON 14: 4 against DC 10.
	s.rolls = []int{18, 5, 1, 1}
	s.launch(true)
	s.blessOn("cleric")
	s.passToAlly()
	s.allyStrikesCleric()
	beats := s.concentrationEnded()
	s.Require().Len(beats, 1, "the break is told once")
	s.Contains(beats[0], refs.Spells.Bless().String(), "the beat names the spell")
	s.Contains(beats[0], `"name":"Bless"`)
	s.Empty(s.held("cleric"), "the break ended the cast")
}

func (s *CastLastingSuite) TestAConcentratedAreaClosesAtABreak() {
	s.rolls = []int{18, 5, 1} // after the launch's initiative: a hit, 5 damage, the CON save's 1
	s.launch(true)
	s.fogHeld()
	s.passToAlly()
	s.allyStrikesCleric()
	s.Empty(s.areas("ally"), "the fog closed with the concentration")
}

func (s *CastLastingSuite) TestAConcentratedAreaClosesAtARest() {
	s.launch(false)
	s.fogHeld()
	_, err := s.mgr.Rest(s.ctx, &RestInput{Session: "sess", Kind: RestShort, Resters: []Rester{{Member: "cleric"}}})
	s.Require().NoError(err)
	s.Empty(s.areas("ally"), "the fog closed with the rest")
	s.Empty(s.held("cleric"))
}

func (s *CastLastingSuite) TestAConcentratedAreaClosesAtADeparture() {
	s.launch(false)
	s.fogHeld()
	_, err := s.mgr.Exit(s.ctx, &ExitInput{At: time.Unix(1_800_000_000, 0), Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Empty(s.held("cleric"), "the departure ended the concentration")
	s.Empty(s.areas("ally"), "the fog closed as its caster left")
}
