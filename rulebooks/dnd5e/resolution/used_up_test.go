// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// A resolution says which things it used up (rpg-project#1448). The character
// that paid is the only one that knows a spend used a thing up, and this module
// is the only one that holds that character, so the output says it.
//
// Every test here resolves an item's ability the way the session does: the
// sheet describes the item's grant, the description is built into an action and
// its cost is paid at the door by the sheet that owns the item. The healer is
// the activation suite's fighter, hurt, alone in the fight, rolling a d10 that
// shows 6.

// packDescription is a thing with no slot, `max` charges, and what its holder
// can do with it: second wind for one charge. It refills on the rests named,
// and never when none are named.
func packDescription(id, name string, max int, refillOn ...coreResources.ResetType) magicitems.Description {
	return magicitems.Description{
		Ref:  core.Ref{Module: "site", Type: "items", ID: core.ID(id)},
		Name: name,
		Pools: map[string]magicitems.Pool{
			"charges": {Maximum: max, RestoreOn: refillOn},
		},
		Grants: map[string]magicitems.Grant{
			"second-wind": {
				Ability:    *refs.Features.SecondWind(),
				Parameters: json.RawMessage(`{"level":1}`),
				Pool:       "charges",
				Uses:       1,
			},
		},
	}
}

// wornCloakDescription is the same grant on a worn thing: it has a slot, so a spend
// never uses it up.
func (s *ActivationTestSuite) wornCloakDescription() magicitems.Description {
	d := packDescription("lieutenants-cloak", "Lieutenant's cloak", 1,
		coreResources.ResetShortRest, coreResources.ResetLongRest)
	d.Slots = []string{"cloak"}

	return d
}

func (s *ActivationTestSuite) ownedThing(id string, d magicitems.Description) magicitems.Data {
	item, err := magicitems.New(id, d, magicitems.Stamp{Site: "the-site", Item: string(d.Ref.ID), Version: "v1"})
	s.Require().NoError(err)

	return item
}

func (s *ActivationTestSuite) draught(id string) magicitems.Data {
	return s.ownedThing(id, packDescription("healing-draught", "Healing draught", 1))
}

func (s *ActivationTestSuite) key(id string) magicitems.Data {
	return s.ownedThing(id, magicitems.Description{
		Ref: core.Ref{Module: "site", Type: "items", ID: "brass-key"}, Name: "Brass key",
	})
}

// holder is the hurt activation fighter owning the things, in a fight on turn 1.
func (s *ActivationTestSuite) holder(items ...magicitems.Data) *character.Data {
	data := s.fighterAt(1, 4, 12)
	for _, item := range items {
		s.Require().NoError(character.AddItem(data, item))
	}

	return data
}

// holderWearingTheCloak is the holder with the cloak worn, through the door the
// rulebook offers (Character.EquipItem) before the sheet is turned into data and
// before any resolution is run. The cloak must be among the items.
func (s *ActivationTestSuite) holderWearingTheCloak(items ...magicitems.Data) *character.Data {
	data := s.holder(items...)
	sheet, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	s.Require().NoError(sheet.EquipItem(character.SlotCloak, "cloak-1"))
	worn, err := sheet.ToData()
	s.Require().NoError(err)

	return worn
}

// resolveGrant resolves one grant of an owned item the way the session does and
// returns the output: the sheet describes the grant, the description becomes an
// action, its cost is paid at the door on the given turn.
func (s *ActivationTestSuite) resolveGrant(data *character.Data, itemID string, turn int) *Output {
	sheet, err := character.Load(s.ctx, data)
	s.Require().NoError(err)
	granted, err := sheet.GrantedAbility(&character.GrantedAbilityInput{ItemID: itemID, Grant: "second-wind"})
	s.Require().NoError(err)

	return s.resolveDefinition(data, granted.Definition, turn)
}

func (s *ActivationTestSuite) resolveDefinition(
	data *character.Data, definition *combatActions.Definition, turn int,
) *Output {
	machine, err := NewAction(&ActionInput{
		Definition: *definition, AttackerID: activationFighterID, Roller: fixedRoller{face: 6},
	})
	s.Require().NoError(err)
	out, err := s.resolveOnBus(events.NewEventBus(), machine,
		s.world(encounter.MemberInput{ID: activationFighterID, Kind: encounter.KindPlayer,
			Position: spatial.Position{X: 1, Y: 1}}),
		[]Participant{{Character: data}},
		&Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: turn, Speed: 30}})
	s.Require().NoError(err)

	return out
}

// ownedIDs reads the things a sheet lists as owned, in the order it keeps them.
func ownedIDs(data *character.Data) []string {
	ids := []string{}
	for _, row := range data.Inventory {
		if row.Authored != nil {
			ids = append(ids, row.Authored.ID)
		}
	}

	return ids
}

// chargesLeft is what the sheet says an owned item has left in its pool.
func chargesLeft(data *character.Data, itemID string) (int, bool) {
	for _, row := range data.Inventory {
		if row.Authored != nil && row.Authored.ID == itemID {
			return row.Authored.Left["charges"], true
		}
	}

	return 0, false
}

func (s *ActivationTestSuite) usedUpEntry(itemID, name string) UsedUpItem {
	return UsedUpItem{CharacterID: activationFighterID, ItemID: itemID, Name: name}
}

// USED UP TEST 1. The draught's second wind is resolved: it heals, the payer's
// sheet no longer lists the draught but still lists the key, and the output
// names the draught as used up by the payer.
func (s *ActivationTestSuite) TestAResolvedDraughtIsNamedUsedUpAndGoneFromTheSheet() {
	data := s.holder(s.draught("draught-1"), s.key("key-1"))
	s.Require().Equal([]string{"draught-1", "key-1"}, ownedIDs(data), "both are listed before the use")

	out := s.resolveGrant(data, "draught-1", 1)

	s.Equal([]UsedUpItem{s.usedUpEntry("draught-1", "Healing draught")}, out.UsedUp)
	sheet := dirty(out, activationFighterID)
	s.Require().NotNil(sheet, "the payer comes back dirty")
	s.Equal([]string{"key-1"}, ownedIDs(sheet), "the sheet lists the key and no longer the draught")
	s.Equal(11, sheet.HitPoints, "4 plus a rolled 6 plus fighter level 1")
	s.Equal(EffectHealingApplied, heal(s, out).Kind, "the healing is in the outcome")
}

// USED UP TEST 2. Of two draughts one is resolved: the output names that one,
// and the sheet still lists the other.
func (s *ActivationTestSuite) TestOfTwoDraughtsOnlyTheResolvedOneIsNamedUsedUp() {
	data := s.holder(s.draught("draught-1"), s.draught("draught-2"))
	s.Require().Equal([]string{"draught-1", "draught-2"}, ownedIDs(data))

	out := s.resolveGrant(data, "draught-2", 1)

	s.Equal([]UsedUpItem{s.usedUpEntry("draught-2", "Healing draught")}, out.UsedUp)
	s.Equal([]string{"draught-1"}, ownedIDs(dirty(out, activationFighterID)))
}

// USED UP TEST 3. A thing with no slot whose pool refills, spent, stays on the
// sheet at zero and is not named. The same list is first shown to hold a draught
// the same character used on the turn before.
func (s *ActivationTestSuite) TestAThingWhoseChargeRefillsIsSpentButNotNamedUsedUp() {
	data := s.holder(s.draught("draught-1"),
		s.ownedThing("tonic-1", packDescription("tonic", "Tonic", 1, coreResources.ResetShortRest)))

	first := s.resolveGrant(data, "draught-1", 1)
	s.Require().Equal([]UsedUpItem{s.usedUpEntry("draught-1", "Healing draught")}, first.UsedUp,
		"the list holds the draught that never refills")

	second := s.resolveGrant(dirty(first, activationFighterID), "tonic-1", 2)

	sheet := dirty(second, activationFighterID)
	s.Require().NotNil(sheet)
	left, listed := chargesLeft(sheet, "tonic-1")
	s.True(listed, "the sheet still lists the tonic")
	s.Zero(left, "and its charge is spent")
	s.Empty(second.UsedUp, "the tonic is not named")
}

// USED UP TEST 4. A worn cloak with one charge, spent, stays on the sheet and is
// not named. The same list is first shown to hold a draught used the turn before.
func (s *ActivationTestSuite) TestAWornCloaksSpentChargeIsNotNamedUsedUp() {
	data := s.holderWearingTheCloak(s.draught("draught-1"), s.ownedThing("cloak-1", s.wornCloakDescription()))

	first := s.resolveGrant(data, "draught-1", 1)
	s.Require().Equal([]UsedUpItem{s.usedUpEntry("draught-1", "Healing draught")}, first.UsedUp,
		"the list holds the draught")

	second := s.resolveGrant(dirty(first, activationFighterID), "cloak-1", 2)

	sheet := dirty(second, activationFighterID)
	s.Require().NotNil(sheet)
	left, listed := chargesLeft(sheet, "cloak-1")
	s.True(listed, "the sheet still lists the cloak")
	s.Zero(left, "and its charge is spent")
	s.Empty(second.UsedUp, "the cloak is not named")
}

// USED UP TEST 5. An interaction that pays nothing from an item (the fighter's
// own second wind, from its own pool) names nothing. The list is first shown to
// hold the draught that the same helper resolved the turn before.
func (s *ActivationTestSuite) TestAnInteractionThatPaysNothingFromAnItemNamesNothing() {
	data := s.holder(s.draught("draught-1"))

	first := s.resolveGrant(data, "draught-1", 1)
	s.Require().Equal([]UsedUpItem{s.usedUpEntry("draught-1", "Healing draught")}, first.UsedUp,
		"the list holds the draught")
	// The fighter was hurt in the fixture, before any door was used; the draught
	// healed them to 11 of 12, and their own second wind heals the one point left.
	healed := dirty(first, activationFighterID)

	second := s.resolveDefinition(healed, s.secondWindDescription(healed), 2)

	s.Equal(EffectHealingApplied, heal(s, second).Kind, "the fighter's own second wind was resolved")
	s.Empty(second.UsedUp, "nothing was paid from an item")
}
