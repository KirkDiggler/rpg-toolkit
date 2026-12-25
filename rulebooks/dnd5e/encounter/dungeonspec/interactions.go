// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// interactions.go is what a line's row and a machine's state GIVE: the note
// (`give:`), the topics the document gives and the values they carry, and the
// guards that wait on them. The root `interactions:` key it once held is
// retired (rpg-project#989, road step 8).

// givingOf judges one authored `give:` at its path, wherever it hangs (a
// line's success or failure row; rpg-project#928, #929, #932, #1005), and lowers it to the engine's [encounter.Recognition].
// `heard_by` is written on any line, with or without an interaction: it is
// heard by whoever caught the line's words (rpg-project#1381), so whether the
// place names an interaction (the bool) no longer changes what is refused.
func givingOf(at string, r *GiveSpec, _ bool, fail func(at, message string)) encounter.Recognition {
	if r.Topic == "" {
		fail(at+".topic", "a give names the topic given: write `topic: <topic>`")
	}
	// THE WHO-WORDS ARE THE PUBLISHED LIST'S (encounter.WhoWords,
	// rpg-project#1001): what `to`, `about` and `heard_by` accept is what
	// the list allows there, so the read-back cannot name another.
	// A ROW GIVES TO THE ONE SPOKEN TO AND READS NOTHING (rpg-project#1409):
	// `from:` is a state's word, so a row naming it is refused, never dropped.
	if r.From != "" {
		fail(at+".from", "a line's row gives a note to the creature the line was said to and cannot read a thing: omit from")
	}
	tos, abouts, hearers := encounter.WhoWordsIn(encounter.WhoInGiveTo), encounter.WhoWordsIn(encounter.WhoInGiveAbout),
		encounter.WhoWordsIn(encounter.WhoInGiveHeardBy)
	if !slices.Contains(tos, r.To) {
		fail(at+".to", fmt.Sprintf("a topic is given `to: %s`, the creature the line was said to", strings.Join(tos, "`, `")))
	}
	if !slices.Contains(abouts, r.About) {
		fail(at+".about", subjectsSentence(encounter.WhoInGiveAbout))
	}
	switch {
	case r.HeardBy != "" && !slices.Contains(hearers, r.HeardBy):
		fail(at+".heard_by", fmt.Sprintf("the hearers are `%s`, or omit it for nobody", strings.Join(hearers, "`, `")))
	}
	return encounter.Recognition{
		Topic: encounter.TopicID(r.Topic), As: r.As, Holder: encounter.RecognitionHolder(r.To),
		About: encounter.RecognitionSubjects(r.About), HeardBy: encounter.RecognitionHearers(r.HeardBy),
	}
}

// The sentences an entry that gives a thing is refused with (rpg-project#1451).
const (
	errThingGoesToTheSpeaker = "an item or coins is given `to: speaker`, the one who said the line"
	errGiveNamesOneKind      = "a give names one of `topic`, `item` or `coins`, not two"
	errStateGivesNoThing     = "only a line's row gives a thing for now: a state's give is a note"

	// The sentences a held thing handed over is refused with (rpg-project#1496).
	errHeldThingGoesToTheSpeaker = "a held thing is given `to: speaker`, the one who said the line"
	errGiveNamesOneKindWithProp  = "a give names one of `topic`, `item`, `coins` or `prop`, not two"
	errPropHandsNothing          = "a thing cannot hand a thing over: a line said to a creature hands over what the creature or the speaker holds"
	errStateHandsNothing         = "only a line's row hands a thing over: a state's give is a note"
)

// heldThingRefusal judges a prop id a row hands over, as `what` names the word
// (give or take): a prop of this site, and one bound holdable, which is what a
// thing a creature or a member can hold is. Empty when it is. props is every
// prop of the site by id, with whether it is holdable.
func heldThingRefusal(what, id string, props map[string]bool) string {
	holdable, exists := props[id]
	switch {
	case !exists:
		return fmt.Sprintf("%s %q, and this dungeon has no prop with that id", what, id)
	case !holdable:
		return fmt.Sprintf("%s the prop %q, which is not holdable: bind it holdable: true to have a thing handed over", what, id)
	}

	return ""
}

// givesAThing reports whether a give entry names an item or coins.
func givesAThing(r *GiveSpec) bool {
	return r.Item != "" || r.Coins != "" || r.Prop != "" || r.thingWritten
}

// thingGivingOf judges one entry that gives an item or coins, at its path, and
// lowers it to the engine's [encounter.Consequence]. An item names an entry of
// the site's `customItems`; coins have the shape the encounter checks; either
// goes `to: speaker` and takes nothing else a note takes: nothing is noted
// about anyone, so `as`, `about`, `heard_by` and `from` are refused, never
// dropped.
func thingGivingOf(at string, r *GiveSpec, items map[string]bool, itemBlocks map[string]json.RawMessage,
	props map[string]bool, fail func(at, message string)) encounter.Consequence {
	if r.Prop != "" {
		return heldThingGivingOf(at, r, props, fail)
	}
	if r.Topic != "" {
		fail(at, errGiveNamesOneKind)
	}
	coins := r.Coins != "" || (r.thingWritten && r.Item == "")
	if r.Item != "" && r.Coins != "" {
		fail(at, errGiveNamesOneKind)
	}
	if r.To != "speaker" {
		fail(at+".to", errThingGoesToTheSpeaker)
	}
	for _, word := range []struct{ key, value string }{{"as", r.As}, {"about", r.About}, {"heard_by", r.HeardBy}, {"from", r.From}} {
		if word.value != "" {
			fail(at+"."+word.key, fmt.Sprintf("an item or coins has no `%s`: it is given to the speaker and nothing is noted", word.key))
		}
	}
	if coins {
		if refusal := encounter.CoinsRefusal(r.Coins); refusal != "" {
			fail(at+".coins", refusal)
		}

		return encounter.Consequence{Coins: strings.TrimSpace(r.Coins)}
	}
	if !items[r.Item] {
		fail(at+".item", fmt.Sprintf("give names the item %q, and no custom item in this site has that id (%s)", r.Item, declaredItemList(items)))
	}
	grant := itemGrantOf(r.Item, itemBlocks)

	return encounter.Consequence{Item: &grant}
}

// heldThingGivingOf judges one entry that has the creature spoken to hand the
// speaker a prop it holds (rpg-project#1496): exactly one of `topic`, `item`,
// `coins` and `prop`, `to: speaker`, no note's words, and a holdable prop of
// this site. It lowers to the encounter's [encounter.Consequence].
func heldThingGivingOf(at string, r *GiveSpec, props map[string]bool, fail func(at, message string)) encounter.Consequence {
	if r.Topic != "" || r.Item != "" || r.Coins != "" || r.thingWritten {
		fail(at, errGiveNamesOneKindWithProp)
	}
	if r.To != "speaker" {
		fail(at+".to", errHeldThingGoesToTheSpeaker)
	}
	for _, word := range []struct{ key, value string }{{"as", r.As}, {"about", r.About}, {"heard_by", r.HeardBy}, {"from", r.From}} {
		if word.value != "" {
			fail(at+"."+word.key, fmt.Sprintf("a held thing has no `%s`: it is handed to the speaker and nothing is noted", word.key))
		}
	}
	if refusal := heldThingRefusal("give hands over", r.Prop, props); refusal != "" {
		fail(at+".prop", refusal)
	}

	return encounter.Consequence{Prop: encounter.PropID(r.Prop)}
}

// subjectsSentence says whom a note may be about where the who-word table
// allows `about`, joined from the table whatever it holds: each word with its
// label. THE ONE SENTENCE a conversation's give and a machine state's give
// share.
func subjectsSentence(place string) string {
	said := []string{}
	for _, w := range encounter.WhoWordsIn(place) {
		wd, _ := encounter.WhoWordAt(place, w)
		said = append(said, fmt.Sprintf("`%s`, %s", w, wd.Label))
	}
	return "the subjects are " + strings.Join(said, ", or ")
}

// lineGrantedTopics is every topic a line's success or failure row gives
// (rpg-project#929, #932), read straight off the document: a creature's own lines
// and its faction's, and every topic a behaviour definition's `outcomes` give
// on entering a state (rpg-project#989), since a topic a state gives counts as
// given.
func lineGrantedTopics(s *SingleRoomSpec) map[string]bool {
	out := map[string]bool{}
	for _, def := range s.BehaviorDefinitions {
		for _, consequences := range def.Outcomes {
			for _, c := range consequences {
				// A READ GIVES NO VALUE OF ITS OWN (rpg-project#1409): it takes the one written.
				if c.Give != nil && c.Give.Topic != "" && c.Give.From == "" {
					out[c.Give.Topic] = true
				}
			}
		}
	}
	add := func(options []OptionSpec) {
		for _, o := range options {
			for _, row := range slices.Concat(o.Success, o.Failure) {
				if row.Give != nil {
					for _, note := range row.Give.Notes {
						if note.Topic != "" {
							out[note.Topic] = true
						}
					}
				}
			}
		}
	}
	for _, b := range s.Room.Gameplay.MonsterBindings {
		add(b.Options)
	}
	for _, f := range s.Factions {
		add(f.Options)
	}
	// A TABLE'S CAUGHT TOPIC IS GIVEN (rpg-project#1527): a seat that beat a cheat
	// comes to hold it, so a beat that waits for it and a line that asks for it
	// can compile.
	for _, t := range s.GameTables {
		if t.CaughtTopic != "" {
			out[t.CaughtTopic] = true
		}
	}
	return out
}

// grantedTopicsOf is every topic the document gives — a line's success and
// failure rows and a state's outcomes — read straight off it: the topics a
// post's `pass` may ask `noted` of.
func grantedTopicsOf(s *SingleRoomSpec) map[string]bool {
	return lineGrantedTopics(s)
}

// guardWordsWithSenders is the guard words of every definition's recipe judged
// with the senders the site was given: a `noted:` guard is read on a sender's
// naming moment as on a world beat that names one, the same set bind and the
// public check read. The first refusal is the compile's, at the path decode
// would have said; no senders is the world's beats only.
func guardWordsWithSenders(spec *SingleRoomSpec, senders []encounter.Sender) error {
	for _, id := range sortedKeys(spec.BehaviorDefinitions) {
		def := spec.BehaviorDefinitions[id]
		if def.Recipe == nil {
			continue
		}
		var recipe machine.Recipe
		if err := json.Unmarshal(def.Recipe.raw, &recipe); err != nil {
			continue
		}
		for _, state := range sortedKeys(recipe.States) {
			for i, t := range recipe.States[state].Transitions {
				if encounter.IsWorldBeat(t.On) {
					continue // judged at decode, once
				}
				refusal, leaf := encounter.GuardWordsRefusalWith(&encounter.GuardWordsInput{On: t.On, Guard: t.When, Senders: senders})
				if refusal != "" {
					at := fmt.Sprintf("behaviorDefinitions.%s.recipe.states.%s.transitions[%d]", id, state, i)

					return singleRoomCompileError(at+leafPath(leaf), refusal)
				}
			}
		}
	}

	return nil
}

// topicGuards refuses a routine waiting on a topic nothing in the document
// gives (rpg-project#929): a `noted.anyone:<topic>` guard in a behavior
// definition's recipe whose topic no outcome and no line's row gives could
// never be true, so the transition could never fire. Refused at the
// definition's recipe; the transition itself is the compiler's to name
// beyond that. A guard still written in the retired `topic:<id>` is refused
// naming the new word (rpg-project#1005), in a recipe or a sequence's body;
// a `heard.claim` or a `noted:<topic>` on a beat that does not carry what
// it reads is refused in the engine's sentence ([encounter.GuardWordsRefusal],
// rpg-project#1000).
func topicGuards(s *SingleRoomSpec, add errSink) {
	granted, values := grantedTopicsOf(s), givenValuesOf(s)
	for _, id := range sortedKeys(s.BehaviorDefinitions) {
		def := s.BehaviorDefinitions[id]
		if def.Body != nil && bytes.Contains(def.Body.raw, []byte(`"`+retiredTopicGuardPrefix)) {
			var body any
			if err := json.Unmarshal(def.Body.raw, &body); err == nil {
				for _, name := range retiredGuardNames(body) {
					add(fmt.Sprintf("behaviorDefinitions.%s.body", id), topicGuardRetired(name))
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
				// A GUARD THAT READS THE BEAT reads one that carries it
				// (rpg-project#1000), in the engine's own sentence.
				//
				// AT DECODE THE SENDERS ARE NOT KNOWN (they are built from the
				// compiled tables), so a beat that is not the world's may be a
				// sender's moment: it is judged at the compile, with the senders
				// ([guardWordsWithSenders]).
				if encounter.IsWorldBeat(t.On) {
					if refusal, leaf := encounter.GuardWordsRefusalAt(t.On, t.When); refusal != "" {
						add(strings.TrimSuffix(at, ".when")+leafPath(leaf), refusal)
					}
				}
				// A BEAT THAT WAITS FOR ONE TOPIC (rpg-project#1413): `on: topic:<id>`
				// for a topic nothing gives could never wake, so it is refused. It is
				// the beat, written under `on`; the guard of the same text is
				// refused below, by where it is written.
				if id, ok := strings.CutPrefix(string(t.On), "topic:"); ok && id != "" && !granted[id] {
					add(strings.TrimSuffix(at, ".when")+".on", fmt.Sprintf("%q is a topic no line's success or failure row and "+
						"no routine's state gives, so no telling could ever wake this step", id))
				}
				held, retired, valued := guardTopics(t.When)
				for _, name := range retired {
					add(at, topicGuardRetired(name))
				}
				for _, topic := range held {
					if !granted[topic] {
						add(at, fmt.Sprintf("%q is a topic no line's success or failure row and no routine's state gives, "+
							"so nobody could ever note it", topic))
					}
				}
				// A VALUE NOTHING GIVES (rpg-project#1007): a topic given, but
				// never as the value the step waits for.
				for _, v := range valued {
					if granted[v.topic] && !values.givesAs(v.topic, v.as) {
						add(at, errNothingGivesValue("this step", v.topic, v.as))
					}
				}
			}
		}
	}
}

// retiredTopicGuardPrefix is the guard fact a machine asked about anybody
// with before rpg-project#1005. The engine still reads it in a saved run's
// recipe; content may no longer write it.
const retiredTopicGuardPrefix = "topic:"

// topicGuardRetired is the sentence a content guard still written
// `topic:<id>` is refused with.
func topicGuardRetired(name string) string {
	id := strings.TrimPrefix(name, retiredTopicGuardPrefix)
	return fmt.Sprintf("`%s` is now `%s%s`: a machine asks whether the creature has noted %q about anyone with `%s<topic>`",
		name, notedAnyonePrefix, id, id, notedAnyonePrefix)
}

// guardTopics is every topic a guard asks `noted.anyone:<topic>`,
// `noted:<topic>` (rpg-project#1000) or `noted.as:<topic>` (rpg-project#1007)
// of, nested included, every value a `noted.as:<topic>` waits for, and every
// guard fact still written in the retired `topic:<id>`.
func guardTopics(g *machine.Guard) (held, retired []string, valued []topicValue) {
	if g == nil {
		return nil, nil, nil
	}
	if g.Fact != nil {
		name := string(g.Fact.Name)
		if id, ok := strings.CutPrefix(name, string(encounter.MachineNotedAs(""))); ok && id != "" {
			held = append(held, id)
			if as, isWord := g.Fact.Value.(string); isWord && as != "" {
				valued = append(valued, topicValue{topic: id, as: as})
			}
		}
		if id, ok := strings.CutPrefix(name, notedAnyonePrefix); ok && id != "" {
			held = append(held, id)
		}
		if id, ok := strings.CutPrefix(name, string(encounter.MachineNoted(""))); ok && id != "" {
			held = append(held, id)
		}
		if id, ok := strings.CutPrefix(name, retiredTopicGuardPrefix); ok && id != "" {
			retired = append(retired, name)
		}
	}
	children := []*machine.Guard{g.Not}
	for i := range g.All {
		children = append(children, &g.All[i])
	}
	for i := range g.Any {
		children = append(children, &g.Any[i])
	}
	for _, c := range children {
		h, r, v := guardTopics(c)
		held, retired, valued = append(held, h...), append(retired, r...), append(valued, v...)
	}
	return held, retired, valued
}

// topicValue is one value a topic is given with or asked as; the empty value
// is a give with none.
type topicValue struct{ topic, as string }

// topicValues is every value each topic is given with, the document read
// straight off (rpg-project#1007): a topic with a value everywhere it is
// given, or nowhere. A give with none counts under the empty value.
type topicValues map[string]map[string]bool

// add records one give of topic as value.
func (v topicValues) add(topic, as string) {
	if v[topic] == nil {
		v[topic] = map[string]bool{}
	}
	v[topic][as] = true
}

// givesAs reports whether some give carries topic with exactly the value
// asked. A nil index gives nothing, and so judges nothing.
func (v topicValues) givesAs(topic, as string) bool { return v[topic][as] }

// givenAt is one give where it is written: the path of the give, its topic and
// its value.
type givenAt struct {
	at, topic, as string
}

// givesOf is every give the document writes, in file order, with the path of
// each: the lines' success and failure rows and a behaviour definition's
// state outcomes.
func givesOf(s *SingleRoomSpec) []givenAt {
	var out []givenAt
	for _, id := range sortedKeys(s.BehaviorDefinitions) {
		def := s.BehaviorDefinitions[id]
		for _, state := range sortedKeys(def.Outcomes) {
			for i, c := range def.Outcomes[state] {
				if c.Give != nil && c.Give.Topic != "" && c.Give.From == "" {
					at := fmt.Sprintf("behaviorDefinitions.%s.outcomes.%s[%d].give", id, state, i)
					out = append(out, givenAt{at: at, topic: c.Give.Topic, as: c.Give.As})
				}
			}
		}
	}
	lines := func(path string, options []OptionSpec) {
		for j, o := range options {
			for _, verdict := range []struct {
				key  string
				rows []AnswerSpec
			}{{"success", o.Success}, {"failure", o.Failure}} {
				for k, row := range verdict.rows {
					if row.Give == nil {
						continue
					}
					for n, note := range row.Give.Notes {
						if note.Topic == "" {
							continue
						}
						at := fmt.Sprintf("%s.options[%d].%s[%d].give", path, j, verdict.key, k)
						if row.Give.listed {
							at += fmt.Sprintf("[%d]", n)
						}
						out = append(out, givenAt{at: at, topic: note.Topic, as: note.As})
					}
				}
			}
		}
	}
	for _, id := range sortedKeys(s.Room.Gameplay.MonsterBindings) {
		lines("room.room.monsterBindings."+id, s.Room.Gameplay.MonsterBindings[id].Options)
	}
	for i, f := range s.Factions {
		lines(fmt.Sprintf("factions[%d]", i), f.Options)
	}
	return out
}

// givenValuesOf is every value each topic the document gives is given with.
func givenValuesOf(s *SingleRoomSpec) topicValues {
	out := topicValues{}
	for _, g := range givesOf(s) {
		out.add(g.topic, g.as)
	}
	return out
}

// topicValueRefusals refuses a value where the engine would (rpg-project#1007),
// at the `as` of the give that wrote it, in the engine's sentences: a topic
// given with a value in one place and with none in another.
func topicValueRefusals(s *SingleRoomSpec, add errSink) {
	gives := givesOf(s)
	values := topicValues{}
	for _, g := range gives {
		values.add(g.topic, g.as)
	}
	for _, g := range gives {
		switch {
		case g.as == "":
		case values[g.topic][""]:
			add(g.at+".as", fmt.Sprintf("the topic %q is given as %q in one place and with no value in another: "+
				"a topic has a value everywhere it is given, or nowhere", g.topic, g.as))
		}
	}
}

// errNothingGivesValue is the sentence for a question about a value no give of
// the topic carries, in the engine's words.
func errNothingGivesValue(what, topic, as string) string {
	return fmt.Sprintf("%s asks whether %q is noted as %q, and nothing gives it that value", what, topic, as)
}

// retiredGuardNames is every guard fact name in a decoded native value still
// written in the retired `topic:<id>`.
func retiredGuardNames(node any) []string {
	var out []string
	switch v := node.(type) {
	case map[string]any:
		if fact, ok := v["fact"].(map[string]any); ok {
			if name, ok := fact["name"].(string); ok && strings.HasPrefix(name, retiredTopicGuardPrefix) &&
				len(name) > len(retiredTopicGuardPrefix) {
				out = append(out, name)
			}
		}
		for _, k := range sortedKeys(v) {
			out = append(out, retiredGuardNames(v[k])...)
		}
	case []any:
		for _, child := range v {
			out = append(out, retiredGuardNames(child)...)
		}
	}
	return out
}

// regionIDsOf is every region id the document declares.
func regionIDsOf(s *SingleRoomSpec) map[string]bool {
	out := map[string]bool{}
	for _, r := range s.Room.Gameplay.Regions {
		out[r.ID] = true
	}
	return out
}

// kinds is how many consequence kinds one outcome item names.
func kinds(c OutcomeSpec) int {
	n := 0
	for _, set := range []bool{c.Give != nil, c.ApplyStatus != nil, c.OpenPlace != "", c.ClosePlace != ""} {
		if set {
			n++
		}
	}
	return n
}
