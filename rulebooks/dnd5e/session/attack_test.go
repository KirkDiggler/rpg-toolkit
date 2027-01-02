// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// AttackTestSuite covers the swing — the wave's last verb, and the first that
// drives a rules machine through the seam.
type AttackTestSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	record     *fakeRecord
}

func TestAttackSuite(t *testing.T) {
	suite.Run(t, new(AttackTestSuite))
}

// unarmedFighter is armedFighter's twin with nothing equipped: the fixture
// TestAnEmptyHandThrowsAnUnarmedStrike proves the unarmed catalog entry, not
// a compiler gap (rpg-toolkit#1168).
func unarmedFighter(id string) *character.Data {
	return &character.Data{
		ID:       id,
		PlayerID: "player-" + id,
		Name:     id,
		Level:    3,
		Levels:   syntheticLevels(classes.Fighter, 3),
		ClassID:  classes.Fighter,
		RaceID:   races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints:        24,
		MaxHitPoints:     28,
		ProficiencyBonus: 2,
	}
}

// armedFighter is a sheet that can actually swing: a longsword in the main
// hand and the proficiency to use it.
func armedFighter(id string) *character.Data {
	return &character.Data{
		ID:       id,
		PlayerID: "player-" + id,
		Name:     id,
		Level:    3,
		Levels:   syntheticLevels(classes.Fighter, 3),
		ClassID:  classes.Fighter,
		RaceID:   races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints:           24,
		MaxHitPoints:        28,
		ProficiencyBonus:    2,
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponMartial},
		Inventory: []character.InventoryItemData{
			{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Longsword), Quantity: 1},
		},
		EquipmentSlots: character.EquipmentSlots{
			character.SlotMainHand: string(weapons.Longsword),
		},
		Statuses: session.CreatedStatusesForTest(classes.Fighter, 3),
	}
}

// withShield straps a shield to the sheet's off hand, so its longsword is
// wielded one-handed: a d8, not the versatile d10 a free hand rolls. A
// fixture that only needs a known blow states its grip this way rather than
// carrying numbers for a free hand it never meant to have.
func withShield(sheet *character.Data) *character.Data {
	sheet.Inventory = append(sheet.Inventory, character.InventoryItemData{
		Type: shared.EquipmentTypeArmor, ID: string(armor.Shield), Quantity: 1,
	})
	sheet.EquipmentSlots[character.SlotOffHand] = string(armor.Shield)
	return sheet
}

// duelAC is what these fixtures actually defend with: 12.
//
// NOT the sheet's ArmorClass field, which is 16 and inert. The strike resolves
// against the EFFECTIVE armour class — folded on the interaction's own bus from
// armour worn and Dexterity — and an unarmoured fighter with DEX 14 is 10 + 2.
// Worth stating rather than discovering twice: a fixture that raises the stored
// field to make a swing miss changes nothing at all.
const duelAC = 12

// freeRoamDuelWorld is two armed characters standing next to each other, which
// is the smallest world where a swing means anything.
//
// Both sides are CHARACTERS on purpose: damage dirties the target's stored
// sheet, which is the case that earns Attack its row in the no-clobber pin.
//
// Shared with the event-kind pins (attackevents_test.go), which need the same
// duel delivered to a real stream rather than discarded. One world, so a
// fixture drift cannot make the two suites disagree about what was swung at.
func freeRoamDuelWorld() scene {
	return scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
	}
}

// duelClock is the authored turn clock the duel runs on: alice active, so
// Attack can execute only through the selector Afford authored.
var duelClock = []string{"alice", "bob"}

// launchDuel launches the adjacent-character scene on a turn clock with alice
// active.
func launchDuel(t *testing.T, m *session.Manager, stored *fakeEncounters) {
	t.Helper()
	launchOnClock(t, m, stored, freeRoamDuelWorld(), duelClock, 0)
}

// duel wires the duel world to a manager whose events go nowhere.
func (s *AttackTestSuite) duel(dice session.Roller) *session.Manager {
	mgr, _ := s.breakableDuel(dice)
	return mgr
}

// breakableDuel is the duel with its encounter store wrapped so a test can arm
// the world save to fail.
//
// Unarmed the wrapper delegates, so every duel goes through ONE wiring path
// rather than two that could drift. The failure is armed after the launch
// because the interesting moment is late: the swing has already made a damaged
// sheet durable, and only the world save is left to fail.
func (s *AttackTestSuite) breakableDuel(dice session.Roller) (*session.Manager, *failingEncounters) {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	// alice carries a shield: her longsword is the one-handed d8 the swings script.
	s.characters = newFakeCharacters(withShield(armedFighter("alice")), armedFighter("bob"))
	encounters := &failingEncounters{fakeEncounters: s.encounters}
	s.record = &fakeRecord{}

	mgr, err := newTestManager(&session.Config{Record: s.record, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: dice, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	launchDuel(s.T(), mgr, s.encounters)
	rewound(s.characters, withShield(armedFighter("alice")), armedFighter("bob"))
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")
	return mgr, encounters
}

// rewound writes the fixture sheets back over the rested ones a launch saved.
// Launch long-rests the party it seats; these suites assert the fixtures' own
// hit points (24 of 28), exactly as the sheets were stored before the run.
func rewound(characters *fakeCharacters, sheets ...*character.Data) {
	for _, sheet := range sheets {
		characters.byID[sheet.ID] = withFreeStatuses(sheet)
	}
}

// rewoundOnStatuses is rewound for a run already re-looked at on statuses:
// the fixture sheets go back holding the free reactions as statuses and no
// condition, so a write after the look keeps the sheets read from their
// statuses.
func rewoundOnStatuses(characters *fakeCharacters, sheets ...*character.Data) {
	for _, sheet := range sheets {
		characters.byID[sheet.ID] = withFreeStatuses(sheet)
	}
}

func (s *AttackTestSuite) swing(mgr *session.Manager) (*session.AttackOutput, error) {
	return mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
	})
}

// dueling is the Dueling fighting style status, so the fighter has
// actually chosen it rather than merely being eligible for it.
func dueling() status.Data { return status.Data{ID: "fighting_style_dueling"} }

// TestAnArmedDuelingFighterResolvesOnTheSessionStack pins rpg-toolkit#1178.
//
// Dueling's damage-chain fold used to decide eligibility by live-querying a
// gamectx.CharacterRegistry — a global lookup the OLD encounter module
// installed and the session stack never did. So a fighter who chose Dueling
// and swings a one-handed melee weapon with an empty or shielded off hand —
// precisely the sheet shape this test builds — crashed every armed swing with
// gamectx.ErrNoGameContext, while an unarmed swing by the same character
// resolved fine. This was the live blocker reported against rpg-api's session
// stack. Neither symbol exists any more (rpg-toolkit#1251).
//
// WHAT THIS PINS NOW IS THE OPPOSITE OF AN ABSENCE. This comment used to say
// resolution installs "exactly one gamectx registry (WithRoom, for prone's
// range predicate) and deliberately nothing else", and that no context is
// installed here at all. The first was never true — resolution.installTruth
// installs THREE: the room, the cast, and reaction readiness. The second is
// unfalsifiable now that the symbol it named is gone.
//
// The test still installs no tenant of its own. But the room and cast the
// rules read are the ones resolution installs on every path that folds
// anything, so this passing is positive evidence that the real installer ran
// — not, as the old wording had it, evidence that nothing was installed.
func (s *AttackTestSuite) TestAnArmedDuelingFighterResolvesOnTheSessionStack() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()

	alice := armedFighter("alice")
	alice.Inventory = append(alice.Inventory, character.InventoryItemData{
		Type: shared.EquipmentTypeArmor, ID: string(armor.Shield), Quantity: 1,
	})
	alice.EquipmentSlots[character.SlotOffHand] = string(armor.Shield)
	alice.Statuses = append(alice.Statuses, dueling())

	s.characters = newFakeCharacters(alice, armedFighter("bob"))

	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{15, 5}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)

	launchDuel(s.T(), mgr, s.encounters)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	_, err = mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
	})
	s.Require().NoError(err,
		"an armed Dueling-eligible fighter's swing must resolve on the context resolution installs for it")
}

// unarmoredBarbarian defends with nothing but a sheet.
//
// Same DEX 14 as every other fixture, so the baseline is duelAC's 12, and CON
// 14 so Unarmored Defense has two points to add. The sheet's flat ArmorClass
// is 16 and inert, exactly as armedFighter's is — if the seam ever reads the
// stored number instead of folding, these tests report 16 and say so.
func (s *AttackTestSuite) unarmoredBarbarian(id string) *character.Data {
	sheet := armedFighter(id)
	setClass(sheet, classes.Barbarian)
	sheet.Inventory = nil
	sheet.EquipmentSlots = character.EquipmentSlots{}

	// What creation gives a barbarian at her level: Unarmored Defense, the
	// barbarian's variant (Constitution added, kept with a shield), among it.
	sheet.Statuses = session.CreatedStatusesForTest(classes.Barbarian, sheet.Level)

	return sheet
}

// TestUnarmoredDefenseDefendsOnTheSessionStack is the number rpg-api receives.
//
// This is the last seam between the fix and the game. resolution proves the
// fold (effective_ac_test.go); this proves the fold survives the verb, because
// AttackOutput.Against is what crosses the wire and what a player watches on
// the dock.
//
// The rule was inert here for as long as it has existed. Unarmored Defense read
// gamectx.RequireCharacters, a registry with zero non-test install sites, and
// returned its error into the AC fold — which Character.EffectiveAC swallows,
// so the defender silently dropped to 10+DEX and every other AC contributor
// went with it. Kirk found it by playing the tomb: his barbarian fought at 11
// instead of 14 (rpg-api#842, rpg-toolkit#1251).
//
// Like Dueling and Protection above, this installs no gamectx tenant of its
// own and does not need to: the cast the AC fold reads is the one resolution
// installs on every path that folds anything. The test passing is evidence
// that installer ran, which is the reverse of what this comment claimed while
// gamectx.WithGameContext still existed to be absent.
func (s *AttackTestSuite) TestUnarmoredDefenseDefendsOnTheSessionStack() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"), s.unarmoredBarbarian("bob"))

	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{15, 5}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)

	launchDuel(s.T(), mgr, s.encounters)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	out, err := mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
	})
	s.Require().NoError(err)

	s.Equal(duelAC+2, out.Against,
		"Unarmored Defense adds CON(+2) to the 10+DEX every other fixture defends with: "+
			"14, not duelAC's 12 and not the sheet's inert 16")
}

// protection is the Protection fighting style status.
func protection() status.Data { return status.Data{ID: "fighting_style_protection"} }

// protectorFighter is armedFighter equipped with a shield in the off hand
// and the Protection fighting style chosen.
func (s *AttackTestSuite) protectorFighter(id string) *character.Data {
	sheet := armedFighter(id)
	sheet.Inventory = append(sheet.Inventory, character.InventoryItemData{
		Type: shared.EquipmentTypeArmor, ID: string(armor.Shield), Quantity: 1,
	})
	sheet.EquipmentSlots[character.SlotOffHand] = string(armor.Shield)
	sheet.Statuses = append(sheet.Statuses, protection())
	return sheet
}

// TestProtectionReactsToANearbyAllysAttackOnTheSessionStack pins
// rpg-toolkit#1178's second half, Copilot's finding on PR #1179: a
// two-member world never exercises Protection's shield/reaction branch at
// all (both of onAttackChain's exclusions — "not my own attack", "not an
// attack on me" — trivially pass or fail with only an attacker and a
// target), so the first fix's claim that "no caller exercises it" was
// false. A THIRD member changes that: carol attacks bob while alice (the
// protector, carrying a shield and the Protection style) stands adjacent
// to bob. alice is neither carol nor bob, so both exclusions clear and
// Protection's full eligibility path — shield equipped, reaction
// available, both read off alice's own live sheet — actually runs.
//
// THAT SHEET COMES OUT OF THE CAST as of rpg-project#319: alice looks
// herself up by her own ID and gets back the same read surface she would
// get for anybody else, in place of the owner handle a loader used to hand
// her at attach time. This test installs no gamectx tenant of its own, and
// that is still the point — the cast Protection reads is the one
// resolution installs on every path that folds anything, so this test
// passing is evidence that the real installer ran, not that a stand-in
// did. Before the fix this failed exactly like the two-member Dueling
// case; after it, the swing resolves AND Protection's disadvantage still
// applies — "behaves as before", the mechanic is not merely uncrashed but
// still working.
func (s *AttackTestSuite) TestProtectionReactsToANearbyAllysAttackOnTheSessionStack() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()

	alice := s.protectorFighter("alice") // the protector
	bob := armedFighter("bob")           // carol's target, standing beside alice
	carol := armedFighter("carol")       // the attacker — neither alice nor bob

	s.characters = newFakeCharacters(alice, bob, carol)

	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1), seatAt("carol", 3, 1)},
	}

	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{15, 5}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)

	launchOnClock(s.T(), mgr, s.encounters, sc, []string{"alice", "bob", "carol"}, 2)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	_, err = mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "carol", Target: "bob",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "carol"),
	})
	s.Require().NoError(err,
		"a third member's Protection condition must resolve on the context resolution installs for it")
}

// TestASwingLandsAndTheStoryRecordsIt is the headline: a rules machine runs
// through the seam, and what it produced reaches both the caller and the
// transcript.
//
// Exact arithmetic rather than "damage is positive". A d20 of 15 plus a
// proficient Strength longsword (+3 STR, +2 proficiency) totals 20 against
// AC 12 — a hit, and the damage die scripted to 5 with the +3 modifier deals
// 8. The same beat now preserves the ordered weapon and ability components
// resolution produced. A loose assertion here would pass on an implementation
// that dropped the modifier, halved the die, or resolved against the wrong
// sheet.
func (s *AttackTestSuite) TestASwingLandsAndTheStoryRecordsIt() {
	mgr := s.duel(&sequenceDice{rolls: []int{15, 5}})

	out, err := s.swing(mgr)
	s.Require().NoError(err)
	s.Equal(15, out.Roll)
	s.Equal(20, out.Total, "15 + 3 STR + 2 proficiency")
	s.Equal(duelAC, out.Against, "effective AC: unarmoured, DEX 14")
	s.True(out.Hit)
	s.False(out.Critical)
	s.Equal(8, out.Damage, "d8 scripted to 5, plus 3 STR")
	s.Require().NotNil(out.Calculation)
	s.Equal(out.Total, out.Calculation.Total)

	// THE D20 IS THE ATTACKER'S (rpg-project#462 R7). It used to be sourced to
	// the weapon definition and nothing else, so a client wanting to draw the
	// roller's die in the roller's own style had to guess it from the beat's
	// actor — which is the client calculating.
	s.Require().NotEmpty(out.Calculation.Components)
	d20 := out.Calculation.Components[0]
	s.Require().NotNil(d20.Dice)
	s.Equal(20, d20.Dice.DieSize)
	s.Equal("alice", d20.Source.SourceID)
	s.Nil(d20.Dice.Keep, "nothing granted or imposed, so nothing is recorded over it")

	// The beat is read back from alice's own story: her one struck beat.
	struck := beatsNamed(storyBeats(s.T(), mgr, "sess", "alice"), string(encounter.OutcomeStruck))
	s.Require().Len(struck, 1, "the swing recorded one struck beat")
	last := struck[0]
	s.True(strings.HasPrefix(last.Correlation, "attack:"), "the swing is the attack verb's act, got %q", last.Correlation)
	s.JSONEq(
		`{"beat":"struck","actor":"alice","targets":["bob"],"roll":15,"total":20,"against":12,"amount":8,`+
			`"critical":false,"attack":{"ref":"dnd5e:weapons:longsword","name":"Longsword","damage_type":"slashing"},`+
			`"calculation":{"components":[`+
			`{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword","source_id":"alice"},"dice":{"notation":"1d20","die_size":20,"original_rolls":[15],"final_rolls":[15],"subtotal":15}},`+
			`{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword"},"modifier":5}],"total":20},`+
			`"damage_components":[`+
			`{"source":"weapon","roll":{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword","source_id":"alice"},`+
			`"dice":{"notation":"d8","die_size":8,"original_rolls":[5],"final_rolls":[5],"subtotal":5}},"damage_type":"slashing"},`+
			`{"source":"ability","roll":{"source":{"ref":"dnd5e:abilities:str","name":"Strength"},"modifier":3},"damage_type":"slashing"}],`+
			`"presentation_id":"presentation-test-id"}`,
		string(last.Payload))
	// The parallel source lists are gone from the body and from what this
	// seam writes: the keep record on the d20 is the fold's attribution now,
	// and two spellings of one fact could disagree (R1).
	s.NotContains(string(last.Payload), "advantage_sources")
	s.NotContains(string(last.Payload), "disadvantage_sources")
	s.Equal(session.AttackRef{Ref: "dnd5e:weapons:longsword", Name: "Longsword", DamageType: session.DamageSlashing}, out.Attack)
}

// TestAMissIsRecordedToo pins the other arm, including that a miss carries no
// amount — a beat saying "missed for 0" would read as a hit that did nothing.
func (s *AttackTestSuite) TestAMissIsRecordedToo() {
	mgr := s.duel(&sequenceDice{rolls: []int{2, 5}})

	out, err := s.swing(mgr)
	s.Require().NoError(err)
	s.False(out.Hit, "2 + 5 is under 12")
	s.Zero(out.Damage)

	missed := beatsNamed(storyBeats(s.T(), mgr, "sess", "alice"), string(encounter.OutcomeMissed))
	s.Require().Len(missed, 1, "the swing recorded one missed beat")
	s.JSONEq(
		`{"beat":"missed","actor":"alice","targets":["bob"],"roll":2,"total":7,"against":12,`+
			`"attack":{"ref":"dnd5e:weapons:longsword","name":"Longsword","damage_type":"slashing"},`+
			`"calculation":{"components":[`+
			`{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword","source_id":"alice"},"dice":{"notation":"1d20","die_size":20,"original_rolls":[2],"final_rolls":[2],"subtotal":2}},`+
			`{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword"},"modifier":5}],"total":7},`+
			`"presentation_id":"presentation-test-id"}`,
		string(missed[0].Payload))
}

// TestDamagePersists is the row Attack earns in the no-clobber pin.
//
// Every other verb leaves the character store untouched and TestAVerbLeaves-
// TheCharacterStoreUntouched guards that. This is the one that must write:
// damage that did not persist is damage that did not happen. The target is a
// CHARACTER precisely so the write lands in the host's repository rather than
// in the session's own NPC list.
func (s *AttackTestSuite) TestDamagePersists() {
	mgr := s.duel(&sequenceDice{rolls: []int{15, 5}})
	before := s.characters.byID["bob"].HitPoints

	out, err := s.swing(mgr)
	s.Require().NoError(err)
	s.Require().True(out.Hit)

	s.Equal(before-out.Damage, s.characters.byID["bob"].HitPoints,
		"the blow reached the stored sheet")
	s.Equal(24, s.characters.byID["alice"].HitPoints, "and the swinger is untouched")
}

// TestASwingNamesTheSheetItWrote is the success half of S6 for the one verb
// that writes a character.
//
// The report is the caller's only account of what this call made durable, and
// a swing makes TWO things durable — the damaged sheet and the world that
// records the blow. A report naming only the world describes a call that half
// happened.
//
// The order is the order the writes really went in: sheets first, then the
// world. Reading the report top to bottom retells the save.
func (s *AttackTestSuite) TestASwingNamesTheSheetItWrote() {
	mgr := s.duel(&sequenceDice{rolls: []int{15, 5}})

	out, err := s.swing(mgr)
	s.Require().NoError(err)
	s.Require().True(out.Hit)

	s.Equal([]string{"character:alice", "character:bob", "encounter:sess"}, out.Saved.Written,
		"the paid attacker and damaged target are durable and the report says so")
	s.Empty(out.Saved.Failed)
	s.False(out.Saved.Partial(), "a whole save is not a partial one")
}

// TestAMissNamesNoCharacterWrite is the negative control that gives the test
// above its meaning.
//
// Nothing is dirtied by a miss, so nothing is written, and the report must be
// derived from the writes that actually happened rather than from the fact
// that a swing occurred. An implementation that named the target
// unconditionally would satisfy the success pin and lie here.
func (s *AttackTestSuite) TestAMissNamesNoCharacterWrite() {
	mgr := s.duel(&sequenceDice{rolls: []int{2, 5}})

	out, err := s.swing(mgr)
	s.Require().NoError(err)
	s.Require().False(out.Hit)

	s.Equal([]string{"character:alice", "encounter:sess"}, out.Saved.Written,
		"a miss changes no target sheet, but the attacker's paid economy is durable")
}

// TestAFailedWorldSaveStillNamesTheSheetThatLanded is the reason this report
// exists at all, and the bug it was written for (rpg-toolkit#1056).
//
// The sheet is written BEFORE the world, so a world save that fails leaves the
// damage durable and the blow unrecorded. The report's own documented rule —
// "nothing was written" is safe to retry — then decides what the host does
// next, and it decides it from Written. An empty Written makes Partial() read
// false, the host retries, the retry loads the already-damaged sheet and
// applies the damage again: DOUBLE DAMAGE for one recorded swing, with nothing
// in the stored world to betray it, because the beat lived only on the
// encounter whose save failed.
//
// So the assertion is not cosmetic. Written naming the sheet is what turns this
// into a repair.
func (s *AttackTestSuite) TestAFailedWorldSaveStillNamesTheSheetThatLanded() {
	mgr, encounters := s.breakableDuel(&sequenceDice{rolls: []int{15, 5}})
	before := s.characters.byID["bob"].HitPoints

	// Armed only now, so the session could be started.
	encounters.saveErr = errBroken

	out, err := s.swing(mgr)
	s.Require().Error(err)
	s.Nil(out)
	s.Require().ErrorIs(err, session.ErrSaveFailed)
	s.ErrorIs(err, errBroken, "the store's own failure survives")

	var saved *session.SaveError
	s.Require().ErrorAs(err, &saved, "the report must survive the error")
	s.Equal([]string{"character:alice", "character:bob"}, saved.Report.Written,
		"the paid attacker and damaged target are already durable — retrying would spend and damage twice")
	s.Equal([]string{"encounter:sess"}, saved.Report.Failed,
		"and the world that would have recorded the blow is what needs repair")
	s.True(saved.Report.Partial(), "half a save is a repair, not a retry")

	s.Equal(before-8, s.characters.byID["bob"].HitPoints,
		"the write the report names really did land")
}

// TestFreeRoamAttackHasNoDeclaration pins that a free-roam swing still needs
// its selector: Afford offers one on the world clock (rpg-project#785), and a
// swing that omits it is invalid input and rolls or writes nothing.
func (s *AttackTestSuite) TestFreeRoamAttackHasNoDeclaration() {
	roller := &sequenceDice{rolls: []int{15, 5}}
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: roller, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)
	launchScene(s.T(), mgr, freeRoamDuelWorld())
	rewound(s.characters, armedFighter("alice"), armedFighter("bob"))
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	out, err := mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob",
	})
	s.ErrorIs(err, session.ErrNoDeclarationID)
	s.Nil(out)
	s.Zero(roller.next, "the selector gate precedes every attack roll")
	s.Equal(24, s.characters.byID["bob"].HitPoints)
}

// TestAMonsterAttackerIsRefused pins v1's scope as a decision with a successor.
//
// A monster's action can declare a save gate, which makes a strike's rider —
// a second interaction with its own DC and imposed effects — reachable, and
// this seam has no vocabulary for recording one. So the case is refused by
// name until the behavior work that calls for it arrives, exactly as defeat
// waits for the composition to be able to see it.
func (s *AttackTestSuite) TestAMonsterAttackerIsRefused() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	sc := scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party:    []sceneSeat{seatAt("alice", 1, 1)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 2, 1)},
	}
	launchScene(s.T(), mgr, sc)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	_, err = mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "ogre", Target: "alice",
	})
	s.ErrorIs(err, session.ErrNotACharacter)
}

// TestTheInputIsMemberNeutral pins the shape rather than the scope.
//
// v1 compiles character attackers only, but nothing in the INPUT says so —
// both sides are plain IDs. The day a monster attacker compiles, this input
// does not change and no host that wrote against it has to. Scope by the case,
// shape for the future.
func (s *AttackTestSuite) TestTheInputIsMemberNeutral() {
	s.Equal([]string{"Session", "Attacker", "Target", "DeclarationID"}, structFields(session.AttackInput{}),
		"a character-shaped field here would make the v1 scope permanent")
}

// TestRefusals covers the ways a caller can get it wrong.
func (s *AttackTestSuite) TestRefusals() {
	mgr := s.duel(testDice{})
	ctx := context.Background()

	_, err := mgr.Attack(ctx, nil)
	s.ErrorIs(err, session.ErrNilInput)

	_, err = mgr.Attack(ctx, &session.AttackInput{Session: "sess", Target: "bob"})
	s.ErrorIs(err, session.ErrNoMemberID)

	_, err = mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "alice"})
	s.ErrorIs(err, session.ErrNoMemberID)

	_, err = mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "nobody", Target: "bob"})
	s.ErrorIs(err, session.ErrNoMember)

	_, err = mgr.Attack(ctx, &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "nobody",
		DeclarationID: currentAttackID(s.T(), mgr, "sess", "alice"),
	})
	s.ErrorIs(err, session.ErrStaleDeclaration)
}

// TestAnEmptyHandThrowsAnUnarmedStrike pins rpg-toolkit#1168 at the seam: an
// empty main hand swings and lands with the unarmed strike's own numbers
// rather than being refused. Exact arithmetic, the same discipline
// TestASwingLandsAndTheStoryRecordsIt holds attack.go to: a d20 of 15 plus a
// proficient STR 16 (+3) plus the proficiency bonus every 5e character has
// for an unarmed strike regardless of weapon training (+2) totals 20 against
// bob's effective AC 12 — a hit — and the damage die is 1d1, so the roll
// script's damage entry (any value) resolves to 1 plus the +3 modifier: 4
// bludgeoning.
func (s *AttackTestSuite) TestAnEmptyHandThrowsAnUnarmedStrike() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(unarmedFighter("alice"), armedFighter("bob"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{15, 1}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
	}
	launchOnClock(s.T(), mgr, s.encounters, sc, []string{"alice", "bob"}, 0)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	out, err := s.swing(mgr)
	s.Require().NoError(err)
	s.Equal(15, out.Roll)
	s.Equal(20, out.Total, "15 + 3 STR + 2 proficiency (unarmed is always proficient)")
	s.Equal(12, out.Against)
	s.True(out.Hit)
	s.Equal(4, out.Damage, "1d1 + 3 STR")
}

// reachWorld is duelWorld's shape with the distance between alice and bob
// under the caller's control, so a test can put the target just inside or
// just outside a weapon's reach without touching sight range at all —
// encEveryoneSees keeps the two in contact (and so in one fight) regardless
// of how far apart they stand, which is what lets this fixture isolate
// reach from perception.
func reachWorld(bobAt spatial.Position) scene {
	return scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 20, 20)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), {ID: "bob", At: bobAt}},
	}
}

// TestOutOfReachIsRefused pins rpg-toolkit#1010 at the seam: a target beyond
// the weapon's reach is refused before anything is priced or resolved, even
// though the two are in the same fight (encEveryoneSees keeps them in
// contact regardless of distance — reach is a different question from
// sight).
func (s *AttackTestSuite) TestOutOfReachIsRefused() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	// A longsword reaches 1 cell; bob stands 4 away.
	launchOnClock(s.T(), mgr, s.encounters, reachWorld(spatial.Position{X: 5, Y: 1}), duelClock, 0)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	_, err = s.swing(mgr)
	s.ErrorIs(err, session.ErrStaleDeclaration,
		"a current offer with no available target is unavailable at selection")
}

// TestReachPropertyExtendsToTwoCells pins the other half: a weapon carrying
// the Reach property swings at 2 cells, where a plain longsword could not.
func (s *AttackTestSuite) TestReachPropertyExtendsToTwoCells() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	glaiveAlice := armedFighter("alice")
	glaiveAlice.Inventory = []character.InventoryItemData{
		{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Glaive), Quantity: 1},
	}
	glaiveAlice.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: string(weapons.Glaive)}
	s.characters = newFakeCharacters(glaiveAlice, armedFighter("bob"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{2, 1}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	launchOnClock(s.T(), mgr, s.encounters, reachWorld(spatial.Position{X: 3, Y: 1}), duelClock, 0)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	_, err = s.swing(mgr)
	s.Require().NoError(err, "a glaive reaches 2 cells; bob stands 2 away")
}

// TestNotYourTurnIsRefused pins the third refusal Afford is supposed to
// announce ahead of time: only the fight's active member swings.
//
// TWO REAL PLAYERS is what makes "not alice's turn" observable at all — two
// players standing near each other never form a fight on their own (contact
// is a hostile-sides question), so this borrows move_turnclock_test.go's own
// fixture shape: alice and bob start in the hall, a skeleton spawns adjacent
// and pulls all three into one bubble, initiative order [alice, bob,
// skel-1]. Bob — seated but not active — is refused for trying to act out of
// turn, distinctly from being out of reach or unable to pay.
func (s *AttackTestSuite) TestNotYourTurnIsRefused() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party:    []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 5, 5)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("skel-1", refs.Monsters.Skeleton().String(), 2, 1)},
	}

	ctx := context.Background()
	launched := launchScene(s.T(), mgr, sc)
	s.Require().NotEmpty(launched.Formed, "standing in plain sight must start a fight")
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	turn, err := mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	s.Require().Equal("alice", turn.Active, "alice is first registered — first in initiative")

	// bob swinging at the skeleton while it is alice's turn, not his.
	before := s.characters.asked["bob"]
	_, err = mgr.Attack(ctx, &session.AttackInput{
		Session: "sess", Attacker: "bob", Target: "skel-1",
	})
	s.ErrorIs(err, session.ErrNotYourTurn)
	s.Contains(err.Error(), "bob")

	// Copilot's finding on PR #1174: the turn gate must be asked before
	// compileAttack ever loads bob's sheet — the same precedence Move's own
	// gate keeps (Copilot on #1171) and Afford's DOWNED-vs-NOT_YOUR_TURN
	// ordering keeps (TestNotActiveWinsOverAffordability's own claim,
	// asked here of Attack instead of Move).
	s.Equal(before+1, s.characters.asked["bob"],
		"the clock is asked before the sheet is — a refusal this early loads nothing but the "+
			"one record opening the verb stages for discovery, never the compile's")
}

// TestAffordThenAttackRefusesASheetlessTargetBeforeExecution covers a monster
// whose stat block the session stops holding. Afford and Attack must agree,
// and both refuse by name: the world asks every member's sheet how far it
// sees before it can say who witnesses a swing (rpg-project#538), and a
// monster the session holds no stat block for is refused there (ErrNoSheet)
// rather than answered with a range nobody stated. The swing carries a
// selector minted while the sheet was held, so it is the sheet, not a stale
// declaration, that refuses it. Nothing is written.
func (s *AttackTestSuite) TestAffordThenAttackRefusesASheetlessTargetBeforeExecution() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	sc := scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party:    []sceneSeat{seatAt("alice", 1, 1)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 2, 1)},
	}
	launchOnClock(s.T(), mgr, s.encounters, sc, []string{"alice", "ogre"}, 0)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")
	declaration := currentAttackID(s.T(), mgr, "sess", "alice")

	// The stat block goes; the roster row stays.
	s.sessions.byID["sess"].NPCs = nil

	_, err = mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	s.Require().ErrorIs(err, session.ErrNoSheet)

	beforeSessionSaves, beforeEncounterSaves, beforeCharacterSaves :=
		s.sessions.saves, s.encounters.saves, s.characters.saves
	_, err = mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "ogre", DeclarationID: declaration,
	})
	s.Require().ErrorIs(err, session.ErrNoSheet, "the sheet refuses the swing, not the selector")
	s.NotErrorIs(err, session.ErrStaleDeclaration)
	s.Equal(beforeSessionSaves, s.sessions.saves)
	s.Equal(beforeEncounterSaves, s.encounters.saves)
	s.Equal(beforeCharacterSaves, s.characters.saves)
}

// duelAmong wires a manager whose world holds the named players and whose
// character repository holds exactly the sheets given.
//
// The two lists are independent on purpose. Every test below turns on a member
// the roster HAS and the repository does NOT — a state only a host can produce,
// and the one the character sentinels exist to describe.
func (s *AttackTestSuite) duelAmong(members []string, sheets ...*character.Data) *session.Manager {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(sheets...)

	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)

	// Launch refuses a party member the repository does not hold, and rests
	// (so loads) every one it seats: the run is launched with a readable sheet
	// for each member, and the repository is then left holding exactly the
	// sheets given — the absent or corrupt state the host produces later.
	seats := make([]sceneSeat, 0, len(members))
	for i, id := range members {
		seats = append(seats, seatAt(id, i+1, 1))
		s.characters.byID[id] = withFreeStatuses(armedFighter(id))
	}
	launchOnClock(s.T(), mgr, s.encounters, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: seats,
	}, members, 0)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	s.characters.byID = map[string]*character.Data{}
	for _, sheet := range sheets {
		s.characters.byID[sheet.ID] = withFreeStatuses(sheet)
	}
	return mgr
}

// unreadableFighter is a stored sheet that EXISTS and cannot be reconstituted.
//
// A status the game knows but cannot load is what makes it unreadable
// ([unloadableRage]: raging given without the damage bonus its effect
// reads): every load over the game refuses it, compileAttack's and the
// projection's alike (TestAJoinPastAnUnloadableStatusRefusesAndWritesNothing).
// So this fixture is corrupt exactly where the sentinel under test is chosen.
func unreadableFighter(id string) *character.Data {
	sheet := withFreeStatuses(armedFighter(id))
	sheet.Statuses = append(sheet.Statuses, unloadableRage(id))
	return sheet
}

// competingOffersMonk is a monk holding a Shillelagh club: Martial Arts (the
// club is a monk weapon) and Shillelagh each offer a replacement for the one
// main-hand swing, and neither is the player's pick yet.
func competingOffersMonk(s *AttackTestSuite, id string) *character.Data {
	sheet := armedFighter(id)
	sheet.ClassID = classes.Monk
	sheet.Levels = syntheticLevels(classes.Monk, 3)
	sheet.WeaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponSimple}
	sheet.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Club), Quantity: 1}}
	sheet.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: string(weapons.Club)}
	// What creation gives a monk at 3 (Martial Arts among it), and the
	// Shillelagh a cast gave her club.
	sheet.Statuses = append(session.CreatedStatusesForTest(classes.Monk, 3),
		status.Data{ID: "shillelagh", With: map[string]any{
			"slot": string(character.SlotMainHand), "item": string(weapons.Club), "ability": "wis",
			status.GiverHole: id,
		}})
	return withFreeStatuses(sheet)
}

// TestCompetingAttackOffersBlockAttackAsUnavailable: two statuses each offer
// a replacement for one swing and the pick is the player's. That is a state to
// resolve, not a sheet that cannot be read, so Afford blocks Attack as
// UNAVAILABLE with text naming the competing offers, and the verb refuses with
// ErrConflictingOffers instead of ErrBadAttack.
func (s *AttackTestSuite) TestCompetingAttackOffersBlockAttackAsUnavailable() {
	mgr := s.duelAmong([]string{"alice", "bob"}, competingOffersMonk(s, "alice"), armedFighter("bob"))

	attack := currentDeclaration(s.T(), mgr, "sess", "alice", session.VerbAttack)
	s.False(attack.Available)
	s.Require().NotNil(attack.Why)
	s.Equal(session.ShortfallUnavailable, attack.Why.Reason, "a choice to make, not a sheet that will not load")
	s.Contains(attack.Why.Text, session.ErrConflictingOffers.Error(), "the text names the competing offers")

	_, err := mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob", DeclarationID: "any-selector",
	})
	s.Require().ErrorIs(err, session.ErrConflictingOffers)
	var refused *session.SwingRefusedError
	s.Require().ErrorAs(err, &refused, "the rules' own refusal is carried beside the seam's word")
	s.Equal(session.SwingRefusedConflict, refused.Kind, "a conflict, by kind, never by words")
	s.Contains(refused.Error(), "both change how this weapon attacks", "in the rulebook's words")
	s.NotErrorIs(err, session.ErrBadAttack, "it is not an unreadable sheet")
}

// clubFighterWithMartialArts is a fighter holding a club who holds
// martial_arts, a status that reads a monk's numbers she does not have:
// the review's probe for a refusal that is not a conflict.
func clubFighterWithMartialArts(id string) *character.Data {
	sheet := armedFighter(id)
	sheet.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Club), Quantity: 1}}
	sheet.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: string(weapons.Club)}
	sheet.Statuses = append(sheet.Statuses, status.Data{ID: "martial_arts"})
	return withFreeStatuses(sheet)
}

// TestARefusedSwingIsNeverStale: a swing the statuses refuse for a reason
// other than a conflict (martial_arts on a fighter, a number she lacks) is
// blocked as unavailable in the rulebook's words, and the Attack verb
// answers with that refusal, of its own kind, never "declaration is stale"
// (rpg-api reads stale as re-read and retry: a retry loop on a refusal).
// It is no conflict, so it is not ErrConflictingOffers.
func (s *AttackTestSuite) TestARefusedSwingIsNeverStale() {
	mgr := s.duelAmong([]string{"alice", "bob"}, clubFighterWithMartialArts("alice"), armedFighter("bob"))

	attack := currentDeclaration(s.T(), mgr, "sess", "alice", session.VerbAttack)
	s.False(attack.Available)
	s.Require().NotNil(attack.Why)

	_, err := mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob", DeclarationID: "any-selector",
	})
	s.Require().Error(err)
	s.NotErrorIs(err, session.ErrStaleDeclaration, "a refusal is never stale")
	s.NotErrorIs(err, session.ErrConflictingOffers, "not a conflict")
	var refused *session.SwingRefusedError
	s.Require().ErrorAs(err, &refused)
	s.Equal(session.SwingRefusedNoNumber, refused.Kind, "a number she does not have: %s", refused.Words)
	s.Contains(attack.Why.Text, refused.Words, "the verb answers in the row's own words")
}

// TestAnotherMembersReadChoosesNothingForTheMemberWithCompetingOffers: the
// world asks every seated sheet how it moves, so one member's unpicked
// offers reach other players' verbs. Design ruling R22 fails the ATTACK
// closed without a pick, not the whole sheet (the lead's re-pin): the root
// projects alice's sheet with that hand unavailable, so bob's walk goes on.
// What stays true is that nothing of alice's is chosen for her: her attack
// stays unavailable with both statuses named, her stored sheet takes no
// pick, and neither offer's ability or die appears in anything bob's walk
// told.
func (s *AttackTestSuite) TestAnotherMembersReadChoosesNothingForTheMemberWithCompetingOffers() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	launchScene(s.T(), mgr, freeRoamDuelWorld())
	rewound(s.characters, competingOffersMonk(s, "alice"), armedFighter("bob"))
	withs := func() map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, d := range s.characters.byID["alice"].Statuses {
			out[d.ID] = d.With
		}
		return out
	}
	before := withs()
	mark := lastSeq(storyBeats(s.T(), mgr, "sess", "bob"))

	_, err = mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "bob", Path: []spatial.Position{{X: 2, Y: 2}},
	})
	s.Require().NoError(err, "alice's unpicked offers refuse her attack, not bob's walk")

	for _, beat := range storyBeatsAfter(s.T(), mgr, "sess", "bob", mark) {
		payload := string(beat.Payload)
		s.NotContains(payload, "shillelagh", "bob's walk told nothing of Shillelagh: %s", payload)
		s.NotContains(payload, "martial_arts", "nor of Martial Arts: %s", payload)
	}
	// A status's own counters may tick with the world (Shillelagh's turns);
	// what each was given with, its ability and its weapon, is untouched,
	// and both still stand: no pick is written onto alice's sheet.
	s.Equal(before, withs(), "no pick is written onto alice's sheet")
	s.Contains(before, "martial_arts")
	s.Contains(before, "shillelagh")

	attack := currentDeclaration(s.T(), mgr, "sess", "alice", session.VerbAttack)
	s.False(attack.Available, "her attack is still unavailable")
	s.Require().NotNil(attack.Why)
	s.Equal(session.ShortfallUnavailable, attack.Why.Reason)
	s.Contains(attack.Why.Text, session.ErrConflictingOffers.Error())
	s.Contains(attack.Why.Text, "Martial Arts", "both competing statuses are named")
	s.Contains(attack.Why.Text, "Shillelagh")
}

// The three tests below pin one contract: ABSENT and CORRUPT are different
// answers, and Attack must give the same ones every other verb gives.
//
// errors.go defines ErrNoCharacter as "the repository does not hold it" and
// ErrBadCharacter as "stored data exists but cannot be reconstituted", and
// loadCharacter has always honoured that. Attack did not: it carried its own
// copies of the fetch, and they mapped the pair backwards (rpg-toolkit#1057).
// A host branching on these does opposite repairs — re-check the ID versus go
// inspect storage — so the two must never be swapped. Each test asserts the
// sentinel it wants AND denies the other, because an implementation returning
// both would satisfy a one-sided assertion while telling the host nothing.

func (s *AttackTestSuite) TestAnAbsentAttackerSheetIsAbsentRatherThanCorrupt() {
	mgr := s.duelAmong([]string{"alice", "bob"}, armedFighter("bob"))

	_, err := s.swing(mgr)
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrNoCharacter,
		"an absent attacker is the store's one answer, before any selector is read (rpg-project#542)")
	s.NotErrorIs(err, session.ErrBadCharacter)
}

// TestAnUnreadableAttackerSheetIsCorruptRatherThanAbsent: an attacker whose
// stored sheet exists and will not load is refused by name as corrupt, before
// any selector is read — not as a stale offer, which re-reading Afford would
// answer the same way forever.
func (s *AttackTestSuite) TestAnUnreadableAttackerSheetIsCorruptRatherThanAbsent() {
	mgr := s.duelAmong([]string{"alice", "bob"}, unreadableFighter("alice"), armedFighter("bob"))

	_, err := s.swing(mgr)
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrBadCharacter,
		"stored data that cannot be reconstituted is corrupt, and opening the verb says so")
	s.NotErrorIs(err, session.ErrNoCharacter, "corrupt is not absent")
}

// TestUnreadableTargetAndParticipantBlockAffordBeforeUnchangedAttack: a
// member whose stored sheet exists and cannot be reconstituted — the target
// or a bystander — refuses Afford by name (ErrBadCharacter) rather than
// leaving a blocker row: the world asks that sheet how far it sees before it
// can say who witnesses a swing (rpg-project#538), and a sheet that cannot be
// read cannot answer. The sheet is corrupted after a real selector was
// minted, so Attack is refused by the sheet the same way, and writes nothing.
func (s *AttackTestSuite) TestUnreadableTargetAndParticipantBlockAffordBeforeUnchangedAttack() {
	tests := []struct {
		name       string
		members    []string
		unreadable string
	}{
		{name: "unreadable target", members: []string{"alice", "bob"}, unreadable: "bob"},
		{name: "unreadable non-target participant", members: []string{"alice", "bob", "carol"}, unreadable: "carol"},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			sheets := make([]*character.Data, 0, len(tc.members))
			for _, id := range tc.members {
				sheets = append(sheets, armedFighter(id))
			}
			mgr := s.duelAmong(tc.members, sheets...)
			declaration := currentAttackID(s.T(), mgr, "sess", "alice")
			s.characters.byID[tc.unreadable] = unreadableFighter(tc.unreadable)

			_, err := mgr.Afford(context.Background(), &session.AffordInput{
				Session: "sess", Member: "alice",
			})
			s.Require().ErrorIs(err, session.ErrBadCharacter)
			s.NotErrorIs(err, session.ErrNoCharacter, "corrupt is not absent")

			beforeSessionSaves, beforeEncounterSaves, beforeCharacterSaves :=
				s.sessions.saves, s.encounters.saves, s.characters.saves
			out, err := mgr.Attack(context.Background(), &session.AttackInput{
				Session: "sess", Attacker: "alice", Target: "bob", DeclarationID: declaration,
			})
			s.Require().ErrorIs(err, session.ErrBadCharacter, "the sheet refuses the swing, not the selector")
			s.NotErrorIs(err, session.ErrStaleDeclaration)
			s.Nil(out)
			s.Equal(beforeSessionSaves, s.sessions.saves)
			s.Equal(beforeEncounterSaves, s.encounters.saves)
			s.Equal(beforeCharacterSaves, s.characters.saves)
		})
	}
}

func rangedDuelWorld(targetX float64) scene {
	return scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("range", 0, 0, 140, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), {ID: "bob", At: spatial.Position{X: targetX, Y: 1}}},
	}
}

// rangedDuel puts bob targetX-1 cells down the range from alice, who holds
// weapon in her main hand.
//
// EVERY DISTANCE HERE IS INSIDE WHAT A CHARACTER SEES. Sight is asked of each
// member's sheet (rpg-project#538, R12), and a character's sheet answers the
// stated 120 feet — 24 cells — so a target farther off is not one she can
// declare at all. The range bands are therefore exercised with weapons whose
// bands fall inside that sight: a shortbow's long range starts at 80 feet and
// a dart's ends at 60.
func (s *AttackTestSuite) rangedDuel(targetX float64, weapon weapons.WeaponID, roller *sequenceDice) *session.Manager {
	alice, bob := armedFighter("alice"), armedFighter("bob")
	alice.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: string(weapon), Quantity: 1}}
	alice.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: string(weapon)}
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(alice, bob)
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: roller, TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters})
	s.Require().NoError(err)
	launchOnClock(s.T(), mgr, s.encounters, rangedDuelWorld(targetX), duelClock, 0)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")
	return mgr
}

func (s *AttackTestSuite) TestCharacterLongbowAttacksInsideNormalRange() {
	roller := &sequenceDice{rolls: []int{4, 17}}
	out, err := s.swing(s.rangedDuel(17, weapons.Longbow, roller)) // 16 cells = 80 feet
	s.Require().NoError(err)
	s.Equal(4, out.Roll, "normal range rolls one die")
	s.Equal(1, roller.next)
}

func (s *AttackTestSuite) TestCharacterShortbowAttacksAtLongRangeWithDisadvantage() {
	roller := &sequenceDice{rolls: []int{17, 4}}
	out, err := s.swing(s.rangedDuel(21, weapons.Shortbow, roller)) // 20 cells = 100 feet, past 80
	s.Require().NoError(err)
	s.Equal(4, out.Roll)
	s.Equal(2, roller.next)
}

func (s *AttackTestSuite) TestOutOfRangeAttackRollsNothing() {
	roller := &sequenceDice{rolls: []int{17, 4}}
	_, err := s.swing(s.rangedDuel(15, weapons.Dart, roller)) // 14 cells = 70 feet, past a dart's 60
	s.Require().ErrorIs(err, session.ErrStaleDeclaration)
	s.Zero(roller.next)
}
