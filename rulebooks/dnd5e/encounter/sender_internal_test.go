// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// sender_internal_test.go holds S3a of the one-door story (rpg-project#1583):
// a sender owns the words of the lists that answer to it, a list says its
// sender, and the world is the first sender with today's words.

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// cardsSender is a test sender: its rows carry `{"card": n}` and say "plays a
// card". It refuses a card above 9, by its own reason.
type cardsSender struct {
	name  SenderName
	words string
	// open is the sender's "is this row open now"; nil opens every row.
	open func(*behavior.Answer, behavior.Facts) bool
}

func (c cardsSender) Name() SenderName { return c.name }
func (c cardsSender) Moments() []BeatWord {
	return []BeatWord{
		{Word: "dealt", Written: writtenOn, Picks: true, Names: true, Label: "is dealt a hand"},
		{Word: "peeked", Written: writtenOn, Names: true, Label: "peeks at a hand"},
		{Word: "tallied", Written: writtenOn, Picks: true, Label: "is tallied"},
		{Word: "shown", Written: writtenOn, Picks: true, Names: true, StepStands: true, Label: "is shown a hand"},
	}
}
func (c cardsSender) Notices() []string            { return []string{"pot"} }
func (c cardsSender) Kind(*behavior.Answer) string { return "" }
func (c cardsSender) Open(row *behavior.Answer, facts behavior.Facts) bool {
	return c.open == nil || c.open(row, facts)
}
func (c cardsSender) Decode(raw []byte) (json.RawMessage, error) { return raw, nil }

func (c cardsSender) CheckRow(in *CheckRowInput) error {
	var card struct{ Card int }
	if len(in.Row.Host) == 0 {
		return fmt.Errorf("answer %q entry %d: a cards row carries a card: %w", in.Key, in.Index, ErrBadAnswer)
	}
	if err := json.Unmarshal(in.Row.Host, &card); err != nil || card.Card > 9 {
		return fmt.Errorf("answer %q entry %d: no card is above nine: %w", in.Key, in.Index, ErrBadAnswer)
	}
	return nil
}

func (c cardsSender) Words(in *RowWordsInput) (*RowWords, error) {
	return &RowWords{Full: c.words, Folded: c.words}, nil
}

func cards() cardsSender { return cardsSender{name: "cards", words: "plays a card"} }

func hostRow(raw string) Answer { return Answer{Weight: 1, Host: json.RawMessage(raw)} }

// cardsRoutine is a routine with the world's `time` list and a `hand` list
// that answers to `cards`.
func cardsRoutine(t *testing.T, hand ...Answer) *BehaviorInput {
	t.Helper()
	in := ordinaryBehavior(Table{AnswerTime: {{Weight: 1, Hold: true}}, "hand": hand})
	in.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"hand": "cards"}
	return in
}

func withCards(t *testing.T) SenderSet {
	t.Helper()
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{cards()}})
	require.NoError(t, err)
	return set
}

func TestAListWithNoSenderIsTheWorlds(t *testing.T) {
	in := ordinaryBehavior(holds())
	rt, err := newBehaviorRuntime(in, nil, nil)
	require.NoError(t, err)
	raw, err := json.Marshal(rt.toData())
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"lists"`, "a save made before senders existed carries no `lists`, and loads")

	// Positive first: a routine that does name a sender carries it.
	named := cardsRoutine(t, hostRow(`{"card":3}`))
	rt, err = newBehaviorRuntime(named, nil, withCards(t))
	require.NoError(t, err)
	raw, err = json.Marshal(rt.toData())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"lists":{"hand":"cards"}`)
}

func TestAWorldListRefusesFleeByTheWorldsRule(t *testing.T) {
	in := ordinaryBehavior(Table{AnswerTime: {{Weight: 1, Flee: true}}})
	_, err := newBehaviorRuntime(in, nil, nil)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "answer \"time\" entry 0: `flee` answers a social verdict, not time")

	// Positive first for the other side of the same rule: a verdict takes it.
	require.NoError(t, validateEntry(AnswerSuccess, 0, Answer{Weight: 1, Flee: true}))
}

func TestTheWorldRefusesARowThatCarriesAnotherSendersAnswer(t *testing.T) {
	require.NoError(t, validateEntry(AnswerTime, 0, Answer{Weight: 1, Hold: true}))
	err := validateEntry(AnswerTime, 0, hostRow(`{"card":3}`))
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "not one of the world's words")
}

func TestAListIsJudgedByItsSendersRules(t *testing.T) {
	set := withCards(t)
	_, err := newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":3}`)), nil, set)
	require.NoError(t, err, "positive first: a card the sender allows binds")

	_, err = newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":12}`)), nil, set)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "no card is above nine", "the sender's own reason, not the world's")

	// The shared checks still run first: a weight below one is the encounter's.
	bad := hostRow(`{"card":3}`)
	bad.Weight = 0
	_, err = newBehaviorRuntime(cardsRoutine(t, bad), nil, set)
	require.ErrorContains(t, err, "weighs 0")
}

func TestAListNamingASenderNobodyRegisteredIsRefusedByThatReason(t *testing.T) {
	_, err := newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":3}`)), nil, withCards(t))
	require.NoError(t, err, "positive first")

	_, err = newBehaviorRuntime(cardsRoutine(t, hostRow(`{"card":3}`)), nil, nil)
	require.ErrorIs(t, err, ErrBadSender)
	require.ErrorContains(t, err, `the list "hand" answers to the sender "cards", and none by that name is registered`)
}

func TestASenderNamedForAListTheRoutineLacksIsRefused(t *testing.T) {
	in := ordinaryBehavior(holds())
	in.Instances[0].Lists = map[behavior.AnswerKey]SenderName{"nowhere": "cards"}
	_, err := newBehaviorRuntime(in, nil, withCards(t))
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorContains(t, err, `names a sender for the list "nowhere", and the routine has no such list`)
}

func TestASenderIsRegisteredOnlyWhole(t *testing.T) {
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{cards()}})
	require.NoError(t, err, "positive first")
	got, ok := set.Of("cards")
	require.True(t, ok)
	require.Equal(t, SenderName("cards"), got.Name())
	_, ok = set.Of("")
	require.True(t, ok, "the empty name is the world's")

	for name, c := range map[string]struct {
		senders []Sender
		reason  string
	}{
		"no name":      {[]Sender{cardsSender{words: "x"}}, "has no name"},
		"the world":    {[]Sender{cardsSender{name: SenderWorld, words: "x"}}, "which is the world's"},
		"twice":        {[]Sender{cards(), cards()}, `"cards" is registered twice`},
		"a nil sender": {[]Sender{nil}, "is nil"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NewSenderSet(&NewSenderSetInput{Senders: c.senders})
			require.ErrorIs(t, err, ErrBadSender)
			require.ErrorContains(t, err, c.reason)
		})
	}
	_, err = NewSenderSet(nil)
	require.True(t, errors.Is(err, ErrNilInput))
}

func TestTheWorldIsAsASenderWhatTheRowsOfTodaySay(t *testing.T) {
	w := WorldSender()
	require.Equal(t, SenderWorld, w.Name())
	require.NotEmpty(t, w.Moments())
	require.Empty(t, w.Notices())
	_, err := w.Decode([]byte(`{}`))
	require.ErrorIs(t, err, ErrBadAnswer)

	got, err := w.Words(&RowWordsInput{Row: &Answer{Weight: 1, Attack: &Selector{Word: SelectorEnemy}}, Who: "the guard", Actor: "the one who acted"})
	require.NoError(t, err)
	require.Equal(t, "attacks the enemy", got.Full)
	require.Equal(t, "attacks the enemy", got.Folded)
	none, err := w.Words(&RowWordsInput{Row: &Answer{Weight: 1}, Who: "the guard"})
	require.NoError(t, err)
	require.Empty(t, none.Full, "a row that does nothing says nothing; the reader says so")
}

// The senders reach a member through the door a host uses: Setup, and a saved
// blob loaded again.
func TestSendersReachMembersThroughSetupAndLoad(t *testing.T) {
	mk := func(senders []Sender) (*Encounter, error) {
		m := MemberInput{ID: "goblin", Kind: KindMonster, Behaviors: cardsRoutine(t, hostRow(`{"card":3}`))}
		in := wakeSetup(&askedDriver{inner: BehaviorDriver{}}, m)
		in.Senders = senders
		return NewEncounter(in)
	}
	enc, err := mk([]Sender{cards()})
	require.NoError(t, err, "positive first")

	const unregistered = `the list "hand" answers to the sender "cards", and none by that name is registered`
	_, err = mk(nil)
	require.ErrorIs(t, err, ErrBadSender)
	require.ErrorContains(t, err, unregistered)
	_, err = mk([]Sender{cardsSender{name: SenderWorld, words: "x"}})
	require.ErrorIs(t, err, ErrBadSender)
	require.ErrorContains(t, err, "which is the world's")

	data := enc.ToData()
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var decoded EncounterData
	require.NoError(t, json.Unmarshal(raw, &decoded))
	caps := wakeCapabilities(&askedDriver{inner: BehaviorDriver{}})
	_, err = LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: caps, Senders: []Sender{cards()}})
	require.NoError(t, err)
	_, err = LoadEncounter(&LoadEncounterInput{Data: decoded, Capabilities: caps})
	require.ErrorIs(t, err, ErrBadSender, "a save that names a sender loads only where the host passes it")
	require.ErrorContains(t, err, unregistered)
}

// A member who joins later is judged by the encounter's senders, as a member
// of Setup is.
func TestAMemberWhoJoinsIsJudgedByTheEncountersSenders(t *testing.T) {
	enc, err := NewEncounter(func() *SetupInput {
		in := wakeSetup(&askedDriver{inner: BehaviorDriver{}})
		in.Senders = []Sender{cards()}
		return in
	}())
	require.NoError(t, err)
	_, err = enc.Join(&JoinInput{Member: "late", Kind: KindMonster, Cell: spatial.Position{X: 3, Y: 1},
		Behaviors: cardsRoutine(t, hostRow(`{"card":3}`))})
	require.NoError(t, err, "positive first: a list that answers to a registered sender joins")

	bare, err := NewEncounter(wakeSetup(&askedDriver{inner: BehaviorDriver{}}))
	require.NoError(t, err)
	_, err = bare.Join(&JoinInput{Member: "late", Kind: KindMonster, Cell: spatial.Position{X: 3, Y: 1},
		Behaviors: cardsRoutine(t, hostRow(`{"card":3}`))})
	require.ErrorIs(t, err, ErrBadSender)
	require.ErrorContains(t, err, "none by that name is registered")
}

// wordsSender is a sender that accepts every row and words each by a function.
type wordsSender struct {
	cardsSender
	say func(row *behavior.Answer) (*RowWords, error)
}

func (w wordsSender) CheckRow(*CheckRowInput) error              { return nil }
func (w wordsSender) Words(in *RowWordsInput) (*RowWords, error) { return w.say(in.Row) }

func bindWith(t *testing.T, say func(row *behavior.Answer) (*RowWords, error), rows ...Answer) error {
	t.Helper()
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{wordsSender{cardsSender: cards(), say: say}}})
	require.NoError(t, err, "a sender registers on its name alone; its wording is proven on its rows")
	_, err = newBehaviorRuntime(cardsRoutine(t, rows...), nil, set)
	return err
}

func cardOf(row *behavior.Answer) int {
	var c struct{ Card int }
	_ = json.Unmarshal(row.Host, &c)
	return c.Card
}

func TestASenderMustWordTheRowsItAccepts(t *testing.T) {
	ok := func(*behavior.Answer) (*RowWords, error) {
		return &RowWords{Full: "plays a card", Folded: "plays a card"}, nil
	}
	require.NoError(t, bindWith(t, ok, hostRow(`{"card":1}`), hostRow(`{"card":2}`)), "positive first: a sender that words every row binds")

	// Words fails only for card 7: the sender registers (bindWith asserts it)
	// and the one row is refused, naming its place, its list and the sender.
	picky := func(row *behavior.Answer) (*RowWords, error) {
		if cardOf(row) == 7 {
			return nil, errors.New("no words for a seven")
		}
		return ok(row)
	}
	err := bindWith(t, picky, hostRow(`{"card":1}`), hostRow(`{"card":7}`))
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, `answer "hand" entry 1: the sender "cards" cannot say this row: no words for a seven`)

	for name, c := range map[string]struct {
		words  RowWords
		reason string
	}{
		"empty full":   {RowWords{Full: "", Folded: "plays"}, `full wording "" is empty`},
		"empty folded": {RowWords{Full: "plays a card", Folded: ""}, `folded wording "" is empty`},
		"a capital":    {RowWords{Full: "Plays a card", Folded: "plays"}, "starts with a capital"},
		"a stop":       {RowWords{Full: "plays a card", Folded: "plays."}, "ends in a stop"},
		"a line break": {RowWords{Full: "plays\na card", Folded: "plays"}, "runs over a line"},
	} {
		t.Run(name, func(t *testing.T) {
			err := bindWith(t, func(*behavior.Answer) (*RowWords, error) { w := c.words; return &w, nil }, hostRow(`{"card":1}`))
			require.ErrorIs(t, err, ErrBadAnswer)
			require.ErrorContains(t, err, `answer "hand" entry 0: the sender "cards"`)
			require.ErrorContains(t, err, c.reason)
		})
	}
	err = bindWith(t, func(*behavior.Answer) (*RowWords, error) { return nil, nil }, hostRow(`{"card":1}`))
	require.ErrorContains(t, err, "gave no words for this row")
}

// recordingSender needs a payload on every row and records what it was asked.
type recordingSender struct {
	cardsSender
	checked, worded *[]int
}

func (r recordingSender) CheckRow(in *CheckRowInput) error {
	if len(in.Row.Host) == 0 {
		return fmt.Errorf("answer %q entry %d: this row carries no payload: %w", in.Key, in.Index, ErrBadAnswer)
	}
	*r.checked = append(*r.checked, cardOf(in.Row))
	return r.cardsSender.CheckRow(in)
}

func (r recordingSender) Words(in *RowWordsInput) (*RowWords, error) {
	*r.worded = append(*r.worded, cardOf(in.Row))
	return r.cardsSender.Words(in)
}

func TestAGroupInASendersListIsTheEncountersAndItsLeavesAreTheSenders(t *testing.T) {
	var checked, worded []int
	set, err := NewSenderSet(&NewSenderSetInput{Senders: []Sender{recordingSender{cardsSender: cards(), checked: &checked, worded: &worded}}})
	require.NoError(t, err)
	group := func(rows ...Answer) Answer { return Answer{Weight: 2, Rows: rows} }

	_, err = newBehaviorRuntime(cardsRoutine(t, group(hostRow(`{"card":4}`), hostRow(`{"card":5}`))), nil, set)
	require.NoError(t, err, "a group of payload rows binds: the sender is never asked about the group itself")
	require.ElementsMatch(t, []int{4, 5}, checked, "each leaf is checked by the sender")
	require.ElementsMatch(t, []int{4, 5}, worded, "and worded by it")

	_, err = newBehaviorRuntime(cardsRoutine(t, group(hostRow(`{"card":4}`), hostRow(`{"card":12}`))), nil, set)
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, "inside its group")
	require.ErrorContains(t, err, "no card is above nine", "the sender's reason for a leaf inside a group")
}

// A verdict is already the condition, for a group's own header too: the one
// world rule about a group (it was unpinned before this slice).
func TestAGroupUnderAVerdictTakesNoWhenOfItsOwn(t *testing.T) {
	leaf := Answer{Weight: 1, Flee: true}
	require.NoError(t, validateEntry(AnswerSuccess, 0, Answer{Weight: 1, Rows: []Answer{leaf}}), "positive first: a group with no `when`")
	require.NoError(t, validateEntry(AnswerTime, 0, Answer{Weight: 1, When: []When{{Enemy: EnemyReach}}, Rows: []Answer{{Weight: 1, Hold: true}}}),
		"and the same `when` is fine under time")

	err := validateEntry(AnswerSuccess, 3, Answer{Weight: 1, When: []When{{Enemy: EnemyReach}}, Rows: []Answer{leaf}})
	require.ErrorIs(t, err, ErrBadAnswer)
	require.ErrorContains(t, err, `answer "success" entry 3: a social verdict is already the condition`)
}
