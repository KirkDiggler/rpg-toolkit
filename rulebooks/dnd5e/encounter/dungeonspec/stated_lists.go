// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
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

// naming is how a state's entering beats are judged to name someone: at decode
// (nil) the senders are not built and a beat that is no world beat is left to
// the compile; after the compile builds them, a sender's naming moment names.
func (s *siteSenders) naming() beatNaming {
	if s == nil {
		return beatNaming{}
	}

	return beatNaming{known: true, senders: s.list}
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
// It also says how each stated list selects: only a list that says
// `select: first` is named, so a site that never says it lowers exactly as it
// always did.
func loweredTable(on map[string]RowList, senders *siteSenders, o encounter.Orientation) (encounter.Table, map[encounter.AnswerKey]encounter.SenderName, map[encounter.AnswerKey]behavior.Method, error) {
	if on == nil {
		return nil, nil, nil, nil
	}
	table := tableOf(on, o)
	var selects map[encounter.AnswerKey]behavior.Method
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
		if rows[0].Stated.Select == selectFirst {
			if selects == nil {
				selects = map[encounter.AnswerKey]behavior.Method{}
			}
			selects[encounter.AnswerKey(key)] = behavior.MethodFirst
		}
		if senders == nil {
			continue
		}
		sender, known := senders.set.Of(name)
		if !known {
			return nil, nil, nil, fmt.Errorf("the list %q states the sender %q, which this check was not given: "+
				"a site with a list from a sender loads only where the host passes that sender (LoadWith)", key, name)
		}
		if err := decodeStatedRows(key, rows, table[encounter.AnswerKey(key)], sender, name); err != nil {
			return nil, nil, nil, err
		}
	}

	return table, lists, selects, nil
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
			return fmt.Errorf("the list %q row %d: %w", list, i+1, err)
		}
		host, err := sender.Decode(raw)
		if err != nil {
			return fmt.Errorf("the list %q row %d is not a word of %s: %w", list, i+1, name, err)
		}
		compiled[i].Host = slices.Clone(host)
	}

	return nil
}

// statedKeysJSON is a stated row's own keys as the JSON the sender decodes:
// an object of the keys, values as written, in the order the file wrote them.
func statedKeysJSON(row *StatedRow) ([]byte, error) {
	var out bytes.Buffer
	out.WriteByte('{')
	for i := range row.Keys {
		var value any
		if err := row.Keys[i].Value.Decode(&value); err != nil {
			return nil, fmt.Errorf("`%s`: %w", row.Keys[i].Name, err)
		}
		name, err := json.Marshal(row.Keys[i].Name)
		if err != nil {
			return nil, err
		}
		body, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("`%s`: %w", row.Keys[i].Name, err)
		}
		if i > 0 {
			out.WriteByte(',')
		}
		out.Write(name)
		out.WriteByte(':')
		out.Write(body)
	}
	out.WriteByte('}')

	return out.Bytes(), nil
}

// checkStatedUnplaced judges, once and with no creature, every definition that
// has a recipe and every bundle, whether or not anything uses it: a style is
// checked before anyone places it, so a mistake in a definition or a bundle
// nobody has used yet is refused where it is written. It is also what judges a
// routine decode could not: one that reads a beat that is no beat of the
// world's (a sender's moment, or a typo) is left to here, with the senders the
// site was given (none: the world's alone). A sequence's body is placed with
// its items and parameters, so an unused one is judged where it is used.
// Refusals name the definition or the bundle, the list, the row and the sender.
func checkStatedUnplaced(spec *SingleRoomSpec, senders *siteSenders) error {
	for _, id := range sortedKeys(spec.BehaviorDefinitions) {
		definition := spec.BehaviorDefinitions[id]
		if definition.Recipe == nil {
			continue
		}
		path := "behaviorDefinitions." + id
		table, lists, selects, err := loweredTable(definition.table, senders, encounter.HexesArePointyTop())
		if err != nil {
			return behaviorSourceError(path+".table", err.Error())
		}
		bound := encounter.BoundBehavior{Lists: lists, Selects: selects}
		bound.Instance.ID = id
		if err := decodeBehaviorValue(definition.Recipe, &bound.Instance.Recipe); err != nil {
			return behaviorSourceError(path+".recipe", err.Error())
		}
		bound.Instance.Table = table
		if _, err := encounter.CheckBehaviors(&encounter.CheckBehaviorsInput{
			Behaviors: encounter.BehaviorInput{Instances: []encounter.BoundBehavior{bound}}, Senders: senders.senderList(),
		}); err != nil {
			// A REFUSED STEP IS THE DEFINITION'S, AT THE AUTHOR'S OWN PATH and in
			// the dialect's sentence, as when a placement used it.
			if placed := recipeRefusals(err, path+".recipe"); len(placed) > 0 {
				return &ValidationError{Errors: placed}
			}

			return behaviorSourceError(path, err.Error())
		}
	}
	for _, id := range sortedKeys(spec.Bundles) {
		if err := checkStatedBundle(spec, id, senders); err != nil {
			return err
		}
	}

	return nil
}

// checkStatedBundle judges one bundle as a list of its own sender, with the
// parameters' defaults; a bundle that states none is the world's, judged by the
// world's rules the same way. A bundle with a parameter that has none cannot be
// read before a use gives it, and is judged where it is used.
//
// A `noted` row of a bundle is NOT judged here, stated or world: whether it may
// be read depends on the moment that picks the list, and an unplaced bundle has
// no picker. It is judged where the bundle is used.
func checkStatedBundle(spec *SingleRoomSpec, id string, senders *siteSenders) error {
	bundle := spec.Bundles[id]
	if !nonEmptySequence(&bundle.Rows) {
		return nil
	}
	values := make(map[string]*yaml.Node, len(bundle.Params))
	for _, name := range sortedNodeKeys(bundle.Params) {
		def := bundle.Params[name]
		if def.Kind == 0 || def.Tag == "!!null" { //nolint:goconst // the YAML tag
			return nil
		}
		values[name] = &def
	}
	path := "bundles." + id
	wrapped := *substitute(&bundle.Rows, values)
	if bundle.From != "" {
		wrapped = yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: listFrom}, {Kind: yaml.ScalarNode, Value: bundle.From}, {Kind: yaml.ScalarNode, Value: listRows}, substitute(&bundle.Rows, values),
		}}
	}
	var rows RowList
	if err := wrapped.Decode(&rows); err != nil {
		return behaviorSourceError(path+".rows", err.Error())
	}
	var refused []FieldError
	bundleResolver{bundles: spec.Bundles, add: func(at, message string) { refused = append(refused, FieldError{Path: at, Message: message}) }}.
		rows(path+".rows", rows, []string{id})
	if len(refused) > 0 {
		return &ValidationError{Errors: refused}
	}
	table, lists, selects, err := loweredTable(map[string]RowList{id: rows}, senders, encounter.HexesArePointyTop())
	if err != nil {
		return behaviorSourceError(path+".rows", err.Error())
	}
	bound := encounter.BoundBehavior{Lists: lists, Selects: selects}
	bound.Instance.ID = id
	bound.Instance.Recipe = machine.Recipe{Ref: core.Ref{Module: "site", Type: "bundles", ID: id}, Initial: "unplaced", States: map[string]machine.State{"unplaced": {}}}
	bound.Instance.Table = table
	if _, err := encounter.CheckBehaviors(&encounter.CheckBehaviorsInput{
		Behaviors: encounter.BehaviorInput{Instances: []encounter.BoundBehavior{bound}}, Senders: senders.senderList(),
	}); err != nil {
		return behaviorSourceError(path, err.Error())
	}

	return nil
}
