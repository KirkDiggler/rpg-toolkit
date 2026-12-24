package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A status a save ends is told on Ended with the root's word, "rule": its
// ending names no why of its own. The save itself is not lost: it is the
// boundary's Saved row whose Source.Ref is the ended status's ref and whose
// Saver is its holder, with the verdict on Succeeded. That row is where a
// reader finds what the old "save_failed" and "saved" said.
func (s *BoundaryStatusesTestSuite) TestASaveEndingIsToldAsRuleAndItsSaveIsOnSaved() {
	cast := s.scenes.member(heroID, status.Data{ID: "failsaver"})
	end := []encounter.Boundary{turn(encounter.TurnEnded, heroID)}

	out, err := s.cross(&BoundaryInput{Crossed: end, Roller: &sequenceRoller{singles: []int{1}}}, cast)
	s.Require().NoError(err)
	s.Equal([][3]string{{heroID, ref("failsaver"), "rule"}}, boundaryEnded(out))

	boundary, ok := out.Outcome.(BoundaryOutcome)
	s.Require().True(ok)
	s.Require().Len(boundary.Saved, 1, "the save that ended it is told once")
	saved := boundary.Saved[0]
	s.Equal(ref("failsaver"), saved.Source.Ref, "named by the status it ended")
	s.Equal(encounter.MemberID(heroID), saved.Save.Saver, "thrown by its holder")
	s.False(saved.Save.Succeeded, "and failed")
}
