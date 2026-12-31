// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"cmp"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RowsSuite holds what a moment's rows say about the rulebook's statuses:
// what answered, what the moment did not ask, and what would end.
type RowsSuite struct {
	suite.Suite
	game *status.Game
}

func TestRowsSuite(t *testing.T) { suite.Run(t, new(RowsSuite)) }

func (s *RowsSuite) SetupTest() {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.game = g
}

// holding is one creature holding the status called id, given with with.
func (s *RowsSuite) holding(id string, with map[string]any) status.Held {
	_, held, _ := took(s.T(), nil, given(s.T(), s.game, id, with))
	return held
}

// rowStates is each row as "id state: does to" for the rows' shape at a
// glance.
func rowStates(rows []status.Row) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.ID + " " + string(r.State) + ": " + r.Does
		if r.To != "" {
			out[i] += " " + r.To
		}
	}
	return out
}

// Guiding Bolt on a target an attack goes ahead against: its advantage
// answers the attack, the use it spends does nothing a player sees and has
// no row, and the spending empties it, so it says it ends.
func (s *RowsSuite) TestGuidingBoltSaysItEndsWhenTheAttackGoesAhead() {
	held := s.holding("guiding_bolt", map[string]any{status.GiverHole: "cleric"})
	rows := rowsAt("goblin", held, event(status.Attacked, nil), event(status.AttackProceeds, nil))
	s.Equal([]string{
		"goblin:guiding_bolt#0:advantage applies: advantage to attack rolls against it",
		"goblin:guiding_bolt#0:(ends) applies: ends",
	}, rowStates(rows))
}

// Prone stood over: the advantage applies, and its alternative for an
// attacker beyond 5 feet, refused, has no row; its own attacks'
// disadvantage is not asked by an attack against it.
func (s *RowsSuite) TestProneShowsOnlyTheAlternativeThatApplied() {
	held := s.holding("prone", nil)
	rows := rowsAt("fighter", held, event(status.Attacked, facts{status.FacetWithin5ft: status.Yes}))
	s.Equal([]string{
		"fighter:prone#0:stood over applies: advantage to attack rolls against it",
		"fighter:prone#0:on the floor not bearing: disadvantage to the attack roll",
	}, rowStates(rows))
	s.Equal("The attacker is within 5 feet of the target", rows[0].Why, "an applying row says what it met")
	s.Empty(rows[1].Why, "a row not bearing weighed no when")
}

// Raging on a swing: the damage answers; the advantage on Strength saves
// and checks and the resistance are carried, not asked.
func (s *RowsSuite) TestRagingOnASwingListsWhatItCarries() {
	held := s.holding("raging", map[string]any{status.NumberDamageBonus: 2})
	swing := facts{status.FacetReach: status.Melee, status.FacetWeapon: status.Yes, status.FacetAbility: status.Str}
	rows := rowsAt("barbarian", held, event(status.Attack, swing), event(status.Damage, swing))
	s.Equal([]string{
		"barbarian:raging#0:hits harder applies: +2 to the damage it deals",
		"barbarian:raging#0:strong not bearing: advantage to its ability checks or to its saving throws",
		"barbarian:raging#0:shrugs it off not bearing: half damage to the damage it takes",
	}, rowStates(rows))
}

// Exhaustion on a speed question says what it does to the speed in words:
// halved from the second level, and also 0 from the fifth. A scale names
// what it scales ([Scale]'s words say "speed"), so the row adds no "to its
// speed" after it: "speed halved", read aloud, is the sentence.
func (s *RowsSuite) TestExhaustionSaysWhatItDoesToSpeed() {
	for level, want := range map[int][]string{
		2: {"fighter:exhaustion#0:slowed applies: speed halved"},
		5: {"fighter:exhaustion#0:slowed applies: speed halved", "fighter:exhaustion#0:stopped applies: speed 0"},
	} {
		held, err := s.game.LoadHeld([]status.Data{{ID: "exhaustion", Have: map[string]int{status.ExhaustionLevel: level}}})
		s.Require().NoError(err)
		var applying []status.Row
		for _, r := range rowsAt("fighter", held, event(status.Speed, nil)) {
			if r.State == effects.Applies {
				applying = append(applying, r)
			}
		}
		s.Equal(want, rowStates(applying), "level %d", level)
	}
}

// Sanctuary on its holder: declaring an attack ends it.
func (s *RowsSuite) TestSanctuarySaysItEndsWhenItsHolderAttacks() {
	held := s.holding("sanctuary", map[string]any{status.GiverHole: "cleric", status.NumberCasterSaveDC: 13})
	rows := rowsAt("cleric", held, event(status.DeclaresAttack, nil))
	s.Require().NotEmpty(rows)
	last := rows[len(rows)-1]
	s.Equal("cleric:sanctuary#0:(ends)", last.ID)
	s.Equal(effects.Applies, last.State)
	s.Equal("ends", last.Does)
	s.Equal(status.TakesNow, last.Takes)
}

// An offer is a choice the player makes; anything else takes effect now.
func (s *RowsSuite) TestAnOfferIsAChoice() {
	held := status.Held{{Name: "inspired", Effects: []status.Effect{
		{Name: "die", On: []effects.Subject{status.Rolled}, Do: []status.Do{status.Offer{To: "holder", For: "bardic-inspiration"}}},
	}}}
	rows := rowsAt("rogue", held, event(status.Rolled, nil))
	s.Require().Len(rows, 1)
	s.Equal(status.TakesChoice, rows[0].Takes)
	s.Equal("once its d20 is rolled", rows[0].To)
}

// A row names one copy's one answer: by the copy's link, or by where it is
// held when it has none; its detail is the status's own.
func (s *RowsSuite) TestARowNamesItsCopy() {
	held := status.Held{
		{Name: "blessed", Link: "bless#a", Detail: "Adds 1d4.", Effects: []status.Effect{{Name: "bless", On: []effects.Subject{status.Attack}, Do: []status.Do{status.Bonus{Dice: "1d4"}}}}},
		{Name: "blessed", Detail: "Adds 1d4.", Effects: []status.Effect{{Name: "bless", On: []effects.Subject{status.Attack}, Do: []status.Do{status.Bonus{Dice: "1d4"}}}}},
	}
	held[0].Again, held[1].Again = effects.Stack, effects.Stack
	rows := rowsAt("rogue", held, event(status.Attack, nil))
	s.Require().Len(rows, 2)
	s.Equal("rogue:blessed@bless#a:bless", rows[0].ID)
	s.Equal("rogue:blessed#1:bless", rows[1].ID)
	s.Equal("Adds 1d4.", rows[1].Detail)
}

// What names no held status, and a keeper's record, have no rows; nor has
// no input.
func (s *RowsSuite) TestWhatIsNotUnderTheCreatureHasNoRows() {
	s.Nil(status.RulebookGame().Rows(nil))
	s.Empty(status.RulebookGame().Rows(&status.RowsInput{Who: "rogue", Answers: []status.Answer{{Status: "blessed", State: effects.Applies, Do: []status.Do{status.Bonus{Dice: "1d4"}}}},
		Gone: []effects.Gone{{Status: "blessed"}}}))
}

// An applying row says what its when met, to the holder or about it; a
// resource of the status's own says how much is left.
func (s *RowsSuite) TestAnApplyingWhySaysWhatItMet() {
	met := status.Answer{State: effects.Applies, Met: effects.Facts{status.FacetReach: status.Melee, "dice": "2", status.FacetWhose: "cleric"}}
	s.Equal("You have 2 dice left; It is a melee attack", status.WhyInWords(met, ""))
	s.Equal("Grik has 2 dice left; It is a melee attack", status.WhyInWords(met, "Grik"))
	s.Empty(status.WhyInWords(status.Answer{State: effects.Applies}, ""), "an effect with no when met nothing")
	s.Equal("It is fire damage", status.WhyInWords(status.Answer{State: effects.Applies, Met: effects.Facts{status.FacetType: status.Fire}}, ""))
}

// Two unnamed effects of one copy are told apart by their index in
// definition order, whether they answer or do not bear.
func (s *RowsSuite) TestUnnamedEffectsAreNamedByIndex() {
	held := status.Held{{Name: "blessed", Effects: []status.Effect{
		{On: []effects.Subject{status.Attack}, Do: []status.Do{status.Bonus{Dice: "1d4"}}},
		{On: []effects.Subject{status.Attack}, Do: []status.Do{status.Mode{Toward: status.ModeAdvantage}}},
		{On: []effects.Subject{status.Save}, Do: []status.Do{status.Bonus{Dice: "1d4"}}},
	}}}
	s.Equal([]string{
		"rogue:blessed#0:#0 applies: +1d4 to the attack roll",
		"rogue:blessed#0:#1 applies: advantage to the attack roll",
		"rogue:blessed#0:#2 not bearing: +1d4 to its saving throws",
	}, rowStates(rowsAt("rogue", held, event(status.Attack, nil))))
}

// A row not bearing is said with its numbers filled as an answer's are:
// darkvision's 60 feet and raging's damage bonus, given with them; and the
// holder's own numbers, which Rows is handed.
func (s *RowsSuite) TestANotBearingRowFillsItsNumbers() {
	dark := s.holding(status.DarkvisionID, map[string]any{status.NumberFeet: 60})
	s.Equal([]string{"orc:darkvision#0:sees not bearing: sees through darkness for 60 feet when it looks"},
		rowStates(rowsAt("orc", dark, event(status.Attack, nil))))

	raging := s.holding("raging", map[string]any{status.NumberDamageBonus: 2})
	rows := rowsAt("barbarian", raging, event(status.Attack, nil))
	s.Require().NotEmpty(rows)
	s.Contains(rowStates(rows), "barbarian:raging#0:hits harder not bearing: +2 to the damage it deals")

	wise := status.Held{{Name: "wise", Effects: []status.Effect{
		{Name: "insight", On: []effects.Subject{status.Save}, Do: []status.Do{status.Bonus{AmountFrom: "wis_mod"}}},
	}}}
	in := &status.RowsInput{Who: "monk", Held: wise, Asked: []effects.Subject{status.Attack}, Numbers: map[string]int{"wis_mod": 3}}
	s.Equal([]string{"monk:wise#0:insight not bearing: +3 to its saving throws"}, rowStates(status.RulebookGame().Rows(in)))
}

// A number neither the giving nor the holder has is left unsaid, never
// spoken by its name.
func (s *RowsSuite) TestANumberNotKnownIsLeftUnsaid() {
	held := status.Held{{Name: status.DarkvisionID, Effects: []status.Effect{
		{Name: "sees", On: []effects.Subject{status.Sight}, Do: []status.Do{status.SeesThrough{Veil: status.VeilDarkness, FeetFrom: status.NumberFeet}}},
		{Name: "harder", On: []effects.Subject{status.Damage}, Do: []status.Do{status.Bonus{AmountFrom: status.NumberDamageBonus}}},
	}}}
	s.Equal([]string{
		"orc:darkvision#0:sees not bearing: sees through darkness when it looks",
		"orc:darkvision#0:harder not bearing: a bonus to the damage it deals",
	}, rowStates(rowsAt("orc", held, event(status.Attack, nil))))
}

// Every row names who gave its copy, as the sheet does: an answer row and
// the row saying it ends (Guiding Bolt), a row not bearing (Prone), and no
// one for a copy whose giving named nobody.
func (s *RowsSuite) TestEveryRowNamesItsGiver() {
	bolt := rowsAt("goblin", s.holding("guiding_bolt", map[string]any{status.GiverHole: "cleric"}),
		event(status.Attacked, nil), event(status.AttackProceeds, nil))
	s.Require().Len(bolt, 2)
	for _, r := range bolt {
		s.Equal("cleric", r.Giver, r.ID)
	}

	prone := rowsAt("fighter", s.holding("prone", map[string]any{status.GiverHole: "ogre"}),
		event(status.Attacked, facts{status.FacetWithin5ft: status.Yes}))
	s.Require().Len(prone, 2)
	s.Equal(status.NotBearing, prone[1].State)
	for _, r := range prone {
		s.Equal("ogre", r.Giver, r.ID)
	}

	alone := rowsAt("fighter", s.holding("prone", nil), event(status.Attacked, facts{status.FacetWithin5ft: status.Yes}))
	s.Require().NotEmpty(alone)
	s.Empty(alone[0].Giver)
}

// A status that cannot be read has one row: its copy's ID with "(unread)"
// for the effect, depending, its words, and Takes not known, never empty.
func (s *RowsSuite) TestAStatusThatCannotBeReadHasOneRow() {
	why := status.WhyNoLongerKnown("Hexed", "")
	r := status.UnreadRow(&status.UnreadInput{Who: "orc", Status: "hexed", Link: "hex#1", Title: "Hexed", Why: why})
	s.Equal(status.Row{
		ID: "orc:hexed@hex#1:(unread)", Who: "orc", Status: "hexed", Title: "Hexed",
		State: effects.Depends, Takes: status.TakesUnknown, Why: why,
	}, r)
	s.NotEmpty(string(r.Takes))

	unlinked := status.UnreadRow(&status.UnreadInput{Who: "orc", Status: "hexed", At: 2, Why: status.WhyNotGiven("")})
	s.Equal("orc:hexed#2:(unread)", unlinked.ID, "a copy with no link is named by its index")
	s.Equal("hexed", unlinked.Title, "no title is its id")
	s.Equal(status.WhyNotGiven(""), unlinked.Why)

	s.Equal(status.Row{}, status.UnreadRow(nil))
}

// An unread row's ID is a row ID like any other: the same copy read and
// unread differ only in the last part.
func (s *RowsSuite) TestAnUnreadRowNamesItsCopyAsRowsDo() {
	rows := rowsAt("goblin", s.holding("guiding_bolt", map[string]any{status.GiverHole: "cleric"}),
		event(status.Attacked, nil))
	s.Require().NotEmpty(rows)
	unread := status.UnreadRow(&status.UnreadInput{Who: "goblin", Status: "guiding_bolt", At: 0,
		Why: status.WhyCannotRead("Guiding Bolt", "")})
	s.Equal("goblin:guiding_bolt#0:", strings.TrimSuffix(unread.ID, "(unread)"))
	s.True(strings.HasPrefix(rows[0].ID, "goblin:guiding_bolt#0:"))
}

// frozen is a status whose ending decides on a fact a moment may not
// carry: it thaws when its holder takes fire damage.
var frozen = status.Status{
	Name: "frozen", Title: "Frozen", Again: effects.Replace,
	Ends: []effects.Ending{
		{On: []effects.Subject{status.LongRest}, Why: status.ReasonRested},
		{Name: "thaws", On: []effects.Subject{status.Damaged}, When: []effects.When{{status.FacetType: {"fire"}}}},
	},
	Effects: []status.Effect{{Name: "stiff", On: []effects.Subject{status.Can}, Do: []status.Do{status.Cannot{What: []effects.Value{"move"}}}}},
}

// An ending that cannot be decided, because the moment did not say the
// damage's type, is a row of its own: it may end, now, and the row says
// on what. It is never dropped.
func (s *RowsSuite) TestAnEndingThatDependsSaysItMayEnd() {
	g, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), frozen)})
	s.Require().NoError(err)
	_, held, _ := took(s.T(), nil, given(s.T(), g, "frozen", nil))
	rows := rowsAt("goblin", held, event(status.Damaged, nil))
	s.Equal([]string{
		"goblin:frozen#0:(may end:thaws) depends: may end to the damage it takes",
		"goblin:frozen#0:stiff not bearing: cannot move to what it can do",
	}, rowStates(rows))
	s.Equal(status.TakesNow, rows[0].Takes)
	s.Equal("Depends on the type of damage", rows[0].Why)

	rows = rowsAt("goblin", held, event(status.Damaged, facts{status.FacetType: "cold"}))
	s.Equal([]string{"goblin:frozen#0:stiff not bearing: cannot move to what it can do"}, rowStates(rows),
		"a fact that decides it leaves no ending row")
}

// TestAnUntitledStatusIsNamedInWords: a held status with no title is shown
// in words made from its id ("giant_grip" is "Giant Grip", "well-fed" is
// "Well Fed"); a title is shown as written; one not held is named the same
// way.
func (s *RowsSuite) TestAnUntitledStatusIsNamedInWords() {
	held := status.Held{{Name: "giant_grip"}, {Name: "well-fed"}, {Name: "raging", Title: "Raging"}}
	s.Equal("Giant Grip", status.TitleOf(held, "giant_grip"))
	s.Equal("Well Fed", status.TitleOf(held, "well-fed"))
	s.Equal("Raging", status.TitleOf(held, "raging"))
	s.Equal("Not Held", status.TitleOf(held, "not_held"))
	s.Equal("Giant Grip", status.NameOf("giant_grip"))
	s.Equal("Élan Vital", status.NameOf("élan_vital"), "the first letter, not the first byte")
}

// TestAStatusNotHeldIsNamedByTheRulebookFirst: a status not held is shown
// by the rulebook's own title when the rulebook has it ("inspired" is
// "Bardic Inspiration"), and in words only when it has none; a held copy's
// title still wins. Every rulebook status is asked.
func (s *RowsSuite) TestAStatusNotHeldIsNamedByTheRulebookFirst() {
	s.Equal("Bardic Inspiration", status.TitleOf(nil, "inspired"))
	s.Equal("Guidance", status.TitleOf(status.Held{{Name: "raging"}}, "guided"))
	s.Equal("Kept", status.TitleOf(status.Held{{Name: "inspired", Title: "Kept"}}, "inspired"))
	for _, st := range status.Rulebook() {
		s.Equal(cmp.Or(st.Title, status.NameOf(st.Name)), status.TitleOf(nil, st.Name), st.Name)
	}
}

// TestACopyTitledByItsIDIsNamedInWords: a copy whose title is its own id
// (an inert copy that saved no title is titled so) is untitled to a
// player: the rulebook's title when it has one, else its id in words.
func (s *RowsSuite) TestACopyTitledByItsIDIsNamedInWords() {
	s.Equal("Nowhere Gone", status.TitleOf(status.Held{{Name: "nowhere_gone", Title: "nowhere_gone"}}, "nowhere_gone"))
	s.Equal("Dodging", status.TitleOf(status.Held{{Name: "dodging", Title: "dodging"}}, "dodging"))
}

// TestEveryIDARefAcceptsIsNamedInValidText: every letter or digit
// core.Ref accepts in an id, first in a word and inside it, is named in
// valid UTF-8 by NameOf, its first letter capitalized as a title.
func TestEveryIDARefAcceptsIsNamedInValidText(t *testing.T) {
	swept := 0
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			continue
		}
		id := string(r) + "x_" + string(r) + "-" + string(r)
		if _, err := core.NewRef(core.RefInput{Module: "world", Type: "statuses", ID: core.ID(id)}); err != nil {
			continue
		}
		swept++
		name := status.NameOf(id)
		if !utf8.ValidString(name) {
			t.Fatalf("NameOf(%q) = %q, not valid UTF-8", id, name)
		}
		if first, _ := utf8.DecodeRuneInString(name); first != unicode.ToTitle(r) {
			t.Fatalf("NameOf(%q) = %q, first letter not %q", id, name, unicode.ToTitle(r))
		}
	}
	if swept < 100000 {
		t.Fatalf("swept %d ids, want every letter and digit", swept)
	}
}
