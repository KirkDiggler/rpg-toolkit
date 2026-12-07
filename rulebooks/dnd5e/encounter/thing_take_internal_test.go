// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// thing_take_internal_test.go is A ROW TAKES AN ITEM OR COINS (rpg-project#1470,
// story #1448), the encounter's half: when a row that takes lands, the verb
// RETURNS what was handed over (the host takes it off the sheet), writes a
// `handed_over` beat to that member alone, and does it EVERY time the row lands.
// A line that takes requires what it takes (the compiler writes the `has`), so
// these lines carry that requirement by hand and the door admits them only for
// a member the host says has it. The dungeonspec and castletest tests prove the
// compiler writes it.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	tkGuard   = MemberID("tk-guard")
	tkBell    = PropID("bell")
	tkWay     = IntelID("the-way")
	tkNook    = RegionID("nook")
	tkSoldier = HasKey("toy-soldier")
	tkToll    = HasKey("5 gp")
)

func tkSoldierItem() *ItemGrant {
	return &ItemGrant{ID: "toy-soldier", Name: "Toy soldier", Item: json.RawMessage(`{"name":"Toy soldier","unique":true}`)}
}

func tkRows() []Answer { return []Answer{{Weight: 1, Say: "Thank you."}} }

func tkLines() []Option {
	take := func(c TakeGrant) []RowGrant { return []RowGrant{{Row: 0, Consequence: Consequence{Take: &c}}} }
	return []Option{
		{ID: "hand-over", Say: "Here is the toy.", Requires: []Trigger{TriggerHas{Key: tkSoldier}}, Success: tkRows(),
			Grants: take(TakeGrant{Item: tkSoldierItem()})},
		{ID: "pay-toll", Say: "Here is the toll.", Requires: []Trigger{TriggerHas{Key: tkToll}}, Success: tkRows(),
			Grants: take(TakeGrant{Coins: "5 gp"})},
		{ID: "both", Say: "Everything.", Requires: []Trigger{TriggerHas{Key: tkToll}, TriggerHas{Key: tkSoldier}}, Success: tkRows(),
			Grants: []RowGrant{
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}},
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Item: tkSoldierItem()}}},
			}},
		{ID: "trade", Say: "A trade.", Requires: []Trigger{TriggerHas{Key: tkSoldier}}, Success: tkRows(),
			Grants: []RowGrant{
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Item: tkSoldierItem()}}},
				{Row: 0, Consequence: Consequence{Item: &ItemGrant{ID: "brass-key", Name: "Brass key", Item: json.RawMessage(`{"name":"Brass key"}`)}}},
			}},
		{ID: "trade-for-a-secret", Say: "A secret for a coin.", Requires: []Trigger{TriggerHas{Key: tkToll}}, Success: tkRows(),
			Grants: []RowGrant{
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}},
				{Row: 0, Consequence: Consequence{Tells: tkWay}},
			}},
		{ID: "trade-for-a-lift", Say: "A lift for a coin.", Requires: []Trigger{TriggerHas{Key: tkToll}}, Success: tkRows(),
			Grants: []RowGrant{
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}},
				{Row: 0, Consequence: Consequence{Relocate: &RelocateGrant{To: tkNook, Words: "The guard lets you through."}}},
			}},
		{ID: "trade-for-a-blessing", Say: "A blessing for a coin.", Requires: []Trigger{TriggerHas{Key: tkToll}}, Success: tkRows(),
			Grants: []RowGrant{
				{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}},
				{Row: 0, Consequence: Consequence{ApplyStatus: &StatusGrant{
					ID: "blessed", Status: json.RawMessage(`{"name":"Blessed","changes":["anything"]}`), To: "speaker",
				}}},
			}},
		{ID: "alternatives", Say: "Take it or leave it.", Requires: []Trigger{TriggerHas{Key: tkToll}},
			Success: []Answer{{Weight: 1, Say: "Pay up."}, {Weight: 1, Say: "Keep it."}},
			Grants:  []RowGrant{{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}}}},
		{ID: "gift", Say: "A gift.", Success: tkRows(),
			Grants: []RowGrant{{Row: 0, Consequence: Consequence{Coins: "1 cp"}}}},
		{ID: "bargain", Say: "A bargain.", Requires: []Trigger{TriggerHas{Key: tkSoldier}},
			Check:   []CheckApproach{{Ability: "persuasion", DC: soCheckDC}},
			Success: tkRows(), Failure: tkRows(),
			Grants: []RowGrant{{Row: 0, Consequence: Consequence{Take: &TakeGrant{Item: tkSoldierItem()}}}}},
	}
}

type tkRoom struct {
	enc  *Encounter
	caps Capabilities
}

func tkOpen(t *testing.T) tkRoom {
	t.Helper()
	g := soListener(t, tkGuard, 2, 1, soRecipe(t), nil)
	g.Name, g.Options = "Guard", tkLines()
	no := false
	bell := PropInput{
		ID: tkBell, Ref: "dnd5e:props:test:bell", At: spatial.Position{X: 1, Y: 2},
		BlocksMovement: &no, BlocksLineOfSight: &no,
		Options: []Option{{
			ID: "pay-the-bell", Do: "You drop the coin in the dish.", Requires: []Trigger{TriggerHas{Key: tkToll}},
			Success: []Answer{{Weight: 1}},
			Grants:  []RowGrant{{Row: 0, Consequence: Consequence{Take: &TakeGrant{Coins: "5 gp"}}}},
		}},
	}
	in := postedSetup(everyoneSeesTheWholeMap{}, g, spPerson("bob", 4))
	in.Field.Props = []PropInput{bell}
	in.Field.Regions = append(in.Field.Regions, rectRegion(string(tkNook), 12, 0, 1, 1))
	in.Field.Intel = []IntelRecord{{ID: tkWay, Reveals: RevealTargets{Fact: "way-known"}}}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return tkRoom{enc: enc, caps: in.Capabilities}
}

// tkTopDie rolls the top of every die, so a pick by weight lands on the last row.
type tkTopDie struct{}

func (tkTopDie) Roll(_ context.Context, size int) (int, error) { return size, nil }
func (tkTopDie) RollN(_ context.Context, count, size int) ([]int, error) {
	out := make([]int, count)
	for i := range out {
		out[i] = size
	}
	return out, nil
}

func tkSay(enc *Encounter, who MemberID, line string, has ...HasKey) (*SpeakOutput, error) {
	return tkSayWith(enc, wakeRollsOne{}, who, line, has...)
}

func tkSayWith(enc *Encounter, roller dice.Roller, who MemberID, line string, has ...HasKey) (*SpeakOutput, error) {
	in := &SpeakInput{
		Range: rsReach, Actor: who, Target: tkGuard, OptionID: line, Roller: roller,
		Revision: enc.noteRevision(tkGuard, who), Has: has,
	}
	if line == "bargain" {
		in.Skill, in.DC, in.Total, in.Beaten = "persuasion", soCheckDC, 12, true
	}

	return enc.Speak(context.Background(), in)
}

// beatsOf is the payloads of a member's `handed_over` beats.
func tkHandedOverBeats(t *testing.T, enc *Encounter, who MemberID) []map[string]any {
	t.Helper()
	story, err := enc.Story(&StoryInput{Audience: who})
	require.NoError(t, err)
	var out []map[string]any
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == BeatHandedOver {
			out = append(out, beat)
		}
	}

	return out
}

// TEST 1: a row takes an item: it is returned for that member, who alone holds
// the beat.
func TestARowTakesAnItemAndItIsReturnedToTheHost(t *testing.T) {
	room := tkOpen(t)

	out, err := tkSay(room.enc, "alice", "hand-over", tkSoldier)

	require.NoError(t, err)
	require.Len(t, out.HandedOver, 1)
	require.Equal(t, MemberID("alice"), out.HandedOver[0].Member)
	require.Equal(t, "toy-soldier", out.HandedOver[0].Item.ID)
	require.Equal(t, "Toy soldier", out.HandedOver[0].Item.Name)
	require.Empty(t, out.HandedOver[0].Coins)
	beats := tkHandedOverBeats(t, room.enc, "alice")
	require.Len(t, beats, 1)
	require.Equal(t, "toy-soldier", beats[0]["item"])
	require.Equal(t, "Toy soldier", beats[0]["name"])
	require.Empty(t, tkHandedOverBeats(t, room.enc, "bob"), "nobody else is told")
	require.Empty(t, tkHandedOverBeats(t, room.enc, tkGuard), "nor the one it was handed to")
}

// TEST 2: coins are returned as written, unread.
func TestARowTakesCoinsAsWritten(t *testing.T) {
	room := tkOpen(t)

	out, err := tkSay(room.enc, "alice", "pay-toll", tkToll)

	require.NoError(t, err)
	require.Equal(t, []HandedOverThing{{Member: "alice", Coins: "5 gp"}}, out.HandedOver)
	require.Equal(t, "5 gp", tkHandedOverBeats(t, room.enc, "alice")[0]["coins"])
}

// TEST 3 (the door): a line that takes is not said, and is not offered, for a
// member the host does not say has the thing; nothing is returned or written.
func TestALineThatTakesIsRefusedWhereTheThingIsNotThere(t *testing.T) {
	room := tkOpen(t)
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	out, err := tkSay(room.enc, "alice", "hand-over")
	require.ErrorIs(t, err, ErrNoOption)
	require.Nil(t, out)
	_, err = tkSay(room.enc, "alice", "hand-over", tkToll)
	require.ErrorIs(t, err, ErrNoOption, "another key is not the thing")

	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
	offered, err := room.enc.OptionsForHaving("alice", tkGuard, nil)
	require.NoError(t, err)
	for _, o := range offered {
		require.NotEqual(t, "hand-over", o.ID)
	}
}

// TEST 6a (amendment 1): a row that takes an item and gives an item: both are
// returned, the member's `handed_over` beat comes BEFORE the `given` beat, and
// said again the take is returned again and the give is not.
func TestARowThatTakesAndGivesHandsOverFirst(t *testing.T) {
	room := tkOpen(t)

	first, err := tkSay(room.enc, "alice", "trade", tkSoldier)
	require.NoError(t, err)
	require.Len(t, first.HandedOver, 1)
	require.Equal(t, "toy-soldier", first.HandedOver[0].Item.ID)
	require.Len(t, first.Given, 1)
	require.Equal(t, "brass-key", first.Given[0].Item.ID)

	story, err := room.enc.Story(&StoryInput{Audience: "alice"})
	require.NoError(t, err)
	handedAt, givenAt := uint64(0), uint64(0)
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		switch beat["beat"] {
		case BeatHandedOver:
			handedAt = entry.Seq
		case BeatGiven:
			givenAt = entry.Seq
		}
	}
	require.NotZero(t, handedAt)
	require.NotZero(t, givenAt)
	require.Less(t, handedAt, givenAt, "what a row costs is handed over before what it grants lands")

	second, err := tkSay(room.enc, "alice", "trade", tkSoldier)
	require.NoError(t, err)
	require.Len(t, second.HandedOver, 1, "a take lands every time")
	require.Empty(t, second.Given, "a give lands once to each character")
}

// TEST 6b (amendment 1): a take beside each other kind of grant: the take is
// returned and the grant lands as it does without the take.
func TestATakeBesideEachKindOfGrantLandsBoth(t *testing.T) {
	t.Run("tells", func(t *testing.T) {
		room := tkOpen(t)
		require.False(t, room.enc.world.knowsFact("alice", "way-known"), "precondition")

		out, err := tkSay(room.enc, "alice", "trade-for-a-secret", tkToll)

		require.NoError(t, err)
		require.Equal(t, []HandedOverThing{{Member: "alice", Coins: "5 gp"}}, out.HandedOver)
		require.True(t, room.enc.world.knowsFact("alice", "way-known"), "the record told, as it is without a take")
	})
	t.Run("relocate", func(t *testing.T) {
		room := tkOpen(t)

		out, err := tkSay(room.enc, "alice", "trade-for-a-lift", tkToll)

		require.NoError(t, err)
		require.Equal(t, []HandedOverThing{{Member: "alice", Coins: "5 gp"}}, out.HandedOver)
		cell, placed := room.enc.canvas.GetEntityPosition("alice")
		require.True(t, placed)
		region, ok := room.enc.RegionAt(cell)
		require.True(t, ok)
		require.Equal(t, string(tkNook), region, "set down in the nook, as it is without a take")
	})
	t.Run("apply_status", func(t *testing.T) {
		room := tkOpen(t)

		out, err := tkSay(room.enc, "alice", "trade-for-a-blessing", tkToll)

		require.NoError(t, err)
		require.Equal(t, []HandedOverThing{{Member: "alice", Coins: "5 gp"}}, out.HandedOver)
		require.Len(t, out.Statuses, 1)
		require.Equal(t, "blessed", out.Statuses[0].Grant.ID)
		require.Equal(t, MemberID("alice"), out.Statuses[0].Member)
	})
}

// TEST 6c (amendment 1): a row of only a say and a take hands the thing over
// and lands nothing else.
func TestARowOfOnlyASayAndATakeLandsNothingElse(t *testing.T) {
	room := tkOpen(t)

	out, err := tkSay(room.enc, "alice", "pay-toll", tkToll)

	require.NoError(t, err)
	require.Len(t, out.HandedOver, 1)
	require.Empty(t, out.Given)
	require.Empty(t, out.Statuses)
	require.Nil(t, out.Formed)
}

// TEST 6d (amendment 1): two rows of one verdict where only one takes: the line
// still requires the thing, and when the other row is picked nothing is handed
// over. The pick is the test's roll source: a die that rolls its top lands on
// the last row.
func TestARowThatDoesNotTakeHandsNothingOver(t *testing.T) {
	room := tkOpen(t)
	offered, err := room.enc.OptionsForHaving("alice", tkGuard, nil)
	require.NoError(t, err)
	for _, o := range offered {
		require.NotEqual(t, "alternatives", o.ID, "the line requires what ANY row takes, picked or not")
	}

	lowest, err := tkSayWith(room.enc, wakeRollsOne{}, "alice", "alternatives", tkToll)
	require.NoError(t, err)
	require.Len(t, lowest.HandedOver, 1, "the first row is picked: it takes")
	require.Equal(t, 0, lowest.Answered.Entry, "the first row answered")

	top, err := tkSayWith(room.enc, tkTopDie{}, "alice", "alternatives", tkToll)
	require.NoError(t, err)
	require.Empty(t, top.HandedOver, "the other row is picked: nothing is handed over")
	require.Equal(t, 1, top.Answered.Entry, "the second row answered")
}

// TEST 7: a row that takes several things returns each, in the order written.
func TestAListOfTakesIsReturnedInTheOrderWritten(t *testing.T) {
	room := tkOpen(t)

	out, err := tkSay(room.enc, "alice", "both", tkToll, tkSoldier)

	require.NoError(t, err)
	require.Len(t, out.HandedOver, 2)
	require.Equal(t, "5 gp", out.HandedOver[0].Coins, "the sum, written first")
	require.Equal(t, "toy-soldier", out.HandedOver[1].Item.ID)
	beats := tkHandedOverBeats(t, room.enc, "alice")
	require.Len(t, beats, 2)
	require.Equal(t, "5 gp", beats[0]["coins"])
}

// TEST 8: a waiting roll: said with the key met and waits on a die; at landing
// the host says nothing: the landing is refused and nothing is handed over.
func TestAWaitingRollWhoseThingIsGoneHandsNothingOver(t *testing.T) {
	room := tkOpen(t)
	revision := room.enc.noteRevision(tkGuard, "alice")
	opened, err := room.enc.RecordRollWindow(&RollWindowInput{
		Audience: "alice", Offer: rsInspiration, Roll: 8, Total: 8, Has: []HasKey{tkSoldier},
		For: &RollFor{Target: tkGuard, OptionID: "bargain", Revision: revision, Range: rsReach},
	})
	require.NoError(t, err, "the thing in hand, the window opens")
	land := &SpeakInput{
		Range: rsReach, Actor: "alice", Target: tkGuard, OptionID: "bargain", Revision: revision,
		Skill: "persuasion", Beaten: true, DC: soCheckDC, Total: 12, Roller: wakeRollsOne{}, RollWindow: opened.Seq,
	}

	_, err = room.enc.Speak(context.Background(), land)
	require.ErrorIs(t, err, ErrNoOption, "handed away while the roll waited")
	require.Empty(t, tkHandedOverBeats(t, room.enc, "alice"), "nothing was handed over")

	land.Has = []HasKey{tkSoldier}
	out, err := room.enc.Speak(context.Background(), land)
	require.NoError(t, err)
	require.Len(t, out.HandedOver, 1, "the thing still in hand, the verdict lands and takes it")
}

// TEST 9: a prop's deed that takes: offered through PropOptionsForHaving only
// with the thing, and returned through Interact.
func TestAPropsDeedThatTakesIsOfferedAndHandsOver(t *testing.T) {
	room := tkOpen(t)
	offered := func(has ...HasKey) int {
		options, err := room.enc.PropOptionsForHaving("alice", tkBell, has)
		require.NoError(t, err)
		return len(options)
	}
	require.Zero(t, offered(), "no coin, not offered")
	require.Equal(t, 1, offered(tkToll))

	in := &InteractInput{Range: rsReach, Actor: "alice", Prop: tkBell, OptionID: "pay-the-bell", Roller: wakeRollsOne{}}
	_, err := room.enc.Interact(in)
	require.ErrorIs(t, err, ErrNoOption)
	in.Has = []HasKey{tkToll}
	out, err := room.enc.Interact(in)
	require.NoError(t, err)
	require.Equal(t, []HandedOverThing{{Member: "alice", Coins: "5 gp"}}, out.HandedOver)
}

// A state may not take: a machine's state is refused one with its sentence.
func TestAGrantThatTakesAndGivesIsOfTwoKinds(t *testing.T) {
	err := validatePassageGrant("grant", Consequence{Take: &TakeGrant{Coins: "5 gp"}, Coins: "1 cp"})
	require.ErrorContains(t, err, "one grant is one kind")
	require.ErrorContains(t, validatePassageGrant("grant", Consequence{Take: &TakeGrant{}}), "takes nothing")
	require.ErrorContains(t, validatePassageGrant("grant", Consequence{Take: &TakeGrant{Coins: "5"}}), "coins says its unit")
	require.ErrorContains(t, validateStateConsequence("outcome", "wary", Consequence{Take: &TakeGrant{Coins: "5 gp"}}, nil, nil), "a state takes nothing")
}
