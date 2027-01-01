// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// LevelUpSuite covers the write half of taking a level.
//
// The assertions split three ways, and keeping them apart is the point: what
// the REPOSITORY holds afterwards (the durable claim), what the verb REPORTED
// (the account the host renders), and what it REFUSED. A suite that only
// checked the report would pass with a verb that never saved — the flaw a
// mutant found in every fake in this package once already.
type LevelUpSuite struct {
	suite.Suite
}

func TestLevelUpSuite(t *testing.T) {
	suite.Run(t, new(LevelUpSuite))
}

// bardTakesHealingWord is the level-2 submission this suite's happy path uses:
// the one option the bard's own view of the row still offers.
func bardTakesHealingWord() []session.LevelChoiceSubmission {
	return []session.LevelChoiceSubmission{{
		ChoiceID:   "bard-spells-2",
		Selections: []string{spellRef(spells.HealingWord)},
	}}
}

// TestABardTakesTheLevelAndTheSheetHoldsIt is the durable claim.
//
// The report is checked second and the STORED sheet first, because the report
// is what a verb that forgot to save would still produce.
func (s *LevelUpSuite) TestABardTakesTheLevelAndTheSheetHoldsIt() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingBard("belwyn"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "belwyn",
		HitPointMethod: session.HitPointsAverage,
		Choices:        bardTakesHealingWord(),
	})
	s.Require().NoError(err)

	stored := characters.byID["belwyn"]
	s.Equal(2, stored.Level, "the stored sheet is level 2")
	s.Len(stored.Levels, 2, "and its record says so in its own words")
	s.Contains(stored.KnownSpells, spellRef(spells.HealingWord))
	s.Len(stored.KnownSpells, 5, "four known before, one learned here")

	s.Equal([]string{"character:belwyn"}, out.Saved.Written)
	s.Empty(out.Saved.Failed)
	s.Equal(2, out.Gained.CharacterLevel)
	s.Equal(2, out.Gained.ClassLevel)
	s.Equal(refs.Classes.Bard().String(), out.Gained.Class,
		"the write says which class took the level, for a host that never read")
	s.Equal("Bard", out.Gained.ClassName)
}

// TestABardTakingLevelTwoIsAJackOfAllTrades traces Jack of All Trades
// (rulebook v0.346.0, rpg-toolkit#3305: half the proficiency bonus on every
// ability check made without proficiency, and on initiative) from the level
// the session writes to the numbers the session reads of the stored sheet:
// the passive Perception the encounter hears with, and the initiative
// modifiers the roll takes. Belwyn (WIS 12, untrained in Perception,
// proficiency 2) reads 11 at level 1 and 12 at level 2; her initiative gains
// a +1 from the feature's status. Mutant (run by hand): the stored sheet's
// jack_of_all_trades status dropped before the second read, which reads 11
// and Dexterity alone.
func (s *LevelUpSuite) TestABardTakingLevelTwoIsAJackOfAllTrades() {
	ctx := context.Background()
	mgr, characters := advancementManager(s.T(), testDice{}, advancingBard("belwyn"))
	passive, initiative, err := session.CharacterReadsForTest(ctx, characters.byID["belwyn"])
	s.Require().NoError(err)
	s.Equal(11, passive, "level 1: 10 plus WIS 1, untrained")
	s.Equal([]string{"Dexterity:2"}, initiative, "level 1: her Dexterity alone")

	_, err = mgr.LevelUp(ctx, &session.LevelUpInput{
		Character: "belwyn", HitPointMethod: session.HitPointsAverage, Choices: bardTakesHealingWord(),
	})
	s.Require().NoError(err)

	passive, initiative, err = session.CharacterReadsForTest(ctx, characters.byID["belwyn"])
	s.Require().NoError(err)
	s.Equal(12, passive, "level 2: half her proficiency bonus on an untrained check")
	s.Equal([]string{"Dexterity:2", "Jack of All Trades:1"}, initiative, "level 2: and half on initiative")
}

// TestTheLevelReportsWhichPoolsItMoved pins the account a host renders.
//
// Both rows below are TRANSITIONS from a nonzero maximum, which is what makes
// them discriminating: a fixture whose pools started empty would report 0 → 3
// for a slot it gained and 0 → 3 for a slot it already had, and neither the
// report nor this test could tell those apart.
func (s *LevelUpSuite) TestTheLevelReportsWhichPoolsItMoved() {
	mgr, _ := advancementManager(s.T(), testDice{}, advancingBard("belwyn"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "belwyn",
		HitPointMethod: session.HitPointsAverage,
		Choices:        bardTakesHealingWord(),
	})
	s.Require().NoError(err)

	s.Contains(out.Gained.Resources, session.ResourceMaximumChange{
		Key: string(resources.SpellSlotLevel1), Name: "1st-level Spell Slots", From: 2, To: 3,
	})
	s.Contains(out.Gained.Resources, session.ResourceMaximumChange{
		Key: string(resources.HitDice), Name: "Hit Dice", From: 1, To: 2,
	})
}

// TestAFighterAveragesItsHitDie is the arithmetic the host must never do.
//
// Eight is 6 — half a d10 plus one — plus 2 for Constitution 14. A host that
// supplied a number instead would be holding a game rule; the method names how,
// and the rulebook produces the value.
func (s *LevelUpSuite) TestAFighterAveragesItsHitDie() {
	mgr, _ := advancementManager(s.T(), testDice{}, advancingFighter("ferrin"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "ferrin",
		HitPointMethod: session.HitPointsAverage,
	})
	s.Require().NoError(err)

	s.Equal(8, out.Gained.HitPointGain, "6 for an averaged d10 plus 2 for CON 14")
	s.Contains(out.Gained.Features, refs.Features.ActionSurge().String())
	s.Equal(2, out.Gained.ProficiencyBonus)
}

// TestAFighterRollsThroughTheHostsOwnDice proves the roller reaches the
// rulebook, and that it is the HOST's.
//
// Seven is not a value any average produces for a d10 — the averaged gain is 8
// — so a verb that ignored the method and averaged anyway would fail here, and
// so would one that reached for its own randomness.
func (s *LevelUpSuite) TestAFighterRollsThroughTheHostsOwnDice() {
	mgr, _ := advancementManager(s.T(), &sequenceDice{rolls: []int{5}}, advancingFighter("ferrin"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "ferrin",
		HitPointMethod: session.HitPointsRolled,
	})
	s.Require().NoError(err)

	s.Equal(7, out.Gained.HitPointGain, "the scripted 5 plus 2 for CON 14")
}

// TestASpellTheBardAlreadyKnowsIsRefusedAndNothingIsWritten is the rulebook's
// refusal arriving through this seam's vocabulary.
//
// Bane is on the class's level-2 list and off this bard's own view of it. The
// refusal must name the spell — a player has to know which pick was rejected —
// and the sheet must be exactly as it was, because a level is one act.
func (s *LevelUpSuite) TestASpellTheBardAlreadyKnowsIsRefusedAndNothingIsWritten() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingBard("belwyn"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "belwyn",
		HitPointMethod: session.HitPointsAverage,
		Choices: []session.LevelChoiceSubmission{{
			ChoiceID:   "bard-spells-2",
			Selections: []string{spellRef(spells.Bane)},
		}},
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrBadLevelRequest)
	s.Contains(err.Error(), "bane", "the refusal names the spell that was rejected")
	s.Nil(out)

	s.Zero(characters.saves, "a refused level writes nothing")
	s.Equal(1, characters.byID["belwyn"].Level)
	s.Len(characters.byID["belwyn"].KnownSpells, 4)
}

// TestAChoiceTheLevelNeverAskedIsRefusedHere is the seam's own refusal, made
// before the rulebook is called.
//
// The rulebook refuses this too, and the assertion on the MESSAGE is what
// distinguishes the two: "this level did not ask for choice" is written here
// and nowhere else, while the rulebook's own words name the class and the
// level. Deleting this refusal leaves the call passing and this test failing,
// which is the whole reason to assert on text rather than only on the
// sentinel.
func (s *LevelUpSuite) TestAChoiceTheLevelNeverAskedIsRefusedHere() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingBard("belwyn"))

	_, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "belwyn",
		HitPointMethod: session.HitPointsAverage,
		Choices: []session.LevelChoiceSubmission{{
			ChoiceID:   "bard-expertise-3",
			Selections: []string{spellRef(spells.HealingWord)},
		}},
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrBadLevelRequest)
	s.Contains(err.Error(), "this level did not ask for choice")
	s.Contains(err.Error(), "bard-expertise-3", "and says which one")
	s.Zero(characters.saves)
}

// TestASelectionThatNamesNoSpellIsRefusedBeforeTheRulebook covers the other
// half of a submission: the id is real and the selection is not.
func (s *LevelUpSuite) TestASelectionThatNamesNoSpellIsRefusedBeforeTheRulebook() {
	ctx := context.Background()

	for _, tc := range []struct {
		name      string
		selection string
		expect    string
	}{
		{name: "not a ref at all", selection: "healing-word", expect: "is not a ref"},
		{name: "not a spell", selection: "dnd5e:features:action_surge", expect: "does not name a spell"},
		{name: "a spell nobody carries", selection: "dnd5e:spells:wish", expect: "names no spell this build carries"},
	} {
		s.Run(tc.name, func() {
			mgr, characters := advancementManager(s.T(), testDice{}, advancingBard("belwyn"))

			_, err := mgr.LevelUp(ctx, &session.LevelUpInput{
				Character:      "belwyn",
				HitPointMethod: session.HitPointsAverage,
				Choices: []session.LevelChoiceSubmission{{
					ChoiceID:   "bard-spells-2",
					Selections: []string{tc.selection},
				}},
			})
			s.Require().Error(err)
			s.ErrorIs(err, session.ErrBadLevelRequest)
			s.Contains(err.Error(), tc.expect)
			s.Contains(err.Error(), tc.selection, "the refusal quotes what the host actually sent")
			s.Zero(characters.saves)
		})
	}
}

// TestALevelNotYetEarnedIsRefusedAndSaysWhatItCosts is the experience gate,
// which lives in the rulebook and is reported through this seam's
// FailedPrecondition sentinel.
//
// The message must carry the threshold: "you cannot level up" sends a player
// nowhere, and "level 2 needs 300" tells them what they are playing for.
func (s *LevelUpSuite) TestALevelNotYetEarnedIsRefusedAndSaysWhatItCosts() {
	unearned := advancingBard("belwyn")
	unearned.Experience = 0
	mgr, characters := advancementManager(s.T(), testDice{}, unearned)

	_, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "belwyn",
		HitPointMethod: session.HitPointsAverage,
		Choices:        bardTakesHealingWord(),
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrCannotAdvance)
	s.NotErrorIs(err, session.ErrBadLevelRequest,
		"an unearned level is a fact about the game, not a malformed request")
	s.Contains(err.Error(), "300", "the refusal names what the level costs")
	s.Zero(characters.saves)
}

// fighterTakesArchetype is the level-3 submission naming one archetype.
func fighterTakesArchetype(ref string) []session.LevelChoiceSubmission {
	return []session.LevelChoiceSubmission{{
		ChoiceID:   "fighter-archetype",
		Selections: []string{ref},
	}}
}

// TestAFighterBecomesAChampion is the archetype choice taken through the write,
// asserted on the STORED sheet: the subclass is saved and the Champion's
// Improved Critical is held with what its row filled in.
func (s *LevelUpSuite) TestAFighterBecomesAChampion() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingLevelTwoFighter("ferrin"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "ferrin",
		HitPointMethod: session.HitPointsAverage,
		Choices:        fighterTakesArchetype(subclassRef(classes.Champion)),
	})
	s.Require().NoError(err)

	stored := characters.byID["ferrin"]
	s.Equal(3, stored.Level, "the stored sheet is level 3")
	s.Equal(classes.Champion, stored.SubclassID, "and a Champion")

	var held *status.Data
	for i := range stored.Statuses {
		if stored.Statuses[i].ID == string(refs.Statuses.ImprovedCritical().ID) {
			held = &stored.Statuses[i]
		}
	}
	s.Require().NotNil(held, "the stored sheet holds improved_critical")
	s.EqualValues(19, held.With["crit_from"], "critting from 19, as the Champion's row gives it")

	s.Equal([]string{"character:ferrin"}, out.Saved.Written)
	s.Equal(3, out.Gained.ClassLevel)
}

// TestAnArchetypeThatIsNotOfferedIsRefused is the archetype the class names and
// the rulebook does not offer: the Battle Master has no rows, so choosing it is
// a bad request and nothing is written.
//
// The refusal is the RULEBOOK's — Advance holds the choice to its own narrowed
// list — arriving through this seam's sentinel. The seam checks only that the
// selection is a subclass ref; it keeps no second copy of the offer.
func (s *LevelUpSuite) TestAnArchetypeThatIsNotOfferedIsRefused() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingLevelTwoFighter("ferrin"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "ferrin",
		HitPointMethod: session.HitPointsAverage,
		Choices:        fighterTakesArchetype(subclassRef(classes.BattleMaster)),
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrBadLevelRequest)
	s.Contains(err.Error(), "Battle Master is not available yet",
		"the rulebook's own words: a seam-side copy of the offer would refuse in its own")
	s.Nil(out)

	s.Zero(characters.saves, "a refused level writes nothing")
	s.Equal(2, characters.byID["ferrin"].Level)
	s.Empty(characters.byID["ferrin"].SubclassID)
}

// TestASubclassSelectionOfTheWrongShapeIsRefusedBeforeTheRulebook covers the
// shape a subclass submission must have — exactly one ref, of this module's
// subclasses — which the seam checks itself, the way it checks a spell
// selection's. Whether that subclass is OFFERED is the rulebook's, above.
func (s *LevelUpSuite) TestASubclassSelectionOfTheWrongShapeIsRefusedBeforeTheRulebook() {
	ctx := context.Background()

	for _, tc := range []struct {
		name       string
		selections []string
		expect     string
	}{
		{name: "no selection", selections: nil, expect: "selects one subclass and 0 were sent"},
		{
			name:       "two selections",
			selections: []string{subclassRef(classes.Champion), subclassRef(classes.Champion)},
			expect:     "selects one subclass and 2 were sent",
		},
		{name: "not a ref at all", selections: []string{"champion"}, expect: "is not a ref"},
		{name: "a foreign module's ref", selections: []string{"foo:subclasses:champion"}, expect: "does not name a subclass"},
		{name: "a ref of another type", selections: []string{spellRef(spells.HealingWord)}, expect: "does not name a subclass"},
	} {
		s.Run(tc.name, func() {
			mgr, characters := advancementManager(s.T(), testDice{}, advancingLevelTwoFighter("ferrin"))

			_, err := mgr.LevelUp(ctx, &session.LevelUpInput{
				Character:      "ferrin",
				HitPointMethod: session.HitPointsAverage,
				Choices: []session.LevelChoiceSubmission{{
					ChoiceID:   "fighter-archetype",
					Selections: tc.selections,
				}},
			})
			s.Require().Error(err)
			s.ErrorIs(err, session.ErrBadLevelRequest)
			s.Contains(err.Error(), tc.expect)
			if len(tc.selections) == 1 {
				s.Contains(err.Error(), tc.selections[0], "the refusal quotes what the host actually sent")
			}
			s.Zero(characters.saves, "a refused level writes nothing")
		})
	}
}

// paladinTakesStyle is the level-2 submission naming one fighting style.
func paladinTakesStyle(selections ...string) []session.LevelChoiceSubmission {
	return []session.LevelChoiceSubmission{{
		ChoiceID:   "paladin-fighting-style",
		Selections: selections,
	}}
}

// TestAPaladinTakesAFightingStyle is the fighting-style choice taken through the
// write, asserted on the STORED sheet: level 2, holding the Defense style's
// status.
func (s *LevelUpSuite) TestAPaladinTakesAFightingStyle() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingPaladin("perrin"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "perrin",
		HitPointMethod: session.HitPointsAverage,
		Choices:        paladinTakesStyle(fightingStyleRef(fightingstyles.Defense)),
	})
	s.Require().NoError(err)

	stored := characters.byID["perrin"]
	s.Equal(2, stored.Level, "the stored sheet is level 2")
	held := false
	for _, st := range stored.Statuses {
		if st.ID == "fighting_style_defense" {
			held = true
		}
	}
	s.True(held, "the stored sheet holds fighting_style_defense")

	s.Equal([]string{"character:perrin"}, out.Saved.Written)
	s.Equal(2, out.Gained.ClassLevel)
}

// TestAFightingStyleThatIsNotOfferedIsRefused is a style that exists and that
// a paladin is not offered: Archery. The refusal is the RULEBOOK's, asserted in
// its own words, so a seam-side copy of the offer would turn this red.
func (s *LevelUpSuite) TestAFightingStyleThatIsNotOfferedIsRefused() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingPaladin("perrin"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "perrin",
		HitPointMethod: session.HitPointsAverage,
		Choices:        paladinTakesStyle(fightingStyleRef(fightingstyles.Archery)),
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrBadLevelRequest)
	s.Contains(err.Error(), "Archery is not offered",
		"the rulebook's own words: a seam-side copy of the offer would refuse in its own")
	s.Nil(out)

	s.Zero(characters.saves, "a refused level writes nothing")
	s.Equal(1, characters.byID["perrin"].Level)
}

// TestAFightingStyleSelectionOfTheWrongShapeIsRefusedBeforeTheRulebook covers
// the shape a fighting-style submission must have — exactly one ref, of this
// module's fighting styles — which the seam checks itself. Whether that style
// is OFFERED is the rulebook's, above.
func (s *LevelUpSuite) TestAFightingStyleSelectionOfTheWrongShapeIsRefusedBeforeTheRulebook() {
	ctx := context.Background()
	defense := fightingStyleRef(fightingstyles.Defense)

	for _, tc := range []struct {
		name       string
		selections []string
		expect     string
	}{
		{name: "no selection", selections: nil, expect: "selects one fighting style and 0 were sent"},
		{name: "two selections", selections: []string{defense, defense}, expect: "selects one fighting style and 2 were sent"},
		{name: "not a ref at all", selections: []string{"defense"}, expect: "is not a ref"},
		{
			name:       "a foreign module's ref",
			selections: []string{"foo:fighting_styles:defense"},
			expect:     "does not name a fighting style",
		},
		{
			name:       "a ref of another type",
			selections: []string{subclassRef(classes.Champion)},
			expect:     "does not name a fighting style",
		},
	} {
		s.Run(tc.name, func() {
			mgr, characters := advancementManager(s.T(), testDice{}, advancingPaladin("perrin"))

			_, err := mgr.LevelUp(ctx, &session.LevelUpInput{
				Character:      "perrin",
				HitPointMethod: session.HitPointsAverage,
				Choices:        paladinTakesStyle(tc.selections...),
			})
			s.Require().Error(err)
			s.ErrorIs(err, session.ErrBadLevelRequest)
			s.Contains(err.Error(), tc.expect)
			if len(tc.selections) == 1 {
				s.Contains(err.Error(), tc.selections[0], "the refusal quotes what the host actually sent")
			}
			s.Zero(characters.saves, "a refused level writes nothing")
		})
	}
}

// TestAWizardTakesLevelTwoWithNoTraditionToChoose: no arcane tradition
// plays yet, so the rulebook does not ask one (rulebooks/dnd5e v0.339.2):
// the write takes wizard 2 on its spellbook answer alone, and the sheet holds
// no subclass. A caller that never read NextLevel is asked nothing more.
func (s *LevelUpSuite) TestAWizardTakesLevelTwoWithNoTraditionToChoose() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingWizard("wren"))
	next, err := mgr.NextLevel(context.Background(), &session.NextLevelInput{Character: "wren"})
	s.Require().NoError(err)
	s.Require().Len(next.Choices, 1, "the spellbook is the one question")
	spells := next.Choices[0]
	s.Require().Equal(session.LevelChoiceSpell, spells.Kind)

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "wren",
		HitPointMethod: session.HitPointsAverage,
		Choices: []session.LevelChoiceSubmission{
			{ChoiceID: spells.ID, Selections: spells.Options[:spells.Count]},
		},
	})
	s.Require().NoError(err)
	s.Equal(2, out.Gained.ClassLevel)
	s.Equal(2, characters.byID["wren"].Level, "the level is taken")
	s.Empty(characters.byID["wren"].SubclassID, "with no tradition")
}

// TestAnUnofferedHitPointMethodIsRefusedBeforeAnyRead is the "reject cheap"
// pattern, and the assertion is on the REPOSITORY NOT BEING TOUCHED.
//
// "max" is the interesting row: the rulebook has that method and allows it at
// level 1 only, so a seam that passed it through would read a sheet, call
// Advance and come back with the rulebook's refusal — the same answer, three
// operations later, phrased in a vocabulary about level 1.
func (s *LevelUpSuite) TestAnUnofferedHitPointMethodIsRefusedBeforeAnyRead() {
	ctx := context.Background()

	for _, method := range []session.LevelUpHitPointMethod{"", "max", "ROLLED"} {
		s.Run(string(method), func() {
			mgr, characters := advancementManager(s.T(), testDice{}, advancingFighter("ferrin"))

			_, err := mgr.LevelUp(ctx, &session.LevelUpInput{
				Character: "ferrin", HitPointMethod: method,
			})
			s.Require().Error(err)
			s.ErrorIs(err, session.ErrBadLevelRequest)
			s.Zero(characters.loads, "no sheet is read for a method nobody offers")
			s.Zero(characters.saves)
		})
	}
}

// TestTheWriteRefusesWhatItCannotName is the shape half, matching the read's.
func (s *LevelUpSuite) TestTheWriteRefusesWhatItCannotName() {
	mgr, characters := advancementManager(s.T(), testDice{}, advancingFighter("ferrin"))
	ctx := context.Background()

	s.Run("nil input", func() {
		_, err := mgr.LevelUp(ctx, nil)
		s.ErrorIs(err, session.ErrNilInput)
	})

	s.Run("no character named", func() {
		_, err := mgr.LevelUp(ctx, &session.LevelUpInput{HitPointMethod: session.HitPointsAverage})
		s.ErrorIs(err, session.ErrNoMemberID)
		s.Zero(characters.loads)
	})

	s.Run("character absent", func() {
		_, err := mgr.LevelUp(ctx, &session.LevelUpInput{
			Character: "nobody", HitPointMethod: session.HitPointsAverage,
		})
		s.ErrorIs(err, session.ErrNoCharacter)
		s.Zero(characters.saves)
	})
}

// TestAFailedSaveSaysWhatDidNotLand is S6 for the narrowest possible write.
//
// One aggregate means the report can never be partial, but it must still say
// which aggregate failed: a bare error would leave a host unable to tell "the
// level did not happen" from "the level happened and the write did not".
func (s *LevelUpSuite) TestAFailedSaveSaysWhatDidNotLand() {
	characters := newFakeCharacters(advancingFighter("ferrin"))
	mgr := advancementManagerWith(s.T(), testDice{}, &refusingSaves{fakeCharacters: characters})

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "ferrin",
		HitPointMethod: session.HitPointsAverage,
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrSaveFailed)
	s.ErrorIs(err, errSaveRefused, "the host's own error stays matchable")
	s.Nil(out)

	var saveErr *session.SaveError
	s.Require().ErrorAs(err, &saveErr)
	s.Equal([]string{"character:ferrin"}, saveErr.Report.Failed)
	s.Empty(saveErr.Report.Written, "nothing landed")
	s.False(saveErr.Report.Partial())
}

// TestAFailingHostRollerComesBackOutUnflattened is the promise this verb's
// error translation makes in its own godoc: *"a failing host Roller reaches the
// hit point roll and comes back out through here, and flattening the host's own
// error to protect it from us would break its matching on it."*
//
// Nothing held it to that. A reviewer replaced the default arm's `return err`
// with a wrap in ErrCannotAdvance and the whole suite stayed green, which made
// the paragraph above an unfalsifiable claim rather than a contract.
//
// This is the roll path's sibling of TestAFailedSaveSaysWhatDidNotLand, and the
// two assertions that matter pull in opposite directions: the host's own error
// must still match, and neither session sentinel may. A host branching on its
// own dice outage must not have to unwrap ours to find it.
func (s *LevelUpSuite) TestAFailingHostRollerComesBackOutUnflattened() {
	mgr, characters := advancementManager(s.T(), brokenDice{}, advancingFighter("ferrin"))

	out, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "ferrin",
		HitPointMethod: session.HitPointsRolled,
	})
	s.Require().Error(err)
	s.Nil(out)

	s.ErrorIs(err, errNoRandomness, "the host's own error stays matchable")
	s.NotErrorIs(err, session.ErrCannotAdvance,
		"a dice outage is not the character being unable to take a level")
	s.NotErrorIs(err, session.ErrBadLevelRequest, "nor a malformed request")
	s.Zero(characters.saves, "and nothing is written on the way out")
}

// TestASheetInAFightIsRefusedAsATimingRestriction pins the caveat this verb's
// godoc and AGENTS.md both spend a paragraph on.
//
// The rulebook refuses a level to a sheet holding a live action economy, coded
// CodeTimingRestriction, and this seam folds four rpgerr codes into
// ErrCannotAdvance. A reviewer narrowed that case to CodePrerequisiteNotMet
// alone and the suite stayed green: timing, not-allowed and invalid-state could
// all leave the family unnoticed. The in-combat one is the headline claim of
// the whole verb — "this verb's in-combat refusal is exactly the sheet's own,
// no narrower and no wider" — and it was the one nothing could falsify.
//
// The message assertion is the other half. The rulebook's sentence rides along
// as text so a player is told WHY, and a translation that kept the sentinel and
// dropped the words would still pass an errors.Is check alone.
func (s *LevelUpSuite) TestASheetInAFightIsRefusedAsATimingRestriction() {
	fighting := advancingFighter("ferrin")
	fighting.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1,
		ReactionsRemaining: 1, MovementRemaining: 30,
	}
	mgr, characters := advancementManager(s.T(), testDice{}, fighting)

	_, err := mgr.LevelUp(context.Background(), &session.LevelUpInput{
		Character:      "ferrin",
		HitPointMethod: session.HitPointsAverage,
	})
	s.Require().Error(err)
	s.ErrorIs(err, session.ErrCannotAdvance)
	s.NotErrorIs(err, session.ErrBadLevelRequest,
		"being mid-fight is a fact about the game, not a malformed request")
	s.Contains(err.Error(), "in combat", "the rulebook's own words reach the player")
	s.Contains(err.Error(), "between-run", "including why the rule exists")
	s.Zero(characters.saves)
}
