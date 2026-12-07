// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// status_word_test.go is the dialect's half of `status: <id>` in a row's
// `when` (rpg-project#1561): an author can write the word the engine already
// reads. Played on the smallest site, never on the castle.

const drunkStatuses = `statuses:
  drunk:
    name: Drunk
    changes:
      - armor_class: -1
    maintenance: [ { ends_on: rest } ]
    again: ignored
  sober-ish:
    name: Sober-ish
    changes:
      - armor_class: 1
    maintenance: [ { ends_on: rest } ]
    again: ignored
`

// statusSite is the small site: the statuses given (or none), and a routine
// for goblin-1 whose answer tables are the keys given. The routine picks
// `time`, so a site that does not write that key gets a bare hold under it.
func statusSite(statuses, keys string) string {
	table := "{ " + strings.Trim(strings.TrimSpace(keys), "{}") + " }"
	if !strings.Contains(keys, "time:") {
		table = "{ time: [ { hold: {} } ], " + strings.Trim(strings.TrimSpace(keys), "{}") + " }"
	}

	return v4With(statuses+"behaviorDefinitions:\n  mood:\n    recipe:\n      ref: site:behaviors:mood\n"+
		"      initial: ready\n      states:\n        ready:\n          transitions:\n"+
		"            - on: time\n              do:\n                - pick: time\n"+
		"            - on: turn\n              do:\n                - pick: time\n"+
		"    table: "+table+"\n",
		"    propBindings:\n      table: { holdable: true }\n"+
			"    monsterBindings:\n      goblin-1:\n        behaviors:\n          - id: mood\n            use: mood\n")
}

func goblinTable(t *testing.T, source string, key encounter.AnswerKey) []encounter.Answer {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	for _, m := range compiled.Monsters {
		if m.ID == "goblin-1" {
			if rows := m.Table[key]; len(rows) > 0 {
				return rows
			}
			for _, inst := range m.Behaviors.Instances {
				if rows := inst.Instance.Table[key]; len(rows) > 0 {
					return rows
				}
			}
		}
	}
	require.Fail(t, "goblin-1 has no rows under the key", string(key))

	return nil
}

func TestAStatusConditionCompilesInEveryKeyThatTakesAWhen(t *testing.T) {
	t.Run("the table key", func(t *testing.T) {
		rows := goblinTable(t, statusSite(drunkStatuses,
			`{ table: [ { when: [{ status: drunk }], play: reckless }, { play: careful } ] }`), encounter.AnswerTable)
		require.Equal(t, []encounter.When{{Status: "drunk"}}, rows[0].When)
		require.Equal(t, "reckless", rows[0].Play)
		require.Empty(t, rows[1].When)
	})
	t.Run("the time key", func(t *testing.T) {
		rows := goblinTable(t, statusSite(drunkStatuses, `{ time: [ { when: { status: drunk }, hold: {} } ] }`), encounter.AnswerTime)
		require.Equal(t, []encounter.When{{Status: "drunk"}}, rows[0].When)
	})
	t.Run("inside not, beside another word", func(t *testing.T) {
		rows := goblinTable(t, statusSite(drunkStatuses,
			`{ time: [ { when: [{ enemy: reach }, { not: { status: sober-ish } }], hold: {} } ] }`), encounter.AnswerTime)
		require.Len(t, rows[0].When, 2)
		require.Equal(t, encounter.EnemyReach, rows[0].When[0].Enemy)
		require.Empty(t, rows[0].When[0].Status, "the other word carries no status")
		require.NotNil(t, rows[0].When[1].Not)
		require.Equal(t, "sober-ish", rows[0].When[1].Not.Status)
		require.Empty(t, rows[0].When[1].Status, "the outer condition is the not")
	})
}

func TestAStatusTheSiteDoesNotDeclareIsRefusedAtItsPath(t *testing.T) {
	const at = "behaviorDefinitions.mood.table.table[0].when"
	// The positive first: the same row naming a declared id is legal.
	require.Empty(t, refusals(t, statusSite(drunkStatuses, `{ table: [ { when: [{ status: drunk }], play: careful } ] }`)))

	errs := refusals(t, statusSite(drunkStatuses, `{ table: [ { when: [{ status: tipsy }], play: careful } ] }`))
	requireRefusedAt(t, errs, at, "`status: tipsy` is not a status of this site", "the statuses declared are drunk, sober-ish")

	t.Run("inside a not", func(t *testing.T) {
		errs := refusals(t, statusSite(drunkStatuses, `{ table: [ { when: { not: { status: tipsy } }, play: careful } ] }`))
		requireRefusedAt(t, errs, at, "`status: tipsy` is not a status of this site")
	})
	t.Run("under time", func(t *testing.T) {
		errs := refusals(t, statusSite(drunkStatuses, `{ time: [ { when: { status: tipsy }, hold: {} } ] }`))
		requireRefusedAt(t, errs, "behaviorDefinitions.mood.table.time[0].when", "`status: tipsy` is not a status of this site")
	})
	t.Run("a site with none says so", func(t *testing.T) {
		errs := refusals(t, statusSite("", `{ table: [ { when: [{ status: drunk }], play: careful } ] }`))
		requireRefusedAt(t, errs, at, "`status: drunk` is not a status of this site", "this site declares no statuses")
	})
}

func TestAStatusWithoutAnIdIsRefused(t *testing.T) {
	for _, blank := range []string{`{ status: "" }`, `{ status: }`, `{ status: [drunk] }`} {
		defects := roomDefects(t, statusSite(drunkStatuses, `{ table: [ { when: [`+blank+`], play: careful } ] }`))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "`status` in a `when` names the status the creature must hold, and this names none")
		}
		require.True(t, found, "%s: %v", blank, defects)
	}
}

func TestAStatusBesideAnotherWordInOneEntryIsRefused(t *testing.T) {
	defects := roomDefects(t, statusSite(drunkStatuses,
		`{ table: [ { when: { status: drunk, enemy: reach }, play: careful } ] }`))
	var found bool
	for _, d := range defects {
		found = found || strings.Contains(d, "a `when` entry is one condition, and this names 2")
	}
	require.True(t, found, "%v", defects)
}

func TestTheWhenSentencesListStatus(t *testing.T) {
	t.Run("not a mapping", func(t *testing.T) {
		defects := roomDefects(t, statusSite(drunkStatuses, `{ table: [ { when: 5, play: careful } ] }`))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "{ number: { name, at_least, at_most } } or { not: { … } }")
		}
		require.True(t, found, "%v", defects)
	})
	t.Run("an unknown key", func(t *testing.T) {
		defects := roomDefects(t, statusSite(drunkStatuses, `{ table: [ { when: { statuss: drunk }, play: careful } ] }`))
		var found bool
		for _, d := range defects {
			found = found || strings.Contains(d, "`hit_points`, `status`, `number`, `noted`, `not`)")
		}
		require.True(t, found, "%v", defects)
	})
}

// statusSheets is the host's sheet seam, with the statuses each member holds
// changeable between two asks. Nothing else about a sheet matters here.
type statusSheets struct {
	held map[encounter.MemberID][]string
}

func (s statusSheets) Sheets(members []encounter.MemberID) (map[encounter.MemberID]encounter.SheetFacts, error) {
	out := make(map[encounter.MemberID]encounter.SheetFacts, len(members))
	for _, id := range members {
		out[id] = encounter.SheetFacts{SpeedFeet: castleSpeedFeet, Statuses: s.held[id]}
	}

	return out, nil
}

// statusPlay is the compiled site, played: the hero at the party start, both
// goblins where the site puts them, and the sheet seam handed back so a test
// can say who holds what.
func statusPlay(t *testing.T, source string) (*encounter.Encounter, statusSheets, encounter.Capabilities) {
	t.Helper()

	return statusPlayHolding(t, source, nil)
}

// statusPlayHolding is [statusPlay] with the creatures holding what held says
// from the very first pick: a creature's `time` row is picked as it is seated.
func statusPlayHolding(t *testing.T, source string, held map[encounter.MemberID][]string) (
	*encounter.Encounter, statusSheets, encounter.Capabilities,
) {
	t.Helper()
	compiled := loadSource(t, source)
	members := []encounter.MemberInput{{ID: "hero", Kind: encounter.KindPlayer, Position: compiled.PartyStart[0].At}}
	for _, m := range compiled.Monsters {
		members = append(members, encounter.MemberInput{
			ID: encounter.MemberID(m.MemberID), Kind: encounter.KindMonster, Position: m.At,
			Faction: encounter.FactionID(m.Faction), Behaviors: m.Behaviors,
		})
	}
	sheets := statusSheets{held: map[encounter.MemberID][]string{}}
	for id, statuses := range held {
		sheets.held[id] = statuses
	}
	caps := facingCapabilities()
	caps.Sheets = sheets
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: compiled.Field, Members: members, Retention: encounter.RetentionUnbounded,
		Endings:      []encounter.EndingInput{{Key: "stop", Trigger: encounter.TriggerExternal{}}},
		Capabilities: caps,
	})
	require.NoError(t, err)

	return enc, sheets, caps
}

func answerOf(t *testing.T, enc *encounter.Encounter) string {
	t.Helper()
	out, err := enc.AnswerNow(&encounter.AnswerNowInput{Creature: "goblin-1", Key: encounter.AnswerTable, Die: rollsOne{}})
	require.NoError(t, err)

	return out.Value
}

const recklessWhenDrunk = `{ table: [ { when: [{ status: drunk }], play: reckless }, { when: [{ not: { status: drunk } }], play: careful } ] }`

// The probe the reviewer wrote by hand on 2791: a creature plays reckless
// while ITS OWN sheet says drunk, careful when it says none, and another
// member's drunkenness is not its own.
func TestACreatureAnswersByTheStatusItsSheetReports(t *testing.T) {
	enc, sheets, _ := statusPlay(t, statusSite(drunkStatuses, recklessWhenDrunk))

	require.Equal(t, "careful", answerOf(t, enc), "holding none: the careful row")

	sheets.held["goblin-1"] = []string{"drunk"}
	require.Equal(t, "reckless", answerOf(t, enc), "positive first: while it reports drunk, the reckless row")

	sheets.held["goblin-1"] = nil
	sheets.held["goblin-2"] = []string{"drunk"}
	require.Equal(t, "careful", answerOf(t, enc), "another member holding drunk is not this creature holding it")

	sheets.held["goblin-1"] = []string{"drunk"}
	require.Equal(t, "reckless", answerOf(t, enc), "and both holding it, it still reads its own")
}

// The same word on a `time` row changes what the creature picks. A creature
// picks its `time` row as it is seated, so the sheet says who holds what
// before the run opens: a drunk goblin walks to the cell its row names, and a
// sober one takes the hold beneath it and stays where the site put it.
func TestTheSameWordOnATimeRowChangesWhatItPicks(t *testing.T) {
	const keys = `{ time: [ { when: [{ status: drunk }], toward: { at: { q: 0, r: 1 } } }, { hold: {} } ] }`
	source := statusSite(drunkStatuses, keys)
	placed := loadSource(t, source).Monsters
	var start spatial.Position
	for _, m := range placed {
		if m.MemberID == "goblin-1" {
			start = m.At
		}
	}

	sober, _, _ := statusPlay(t, source)
	require.Equal(t, start, positionOf(t, sober, "goblin-1"), "holding none, the goblin took the hold row and stayed")

	drunk, _, _ := statusPlayHolding(t, source, map[encounter.MemberID][]string{"goblin-1": {"drunk"}})
	require.NotEqual(t, start, positionOf(t, drunk, "goblin-1"), "holding drunk, it picked the walking row and moved")

	other, _, _ := statusPlayHolding(t, source, map[encounter.MemberID][]string{"goblin-2": {"drunk"}})
	require.Equal(t, start, positionOf(t, other, "goblin-1"), "another member's drunkenness did not move this one")
}

// A launched site with a status row, saved and loaded, still picks by it.
func TestASavedAndLoadedSiteStillPicksByTheStatus(t *testing.T) {
	enc, sheets, caps := statusPlay(t, statusSite(drunkStatuses, recklessWhenDrunk))
	sheets.held["goblin-1"] = []string{"drunk"}
	require.Equal(t, "reckless", answerOf(t, enc), "precondition: it picks by the status before the save")

	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var data encounter.EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: caps})
	require.NoError(t, err)

	require.Equal(t, "reckless", answerOf(t, loaded), "loaded, still drunk: reckless")
	sheets.held["goblin-1"] = nil
	require.Equal(t, "careful", answerOf(t, loaded), "loaded, no longer drunk: careful, so the row is still a status row")
}

// Follow-ups from the review of rpg-toolkit#2795.

const calmBundle = "bundles:\n  calm:\n    rows:\n      - { hold: {} }\n"

// A GROUP row (`use:`) carries a `when` of its own, and its `status:` is judged
// against the site's statuses like any row's.
func TestAGroupRowsStatusIsJudgedAgainstTheSitesStatuses(t *testing.T) {
	const at = "behaviorDefinitions.mood.table.time[0].when"
	groupRow := func(id string) string {
		return statusSite(drunkStatuses+calmBundle, `{ time: [ { use: calm, when: [{ status: `+id+` }] } ] }`)
	}
	require.Empty(t, refusals(t, groupRow("drunk")), "positive first: a declared id on a group row compiles")

	errs := refusals(t, groupRow("tipsy"))
	requireRefusedAt(t, errs, at, "`status: tipsy` is not a status of this site", "the statuses declared are drunk, sober-ish")
}

// The runtime match is exact, so the compile's must be: a row naming `Drunk`
// against a declared `drunk` would be accepted by a case-folded compare and
// then never match.
func TestAStatusIdIsMatchedCaseExactlyAtCompile(t *testing.T) {
	const at = "behaviorDefinitions.mood.table.table[0].when"
	row := func(id string) string {
		return statusSite(drunkStatuses, `{ table: [ { when: [{ status: `+id+` }], play: careful } ] }`)
	}
	require.Empty(t, refusals(t, row("drunk")), "positive first: the declared spelling compiles")
	requireRefusedAt(t, refusals(t, row("Drunk")), at, "`status: Drunk` is not a status of this site", "the statuses declared are drunk, sober-ish")
}
