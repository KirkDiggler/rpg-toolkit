// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// saveSite is the site statuses the save and check doors are tested with,
// beside the rulebook's own (blessed, baned, resistance, guided, inspired,
// dodging, raging):
//
//	paralyzed   fails its holder's Strength and Dexterity saves
//	stunned     the same
//	marked      does nothing; it puts its holder on the statuses path
//	restrained  disadvantage on its holder's Dexterity saves
const saveSite = `{
  "paralyzed": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]}]},
  "stunned": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["str", "dex"]}], "do": [{"kind": "auto_fail"}]}]},
  "marked": {"again": "replace"},
  "restrained": {"again": "replace", "effects": [
    {"on": ["save"], "when": [{"ability": ["dex"]}], "do": [{"kind": "mode", "toward": "disadvantage"}]}]}
}`

// d20Script throws the d20s it is given, in order, one die or several at a
// time, and every other die as other.
type d20Script struct {
	d20s  []int
	other int
}

func (r *d20Script) next() (int, error) {
	if len(r.d20s) == 0 {
		return 0, errors.New("d20 script: no d20 left")
	}
	face := r.d20s[0]
	r.d20s = r.d20s[1:]
	return face, nil
}

func (r *d20Script) Roll(_ context.Context, size int) (int, error) {
	if size == 20 {
		return r.next()
	}
	return r.other, nil
}

func (r *d20Script) RollN(_ context.Context, count, size int) ([]int, error) {
	faces := make([]int, count)
	for i := range faces {
		if size != 20 {
			faces[i] = r.other
			continue
		}
		face, err := r.next()
		if err != nil {
			return nil, err
		}
		faces[i] = face
	}
	return faces, nil
}

// silentChooser answers no offer, so the door pauses, or refuses it where
// it cannot pause.
type silentChooser struct{}

func (silentChooser) Choose(context.Context, Ask) (Answer, bool) { return Answer{}, false }

// decliningChooser declines every offer.
type decliningChooser struct{}

func (decliningChooser) Choose(context.Context, Ask) (Answer, bool) { return Decline(), true }

// SaveCourierTestSuite drives the save door on the statuses path: what the
// saver's statuses answer joins its saving throw.
type SaveCourierTestSuite struct {
	suite.Suite

	// h is the courier suite's scenes and helpers over the save site.
	h *CourierTestSuite
}

func TestSaveCourierSuite(t *testing.T) {
	suite.Run(t, new(SaveCourierTestSuite))
}

func (s *SaveCourierTestSuite) SetupTest() {
	s.h = statusSuite(s.T())
}

// statusSuite is the courier suite's helpers over [saveSite].
func statusSuite(t *testing.T) *CourierTestSuite {
	h := &CourierTestSuite{}
	h.SetT(t)
	h.SetupTest()
	h.game = h.gameOf(saveSite)
	return h
}

// save is the hero's save of ability against DC 10, thrown with roller.
func (s *SaveCourierTestSuite) save(ability abilities.Ability, roller dice.Roller, chooser StatusChooser) Machine {
	return NewSave(&SaveInput{
		SaverID: heroID, Ability: ability, DC: 10,
		D20Source: dnd5eEvents.RollSource{Ref: refs.Spells.ViciousMockery(), Name: "Test Save"},
		Roller:    roller,
		Chooser:   chooser,
	})
}

// throw resolves the hero's save holding saved, with a chooser that takes
// every offer, and hands back its result.
func (s *SaveCourierTestSuite) throw(ability abilities.Ability, roller dice.Roller, saved ...status.Data) (*Output, *saves.SavingThrowResult) {
	out, err := s.h.resolve(s.save(ability, roller, takeEveryOffer{}), s.h.member(heroID, saved...))
	s.Require().NoError(err)
	outcome, ok := out.Outcome.(SaveOutcome)
	s.Require().True(ok)
	s.Require().NotNil(outcome.Result)
	return out, outcome.Result
}

// plain is the hero's save of ability on face with nothing held but a mark
// that keeps the door on the statuses path.
func (s *SaveCourierTestSuite) plain(ability abilities.Ability, face int) *saves.SavingThrowResult {
	_, result := s.throw(ability, &d20Script{d20s: []int{face}, other: 3}, status.Data{ID: "marked"})
	return result
}

// names is the name of each source in calc's components.
func names(calc *dnd5eEvents.RollCalculation) []string {
	var got []string
	for _, c := range calc.Components {
		got = append(got, c.Source.Name)
	}
	return got
}

// refsOf is the ref of each source in calc's components that has one.
func refsOf(calc *dnd5eEvents.RollCalculation) []string {
	var got []string
	for _, c := range calc.Components {
		if c.Source.Ref != nil {
			got = append(got, c.Source.Ref.String())
		}
	}
	return got
}

func (s *SaveCourierTestSuite) TestBlessAddsItsDieToTheSaveAndBaneTakesOneAway() {
	plain := s.plain(abilities.WIS, 10)

	_, blessed := s.throw(abilities.WIS, &d20Script{d20s: []int{10}, other: 3}, status.Data{ID: "blessed"})
	s.Equal(plain.Total+3, blessed.Total, "bless adds its d4, a 3")
	s.Contains(names(blessed.Calculation), "Blessed")

	_, baned := s.throw(abilities.WIS, &d20Script{d20s: []int{10}, other: 3}, status.Data{ID: "baned"})
	s.Equal(plain.Total-3, baned.Total, "bane takes its d4 away")
	s.Contains(names(baned.Calculation), "Baned")

	_, both := s.throw(abilities.WIS, &d20Script{d20s: []int{10}, other: 3},
		status.Data{ID: "blessed"}, status.Data{ID: "baned"})
	s.Equal(plain.Total, both.Total, "the two dice cancel")
}

func (s *SaveCourierTestSuite) TestResistanceIsOfferedAfterTheDieAndSpentWhenTaken() {
	plain := s.plain(abilities.CON, 8)

	out, result := s.throw(abilities.CON, &d20Script{d20s: []int{8}, other: 2}, status.Data{ID: "resistance"})
	s.Equal(plain.Total+2, result.Total, "a chooser that takes: the d4, a 2, joins")
	s.Contains(refsOf(result.Calculation), status.RefOf("resistance").String())
	s.Contains(names(result.Calculation), "Resistance",
		"the die is settled after its drain ended the status, and keeps the title it had")
	s.Empty(out.Saved, "a door's own save is told on its outcome, not again as a follow-up")
	s.Empty(statusesOf(out, heroID), "the die is spent and the status ends, emptied")
	s.Require().Len(out.Ended, 1)
	s.Equal(heroID, string(out.Ended[0].Address.MemberID))
}

func (s *SaveCourierTestSuite) TestResistanceDeclinedKeepsItsDie() {
	plain := s.plain(abilities.CON, 8)

	out, err := s.h.resolve(s.save(abilities.CON, &d20Script{d20s: []int{8}, other: 2}, decliningChooser{}),
		s.h.member(heroID, status.Data{ID: "resistance"}))
	s.Require().NoError(err)
	result := out.Outcome.(SaveOutcome).Result
	s.Equal(plain.Total, result.Total, "declined, nothing joins")
	s.Empty(out.Ended, "and the die is kept")
}

// pausedSave is the hero's CON save on an 8 holding Resistance, asked of
// chooser, which leaves the offer unanswered.
func (s *SaveCourierTestSuite) pausedSave(chooser StatusChooser) *Output {
	out, err := s.h.resolve(s.save(abilities.CON, &d20Script{d20s: []int{8}, other: 2}, chooser),
		s.h.member(heroID, status.Data{ID: "resistance"}))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the save pauses at the offer")
	return out
}

// answerSave resumes paused with a, the hero holding Resistance again.
func (s *SaveCourierTestSuite) answerSave(paused *Output, a Answer) (*Output, error) {
	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: a, Roller: &d20Script{other: 2}})
	if err != nil {
		return nil, err
	}
	return s.h.resolve(m, s.h.member(heroID, status.Data{ID: "resistance"}))
}

func (s *SaveCourierTestSuite) TestAnOfferNoChooserAnswersPausesTheSave() {
	plain := s.plain(abilities.CON, 8)
	for name, chooser := range map[string]StatusChooser{"silent": silentChooser{}, "none": nil} {
		s.Run(name, func() {
			out := s.pausedSave(chooser)
			s.Equal(PauseSaveRoll, out.Posed.Kind)
			s.Equal(heroID, out.Posed.Ask.Audience)
			s.Equal(plain.Total, out.Posed.Ask.Total, "the ask carries the total the die made")
			s.Equal(8, out.Posed.Ask.Roll)
			s.Require().NotNil(out.Posed.Ask.Calculation, "a posed roll shows its arithmetic")
			s.Equal(plain.Calculation.Components, out.Posed.Ask.Calculation.Components,
				"the d20 and the ability's part, as the settled save would show them")
			s.Nil(out.Outcome, "nothing is settled while the offer is open")
		})
	}
}

func (s *SaveCourierTestSuite) TestAPausedSaveTakenJoinsTheDieAndDeclinedKeepsIt() {
	plain := s.plain(abilities.CON, 8)

	taken, err := s.answerSave(s.pausedSave(nil), Take(""))
	s.Require().NoError(err)
	s.Require().Nil(taken.Posed)
	result := taken.Outcome.(SaveOutcome).Result
	s.Equal(plain.Total+2, result.Total, "taken, the d4, a 2, joins after the die")
	s.Equal(8, result.Roll, "the frozen die is not thrown again")
	s.Contains(refsOf(result.Calculation), status.RefOf("resistance").String())
	s.Empty(statusesOf(taken, heroID), "the die is spent and the status ends")

	declined, err := s.answerSave(s.pausedSave(nil), Decline())
	s.Require().NoError(err)
	result = declined.Outcome.(SaveOutcome).Result
	s.Equal(plain.Total, result.Total, "declined, nothing joins")
	s.Empty(declined.Ended, "and the die is kept")
}

func (s *SaveCourierTestSuite) TestAStaleOrMismatchedSaveResumeIsRefused() {
	paused := s.pausedSave(nil)

	stale := *paused.Posed
	var h frozenHeader
	s.Require().NoError(json.Unmarshal(stale.Frozen, &h))
	h.V = PauseVersion - 1
	raw, err := json.Marshal(h)
	s.Require().NoError(err)
	stale.Frozen = raw
	_, err = Resume(&ResumeInput{Pause: stale, Answer: Take(""), Roller: &d20Script{other: 2}})
	s.ErrorIs(err, ErrStalePause)

	wrongKind := *paused.Posed
	wrongKind.Kind = PauseCheckRoll
	_, err = Resume(&ResumeInput{Pause: wrongKind, Answer: Take(""), Roller: &d20Script{other: 2}})
	s.ErrorIs(err, ErrBadFrozen, "a pause whose kind is not its frozen header's")

	priced := *paused.Posed
	priced.Cost = &Cost{PayerID: heroID}
	_, err = Resume(&ResumeInput{Pause: priced, Answer: Take(""), Roller: &d20Script{other: 2}})
	s.ErrorIs(err, ErrBadFrozen, "a price that is not the frozen one")
}

// Bardic Inspiration is offered on a saving throw too, as 2014 has it
// (rpg-project#1949; the old code left saves out): after the die is seen,
// its die joins once, is spent, and the status ends, emptied. Catches: the
// offer left off saves (nothing joins), or joined twice (the total is
// ten past plain, not five).
func (s *SaveCourierTestSuite) TestBardicInspirationIsOfferedOnASaveAndSpentOnce() {
	plain := s.plain(abilities.WIS, 10)

	out, result := s.throw(abilities.WIS, &d20Script{d20s: []int{10}, other: 5},
		status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}})
	s.Equal(plain.Total+5, result.Total, "its d6, a 5, joins once")
	s.Contains(refsOf(result.Calculation), status.RefOf("inspired").String())
	s.Contains(names(result.Calculation), "Bardic Inspiration", "named as the status is titled")
	s.Empty(statusesOf(out, heroID), "the die is spent and the status ends, emptied")
	s.Require().NotEmpty(out.Ended)
	s.Equal(heroID, string(out.Ended[0].Address.MemberID))
}

// TestBardicInspirationDeclinedOnASaveKeepsItsDie: a chooser that declines
// leaves the save as it fell and the die held. Catches: an offer spent on
// being put rather than on being taken.
func (s *SaveCourierTestSuite) TestBardicInspirationDeclinedOnASaveKeepsItsDie() {
	plain := s.plain(abilities.WIS, 10)

	out, err := s.h.resolve(s.save(abilities.WIS, &d20Script{d20s: []int{10}, other: 5}, decliningChooser{}),
		s.h.member(heroID, status.Data{ID: "inspired", With: map[string]any{"die": "1d6"}}))
	s.Require().NoError(err)
	s.Equal(plain.Total, out.Outcome.(SaveOutcome).Result.Total, "declined, nothing joins")
	s.Empty(out.Ended, "and the die is kept")
}

func (s *SaveCourierTestSuite) TestParalyzedAndStunnedFailStrengthAndDexteritySaves() {
	// Each is named on the result by its title.
	for held, title := range map[string]string{"paralyzed": "Paralyzed", "stunned": "Stunned"} {
		for _, ability := range []abilities.Ability{abilities.STR, abilities.DEX} {
			s.Run(held+" "+string(ability), func() {
				_, result := s.throw(ability, &d20Script{d20s: []int{20}}, status.Data{ID: held})
				s.False(result.Success, "a 20 fails all the same")
				s.Equal(20, result.Roll, "the die is still thrown and recorded")
				s.Require().Len(result.AutoFailed, 1)
				s.Equal(title, result.AutoFailed[0].Name)
				s.Equal(heroID, result.AutoFailed[0].SourceID)
				s.Equal(status.RefOf(held), result.AutoFailed[0].Ref)
			})
		}
		s.Run(held+" con", func() {
			_, result := s.throw(abilities.CON, &d20Script{d20s: []int{20}}, status.Data{ID: held})
			s.True(result.Success, "a Constitution save is its own")
			s.Empty(result.AutoFailed)
		})
	}
}

func (s *SaveCourierTestSuite) TestDodgingGivesAdvantageOnDexteritySavesOnly() {
	_, dex := s.throw(abilities.DEX, &d20Script{d20s: []int{3, 17}}, status.Data{ID: "dodging"})
	s.Equal(17, dex.Roll, "the higher of two")

	_, con := s.throw(abilities.CON, &d20Script{d20s: []int{3, 17}}, status.Data{ID: "dodging"})
	s.Equal(3, con.Roll, "one die on a Constitution save")
}

func (s *SaveCourierTestSuite) TestRagingGivesAdvantageOnStrengthSaves() {
	_, str := s.throw(abilities.STR, &d20Script{d20s: []int{3, 17}}, raging(""))
	s.Equal(17, str.Roll)

	_, dex := s.throw(abilities.DEX, &d20Script{d20s: []int{3, 17}}, raging(""))
	s.Equal(3, dex.Roll)
}

func (s *SaveCourierTestSuite) TestRestrainedImposesDisadvantageOnDexteritySaves() {
	_, dex := s.throw(abilities.DEX, &d20Script{d20s: []int{17, 3}}, status.Data{ID: "restrained"})
	s.Equal(3, dex.Roll, "the lower of two")

	_, both := s.throw(abilities.DEX, &d20Script{d20s: []int{17, 3}},
		status.Data{ID: "restrained"}, status.Data{ID: "dodging"})
	s.Equal(17, both.Roll, "dodging and restrained cancel: one die")
}

// contest is the hero's Constitution save against DC 13, raised by the ally,
// 2d8 slashing on a failure.
func (s *SaveCourierTestSuite) contest(roller dice.Roller) Machine {
	return NewContest(&ContestInput{
		Gate: &saves.SaveGate{
			Abilities: []abilities.Ability{abilities.CON}, DC: saves.DCStatic(13),
			OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone,
		},
		SaverID:    heroID,
		Damage:     []damage.Damage{{Dice: "2d8", Type: damage.Slashing}},
		SourceName: "Test Blades",
		Cause: dnd5eEvents.SaveCause{
			Trigger: dnd5eEvents.SaveTriggerSpell, EffectRef: refs.Spells.ViciousMockery(), InstigatorID: allyID,
		},
		Roller: roller,
	})
}

func (s *SaveCourierTestSuite) TestAContestHearsTheSaversStatusesAndNotTheInstigators() {
	out, err := s.h.resolve(s.contest(&d20Script{d20s: []int{3}, other: 4}),
		s.h.member(heroID, status.Data{ID: "blessed"}, raging("")),
		s.h.member(allyID, status.Data{ID: "baned"}))
	s.Require().NoError(err)
	outcome, ok := out.Outcome.(ContestOutcome)
	s.Require().True(ok)
	s.Require().NotNil(outcome.Save.Result)
	s.False(outcome.Succeeded)
	saved := names(outcome.Save.Result.Calculation)
	s.Contains(saved, "Blessed", "the saver's bless joins its save")
	s.NotContains(saved, "Baned", "the instigator's bane is its own")
	s.Require().Len(outcome.Imposed, 1)
	s.Equal(ImposedDamage, outcome.Imposed[0].Kind)
	s.Equal(4, outcome.Imposed[0].Amount, "2d8 at 4 each is 8, halved by the saver's rage")
}

// TestABystandersStatusChangesNoSave: what another creature holds is not
// heard on the hero's save (courier plan, reconcile group 8, R8): the
// ally's rage gives no advantage on the hero's Strength save, its
// blessing adds no die, and its Resistance offers nothing, so a door with
// no chooser does not pause.
func (s *SaveCourierTestSuite) TestABystandersStatusChangesNoSave() {
	for _, ability := range []abilities.Ability{abilities.STR, abilities.CON} {
		s.Run(string(ability), func() {
			plain := s.plain(ability, 8)
			ally := s.h.member(allyID, raging(""), status.Data{ID: "blessed"}, status.Data{ID: "resistance"})
			out, err := s.h.resolve(s.save(ability, &d20Script{d20s: []int{8, 17}, other: 3}, nil),
				s.h.member(heroID, status.Data{ID: "marked"}), ally)
			s.Require().NoError(err)
			s.Nil(out.Posed, "the bystander's offer is not heard")
			result := out.Outcome.(SaveOutcome).Result
			s.Equal(8, result.Roll, "one die: the bystander's rage is not the saver's")
			s.Equal(plain.Total, result.Total, "nothing the bystander holds joins")
			s.Empty(out.Ended, "and nothing of the ally's ends")
			if kept, ok := status.Find(statusesOf(out, allyID), "resistance"); ok {
				s.Equal(1, kept.Have["die"], "Resistance's die is kept")
			}
		})
	}
}
