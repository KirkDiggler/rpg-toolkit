// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// other_rolled_doors_test.go is other_rolled at a door's own d20 test
// (rpg-toolkit#3312): a gated ability check (Cutting Words on a hide) and
// a cast's save (a bystander's authored offer, paused and resumed). Both
// walk the one after-the-roll path the strike walks
// ([courier.afterTheRoll]).

// useHeard is [CheckGateTestSuite.use] with sheets that answer, so the
// encounter's voice read (holder_heard) can be worked out.
func (s *CheckGateTestSuite) useHeard(d *combatActions.Definition, actor string, faces []int, chooser StatusChooser, cast ...Participant) (*Output, error) {
	s.roller.faces = faces
	machine, err := NewAction(&ActionInput{Definition: *d, AttackerID: actor, StatusApplicationID: hideLink, Roller: s.roller, Chooser: chooser})
	if err != nil {
		return nil, err
	}
	return s.addressed(cast)(Resolve(s.ctx, &Input{
		World: s.world(), Participants: cast, Machine: machine, Game: s.game,
		Cost: &Cost{PayerID: actor, Profile: combatActions.CloneSpendProfile(d.Cost), Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: s.sight, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: standStillSheets{}, Roller: s.roller, Actors: Actors,
		},
	}))
}

// loreWatcher is w as a level-3 Lore bard holding Cutting Words with a
// reaction and one Bardic Inspiration use.
func loreWatcher(w Participant) Participant {
	w.Character.Statuses = append(w.Character.Statuses, status.Data{ID: "cutting_words"})
	w.Character.ClassID = classes.Bard
	w.Character.Level, w.Character.Levels = 3, syntheticLevels(classes.Bard, 3, 8, 5)
	return pooled(fighting(w), resources.Inspiration, 1)
}

// TestCuttingWordsOnAGatedCheckIsOfferedWhetherItPassesOrFails is hard
// condition 2 at the check door (door: an action's gated check). The ally
// hides holding Guidance; both watchers, of the pack hostile to it, are
// Lore bards. On a 14 (Guidance's 3 makes 19, past the highest passive
// 15) and on a 3 (8, short), the same three asks are put: the roller's
// Guidance, then each bard in cast order, the bards shown the face and no total; both
// cuts are subtracted from the check. Catches: the roller's stop rule
// ([courier.pastTheDC]) skipping a bystander's offer once the check
// passes; other_rolled not raised after an ability check.
func (s *CheckGateTestSuite) TestCuttingWordsOnAGatedCheckIsOfferedWhetherItPassesOrFails() {
	for _, face := range []int{14, 3} {
		cast := s.watched()
		cast[0] = fighting(s.member(allyID, status.Data{ID: "marker"}, status.Data{ID: "guided"}))
		cast[1], cast[2] = loreWatcher(cast[1]), loreWatcher(cast[2])
		rec := &askRecorder{}
		out, err := s.useHeard(hideAgainst(againstWatchers()), allyID, []int{face, 3, 1, 1}, rec, cast...)
		s.Require().NoError(err, "face %d", face)
		s.Require().NotEmpty(rec.asks)
		s.Equal(allyID, rec.asks[0].Audience, "face %d: the roller's own first", face)
		s.ElementsMatch([]string{heroID, courierClericID}, audiences(rec.asks[1:]), "face %d: then every bard's, in cast order", face)
		for _, a := range rec.asks[1:] {
			s.True(a.FaceOnly)
			s.Equal(face, a.Roll)
			s.Zero(a.Total, "face %d: a bard sees no total", face)
		}
		s.False(rec.asks[0].FaceOnly, "the roller's own ask shows its total")
		m := s.made(out)
		s.Equal(map[string]int{heroID + " Cutting Words": 1, courierClericID + " Cutting Words": 1}, subtracted(m.Calculation))
		s.Equal(face+2+3-2, m.Total, "face %d: both cuts come off the check", face)
	}
}

// hecklerSite is a bystander's authored offer on a save (a status of the
// world's, which no rulebook status is: Cutting Words reads no saves):
// heard on other_rolled of a saving throw, taken, it takes 1d4 off the
// saver's roll.
const hecklerSite = `"heckler": {"again": "replace", "effects": [
    {"on": ["other_rolled"], "when": [{"roll_kind": ["save"]}], "do": [{"kind": "offer", "to": "holder", "for": "heckle"}]},
    {"on": ["choice"], "when": [{"for": ["heckle"], "choice": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d4", "subtract": true}]}]},
  `

// TestABystandersOfferOnASavePausesFaceOnlyAndResumesInPlace (door: a
// cast's save, its pause and resume): Bane at the hero; the ally holds the
// heckler. With no chooser the cast pauses after the save's die at the
// ally's offer, a save-roll pause showing the face alone, frozen at the
// first bystander's hearing; taken on the resume, the heckle's 1 comes off
// the save and the cleric (the next bystander) is heard without the
// ally's being heard again. Catches: other_rolled not raised after a
// save; a resume that restarts the after-the-roll hearings or runs the
// roller's stop rule over a bystander.
func (s *CastStatusTestSuite) TestABystandersOfferOnASavePausesFaceOnlyAndResumesInPlace() {
	s.scenes.game = s.scenes.gameOf(strings.Replace(castStatusSite, `"marker":`, hecklerSite+`"marker":`, 1))
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 2, other: 1}
	party := func() []Participant {
		party := s.party(nil)
		party[1] = s.scenes.member(allyID, status.Data{ID: "heckler"})
		return party
	}
	machine, err := NewAction(&ActionInput{ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{heroID}, Roller: roller})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(machine, roller, party()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the bystander's offer pauses the cast")
	s.Equal(PauseSaveRoll, out.Posed.Kind)
	s.Equal(allyID, out.Posed.Ask.Audience)
	s.True(out.Posed.Ask.FaceOnly)
	s.Equal(2, out.Posed.Ask.Roll)
	s.Zero(out.Posed.Ask.Total)
	h, err := readFrozen(out.Posed.Frozen)
	s.Require().NoError(err)
	var f frozenCastStatus
	s.Require().NoError(decodeState(h, &f))
	s.Require().NotNil(f.Save)
	s.Equal(stageRolled, f.Save.Stage)
	s.Equal(1, f.Save.After, "frozen at the first bystander's hearing")

	resumed, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: roller})
	s.Require().NoError(err)
	out, err = s.scenes.resolveWith(resumed, roller, party()...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed, "the ally is not asked again")
	outcome, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok)
	s.Require().NotEmpty(outcome.Targets)
	save := outcome.Targets[0].Save
	s.Require().NotNil(save)
	s.Equal(map[string]int{allyID + " Heckler": 1}, subtracted(save.Save.Result.Calculation), "the heckle comes off the save")
}

// jeererSite is a second bystander offer on a save, beside the heckler's.
const jeererSite = `"jeerer": {"again": "replace", "effects": [
    {"on": ["other_rolled"], "when": [{"roll_kind": ["save"]}], "do": [{"kind": "offer", "to": "holder", "for": "jeer"}]},
    {"on": ["choice"], "when": [{"for": ["jeer"], "choice": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d4", "subtract": true}]}]},
  `

// TestABystanderResumedAfterThePassingRollIsStillAskedItsNextOffer is hard
// condition 2 across a resume (door: a cast's save, paused three times).
// Bane at the hero, who holds Resistance; the ally holds the heckler and
// the jeerer. On a 19 the save passes from the start. Resistance is asked
// first and taken (the roller's stop rule counts it); then the ally's
// heckle, taken on the resume; then, in the same hearing resumed, the
// ally's jeer is still asked, though the save passes and an offer has
// been put. Catches: a test resumed at a bystander's hearing watched by
// the roller's stop rule ([courier.watchRolled]), which would skip the
// jeer and tell the ally the save passes.
func (s *CastStatusTestSuite) TestABystanderResumedAfterThePassingRollIsStillAskedItsNextOffer() {
	s.scenes.game = s.scenes.gameOf(strings.Replace(castStatusSite, `"marker":`, hecklerSite+jeererSite+`"marker":`, 1))
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bane, SpellSaveDC: castStatusDC})
	roller := facedRoller{d20: 19, other: 1}
	party := func() []Participant {
		party := s.party(nil)
		party[0] = s.scenes.member(heroID, status.Data{ID: "resistance"})
		party[1] = s.scenes.member(allyID, status.Data{ID: "heckler"}, status.Data{ID: "jeerer"})
		return party
	}
	machine, err := NewAction(&ActionInput{ApplicationID: "bane-1", Definition: *d, AttackerID: courierClericID,
		TargetIDs: []string{heroID}, Roller: roller})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(machine, roller, party()...)
	s.Require().NoError(err)
	var asked []string
	for range 4 {
		if out.Posed == nil {
			break
		}
		asked = append(asked, out.Posed.Ask.Audience+" "+out.Posed.Ask.Offer.Ref.ID)
		resumed, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: roller})
		s.Require().NoError(err)
		out, err = s.scenes.resolveWith(resumed, roller, party()...)
		s.Require().NoError(err)
	}
	s.Equal([]string{heroID + " resistance", allyID + " heckler", allyID + " jeerer"}, asked,
		"every offer is asked, the passing save notwithstanding")
	s.Require().Nil(out.Posed)
}

// rattlerSite is a roller's status offering its holder, as its own
// check's d20 is heard, a save: taken, the save is thrown inside the
// check's rolled hearing, and its own bystanders hear it.
const rattlerSite = `"rattler": {"again": "replace", "effects": [
    {"on": ["rolled"], "when": [{"roll_kind": ["check"]}], "do": [{"kind": "offer", "to": "holder", "for": "rattle"}]},
    {"on": ["choice"], "when": [{"for": ["rattle"], "choice": ["yes"]}], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 1, "for": "rattled"}]}]},
  `

// TestABystanderOfASaveInsideAPassingCheckIsStillAsked is hard condition
// 2 for a test nested in another's rolled hearing (door: an action's gated
// check). The ally hides holding the rattler; the hero, a watcher, holds
// the heckler. A 14 (16) passes the check; the rattle is offered and
// taken, so its save is thrown inside the check's rolled hearing, and the
// hero, a bystander of that save, is asked its heckle though the OUTER
// check passes and an offer has been put there. Catches: a bystander
// heard under the outer test's stop rule ([courier.hearBystander] lifts
// the watch).
func (s *CheckGateTestSuite) TestABystanderOfASaveInsideAPassingCheckIsStillAsked() {
	s.game = s.worldGameOf(strings.Replace(gateSite, `{"marker":`, `{`+hecklerSite+rattlerSite+`"marker":`, 1), map[string]string{"asleep": asleepDoc})
	cast := s.watched()
	cast[0] = fighting(s.member(allyID, status.Data{ID: "marker"}, status.Data{ID: "rattler"}))
	cast[1] = s.watcher(heroID, 14, status.Data{ID: "heckler"})
	rec := &askRecorder{}
	out, err := s.use(hideAgainst(againstWatchers()), allyID, []int{14, 10, 1}, rec, cast...)
	s.Require().NoError(err)
	s.True(s.made(out).Passed)
	s.Equal([]string{allyID, heroID}, audiences(rec.asks), "the rattle, then the hero's heckle on the save")
}
