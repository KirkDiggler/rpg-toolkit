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
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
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
	allowed := map[string]bool{BeatTable: true, BeatState: true, BeatAnswered: true, BeatBehaviorDecision: true, BeatBehaviorConfig: true}
	for _, entry := range read.Entries[wasAt:] {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		require.True(t, allowed[beat["beat"].(string)], "a landing writes its symbols, the state change, the answer and its trace, and nothing of the world's: %v", beat["beat"])
	}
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

// potOpen is a sender whose rows are open only while the landing's `pot`
// notice is above nothing: the sender's own "open now", seeing the notices in
// his facts.
func potOpen(_ *behavior.Answer, facts behavior.Facts) bool { return facts.Numbers["pot"] > 0 }

func landHallWith(t *testing.T, behaviors *BehaviorInput, sender Sender) *Encounter {
	t.Helper()
	in := landSetup(behaviors)
	in.Senders = []Sender{sender}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc
}

func TestNothingRollsWhenTheSenderClosesEveryRow(t *testing.T) {
	sender := cardsSender{name: "cards", words: "plays a card", open: potOpen}
	for name, c := range map[string]struct {
		moment   machine.Beat
		pot      int
		answered bool
		state    string
	}{
		"open":                                 {"dealt", 1, true, "wary"},
		"closed: the world's retry rule":       {"dealt", 0, false, "calm"},
		"closed: the moment's step stands":     {"shown", 0, false, "wary"},
		"open on the moment whose step stands": {"shown", 1, true, "wary"},
	} {
		t.Run(name, func(t *testing.T) {
			enc := landHallWith(t, handRoutine(dealtRecipe(t, c.moment, nil), cardRow), sender)
			die := &countDie{}
			out, err := enc.Land(&LandInput{Creature: lGuard, Sender: "cards", Moment: c.moment, Die: die, Notices: map[string]int{"pot": c.pot}})
			require.NoError(t, err)
			require.Equal(t, c.answered, out.Answered)
			if c.answered {
				require.Positive(t, die.rolls, "an open row rolls")
			} else {
				require.Nil(t, out.Answer)
				require.Zero(t, die.rolls, "nothing rolls when no row is open")
			}
			require.Equal(t, c.state, stateOf(enc, lGuard), "his state follows the moment's own meaning of no row")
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

func TestLandRefusesACreatureTheWorldWouldNotStep(t *testing.T) {
	hall := func(mutate func(*SetupInput)) *Encounter {
		in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
		mutate(in)
		enc, err := NewEncounter(in)
		require.NoError(t, err)

		return enc
	}
	standing := hall(func(in *SetupInput) { in.Participation = &oneDown{who: "nobody"} })
	out, err := standing.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "positive first: a standing creature on the world's clock is stepped")

	fight := func(in *SetupInput) {
		in.Field.Dispositions = []DispositionInput{{Between: [2]FactionID{postedGarrison, FactionParty}, Stance: StanceHostile}}
		for i := range in.Members {
			if in.Members[i].Kind == KindPlayer {
				in.Members[i].Faction = FactionParty
			}
		}
	}
	calm := hall(func(in *SetupInput) {})
	require.Empty(t, calm.bubbles, "precondition: no fight without hostility")

	for name, c := range map[string]struct {
		mutate func(*SetupInput)
		reason string
	}{
		"down":       {func(in *SetupInput) { in.Participation = &oneDown{who: lGuard} }, `creature "guard" is down`},
		"in a fight": {fight, `creature "guard" is in a fight, off the world's clock`},
	} {
		t.Run(name, func(t *testing.T) {
			enc := hall(c.mutate)
			if name == "in a fight" {
				require.NotEmpty(t, enc.bubbles, "the fight is real: first light formed a bubble")
				on, err := enc.onWorldClock(lGuard)
				require.NoError(t, err)
				require.False(t, on)
			}
			die := &countDie{}
			before := recordLen(t, enc)
			in := landDealt("")
			in.Die = die
			_, err := enc.Land(in)
			require.ErrorIs(t, err, ErrBadLanding)
			require.ErrorContains(t, err, c.reason)
			require.Zero(t, die.rolls, "nothing rolled")
			require.Equal(t, before, recordLen(t, enc), "nothing written")
			require.Equal(t, "calm", stateOf(enc, lGuard), "and his machine did not step")
		})
	}
}

func TestALandingChangesNoBudgetAndNoClock(t *testing.T) {
	enc := landHall(t, handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
	require.NoError(t, enc.spendWorldAction("alice"))
	owed := func() (int, int) {
		budget, err := enc.clock.Budget(&clock.BudgetInput{ID: lGuard})
		require.NoError(t, err)

		return budget, enc.clock.ToData().HighWater
	}
	budget, round := owed()
	require.Equal(t, 1, budget, "positive first: the raise left him a round owed, and the clock at 1")

	out, err := enc.Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered)

	budgetAfter, roundAfter := owed()
	require.Equal(t, budget, budgetAfter, "a landing neither pays nor forgives what he is owed")
	require.Equal(t, round, roundAfter, "and spends no world time")
}

// A landing writes a record-only decide trace saying which way it went.
// A landing is traced for a creature with a routine and for none without: a
// creature with no machine has nothing to explain (measured: eight entries a
// hand per such guard), while a creature's traces are an author's evidence of
// what he was told. A moment that picks says which way it went; one that does
// not says he was told it and whether a step fired.
func TestALandingWritesItsTraceOnlyWhereItExplainsSomething(t *testing.T) {
	results := func(enc *Encounter) []string {
		t.Helper()
		var found []string
		for _, beat := range landRecord(t, enc, BeatBehaviorDecision) {
			if landing, ok := beat["landing"].(map[string]any); ok {
				found = append(found, landing["result"].(string))
				require.Equal(t, "cards", landing["sender"])
			}
		}

		return found
	}
	land := func(enc *Encounter, moment machine.Beat, notices map[string]int) {
		t.Helper()
		_, err := enc.Land(&LandInput{Creature: lGuard, Sender: "cards", Moment: moment, Die: &countDie{}, Notices: notices})
		require.NoError(t, err)
	}
	sender := cardsSender{name: "cards", words: "plays a card", open: potOpen}
	hand := handRoutine(dealtRecipe(t, "dealt", nil), cardRow)

	t.Run("a moment that picks, on a creature with a routine: each result is traced once", func(t *testing.T) {
		enc := landHallWith(t, hand, sender)
		land(enc, "dealt", map[string]int{"pot": 1})
		require.Equal(t, []string{landAnswered}, results(enc), "positive first")

		enc = landHallWith(t, hand, sender)
		land(enc, "dealt", map[string]int{"pot": 0})
		require.Equal(t, []string{landNoOpenRow}, results(enc))
		for _, beat := range storyBeats(t, enc, "alice", BeatBehaviorDecision) {
			require.Nil(t, beat, "a trace is the record's, told to nobody")
		}

		deaf := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{pickTime}}})
		enc = landHallWith(t, handRoutine(deaf, cardRow), sender)
		land(enc, "dealt", nil)
		require.Equal(t, []string{landNoStep}, results(enc))
	})

	t.Run("a creature with no routine: the record gains nothing", func(t *testing.T) {
		enc := landHallWith(t, nil, sender)
		before := recordLen(t, enc)
		out, err := enc.Land(landDealt(""))
		require.NoError(t, err)
		require.False(t, out.Answered)
		require.Equal(t, before, recordLen(t, enc))
	})

	// `peeked` names someone and picks nothing: it only steps him.
	peeks := recipe(t, "calm", map[string]machine.State{
		"calm": {Transitions: []machine.Transition{{On: "peeked", To: "wary", Reason: "peeked at a hand"}}},
		"wary": {Transitions: []machine.Transition{{On: "peeked", To: "calm", Reason: "peeked again"}}},
	})
	t.Run("a moment that cannot pick, and moves his state: the state beat and a stepped trace", func(t *testing.T) {
		enc := landHallWith(t, handRoutine(peeks, cardRow), sender)
		before := len(landRecord(t, enc, BeatState))
		land(enc, "peeked", nil)
		require.Equal(t, "wary", stateOf(enc, lGuard), "positive first: he moved")
		require.Len(t, landRecord(t, enc, BeatState), before+1, "his state change is written by its own beat")
		require.Equal(t, []string{landStepped}, results(enc), "and the landing says he was told it and a step fired")
		for _, beat := range landRecord(t, enc, BeatBehaviorDecision) {
			landing := beat["landing"].(map[string]any)
			require.Equal(t, "peeked", landing["moment"], "the trace names the moment")
			require.Contains(t, landing, "about", "and who it is about")
		}
	})

	t.Run("a moment that cannot pick, and moves nothing: he was told it and no step fired", func(t *testing.T) {
		still := recipe(t, "calm", map[string]machine.State{"calm": {Transitions: []machine.Transition{pickTime}}})
		enc := landHallWith(t, handRoutine(still, cardRow), sender)
		land(enc, "peeked", nil)
		require.Equal(t, []string{landNoStepFired}, results(enc))
	})
}

// outcomeHall is the guard in his post, entering `wary` on a sender's moment
// with the outcomes given (entering a state has the same outcomes whoever
// landed the moment).
func outcomeHall(t *testing.T, on machine.Beat, outcomes map[string][]Consequence, extra ...Option) *Encounter {
	t.Helper()
	g := soListener(t, soGuard, postedPost.X, postedPost.Y, dealtRecipe(t, on, nil), outcomes)
	g.Options = extra
	g.Behaviors.Instances[0].Instance.Table["hand"] = []Answer{cardRow}
	g.Behaviors.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"hand": "cards"}
	in := postedSetup(everyoneSeesTheWholeMap{}, g, MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}})
	in.Senders = []Sender{cards()}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc
}

func barred() map[string][]Consequence {
	return map[string][]Consequence{"wary": {{Recognize: &Recognition{
		Topic: nvTopic, Holder: RecognitionHolder(WhoItself), About: RecognitionSubjects(WhoTheOneNamed), As: "barred",
	}}}}
}

func landOn(t *testing.T, enc *Encounter, moment machine.Beat, about MemberID, audience []MemberID) {
	t.Helper()
	_, err := enc.Land(&LandInput{Creature: soGuard, Sender: "cards", Moment: moment, About: about, Die: &countDie{}, Audience: audience})
	require.NoError(t, err)
}

func TestAStateEnteredOnASendersMomentNotesTheOneNamed(t *testing.T) {
	enc := outcomeHall(t, "dealt", barred())
	landOn(t, enc, "dealt", "alice", nil)
	require.Equal(t, "wary", stateOf(enc, soGuard))
	held, ok := nsHeld(t, enc, "alice")
	require.True(t, ok, "positive first: he holds a note about her")
	require.Equal(t, "barred", held)
	_, ok = nsHeld(t, enc, "bob")
	require.False(t, ok, "and none about the one not named")
	require.True(t, enc.recognizes(soGuard, "alice", nvTopic), "a later guard or row reads it as any note he holds")

	// A moment that names nobody still cannot carry a note about the one it names.
	_, err := NewEncounter(func() *SetupInput {
		g := soListener(t, soGuard, postedPost.X, postedPost.Y, dealtRecipe(t, "tallied", nil), barred())
		g.Behaviors.Instances[0].Instance.Table["hand"] = []Answer{cardRow}
		g.Behaviors.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"hand": "cards"}
		in := postedSetup(everyoneSeesTheWholeMap{}, g)
		in.Senders = []Sender{cards()}
		return in
	}())
	require.ErrorContains(t, err, "names nobody")
}

func TestAStatusAStateGivesOnASendersMomentIsDueOnce(t *testing.T) {
	enc := outcomeHall(t, "dealt", map[string][]Consequence{"wary": {ssGives(WhoTheOneNamed)}})
	require.False(t, enc.HasDueStatuses(), "precondition")
	landOn(t, enc, "dealt", "alice", nil)

	due := enc.TakeDueStatuses()
	require.Equal(t, []DueStatus{{By: soGuard, State: "wary", Status: GrantedStatus{Member: "alice", Grant: ssGrant(WhoTheOneNamed), From: StatusOrigin{Kind: StatusOriginMember, ID: string(soGuard)}}}}, due,
		"due exactly as when a world beat moved him, and once")
	require.Empty(t, enc.TakeDueStatuses())
}

func TestWhatAStateOutcomeWritesGoesToTheLandingsAudience(t *testing.T) {
	recognized := func(audience []MemberID) *Encounter {
		enc := outcomeHall(t, "dealt", barred())
		landOn(t, enc, "dealt", "alice", audience)

		return enc
	}
	enc := recognized([]MemberID{"alice"})
	require.NotEmpty(t, storyBeats(t, enc, "alice", BeatRecognized), "positive first: the audience is told of the note")
	require.Empty(t, storyBeats(t, enc, "bob", BeatRecognized), "bob sees the guard and is not told")

	enc = recognized(nil)
	require.NotEmpty(t, landRecord(t, enc, BeatRecognized), "no audience: the record holds it")
	for _, who := range []MemberID{"alice", "bob"} {
		require.Empty(t, storyBeats(t, enc, who, BeatRecognized), "and nobody is told")
	}
}

// A host tells "he cannot act" from a landing that was malformed.
func TestLandSaysWhenTheCreatureCannotStep(t *testing.T) {
	hall := func(mutate func(*SetupInput)) *Encounter {
		in := landSetup(handRoutine(dealtRecipe(t, "dealt", nil), cardRow))
		mutate(in)
		enc, err := NewEncounter(in)
		require.NoError(t, err)

		return enc
	}
	out, err := hall(func(*SetupInput) {}).Land(landDealt(""))
	require.NoError(t, err)
	require.True(t, out.Answered, "positive first: an able guard lands")

	down := hall(func(in *SetupInput) { in.Participation = &oneDown{who: lGuard} })
	_, err = down.Land(landDealt(""))
	require.ErrorIs(t, err, ErrCannotStep)
	require.ErrorIs(t, err, ErrBadLanding)
	require.ErrorContains(t, err, "is down")

	fight := hall(func(in *SetupInput) {
		in.Field.Dispositions = []DispositionInput{{Between: [2]FactionID{postedGarrison, FactionParty}, Stance: StanceHostile}}
		for i := range in.Members {
			if in.Members[i].Kind == KindPlayer {
				in.Members[i].Faction = FactionParty
			}
		}
	})
	_, err = fight.Land(landDealt(""))
	require.ErrorIs(t, err, ErrCannotStep)
	require.ErrorIs(t, err, ErrBadLanding)
	require.ErrorContains(t, err, "in a fight")

	able := hall(func(*SetupInput) {})
	for name, mutate := range map[string]func(*LandInput){
		"an undeclared moment": func(in *LandInput) { in.Moment = "time" },
		"an unknown creature":  func(in *LandInput) { in.Creature = "nobody" },
		"an unknown sender":    func(in *LandInput) { in.Sender = "shop" },
	} {
		in := landDealt("")
		mutate(in)
		_, err := able.Land(in)
		require.ErrorIs(t, err, ErrBadLanding, name)
		require.NotErrorIs(t, err, ErrCannotStep, "%s is a bad landing, not a creature that cannot act", name)
	}
}
