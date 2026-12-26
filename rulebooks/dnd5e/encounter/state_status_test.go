// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// state_status_test.go pins A CREATURE'S MACHINE STATE GIVES A STATUS
// (rpg-project#989, slice rpg-project#1326): entering the state works out who
// receives the status NOW and holds the giving DUE for the host; the encounter
// applies nothing. Internal, because the intel store, the saved form and the
// live due list are the composition's own.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

const ssStatus = "marched-to-the-cells"

// ssGrant is the status the guard's state gives, to the word given.
func ssGrant(to string) StatusGrant {
	return StatusGrant{ID: ssStatus, To: to}
}

// ssGives is one consequence that gives the status to the word given.
func ssGives(to string) Consequence {
	g := ssGrant(to)

	return Consequence{ApplyStatus: &g}
}

// ssDue is the givings due now, taken: the members, in the order taken.
func ssDue(t *testing.T, enc *Encounter) []DueStatus {
	t.Helper()

	return enc.TakeDueStatuses()
}

func ssMembers(due []DueStatus) []MemberID {
	var out []MemberID
	for _, d := range due {
		out = append(out, d.Status.Member)
	}

	return out
}

// Test 3: entering the state makes it due, and a take hands it over once.
func TestEnteringAStateMakesItsStatusDue(t *testing.T) {
	enc := soHall(t, everyoneSeesTheWholeMap{}, soGuardIn(t, map[string][]Consequence{"wary": {ssGives(WhoTheOneNamed)}}))
	require.False(t, enc.HasDueStatuses(), "precondition: nothing is due before the step")

	soClaim(t, enc, false)

	require.Equal(t, "wary", stateOf(enc, soGuard))
	require.True(t, enc.HasDueStatuses(), "entering wary gave a status")
	due := enc.TakeDueStatuses()
	require.Equal(t, []DueStatus{{
		By: soGuard, State: "wary", Status: GrantedStatus{Member: "alice", Grant: ssGrant(WhoTheOneNamed), From: StatusOrigin{Kind: StatusOriginMember, ID: string(soGuard)}},
	}}, due)
	require.Empty(t, enc.TakeDueStatuses(), "a second take hands over nothing")
	require.False(t, enc.HasDueStatuses(), "and nothing is due after a take")
}

// Test 4: who is worked out when the state is entered.
func TestAStatesStatusIsGivenToThePartyItSeesNow(t *testing.T) {
	enc, _, _ := spHall(t, []Consequence{ssGives(string(RecognitionPartyInSight))}, false)

	spSays(t, enc, "alice")

	require.Equal(t, []MemberID{"alice", "bob"}, ssMembers(ssDue(t, enc)),
		"alice and bob are in his sight and in alice's party; carol is out of his sight; dave is no one of the party")
}

func TestAStatesStatusIsGivenToTheGone(t *testing.T) {
	enc, sight, _ := spHall(t, []Consequence{ssGives(WhoTheGone)}, false)
	spRange(t, enc, sight, spWide)
	spRange(t, enc, sight, spNear) // bob goes out of his sight; his record is kept

	spSays(t, enc, "alice")

	require.Equal(t, []MemberID{"bob"}, ssMembers(ssDue(t, enc)),
		"bob was seen and is not now; alice is seen now; carol was never seen")
}

// A member named twice by the same state in one batch is due once.
func TestAStatusTwiceFromOneStateIsDueOnce(t *testing.T) {
	enc := soHall(t, everyoneSeesTheWholeMap{},
		soGuardIn(t, map[string][]Consequence{"wary": {ssGives(WhoTheOneNamed), ssGives(WhoTheOneNamed)}}))

	soClaim(t, enc, false)

	require.Equal(t, []MemberID{"alice"}, ssMembers(ssDue(t, enc)))
}

// Test 5: nobody named, nothing due, no error.
func TestAStatusOnABeatThatNamesNobodyIsDueToNobody(t *testing.T) {
	enc := soHall(t, soSight{soBlind: 0},
		soGuardIn(t, nil),
		soListener(t, soBlind, 3, 2, soRecipe(t), map[string][]Consequence{"wary": {ssGives(WhoTheOneNamed)}}),
	)

	soClaim(t, enc, false) // does not error

	require.Equal(t, "wary", stateOf(enc, soBlind), "he caught the words, so his machine stepped")
	require.False(t, enc.HasDueStatuses(), "but he saw nobody, so nobody is named")
	require.Empty(t, enc.TakeDueStatuses())
}

// Test 6: the encounter applies nothing. The same step with and without the
// status leaves the saved form the same but for the outcomes written on the
// member: positions, the clock, the record, what the members hold.
func TestAStatesStatusChangesNothingInTheEncounter(t *testing.T) {
	saved := func(outcomes map[string][]Consequence) (string, []string) {
		enc := soHall(t, everyoneSeesTheWholeMap{}, soGuardIn(t, outcomes))
		soClaim(t, enc, false)
		data := enc.ToData()
		for i := range data.Members {
			data.Members[i].Outcomes = nil
		}
		raw, err := json.Marshal(data)
		require.NoError(t, err)
		// Two runs mint different record ids: the rest must be equal.
		var doc map[string]any
		require.NoError(t, json.Unmarshal(raw, &doc))
		for _, entry := range doc["log"].(map[string]any)["entries"].([]any) {
			delete(entry.(map[string]any), "id")
		}
		raw, err = json.Marshal(doc)
		require.NoError(t, err)
		story, err := enc.Story(&StoryInput{Audience: "alice"})
		require.NoError(t, err)
		var told []string
		for _, entry := range story {
			told = append(told, string(entry.Payload))
		}

		return string(raw), told
	}

	without, withoutStory := saved(nil)
	with, withStory := saved(map[string][]Consequence{"wary": {ssGives(WhoTheOneNamed)}})

	require.JSONEq(t, without, with, "positions, clock, record and holdings are the same")
	require.Equal(t, withoutStory, withStory, "and so is what alice is told")
}

// Test 7: a note and a status in one state do both.
func TestAStateWithANoteAndAStatusDoesBoth(t *testing.T) {
	enc := soHall(t, everyoneSeesTheWholeMap{},
		soGuardIn(t, map[string][]Consequence{"wary": {soNote(soLied), ssGives(WhoTheOneNamed)}}))

	soClaim(t, enc, false)

	require.True(t, enc.recognizes(soGuard, "alice", soLied), "the note is held as it was")
	require.Equal(t, []MemberID{"alice"}, ssMembers(ssDue(t, enc)), "and the status is due")
}

// Test 8: what is due is not saved.
func TestWhatIsDueIsNotSaved(t *testing.T) {
	in := postedSetup(everyoneSeesTheWholeMap{}, soGuardIn(t, map[string][]Consequence{"wary": {ssGives(WhoTheOneNamed)}}))
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	soClaim(t, enc, false)
	require.True(t, enc.HasDueStatuses())

	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var data EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: in.Capabilities})
	require.NoError(t, err)

	require.False(t, loaded.HasDueStatuses(), "a save with givings still due loses them")
	require.True(t, enc.HasDueStatuses(), "the live encounter still holds them")
	require.Len(t, enc.TakeDueStatuses(), 1)
}

// Test 2, the engine's half: every refusal, from the one judge, at install,
// at the producer's check and on load.
func TestAStatesStatusIsRefused(t *testing.T) {
	timed := recipe(t, "calm", map[string]machine.State{
		"calm": {Transitions: []machine.Transition{{On: beatTime, To: "wary"}}},
		"wary": {Transitions: []machine.Transition{{On: beatTime, To: "calm"}}},
	})
	with := func(f func(g *StatusGrant)) map[string][]Consequence {
		g := ssGrant(WhoTheOneNamed)
		f(&g)

		return map[string][]Consequence{"wary": {{ApplyStatus: &g}}}
	}
	for _, tc := range []struct {
		name     string
		recipe   *machine.Recipe
		outcomes map[string][]Consequence
		sentence string
	}{
		{"to speaker", soRecipe(t), with(func(g *StatusGrant) { g.To = "speaker" }),
			`state outcome "wary" consequence 0 gives status "marched-to-the-cells" to "speaker": who receives it is one of`},
		{"to itself", soRecipe(t), with(func(g *StatusGrant) { g.To = WhoItself }),
			`state outcome "wary" consequence 0 gives status "marched-to-the-cells" to "itself": who receives it is one of`},
		{"no receiver", soRecipe(t), with(func(g *StatusGrant) { g.To = "" }),
			`state outcome "wary" consequence 0 gives status "marched-to-the-cells" with no receiver`},
		{"no id", soRecipe(t), with(func(g *StatusGrant) { g.ID = "" }),
			`state outcome "wary" consequence 0 gives a status with no id`},
		{"until out of range", soRecipe(t), with(func(g *StatusGrant) { g.Until = &StatusUntil{Rounds: 0} }),
			`state outcome "wary" consequence 0 gives status "marched-to-the-cells"`},
		{"two kinds", soRecipe(t), map[string][]Consequence{"wary": {func() Consequence {
			c := ssGives(WhoTheOneNamed)
			c.Tells = "secret"

			return c
		}()}}, `state outcome "wary" consequence 0 is of two kinds: one consequence is one kind`},
		{"a beat that names nobody", timed, with(func(*StatusGrant) {}),
			"state outcome \"wary\" consequence 0 gives a status to `the_one_named`, and the recipe enters \"wary\" on `time`, " +
				"which names nobody: it is read on heard, seen, topic, topic:, status_given:, status_ended:, barred and approached"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateStateOutcomes(tc.recipe, tc.outcomes)
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.sentence)

			member := soListener(t, soGuard, 3, 2, tc.recipe, tc.outcomes)
			_, err = NewEncounter(postedSetup(everyoneSeesTheWholeMap{}, member))
			require.ErrorIs(t, err, ErrBadMember, "install refuses it")
			require.Contains(t, err.Error(), tc.sentence)

			_, err = CheckBehaviors(&CheckBehaviorsInput{Behaviors: *member.Behaviors, Outcomes: tc.outcomes})
			require.ErrorIs(t, err, ErrBadMember, "the producer's check refuses it")
		})
	}

	t.Run("the three words, and no others", func(t *testing.T) {
		require.Equal(t, []string{WhoTheOneNamed, string(RecognitionPartyInSight), WhoTheGone}, WhoWordsIn(WhoInStateApplyStatusTo))
		for _, w := range WhoWordsIn(WhoInStateApplyStatusTo) {
			word, ok := WhoWordAt(WhoInStateApplyStatusTo, w)
			require.True(t, ok)
			require.Equal(t, WhoReceiver, word.Role)
			require.NotEmpty(t, word.Label)
		}
	})
}

// WHAT THE GIVING NAMES RIDES TO THE HOST (rpg-project#1932): a state's grant
// that fills the status's `place` hands it over on the due giving, as
// written, and the giving handed out shares no map with the encounter's.
func TestAStatesDueStatusCarriesItsPlace(t *testing.T) {
	g := ssGrant(WhoTheOneNamed)
	g.With = map[string]any{"place": "region-cells"}
	enc := soHall(t, everyoneSeesTheWholeMap{}, soGuardIn(t, map[string][]Consequence{"wary": {{ApplyStatus: &g}}}))
	g.With["place"] = "changed after setup"

	soClaim(t, enc, false)

	due := enc.TakeDueStatuses()
	require.Len(t, due, 1)
	require.Equal(t, map[string]any{"place": "region-cells"}, due[0].Status.Grant.With, "the place as the site wrote it")
}
