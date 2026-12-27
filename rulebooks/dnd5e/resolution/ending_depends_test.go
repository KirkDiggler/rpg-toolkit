package resolution

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// EndingDependsTestSuite proves that a missing fact refuses a firing
// through an ending as it does through an effect: the leaf answers an
// ending whose When reads a fact the event leaves out (Answer.Ending,
// Depends), and the courier refuses rather than reading it as false.
type EndingDependsTestSuite struct {
	courierScenes
}

func TestEndingDependsSuite(t *testing.T) {
	suite.Run(t, new(EndingDependsTestSuite))
}

// endingSite is the courier's site with "wary", which ends on attacked
// when its holder is seen and does nothing else, "jumpy", which ends on
// taken when seen, and "startler", which gives jumpy to its holder on
// doused.
const endingSite = `"wary": {"again": "replace", "ends": [{"on": ["attacked"], "when": [{"seen": ["yes"]}]}]},
  "jumpy": {"again": "replace", "ends": [{"on": ["taken"], "when": [{"seen": ["yes"]}]}]},
  "startler": {"again": "replace", "effects": [{"on": ["doused"], "do": [{"kind": "apply", "status": "jumpy", "to": "holder"}]}]},
  "watchful":`

func (s *EndingDependsTestSuite) SetupTest() {
	s.courierScenes.SetupTest()
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, endingSite, 1))
}

// TestAnEndingMissingItsFactRefusesTheFiring: the hero holds only wary,
// which has no effect on attacked; an attack that does not say whether
// she is seen is refused by the ending's missing fact, and she still
// holds wary.
func (s *EndingDependsTestSuite) TestAnEndingMissingItsFactRefusesTheFiring() {
	probe := &courierProbe{at: courierEvent{Holder: heroID, Event: generic.Event{Subject: status.Attacked}}}
	out, err := s.resolve(probe, s.member(heroID, status.Data{ID: "wary"}))
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.ErrorContains(err, "wary")
	s.ErrorContains(err, "seen is missing")
	s.Nil(out)
	s.Equal([]string{"wary"}, heldNames(probe.courier.heldBy(heroID)), "nothing was heard")
}

// TestAnEndingWithItsFactFires: the same attack, saying she is seen, ends
// wary: the refusal is the missing fact's, not the ending's.
func (s *EndingDependsTestSuite) TestAnEndingWithItsFactFires() {
	probe := &courierProbe{at: courierEvent{Holder: heroID, Event: generic.Event{
		Subject: status.Attacked, Facts: generic.Facts{"seen": "yes"},
	}}}
	_, err := s.resolve(probe, s.member(heroID, status.Data{ID: "wary"}))
	s.Require().NoError(err)
	s.Empty(heldNames(probe.courier.heldBy(heroID)), "seen, wary ends")
}

// TestAnEndingMissingItsFactOnTakenRefusesTheGiving: startler gives
// jumpy on doused; jumpy's ending on taken reads a fact taken never
// carries, so the giving is refused and nothing is taken.
func (s *EndingDependsTestSuite) TestAnEndingMissingItsFactOnTakenRefusesTheGiving() {
	probe := &courierProbe{at: doused(heroID)}
	out, err := s.resolve(probe, s.member(heroID, status.Data{ID: "startler"}))
	s.Require().ErrorIs(err, ErrStatusCannotAnswer)
	s.ErrorContains(err, "jumpy")
	s.ErrorContains(err, "seen is missing")
	s.Nil(out)
	s.Equal([]string{"startler"}, heldNames(probe.courier.heldBy(heroID)), "jumpy was not taken")
}
