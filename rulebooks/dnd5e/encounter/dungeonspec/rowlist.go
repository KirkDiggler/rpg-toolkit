// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// rowlist.go is A LIST STATES ITS SENDER (rpg-project#851, ruling 25): a list
// of rows is written bare, which is the world's, or
//
//	<name>: { from: <sender>, rows: [ ... ] }
//
// which holds that sender's answers. In a row of a stated list every key that
// is not a shared row key is handed to the sender's own Decode at compile
// (this dialect knows no sender's words); the shared keys are the row's
// own: its weight, its `when` and the bundle it uses (`use`, `with`, `as`).
// A line a row says, how loudly and an activity are NOT shared: a landing
// returns only the sender's answer, so a line would never be spoken. They go to
// the sender with the rest, which owns them or refuses them by reason.

// RowList is one authored list of rows: the sequence of a bare list, or the
// rows of a list that states its sender. A bare list decodes exactly as a
// plain []AnswerSpec: every row's own unmarshaler keeps its own refusals.
type RowList []AnswerSpec

// StatedRow says whose words a row of a stated list is in, and what keys the
// sender is to decode.
type StatedRow struct {
	// Sender is who the list states.
	Sender string
	// Line is the line of the list's `from`.
	Line int
	// Keys are the row's keys that are not shared row keys, in file order.
	Keys []StatedKey
	// Select is how the list selects its row: "first" (the first row that
	// holds), or "" for the draw by weight, which is what a list that says
	// nothing and one that says `select: roll` both mean. The list's word,
	// carried on each of its rows because a RowList is its rows.
	Select string
}

// StatedKey is one key of a stated row handed to its sender, with its value
// node (and so its line).
type StatedKey struct {
	Name  string
	Value yaml.Node
}

// The keys a stated list takes.
const (
	listFrom   = "from"
	listRows   = "rows"
	listSelect = "select"
)

// sharedRowKeys are the keys of a row that every sender shares: the machine's
// own (a weight, a condition) and the bundle a row uses. Everything else in a
// stated row is the sender's word, a line included.
var sharedRowKeys = []string{"weight", "when", "use", "with", "as"} //nolint:goconst // the row keys, as the dialect writes them

// UnmarshalYAML reads a bare list (a sequence) as it always was, or a list
// that states its sender (a mapping of `from` and `rows`).
func (l *RowList) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		var rows []AnswerSpec
		if err := value.Decode(&rows); err != nil {
			return err
		}
		*l = rows

		return nil
	}

	var sender *yaml.Node
	var rowsNode *yaml.Node
	var selectNode *yaml.Node
	for i := 0; i+1 < len(value.Content); i += 2 {
		switch key := value.Content[i].Value; key {
		case listFrom:
			sender = value.Content[i+1]
		case listRows:
			rowsNode = value.Content[i+1]
		case listSelect:
			// WRITTEN TWICE is refused before this: the YAML reader names the
			// key and both lines ("mapping key \"select\" already defined").
			selectNode = value.Content[i+1]
		default:
			return fmt.Errorf("line %d: field %s not found in type dungeonspec.RowList (a list that states its sender is { from: <sender>, rows: [ … ] }, and may say `select: first`)",
				value.Content[i].Line, key)
		}
	}
	if sender == nil || sender.Kind != yaml.ScalarNode || sender.Value == "" {
		return fmt.Errorf("line %d: a list that states its sender names it: `from: <sender>`", value.Line)
	}
	if rowsNode == nil || rowsNode.Kind != yaml.SequenceNode {
		return fmt.Errorf("line %d: a list that states its sender has its rows: `rows: [ … ]`", value.Line)
	}

	selected, err := selectOf(selectNode)
	if err != nil {
		return err
	}

	rows := make([]AnswerSpec, 0, len(rowsNode.Content))
	for _, rowNode := range rowsNode.Content {
		if rowNode.Kind != yaml.MappingNode {
			return fmt.Errorf("line %d: a row of a list from %s is a mapping", rowNode.Line, sender.Value)
		}
		shared := *rowNode
		shared.Content = nil
		stated := &StatedRow{Sender: sender.Value, Line: sender.Line, Select: selected}
		for i := 0; i+1 < len(rowNode.Content); i += 2 {
			key := rowNode.Content[i].Value
			// THE RETIRED WORD FIRST, whoever owns the list: a sender would
			// refuse `play` in its own words and say nothing of what to write.
			if key == "play" {
				return retiredAt(rowNode.Content[i], playIsRetired)
			}
			// A FIRST LIST NEVER READS A WEIGHT (rpg-project#1717): it takes the
			// first row that holds, so a weight written there would be a number
			// that looks like it matters. Refused where it is written, on its own
			// line. A weight inside a bundle a row uses is the bundle's: a group
			// the list takes is drawn inside by its own rows' weights.
			if key == "weight" && selected == selectFirst {
				return fmt.Errorf("line %d: a `select: first` list takes the first row that holds: a weight is never read there "+
					"(drop the weight, or write `select: roll` to draw by weight)", rowNode.Content[i].Line)
			}
			if slices.Contains(sharedRowKeys, key) {
				shared.Content = append(shared.Content, rowNode.Content[i], rowNode.Content[i+1])

				continue
			}
			stated.Keys = append(stated.Keys, StatedKey{Name: key, Value: *rowNode.Content[i+1]})
		}
		var row AnswerSpec
		if err := row.UnmarshalYAML(&shared); err != nil {
			return err
		}
		row.Line = rowNode.Line
		row.Stated = stated
		rows = append(rows, row)
	}
	*l = rows

	return nil
}

// selectFirst is the one method a list says out loud: `select: first`.
const selectFirst = "first"

// selectOf reads a list's `select`: "" for none or `roll` (the same list, so
// the compiled form gains nothing), "first" for the first row that holds, a
// refusal on its line for anything else. The unknown-method sentence is the
// engine's own ([encounter.SelectMethodRefusal]), so the site and the run say
// one thing.
func selectOf(node *yaml.Node) (string, error) {
	if node == nil {
		return "", nil
	}
	if node.Kind != yaml.ScalarNode {
		return "", fmt.Errorf("line %d: `select` is one word, `roll` or `first`", node.Line)
	}
	switch node.Value {
	case string(behavior.MethodRoll):
		return "", nil
	case selectFirst:
		return selectFirst, nil
	}

	return "", fmt.Errorf("line %d: `select`: %s", node.Line, encounter.SelectMethodRefusal(node.Value))
}
