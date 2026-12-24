// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"github.com/stretchr/testify/require"
)

const (
	shownSway   = "dnd5e:activities:drunken-sway"
	shownSlump  = "dnd5e:activities:slumped"
	shownFlames = "dnd5e:visuals:flames"
	shownSmoke  = "dnd5e:visuals:smoke"
	shownFrost  = "dnd5e:visuals:frost"
)

// statusHost is a host that answers the optional question of the Conditions
// seam, and counts how often it was asked.
type statusHost struct {
	UnobservedEquipment
	shown map[MemberID]StatusShown
	asked int
}

func (h *statusHost) StatusShows(members []MemberID) (map[MemberID]StatusShown, error) {
	h.asked++
	out := make(map[MemberID]StatusShown, len(members))
	for _, id := range members {
		if shown, ok := h.shown[id]; ok {
			out[id] = StatusShown{Activity: shown.Activity, Visuals: append([]string(nil), shown.Visuals...)}
		}
	}
	return out, nil
}

// reachOf is the Sight capability with one range per member, in cells.
type reachOf map[MemberID]int

func (r reachOf) Sight(members []MemberID) (map[MemberID]int, error) {
	out := make(map[MemberID]int, len(members))
	for _, id := range members {
		out[id] = r[id]
	}
	return out, nil
}

// shownEncounter is a room with alice and bob who see each other, and carol,
// who stands in the far corner and sees nothing. Bob's statuses are the host's.
func shownEncounter(t *testing.T, conditions Conditions, extra ...MemberInput) *Encounter {
	t.Helper()
	caps := appearanceTestCapabilities()
	caps.Sight = reachOf{"alice": 100, "bob": 100, "carol": 0, "goblin": 100}
	caps.Conditions = conditions
	members := append([]MemberInput{
		{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
		{ID: "carol", Kind: KindPlayer, Position: spatial.Position{X: 9, Y: 9}},
	}, extra...)
	enc, err := NewEncounter(&SetupInput{
		Field:        FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("shown-room", 0, 0, 10, 10)}},
		Members:      members,
		Endings:      []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: caps,
	})
	require.NoError(t, err)
	return enc
}

func swaying() map[MemberID]StatusShown {
	return map[MemberID]StatusShown{"bob": {Activity: shownSway, Visuals: []string{shownFlames, shownSmoke}}}
}

func TestSightCapturesWhatAStatusShows(t *testing.T) {
	enc := shownEncounter(t, &statusHost{shown: swaying()})

	seen, current, held := heldBy(t, enc, "alice", "bob")
	require.True(t, held)
	require.True(t, current)
	require.Equal(t, shownSway, seen.StatusActivityRef)
	require.Equal(t, []string{shownFlames, shownSmoke}, seen.StatusVisualRefs)

	_, _, heldByCarol := heldBy(t, enc, "carol", "bob")
	require.False(t, heldByCarol, "an observer who cannot see the member holds nothing of what it shows")
}

func TestWhatAStatusShowsIsDeliveredToTheObserver(t *testing.T) {
	enc := shownEncounter(t, &statusHost{shown: swaying()})

	holdings, err := enc.View(&ViewInput{Member: "alice"})
	require.NoError(t, err)
	var delivered SightTestimony
	for _, h := range holdings {
		if h.Subject == "bob" {
			var ok bool
			delivered, ok = DecodeSightTestimony(h.Payload)
			require.True(t, ok)
		}
	}
	require.Equal(t, shownSway, delivered.StatusActivityRef)
	require.Equal(t, []string{shownFlames, shownSmoke}, delivered.StatusVisualRefs)
}

func TestAMemoryKeepsWhatItLastSawAShowing(t *testing.T) {
	host := &statusHost{shown: swaying()}
	enc := shownEncounter(t, host)
	seen, _, _ := heldBy(t, enc, "alice", "bob")
	require.Equal(t, shownSway, seen.StatusActivityRef)

	enc.sight = reachOf{"alice": 0, "bob": 100}
	_, err := enc.rebuildPercepts(enc.rosterIDs())
	require.NoError(t, err)
	host.shown = map[MemberID]StatusShown{"bob": {Activity: shownSlump, Visuals: []string{shownFrost}}}
	_, err = enc.rebuildPercepts(enc.rosterIDs())
	require.NoError(t, err)

	memory, current, held := heldBy(t, enc, "alice", "bob")
	require.True(t, held)
	require.False(t, current)
	require.Equal(t, shownSway, memory.StatusActivityRef, "what it last saw, never the newer answer")
	require.Equal(t, []string{shownFlames, shownSmoke}, memory.StatusVisualRefs)

	enc.sight = reachOf{"alice": 100, "bob": 100}
	_, err = enc.rebuildPercepts(enc.rosterIDs())
	require.NoError(t, err)
	again, current, _ := heldBy(t, enc, "alice", "bob")
	require.True(t, current)
	require.Equal(t, shownSlump, again.StatusActivityRef)
	require.Equal(t, []string{shownFrost}, again.StatusVisualRefs)
}

func TestARecheckCapturesTheNewShowingAndNothingElseDoes(t *testing.T) {
	host := &statusHost{shown: swaying()}
	enc := shownEncounter(t, host)
	seen, _, _ := heldBy(t, enc, "alice", "bob")
	require.Equal(t, shownSway, seen.StatusActivityRef)

	host.shown = map[MemberID]StatusShown{"bob": {Activity: shownSlump, Visuals: []string{shownFrost}}}
	askedBefore := host.asked
	stale, _, _ := heldBy(t, enc, "alice", "bob")
	require.Equal(t, shownSway, stale.StatusActivityRef, "nothing asked the host again, so the observer still holds what it captured")
	require.Equal(t, askedBefore, host.asked)

	_, err := enc.Recheck(&RecheckInput{Members: []MemberID{"bob"}})
	require.NoError(t, err)
	fresh, current, _ := heldBy(t, enc, "alice", "bob")
	require.True(t, current)
	require.Equal(t, shownSlump, fresh.StatusActivityRef)
	require.Equal(t, []string{shownFrost}, fresh.StatusVisualRefs)
	require.Greater(t, host.asked, askedBefore)
}

func rawSighting(t *testing.T, enc *Encounter, observer, subject MemberID) []byte {
	t.Helper()
	holdings, err := enc.memberIntel(observer)
	require.NoError(t, err)
	for _, h := range holdings {
		if h.Subject == subject {
			return h.Payload
		}
	}
	require.Fail(t, "no sighting held", "%s of %s", observer, subject)
	return nil
}

func TestAMemberThatShowsNothingHasTheSightingItAlwaysHad(t *testing.T) {
	silent := rawSighting(t, shownEncounter(t, UnobservedEquipment{}), "alice", "bob")
	require.Contains(t, string(silent), `"state":"known"`)

	nothing := rawSighting(t, shownEncounter(t, &statusHost{shown: map[MemberID]StatusShown{"bob": {}}}), "alice", "bob")
	require.Equal(t, string(silent), string(nothing), "a host that answers nothing for a member leaves its payload byte for byte")
	require.NotContains(t, string(nothing), "status_")

	absent := rawSighting(t, shownEncounter(t, &statusHost{}), "alice", "bob")
	require.Equal(t, string(silent), string(absent), "a host that leaves the member out of its answer does the same")
}

func TestAHostThatDoesNotAnswerLeavesEverySightingAsItWas(t *testing.T) {
	enc := shownEncounter(t, UnobservedEquipment{})
	seen, _, held := heldBy(t, enc, "alice", "bob")
	require.True(t, held)
	require.Equal(t, LocationKnown, seen.State)
	require.Empty(t, seen.StatusActivityRef)
	require.Empty(t, seen.StatusVisualRefs)
}

func TestTheStatusKeysOnTheWire(t *testing.T) {
	full := SightTestimony{
		State: LocationKnown, Position: spatial.Position{X: 1, Y: 2},
		StatusActivityRef: shownSway, StatusVisualRefs: []string{shownFlames, shownSmoke},
		Conditions: &ConditionSet{Conditions: []SeenCondition{{ConditionKey: ConditionKey{ConditionRef: "dnd5e:conditions:poisoned"}}}},
	}
	payload, err := EncodeSightTestimony(full)
	require.NoError(t, err)
	require.Contains(t, string(payload), `"status_activity_ref":"`+shownSway+`"`)
	require.Contains(t, string(payload), `"status_visual_refs":["`+shownFlames+`","`+shownSmoke+`"]`)
	back, ok := DecodeSightTestimony(payload)
	require.True(t, ok)
	require.Equal(t, full, back)

	delivered, err := deliveredSightPayload(payload)
	require.NoError(t, err)
	handed, ok := DecodeSightTestimony(delivered)
	require.True(t, ok)
	require.Equal(t, shownSway, handed.StatusActivityRef)
	require.Equal(t, []string{shownFlames, shownSmoke}, handed.StatusVisualRefs)
	require.Nil(t, handed.Conditions, "conditions are still stripped")

	older, ok := DecodeSightTestimony([]byte(`{"state":"known","x":1,"y":2}`))
	require.True(t, ok)
	require.Empty(t, older.StatusActivityRef)
	require.Empty(t, older.StatusVisualRefs)

	bad := full
	bad.StatusActivityRef = "bad"
	_, err = EncodeSightTestimony(bad)
	require.EqualError(t, err, `status activity ref "bad": failed to parse identifier "bad": too few segments in identifier: expected 3 segments, got 1`)
	bad = full
	bad.StatusVisualRefs = []string{shownFlames, "bad"}
	_, err = EncodeSightTestimony(bad)
	require.EqualError(t, err, `status visual ref "bad": failed to parse identifier "bad": too few segments in identifier: expected 3 segments, got 1`)

	bad.StatusVisualRefs = []string{shownFlames, ""}
	_, err = EncodeSightTestimony(bad)
	require.EqualError(t, err, `status visual ref "": failed to parse identifier "": identifier string cannot be empty`)

	for _, value := range []string{`null`, `""`, `"bad"`, `42`} {
		_, ok := DecodeSightTestimony([]byte(`{"state":"known","x":1,"y":2,"status_activity_ref":` + value + `}`))
		require.False(t, ok, "activity %s", value)
	}
	for _, value := range []string{`null`, `[]`, `[""]`, `["bad"]`, `"` + shownFlames + `"`} {
		_, ok := DecodeSightTestimony([]byte(`{"state":"known","x":1,"y":2,"status_visual_refs":` + value + `}`))
		require.False(t, ok, "visuals %s", value)
	}

	_, ok = DecodeSightTestimony([]byte(`{"state":"unknown"}`))
	require.True(t, ok)
	_, err = EncodeSightTestimony(SightTestimony{State: LocationUnknown, StatusActivityRef: shownSway})
	require.EqualError(t, err, "unknown location cannot carry a status activity")
	_, err = EncodeSightTestimony(SightTestimony{State: LocationUnknown, StatusVisualRefs: []string{shownFlames}})
	require.EqualError(t, err, "unknown location cannot carry status visuals")
	_, ok = DecodeSightTestimony([]byte(`{"state":"unknown","status_activity_ref":"` + shownSway + `"}`))
	require.False(t, ok)
	_, ok = DecodeSightTestimony([]byte(`{"state":"unknown","status_visual_refs":["` + shownFlames + `"]}`))
	require.False(t, ok)
}

func TestWhatASightingSavedAndLoadedKeepsOfAShowing(t *testing.T) {
	enc := shownEncounter(t, &statusHost{shown: swaying()})
	seen, _, _ := heldBy(t, enc, "alice", "bob")
	require.Equal(t, shownSway, seen.StatusActivityRef)

	encoded, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var restored EncounterData
	require.NoError(t, json.Unmarshal(encoded, &restored))
	caps := appearanceTestCapabilities()
	caps.Sight = reachOf{"alice": 100, "bob": 100, "carol": 0}
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: restored, Capabilities: caps})
	require.NoError(t, err)

	kept, _, held := heldBy(t, loaded, "alice", "bob")
	require.True(t, held)
	require.Equal(t, shownSway, kept.StatusActivityRef)
	require.Equal(t, []string{shownFlames, shownSmoke}, kept.StatusVisualRefs)
}

func TestAPlayerShowsWhatAStatusSaysAsACreatureDoes(t *testing.T) {
	goblin := MemberInput{ID: "goblin", Kind: KindMonster, Position: spatial.Position{X: 3, Y: 1}}
	host := &statusHost{shown: map[MemberID]StatusShown{
		"bob":    {Activity: shownSway, Visuals: []string{shownFlames}},
		"goblin": {Activity: shownSway, Visuals: []string{shownFlames}},
	}}
	enc := shownEncounter(t, host, goblin)

	player, _, held := heldBy(t, enc, "alice", "bob")
	require.True(t, held)
	creature, _, held := heldBy(t, enc, "alice", "goblin")
	require.True(t, held)
	require.Equal(t, shownSway, player.StatusActivityRef)
	require.Equal(t, shownSway, creature.StatusActivityRef)
	require.Equal(t, []string{shownFlames}, player.StatusVisualRefs)
	require.Equal(t, []string{shownFlames}, creature.StatusVisualRefs)
}

// strangerHost answers for somebody who is not in the encounter.
type strangerHost struct{ UnobservedEquipment }

func (strangerHost) StatusShows([]MemberID) (map[MemberID]StatusShown, error) {
	return map[MemberID]StatusShown{"ghost": {Activity: shownSway}}, nil
}

func TestARecheckReCapturesWhatItsWatchersSeeOfEveryone(t *testing.T) {
	host := &statusHost{shown: swaying()}
	enc := shownEncounter(t, host)
	seen, _, _ := heldBy(t, enc, "alice", "bob")
	require.Equal(t, shownSway, seen.StatusActivityRef)

	host.shown = map[MemberID]StatusShown{"bob": {Activity: shownSlump}}
	_, err := enc.Recheck(&RecheckInput{Members: []MemberID{"carol"}})
	require.NoError(t, err)

	fresh, _, _ := heldBy(t, enc, "alice", "bob")
	require.Equal(t, shownSlump, fresh.StatusActivityRef, "alice watches carol, so her re-look takes in bob too")
	_, _, heldByCarol := heldBy(t, enc, "carol", "bob")
	require.False(t, heldByCarol, "carol still cannot see bob, whoever was named")
}

func TestAHostThatAnswersWrongRefusesTheVerbByItsSentence(t *testing.T) {
	host := &statusHost{shown: swaying()}
	enc := shownEncounter(t, host)
	_, err := enc.Recheck(&RecheckInput{Members: []MemberID{"bob"}})
	require.NoError(t, err)

	host.shown = map[MemberID]StatusShown{"bob": {Activity: "bad"}}
	_, err = enc.Recheck(&RecheckInput{Members: []MemberID{"bob"}})
	require.EqualError(t, err, `recheck: status shows: "bob": status activity ref "bad": failed to parse identifier "bad": too few segments in identifier: expected 3 segments, got 1: encounter: invalid encounter data`)

	host.shown = map[MemberID]StatusShown{"bob": {Visuals: []string{shownFlames, ""}}}
	_, err = enc.Recheck(&RecheckInput{Members: []MemberID{"bob"}})
	require.EqualError(t, err, `recheck: status shows: "bob": status visual ref "": failed to parse identifier "": identifier string cannot be empty: encounter: invalid encounter data`)

	enc.conditions = strangerHost{}
	_, err = enc.Recheck(&RecheckInput{Members: []MemberID{"bob"}})
	require.EqualError(t, err, `recheck: status shows: reported what "ghost" shows, who is not a member: encounter: not a member`)
}
