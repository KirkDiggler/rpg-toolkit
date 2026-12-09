// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// rulebook_condition_status_test.go is A RULEBOOK CONDITION READ AS A STATUS
// (ruling 37 on rpg-project#851, rpg-project#1654): with the rulebook's names
// handed in, the `status:` word in a guard and a row's `status:` read a
// condition as they read a site's own status. The names come in as an INPUT,
// as senders do; with none, every sentence is today's. `drunk` is OUR
// placeholder, not the operator's content.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// ruleNames is a small stand-in for the rulebook's names: id to display name.
var ruleNames = dungeonspec.ConditionNames{"blessed": "Blessed", "prone": "Prone", "faerie_fire": "Faerie Fire"}

// refusalsWith is [refusals] with the rulebook's names handed to Load.
func refusalsWith(t *testing.T, source string, names dungeonspec.ConditionNames) []dungeonspec.FieldError {
	t.Helper()
	_, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(source), Conditions: names})
	if err == nil {
		return nil
	}
	var verr *dungeonspec.ValidationError
	require.ErrorAs(t, err, &verr, "a validation failure, not a decode one: %v", err)
	return verr.Errors
}

const conditionGuardAt = "behaviorDefinitions.moody.recipe.states.ready.transitions[0].when"

func TestAGuardReadsARulebookConditionWhenTheNamesAreGiven(t *testing.T) {
	require.Empty(t, refusalsWith(t, guardSite("", statusGuard("blessed")), ruleNames))
	require.Empty(t, refusalsWith(t, guardSite("", `{ not: `+statusGuard("prone")+` }`), ruleNames))
	// beside a site's own status, each read by its own id.
	require.Empty(t, refusalsWith(t, guardSite(drunkStatuses, `{ any: [`+statusGuard("drunk")+`, `+statusGuard("blessed")+`] }`), ruleNames))
}

func TestARowReadsARulebookConditionWhenTheNamesAreGiven(t *testing.T) {
	site := func(id string) string {
		return statusSite("", `{ time: [ { when: [{ status: `+id+` }], hold: {} } ] }`)
	}
	require.Empty(t, refusalsWith(t, site("prone"), ruleNames))
	require.Empty(t, refusalsWith(t, statusSite(drunkStatuses, `{ time: [ { when: { not: { status: blessed } }, hold: {} } ] }`), ruleNames))
}

func TestWithoutTheNamesARulebookConditionIsRefusedAsToday(t *testing.T) {
	require.Empty(t, refusalsWith(t, guardSite("", statusGuard("blessed")), ruleNames), "positive first: with the names it compiles")
	requireExactDefect(t, refusals(t, guardSite("", statusGuard("blessed"))), conditionGuardAt,
		"`status:blessed` names a status this site does not declare: this site declares no statuses")
	requireExactDefect(t, refusalsWith(t, guardSite("", statusGuard("blessed")), nil), conditionGuardAt,
		"`status:blessed` names a status this site does not declare: this site declares no statuses")
	requireExactDefect(t, refusals(t, statusSite("", `{ time: [ { when: [{ status: prone }], hold: {} } ] }`)),
		"behaviorDefinitions.mood.table.time[0].when", "`status: prone` is not a status of this site: this site declares no statuses (line 1)")
}

func TestApplyStatusStillNamesOnlyTheSitesOwn(t *testing.T) {
	const asked = "room.room.monsterBindings.captain.options[0].success[0]"
	_ = loadSource(t, vaultWithAStatus(t, vaultApply, vaultApply)) // positive first
	source := vaultWithAStatus(t, vaultApply, "                apply_status: { status: blessed, to: speaker }\n")
	requireExactDefect(t, refusalsWith(t, source, ruleNames), asked+".apply_status.status",
		`"blessed" is not a status of this site: the statuses declared are rested`)
}

func TestAMisspeltConditionIsRefusedWithTheNearestNames(t *testing.T) {
	require.Empty(t, refusalsWith(t, guardSite("", statusGuard("blessed")), ruleNames), "positive first")
	requireExactDefect(t, refusalsWith(t, guardSite("", statusGuard("blesed")), ruleNames), conditionGuardAt,
		"`status:blesed` names a status this site does not declare: this site declares no statuses; the nearest conditions of the rules are blessed")
	requireExactDefect(t, refusalsWith(t, guardSite(drunkStatuses, statusGuard("pron")), ruleNames), conditionGuardAt,
		"`status:pron` names a status this site does not declare: the statuses declared are drunk, sober-ish; the nearest conditions of the rules are prone")
	requireExactDefect(t, refusalsWith(t, statusSite("", `{ time: [ { when: [{ status: blesed }], hold: {} } ] }`), ruleNames),
		"behaviorDefinitions.mood.table.time[0].when",
		"`status: blesed` is not a status of this site: this site declares no statuses; the nearest conditions of the rules are blessed (line 1)")
}

func TestASiteStatusWithAConditionsIdIsRefused(t *testing.T) {
	clash := "statuses:\n  blessed:\n    name: Blessed (placeholder)\n    maintenance:\n      - ends_on: rest\n"
	own := "statuses:\n  drunk:\n    name: Drunk (placeholder)\n    maintenance:\n      - ends_on: rest\n"
	require.Empty(t, refusalsWith(t, guardSite(own, statusGuard("drunk")), ruleNames), "positive first: another id compiles")
	require.Empty(t, refusals(t, guardSite(clash, statusGuard("blessed"))), "without the names it compiles as today")
	requireExactDefect(t, refusalsWith(t, guardSite(clash, statusGuard("blessed")), ruleNames), "statuses.blessed",
		"`blessed` is a condition of the rules; a site's own status needs another id")
}

// With the rulebook's names handed in, a site that reads none compiles to the
// same bytes: the castle's pinned content hash and the reference sites'
// compiled goldens. (A green-first guard: the mutant is a clash or a rewrite
// that fires on every status, which moves the castle's hash.)
func TestTheNamesChangeNothingForASiteThatReadsNone(t *testing.T) {
	for _, path := range []string{"testdata/world-builder-v4-castle.yaml", "testdata/reference-tomb.yaml", "testdata/world-builder-v4-tomb-vault.yaml"} {
		src := fileOf(t, path)
		with, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(src), Conditions: ruleNames})
		require.NoError(t, err, path)
		without, err := dungeonspec.Load([]byte(src))
		require.NoError(t, err, path)
		a, err := with.ContentHash()
		require.NoError(t, err)
		b, err := without.ContentHash()
		require.NoError(t, err)
		require.Equal(t, b, a, path)
	}
	h, err := func() (string, error) {
		c, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: []byte(fileOf(t, "testdata/world-builder-v4-castle.yaml")), Conditions: ruleNames})
		if err != nil {
			return "", err
		}
		x, err := c.ContentHash()
		return string(x), err
	}()
	require.NoError(t, err)
	require.Equal(t, castleContentHash, h, "the castle's pinned hash does not move")
}
