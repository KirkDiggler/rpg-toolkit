package resolution

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	secondWolfID = "wolf-2"
	hitRoll      = 15
)

type sequenceRoller struct {
	singles []int
	pair    []int
}

func (r *sequenceRoller) Roll(_ context.Context, _ int) (int, error) {
	if len(r.singles) > 0 {
		next := r.singles[0]
		r.singles = r.singles[1:]
		return next, nil
	}
	return 0, errors.New("sequence roller: scripted singles exhausted")
}

func (r *sequenceRoller) RollN(_ context.Context, count, _ int) ([]int, error) {
	if len(r.pair) >= count {
		next := append([]int(nil), r.pair[:count]...)
		r.pair = r.pair[count:]
		return next, nil
	}
	return nil, errors.New("sequence roller: scripted group exhausted")
}

func TestSequenceRollerRefusesExhaustedScripts(t *testing.T) {
	roller := &sequenceRoller{}

	_, err := roller.Roll(context.Background(), 20)
	require.Error(t, err)
	_, err = roller.RollN(context.Background(), 2, 6)
	require.Error(t, err)
}

// orderAsGiven is the deterministic InitiativeRoller every fixture wires.
//
// The composition requires one to load at all (rpg-toolkit#964), and these
// tests are about interactions rather than about who acts first — so it hands
// back the order it was given and stays out of the way.
type orderAsGiven struct{}

func (orderAsGiven) RollInitiative(members []encounter.MemberID) ([]encounter.InitiativeRoll, error) {
	out := make([]encounter.InitiativeRoll, len(members))
	for i, m := range members {
		out[i] = encounter.InitiativeRoll{Member: m}
	}
	return out, nil
}

// everyoneParticipates is the deterministic Participation every fixture wires.
//
// The composition requires one to load at all (rpg-toolkit#1077), and this
// package never consults it — it carries the caller's capability across a
// round trip through the world. So the fixtures hand over the one answer that
// changes nothing, and any test that came to depend on a different one would
// be testing a question this package does not ask.
//
// It answers what the encounter's load door asks, since members became
// scheduled by participation (rpg-toolkit#1453): nobody down, nobody removed,
// everybody waiting for a driver — the answer these fixtures always assumed
// about hit points, stated out loud.
type everyoneParticipates struct{}

// Assess answers one complete participation question: every member present,
// conscious, in contact, waiting.
func (everyoneParticipates) Assess(
	members []encounter.MemberID,
) (*encounter.ParticipationAssessment, error) {
	assessment := &encounter.ParticipationAssessment{}
	for _, id := range members {
		assessment.Members = append(assessment.Members, encounter.MemberParticipation{
			Member: id, Contact: true, Conscious: true, Turn: encounter.TurnParticipationWait,
		})
	}
	return assessment, nil
}

var _ encounter.Participation = everyoneParticipates{}

// passDriver is the deterministic TurnDriver every fixture wires.
//
// The composition requires one to load at all (rpg-toolkit#1162), and this
// package never consults it — it carries the caller's capability across a
// round trip through the world, exactly like Participation and Sight above. So the
// fixtures hand over the one answer that changes nothing.
type passDriver struct{}

func (passDriver) Act(encounter.MonsterView) (encounter.Decision, error) {
	// A NIL PICK, because this driver rolled nothing. The seam now carries the
	// roll that chose an intent back beside the intent itself, and a fixture
	// that fabricated one would put arithmetic on a beat nobody threw.
	return encounter.Decision{Intent: encounter.Pass{}}, nil
}

// noAttacksExpected is the deterministic Striker every fixture wires. This
// package's own fixtures never drive a monster's turn through the
// composition (passDriver never returns anything but Pass), so this is
// never actually called — required at construction regardless
// (rpg-project#254), and it says so honestly rather than fabricating a hit.
type noAttacksExpected struct{}

func (noAttacksExpected) Strike(
	context.Context, *encounter.Encounter, encounter.MemberID, encounter.MemberID, core.Ref,
) error {
	return errors.New("resolution fixtures: no scene here ever attacks")
}

// quietAnnouncer receives every boundary and does nothing with it.
//
// UNLIKE noAttacksExpected this really is called — any pair of fixtures
// standing in contact forms a bubble at first light, and forming one starts
// round 1 and somebody's turn. It succeeds silently because these fixtures are
// about what Resolve does with a world, not about what a turn boundary means
// to a condition; boundary_test.go uses a recording one.
type quietAnnouncer struct{}

func (quietAnnouncer) Announce(context.Context, *encounter.Encounter, []encounter.Boundary) error {
	return nil
}

// unlimitedSight is the range these fixtures hand out. Further than the longest
// sightline any field in this package draws, because light is not this
// package's subject — and stated as a number rather than left to a default,
// which is the whole reason the capability is required (rpg-toolkit#1033).
const unlimitedSight = 1_000_000

// everyoneSeesTheWholeMap is the deterministic Sight every fixture wires.
//
// The composition requires one to load at all (rpg-toolkit#1111), and this
// package never consults it — it carries the caller's capability across a
// round trip through the world, exactly as it carries everyoneParticipates above.
// So the fixtures hand over the one answer that changes nothing, and a test
// that came to depend on a different one would be testing a question this
// package does not ask.
type everyoneSeesTheWholeMap struct{}

func (everyoneSeesTheWholeMap) Sight(members []encounter.MemberID) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, id := range members {
		out[id] = unlimitedSight
	}

	return out, nil
}

// noHandsAreObserved is the encounter's own "nothing observed" stand-in, for
// tests that are not about hands or conditions: every member is answered for,
// and every answer is "nothing to observe" — deliberately NOT "everybody is
// empty-handed" or "nobody holds anything", which would be testimony this
// fixture has no standing to give.
type noHandsAreObserved = encounter.UnobservedEquipment

// noSheetsAsked is this suite's Sheets stand-in: it answers an empty ask and
// REFUSES any member with [encounter.ErrRefusingSheets], the same shape as the
// composition's compile-only stand-in. This package carries Sheets and never
// consults it, so no test here should ever reach it with a member; one that
// did fails by name rather than pacing a walk on a speed nobody gave.
type noSheetsAsked struct{}

func (noSheetsAsked) Sheets(members []encounter.MemberID) (map[encounter.MemberID]encounter.SheetFacts, error) {
	if len(members) == 0 {
		return map[encounter.MemberID]encounter.SheetFacts{}, nil
	}
	return nil, fmt.Errorf("resolution test: asked for %d members' sheets: %w", len(members), encounter.ErrRefusingSheets)
}

// standStillSheets answers every member asked with no speed, no actions and no
// strategy: a creature that stands where it was placed and attacks nobody.
// For a test's OWN world setup whose sight pass forms a fight and drives a
// monster's turn — the composition asks for a turn budget there. It is a
// stated sheet, not a default: every member in such a scene carried exactly
// these facts before the composition stopped storing them (rpg-project#538).
// Resolve itself is always handed [noSheetsAsked].
type standStillSheets struct{}

func (standStillSheets) Sheets(members []encounter.MemberID) (map[encounter.MemberID]encounter.SheetFacts, error) {
	out := make(map[encounter.MemberID]encounter.SheetFacts, len(members))
	for _, id := range members {
		out[id] = encounter.SheetFacts{}
	}
	return out, nil
}
