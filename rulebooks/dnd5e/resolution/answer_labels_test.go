// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// keptBy is the names of the sources that granted and imposed the mode o's
// d20 was kept by.
func (s *StrikeCourierTestSuite) keptBy(o StrikeOutcome) (granted, imposed []string) {
	s.Require().NotNil(o.Calculation)
	for _, c := range o.Calculation.Components {
		if c.Dice == nil || c.Dice.Keep == nil {
			continue
		}
		for _, src := range c.Dice.Keep.Granted {
			granted = append(granted, src.Name)
		}
		for _, src := range c.Dice.Keep.Imposed {
			imposed = append(imposed, src.Name)
		}
	}
	return granted, imposed
}

// TestProneNamesEachCaseOnTheRollItTouches: prone's three answers each
// show their own words on the attack roll they change, not the status's
// title: the prone attacker's disadvantage, the advantage of standing over
// a prone target, and the disadvantage of shooting at one from beyond 5
// feet.
func (s *StrikeCourierTestSuite) TestProneNamesEachCaseOnTheRollItTouches() {
	prone := []status.Data{{ID: "prone"}}

	s.roll(16, 4, 1)
	o, _ := s.strikeAt(s.strike(), s.three(prone, nil, nil)...)
	_, imposed := s.keptBy(o)
	s.Equal([]string{"Prone attacker"}, imposed)

	s.roll(4, 16, 1)
	o, _ = s.strikeAt(s.strike(), s.three(nil, prone, nil)...)
	granted, _ := s.keptBy(o)
	s.Equal([]string{"Prone target within 5 feet"}, granted)

	s.at[allyID] = spatial.Position{X: 1, Y: 3}
	in := s.strike()
	in.Definition = javelin()
	s.roll(4, 16)
	o, _ = s.strikeAt(in, s.three(nil, prone, nil)...)
	_, imposed = s.keptBy(o)
	s.Equal([]string{"Prone target beyond 5 feet"}, imposed)
}

// TestRecklessNamesBothWays: reckless attack shows its own words on the
// reckless swing and the target's on a swing at the reckless.
func (s *StrikeCourierTestSuite) TestRecklessNamesBothWays() {
	reckless := []status.Data{{ID: "reckless_attack"}}

	s.roll(4, 16, 1)
	o, _ := s.strikeAt(s.strike(), s.three(reckless, nil, nil)...)
	granted, _ := s.keptBy(o)
	s.Equal([]string{"Reckless Attack"}, granted)

	s.roll(4, 16, 1)
	o, _ = s.strikeAt(s.strike(), s.three(nil, reckless, nil)...)
	granted, _ = s.keptBy(o)
	s.Equal([]string{"Target is reckless"}, granted)
}

// TestPackTacticsNamesItsCase: pack tactics' advantage, with the hero's
// packmate the cleric moved beside the struck ally, shows its own words.
func (s *StrikeCourierTestSuite) TestPackTacticsNamesItsCase() {
	s.pack = true
	s.at[courierClericID] = spatial.Position{X: 1, Y: 3}
	s.roll(4, 16, 1)
	o, _ := s.strikeAt(s.strike(), s.three([]status.Data{{ID: "pack_tactics"}}, nil, nil)...)
	granted, _ := s.keptBy(o)
	s.Equal([]string{"Pack Tactics - ally adjacent to target"}, granted)
}

// TestAVulnerabilityIsAMonsterTraitNamedByItsCase: the ally's damage
// vulnerability to piercing doubles the dagger; the line that doubles it
// is named "Vulnerability", its category monster_trait, as the old trait
// condition's was.
func (s *StrikeCourierTestSuite) TestAVulnerabilityIsAMonsterTraitNamedByItsCase() {
	vulnerable := []status.Data{{ID: "vulnerability", With: map[string]any{"type": string(damage.Piercing)}}}
	s.roll(15, 3)
	o, _ := s.strikeAt(s.strike(), s.three(nil, vulnerable, nil)...)
	s.Equal(12, o.Damage, "3 and Dexterity's 3, doubled")
	var found []dnd5eEvents.DamageComponent
	for _, c := range o.DamageComponents {
		if c.Roll.Source.Ref != nil && c.Roll.Source.Ref.ID == "vulnerability" {
			found = append(found, c)
		}
	}
	s.Require().NotEmpty(found, "the doubling is a line of its own")
	for _, c := range found {
		s.Equal("Vulnerability", c.Roll.Source.Name)
		s.Equal(dnd5eEvents.DamageSourceMonsterTrait, c.Source)
	}
}
