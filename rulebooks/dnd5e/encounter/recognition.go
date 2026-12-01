// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// recognition.go is ADMISSION IS RECOGNITION (rpg-project#928, the gate's
// first consequence; design #916 R6 as ruled on #925 on 2026-11-11).
//
// # A relationship record, holder → subject on a topic
//
// Admission is neither a fact in the walker's head nor a door opened for
// everyone. It is a guard RECOGNISING people: a holding in the run's intel
// store whose observer is the guard, whose subject is the person, and whose
// TOPIC ([TopicID]) is authored content naming what he holds about them
// (`admitted`). Sight lives on the default topic and is never touched by a
// named one: perception reads the default topic only, so no sight reader can
// mistake a recognition for a sighting (mind/perception rule 12).
//
// # One write, authored once on the interaction
//
// What follows an interaction ENTERING a state is authored on the
// interaction, keyed by that state ([InteractionInput.Outcomes]), never
// copied onto each guard's lines. So every line that leads to `admitted`, on
// any guard, writes the same thing. It hangs BESIDE the recipe, keyed by the
// entered state, rather than as a machine act: `mind/machine`'s acts are its
// own closed vocabulary (pick, wake_in, …), and teaching it what a guard
// recognises would put this module's nouns into a leaf that knows none of
// them. A table keyed by entered state also fires the same consequence from
// every transition into the state, whichever beat drove it — "one write,
// usable from any outcome". A terminal state is entered once, so its
// consequence happens once.
//
// The one consequence kind is [Recognition]: holders come to hold a topic
// about subjects, through a channel. Its words are fixed and few — exactly
// what the gate uses — and every other word is refused at the door:
//
//   - the holder is the member the line was SAID TO ([RecognitionSpokenTo]),
//     who judged it ([ChannelJudgement]);
//   - the subjects are the speaker's party HE SEES at that moment
//     ([RecognitionPartyInSight]): the speaker's faction, read from his own
//     sight testimony, the reading his testimony and every hold refusal use.
//     A member out of his sight, or one sneaking past his notice, is not
//     recognised; a member who was not there is not admitted;
//   - optionally, the interaction's OTHER carriers who witnessed the answer
//     hold the same topic about the same subjects, heard
//     ([RecognitionCarriersWhoWitnessed], [ChannelHeard]). A carrier who did
//     not witness it holds nothing: sharing beyond that is a means not yet
//     built (rpg-project#928, "needs seen").
//
// # One write, a second place to hang it (rpg-project#929)
//
// The same [Consequence] may hang on a reply line's SUCCESS row
// ([Option.Grants], [RowGrant]): a recognised member coming back to vouch,
// a straggler making their own case. It is written by the same path, by the
// same live sight, inside the same Speak, and EVERY TIME the row lands —
// a record already held is confirmed, never written new, so when the holder
// first recognised someone survives. A checked line's FAILURE row may carry
// one too (rpg-project#932), landing only when the line is missed: a guard
// who turns a straggler away holds that he did. A second
// subject word, [RecognitionSpeaker], recognises the speaker alone. On a
// line, `heard_by` means the other carriers of the interaction the line
// reads or advances; a line that names none has nobody to hear it, and
// `heard_by` is refused there.
//
// # A routine wakes on a topic (rpg-project#929)
//
// A holder who comes to hold a topic for the first time hears the `topic`
// beat ([beatTopic]), landed as a learned fact's `fact` beat is and answered
// at the next raise; a guard reads which topic as `topic:<id>`
// ([MachineTopic]), true while the member holds it about anybody, from his
// OWN holdings. A state not listening does not hear it; a later state that
// listens reads the guard on the next topic beat, as `fact` works.
//
// # One question, asked the same way everywhere
//
// [TriggerRecognized] asks "does the OTHER PARTY hold this topic about me".
// On a reply line's `requires`, the other party is the creature spoken to and
// "me" the speaker; on a post's pass ([Post.Pass]), the other party is the
// post's holder and "me" the walker. One evaluator ([Encounter.recognizes])
// answers both.

// TopicID names what a holder holds about a subject beyond where they are —
// the topic of an intel record (holder, subject, topic). Authored content:
// the module carries it and compares it, and never reads meaning into it.
type TopicID string

// TriggerRecognized is the requirement "the other party holds this topic
// about me" (`{ recognized: <topic> }`, rpg-project#928).
//
// On an option's `requires` the other party is the creature the line is
// said to and "me" is the speaker; a line said to a prop has no other party
// who could hold anything, and the door refuses the requirement there. On a
// post's pass the other party is the post's holder and "me" is the walker.
//
// READ, NEVER EDGE-FIRED, as [TriggerHolds] is: an ending, an arrival and an
// until refuse it, because nothing notices a holding change in order to fire
// one.
type TriggerRecognized struct {
	// Topic is the topic the other party must hold about "me". REQUIRED
	// non-empty, and one some interaction's outcome grants.
	Topic TopicID

	// As is the value the note must carry (rpg-project#1007). Empty asks
	// whether the topic is noted at all, whatever value it carries or none:
	// today's question exactly. Non-empty is true only for a note that
	// carries exactly this value, and must be one some give carries.
	As string `json:"As,omitempty"`

	// Anyone makes the question "does the creature spoken to hold this topic
	// about ANYBODY" (rpg-project#989, slice 8i), the speaker included: the
	// read a machine's `noted.anyone:` makes, by the same function
	// ([Encounter.holdsAboutAnybody]). False is the question this type has
	// always asked, about "me". Only a line's `requires` may set it, and with
	// no [TriggerRecognized.As]: no line needs a value about anyone yet.
	Anyone bool `json:"Anyone,omitempty"`
}

// isTrigger marks TriggerRecognized as a Trigger.
func (t TriggerRecognized) isTrigger() {}

// Consequence is one thing that follows an interaction entering a state
// ([InteractionInput.Outcomes]). Exactly one kind is set: [Recognition];
// on an interaction's outcome only, [Arrest] or [Jail] (arrest.go, jail.go,
// rpg-project#925); on a line's row only, Tells or [RelocateGrant]
// (passage.go, rpg-project#958).
type Consequence struct {
	// Recognize is: holders come to hold a topic about subjects.
	Recognize *Recognition `json:"recognize,omitzero"`

	// Arrest is: the speaker's party is arrested, to be held in a cell.
	// Only on an interaction's outcome.
	Arrest *Arrest `json:"arrest,omitzero"`

	// Jail is: the taken of this interaction's arrest are moved into its
	// cell. Only on an interaction's outcome, and only on an interaction that
	// arrests.
	Jail *Jail `json:"jail,omitzero"`

	// Tells is: whoever caught the answer comes to hold an intel record, as
	// a holder of it does — and so learns what it reveals (passage.go,
	// rpg-project#958). Only on a line's row.
	Tells IntelID `json:"tells,omitzero"`

	// Relocate is: the speaker is set down in a region (passage.go,
	// rpg-project#958). Only on a line's row.
	Relocate *RelocateGrant `json:"relocate,omitzero"`

	// ApplyStatus is: the speaker is given a status effect an author wrote
	// (status_grant.go, rpg-project#1024). The encounter does not apply it;
	// the landed row returns it on the verb's output. Only on a line's row.
	ApplyStatus *StatusGrant `json:"applyStatus,omitzero"`
}

// RecognitionHolder names who comes to hold the topic.
type RecognitionHolder string

// RecognitionSubjects names whom the topic is held about.
type RecognitionSubjects string

// RecognitionHearers names who else holds the topic, having heard it.
type RecognitionHearers string

const (
	// RecognitionSpokenTo is the member the line that moved the interaction
	// was said to. A line said to a prop has none, and grants nothing.
	RecognitionSpokenTo RecognitionHolder = "spoken_to"

	// RecognitionPartyInSight is the speaker's party — the members of the
	// speaker's faction, the speaker included — whom the holder sees on
	// live sight now, never from stored testimony ([Encounter.grantRecognition]).
	RecognitionPartyInSight RecognitionSubjects = "party_in_sight"

	// RecognitionSpeaker is the speaker alone, when the holder sees them
	// (rpg-project#929): a straggler making their own case is recognised
	// themselves, never whoever stands beside them.
	RecognitionSpeaker RecognitionSubjects = "speaker"

	// RecognitionCarriersWhoWitnessed is every OTHER carrier of the
	// interaction (a member whose lines name it) who witnessed the line and
	// is up: each holds the same topic about the same subjects, heard.
	RecognitionCarriersWhoWitnessed RecognitionHearers = "carriers_who_witnessed"
)

// Recognition is the consequence "holders come to hold a topic about
// subjects, through a channel" (rpg-project#928). Every word is one of the
// fixed constants; any other is refused when the interaction is checked.
type Recognition struct {
	// Topic is the topic held. REQUIRED non-empty; authored content.
	Topic TopicID `json:"topic"`

	// Holder is who holds it, through [ChannelJudgement]. REQUIRED:
	// [RecognitionSpokenTo].
	Holder RecognitionHolder `json:"holder"`

	// About is whom it is held about. REQUIRED: [RecognitionPartyInSight].
	About RecognitionSubjects `json:"about"`

	// HeardBy is who else holds it, through [ChannelHeard]. Empty: nobody.
	// Otherwise [RecognitionCarriersWhoWitnessed].
	HeardBy RecognitionHearers `json:"heard_by,omitzero"`

	// As is the value the note carries (rpg-project#1007): a plain string,
	// empty meaning no value. One note is held per holder, subject and topic;
	// a give with a different value replaces the held note, the same value
	// confirms it. Refused on the engine's own topics ([TopicArrested],
	// [TopicWanted], [TopicJailed]), and a topic is given with a value
	// everywhere it is given, or nowhere.
	As string `json:"as,omitzero"`
}

// ChannelJudgement is the intel channel a holder comes to hold a topic
// through when it is his own call: the guard who heard the claim and let
// the party in recognised them himself.
const ChannelJudgement = "judgement"

// ChannelHeard is the intel channel a carrier comes to hold a topic through
// when he witnessed another's judgement: he heard the guard let them in.
const ChannelHeard = "heard"

// BeatRecognized is the "beat" value of the story beat appended when a
// holder comes to hold a topic about subjects: the holder, the subjects, the
// topic, the channel and the interaction whose outcome it was. Audienced to
// the line's witnesses, as [BeatInteraction] is. EXPORTED BECAUSE A DECODER
// READS IT.
const BeatRecognized = "recognized"

// validateOutcomes refuses an interaction's outcomes nobody could author on
// purpose: a state its recipe does not declare, a state with no consequence,
// a consequence of no kind, and any word of a [Recognition] that is not one
// of its constants.
func validateOutcomes(id InteractionID, states map[string]bool, outcomes map[string][]Consequence) error {
	for _, state := range slices.Sorted(maps.Keys(outcomes)) {
		if !states[state] {
			return fmt.Errorf("interaction %q outcome %q is not a state of its recipe", id, state)
		}
		if len(outcomes[state]) == 0 {
			return fmt.Errorf("interaction %q outcome %q names no consequence", id, state)
		}
		for i, c := range outcomes[state] {
			what := fmt.Sprintf("interaction %q outcome %q consequence %d", id, state, i)
			if c.Relocate != nil {
				return fmt.Errorf("%s relocates: a relocate moves the speaker on a line's row; an interaction's outcome uses `jail`", what)
			}
			if c.Tells != "" {
				return fmt.Errorf("%s tells a record: a line's row tells whoever caught its answer; an outcome tells nobody", what)
			}
			if c.ApplyStatus != nil {
				return fmt.Errorf("%s gives a status: a line's row gives a status; an outcome gives nobody one", what)
			}
			if c.Jail != nil {
				if c.Recognize != nil || c.Arrest != nil {
					return fmt.Errorf("%s is of two kinds: one consequence is one kind", what)
				}
				if err := validateJailShape(what, *c.Jail); err != nil {
					return err
				}
				if !arrests(outcomes) {
					return fmt.Errorf("%s jails, and the interaction arrests nobody: a jail takes the taken of the interaction's own arrest", what)
				}
				continue
			}
			if c.Arrest != nil {
				if c.Recognize != nil {
					return fmt.Errorf("%s is of two kinds: one consequence is one kind", what)
				}
				if err := validateArrestShape(what, *c.Arrest); err != nil {
					return err
				}
				continue
			}
			if err := validateConsequence(what, c, true); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateConsequence refuses one consequence nobody could author on
// purpose: no kind, no topic, and any word that is not one of its constants.
// The bool is whether the place names an interaction. It no longer changes
// the answer: `heard_by` is heard by whoever caught a line's words, with or
// without a conversation to carry (rpg-project#1381), so it is written either
// way and the argument is kept only for its callers.
func validateConsequence(what string, c Consequence, _ bool) error {
	r := c.Recognize
	if c.Tells != "" || c.Relocate != nil || c.ApplyStatus != nil {
		return validatePassageGrant(what, c)
	}
	switch {
	case c.Arrest != nil:
		return fmt.Errorf("%s arrests: an arrest follows an interaction entering a state, never a line's row", what)
	case c.Jail != nil:
		return fmt.Errorf("%s jails: a jail follows an interaction entering a state, never a line's row", what)
	case r == nil:
		return fmt.Errorf("%s is of no kind: the one kind is recognize", what)
	case r.Topic == "":
		return fmt.Errorf("%s recognizes on no topic", what)
	case r.As != "" && isEngineTopic(r.Topic):
		return errEngineTopicValue(what, r.Topic, r.As)
	case r.Holder != RecognitionSpokenTo:
		return fmt.Errorf("%s holder %q: the holder is %q", what, r.Holder, RecognitionSpokenTo)
	case r.About != RecognitionPartyInSight && r.About != RecognitionSpeaker:
		return fmt.Errorf("%s about %q: the subjects are %q or %q", what, r.About, RecognitionPartyInSight, RecognitionSpeaker)
	case r.HeardBy != "" && r.HeardBy != RecognitionCarriersWhoWitnessed:
		return fmt.Errorf("%s heard_by %q: the hearers are %q, or none", what, r.HeardBy, RecognitionCarriersWhoWitnessed)
	}
	return nil
}

// cloneOutcomes copies an interaction's outcomes so no caller's value is
// aliased. Nil stays nil.
func cloneOutcomes(outcomes map[string][]Consequence) map[string][]Consequence {
	if outcomes == nil {
		return nil
	}
	out := make(map[string][]Consequence, len(outcomes))
	for state, cs := range outcomes {
		copied := make([]Consequence, 0, len(cs))
		for _, c := range cs {
			if c.Recognize != nil {
				r := *c.Recognize
				c.Recognize = &r
			}
			if c.ApplyStatus != nil {
				g := *c.ApplyStatus
				g.Status = append(json.RawMessage(nil), g.Status...)
				if g.Until != nil {
					u := *g.Until
					g.Until = &u
				}
				c.ApplyStatus = &g
			}
			if c.Arrest != nil {
				a := cloneArrest(*c.Arrest)
				c.Arrest = &a
			}
			if c.Jail != nil {
				j := *c.Jail
				c.Jail = &j
			}
			if c.Relocate != nil {
				g := *c.Relocate
				c.Relocate = &g
			}
			copied = append(copied, c)
		}
		out[state] = copied
	}
	return out
}

// topicGrants is every topic the run gives and, for each, the set of values
// it is given with (rpg-project#1007): "" is a give with no value. Asking
// whether a topic is given is [topicGrants.gives]; whether it is given with a
// value is [topicGrants.givesAs].
type topicGrants map[TopicID]map[string]bool

// add records one give of topic as value.
func (g topicGrants) add(topic TopicID, as string) {
	if g[topic] == nil {
		g[topic] = map[string]bool{}
	}
	g[topic][as] = true
}

// gives reports whether any give carries topic.
func (g topicGrants) gives(topic TopicID) bool { return len(g[topic]) > 0 }

// givesAs reports whether some give carries topic with exactly the value
// given. The empty value is a give with none.
func (g topicGrants) givesAs(topic TopicID, as string) bool { return g[topic][as] }

// merge adds every give of other to g.
func (g topicGrants) merge(other topicGrants) {
	for topic, values := range other {
		for as := range values {
			g.add(topic, as)
		}
	}
}

// isEngineTopic reports whether topic is one the engine gives itself.
func isEngineTopic(topic TopicID) bool {
	return topic == TopicArrested || topic == TopicWanted || topic == TopicJailed
}

// errEngineTopicValue is the refusal of a value on an engine topic.
func errEngineTopicValue(what string, topic TopicID, as string) error {
	return fmt.Errorf("%s gives %q as %q: %q is the engine's own topic and has no value", what, topic, as, topic)
}

// checkTopicValues refuses a run that gives one topic with a value in one
// place and with none in another: a topic has a value everywhere it is
// given, or nowhere (rpg-project#1007). An arrest and a jail give their
// topics with none.
func checkTopicValues(g topicGrants) error {
	for _, topic := range slices.Sorted(maps.Keys(g)) {
		if !g[topic][""] || len(g[topic]) < 2 {
			continue
		}
		for _, as := range slices.Sorted(maps.Keys(g[topic])) {
			if as != "" {
				return fmt.Errorf("the topic %q is given as %q in one place and with no value in another: "+
					"a topic has a value everywhere it is given, or nowhere", topic, as)
			}
		}
	}
	return nil
}

// grantedTopics is every topic some interaction's outcome grants, or some
// line's answer among the lists given grants (rpg-project#929), with the
// values each is given with (rpg-project#1007): the topics a
// [TriggerRecognized] may name, and the values it may ask for.
func grantedTopics(interactions map[InteractionID]*interactionRecord, machines []map[string][]Consequence, lines ...[]Option) topicGrants {
	out := topicGrants{}
	// A creature's machine gives the topics of its state outcomes
	// (rpg-project#989): a line may require one only a machine gives.
	for _, outcomes := range machines {
		for _, cs := range outcomes {
			for _, c := range cs {
				if c.Recognize != nil {
					out.add(c.Recognize.Topic, c.Recognize.As)
				}
			}
		}
	}
	for _, r := range interactions {
		for _, cs := range r.input.Outcomes {
			for _, c := range cs {
				if c.Recognize != nil {
					out.add(c.Recognize.Topic, c.Recognize.As)
				}
				// An arrest grants both its topics (arrest.go).
				if c.Arrest != nil {
					out.add(TopicArrested, "")
					out.add(TopicWanted, "")
				}
				// A jail grants its own (jail.go).
				if c.Jail != nil {
					out.add(TopicJailed, "")
				}
			}
		}
	}
	for _, options := range lines {
		for _, o := range options {
			for _, g := range o.Grants {
				if g.Consequence.Recognize != nil {
					out.add(g.Consequence.Recognize.Topic, g.Consequence.Recognize.As)
				}
			}
		}
	}
	return out
}

// RowGrant is one consequence a line's row lands when that row is the one
// answered (rpg-project#929): the same [Consequence] an interaction's
// outcome uses, hung on a reply instead of a state. Every time the row lands
// it grants again, for whoever is in sight then; a record that is already
// held is confirmed, never written new.
//
// A FAILURE ROW MAY GRANT TOO (rpg-project#932): a guard who turns a
// straggler away comes to hold that he did, so the claim is not offered to
// the same speaker twice. It lands only when a checked line is missed — a
// plain line has no failure rows to hang one on.
type RowGrant struct {
	// Row is the index of the row whose landing grants: in [Option.Success],
	// or in [Option.Failure] when Failure is set.
	Row int `json:"row"`

	// Failure is true when Row indexes the failure rows (rpg-project#932):
	// the grant lands when the line is missed. False, the zero value, is a
	// success row's, as every grant before this field was.
	Failure bool `json:"failure,omitempty"`

	// Consequence is what it grants.
	Consequence Consequence `json:"consequence"`
}

// validateGrants refuses a line's grants nobody could author on purpose: a
// row the line does not have, and a consequence [validateConsequence]
// refuses.
func validateGrants(o Option) error {
	for i, g := range o.Grants {
		what := fmt.Sprintf("option %q grant %d", o.ID, i)
		verdict, rows := AnswerSuccess, o.Success
		if g.Failure {
			verdict, rows = AnswerFailure, o.Failure
		}
		if g.Row < 0 || g.Row >= len(rows) {
			return fmt.Errorf("%s names %s row %d, and the line has %d", what, verdict, g.Row, len(rows))
		}
		if err := validateConsequence(what, g.Consequence, true); err != nil {
			return err
		}
	}
	return nil
}

// cloneGrants copies a line's grants so no caller's value is aliased.
func cloneGrants(grants []RowGrant) []RowGrant {
	if grants == nil {
		return nil
	}
	out := make([]RowGrant, 0, len(grants))
	for _, g := range grants {
		if g.Consequence.Recognize != nil {
			r := *g.Consequence.Recognize
			g.Consequence.Recognize = &r
		}
		if g.Consequence.Relocate != nil {
			r := *g.Consequence.Relocate
			g.Consequence.Relocate = &r
		}
		out = append(out, g)
	}
	return out
}

// grantStatus is one status grant landing: returned, not applied
// (status_grant.go) — one [GrantedStatus] for each member its word resolves
// to now ([landing.whoNow]), appended to given. A member given has this
// status from this row already is not named again.
func (e *Encounter) grantStatus(g StatusGrant, line recognitionLine, given []GrantedStatus) ([]GrantedStatus, error) {
	receivers, err := e.landingOf(line).whoNow(WhoInApplyStatusTo, g.To)
	if err != nil {
		return nil, err
	}
	for _, member := range receivers {
		if slices.ContainsFunc(given, func(s GrantedStatus) bool { return s.Member == member && s.Grant.ID == g.ID }) {
			continue
		}
		grant := g
		grant.Status = append(json.RawMessage(nil), g.Status...)
		given = append(given, GrantedStatus{Member: member, Grant: grant})
	}
	return given, nil
}

// applyGrants runs every grant of the row that answered the line — a
// success row when it landed, a failure row when it was missed
// (rpg-project#929, #932): the same write an outcome makes, by the same live
// sight, inside the same Speak. It returns the fight a relocation formed on
// arrival, if one did (rpg-project#958).
func (e *Encounter) applyGrants(o Option, beaten bool, row int, line recognitionLine) (*FormedBubble, []GrantedStatus, error) {
	var formed *FormedBubble
	var statuses []GrantedStatus
	for _, g := range o.Grants {
		if g.Failure == beaten || g.Row != row {
			continue
		}
		var err error
		switch c := g.Consequence; {
		case c.Recognize != nil:
			err = e.grantRecognition(*c.Recognize, line)
		case c.Tells != "":
			err = e.grantTells(c.Tells, line)
		case c.Relocate != nil:
			formed, err = e.grantRelocate(*c.Relocate, line)
		case c.ApplyStatus != nil:
			statuses, err = e.grantStatus(*c.ApplyStatus, line, statuses)
		}
		if err != nil {
			return nil, nil, fmt.Errorf("option %q grant: %w", o.ID, err)
		}
	}
	return formed, statuses, nil
}

// holdsAboutAnybody reports whether holder holds topic about ANYBODY: any
// subject he holds that named topic about, the speaker of a line included,
// read from his OWN holdings and never the truth. THE ONE READ a machine's
// `noted.anyone:` guard ([addGuardFacts]) and a line's `about: anyone`
// ([TriggerRecognized.Anyone]) both make, so the two cannot come to mean
// different things. ok is false when the read failed, so a guard leaves the
// fact unknown and a line fails closed.
func (e *Encounter) holdsAboutAnybody(holder MemberID, topic perception.Topic) (held, ok bool) {
	holdings, err := e.intelLog.OnTopic(sightMember(holder), topic)
	if err != nil {
		return false, false
	}

	return len(holdings) > 0, true
}

// recognizes reports whether holder holds topic about subject: the one
// read [TriggerRecognized] makes, on a line and on a post alike. Read from
// the intel store under the holder's sight identity, so it is the record
// [Encounter.grantRecognition] wrote. Any error but "not held" fails closed:
// a door is not opened, nor a line offered, on a read that failed.
func (e *Encounter) recognizes(holder, subject MemberID, topic TopicID) bool {
	if holder == "" || subject == "" || topic == "" {
		return false
	}
	_, err := e.intelLog.AboutOn(sightMember(holder), sightMember(subject), perception.Topic(topic))
	return err == nil
}

// hasNoted is the one question "has holder noted topic about subject, now"
// (rpg-project#928, #1000): a line's and a post's `noted` requirement, and a
// machine's `noted:<topic>` guard, asked from the same holder.
//
// HELD AS ARRESTED IS UNDER ARREST NOW (rpg-project#925, arrest.go): the
// guard's record stays for good, but it is true only while the member is
// still held — not once a fight broke the hold, nor once jailed — so a line
// that takes the arrested (`come-quietly`) is never offered to someone it
// cannot take.
func (e *Encounter) hasNoted(holder, subject MemberID, topic TopicID) bool {
	if topic == TopicArrested && !e.inCustody(subject) {
		return false
	}
	return e.recognizes(holder, subject, topic)
}

// hasNotedAs is [Encounter.hasNoted] with the value asked for
// (rpg-project#1007): an empty value is that question exactly; a non-empty
// one is true only when the note is held and carries exactly this value. A
// payload that cannot be decoded has no value, so it fails closed.
func (e *Encounter) hasNotedAs(holder, subject MemberID, topic TopicID, as string) bool {
	if !e.hasNoted(holder, subject, topic) {
		return false
	}
	if as == "" {
		return true
	}
	held, err := e.intelLog.AboutOn(sightMember(holder), sightMember(subject), perception.Topic(topic))
	if err != nil {
		return false
	}
	return noteValueOf(held.Payload) == as
}

// noteRevision is the revision of what holder has noted about subject
// (rpg-project#1365): one number MADE FROM THE NOTES, never counted and never
// saved, so it is the same after a save and a load and moves exactly when a
// note's topic or value does.
//
// Rests on [perception.Perception.About]: every holding the holder has about
// the subject, one per topic, sorted by topic. A NOTE IS TOLD FROM A SIGHTING
// BY ITS TOPIC: a sighting (what he sees of them, changing every step) lives
// on the default topic, the empty one; a note (a give, an arrest's, a
// state's) lives on a named topic. Only the named topics are read. Each
// contributes its topic and its value ([noteValueOf]), never its raw payload,
// which also names the line that gave it: the same value given again by
// another line changes nothing. The pairs are folded in topic order by a
// 64-bit FNV-1a over topic, a zero byte, value, a zero byte; a result of zero
// becomes one, so a holder with no note about the subject has a revision too
// and it is not zero (zero is "no revision", and a reply that carries none is
// judged as things are now). A holding that cannot be read counts as no note:
// the door then asks the same question the offer asked.
func (e *Encounter) noteRevision(holder, subject MemberID) uint64 {
	const (
		offset = 14695981039346656037
		prime  = 1099511628211
	)
	sum := uint64(offset)
	mix := func(b byte) {
		sum ^= uint64(b)
		sum *= prime
	}
	held, err := e.intelLog.About(sightMember(holder), sightMember(subject))
	if err == nil {
		for _, h := range held {
			if h.Topic == "" {
				continue
			}
			for _, b := range []byte(h.Topic) {
				mix(b)
			}
			mix(0)
			for _, b := range []byte(noteValueOf(h.Payload)) {
				mix(b)
			}
			mix(0)
		}
	}
	if sum == 0 {
		return 1
	}

	return sum
}

// notedValue is the value of the note holder holds about subject on topic, as
// [Encounter.hasNoted] reads it now: the empty string when nothing is noted,
// or the note carries no value (rpg-project#1007).
func (e *Encounter) notedValue(holder, subject MemberID, topic TopicID) string {
	if !e.hasNoted(holder, subject, topic) {
		return ""
	}
	held, err := e.intelLog.AboutOn(sightMember(holder), sightMember(subject), perception.Topic(topic))
	if err != nil {
		return ""
	}

	return noteValueOf(held.Payload)
}

// noteValueOf is the value a held note's payload carries: none when the
// payload cannot be decoded.
func noteValueOf(payload []byte) string {
	var why recognitionTestimony
	if err := json.Unmarshal(payload, &why); err != nil {
		return ""
	}
	return why.As
}

// recognitionLine is what [Encounter.applyOutcome] needs of the line that
// moved the interaction.
type recognitionLine struct {
	// as is the value the note being held carries (rpg-project#1007), set by
	// [Encounter.grantRecognitionAt] on its own copy of the line for
	// [Encounter.holdTopic]; empty is no value.
	as          string
	interaction InteractionID
	state       string
	// option is the line whose answer granted, empty for an outcome.
	option    string
	speaker   MemberID
	spokenTo  MemberID
	witnesses []MemberID
	at        uint64
	// spoken is true for an abandoned settle (rpg-project#938): the line is
	// judged in the scene it was spoken in, so whom the creature spoken to
	// sees is seen, not the live reach.
	spoken bool
	// learners is who caught the answer that granted ([answerOutput.learners]):
	// whom a row's told record lands on (passage.go). Nil for an outcome.
	learners []MemberID
	// reach is the host's interaction reach the line was said within: what a
	// consequence that moves members sweeps addresses at (jail.go).
	reach int
	seen  []MemberID
	// hearers is who caught the words of the line that granted, when a line
	// granted (rpg-project#933, R9): the carriers who hear a recognition are
	// the word-catchers, not those who only saw it said. Nil for an outcome
	// no line moved, whose carriers are the witnesses.
	hearers []MemberID
	// perceived is, for a line judged as spoken, which members of the
	// speaker's party each witness saw when the words were said
	// ([ReservedScene.Perceived]): what each reader of its beats may be told.
	perceived map[MemberID][]MemberID
	// sawTarget is, for a line judged as spoken, who saw the creature it was
	// said to when the words were said ([ReservedScene.SawTarget]): who may
	// be told that creature is the one who came to hold a recognition.
	sawTarget []MemberID
	// partyAt is, for a line judged as spoken, where each player of the
	// speaker's party stood when the words were said ([ReservedScene.PartyAt]):
	// the cells an arrest is decided on (arrest.go).
	partyAt map[MemberID]spatial.Position
	// atOnce is a character's line (rpg-project#1345): this note is given by
	// a row of a line said in [Encounter.Speak], so the machine of whoever
	// comes to hold it is stepped now ([Encounter.holdTopic]) instead of
	// being landed for the next raise. False for every note any other way
	// gives: a state's outcome, an interaction's outcome, an arrest, a jail.
	atOnce bool
	// holdersOnly is true when a record is told to its holder alone, and to no
	// witness or hearer of the line (arrest.go): who is wanted is the guards'
	// own memory.
	holdersOnly bool
	// named is the one a machine's step names ([Encounter.enteredState]):
	// what `the_one_named` means at `state.give.about`. Empty for a line.
	named MemberID
}

// knowsHolder is whether reader may be named the holder of a recognition
// this line granted (rpg-project#933): the holder themselves, or a reader
// who perceives them — on the live reach, or, for a line judged as spoken,
// the creature spoken to as the reader saw them then. A hearer who saw
// nobody hears that someone came to hold it, never who.
func (line recognitionLine) knowsHolder(reach sightReach, reader, holder MemberID) bool {
	if reader == holder {
		return true
	}
	if line.spoken {
		return holder == line.spokenTo && slices.Contains(line.sawTarget, reader)
	}
	return reach.Reaches(perception.Sight, reader, holder)
}

// perceives is whether reader perceives subject for this line's beats: on
// the live reach, or, for a line judged as spoken, as they did when the
// words were said ([ReservedScene.Perceived]).
func (line recognitionLine) perceives(reach sightReach, reader, subject MemberID) bool {
	if line.spoken {
		return slices.Contains(line.perceived[reader], subject)
	}
	return reach.Reaches(perception.Sight, reader, subject)
}

// sees is whether holder sees subject for this line: on the live reach, or,
// for a line judged as spoken ([recognitionLine.spoken]), as the creature
// spoken to saw when the words were said.
func (line recognitionLine) sees(reach sightReach, holder, subject MemberID) bool {
	if line.spoken {
		return holder == line.spokenTo && slices.Contains(line.seen, subject)
	}
	return reach.Reaches(perception.Sight, holder, subject)
}

// applyOutcome runs every consequence authored for the state the line's
// interaction entered, in order: the write [Encounter.advanceInteraction]
// hands on when a fired transition entered a new state. Inside the same
// Speak as the step, so the next offer and the next crossing read it.
func (e *Encounter) applyOutcome(r *interactionRecord, line recognitionLine) error {
	for _, c := range r.input.Outcomes[line.state] {
		var err error
		switch {
		case c.Arrest != nil:
			err = e.applyArrest(r, *c.Arrest, line)
		case c.Jail != nil:
			err = e.applyJail(r, *c.Jail, line)
		case c.Recognize != nil:
			err = e.grantRecognition(*c.Recognize, line)
		}
		if err != nil {
			return fmt.Errorf("interaction %q outcome %q: %w", line.interaction, line.state, err)
		}
	}
	return nil
}

// grantRecognition is one [Recognition]: the member spoken to comes to hold
// the topic about every member of the speaker's party he sees now, judged;
// and, when authored, every other carrier who witnessed the line and is up
// holds the same, heard. A line said to a prop has no holder and grants
// nothing; a holder who sees nobody of the party grants nothing.
//
// "SEES NOW" IS THE LIVE ANSWER the line itself was judged by: one
// [Encounter.placedSightReach], read after Speak ended the speaker's
// sneaking, with every sneak verdict in force — the same reach
// [Encounter.audienceOf] asked to decide who witnessed the line. Never the
// stored testimony of the last sight pass, which can still hold a speaker
// hidden who has just shown themselves, or a member seen who has since
// hidden. Only current sight qualifies; a memory never does.
//
// Each holder's record is written under his sight identity
// ([sightMember]), the observer key the store's sightings use and the load
// check demands, and is told as [BeatRecognized] beats ([Encounter.tellRecognition]).
func (e *Encounter) grantRecognition(r Recognition, line recognitionLine) error {
	return e.grantRecognitionAt(r, line, WhoInGiveTo, WhoInGiveAbout)
}

// grantRecognitionAt is [Encounter.grantRecognition] with the places its
// words are written at: a line's (`give.to`, `give.about`) or a machine
// state's (`state.give.to`, `state.give.about`).
func (e *Encounter) grantRecognitionAt(r Recognition, line recognitionLine, toPlace, aboutPlace string) error {
	// WHO, BY THE ONE RESOLVER a status grant asks too ([landing.whoNow]).
	landed := e.landingOf(line)
	holders, err := landed.whoNow(toPlace, string(r.Holder))
	if err != nil || len(holders) == 0 {
		return err
	}
	holder := holders[0]
	reach, err := landed.sight()
	if err != nil {
		return err
	}
	subjects, err := landed.whoNow(aboutPlace, string(r.About))
	if err != nil || len(subjects) == 0 {
		return err
	}
	line.as = r.As
	if err := e.holdTopic(reach, holder, subjects, r.Topic, ChannelJudgement, line); err != nil {
		return err
	}
	if r.HeardBy != RecognitionCarriersWhoWitnessed {
		return nil
	}
	down, err := e.downNow()
	if err != nil {
		return err
	}
	// A LINE TEACHES WHOEVER CATCHES ITS WORDS (rpg-project#933, R9): the
	// carriers who hear it are those the line's words reached, not those who
	// only saw it said.
	//
	// A LINE THAT NAMES NO INTERACTION NEEDS NO CONVERSATION TO BE HEARD
	// (rpg-project#1381): the others who caught its words note it too, but
	// for the speaker's own party, which never notes about itself this way.
	// One who was not in reach of the words holds nothing: nothing is known
	// that was not told. A line that names an interaction keeps its carriers.
	carriers := line.witnesses
	if line.hearers != nil {
		carriers = line.hearers
	}
	var party []MemberID
	if line.interaction == "" {
		party = e.partyOf(line.speaker)
	}
	for _, carrier := range carriers {
		if carrier == holder || carrier == line.speaker || down[carrier] || slices.Contains(party, carrier) {
			continue
		}
		m, ok := e.members[carrier]
		if !ok || (line.interaction != "" && !carries(m.Options, line.interaction)) {
			continue
		}
		if err := e.holdTopic(reach, carrier, subjects, r.Topic, ChannelHeard, line); err != nil {
			return err
		}
	}
	return nil
}

// partyInSight is the members of the speaker's faction — the speaker
// included — whom holder sees on the live reach given, or as the line was
// spoken ([recognitionLine.sees]), in id order. A speaker in no faction is a
// party of one.
func (e *Encounter) partyInSight(reach sightReach, holder MemberID, line recognitionLine) []MemberID {
	var out []MemberID
	for _, id := range e.partyOf(line.speaker) {
		if id != holder && line.sees(reach, holder, id) {
			out = append(out, id)
		}
	}
	return out
}

// partyOf is the members of the speaker's faction, the speaker included, in
// id order: a speaker in no faction is a party of one, and a speaker not in
// the run has none.
func (e *Encounter) partyOf(speaker MemberID) []MemberID {
	s, ok := e.members[speaker]
	if !ok {
		return nil
	}
	side := factionOf(s)
	var out []MemberID
	for _, id := range slices.Sorted(maps.Keys(e.members)) {
		if id == speaker || (side != "" && factionOf(e.members[id]) == side) {
			out = append(out, id)
		}
	}
	return out
}

// recognitionTestimony is the payload a recognition holds: where it came
// from. Nothing reads it to decide anything — the holding's presence is the
// answer — but a record of why is kept with it.
type recognitionTestimony struct {
	Interaction InteractionID `json:"interaction,omitempty"`
	State       string        `json:"state,omitempty"`
	Option      string        `json:"option,omitempty"`
	// As is the value the note carries (rpg-project#1007), empty for none.
	As string `json:"as,omitempty"`
}

// holdTopic lands one holder's record on topic about every subject, through
// channel, and tells it ([Encounter.tellRecognition]).
func (e *Encounter) holdTopic(
	reach sightReach, holder MemberID, subjects []MemberID, topic TopicID, channel string, line recognitionLine,
) error {
	payload, err := json.Marshal(recognitionTestimony{
		Interaction: line.interaction, State: line.state, Option: line.option, As: line.as,
	})
	if err != nil {
		return fmt.Errorf("recognition payload: %w", err)
	}
	// A RECORD ALREADY HELD IS KEPT (rpg-project#929): whatever source grants
	// it again — the admission, then a vouch — the holder keeps the record he
	// has, its first payload with it, so only a confirmation lands and when
	// he first recognised the subject survives. The beat still says which
	// line or outcome granted this time.
	//
	// A DIFFERENT VALUE REPLACES IT (rpg-project#1007): the same value (two
	// empty ones are the same) is that rule exactly; a new value writes the
	// new payload over the held one, one note per holder, subject and topic.
	// A replaced note is news: it lands the `topic` beat, naming its subject, as a first contact
	// does (rpg-project#1113); the same value given again lands none.
	changed := map[MemberID]bool{}
	reports := make([]perception.Presence, 0, len(subjects))
	for _, s := range subjects {
		report := perception.Presence{ID: sightMember(s), Payload: payload}
		if held, err := e.intelLog.AboutOn(sightMember(holder), sightMember(s), perception.Topic(topic)); err == nil {
			if noteValueOf(held.Payload) == line.as {
				report.Payload = held.Payload
			} else {
				changed[s] = true
			}
		}
		reports = append(reports, report)
	}
	reported, err := e.intelLog.Report(perception.ReportInput{
		Observer: sightMember(holder), Channel: perception.Channel(channel), Topic: perception.Topic(topic),
		Reports: reports, At: line.at,
	})
	if err != nil {
		return fmt.Errorf("%s holds %q: %w", holder, topic, err)
	}
	// A HOLDER WHO COMES TO HOLD A TOPIC MAY WAKE ON IT (rpg-project#929):
	// a first holding is news, and so is a value that replaced the held one;
	// a record confirmed again is not.
	for _, p := range reported.FirstContact {
		for _, s := range subjects {
			if sightMember(s) == p.ID {
				changed[s] = true
			}
		}
	}
	// A NOTE A CHARACTER'S LINE GIVES IS NOTED AT ONCE (rpg-project#1345): in
	// one Speak the line is said, the creature answers, each hearer's machine
	// steps on the voice, then each row's note is given and its holder's
	// machine steps on it, then a check's round is paid. Nothing is landed
	// for that step, no round is raised, and a holder the machine cannot step
	// now (off the world's clock, down, no behaviours) simply is not.
	for _, s := range subjects {
		if !changed[s] {
			continue
		}
		if !line.atOnce {
			e.landTopicBeat(holder, s, line.at)
			continue
		}
		scope, ok := e.listensFor(holder, beatTopic)
		if !ok {
			continue
		}
		if err := e.react(holder, wakeBeat{Beat: beatTopic, Subject: s, Member: holder, At: line.at}, scope); err != nil {
			return err
		}
		if e.outcome != nil {
			break
		}
	}
	return e.tellRecognition(reach, holder, subjects, topic, channel, line)
}

// tellRecognition appends the [BeatRecognized] beats for one holder's
// record. The line's witnesses hear of it, each told ONLY the subjects they
// perceive themselves on the same live reach — or, for a line judged as
// spoken (rpg-project#938), as they perceived them when the words were said
// ([recognitionLine.perceives]) — a member is always aware of themselves —
// so a beat never names a member its reader cannot see; the
// holder is told every subject he recognised. A witness who perceives none of
// them is told nothing. Readers told the same subjects share one beat, in
// the order they were first met; each beat goes to exactly its readers, the
// per-audience shape the sighted beat already has ([Encounter.appendSightedBeats]).
func (e *Encounter) tellRecognition(
	reach sightReach, holder MemberID, subjects []MemberID, topic TopicID, channel string, line recognitionLine,
) error {
	type telling struct {
		subjects []string
		heard    bool
		named    bool
		audience []MemberID
	}
	var tellings []*telling
	byKey := map[string]*telling{}
	// A LINE'S GRANT IS TOLD TO WHOEVER CAUGHT ITS WORDS (rpg-project#933):
	// its topic says how the line went — admitted, turned away — so one who
	// only saw it said is told nothing, and reads the consequence off the
	// world (the walker let through or stopped). An outcome no line moved
	// is told to its witnesses.
	audience := line.witnesses
	if line.hearers != nil {
		audience = line.hearers
	}
	readers := append([]MemberID{holder}, audience...)
	if line.holdersOnly {
		readers = []MemberID{holder}
	}
	for _, reader := range readers {
		if _, dup := byKey["reader:"+string(reader)]; dup {
			continue
		}
		byKey["reader:"+string(reader)] = nil
		var told []string
		for _, s := range subjects {
			if reader == holder || reader == s || (reader != s && line.perceives(reach, reader, s)) {
				told = append(told, string(s))
			}
		}
		if len(told) == 0 {
			continue
		}
		// THE LINE IS NAMED ONLY TO WHOEVER CAUGHT IT (rpg-project#933): a
		// reader who saw the grant and not the words is told the recognition
		// and not which line granted it.
		heard := line.hearers == nil || slices.Contains(line.hearers, reader)
		named := line.hearers == nil || line.knowsHolder(reach, reader, holder)
		key := fmt.Sprintf("heard:%t;named:%t;subjects:%s", heard, named, strings.Join(told, "\x00"))
		t, ok := byKey[key]
		if !ok {
			t = &telling{subjects: told, heard: heard, named: named}
			byKey[key] = t
			tellings = append(tellings, t)
		}
		t.audience = append(t.audience, reader)
	}
	for _, t := range tellings {
		payload := map[string]interface{}{
			"beat":     BeatRecognized,
			"subjects": t.subjects,
			"topic":    string(topic),
			"channel":  channel,
		}
		// What granted it: an interaction's outcome names the interaction; a
		// line's answer names the line, and its interaction when it has one.
		if line.interaction != "" {
			payload["interaction"] = string(line.interaction)
		}
		if t.named {
			payload["holder"] = string(holder)
		}
		if line.option != "" && t.heard {
			payload["option"] = line.option
		}
		beat, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("recognized beat: %w", err)
		}
		if _, err := e.appendBeat(&record.AppendInput{
			At: line.at, Audience: t.audience, Tags: map[string]string{"tag": BeatRecognized}, Payload: beat,
		}); err != nil {
			return fmt.Errorf("recognized beat: %w", err)
		}
	}
	return nil
}

// errAnyoneWithValue is the refusal of a [TriggerRecognized] about anyone
// that also asks a value (rpg-project#989): the machine's `noted.anyone:`
// takes none, and no line needs one yet. The engine's own door says what the
// compiler says.
var errAnyoneWithValue = errors.New("a requirement about anyone takes no value: `Anyone` with `As` is the machine's " +
	"`noted.anyone:`, which takes none; drop `As`, or ask about the speaker")

// errAnyoneOnAPass is the refusal of a [TriggerRecognized] about anyone on a
// post's pass (rpg-project#989): a pass judges the walker.
var errAnyoneOnAPass = errors.New("a pass judges the walker, so it cannot ask what the holder has noted about anyone: " +
	"drop `Anyone`")

// errRecognizedOnProp is the refusal of a `recognized` requirement on a
// prop's line: a prop holds nothing about anybody.
var errRecognizedOnProp = errors.New("a prop notes nothing about anybody, so a line said to one cannot ask what it has noted")

// errNothingGivesValue is the refusal of a requirement for a value no give carries.
func errNothingGivesValue(what string, topic TopicID, as string) error {
	return fmt.Errorf("%s asks whether %q is noted as %q, and nothing gives it that value", what, topic, as)
}

// validateRecognizedTopics refuses a `recognized` requirement naming a topic
// no interaction of the run grants — a requirement nobody can ever meet —
// on any line or post pass of the members given.
func validateRecognizedTopics(granted topicGrants, what string, requires []Trigger) error {
	for _, t := range requires {
		inner, _ := unwrapNot(t)
		r, ok := inner.(TriggerRecognized)
		if !ok {
			continue
		}
		if !granted.gives(r.Topic) {
			return fmt.Errorf("%s asks whether %q is noted, and no interaction's outcome gives it", what, r.Topic)
		}
		if r.As != "" && !granted.givesAs(r.Topic, r.As) {
			return errNothingGivesValue(what, r.Topic, r.As)
		}
	}
	return nil
}

// sawTargetOf is who saw the creature a kept roll's line was said to, when
// the line is judged as spoken; nil for a live line.
func sawTargetOf(line utterance) []MemberID {
	if line.scene == nil {
		return nil
	}
	return slices.Clone(line.scene.SawTarget)
}
