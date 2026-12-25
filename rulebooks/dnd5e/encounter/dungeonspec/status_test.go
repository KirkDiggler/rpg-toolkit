// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// status_test.go is the authored half of A LINE THAT GIVES A STATUS
// (rpg-project#1024): the castle's `statuses:` and the cook's `help` line
// compiled, and every refusal the shape has, at the author's own path, on the
// small tomb vault.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func TestDungeonspec_AStatusCompilesInTheAuthorsWords(t *testing.T) {
	c := loadSource(t, castleSource(t))
	lines := map[string]*encounter.Option{}
	for _, o := range monsterNamed(t, c, "cook").Options {
		lines[o.ID] = &o
	}
	for _, tc := range []struct{ line, status, block string }{
		// The Keep design's two kitchen rewards (rpg-project#1024).
		{"help", "warmed-up", `{"name":"Warmed up","changes":[{"initiative":1}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`},
		{"taste", "feasted", `{"name":"Feasted","changes":[{"max_hit_points":2}],"when_given":[{"heal":2}],` +
			`"maintenance":[{"ends_on":"run"}],"again":"refused"}`},
	} {
		t.Run(tc.line, func(t *testing.T) {
			line := lines[tc.line]
			require.NotNil(t, line, "the cook has the %s line", tc.line)
			require.NotEmpty(t, line.Grants)
			for _, g := range line.Grants {
				require.False(t, g.Failure, "the failure row gives nothing")
				require.NotNil(t, g.Consequence.ApplyStatus)
				require.Equal(t, tc.status, g.Consequence.ApplyStatus.ID)
				require.JSONEq(t, tc.block, string(g.Consequence.ApplyStatus.Status), "carried in the author's words, when_given and all")
				require.Contains(t, string(g.Consequence.ApplyStatus.Status), `{"again":"refused","changes":`,
					"canonical JSON: keys in order")
			}
		})
	}
}

// vaultWithAStatus is the tomb vault with one declared status and a line on
// its captain whose answer gives it: the small site the refusals are cut
// from, rewritten once with the fragment given.
func vaultWithAStatus(t *testing.T, old, replacement string) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/world-builder-v4-tomb-vault.yaml")
	require.NoError(t, err)
	source := strings.Replace(string(raw), "      captain: {faction: monsters,  holds: [vault-map] }\n",
		"      captain:\n        faction: monsters\n        holds: [vault-map]\n        options:\n          - id: ask\n            say: Where?\n"+
			"            success:\n              - say: Behind you.\n"+vaultApply, 1)
	require.Equal(t, 1, strings.Count(source, "\nroom:\n"))
	source = strings.Replace(source, "\nroom:\n", "\n"+vaultStatus+"room:\n", 1)
	require.Equal(t, 1, strings.Count(source, old), "the vault says %q once", old)
	return strings.Replace(source, old, replacement, 1)
}

// receiverWords is how a refusal lists who can receive a status: the table's
// words at `apply_status.to`, each with its label.
const receiverWords = "`speaker`, the speaker, seen or not, or `party_in_sight`, the speaker's party it sees, or " +
	"`spoken_to`, the one the line is said to"

const (
	vaultApply  = "                apply_status: { status: rested, to: speaker }\n"
	vaultStatus = "statuses:\n  rested:\n    name: Rested\n    changes:\n      - advantage: saves\n    maintenance:\n      - ends_on: rest\n    again: refused\n"
)

func TestDungeonspec_AStatusCarriesKeptByInTheAuthorsWords(t *testing.T) {
	for _, tc := range []struct{ name, keptBy, block string }{
		{"with kept_by", "    kept_by: giver\n",
			`{"again":"refused","changes":[{"advantage":"saves"}],"kept_by":"giver","maintenance":[{"ends_on":"rest"}],"name":"Rested"}`},
		{"without kept_by (control)", "",
			`{"again":"refused","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"name":"Rested"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := loadSource(t, vaultWithAStatus(t, vaultStatus, vaultStatus+tc.keptBy))
			options := monsterNamed(t, c, "captain").Options
			require.Len(t, options, 1)
			require.Len(t, options[0].Grants, 1)
			grant := options[0].Grants[0].Consequence.ApplyStatus
			require.NotNil(t, grant)
			require.Equal(t, tc.block, string(grant.Status), "the author's words in canonical JSON")
		})
	}
}

func TestDungeonspec_TheRulesJudgeTheValueOfKeptBy(t *testing.T) {
	_ = loadSource(t, vaultWithAStatus(t, vaultStatus, vaultStatus+"    kept_by: somebody-else\n"))
}

func TestDungeonspec_KeptByNeedsChanges(t *testing.T) {
	const head = "statuses:\n  rested:\n    name: Rested\n    kept_by: giver\n"
	for _, tc := range []struct{ name, tail string }{
		{"only what it does when given", "    when_given: [ { heal: 2 } ]\n"},
		{"only a name and an end", "    maintenance: [ { ends_on: rest } ]\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errs := refusals(t, vaultWithAStatus(t, vaultStatus, head+tc.tail))
			requireExactDefect(t, errs, "statuses.rested.kept_by",
				"a status with no changes holds nothing, so there is nothing to keep up: remove kept_by")
		})
	}
}

func TestDungeonspec_KeptByIsOneWord(t *testing.T) {
	for _, tc := range []struct{ name, value string }{
		{"list", "[giver]"},
		{"number", "1"},
		{"empty string", `""`},
		{"two words", `"the giver"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := refusals(t, vaultWithAStatus(t, vaultStatus, vaultStatus+"    kept_by: "+tc.value+"\n"))
			requireExactDefect(t, err, "statuses.rested.kept_by", "kept_by, when written, is one word")
		})
	}
}

// untilRoundsSentence is the engine's own sentence for a rounds out of range.
const untilRoundsSentence = "rounds must be a whole number of one or more, at most 1000, such as 3"

func TestDungeonspec_AStatusIsRefusedWhereItIsWrong(t *testing.T) {
	const asked = "room.room.monsterBindings.captain.options[0].success[0]"
	_ = loadSource(t, vaultWithAStatus(t, vaultApply, vaultApply))
	for name, tc := range map[string]struct {
		old, replacement, path, message string
	}{
		"a status the site does not have": {vaultApply, "                apply_status: { status: weary, to: speaker }\n",
			asked + ".apply_status.status", `"weary" is not a status of this site: the statuses declared are rested`},
		"the short form": {vaultApply, "                apply_status: rested\n",
			asked + ".apply_status", "apply_status names who receives it: write apply_status: { status: rested, to: speaker }"},
		"no status": {vaultApply, "                apply_status: { to: speaker }\n",
			asked + ".apply_status.status", "apply_status names the status given: write `status: <id>` (the statuses declared are rested)"},
		"no receiver": {vaultApply, "                apply_status: { status: rested }\n",
			asked + ".apply_status.to", "apply_status names who receives it: write `to:` as " + receiverWords},
		"an unknown receiver": {vaultApply, "                apply_status: { status: rested, to: the_taken }\n",
			asked + ".apply_status.to", `"the_taken" is not who can receive a status: write ` + "`to:` as " + receiverWords},
		"another key": {vaultApply, "                apply_status: { status: rested, to: speaker, for: ever }\n",
			asked + ".apply_status.for", "apply_status takes `status`, `to` and `until`, not `for`"},
		"until a scalar": {vaultApply, "                apply_status: { status: rested, to: speaker, until: 3 }\n",
			asked + ".apply_status.until", "until is a mapping: write until: { rounds: 3 }"},
		"until empty": {vaultApply, "                apply_status: { status: rested, to: speaker, until: {} }\n",
			asked + ".apply_status.until", "until says when the status ends: write until: { rounds: <n> }, or leave until out"},
		"until null": {vaultApply, "                apply_status: { status: rested, to: speaker, until: ~ }\n",
			asked + ".apply_status.until", "until says when the status ends: write until: { rounds: <n> }, or leave until out"},
		"until zero rounds": {vaultApply, "                apply_status: { status: rested, to: speaker, until: { rounds: 0 } }\n",
			asked + ".apply_status.until.rounds", untilRoundsSentence},
		"until negative rounds": {vaultApply, "                apply_status: { status: rested, to: speaker, until: { rounds: -2 } }\n",
			asked + ".apply_status.until.rounds", untilRoundsSentence},
		"until too many rounds": {vaultApply, "                apply_status: { status: rested, to: speaker, until: { rounds: 1001 } }\n",
			asked + ".apply_status.until.rounds", untilRoundsSentence},
		"until word rounds": {vaultApply, "                apply_status: { status: rested, to: speaker, until: { rounds: three } }\n",
			asked + ".apply_status.until.rounds", untilRoundsSentence},
		"until fractional rounds": {vaultApply, "                apply_status: { status: rested, to: speaker, until: { rounds: 2.5 } }\n",
			asked + ".apply_status.until.rounds", untilRoundsSentence},
		"until turns": {vaultApply, "                apply_status: { status: rested, to: speaker, until: { turns: 2 } }\n",
			asked + ".apply_status.until.turns",
			"until takes `rounds`, not `turns`: a status given for a time ends after a number of rounds of world time"},
		"a list of receivers": {vaultApply, "                apply_status: { status: rested, to: [speaker, spoken_to] }\n",
			asked + ".apply_status.to", "apply_status's `to` is one word, not a list or a mapping"},
		"a null receiver": {vaultApply, "                apply_status: { status: rested, to: ~ }\n",
			asked + ".apply_status.to", "apply_status names who receives it: write `to:` as " + receiverWords},
		"a status with no name": {"    name: Rested\n", "",
			"statuses.rested.name", "a status needs a name: the words a player sees"},
		"a status with an empty name": {"    name: Rested\n", "    name: \"\"\n",
			"statuses.rested.name", "a status needs a name: the words a player sees"},
		"a status with empty changes": {"    changes:\n      - advantage: saves\n", "    changes: []\n",
			"statuses.rested.changes", "a status needs changes as a non-empty list: what the status changes"},
		"a status whose changes are not a list": {"    changes:\n      - advantage: saves\n", "    changes: { advantage: saves }\n",
			"statuses.rested.changes", "a status needs changes as a non-empty list: what the status changes"},
		"a status with no maintenance": {"    maintenance:\n      - ends_on: rest\n", "",
			"statuses.rested.maintenance", "a status needs maintenance as a non-empty list: what ends the status"},
		"a status with empty maintenance": {"    maintenance:\n      - ends_on: rest\n", "    maintenance: []\n",
			"statuses.rested.maintenance", "a status needs maintenance as a non-empty list: what ends the status"},
		"a status with no again": {"    again: refused\n", "",
			"statuses.rested.again", "a status says what a second giving does: write again"},
		"a status whose when_given is not a list": {"    again: refused\n", "    again: refused\n    when_given: { heal: 2 }\n",
			"statuses.rested.when_given", "when_given, when written, is a non-empty list: what the status does once, when it is first given"},
		"a status with empty when_given": {"    again: refused\n", "    again: refused\n    when_given: []\n",
			"statuses.rested.when_given", "when_given, when written, is a non-empty list: what the status does once, when it is first given"},
		"a status with an unknown word": {"    again: refused\n", "    again: refused\n    lasts: forever\n",
			"statuses.rested.lasts", `"lasts" is not a word of a status: a status is written with name, changes, maintenance, again, when_given, kept_by`},
		"a status holding NaN": {"      - advantage: saves\n", "      - advantage: saves\n        weight: .nan\n",
			"statuses.rested", "the value NaN at changes[0].weight cannot be written: a status holds only text, whole numbers, yes/no, and lists and maps of those"},
		"a status holding infinity": {"      - ends_on: rest\n", "      - ends_on: rest\n        after: .inf\n",
			"statuses.rested", "the value +Inf at maintenance[0].after cannot be written: a status holds only text, whole numbers, yes/no, and lists and maps of those"},
		"a status beside another grant": {vaultApply, vaultApply + "                tells: vault-map\n",
			asked, "a row grants one thing: `give`, `tells`, `relocate`, `apply_status`, `open_place` or `close_place`, not two"},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, vaultWithAStatus(t, tc.old, tc.replacement)), tc.path, tc.message)
		})
	}
}

// A STATUS IS NOT A TABLE ROW'S: a routine's row gives nothing, even a status
// the site DECLARES — so the one refusal is "not on a table row", never "no
// such status".
func TestDungeonspec_AStatusIsNotATableRow(t *testing.T) {
	errs := refusals(t, castleWith(t, "        - say: Not one step further without my say.\n",
		"        - say: Not one step further without my say.\n          apply_status: { status: warmed-up, to: speaker }\n"))
	require.NotEmpty(t, errs)
	for _, e := range errs {
		require.NotContains(t, e.Message, "is not a status of this site", "warmed-up is declared: %s", e.Message)
	}
	require.Equal(t, "apply_status is only on a line's success or failure row: a table row grants nothing", errs[0].Message)
	require.True(t, strings.HasSuffix(errs[0].Path, ".apply_status"), "refused at the row's own key: %s", errs[0].Path)
	require.True(t, strings.HasPrefix(errs[0].Path, "behaviorDefinitions."), "on the routine's table row: %s", errs[0].Path)
	for _, e := range errs {
		require.Equal(t, errs[0], e, "the table row is the one thing refused")
	}
}

// AN `until` ON A TABLE ROW IS REFUSED ONCE: the row grants nothing, so the one
// refusal is the row's, with no second one about the `until` it also wrote.
func TestDungeonspec_AnUntilOnATableRowIsRefusedOnce(t *testing.T) {
	errs := refusals(t, castleWith(t, "        - say: Not one step further without my say.\n",
		"        - say: Not one step further without my say.\n"+
			"          apply_status: { status: warmed-up, to: speaker, until: 3 }\n"))
	require.Len(t, errs, 1, "exactly one refusal: %v", errs)
	require.Equal(t, "apply_status is only on a line's success or failure row: a table row grants nothing", errs[0].Message)
	require.True(t, strings.HasSuffix(errs[0].Path, ".apply_status"), "at the row's own key: %s", errs[0].Path)
}

// A SITE THAT DECLARES NO STATUS GIVES NONE: the refusal says there are none.
func TestDungeonspec_AStatusNeedsADeclaration(t *testing.T) {
	source := vaultWithAStatus(t, vaultStatus, "")
	requireExactDefect(t, refusals(t, source), "room.room.monsterBindings.captain.options[0].success[0].apply_status.status",
		`"rested" is not a status of this site: this site declares no statuses`)
}

// EVERY DECLARED STATUS A ROW NAMES IS ITS GRANT: in a site the grammar
// accepts, each row that names a status compiles to a grant carrying that
// status's block — never to a row with no grant.
func TestDungeonspec_ARowNamingAStatusAlwaysCarriesIt(t *testing.T) {
	c := loadSource(t, vaultWithAStatus(t, vaultApply, vaultApply))
	var grants []encounter.RowGrant
	for _, o := range monsterNamed(t, c, "captain").Options {
		grants = append(grants, o.Grants...)
	}
	require.NotEmpty(t, grants, "the row that names the status carries a grant")
	for _, g := range grants {
		require.NotNil(t, g.Consequence.ApplyStatus)
		require.Equal(t, "rested", g.Consequence.ApplyStatus.ID)
		require.JSONEq(t, `{"name":"Rested","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
			string(g.Consequence.ApplyStatus.Status))
	}
}

// ON A THING'S LINE ONLY THE SPEAKER RECEIVES (rpg-project#990): a thing has
// nobody spoken to, so `party_in_sight` and `spoken_to` are refused at the
// author's path there, and `speaker` is the speaker.
func TestDungeonspec_OnAThingsLineOnlyTheSpeakerReceives(t *testing.T) {
	const relocate = "              - relocate:\n                  to: region-chapel\n" +
		"                  words: The tunnel climbs, and you come up through a flagstone behind the chapel's altar.\n" +
		"                  rounds: 1\n"
	give := func(to string) string {
		return "              - apply_status: { status: warmed-up, to: " + to + " }\n"
	}
	_ = loadSource(t, castleWith(t, relocate, give("speaker")))
	const at = "room.room.propBindings.grate.options[0].success[0].apply_status.to"
	for _, to := range []string{"party_in_sight", "spoken_to"} {
		t.Run(to, func(t *testing.T) {
			requireExactDefect(t, refusals(t, castleWith(t, relocate, give(to))), at,
				"on a thing's line nobody is spoken to, so nobody receives it but the speaker: only `to: speaker` can be used here")
		})
	}
}

// THE AUTHOR IS TOLD WHAT TO WRITE, NEVER THE PLAYER'S SENTENCE
// (rpg-project#990): the short form is refused by the compiler at the
// author's path; the engine's refusal of a grant with no receiver — written
// for a player whose saved game is too old — never reaches an author.
func TestDungeonspec_TheShortFormTellsTheAuthorWhatToWrite(t *testing.T) {
	errs := refusals(t, vaultWithAStatus(t, vaultApply, "                apply_status: rested\n"))
	requireExactDefect(t, errs, "room.room.monsterBindings.captain.options[0].success[0].apply_status",
		"apply_status names who receives it: write apply_status: { status: rested, to: speaker }")
	for _, e := range errs {
		require.NotContains(t, e.Message, "saved by an older version", "an author is never told the player's sentence")
	}
}

// A KEY WRITTEN TWICE IN apply_status IS REFUSED, at its line in yaml.v3's
// own sentence, as every hand-read mapping in this package refuses one
// ([repeatedKey]): the second `to` never quietly wins.
func TestDungeonspec_ApplyStatusRefusesAKeyWrittenTwice(t *testing.T) {
	_, err := dungeonspec.Load([]byte(vaultWithAStatus(t, vaultApply,
		"                apply_status: { status: rested, to: speaker, to: party_in_sight }\n")))
	require.Error(t, err)
	require.Regexp(t, `line \d+: mapping key "to" already defined at line \d+`, err.Error())
}

// UNTIL COMPILES TO THE GRANT (rpg-project#1080): the number rides on the
// encounter's grant, never inside the status block; a row without it has none.
// Rounds are world rounds: they pass only when someone acts or waits (Wait is
// rpg-project#1079).
func TestDungeonspec_UntilCompilesToTheGrant(t *testing.T) {
	grantOf := func(t *testing.T, row string) *encounter.StatusGrant {
		t.Helper()
		c := loadSource(t, vaultWithAStatus(t, vaultApply, row))
		for _, o := range monsterNamed(t, c, "captain").Options {
			for _, g := range o.Grants {
				if g.Consequence.ApplyStatus != nil {
					return g.Consequence.ApplyStatus
				}
			}
		}
		require.FailNow(t, "the captain's line gives no status")
		return nil
	}
	timed := grantOf(t, "                apply_status: { status: rested, to: speaker, until: { rounds: 3 } }\n")
	require.NotNil(t, timed.Until)
	require.Equal(t, 3, timed.Until.Rounds)
	require.NotContains(t, string(timed.Status), "until", "the status block stays opaque to the number")
	require.Nil(t, grantOf(t, vaultApply).Until)
}

// UNTIL ROUND-TRIPS THROUGH YAML: a studio save writes `until: { rounds: N }`
// back, and a status with none writes none.
func TestDungeonspec_UntilRoundTripsThroughYAML(t *testing.T) {
	var spec dungeonspec.ApplyStatusSpec
	require.NoError(t, yaml.Unmarshal([]byte("{ status: rested, to: speaker, until: { rounds: 3 } }"), &spec))
	require.NotNil(t, spec.Until)
	require.Equal(t, 3, spec.Until.Rounds)
	out, err := yaml.Marshal(spec)
	require.NoError(t, err)
	require.Contains(t, string(out), "until:")
	var again dungeonspec.ApplyStatusSpec
	require.NoError(t, yaml.Unmarshal(out, &again))
	require.Equal(t, spec.Status, again.Status)
	require.Equal(t, spec.To, again.To)
	require.NotNil(t, again.Until)
	require.Equal(t, 3, again.Until.Rounds)

	var bare dungeonspec.ApplyStatusSpec
	require.NoError(t, yaml.Unmarshal([]byte("{ status: rested, to: speaker }"), &bare))
	out, err = yaml.Marshal(bare)
	require.NoError(t, err)
	require.NotContains(t, string(out), "until")
}

// A STATUS THAT HOLDS NOTHING (rpg-project#989): written with `name` and
// `when_given` only. It is judged by its shape here, and carried in the
// author's words; what stands inside `when_given` is the rules' to judge.
const (
	marchApply  = "                apply_status: { status: marched-to-the-cells, to: speaker }\n"
	marchStatus = "statuses:\n  marched-to-the-cells:\n    name: Marched to the cells\n    when_given:\n" +
		"      - fade_out\n      - words: The guards march you to the cells.\n      - rounds: 5\n" +
		"      - relocate: region-cells\n      - fade_in\n"
)

// vaultWithAMarch is the tomb vault whose captain gives the march, with the
// march's status replaced by statusBlock when that is not empty.
func vaultWithAMarch(t *testing.T, statusBlock string) string {
	t.Helper()
	source := vaultWithAStatus(t, vaultApply, marchApply)
	if statusBlock == "" {
		statusBlock = marchStatus
	}
	require.Equal(t, 1, strings.Count(source, vaultStatus))
	return strings.Replace(source, vaultStatus, statusBlock, 1)
}

func TestDungeonspec_AStatusThatIsOnlyWhatItDoesWhenGivenIsAcceptedAndCarried(t *testing.T) {
	c := loadSource(t, vaultWithAMarch(t, ""))
	var grants []encounter.RowGrant
	for _, o := range monsterNamed(t, c, "captain").Options {
		grants = append(grants, o.Grants...)
	}
	var carried int
	for _, g := range grants {
		if g.Consequence.ApplyStatus == nil {
			continue
		}
		carried++
		require.Equal(t, "marched-to-the-cells", g.Consequence.ApplyStatus.ID)
		require.JSONEq(t, `{"name":"Marched to the cells","when_given":["fade_out",{"words":"The guards march you to the cells."},`+
			`{"rounds":5},{"relocate":"region-cells"},"fade_in"]}`, string(g.Consequence.ApplyStatus.Status), "the author's words")
		var block struct {
			WhenGiven []any `json:"when_given"`
		}
		require.NoError(t, json.Unmarshal(g.Consequence.ApplyStatus.Status, &block))
		require.Equal(t, "fade_out", block.WhenGiven[0], "a bare word is carried as the string it is")
		require.Equal(t, "fade_in", block.WhenGiven[len(block.WhenGiven)-1])
	}
	require.Equal(t, 1, carried, "the march is carried by the row that gives it")
}

func TestDungeonspec_AStatusWithNoChangesIsRefusedWhereItIsWrong(t *testing.T) {
	const (
		noEnd       = "a status that changes nothing needs an end: write maintenance, what ends it"
		noMaint     = "a status with no changes holds nothing, so nothing ends it: remove maintenance"
		noAgain     = "a status with no changes holds nothing, so every giving does its when_given: remove again"
		whenGivenIs = "when_given, when written, is a non-empty list: what the status does once, when it is first given"
	)
	head := "statuses:\n  marched-to-the-cells:\n    name: Marched to the cells\n"
	march := "    when_given:\n      - fade_out\n"
	maint := "    maintenance:\n      - ends_on: rest\n"
	again := "    again: refused\n"
	at := "statuses.marched-to-the-cells."
	for name, tc := range map[string]struct {
		status string
		want   []dungeonspec.FieldError
		never  []string
	}{
		"neither, and nothing else written: the mark needs an end": {
			head,
			[]dungeonspec.FieldError{{Path: at + "maintenance", Message: noEnd}}, []string{at + "changes"}},
		"when_given with maintenance": {
			head + march + maint,
			[]dungeonspec.FieldError{{Path: at + "maintenance", Message: noMaint}}, []string{at + "changes"}},
		"when_given with again": {
			head + march + again,
			[]dungeonspec.FieldError{{Path: at + "again", Message: noAgain}}, []string{at + "changes"}},
		"when_given with both": {
			head + march + maint + again,
			[]dungeonspec.FieldError{{Path: at + "maintenance", Message: noMaint}, {Path: at + "again", Message: noAgain}},
			[]string{at + "changes"}},
		"an empty when_given": {
			head + "    when_given: []\n",
			[]dungeonspec.FieldError{{Path: at + "when_given", Message: whenGivenIs}}, nil},
		"when_given a mapping": {
			head + "    when_given: { heal: 2 }\n",
			[]dungeonspec.FieldError{{Path: at + "when_given", Message: whenGivenIs}}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			errs := refusals(t, vaultWithAMarch(t, tc.status))
			for _, w := range tc.want {
				require.Contains(t, errs, w, "the author is told this, here")
			}
			for _, e := range errs {
				if strings.HasPrefix(e.Path, "statuses.") {
					require.Contains(t, tc.want, e, "nothing else is said of the status")
				}
				require.NotContains(t, tc.never, e.Path)
			}
		})
	}
}

func TestTheContentHashNamesWhatAStatusThatHoldsNothingDoes(t *testing.T) {
	t.Parallel()
	source := vaultWithAMarch(t, "")
	h := contentHashOf(t, source)
	require.Equal(t, h, contentHashOf(t, source), "two compiles of one file")
	require.NotEqual(t, h, contentHashOf(t, hashEdited(t, source, "The guards march you", "The guards drag you")), "its words")
	require.NotEqual(t, h, contentHashOf(t, hashEdited(t, source, "      - fade_out\n", "")), "a bare word removed")
	require.NotEqual(t, h, contentHashOf(t, hashEdited(t, source, "      - fade_in\n", "")), "the other bare word removed")
}
