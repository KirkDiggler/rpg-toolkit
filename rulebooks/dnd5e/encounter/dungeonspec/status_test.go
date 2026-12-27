// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// status_test.go is the authored half of A LINE THAT GIVES A STATUS
// (rpg-project#1024, rpg-project#1932): a site names a status by its id and
// nothing more, the castle's lines compiled, and every refusal the shape has,
// at the author's own path, on the small tomb vault.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// THE CASTLE NAMES ITS STATUSES AND WRITES NONE OF THEIR WORDS
// (rpg-project#1932): the cook's two rewards are grants by id, and the compiled
// site names each status it uses with the paths it names it at.
func TestDungeonspec_TheCastleNamesItsStatuses(t *testing.T) {
	c := loadSource(t, castleSource(t))
	lines := map[string]*encounter.Option{}
	for _, o := range monsterNamed(t, c, "cook").Options {
		lines[o.ID] = &o
	}
	for _, tc := range []struct{ line, status string }{
		// The Keep design's two kitchen rewards (rpg-project#1024).
		{"help", "warmed-up"},
		{"taste", "feasted"},
	} {
		t.Run(tc.line, func(t *testing.T) {
			line := lines[tc.line]
			require.NotNil(t, line, "the cook has the %s line", tc.line)
			require.NotEmpty(t, line.Grants)
			for _, g := range line.Grants {
				require.False(t, g.Failure, "the failure row gives nothing")
				require.NotNil(t, g.Consequence.ApplyStatus)
				require.Equal(t, tc.status, g.Consequence.ApplyStatus.ID)
				require.NotEmpty(t, namedAt(c, tc.status), "the site names it")
			}
		})
	}
	ids := make([]string, 0, len(c.Statuses))
	for _, n := range c.Statuses {
		ids = append(ids, n.ID)
		require.NotEmpty(t, n.At, "%s is named somewhere", n.ID)
	}
	require.Equal(t, []string{"feasted", "held", "marched-to-the-cells", "prayed", "warmed-up"}, ids,
		"the castle's five, in id order, and nothing else")
}

// vaultWithAStatus is the tomb vault with a line on its captain whose answer
// gives a status: the small site the refusals are cut from, rewritten once
// with the fragment given.
func vaultWithAStatus(t *testing.T, old, replacement string) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/world-builder-v4-tomb-vault.yaml")
	require.NoError(t, err)
	source := strings.Replace(string(raw), "      captain: {faction: monsters,  holds: [vault-map] }\n",
		"      captain:\n        faction: monsters\n        holds: [vault-map]\n        options:\n          - id: ask\n            say: Where?\n"+
			"            success:\n              - say: Behind you.\n"+vaultApply, 1)
	require.Equal(t, 1, strings.Count(source, old), "the vault says %q once", old)
	return strings.Replace(source, old, replacement, 1)
}

// receiverWords is how a refusal lists who can receive a status: the table's
// words at `apply_status.to`, each with its label.
const receiverWords = "`speaker`, the speaker, seen or not, or `party_in_sight`, the speaker's party it sees, or " +
	"`spoken_to`, the one the line is said to"

// vaultApply is the captain's row that gives a status, and vaultAsked the
// row's path.
const (
	vaultApply = "                apply_status: { status: rested, to: speaker }\n"
	vaultAsked = "room.room.monsterBindings.captain.options[0].success[0]"
)

// THE ROOT `statuses:` IS REFUSED BY NAME (rpg-project#1932): a status's words
// are the world's, and the refusal says where they go and how a site names one.
func TestDungeonspec_TheRootStatusesIsRefusedByName(t *testing.T) {
	_ = loadSource(t, vaultWithAStatus(t, vaultApply, vaultApply)) // positive first
	source := strings.Replace(vaultWithAStatus(t, vaultApply, vaultApply), "\nroom:\n",
		"\nstatuses:\n  rested:\n    name: Rested\n    maintenance:\n      - ends_on: rest\nroom:\n", 1)
	_, err := dungeonspec.Load([]byte(source))
	require.Error(t, err)
	require.Contains(t, err.Error(), "`statuses` is not a site's: a status's words live once, in the world's list.")
	require.Contains(t, err.Error(), "goes on the giving as `place: <region>`")
}

// untilRoundsSentence is the engine's own sentence for a rounds out of range.
const untilRoundsSentence = "rounds must be a whole number of one or more, at most 1000, such as 3"

func TestDungeonspec_AStatusIsRefusedWhereItIsWrong(t *testing.T) {
	const asked = vaultAsked
	_ = loadSource(t, vaultWithAStatus(t, vaultApply, vaultApply))
	for name, tc := range map[string]struct {
		old, replacement, path, message string
	}{
		"the short form": {vaultApply, "                apply_status: rested\n",
			asked + ".apply_status", "apply_status names who receives it: write apply_status: { status: rested, to: speaker }"},
		"no status": {vaultApply, "                apply_status: { to: speaker }\n",
			asked + ".apply_status.status", "apply_status names the status given: write `status: <id>`, the id of a status of the world's list or the rulebook's"},
		"no receiver": {vaultApply, "                apply_status: { status: rested }\n",
			asked + ".apply_status.to", "apply_status names who receives it: write `to:` as " + receiverWords},
		"an unknown receiver": {vaultApply, "                apply_status: { status: rested, to: the_taken }\n",
			asked + ".apply_status.to", `"the_taken" is not who can receive a status: write ` + "`to:` as " + receiverWords},
		"another key": {vaultApply, "                apply_status: { status: rested, to: speaker, for: ever }\n",
			asked + ".apply_status.for", "apply_status takes `status`, `to`, `until` and `place`, not `for`"},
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
		"a place that is no region, near one": {vaultApply, "                apply_status: { status: rested, to: speaker, place: room-1-regoin }\n",
			asked + ".apply_status.place", `"room-1-regoin" is not a region of this site: the nearest regions are room-1-region`},
		"a place that is no region, near none": {vaultApply, "                apply_status: { status: rested, to: speaker, place: crypt }\n",
			asked + ".apply_status.place", `"crypt" is not a region of this site: its regions are room-1-region`},
		"a blank place": {vaultApply, "                apply_status: { status: rested, to: speaker, place: \"\" }\n",
			asked + ".apply_status.place", "a giving's `place` names the region its holder is set down in: write place: <region>, a region of this site"},
		"a null place": {vaultApply, "                apply_status: { status: rested, to: speaker, place: ~ }\n",
			asked + ".apply_status.place", "a giving's `place` names the region its holder is set down in: write place: <region>, a region of this site"},
		"a list of places": {vaultApply, "                apply_status: { status: rested, to: speaker, place: [room-1-region] }\n",
			asked + ".apply_status.place", "apply_status's `place` is one word, not a list or a mapping"},
		"the general with": {vaultApply, "                apply_status: { status: rested, to: speaker, with: { place: room-1-region } }\n",
			asked + ".apply_status.with", "apply_status takes `status`, `to`, `until` and `place`, not `with`"},
		"a status beside another grant": {vaultApply, vaultApply + "                tells: vault-map\n",
			asked, "a row grants one thing: `give`, `tells`, `relocate`, `apply_status`, `open_area` or `close_area`, not two"},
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

// A NAME NOBODY HAS COMPILES, NAMED (rpg-project#1932): whether the world has
// a status is the host's to check against its list, so the compiler names the
// id at its path and refuses nothing but a blank one.
func TestDungeonspec_AStatusIsNamedNotJudged(t *testing.T) {
	c := loadSource(t, vaultWithAStatus(t, vaultApply, "                apply_status: { status: weary, to: speaker }\n"))
	require.Equal(t, []dungeonspec.NamedStatus{{ID: "weary", At: []string{vaultAsked + ".apply_status.status"},
		Givings: []dungeonspec.StatusGiving{{At: vaultAsked + ".apply_status.status"}}}}, c.Statuses)
}

// EVERY STATUS A ROW NAMES IS ITS GRANT: in a site the grammar accepts, each
// row that names a status compiles to a grant by its id — never to a row with
// no grant — and the site names it at the row.
func TestDungeonspec_ARowNamingAStatusAlwaysCarriesIt(t *testing.T) {
	c := loadSource(t, vaultWithAStatus(t, vaultApply, vaultApply))
	var grants []encounter.RowGrant
	for _, o := range monsterNamed(t, c, "captain").Options {
		grants = append(grants, o.Grants...)
	}
	require.NotEmpty(t, grants, "the row that names the status carries a grant")
	for _, g := range grants {
		require.NotNil(t, g.Consequence.ApplyStatus)
		require.Equal(t, encounter.StatusGrant{ID: "rested", To: "speaker"}, *g.Consequence.ApplyStatus,
			"the grant names the status by id and carries nothing of it")
	}
	require.Equal(t, []dungeonspec.NamedStatus{{ID: "rested", At: []string{vaultAsked + ".apply_status.status"},
		Givings: []dungeonspec.StatusGiving{{At: vaultAsked + ".apply_status.status"}}}}, c.Statuses,
		"the site names the status once, at the row")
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

// A GIVING NAMES THE PLACE ITS STATUS SETS ITS HOLDER DOWN IN
// (rpg-project#1932): the status is the world's and cannot know this site's
// regions, so the row that gives it names one as `place`, checked to be a
// region and carried onto the grant as its `with`, {place: <region>}, unread.
// Whether the status needs a place is the rules', not the compiler's.
const marchApply = "                apply_status: { status: marched-to-the-cells, to: speaker, place: room-1-region }\n"

func TestDungeonspec_AGivingsPlaceCompilesOntoTheGrant(t *testing.T) {
	c := loadSource(t, vaultWithAStatus(t, vaultApply, marchApply))
	var carried int
	for _, o := range monsterNamed(t, c, "captain").Options {
		for _, g := range o.Grants {
			if g.Consequence.ApplyStatus == nil {
				continue
			}
			carried++
			require.Equal(t, encounter.StatusGrant{ID: "marched-to-the-cells", To: "speaker", With: map[string]any{"place": "room-1-region"}},
				*g.Consequence.ApplyStatus)
		}
	}
	require.Equal(t, 1, carried, "the march is carried by the row that gives it")
	bare := loadSource(t, vaultWithAStatus(t, vaultApply, vaultApply))
	require.Nil(t, monsterNamed(t, bare, "captain").Options[0].Grants[0].Consequence.ApplyStatus.With,
		"a row with no place fills nothing, and compiles: whether the status needs one is the rules'")
}

// A PLACE ROUND-TRIPS THROUGH YAML: a studio save writes it back as written,
// and a giving with none writes none.
func TestDungeonspec_APlaceRoundTripsThroughYAML(t *testing.T) {
	var spec dungeonspec.ApplyStatusSpec
	require.NoError(t, yaml.Unmarshal([]byte("{ status: marched, to: speaker, place: region-cells }"), &spec))
	require.Equal(t, "region-cells", spec.Place)
	out, err := yaml.Marshal(spec)
	require.NoError(t, err)
	var again dungeonspec.ApplyStatusSpec
	require.NoError(t, yaml.Unmarshal(out, &again))
	require.Equal(t, "region-cells", again.Place)

	var bare dungeonspec.ApplyStatusSpec
	require.NoError(t, yaml.Unmarshal([]byte("{ status: marched, to: speaker }"), &bare))
	out, err = yaml.Marshal(bare)
	require.NoError(t, err)
	require.NotContains(t, string(out), "place")
}

func TestTheContentHashNamesTheGivingsPlace(t *testing.T) {
	t.Parallel()
	source := vaultWithAStatus(t, vaultApply, marchApply)
	h := contentHashOf(t, source)
	require.Equal(t, h, contentHashOf(t, source), "two compiles of one file")
	require.NotEqual(t, h, contentHashOf(t, hashEdited(t, source, ", place: room-1-region", "")), "no place at all")
}

// THE SITE SAYS WHICH GIVING NAMES NO PLACE (rpg-project#1932): a status
// given twice, once with a place and once without, compiles; its givings
// are the two rows, each with the place it names, so a host can refuse the
// unplaced one at its own path when the status's words relocate. A read of
// the status stays in At and is no giving.
func TestDungeonspec_TheSiteSaysWhichGivingNamesNoPlace(t *testing.T) {
	const twice = marchApply +
		"              - say: And again.\n" +
		"                apply_status: { status: marched-to-the-cells, to: speaker }\n"
	src := vaultWithAStatus(t, vaultApply, twice)
	c := loadSource(t, src)

	const placed, unplaced = vaultAsked + ".apply_status.status", "room.room.monsterBindings.captain.options[0].success[1].apply_status.status"
	require.Equal(t, []dungeonspec.NamedStatus{{
		ID:      "marched-to-the-cells",
		At:      []string{placed, unplaced},
		Givings: []dungeonspec.StatusGiving{{At: placed, Place: "room-1-region"}, {At: unplaced}},
	}}, c.Statuses)

	var unplacedAt []string
	for _, g := range c.Statuses[0].Givings {
		if g.Place == "" {
			unplacedAt = append(unplacedAt, g.At)
		}
	}
	require.Equal(t, []string{unplaced}, unplacedAt, "exactly the giving that names no place")
}

// A READ IS NO GIVING: a status only read (a guard's `status:`) is named in
// At and has no givings.
func TestDungeonspec_AStatusOnlyReadHasNoGivings(t *testing.T) {
	c := loadSource(t, guardSite("", statusGuard("tipsy")))
	require.Len(t, c.Statuses, 1)
	require.NotEmpty(t, c.Statuses[0].At)
	require.Nil(t, c.Statuses[0].Givings)
}
