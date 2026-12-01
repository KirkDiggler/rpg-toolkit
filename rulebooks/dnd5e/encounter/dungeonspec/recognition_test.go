// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// recognition_test.go is the authored half of ADMISSION IS RECOGNITION
// (rpg-project#928): an interaction's `outcomes`, the `{ holds }`
// predicate on a creature's line and on a post's `pass`, each compiled from
// the castle and each refused at the author's own path when it says a word
// the slice does not have.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// castleWith is the castle with one authored fragment rewritten, required to
// be there exactly once.
func castleWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := castleSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the castle says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

// theOutcome is the front gate's authored outcome, as the castle writes it.
const theOutcome = `        - give:
            topic: admitted
            to: spoken_to
            about: party_in_sight
            heard_by: carriers_who_witnessed
`

func TestDungeonspec_AnOutcomeCompilesOntoItsInteraction(t *testing.T) {
	c := loadSource(t, castleSource(t))
	require.Len(t, c.Field.Interactions, 1, "the castle has its one front gate")
	outcomes := c.Field.Interactions[0].Outcomes
	require.Equal(t, []encounter.Consequence{{Recognize: &encounter.Recognition{
		Topic: "admitted", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionPartyInSight,
		HeardBy: encounter.RecognitionCarriersWhoWitnessed,
	}}}, outcomes["admitted"])
	// AND THE SECOND FAILED CLAIM ARRESTS (rpg-project#925): to the cells,
	// from the gatehouse and the seven road cells outside its south doorway.
	require.Len(t, outcomes, 3)
	require.Len(t, outcomes["arrested"], 1)
	arrest := outcomes["arrested"][0].Arrest
	require.NotNil(t, arrest)
	require.Equal(t, encounter.RegionID("region-cells"), arrest.Cell)
	require.Equal(t, []encounter.RegionID{"region-gatehouse"}, arrest.Area.Regions)
	require.Len(t, arrest.Area.Cells, 7)
	// AND GOING QUIETLY JAILS THEM (rpg-project#925): an off-screen walk of
	// five rounds, and an escape that turns the garrison.
	require.Equal(t, []encounter.Consequence{{Jail: &encounter.Jail{
		Words: "The guards march you to the cells.", Rounds: 5, Escaped: "prisoners-escaped",
	}}}, outcomes["jailed"])

	var line *encounter.Option
	for _, o := range monsterNamed(t, c, "captain").Options {
		if o.ID == "the-way-in" {
			line = &o
		}
	}
	require.NotNil(t, line, "the captain carries the line for whom he recognises")
	// And not to the one he caught lying (rpg-project#989).
	require.Equal(t, []encounter.Trigger{
		encounter.TriggerRecognized{Topic: "admitted"},
		encounter.TriggerNot{Inner: encounter.TriggerRecognized{Topic: "caught-lying"}},
	}, line.Requires)
}

func TestDungeonspec_APassStillTakesAFact(t *testing.T) {
	// The captain keeps one post in `ready` and one in `back-to-gate`
	// (rpg-project#1000): both take the password. Back at the gate his pass
	// also bars the one he caught lying (rpg-project#989), so the castle
	// writes the two passes differently.
	const captainsReadyPass = `            pass: { noted: admitted }
            at:
              - q: -4
                r: 8
`
	const captainsGatePass = `            pass:
              - noted: admitted
              - not:
                  noted: caught-lying
            at:
              - q: -4
                r: 8
`
	const password = `            pass: password
            at:
              - q: -4
                r: 8
`
	source := castleSource(t)
	require.Equal(t, 1, strings.Count(source, captainsReadyPass), "the castle writes the captain's `ready` post once")
	require.Equal(t, 1, strings.Count(source, captainsGatePass), "and his `back-to-gate` post once")
	c := loadSource(t, strings.ReplaceAll(strings.ReplaceAll(source, captainsReadyPass, password), captainsGatePass, password))
	require.Len(t, monsterNamed(t, c, "captain").Posts, 2)
	for _, p := range monsterNamed(t, c, "captain").Posts {
		require.Equal(t, []encounter.Trigger{encounter.TriggerFact{Fact: "password"}}, p.Pass, "a bare word is the password it always was")
	}
}

func TestDungeonspec_RecognitionIsRefusedAtTheAuthorsPath(t *testing.T) {
	const outcome = "interactions.front-gate.outcomes"
	tests := []struct {
		name, old, replacement, path, message string
	}{
		{
			name: "a holder that is not the one spoken to", old: theOutcome, replacement: strings.Replace(theOutcome, "to: spoken_to", "to: everyone", 1),
			path: outcome + ".admitted[0].give.to", message: "a topic is given `to: spoken_to`, the creature the line was said to",
		},
		{
			name: "subjects that are not the party in sight", old: theOutcome, replacement: strings.Replace(theOutcome, "about: party_in_sight", "about: the_town", 1),
			path: outcome + ".admitted[0].give.about", message: "the subjects are `party_in_sight`, the speaker's party it sees, or `speaker`, the speaker, if it sees them",
		},
		{
			name: "hearers that are not the witnessing carriers", old: theOutcome, replacement: strings.Replace(theOutcome, "heard_by: carriers_who_witnessed", "heard_by: the_town", 1),
			path: outcome + ".admitted[0].give.heard_by", message: "the hearers are `carriers_who_witnessed`, or omit it for nobody",
		},
		{
			name: "an outcome on a state the recipe lacks", old: "      admitted:\n" + theOutcome, replacement: "      welcomed:\n" + theOutcome,
			path: outcome + ".welcomed", message: `"welcomed" is not a state of this interaction's recipe`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, castleWith(t, test.old, test.replacement)), test.path, test.message)
		})
	}

	t.Run("a line asking for a topic nothing grants", func(t *testing.T) {
		errs := refusals(t, castleWith(t, "            requires:\n              - noted: admitted\n",
			"            requires:\n              - noted: welcome\n"))
		require.NotEmpty(t, errs)
		require.True(t, strings.HasSuffix(errs[0].Path, ".requires[0].noted"), errs[0].Path)
		require.Contains(t, errs[0].Message, `"welcome" is a topic no interaction's`)
	})

	t.Run("a pass asking for a topic nothing grants", func(t *testing.T) {
		errs := refusals(t, strings.ReplaceAll(castleSource(t), "pass: { noted: admitted }", "pass: { noted: welcome }"))
		require.NotEmpty(t, errs)
		require.True(t, strings.HasSuffix(errs[0].Path, ".pass.noted"), errs[0].Path)
	})

	t.Run("a pass on an interaction's state", func(t *testing.T) {
		errs := refusals(t, strings.ReplaceAll(castleSource(t), "pass: { noted: admitted }",
			"pass: { interaction: { id: front-gate, in: [admitted] } }"))
		require.NotEmpty(t, errs)
		require.True(t, strings.HasSuffix(errs[0].Path, ".pass"), errs[0].Path)
	})
}

// theStragglersSuccess is gate-1's straggler line's success row, as the castle
// writes it (rpg-project#929).
const theStragglersSuccess = `              - say: Fell behind, did you? Go on, catch them up.
                give:
                  topic: admitted
                  to: spoken_to
                  about: speaker
                  heard_by: carriers_who_witnessed
`

func TestDungeonspec_ALinesAnswerGrantsARecord(t *testing.T) {
	c := loadSource(t, castleSource(t))
	for _, id := range []string{"gate-1", "gate-2"} {
		var vouch, straggler, friends *encounter.Option
		for _, o := range monsterNamed(t, c, id).Options {
			switch o.ID {
			case "vouch":
				vouch = &o
			case "straggler":
				straggler = &o
			case "friends-inside":
				friends = &o
			}
			require.NotEqual(t, "guest", o.ID, "the guest claim is the captain's alone")
		}
		require.NotNil(t, vouch, "%s carries the vouch", id)
		require.Equal(t, []encounter.RowGrant{{Row: 0, Consequence: encounter.Consequence{Recognize: &encounter.Recognition{
			Topic: "admitted", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionPartyInSight,
			HeardBy: encounter.RecognitionCarriersWhoWitnessed,
		}}}}, vouch.Grants)
		require.NotNil(t, straggler, "%s carries the straggler's case", id)
		require.Equal(t, encounter.RecognitionSpeaker, straggler.Grants[0].Consequence.Recognize.About)
		require.True(t, straggler.Checked(), "the straggler's case is checked")
		require.False(t, vouch.Checked(), "the vouch is plain")

		// ONE TRY (rpg-project#932): a miss grants `turned-away` about the
		// speaker, heard, and the case asks that the guard not hold it.
		require.Equal(t, encounter.RowGrant{Row: 0, Failure: true, Consequence: encounter.Consequence{Recognize: &encounter.Recognition{
			Topic: "turned-away", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
			HeardBy: encounter.RecognitionCarriersWhoWitnessed,
		}}}, straggler.Grants[1])
		require.Contains(t, straggler.Requires, encounter.Trigger(encounter.TriggerNot{Inner: encounter.TriggerRecognized{Topic: "turned-away"}}))
		require.NotNil(t, friends, "%s answers a stranger asking after their friends", id)
		require.Empty(t, friends.Grants, "and grants nothing")
		require.Nil(t, friends.Advance, "and advances nothing")
		require.False(t, friends.Checked(), "it is plain speech")
	}
}

func TestDungeonspec_ALinesGrantIsRefusedAtTheAuthorsPath(t *testing.T) {
	gate1 := "room.room.monsterBindings.gate-1.options[1]"

	t.Run("on a failure row it compiles as the miss's grant", func(t *testing.T) {
		c := loadSource(t, castleSource(t))
		for _, o := range monsterNamed(t, c, "gate-1").Options {
			if o.ID == "straggler" {
				require.True(t, o.Grants[1].Failure, "the failure row's grant lands on a miss")
			}
		}
	})

	t.Run("on a plain line's failure row", func(t *testing.T) {
		errs := refusals(t, strings.Replace(castleSource(t), "              - say: The troupe? Aye, they’re inside. If one of them comes back and speaks for you, in you go.\n",
			"              - say: The troupe? Aye, they’re inside. If one of them comes back and speaks for you, in you go.\n            failure:\n              - say: No.\n                give: { topic: turned-away, to: spoken_to, about: speaker }\n", 1))
		require.NotEmpty(t, errs, "a plain line cannot be missed, so it has no failure row to grant on")
		require.True(t, strings.HasSuffix(errs[0].Path, ".failure"), errs[0].Path)
	})

	t.Run("heard_by on a line that names no interaction loads", func(t *testing.T) {
		text := castleWith(t, "            requires:\n              - noted: admitted\n              - not:\n                  noted: caught-lying\n            success:\n              - say: In the great hall. You’re expected.\n",
			"            requires:\n              - noted: admitted\n              - not:\n                  noted: caught-lying\n            success:\n              - say: In the great hall. You’re expected.\n                give: { topic: admitted, to: spoken_to, about: speaker, heard_by: carriers_who_witnessed }\n")
		// loadSource requires the load to succeed: the line loads, as whoever
		// catches its words notes it too (rpg-project#1381).
		loadSource(t, text)
	})

	t.Run("an unknown subject word", func(t *testing.T) {
		text := strings.Replace(castleSource(t), theStragglersSuccess,
			strings.Replace(theStragglersSuccess, "about: speaker", "about: anyone", 1), 1)
		requireExactDefect(t, refusals(t, text), gate1+".success[0].give.about",
			"the subjects are `party_in_sight`, the speaker's party it sees, or `speaker`, the speaker, if it sees them")
	})

	t.Run("on a table row", func(t *testing.T) {
		errs := refusals(t, castleWith(t, "        - say: Not one step further without my say.\n",
			"        - say: Not one step further without my say.\n          give: { topic: admitted, to: spoken_to, about: speaker }\n"))
		require.NotEmpty(t, errs)
		require.Equal(t, "give is only on a line's success or failure row: a table row grants nothing", errs[0].Message)
	})

	t.Run("a guard asking about a topic nothing gives", func(t *testing.T) {
		errs := refusals(t, castleWith(t, "                  name: noted.anyone:admitted\n", "                  name: noted.anyone:welcome\n"))
		require.NotEmpty(t, errs, "a routine cannot wait on a topic nobody could ever hold")
	})
}
