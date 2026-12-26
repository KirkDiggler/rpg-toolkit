// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// BehaviorValue retains native component data as a source value. Its codecs
// preserve values rather than materialized graphs or private runtime progress.
type BehaviorValue struct{ raw jsontext.Value }

// UnmarshalYAML retains the authored native value without interpreting it.
func (v *BehaviorValue) UnmarshalYAML(node *yaml.Node) error {
	var value any
	if err := node.Decode(&value); err != nil {
		return err
	}
	raw, err := json.Marshal(value, json.Deterministic(true), json.WithMarshalers(json.MarshalToFunc(func(enc *jsontext.Encoder, number float64) error {
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return fmt.Errorf("native behavior value must be finite")
		}
		literal := strconv.FormatFloat(number, 'g', -1, 64)
		if !strings.ContainsAny(literal, ".eE") {
			literal += ".0"
		}
		return enc.WriteValue(jsontext.Value(literal))
	})))
	if err != nil {
		return err
	}
	v.raw = raw
	return nil
}

// MarshalYAML writes the native value back, not a byte slice or runtime object.
func (v BehaviorValue) MarshalYAML() (any, error) {
	var out any
	if err := json.Unmarshal(v.raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// MarshalJSON carries the same value through source JSON round trips.
func (v BehaviorValue) MarshalJSON() ([]byte, error) { return bytes.Clone(v.raw), nil }

// UnmarshalJSON validates and retains source JSON without sharing the buffer.
func (v *BehaviorValue) UnmarshalJSON(raw []byte) error {
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return err
	}
	v.raw = bytes.Clone(raw)
	return nil
}

// BehaviorDefinitionSpec is exactly one concrete recipe/source-table definition
// or one native finite sequence definition. A concrete recipe owns its Ref; a sequence owns
// Ref/Parameters/End/Body. Attachment IDs and progress are never definition data.
type BehaviorDefinitionSpec struct {
	Recipe     *BehaviorValue       `yaml:"recipe,omitempty" json:"recipe,omitempty"`
	Table      *BehaviorValue       `yaml:"table,omitempty" json:"table,omitempty"`
	table      TableSpec            // derived source grammar; never serialized
	tableRead  bool                 // false when the table was written and did not read: refused once, at its row
	Ref        string               `yaml:"ref,omitempty" json:"ref,omitempty"`
	Parameters *BehaviorValue       `yaml:"parameters,omitempty" json:"parameters,omitempty"`
	End        behavior.SequenceEnd `yaml:"end,omitempty" json:"end,omitempty"`
	Body       *BehaviorValue       `yaml:"body,omitempty" json:"body,omitempty"`

	// Outcomes is what follows a creature's body machine ENTERING a state of
	// this recipe, keyed by that state (rpg-project#989): written once here,
	// it applies to every creature whose body machine is this definition.
	// The one kind a state gives is `give`, to `itself`, about
	// `the_one_named`. A sequence has none.
	//
	//	outcomes:
	//	  back-to-gate:
	//	    - give: { topic: caught-lying, to: itself, about: the_one_named }
	Outcomes map[string][]OutcomeSpec `yaml:"outcomes,omitempty" json:"outcomes,omitempty"`
}

// BehaviorBindingSpec supplies an actor-local attachment ID, document-local
// definition key and explicit sequence values. Pointers retain absent versus
// explicitly empty items/with so unsupported concrete-binding inputs refuse.
type BehaviorBindingSpec struct {
	ID    string         `yaml:"id" json:"id"`
	Use   string         `yaml:"use" json:"use"`
	Items *[]RoomCell    `yaml:"items,omitempty" json:"items,omitempty"`
	With  *BehaviorValue `yaml:"with,omitempty" json:"with,omitempty"`
}

type behaviorLowering struct {
	Input          *encounter.BehaviorInput
	BlockingStates []string
	Posts          map[string]encounter.Post
	Outcomes       map[string][]encounter.Consequence
	// RoleOutcomes is what each routine that is not the body gives on entering
	// a state (rpg-project#989, slice 8n): by the binding's id, then by the
	// engine's state name. Nil when none gives.
	RoleOutcomes map[string]map[string][]encounter.Consequence
}

type behaviorSourceInput struct {
	Definitions map[string]BehaviorDefinitionSpec
	Bindings    *[]BehaviorBindingSpec
	Body        string
	Blocking    *[]string
	Posts       map[string]HoldsSpec
	Path        string
	Key         string
	Cells       singleRoomCells
	Doors       map[string]bool
	Vocabulary  machine.Vocabulary

	// Topics is every topic a root interaction's outcomes grant
	// (rpg-project#928): what a post's `pass` may ask `noted` of.
	Topics map[string]bool

	// Values is every value each of those topics is given with (rpg-project#1007).
	Values topicValues

	// Things is every prop the site declares, by id (rpg-project#1409): what a
	// state's `give` may name as `to:` to write in it, or `from:` to read it.
	Things map[string]bool

	// Senders are the senders a list may state; nil is the decode-time check,
	// which judges a stated list's shape and leaves its sender to the compile.
	Senders *siteSenders

	// Creature is the placement these behaviours are for; empty for a faction's
	// or a definition's, judged unplaced ([encounter.CheckRowInput.Creature]).
	Creature string
}

func behaviorSourceError(path, message string) error {
	return &ValidationError{Errors: []FieldError{{Path: path, Message: message}}}
}

func decodeBehaviorValue(value *BehaviorValue, out any) error {
	if value == nil {
		return fmt.Errorf("required native value is absent")
	}
	return json.Unmarshal(engineGuardWords(value.raw), out, json.RejectUnknownMembers(true))
}

// notedAnyonePrefix is the content word a machine's guard asks with whether
// the creature has noted a topic about anybody (rpg-project#1005):
// `noted.anyone:<topic>`. The engine's own fact name is unchanged
// ([encounter.MachineTopic], `topic:<id>`), because a saved run's recipe
// carries it; the content word is lowered to it here, and the old content
// word is refused ([topicGuardRetired]).
const notedAnyonePrefix = "noted.anyone:"

// engineGuardWords is a native behavior value with every guard fact written
// `noted.anyone:<topic>` lowered to the engine's [encounter.MachineTopic]
// name. A value naming none is returned as it is, byte for byte.
func engineGuardWords(raw jsontext.Value) jsontext.Value {
	if !bytes.Contains(raw, []byte(notedAnyonePrefix)) {
		return raw
	}
	var node any
	if err := json.Unmarshal(raw, &node); err != nil {
		return raw
	}
	changed := lowerNotedAnyone(node)
	if !changed {
		return raw
	}
	out, err := json.Marshal(node, json.Deterministic(true))
	if err != nil {
		return raw
	}
	return out
}

// lowerNotedAnyone rewrites, in place, every `fact: { name: noted.anyone:<id> }`
// in a decoded JSON value, reporting whether it rewrote any.
func lowerNotedAnyone(node any) bool {
	changed := false
	switch v := node.(type) {
	case map[string]any:
		if fact, ok := v["fact"].(map[string]any); ok {
			if name, ok := fact["name"].(string); ok {
				if id, ok := strings.CutPrefix(name, notedAnyonePrefix); ok && id != "" {
					fact["name"] = string(encounter.MachineTopic(id))
					changed = true
				}
			}
		}
		for _, child := range v {
			changed = lowerNotedAnyone(child) || changed
		}
	case []any:
		for _, child := range v {
			changed = lowerNotedAnyone(child) || changed
		}
	}
	return changed
}

func checkBehaviorDefinition(key string, definition BehaviorDefinitionSpec, things map[string]bool) error {
	path := "behaviorDefinitions." + key
	if key == "" {
		return behaviorSourceError("behaviorDefinitions", "a definition needs a name")
	}
	if definition.Recipe != nil {
		if definition.Body != nil || definition.Ref != "" || definition.End != "" || definition.Parameters != nil {
			return behaviorSourceError(path, "choose concrete recipe/table or sequence ref/parameters/end/body, not both")
		}
		// A STATE'S `play:` IS RETIRED, refused by name and where it goes before
		// the recipe is read (which would only say it knows no such member).
		if states := statesWritingPlay(definition.Recipe.raw); len(states) > 0 {
			return behaviorSourceError(path+".recipe.states."+states[0]+".play", statePlayIsRetired)
		}
		// THE KEY ITSELF IS RETIRED, empty or not: a file never carries `answers`.
		if states := statesWritingAnswers(definition.Recipe.raw); len(states) > 0 {
			return behaviorSourceError(path+".recipe.states."+states[0]+".answers", stateAnswersAreRetired)
		}
		var recipe machine.Recipe
		if err := decodeBehaviorValue(definition.Recipe, &recipe); err != nil {
			// A ROUTINE'S GUARD HAS NO SPEAKER TO ASK (rpg-project#1448): `has`
			// is a line's, and the machine's own words for an unknown key are
			// told in ours.
			if msg := err.Error(); strings.Contains(msg, `unknown object member name "has"`) && strings.Contains(msg, "/when") {
				return behaviorSourceError(path+".recipe", hasOnlyLines)
			} else if word, ok := unknownGuardWord(msg); ok {
				return behaviorSourceError(path+".recipe", unknownGuardWordSentence(word))
			} else if word, body, ok := unknownGuardBodyKey(msg); ok {
				return behaviorSourceError(path+".recipe", unknownGuardBodyKeySentence(word, body))
			}
			return behaviorSourceError(path+".recipe", err.Error())
		}
		if err := recipe.Ref.IsValid(); err != nil {
			return behaviorSourceError(path+".recipe.ref", err.Error())
		}
		var refused []FieldError
		stateOutcomesOf(key, definition, &recipe, things, beatNaming{}, func(at, message string) {
			refused = append(refused, FieldError{Path: at, Message: message})
		})
		if len(refused) > 0 {
			return &ValidationError{Errors: refused}
		}
		return nil
	}
	if definition.Table != nil {
		return behaviorSourceError(path+".table", "a concrete table requires its recipe")
	}
	if len(definition.Outcomes) > 0 {
		return behaviorSourceError(path+".outcomes", "outcomes are written on a recipe's states; a sequence has none")
	}
	if _, err := core.ParseString(definition.Ref); err != nil {
		return behaviorSourceError(path+".ref", err.Error())
	}
	if definition.End != behavior.SequenceRepeat && definition.End != behavior.SequenceStop {
		return behaviorSourceError(path+".end", "a sequence explicitly ends as repeat or stop")
	}
	if definition.Body == nil {
		return behaviorSourceError(path+".body", "a sequence needs its native recipe/table body")
	}
	if list, stated := statedNativeList(definition.Body.raw); stated {
		return behaviorSourceError(path+".body.table."+list, "a sequence's native body holds the world's lists, each an array of rows; "+
			"a list that states its sender (`from: <sender>`) is written in a recipe definition's `table:`, where a step picks it on that sender's moment")
	}
	return nil
}

func bindBehaviorSource(in behaviorSourceInput) (behaviorLowering, error) {
	if in.Bindings == nil && in.Body == "" && in.Blocking == nil && in.Posts == nil {
		return behaviorLowering{}, nil
	}
	out := behaviorLowering{Input: &encounter.BehaviorInput{BodyInstance: in.Body}}
	stateNames := map[string]map[string][]string{}
	deferred := false
	if in.Bindings != nil {
		for index, binding := range *in.Bindings {
			path := fmt.Sprintf("%s.behaviors[%d]", in.Path, index)
			if binding.ID == "" {
				return behaviorLowering{}, behaviorSourceError(path+".id", "attachment ID is required")
			}
			if _, duplicate := stateNames[binding.ID]; duplicate {
				return behaviorLowering{}, behaviorSourceError(path+".id", "duplicate attachment ID on this actor")
			}
			definition, known := in.Definitions[binding.Use]
			if !known {
				return behaviorLowering{}, behaviorSourceError(path+".use", fmt.Sprintf("definition %q is not declared in this document", binding.Use))
			}
			if err := checkBehaviorDefinition(binding.Use, definition, in.Things); err != nil {
				return behaviorLowering{}, err
			}
			bound := encounter.BoundBehavior{}
			names := map[string][]string{}
			if definition.Recipe != nil {
				if binding.Items != nil || binding.With != nil {
					return behaviorLowering{}, behaviorSourceError(path, "items/with are not supported on a concrete definition")
				}
				bound.Instance.ID = binding.ID
				if err := decodeBehaviorValue(definition.Recipe, &bound.Instance.Recipe); err != nil {
					return behaviorLowering{}, behaviorSourceError(path+".use", err.Error())
				}
				table, lists, selects, terr := loweredTable(definition.table, in.Senders, encounter.HexesArePointyTop())
				if terr != nil {
					return behaviorLowering{}, behaviorSourceError(path+".use", fmt.Sprintf("definition %q: %v", binding.Use, terr))
				}
				bound.Instance.Table, bound.Lists, bound.Selects = table, lists, selects
				for state := range bound.Instance.Recipe.States {
					names[state] = []string{state}
				}
			} else {
				if binding.Items == nil || len(*binding.Items) == 0 {
					return behaviorLowering{}, behaviorSourceError(path+".items", "a sequence requires a nonempty finite item list")
				}
				items := make([]jsontext.Value, len(*binding.Items))
				for i, cell := range *binding.Items {
					answer := in.Cells.cellAt(authoredCell{hex: &cell})
					if answer.refusal != "" {
						return behaviorLowering{}, behaviorSourceError(fmt.Sprintf("%s.items[%d]", path, i), answer.refusal)
					}
					raw, err := json.Marshal(answer.cell)
					if err != nil {
						return behaviorLowering{}, behaviorSourceError(path+".items", err.Error())
					}
					items[i] = raw
				}
				ref, err := core.ParseString(definition.Ref)
				if err != nil {
					return behaviorLowering{}, behaviorSourceError(path+".use", err.Error())
				}
				var values map[string]any
				if binding.With != nil {
					// JSON is YAML's subset: this reads integer tokens as int,
					// decimal tokens as floats, without coercing scalar kinds.
					if err := yaml.Unmarshal(binding.With.raw, &values); err != nil {
						return behaviorLowering{}, behaviorSourceError(path+".with", err.Error())
					}
				}
				var schema []behavior.ParameterSpec
				if definition.Parameters != nil {
					if err := decodeBehaviorValue(definition.Parameters, &schema); err != nil {
						return behaviorLowering{}, behaviorSourceError("behaviorDefinitions."+binding.Use+".parameters", err.Error())
					}
				}
				expanded, err := behavior.ExpandSequence(&behavior.ExpandSequenceInput{
					ID: binding.ID, Definition: behavior.SequenceDefinition{Ref: *ref, Parameters: schema, End: definition.End, Body: bytes.Clone(engineGuardWords(definition.Body.raw))},
					Items: items, Parameters: values, Vocabulary: in.Vocabulary,
				})
				if err != nil {
					return behaviorLowering{}, behaviorSourceError(path, fmt.Sprintf("use %q: %v", binding.Use, err))
				}
				bound.Instance, bound.Completions = expanded.Instance, expanded.Completions
				for state, source := range expanded.StateSources {
					names[source.Name] = append(names[source.Name], state)
				}
				for name := range names {
					slices.Sort(names[name])
				}
			}
			for key, rows := range bound.Instance.Table {
				if err := behaviorCells(rows, in.Cells); err != nil {
					return behaviorLowering{}, behaviorSourceError(path+".use", fmt.Sprintf("definition %q table %q: %v", binding.Use, key, err))
				}
			}
			// A TABLE THAT DID NOT READ HAS BEEN REFUSED ALREADY, at its own row: the
			// step that picks a list of it would only be refused again for want of
			// the list, so the one mistake is told once.
			tableRefused := definition.Recipe != nil && definition.Table != nil && !definition.tableRead && writesAStatedList(definition.Table.raw)
			if in.Senders == nil && (len(bound.Lists) > 0 || tableRefused || readsSenderBeat(&bound.Instance.Recipe)) {
				deferred = true
				// A STATED LIST'S SENDER IS NOT KNOWN AT DECODE (it is built from the
				// compiled tables): the behaviours are judged whole at the compile.
				stateNames[binding.ID] = names
				out.Input.Instances = append(out.Input.Instances, bound)
				continue
			}
			if _, err := encounter.CheckBehaviors(&encounter.CheckBehaviorsInput{
				Behaviors: encounter.BehaviorInput{Instances: []encounter.BoundBehavior{bound}}, Senders: in.Senders.senderList(),
			}); err != nil {
				// A REFUSED STEP IS THE DEFINITION'S, AT ITS OWN PATH
				// (rpg-project#997): a native recipe's steps are the
				// author's, so each placed refusal is reported where the
				// author wrote it. A sequence's states are generated from
				// its body, and anything the refusal does not place, stay
				// at the binding's `use`.
				if definition.Recipe != nil {
					if placed := recipeRefusals(err, "behaviorDefinitions."+binding.Use+".recipe"); len(placed) > 0 {
						return behaviorLowering{}, &ValidationError{Errors: placed}
					}
				}
				return behaviorLowering{}, behaviorSourceError(path+".use", fmt.Sprintf("definition %q: %v", binding.Use, err))
			}
			stateNames[binding.ID] = names
			out.Input.Instances = append(out.Input.Instances, bound)
		}
	}
	body := in.Body
	if body == "" && len(out.Input.Instances) == 1 {
		body = out.Input.Instances[0].Instance.ID
	}
	if body != "" {
		if _, known := stateNames[body]; !known {
			return behaviorLowering{}, behaviorSourceError(in.Path+".behaviorState", "must name an attached behavior")
		}
	}
	resolveState := func(name string) ([]string, error) {
		if body == "" {
			return nil, behaviorSourceError(in.Path+".behaviorState", "state-bound blocking/posts require an unambiguous body instance")
		}
		states := stateNames[body][name]
		if len(states) == 0 {
			return nil, behaviorSourceError(in.Path+".behaviorState", fmt.Sprintf("body %q has no source state %q", body, name))
		}
		return states, nil
	}
	if in.Bindings != nil {
		for index, binding := range *in.Bindings {
			definition := in.Definitions[binding.Use]
			if len(definition.Outcomes) == 0 {
				continue
			}
			var recipe machine.Recipe
			if err := decodeBehaviorValue(definition.Recipe, &recipe); err != nil {
				return behaviorLowering{}, behaviorSourceError(in.Path+".behaviors", err.Error())
			}
			lowered := stateOutcomesOf(binding.Use, definition, &recipe, in.Things, in.Senders.naming(), func(string, string) {})
			for _, name := range sortedKeys(lowered) {
				// THE BODY'S STATES ARE RESOLVED AGAINST THE BODY, EVERY OTHER
				// ROUTINE'S AGAINST ITS OWN (rpg-project#989, slice 8n).
				states := stateNames[binding.ID][name]
				if binding.ID == body {
					var err error
					if states, err = resolveState(name); err != nil {
						return behaviorLowering{}, err
					}
				} else if len(states) == 0 {
					return behaviorLowering{}, behaviorSourceError(fmt.Sprintf("%s.behaviors[%d].use", in.Path, index),
						fmt.Sprintf("routine %q has no source state %q", binding.ID, name))
				}
				for _, state := range states {
					if binding.ID != body {
						if out.RoleOutcomes == nil {
							out.RoleOutcomes = map[string]map[string][]encounter.Consequence{}
						}
						if out.RoleOutcomes[binding.ID] == nil {
							out.RoleOutcomes[binding.ID] = map[string][]encounter.Consequence{}
						}
						out.RoleOutcomes[binding.ID][state] = lowered[name]
						continue
					}
					if out.Outcomes == nil {
						out.Outcomes = map[string][]encounter.Consequence{}
					}
					out.Outcomes[state] = lowered[name]
				}
			}
		}
	}
	if in.Blocking != nil {
		for _, name := range *in.Blocking {
			states, err := resolveState(name)
			if err != nil {
				return behaviorLowering{}, err
			}
			out.BlockingStates = append(out.BlockingStates, states...)
		}
	}
	for _, name := range sortedKeys(in.Posts) {
		post := in.Posts[name]
		states, err := resolveState(name)
		if err != nil {
			return behaviorLowering{}, err
		}
		path := in.Path + ".posts." + name
		if !in.Doors[post.Door] {
			return behaviorLowering{}, behaviorSourceError(path+".door", "must name a door in this site")
		}
		if at, refusal := passRefusal(path+".pass", post.Pass, in.Topics, in.Values); refusal != "" {
			return behaviorLowering{}, behaviorSourceError(at, refusal)
		}
		lowered := encounter.Post{Door: encounter.DoorID(in.Key + "/" + post.Door), Against: encounter.PostDirection(post.Against), Pass: passOf(post.Pass)}
		if post.Against != "" && post.Against != "both" && post.Against != "entering" && post.Against != "leaving" {
			return behaviorLowering{}, behaviorSourceError(path+".against", "must be both, entering or leaving")
		}
		for i, cell := range post.At {
			answer := in.Cells.cellAt(authoredCell{hex: &cell})
			if answer.refusal != "" {
				return behaviorLowering{}, behaviorSourceError(fmt.Sprintf("%s.at[%d]", path, i), answer.refusal)
			}
			lowered.Cells = append(lowered.Cells, answer.cell)
		}
		if out.Posts == nil {
			out.Posts = map[string]encounter.Post{}
		}
		for _, state := range states {
			out.Posts[state] = lowered
		}
	}
	if in.Senders == nil && (deferred || behaviorsState(out.Input)) {
		return out, nil
	}
	if _, err := encounter.CheckBehaviors(&encounter.CheckBehaviorsInput{
		Behaviors: *out.Input, BlockingStates: out.BlockingStates, Posts: out.Posts,
		Outcomes: out.Outcomes, RoleOutcomes: out.RoleOutcomes,
		Senders: in.Senders.senderList(), Creature: encounter.MemberID(in.Creature),
	}); err != nil {
		return behaviorLowering{}, behaviorSourceError(in.Path+".behaviors", err.Error())
	}
	return out, nil
}

func behaviorCells(rows []behavior.Answer, frame singleRoomCells) error {
	for _, row := range rows {
		for _, selector := range []*behavior.Selector{row.Toward, row.Dash, row.Away, row.Attack} {
			if selector == nil {
				continue
			}
			if selector.At != nil && !frame.onFloor(*selector.At) {
				return fmt.Errorf("target %v is not floor", *selector.At)
			}
			for _, cell := range selector.Path {
				if !frame.onFloor(cell) {
					return fmt.Errorf("route cell %v is not floor", cell)
				}
			}
		}
		if err := behaviorCells(row.Rows, frame); err != nil {
			return err
		}
	}
	return nil
}

// behaviorSite is what every behaviour binding of one site reads from the
// site itself. It is built once per compile and handed to each binding.
type behaviorSite struct {
	cells  singleRoomCells
	doors  map[string]bool
	vocab  machine.Vocabulary
	topics map[string]bool
	values topicValues
	things map[string]bool

	// senders is nil at decode and set by the compile ([stated_lists.go]).
	senders *siteSenders
}

func newBehaviorSite(s *SingleRoomSpec) (behaviorSite, error) {
	vocab, err := roomBehaviorVocabulary(s)
	if err != nil {
		return behaviorSite{}, err
	}
	return behaviorSite{
		cells:  roomCells(&s.Room.Gameplay),
		doors:  roomDoorIDs(&s.Room.Gameplay),
		vocab:  vocab,
		topics: grantedTopicsOf(s),
		values: givenValuesOf(s),
		things: roomPropIDs(s),
	}, nil
}

// creatureBehaviorSource is the behaviors a placed creature is given: the
// binding's own list, else its faction's, with the state words and posts that
// ride with it. ONE RESOLUTION, shared by [roomBehaviorInput] (what the
// compiler binds), kept as one function so the places that read a creature's
// behaviors cannot judge different ones.
type creatureBehaviorSource struct {
	Uses     *[]BehaviorBindingSpec
	Body     string
	Blocking *[]string
	Posts    map[string]HoldsSpec
}

func behaviorSourceOf(s *SingleRoomSpec, id string) creatureBehaviorSource {
	binding := s.Room.Gameplay.MonsterBindings[id]
	source := creatureBehaviorSource{Uses: binding.Behaviors, Body: binding.BehaviorState,
		Blocking: binding.BlockingStates, Posts: binding.Posts}
	if source.Uses == nil {
		for _, faction := range s.Factions {
			if faction.ID != sideOf(binding.Faction) {
				continue
			}
			source.Uses = faction.Behaviors
			if source.Body == "" {
				source.Body = faction.BehaviorState
			}
			if source.Blocking == nil {
				source.Blocking = faction.BlockingStates
			}
			if source.Posts == nil {
				source.Posts = faction.Posts
			}
			break
		}
	}

	return source
}

func roomBehaviorInput(s *SingleRoomSpec, site behaviorSite, id string) (behaviorLowering, error) {
	source := behaviorSourceOf(s, id)
	uses, body, blocks, posts := source.Uses, source.Body, source.Blocking, source.Posts
	return bindBehaviorSource(behaviorSourceInput{Definitions: s.BehaviorDefinitions, Bindings: uses, Body: body,
		Blocking: blocks, Posts: posts, Path: "room.room.monsterBindings." + id, Key: s.Key,
		Cells: site.cells, Doors: site.doors, Vocabulary: site.vocab,
		Topics: site.topics, Values: site.values, Things: site.things, Senders: site.senders, Creature: id})
}

func roomBehaviorVocabulary(s *SingleRoomSpec) (machine.Vocabulary, error) {
	facts := make([]encounter.FactID, 0)
	for fact := range roomFacts(s) {
		facts = append(facts, encounter.FactID(fact))
	}
	var clocks []string
	for prop := range s.Room.Gameplay.PropBindings {
		clocks = append(clocks, "bell:"+prop)
	}
	// Literal named clocks in native definitions remain explicit declarations.
	// This is vocabulary registration, not reference substitution or execution.
	for _, definition := range s.BehaviorDefinitions {
		for _, value := range []*BehaviorValue{definition.Recipe, definition.Body} {
			if value == nil {
				continue
			}
			var node any
			if err := json.Unmarshal(value.raw, &node); err != nil {
				return machine.Vocabulary{}, err
			}
			clocks = append(clocks, behaviorClockNames(node)...)
		}
	}
	// A GUARD MAY ASK WHAT IS HELD ABOUT ANYBODY (rpg-project#929, #1005),
	// `noted.anyone:<topic>` lowered to the engine's `topic:<id>`, for any
	// topic the document gives.
	var topics []encounter.TopicID
	for _, topic := range sortedKeys(grantedTopicsOf(s)) {
		topics = append(topics, encounter.TopicID(topic))
	}
	// A STEP MAY WAIT ON A STATUS GIVEN OR ENDED (rpg-project#1656): any
	// status the definitions name. Which exist is the host's to check
	// against the world's list (statuses.go), so the vocabulary takes every
	// id written and the compiler refuses none but a blank one.
	named := newStatusNamer()
	behaviorStatusNames(s, named.record)
	var statusIDs []string
	for _, n := range named.named() {
		statusIDs = append(statusIDs, n.ID)
	}
	vocab, err := encounter.BehaviorVocabulary(&encounter.BehaviorVocabularyInput{Facts: facts, Clocks: clocks, Topics: topics, Statuses: statusIDs})
	if err != nil {
		return machine.Vocabulary{}, err
	}
	return vocab.Vocabulary, nil
}

func behaviorSourceValues(s *SingleRoomSpec, add errSink) {
	report := func(err error) {
		if err == nil {
			return
		}
		if detailed, ok := err.(*ValidationError); ok {
			for _, field := range detailed.Errors {
				add(field.Path, field.Message)
			}
			return
		}
		add("behaviorDefinitions", err.Error())
	}
	for _, name := range sortedKeys(s.BehaviorDefinitions) {
		report(checkBehaviorDefinition(name, s.BehaviorDefinitions[name], roomPropIDs(s)))
	}
	site, err := newBehaviorSite(s)
	if err != nil {
		report(err)
		return
	}
	for i, faction := range s.Factions {
		path := fmt.Sprintf("factions[%d]", i)
		if faction.On != nil {
			add(path+".on", "use explicit behaviors; old actor tables are not imported")
		}
		if faction.Table != "" {
			add(path+".table", "use explicit behaviors; old actor tables are not imported")
		}
		if faction.States != nil {
			add(path+".states", "use a concrete behavior definition and behaviorState; old machines are not imported")
		}
		_, err := bindBehaviorSource(behaviorSourceInput{Definitions: s.BehaviorDefinitions, Bindings: faction.Behaviors,
			Body: faction.BehaviorState, Blocking: faction.BlockingStates, Posts: faction.Posts,
			Path: path, Key: s.Key, Cells: site.cells, Doors: site.doors, Vocabulary: site.vocab,
			Topics: site.topics, Values: site.values, Things: site.things})
		report(err)
	}
	for _, actor := range s.Room.Gameplay.MonsterDeclarations {
		binding := s.Room.Gameplay.MonsterBindings[actor.ID]
		path := "room.room.monsterBindings." + actor.ID
		if binding.On != nil {
			add(path+".on", "use explicit behaviors; old actor tables are not imported")
		}
		if binding.Table != "" {
			add(path+".table", "use explicit behaviors; old actor tables are not imported")
		}
		if binding.States != nil {
			add(path+".states", "use a concrete behavior definition and behaviorState; old machines are not imported")
		}
		_, err := roomBehaviorInput(s, site, actor.ID)
		report(err)
	}
}

func behaviorBindingsShape(parent *yaml.Node, path string, add errSink) {
	optionalReference(parent, "behaviorState", path, add)
	optionalNode(parent, "blockingStates", path, add)
	if posts := optionalNode(parent, "posts", path, add); posts != nil && posts.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(posts.Content); i += 2 {
			at := path + ".posts." + posts.Content[i].Value
			post := resolveNode(posts.Content[i+1])
			if post == nil || post.Kind != yaml.MappingNode {
				add(at, "expected a post binding")
				continue
			}
			optionalReference(post, "door", at, add)
			if cells := optionalNode(post, "at", at, add); cells != nil && cells.Kind == yaml.SequenceNode {
				for j, cell := range cells.Content {
					cellShape(cell, fmt.Sprintf("%s.at[%d]", at, j), add)
				}
			}
		}
	}
	bindings := optionalNode(parent, "behaviors", path, add)
	if bindings == nil {
		return
	}
	if bindings.Kind != yaml.SequenceNode {
		add(path+".behaviors", "expected an ordered list of bindings")
		return
	}
	for i, binding := range bindings.Content {
		at := fmt.Sprintf("%s.behaviors[%d]", path, i)
		binding = resolveNode(binding)
		if binding == nil || binding.Kind != yaml.MappingNode {
			add(at, "expected a behavior binding")
			continue
		}
		optionalReference(binding, "id", at, add)
		optionalReference(binding, "use", at, add)
		optionalNode(binding, "with", at, add)
		if items := optionalNode(binding, "items", at, add); items != nil && items.Kind == yaml.SequenceNode {
			for j, cell := range items.Content {
				cellShape(cell, fmt.Sprintf("%s.items[%d]", at, j), add)
			}
		}
	}
}

func behaviorClockNames(node any) []string {
	var names []string
	switch value := node.(type) {
	case string:
		if strings.HasPrefix(value, "clock:") && len(value) > len("clock:") {
			names = append(names, strings.TrimPrefix(value, "clock:"))
		}
	case []any:
		for _, child := range value {
			names = append(names, behaviorClockNames(child)...)
		}
	case map[string]any:
		for _, child := range value {
			names = append(names, behaviorClockNames(child)...)
		}
	}
	return names
}

// readsSenderBeat is whether a step of the recipe is written on a beat that is
// no beat of the world's: a sender's moment, which only the senders the compile
// builds can name. Decode cannot judge such a routine (it would take a sender's
// moment for a typo), so it is judged whole at the compile.
func readsSenderBeat(r *machine.Recipe) bool {
	for _, state := range r.States {
		for _, t := range state.Transitions {
			if !encounter.ValidMachineBeat(string(t.On)) {
				return true
			}
		}
	}

	return false
}

// stateOutcomesOf judges and lowers a behaviour definition's `outcomes`
// (rpg-project#989) at the author's own paths,
// `behaviorDefinitions.<key>.outcomes.<state>` and below, every key a state of the recipe, every state naming at
// least one consequence, a state some transition steps into, every consequence
// one `give` to `itself` about `the_one_named` (the words are the engine's
// who-word table's, at [encounter.WhoInStateGiveTo] and
// [encounter.WhoInStateGiveAbout]), and a note about the one the beat names
// only where every beat entering the state names someone. The engine judges the
// same again ([encounter.CheckBehaviors]). Nil for none.
func stateOutcomesOf(
	key string, definition BehaviorDefinitionSpec, recipe *machine.Recipe, things map[string]bool,
	naming beatNaming, add errSink,
) map[string][]encounter.Consequence {
	if len(definition.Outcomes) == 0 {
		return nil
	}
	out := make(map[string][]encounter.Consequence, len(definition.Outcomes))
	const gives = "a state's consequence is `give: { topic, to: itself, about: the_one_named }`, `apply_status: { status, to, until, place }`, `open_area: <area>` or `close_area: <area>`"
	for _, state := range sortedKeys(definition.Outcomes) {
		at := "behaviorDefinitions." + key + ".outcomes." + state
		if _, declared := recipe.States[state]; !declared {
			add(at, fmt.Sprintf("%q is not a state of this definition's recipe", state))
			continue
		}
		if len(definition.Outcomes[state]) == 0 {
			add(at, "an outcome lists what follows entering the state: write at least one `give`")
			continue
		}
		var entering []string
		for _, name := range sortedKeys(recipe.States) {
			for _, t := range recipe.States[name].Transitions {
				if t.To == state {
					entering = append(entering, string(t.On))
				}
			}
		}
		if len(entering) == 0 {
			add(at, fmt.Sprintf("nothing steps into %q, so what it gives could never happen", state))
			continue
		}
		for i, c := range definition.Outcomes[state] {
			itemAt := fmt.Sprintf("%s[%d]", at, i)
			switch {
			case kinds(c) > 1:
				add(itemAt, "a consequence is one kind, not two: "+gives)
				continue
			case c.ApplyStatus != nil:
				if grant, ok := stateStatusOf(itemAt+".apply_status", *c.ApplyStatus, state, entering, naming, add); ok {
					out[state] = append(out[state], encounter.Consequence{ApplyStatus: statusGrantOf(grant)})
				}
				continue
			case c.OpenArea != "" || c.CloseArea != "":
				// WHETHER THE PLACE IS LISTED is the grammar's question, at
				// this path ([grammar.stateAreas]); here it is lowered.
				out[state] = append(out[state], encounter.Consequence{OpenPlace: c.OpenArea, ClosePlace: c.CloseArea})
				continue
			case c.Give == nil:
				add(itemAt, gives)
				continue
			}
			g, rec := c.Give, true
			giveAt := itemAt + ".give"
			// ONLY A LINE'S ROW GIVES A THING FOR NOW (rpg-project#1451).
			if givesAThing(g) {
				for _, word := range []struct{ key, value string }{{"item", g.Item}, {"coins", g.Coins}} {
					if word.value != "" {
						add(giveAt+"."+word.key, errStateGivesNoThing)
					}
				}
				if g.Prop != "" {
					add(giveAt+".prop", errStateHandsNothing)
				}
				continue
			}
			if g.Topic == "" {
				add(giveAt+".topic", "a give names the topic given: write `topic: <topic>`")
				rec = false
			}
			// A THING A GIVE NAMES (rpg-project#1409): `to: <prop id>` writes in
			// it, `from: <prop id>` reads it. A prop id that is also a who-word
			// is ambiguous wherever a give names it, so it is refused rather
			// than guessed.
			thing, key := g.To, "to"
			if g.From != "" {
				thing, key = g.From, "from"
			}
			writes, reads := g.From == "" && things[g.To], g.From != ""
			switch {
			case things[thing] && isWhoWord(thing):
				add(giveAt+"."+key, fmt.Sprintf("`%s` is both a prop of this site and a who-word: a give cannot tell which is meant, so rename the prop", thing))
				rec, writes, reads = false, false, false
			case reads:
				rec = readOfAThing(giveAt, g, things, add) && rec
			case writes:
			case !slices.Contains(encounter.WhoWordsIn(encounter.WhoInStateGiveTo), g.To):
				said := []string{}
				for _, w := range encounter.WhoWordsIn(encounter.WhoInStateGiveTo) {
					wd, _ := encounter.WhoWordAt(encounter.WhoInStateGiveTo, w)
					said = append(said, fmt.Sprintf("`to: %s`, %s", w, wd.Label))
				}
				if !isWhoWord(g.To) {
					add(giveAt+".to", fmt.Sprintf("`%s` is not a prop of this site: a state's note is given %s, or `to: <a prop's id>`, a prop of this site it writes in",
						g.To, strings.Join(said, ", or ")))
				} else {
					add(giveAt+".to", "a state's note is given "+strings.Join(said, ", or "))
				}
				rec = false
			}
			if !reads && !slices.Contains(encounter.WhoWordsIn(encounter.WhoInStateGiveAbout), g.About) {
				add(giveAt+".about", subjectsSentence(encounter.WhoInStateGiveAbout))
				rec = false
			}
			if g.HeardBy != "" {
				if writes || reads {
					add(giveAt+".heard_by", "a note written in a thing is said to nobody, so nobody hears it: omit heard_by")
				} else {
					add(giveAt+".heard_by", "a state's note has no line, so nobody else hears it: omit heard_by")
				}
				rec = false
			}
			if rec && !reads {
				for _, on := range entering {
					if names, judged := naming.names(on); judged && !names {
						add(giveAt+".about", fmt.Sprintf("%q is entered on `%s`, which names nobody, so `%s` has no one to be about: "+
							"it is read on %s", state, on, g.About, joinTableWords(naming.words(), "and")))
						rec = false
						break
					}
				}
			}
			if rec && writes {
				out[state] = append(out[state], encounter.Consequence{Recognize: &encounter.Recognition{
					Topic: encounter.TopicID(g.Topic), As: g.As, In: encounter.PropID(g.To), About: encounter.RecognitionSubjects(g.About),
				}})
			} else if rec && reads {
				out[state] = append(out[state], encounter.Consequence{Recognize: &encounter.Recognition{
					Topic: encounter.TopicID(g.Topic), Holder: encounter.RecognitionHolder(g.To), From: encounter.PropID(g.From),
				}})
			} else if rec {
				out[state] = append(out[state], encounter.Consequence{Recognize: &encounter.Recognition{
					Topic: encounter.TopicID(g.Topic), As: g.As, Holder: encounter.RecognitionHolder(g.To), About: encounter.RecognitionSubjects(g.About),
				}})
			}
		}
	}
	return out
}

// stateStatusOf judges a state's `apply_status:` at its own path
// (rpg-project#989) as a row's is judged ([grammar.applyStatus]), but for the
// words a state may say: `status` an id (whether the world has it is the
// host's to check, statuses.go), `to` a word of
// [encounter.WhoInStateApplyStatusTo], `until` a number of rounds in range,
// and, as for a note, every beat entering the state naming someone. It returns
// the spec when it is sound.
func stateStatusOf(
	at string, a ApplyStatusSpec, state string, entering []string, naming beatNaming, add errSink,
) (ApplyStatusSpec, bool) {
	sound := true
	fail := func(path, message string) { sound = false; add(path, message) }
	if a.short != "" {
		fail(at, fmt.Sprintf("apply_status names who receives it: write apply_status: { status: %s, to: the_one_named }", a.short))
		return a, false
	}
	for _, key := range a.others {
		fail(at+"."+key, fmt.Sprintf("apply_status takes `status`, `to`, `until` and `place`, not `%s`", key))
	}
	if a.Until != nil {
		(&grammar{add: fail}).until(at+".until", a.Until)
	}
	for _, key := range a.notWords {
		fail(at+"."+key, fmt.Sprintf("apply_status's `%s` is one word, not a list or a mapping", key))
	}
	if len(a.notWords) > 0 {
		return a, false
	}
	// The region a `place` names is judged with the site's regions
	// ([statePlaceRegions]); a definition alone knows none.
	placeDefects(at+".place", a, nil, fail)
	if a.Status == "" {
		fail(at+".status", "apply_status names the status given: write `status: <id>`, the id of a status of the world's list or the rulebook's")
	}
	if _, ok := encounter.WhoWordAt(encounter.WhoInStateApplyStatusTo, a.To); !ok {
		said := []string{}
		for _, w := range encounter.WhoWordsIn(encounter.WhoInStateApplyStatusTo) {
			wd, _ := encounter.WhoWordAt(encounter.WhoInStateApplyStatusTo, w)
			said = append(said, fmt.Sprintf("`%s`, %s", w, wd.Label))
		}
		lead := "apply_status names who receives it"
		if a.To != "" {
			lead = fmt.Sprintf("%q is not who a state's status can be given to", a.To)
		}
		fail(at+".to", fmt.Sprintf("%s: write `to:` as %s", lead, strings.Join(said, ", or ")))
		return a, false
	}
	for _, on := range entering {
		if names, judged := naming.names(on); judged && !names {
			fail(at+".to", fmt.Sprintf("%q is entered on `%s`, which names nobody, so `%s` has no one to receive it: "+
				"it is read on %s", state, on, a.To, joinTableWords(naming.words(), "and")))
			break
		}
	}
	return a, sound
}

// outcomesWithSenders judges every definition's state outcomes once the senders
// are built, so a state entered on a sender's naming moment may carry a note or a
// status about the one named, and one entered on a moment that names nobody is
// refused (decode left such beats alone). A definition no creature uses is
// judged too. The first refusal is the compile's, at the path decode would
// have said.
func outcomesWithSenders(spec *SingleRoomSpec, senders *siteSenders) error {
	things := roomPropIDs(spec)
	for _, id := range sortedKeys(spec.BehaviorDefinitions) {
		def := spec.BehaviorDefinitions[id]
		if def.Recipe == nil || len(def.Outcomes) == 0 {
			continue
		}
		var recipe machine.Recipe
		if err := decodeBehaviorValue(def.Recipe, &recipe); err != nil {
			continue
		}
		var first *FieldError
		stateOutcomesOf(id, def, &recipe, things, senders.naming(), func(at, message string) {
			if first == nil {
				first = &FieldError{Path: at, Message: message}
			}
		})
		if first != nil {
			return singleRoomCompileError(first.Path, first.Message)
		}
	}

	return nil
}

// beatNaming judges whether the beat a state is entered on names someone, the
// world's beats by the table and a sender's moment by the sender: the senders
// the site was given are the one source of the second
// ([encounter.NamingBeats]). At decode they are not known (they are built from
// the compiled tables), so a beat that is not the world's is not judged there
// and is judged at the compile ([outcomesWithSenders]).
type beatNaming struct {
	// known is whether the senders are built: false at decode.
	known   bool
	senders []encounter.Sender
}

// names is whether on names someone, and judged whether the answer is final:
// false only at decode, for a word that is no beat of the world's.
func (n beatNaming) names(on string) (names, judged bool) {
	if b, ok := encounter.BeatWordOf(on); ok {
		return b.Names, true
	}
	if !n.known {
		return false, false
	}

	return slices.Contains(encounter.NamingBeats(n.senders), on), true
}

// words is where a note about the one named is read, in the sentences that say
// so: the world's naming beats, then the senders' naming moments.
func (n beatNaming) words() []string {
	return encounter.NamingBeats(n.senders)
}

// isWhoWord reports whether word is a who-word anywhere the engine's table
// writes one (rpg-project#1001).
func isWhoWord(word string) bool {
	for _, w := range encounter.WhoWords() {
		if w.Word == word {
			return true
		}
	}

	return false
}

// readOfAThing judges `give: { topic, from: <prop>, to: itself }` at its path
// (rpg-project#1409) and reports whether it is fit to lower. The one place
// the read's sentences are written.
func readOfAThing(giveAt string, g *GiveSpec, things map[string]bool, add errSink) bool {
	ok := true
	switch {
	case !things[g.From]:
		add(giveAt+".from", fmt.Sprintf("`%s` is not a prop of this site: a state reads a thing the site declares", g.From))
		ok = false
	case g.To != encounter.WhoItself:
		add(giveAt+".to", "a read is given `to: itself`: what a thing is read for, the creature whose machine stepped keeps")
		ok = false
	}
	if g.As != "" {
		add(giveAt+".as", "a read takes the thing's notes as they were written: omit as")
		ok = false
	}
	if g.About != "" {
		add(giveAt+".about", "a read takes the thing's notes about everyone it has them about: omit about")
		ok = false
	}

	return ok
}

// guardWords are the keys a routine's `when` reads, as the machine writes
// them: the json tags of [machine.Guard], so a word the machine gains is in the
// sentence the day it does.
var guardWords = jsonKeysOf(reflect.TypeOf(machine.Guard{}))

// guardBodyKeys are the keys each guard word that holds a body takes, from the
// json tags of the machine's own leaf types.
var guardBodyKeys = map[string][]string{
	"fact":   jsonKeysOf(reflect.TypeOf(machine.FactLeaf{})),
	"scope":  jsonKeysOf(reflect.TypeOf(machine.ScopeLeaf{})),
	"rounds": jsonKeysOf(reflect.TypeOf(machine.RoundsLeaf{})),
}

// jsonKeysOf is a struct's json keys in field order.
func jsonKeysOf(t reflect.Type) []string {
	var keys []string
	for i := 0; i < t.NumField(); i++ {
		if name, _, _ := strings.Cut(t.Field(i).Tag.Get("json"), ","); name != "" && name != "-" {
			keys = append(keys, name)
		}
	}

	return keys
}

// unknownMember reads the machine's refusal of an object key: the key, and the
// JSON pointer of the object that did not take it.
var unknownMember = regexp.MustCompile(`unknown object member name "([^"]+)" within "([^"]*)"`)

// whenLevel is a pointer that ends AT a guard: the transition's `when`, or a
// guard nested under it by not, all or any.
var whenLevel = regexp.MustCompile(`/when(/not|/all/[0-9]+|/any/[0-9]+)*$`)

// whenBody is a pointer that ends in the body of a guard word that has one.
var whenBody = regexp.MustCompile(`/when(?:/not|/all/[0-9]+|/any/[0-9]+)*/(fact|scope|rounds)$`)

// unknownGuardWord is the word the machine refused AT a guard of a routine's
// `when`, read out of its error, and whether the error was that refusal. A key
// refused inside a word's body is not this: see [unknownGuardBodyKey].
func unknownGuardWord(msg string) (string, bool) {
	m := unknownMember.FindStringSubmatch(msg)
	if m == nil || !whenLevel.MatchString(m[2]) {
		return "", false
	}

	return m[1], true
}

// unknownGuardBodyKey is the key the machine refused inside the body of a
// guard word, and that word.
func unknownGuardBodyKey(msg string) (key, body string, ok bool) {
	m := unknownMember.FindStringSubmatch(msg)
	if m == nil {
		return "", "", false
	}
	at := whenBody.FindStringSubmatch(m[2])
	if at == nil {
		return "", "", false
	}

	return m[1], at[1], true
}

// unknownGuardBodyKeySentence says which word's body did not take a key, and
// the keys that body takes.
func unknownGuardBodyKeySentence(key, body string) string {
	return fmt.Sprintf("`%s` is not a key of `%s` in a routine's `when`: it takes %s",
		key, body, strings.Join(guardBodyKeys[body], ", "))
}

// unknownGuardWordSentence says, in an author's words, that a routine's `when`
// does not read a word, and the words it does.
func unknownGuardWordSentence(word string) string {
	out := fmt.Sprintf("`%s` is not a word a routine's `when` reads: they are %s", word, strings.Join(guardWords, ", "))
	if word == "status" {
		out += "; to ask whether the creature holds a status, write { fact: { name: status:<id>, value: true, op: eq } }"
	}

	return out
}

// statePlaceRegions refuses a state's `apply_status` whose `place` is not a
// region of the site (rpg-project#1932), at its path, naming the nearest
// regions: the region check [stateStatusOf] leaves to the site, which knows
// its regions. A blank `place` is [stateStatusOf]'s, refused there once.
func statePlaceRegions(s *SingleRoomSpec, regions map[string]bool, add errSink) {
	for _, id := range sortedKeys(s.BehaviorDefinitions) {
		def := s.BehaviorDefinitions[id]
		for _, state := range sortedKeys(def.Outcomes) {
			for i, c := range def.Outcomes[state] {
				if a := c.ApplyStatus; a != nil && !a.blankPlace && len(a.notWords) == 0 {
					placeDefects(fmt.Sprintf("behaviorDefinitions.%s.outcomes.%s[%d].apply_status.place", id, state, i), *a, regions, add)
				}
			}
		}
	}
}

// behaviorStatusNames records every status the site's behaviour
// definitions name, at its path (statuses.go): a step's `on:
// status_given:<id>` or `status_ended:<id>`, a guard's `status:<id>`, and a
// state's `apply_status.status`. Whether the world has each is the host's to
// check; a blank id is refused where it is judged. Case-exact, as the
// runtime match is.
func behaviorStatusNames(s *SingleRoomSpec, name nameSink) {
	for _, id := range sortedKeys(s.BehaviorDefinitions) {
		def := s.BehaviorDefinitions[id]
		for _, state := range sortedKeys(def.Outcomes) {
			for i, c := range def.Outcomes[state] {
				if c.ApplyStatus != nil {
					name.give(fmt.Sprintf("behaviorDefinitions.%s.outcomes.%s[%d].apply_status.status", id, state, i),
						c.ApplyStatus.Status, c.ApplyStatus.Place)
				}
			}
		}
		if def.Recipe == nil {
			continue
		}
		var recipe machine.Recipe
		if err := json.Unmarshal(def.Recipe.raw, &recipe); err != nil {
			continue
		}
		for _, state := range sortedKeys(recipe.States) {
			for i, t := range recipe.States[state].Transitions {
				at := fmt.Sprintf("behaviorDefinitions.%s.recipe.states.%s.transitions[%d].when", id, state, i)
				onAt := fmt.Sprintf("behaviorDefinitions.%s.recipe.states.%s.transitions[%d].on", id, state, i)
				for _, prefix := range []string{encounter.StatusGivenBeat, encounter.StatusEndedBeat} {
					if status, ok := strings.CutPrefix(string(t.On), prefix); ok && status != "" {
						name.name(onAt, status)
					}
				}
				for _, status := range guardStatuses(t.When) {
					name.name(at, status)
				}
			}
		}
	}
}

// guardStatuses is every status id a guard asks about, in written order.
func guardStatuses(g *machine.Guard) []string {
	if g == nil {
		return nil
	}
	var out []string
	if g.Fact != nil {
		if id, ok := strings.CutPrefix(string(g.Fact.Name), string(encounter.MachineStatus(""))); ok && id != "" {
			out = append(out, id)
		}
	}
	out = append(out, guardStatuses(g.Not)...)
	for i := range g.All {
		out = append(out, guardStatuses(&g.All[i])...)
	}
	for i := range g.Any {
		out = append(out, guardStatuses(&g.Any[i])...)
	}

	return out
}

// statePlayWord is the retired content word on a routine's state that named the
// list a game's ask was answered from: `play: wild`.
const statePlayWord = "play"

// stateAnswersWord is the retired machine word on a state that named the list a
// host's ask was answered from.
const stateAnswersWord = "answers"

// statesWritingAnswers is the states of a native recipe that write the retired
// `answers:` key, with any value (an empty one too), sorted.
func statesWritingAnswers(recipe []byte) []string {
	var node struct {
		States map[string]map[string]jsontext.Value `json:"states"`
	}
	if err := json.Unmarshal(recipe, &node); err != nil {
		return nil
	}
	var out []string
	for _, name := range sortedKeys(node.States) {
		if _, written := node.States[name][stateAnswersWord]; written {
			out = append(out, name)
		}
	}

	return out
}

// statesWritingPlay is the states of a native recipe that write the retired
// `play:` word, sorted.
func statesWritingPlay(recipe []byte) []string {
	var node struct {
		States map[string]map[string]jsontext.Value `json:"states"`
	}
	if err := json.Unmarshal(recipe, &node); err != nil {
		return nil
	}
	var out []string
	for _, name := range sortedKeys(node.States) {
		if _, written := node.States[name][statePlayWord]; written {
			out = append(out, name)
		}
	}

	return out
}

// behaviorsState is whether any routine of the input has a list that states
// its sender.
func behaviorsState(in *encounter.BehaviorInput) bool {
	return slices.ContainsFunc(in.Instances, func(b encounter.BoundBehavior) bool { return len(b.Lists) > 0 })
}

// statedNativeList is the first list of a sequence's native body that is an
// object, not an array of rows: the shape a stated list is written in, which
// the native form has no word for.
func statedNativeList(body []byte) (string, bool) {
	var parsed struct {
		Table map[string]jsontext.Value `json:"table"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", false
	}
	for _, key := range sortedKeys(parsed.Table) {
		if bytes.HasPrefix(bytes.TrimSpace(parsed.Table[key]), []byte("{")) {
			return key, true
		}
	}

	return "", false
}

// writesAStatedList is whether a definition's written table has a list written
// as an object (`{ from, rows }`) rather than an array of rows.
func writesAStatedList(table []byte) bool {
	var lists map[string]jsontext.Value
	if err := json.Unmarshal(table, &lists); err != nil {
		return false
	}
	for _, list := range lists {
		if bytes.HasPrefix(bytes.TrimSpace(list), []byte("{")) {
			return true
		}
	}

	return false
}
