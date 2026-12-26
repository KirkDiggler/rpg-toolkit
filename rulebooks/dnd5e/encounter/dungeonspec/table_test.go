// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// table_test.go is THE CREATURE'S TABLE ON THE FORM (rpg-project#465): the
// `time` key, the conditions, the words a creature does with time, the
// selectors, and the temperament — each refused in the author's own words when
// it is written somewhere it does not belong.
//
// THE DEFAULT TABLE THE RULEBOOK SHIPS IS COMPILED HERE TOO, through
// [dungeonspec.CompileTable] and therefore through the SAME validator an
// authored dungeon goes through. Two grammars would drift, and the first thing
// to drift would be a refusal the author sees and the rulebook does not.

// thugDefaultTable is the rulebook's default table, VERBATIM as rulebooks/dnd5e
// ships it in monster/table (design §2) — character for character, so this
// module's validator is pinned against the real thing rather than a paraphrase
// of it. A paraphrase is the one fixture that can pass while the table it
// stands for is refused, which is the whole failure this test exists to catch.
//
// ONE GENERIC TABLE stands behind every monster kind this slice ships, so this
// is equally what the rulebook answers for a goblin or a skeleton. The name
// keeps the kind it was first written for.
const thugDefaultTable = `time:
  - { when: { fled: { within: 3 } },     away: actor,      weight: 3 }
  - { when: { attacked: { within: 3 } }, attack: attacker, weight: 3 }
  - { when: { enemy: reach },            attack: enemy }
  - { when: { enemy: seen },             toward: enemy }
  - { when: { enemy: remembered },       toward: enemy }
  - { when: { enemy: none },             hold: {} }
`

// TestTheRulebooksDefaultTableCompiles is layer one of three: a monster kind's
// own orders, shipped as content, read by the same decoder and judged by the
// same validator as anything an author writes.
func TestTheRulebooksDefaultTableCompiles(t *testing.T) {
	table, err := dungeonspec.CompileTable(thugDefaultTable)
	require.NoError(t, err)

	entries := table[encounter.AnswerTime]
	require.Len(t, entries, 6, "six rows, in the order the rulebook wrote them")

	require.Equal(t, 3, entries[0].Weight, "the run is weighted as heavily as the retaliation")
	require.Equal(t, "fled", entries[0].When[0].Deed,
		"the author's own past tense: a condition is written from the creature's side")
	require.Equal(t, encounter.DeedFled, encounter.DeedVerbFor(entries[0].When[0].Deed),
		"and it names the deed the store files under")
	require.Equal(t, 3, entries[0].When[0].Within, "three rounds of running, in the author's sight")
	require.Equal(t, encounter.SelectorActor, entries[0].Away.Word,
		"away from whoever made it run: `flee: {}` lands the deed and THIS row does the walking")

	require.Equal(t, 3, entries[1].Weight, "the retaliation is the other heavy one")
	require.Equal(t, "attacked", entries[1].When[0].Deed,
		"the author's own past tense, again")
	require.Equal(t, encounter.DeedAttack, encounter.DeedVerbFor(entries[1].When[0].Deed),
		"and it names the deed the store files under")
	require.Equal(t, 3, entries[1].When[0].Within, "the preset's patience, moved into the author's sight")
	require.Equal(t, encounter.SelectorAttacker, entries[1].Attack.Word)

	require.Equal(t, 1, entries[2].Weight, "an omitted weight compiles to 1 here, once")
	require.Equal(t, encounter.EnemyReach, entries[2].When[0].Enemy)
	require.Equal(t, encounter.SelectorEnemy, entries[2].Attack.Word,
		"the swing is under `reach`, which is the band that can land it")

	require.Equal(t, encounter.EnemySeen, entries[3].When[0].Enemy)
	require.Equal(t, encounter.SelectorEnemy, entries[3].Toward.Word,
		"and `seen` — in sight, out of reach — is where it CLOSES, which the default could not do before")

	require.Equal(t, encounter.EnemyRemembered, entries[4].When[0].Enemy)
	require.Equal(t, encounter.SelectorEnemy, entries[4].Toward.Word)

	require.True(t, entries[5].Hold, "and a way out, so a thug with nothing to do stands there")
	require.Equal(t, encounter.EnemyNone, entries[5].When[0].Enemy,
		"CONDITIONAL, not standing: an unconditional hold is eligible on every roll, so it competes with the swing and a thug in reach stands there half its turns")
}

// TestADefaultTableCannotNameACell: a kind's table belongs to every creature
// of that kind, on every map. There is no floor to check a cell against, so
// `toward: { at: … }` is an authored dungeon's word and refused here.
func TestADefaultTableCannotNameACell(t *testing.T) {
	_, err := dungeonspec.CompileTable(`
time:
  - { toward: { at: [3, 4] } }
`)
	require.Error(t, err)
	require.ErrorIs(t, err, dungeonspec.ErrBadSpec)
	require.Contains(t, err.Error(), "belongs to a kind and not to a map")
}

// TestADefaultTableCannotNameARoute: a patrol route is cells, and a kind's
// table has no map for them to be on — the cell refusal's own reason.
func TestADefaultTableCannotNameARoute(t *testing.T) {
	_, err := dungeonspec.CompileTable(`
time:
  - { toward: { path: [[3, 4], [5, 4]] } }
`)
	require.Error(t, err)
	require.ErrorIs(t, err, dungeonspec.ErrBadSpec)
	require.Contains(t, err.Error(), "cannot name a cell or a route")
}

// TestADefaultTableNamesNoStatus (rpg-project#1932): a status is named only
// in a version 5 site, whose host checks it against the world's list; a
// kind's table has no host to check it, so a `status:` there is refused.
func TestADefaultTableNamesNoStatus(t *testing.T) {
	_, err := dungeonspec.CompileTable(`
time:
  - { hold: {} }
`)
	require.NoError(t, err, "positive first: the same table without the status compiles")
	_, err = dungeonspec.CompileTable(`
time:
  - { when: { status: drunk }, hold: {} }
`)
	require.ErrorIs(t, err, dungeonspec.ErrBadSpec)
	require.Contains(t, err.Error(), "`status: drunk`: a status is named only in a site of version 5, whose host checks it against the world's list")
}

// TestADefaultTableIsJudgedByTheSameValidator: the point of exporting the
// compiler is that a rulebook's mistake reads exactly like an author's.
func TestADefaultTableIsJudgedByTheSameValidator(t *testing.T) {
	_, err := dungeonspec.CompileTable(`
time:
  - { flee: {} }
`)
	require.Error(t, err)
	require.Contains(t, err.Error(), "answers a social verdict")
}

// --- the grammar on a real dungeon -------------------------------------------

// withPlacement rewrites the heirloom tomb's captain line, which is the one
// monster placement these scenes need to edit. One edit per scene, so a defect
// names exactly one mistake.
func withPlacement(t *testing.T, line string) string {
	t.Helper()
	source := heirloomSource(t)
	const captain = `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map] }`
	require.Contains(t, source, captain, "the fixture still has the line these scenes edit")

	return strings.Replace(source, captain, line, 1)
}

// TestATimeTableOnAPlacementCompiles is the whole new grammar in one
// placement: a condition on a deed, a condition on what is in sight, an
// authored cell to walk to, a run from the actor of a deed, and a way out.
func TestATimeTableOnAPlacementCompiles(t *testing.T) {
	source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], temper: coward,
      on: { time: [
        { when: { attacked: { within: 3 } }, attack: attacker, weight: 3 },
        { when: { enemy: seen }, attack: enemy },
        { when: { enemy: remembered }, toward: enemy },
        { when: { enemy: none }, toward: { at: [23, 3] } },
        { when: { fled: { within: 2 } }, away: actor, weight: 5 },
        { hold: {} },
      ] } }`)

	require.Empty(t, defectsIn(t, source), "every word of the new grammar, on one placement")

	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	var captain dungeonspec.MonsterPlacement
	for _, m := range compiled.Monsters {
		if m.ID == "captain" {
			captain = m
		}
	}
	require.Len(t, captain.Table[encounter.AnswerTime], 6)
	require.Equal(t, "coward", captain.Temper.Word, "the author named this creature's nerve, so nothing is dealt")
	require.Empty(t, captain.Temper.Mix)
	require.NotNil(t, captain.Table[encounter.AnswerTime][3].Toward.At,
		"and the authored cell reached the host as a dungeon-absolute position")
}

// TestEveryMisplacedWordIsRefusedByName is the legality table, per key. An
// author who writes a word under the wrong trigger has said something real and
// gets told where it belongs, not that it does not exist.
func TestEveryMisplacedWordIsRefusedByName(t *testing.T) {
	for _, tc := range []struct {
		name string
		on   string
		path string
		says []string
	}{
		{
			name: "a flee under time",
			on:   `on: { time: [ { flee: {} } ] }`,
			path: "place[18].on.time[0].flee",
			says: []string{"answers a social verdict"},
		},
		{
			name: "a hold under an option's verdict",
			on:   `options: [ { id: hi, say: "Hi.", check: [{ ability: persuasion, dc: 10 }], success: [ { hold: {} } ] } ]`,
			path: "place[18].options[0].success[0].hold",
			says: []string{"what a creature does with time"},
		},
		{
			name: "an attack under an option's verdict",
			on:   `options: [ { id: hi, say: "Hi.", check: [{ ability: persuasion, dc: 10 }], failure: [ { attack: enemy } ] } ]`,
			path: "place[18].options[0].failure[0].attack",
			says: []string{"what a creature does with time"},
		},
		{
			name: "a condition under an option's verdict",
			on:   `options: [ { id: hi, say: "Hi.", check: [{ ability: persuasion, dc: 10 }], success: [ { say: "hah", when: { enemy: seen } } ] } ]`,
			path: "place[18].options[0].success[0].when",
			says: []string{"already the condition"},
		},
		{
			name: "a retired social key",
			on:   `on: { intimidated: [ { say: "Fine." } ] }`,
			path: "place[18].on.intimidated",
			says: []string{"`intimidated` is no longer a table key: author an option"},
		},
		{
			name: "a cell on a word that acts on a creature",
			on:   `on: { time: [ { attack: { at: [23, 3] } } ] }`,
			path: "place[18].on.time[0].attack",
			says: []string{"somewhere to walk toward"},
		},
		{
			name: "`actor` with no deed to have been the actor of",
			on:   `on: { time: [ { when: { enemy: seen }, away: actor } ] }`,
			path: "place[18].on.time[0].away",
			says: []string{"this entry names no deed"},
		},
		{
			name: "a cell that is not floor",
			on:   `on: { time: [ { toward: { at: [99, 99] } } ] }`,
			path: "place[18].on.time[0].toward.at",
			says: []string{"which is not floor"},
		},
		{
			name: "a temperament this build does not ship",
			on:   `temper: brave`,
			path: "place[18].temper",
			says: []string{"not a temperament this build ships", "soldier, coward, aggressive"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], `+tc.on+` }`)
			requireDefect(t, defectsIn(t, source), append([]string{tc.path}, tc.says...)...)
		})
	}
}

// TestEveryMalformedConditionIsRefusedAtItsOwnLine: a `when` is refused by the
// decoder, which knows the line the author wrote it on.
func TestEveryMalformedConditionIsRefusedAtItsOwnLine(t *testing.T) {
	for _, tc := range []struct {
		name string
		when string
		says string
	}{
		{name: "two conditions in one", when: `{ enemy: seen, attacked: { within: 3 } }`, says: "one condition, and this names 2"},
		{name: "an enemy word nobody reads", when: `{ enemy: nearby }`, says: "not a condition this build reads"},
		{name: "and the refusal lists the five bands", when: `{ enemy: nearby }`, says: "reach, seen, remembered, lost, none"},
		{name: "a deed nobody holds", when: `{ insulted: { within: 3 } }`, says: "not a deed this build knows"},
		{name: "a span counted from zero", when: `{ attacked: { within: 0 } }`, says: "counted from 1"},
		{name: "a deed with no span", when: `{ attacked: {} }`, says: "names no span"},
		// THE SCOPE (rpg-toolkit#1883). `on:` and `as:` name whose deed the
		// condition is about, and each takes exactly one word.
		{name: "an `on` scope nobody reads", when: `{ attacked: { within: 3, on: friend } }`, says: "not a scope this build reads"},
		{name: "an `as` scope nobody reads", when: `{ attacked: { within: 3, as: target } }`, says: "not a scope this build reads"},
		{name: "both scopes at once", when: `{ attacked: { within: 3, on: ally, as: actor } }`, says: "asks one thing"},
		// A CONDITION THAT CAN NEVER BE TRUE (rpg-project#987): `fled` is held
		// only by the creature that ran, whose flight it is.
		{name: "fled asked of an ally", when: `{ fled: { within: 3, on: ally } }`,
			says: "`fled` is held only by the creature it was done to, so `on: ally` can never be true"},
		{name: "fled asked of its doer", when: `{ fled: { within: 3, as: actor } }`,
			says: "`fled` is held only by the creature it was done to, never by the one who did it, so `as: actor` can never be true"},
		// A TYPO'D KEY, not a typo'd value (rpg-toolkit#1890 thread 3).
		// `body.Decode` is not strict inside a custom unmarshaler, so before
		// this the key was silently DROPPED and the condition quietly became
		// the self reading — a morale row authored for `on: ally` firing for
		// the wrong wound and never for its own. Refused by hand, the shape
		// [PredicateSpec.UnmarshalYAML] already uses.
		{name: "a scope key nobody reads", when: `{ attacked: { within: 3, no: ally } }`, says: `"no" is not a key this build reads`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], on: { time: [ { when: `+tc.when+`, hold: {} } ] } }`)
			_, err := dungeonspec.Decode([]byte(source))
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.says)
			// WHERE it says the defect depends on who refused it, and both
			// are the package's own voice: a refusal written BY HAND in this
			// dialect names the line (yaml.v3's shape, which the unknown-key
			// walk then rewrites), while an unknown KEY is rewritten to the
			// author's own PATH by that walk. Asserting one form for every
			// case would either lose the address or demand the wrong one.
			if tc.says == `"no" is not a key this build reads` {
				require.Contains(t, err.Error(), "when.attacked.no", "an unknown key is addressed by path")
			} else {
				require.Contains(t, err.Error(), "line ", "and it says which line")
			}
		})
	}
}

// TestAScopeCompilesOntoTheCondition: `on: ally` and `as: actor` are carried
// from the file onto the compiled condition, and omitting the scope compiles
// to the self reading — which is what keeps every document written before
// scopes existed meaning exactly what it meant (rpg-toolkit#1883).
func TestAScopeCompilesOntoTheCondition(t *testing.T) {
	for _, tc := range []struct {
		name  string
		body  string
		scope encounter.DeedScope
	}{
		{name: "no scope is the creature itself", body: `{ within: 3 }`, scope: encounter.ScopeSelf},
		{name: "on: ally", body: `{ within: 3, on: ally }`, scope: encounter.ScopeAlly},
		{name: "as: actor", body: `{ within: 3, as: actor }`, scope: encounter.ScopeActor},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], on: { time: [ { when: { attacked: `+tc.body+` }, hold: {} } ] } }`)
			spec, err := dungeonspec.Decode([]byte(source))
			require.NoError(t, err)

			// BY ID, not by index: the fixture has more than one placement
			// and this test is about the captain's own table.
			var captain *dungeonspec.PlaceSpec
			for i := range spec.Place {
				if spec.Place[i].ID == "captain" {
					captain = &spec.Place[i]
				}
			}
			require.NotNil(t, captain, "the fixture still places the captain")

			entries := captain.On[string(encounter.AnswerTime)]
			require.Len(t, entries, 1, "the placement authored one time entry")
			require.NotNil(t, entries[0].When, "the condition compiled")
			require.Equal(t, tc.scope, entries[0].When[0].Scope)
		})
	}
}

// TestPatrolIsRefusedByNameWithWhereItWent: `patrol` was a word the design
// NAMED before it was built, and what was built is a route on `toward`
// (rpg-project#569 R7). Refusing it as an unknown field would tell an author
// it never existed; refusing it as "not built yet" would now be false. The
// sentence says what to write.
func TestPatrolIsRefusedByNameWithWhereItWent(t *testing.T) {
	source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], on: { time: [ { patrol: {} } ] } }`)

	_, err := dungeonspec.Decode([]byte(source))
	require.Error(t, err)
	require.Contains(t, err.Error(),
		"`patrol` is not a word: a patrol is a route, write toward: { path: [[col, row], …] }",
		"the word that was named is refused with what was built instead (rpg-project#569 R7)")
}

// TestASelectorOutsideTheSealedThreeIsRefused: the vocabulary grows one word
// per use case, and an author finds out on the form.
func TestASelectorOutsideTheSealedThreeIsRefused(t *testing.T) {
	source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], on: { time: [ { attack: weakest } ] } }`)

	_, err := dungeonspec.Decode([]byte(source))
	require.Error(t, err)
	require.Contains(t, err.Error(), "not a selector this build resolves")
	require.Contains(t, err.Error(), "enemy, attacker, actor")
}

// --- the layers ---------------------------------------------------------------

// TestAFactionsOrdersAreInheritedAndAPlacementsKeyReplacesThem is design §1,
// on the form: layer two under layer three, nearest key wholesale.
func TestAFactionsOrdersAreInheritedAndAPlacementsKeyReplacesThem(t *testing.T) {
	source := heirloomSource(t)
	source = strings.Replace(source, "\nplace:\n", `
factions:
  - id: bandits
    temper: { coward: 1, soldier: 2 }
    on:
      time:
        - { when: { enemy: none }, toward: { at: [3, 3] } }
        - { hold: {} }

place:
`, 1)
	source = withPlacementIn(t, source, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], faction: bandits,
      on: { time: [ { hold: {} } ] } }`)
	// A second member of the same faction, writing nothing of its own.
	source = strings.Replace(source,
		`  - { ref: "dnd5e:monsters:skeleton", at: [11,3], targeting: lowest-health }`,
		`  - { id: follower, ref: "dnd5e:monsters:skeleton", at: [11,3], targeting: lowest-health, faction: bandits }`, 1)

	require.Empty(t, defectsIn(t, source))

	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)

	byID := map[string]dungeonspec.MonsterPlacement{}
	for _, m := range compiled.Monsters {
		byID[m.ID] = m
	}

	follower := byID["follower"]
	require.Len(t, follower.Table[encounter.AnswerTime], 2, "it wrote nothing, so the faction's orders are its orders")
	require.Equal(t, map[string]int{"coward": 1, "soldier": 2}, follower.Temper.Mix,
		"and the faction's mix comes with them, for the composition to deal at the door")

	captain := byID["captain"]
	require.Len(t, captain.Table[encounter.AnswerTime], 1,
		"its own `time` key replaced the faction's wholesale — the entries under it are gone, visibly")
	require.True(t, captain.Table[encounter.AnswerTime][0].Hold)
}

// TestAPlacementsOwnTemperWinsAndTheMixIsNotDealtForIt: an author who named
// this creature's nerve has already answered the question the mix exists to
// ask (design §3).
func TestAPlacementsOwnTemperWinsAndTheMixIsNotDealtForIt(t *testing.T) {
	source := heirloomSource(t)
	source = strings.Replace(source, "\nplace:\n", `
factions:
  - id: bandits
    temper: { coward: 1, soldier: 2 }

place:
`, 1)
	source = withPlacementIn(t, source, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], faction: bandits, temper: aggressive }`)

	require.Empty(t, defectsIn(t, source))

	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	for _, m := range compiled.Monsters {
		if m.ID != "captain" {
			continue
		}
		require.Equal(t, "aggressive", m.Temper.Word)
		require.Empty(t, m.Temper.Mix, "and nothing is left for a die to decide")
	}
}

// withPlacementIn is withPlacement against a source a scene has already
// edited, so two edits can compose.
func withPlacementIn(t *testing.T, source, line string) string {
	t.Helper()
	const captain = `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map] }`
	require.Contains(t, source, captain)

	return strings.Replace(source, captain, line, 1)
}

// TestADeedACreatureCanHoldIsAccepted: every `when` deed word in every scope
// a creature can hold it in loads, `intimidated` and `persuaded` as the
// actor included: a creature that runs a table can say a line too
// (deedways_test.go in the encounter drives it).
func TestADeedACreatureCanHoldIsAccepted(t *testing.T) {
	for _, word := range encounter.WhenDeeds {
		for _, scope := range []string{"", ", on: ally", ", as: actor"} {
			if word == "fled" && scope != "" {
				continue
			}
			source := withPlacement(t, `  - { id: captain, ref: "dnd5e:monsters:skeleton-captain", at: [23,5], targeting: closest,
      holds: [vault-map], on: { time: [ { when: { `+word+`: { within: 3`+scope+` } }, hold: {} } ] } }`)
			_, err := dungeonspec.Decode([]byte(source))
			require.NoError(t, err, "%s%s", word, scope)
		}
	}
}
