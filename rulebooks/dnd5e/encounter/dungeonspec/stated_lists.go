// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// stated_lists.go lowers a list that states its sender
// (`<name>: { from: <sender>, rows: [ … ] }`, rowlist.go): each row's own keys
// go to that sender's Decode, which returns the canonical answer or a refusal
// sentence, and the list is bound to the sender by name
// ([encounter.BoundBehavior.Lists]). This dialect knows no sender's words.

// SendersFor builds the senders a site's lists may state from the game tables
// the site compiled. It is called once per compile, after the tables are
// compiled and before the behaviours are lowered, so a sender can judge a row
// against the seat its creature sits at. nil is the world only.
type SendersFor func(tables []CompiledGameTable) ([]encounter.Sender, error)

// siteSenders is the senders one compile checks lists against. A nil
// *siteSenders is the decode-time check, which has none yet: a stated list's
// shape is judged there and its sender is judged at the compile.
type siteSenders struct {
	set  encounter.SenderSet
	list []encounter.Sender
}

// newSiteSenders registers the senders a factory built, with the world.
func newSiteSenders(list []encounter.Sender) (*siteSenders, error) {
	set, err := encounter.NewSenderSet(&encounter.NewSenderSetInput{Senders: list})
	if err != nil {
		return nil, err
	}

	return &siteSenders{set: set, list: list}, nil
}

// senderList is the senders to hand the encounter's behaviour check; nil for
// the decode-time check.
func (s *siteSenders) senderList() []encounter.Sender {
	if s == nil {
		return nil
	}

	return s.list
}

// loweredTable is a definition's table as the encounter binds it: the rows,
// and which sender each stated list answers to. A bare list is the world's and
// is lowered exactly as before. A stated list is decoded by its sender; at the
// decode-time check (no senders) it is lowered without its answers, which the
// compile supplies.
//
// Errors name the list and the row's line, and say the sender's own sentence.
func loweredTable(on map[string]RowList, senders *siteSenders, o encounter.Orientation) (encounter.Table, map[encounter.AnswerKey]encounter.SenderName, error) {
	if on == nil {
		return nil, nil, nil
	}
	table := tableOf(on, o)
	var lists map[encounter.AnswerKey]encounter.SenderName
	for _, key := range sortedKeys(on) {
		rows := on[key]
		if len(rows) == 0 || rows[0].Stated == nil {
			continue
		}
		name := encounter.SenderName(rows[0].Stated.Sender)
		if lists == nil {
			lists = map[encounter.AnswerKey]encounter.SenderName{}
		}
		lists[encounter.AnswerKey(key)] = name
		if senders == nil {
			continue
		}
		sender, known := senders.set.Of(name)
		if !known {
			return nil, nil, fmt.Errorf("the list %q states the sender %q, which this check was not given: "+
				"a site with a list from a sender loads only where the host passes that sender (LoadWith)", key, name)
		}
		if err := decodeStatedRows(key, rows, table[encounter.AnswerKey(key)], sender, name); err != nil {
			return nil, nil, err
		}
	}

	return table, lists, nil
}

// decodeStatedRows hands each stated row's own keys to its sender, a bundle's
// rows inside a group included, and writes the canonical answer onto the
// compiled row beside it.
func decodeStatedRows(list string, rows []AnswerSpec, compiled []encounter.Answer, sender encounter.Sender, name encounter.SenderName) error {
	for i, row := range rows {
		if row.Use != nil {
			if err := decodeStatedRows(list, row.Rows, compiled[i].Rows, sender, name); err != nil {
				return err
			}

			continue
		}
		if row.Stated == nil {
			continue
		}
		raw, err := statedKeysJSON(row.Stated)
		if err != nil {
			return fmt.Errorf("the list %q row %d (line %d): %w", list, i+1, row.Line, err)
		}
		host, err := sender.Decode(raw)
		if err != nil {
			return fmt.Errorf("the list %q row %d (line %d) is not a word of %s: %w", list, i+1, row.Line, name, err)
		}
		compiled[i].Host = slices.Clone(host)
	}

	return nil
}

// statedKeysJSON is a stated row's own keys as the JSON the sender decodes:
// an object of the keys, values as written, in sorted key order.
func statedKeysJSON(row *StatedRow) ([]byte, error) {
	obj := make(map[string]any, len(row.Keys))
	for i := range row.Keys {
		var value any
		if err := row.Keys[i].Value.Decode(&value); err != nil {
			return nil, fmt.Errorf("`%s`: %w", row.Keys[i].Name, err)
		}
		obj[row.Keys[i].Name] = value
	}

	return json.Marshal(obj)
}
