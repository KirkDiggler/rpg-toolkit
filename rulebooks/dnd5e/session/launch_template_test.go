// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// launch_template_test.go is the session's half of "stat blocks as content"
// (rpg-project#555, plan T3): a placement whose ref names a template the
// dungeon authored spawns through monster.FromTemplate, and the member it
// makes is an ordinary monster from then on.
//
// THE FIXTURE IS THE AUTHORING DIALECT'S OWN castle kitchen, copied into this
// module's testdata because the encounter module's testdata is not this
// module's to read. Each test that needs a variant edits the source text, so
// what is launched is always a file an author could have written.
//
// THE NUMBERS ARE DERIVED, NEVER PASSED. The file says STR 13, CON 12, 2d8 and
// a chain shirt. It never says 11 hit points or armor class 13, so a sheet
// that reads 11 and 13 can only have come from the rulebook's assembly.

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const castleKitchenFixture = "testdata/world-builder-v4-castle-kitchen.yaml"

// faceDice hands every die the same face, and the face can change between
// verbs: ordinary 10s while the board stands, then a 1 for a swing that must
// miss.
type faceDice struct{ face int }

func (d *faceDice) Roll(_ context.Context, size int) (int, error) { return onTheDie(d.face, size), nil }

// LaunchTemplateSuite launches the castle kitchen.
type LaunchTemplateSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	stream     *fakeStream
	dice       *faceDice
	mgr        *session.Manager
}

func TestLaunch_TemplateSuite(t *testing.T) { suite.Run(t, new(LaunchTemplateSuite)) }

func (s *LaunchTemplateSuite) SetupTest() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.stream = &fakeStream{}
	s.dice = &faceDice{face: 10}
	characters := newFakeCharacters(armedFighter("alice"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters,
		Characters: characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
}

// castle is the fixture compiled, after each edit replaces its first text
// with its second. An edit that matches nothing fails the test rather than
// launching the unedited file.
func (s *LaunchTemplateSuite) castle(edits ...[2]string) *dungeonspec.Compiled {
	s.T().Helper()
	raw, err := os.ReadFile(castleKitchenFixture)
	s.Require().NoError(err)
	source := string(raw)
	for _, edit := range edits {
		s.Require().Contains(source, edit[0], "the edit must match the fixture")
		source = strings.Replace(source, edit[0], edit[1], 1)
	}
	compiled, err := dungeonspec.Load([]byte(source))
	s.Require().NoError(err)
	return withWorld(&compiled, castleWorld)
}

func (s *LaunchTemplateSuite) launch(dungeon *dungeonspec.Compiled) error {
	_, err := hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: testSession, Dungeon: dungeon, Party: []string{"alice"},
	})
	return err
}

// sheet is the sheet the launch recorded for a monster.
func (s *LaunchTemplateSuite) sheet(id string) *monster.Data {
	s.T().Helper()
	stored, ok := s.sessions.byID[testSession]
	s.Require().True(ok, "the launch stored no session")
	for i := range stored.NPCs {
		if stored.NPCs[i].ID == id {
			return &stored.NPCs[i]
		}
	}
	s.Require().Failf("no sheet", "the launch recorded no sheet for %q", id)
	return nil
}

func (s *LaunchTemplateSuite) actionRefs(id string) []string {
	s.T().Helper()
	var out []string
	for _, action := range s.sheet(id).Actions {
		s.Require().NotNil(action.Ref, "%s: every action names its weapon", id)
		out = append(out, action.Ref.String())
	}
	return out
}

func (s *LaunchTemplateSuite) assertNothingSpawned() {
	s.T().Helper()
	_, err := s.sessions.GetSession(context.Background(), testSession)
	s.ErrorIs(err, session.ErrNotFound, "no session is written")
	s.Zero(s.encounters.saves, "no world is written")
	s.Empty(s.stream.published, "nobody is told anything arrived")
}

// placement returns the compiled binding with id. The carrier identifies a
// binding by its member id, so the test mutates the same shape Launch resolves.
func (s *LaunchTemplateSuite) placement(dungeon *dungeonspec.Compiled, id string) *dungeonspec.MonsterPlacement {
	s.T().Helper()
	for i := range dungeon.Monsters {
		if dungeon.Monsters[i].MemberID == id {
			return &dungeon.Monsters[i]
		}
	}
	s.Require().Failf("no binding", "the compiled dungeon has no binding %q", id)
	return nil
}

// TestResolve_AddWeaponsAppendsToBase proves template augmentation preserves
// the resolved order: the human base's unarmed strike precedes the addition.
func (s *LaunchTemplateSuite) TestResolve_AddWeaponsAppendsToBase() {
	dungeon := s.castle()
	template := dungeon.Templates["guard"]
	template.Weapons = nil
	template.AddWeapons = []string{refs.Weapons.LightCrossbow().String()}
	dungeon.Templates["guard"] = template

	s.Require().NoError(s.launch(dungeon))
	s.Equal([]string{refs.Weapons.UnarmedStrike().String(), refs.Weapons.LightCrossbow().String()}, s.actionRefs("guard-1"))
}

// TestResolve_RemoveWeaponsRemovesFromResolved proves a binding drop sees the
// template-resolved list, including template additions.
func (s *LaunchTemplateSuite) TestResolve_RemoveWeaponsRemovesFromResolved() {
	dungeon := s.castle()
	template := dungeon.Templates["guard"]
	template.AddWeapons = []string{refs.Weapons.LightCrossbow().String()}
	dungeon.Templates["guard"] = template
	s.placement(dungeon, "guard-1").RemoveWeapons = []string{refs.Weapons.LightCrossbow().String()}

	s.Require().NoError(s.launch(dungeon))
	s.Equal([]string{refs.Weapons.Spear().String()}, s.actionRefs("guard-1"))
}

// TestResolve_BindingReplaceThenAugment proves a binding replacement erases
// earlier layers before its own additions and drops are applied.
func (s *LaunchTemplateSuite) TestResolve_BindingReplaceThenAugment() {
	dungeon := s.castle()
	binding := s.placement(dungeon, "guard-1")
	binding.Weapons = []string{refs.Weapons.Club().String()}
	binding.AddWeapons = []string{refs.Weapons.LightCrossbow().String()}
	binding.RemoveWeapons = []string{refs.Weapons.Club().String()}

	s.Require().NoError(s.launch(dungeon))
	s.Equal([]string{refs.Weapons.LightCrossbow().String()}, s.actionRefs("guard-1"))
}

// TestResolve_NothingStatedKeepsArms proves nil remains absence: a direct
// stat-block placement with no action fields retains its native arms.
func (s *LaunchTemplateSuite) TestResolve_NothingStatedKeepsArms() {
	dungeon := s.castle()
	binding := s.placement(dungeon, "guard-1")
	binding.Ref = refs.Monsters.Goblin().String()
	binding.Weapons, binding.AddWeapons, binding.RemoveWeapons = nil, nil, nil

	s.Require().NoError(s.launch(dungeon))
	s.Equal([]string{refs.Weapons.Scimitar().String(), refs.Weapons.Shortbow().String()}, s.actionRefs("guard-1"))
}

// TestResolve_TemplateRemoveAbsentRefuses proves template drops name their
// authored field when the layer has no matching weapon.
func (s *LaunchTemplateSuite) TestResolve_TemplateRemoveAbsentRefuses() {
	dungeon := s.castle()
	template := dungeon.Templates["guard"]
	template.RemoveWeapons = []string{refs.Weapons.Halberd().String()}
	dungeon.Templates["guard"] = template

	err := s.launch(dungeon)
	s.Require().Error(err)
	s.Contains(err.Error(), "templates.guard.removeWeapons[0]")
	s.assertNothingSpawned()
}

// TestResolve_BindingRemoveAbsentRefuses proves binding drops are evaluated
// after template resolution and name their own field on refusal.
func (s *LaunchTemplateSuite) TestResolve_BindingRemoveAbsentRefuses() {
	dungeon := s.castle()
	s.placement(dungeon, "guard-1").RemoveWeapons = []string{refs.Weapons.Halberd().String()}

	err := s.launch(dungeon)
	s.Require().Error(err)
	s.Contains(err.Error(), "monsterBindings.guard-1.removeWeapons[0]")
	s.assertNothingSpawned()
}

// TestLaunch_TemplateGuardSpawnsWithDerivedNumbers is the headline: the
// guard's numbers are the rulebook's derivation of what the author wrote,
// and the sheet keeps the author's ref.
func (s *LaunchTemplateSuite) TestLaunch_TemplateGuardSpawnsWithDerivedNumbers() {
	s.Require().NoError(s.launch(s.castle()))

	guard := s.sheet("guard-1")
	s.Equal(11, guard.MaxHitPoints, "2d8 averages 9, plus CON 12's +1 per die")
	s.Equal(11, guard.HitPoints, "a guard arrives unhurt")
	s.Equal(13, guard.ArmorClass, "a chain shirt is 13 plus DEX 10's +0")
	s.Require().NotNil(guard.Ref)
	s.Equal("dnd5e:monsters:guard", guard.Ref.String(),
		"the sheet names the template the author placed, not the human it derives from")
	s.Equal([]string{"dnd5e:weapons:spear"}, s.actionRefs("guard-1"),
		"the template's spear, and nothing of the base's fists")

	s.Require().Len(guard.Actions, 1)
	s.Require().NotNil(guard.Actions[0].Attack)
	s.Equal(3, guard.Actions[0].Attack.AttackBonus, "STR 13's +1 and the base's proficiency +2")
	s.Equal(12, guard.Senses.PassivePerception, "10, WIS 11's +0, and trained perception's +2")
	s.Equal([]monster.ProficiencyData{{Skill: "perception", Bonus: 2}}, guard.Proficiencies,
		"the author's one trained skill, at the proficiency bonus")
	s.Equal("guard", guard.Name, "an unnamed template is called by its id, never by its base")

	cook := s.sheet("cook-1")
	s.Equal(4, cook.MaxHitPoints, "the human base's 1d8 at CON 10: an unstated field is the base's")
	s.Equal(10, cook.ArmorClass, "nothing worn")
	s.Equal([]string{"dnd5e:weapons:dagger"}, s.actionRefs("cook-1"))
	s.Equal("dnd5e:monsters:cook", cook.Ref.String())
}

// TestLaunch_TemplateCaptainSpawnsWithDerivedNumbers places the fixture's
// captain, whose block states four scores, its own proficiency and two
// weapons, so every one of those fields is observed on a launched sheet.
func (s *LaunchTemplateSuite) TestLaunch_TemplateCaptainSpawnsWithDerivedNumbers() {
	s.Require().NoError(s.launch(s.castle(
		[2]string{
			"      - {id: cook-1,",
			"      - {id: captain-1, ref: 'dnd5e:monsters:captain', startingCell: { location: { q: 0, r: 0 } }}\n      - {id: cook-1,",
		},
		[2]string{"      cook-1: {faction: kitchen}", "      cook-1: {faction: kitchen}\n      captain-1: {faction: watch}"},
	)))

	captain := s.sheet("captain-1")
	s.Equal(65, captain.MaxHitPoints, "10d8 averages 45, plus CON 14's +2 on each of ten dice")
	s.Equal(16, captain.ArmorClass, "a breastplate is 14 plus DEX 14's +2, at the medium-armor cap")
	s.Equal(3, captain.ProficiencyBonus, "the author's proficiency, not the base's 2")
	s.Equal([]string{"dnd5e:weapons:longsword", "dnd5e:weapons:javelin"}, s.actionRefs("captain-1"))
	for _, action := range captain.Actions {
		s.Require().NotNil(action.Attack)
		s.Equal(5, action.Attack.AttackBonus, "%s: STR 15's +2 and proficiency 3", action.Ref.String())
		s.Require().NotNil(action.Attack.Ability)
		s.Equal(2, action.Attack.Ability.Modifier, "%s: STR 15 adds +2 to damage", action.Ref.String())
	}
	s.Equal("1d8", captain.Actions[0].Attack.Damage[0].Dice, "the longsword's die, with STR added at the roll")
}

// TestLaunch_TemplateCarriesNameAndExperience: what the author wrote about
// identity and worth reaches the sheet. Experience never inherits, so an
// authored 150 is 150, and a stated name replaces the template's id.
func (s *LaunchTemplateSuite) TestLaunch_TemplateCarriesNameAndExperience() {
	s.Require().NoError(s.launch(s.castle([2]string{
		"  cook:\n    base: dnd5e:monsters:human",
		"  cook:\n    base: dnd5e:monsters:human\n    name: Head Cook\n    experience: 150",
	})))

	cook := s.sheet("cook-1")
	s.Equal("Head Cook", cook.Name)
	s.Equal(150, cook.Experience, "the author's experience, never the base's 0")
	s.Zero(s.sheet("guard-1").Experience, "an unstated experience is worth nothing")
}

// TestLaunch_PlacementWeaponsReplaceTemplateWeapons is R9: a binding's
// `weapons:` replaces a template's weapons wholesale, exactly as it replaces
// a rulebook monster's, and touches nobody else placed from the same block.
func (s *LaunchTemplateSuite) TestLaunch_PlacementWeaponsReplaceTemplateWeapons() {
	s.Require().NoError(s.launch(s.castle([2]string{
		"guard-2: {faction: watch}",
		"guard-2: {faction: watch, weapons: ['dnd5e:weapons:club']}",
	})))

	s.Equal([]string{"dnd5e:weapons:club"}, s.actionRefs("guard-2"), "club only: the spear is gone")
	s.Equal([]string{"dnd5e:weapons:spear"}, s.actionRefs("guard-1"),
		"the other guard keeps the template's spear")
	s.Equal(11, s.sheet("guard-2").MaxHitPoints, "re-arming changes the weapons and nothing else")
}

// TestLaunch_TemplateShadowingRulebookIsRefused is R2 at launch: a template
// named `goblin` would make `dnd5e:monsters:goblin` mean two things, and the
// launch refuses before anything stands.
func (s *LaunchTemplateSuite) TestLaunch_TemplateShadowingRulebookIsRefused() {
	err := s.launch(s.castle(
		[2]string{"  cook:\n", "  goblin:\n"},
		[2]string{"ref: 'dnd5e:monsters:cook'", "ref: 'dnd5e:monsters:goblin'"},
	))

	s.Require().ErrorIs(err, session.ErrShadowedRef)
	s.Contains(err.Error(), `template "goblin" shadows rulebook monster "dnd5e:monsters:goblin"; rename the template`)
	s.assertNothingSpawned()
}

// TestLaunch_TemplateWithUnknownBaseIsRefused is R8: a base nothing ships is
// refused by its name, never assembled from nothing.
func (s *LaunchTemplateSuite) TestLaunch_TemplateWithUnknownBaseIsRefused() {
	err := s.launch(s.castle([2]string{
		"  cook:\n    base: dnd5e:monsters:human",
		"  cook:\n    base: dnd5e:monsters:elf",
	}))

	s.Require().ErrorIs(err, session.ErrUnknownContent)
	s.Contains(err.Error(), "elf", "the author is told which base")
	s.Contains(err.Error(), "cook-1", "and which placement it stopped on")
	s.assertNothingSpawned()
}

// TestLaunch_TemplateMemberIsAttackableAndTurnsHostile is the R1 pin: a
// creature placed from a template is a monster to every rule downstream. A
// swing at the neutral cook is not refused as a non-target, the aggression
// law turns the kitchen hostile to the party, and the kitchen is in the
// fight.
//
// THE COOK STANDS NEXT TO THE PARTY'S SEAT, one cell from where the fixture
// puts it, so a sword can reach. ALICE'S TURN IS AUTHORED: this seam has no
// free-roam attack offer (bothways_test.go says why), and the castle is civil,
// so nothing forms a fight on its own. THE SWING MISSES ON PURPOSE (every die
// a 1): the claim is that the kitchen turns, not that the cook dies, and a
// cook at 4 hit points would fall out of the fight it is claimed to join.
func (s *LaunchTemplateSuite) TestLaunch_TemplateMemberIsAttackableAndTurnsHostile() {
	s.Require().NoError(s.launch(s.castle([2]string{
		"{id: cook-1, ref: 'dnd5e:monsters:cook', startingCell: { location: { q: -1, r: 2 } }}",
		"{id: cook-1, ref: 'dnd5e:monsters:cook', startingCell: { location: { q: -1, r: 1 } }}",
	})))
	launched := storyBeats(s.T(), s.mgr, testSession, "alice")
	s.Require().Empty(beatsNamed(launched, encounter.BeatFightStarted),
		"precondition: the castle is civil and nothing is fighting")
	authorTurnClock(s.T(), s.encounters, testSession, []string{"alice"}, 0)
	s.dice.face = 1

	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: testSession, Attacker: "alice", Target: "cook-1",
		DeclarationID: currentAttackID(s.T(), s.mgr, testSession, "alice"),
	})
	s.Require().NotErrorIs(err, session.ErrNotATarget, "a template member is a monster, and a monster can be attacked")
	s.Require().NoError(err)

	s.Run("the kitchen and the party are hostile", func() {
		turned := beatsNamed(storyBeatsAfter(s.T(), s.mgr, testSession, "alice", lastSeq(launched)), encounter.BeatStance)
		s.Require().Len(turned, 1, "alice heard the pair turn exactly once")
		var body struct {
			Between []string `json:"between"`
			Stance  string   `json:"stance"`
		}
		turned[0].decode(s.T(), &body)
		s.ElementsMatch([]string{"kitchen", encounter.FactionParty}, body.Between)
		s.Equal(string(encounter.StanceHostile), body.Stance)
	})

	s.Run("the cook is in the fight", func() {
		turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: testSession, Member: "cook-1"})
		s.Require().NoError(err)
		s.Equal(session.ClockTurn, turn.Clock)
	})

	s.Run("the watch stays out of it", func() {
		turn, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: testSession, Member: "guard-1"})
		s.Require().NoError(err)
		s.Equal(session.ClockWorld, turn.Clock, "the watch was never attacked and is still neutral to the party")
	})
}
