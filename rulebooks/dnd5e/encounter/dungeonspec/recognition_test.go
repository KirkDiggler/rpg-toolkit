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
		// The straggler's rows each give a list (rpg-project#1416): its own note
		// first, what it told the gate (`gate-claim`) last, as the notes land in
		// the order written.
		require.Len(t, straggler.Grants, 4)
		require.Equal(t, encounter.RowGrant{Row: 0, Failure: true, Consequence: encounter.Consequence{Recognize: &encounter.Recognition{
			Topic: "turned-away", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
			HeardBy: encounter.RecognitionCarriersWhoWitnessed,
		}}}, straggler.Grants[2])
		require.Equal(t, encounter.RowGrant{Row: 0, Failure: true, Consequence: encounter.Consequence{Recognize: &encounter.Recognition{
			Topic: "gate-claim", As: "failed", Holder: encounter.RecognitionSpokenTo, About: encounter.RecognitionSpeaker,
			HeardBy: encounter.RecognitionCarriersWhoWitnessed,
		}}}, straggler.Grants[3])
		require.Contains(t, straggler.Requires, encounter.Trigger(encounter.TriggerNot{Inner: encounter.TriggerRecognized{Topic: "turned-away"}}))
		require.NotNil(t, friends, "%s answers a stranger asking after their friends", id)
		require.Empty(t, friends.Grants, "and grants nothing")
		require.False(t, friends.Checked(), "it is plain speech")
	}
}

func TestDungeonspec_ALinesGrantIsRefusedAtTheAuthorsPath(t *testing.T) {
	t.Run("on a failure row it compiles as the miss's grant", func(t *testing.T) {
		c := loadSource(t, castleSource(t))
		for _, o := range monsterNamed(t, c, "gate-1").Options {
			if o.ID == "straggler" {
				var missed bool
				for _, g := range o.Grants {
					if g.Failure && g.Consequence.Recognize != nil && g.Consequence.Recognize.Topic == "turned-away" {
						missed = true
					}
				}
				require.True(t, missed, "the failure row's grant lands on a miss")
			}
		}
	})

	t.Run("heard_by on a line that names no interaction loads", func(t *testing.T) {
		text := castleWith(t, "            requires:\n              - noted: admitted\n              - not:\n                  noted: caught-lying\n            success:\n              - say: In the great hall. You’re expected.\n",
			"            requires:\n              - noted: admitted\n              - not:\n                  noted: caught-lying\n            success:\n              - say: In the great hall. You’re expected.\n                give: { topic: admitted, to: spoken_to, about: speaker, heard_by: carriers_who_witnessed }\n")
		// loadSource requires the load to succeed: the line loads, as whoever
		// catches its words notes it too (rpg-project#1381).
		loadSource(t, text)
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
