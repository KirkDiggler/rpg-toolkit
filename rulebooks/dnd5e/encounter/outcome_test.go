// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"math"
	"sort"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// OutcomeTestSuite covers Record: the one way a rule resolved somewhere else
// reaches this encounter's story.
type OutcomeTestSuite struct {
	suite.Suite
}

func TestOutcomeSuite(t *testing.T) {
	suite.Run(t, new(OutcomeTestSuite))
}

const outcomeRoom = "yard"

// scene opens a room with alice and a goblin standing apart, out of each
// other's sight, so nothing forms a fight before a test asks for one.
func (s *OutcomeTestSuite) scene() *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()}, Regions: []encounter.RegionInput{rectRegion(outcomeRoom, 0, 0, 12, 12)}, Props: wallRow(6, 4, 8)},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 10}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// TestARuleResolvedElsewhereReachesTheStory is why Record exists.
//
// A strike resolves in another module entirely: it returns a value and writes
// no beat, and this package's appendBeat is unexported. Before Record there
// was no way for that to become something a player could read — the SDK builds
// every client event by reading each member's story, so an attack was
// invisible in both places at once (rpg-toolkit#966).
func (s *OutcomeTestSuite) TestARuleResolvedElsewhereReachesTheStory() {
	enc := s.scene()

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind:    encounter.OutcomeStruck,
		Actor:   alice,
		Targets: []encounter.MemberID{goblin},
		Values: map[encounter.OutcomeValue]int{
			encounter.ValueRoll:    17,
			encounter.ValueTotal:   22,
			encounter.ValueAgainst: 15,
			encounter.ValueAmount:  9,
		},
		Calculation: attackCalculation(17, 5, 0),
	})
	s.Require().NoError(err)
	s.NotZero(out.Seq)

	story, err := enc.Story(&encounter.StoryInput{Audience: goblin})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	last := lastTold(story)
	s.Equal(out.Seq, last.Seq, "TrainLanded.Seq references the beat it wrote")
	s.Equal("outcome", last.Tags["tag"])

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(last.Payload, &beat))
	s.Equal("struck", beat["beat"])
	s.Equal("alice", beat["actor"])
	s.Equal([]any{"goblin"}, beat["targets"])
	s.Equal(float64(17), beat["roll"])
	s.Equal(float64(22), beat["total"])
	s.Equal(float64(15), beat["against"])
	s.Equal(float64(9), beat["amount"])
}

// wardScene is [OutcomeTestSuite.scene] with a third member: a Sanctuary
// ward needs three distinct parties (the attacker who saves, the target it
// protects, and the caster who cast it), and scene's alice/goblin pair only
// has two.
func (s *OutcomeTestSuite) wardScene() *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()}, Regions: []encounter.RegionInput{rectRegion(outcomeRoom, 0, 0, 12, 12)}, Props: wallRow(6, 4, 8)},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 10}},
			{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 3}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// wardedSaveDetail is alice's own failed save against goblin's Sanctuary
// ward — bob cast it. Naming doesn't matter mechanically; wardScene's
// third member just needs to be someone.
func wardedSaveDetail() *encounter.WardedDetail {
	return &encounter.WardedDetail{
		Source: bob,
		Save: encounter.CastSave{
			Saver: alice, Ability: "wisdom", Roll: 6, Total: 8, DC: 15, Succeeded: false,
			Calculation: attackCalculation(6, 2, 0),
		},
	}
}

// TestAWardedAttackReachesTheStoryAndRejectsMismatches is OutcomeWarded's
// whole contract, [encounter.RecordInput]'s own half of BeatCastWarded's.
func (s *OutcomeTestSuite) TestAWardedAttackReachesTheStoryAndRejectsMismatches() {
	s.Equal([]string{"Source", "Save"}, structFieldNames(encounter.WardedDetail{}),
		"closed detail has no caller prose field")

	enc := s.wardScene()
	detail := wardedSaveDetail()

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeWarded, Actor: alice, Targets: []encounter.MemberID{goblin}, Warded: detail,
	})
	s.Require().NoError(err)

	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	last := lastTold(story)
	s.Equal(out.Seq, last.Seq)
	// Warded off is still a swing taken, and alice took it off any fight: it
	// pays its round of the world like a hit or a miss (rpg-project#785 R1).
	s.Equal("clock", story[len(story)-1].Tags["tag"], "the warded swing paid its round")

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(last.Payload, &beat))
	s.Equal("warded", beat["beat"])
	s.Equal("alice", beat["actor"])
	s.Equal([]any{"goblin"}, beat["targets"])
	warded, ok := beat["warded"].(map[string]any)
	s.Require().True(ok)
	s.Equal("bob", warded["source"])
	save, ok := warded["save"].(map[string]any)
	s.Require().True(ok)
	s.Equal("alice", save["saver"])
	s.Equal(false, save["succeeded"])

	s.Run("missing detail", func() {
		_, err := recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeWarded, Actor: alice})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("detail on the wrong kind", func() {
		_, err := recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeMissed, Actor: alice, Warded: detail})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("save belongs to the target instead of the actor", func() {
		inverted := &encounter.WardedDetail{Source: bob, Save: encounter.CastSave{
			Saver: goblin, Ability: "wisdom", Roll: 6, Total: 8, DC: 15,
		}}
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeWarded, Actor: alice, Targets: []encounter.MemberID{goblin}, Warded: inverted,
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("a succeeded save is not a ward", func() {
		succeeded := wardedSaveDetail()
		succeeded.Save.Succeeded = true
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeWarded, Actor: alice, Targets: []encounter.MemberID{goblin}, Warded: succeeded,
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("unknown source", func() {
		unknown := &encounter.WardedDetail{Source: "nobody", Save: wardedSaveDetail().Save}
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeWarded, Actor: alice, Targets: []encounter.MemberID{goblin}, Warded: unknown,
		})
		s.Require().ErrorIs(err, encounter.ErrNotMember)
		s.NotErrorIs(err, encounter.ErrNoMember, "a non-empty id is not refused as empty")
	})
}

// TestAWardOutlivesTheCasterWhoLeft is rpg-toolkit#1965's stall, at the seam
// that refused it. Sanctuary does not end when its caster walks away, and the
// ward records its own DC at cast, so a monster's swing at the warded member
// after the caster Exited still meets the ward — and the story has to be able
// to say so. The source is a member who WAS here: [Encounter.Story] already
// answers an exited member for the same reason, and an id this encounter never
// held is still nobody.
func (s *OutcomeTestSuite) TestAWardOutlivesTheCasterWhoLeft() {
	enc := s.wardScene()
	_, err := enc.Exit(&encounter.ExitInput{Member: bob})
	s.Require().NoError(err)

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeWarded, Actor: alice, Targets: []encounter.MemberID{goblin}, Warded: wardedSaveDetail(),
	})
	s.Require().NoError(err, "the ward's caster left; the ward did not")

	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	last := lastTold(story)
	s.Equal(out.Seq, last.Seq)

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(last.Payload, &beat))
	s.Equal("warded", beat["beat"])
	warded, ok := beat["warded"].(map[string]any)
	s.Require().True(ok)
	s.Equal("bob", warded["source"], "the beat still names the caster who left")
	save, ok := warded["save"].(map[string]any)
	s.Require().True(ok)
	s.Equal(float64(15), save["dc"], "the DC as the rulebook gave it")

	s.Run("a source this encounter never held is still nobody", func() {
		unknown := &encounter.WardedDetail{Source: "nobody", Save: wardedSaveDetail().Save}
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeWarded, Actor: alice, Targets: []encounter.MemberID{goblin}, Warded: unknown,
		})
		s.Require().ErrorIs(err, encounter.ErrNotMember)
		s.NotErrorIs(err, encounter.ErrNoMember, "a non-empty id is not refused as empty")
	})
}

// TestABoughtItemReachesTheStoryAndRejectsMismatches is OutcomeBought's half
// of Record, the same shape TestDeathSaveDetailRoundTripsEveryPrimitiveAndRejectsMismatches
// (participation_test.go) already pins for OutcomeDeathSave: the detail
// round-trips through the beat verbatim, is required for its own kind, and
// is refused on every other kind.
func (s *OutcomeTestSuite) TestABoughtItemReachesTheStoryAndRejectsMismatches() {
	enc := s.scene()
	detail := &encounter.TradeDetail{ItemType: "weapon", ItemID: "longsword", Quantity: 1}

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeBought, Actor: alice, Targets: []encounter.MemberID{goblin}, Trade: detail,
	})
	s.Require().NoError(err)

	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	last := lastTold(story)
	s.Equal(out.Seq, last.Seq)

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(last.Payload, &beat))
	s.Equal("bought", beat["beat"])

	raw, err := json.Marshal(beat["trade"])
	s.Require().NoError(err)
	var got encounter.TradeDetail
	s.Require().NoError(json.Unmarshal(raw, &got))
	s.Equal(*detail, got)
	s.Equal([]string{"ItemType", "ItemID", "Quantity"}, structFieldNames(encounter.TradeDetail{}),
		"closed detail has no caller prose field")

	s.Run("missing detail", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{Kind: encounter.OutcomeBought, Actor: alice})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("empty item id", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeBought, Actor: alice,
			Trade: &encounter.TradeDetail{ItemType: "weapon", Quantity: 1},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("nonpositive quantity", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeBought, Actor: alice,
			Trade: &encounter.TradeDetail{ItemType: "weapon", ItemID: "longsword"},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("detail on a mismatched kind", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeMissed, Actor: alice, Trade: detail,
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})
}

// TestASoldItemReachesTheStoryAsItsOwnBeat is OutcomeSold's half of Record —
// the mirror of TestABoughtItemReachesTheStoryAndRejectsMismatches, pinning
// that a sale gets its own "sold" beat rather than reusing "bought" with a
// flipped flag (rpg-toolkit#1537), while sharing the same TradeDetail
// validation Record already applies to OutcomeBought.
func (s *OutcomeTestSuite) TestASoldItemReachesTheStoryAsItsOwnBeat() {
	enc := s.scene()
	detail := &encounter.TradeDetail{ItemType: "weapon", ItemID: "longsword", Quantity: 1}

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeSold, Actor: alice, Targets: []encounter.MemberID{goblin}, Trade: detail,
	})
	s.Require().NoError(err)

	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	last := lastTold(story)
	s.Equal(out.Seq, last.Seq)

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(last.Payload, &beat))
	s.Equal("sold", beat["beat"])

	raw, err := json.Marshal(beat["trade"])
	s.Require().NoError(err)
	var got encounter.TradeDetail
	s.Require().NoError(json.Unmarshal(raw, &got))
	s.Equal(*detail, got)

	s.Run("missing detail", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{Kind: encounter.OutcomeSold, Actor: alice})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("detail on a mismatched kind", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeMissed, Actor: alice, Trade: detail,
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})
}

// TestARecordedStrikeCarriesWhatWasSwung pins rpg-toolkit#866/#941's half of
// Record: Critical and Attack are carried into the beat's payload exactly as
// the numeric Values already are, so a witness who was not the one swinging
// still learns what hit — a longsword, dealing slashing — from the SAME beat
// everyone else reads, not from a second channel only the attacker sees.
func (s *OutcomeTestSuite) TestARecordedStrikeCarriesWhatWasSwung() {
	enc := s.scene()

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
		Values: map[encounter.OutcomeValue]int{
			encounter.ValueRoll: 20, encounter.ValueTotal: 25, encounter.ValueAgainst: 15, encounter.ValueAmount: 12,
		},
		Calculation: attackCalculation(20, 5, 0),
		Critical:    true,
		Attack:      &encounter.AttackIdentity{Ref: "longsword", Name: "Longsword", DamageType: "slashing"},
	})
	s.Require().NoError(err)

	story, err := enc.Story(&encounter.StoryInput{Audience: goblin})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))
	s.Equal(true, beat["critical"])
	attack, ok := beat["attack"].(map[string]any)
	s.Require().True(ok, "attack identity present in the payload")
	s.Equal("longsword", attack["ref"])
	s.Equal("Longsword", attack["name"])
	s.Equal("slashing", attack["damage_type"])
}

// TestARecordedStrikeCarriesOrderedDetail pins the closed primitive carrier
// that lets session replay the rulebook's strike evidence without giving this
// composition rule imports or a prose channel. A multiplier-only component
// still names its source on Roll — the same shape root's own immunity trait
// produces — because every persisted roll fact names who provided it.
func (s *OutcomeTestSuite) TestARecordedStrikeCarriesOrderedDetail() {
	in := &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice,
		Targets: []encounter.MemberID{goblin},
		DamageComponents: []encounter.DamageComponent{
			{
				Source: "weapon",
				Roll: encounter.RollComponent{
					Source: encounter.RollSource{Ref: "dnd5e:weapons:longsword", Name: "Longsword", SourceID: "hero-1"},
					Dice: &encounter.DiceTrace{
						Notation: "1d8", DieSize: 8,
						OriginalRolls: []int{4}, FinalRolls: []int{4}, Subtotal: 4,
					},
				},
				DamageType: "slashing",
			},
			multiplierCarrier(),
		},
		AdvantageSources: []encounter.AttackModifierSource{
			{SourceRef: "dnd5e:conditions:hidden", SourceID: "alice"},
			{SourceRef: "dnd5e:statuses:reckless", SourceID: "alice", Origin: "ref:dnd5e:features:reckless_attack"},
		},
		DisadvantageSources: []encounter.AttackModifierSource{
			{SourceRef: "dnd5e:conditions:dodging", SourceID: "goblin"},
		},
	}

	record := func() []byte {
		enc := s.scene()
		_, err := recordOne(enc, in)
		s.Require().NoError(err)
		story, serr := enc.Story(&encounter.StoryInput{Audience: goblin})
		s.Require().NoError(serr)
		s.Require().NotEmpty(story)
		return lastTold(story).Payload
	}

	first := record()
	second := record()
	s.Equal(first, second, "identical ordered input produces identical story bytes")
	s.NotContains(string(first), `"reason"`, "the carrier has no prose field")

	var beat struct {
		DamageComponents    []encounter.DamageComponent      `json:"damage_components"`
		AdvantageSources    []encounter.AttackModifierSource `json:"advantage_sources"`
		DisadvantageSources []encounter.AttackModifierSource `json:"disadvantage_sources"`
	}
	s.Require().NoError(json.Unmarshal(first, &beat))
	s.Equal(in.DamageComponents, beat.DamageComponents)
	s.Equal(in.AdvantageSources, beat.AdvantageSources)
	s.Equal(in.DisadvantageSources, beat.DisadvantageSources)
	s.Require().NotNil(beat.DamageComponents[1].Multiplier,
		"zero is a present immunity multiplier, not an absent multiplier")
	s.Zero(*beat.DamageComponents[1].Multiplier)

	// New writes carry only the roll representation: the component's closed
	// key set is exactly the damage facts plus the nested roll. The legacy
	// flat fields are session's read concern, never this transcript's write.
	var rawBeat struct {
		DamageComponents []map[string]json.RawMessage `json:"damage_components"`
	}
	s.Require().NoError(json.Unmarshal(first, &rawBeat))
	s.Require().Len(rawBeat.DamageComponents, 2)
	componentKeys := make([]string, 0, 4)
	for key := range rawBeat.DamageComponents[0] {
		componentKeys = append(componentKeys, key)
	}
	sort.Strings(componentKeys)
	s.Equal([]string{"damage_type", "roll", "source"}, componentKeys,
		"a persisted damage component carries exactly its category, its roll, and its damage type")
}

// TestARecordedStruckDamageComponentCarriesOrderedRollFacts pins the GWF
// shape end to end: a struck outcome persists the ORIGINAL faces, the ordered
// sourced reroll, the FINAL faces, the authoritative subtotal, and the
// sourced modifier component — the facts a client needs to replay "2d6,
// rerolled the 1 into a 4, plus 3 Strength" without ever recomputing it.
func (s *OutcomeTestSuite) TestARecordedStruckDamageComponentCarriesOrderedRollFacts() {
	enc := s.scene()

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice,
		Targets: []encounter.MemberID{goblin},
		Values: map[encounter.OutcomeValue]int{
			encounter.ValueRoll: 17, encounter.ValueTotal: 22,
			encounter.ValueAgainst: 15, encounter.ValueAmount: 12,
		},
		Calculation:      attackCalculation(17, 5, 0),
		DamageComponents: gwfDamageComponents(),
	})
	s.Require().NoError(err)

	story, err := enc.Story(&encounter.StoryInput{Audience: goblin})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)

	var beat struct {
		DamageComponents []encounter.DamageComponent `json:"damage_components"`
	}
	s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))
	s.Require().Len(beat.DamageComponents, 2, "component order is preserved")

	weapon := beat.DamageComponents[0]
	s.Equal("weapon", weapon.Source)
	s.Equal("slashing", weapon.DamageType)
	s.Equal("dnd5e:weapons:greatsword", weapon.Roll.Source.Ref)
	s.Equal("Greatsword", weapon.Roll.Source.Name)
	s.Require().NotNil(weapon.Roll.Dice, "the weapon component rolled dice")
	s.Equal("2d6", weapon.Roll.Dice.Notation)
	s.Equal(6, weapon.Roll.Dice.DieSize)
	s.Equal([]int{1, 5}, weapon.Roll.Dice.OriginalRolls, "original faces survive")
	s.Require().Len(weapon.Roll.Dice.Rerolls, 1)
	s.Equal(0, weapon.Roll.Dice.Rerolls[0].DieIndex)
	s.Equal(1, weapon.Roll.Dice.Rerolls[0].Before)
	s.Equal(4, weapon.Roll.Dice.Rerolls[0].After)
	s.Equal("dnd5e:conditions:fighting_style_great_weapon_fighting",
		weapon.Roll.Dice.Rerolls[0].Source.Ref, "the reroll names its rule")
	s.Equal("Great Weapon Fighting", weapon.Roll.Dice.Rerolls[0].Source.Name)
	s.Equal([]int{4, 5}, weapon.Roll.Dice.FinalRolls, "final faces survive")
	s.Equal(9, weapon.Roll.Dice.Subtotal, "the provider's subtotal is authoritative")
	s.Nil(weapon.Roll.Modifier, "the dice component contributed no modifier")

	strength := beat.DamageComponents[1]
	s.Equal("ability", strength.Source)
	s.Nil(strength.Roll.Dice, "the modifier component rolled no dice")
	s.Require().NotNil(strength.Roll.Modifier)
	s.Equal(3, *strength.Roll.Modifier)
}

// TestRecordDamageComponentRollRefusals is the durable validation boundary
// for struck outcomes: every nested roll fact is validated BEFORE anything is
// appended, so a malformed component costs the transcript nothing. Each case
// mutates one field of an otherwise accepted payload, which is what makes the
// table non-vacuous — the unchanged payload is accepted by
// TestARecordedStruckDamageComponentCarriesOrderedRollFacts.
func (s *OutcomeTestSuite) TestRecordDamageComponentRollRefusals() {
	type testCase struct {
		name   string
		change func([]encounter.DamageComponent)
	}
	var cases []testCase
	add := func(name string, change func(*encounter.DamageComponent)) {
		cases = append(cases, testCase{name: name, change: func(cs []encounter.DamageComponent) {
			change(&cs[0])
		}})
	}

	add("roll source ref is missing", func(c *encounter.DamageComponent) {
		c.Roll.Source.Ref = ""
	})
	add("roll source ref is not a canonical ref", func(c *encounter.DamageComponent) {
		c.Roll.Source.Ref = "greatsword"
	})
	add("modifier-only roll cannot subtract dice", func(c *encounter.DamageComponent) {
		modifier := 2
		c.Roll.Dice = nil
		c.Roll.Modifier = &modifier
		c.Roll.SubtractDice = true
	})
	add("multiplier-only roll cannot subtract dice", func(c *encounter.DamageComponent) {
		*c = multiplierCarrier()
		c.Roll.SubtractDice = true
	})
	add("subtractive dice source id is missing", func(c *encounter.DamageComponent) {
		c.Roll.Source.SourceID = ""
		c.Roll.SubtractDice = true
	})
	add("subtractive dice source id is blank", func(c *encounter.DamageComponent) {
		c.Roll.Source.SourceID = "  "
		c.Roll.SubtractDice = true
	})
	add("roll source name is missing", func(c *encounter.DamageComponent) {
		c.Roll.Source.Name = ""
	})
	add("dice notation is invalid", func(c *encounter.DamageComponent) {
		c.Roll.Dice.Notation = "not dice"
	})
	add("die size does not match notation", func(c *encounter.DamageComponent) {
		c.Roll.Dice.DieSize = 8
	})
	add("die size is not positive", func(c *encounter.DamageComponent) {
		c.Roll.Dice.DieSize = 0
	})
	add("original face is outside die range", func(c *encounter.DamageComponent) {
		c.Roll.Dice.OriginalRolls[0] = 0
	})
	add("final face is outside die range", func(c *encounter.DamageComponent) {
		c.Roll.Dice.FinalRolls[0] = 9
	})
	add("original and final cardinality differ", func(c *encounter.DamageComponent) {
		c.Roll.Dice.FinalRolls = []int{4}
	})
	add("reroll index is outside rolls", func(c *encounter.DamageComponent) {
		c.Roll.Dice.Rerolls[0].DieIndex = 2
	})
	add("reroll before does not match current face", func(c *encounter.DamageComponent) {
		c.Roll.Dice.Rerolls[0].Before = 2
	})
	add("reroll after is outside die range", func(c *encounter.DamageComponent) {
		c.Roll.Dice.Rerolls[0].After = 7
	})
	add("reroll after is not propagated to final rolls", func(c *encounter.DamageComponent) {
		c.Roll.Dice.FinalRolls[0] = 3
	})
	add("kept index is duplicated", func(c *encounter.DamageComponent) {
		c.Roll.Dice.KeptIndices = []int{0, 0}
	})
	add("kept index is outside final rolls", func(c *encounter.DamageComponent) {
		c.Roll.Dice.KeptIndices = []int{2}
	})
	add("dice subtotal does not equal kept faces", func(c *encounter.DamageComponent) {
		c.Roll.Dice.Subtotal = 8
	})
	add("roll has neither dice, modifier, nor multiplier", func(c *encounter.DamageComponent) {
		c.Roll.Dice = nil
		c.Multiplier = nil
	})
	add("multiplier carrier roll source ref is missing", func(c *encounter.DamageComponent) {
		*c = multiplierCarrier()
		c.Roll.Source.Ref = ""
	})
	add("multiplier carrier roll source ref is not a canonical ref", func(c *encounter.DamageComponent) {
		*c = multiplierCarrier()
		c.Roll.Source.Ref = "immunity"
	})

	for _, tc := range cases {
		tc := tc
		s.Run(tc.name, func() {
			enc := s.scene()
			beforeLog := enc.WorldView().Log

			components := gwfDamageComponents()
			tc.change(components)

			_, err := recordOne(enc, &encounter.RecordInput{
				Kind: encounter.OutcomeStruck, Actor: alice,
				Targets:          []encounter.MemberID{goblin},
				DamageComponents: components,
			})

			s.Require().ErrorIs(err, encounter.ErrInvalidData)
			s.Equal(beforeLog, enc.WorldView().Log,
				"a malformed component must leave the story untouched")
		})
	}

	s.Run("a malformed component after a valid one appends nothing", func() {
		enc := s.scene()
		beforeLog := enc.WorldView().Log

		components := gwfDamageComponents()
		components[1].Roll.Modifier = nil // second component loses its facts

		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice,
			Targets:          []encounter.MemberID{goblin},
			DamageComponents: components,
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
		s.Equal(beforeLog, enc.WorldView().Log,
			"validation runs over every component before the first append")
	})
}

// multiplierCarrier is the accepted immunity-style component: a multiplier
// with a sourced but fact-less roll — no dice, no modifier — the same shape
// root's own immunity trait produces. TestARecordedStrikeCarriesOrderedDetail
// records one successfully, and the multiplier-carrier refusal cases below
// mutate fresh copies of it, which is what makes them non-vacuous.
func multiplierCarrier() encounter.DamageComponent {
	immunity := 0.0
	return encounter.DamageComponent{
		Source: "monster_trait",
		Roll: encounter.RollComponent{
			Source: encounter.RollSource{Ref: "dnd5e:monster-traits:immunity", Name: "Immunity"},
		},
		DamageType: "slashing", Multiplier: &immunity,
	}
}

// gwfDamageComponents is the representative greatsword strike: the 2d6 pool
// with the ordered Great Weapon Fighting reroll, plus the sourced +3 Strength
// modifier component. Used as the accepted base of the refusal table.
func gwfDamageComponents() []encounter.DamageComponent {
	strength := 3
	return []encounter.DamageComponent{
		{
			Source: "weapon",
			Roll: encounter.RollComponent{
				Source: encounter.RollSource{Ref: "dnd5e:weapons:greatsword", Name: "Greatsword", SourceID: "hero-1"},
				Dice: &encounter.DiceTrace{
					Notation:      "2d6",
					DieSize:       6,
					OriginalRolls: []int{1, 5},
					Rerolls: []encounter.DiceReroll{{
						DieIndex: 0,
						Before:   1,
						After:    4,
						Source: encounter.RollSource{
							Ref:  "dnd5e:conditions:fighting_style_great_weapon_fighting",
							Name: "Great Weapon Fighting",
						},
					}},
					FinalRolls: []int{4, 5},
					Subtotal:   9,
				},
			},
			DamageType: "slashing",
		},
		{
			Source: "ability",
			Roll: encounter.RollComponent{
				Source:   encounter.RollSource{Ref: "dnd5e:abilities:strength", Name: "Strength"},
				Modifier: &strength,
			},
			DamageType: "slashing",
		},
	}
}

// TestARecordedStrikeCarriesSourcedSubtractiveDamageRoll proves the shared
// operator validation still accepts a structurally valid subtractive dice
// component and preserves its positive face, source identity, and operator.
func (s *OutcomeTestSuite) TestARecordedStrikeCarriesSourcedSubtractiveDamageRoll() {
	enc := s.scene()
	components := gwfDamageComponents()[:1]
	components[0].Roll.Source.SourceID = "caster-a"
	components[0].Roll.SubtractDice = true

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice,
		Targets: []encounter.MemberID{goblin}, DamageComponents: components,
	})
	s.Require().NoError(err)

	entry := s.storyEntriesForOutcome(enc, out.Seq)
	var payload struct {
		DamageComponents []encounter.DamageComponent `json:"damage_components"`
	}
	s.Require().NoError(json.Unmarshal(entry.Payload, &payload))
	s.Require().Len(payload.DamageComponents, 1)
	s.True(payload.DamageComponents[0].Roll.SubtractDice)
	s.Equal("caster-a", payload.DamageComponents[0].Roll.Source.SourceID)
	s.Equal([]int{4, 5}, payload.DamageComponents[0].Roll.Dice.FinalRolls)
	s.Equal(9, payload.DamageComponents[0].Roll.Dice.Subtotal)
}

// TestARecordedMissCarriesNoCriticalKey pins that a miss's payload never
// says "critical" at all — a whiff cannot crit, so there is nothing to
// answer false about, unlike a hit where false is itself a meaningful
// answer.
func (s *OutcomeTestSuite) TestARecordedMissCarriesNoCriticalKey() {
	enc := s.scene()

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: alice, Targets: []encounter.MemberID{goblin},
		Attack: &encounter.AttackIdentity{Ref: "longsword", Name: "Longsword", DamageType: "slashing"},
	})
	s.Require().NoError(err)

	story, err := enc.Story(&encounter.StoryInput{Audience: goblin})
	s.Require().NoError(err)
	var beat map[string]any
	s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))
	_, present := beat["critical"]
	s.False(present)
	attack, ok := beat["attack"].(map[string]any)
	s.Require().True(ok, "a miss still names what was swung")
	s.Equal("longsword", attack["ref"])
}

// TestTheTargetHearsItToo pins the audience rule.
//
// An outcome is not secret. A fight is localized, but it is not private: a
// client that learned about a strike only from the striker's own response
// could not render the scene the rest of the party is standing in.
func (s *OutcomeTestSuite) TestTheTargetHearsItToo() {
	enc := s.scene()
	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: alice, Targets: []encounter.MemberID{goblin},
	})
	s.Require().NoError(err)

	for _, who := range []encounter.MemberID{alice, goblin} {
		story, serr := enc.Story(&encounter.StoryInput{Audience: who})
		s.Require().NoError(serr)
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))
		s.Equal("missed", beat["beat"], "%s hears it", who)
	}
}

// TestATableStepReachesTheStoryAndRejectsMismatches pins the record door for a
// game table: the detail is kept unread, costs no round of the world, is told
// to every member, and is refused wherever it does not belong.
func (s *OutcomeTestSuite) TestATableStepReachesTheStoryAndRejectsMismatches() {
	enc := s.scene()
	detail := &encounter.TableStepDetail{
		Table: "mess-hall-table", Step: "rolled", Data: json.RawMessage(`{"faces":[1,3,3,5,6]}`),
	}
	out, err := recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeTableStep, Actor: alice, Table: detail})
	s.Require().NoError(err)

	for _, who := range []encounter.MemberID{alice, goblin} {
		story, err := enc.Story(&encounter.StoryInput{Audience: who})
		s.Require().NoError(err)
		s.Require().NotEmpty(story)
		last := story[len(story)-1]
		s.Equal(out.Seq, last.Seq, "%s hears it, and no world tick follows", who)
		s.Equal("outcome", last.Tags["tag"])
		s.JSONEq(`{"actor":"alice","beat":"table_step","data":{"faces":[1,3,3,5,6]},"step":"rolled","table":"mess-hall-table"}`,
			string(last.Payload))
	}
	s.Equal([]string{"Table", "Step", "Data", "Told", "RecordOnly", "Note", "Seats"}, structFieldNames(encounter.TableStepDetail{}))

	good := func() *encounter.TableStepDetail {
		return &encounter.TableStepDetail{Table: "t", Step: "rolled", Data: json.RawMessage(`{}`)}
	}
	refused := map[string]*encounter.RecordInput{
		"missing detail": {Kind: encounter.OutcomeTableStep, Actor: alice},
		"empty table": {Kind: encounter.OutcomeTableStep, Actor: alice,
			Table: &encounter.TableStepDetail{Step: "rolled", Data: json.RawMessage(`{}`)}},
		"empty step": {Kind: encounter.OutcomeTableStep, Actor: alice,
			Table: &encounter.TableStepDetail{Table: "t", Data: json.RawMessage(`{}`)}},
		"data not json": {Kind: encounter.OutcomeTableStep, Actor: alice,
			Table: &encounter.TableStepDetail{Table: "t", Step: "rolled", Data: json.RawMessage("{")}},
		"data null": {Kind: encounter.OutcomeTableStep, Actor: alice,
			Table: &encounter.TableStepDetail{Table: "t", Step: "rolled", Data: json.RawMessage(" null ")}},
		"data nil": {Kind: encounter.OutcomeTableStep, Actor: alice,
			Table: &encounter.TableStepDetail{Table: "t", Step: "rolled"}},
		"targets": {Kind: encounter.OutcomeTableStep, Actor: alice, Targets: []encounter.MemberID{goblin}, Table: good()},
		"detail on another kind": {Kind: encounter.OutcomeMissed, Actor: alice,
			Targets: []encounter.MemberID{goblin}, Table: good()},
	}
	for name, in := range refused {
		s.Run(name, func() {
			_, err := recordOne(s.scene(), in)
			s.Require().ErrorIs(err, encounter.ErrInvalidData)
		})
	}
}

// tableStepFor records one table step with the audience the rulebook states.
func (s *OutcomeTestSuite) tableStepFor(enc *encounter.Encounter, actor encounter.MemberID,
	told []encounter.MemberID, recordOnly bool,
) (*encounter.TrainLanded, error) {
	return recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeTableStep, Actor: actor,
		Table: &encounter.TableStepDetail{
			Table: "t", Step: "rolled", Data: json.RawMessage(`{"faces":[1]}`), Told: told, RecordOnly: recordOnly,
		}})
}

// holdsSeq is whether who's story holds the entry at seq.
func (s *OutcomeTestSuite) holdsSeq(enc *encounter.Encounter, who encounter.MemberID, seq uint64) bool {
	story, err := enc.Story(&encounter.StoryInput{Audience: who})
	s.Require().NoError(err)
	for _, entry := range story {
		if entry.Seq == seq {
			return true
		}
	}
	return false
}

func (s *OutcomeTestSuite) recordHolds(enc *encounter.Encounter, seq uint64) bool {
	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	for _, entry := range all.Entries {
		if entry.Seq == seq {
			return true
		}
	}
	return false
}

func (s *OutcomeTestSuite) TestATableStepToldToOneSeatIsInHerStoryAlone() {
	enc := s.scene()
	out, err := s.tableStepFor(enc, goblin, []encounter.MemberID{alice}, false)
	s.Require().NoError(err)
	s.True(s.holdsSeq(enc, alice, out.Seq))
	s.False(s.holdsSeq(enc, goblin, out.Seq), "not even its own actor, unless named")
	s.True(s.recordHolds(enc, out.Seq))
}

func (s *OutcomeTestSuite) TestARecordOnlyTableStepIsInNoStory() {
	enc := s.scene()
	out, err := s.tableStepFor(enc, alice, nil, true)
	s.Require().NoError(err)
	s.False(s.holdsSeq(enc, alice, out.Seq))
	s.False(s.holdsSeq(enc, goblin, out.Seq))
	s.True(s.recordHolds(enc, out.Seq))
}

func (s *OutcomeTestSuite) TestATableStepToldToNobodyNamedIsEveryones() {
	enc := s.scene()
	out, err := s.tableStepFor(enc, alice, nil, false)
	s.Require().NoError(err)
	s.True(s.holdsSeq(enc, alice, out.Seq))
	s.True(s.holdsSeq(enc, goblin, out.Seq))
}

func (s *OutcomeTestSuite) TestTheActorIsNotAddedToATableStepsAudience() {
	enc := s.scene()
	out, err := s.tableStepFor(enc, alice, []encounter.MemberID{goblin}, false)
	s.Require().NoError(err)
	s.True(s.holdsSeq(enc, goblin, out.Seq))
	s.False(s.holdsSeq(enc, alice, out.Seq), "the rulebook decides who hears a table step")
}

func (s *OutcomeTestSuite) TestATableStepsAudienceIsRefusedByName() {
	cases := map[string]struct {
		told       []encounter.MemberID
		recordOnly bool
		want       error
	}{
		"record only and told": {[]encounter.MemberID{alice}, true, encounter.ErrInvalidData},
		"an empty id":          {[]encounter.MemberID{""}, false, encounter.ErrNoMember},
		"a non-member":         {[]encounter.MemberID{"nobody"}, false, encounter.ErrNotMember},
		"the same seat twice":  {[]encounter.MemberID{alice, alice}, false, encounter.ErrInvalidData},
	}
	for name, tc := range cases {
		s.Run(name, func() {
			enc := s.scene()
			before, err := enc.ReadRecord(&encounter.ReadRecordInput{})
			s.Require().NoError(err)
			_, err = s.tableStepFor(enc, alice, tc.told, tc.recordOnly)
			s.Require().ErrorIs(err, tc.want)
			after, err := enc.ReadRecord(&encounter.ReadRecordInput{})
			s.Require().NoError(err)
			s.Len(after.Entries, len(before.Entries), "nothing was appended")
		})
	}
}

func (s *OutcomeTestSuite) TestTheTableStepsAudienceIsNotInItsPayload() {
	enc := s.scene()
	out, err := s.tableStepFor(enc, alice, []encounter.MemberID{alice}, false)
	s.Require().NoError(err)
	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	var payload map[string]json.RawMessage
	for _, entry := range story {
		if entry.Seq == out.Seq {
			s.Require().NoError(json.Unmarshal(entry.Payload, &payload))
		}
	}
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	s.Equal([]string{"actor", "beat", "data", "step", "table"}, keys)
}

// TestTheTableStepBeatIsItsOutcomeKind pins that the beat word is the kind.
func (s *OutcomeTestSuite) TestTheTableStepBeatIsItsOutcomeKind() {
	s.Equal(string(encounter.OutcomeTableStep), encounter.BeatTableStep)
}

// TestAnOutcomeCarriesNoProse is the shape's whole claim, asserted rather than
// promised.
//
// The reason the composition owns its record is that a reader can trust what
// is in it. An append taking free bytes would have kept the transcript in one
// place and given that up — any caller could narrate at other players through
// it. So RecordInput has NO PROSE field: the kind is a closed enum, members
// are IDs checked against the roster, values are integers under closed keys.
//
// A TABLE STEP'S DETAIL IS STRUCTURED DATA the rulebook wrote and the
// encounter does not read, as ItemGrant.Item is.
//
// This test reads the type rather than exercising it, because the guarantee is
// structural: prose is not filtered here, it is INEXPRESSIBLE, and the day
// someone adds a Description field this fails and says why.
//
// CRITICAL AND ATTACK ARE THE ARGUMENT (rpg-toolkit#866, rpg-toolkit#941).
// Critical is a bool — nothing to narrate. Attack is a pointer to
// [encounter.AttackIdentity], meant to carry a catalog-owned identifier or
// the rulebook's own closed word for what happened ("longsword",
// "slashing") — not free text a caller composes for effect. Record refuses
// an Attack whose Ref or Name is empty (ErrInvalidData) — the same presence
// floor Actor and Targets are already held to; see
// TestRefusalsAreCheckedAgainstTheRoster. What it still cannot do is
// validate that Ref or Name names anything real, or that DamageType is one
// of the rulebook's own words: this module's go.mod cannot import the
// catalog that would answer that (C1), so that half of the promise is
// about session's one caller — which only ever supplies what an
// already-compiled attack profile named — not something this composition
// enforces. Widening RecordInput to accept Attack was still the right
// call — it widens what a caller can IDENTIFY, the same category
// Actor/Targets already occupy, not what a caller can SAY — and "no prose"
// here now holds for presence exactly as it does for the fields beside it;
// only meaning is still the rulebook's to guarantee.
//
// DAMAGE COMPONENTS AND MODIFIER SOURCES MAKE THE SAME TRADE (rpg-project#265).
// Their nested fields are identifiers, dice notation, numbers, and closed
// rulebook words carried as primitives. AttackModifierSource deliberately has
// no Reason string: the rules engine's human-readable explanation does not
// become caller-authored prose in this transcript.
//
// REACTION IS THE ARGUMENT AGAIN, ONE CATEGORY OVER (rpg-project#316).
// [encounter.ReactionIdentity] is the same shape as AttackIdentity minus the
// damage type — a rulebook ref and the display name that ref owns
// ("dnd5e:conditions:opportunity_attack", "Opportunity Attack") — and Record
// holds it to the identical presence floor, refusing ErrInvalidData for an
// empty Ref or Name.
//
// It is worth being explicit about why a NAME is not prose here, because that
// is the line this test defends. Name is authored by the reacting rule, fixed
// in the rulebook beside the ref it belongs to, and a caller cannot compose a
// different one for effect any more than it can rename a longsword. The
// alternative — deriving the label downstream from the ref — would put a
// rulebook's vocabulary in every client that renders a beat, which is the
// boundary rule inverted.
//
// What it buys is a transcript that stops lying by omission. An opportunity
// attack IS a strike and records through this same verb, so without this field
// a reader sees a fighter deal damage in the middle of a wolf's turn with
// nothing in the beat to explain it. That reads as a bug in the log rather
// than as the rule working.
//
// PRESENTATION ID IS THE EASIEST ARGUMENT OF ALL, because nothing about it is
// sayable. It is a token the rulebook MINTS rather than composes — an opaque
// correlation string a client echoes and never parses, held to the same
// presence-not-meaning floor as the identities above — and the one thing a
// transcript reader can do with it is match two copies of the same roll. A
// caller writing a sentence into it would be writing it into a field no
// renderer displays.
//
// A SEQUENCE IS THE SAME ARGUMENT AS A REACTION: a ref and a display name,
// held to the presence-not-meaning floor, naming the rulebook's multiattack
// that a swing was performed inside. Neither field is a sentence a caller
// composes; both are read off the sequence definition.
//
// CONCENTRATION BREAKS MAKE THE ARGUMENT TWICE, once for themselves and once
// for what they carry. The break's own three fields are a member ID this
// composition validates against its own roster, a spell identity held to the
// same presence-not-meaning floor as the attack above it, and a reason from a
// vocabulary the rulebook owns — the same shape [CastSave.Ability] has carried
// since the save beat landed. What the break carries is not free either: its
// removals are [encounter.ActivationResult] values under the closed result
// kinds, refused unless they are status-ended, so the one thing a caller
// can put in a break is facts this module can check. A check that held carries
// less still: a spell identity and the save itself.
func (s *OutcomeTestSuite) TestAnOutcomeCarriesNoProse() {
	s.Equal([]string{
		"Kind", "Actor", "Targets", "Values", "Critical", "Attack", "Reaction",
		"Sequence", "DamageComponents", "AdvantageSources", "DisadvantageSources", "Calculation", "DeathSave", "Trade",
		"Warded", "Experience", "Table", "PresentationID", "ConcentrationBreaks", "ConcentrationChecks",
	}, structFieldNames(encounter.RecordInput{}),
		"a new field on RecordInput needs an argument: free text here is prose "+
			"in a transcript other players read")
}

// TestRefusalsAreCheckedAgainstTheRoster pins that the composition validates
// what it stamps, which is the other half of owning the record.
func (s *OutcomeTestSuite) TestRefusalsAreCheckedAgainstTheRoster() {
	s.Run("nil input", func() {
		_, err := recordOne(s.scene(), nil)
		s.ErrorIs(err, encounter.ErrNilInput)
	})

	s.Run("a kind this composition does not know", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeKind("disintegrated"), Actor: alice,
		})
		s.ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("a value name this composition does not know", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice,
			Values: map[encounter.OutcomeValue]int{encounter.OutcomeValue("temp_hp"): 3},
		})
		s.ErrorIs(err, encounter.ErrInvalidData)
	})

	for _, tc := range []struct {
		name       string
		multiplier float64
	}{
		{"NaN multiplier", math.NaN()},
		{"positive infinite multiplier", math.Inf(1)},
		{"negative infinite multiplier", math.Inf(-1)},
	} {
		s.Run(tc.name, func() {
			// The component is otherwise a legal multiplier carrier — the same
			// immunity-style shape TestARecordedStrikeCarriesOrderedDetail
			// records successfully — so the non-finite factor is the SOLE
			// defect and these cases genuinely reach the finite-multiplier
			// guard instead of dying earlier on source identity.
			enc := s.scene()
			beforeLog := enc.WorldView().Log

			_, err := recordOne(enc, &encounter.RecordInput{
				Kind: encounter.OutcomeStruck, Actor: alice,
				DamageComponents: []encounter.DamageComponent{{
					Source: "monster_trait",
					Roll: encounter.RollComponent{
						Source: encounter.RollSource{
							Ref: "dnd5e:monster-traits:immunity", Name: "Immunity",
						},
					},
					DamageType: "slashing",
					Multiplier: &tc.multiplier,
				}},
			})
			s.ErrorIs(err, encounter.ErrInvalidData,
				"an unrepresentable JSON number is structural invalid data")
			s.Equal(beforeLog, enc.WorldView().Log,
				"a rejected multiplier leaves entries and next_seq untouched")
		})
	}

	s.Run("an actor who is not a member", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: "nobody",
		})
		s.ErrorIs(err, encounter.ErrNotMember)
	})

	s.Run("an empty actor", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{Kind: encounter.OutcomeStruck})
		s.ErrorIs(err, encounter.ErrNoMember)
	})

	s.Run("a target who is not a member", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice,
			Targets: []encounter.MemberID{"ghost"},
		})
		s.ErrorIs(err, encounter.ErrNotMember)
	})

	s.Run("a closed encounter", func() {
		enc := s.scene()
		_, err := enc.End(&encounter.EndInput{Ending: "withdrawn"})
		s.Require().NoError(err)
		_, err = recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice,
		})
		s.ErrorIs(err, encounter.ErrClosed)
	})
}

// TestAnAttackWithNoRefOrNameIsRefused pins the minimum Record CAN check
// about AttackIdentity without a catalog: Ref and Name are non-empty, held
// to the same floor as Actor. What names is real, and what DamageType
// means, stays the rulebook's to guarantee (AttackIdentity's own doc) —
// this is presence, not meaning.
func (s *OutcomeTestSuite) TestAnAttackWithNoRefOrNameIsRefused() {
	s.Run("empty ref", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Attack: &encounter.AttackIdentity{Name: "Longsword", DamageType: "slashing"},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("empty name", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Attack: &encounter.AttackIdentity{Ref: "longsword", DamageType: "slashing"},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("both empty", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Attack: &encounter.AttackIdentity{},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})
}

// TestAReactionWithNoRefOrNameIsRefused is the identical floor one field over
// — see TestAnAttackWithNoRefOrNameIsRefused. Presence, not meaning.
func (s *OutcomeTestSuite) TestAReactionWithNoRefOrNameIsRefused() {
	s.Run("empty ref", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Reaction: &encounter.ReactionIdentity{Name: "Opportunity Attack"},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("empty name", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Reaction: &encounter.ReactionIdentity{Ref: "dnd5e:conditions:opportunity_attack"},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("both empty", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Reaction: &encounter.ReactionIdentity{},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})
}

// TestTheBeatSaysWhichReactionItWas is why the field exists: the label reaches
// the story, so a reader can tell an opportunity attack from an ordinary swing.
//
// Both halves are asserted, because only the pair is the claim. An ordinary
// strike must carry NO reaction key at all — absent rather than empty — since
// that absence is what a client reads to decide whether to say "Opportunity
// Attack" at all, and a key that was always present would make every swing
// look like a reaction with a blank name.
func (s *OutcomeTestSuite) TestTheBeatSaysWhichReactionItWas() {
	s.Run("a reaction names itself", func() {
		enc := s.scene()
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Values: map[encounter.OutcomeValue]int{encounter.ValueAmount: 7},
			Reaction: &encounter.ReactionIdentity{
				Ref: "dnd5e:conditions:opportunity_attack", Name: "Opportunity Attack",
			},
		})
		s.Require().NoError(err)

		story, serr := enc.Story(&encounter.StoryInput{Audience: goblin})
		s.Require().NoError(serr)
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))

		reaction, ok := beat["reaction"].(map[string]any)
		s.Require().True(ok, "the beat carries the reaction: %+v", beat)
		s.Equal("dnd5e:conditions:opportunity_attack", reaction["ref"])
		s.Equal("Opportunity Attack", reaction["name"])
		s.NotContains(reaction, "origin", "no origin recorded, no key")
	})

	s.Run("a status's reaction says where the status came from", func() {
		enc := s.scene()
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeMissed, Actor: alice, Targets: []encounter.MemberID{goblin},
			Reaction: &encounter.ReactionIdentity{
				Ref: "dnd5e:statuses:warding_flare", Name: "Warding Flare", Origin: "ref:dnd5e:features:warding_flare",
			},
		})
		s.Require().NoError(err)

		story, serr := enc.Story(&encounter.StoryInput{Audience: goblin})
		s.Require().NoError(serr)
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))
		s.Equal(map[string]any{
			"ref": "dnd5e:statuses:warding_flare", "name": "Warding Flare", "origin": "ref:dnd5e:features:warding_flare",
		}, beat["reaction"])
	})

	s.Run("an ordinary swing carries no reaction key", func() {
		enc := s.scene()
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Values: map[encounter.OutcomeValue]int{encounter.ValueAmount: 7},
		})
		s.Require().NoError(err)

		story, serr := enc.Story(&encounter.StoryInput{Audience: goblin})
		s.Require().NoError(serr)
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))

		_, present := beat["reaction"]
		s.False(present, "absent, not empty: %+v", beat)
	})
}

// TestTheOutcomeLandsAfterTheVerbThatCausedIt is Record's half of the
// cause-before-effect law (see refreshSight).
//
// An outcome is a CONSEQUENCE — of a walk, an arrival, whatever produced it —
// so it lands after that verb's own beat. Record holds that by appending its own
// beat FIRST and refreshing no sight and detecting no trigger ahead of it; the
// round of the world a swing off a fight pays (rpg-project#785 R1) is charged
// after it, so there is nothing it could append ahead of the outcome and
// nothing it could reorder.
//
// Nobody is down in this scene, so the standing consult Record now runs
// (rpg-toolkit#1083) finds nothing to say and the beat list is the same list it
// always was. That is the point of leaving this pin exactly as it was written:
// the news a consult has none of must cost the story nothing. killingblow_test.go
// owns the scene where there IS news, and pins that it lands after the outcome
// rather than before it.
func (s *OutcomeTestSuite) TestTheOutcomeLandsAfterTheVerbThatCausedIt() {
	enc := s.scene()

	moved, err := enc.Step(&encounter.StepInput{Member: alice, To: spatial.Position{X: 5, Y: 2}})
	s.Require().NoError(err)
	s.Require().Nil(moved.Formed, "the wall keeps this walk quiet")

	recorded, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: alice, Targets: []encounter.MemberID{goblin},
	})
	s.Require().NoError(err)
	s.Greater(recorded.Seq, moved.Seq, "the walk happened, THEN what came of it")

	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	kinds := make([]string, 0, len(story))
	for _, entry := range story {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		kinds = append(kinds, beat["beat"].(string))
	}
	// The swing was made off any fight, so it pays its round of the world
	// after it (rpg-project#785 R1): the tick follows the miss, never leads it.
	// The miss is a blow, and a blow is contact (rpg-project#2066, under #785
	// R3): the fight it starts follows it, and nothing comes before it.
	s.Equal([]string{"scene-opened", "moved", "missed", "bubble-formed", "tick"}, kinds,
		"recording appends its one beat and nothing before it, then the fight it starts, then pays the round")
}

// TestAStrikeCarriesTheRollsPresentationToken pins the correlation half of an
// attack beat.
//
// The token is minted by the rulebook once per roll and copied here verbatim,
// so the actor who declared the swing and every witness reading the same beat
// hold the SAME string for it. Nothing else on the beat can do that job: the
// story sequence a recipient reads is recipient-local (rpg-toolkit#1377), so
// two members watching one swing count different numbers for it.
//
// Absent is legal and means the swing had no declaring roller to correlate
// with — a monster's strike, a reaction nobody declared, or a beat written
// before this field existed. The key is omitted rather than written empty, so
// those beats keep exactly the shape they have always had.
func (s *OutcomeTestSuite) TestAStrikeCarriesTheRollsPresentationToken() {
	s.Run("a hit carries it", func() {
		enc := s.scene()
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Attack:         &encounter.AttackIdentity{Ref: "longsword", Name: "Longsword", DamageType: "slashing"},
			PresentationID: "roll-abc",
		})
		s.Require().NoError(err)
		s.Equal("roll-abc", s.lastBeat(enc)["presentation_id"])
	})

	s.Run("a miss carries it too", func() {
		enc := s.scene()
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeMissed, Actor: alice, Targets: []encounter.MemberID{goblin},
			Attack:         &encounter.AttackIdentity{Ref: "longsword", Name: "Longsword", DamageType: "slashing"},
			PresentationID: "roll-def",
		})
		s.Require().NoError(err)
		s.Equal("roll-def", s.lastBeat(enc)["presentation_id"])
	})

	s.Run("a swing nobody declared writes no key", func() {
		enc := s.scene()
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Attack: &encounter.AttackIdentity{Ref: "longsword", Name: "Longsword", DamageType: "slashing"},
		})
		s.Require().NoError(err)
		_, present := s.lastBeat(enc)["presentation_id"]
		s.False(present, "absent, not an empty string")
	})
}

// TestAPresentationTokenOnAKindThatCarriesItsOwnIsRefused keeps the one-place
// law visible rather than silent.
//
// A death save already carries its token INSIDE its own detail, and its
// decoder reads a closed set of outer keys — so a second copy beside it would
// not merely be redundant, it would make the whole beat undecodable. Refusing
// the input is the same shape Record already uses for a detail that does not
// match its kind: fail closed, at the door, before anything is appended.
func (s *OutcomeTestSuite) TestAPresentationTokenOnAKindThatCarriesItsOwnIsRefused() {
	s.Run("death save", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeDeathSave, Actor: alice,
			DeathSave: &encounter.DeathSaveDetail{
				Outcome: "success", Continuation: "end_turn", PresentationID: "roll-abc",
			},
			PresentationID: "roll-abc",
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("a trade rolls nothing", func() {
		_, err := recordOne(s.scene(), &encounter.RecordInput{
			Kind: encounter.OutcomeBought, Actor: alice,
			Trade:          &encounter.TradeDetail{ItemType: "weapon", ItemID: "longsword", Quantity: 1},
			PresentationID: "roll-abc",
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})
}

// lastBeat decodes the most recent beat the goblin can read as a bare map, so
// a test can ask which keys the payload actually carries.
func (s *OutcomeTestSuite) lastBeat(enc *encounter.Encounter) map[string]any {
	story, err := enc.Story(&encounter.StoryInput{Audience: goblin})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	var beat map[string]any
	s.Require().NoError(json.Unmarshal(lastTold(story).Payload, &beat))
	return beat
}

func attackCalculation(roll, modifier, penalty int) *encounter.RollCalculation {
	calculation := &encounter.RollCalculation{
		Components: []encounter.RollComponent{
			{
				Source: encounter.RollSource{
					Ref: "dnd5e:weapons:longsword", Name: "Longsword", SourceID: "hero-1",
				},
				Dice: &encounter.DiceTrace{Notation: "1d20", DieSize: 20,
					OriginalRolls: []int{roll}, FinalRolls: []int{roll}, Subtotal: roll},
			},
			{
				Source:   encounter.RollSource{Ref: "dnd5e:weapons:longsword", Name: "Longsword"},
				Modifier: intPtr(modifier),
			},
		},
		Total: roll + modifier,
	}
	if penalty > 0 {
		calculation.Components = append(calculation.Components, encounter.RollComponent{
			Source: encounter.RollSource{Ref: "dnd5e:spells:generic-penalty", Name: "Generic Penalty", SourceID: "caster-a"},
			Dice: &encounter.DiceTrace{Notation: "1d4", DieSize: 4,
				OriginalRolls: []int{penalty}, FinalRolls: []int{penalty}, Subtotal: penalty},
			SubtractDice: true,
		})
		calculation.Total -= penalty
	}
	return calculation
}

func (s *OutcomeTestSuite) TestAttackCalculationRoundTripsAndScalarOnlyIsRefused() {
	enc := s.scene()
	calculation := attackCalculation(17, 5, 3)
	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
		Values: map[encounter.OutcomeValue]int{
			encounter.ValueRoll: 17, encounter.ValueTotal: 19, encounter.ValueAgainst: 15,
		},
		Calculation: calculation,
	})
	s.Require().NoError(err)

	entries := s.storyEntriesForOutcome(enc, out.Seq)
	var payload struct {
		Calculation encounter.RollCalculation `json:"calculation"`
	}
	s.Require().NoError(json.Unmarshal(entries.Payload, &payload))
	s.Equal(*calculation, payload.Calculation)

	_, err = recordOne(s.scene(), &encounter.RecordInput{
		Kind: encounter.OutcomeMissed, Actor: alice, Targets: []encounter.MemberID{goblin},
		Values: map[encounter.OutcomeValue]int{encounter.ValueRoll: 3, encounter.ValueTotal: 8},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
}

func (s *OutcomeTestSuite) TestDeathSaveCalculationRoundTripsAndMalformedDataIsRefused() {
	calculation := attackCalculation(12, 0, 4)
	calculation.Components[0].Source = encounter.RollSource{
		Ref: "dnd5e:actions:death-save", Name: "Death Save", SourceID: string(alice),
	}
	calculation.Components[1] = calculation.Components[2]
	calculation.Components = calculation.Components[:2]
	calculation.Total = 8

	enc := s.scene()
	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeDeathSave, Actor: alice,
		DeathSave: &encounter.DeathSaveDetail{
			Roll: 12, Outcome: "failure", FailuresAdded: 1, Failures: 1,
			SuccessesNeeded: 3, FailuresRemaining: 2, Continuation: "end_turn",
			PresentationID: "death-save-1", Calculation: calculation,
		},
	})
	s.Require().NoError(err)

	entry := s.storyEntriesForOutcome(enc, out.Seq)
	var payload struct {
		DeathSave encounter.DeathSaveDetail `json:"death_save"`
	}
	s.Require().NoError(json.Unmarshal(entry.Payload, &payload))
	s.Equal(*calculation, *payload.DeathSave.Calculation)

	bad := *calculation
	bad.Total++
	_, err = recordOne(s.scene(), &encounter.RecordInput{
		Kind: encounter.OutcomeDeathSave, Actor: alice,
		DeathSave: &encounter.DeathSaveDetail{
			Roll: 12, Outcome: "failure", Continuation: "end_turn",
			PresentationID: "death-save-2", Calculation: &bad,
		},
	})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
}

func (s *OutcomeTestSuite) storyEntriesForOutcome(enc *encounter.Encounter, seq uint64) record.Entry {
	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	for _, entry := range story {
		if entry.Seq == seq {
			return entry
		}
	}
	s.FailNow("outcome sequence was not recorded", "seq %d", seq)
	return record.Entry{}
}

// trio is [OutcomeTestSuite.wardScene]'s three-member set under a name that
// does not say "ward": an experience grant needs two players to divide
// between, and scene()'s alice/goblin pair only has one of them.
func (s *OutcomeTestSuite) trio() *encounter.Encounter {
	return s.wardScene()
}

// aGrant is one fall paying two players, the ordinary case the session SDK
// hands over: the goblin's member id as the cause, one entry per character.
func aGrant() *encounter.ExperienceDetail {
	return &encounter.ExperienceDetail{
		Member: string(goblin),
		Grants: []encounter.ExperienceGrant{
			{Character: string(alice), Amount: 25, Total: 325},
			{Character: string(bob), Amount: 25, Total: 125},
		},
	}
}

// bossScene is a fight whose monster's death ENDS the run — TriggerMemberDown
// over the goblin, the boss-down ending the experience beat has to survive.
// Retention is unbounded because every test here reads the story back.
func (s *OutcomeTestSuite) bossScene(standing encounter.Participation) *encounter.Encounter {
	s.T().Helper()

	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Retention: encounter.RetentionUnbounded,
		Field: encounter.FieldInput{
			Canvas:  openAir(),
			Regions: []encounter.RegionInput{rectRegion(outcomeRoom, 0, 0, 12, 12)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
			{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
		},
		Endings: []encounter.EndingInput{
			{Key: "withdrawn", Trigger: encounter.TriggerExternal{}},
			{Key: "boss-down", Trigger: encounter.TriggerMemberDown{Member: goblin}},
		},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: standing,
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// TestAGrantOfExperienceReachesTheStoryAndRejectsMismatches is
// OutcomeExperienceGained's half of Record — the same shape
// TestABoughtItemReachesTheStoryAndRejectsMismatches pins for the Trade
// verb, because it is the same arrangement (rpg-project#496): somebody else
// worked the numbers out, and this composition's whole job is to keep them.
//
// The refusals are the fail-closed floor: a cause, at least one payee, a name
// for each, and a positive amount. Nothing about whether the shares are RIGHT
// is checked, because the rulebook that knows what a monster is worth is a
// package this module's go.mod cannot import.
func (s *OutcomeTestSuite) TestAGrantOfExperienceReachesTheStoryAndRejectsMismatches() {
	enc := s.trio()
	detail := aGrant()

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeExperienceGained, Actor: goblin, Experience: detail,
	})
	s.Require().NoError(err)

	story, err := enc.Story(&encounter.StoryInput{Audience: alice})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	last := lastTold(story)
	s.Equal(out.Seq, last.Seq)
	s.Equal("outcome", last.Tags["tag"], "tagged like every other outcome beat")

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(last.Payload, &beat))
	s.Equal("experience_gained", beat["beat"])

	raw, err := json.Marshal(beat["experience"])
	s.Require().NoError(err)
	var got encounter.ExperienceDetail
	s.Require().NoError(json.Unmarshal(raw, &got))
	s.Equal(*detail, got, "the amounts survive the beat verbatim")

	s.Equal([]string{"Member", "Grants"}, structFieldNames(encounter.ExperienceDetail{}),
		"closed detail has no caller prose field")
	s.Equal([]string{"Character", "Amount", "Total"}, structFieldNames(encounter.ExperienceGrant{}),
		"and neither does one grant")

	s.Run("missing detail", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("no cause", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
			Experience: &encounter.ExperienceDetail{
				Grants: []encounter.ExperienceGrant{{Character: string(alice), Amount: 50, Total: 350}},
			},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("nobody was paid", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
			Experience: &encounter.ExperienceDetail{Member: string(goblin)},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("a grant naming nobody", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
			Experience: &encounter.ExperienceDetail{
				Member: string(goblin),
				Grants: []encounter.ExperienceGrant{{Amount: 50, Total: 350}},
			},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	// A zero is not a grant: the session does not record one, so a beat
	// claiming it is a story about nothing happening.
	s.Run("a grant of zero", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
			Experience: &encounter.ExperienceDetail{
				Member: string(goblin),
				Grants: []encounter.ExperienceGrant{{Character: string(alice), Amount: 0, Total: 300}},
			},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("a grant that takes experience away", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
			Experience: &encounter.ExperienceDetail{
				Member: string(goblin),
				Grants: []encounter.ExperienceGrant{{Character: string(alice), Amount: -50, Total: 250}},
			},
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("detail on a mismatched kind", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeMissed, Actor: alice, Experience: aGrant(),
		})
		s.Require().ErrorIs(err, encounter.ErrInvalidData)
	})

	s.Run("an unknown grantee is not this composition's question", func() {
		_, err := recordOne(s.trio(), &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
			Experience: &encounter.ExperienceDetail{
				Member: string(goblin),
				Grants: []encounter.ExperienceGrant{{Character: "carl", Amount: 50, Total: 50}},
			},
		})
		s.Require().NoError(err,
			"who the session pays is the session's roster fact — a character "+
				"this encounter never held is not a refusal it can make")
	})
}

// TestEveryGranteeCanReadTheirOwnGrant is the audience half.
//
// v1 hands every beat to the whole roster regardless of who it is about
// (audienceFor's own doc), so what this asserts from outside the package is
// that the beat is not scoped to the actor: both players read the fall that
// paid them, including the one who did not strike it. The other half — that
// each grantee is named as a SUBJECT, which is what rpg-toolkit#940's flip
// will read — is not observable out here and is pinned white-box in
// audience_internal_test.go.
func (s *OutcomeTestSuite) TestEveryGranteeCanReadTheirOwnGrant() {
	enc := s.trio()

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeExperienceGained, Actor: goblin, Experience: aGrant(),
	})
	s.Require().NoError(err)

	for _, reader := range []encounter.MemberID{alice, bob} {
		story, serr := enc.Story(&encounter.StoryInput{Audience: reader})
		s.Require().NoError(serr)
		s.Require().NotEmpty(story)
		s.Equal(out.Seq, lastTold(story).Seq, "%s is owed the beat that paid them", reader)
	}
}

// TestGrantsAreRecordedInAStableOrder is C8 applied to a set that has no
// order of its own. A caller dividing a monster's worth across a Go map hands
// them over in whatever order that map ranged in, and a story whose bytes
// differ between two runs of the identical input cannot be compared. The
// AMOUNTS are never touched; only the order is this composition's.
func (s *OutcomeTestSuite) TestGrantsAreRecordedInAStableOrder() {
	enc := s.trio()

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeExperienceGained, Actor: goblin,
		Experience: &encounter.ExperienceDetail{
			Member: string(goblin),
			Grants: []encounter.ExperienceGrant{
				{Character: string(bob), Amount: 25, Total: 125},
				{Character: string(alice), Amount: 25, Total: 325},
			},
		},
	})
	s.Require().NoError(err)

	raw, err := json.Marshal(s.lastBeat(enc)["experience"])
	s.Require().NoError(err)
	var got encounter.ExperienceDetail
	s.Require().NoError(json.Unmarshal(raw, &got))
	s.Equal(*aGrant(), got, "the same grant, in Character order, whichever order it arrived in")
}

// TestExperienceIsRecordableAfterTheRunEnds is the exemption, and the reason
// it exists is in the first half of the test rather than in a comment: the
// blow that pays the party is the blow that ends the run.
//
// The goblin's death fires its declared ending inside the very Record that
// reported the strike, so by the time the session has divided the monster's
// worth and written the sheets, the encounter is closed. Every other kind is
// refused on it — that is the control, and it is what keeps this from being a
// hole rather than a door.
func (s *OutcomeTestSuite) TestExperienceIsRecordableAfterTheRunEnds() {
	down := &downList{}
	enc := s.bossScene(down)

	down.down = []encounter.MemberID{goblin}
	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
		Values: map[encounter.OutcomeValue]int{encounter.ValueAmount: 9},
	})
	s.Require().NoError(err)

	status, err := enc.Status()
	s.Require().NoError(err)
	s.Require().False(status.Open, "the boss is down, so the run is over")
	s.Require().NotNil(status.Outcome)
	s.Equal("boss-down", status.Outcome.Ending)

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeExperienceGained, Actor: goblin, Experience: aGrant(),
	})
	s.Require().NoError(err, "the fall that ended the run still pays for itself")
	s.NotZero(out.Seq)
	s.Equal("experience_gained", s.lastBeat(enc)["beat"])

	s.Run("and nothing else gets in behind it", func() {
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{goblin},
			Values: map[encounter.OutcomeValue]int{encounter.ValueAmount: 9},
		})
		s.Require().ErrorIs(err, encounter.ErrClosed)
	})

	// The other half of the exemption: the beat goes in, and NOTHING else
	// does. bob drops after the run is over and nobody has narrated it — a
	// Record that ran the standing consult anyway would append his body to a
	// finished story, which is a second ending looking for somewhere to
	// happen against a roster the run already settled.
	s.Run("and the settled world is not consulted again", func() {
		down.down = []encounter.MemberID{goblin, bob}
		_, err := recordOne(enc, &encounter.RecordInput{
			Kind: encounter.OutcomeExperienceGained, Actor: goblin,
			Experience: &encounter.ExperienceDetail{
				Member: string(goblin),
				Grants: []encounter.ExperienceGrant{{Character: string(alice), Amount: 10, Total: 335}},
			},
		})
		s.Require().NoError(err)
		s.Equal("experience_gained", s.lastBeat(enc)["beat"],
			"the beat it was asked for is the last thing in the story")
	})

	s.Run("the closed encounter is still closed by the same ending", func() {
		status, serr := enc.Status()
		s.Require().NoError(serr)
		s.False(status.Open)
		s.Require().NotNil(status.Outcome)
		s.Equal("boss-down", status.Outcome.Ending, "recording a beat did not re-decide the run")
	})
}

// TestAGrantSurvivesTheRoundTrip: the beat is what a host persists and reloads,
// and a detail that decoded only in the process that wrote it would be
// unreadable to the session projection that actually renders it.
func (s *OutcomeTestSuite) TestAGrantSurvivesTheRoundTrip() {
	enc := s.trio()

	out, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeExperienceGained, Actor: goblin, Experience: aGrant(),
	})
	s.Require().NoError(err)

	reloaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: enc.ToData(),
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	story, err := reloaded.Story(&encounter.StoryInput{Audience: bob})
	s.Require().NoError(err)
	s.Require().NotEmpty(story)
	last := lastTold(story)
	s.Equal(out.Seq, last.Seq)

	var beat map[string]any
	s.Require().NoError(json.Unmarshal(last.Payload, &beat))
	s.Equal("experience_gained", beat["beat"])
	s.Equal(string(goblin), beat["actor"])

	raw, err := json.Marshal(beat["experience"])
	s.Require().NoError(err)
	var got encounter.ExperienceDetail
	s.Require().NoError(json.Unmarshal(raw, &got))
	s.Equal(*aGrant(), got, "every primitive comes back off the blob")
}

// recordOne tells one outcome as a train of one, the way every single-outcome
// caller does, and reports where it landed. A nil outcome is a nil train: the
// refusal tests ask the verb about nil, not the helper.
func recordOne(e *encounter.Encounter, in *encounter.RecordInput) (*encounter.TrainLanded, error) {
	var train *encounter.RecordTrainInput
	if in != nil {
		train = &encounter.RecordTrainInput{Units: []encounter.TrainUnit{{Outcome: in}}}
	}
	out, err := e.RecordTrain(train)
	if err != nil {
		return nil, err
	}
	return &out.Units[0], nil
}

// lastTold is the last beat of a story that is not the world clock's: a swing
// recorded off a fight pays its round of the world (rpg-project#785 R1), so
// the `tick` it paid follows the beat this suite is asking about.
func lastTold(story []record.Entry) record.Entry {
	for i := len(story) - 1; i >= 0; i-- {
		if story[i].Tags["tag"] != "clock" {
			return story[i]
		}
	}
	return record.Entry{}
}
