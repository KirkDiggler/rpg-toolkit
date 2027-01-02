// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// berserker_row_test.go is the Berserker's row through the session's verbs
// (rpg-project#2017): the LevelUp door offers the Path of the Berserker at
// level 3 by the generic subclass choice; the turn menu offers Frenzy beside
// Rage; pressing it gives frenzied and raging and tells both; the bonus
// melee attack frenzied banks at a later turn's start is a row; and the
// exhaustion given as the rage ends is told to the table.
//
// The session carries. Nothing here names Frenzy in session code: the
// sheet's own abilities give the Frenzy row, the description gives both
// statuses, the capacity frenzied banks gives the attack row, and a
// boundary's givings ([resolution.BoundaryOutcome.Given]) give the told
// exhaustion.

// advancingLevelTwoBarbarian is a level-2 barbarian who has earned level 3,
// the level a barbarian picks a Primal Path at. Pools are seeded at their
// level-2 maxima so the level's change is a real transition.
func advancingLevelTwoBarbarian(id string) *character.Data {
	barbarian := ragingBarbarian(id, 2)
	setLevel(barbarian, 2)
	barbarian.Experience = 900
	barbarian.HitPoints, barbarian.MaxHitPoints = 25, 25
	barbarian.Resources = map[coreResources.ResourceKey]character.RecoverableResourceData{
		resources.HitDice:     {Current: 2, Maximum: 2},
		resources.RageCharges: {Current: 2, Maximum: 2},
	}
	barbarian.Statuses = session.CreatedStatusesForTest(classes.Barbarian, 2)
	return barbarian
}

// subclassChoice is the subclass question next level asks, failing the test
// when the level asks none.
func subclassChoice(t *testing.T, mgr *session.Manager, id string) session.LevelChoice {
	t.Helper()
	next, err := mgr.NextLevel(context.Background(), &session.NextLevelInput{Character: id})
	require.NoError(t, err)
	for _, choice := range next.Choices {
		if choice.Kind == session.LevelChoiceSubclass {
			return choice
		}
	}
	t.Fatalf("level %d asks no subclass question of %s: %+v", next.ClassLevel, id, next.Choices)
	return session.LevelChoice{}
}

// berserkerAtThree is a barbarian levelled from 2 to 3 as a Berserker through
// the LevelUp door, the sheet as the door stored it.
func berserkerAtThree(t *testing.T, id string) *character.Data {
	t.Helper()
	mgr, characters := advancementManager(t, testDice{}, advancingLevelTwoBarbarian(id))
	choice := subclassChoice(t, mgr, id)
	_, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character: id, HitPointMethod: session.HitPointsAverage,
		Choices: []session.LevelChoiceSubmission{{ChoiceID: choice.ID, Selections: []string{subclassRef(classes.Berserker)}}},
	})
	require.NoError(t, err)
	return characters.byID[id]
}

// holdsFeature reports whether the sheet holds the feature ref names.
func holdsFeature(t *testing.T, sheet *character.Data, ref string) bool {
	t.Helper()
	for _, raw := range sheet.Features {
		var feature struct {
			Ref json.RawMessage `json:"ref"`
		}
		require.NoError(t, json.Unmarshal(raw, &feature))
		var text string
		if json.Unmarshal(feature.Ref, &text) == nil && text == ref {
			return true
		}
		var parts struct{ Module, Type, ID string }
		if json.Unmarshal(feature.Ref, &parts) == nil && parts.Module+":"+parts.Type+":"+parts.ID == ref {
			return true
		}
	}
	return false
}

// TestABarbarianLevelsToThreeAsABerserker: the LevelUp door offers the
// Berserker by the subclass choice it offers any class, and the stored sheet
// names the path and holds Frenzy.
func TestABarbarianLevelsToThreeAsABerserker(t *testing.T) {
	mgr, _ := advancementManager(t, testDice{}, advancingLevelTwoBarbarian("brakka"))
	require.Contains(t, subclassChoice(t, mgr, "brakka").Options, subclassRef(classes.Berserker),
		"level 3 offers the Path of the Berserker")

	stored := berserkerAtThree(t, "brakka")
	require.Equal(t, 3, stored.Level)
	require.Equal(t, classes.Berserker, stored.SubclassID, "the stored sheet names the Berserker")
	require.True(t, holdsFeature(t, stored, refs.Features.Frenzy().String()), "and holds Frenzy")
	require.Equal(t, 3, stored.Resources[resources.RageCharges].Maximum, "with the level's three rages")
}

// berserkerScene is a level-3 Berserker, levelled through the door, in the
// activation scene: alice faces a skeleton beside her, bob is sealed away.
func berserkerScene(t *testing.T) *activationEventScene {
	t.Helper()
	return newActivationEventScene(t, berserkerAtThree(t, "alice"), armedFighter("bob"))
}

// TestRageAndFrenzyAreBothOfferedToABerserker: the menu offers Frenzy as its
// own row, a bonus action on herself, priced in the rage's uses; a
// barbarian 3 of no path that has rows has none.
func TestRageAndFrenzyAreBothOfferedToABerserker(t *testing.T) {
	scene := berserkerScene(t)
	frenzyRef, rageRef := refs.Features.Frenzy().String(), refs.Features.Rage().String()
	out, err := scene.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)

	frenzy := activationFor(t, out.Declarations, frenzyRef)
	rage := activationFor(t, out.Declarations, rageRef)
	require.True(t, frenzy.Available)
	require.True(t, rage.Available)
	require.Equal(t, session.SlotBonus, frenzy.Slot, "Frenzy costs a bonus action")
	require.Equal(t, session.TargetNone, frenzy.TargetKind, "on herself: nobody to pick")
	require.NotEqual(t, frenzy.ID, rage.ID, "its own row, with its own selector")

	// Priced in the rage's uses: spent, the row reads out of charges, as
	// Rage's does.
	spendRage(scene.characters, "alice")
	out, err = scene.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	frenzy = activationFor(t, out.Declarations, frenzyRef)
	require.False(t, frenzy.Available)
	require.NotNil(t, frenzy.Why)
	require.Equal(t, session.ShortfallNoBudget, frenzy.Why.Reason)
	require.Equal(t, session.CurrencyCharges, frenzy.Why.Currency)
	require.Equal(t, 0, frenzy.Why.Left)

	t.Run("a barbarian who took no Berserker level has no Frenzy", func(t *testing.T) {
		out := affordFor(t, ragingBarbarian("alice", 2))
		for _, d := range activations(out.Declarations) {
			require.NotEqual(t, frenzyRef, d.Ability.Ref)
		}
	})
}

// frenzy presses alice's Frenzy row.
func frenzy(t *testing.T, scene *activationEventScene) {
	t.Helper()
	_, err := scene.mgr.Activate(context.Background(), &session.ActivateInput{
		Session: "sess", Member: "alice",
		DeclarationID: activationSelector(t, scene.mgr, "alice", refs.Features.Frenzy().String()),
	})
	require.NoError(t, err)
}

// givenTold is every status-given result told to member since the scene
// was set, by name.
func givenTold(t *testing.T, scene *activationEventScene, member string) []activationResult {
	t.Helper()
	var told []activationResult
	for _, beat := range beatsNamed(scene.since(t, member), encounter.BeatActivationResult) {
		result := resultOf(t, beat)
		if result.Kind == encounter.ResultStatusGiven {
			told = append(told, result)
		}
	}
	return told
}

// namesOf is the results' names, in order.
func namesOf(results []activationResult) []string {
	names := make([]string, 0, len(results))
	for _, r := range results {
		names = append(names, r.Name)
	}
	return names
}

// berserkerHolds reports whether member's held rows hold the status ref names.
func berserkerHolds(t *testing.T, scene *activationEventScene, member, statusID string) bool {
	t.Helper()
	ref := status.RefOf(statusID).String()
	return slices.ContainsFunc(heldOf(t, scene.mgr, "sess", member).Rows, func(row session.StatusRow) bool {
		return row.Ref == ref
	})
}

// TestFrenzyIsToldAsFrenziedAndRaging: pressing Frenzy spends the bonus
// action and one rage, gives both statuses, and tells both.
func TestFrenzyIsToldAsFrenziedAndRaging(t *testing.T) {
	scene := berserkerScene(t)
	before := storedSheet(t, scene.characters, "alice").Resources[resources.RageCharges].Current

	frenzy(t, scene)

	stored := storedSheet(t, scene.characters, "alice")
	require.Zero(t, stored.ActionEconomy.BonusActionsRemaining, "the bonus action is spent")
	require.Equal(t, before-1, stored.Resources[resources.RageCharges].Current, "one rage is spent")
	require.True(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Frenzied().ID)), "she holds frenzied")
	require.True(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Raging().ID)), "and raging")
	require.Subset(t, namesOf(givenTold(t, scene, "alice")), []string{"Frenzied", "Raging"},
		"both are told to her")
}

// roundBackToAlice ends turns until alice is active again.
func roundBackToAlice(t *testing.T, scene *activationEventScene) {
	t.Helper()
	ctx := context.Background()
	for range 8 {
		turn, err := scene.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "alice"})
		require.NoError(t, err)
		_, err = scene.mgr.EndTurn(ctx, &session.EndTurnInput{
			Session: "sess", Member: turn.Active,
			DeclarationID: currentEndTurnID(t, scene.mgr, "sess", turn.Active),
		})
		require.NoError(t, err)
		turn, err = scene.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "alice"})
		require.NoError(t, err)
		if turn.Active == "alice" {
			return
		}
	}
	t.Fatal("the turn never came back to alice")
}

// TestTheRageEndingTellsExhaustion: her rage ends at the end of a turn she
// neither swung nor was hit, frenzied ends with it, and the exhaustion it
// gives is told to the table and held.
func TestTheRageEndingTellsExhaustion(t *testing.T) {
	scene := berserkerScene(t)
	frenzy(t, scene)
	roundBackToAlice(t, scene) // the frenzy turn's end is graced
	roundBackToAlice(t, scene) // this turn's end is not: the rage ends

	require.False(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Raging().ID)), "the rage is over")
	require.False(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Frenzied().ID)), "and the frenzy with it")
	require.True(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Exhaustion().ID)), "she is exhausted")

	var exhaustion []activationResult
	for _, r := range givenTold(t, scene, "alice") {
		if r.Ref == status.RefOf(string(refs.Statuses.Exhaustion().ID)).String() {
			exhaustion = append(exhaustion, r)
		}
	}
	require.Len(t, exhaustion, 1, "the exhaustion is told to her, once")
	require.Equal(t, "Exhaustion", exhaustion[0].Name)
}

// TestAFirstRestTellsTheExhaustionItsFrenzyGave: a sheet that left a run
// frenzied comes to its next run; the first-admission long rest ends the
// rage, frenzied ends with it, and the exhaustion it gives is told once she
// stands ([resolution.LongRestOutput.Given]). Its count after the rest is
// rpg-project#2048's (the rest's order), not asserted here.
func TestAFirstRestTellsTheExhaustionItsFrenzyGave(t *testing.T) {
	first := berserkerScene(t)
	frenzy(t, first)
	frenzied := storedSheet(t, first.characters, "alice")

	scene := newActivationEventScene(t, frenzied, armedFighter("bob"))
	require.False(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Frenzied().ID)), "the rest ended the frenzy")

	exhaustion := status.RefOf(string(refs.Statuses.Exhaustion().ID)).String()
	var told []activationResult
	for _, beat := range beatsNamed(storyBeats(t, scene.mgr, "sess", "alice"), encounter.BeatActivationResult) {
		if r := resultOf(t, beat); r.Kind == encounter.ResultStatusGiven && r.Ref == exhaustion {
			told = append(told, r)
		}
	}
	require.Len(t, told, 1, "the exhaustion the first rest gave is told to her, once")
}

// TestABlowThatDropsHerTellsExhaustion: the skeleton's swing drops her to 0,
// the rage ends at 0, frenzied ends with it, and the exhaustion it gives
// inside the blow ([resolution.Output.Given]) is told to her and held. Her
// Dexterity and Constitution are 10 here, so the swing lands on armour
// class 10, and she stands at 1 hit point.
func TestABlowThatDropsHerTellsExhaustion(t *testing.T) {
	soft := berserkerAtThree(t, "alice")
	soft.AbilityScores[abilities.DEX], soft.AbilityScores[abilities.CON] = 10, 10
	scene := drivenActivationEventScene(t, soft, armedFighter("bob"), closingDriver{})
	frenzy(t, scene)
	low := storedSheet(t, scene.characters, "alice")
	low.HitPoints = 1
	require.NoError(t, scene.characters.SaveCharacter(context.Background(), low))

	// Her turn ends; the skeleton's is driven: it swings.
	_, err := scene.mgr.EndTurn(context.Background(), &session.EndTurnInput{
		Session: "sess", Member: "alice", DeclarationID: currentEndTurnID(t, scene.mgr, "sess", "alice"),
	})
	require.NoError(t, err)

	require.Zero(t, storedSheet(t, scene.characters, "alice").HitPoints, "the skeleton's swing drops her")
	require.False(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Raging().ID)), "the rage ends at 0")
	require.True(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Exhaustion().ID)), "she is exhausted")
	exhaustion := status.RefOf(string(refs.Statuses.Exhaustion().ID)).String()
	n := 0
	for _, r := range givenTold(t, scene, "alice") {
		if r.Ref == exhaustion {
			n++
		}
	}
	require.Equal(t, 1, n, "the exhaustion is told to her, once")
}

// TestAJoiningFirstRestTellsTheExhaustionItsFrenzyGave: as at a launch, a
// frenzied sheet joining a run it was never in rests first, and the
// exhaustion its frenzy gives as the rest ends the rage is told once she
// stands.
func TestAJoiningFirstRestTellsTheExhaustionItsFrenzyGave(t *testing.T) {
	first := berserkerScene(t)
	frenzy(t, first)
	frenzied := storedSheet(t, first.characters, "alice")

	characters := newFakeCharacters(frenzied, armedFighter("bob"))
	sessions := newFakeSessions()
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions, Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)
	launchScene(t, mgr, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("bob", 1, 1)},
	})
	_, err = mgr.Join(context.Background(), &session.JoinInput{Session: "sess", Member: "alice", Position: spatial.Position{X: 2, Y: 1}})
	require.NoError(t, err)

	exhaustion := status.RefOf(string(refs.Statuses.Exhaustion().ID)).String()
	n := 0
	for _, beat := range beatsNamed(storyBeats(t, mgr, "sess", "alice"), encounter.BeatActivationResult) {
		if r := resultOf(t, beat); r.Kind == encounter.ResultStatusGiven && r.Ref == exhaustion {
			n++
		}
	}
	require.Equal(t, 1, n, "the exhaustion the joining rest gave is told to her, once")
}

// TestADepartingFrenzyTellsItsExhaustion: she leaves the run frenzied; her
// frenzy ends as she goes (rpg-project#2014 G5), and the exhaustion it
// gives is told to her before she leaves ([resolution.DepartOutput.Given])
// and is on the sheet she leaves with.
func TestADepartingFrenzyTellsItsExhaustion(t *testing.T) {
	scene := berserkerScene(t)
	frenzy(t, scene)

	_, err := scene.mgr.Exit(context.Background(), &session.ExitInput{Session: "sess", Member: "alice", At: time.Unix(1_800_000_000, 0)})
	require.NoError(t, err)

	stored := storedSheet(t, scene.characters, "alice")
	_, exhausted := status.Find(stored.Statuses, string(refs.Statuses.Exhaustion().ID))
	require.True(t, exhausted, "she leaves exhausted")
	exhaustion := status.RefOf(string(refs.Statuses.Exhaustion().ID)).String()
	n := 0
	for _, r := range givenTold(t, scene, "alice") {
		if r.Ref == exhaustion {
			n++
		}
	}
	require.Equal(t, 1, n, "the exhaustion is told to her, once, before she goes")
}
