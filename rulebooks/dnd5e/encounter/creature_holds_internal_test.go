// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// creature_holds_internal_test.go is A CREATURE STARTS THE RUN HOLDING A THING
// (rpg-project#1494, story #1448), the encounter's half: a member's
// `HoldsProps` are in its hands from the first moment, on no map, with no beat,
// written as the two facts a pick-up writes. The hall is the key hall of
// lock_key_internal_test.go (alice, bob and a guard, two locked doors, a
// servant-key and a cellar-key on the floor) with the guard holding the
// servant-key. A member holds nothing by a written fact: every state here is
// reached by the door the engine offers.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// chHall is the key hall with the guard (lwG1) holding the props given.
func chInput(t *testing.T, props ...PropID) (*SetupInput, *rsStanding) {
	t.Helper()
	in := keyHallInput(t, keyAndPick)
	standing := &rsStanding{down: map[MemberID]bool{}}
	in.Participation = standing
	for i := range in.Members {
		if in.Members[i].ID == lwG1 {
			in.Members[i].HoldsProps = props
		}
	}

	return in, standing
}

func chOpen(t *testing.T, props ...PropID) (*Encounter, Capabilities, *rsStanding) {
	t.Helper()
	in, standing := chInput(t, props...)
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc, in.Capabilities, standing
}

// propsOnTheMapOf is the ids of the props the atlas shows: the truth every map
// is drawn from, which leaves out a prop somebody holds.
func propsOnTheMapOf(t *testing.T, enc *Encounter, _ MemberID) []PropID {
	t.Helper()
	atlas, err := enc.Atlas()
	require.NoError(t, err)
	out := []PropID{}
	for _, p := range atlas.Props {
		out = append(out, p.ID)
	}

	return out
}

// TEST 3: at the first moment the guard holds the key and no map shows it; the
// prop on the floor is on a member's map. The positive stands beside the absence.
func TestACreatureHoldsItsKeyFromTheFirstMomentAndItIsOnNoMap(t *testing.T) {
	enc, _, _ := chOpen(t, hkServant)

	held, err := enc.HeldProps(&ViewInput{Member: lwG1})
	require.NoError(t, err)
	require.Equal(t, []PropID{hkServant}, held, "the guard holds the key")
	onTheMap := propsOnTheMapOf(t, enc, "alice")
	require.Contains(t, onTheMap, hkCellar, "the other key lies on the floor, on alice's map")
	require.NotContains(t, onTheMap, hkServant, "and the one in the guard's hands is on no map")
	got, ok := enc.HeldKeyFor(lwG1, lkGateA)
	require.True(t, ok, "the scene answers for it: the guard holds the lock's key")
	require.Equal(t, "servant-key", got.Key)
}

// TEST 4: a member's Hold of the key is refused ErrAlreadyHeld; nothing is
// written; the key on the floor is held as ever.
func TestAMemberCannotHoldWhatACreatureHolds(t *testing.T) {
	enc, _, _ := chOpen(t, hkServant)
	before, err := json.Marshal(enc.ToData())
	require.NoError(t, err)

	_, err = enc.Hold(&HoldInput{Member: "alice", Target: hkServant, Range: 3})

	require.ErrorIs(t, err, ErrAlreadyHeld)
	after, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	require.Equal(t, string(before), string(after), "nothing was written")
	keyHold(t, enc, "bob", hkCellar)
	require.Contains(t, enc.heldPropsOf("bob"), hkCellar, "and the other key is held as ever")
}

// TEST 5: no beat was written for the starting holding: the run's record has the
// beats a launch writes (scene-opened) and no `held` beat.
func TestNoBeatIsWrittenForAStartingHolding(t *testing.T) {
	enc, _, _ := chOpen(t, hkServant)

	story, err := enc.Story(&StoryInput{Audience: "alice"})
	require.NoError(t, err)
	beats := []string{}
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if name, ok := beat["beat"].(string); ok {
			beats = append(beats, name)
		}
	}
	require.Contains(t, beats, BeatSceneOpened, "a launch writes its scene-opened beat")
	require.NotContains(t, beats, BeatHeld, "and nobody saw the guard pick the key up")
}

// TEST 7: a creature that joins later with a prop holds it on arrival.
func TestAJoinerHoldsItsPropOnArrival(t *testing.T) {
	enc, _, _ := chOpen(t)
	require.Contains(t, propsOnTheMapOf(t, enc, "alice"), hkCellar, "precondition: the key lies on the floor")

	_, err := enc.Join(&JoinInput{
		Member: "carol", Kind: KindMonster, Cell: enc.field.cellAt(spatial.Position{X: 5, Y: 3}), HoldsProps: []PropID{hkCellar},
	})

	require.NoError(t, err)
	held, err := enc.HeldProps(&ViewInput{Member: "carol"})
	require.NoError(t, err)
	require.Equal(t, []PropID{hkCellar}, held)
	require.NotContains(t, propsOnTheMapOf(t, enc, "alice"), hkCellar, "and it is on no map")
}

// TEST 9: save and load at the first moment: the guard still holds the key and it
// is still on no map.
func TestAStartingHoldingSurvivesASaveAndLoad(t *testing.T) {
	enc, caps, _ := chOpen(t, hkServant)

	loaded := reload(t, enc, caps)

	held, err := loaded.HeldProps(&ViewInput{Member: lwG1})
	require.NoError(t, err)
	require.Equal(t, []PropID{hkServant}, held, "still the guard's")
	onTheMap := propsOnTheMapOf(t, loaded, "alice")
	require.Contains(t, onTheMap, hkCellar)
	require.NotContains(t, onTheMap, hkServant)
}

// A starting holding that could never be met is refused when the run is built,
// each in its own sentence; a joiner's too, before anything is written.
func TestAStartingHoldingIsRefusedWhereItCannotBeMet(t *testing.T) {
	no := false
	for name, tc := range map[string]struct {
		props   []PropID
		more    func(in *SetupInput)
		message string
	}{
		"a prop the field does not have": {[]PropID{"no-such-key"}, nil, `names no prop of this field`},
		"a prop nobody can pick up": {[]PropID{"scenery"}, func(in *SetupInput) {
			in.Field.Props = append(in.Field.Props, PropInput{
				ID: "scenery", Ref: "dnd5e:props:test:scenery", At: spatial.Position{X: 6, Y: 2}, BlocksMovement: &no, BlocksLineOfSight: &no,
			})
		}, `which nobody can pick up`},
		"one prop in two creatures": {[]PropID{hkServant}, func(in *SetupInput) {
			for i := range in.Members {
				if in.Members[i].ID == "bob" {
					in.Members[i].Kind = KindMonster
					in.Members[i].HoldsProps = []PropID{hkServant}
				}
			}
		}, `a thing is one object and has one holder`},
		"a prop that arrives": {[]PropID{hkServant}, func(in *SetupInput) {
			for i := range in.Field.Props {
				if in.Field.Props[i].ID == hkServant {
					in.Field.Props[i].Arrives = TriggerRound{Round: 3}
				}
			}
		}, `waiting to arrive`},
		"a party member": {nil, func(in *SetupInput) {
			for i := range in.Members {
				if in.Members[i].ID == "alice" {
					in.Members[i].HoldsProps = []PropID{hkCellar}
				}
			}
		}, `a party member`},
	} {
		t.Run(name, func(t *testing.T) {
			in, _ := chInput(t, tc.props...)
			if tc.more != nil {
				tc.more(in)
			}

			_, err := NewEncounter(in)

			require.ErrorIs(t, err, ErrBadMember)
			require.Contains(t, err.Error(), tc.message)
		})
	}

	t.Run("a joiner naming a prop somebody holds", func(t *testing.T) {
		enc, _, _ := chOpen(t, hkServant)
		before, err := enc.NextStorySeq()
		require.NoError(t, err)

		_, err = enc.Join(&JoinInput{
			Member: "carol", Kind: KindMonster, Cell: enc.field.cellAt(spatial.Position{X: 5, Y: 3}), HoldsProps: []PropID{hkServant},
		})

		require.ErrorIs(t, err, ErrBadMember)
		after, err := enc.NextStorySeq()
		require.NoError(t, err)
		require.Equal(t, before, after, "nothing was written")
		_, ok := enc.members["carol"]
		require.False(t, ok, "and carol did not join")
	})
}
