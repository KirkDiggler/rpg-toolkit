package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 strike_pose_test.go, its fixtures ported to
// statuses: the bard's die is the inspired status (1d6, given by bard-1),
// Bane is the baned status its caster gave, and a status's bonus die is
// thrown as a group of one (RollN), so the scripts hand it out of damage.

// inspiredHero is the fighter with a bardic die in hand: the same sheet
// actionHero builds, holding the status that answers the offer.
func inspiredHero(t *testing.T) *character.Data {
	t.Helper()
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "inspired", With: map[string]any{"die": "1d6", status.GiverHole: "bard-1"}}}
	return hero
}

func banedInspiredHero(t *testing.T) *character.Data {
	t.Helper()
	hero := inspiredHero(t)
	hero.Statuses = append([]status.Data{banedBy("bane-caster")}, hero.Statuses...)
	return hero
}

// TestAnOfferPosesAndProducesNoOutcome — the machine stops, and the zero value
// does not lie: Outcome is nil rather than a strike that missed for nothing.
func TestAnOfferPosesAndProducesNoOutcome(t *testing.T) {
	roller := &actionRoller{singles: []int{11}}

	out, err := heroSwings(t, inspiredHero(t), roller)

	require.NoError(t, err)
	require.Nil(t, out.Outcome, "a posed machine produced nothing yet")
	require.NotNil(t, out.Posed)
	require.Equal(t, heroID, out.Posed.Ask.Audience)
	require.Equal(t, 11, out.Posed.Ask.Roll)
	require.Equal(t, 15, out.Posed.Ask.Total)
	require.Equal(t, "Bardic Inspiration", out.Posed.Ask.Offer.Name)
	require.Equal(t, status.RefOf("inspired").String(), out.Posed.Ask.Offer.Ref.String())
	assert.Equal(t, PausePostRoll, out.Posed.Kind)
	require.Empty(t, out.Posed.Ask.Offer.Choices, "a die offer is taken or declined, with no option")
	require.Nil(t, out.Posed.Cost, "a die offer is free")
	require.NotEmpty(t, out.Posed.Frozen)
	require.Equal(t, 1, roller.calls, "the d20 and nothing else")
}

// TestTheAskDoesNotLeakTheAC pins the one number deliberately left off it:
// a player who could see the AC would be deciding whether a d6 closes the gap
// rather than whether it is worth spending.
func TestTheAskDoesNotLeakTheAC(t *testing.T) {
	out, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{11}})
	require.NoError(t, err)
	require.NotNil(t, out.Posed)

	raw, err := json.Marshal(out.Posed.Ask)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "target_ac")
	require.NotContains(t, string(raw), "TargetAC")
	require.NotContains(t, string(raw), "against")
}

// poseThenAnswer runs the pose and resumes it with one answer, returning the
// finished strike.
func poseThenAnswer(
	t *testing.T, d20 int, answer Answer, resumeRoller *actionRoller,
) StrikeOutcome {
	t.Helper()
	posed, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{d20}})
	require.NoError(t, err)
	require.NotNil(t, posed.Posed)

	machine, err := Resume(&ResumeInput{
		Pause: *posed.Posed, Answer: answer, Roller: resumeRoller,
	})
	require.NoError(t, err)

	out, err := resolveHeroStrike(t, inspiredHero(t), machine)
	require.NoError(t, err)
	require.Nil(t, out.Posed, "a resumed strike finishes")
	return out.Outcome.(StrikeOutcome)
}

func TestBaneCalculationIsFrozenAcrossInspirationAnswers(t *testing.T) {
	for _, tc := range []struct {
		name           string
		answer         Answer
		resume         *actionRoller
		wantComponents int
	}{
		{name: "keep reuses exact Bane", answer: Decline(), resume: &actionRoller{}, wantComponents: 3},
		{name: "spend appends only Inspiration", answer: Take(""), resume: &actionRoller{damage: [][]int{{4}, {3}}}, wantComponents: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posing := &actionRoller{singles: []int{8}, damage: [][]int{{3}}}
			posed, err := heroSwings(t, banedInspiredHero(t), posing)
			require.NoError(t, err)
			require.NotNil(t, posed.Posed)
			require.Equal(t, 2, posing.calls, "one d20 and one Bane d4 before the pose")

			machine, err := Resume(&ResumeInput{
				Pause: *posed.Posed, Answer: tc.answer, Roller: tc.resume,
			})
			require.NoError(t, err)
			out, err := resolveHeroStrike(t, banedInspiredHero(t), machine)
			require.NoError(t, err)
			calculation := out.Outcome.(StrikeOutcome).Calculation
			require.NotNil(t, calculation)
			require.Len(t, calculation.Components, tc.wantComponents)
			bane := calculation.Components[2]
			require.Equal(t, "bane-caster", bane.Source.SourceID)
			require.Equal(t, []int{3}, bane.Dice.FinalRolls)
			require.True(t, bane.SubtractDice)
			if !tc.answer.Taken() {
				require.Zero(t, tc.resume.calls, "keep neither rerolls nor appends")
			} else {
				require.Equal(t, status.RefOf("inspired").String(), calculation.Components[3].Source.Ref.String())
			}
		})
	}
}

// TestSpendingAddsOneFaceAndCanTurnAMissIntoAHit is the walk's whole point.
// The wolf's AC is 13; an 11 plus 4 is 15, so this hits either way — the case
// that matters is the arithmetic, checked below on the total.
func TestSpendingAddsOneFaceAndCanTurnAMissIntoAHit(t *testing.T) {
	// d20 of 8 plus a bonus of 4 is 12, one short of the wolf's 13. A d6 of 4
	// makes it 16.
	outcome := poseThenAnswer(t, 8, Take(""), &actionRoller{damage: [][]int{{4}, {3}}})

	require.Equal(t, 8, outcome.Roll, "the d20 is not re-rolled")
	require.Equal(t, 16, outcome.Total, "roll plus bonus plus the face")
	require.True(t, outcome.Hit)
	require.Equal(t, 5, outcome.Damage)
}

// TestKeepingLeavesTheTotalAlone — declining costs nothing and changes nothing.
func TestKeepingLeavesTheTotalAlone(t *testing.T) {
	outcome := poseThenAnswer(t, 8, Decline(), &actionRoller{})

	require.Equal(t, 8, outcome.Roll)
	require.Equal(t, 12, outcome.Total, "no face joined it")
	require.False(t, outcome.Hit, "12 is short of the wolf's 13")
	require.Zero(t, outcome.Damage)
}

// TestANaturalOneStillMissesWithTheDie is the arithmetic branch being the ONLY
// one a resume touches. Twenty added to a 1 is still a miss.
func TestANaturalOneStillMissesWithTheDie(t *testing.T) {
	outcome := poseThenAnswer(t, 1, Take(""), &actionRoller{damage: [][]int{{6}}})

	require.Equal(t, 1, outcome.Roll)
	require.Equal(t, 11, outcome.Total, "the face still joins the total")
	require.False(t, outcome.Hit, "a natural 1 always misses")
	require.False(t, outcome.Critical)
}

// TestANaturalTwentyIsUnmoved — the crit is the face of the d20, not the total.
func TestANaturalTwentyIsUnmoved(t *testing.T) {
	outcome := poseThenAnswer(t, 20, Take(""), &actionRoller{damage: [][]int{{3}, {3}, {5}}})

	require.Equal(t, 20, outcome.Roll)
	require.Equal(t, 27, outcome.Total)
	require.True(t, outcome.Hit)
	require.True(t, outcome.Critical)
}

// TestSpendingConsumesTheDieAndKeepingDoesNot is "spent when TAKEN" observed
// on the sheet that comes back, which is the only place it matters.
func TestSpendingConsumesTheDieAndKeepingDoesNot(t *testing.T) {
	for _, tc := range []struct {
		name   string
		answer Answer
		roller *actionRoller
		want   string
	}{
		{"spending takes the die off the sheet", Take(""),
			&actionRoller{damage: [][]int{{4}, {3}}}, "gone"},
		{"keeping leaves it in hand", Decline(), &actionRoller{}, "held"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			posed, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{8}})
			require.NoError(t, err)
			require.NotNil(t, posed.Posed)

			machine, err := Resume(&ResumeInput{
				Pause: *posed.Posed, Answer: tc.answer, Roller: tc.roller,
			})
			require.NoError(t, err)
			out, err := resolveHeroStrike(t, inspiredHero(t), machine)
			require.NoError(t, err)

			require.Equal(t, tc.want, heroDieState(t, out))
		})
	}
}

// heroDieState reads the hero's persisted statuses off the sheets the
// resolution handed back: "gone" when the sheet came back without the die,
// "held" when it still carries one or when the sheet was never dirtied at all
// — which is itself the statement that nothing was spent.
func heroDieState(t *testing.T, out *Output) string {
	t.Helper()
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID != heroID {
			continue
		}
		for _, st := range sheet.Statuses {
			if st.ID == "inspired" {
				return "held"
			}
		}
		return "gone"
	}
	return "held"
}

// TestATamperedFrozenBlobIsRefused — every way of lying about what was rolled.
func TestATamperedFrozenBlobIsRefused(t *testing.T) {
	posed, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{11}})
	require.NoError(t, err)
	require.NotNil(t, posed.Posed)

	h, err := readFrozen(posed.Posed.Frozen)
	require.NoError(t, err)
	var frozen frozenStrikeStatus
	require.NoError(t, decodeState(h, &frozen))
	require.NotNil(t, frozen.Test)
	require.NotNil(t, frozen.Test.Die)

	// resumeAndRun resumes in and runs the strike, as a host does: a refusal
	// may come at Resume or at the resumed Start.
	resumeAndRun := func(in *ResumeInput) error {
		machine, err := Resume(in)
		if err != nil {
			return err
		}
		_, err = resolveHeroStrike(t, inspiredHero(t), machine)
		return err
	}
	withDie := func(edit func(d *d20Rolled)) frozenStrikeStatus {
		bad := frozen
		test := *frozen.Test
		die := *frozen.Test.Die
		edit(&die)
		test.Die = &die
		bad.Test = &test
		return bad
	}

	t.Run("a d20 outside 1-20", func(t *testing.T) {
		bad := withDie(func(d *d20Rolled) { d.Face, d.Faces, d.Total = 21, []int{21}, 21+d.Modifier })
		require.ErrorIs(t, resumeAndRun(resumeStatusOf(t, h, *posed.Posed, bad, Take(""))), ErrBadFrozen)
	})

	t.Run("a total that disagrees with the frozen calculation", func(t *testing.T) {
		bad := withDie(func(d *d20Rolled) { d.Total += 7 })
		require.ErrorIs(t, resumeAndRun(resumeStatusOf(t, h, *posed.Posed, bad, Take(""))), ErrBadFrozen)
	})

	t.Run("a machine this build did not write", func(t *testing.T) {
		in := resumeStatusOf(t, h, *posed.Posed, frozen, Take(""))
		raw, err := json.Marshal(frozenHeader{V: PauseVersion, Machine: "walk.paused", Kind: h.Kind, State: h.State})
		require.NoError(t, err)
		in.Pause.Frozen = raw
		require.ErrorIs(t, resumeAndRun(in), ErrBadFrozen)
	})

	t.Run("a version this build did not write", func(t *testing.T) {
		in := resumeStatusOf(t, h, *posed.Posed, frozen, Take(""))
		raw, err := json.Marshal(frozenHeader{V: 99, Machine: h.Machine, Kind: h.Kind, State: h.State})
		require.NoError(t, err)
		in.Pause.Frozen = raw
		require.ErrorIs(t, resumeAndRun(in), ErrStalePause)
	})

	t.Run("a kind the pause does not state", func(t *testing.T) {
		in := resumeStatusOf(t, h, *posed.Posed, frozen, Take(""))
		in.Pause.Kind = PauseSaveRoll
		require.ErrorIs(t, resumeAndRun(in), ErrBadFrozen)
	})

	t.Run("an offer posed to somebody other than the roller", func(t *testing.T) {
		bad := frozen
		courier := *frozen.Courier
		courier.Chooser = "somebody-else"
		bad.Courier = &courier
		require.ErrorIs(t, resumeAndRun(resumeStatusOf(t, h, *posed.Posed, bad, Take(""))), ErrNotOffered)
	})

	t.Run("an answer this machine did not pose", func(t *testing.T) {
		require.ErrorIs(t, resumeAndRun(resumeStatusOf(t, h, *posed.Posed, frozen, Take("counterspell"))), ErrNotOffered)
	})

	t.Run("no roller", func(t *testing.T) {
		in := resumeStatusOf(t, h, *posed.Posed, frozen, Decline())
		in.Roller = nil
		_, err := Resume(in)
		require.ErrorIs(t, err, ErrNoRoller)
	})

	t.Run("nothing at all", func(t *testing.T) {
		_, err := Resume(nil)
		require.ErrorIs(t, err, ErrNilInput)
		_, err = Resume(&ResumeInput{Answer: Decline(), Roller: dice.NewRoller()})
		require.ErrorIs(t, err, ErrBadFrozen)
	})
}

// resumeStatusOf re-freezes an edited strike state behind a fresh header
// (h's machine and kind) on the pause it came from.
func resumeStatusOf(t *testing.T, h frozenHeader, pause Pause, frozen frozenStrikeStatus, answer Answer) *ResumeInput {
	t.Helper()
	raw, err := writeFrozen(h.Machine, h.Kind, frozen)
	require.NoError(t, err)
	pause.Frozen = raw
	return &ResumeInput{Pause: pause, Answer: answer, Roller: dice.NewRoller()}
}
