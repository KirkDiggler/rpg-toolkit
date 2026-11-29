// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// show.go is ONE MEMBER SHOWN SOMETHING (rpg-project#989, slice 6c2): the
// pieces of a move are their own verbs. A status that relocates its holder is
// pieces done once, in the author's order: fade out, words, rounds, relocate,
// fade in. [Encounter.Relocate] sets members down, [Encounter.PassRounds]
// passes the world's rounds, and [Encounter.Show] is what the member's own
// screen is shown: a fade or words. It moves nobody and changes nothing in the
// world; it writes one entry to the member alone.
//
// NO ORDER IS ENFORCED HERE. A fade in with no fade out before it is the
// author's content, which the rules' compiler refuses; this verb records what
// it is asked.

// BeatShown is the "beat" value of something shown to one member on their own
// screen: it fades out, words appear, it fades in. It moves nobody and changes
// nothing in the world. EXPORTED BECAUSE A DECODER READS IT.
const BeatShown = "shown"

// ShowKind is what is shown.
type ShowKind string

const (
	// ShowFadeOut is the member's screen fading to black.
	ShowFadeOut ShowKind = "fade_out"
	// ShowWords is the member being shown [ShowInput.Words].
	ShowWords ShowKind = "words"
	// ShowFadeIn is the member's screen fading back in.
	ShowFadeIn ShowKind = "fade_in"
)

// ShowInput is one thing shown to one member.
type ShowInput struct {
	// Member is who is shown it: a member of the run, of any kind (a creature
	// has no screen and the entry is read by nobody, which is no refusal).
	Member MemberID

	// Show is what is shown.
	Show ShowKind

	// Words is what is shown. REQUIRED for [ShowWords], and empty for a fade.
	Words string

	// Cause is the authored thing that shows it. REQUIRED, a valid ref.
	Cause core.Ref
}

// ShowOutput is the entry written.
type ShowOutput struct {
	// Seq is the [BeatShown] entry's sequence number.
	Seq uint64
}

// Show shows one member a fade or words (this file's doc): ONE [BeatShown]
// entry, the member alone its audience, stamped at the clock's high water. It
// changes nothing else: no position, no sneak, no sight, no clock, no journal
// fact. It is allowed in a fight, on a held walk and for a member the guards
// hold, because nothing is moved.
//
// Errors, in order: ErrNilInput; ErrClosed; ErrNoMember (an empty member);
// ErrNotMember; ErrInvalidData (an unknown kind, an invalid cause ref, words
// shown with no words, or a fade with words).
func (e *Encounter) Show(in *ShowInput) (*ShowOutput, error) {
	switch {
	case in == nil:
		return nil, fmt.Errorf("show: %w", ErrNilInput)
	case e.outcome != nil:
		return nil, fmt.Errorf("show: %w", ErrClosed)
	case in.Member == "":
		return nil, fmt.Errorf("show: no member is shown it: %w", ErrNoMember)
	}
	if _, ok := e.members[in.Member]; !ok {
		return nil, fmt.Errorf("show %q: %w", in.Member, ErrNotMember)
	}
	switch in.Show {
	case ShowFadeOut, ShowWords, ShowFadeIn:
	default:
		return nil, fmt.Errorf("show %q: %q is not something to show: %w", in.Member, in.Show, ErrInvalidData)
	}
	if err := in.Cause.IsValid(); err != nil {
		return nil, fmt.Errorf("show %q: cause: %w: %w", in.Member, ErrInvalidData, err)
	}
	switch {
	case in.Show == ShowWords && in.Words == "":
		return nil, fmt.Errorf("show %q: words shown with no words: %w", in.Member, ErrInvalidData)
	case in.Show != ShowWords && in.Words != "":
		return nil, fmt.Errorf("show %q: a fade carries no words: %w", in.Member, ErrInvalidData)
	}

	payload := map[string]interface{}{
		"beat":   BeatShown,
		"member": string(in.Member),
		"show":   string(in.Show),
		"cause":  in.Cause.String(),
	}
	if in.Show == ShowWords {
		payload["words"] = in.Words
	}
	beat, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("shown beat: %w", err)
	}
	appended, err := e.appendBeat(&record.AppendInput{
		At:       uint64(e.clock.ToData().HighWater),
		Audience: []MemberID{in.Member},
		Tags:     map[string]string{"tag": BeatShown},
		Payload:  beat,
	})
	if err != nil {
		return nil, fmt.Errorf("shown beat: %w", err)
	}
	return &ShowOutput{Seq: appended.Seq}, nil
}
