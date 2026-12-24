// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// The spells with clocks and markers, ported from rulebooks/dnd5e/conditions
// and asserted at the status level. Every assertion-bearing test function of
// the old conditions' test files is either a suite method in these files
// (named in its doc line as "Ports <old test>") or an entry in this ledger:
// the old test, and why it cannot be asserted at the status level. A suite
// runner (TestXConditionSuite, TestHoldsRefSuite) runs methods and asserts
// nothing of its own, so it has no entry.
//
// Ledger
//
//	| old test | why not here |
//	|---|---|
//	| BladeWard TestTheFactoryRefusesAWardWithNoClock | machinery: the two turn ends are written in the Go value (it cannot hold a hole in a pool's max), so there is no missing or zero clock to refuse. Gap reported. |
//	| BladeWard TestItIsInTheDisplayCatalog | machinery: the old display registry. The Title is asserted by TestTheTitlesAreTheOldDisplayNames. |
//	| TrueStrike TestSomebodyElsesAttackIsUntouched | courier: Attack is fired only at the attacker, so another creature's attack never reaches the caster's status. Asserted instead: the caster hearing OtherAttacked does nothing. |
//	| TrueStrike TestItsSourceIsTheSpell | machinery: the source spell is what the courier records of the giving (the casting's link); a status has no source ref field. |
//	| ViciousMockery TestTheSourceSpellIsDefaultedRatherThanLeftBlank | machinery: as TrueStrike TestItsSourceIsTheSpell. |
//	| ViciousMockery TestTheFactoryRefusesAnUnattributedInsult | courier: the courier fills $giver itself when a status gives another (GiverHole); vicious mockery reads no giver, so a giving without one is not refused here. Gap reported. |
//	| GuidingBolt TestGuidingBoltCasterClockSurvivesReload, its ConditionStateChanged count | courier: publishing a changed pool count is the courier's; the count itself is asserted. |
//	| Sanctuary TestRequiresWardAndCanonicalSource | machinery: the holder is whoever the status is given to, and a status stores no source ref. |
//	| Sanctuary TestTheFactoryTakesTheDCFromConfig | courier: the DC is the number "save_dc" the courier supplies from the giving (C3); Fill's use of it is asserted. |
//	| Sanctuary TestApplyAndRemove | machinery: bus subscription and idempotent Remove. |
//	| SanctuaryImmune TestRequiresRecipientAndOriginatingCaster | machinery: as Sanctuary TestRequiresWardAndCanonicalSource. |
//	| SanctuaryImmune TestSomebodyElsesFightEndingLeavesIt | courier: FightEnd is fired only at the creatures in the fight that ended. |
//	| SanctuaryImmune TestApplyingTwiceIsRefused | machinery: Apply on an instance already on a bus. Again Replace is asserted instead. |
//	| SanctuaryImmune TestEveryTickPublishesPersistedStateChange | courier: the publish is the courier's; the count changing on the holder's own turn end and not on others' is asserted. |
//	| Commanded TestApplyingItTwiceIsRefused | machinery: as SanctuaryImmune TestApplyingTwiceIsRefused. Again Stack is asserted instead. |
//	| Commanded TestEveryRemovalCarriesTheSameAddressItWasAppliedUnder | partly courier: Gone carries the status and its link, asserted; the caster rides in Given, which the courier puts on the removal. |
//	| Commanded TestTheConstructorRefusesACompulsionNobodyCouldObey, its turn_ends case | machinery: the one turn end is written in the Go value; there is no zero count to refuse. The caster and word cases are asserted. |
//	| Commanded TestTheFactoryRefusesEachMissingFieldRatherThanDefaultingIt, its turn_ends case | machinery: as above. |
//	| HoldsRef TestItFindsTheRefAmongOthers | machinery: holds.go reads the old stored blobs. CompelledBy reads the answers instead. |
//	| HoldsRef TestItSaysNoForASheetThatDoesNotHoldIt | machinery: holds.go. |
//	| HoldsRef TestGarbageIsAnErrorRatherThanANo | machinery: holds.go; a corrupt saved status is Game.Load's refusal. |
//	| HoldsRef TestItRefusesToLookForNothing | machinery: holds.go. |
//	| HoldsRef TestDecodeCommandedReturnsTheAnchorAndTheWord | machinery: holds.go's decoder. The same facts through CompelledBy are asserted. |
//	| HoldsRef TestDecodeCommandedKeepsTheWordAlreadyInForce | machinery: holds.go. The first command given winning is asserted through CompelledBy. |
//	| HoldsRef TestDecodeCommandedReportsACorruptBlobBeforeAGoodOne | machinery: holds.go. |
//	| HoldsRef TestDecodeCommandedReportsACorruptBlobAfterAGoodOne | machinery: holds.go. |
//	| HoldsRef TestDecodeCommandedFindsNothingOnASheetWithoutIt | machinery: holds.go. CompelledBy on nothing held is asserted. |
//	| HoldsRef TestDecodeCommandedReportsABlobItCannotRead | machinery: holds.go. |
package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SpellsclocksSuite asserts the spells with clocks and markers at the
// status level: given from a game whose rulebook set is this family, and
// heard, asked, saved and loaded.
type SpellsclocksSuite struct {
	suite.Suite
	game *status.Game
}

func TestSpellsclocksSuite(t *testing.T) { suite.Run(t, new(SpellsclocksSuite)) }

func (s *SpellsclocksSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.SpellsclocksStatuses()})
	s.Require().NoError(err)
	s.game = g
}

// hold is a creature holding the status called id, given with with.
func (s *SpellsclocksSuite) hold(id string, with map[string]any) status.Held {
	return status.Held{given(s.T(), s.game, id, with)}
}

// hear fires subject with f at held.
func (s *SpellsclocksSuite) hear(held status.Held, subject effects.Subject, f facts) ([]status.Do, status.Held, []effects.Gone) {
	return held.Hear(event(subject, f))
}

// reload saves every status held and loads it again from the game.
func (s *SpellsclocksSuite) reload(held status.Held) status.Held {
	var out status.Held
	for _, st := range held {
		data, err := status.ToData(st)
		s.Require().NoError(err)
		loaded, err := s.game.Load(&status.LoadInput{Saved: data})
		s.Require().NoError(err)
		out = append(out, loaded.Status)
	}
	return out
}

// left is how much of resource the one status held has left.
func (s *SpellsclocksSuite) left(held status.Held, resource string) int {
	s.Require().Len(held, 1)
	return held[0].Resources[resource].Have
}

func (s *SpellsclocksSuite) TestTheSetIsSound() {
	s.Empty(s.game.Check())
}

// The names are the old refs, so stored ids and refs line up.
func (s *SpellsclocksSuite) TestTheNamesAreTheOldRefs() {
	var names []string
	for _, st := range status.SpellsclocksStatuses() {
		names = append(names, st.Name)
	}
	s.Equal([]string{
		refs.Conditions.BladeWard().String(),
		refs.Conditions.TrueStrike().String(),
		refs.Conditions.ViciousMockery().String(),
		refs.Conditions.GuidingBolt().String(),
		refs.Conditions.Shillelagh().String(),
		refs.Conditions.Sanctuary().String(),
		refs.Conditions.SanctuaryImmune().String(),
		refs.Conditions.Commanded().String(),
	}, names)
}

// Ports the display-name assertions (Sanctuary and SanctuaryImmune
// TestRoundTripAndDisplay, BladeWard TestItIsInTheDisplayCatalog): the
// titles are the old display names.
func (s *SpellsclocksSuite) TestTheTitlesAreTheOldDisplayNames() {
	titles := map[string]string{}
	for _, st := range status.SpellsclocksStatuses() {
		titles[st.Name] = st.Title
		s.NotEmpty(st.Detail, st.Name)
	}
	s.Equal(map[string]string{
		refs.Conditions.BladeWard().String():       "Blade Ward",
		refs.Conditions.TrueStrike().String():      "True Strike",
		refs.Conditions.ViciousMockery().String():  "Vicious Mockery",
		refs.Conditions.GuidingBolt().String():     "Guiding Bolt",
		refs.Conditions.Shillelagh().String():      "Shillelagh",
		refs.Conditions.Sanctuary().String():       "Sanctuary",
		refs.Conditions.SanctuaryImmune().String(): "Sanctuary Immune",
		refs.Conditions.Commanded().String():       "Commanded",
	}, titles)
}

// Every one ends at the fight's end and on either rest, ByRule, except
// sanctuary, which the old code did not end at the fight's end (its length
// is the cast's).
func (s *SpellsclocksSuite) TestTheFightAndEveryRestEndThem() {
	with := map[string]map[string]any{
		refs.Conditions.TrueStrike().String():  {"target": "goblin-1"},
		refs.Conditions.GuidingBolt().String(): {"giver": "cleric-1"},
		refs.Conditions.Shillelagh().String():  {"slot": "main_hand", "item": "club", "ability": "wis"},
		refs.Conditions.Commanded().String():   {"giver": "cleric-1", "word": "flee"},
	}
	for _, st := range status.SpellsclocksStatuses() {
		ends := []effects.Subject{status.FightEnd, status.ShortRest, status.LongRest}
		if st.Name == refs.Conditions.Sanctuary().String() {
			_, held, gone := s.hear(s.hold(st.Name, nil), status.FightEnd, nil)
			s.Len(held, 1, "the fight's end does not end sanctuary")
			s.Empty(gone)
			ends = ends[1:]
		}
		for _, subject := range ends {
			held := s.hold(st.Name, with[st.Name])
			held[0].Link = "casting#1"
			_, after, gone := s.hear(held, subject, nil)
			s.Empty(after, "%s on %s", st.Name, subject)
			s.Equal([]effects.Gone{{Status: st.Name, Link: "casting#1", Why: effects.ByRule}}, gone, "%s on %s", st.Name, subject)
		}
	}
}
