// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// select_internal_test.go holds the encounter's half of "a list of rows says
// how it selects" (rpg-project#1717): a bound routine names, per list, `first`
// or `roll`; the machine selects that way, the run saves it, a load that
// disagrees is refused, and the `answered` beat says which.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// noDie fails the test the moment anything rolls it: under `first` no die is
// rolled at the list's own level.
type noDie struct{ t *testing.T }

func (d noDie) Roll(context.Context, int) (int, error) {
	d.t.Fatal("a `first` list rolled the die")
	return 0, nil
}

func (d noDie) RollN(context.Context, int, int) ([]int, error) {
	d.t.Fatal("a `first` list rolled the die")
	return nil, nil
}

// faceDie always lands the same face.
type faceDie struct{ face int }

func (d faceDie) Roll(context.Context, int) (int, error) { return d.face, nil }
func (d faceDie) RollN(_ context.Context, count, _ int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = d.face
	}
	return out, nil
}

var (
	rowZero = hostRow(`{"card":3}`)
	rowOne  = hostRow(`{"card":4}`)
)

// selectingHall is a guard whose `hand` list selects by method (the empty
// method names nothing, as a list that never said).
func selectingHall(t *testing.T, method behavior.Method) *Encounter {
	t.Helper()

	return landHall(t, selectingRoutine(t, method))
}

func selectingRoutine(t *testing.T, method behavior.Method) *BehaviorInput {
	t.Helper()
	in := handRoutine(dealtRecipe(t, "dealt", nil), rowZero, rowOne)
	if method != "" {
		in.Instances[0].Selects = map[behavior.AnswerKey]behavior.Method{"hand": method}
	}

	return in
}

func landWith2(die dice.Roller) *LandInput {
	in := landDealt("")
	in.Die = die

	return in
}

func TestAFirstListTakesRowZeroEveryTimeAndRollsNothing(t *testing.T) {
	// Positive first: the same two rows under roll DO roll, and land where the die says.
	out, err := selectingHall(t, "").Land(landWith2(faceDie{face: 200}))
	require.NoError(t, err)
	require.JSONEq(t, `{"card":4}`, string(out.Answer), "a list that names no method rolls: the top face is row 1")

	enc := selectingHall(t, behavior.MethodFirst)
	for range 3 {
		out, err = enc.Land(landWith2(noDie{t: t}))
		require.NoError(t, err)
		require.JSONEq(t, `{"card":3}`, string(out.Answer), "both rows hold; first takes row 0 and never rolls")
	}
}

func TestARollListNamedOutLoudLandsWhereTheDieSays(t *testing.T) {
	out, err := selectingHall(t, behavior.MethodRoll).Land(landWith2(faceDie{face: 200}))
	require.NoError(t, err)
	require.JSONEq(t, `{"card":4}`, string(out.Answer))
}

func TestAMethodIsSavedWithTheRoutineOnlyWhenItIsFirst(t *testing.T) {
	save := func(method behavior.Method) string {
		raw, err := json.Marshal(selectingHall(t, method).ToData())
		require.NoError(t, err)

		return string(raw)
	}
	require.Contains(t, save(behavior.MethodFirst), `"selects":{"hand":"first"}`, "positive first: first is written down")
	require.NotContains(t, save(""), `"selects"`, "a list that never said carries no field")
	require.NotContains(t, save(behavior.MethodRoll), `"selects"`, "roll written out carries no field either")
	require.Equal(t, definitionOf(t, ""), definitionOf(t, behavior.MethodRoll), "and the same saved definition")
}

func definitionOf(t *testing.T, method behavior.Method) string {
	t.Helper()
	for _, m := range selectingHall(t, method).ToData().Members {
		if m.ID == lGuard {
			return m.Behaviors.Definition
		}
	}
	require.Fail(t, "no guard")

	return ""
}

func TestAListWithNoOpenRowAnswersNothingUnderEitherMethod(t *testing.T) {
	for _, method := range []behavior.Method{"", behavior.MethodFirst} {
		in := landSetup(selectingRoutine(t, method))
		shut := cards()
		shut.open = func(*behavior.Answer, behavior.Facts) bool { return false }
		in.Senders = []Sender{shut}
		enc, err := NewEncounter(in)
		require.NoError(t, err)
		out, err := enc.Land(landWith2(noDie{t: t}))
		require.NoError(t, err)
		require.False(t, out.Answered, "method %q: nothing open, nothing answered, nothing rolled", method)
	}
}

func TestTheMethodRollWrittenOutNeedsNoFieldToLoadAsRoll(t *testing.T) {
	// A routine saved before methods existed: no `selects`. It loads, and rolls.
	enc := selectingHall(t, "")
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	require.NotContains(t, string(raw), "selects")
	loaded := selectReload(t, raw)
	out, err := loaded.Land(landWith2(faceDie{face: 200}))
	require.NoError(t, err)
	require.JSONEq(t, `{"card":4}`, string(out.Answer))
}

func selectReload(t *testing.T, raw []byte) *Encounter {
	t.Helper()
	loaded, err := trySelectReload(raw)
	require.NoError(t, err)

	return loaded
}

func trySelectReload(raw []byte) (*Encounter, error) {
	var data EncounterData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	caps := wakeCapabilities(&askedDriver{inner: BehaviorDriver{}})
	caps.Sheets = earsSheets{}
	caps.Sight = everyoneSeesTheWholeMap{}

	return LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: caps, Senders: []Sender{cards()}})
}

func TestAFirstRunSavedMidwayIsStillFirstWhenLoaded(t *testing.T) {
	enc := selectingHall(t, behavior.MethodFirst)
	_, err := enc.Land(landWith2(noDie{t: t}))
	require.NoError(t, err)
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)

	loaded := selectReload(t, raw)
	out, err := loaded.Land(landWith2(noDie{t: t}))
	require.NoError(t, err)
	require.JSONEq(t, `{"card":3}`, string(out.Answer), "still first after the load: row 0, no die")
}

func TestASavedRunWhoseMethodChangedIsRefusedAtLoadByName(t *testing.T) {
	enc := selectingHall(t, behavior.MethodFirst)
	_, err := enc.Land(landWith2(noDie{t: t}))
	require.NoError(t, err)
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	_, err = trySelectReload(raw)
	require.NoError(t, err, "positive first: the untouched save loads")

	for name, changed := range map[string]string{
		"first became roll": strings.Replace(string(raw), `"selects":{"hand":"first"}`, `"selects":{"hand":"roll"}`, 1),
		"first was dropped": strings.Replace(string(raw), `,"selects":{"hand":"first"}`, ``, 1),
	} {
		require.True(t, changed != string(raw), name)
		_, err = trySelectReload([]byte(changed))
		require.ErrorIs(t, err, ErrBadMember, name)
		require.ErrorContains(t, err, `the list "hand" of "policy" selects by`, name)
	}

	// The other way: a roll run saved, a `first` written in.
	rollRaw, err := json.Marshal(selectingHall(t, "").ToData())
	require.NoError(t, err)
	_, err = trySelectReload(rollRaw)
	require.NoError(t, err)
	wrote := strings.Replace(string(rollRaw), `"lists":{"hand":"cards"}`, `"lists":{"hand":"cards"},"selects":{"hand":"first"}`, 1)
	require.True(t, wrote != string(rollRaw))
	_, err = trySelectReload([]byte(wrote))
	require.ErrorIs(t, err, ErrBadMember)
	require.ErrorContains(t, err, `the list "hand" of "policy" selects by`)
}

func TestAnUnknownMethodIsRefusedByTheEngineWithTheSitesSentence(t *testing.T) {
	_, err := newBehaviorRuntime(selectingRoutine(t, behavior.MethodFirst), nil, withCards(t))
	require.NoError(t, err, "positive first: a known method binds")

	_, err = newBehaviorRuntime(selectingRoutine(t, "newest"), nil, withCards(t))
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorContains(t, err, SelectMethodRefusal("newest"))
	require.ErrorContains(t, err, `the list "hand"`)
}

func TestAMethodForAListTheRoutineLacksIsRefused(t *testing.T) {
	in := selectingRoutine(t, behavior.MethodFirst)
	in.Instances[0].Selects["elsewhere"] = behavior.MethodFirst
	_, err := newBehaviorRuntime(in, nil, withCards(t))
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorContains(t, err, `a method is named for the list "elsewhere", and the routine has no such list`)
}

func TestTheAnsweredBeatOfAFirstListNamesItAndCarriesNoDie(t *testing.T) {
	enc := selectingHall(t, behavior.MethodFirst)
	_, err := enc.Land(landWith2(noDie{t: t}))
	require.NoError(t, err)
	beats := landRecord(t, enc, BeatAnswered)
	require.Len(t, beats, 1)
	require.Equal(t, "first", beats[0]["method"])
	require.NotContains(t, beats[0], "roll")
	require.NotContains(t, beats[0], "of")
	require.EqualValues(t, 0, beats[0]["entry"], "it still says which row")
}

func TestTheAnsweredBeatOfARollListIsWhatItAlwaysWas(t *testing.T) {
	for _, method := range []behavior.Method{"", behavior.MethodRoll} {
		enc := selectingHall(t, method)
		_, err := enc.Land(landWith2(faceDie{face: 200}))
		require.NoError(t, err)
		beats := landRecord(t, enc, BeatAnswered)
		require.Len(t, beats, 1)
		require.NotContains(t, beats[0], "method", "no new field for a list that rolls")
		require.EqualValues(t, 200, beats[0]["roll"])
		require.EqualValues(t, 200, beats[0]["of"])
	}
}
