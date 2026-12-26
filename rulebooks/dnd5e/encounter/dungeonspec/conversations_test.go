// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// conversations_test.go is A CONVERSATION'S LINES WRITTEN ONCE
// (rpg-project#1025): `conversations:` at the root, `- use: <id>` in any
// `options:` list, expanded at load into exactly what the copied lines
// compile to, and every refusal in a sentence at the author's path.

type ConversationsSuite struct {
	suite.Suite
}

func TestConversationsSuite(t *testing.T) { suite.Run(t, new(ConversationsSuite)) }

// hailWith is the hail site with the porter's options replaced by options
// (each line at the list's indent) and the given `conversations:` block at
// the root.
func (s *ConversationsSuite) hailWith(conversations, options string) string {
	raw, err := os.ReadFile("testdata/hail-site.yaml")
	s.Require().NoError(err)
	src := string(raw)
	start := strings.Index(src, "        options:\n          - id: guest")
	end := strings.Index(src, "        behaviors:\n          - id: policy")
	s.Require().True(start > 0 && end > start, "the fixture still gives the porter his guest line")
	src = src[:start] + "        options:\n" + options + src[end:]
	if conversations != "" {
		src = strings.Replace(src, "room:\n  version: 3", "conversations:\n"+conversations+"room:\n  version: 3", 1)
	}
	return src
}

// welcome is the porter's guest line, status and all, as a conversation.
const welcome = `  welcome:
    lines:
      - id: guest
        say: We're expected.
        success:
          - say: In you go.
            apply_status: { status: welcomed, to: speaker }
`

// TestALinesPlaceIsJudgedAtItsOwnPath (rpg-project#1932): a line written
// once in a conversation names its status's place where the author wrote
// it; a region of the site rides onto the copy's grant, and one that is not
// is refused at the conversation's path, not the option it is copied into.
func (s *ConversationsSuite) TestALinesPlaceIsJudgedAtItsOwnPath() {
	placed := func(region string) string {
		return s.hailWith(strings.Replace(welcome, "to: speaker }", "to: speaker, place: "+region+" }", 1), "          - use: welcome\n")
	}
	got, err := dungeonspec.Load([]byte(placed("region-hall")))
	s.Require().NoError(err)
	s.Require().NotEmpty(got.Monsters)
	s.Equal(map[string]any{"place": "region-hall"}, got.Monsters[0].Options[0].Grants[0].Consequence.ApplyStatus.With)

	requireExactDefect(s.T(), refusals(s.T(), placed("region-hal")), "conversations.welcome.lines[0].success[0].apply_status.place",
		`"region-hal" is not a region of this site: the nearest regions are region-hall`)
}

// TestALineGivingAStatusCompilesAsItsCopy: a used line carries every row
// kind an option carries, apply_status included.
func (s *ConversationsSuite) TestALineGivingAStatusCompilesAsItsCopy() {
	raw, err := os.ReadFile("testdata/hail-site.yaml")
	s.Require().NoError(err)
	want, err := dungeonspec.Load(raw)
	s.Require().NoError(err)
	got, err := dungeonspec.Load([]byte(s.hailWith(welcome, "          - use: welcome\n")))
	s.Require().NoError(err)
	// The status is named where the author wrote it: on the conversation's
	// line, not on the option the line was copied into.
	s.Equal([]dungeonspec.NamedStatus{{ID: "welcomed", At: []string{"conversations.welcome.lines[0].success[0].apply_status.status"},
		Givings: []dungeonspec.StatusGiving{{At: "conversations.welcome.lines[0].success[0].apply_status.status"}}}}, got.Statuses)
	s.Equal([]dungeonspec.NamedStatus{{ID: "welcomed", At: []string{"room.room.monsterBindings.porter.options[0].success[0].apply_status.status"},
		Givings: []dungeonspec.StatusGiving{{At: "room.room.monsterBindings.porter.options[0].success[0].apply_status.status"}}}}, want.Statuses)
	want.Statuses = got.Statuses
	s.Equal(want, got)
	s.Require().NotEmpty(got.Monsters)
	var given bool
	for _, o := range got.Monsters[0].Options {
		for _, g := range o.Grants {
			given = given || g.Consequence.ApplyStatus != nil
		}
	}
	s.True(given, "the used line still gives its status")

	// AND THE COMPARISON CAN FAIL: the used line with other words compiles
	// to something else.
	other, err := dungeonspec.Load([]byte(s.hailWith(strings.Replace(welcome, "say: In you go.", "say: Off you go.", 1),
		"          - use: welcome\n")))
	s.Require().NoError(err)
	s.NotEqual(want, other)
}

// refusals is the defects of a hail-site variant.
func (s *ConversationsSuite) refusals(conversations, options string) []string {
	return roomDefects(s.T(), s.hailWith(conversations, options))
}

func (s *ConversationsSuite) TestAnUnknownConversationIsRefused() {
	s.Contains(s.refusals(welcome, "          - use: welcom\n"),
		"room.room.monsterBindings.porter.options[0].use: `use: welcom` names no conversation in this file: it declares welcome")
}

func (s *ConversationsSuite) TestAnEmptyUseIsRefused() {
	s.Contains(s.refusals(welcome, "          - use: welcome\n          - use: \"\"\n"),
		"room.room.monsterBindings.porter.options[1].use: `use` names no conversation")
}

func (s *ConversationsSuite) TestAUseThatSaysMoreIsRefused() {
	s.Contains(s.refusals(welcome, "          - use: welcome\n            id: extra\n            say: Hello.\n"),
		"room.room.monsterBindings.porter.options[0]: a `use:` entry stands for a conversation's lines and says nothing else: "+
			"drop `id`, `say` here, or write it as a line of its own beside the use")
}

func (s *ConversationsSuite) TestALineSaidTwiceOnACarrierNamesBoth() {
	own := "          - id: guest\n            say: Hello.\n          - use: welcome\n"
	s.Contains(s.refusals(welcome, own),
		"room.room.monsterBindings.porter.options[1].use: line \"guest\" is said twice on this carrier: at "+
			"room.room.monsterBindings.porter.options[0] and at conversations.welcome.lines[0]; a line's id is unique among "+
			"what one carrier says, so rename one or drop it")
}

func (s *ConversationsSuite) TestAConversationUsedTwiceOnACarrierIsRefused() {
	s.Contains(s.refusals(welcome, "          - use: welcome\n          - use: welcome\n"),
		"room.room.monsterBindings.porter.options[1].use: conversation \"welcome\" is already used at options[0]; "+
			"a carrier says a conversation once")
}

func (s *ConversationsSuite) TestAConversationNobodyUsesIsRefused() {
	spare := welcome + "  spare:\n    lines:\n      - id: hello\n        say: Hello.\n"
	s.Contains(s.refusals(spare, "          - use: welcome\n"),
		"conversations.spare: conversation \"spare\" is used by nobody: write `- use: spare` in a creature's, a prop's "+
			"or a faction's options, or remove it")
}

func (s *ConversationsSuite) TestAConversationWithNoLinesIsRefused() {
	for _, empty := range []string{"  spare:\n    lines: []\n", "  spare: {}\n"} {
		got := s.refusals(welcome+empty, "          - use: welcome\n          - use: spare\n")
		s.Contains(got, "conversations.spare.lines: a conversation holds no lines: write the lines it offers, or remove it", empty)
		s.NotContains(got, "conversations.spare: conversation \"spare\" is used by nobody: write `- use: spare` in a "+
			"creature's, a prop's or a faction's options, or remove it", "one refusal for one fault")
	}
}

func (s *ConversationsSuite) TestAConversationDoesNotNest() {
	nested := welcome + "      - use: welcome\n"
	s.Contains(s.refusals(nested, "          - use: welcome\n"),
		"conversations.welcome.lines[1].use: a conversation's line cannot use another conversation; conversations do not "+
			"nest. Write the line here, or list both conversations on each carrier")
}

// TestAFaultInALineIsSaidOnceAtTheConversation: two carriers (the porter
// and his faction) say a conversation whose line is wrong; the fault is one
// refusal at the line's own path, and none at either carrier.
func (s *ConversationsSuite) TestAFaultInALineIsSaidOnceAtTheConversation() {
	loud := strings.Replace(welcome, "        say: We're expected.\n", "        say: We're expected.\n        loudness: bellow\n", 1)
	src := s.hailWith(loud, "          - use: welcome\n")
	src = strings.Replace(src, "factions:\n  - id: watch\n", "factions:\n  - id: watch\n    options:\n      - use: welcome\n", 1)
	got := roomDefects(s.T(), src)
	s.Require().NotEmpty(got)
	var at []string
	for _, d := range got {
		if strings.Contains(d, "loudness") {
			at = append(at, d)
		}
	}
	s.Require().Len(at, 1, "one fault, one refusal: %v", got)
	s.True(strings.HasPrefix(at[0], "conversations.welcome.lines[0].loudness: "), at[0])
}

// TestAnOwnLineKeepsItsAuthoredPath: a fault in a carrier's own line after
// a use is said at the index the author wrote, not the expanded one.
func (s *ConversationsSuite) TestAnOwnLineKeepsItsAuthoredPath() {
	own := "          - use: welcome\n          - id: hello\n            say: Hello.\n            loudness: bellow\n"
	s.Contains(strings.Join(s.refusals(welcome, own), "\n"), "room.room.monsterBindings.porter.options[1].loudness: ")
}

// TestADuplicatePastAUseNamesAuthoredPaths: two own lines with one id after
// a `use:` are refused naming the indices the author wrote, never the
// expanded ones.
func (s *ConversationsSuite) TestADuplicatePastAUseNamesAuthoredPaths() {
	own := "          - use: welcome\n          - id: hello\n            say: Hello.\n          - id: hello\n            say: Hello.\n"
	got := s.refusals(welcome, own)
	s.Contains(got, "room.room.monsterBindings.porter.options[2].id: line \"hello\" is said twice on this carrier: at "+
		"room.room.monsterBindings.porter.options[1] and at room.room.monsterBindings.porter.options[2]; a line's id is "+
		"unique among what one carrier says, so rename one or drop it")
	for _, d := range got {
		s.NotContains(d, "already declared at options[", "no refusal cites an expanded index: %s", d)
	}
}

// TestAnIDTwiceInOneConversationIsRefusedOnceThere: an id written twice
// inside a conversation is the conversation's fault, said once at its line
// however many carriers use it.
func (s *ConversationsSuite) TestAnIDTwiceInOneConversationIsRefusedOnceThere() {
	dup := welcome + "  dup:\n    lines:\n      - id: a\n        say: A.\n      - id: a\n        say: A again.\n"
	src := s.hailWith(dup, "          - use: welcome\n          - use: dup\n")
	src = strings.Replace(src, "factions:\n  - id: watch\n", "factions:\n  - id: watch\n    options:\n      - use: dup\n", 1)
	got := roomDefects(s.T(), src)
	s.Contains(got, "conversations.dup.lines[1].id: line \"a\" is already written at conversations.dup.lines[0]; "+
		"a line's id is unique within its conversation")
	for _, d := range got {
		s.NotContains(d, "said twice on this carrier", "not again at each carrier: %s", d)
	}
}

// TestAFaultOnOneCarrierNamesIt: a line that is right for a prop and wrong
// for a creature is refused at the conversation's line, naming the `use:`
// it was met through.
func (s *ConversationsSuite) TestAFaultOnOneCarrierNamesIt() {
	raw, err := os.ReadFile("testdata/world-builder-v4-raider-letter.yaml")
	s.Require().NoError(err)
	src := string(raw)
	for old, new := range map[string]string{
		"chief: {faction: raiders}": "chief: {faction: raiders, options: [{use: deed}]}",
		"        holdable: true\n":  "        holdable: true\n        options: [{use: deed}]\n",
		"\nroom:\n  version: 3":     "\nconversations:\n  deed:\n    lines:\n      - { id: pull, do: You pull it. }\nroom:\n  version: 3",
	} {
		s.Require().Contains(src, old)
		src = strings.Replace(src, old, new, 1)
	}
	var at []string
	for _, d := range roomDefects(s.T(), src) {
		if strings.HasPrefix(d, "conversations.deed.lines[0].do: ") {
			at = append(at, d)
		}
	}
	s.Require().Len(at, 1, "one refusal, at the line")
	s.True(strings.HasSuffix(at[0], ` (said through the conversation "deed" at room.room.monsterBindings.chief.options[0])`), at[0])
}

// TestCompilingLeavesTheSpecAsWritten: a compile expands a copy, so the
// caller's spec keeps its `use:` entry, and a second compile after an edit
// to the conversation reads the edit.
func (s *ConversationsSuite) TestCompilingLeavesTheSpecAsWritten() {
	decoded, err := dungeonspec.DecodeSingleRoom(dungeonspec.SingleRoomDecodeInput{
		Source: []byte(s.hailWith(welcome, "          - use: welcome\n"))})
	s.Require().NoError(err)
	spec := decoded.Spec
	first, err := dungeonspec.CompileSingleRoom(dungeonspec.CompileSingleRoomInput{Spec: spec})
	s.Require().NoError(err)
	s.Equal("welcome", spec.Room.Gameplay.MonsterBindings["porter"].Options[0].Use, "the use entry is still there")
	s.Require().NotEmpty(first.Monsters)
	s.Equal("We're expected.", first.Monsters[0].Options[0].Say)

	spec.Conversations["welcome"].Lines[0].Say = "We are expected."
	second, err := dungeonspec.CompileSingleRoom(dungeonspec.CompileSingleRoomInput{Spec: spec})
	s.Require().NoError(err)
	s.Equal("We are expected.", second.Monsters[0].Options[0].Say, "the second compile reads the edit")
}

// TestTwoCarriersOfAStatusLineEachHaveTheirOwnGrant (rpg-project#990): a
// conversation whose line gives a status, carried by two creatures, compiles
// to a row grant on each — equal, receiver and all, and not one object
// shared between them, so nothing done to one carrier's grant reaches the
// other's.
func (s *ConversationsSuite) TestTwoCarriersOfAStatusLineEachHaveTheirOwnGrant() {
	src := s.hailWith(welcome, "          - use: welcome\n")
	src = strings.Replace(src, "    monsterDeclarations:\n",
		"    monsterDeclarations:\n      - id: porter-2\n        ref: dnd5e:monsters:guard\n"+
			"        startingCell:\n          location:\n            q: 2\n            r: 0\n          facing: s\n", 1)
	src = strings.Replace(src, "    monsterBindings:\n",
		"    monsterBindings:\n      porter-2:\n        faction: watch\n        options:\n          - use: welcome\n", 1)
	got, err := dungeonspec.Load([]byte(src))
	s.Require().NoError(err)
	grants := map[string]*encounter.StatusGrant{}
	for _, m := range got.Monsters {
		for _, o := range m.Options {
			for _, g := range o.Grants {
				if g.Consequence.ApplyStatus != nil {
					grants[string(m.ID)] = g.Consequence.ApplyStatus
				}
			}
		}
	}
	s.Require().Contains(grants, "porter")
	s.Require().Contains(grants, "porter-2")
	one, two := grants["porter"], grants["porter-2"]
	s.Equal(*one, *two, "the same grant, receiver and all")
	s.Equal("speaker", one.To)
	s.NotSame(one, two, "each carrier's own")
}
