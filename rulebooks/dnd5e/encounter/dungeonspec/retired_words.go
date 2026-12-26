// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// retired_words.go is THE NOTED WORDS' OLD SPELLINGS (rpg-project#1005,
// ruled on rpg-project#987 and after): what an NPC has in mind about a
// person is a topic, asked with `noted` and given with `give`; "hold" stays
// physical (carrying a prop is `carries`); a state's post is `post`; a machine
// asks about anybody with `noted.anyone:`. Every old word is refused when
// content is loaded, with a sentence naming the word that replaced it —
// never read under its old meaning, so a file written before the rename
// cannot silently mean something else after it. Nothing on the wire and
// nothing in a saved run changed name.

// The refusal sentences, one per retired word. `recognized` is
// [retiredPredicateKeys]'; `topic:` in a guard is [topicGuardRetired].
const (
	recognizeIsGive = "`recognize` is now `give`: write give: { topic: <topic>, to: spoken_to, " +
		"about: party_in_sight|speaker, heard_by: carriers_who_witnessed }"
	holderIsTo       = "`holder` is now `to`: write give: { topic, to: spoken_to, about }"
	stateHoldsIsPost = "a state's `holds` is now `post`: write post: { door: <door id>, at, against, pass }"
)

// The table's side door's words (rpg-project#1583, S6b-2): a guard's style must
// not vanish from a site that loads, so each is refused by name, with where it
// went. The sentences that are the encounter's are said once, there.
const (
	playIsRetired          = "`play` is retired: " + encounter.RetiredPlay
	stateAnswersAreRetired = "a state's `answers` is retired: " + encounter.RetiredStateAnswers
	statePlayIsRetired     = "a state's `play: <list>` is retired: " + encounter.RetiredStateAnswers
	waysAreRetired         = "`ways` on a game is retired: a way of playing is a bundle of the table's rows placed on the creature " +
		"(`bundles:` with `from: <sender>`, used by `use:` in a stated list of the creature's behavior definition); " +
		"the game holds rules only and carries no ways of playing"
)

// retiredAt is the refusal of an old word whose value starts at node.
func retiredAt(node *yaml.Node, sentence string) error {
	return fmt.Errorf("line %d: %s", node.Line, sentence)
}

// retiredRecognize is an outcome's retired `recognize:` ([recognizeIsGive]).
type retiredRecognize struct{}

// UnmarshalYAML refuses the old word, naming the new one.
func (*retiredRecognize) UnmarshalYAML(node *yaml.Node) error {
	return retiredAt(node, recognizeIsGive)
}

// sceneMoveIsRelocate is the refusal of the retired `sceneMove:` (rpg-project#989).
const sceneMoveIsRelocate = "`sceneMove` is retired: a row moves its speaker with relocate: { to, words, rounds }, " +
	"and a guard leaves by its own machine stepping on a fact a row teaches (fact: <id>, then on: fact)"

// retiredSceneMove is an outcome's retired `sceneMove:` ([sceneMoveIsRelocate]).
type retiredSceneMove struct{}

// UnmarshalYAML refuses the old word, naming what replaced it.
func (*retiredSceneMove) UnmarshalYAML(node *yaml.Node) error {
	return retiredAt(node, sceneMoveIsRelocate)
}

// statusesAreTheWorlds is the refusal of the root `statuses:` (rpg-project#1932,
// Kirk 2026-12-26: "the site will just reference the world list").
const statusesAreTheWorlds = "`statuses` is not a site's: a status's words live once, in the world's list. " +
	"A site names a status by its id where it gives, holds or reads it (`apply_status: { status: <id>, to }`, " +
	"a thing's `give: { status: <id> }`, a game's `give`, an area's `holds`, `status: <id>` in a `when`), " +
	"and what a giving fills in goes on the giving as `with:`, such as a relocating status's `with: { place: <region> }`"

// retiredStatuses is the root's retired `statuses:` ([statusesAreTheWorlds]).
type retiredStatuses struct{}

// UnmarshalYAML refuses the old word, naming where a status's words go.
func (*retiredStatuses) UnmarshalYAML(node *yaml.Node) error {
	return retiredAt(node, statusesAreTheWorlds)
}

// interactionsAreRetired is the refusal of the retired root `interactions:`
// (rpg-project#989, road step 8).
const interactionsAreRetired = "`interactions` is retired: a conversation is no longer one machine for the whole run. " +
	"Give each speaker a routine (`behaviors:`, `behaviorDefinitions:`) whose states give notes and statuses, " +
	"write the lines once under `conversations:`, and let a line ask `noted:` and give with `heard_by`"

// advanceIsRetired is the refusal of a line's retired `advance:`.
const advanceIsRetired = "`advance` is retired: a line no longer steps a conversation. " +
	"A speaker's own routine hears the line (`on: heard`, `heard.claim`) and steps itself, " +
	"or the line's row gives a note (`give:`)"

// requiredInteractionIsRetired is the refusal of a line's retired
// `requires: - interaction:`, read by [PredicateSpec.UnmarshalYAML].
const requiredInteractionIsRetired = "`interaction` is retired as a requirement: " +
	"ask what the one spoken to has noted, `noted: <topic>` or `noted: { topic, as, about }`"

// retiredInteractions is the root's retired `interactions:` ([interactionsAreRetired]).
type retiredInteractions struct{}

// UnmarshalYAML refuses the old word, naming what to write now.
func (*retiredInteractions) UnmarshalYAML(node *yaml.Node) error {
	return retiredAt(node, interactionsAreRetired)
}

// retiredAdvance is a line's retired `advance:` ([advanceIsRetired]).
type retiredAdvance struct{}

// UnmarshalYAML refuses the old word, naming what to write now.
func (*retiredAdvance) UnmarshalYAML(node *yaml.Node) error {
	return retiredAt(node, advanceIsRetired)
}

// retiredStateHolds is a state's retired `holds:` ([stateHoldsIsPost]).
type retiredStateHolds struct{}

// UnmarshalYAML refuses the old word, naming the new one.
func (*retiredStateHolds) UnmarshalYAML(node *yaml.Node) error {
	return retiredAt(node, stateHoldsIsPost)
}

// giveKeys is every key a give takes, in the order a refusal lists them.
var giveKeys = []string{"topic", "as", "to", "about", "heard_by", "from", "item", "coins", "prop"}

// UnmarshalYAML reads a give, refusing a key it does not take by name and
// line — a give hangs under a row or an outcome whose own reader does not
// carry the decoder's strictness this far down — and the retired `holder`
// naming `to` ([holderIsTo]).
func (g *GiveSpec) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.SequenceNode {
		return fmt.Errorf("line %d: %s", value.Line, stateGiveIsOne)
	}
	written := false
	if value.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(value.Content); i += 2 {
			key := value.Content[i]
			switch {
			case key.Value == "holder":
				return retiredAt(key, holderIsTo)
			case key.Value == "item" || key.Value == "coins":
				written = true
			case !slices.Contains(giveKeys, key.Value):
				return fmt.Errorf("line %d: field %s not found in type dungeonspec.GiveSpec: a give takes %s",
					key.Line, key.Value, strings.Join(giveKeys, ", "))
			}
		}
	}
	type giveBody GiveSpec
	var body giveBody
	if err := value.Decode(&body); err != nil {
		return err
	}
	*g = GiveSpec(body)
	g.thingWritten = written
	return nil
}

// stateGiveIsOne is the sentence a list under a routine state's `give:` is
// refused with (rpg-project#1417): a state already gives many, one give an
// entry.
const stateGiveIsOne = "a state gives one note in each entry: write each give as its own entry under the state"

// rowGiveIsAMapping is the sentence an entry of a row's list of gives that is
// not a mapping is refused with.
const rowGiveIsAMapping = "a note in a list of gives is a mapping: { topic: ..., to: ..., about: ... }"

// UnmarshalYAML reads a row's `give:`: one mapping, or a list of them, each
// read as a [GiveSpec] is, so a key it does not take is refused by name and
// line.
func (r *RowGive) UnmarshalYAML(value *yaml.Node) error {
	*r = RowGive{}
	if value.Kind != yaml.SequenceNode {
		var one GiveSpec
		if err := value.Decode(&one); err != nil {
			return err
		}
		r.Notes = []GiveSpec{one}

		return nil
	}
	r.listed = true
	for _, entry := range value.Content {
		if entry.Kind != yaml.MappingNode {
			return fmt.Errorf("line %d: %s", entry.Line, rowGiveIsAMapping)
		}
		var note GiveSpec
		if err := entry.Decode(&note); err != nil {
			return err
		}
		r.Notes = append(r.Notes, note)
	}

	return nil
}
