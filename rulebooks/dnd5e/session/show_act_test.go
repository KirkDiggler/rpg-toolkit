// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// show_act_test.go is what a member is shown on their own screen
// (rpg-project#989, slice 6d1): the `shown` beat is an act of its own, told
// to that member alone, and never merged into a friend's story at the
// sharing dial. Internal, because the cases need foldActs and sharedStory on
// record entries built by hand.

const showCause = "dnd5e:statuses:the-dark"

// shown is one `shown` entry told to the members given.
func (s *ActFoldSuite) shown(fields map[string]any, members ...string) record.Entry {
	payload := map[string]any{"beat": encounter.BeatShown, "member": "alice", "show": "fade_out", "cause": showCause}
	for k, v := range fields {
		if v == nil {
			delete(payload, k)
			continue
		}
		payload[k] = v
	}
	return to(s.beat("", payload), members...)
}

// showActsOf is every ShowAct in acts.
func showActsOf(acts []Act) []Act {
	var out []Act
	for _, a := range acts {
		if _, ok := a.Body.(ShowAct); ok {
			out = append(out, a)
		}
	}
	return out
}

// TestShownIsAnActAndNotRecordOnly: `shown` has the act family, as `state`
// has its own, and is not one of the record-only beats.
func (s *ActFoldSuite) TestShownIsAnActAndNotRecordOnly() {
	family, mapped := familyOf(encounter.BeatShown)
	s.True(mapped, "shown has a family")
	s.Equal(FamilyAct, family)
	s.False(recordOnly[encounter.BeatShown], "shown is not record-only")
}

// TestShownFoldsToOneShowAct: each of the three shows folds to exactly one
// piece, a ShowAct for the member; words only for `words`.
func (s *ActFoldSuite) TestShownFoldsToOneShowAct() {
	for _, tc := range []struct {
		name   string
		fields map[string]any
		want   ShowAct
	}{
		{"fade out", map[string]any{"show": "fade_out"},
			ShowAct{Member: member("alice"), Show: ShowFadeOut, Cause: showCause}},
		{"fade in", map[string]any{"show": "fade_in"},
			ShowAct{Member: member("alice"), Show: ShowFadeIn, Cause: showCause}},
		{"words", map[string]any{"show": "words", "words": "You wake in a cold cell."},
			ShowAct{Member: member("alice"), Show: ShowWords, Words: "You wake in a cold cell.", Cause: showCause}},
	} {
		s.Run(tc.name, func() {
			e := s.shown(tc.fields, "alice")
			pieces := piecesOf("alice", "", e.Payload)
			s.Require().Len(pieces, 1)
			s.Equal(FamilyAct, pieces[0].family)
			s.Empty(pieces[0].undecoded)
			s.Equal(tc.want, pieces[0].body)

			acts := foldActs("sess", "alice", ownStory([]record.Entry{e}))
			s.Require().Len(acts, 1)
			s.Equal(tc.want, acts[0].Body)
			s.Nil(acts[0].Perceived, "not perceived: nobody sees or hears it")
		})
	}
}

// TestAMalformedShownIsToldUndecoded: an entry that names no member, no
// cause, a show this build does not know, words missing for words, or words
// on a fade is told undecoded with its reason, never a guessed half.
func (s *ActFoldSuite) TestAMalformedShownIsToldUndecoded() {
	for _, tc := range []struct {
		name   string
		fields map[string]any
	}{
		{"no member", map[string]any{"member": ""}},
		{"no cause", map[string]any{"cause": ""}},
		{"an unknown show", map[string]any{"show": "shake"}},
		{"words missing for words", map[string]any{"show": "words"}},
		{"words on a fade out", map[string]any{"show": "fade_out", "words": "Dark."}},
		{"words on a fade in", map[string]any{"show": "fade_in", "words": "Light."}},
	} {
		s.Run(tc.name, func() {
			e := s.shown(tc.fields, "alice")
			pieces := piecesOf("alice", "", e.Payload)
			s.Require().Len(pieces, 1)
			s.Equal(FamilyAct, pieces[0].family)
			s.Nil(pieces[0].body)
			s.Contains(pieces[0].undecoded, "shown", "the reason names the beat")
			s.Contains(pieces[0].undecoded, "show", "and says what was wrong")
		})
	}
}

// TestAFriendsShownIsNeverShared: at shared view, alice's own `shown` is in
// her acts with no via, and bob, her friend, is shown nothing of it: it was
// her screen, and bob's would otherwise fade out for it.
func (s *ActFoldSuite) TestAFriendsShownIsNeverShared() {
	fade := s.shown(map[string]any{"show": "fade_out"}, "alice")
	words := s.shown(map[string]any{"show": "words", "words": "Dark."}, "alice")

	mine := sharedActs("alice", []string{"bob"}, fade, words)
	got := showActsOf(mine)
	s.Require().Len(got, 2, "alice is shown both")
	for _, a := range got {
		s.Empty(viaOf(a), "her own, with no via")
	}

	theirs := sharedActs("bob", []string{"alice"}, fade, words)
	s.Empty(showActsOf(theirs), "bob is never shown alice's screen")
	s.Empty(theirs, "and nothing else of it")

	story := storiesOf(fade, words)
	merged := sharedStory(story("bob"), []encounter.MemberID{"alice"}, story, always)
	for _, e := range merged {
		s.NotEqual(fade.Seq, e.Seq, "bob's merged story has no entry with that seq")
		s.NotEqual(words.Seq, e.Seq)
	}
}

// TestAShownBesideARelocationThatIsShared: the pair a client receives. Alice
// is relocated (a version for each, bob saw her leave) and her screen fades;
// bob is shown the relocation as the dial shows it, through alice, and no
// ShowAct.
func (s *ActFoldSuite) TestAShownBesideARelocationThatIsShared() {
	from, to2 := cell(1, 1), cell(6, 6)
	const cause = "dnd5e:statuses:the-dark"
	fade := s.shown(map[string]any{"show": "fade_out"}, "alice")
	mine := to(s.beat("act1", map[string]any{"beat": encounter.BeatRelocated, "member": "alice", "from": from, "to": to2,
		"cause": cause, "words": "Taken.", "end": "both"}), "alice")
	saw := to(s.beat("act1", map[string]any{"beat": encounter.BeatRelocated, "member": "alice", "from": from,
		"cause": cause, "end": "left"}), "bob")
	// the entries share one moment, as the encounter writes them
	mine.At, saw.At = 100, 100

	acts := sharedActs("bob", []string{"alice"}, fade, mine, saw)
	s.Empty(showActsOf(acts), "no ShowAct for bob")
	var moves []Act
	for _, a := range acts {
		if _, ok := a.Body.(RelocateAct); ok {
			moves = append(moves, a)
		}
	}
	s.Require().Len(moves, 1, "one act for one move")
	s.Equal(RelocateAct{Mover: member("alice"), From: &from, To: &to2, Cause: cause, Words: "Taken.", End: RelocateBoth},
		moves[0].Body.(RelocateAct), "shown the relocation the way the dial shows it")
	s.Equal([]Party{member("alice")}, viaOf(moves[0]), "through alice")

	hers := sharedActs("alice", []string{"bob"}, fade, mine, saw)
	s.Len(showActsOf(hers), 1, "alice is shown her own screen")
}

// TestARelocationWithNoWordsFolds: the encounter allows a relocation with no
// words; it folds to a RelocateAct with empty Words.
func (s *ActFoldSuite) TestARelocationWithNoWordsFolds() {
	from, to2 := cell(1, 1), cell(6, 6)
	e := s.beat("", map[string]any{"beat": encounter.BeatRelocated, "member": "alice", "from": from, "to": to2,
		"cause": showCause, "end": "both"})
	pieces := piecesOf("alice", "", e.Payload)
	s.Require().Len(pieces, 1)
	s.Empty(pieces[0].undecoded)
	s.Equal(RelocateAct{Mover: member("alice"), From: &from, To: &to2, Cause: showCause, End: RelocateBoth}, pieces[0].body)
}
