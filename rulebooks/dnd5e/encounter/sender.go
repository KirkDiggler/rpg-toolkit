// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// ErrBadSender is returned when a set of senders cannot be registered: one
// with no name, the world's name, a repeated name, or no wording for its
// rows. A sender every reader must ask for words is incomplete without them.
var ErrBadSender = errors.New("encounter: sender cannot be registered")

// Sender is everything a reader or the site check asks of the owner of a
// list's answers (rpg-project#1583, "Lists and words"). The world is one; a
// game table is another. mind/* carries a sender's answer unread
// ([behavior.Answer.Host]); the words, the legality and the meaning belong to
// the sender, and the encounter never imports a game to learn them.
//
// A Sender is also the [behavior.RowJudge] of the lists it owns.
type Sender interface {
	// Name is who this is, as a list says it ([BoundBehavior.Lists]).
	Name() SenderName

	// Moments are the moments it lands on a creature's machine.
	Moments() []BeatWord

	// Notices are the number names it may hand his machine to read; the world
	// hands none.
	Notices() []string

	// Decode takes the keys an author wrote on a row, as JSON, and returns the
	// canonical answer bytes or a refusal sentence. The world's words are
	// typed, so it refuses.
	Decode(raw []byte) (json.RawMessage, error)

	// CheckRow says whether the row is legal in the list. The shared checks
	// (weight, loudness, group shape, `when` words, selector rules) are the
	// encounter's and were asked first.
	CheckRow(in *CheckRowInput) error

	// Open says whether a host row may be picked now ([behavior.RowJudge]).
	Open(row *behavior.Answer, facts behavior.Facts) bool

	// Kind is the mood kind a host row loads under ([behavior.RowJudge]).
	Kind(row *behavior.Answer) string

	// Words says one answer, in full and folded. A group row is not asked:
	// the reader says the group and asks for each row inside.
	Words(in *RowWordsInput) (*RowWords, error)
}

// CheckRowInput is one row to judge and where it sits.
type CheckRowInput struct {
	// Key is the list the row is in; Index is its place in it.
	Key   AnswerKey
	Index int
	Row   *behavior.Answer
	// Group is true when the row is a group of rows, judged after its shape.
	Group bool
}

// RowWordsInput is one answer to say. Who is how the reader names the
// creature; Actor is who the row's `actor` selector names for its deed.
type RowWordsInput struct {
	Row   *behavior.Answer
	Who   string
	Actor string
}

// RowWords is the answer said in full and folded: a clause that follows the
// creature ("attacks the enemy"), empty when the row does nothing.
type RowWords struct{ Full, Folded string }

// SenderName names who lands a moment on a creature's machine.
type SenderName string

// SenderWorld is the world: time, a turn, a bump, a hail, a sound, a sighting.
// Every list that names no sender answers to it.
const SenderWorld SenderName = "world"

// SenderSet is the senders a build knows: the world, and the ones its host
// passed in.
type SenderSet map[SenderName]Sender

// NewSenderSetInput is the senders a host passes in beside the world.
type NewSenderSetInput struct{ Senders []Sender }

// NewSenderSet registers the world and every sender in the input; readers
// that say a row's words ask the set for the list's sender.
//
// Errors: [ErrBadSender] for a sender with no name, the world's name, a
// repeated name, or no wording for its rows.
func NewSenderSet(in *NewSenderSetInput) (SenderSet, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	return newSenderSet(in.Senders)
}

// WorldSender is the world as a sender, for a reader with no other.
func WorldSender() Sender { return worldSender{} }

// newSenderSet registers the world and every sender in extra. A sender with
// no name, the world's name, a repeated name, or no wording for a probe host
// row is refused, each by its reason.
func newSenderSet(extra []Sender) (SenderSet, error) {
	set := SenderSet{SenderWorld: worldSender{}}
	for i, s := range extra {
		if s == nil {
			return nil, fmt.Errorf("sender %d is nil: %w", i, ErrBadSender)
		}
		name := s.Name()
		switch name {
		case "":
			return nil, fmt.Errorf("sender %d has no name: %w", i, ErrBadSender)
		case SenderWorld:
			return nil, fmt.Errorf("sender %d is named %q, which is the world's: %w", i, name, ErrBadSender)
		}
		if _, dup := set[name]; dup {
			return nil, fmt.Errorf("sender %q is registered twice: %w", name, ErrBadSender)
		}
		probe, err := s.Words(&RowWordsInput{Row: &behavior.Answer{Weight: 1, Host: json.RawMessage(`{}`)}, Who: "the creature", Actor: "the one who acted"})
		if err != nil || probe == nil || probe.Full == "" || probe.Folded == "" {
			return nil, fmt.Errorf("sender %q has no wording for its rows (a reader would have nothing to say): %w", name, ErrBadSender)
		}
		set[name] = s
	}

	return set, nil
}

// Of returns the sender a list names; the empty name is the world's.
func (s SenderSet) Of(name SenderName) (Sender, bool) {
	if name == "" || name == SenderWorld {
		return worldSender{}, true
	}
	sender, ok := s[name]

	return sender, ok
}

// worldSender is the world as the first sender, with today's words: typed
// rows, the world's two kinds of list (`time` and a verdict), and the world's
// moments.
type worldSender struct{}

var _ Sender = worldSender{}
var _ behavior.RowJudge = worldSender{}

func (worldSender) Name() SenderName { return SenderWorld }

func (worldSender) Moments() []BeatWord { return slices.Clone(machineBeatWords) }

func (worldSender) Notices() []string { return nil }

func (worldSender) Decode([]byte) (json.RawMessage, error) {
	return nil, fmt.Errorf("the world's answers are typed words, not a payload: %w", ErrBadAnswer)
}

// Open: a typed row never reaches a judge, so the world has nothing to close.
func (worldSender) Open(*behavior.Answer, behavior.Facts) bool { return true }

// Kind: a typed row is loaded by its own word.
func (worldSender) Kind(*behavior.Answer) string { return "" }

// CheckRow is the world's rule for a word's legality, by the kind of list: a
// verdict (an option's success or failure) is social, and every other list is
// time.
func (worldSender) CheckRow(in *CheckRowInput) error {
	key, i, entry := in.Key, in.Index, in.Row
	social := isOptionKey(key)
	if len(entry.Host) > 0 {
		return fmt.Errorf("answer %q entry %d: a row that carries a sender's answer is not one of the world's words: %w",
			key, i, ErrBadAnswer)
	}
	if !in.Group {
		word := answerWord(*entry)
		switch word {
		case wordFlee:
			if !social {
				return fmt.Errorf("answer %q entry %d: `%s` answers a social verdict, not time: %w",
					key, i, word, ErrBadAnswer)
			}
		case wordPlay:
			if key != AnswerTable {
				return fmt.Errorf("answer %q entry %d: `play` names a way of playing a game, and only the %q key asks for one: %w",
					key, i, AnswerTable, ErrBadAnswer)
			}
		case wordHold, wordAttack, wordToward, wordDash, wordActivate, wordAway, wordSearch:
			if social {
				return fmt.Errorf("answer %q entry %d: `%s` is what a creature does with time: %w",
					key, i, word, ErrBadAnswer)
			}
		}
		if key == AnswerTable && word != wordPlay {
			return fmt.Errorf("answer %q entry %d: the %q key takes only `play`, not %q: %w",
				key, i, AnswerTable, word, ErrBadAnswer)
		}
	}
	if len(entry.When) > 0 && social {
		return fmt.Errorf("answer %q entry %d: a social verdict is already the condition: %w",
			key, i, ErrBadAnswer)
	}

	return nil
}
