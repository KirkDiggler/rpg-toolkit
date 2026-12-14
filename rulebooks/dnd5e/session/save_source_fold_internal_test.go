// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func saveEntry(f *ActFoldSuite, act, ability string, dc int, source SpellRef) record.Entry {
	return f.beat(act, map[string]any{
		"beat": encounter.BeatSaved, "saver": "alice", "ability": ability,
		"roll": 1, "total": 3, "dc": dc, "succeeded": false, "source": source,
	})
}

func saveFoldRows(acts []Act) []string {
	out := make([]string, 0, len(acts))
	for _, row := range acts {
		switch body := row.Body.(type) {
		case CastAct:
			var targets, results []string
			for _, target := range body.Targets {
				targets = append(targets, target.ID)
			}
			for _, result := range body.Results {
				results = append(results, result.Target.ID+":"+result.Ability)
			}
			out = append(out, fmt.Sprintf("cast %q %q targets:%v results:%v", body.By.ID, body.Spell.Ref, targets, results))
		case WalkAct:
			out = append(out, fmt.Sprintf("walk %v", path(body)))
		case AttackAct:
			out = append(out, fmt.Sprintf("%s %s->%s", row.Family, body.By.ID, body.To.ID))
		case SaveResult:
			out = append(out, fmt.Sprintf("save %s %s %s", body.Saver.ID, body.Ability, body.Source.Name))
		default:
			out = append(out, fmt.Sprintf("%T: %s", body, row.Undecoded))
		}
	}
	return out
}

func TestRuleOneForeignSourceDoesNotJoinOpenCast(t *testing.T) {
	f := new(ActFoldSuite)
	f.SetT(t)
	const tag = "cast:01HZZZZZZZZZZZZZZZZZZZCAST"
	flame := SpellRef{Ref: "dnd5e:spells:sacred-flame", Name: "Sacred Flame"}
	dazed := SpellRef{Name: "Dazed"}
	entries := []record.Entry{
		f.beat(tag, map[string]any{"beat": encounter.BeatCast, "actor": "bob", "spell": flame, "targets": []string{"alice"}}),
		saveEntry(f, tag, "dex", 13, flame),
		saveEntry(f, tag, "con", 10, dazed),
	}
	require.Equal(t, []string{
		`cast "bob" "dnd5e:spells:sacred-flame" targets:[alice] results:[alice:dex]`, "save alice con Dazed",
	}, saveFoldRows(foldActs("sess", "alice", ownStory(entries))))
}

// poseCastWindow lands a save rolled for an earlier target while another
// target's save is paused. On resume finishCast writes the cast header and
// its own saved beats under the same act; the earlier status roll is not a
// cast header to continue from.
func TestRuleTwoPausedCastKeepsItsHeader(t *testing.T) {
	f := new(ActFoldSuite)
	f.SetT(t)
	const tag = "cast:01HZZZZZZZZZZZZZZZZZZZCAST"
	thunder := SpellRef{Ref: "dnd5e:spells:thunderwave", Name: "Thunderwave"}
	entries := []record.Entry{
		saveEntry(f, tag, "con", 10, SpellRef{Ref: "site:statuses:dazed", Name: "Dazed"}),
		f.beat(tag, map[string]any{"beat": encounter.BeatCast, "actor": "bob", "spell": thunder, "targets": []string{"alice", "carol"}}),
		saveEntry(f, tag, "con", 13, thunder),
	}
	require.Equal(t, []string{
		"save alice con Dazed", `cast "bob" "dnd5e:spells:thunderwave" targets:[alice carol] results:[alice:con]`,
	}, saveFoldRows(foldActs("sess", "alice", ownStory(entries))))
}

// Encounter.Move records steps under its move act. The mover's stepRecord
// records the opportunity attack, land tells the follow-up save, and the
// resumed encounter move records the next step under the original move ID.
func TestRuleTwoResumedWalkKeepsItsOrigin(t *testing.T) {
	f := new(ActFoldSuite)
	f.SetT(t)
	const tag = "move:01HZZZZZZZZZZZZZZZZZZZWALK"
	entries := []record.Entry{
		f.step(tag, "alice", cell(0, 0)),
		f.step(tag, "alice", cell(1, 0)),
		f.beat(tag, map[string]any{
			"beat": encounter.OutcomeStruck, "actor": "bob", "targets": []string{"alice"},
			"roll": 15, "total": 20, "against": 12,
			"reaction": map[string]string{"ref": "dnd5e:conditions:opportunity_attack", "name": "Opportunity Attack"},
		}),
		saveEntry(f, tag, "con", 10, SpellRef{Ref: "site:statuses:dazed", Name: "Dazed"}),
		f.step(tag, "alice", cell(2, 0)),
	}
	require.Equal(t, []string{
		fmt.Sprintf("walk %v", []spatial.Position{cell(0, 0), cell(1, 0)}),
		"reaction bob->alice", "save alice con Dazed",
		fmt.Sprintf("walk %v", []spatial.Position{cell(1, 0), cell(2, 0)}),
	}, saveFoldRows(foldActs("sess", "alice", ownStory(entries))))
}
