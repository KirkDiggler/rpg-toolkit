// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// singleOfferFrozenDigest is the sha256 of the frozen bytes a check holding
// ONE Guided offer posed before checks could ask about several dice, recorded
// from that build. A single offer must freeze to exactly these bytes.
const singleOfferFrozenDigest = "5f95c88ecb5ebb5344e8003472970cb3cf1315f15775b38dc9ddc831562b730a"

// offerDouble is a test-only condition's offer on a check: its own ref and
// chain id, offering one die on [dnd5eEvents.PostCheckRollOfferChain] at the
// conditions stage and receiving [dnd5eEvents.OfferTakenTopic]. The real Guided
// cannot be held twice (its chain id collides), so two offers on one check
// are made from two of these.
type offerDouble struct {
	ref     *core.Ref
	chainID string
	// checker is who the die is offered to; empty is the fixture checker.
	checker string
}

func (d offerDouble) audience() string {
	if d.checker == "" {
		return guidedCheckerID
	}

	return d.checker
}

func doubleA() offerDouble { return offerDouble{ref: refs.Conditions.Inspired(), chainID: "double_a"} }
func doubleB() offerDouble { return offerDouble{ref: refs.Conditions.Helped(), chainID: "double_b"} }

// attachDoubles subscribes the doubles on surf and records every offer taken.
func (s *CheckPoseTestSuite) attachDoubles(
	surf *surface, taken *[]dnd5eEvents.OfferTakenEvent, doubles ...offerDouble,
) {
	s.Require().NoError(subscribeDoubles(s.ctx, surf, taken, doubles...))
}

// subscribeDoubles is [CheckPoseTestSuite.attachDoubles] for a test that is
// not that suite.
func subscribeDoubles(
	ctx context.Context, surf *surface, taken *[]dnd5eEvents.OfferTakenEvent, doubles ...offerDouble,
) error {
	for _, d := range doubles {
		_, err := dnd5eEvents.PostCheckRollOfferChain.On(surf).SubscribeWithChain(ctx,
			func(
				_ context.Context, event *dnd5eEvents.PostCheckRollOfferEvent,
				c chain.Chain[*dnd5eEvents.PostCheckRollOfferEvent],
			) (chain.Chain[*dnd5eEvents.PostCheckRollOfferEvent], error) {
				if event.CheckerID != d.audience() {
					return c, nil
				}
				err := c.Add(combat.StageConditions, d.chainID, func(
					_ context.Context, e *dnd5eEvents.PostCheckRollOfferEvent,
				) (*dnd5eEvents.PostCheckRollOfferEvent, error) {
					e.Offers = append(e.Offers, dnd5eEvents.Offer{
						Ref: d.ref, Name: d.chainID, Audience: d.audience(), Die: "1d4", SourceID: "source-" + d.chainID,
					})
					return e, nil
				})
				return c, err
			})
		if err != nil {
			return err
		}
	}
	_, err := dnd5eEvents.OfferTakenTopic.On(surf).Subscribe(ctx,
		func(_ context.Context, e dnd5eEvents.OfferTakenEvent) error {
			*taken = append(*taken, e)
			return nil
		})

	return err
}

// faces rolls each die it is asked for from a fixed list, in order.
type faces struct{ next []int }

func (f *faces) Roll(_ context.Context, _ int) (int, error) {
	face := f.next[0]
	f.next = f.next[1:]
	return face, nil
}

func (f *faces) RollN(_ context.Context, _, _ int) ([]int, error) { return nil, nil }

// posedBy rolls the d20 (a 3; the checker's +3 makes 6 against DC 10) with the
// doubles on the table, in the order given.
func (s *CheckPoseTestSuite) posedBy(doubles ...offerDouble) (*Pause, *CheckOutput) {
	var taken []dnd5eEvents.OfferTakenEvent
	surf := newSurface(events.NewEventBus())
	s.attachDoubles(surf, &taken, doubles...)
	out, err := makeCheckOn(s.ctx, &CheckInput{Game: rulebookGame(),
		Character:  s.checker(),
		Approaches: []encounter.CheckApproach{route(skills.Perception, 10)},
		Roller:     s.roller,
	}, surf)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	return out.Posed, out
}

// answer resumes pause with the doubles subscribed again on a fresh bus, the way
// the host reloads the checker's conditions, and returns what was spent.
func (s *CheckPoseTestSuite) answer(
	pause Pause, answer Answer, face int, doubles ...offerDouble,
) (*CheckOutput, []dnd5eEvents.OfferTakenEvent) {
	var taken []dnd5eEvents.OfferTakenEvent
	surf := newSurface(events.NewEventBus())
	s.attachDoubles(surf, &taken, doubles...)
	out, err := resumeCheckOn(s.ctx, &CheckResumeInput{Game: rulebookGame(),
		Pause: pause, Answer: answer, Character: s.checker(), Roller: &faces{next: []int{face}},
	}, surf)
	s.Require().NoError(err)
	return out, taken
}

func (s *CheckPoseTestSuite) TestAPassingFirstDieLeavesTheSecondUnasked() {
	posed, _ := s.posedBy(doubleA(), doubleB())

	out, taken := s.answer(*posed, Take(""), 4, doubleA(), doubleB())

	s.Nil(out.Posed, "6+4=10 meets DC 10, so nothing more is asked")
	s.Require().NotNil(out.Result)
	s.True(out.Result.Success)
	s.Require().Len(taken, 1)
	s.Equal(doubleA().ref.String(), taken[0].Ref.String())
}

func (s *CheckPoseTestSuite) TestAFailingFirstDieAsksTheSecond() {
	posed, _ := s.posedBy(doubleA(), doubleB())

	out, taken := s.answer(*posed, Take(""), 2, doubleA(), doubleB())

	s.Nil(out.Result, "6+2=8 misses DC 10, so the verdict waits")
	s.Require().NotNil(out.Posed)
	s.Equal(doubleB().ref.String(), out.Posed.Ask.Offer.Ref.String())
	s.Equal(8, out.Posed.Ask.Total, "the second question is against the total so far")
	s.Require().Len(out.Posed.Ask.Calculation.Components, 3, "d20, modifier and the first die")
	s.Require().Len(taken, 1, "only the first die was spent")
}

func (s *CheckPoseTestSuite) TestADeclinedFirstDieAsksTheSecond() {
	posed, _ := s.posedBy(doubleA(), doubleB())

	out, taken := s.answer(*posed, Decline(), 0, doubleA(), doubleB())

	s.Nil(out.Result)
	s.Require().NotNil(out.Posed)
	s.Equal(doubleB().ref.String(), out.Posed.Ask.Offer.Ref.String())
	s.Equal(6, out.Posed.Ask.Total, "nothing was added")
	s.Empty(taken)
}

func (s *CheckPoseTestSuite) TestBothDeclinedLandsThePlainRoll() {
	posed, _ := s.posedBy(doubleA(), doubleB())
	second, _ := s.answer(*posed, Decline(), 0, doubleA(), doubleB())
	s.Require().NotNil(second.Posed)

	out, taken := s.answer(*second.Posed, Decline(), 0, doubleA(), doubleB())

	s.Nil(out.Posed)
	s.Require().NotNil(out.Result)
	s.Equal(6, out.Result.Total)
	s.False(out.Result.Success)
	s.Require().Len(out.Calculation.Components, 2, "no die joined the roll")
	s.Empty(taken)
}

func (s *CheckPoseTestSuite) TestOffersAreAskedInTheOrderTheyWereGathered() {
	posed, _ := s.posedBy(doubleB(), doubleA())
	s.Equal(doubleB().ref.String(), posed.Ask.Offer.Ref.String(), "B was gathered first")

	second, _ := s.answer(*posed, Decline(), 0, doubleB(), doubleA())

	s.Require().NotNil(second.Posed)
	s.Equal(doubleA().ref.String(), second.Posed.Ask.Offer.Ref.String(), "then A")
}

// TestOneOfferFreezesToTheBytesItAlwaysDid pins the single-offer pause to the
// bytes recorded before several offers were possible.
func (s *CheckPoseTestSuite) TestOneOfferFreezesToTheBytesItAlwaysDid() {
	out, err := s.check(s.checker(s.guided()))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)

	// The bytes are the recorded ones but for the header's version, which
	// status offers raised from 4 to 5, and pausing status saves to 6.
	s.Contains(string(out.Posed.Frozen), `"v":8,`)
	asWritten := strings.Replace(string(out.Posed.Frozen), `"v":8,`, `"v":4,`, 1)
	sum := sha256.Sum256([]byte(asWritten))
	s.Equal(singleOfferFrozenDigest, hex.EncodeToString(sum[:]))
	s.NotContains(string(out.Posed.Frozen), "remaining")
}

// TestAReloadBetweenTheQuestionsChangesNothing reads the second pause back
// from bytes alone and finishes as the same answers do without the reload.
func (s *CheckPoseTestSuite) TestAReloadBetweenTheQuestionsChangesNothing() {
	posed, _ := s.posedBy(doubleA(), doubleB())
	second, _ := s.answer(*posed, Take(""), 2, doubleA(), doubleB())
	s.Require().NotNil(second.Posed)

	raw, err := json.Marshal(second.Posed)
	s.Require().NoError(err)
	var reloaded Pause
	s.Require().NoError(json.Unmarshal(raw, &reloaded))

	direct, _ := s.answer(*second.Posed, Take(""), 3, doubleA(), doubleB())
	viaBytes, _ := s.answer(reloaded, Take(""), 3, doubleA(), doubleB())

	s.Require().NotNil(direct.Result)
	s.True(direct.Result.Success, "6+2+3=11")
	s.Equal(direct.Result, viaBytes.Result)
	s.Equal(direct.Calculation, viaBytes.Calculation)
}
