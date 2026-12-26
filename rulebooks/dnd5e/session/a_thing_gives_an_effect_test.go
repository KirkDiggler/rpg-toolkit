// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_thing_gives_an_effect_test.go is rpg-project#1547 (story #1448): a thing
// whose `lets` entry writes its effect in place (`give: { heal: 2d4+2 }`) is
// offered as the row "Heal · <thing>", heals through Activate, tells its roll
// to everyone, and costs what its author wrote. Played on the small site
// testdata/a-thing-gives-an-effect-walk.yaml, never the castle.
//
// Each scene's fixture is built before the first door. After the first door,
// every change of state comes through a door (a line said, Equip, Activate,
// Rest, or a decided blow from another member or the sparrer).

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

const (
	effectSitePath = "testdata/a-thing-gives-an-effect-walk.yaml"

	potionRowName = "Heal · Potion of healing"
	salveRowName  = "Heal · Salve"
	mendersRow    = "Heal · Mender's cloak"
	sparrerHostil = "stance: neutral # sparrers"
)

// newEffectScene launches the site in free roam for the sheets given.
func newEffectScene(t *testing.T, sheets ...*character.Data) *usedUpScene {
	t.Helper()
	return newEffectSceneWith(t, session.Pass{}, nil, sheets...)
}

// newEffectSceneWith launches the site with a turn driver and the text
// changes asked, as [newUsedUpSceneWith] does for its own site. The scene's
// readers and doors are the used-up scene's: they never name the site.
func newEffectSceneWith(
	t *testing.T, driver session.TurnDriver, changes []string, sheets ...*character.Data,
) *usedUpScene {
	t.Helper()
	s := &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &secondWindDice{}, run: "sess"}
	s.chars = newFakeCharacters(sheets...)
	s.manager(driver)
	raw, err := os.ReadFile(effectSitePath)
	require.NoError(t, err)
	text := string(raw)
	for i := 0; i < len(changes); i += 2 {
		require.Contains(t, text, changes[i], "the site has the text being changed")
		text = strings.Replace(text, changes[i], changes[i+1], 1)
	}
	s.compiled, err = dungeonspec.Load([]byte(text))
	require.NoError(t, err)
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = hostLaunch(s.mgr, context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "effect-site", Dungeon: &s.compiled, Party: party,
	})
	require.NoError(t, err)
	return s
}

// effectItem is a thing as the site's block compiles, for a fixture sheet.
func effectItem(t *testing.T, id, item, block string) magicitems.Data {
	t.Helper()
	compiled, err := magicitems.Compile(&magicitems.CompileInput{ID: item, Authored: json.RawMessage(block)})
	require.NoError(t, err)
	made, err := magicitems.New(id, compiled.Description,
		magicitems.Stamp{Site: "effect-site", Item: item, Version: "v1"})
	require.NoError(t, err)
	return made
}

func fixturePotion(t *testing.T, id string) magicitems.Data {
	return effectItem(t, id, "healing-potion",
		`{"name":"Potion of healing","charges":{"max":1},"lets":[{"give":{"heal":"2d4+2"},"cost":{"charges":1}}]}`)
}

func fixtureSalve(t *testing.T, id string) magicitems.Data {
	return effectItem(t, id, "salve",
		`{"name":"Salve","charges":{"max":3},"lets":[{"give":{"heal":5},"cost":{"charges":1,"action":"bonus"}}]}`)
}

// healResult is the activation-result beat the member's story holds for the
// one activation in it, with the activated beat before it.
func healResult(t *testing.T, s *usedUpScene, member string) activationResult {
	t.Helper()
	told := activationEvents(t, storyBeats(t, s.mgr, s.run, member))
	return resultOf(t, told[1])
}

// healResults is every activation result the member's story holds, in order.
func healResults(t *testing.T, s *usedUpScene, member string) []activationResult {
	t.Helper()
	var out []activationResult
	for _, beat := range beatsNamed(storyBeats(t, s.mgr, s.run, member), encounter.BeatActivationResult) {
		out = append(out, resultOf(t, beat))
	}
	return out
}

// diceOf is the dice the calculation's components rolled, in order.
func diceOf(calc *session.RollCalculation) []*session.DiceTrace {
	var out []*session.DiceTrace
	for _, c := range calc.Components {
		if c.Dice != nil {
			out = append(out, c.Dice)
		}
	}
	return out
}

// Test 1. Given by a line with nothing worn, the potion's row is offered
// under the heal's name and the thing's; an unworn cloak that grants a heal
// offers nothing.
func TestAGivenPotionIsOfferedAsAHealRowAndAnUnwornCloakIsNot(t *testing.T) {
	s := newEffectScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-potion")
	s.say("alice", "guard-1", "give-second-potion")
	s.say("alice", "guard-1", "give-cloak")

	rows := s.rowsNamed("alice", potionRowName)
	require.Len(t, rows, 2, "each potion is a row of its own, nothing worn")
	require.Len(t, held(s.stored("alice"), "menders-cloak"), 1, "she owns the cloak")
	for _, row := range rows {
		require.True(t, row.Available, "the potion is available")
		require.Equal(t, refs.Actions.Heal().String(), row.Ability.Ref, "it is the heal ability")
		require.Equal(t, session.SlotNone, row.Slot, "a potion costs no action")
	}
	require.Empty(t, s.rowsNamed("alice", mendersRow), "an unworn cloak grants no row, beside the potions' rows")
}

// Test 2. In free roam the use heals exactly the decided dice plus the bonus,
// tells the roll to both members, and tells the user alone that it is used up.
func TestUsingAPotionHealsTheDecidedRollAndTellsTheUserAlone(t *testing.T) {
	s := newEffectScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-potion")
	s.say("alice", "guard-1", "give-second-potion")
	s.say("bob", "guard-1", "give-potion")
	s.hurt("alice", "bob")
	require.Equal(t, 21, s.stored("alice").HitPoints, "40 less the blow's 19")
	rows := s.rowsNamed("alice", potionRowName)
	require.Len(t, rows, 2)

	s.activate("alice", rows[0].ID)

	require.Equal(t, 31, s.stored("alice").HitPoints, "21 plus two d4 (4 and 4) plus the 2")
	for _, member := range []string{"alice", "bob"} {
		result := healResult(t, s, member)
		require.Equal(t, encounter.ResultHealingApplied, result.Kind, member)
		require.Equal(t, "alice", result.Target, member)
		require.Equal(t, refs.Actions.Heal().String(), result.Ref, member)
		require.Equal(t, "Heal", result.Name, member)
		require.Equal(t, 10, *result.Requested, member)
		require.Equal(t, 21, *result.Before, member)
		require.Equal(t, 31, *result.After, member)
		require.NotNil(t, result.Calculation, member)
		require.Equal(t, 10, result.Calculation.Total, member)
		dice := diceOf(result.Calculation)
		require.Len(t, dice, 1, "%s read the one pool", member)
		require.Equal(t, "2d4", dice[0].Notation, member)
		require.Equal(t, []int{4, 4}, dice[0].FinalRolls, "the decided faces, %s", member)
		require.Equal(t, 8, dice[0].Subtotal, member)
	}
	require.Contains(t, s.shown("bob"), "You receive: Potion of healing.", "bob reads what he was shown")
	require.Equal(t, 1, timesShown(s.shown("alice"), "You use up: Potion of healing."), "the user is told once")
	require.Zero(t, timesShown(s.shown("bob"), "You use up: Potion of healing."), "and bob is not told of alice's")
	left := held(s.stored("alice"), "healing-potion")
	require.Len(t, left, 1, "one potion is still on the sheet, beside the one used")
	require.NotEqual(t, rows[0].Ability.Giver.ItemID, left[0].ID, "the one used is the one gone")
	require.Len(t, s.rowsNamed("alice", potionRowName), 1, "and the other is still offered")
}

// Test 3. A fixed heal is exactly its number, carries no die, and spends one
// charge of three: the thing stays and is still offered.
func TestASalveHealsExactlyFiveWithNoDieAndKeepsTwoCharges(t *testing.T) {
	s := newEffectScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-salve")
	s.say("alice", "guard-1", "give-potion")
	s.hurt("alice", "bob")
	require.Contains(t, s.shown("alice"), "You receive: Salve.", "alice has been shown something")
	salve := held(s.stored("alice"), "salve")
	require.Len(t, salve, 1)
	require.Equal(t, 3, itemLeft(s.stored("alice"), salve[0].ID), "three charges before the use")
	require.Equal(t, 21, s.stored("alice").HitPoints)

	s.activate("alice", s.rowsNamed("alice", potionRowName)[0].ID)
	require.Equal(t, 31, s.stored("alice").HitPoints, "21 plus the potion's 10")
	s.activate("alice", s.rowsNamed("alice", salveRowName)[0].ID)

	require.Equal(t, 36, s.stored("alice").HitPoints, "31 plus exactly 5")
	results := healResults(t, s, "bob")
	require.Len(t, results, 2, "bob read the potion's result and the salve's")
	require.Len(t, diceOf(results[0].Calculation), 1, "the potion's roll holds a die, read by diceOf")
	result := results[1]
	require.Equal(t, 5, *result.Requested)
	require.Equal(t, 5, result.Calculation.Total, "the salve's roll carries a total")
	require.Empty(t, diceOf(result.Calculation), "and no die")
	require.Len(t, held(s.stored("alice"), "salve"), 1, "the salve is still on the sheet")
	require.Equal(t, 2, itemLeft(s.stored("alice"), salve[0].ID), "with two charges left")
	require.Zero(t, timesShown(s.shown("alice"), "You use up: Salve."), "no sentence of use up")
	again := s.rowsNamed("alice", salveRowName)
	require.Len(t, again, 1, "still offered")
	require.True(t, again[0].Available)
}

// fightScene is alice, with her things on the sheet before the fight, three
// rounds into a fight with the sparrer, hurt by the sparrer's decided blows
// and on her turn again.
func fightScene(t *testing.T, things ...magicitems.Data) *usedUpScene {
	t.Helper()
	alice := fighter("alice", 100)
	wearing := ""
	for _, thing := range things {
		require.NoError(t, character.AddItem(alice, thing))
		if thing.From.Item == "menders-cloak" {
			wearing = thing.ID
		}
	}
	if wearing != "" {
		// Worn through the rulebook's own door, before the launch.
		sheet, err := character.Load(context.Background(), alice)
		require.NoError(t, err)
		require.NoError(t, sheet.EquipItem(character.SlotCloak, wearing))
		alice, err = sheet.ToData()
		require.NoError(t, err)
	}
	s := newEffectSceneWith(t, session.Driver(), []string{sparrerHostil, "stance: hostile # sparrers"}, alice)
	ctx := context.Background()
	turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: s.run, Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, "alice", turn.Active, "the fight is on and alice is first")
	require.Equal(t, 100, s.stored("alice").HitPoints, "a launch starts her at full health")
	s.dice.mu.Lock()
	s.dice.strike = true
	s.dice.mu.Unlock()
	for round := 0; round < 3; round++ {
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{
			Session: s.run, Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, s.run, "alice"),
		})
		require.NoError(t, err)
		turn, err = s.mgr.Turn(ctx, &session.TurnInput{Session: s.run, Member: "alice"})
		require.NoError(t, err)
		require.Equal(t, "alice", turn.Active, "it is alice's turn again")
	}
	s.dice.mu.Lock()
	s.dice.strike = false
	s.dice.mu.Unlock()
	require.Equal(t, 76, s.stored("alice").HitPoints, "three critical dagger hits of 8 off her 100")
	return s
}

// Test 4a. In a fight a potion costs no action: two are used on one turn and
// both land, and the turn's actions are what they were.
func TestInAFightTwoPotionsAreUsedOnOneTurnAndCostNoAction(t *testing.T) {
	s := fightScene(t, fixturePotion(t, "potion-1"), fixturePotion(t, "potion-2"))
	economy := s.stored("alice").ActionEconomy
	require.NotNil(t, economy)
	require.Equal(t, 1, economy.BonusActionsRemaining, "her bonus action is there to spend")
	require.Equal(t, 1, economy.ActionsRemaining, "and her action")
	rows := s.rowsNamed("alice", potionRowName)
	require.Len(t, rows, 2)
	require.Len(t, held(s.stored("alice"), "healing-potion"), 2, "both potions are on the sheet before")

	s.activate("alice", rows[0].ID)
	require.Equal(t, 86, s.stored("alice").HitPoints, "76 plus 10")
	s.activate("alice", s.rowsNamed("alice", potionRowName)[0].ID)

	sheet := s.stored("alice")
	require.Equal(t, 96, sheet.HitPoints, "and 10 more: both landed")
	require.Equal(t, 1, sheet.ActionEconomy.BonusActionsRemaining, "no bonus action was spent")
	require.Equal(t, 1, sheet.ActionEconomy.ActionsRemaining, "no action was spent")
	require.Equal(t, 2, timesShown(s.shown("alice"), "You use up: Potion of healing."), "both are used up")
	require.Empty(t, held(sheet, "healing-potion"), "and both are off the sheet")
}

// Test 4b. In a fight a salve costs a bonus action: its first use spends one
// charge and the bonus action; a second use on the turn is refused as the
// session refuses any ability whose cost cannot be paid, and spends no charge.
func TestInAFightASalveCostsABonusActionAndASecondUseIsRefused(t *testing.T) {
	s := fightScene(t, fixtureSalve(t, "salve-1"))
	require.Equal(t, 3, itemLeft(s.stored("alice"), "salve-1"), "three charges before the use")
	require.Equal(t, 1, s.stored("alice").ActionEconomy.BonusActionsRemaining, "her bonus action is there to spend")
	rows := s.rowsNamed("alice", salveRowName)
	require.Len(t, rows, 1)
	require.True(t, rows[0].Available)
	require.Equal(t, session.SlotBonus, rows[0].Slot)

	s.activate("alice", rows[0].ID)

	require.Equal(t, 81, s.stored("alice").HitPoints, "76 plus 5")
	require.Equal(t, 2, itemLeft(s.stored("alice"), "salve-1"), "one charge spent")
	require.Zero(t, s.stored("alice").ActionEconomy.BonusActionsRemaining, "and the bonus action")
	second := s.rowsNamed("alice", salveRowName)
	require.Len(t, second, 1, "the row is still offered")
	require.False(t, second[0].Available, "but it cannot be paid")
	require.NotNil(t, second[0].Why)
	require.Equal(t, "bonus: 1 needed, 0 left", second[0].Why.Text)

	_, err := s.mgr.Activate(context.Background(), &session.ActivateInput{
		Session: s.run, Member: "alice", DeclarationID: second[0].ID,
	})
	require.ErrorIs(t, err, session.ErrStaleDeclaration, "the unavailable row is refused as stale")
	require.Equal(t, 81, s.stored("alice").HitPoints, "nothing was healed")
	require.Equal(t, 2, itemLeft(s.stored("alice"), "salve-1"), "and the charge was not spent")
}

// Test 5. A worn cloak's row is offered, heals its decided roll, is not used up, and a short rest through Rest refills it.
func TestAWornMendersCloakHealsAndAShortRestRefillsIt(t *testing.T) {
	s := newEffectScene(t, fighter("alice", 40), fighter("bob", 40))
	s.say("alice", "guard-1", "give-cloak")
	s.say("alice", "guard-1", "give-potion")
	require.Len(t, s.rowsNamed("alice", potionRowName), 1, "rowsNamed returns the potion's row")
	require.Empty(t, s.rowsNamed("alice", mendersRow), "in the pack the cloak offers nothing")
	cloak := held(s.stored("alice"), "menders-cloak")
	require.Len(t, cloak, 1, "though she owns it")
	_, err := s.mgr.Equip(context.Background(), &session.EquipInput{
		Character: "alice", Slot: string(character.SlotCloak), Item: cloak[0].ID,
	})
	require.NoError(t, err)
	s.hurt("alice", "bob")
	require.Equal(t, 21, s.stored("alice").HitPoints)
	rows := s.rowsNamed("alice", mendersRow)
	require.Len(t, rows, 1, "worn, its row is offered")
	require.True(t, rows[0].Available)
	// Off a turn no row carries a slot (Second Wind's does not either); the
	// cloak's bonus action is shown in a fight, in the next test.
	require.Equal(t, 1, itemLeft(s.stored("alice"), cloak[0].ID), "one charge before the use")

	s.activate("alice", rows[0].ID)

	require.Equal(t, 32, s.stored("alice").HitPoints, "21 plus a d10 (10) plus the 1")
	result := healResult(t, s, "bob")
	dice := diceOf(result.Calculation)
	require.Len(t, dice, 1)
	require.Equal(t, "1d10", dice[0].Notation)
	require.Equal(t, []int{10}, dice[0].FinalRolls)
	require.Equal(t, 11, result.Calculation.Total)
	require.Len(t, held(s.stored("alice"), "menders-cloak"), 1, "its charge refills, so it stays")
	require.Zero(t, itemLeft(s.stored("alice"), cloak[0].ID), "with nothing left in it")
	spent := s.rowsNamed("alice", mendersRow)[0]
	require.False(t, spent.Available, "the row cannot be used until the rest")

	_, err = s.mgr.Rest(context.Background(), &session.RestInput{
		Session: s.run, Kind: session.RestShort, Resters: []session.Rester{{Member: "alice"}},
	})
	require.NoError(t, err)
	require.Equal(t, 1, itemLeft(s.stored("alice"), cloak[0].ID), "the short rest refills it")
	require.True(t, s.rowsNamed("alice", mendersRow)[0].Available)
}

func fixtureCloak(t *testing.T, id string) magicitems.Data {
	return effectItem(t, id, "menders-cloak",
		`{"name":"Mender's cloak","slot":"cloak","charges":{"max":1,"refills":{"on":["short rest"]}},`+
			`"lets":[{"give":{"heal":"1d10+1"},"cost":{"charges":1,"action":"bonus"}}]}`)
}

// Test 5b. In a fight a worn cloak's row costs a bonus action: the use heals
// its decided roll and spends the bonus action and the cloak's one charge.
func TestInAFightAWornMendersCloakCostsABonusAction(t *testing.T) {
	s := fightScene(t, fixtureCloak(t, "cloak-1"))
	require.Equal(t, 1, s.stored("alice").ActionEconomy.BonusActionsRemaining, "her bonus action is there to spend")
	rows := s.rowsNamed("alice", mendersRow)
	require.Len(t, rows, 1, "the worn cloak's row is offered")
	require.True(t, rows[0].Available)
	require.Equal(t, session.SlotBonus, rows[0].Slot)
	require.Equal(t, 1, itemLeft(s.stored("alice"), "cloak-1"), "one charge before the use")

	s.activate("alice", rows[0].ID)

	require.Equal(t, 87, s.stored("alice").HitPoints, "76 plus a d10 (10) plus the 1")
	require.Zero(t, s.stored("alice").ActionEconomy.BonusActionsRemaining, "the bonus action is spent")
	require.Zero(t, itemLeft(s.stored("alice"), "cloak-1"), "and the charge")
	require.False(t, s.rowsNamed("alice", mendersRow)[0].Available, "so the row cannot be paid now")
}
