// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// noted_anyone_test.go is A LINE ASKS WHAT HE HAS NOTED ABOUT ANYONE
// (rpg-project#989, slice 8i): `requires: - noted: { topic, about: anyone }`
// is offered only while the creature the line is said to has noted the topic
// about anybody, the speaker included. The engine half is judged in
// noted_anyone_internal_test.go; this is the author's file.

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	anyoneVisitor = encounter.MemberID("visitor")
	anyoneOther   = encounter.MemberID("other")
	anyoneGuard   = encounter.MemberID("goblin-1")
	anyoneGuardTo = encounter.MemberID("goblin-2")
)

// anyoneLetIn is the plain line that lets its speaker in: the guard notes
// `admitted` about whoever says it.
const anyoneLetIn = "          - id: let-in\n" +
	"            say: \"Let me in.\"\n" +
	"            success:\n" +
	"              - say: Go on in.\n" +
	"                give: { topic: admitted, to: spoken_to, about: speaker }\n"

// anyoneLine is the line under test, with the requirements an author writes.
func anyoneLine(requires string) string {
	return "          - id: vouch\n" +
		"            say: \"I'm with them.\"\n" +
		"            requires:\n" + requires
}

const (
	askAnyone         = "              - noted: { topic: admitted, about: anyone }\n"
	askNotAboutMe     = "              - not: { noted: admitted }\n"
	askNotAnyone      = "              - not: { noted: { topic: admitted, about: anyone } }\n"
	anyoneBothRequire = askAnyone + askNotAboutMe
)

// anyoneSite is two guards, each carrying the same two lines.
func anyoneSite(requires string) string {
	lines := anyoneLetIn + anyoneLine(requires)
	gameplay := "    monsterBindings:\n" +
		"      goblin-1:\n        options:\n" + lines +
		"      goblin-2:\n        options:\n" + lines

	return v4With("", gameplay)
}

// anyoneEncounter is the compiled site, played: visitor and other are the two
// who may speak, and the guards stand where the site puts them.
func anyoneEncounter(t *testing.T, source string) *encounter.Encounter {
	t.Helper()
	compiled := loadSource(t, source)
	members := []encounter.MemberInput{
		{ID: anyoneVisitor, Kind: encounter.KindPlayer, Position: compiled.PartyStart[0].At},
		{ID: anyoneOther, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 0}},
	}
	for _, m := range compiled.Monsters {
		members = append(members, encounter.MemberInput{
			ID: encounter.MemberID(m.MemberID), Kind: encounter.KindMonster, Position: m.At, Faction: encounter.FactionID(m.Faction),
			Behaviors: m.Behaviors, Options: m.Options, Outcomes: m.Outcomes, RoleOutcomes: m.RoleOutcomes,
		})
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: compiled.Field, Members: members,
		Endings:   []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Retention: encounter.RetentionUnbounded,
		Capabilities: encounter.Capabilities{
			Sheets: hearingSheets{}, Sight: everyoneSeesTheWholeMap{}, Equipment: encounter.UnobservedEquipment{},
			HeldStatuses: encounter.UnobservedEquipment{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{},
			Driver: encounter.BehaviorDriver{}, Roller: rollsOne{}, CheckResolver: nothingIsEverFound{},
			Witness: nobodyPerceivesAnything{},
			Actors:  encounter.Actors{Striker: noAttacksExpected{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	})
	require.NoError(t, err)

	return enc
}

// anyoneOffers reports whether the guard offers the speaker the line.
func anyoneOffers(t *testing.T, enc *encounter.Encounter, speaker, guard encounter.MemberID, line string) bool {
	t.Helper()
	offered, err := enc.OptionsFor(speaker, guard)
	require.NoError(t, err)
	for _, o := range offered {
		if o.ID == line {
			return true
		}
	}

	return false
}

// anyoneSays has the speaker say the line to the guard.
func anyoneSays(t *testing.T, enc *encounter.Encounter, speaker, guard encounter.MemberID, line string) {
	t.Helper()
	_, err := enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: 10, Actor: speaker, Target: guard, OptionID: line, Roller: rollsOne{},
	})
	require.NoError(t, err)
}

func TestDungeonspec_NotedAnyone_CompilesAndIsJudged(t *testing.T) {
	compiled := loadSource(t, anyoneSite(anyoneBothRequire))
	var vouch encounter.Option
	for _, o := range monsterNamed(t, compiled, "goblin-1").Options {
		if o.ID == "vouch" {
			vouch = o
		}
	}
	require.Equal(t, []encounter.Trigger{
		encounter.TriggerRecognized{Topic: "admitted", Anyone: true},
		encounter.TriggerNot{Inner: encounter.TriggerRecognized{Topic: "admitted"}},
	}, vouch.Requires, "the line asks about anyone, and not about the speaker")

	enc := anyoneEncounter(t, anyoneSite(anyoneBothRequire))
	require.False(t, anyoneOffers(t, enc, anyoneVisitor, anyoneGuard, "vouch"), "he has noted nobody: not offered")

	anyoneSays(t, enc, anyoneOther, anyoneGuard, "let-in")
	require.True(t, anyoneOffers(t, enc, anyoneVisitor, anyoneGuard, "vouch"),
		"he has noted another about admitted, and not this speaker: offered")

	anyoneSays(t, enc, anyoneVisitor, anyoneGuard, "let-in")
	require.False(t, anyoneOffers(t, enc, anyoneVisitor, anyoneGuard, "vouch"),
		"he has noted this speaker too: the `not` withdraws it")
}

func TestDungeonspec_NotedAnyone_TheSpeakerCountsAsAnyone(t *testing.T) {
	enc := anyoneEncounter(t, anyoneSite(askAnyone))
	require.False(t, anyoneOffers(t, enc, anyoneVisitor, anyoneGuard, "vouch"))
	anyoneSays(t, enc, anyoneVisitor, anyoneGuard, "let-in")
	require.True(t, anyoneOffers(t, enc, anyoneVisitor, anyoneGuard, "vouch"), "a note about the speaker alone is a note about anyone")
}

func TestDungeonspec_NotedAnyone_HisOwnKnowledge(t *testing.T) {
	enc := anyoneEncounter(t, anyoneSite(askAnyone))
	anyoneSays(t, enc, anyoneOther, anyoneGuard, "let-in")
	require.True(t, anyoneOffers(t, enc, anyoneVisitor, anyoneGuard, "vouch"))
	require.False(t, anyoneOffers(t, enc, anyoneVisitor, anyoneGuardTo, "vouch"),
		"the other guard has noted nothing, and what the first knows is not his")
}

func TestDungeonspec_NotedAnyone_TheSpeakerWordIsThePlainForm(t *testing.T) {
	requiresOf := func(requires string) []encounter.Trigger {
		for _, o := range monsterNamed(t, loadSource(t, anyoneSite(requires)), "goblin-1").Options {
			if o.ID == "vouch" {
				return o.Requires
			}
		}
		require.FailNow(t, "no vouch line")

		return nil
	}
	plain := requiresOf("              - noted: admitted\n")
	require.Equal(t, plain, requiresOf("              - noted: { topic: admitted, about: the_speaker }\n"),
		"`about: the_speaker` compiles to what leaving it out compiles to")
	require.Equal(t, []encounter.Trigger{encounter.TriggerRecognized{Topic: "admitted"}}, plain)
}

func TestDungeonspec_NotedAnyone_RefusalsSayWhatToDo(t *testing.T) {
	const line = "room.room.monsterBindings.goblin-1.options[1].requires"
	siteWith := func(requires string) string { return anyoneSite(requires) }

	t.Run("an unknown about word", func(t *testing.T) {
		errs := refusals(t, siteWith("              - noted: { topic: admitted, about: everyone }\n"))
		requireExactDefect(t, errs, line+".noted.about",
			"a noted's `about` says whom the note is about: `the_speaker` or `anyone`, not \"everyone\"")
	})

	t.Run("anyone with a value", func(t *testing.T) {
		source := strings.Replace(siteWith("              - noted: { topic: admitted, about: anyone, as: warned }\n"),
			"give: { topic: admitted, to: spoken_to, about: speaker }", "give: { topic: admitted, as: warned, to: spoken_to, about: speaker }", 2)
		errs := refusals(t, source)
		requireExactDefect(t, errs, line+".noted.about",
			"`about: anyone` takes no `as`: a note about anyone is asked by its topic alone, as the machine's `noted.anyone:` is; "+
				"drop the `as`, or ask about the speaker")
	})

	t.Run("a topic nothing gives", func(t *testing.T) {
		errs := refusals(t, siteWith("              - noted: { topic: welcome, about: anyone }\n"))
		require.NotEmpty(t, errs)
		require.Equal(t, line+".noted", errs[0].Path)
		require.Contains(t, errs[0].Message, `"welcome"`)
	})

	t.Run("on a pass", func(t *testing.T) {
		const give = "            topic: caught-lying\n            to: itself\n            about: the_one_named\n"
		const pass = "              - not:\n                  noted: caught-lying\n            at:\n"
		source := castleWith(t, give, give)
		require.Equal(t, 1, strings.Count(source, pass))
		anyone := strings.Replace(source, pass, "              - not:\n                  noted: { topic: caught-lying, about: anyone }\n            at:\n", 1)
		var found bool
		for _, e := range refusals(t, anyone) {
			if strings.HasSuffix(e.Path, ".not.noted.about") {
				require.Equal(t, "a pass judges the walker, so it asks what the holder has noted about the walker and takes no `about: anyone`: "+
					"leave `about` out", e.Message)
				found = true
			}
		}
		require.True(t, found, "no refusal at the pass's about")

		speaker := strings.Replace(source, pass, "              - not:\n                  noted: { topic: caught-lying, about: the_speaker }\n            at:\n", 1)
		found = false
		for _, e := range refusals(t, speaker) {
			if strings.HasSuffix(e.Path, ".not.noted.about") {
				require.Equal(t, "a pass has no speaker, it judges the walker: leave `about` out", e.Message)
				found = true
			}
		}
		require.True(t, found, "no refusal at the pass's about the_speaker")
	})
}

func TestDungeonspec_NotedAnyone_OnAPropsLineIsTheExistingRefusal(t *testing.T) {
	source := v4With("", "    propBindings:\n      table:\n        options:\n"+
		"          - id: ask\n            say: \"Hm.\"\n            requires: { noted: { topic: admitted, about: anyone } }\n"+
		"    monsterBindings:\n      goblin-1:\n        options:\n"+anyoneLetIn)
	errs := refusals(t, source)
	require.NotEmpty(t, errs)
	require.Equal(t, "a prop notes nothing about anybody, so a line said to one cannot ask what it has noted", errs[0].Message)
}

func TestDungeonspec_NotedAnyone_TheWhoWord(t *testing.T) {
	w, ok := encounter.WhoWordAt(encounter.WhoInRequires, encounter.WhoAnyone)
	require.True(t, ok, "`anyone` is listed for `requires`")
	require.Equal(t, encounter.WhoRead, w.Role)
	_, ok = encounter.WhoWordAt(encounter.WhoInRequires, encounter.WhoTheSpeaker)
	require.True(t, ok, "`the_speaker` still is")
	_, ok = encounter.WhoWordAt(encounter.WhoInNotedAnyone, encounter.WhoAnyone)
	require.True(t, ok, "`anyone` is still listed for `noted.anyone:`")
	require.Equal(t, []string{"the_speaker", "anyone"}, encounter.WhoWordsIn(encounter.WhoInRequires))
}

func TestDungeonspec_NotedAnyone_TheReadBackSaysAboutAnyone(t *testing.T) {
	text := func(requires string) string {
		rb, err := readback.Of([]byte(anyoneSite(requires)))
		require.NoError(t, err)

		return rb.Text()
	}
	require.Contains(t, text(askAnyone),
		"The line “I'm with them.” (`vouch`) is offered to a speaker only while Goblin (goblin-1) has noted `admitted` about anyone.")
	require.Contains(t, text(askNotAnyone),
		"The line “I'm with them.” (`vouch`) is offered to a speaker only while Goblin (goblin-1) has NOT noted `admitted` about anyone.")
	require.Contains(t, text(askNotAboutMe), "has NOT noted `admitted` about the speaker.")
}
