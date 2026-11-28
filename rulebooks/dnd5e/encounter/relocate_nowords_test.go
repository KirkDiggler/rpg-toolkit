// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// relocate_nowords_test.go pins A RELOCATION THAT TELLS NO WORDS (rpg-project#989,
// slice 6c2): the words are optional now, because a caller may show them
// itself ([encounter.Encounter.Show]). It was the relocation's refusal
// "the cause tells the member nothing" until then.

// TestARelocationNeedNotTellWords: with no words the relocation succeeds, the
// mover's own entry has from, to, the cause and end `both` and NO words key,
// and every onlooker's entry is what it is with words. With words the mover's
// entry is the one TestEachEndIsToldOnlyWhatItSaw expects.
func (s *RelocateSuite) TestARelocationNeedNotTellWords() {
	to := cellAt(26, 5)
	silent := encounter.RelocationCause{Ref: relCause.Ref}

	quiet, spoken := s.party(), s.party()
	_, err := quiet.Relocate(&encounter.RelocateInput{Moves: []encounter.Relocation{{Member: relAlice, To: to}}, Cause: silent})
	s.Require().NoError(err, "no words is no refusal")
	_, err = spoken.Relocate(&encounter.RelocateInput{Moves: []encounter.Relocation{{Member: relAlice, To: to}}, Cause: relCause})
	s.Require().NoError(err)
	s.Equal(to, s.where(quiet, relAlice))

	alice := s.relocated(quiet, relAlice)
	s.Require().Len(alice, 1)
	s.Equal(encounter.RelocatedBoth, alice[0]["end"])
	s.NotNil(alice[0]["from"])
	s.NotNil(alice[0]["to"])
	s.Equal(relCause.Ref.String(), alice[0]["cause"])
	s.NotContains(alice[0], "words", "nothing to tell, so no key")

	// WITH WORDS the mover's entry is what it was: the same entry, plus the words.
	told := s.relocated(spoken, relAlice)
	s.Require().Len(told, 1)
	s.Equal(relCause.Words, told[0]["words"])
	delete(told[0], "words")
	s.Equal(told[0], alice[0], "the same entry but for the words")

	for _, onlooker := range []encounter.MemberID{relBob, relCarol, relDan} {
		s.Equal(s.relocated(spoken, onlooker), s.relocated(quiet, onlooker), "%s is told what she is told with words", onlooker)
	}
}
