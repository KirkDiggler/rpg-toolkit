// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_bench_test.go ports the effects bench's examples onto the real
// courier: each scene raises the bench's events through a courierProbe and
// asserts what the bench printed. Scenes that need a door this task does not
// build (a strike's damage, a cast) raise the event the door will raise.
// Counterspell, warding bond and wild shape are ported with their doors.

type CourierBenchTestSuite struct {
	suite.Suite
	scene *CourierTestSuite
}

func TestCourierBenchSuite(t *testing.T) {
	suite.Run(t, new(CourierBenchTestSuite))
}

func (s *CourierBenchTestSuite) SetupTest() {
	s.scene = &CourierTestSuite{}
	s.scene.SetT(s.T())
	s.scene.SetupTest()
}

// raise raises e at holder with parts, over cast, rolling rolls.
func (s *CourierBenchTestSuite) raise(holder string, e generic.Event, parts map[string][]string, rolls []int,
	cast ...Participant,
) (*Output, *courierProbe, error) {
	probe := &courierProbe{at: courierEvent{Holder: holder, Event: e, Parts: parts}}
	out, err := s.scene.resolveWith(probe, &sequenceRoller{singles: rolls}, cast...)
	return out, probe, err
}

// stopped says whether answers stop what was asked.
func stopped(answers []sourced) bool {
	for _, a := range answers {
		if _, ok := a.Do.(status.Stop); ok {
			return true
		}
	}
	return false
}

// TestGame is Example_game, resolution's half of law 19: the statuses play
// by the game they were saved with, and a game started from a rebalanced
// book plays by the new one.
func (s *CourierBenchTestSuite) TestGame() {
	then := `{"blessed": {"again": "overlap", "effects": [{"on": ["attack"], "do": [{"kind": "bonus", "dice": "1d4"}]}]}}`
	now := `{"blessed": {"again": "overlap", "effects": [{"on": ["attack"], "do": [{"kind": "bonus", "dice": "1d6"}]}]}}`
	attack := generic.Event{Subject: status.Attack}
	for _, scene := range []struct{ site, dice string }{{then, "1d4"}, {now, "1d6"}} {
		s.scene.game = s.scene.gameOf(scene.site)
		_, probe, err := s.raise(heroID, attack, nil, nil, s.scene.member(heroID, status.Data{ID: "blessed"}))
		s.Require().NoError(err)
		s.Require().Len(probe.heard.Answers, 1)
		s.Equal(scene.dice, probe.heard.Answers[0].Do.(status.Bonus).Dice)
	}
}

// othersSite is Example_others' book, as the courier's game.
const othersSite = `{
  "antidote giver": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "apply", "status": "antidote", "to": "targets"}]}]},
  "sanctuary giver": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "apply", "status": "sanctuary", "to": "targets"}]}]},
  "lit": {"again": "replace", "resources": {"turns": {"max": 2, "start": 2}}, "ends_when_empty": ["turns"], "ends": [{"on": ["attacked"]}], "effects": [
    {"on": ["attacked"], "do": [{"kind": "mode", "toward": "advantage"}]},
    {"on": ["other_turn_end"], "when": [{"whose": ["$giver"]}], "drain": {"turns": 1}}]},
  "poisoned": {"again": "replace", "ends": [{"on": ["given"], "when": [{"status": ["antidote"]}]}], "effects": [
    {"on": ["attack", "check"], "do": [{"kind": "mode", "toward": "disadvantage"}]}]},
  "antidote": {"again": "replace", "ends": [{"on": ["turn_end"]}]},
  "sanctuary": {"again": "replace"},
  "immune": {"again": "replace", "effects": [
    {"on": ["given"], "when": [{"status": ["sanctuary"]}], "do": [{"kind": "cancel"}]}]}
}`

// TestOthers is Example_others: guiding bolt's glow counts the CASTER's
// turn ends; poisoned ends when its holder is given an antidote; immune
// stops a sanctuary as it is given.
func (s *CourierBenchTestSuite) TestOthers() {
	s.scene.game = s.scene.gameOf(othersSite)
	lit := status.Data{ID: "lit", With: map[string]any{status.GiverHole: courierClericID}, Have: map[string]int{"turns": 2}}
	turnEnd := func(whose string) generic.Event {
		return generic.Event{Subject: status.OtherTurnEnd, Facts: generic.Facts{status.FacetWhose: generic.Value(whose)}}
	}

	_, probe, err := s.raise(heroID, turnEnd(allyID), nil, nil, s.scene.member(heroID, lit))
	s.Require().NoError(err)
	s.Equal(2, probe.courier.heldBy(heroID)[0].Resources["turns"].Have, "the rogue's turn end counts nothing")
	_, probe, err = s.raise(heroID, turnEnd(courierClericID), nil, nil, s.scene.member(heroID, lit))
	s.Require().NoError(err)
	s.Equal(1, probe.courier.heldBy(heroID)[0].Resources["turns"].Have, "the cleric's turn end counts")
	lit.Have = map[string]int{"turns": 1}
	out, probe, err := s.raise(heroID, turnEnd(courierClericID), nil, nil, s.scene.member(heroID, lit))
	s.Require().NoError(err)
	s.Empty(probe.courier.heldBy(heroID), "the glow is gone after the cleric's second turn end")
	s.Equal([][3]string{{heroID, status.RefOf("lit").String(), "emptied"}}, endedReasons(out))

	cast := generic.Event{Subject: status.Doused}
	targets := map[string][]string{"targets": {allyID}}
	healer := func(gives string) Participant {
		return s.scene.member(courierClericID, status.Data{ID: gives + " giver"})
	}
	out, probe, err = s.raise(courierClericID, cast, targets, nil, healer("antidote"), s.scene.member(allyID, status.Data{ID: "poisoned"}))
	s.Require().NoError(err)
	s.Equal([]string{"antidote"}, heldNames(probe.courier.heldBy(allyID)))
	s.Equal([][3]string{{allyID, status.RefOf("poisoned").String(), "rule"}}, endedReasons(out))

	_, probe, err = s.raise(courierClericID, cast, targets, nil, healer("sanctuary"), s.scene.member(allyID, status.Data{ID: "immune"}))
	s.Require().NoError(err)
	s.Equal([]string{"immune"}, heldNames(probe.courier.heldBy(allyID)))
	s.Equal([]givenRecord{{Holder: allyID, Status: "sanctuary", Giver: courierClericID, Stopped: true}}, probe.courier.given)
}

// leftoverSite is Example_leftover's heroism and concentration, given under
// one link.
const leftoverSite = `{
  "heroism": {"again": "replace", "effects": [
    {"on": ["doused"], "do": [
      {"kind": "apply", "status": "heroic", "to": "targets", "link": "L"},
      {"kind": "apply", "status": "concentrating", "to": "holder", "link": "L"}]}]},
  "heroic": {"again": "replace", "resources": {"courage": {"max": 5, "start": 5}}, "ends_when_empty": ["courage"], "effects": [
    {"on": ["hurt"], "drain": {"courage": "damage"}}]},
  "concentrating": {"again": "replace", "ends": [
      {"on": ["save_result"], "when": [{"for": ["concentration"], "save": ["failed"]}]},
      {"on": ["link_ended"], "when": [{"left": ["0"]}]}],
    "effects": [
      {"on": ["hurt"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "dc_from": "damage", "dc_half": true, "for": "concentration"}]},
      {"on": ["ends"], "when": [{"reason": ["rule"]}], "do": [{"kind": "end", "link": "L", "to": "everyone"}]}]}
}`

// TestLeftover is Example_leftover up to its damage lines (those wait for
// the blow's door): endings carry their reasons, the last one holding a
// giving ends it, and the concentration DC is 10 or half the damage.
func (s *CourierBenchTestSuite) TestLeftover() {
	s.scene.game = s.scene.gameOf(leftoverSite)
	hurt := func(damage int) generic.Event {
		return generic.Event{Subject: status.Hurt, Numbers: map[string]int{statusNumberDamage: damage}}
	}
	heroic := status.Data{ID: "heroic", Link: "L", Have: map[string]int{"courage": 5}}
	concentrating := status.Data{ID: "concentrating", Link: "L"}
	bard := courierClericID

	_, probe, err := s.raise(bard, generic.Event{Subject: status.Doused}, map[string][]string{"targets": {heroID, allyID}}, nil,
		s.scene.member(bard, status.Data{ID: "heroism"}), s.scene.member(heroID), s.scene.member(allyID))
	s.Require().NoError(err)
	s.Equal([]string{"heroism", "concentrating"}, heldNames(probe.courier.heldBy(bard)))
	s.Equal([]string{"heroic"}, heldNames(probe.courier.heldBy(heroID)))
	s.Equal([]string{"heroic"}, heldNames(probe.courier.heldBy(allyID)))

	out, probe, err := s.raise(heroID, hurt(6), nil, nil,
		s.scene.member(bard, status.Data{ID: "heroism"}, concentrating), s.scene.member(heroID, heroic), s.scene.member(allyID, heroic))
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, status.RefOf("heroic").String(), "emptied"}}, endedReasons(out))
	s.Equal([]string{"heroism", "concentrating"}, heldNames(probe.courier.heldBy(bard)))

	out, probe, err = s.raise(allyID, hurt(6), nil, nil,
		s.scene.member(bard, status.Data{ID: "heroism"}, concentrating), s.scene.member(heroID), s.scene.member(allyID, heroic))
	s.Require().NoError(err)
	s.Equal([][3]string{
		{allyID, status.RefOf("heroic").String(), "emptied"},
		{bard, status.RefOf("concentrating").String(), "rule"},
	}, endedReasons(out), "the last one leaves")
	s.Equal([]string{"heroism"}, heldNames(probe.courier.heldBy(bard)))

	// The bench's 12 is the whole save; the barbarian sheet adds CON +2 and
	// its proficiency +2 to the die, so a 10 rolls 14.
	bardHolds := s.scene.member(bard, status.Data{ID: "heroism"}, concentrating)
	_, probe, err = s.raise(bard, hurt(8), nil, []int{6}, bardHolds, s.scene.member(heroID, heroic))
	s.Require().NoError(err)
	s.Equal([]string{"heroism", "concentrating"}, heldNames(probe.courier.heldBy(bard)), "10 against 10 holds")

	out, probe, err = s.raise(bard, hurt(30), nil, []int{10}, bardHolds, s.scene.member(heroID, heroic))
	s.Require().NoError(err)
	s.Equal([][3]string{
		{bard, status.RefOf("concentrating").String(), "rule"},
		{heroID, status.RefOf("heroic").String(), "ended"},
	}, endedReasons(out), "14 against 15 fails, and the giving ends everywhere")
	s.Empty(probe.courier.heldBy(heroID))
}

// liveSite is Example_live's rage, read at the firing.
const liveSite = `{
  "rage": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "bonus", "by": {"number": "barbarian_level", "amount": {"1": 2, "9": 3, "16": 4}}}]}]},
  "sneak attack": {"again": "replace", "effects": [
    {"on": ["damage"], "do": [{"kind": "bonus", "by": {"number": "rogue_level", "dice": {"1": "1d6", "3": "2d6", "5": "3d6"}}}]}]}
}`

// TestLive is Example_live: numbers are read from the sheet as the status
// fires, and a number the sheet does not have refuses the firing, naming
// it.
func (s *CourierBenchTestSuite) TestLive() {
	s.scene.game = s.scene.gameOf(liveSite)
	damage := generic.Event{Subject: status.Damage}

	_, probe, err := s.raise(heroID, damage, nil, nil, s.scene.member(heroID, status.Data{ID: "rage"}))
	s.Require().NoError(err)
	s.Require().Len(probe.heard.Answers, 1)
	s.Equal(2, probe.heard.Answers[0].Do.(status.Bonus).Amount, "a level 1 barbarian rages for +2")

	_, _, err = s.raise(heroID, damage, nil, nil, s.scene.member(heroID, status.Data{ID: "sneak attack"}))
	s.Require().Error(err, "the barbarian's sheet has no rogue level")
	s.ErrorContains(err, "rogue_level")
	s.ErrorContains(err, "sneak attack")
}

// wildSite is Example_wild's sanctuary and mirror image.
const wildSite = `{
  "sanctuary": {"again": "replace", "ends": [{"on": ["declares_attack"]}], "effects": [
    {"on": ["attacked"], "do": [{"kind": "save", "to": "attacker", "ability": "wis", "dc": 13, "for": "sanctuary"}]},
    {"on": ["save_result"], "when": [{"for": ["sanctuary"], "save": ["failed"]}], "do": [{"kind": "cancel"}]}]},
  "mirror image": {"again": "replace", "resources": {"images": {"max": 3, "start": 3}}, "ends_when_empty": ["images"], "effects": [
    {"on": ["hit"], "when": [{"images": ["3"]}], "do": [{"kind": "roll", "to": "holder", "against": 6, "for": "mirror image"}]},
    {"on": ["hit"], "when": [{"images": ["2"]}], "do": [{"kind": "roll", "to": "holder", "against": 8, "for": "mirror image"}]},
    {"on": ["hit"], "when": [{"images": ["1"]}], "do": [{"kind": "roll", "to": "holder", "against": 11, "for": "mirror image"}]},
    {"on": ["roll_result"], "when": [{"for": ["mirror image"], "roll": ["passed"]}], "drain": {"images": 1}, "do": [{"kind": "cancel"}]}]}
}`

// TestWild is Example_wild's sanctuary and mirror image: the attacker saves
// or loses the attack, sanctuary ends when its holder declares an attack,
// and a bare d20 against the images left decides whether an image is hit.
func (s *CourierBenchTestSuite) TestWild() {
	s.scene.game = s.scene.gameOf(wildSite)
	priest, goblin := heroID, allyID
	attacked := generic.Event{Subject: status.Attacked}
	byGoblin := map[string][]string{"attacker": {goblin}}
	sanctuary := s.scene.member(priest, status.Data{ID: "sanctuary"})

	// The goblin's WIS is 10: +0.
	_, probe, err := s.raise(priest, attacked, byGoblin, []int{5}, sanctuary, s.scene.member(goblin))
	s.Require().NoError(err)
	s.True(stopped(probe.heard.Answers), "5 against 13: the attack is lost")
	_, probe, err = s.raise(priest, attacked, byGoblin, []int{15}, sanctuary, s.scene.member(goblin))
	s.Require().NoError(err)
	s.False(stopped(probe.heard.Answers), "15 against 13: the attack goes on")

	_, probe, err = s.raise(priest, generic.Event{Subject: status.DeclaresAttack}, nil, nil, sanctuary)
	s.Require().NoError(err)
	s.Empty(probe.courier.heldBy(priest), "the priest attacks, and sanctuary ends")

	illusionist := heroID
	hit := generic.Event{Subject: status.Hit}
	_, probe, err = s.raise(illusionist, hit, nil, []int{9}, s.scene.member(illusionist, status.Data{ID: "mirror image", Have: map[string]int{"images": 3}}))
	s.Require().NoError(err)
	s.True(stopped(probe.heard.Answers), "9 against 6: an image is hit")
	s.Equal(2, probe.courier.heldBy(illusionist)[0].Resources["images"].Have)

	_, probe, err = s.raise(illusionist, hit, nil, []int{7}, s.scene.member(illusionist, status.Data{ID: "mirror image", Have: map[string]int{"images": 2}}))
	s.Require().NoError(err)
	s.False(stopped(probe.heard.Answers), "7 against 8, which three images would have beaten: the illusionist is hit")
}
