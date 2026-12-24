// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// previewHands is an equipment capability answering each member's hands as
// given; a member it does not name has no hands to observe.
type previewHands map[encounter.MemberID]*encounter.HeldEquipment

func (m previewHands) Equipment(members []encounter.MemberID) (map[encounter.MemberID]*encounter.HeldEquipment, error) {
	out := make(map[encounter.MemberID]*encounter.HeldEquipment, len(members))
	for _, id := range members {
		out[id] = m[id]
	}
	return out, nil
}

// previewProtected is the scene with the fighter seen holding protection,
// both goblins seen holding nothing, and the fighter's hands as given (nil:
// not seen).
func (s *PreviewTestSuite) previewProtected(fighterHands *encounter.HeldEquipment) *encounter.Encounter {
	hands := previewHands{}
	if fighterHands != nil {
		hands[informFighter] = fighterHands
	}
	return s.sceneWithHands(everyoneSeesTheWholeMap{}, true, previewSeen{
		informGoblin1: {}, informGoblin2: {},
		informFighter: {previewSeenStatus("fighting_style_protection", "")},
	}, hands)
}

// previewFlareSite is previewSite with flare, a warding flare a sighting can
// give again by its id alone: on attack_proceeds within 30 feet it offers
// its holder a choice. (The rulebook's warding_flare is sized by a number
// its giving filled, which a sighting does not carry yet: the "sighting
// carries With" ask.)
const previewFlareSite = `{
  "flare": {"title": "Flare", "again": "replace", "effects": [
    {"on": ["attack_proceeds"], "when": [{"within_30ft": ["yes"]}], "do": [{"kind": "offer", "to": "holder", "for": "flare"}]}]}
}`

// TestTheTargetsOfferLeavesTheModeUnsettled: the preview asks the target
// attack_proceeds, where warding flare offers. A target seen holding such an
// offer shows its row under the target, and the actor's keen (which reads
// the mode) depends, as it does beside a protector; seen holding nothing,
// keen applies. The rulebook's own warding_flare, seen, is one depending row
// naming why it cannot be given again, and leaves the mode unsettled too.
func (s *PreviewTestSuite) TestTheTargetsOfferLeavesTheModeUnsettled() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(previewSite), &site))
	s.Require().NoError(json.Unmarshal([]byte(previewFlareSite), &site))
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.game = game

	actor := s.rogue(
		s.given("helped", "help-1", map[string]any{status.GiverHole: informFighter}),
		s.given("keen", "", nil),
	)
	seenHolding := func(held ...encounter.ConditionKey) *InformAttackOutput {
		return s.inform(s.scene(everyoneSeesTheWholeMap{}, true, previewSeen{
			informGoblin1: held, informGoblin2: {}, informFighter: {},
		}), actor, informGoblin1)
	}
	bare := seenHolding()
	s.Equal(generic.Applies, s.rowOf(bare.StatusRowsByTarget[informGoblin1], "keen").State)

	flaring := seenHolding(previewSeenStatus("flare", ""))
	flare := s.rowOf(flaring.StatusRowsHeldByTarget[informGoblin1], "flare")
	s.Equal(informGoblin1, flare.Who)
	s.Equal("Flare", flare.Title)
	s.Equal(generic.Applies, flare.State, flare.Why)
	keen := s.rowOf(flaring.StatusRowsByTarget[informGoblin1], "keen")
	s.Equal(generic.Depends, keen.State)
	s.Equal("mode is missing", keen.Why)

	ruled := seenHolding(previewSeenStatus("warding_flare", ""))
	warding := s.rowOf(ruled.StatusRowsHeldByTarget[informGoblin1], "warding_flare")
	s.Equal(generic.Depends, warding.State)
	s.Contains(warding.Why, "given")
	s.Equal(generic.Depends, s.rowOf(ruled.StatusRowsByTarget[informGoblin1], "keen").State)
}

// TestTheProtectorsShieldIsReadFromTheHandsSeen: a sighting carries the
// hands the actor saw (encounter's HeldEquipment), and the preview reads the
// fact shield from them as the strike reads it from the sheet: a shield in a
// hand applies protection's offer, a weapon alone does not.
func (s *PreviewTestSuite) TestTheProtectorsShieldIsReadFromTheHandsSeen() {
	shielded := s.inform(s.previewProtected(&encounter.HeldEquipment{MainHand: "longsword", OffHand: "shield"}),
		s.armed(), informGoblin1)
	row := s.rowOf(shielded.StatusRowsOthersByTarget[informGoblin1], "fighting_style_protection")
	s.Equal(generic.Applies, row.State, row.Why)
	s.NotEmpty(row.Does)

	bare := s.inform(s.previewProtected(&encounter.HeldEquipment{MainHand: "longsword"}),
		s.armed(), informGoblin1)
	row = s.rowOf(bare.StatusRowsOthersByTarget[informGoblin1], "fighting_style_protection")
	s.Equal(generic.DoesNotApply, row.State)
}

// TestThePreviewAsksInTheStrikesOrder: the preview's questions before the
// d20 stand in [strikeBeforeTheDie]'s order, the list the strike's own
// order is walked against in StrikeOrderTestSuite.
func (s *PreviewTestSuite) TestThePreviewAsksInTheStrikesOrder() {
	enc := s.previewProtected(nil)
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	p, err := newPreview(&InformAttackInput{
		Observed: observed, Actor: s.armed(), Attack: dagger().Attack, Targets: []string{informGoblin1}, Game: s.game,
	}, sightedGiven)
	s.Require().NoError(err)
	frame, err := p.frame(informGoblin1)
	s.Require().NoError(err)
	asked, err := p.questions(frame, informGoblin1)
	s.Require().NoError(err)

	var phases []strikePhase
	for _, q := range asked {
		s.Equal(generic.Subject(q.phase), q.event.Subject, "each question's event is its phase")
		if len(phases) == 0 || phases[len(phases)-1] != q.phase {
			phases = append(phases, q.phase)
		}
	}
	s.Equal(strikeBeforeTheDie, phases)
}

// previewTracerSite is a status that shows the name of each subject it
// hears before the d20, so a strike's hearings can be read back in order.
const previewTracerSite = `{
  "tracer": {"title": "Tracer", "again": "replace", "effects": [
    {"on": ["declares_attack"], "do": [{"kind": "show", "words": "declares_attack"}]},
    {"on": ["attacked"], "do": [{"kind": "show", "words": "attacked"}]},
    {"on": ["attack"], "do": [{"kind": "show", "words": "attack"}]},
    {"on": ["attack_proceeds"], "do": [{"kind": "show", "words": "attack_proceeds"}]},
    {"on": ["other_attacked"], "do": [{"kind": "show", "words": "other_attacked"}]}]}
}`

// StrikeOrderTestSuite walks the strike's hearings before the d20 against
// [strikeBeforeTheDie], the list the preview asks from.
type StrikeOrderTestSuite struct {
	strikeScenes
}

func TestStrikeOrderSuite(t *testing.T) {
	suite.Run(t, new(StrikeOrderTestSuite))
}

func (s *StrikeOrderTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = s.gameOf(previewTracerSite)
}

// TestTheStrikeHearsInThePreviewsOrder: every participant holds the tracer;
// what the strike heard before the d20, read back from its acts, is
// [strikeBeforeTheDie].
func (s *StrikeOrderTestSuite) TestTheStrikeHearsInThePreviewsOrder() {
	s.roll(15, 3)
	tracer := status.Data{ID: "tracer"}
	_, out := s.strikeAt(s.strike(), s.three([]status.Data{tracer}, []status.Data{tracer}, []status.Data{tracer})...)

	var heard []strikePhase
	for _, act := range out.Acts {
		if act.Done.Kind != status.WhenGivenWords {
			continue
		}
		phase := strikePhase(act.Done.Text)
		if len(heard) == 0 || heard[len(heard)-1] != phase {
			heard = append(heard, phase)
		}
	}
	s.Equal(strikeBeforeTheDie, heard)
}
