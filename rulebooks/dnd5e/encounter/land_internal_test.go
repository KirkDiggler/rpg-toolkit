// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// land_internal_test.go holds S3b of the one-door story (rpg-project#1583):
// any registered sender lands one of ITS moments on a creature, his machine
// steps, and the row he picks comes back to the sender unread. The sender is
// an in-test `cards`; no table, die or game word lives in this slice.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const lGuard MemberID = "guard"

// countDie rolls one face and counts the rolls it was asked for.
type countDie struct{ rolls int }

func (d *countDie) Roll(context.Context, int) (int, error) { d.rolls++; return 1, nil }
func (d *countDie) RollN(_ context.Context, count, _ int) ([]int, error) {
	d.rolls += count
	out := make([]int, count)
	for i := range out {
		out[i] = 1
	}
	return out, nil
}

// dealtRecipe is calm --dealt--> wary, picking `hand`; wary stays wary on the
// next deal so a second landing answers too.
func dealtRecipe(t *testing.T, on machine.Beat, guard *machine.Guard) *machine.Recipe {
	t.Helper()
	step := machine.Transition{On: on, To: "wary", Reason: "dealt a hand", When: guard, Do: []machine.Act{{Pick: "hand"}}}
	return recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{step}}, "wary": {Transitions: []machine.Transition{step}}})
}

// handRoutine binds r with the world's `time` list and a `hand` list that
// answers to cards.
func handRoutine(r *machine.Recipe, hand ...Answer) *BehaviorInput {
	in := fixtureBehavior(*r, Table{AnswerTime: {{Weight: 1, Hold: true}}, "hand": hand})
	in.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"hand": "cards"}

	return in
}

func landSetup(behaviors *BehaviorInput) *SetupInput {
	guard := MemberInput{ID: lGuard, Kind: KindMonster, Faction: postedGarrison, Position: spatial.Position{X: 4, Y: 1}, Behaviors: behaviors}
	in := postedSetup(everyoneSeesTheWholeMap{}, guard,
		MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}})
	in.Senders = []Sender{cards()}

	return in
}

func landHall(t *testing.T, behaviors *BehaviorInput) *Encounter {
	t.Helper()
	enc, err := NewEncounter(landSetup(behaviors))
	require.NoError(t, err)

	return enc
}

var cardRow = hostRow(`{"card":3}`)

func landDealt(about MemberID) *LandInput {
	return &LandInput{Creature: lGuard, Sender: "cards", Moment: "dealt", About: about, Die: &countDie{}}
}

func recordLen(t *testing.T, enc *Encounter) int {
	t.Helper()
	read, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)

	return len(read.Entries)
}

// storyBeats is the beats of a kind a viewer's story holds.
func storyBeats(t *testing.T, enc *Encounter, viewer MemberID, kind string) []map[string]any {
	t.Helper()
	story, err := enc.Story(&StoryInput{Audience: viewer})
	require.NoError(t, err)
	var out []map[string]any
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == kind {
			out = append(out, beat)
		}
	}

	return out
}

func landRecord(t *testing.T, enc *Encounter, kind string) []map[string]any {
	t.Helper()
	read, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	var out []map[string]any
	for _, entry := range read.Entries {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == kind {
			out = append(out, beat)
		}
	}

	return out
}

func TestALandedMomentStepsHisMachineAndPicksFromTheListItsStepNames(t *testing.T) {
	enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	require.Equal(t, "calm", stateOf(enc, lGuard))

	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)

	require.True(t, out.Answered)
	require.Equal(t, json.RawMessage(`{"card":3}`), out.Answer, "the row's answer, byte for byte, unread")
	require.Equal(t, "wary", stateOf(enc, lGuard))
}

func TestTheAnswerIsNotCarriedOutByTheWorld(t *testing.T) {
	enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	cell, err := enc.cellOf(enc.members[lGuard])
	require.NoError(t, err)
	wasAt := recordLen(t, enc)

	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered)

	after, err := enc.cellOf(enc.members[lGuard])
	require.NoError(t, err)
	require.Equal(t, cell, after, "nothing moved him")
	require.Empty(t, enc.CurrentAct(), "no act is open")
	read, err := enc.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	for _, entry := range read.Entries[wasAt:] {
		require.Empty(t, entry.Tags[ActTag], "no act was opened: the landing is not a verb of the world")
	}
	require.Equal(t, wasAt+3, len(read.Entries), "the table's symbols, the state change and the answer, nothing else")
}

func TestOneLandingYieldsOneAnswer(t *testing.T) {
	r := dealtRecipe(t, "dealt", nil)
	in := handRoutine(r, cardRow)
	second := handRoutine(r, hostRow(`{"card":8}`)).Instances[0]
	second.Instance.ID = "second"
	in.Instances = append(in.Instances, second)
	enc := landHall(t, in)

	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)

	require.True(t, out.Answered)
	require.Equal(t, json.RawMessage(`{"card":3}`), out.Answer, "the first routine answers")
	state, err := enc.members[lGuard].behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: "second"})
	require.NoError(t, err)
	require.Equal(t, "calm", state.State, "the second routine's progress is kept, deferred")
	require.Len(t, landRecord(t, enc, BeatAnswered), 1, "one answered entry")
}

func TestAGuardsNotedReadsTheOneTheMomentNames(t *testing.T) {
	noted := &machine.Guard{Fact: &machine.FactLeaf{Name: MachineNoted(string(nvTopic)), Op: machine.OpEq, Value: true}}
	build := func() *Encounter {
		g := soListener(t, soGuard, postedPost.X, postedPost.Y, dealtRecipe(t, "dealt", noted), nil)
		g.Options = []Option{nvLine("lie", nvTopic, "warned")}
		g.Behaviors.Instances[0].Instance.Table["hand"] = []Answer{cardRow}
		g.Behaviors.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"hand": "cards"}
		in := postedSetup(everyoneSeesTheWholeMap{}, g, MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}})
		in.Senders = []Sender{cards()}
		enc, err := NewEncounter(in)
		require.NoError(t, err)
		nsSay(t, enc, "alice", "lie")

		return enc
	}
	land := func(enc *Encounter, about MemberID) *LandOutput {
		out, err := enc.Land(&LandInput{Creature: soGuard, Sender: "cards", Moment: "dealt", About: about, Die: &countDie{}})
		require.NoError(t, err)

		return out
	}

	enc := build()
	require.True(t, land(enc, "alice").Answered, "positive first: he holds the note about her, and she is the one named")
	require.Equal(t, "wary", stateOf(enc, soGuard))

	enc = build()
	require.False(t, land(enc, "bob").Answered, "named someone else, the guarded step does not fire")
	require.Equal(t, "calm", stateOf(enc, soGuard))
	enc = build()
	require.False(t, land(enc, "").Answered, "a moment about nobody reads nobody")
	require.Equal(t, "calm", stateOf(enc, soGuard))
}

func TestAPickOnAMomentItsSenderDoesNotCarryOutIsRefused(t *testing.T) {
	set := withCards(t)
	_, err := newBehaviorRuntime(handRoutine(dealtRecipe(t, "dealt", nil), cardRow), nil, set)
	require.NoError(t, err, "positive first: a pick on `dealt` binds")

	_, err = newBehaviorRuntime(handRoutine(dealtRecipe(t, "peeked", nil), cardRow), nil, set)
	require.ErrorContains(t, err, `the moment "peeked" is not carried out by cards`)
}

func TestAWorldMomentCannotPickASendersList(t *testing.T) {
	set := withCards(t)
	world := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{pickTime}}})
	_, err := newBehaviorRuntime(handRoutine(world, cardRow), nil, set)
	require.NoError(t, err, "positive first: the world's moment picks the world's list")

	bad := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{
		{On: beatTime, Do: []machine.Act{{Pick: "hand"}}}}}})
	_, err = newBehaviorRuntime(handRoutine(bad, cardRow), nil, set)
	require.ErrorContains(t, err, `the world's moment "time" picks only from the world's lists, and the list "hand" answers to cards`)

	crossed := dealtRecipe(t, "dealt", nil)
	crossed.States["calm"].Transitions[0].Do[0].Pick = string(AnswerTime)
	_, err = newBehaviorRuntime(handRoutine(crossed, cardRow), nil, set)
	require.ErrorContains(t, err, `the moment "dealt" is cards's and picks only from its lists, and the list "time" answers to world`)
}

func TestASendersListRefusesTheWorldsWords(t *testing.T) {
	set := withCards(t)
	r := dealtRecipe(t, "dealt", nil)
	_, err := newBehaviorRuntime(handRoutine(r, cardRow), nil, set)
	require.NoError(t, err, "positive first: a host row binds")

	_, err = newBehaviorRuntime(handRoutine(r, Answer{Weight: 1, Hold: true}), nil, set)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "a cards row carries a card")
}

func TestNoticesAreAddedToHisViewNotInPlaceOfIt(t *testing.T) {
	forty := 40
	row := cardRow
	row.When = []behavior.When{{Status: "drunk"}, {Number: &behavior.NumberWhen{Name: "pot", AtLeast: &forty}}}
	build := func(drunk bool) *Encounter {
		in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), row))
		in.Sheets = sheetFacts{"alice": {SpeedFeet: 30}, "bob": {SpeedFeet: 30}, lGuard: {SpeedFeet: 30}}
		if drunk {
			in.Sheets = sheetFacts{"alice": {SpeedFeet: 30}, "bob": {SpeedFeet: 30}, lGuard: {SpeedFeet: 30, Statuses: []string{"drunk"}}}
		}
		enc, err := NewEncounter(in)
		require.NoError(t, err)

		return enc
	}
	input := landDealt("")
	input.Notices = map[string]int{"pot": 40}

	out, err := build(true).Land(input)
	require.NoError(t, err)
	require.True(t, out.Answered, "drunk and a pot of 40: his own status and the notice both count")

	out, err = build(false).Land(input)
	require.NoError(t, err)
	require.False(t, out.Answered, "not drunk, a pot of 40: the notice did not replace his view")
}

func TestTheSenderSaysWhoIsTold(t *testing.T) {
	told := func(audience []MemberID) *Encounter {
		enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
		in := landDealt("")
		in.Audience = audience
		out, err := enc.Land(in)
		require.NoError(t, err)
		require.True(t, out.Answered)

		return enc
	}

	enc := told([]MemberID{"alice"})
	require.NotEmpty(t, storyBeats(t, enc, "alice", BeatState), "positive first: the audience is told of the state change")
	require.NotEmpty(t, storyBeats(t, enc, "alice", BeatAnswered), "and of the answer")
	require.Empty(t, storyBeats(t, enc, "bob", BeatState), "bob sees the guard, and is not told")
	require.Empty(t, storyBeats(t, enc, "bob", BeatAnswered))

	enc = told(nil)
	require.NotEmpty(t, landRecord(t, enc, BeatState), "positive first: the record holds the state change")
	require.NotEmpty(t, landRecord(t, enc, BeatAnswered))
	for _, who := range []MemberID{"alice", "bob"} {
		require.Empty(t, storyBeats(t, enc, who, BeatState), "no audience: nobody is told")
		require.Empty(t, storyBeats(t, enc, who, BeatAnswered))
	}
}

func TestASleepingMachineStillStepsOnASendersMoment(t *testing.T) {
	nap := recipe(t, "watch", map[string]machine.State{
		"watch": {Transitions: []machine.Transition{{On: beatTime, To: "awake", Do: []machine.Act{{Pick: string(AnswerTime)}, {WakeIn: 10}}}}},
		"awake": {Transitions: []machine.Transition{{On: "dealt", To: "wary", Do: []machine.Act{{Pick: "hand"}}}}},
		"wary":  {},
	})
	enc := landHall(t, handRoutine(nap, cardRow))
	require.NoError(t, enc.spendWorldAction("alice"))
	require.Equal(t, "awake", stateOf(enc, lGuard), "positive first: the world's time step ran and he sleeps until round 10")

	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "he sleeps, and the deal still steps him")
	require.Equal(t, "wary", stateOf(enc, lGuard))
}

func TestNothingRollsWhenTheSenderClosesEveryRow(t *testing.T) {
	enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	die := &countDie{}
	in := landDealt("")
	in.Die = die
	out, err := enc.Land(in)
	require.NoError(t, err)
	require.True(t, out.Answered)
	require.Positive(t, die.rolls, "positive first: an open row rolls")

	for name, c := range map[string]struct {
		commit bool
		state  string
	}{"the world's retry rule": {false, "calm"}, "the sender's commit": {true, "wary"}} {
		t.Run(name, func(t *testing.T) {
			enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
			die := &countDie{}
			out, err := enc.Land(&LandInput{Creature: lGuard, Sender: "cards", Moment: "dealt", Die: die,
				Open: func(json.RawMessage) bool { return false }, CommitWithoutRow: c.commit})
			require.NoError(t, err)
			require.False(t, out.Answered)
			require.Nil(t, out.Answer)
			require.Zero(t, die.rolls)
			require.Equal(t, c.state, stateOf(enc, lGuard), "G2: his state follows the sender's meaning of no row")
		})
	}
}

func TestLandRefusesByReason(t *testing.T) {
	fresh := func() (*Encounter, *countDie) {
		return landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow)), &countDie{}
	}
	enc, _ := fresh()
	_, err := enc.Land(landDealt(""))
	require.NoError(t, err, "positive first: the landing the refusals vary")

	for name, c := range map[string]struct {
		mutate func(*LandInput)
		reason string
		is     error
	}{
		"an unknown sender":         {func(in *LandInput) { in.Sender = "shop" }, `"shop" is not a sender this encounter was given`, ErrBadLanding},
		"the world":                 {func(in *LandInput) { in.Sender = SenderWorld }, "the world lands its own moments", ErrBadLanding},
		"a moment not the sender's": {func(in *LandInput) { in.Moment = "time" }, `"time" is not a moment of the sender "cards"`, ErrBadLanding},
		"an unknown creature":       {func(in *LandInput) { in.Creature = "nobody" }, `creature "nobody"`, ErrNotMember},
		"an unknown subject":        {func(in *LandInput) { in.About = "nobody" }, `the moment is about "nobody"`, ErrNotMember},
		"a blank notice":            {func(in *LandInput) { in.Notices = map[string]int{" ": 1} }, "a notice has no name", ErrBadLanding},
		"a notice not handed":       {func(in *LandInput) { in.Notices = map[string]int{"stake": 1} }, `"stake" is not a number the sender "cards" hands`, ErrBadLanding},
	} {
		t.Run(name, func(t *testing.T) {
			enc, die := fresh()
			before := recordLen(t, enc)
			in := landDealt("")
			in.Die = die
			c.mutate(in)
			_, err := enc.Land(in)
			require.ErrorIs(t, err, c.is)
			require.ErrorContains(t, err, c.reason)
			require.Zero(t, die.rolls, "nothing rolled")
			require.Equal(t, before, recordLen(t, enc), "nothing written")
			require.Equal(t, "calm", stateOf(enc, lGuard))
		})
	}

	t.Run("no die with an eligible row", func(t *testing.T) {
		enc, _ := fresh()
		before := recordLen(t, enc)
		_, err := enc.Land(&LandInput{Creature: lGuard, Sender: "cards", Moment: "dealt"})
		require.ErrorIs(t, err, ErrNoRoller)
		require.Equal(t, before, recordLen(t, enc), "nothing written")
		require.Equal(t, "calm", stateOf(enc, lGuard), "a refused landing leaves his state")
	})
	_, err = enc.Land(nil)
	require.ErrorIs(t, err, ErrNilInput)
}

func TestARoutineThatDoesNotListenIsNotAnswered(t *testing.T) {
	listens := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	out, err := listens.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "positive first")

	deaf := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{pickTime}}})
	enc := landHall(t, handRoutine(deaf, cardRow))
	die := &countDie{}
	in := landDealt("")
	in.Die = die
	out, err = enc.Land(in)
	require.NoError(t, err)
	require.False(t, out.Answered, "no step listens for the moment")
	require.Zero(t, die.rolls)

	bare := landHall(t, nil)
	out, err = bare.Land(landDealt(""))
	require.NoError(t, err, "a creature bound to no routine is not an error")
	require.False(t, out.Answered)
}

func TestRegistrationRefuses(t *testing.T) {
	require.NoError(t, func() error { _, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{cards()}}); return err }(), "positive first")

	moment := func(b BeatWord) []BeatWord { return []BeatWord{b} }
	for name, c := range map[string]struct {
		sender Sender
		reason string
	}{
		"a second world":         {cardsSender{name: SenderWorld, words: "x"}, "which is the world's"},
		"a moment the world has": {momentSender{moments: moment(BeatWord{Word: "heard"})}, `the moment "heard" is declared by both "world" and "shop"`},
		"a timed moment":         {momentSender{moments: moment(BeatWord{Word: "tick", Timed: true})}, "as timed"},
		"a blank notice":         {momentSender{notices: []string{" "}}, "a notice with no name"},
		"a moment with no word":  {momentSender{moments: moment(BeatWord{})}, "a moment with no word"},
		"a family word":          {momentSender{moments: moment(BeatWord{Word: "deed:x"})}, "reads as one of a family"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{c.sender}})
			require.ErrorIs(t, err, ErrBadSender)
			require.ErrorContains(t, err, c.reason)
		})
	}
	_, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{cards(), momentSender{name: "shop", moments: moment(BeatWord{Word: "dealt"})}}})
	require.ErrorContains(t, err, `the moment "dealt" is declared by both "cards" and "shop"`)
}

// momentSender is a sender that declares what a test gives it.
type momentSender struct {
	cardsSender
	name    SenderName
	moments []BeatWord
	notices []string
}

func (m momentSender) Name() SenderName {
	if m.name != "" {
		return m.name
	}
	return "shop"
}
func (m momentSender) Moments() []BeatWord { return m.moments }
func (m momentSender) Notices() []string   { return m.notices }

func TestALandingSurvivesSaveAndLoad(t *testing.T) {
	enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	_, err := enc.Land(landDealt(""))
	require.NoError(t, err)
	require.Equal(t, "wary", stateOf(enc, lGuard))

	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var data EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	caps := wakeCapabilities(&askedDriver{inner: BehaviorDriver{}})
	caps.Sheets = earsSheets{}
	caps.Sight = everyoneSeesTheWholeMap{}
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: caps, Senders: []Sender{cards()}})
	require.NoError(t, err)
	require.Equal(t, "wary", stateOf(loaded, lGuard), "his state came back")
	out, err := loaded.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "and his next deal is answered")

	_, err = LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: caps})
	require.ErrorIs(t, err, ErrBadSender)
	require.ErrorContains(t, err, `the list "hand" answers to the sender "cards", and none by that name is registered`)
}

func TestTheLandedPickIsOnTheRecordWithItsArithmetic(t *testing.T) {
	enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	in := landDealt("bob")
	in.Notices = map[string]int{"pot": 12}
	_, err := enc.Land(in)
	require.NoError(t, err)

	got := landRecord(t, enc, BeatAnswered)
	require.Len(t, got, 1)
	beat := got[0]
	require.Equal(t, "cards", beat["sender"])
	require.Equal(t, "dealt", beat["moment"])
	require.Equal(t, "plays a card", beat["words"], "the sender's folded words")
	require.Equal(t, "bob", beat["about"])
	require.Equal(t, "policy", beat["routine"])
	require.Equal(t, "hand", beat["list"])
	require.Contains(t, beat, "roll")
	require.Contains(t, beat, "of")
	require.EqualValues(t, 0, beat["entry"])
	require.Equal(t, []any{map[string]any{"name": "pot", "value": float64(12)}}, beat["numbers"])
	table := landRecord(t, enc, BeatTable)
	require.Len(t, table, 1, "the table's symbols are in the record")
	require.Contains(t, table[0]["rows"].([]any)[0], "host", "and the row's answer as authored")
}
