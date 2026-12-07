// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// ErrBadSender is returned when a set of senders cannot be registered (one
// with no name, the world's name or a repeated name), or when a list names a
// sender nobody registered.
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

	// Decode takes the keys an author wrote on a row of a list that states this
	// sender, as a JSON object, and returns the canonical answer bytes or a
	// refusal sentence. The keys are the row's own, and everything but the keys
	// every sender shares comes here: the dialect keeps for itself exactly
	// `weight`, `when`, `use`, `with` and `as` (a weight, a condition, the bundle
	// a row uses), each meaning the same whoever the sender is. A line (`say`,
	// `loudness`) or an `activity` is the sender's to own or to refuse: a landing
	// returns only the sender's answer, so the encounter never speaks a line for
	// it. The keys come in the order a bundle's file wrote them; a definition's
	// table is read through its native form, whose keys are canonical (sorted).
	// The world's words are typed, so it refuses.
	Decode(raw []byte) (json.RawMessage, error)

	// CheckRow says whether a LEAF row is legal in the list. It is asked in
	// this order: the row's weight and loudness (the encounter's), then this
	// method, then the row's own shape ([behavior.Answer.Validate]), its `when`
	// words and selector rules (the encounter's), and last, for a sender other
	// than the world, [Sender.Words] (see [Sender.Words]). A group of rows is
	// the encounter's to check (weight, nesting, shape): the sender is asked
	// about each leaf row inside it, never about the group.
	CheckRow(in *CheckRowInput) error

	// Open says whether a host row may be picked now ([behavior.RowJudge]).
	Open(row *behavior.Answer, facts behavior.Facts) bool

	// Kind is the mood kind a host row loads under ([behavior.RowJudge]).
	Kind(row *behavior.Answer) string

	// Words says one LEAF answer as a clause that follows the creature, in
	// full and folded: a lower-case verb phrase with no subject and no
	// trailing stop ("plays a card"), because the reader supplies the subject
	// and the stop ("Guard plays a card."). A group is not asked: the reader
	// says the group and asks for each row inside.
	//
	// A sender other than the world owes a clause for every row its
	// [Sender.CheckRow] accepts: a row it cannot say, or says empty, or says
	// in a different shape, is refused at bind by that reason. The world is
	// exempt from every one of these checks, not only the empty rule: its
	// typed rows are said by the reader's own composition, and a row that only
	// teaches a fact does nothing, which the reader says.
	Words(in *RowWordsInput) (*RowWords, error)
}

// CheckRowInput is one row to judge and where it sits. Key is the list the
// row is in; Index is its place in it (inside a group, its place in the group).
type CheckRowInput struct {
	Key   AnswerKey
	Index int
	Row   *behavior.Answer
	// Creature is the member these rows belong to, where the check knows it:
	// a creature's own behaviours, at the site check and at his seating. Empty
	// when a list or a bundle is judged unplaced. A sender that judges a row
	// against where its creature sits reads it; one that does not ignores it.
	Creature MemberID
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
// Errors: [ErrBadSender] for a sender with no name, the world's name or a
// repeated name. A sender's wording is proven on its real rows, at bind
// ([Sender.Words]).
func NewSenderSet(in *NewSenderSetInput) (SenderSet, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	return newSenderSet(in.Senders)
}

// WorldSender is the world as a sender, for a reader with no other.
func WorldSender() Sender { return worldSender{} }

// newSenderSet registers the world and every sender in extra. A sender with
// no name, the world's name or a repeated name is refused, each by its reason.
func newSenderSet(extra []Sender) (SenderSet, error) {
	set := SenderSet{SenderWorld: worldSender{}}
	// owners is who declared each moment word: the world's first.
	owners := map[string]SenderName{}
	for _, b := range machineBeatWords {
		owners[b.Word] = SenderWorld
	}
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
		if err := checkSenderDeclarations(s, owners); err != nil {
			return nil, err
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
	{
		word := answerWord(*entry)
		switch word {
		case wordFlee:
			if !social {
				return fmt.Errorf("answer %q entry %d: `%s` answers a social verdict, not time: %w",
					key, i, word, ErrBadAnswer)
			}
		case wordHold, wordAttack, wordToward, wordDash, wordActivate, wordAway, wordSearch:
			if social {
				return fmt.Errorf("answer %q entry %d: `%s` is what a creature does with time: %w",
					key, i, word, ErrBadAnswer)
			}
		}
	}
	if len(entry.When) > 0 && social {
		return fmt.Errorf("answer %q entry %d: a social verdict is already the condition: %w",
			key, i, ErrBadAnswer)
	}

	return nil
}

// checkGroup is the world's rule about a group's own header, the world's
// private call (a group is the encounter's to check, and no other sender has a
// rule about it): under a verdict the verdict is already the condition, so the
// group names no `when` either.
func (worldSender) checkGroup(in *CheckRowInput) error {
	if len(in.Row.When) > 0 && isOptionKey(in.Key) {
		return fmt.Errorf("answer %q entry %d: a social verdict is already the condition: %w",
			in.Key, in.Index, ErrBadAnswer)
	}

	return nil
}

// clauseProblem says what is wrong with a clause a sender gave, or "" when it
// is the lower-case verb phrase the reader composes into a sentence.
func clauseProblem(clause string) string {
	switch {
	case clause == "":
		return "is empty"
	case clause != strings.TrimSpace(clause) || strings.ContainsAny(clause, "\n\r"):
		return "has spaces around it or runs over a line"
	case strings.HasSuffix(clause, ".") || strings.HasSuffix(clause, "!") || strings.HasSuffix(clause, "?"):
		return "ends in a stop, which the reader adds"
	}
	if r, _ := utf8.DecodeRuneInString(clause); unicode.IsUpper(r) {
		return "starts with a capital, but it follows the creature"
	}

	return ""
}

// checkSenderWords asks a non-world sender to say a leaf row the way the
// reader will, and refuses the row by reason when it cannot, says nothing, or
// says it in a shape the reader cannot compose.
func checkSenderWords(sender Sender, key AnswerKey, i int, entry Answer) error {
	if sender.Name() == SenderWorld {
		return nil
	}
	got, err := sender.Words(&RowWordsInput{Row: &entry, Who: "the creature", Actor: "the one who acted"})
	if err != nil {
		return fmt.Errorf("answer %q entry %d: the sender %q cannot say this row: %w: %w", key, i, sender.Name(), err, ErrBadAnswer)
	}
	if got == nil {
		return fmt.Errorf("answer %q entry %d: the sender %q gave no words for this row: %w", key, i, sender.Name(), ErrBadAnswer)
	}
	for _, c := range []struct{ form, clause string }{{"full", got.Full}, {"folded", got.Folded}} {
		if why := clauseProblem(c.clause); why != "" {
			return fmt.Errorf("answer %q entry %d: the sender %q's %s wording %q %s: %w", key, i, sender.Name(), c.form, c.clause, why, ErrBadAnswer)
		}
	}

	return nil
}

// checkSenderDeclarations refuses what a sender declares that the machine
// cannot carry: a moment with no word, a word that is an open family or reads
// as one, one the world or another sender already owns, a timed moment (a
// sleeping machine must still step on a sender's moment, so only the world's
// clock raises timed ones), and a notice with no name.
func checkSenderDeclarations(s Sender, owners map[string]SenderName) error {
	name := s.Name()
	for _, b := range s.Moments() {
		switch {
		case b.Word == "":
			return fmt.Errorf("sender %q declares a moment with no word: %w", name, ErrBadSender)
		case b.Open != SlotNone || strings.Contains(b.Word, ":"):
			return fmt.Errorf("sender %q declares the moment %q, which reads as one of a family: a sender's moments are whole words: %w", name, b.Word, ErrBadSender)
		case b.Timed:
			return fmt.Errorf("sender %q declares the moment %q as timed: only the world's clock raises a timed moment, so a sleeping machine would not step on it: %w", name, b.Word, ErrBadSender)
		}
		if owner, taken := owners[b.Word]; taken {
			return fmt.Errorf("the moment %q is declared by both %q and %q: %w", b.Word, owner, name, ErrBadSender)
		}
		owners[b.Word] = name
	}
	for _, n := range s.Notices() {
		if strings.TrimSpace(n) == "" {
			return fmt.Errorf("sender %q declares a notice with no name: %w", name, ErrBadSender)
		}
	}

	return nil
}

// momentOf is the moment a sender declares by word.
func momentOf(s Sender, word string) (BeatWord, bool) {
	for _, b := range s.Moments() {
		if b.Word == word {
			b.Sender = s.Name()
			return b, true
		}
	}

	return BeatWord{}, false
}

// senderMoments is every moment of every sender but the world's, stamped with
// its sender, by word: the beats the machine's vocabulary gains.
func (s SenderSet) senderMoments() map[string]BeatWord {
	out := map[string]BeatWord{}
	for name, sender := range s {
		if name == SenderWorld {
			continue
		}
		for _, b := range sender.Moments() {
			b.Sender = name
			out[b.Word] = b
		}
	}

	return out
}

// MomentOf is the moment a sender declares by its word (not the world's).
func (s SenderSet) MomentOf(word string) (BeatWord, bool) {
	b, ok := s.senderMoments()[word]

	return b, ok
}

// NamingBeats is every beat that names the one it is about: the world's, in
// table order, then the senders' naming moments. It is the one list every
// sentence that says where a note about the one named is read takes, and
// [SenderSet.namingMoments] is the one rule behind it. No senders is the
// world's alone.
func NamingBeats(senders []Sender) []string {
	out := familyNaming.beats()
	if set, err := newSenderSet(senders); err == nil {
		out = append(out, set.namingMoments()...)
	}

	return out
}

// namingMoments is the words of the sender moments that name who they are
// about: a note about the one named is as sound on a state entered by one of
// them as on a world beat that names one.
func (s SenderSet) namingMoments() []string {
	var out []string
	for word, b := range s.senderMoments() {
		if b.Names {
			out = append(out, word)
		}
	}
	slices.Sort(out)

	return out
}
