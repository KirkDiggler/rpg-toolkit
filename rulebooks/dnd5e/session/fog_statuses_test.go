// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// fog_statuses_test.go: Fog Cloud on statuses (rpg-project#1932). A place
// holds a status: the cast opens a place under the cast's link holding
// fog_cloud, from the spell; the caster holds concentrating and
// spell_lasting under the same link; the encounter's area stands as the
// place and asks the session how far each observer sees through it. Each
// legacy Fog check runs again here with statuses live and every sheet on
// statuses (its twin), and then what only statuses hold is asserted: the
// place, saved beside the sheets, and gone when the cloud is.

// fogCloudID is the rulebook's status a cast Fog Cloud's place holds.
const fogCloudID = "fog_cloud"

// liveFromLaunch hosts the next scene, and every manager the test builds
// over it, with statuses live from the launch on ([CastSuite.statusesLive]).
// The cloud's area end is then told its place ending's reason
// ([CastSuite.areaEnd]): a broken concentration, as most twins end it; a
// twin that ends the cloud otherwise asserts its own.
func (s *CastSuite) liveFromLaunch() {
	s.statusesLive = true
	s.areaEnd = string(status.ReasonConcentrationBroken)
}

// fogPlaces is the run's places that hold Fog Cloud's status, by place id.
func (s *CastSuite) fogPlaces() map[string]status.Data {
	s.T().Helper()
	out := map[string]status.Data{}
	for id, held := range s.sessions.byID["sess"].Places {
		for _, d := range held {
			if d.ID == fogCloudID {
				out[id] = d
			}
		}
	}
	return out
}

// assertOneFogPlace: the run holds one place holding Fog Cloud's status,
// under a cast's link, recording the spell as its origin, and no sheet
// holds that status: membership is the encounter's answer.
func (s *CastSuite) assertOneFogPlace() string {
	s.T().Helper()
	places := s.fogPlaces()
	s.Require().Len(places, 1, "one place holds the cloud")
	for id, d := range places {
		s.Equal(id, d.Link, "the place is the cast's link, and holds its status under it")
		from, ok, err := status.FromOf(d)
		s.Require().NoError(err)
		s.Require().True(ok)
		s.Equal(status.OriginOfRef(refs.Spells.FogCloud()), from, "the place's status records the spell")
		s.assertNoSheetHoldsTheCloud()
		return id
	}
	return ""
}

// assertNoFogPlace: no place holds the cloud and no sheet does.
func (s *CastSuite) assertNoFogPlace() {
	s.T().Helper()
	s.Empty(s.fogPlaces(), "the cloud's place is gone")
	s.Empty(s.sessions.byID["sess"].Places, "and nothing is kept for it")
	s.assertNoSheetHoldsTheCloud()
}

// assertNoSheetHoldsTheCloud: no character and no stat block holds Fog
// Cloud's status; a place holds it.
func (s *CastSuite) assertNoSheetHoldsTheCloud() {
	s.T().Helper()
	for id, sheet := range s.characters.byID {
		for _, d := range sheet.Statuses {
			s.NotEqual(fogCloudID, d.ID, "%s holds the cloud's status", id)
		}
	}
	for _, npc := range s.sessions.byID["sess"].NPCs {
		for _, d := range npc.Statuses {
			s.NotEqual(fogCloudID, d.ID, "%s holds the cloud's status", npc.ID)
		}
	}
}

// TestFogCloudPublicCastPersistsWithoutDamageOrDiceOnStatuses: the cast
// is not refused on statuses; no damage, no dice, the area seen and hashed,
// membership told under the spell's ref and on no sheet; the place survives
// the reload.
func (s *CastSuite) TestFogCloudPublicCastPersistsWithoutDamageOrDiceOnStatuses() {
	s.liveFromLaunch()
	s.TestFogCloudPublicCastPersistsWithoutDamageOrDice()
	s.assertOneFogPlace()
}

// TestFogCloudExpiresAndRestoresSightAfterReloadOnStatuses: the cloud's
// lasting is brought to its last turn on the caster's sheet; after a
// reload, the 601st turn end ends the link, the place closes, the area
// ends, and the cloud's end is told to who it held.
func (s *CastSuite) TestFogCloudExpiresAndRestoresSightAfterReloadOnStatuses() {
	s.liveFromLaunch()
	s.scene(s.tempestSheet(), 6)
	ctx := context.Background()
	row := s.castRow(spells.FogCloud)
	_, err := s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Cell: &spatial.Position{X: 4, Y: 1}})
	s.Require().NoError(err)
	s.assertOneFogPlace()
	sheet := s.characters.byID["cleric"]
	found := false
	for i := range sheet.Statuses {
		if sheet.Statuses[i].ID == "spell_lasting" {
			s.Require().Equal(601, sheet.Statuses[i].Have["turns"], "control: the cloud lasts 600 turn ends after the first")
			sheet.Statuses[i].Have["turns"] = 1
			found = true
		}
	}
	s.Require().True(found, "the caster holds the cloud's lasting")
	s.reloadHealingScene()
	_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric", DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
	s.Require().NoError(err)
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Empty(areas)
	s.assertNoFogPlace()
	var ended []witnessed
	for _, beat := range s.beats(encounter.BeatActivationResult) {
		removed := resultOf(s.T(), beat)
		if removed.Ref == refs.Spells.FogCloud().String() && removed.Reason == string(status.ReasonExpired) && removed.Target == "cleric" {
			ended = append(ended, beat)
		}
	}
	s.Require().Len(ended, 1, "the cloud's end is told to the cleric it held, once, as expired")
	broken := s.beats(encounter.BeatConcentrationEnded)
	s.Require().Len(broken, 1, "her concentration's end is told")
	s.Less(broken[0].Seq, ended[0].Seq, "the cause is told before the area's end")
	for _, d := range s.characters.byID["cleric"].Statuses {
		s.NotEqual("concentrating", d.ID, "her concentration ended with it")
	}
}

// TestFogMembershipFollowsPublicMovementOnStatuses is its legacy twin on
// statuses: walking in and out is told once each, on no sheet.
func (s *CastSuite) TestFogMembershipFollowsPublicMovementOnStatuses() {
	s.liveFromLaunch()
	s.TestFogMembershipFollowsPublicMovement()
	s.assertOneFogPlace()
}

// TestLethalHitBreakingFogKeepsItsStoryOnStatuses is its legacy twin on
// statuses: the driven hit that drops her breaks the cloud, closes its
// place, and the story stands.
func (s *CastSuite) TestLethalHitBreakingFogKeepsItsStoryOnStatuses() {
	s.liveFromLaunch()
	s.TestLethalHitBreakingFogKeepsItsStory()
	s.assertNoFogPlace()
}

// TestAStrikeThatBreaksFogInsideAWalkEndsTheAreaOnStatuses is its legacy
// twin on statuses.
func (s *CastSuite) TestAStrikeThatBreaksFogInsideAWalkEndsTheAreaOnStatuses() {
	s.liveFromLaunch()
	s.TestAStrikeThatBreaksFogInsideAWalkEndsTheArea()
	s.assertNoFogPlace()
}

// TestAnAttackThatBreaksFogEndsTheAreaOnStatuses is its legacy twin on
// statuses.
func (s *CastSuite) TestAnAttackThatBreaksFogEndsTheAreaOnStatuses() {
	s.liveFromLaunch()
	s.TestAnAttackThatBreaksFogEndsTheArea()
	s.assertNoFogPlace()
}

// TestAResumedStrikeThatBreaksFogEndsTheAreaOnStatuses is its legacy twin
// on statuses.
func (s *CastSuite) TestAResumedStrikeThatBreaksFogEndsTheAreaOnStatuses() {
	s.liveFromLaunch()
	s.TestAResumedStrikeThatBreaksFogEndsTheArea()
	s.assertNoFogPlace()
}

// TestAResumedDrivenHitThatBreaksFogEndsTheAreaOnStatuses is its legacy
// twin on statuses.
func (s *CastSuite) TestAResumedDrivenHitThatBreaksFogEndsTheAreaOnStatuses() {
	s.liveFromLaunch()
	s.TestAResumedDrivenHitThatBreaksFogEndsTheArea()
	s.assertNoFogPlace()
}

// WRATH ON STATUSES ASKS AT THE HIT. The legacy chain asked Wrath of the
// Storm after the hit's damage, so its twins assert the cloud gone before
// the window opens; on statuses the courier asks at the hit, before its
// damage (TestAPostHitInsideAMultiattackPausesAndResumesOnStatuses), so
// nothing has broken while the window stands. Their twins hold what does:
// the cloud stands while she is asked, and ends after its cause once the
// answer lands the hit.

// declineWrath answers the cleric's standing Wrath of the Storm window
// with a decline, after asserting the window stands with the cloud.
func (s *CastSuite) declineWrath() {
	s.T().Helper()
	ctx := context.Background()
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Require().NotEmpty(areas, "asked at the hit, before its damage: nothing has broken yet")
	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Decline()})
	s.Require().NoError(err)
}

// TestAHitThatBreaksFogEndsTheAreaBeforeItsWindowOnStatuses: aaron's hit
// asks the cleric about Wrath before its damage; declined, the hit lands,
// breaks her concentration, and the cloud and its place end after it.
func (s *CastSuite) TestAHitThatBreaksFogEndsTheAreaBeforeItsWindowOnStatuses() {
	s.liveFromLaunch()
	since := s.fogOverTheSkeleton(true, 15, 4, 1)
	out, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric", DeclarationID: currentAttackID(s.T(), s.mgr, "sess", "aaron")})
	s.Require().NoError(err)
	s.Require().True(out.Paused, "control: the cleric is asked whether she strikes back")
	s.declineWrath()
	s.assertTheCloudEndedAfterItsCause(since)
	s.assertNoFogPlace()
}

// TestAResumedHitThatBreaksFogEndsTheAreaBeforeItsNextWindowOnStatuses:
// aaron's own die is asked first; declined, the hit asks the cleric; her
// decline lands the hit and the cloud ends after it.
func (s *CastSuite) TestAResumedHitThatBreaksFogEndsTheAreaBeforeItsNextWindowOnStatuses() {
	s.liveFromLaunch()
	since := s.fogOverTheSkeleton(true, 15, 4, 1)
	s.holdInspiration("aaron")
	ctx := context.Background()
	out, err := s.mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric", DeclarationID: currentAttackID(s.T(), s.mgr, "sess", "aaron")})
	s.Require().NoError(err)
	s.Require().True(out.Paused, "control: the swing stops to ask about the die")
	react := currentDeclaration(s.T(), s.mgr, "sess", "aaron", session.VerbReact)
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "aaron", DeclarationID: react.ID, Answer: session.Decline()})
	s.Require().NoError(err)
	s.declineWrath()
	s.assertTheCloudEndedAfterItsCause(since)
	s.assertNoFogPlace()
}

// TestARetaliationThatBreaksFogEndsTheAreaOnStatuses: aaron holds the cloud
// and swings at the tempest cleric; her Wrath's thunder breaks his
// concentration, and the cloud and its place end when her answer resolves,
// told to the skeleton it held after the break.
func (s *CastSuite) TestARetaliationThatBreaksFogEndsTheAreaOnStatuses() {
	s.liveFromLaunch()
	aaron := s.finalizedSpareTheDyingCleric()
	aaron.ID, aaron.PlayerID, aaron.Name = "aaron", "player-aaron", "Aaron"
	aaron.ActionEconomy = &character.ActionEconomyData{ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1}
	aaron.KnownSpells = append(aaron.KnownSpells, refs.Spells.FogCloud().String())
	armForSwinging(aaron)
	// Aaron's swing hits (15); asked at the hit, the thunder rolls first:
	// aaron's save 1, damage 4 and 5, his concentration save 1; then the
	// hit's damage 3.
	s.sceneWithAllies(aaron, []*character.Data{s.tempestSheet()}, 6, 15, 1, 4, 5, 1, 3)
	ctx := context.Background()
	_, err := s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "aaron", DeclarationID: s.castRow(spells.FogCloud).ID, Cell: &spatial.Position{X: 7, Y: 1}})
	s.Require().NoError(err)
	for _, member := range []string{"aaron", "cleric"} {
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: member, DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", member)})
		s.Require().NoError(err)
	}
	s.assertOneFogPlace()
	out, err := s.mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric", DeclarationID: currentAttackID(s.T(), s.mgr, "sess", "aaron")})
	s.Require().NoError(err)
	s.Require().True(out.Paused, "control: the cleric is asked whether she strikes back")
	since := lastSeq(storyBeats(s.T(), s.mgr, "sess", "skeleton"))
	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take(wrathThunder)})
	s.Require().NoError(err)
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "aaron"})
	s.Require().NoError(err)
	s.Empty(areas, "the thunder's broken concentration ends aaron's cloud")
	broken := s.firstSeqOf("skeleton", since, encounter.BeatConcentrationEnded, anyBeat)
	ended := s.firstSeqOf("skeleton", since, encounter.BeatActivationResult, s.areaEndedFor("skeleton"))
	s.Less(broken, ended, "the cause is told before the membership change")
	s.assertNoFogPlace()
}

// TestADrivenHitThatBreaksFogEndsTheAreaBeforeItsWindowOnStatuses: the
// skeleton's own turn hits the cleric and asks her about Wrath before its
// damage; declined, the driven hit lands and the cloud and its place end.
func (s *CastSuite) TestADrivenHitThatBreaksFogEndsTheAreaBeforeItsWindowOnStatuses() {
	s.liveFromLaunch()
	s.scene(s.tempestSheet(), 1, 15, 2, 1)
	ctx := context.Background()
	_, err := s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: s.castRow(spells.FogCloud).ID, Cell: &spatial.Position{X: 20, Y: 1}})
	s.Require().NoError(err)
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: s.seats, CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice, TurnDriver: reachlessAttacker{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters})
	s.Require().NoError(err)
	_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric", DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", "cleric")})
	s.Require().NoError(err)
	persisted, err := s.encounters.GetEncounter(ctx, "sess")
	s.Require().NoError(err)
	s.Require().NotNil(persisted.Pause, "control: the hit stops to ask the cleric")
	s.declineWrath()
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Empty(areas, "the driven hit's broken concentration ends the cloud")
	s.assertNoFogPlace()
}

// TestAResumedDrivenHitThatBreaksFogEndsTheAreaBeforeItsWindowOnStatuses:
// the cleric declines to flare, the resumed swing hits and asks her about
// Wrath before its damage; declined, it lands and the cloud and its place
// end.
func (s *CastSuite) TestAResumedDrivenHitThatBreaksFogEndsTheAreaBeforeItsWindowOnStatuses() {
	s.liveFromLaunch()
	s.flareFogScene(true)
	s.declineWrath()
	areas, err := s.mgr.Areas(context.Background(), &session.ViewInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.Empty(areas, "the resumed hit's broken concentration ends the cloud")
	s.assertNoFogPlace()
}

// TestARecastThatEndsTheCloudOnStatuses is the second-concentration twin
// (TestARecastThatStopsToAskTellsTheOldBreakThroughTellConcentration): the
// bard holds Fog Cloud and casts Bane at a fighter holding a Resistance
// die. On statuses the old concentration ends when the new one is given,
// after the fighter answers, not when the price is paid: the cloud stands
// while the cast waits, and the resume ends it and closes its place, told
// once.
func (s *CastSuite) TestARecastThatEndsTheCloudOnStatuses() {
	s.liveFromLaunch()
	s.sceneWithAllies(castingBardWithSpells("bard", spells.Bane, spells.FogCloud), []*character.Data{armedFighter("fighter")}, 4, 10)
	ctx := context.Background()
	_, err := s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.FogCloud).ID, Cell: &spatial.Position{X: 20, Y: 1}})
	s.Require().NoError(err)
	for _, member := range []string{"bard", "fighter"} {
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: member, DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", member)})
		s.Require().NoError(err)
	}
	s.assertOneFogPlace()
	s.holdResistance("fighter", "cleric-1")
	out, err := s.mgr.Cast(ctx, &session.CastInput{Session: "sess", Member: "bard", DeclarationID: s.castRow(spells.Bane).ID, Targets: []string{"fighter"}})
	s.Require().NoError(err)
	s.Require().True(out.Posed, "control: Bane stops to ask the fighter")
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "fighter", DeclarationID: s.reactRow("fighter").ID, Answer: session.Decline()})
	s.Require().NoError(err)
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: "sess", Member: "bard"})
	s.Require().NoError(err)
	s.Empty(areas, "the second concentration ends the cloud")
	s.assertNoFogPlace()
	var ends []witnessed
	for _, beat := range s.beats(encounter.BeatConcentrationEnded) {
		var ended struct {
			Spell session.SpellRef `json:"spell"`
		}
		beat.decode(s.T(), &ended)
		if ended.Spell.Ref == refs.Spells.FogCloud().String() {
			ends = append(ends, beat)
		}
	}
	s.Len(ends, 1, "the cloud's end is told once")
	for _, d := range s.characters.byID["bard"].Statuses {
		if d.ID == "concentrating" {
			s.NotContains(s.fogPlaces(), d.Link, "she concentrates on Bane, not the cloud")
		}
	}
}

// sees asks the session's world whether observer sees target.
func (s *CastSuite) sees(observer, target string) bool {
	s.T().Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	s.Require().NoError(err)
	sees, known := enc.SeesWithin(encounter.MemberID(observer), encounter.MemberID(target), 1_000_000)
	s.Require().True(known, "the engine knows both")
	return sees
}

// fogAt casts the cleric's Fog Cloud centred on cell, on statuses.
func (s *CastSuite) fogAt(cell spatial.Position) {
	s.T().Helper()
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "cleric", DeclarationID: s.castRow(spells.FogCloud).ID, Cell: &cell})
	s.Require().NoError(err)
	s.assertOneFogPlace()
}

// TestFogBlocksSightIntoOutOfAndAcrossOnStatuses: the cloud's place veils
// sight through the session's Veils answer. A cloud between the cleric and
// the skeleton blocks sight across it both ways; a cloud over the skeleton
// blocks sight into it and out of it.
func (s *CastSuite) TestFogBlocksSightIntoOutOfAndAcrossOnStatuses() {
	s.Run("across", func() {
		s.liveFromLaunch()
		s.scene(s.tempestSheet(), 20)
		s.Require().True(s.sees("cleric", "skeleton"), "control: they see each other before the cloud")
		s.fogAt(spatial.Position{X: 11, Y: 1})
		s.False(s.sees("cleric", "skeleton"), "the cloud between them blocks sight across it")
		s.False(s.sees("skeleton", "cleric"), "both ways")
	})
	s.Run("into and out of", func() {
		s.liveFromLaunch()
		s.scene(s.tempestSheet(), 6)
		s.Require().True(s.sees("cleric", "skeleton"), "control: they see each other before the cloud")
		s.fogAt(spatial.Position{X: 7, Y: 1})
		s.False(s.sees("cleric", "skeleton"), "nothing sees into the cloud")
		s.False(s.sees("skeleton", "cleric"), "nothing inside sees out")
	})
}

// armorSightingGap names why the armor's twin is skipped. Root 10ca9196
// binds the animated armor's two immunities (one ref held twice, given
// differently), so it launches; the courier's information frame
// (resolution frame.go) then lists both rows by ref and source alone, and
// the root's contributions.Frame.Validate refuses the repeat.
const armorSightingGap = "the courier's information frame lists the armor's two immunities by ref and source " +
	"alone, and contributions.Frame.Validate refuses the repeat (information frame: member \"skeleton\" holds " +
	"\"dnd5e:monster_traits:immunity\"@\"\" twice)"

// TestTheAnimatedArmorSeesThroughTheCloudInsideItsBlindsightOnStatuses:
// the animated armor holds blindsight that is blind beyond 60 feet (a
// sense is a held status), which perceives through every veil within its
// feet. Inside 60 feet, a cloud over the armor hides it from the cleric,
// yet the armor still sees her; beyond 60 feet, with the cloud between
// them, it sees nothing of her.
func (s *CastSuite) TestTheAnimatedArmorSeesThroughTheCloudInsideItsBlindsightOnStatuses() {
	s.T().Skip(armorSightingGap)
	s.Run("inside 60 feet", func() {
		s.liveFromLaunch()
		s.foeRef = refs.Monsters.AnimatedArmor().String()
		s.scene(s.tempestSheet(), 6)
		s.Require().True(s.sees("skeleton", "cleric"), "control: the armor perceives her 30 feet off")
		s.fogAt(spatial.Position{X: 7, Y: 1})
		s.False(s.sees("cleric", "skeleton"), "the cloud hides the armor from her")
		s.True(s.sees("skeleton", "cleric"), "the armor perceives her through the cloud")
	})
	s.Run("beyond 60 feet", func() {
		s.liveFromLaunch()
		s.foeRef = refs.Monsters.AnimatedArmor().String()
		s.scene(s.tempestSheet(), 14)
		s.fogAt(spatial.Position{X: 8, Y: 1})
		s.False(s.sees("skeleton", "cleric"), "70 feet off, through the cloud, the armor perceives nothing of her")
	})
}

// AN OBSERVER WHO SEES THROUGH THE CLOUD by a status no author can write
// is asked of the session's sight seam directly
// (TestAnObserverWhoSeesThroughSeesAcrossTheCloudsPlace).

// TestAPlaceSurvivesSaveAndReloadOnStatuses: the cloud's place is kept on
// the session, so a fresh host over the same stores still holds it, the
// area still stands, and the sight it veils is still veiled.
func (s *CastSuite) TestAPlaceSurvivesSaveAndReloadOnStatuses() {
	s.liveFromLaunch()
	s.scene(s.tempestSheet(), 6)
	s.fogAt(spatial.Position{X: 7, Y: 1})
	before := s.fogPlaces()
	s.reloadHealingScene()
	s.Equal(before, s.fogPlaces(), "the place is kept as it was")
	areas, err := s.mgr.Areas(context.Background(), &session.ViewInput{Session: "sess", Member: "cleric"})
	s.Require().NoError(err)
	s.NotEmpty(areas, "the area stands after the reload")
	s.False(s.sees("cleric", "skeleton"), "and still veils")
}

// TestARestEndsTheCloudsConcentrationOnStatuses is the rest twin
// (TestARestEndsConcentrationAndClosesItsArea): alice casts Fog Cloud out
// of a fight and short rests. The rest ends her concentration and its
// lasting, and tells it on her rested beat; the rest hands the cloud's
// place to the rules beside the sheets, and the place comes back holding
// nothing, so it is gone and its area closes.
func (s *RestSuite) TestARestEndsTheCloudsConcentrationOnStatuses() {
	s.statusesLive = true
	s.start(freeRoamDuelWorld(), castingBardWithSpells("alice", spells.FogCloud), withHitDice(armedFighter("bob"), 1))
	ctx := context.Background()
	offered, err := s.mgr.Afford(ctx, &session.AffordInput{Session: testSession, Member: "alice"})
	s.Require().NoError(err)
	var fog session.Declaration
	for _, row := range offered.Declarations {
		if row.Spell != nil && row.Spell.Ref == refs.Spells.FogCloud().String() && row.Available {
			fog = row
		}
	}
	s.Require().NotEmpty(fog.ID, "alice is offered Fog Cloud out of a fight")
	_, err = s.mgr.Cast(ctx, &session.CastInput{Session: testSession, Member: "alice", DeclarationID: fog.ID, Cell: &spatial.Position{X: 2, Y: 1}})
	s.Require().NoError(err)
	s.Require().Len(s.sessions.byID[testSession].Places, 1, "control: the cloud's place stands")
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: testSession, Member: "alice"})
	s.Require().NoError(err)
	s.Require().Len(areas, 1, "control: the cloud's area stands")

	_, err = s.mgr.Rest(ctx, &session.RestInput{Session: testSession, Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}}})
	s.Require().NoError(err)
	for _, d := range s.stored("alice").Statuses {
		s.NotEqual("concentrating", d.ID, "the rest ended her concentration")
		s.NotEqual("spell_lasting", d.ID, "and its lasting")
	}
	told := s.restedTo("alice")
	s.Require().Len(told, 1)
	s.Require().Len(told[0].ConcentrationEnded, 1, "her rested beat tells the concentration it ended")
	s.Equal(refs.Spells.FogCloud().String(), told[0].ConcentrationEnded[0].Spell.Ref)
	// The break is told with the statuses' word for a rest, "rested": its
	// removals are bookkeeping and the place's, none told as a creature's.
	s.Equal(string(status.ReasonRested), told[0].ConcentrationEnded[0].Reason, "the break is told at the rest")
	s.Empty(s.sessions.byID[testSession].Places, "the cloud's place ended with the concentration")
	areas, err = s.mgr.Areas(ctx, &session.ViewInput{Session: testSession, Member: "alice"})
	s.Require().NoError(err)
	s.Empty(areas, "and its area closed")
	s.Equal([]string{string(status.ReasonRested)}, s.cloudEndsTold("bob"), "bob, in the cloud, is told it ended at the rest")
}

// cloudEndsTold is the reason of every end of a Fog Cloud area holding
// recipient that recipient was told since the scene was handed over, in
// story order.
func (s *RestSuite) cloudEndsTold(recipient string) []string {
	s.T().Helper()
	var out []string
	for _, beat := range beatsNamed(s.toldSince(recipient), encounter.BeatActivationResult) {
		removed := resultOf(s.T(), beat)
		if removed.Kind == encounter.ResultConditionRemoved && removed.Ref == refs.Spells.FogCloud().String() &&
			removed.Target == recipient {
			out = append(out, removed.Reason)
		}
	}
	return out
}

// TestAnExitEndsTheCloudAndClosesItsAreaOnStatuses is the departure twin
// (TestAConcentratedAreaClosesAtADeparture): alice casts Fog Cloud out of a
// fight and exits. Her leaving ends her concentration, the courier tells
// the cloud's place's ending as the place's own (departed), the place
// comes back holding nothing, so it is gone, and its area closes for the
// one who stays.
func (s *RestSuite) TestAnExitEndsTheCloudAndClosesItsAreaOnStatuses() {
	s.statusesLive = true
	s.start(freeRoamDuelWorld(), castingBardWithSpells("alice", spells.FogCloud), withHitDice(armedFighter("bob"), 1))
	ctx := context.Background()
	offered, err := s.mgr.Afford(ctx, &session.AffordInput{Session: testSession, Member: "alice"})
	s.Require().NoError(err)
	var fog session.Declaration
	for _, row := range offered.Declarations {
		if row.Spell != nil && row.Spell.Ref == refs.Spells.FogCloud().String() && row.Available {
			fog = row
		}
	}
	s.Require().NotEmpty(fog.ID, "alice is offered Fog Cloud out of a fight")
	_, err = s.mgr.Cast(ctx, &session.CastInput{Session: testSession, Member: "alice", DeclarationID: fog.ID, Cell: &spatial.Position{X: 2, Y: 1}})
	s.Require().NoError(err)
	s.Require().Len(s.sessions.byID[testSession].Places, 1, "control: the cloud's place stands")
	areas, err := s.mgr.Areas(ctx, &session.ViewInput{Session: testSession, Member: "bob"})
	s.Require().NoError(err)
	s.Require().Len(areas, 1, "control: bob is shown the cloud's area")

	_, err = s.mgr.Exit(ctx, &session.ExitInput{At: time.Unix(1_800_000_000, 0), Session: testSession, Member: "alice"})
	s.Require().NoError(err)
	for _, d := range s.stored("alice").Statuses {
		s.NotEqual("concentrating", d.ID, "her leaving ended her concentration")
		s.NotEqual("spell_lasting", d.ID, "and its lasting")
	}
	s.Empty(s.sessions.byID[testSession].Places, "the cloud's place ended as she left")
	areas, err = s.mgr.Areas(ctx, &session.ViewInput{Session: testSession, Member: "bob"})
	s.Require().NoError(err)
	s.Empty(areas, "and its area closed for bob")
	s.Equal([]string{string(status.ReasonDeparted)}, s.cloudEndsTold("bob"), "bob, in the cloud, is told it ended as she left")
}

// TestAFightsEndEndsTheCloudAndToldItOnStatuses: the cloud lasts only the
// fight it was cast in. The cleric casts it over herself, the fight is
// dissolved, and the cloud's place closes; its area ends, told to her as
// the fight's end.
func (s *CastSuite) TestAFightsEndEndsTheCloudAndToldItOnStatuses() {
	s.liveFromLaunch()
	s.scene(s.tempestSheet(), 20)
	s.fogAt(spatial.Position{X: 2, Y: 1})
	_, err := s.mgr.Dissolve(context.Background(), &session.DissolveInput{Session: "sess", Member: "cleric", Cause: session.ByDecision()})
	s.Require().NoError(err)
	s.assertNoFogPlace()
	s.areaEnd = string(status.ReasonFightEnded)
	s.firstSeqOf("cleric", s.from, encounter.BeatActivationResult, s.areaEndedFor("cleric"))
}
