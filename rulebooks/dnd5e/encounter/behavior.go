// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// BoundBehavior is one materialized attachment and its addressed completion
// vocabulary. Expansion/source resolution belongs to its producer, not play.
type BoundBehavior struct {
	Instance    behavior.InstanceSpec
	Completions map[behavior.AnswerKey]machine.Beat

	// Lists says which sender each list of the routine's table answers to.
	// A list it does not name is the world's, so a routine saved before
	// senders existed loads as it was.
	Lists map[behavior.AnswerKey]SenderName `json:"lists,omitempty"`

	// Selects says how a list of the routine's table selects its row
	// (rpg-project#1717): "first" takes the first row that holds, in authored
	// order; "roll" (and a list it does not name) draws by weight. It is saved
	// with the routine, so a run's lists select the way they were authored, and
	// a blob that names no method reads as roll. A list written as "roll" is
	// not named here: the form that never said "first" is the form that never
	// gained a field.
	Selects map[behavior.AnswerKey]behavior.Method `json:"selects,omitempty"`
}

// SelectMethodRefusal is the sentence for a selection method that is neither
// "roll" nor "first". The authoring dialect refuses a `select:` with it at the
// site and the engine refuses a bound routine's method with it at the door, so
// the two say one thing.
func SelectMethodRefusal(word string) string {
	return fmt.Sprintf("a list selects by %q (a weighted draw, the default) or %q (the first row that holds), not %q",
		behavior.MethodRoll, behavior.MethodFirst, word)
}

// checkSelects refuses a method that names no list of the routine's table, or
// one that is neither "roll" nor "first".
func checkSelects(spec *behavior.InstanceSpec, bound *BoundBehavior) error {
	for _, key := range slices.Sorted(maps.Keys(bound.Selects)) {
		if _, has := spec.Table[key]; !has {
			return fmt.Errorf("behaviors %q: a method is named for the list %q, and the routine has no such list: %w", spec.ID, key, ErrInvalidData)
		}
		if err := bound.Selects[key].Check(); err != nil {
			return fmt.Errorf("behaviors %q: the list %q: %s: %w", spec.ID, key, SelectMethodRefusal(string(bound.Selects[key])), ErrInvalidData)
		}
	}
	return nil
}

// BehaviorInput is an actor's ordered canonical composition. No instances means
// no ordinary policy. BodyInstance defaults only when there is one instance;
// state-bound blocking/posts with multiple instances must name their body source.
type BehaviorInput struct {
	Instances    []BoundBehavior
	BodyInstance string
}

// BehaviorData retains original materialized configuration separately from
// private progress. Loading it never consults current author source or expands
// a sequence. There is no second live creature-machine blob.
type BehaviorData struct {
	Definition   string                `json:"definition"`
	Instances    []BoundBehavior       `json:"instances"`
	BodyInstance string                `json:"body_instance,omitempty"`
	Progress     behavior.ComposerData `json:"progress"`
	// SymbolsRecorded is diagnostic bookkeeping for this immutable definition.
	SymbolsRecorded bool `json:"symbols_recorded,omitempty"`
}

// MarshalJSON preserves the canonical recipe encoding when EncounterData is
// written through encoding/json v1 by a host. The encoding is deterministic:
// a recipe's `states` and `table` maps come out in sorted key order, so an
// unchanged member writes the same bytes on every save, the promise the
// snapshot makes and every byte or digest comparison at the storage boundary
// stands on (rpg-project#897).
func (d BehaviorData) MarshalJSON() ([]byte, error) {
	type plain BehaviorData
	return json.Marshal(plain(d), json.Deterministic(true))
}

// UnmarshalJSON restores canonical scalar types in recipes before the loader
// validates configuration and progress. Invalid JSON is refused.
func (d *BehaviorData) UnmarshalJSON(raw []byte) error {
	type plain BehaviorData
	if err := refuseRetiredWords(raw); err != nil {
		return err
	}
	return json.Unmarshal(raw, (*plain)(d))
}

// refuseRetiredWords refuses a persisted behavior that still carries a word
// the table's side door used, BY NAME and with what to write instead, rather
// than reading past it: a state's `answers` ([RetiredStateAnswers]) and a
// row's `Play` ([RetiredPlay]). It reads the blob leniently into
// [retiredLocations] and checks every occurrence, so nothing before or beside
// a retired word hides it; any other member reads as it always did, and a
// shape the real decode refuses is left for it to refuse.
func refuseRetiredWords(raw []byte) error {
	var shadow retiredLocations
	if err := json.Unmarshal(raw, &shadow); err != nil {
		return nil
	}
	for i, bound := range shadow.Instances {
		for _, name := range slices.Sorted(maps.Keys(bound.Instance.Recipe.States)) {
			if answers := bound.Instance.Recipe.States[name].Answers; len(answers) > 0 && string(answers) != "null" {
				return fmt.Errorf("behaviors: instance %d, state %q names a list for a sender, which is retired: "+RetiredStateAnswers+": %w",
					i, name, ErrBadAnswer)
			}
		}
		for _, key := range slices.Sorted(maps.Keys(bound.Instance.Table)) {
			if where, found := playIn(bound.Instance.Table[key]); found {
				return fmt.Errorf("behaviors: instance %d, list %q, row %s names a `play`, which is retired: "+RetiredPlay+": %w",
					i, key, where, ErrBadAnswer)
			}
		}
	}
	return nil
}

// retiredLocations is the retired locations only; delete with the retired
// words. It names just the two places a retired word could still sit in a
// persisted behavior, so the refusal can check every occurrence; it is not the
// encounter owning the recipe's or the table's shape.
type retiredLocations struct {
	Instances []struct {
		Instance struct {
			Recipe struct {
				States map[string]struct {
					Answers jsontext.Value `json:"answers"`
				} `json:"states"`
			} `json:"recipe"`
			Table map[string][]retiredRow `json:"table"`
		}
	} `json:"instances"`
}

// retiredRow is a table row as far as a retired `Play` and its group's rows.
type retiredRow struct {
	Play string
	Rows []retiredRow
}

// playIn says where in rows a `Play` sits, as "3" or "3.1" down through groups.
func playIn(rows []retiredRow) (string, bool) {
	for i, row := range rows {
		if row.Play != "" {
			return strconv.Itoa(i), true
		}
		if where, found := playIn(row.Rows); found {
			return strconv.Itoa(i) + "." + where, true
		}
	}
	return "", false
}

// Delegated asks the encounter to make the ordinary behavior selection. It is
// not executable and cannot accompany an already-selected Decision.Pick.
type Delegated struct{}

func (Delegated) isTurnIntent() {}

// BehaviorDriver delegates ordinary choice without rolling. A compulsion/custom
// wrapper may return its concrete intent first through the same Driver seam.
type BehaviorDriver struct{}

// Act delegates; the encounter owns the actor's composition and opportunity.
func (BehaviorDriver) Act(MonsterView) (Decision, error) {
	return Decision{Intent: Delegated{}}, nil
}

type behaviorRuntime struct {
	definition      string
	input           BehaviorInput
	composer        *behavior.Composer
	byID            map[string]int
	symbolsRecorded bool
}

func newBehaviorRuntime(in *BehaviorInput, progress *behavior.ComposerData, senders SenderSet) (*behaviorRuntime, error) {
	return newBehaviorRuntimeFor(in, progress, senders, "")
}

// newBehaviorRuntimeFor is [newBehaviorRuntime] for the behaviours of one
// creature: a sender's rows are judged against him ([CheckRowInput.Creature]).
func newBehaviorRuntimeFor(in *BehaviorInput, progress *behavior.ComposerData, senders SenderSet, creature MemberID) (*behaviorRuntime, error) {
	owned := BehaviorInput{}
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return nil, fmt.Errorf("behaviors: %w", err)
		}
		if err := json.Unmarshal(raw, &owned); err != nil {
			return nil, fmt.Errorf("behaviors: %w", err)
		}
	}
	if owned.BodyInstance == "" && len(owned.Instances) == 1 {
		owned.BodyInstance = owned.Instances[0].Instance.ID
	}
	vocab := machineVocabulary()
	// A SENDER'S MOMENTS JOIN THE VOCABULARY a step may listen for
	// (rpg-project#1583): each is a whole, untimed word, so a sleeping machine
	// still steps on it, and one that names who it is about reads `noted:` of
	// that one.
	moments := senders.senderMoments()
	naming := senders.namingMoments()
	for word, b := range moments {
		vocab.Beats[machine.Beat(word)] = beatSpecOf(b)
	}
	completionBeats := map[machine.Beat]bool{}
	config := behavior.ComposerConfig{Vocabulary: vocab}
	byID := make(map[string]int, len(owned.Instances))
	for i, bound := range owned.Instances {
		spec := bound.Instance
		if _, duplicate := byID[spec.ID]; duplicate {
			return nil, fmt.Errorf("behaviors: duplicate attachment %q", spec.ID)
		}
		byID[spec.ID] = i
		// Generic machine/composer validation knows structure, not the
		// encounter's action authority. Observe-only inputs cannot request a
		// pick, even conditionally; barred is the explicit targeted exception.
		// THE PICK RULE IS THE TABLE'S ([MachineWords]: the `pick` act's
		// beats), and its sentence is joined from it.
		picks := pickWord.allowedOn()
		if err := checkListSenders(&spec, &bound, senders); err != nil {
			return nil, err
		}
		if err := checkPickBeats(&spec, bound.Lists, picks, moments, senders, creature); err != nil {
			return nil, err
		}
		// A GUARD THAT READS THE BEAT reads one that carries it
		// (rpg-project#1000): a claim on `heard`, a topic about someone
		// on a beat that names them.
		if err := guardWordsOf(&spec.Recipe, naming); err != nil {
			return nil, fmt.Errorf("behaviors %q %w", spec.ID, err)
		}
		if err := judgeLists(&spec, &bound, senders, moments, creature); err != nil {
			return nil, err
		}
		if err := checkSelects(&spec, &bound); err != nil {
			return nil, err
		}
		// "roll" NAMED OUT LOUD IS THE LIST THAT NEVER SAID: only "first" is kept,
		// so the saved form and the definition digest are the same either way.
		var firsts map[behavior.AnswerKey]behavior.Method
		for key, method := range bound.Selects {
			if method == behavior.MethodFirst {
				if firsts == nil {
					firsts = map[behavior.AnswerKey]behavior.Method{}
				}
				firsts[key] = method
			}
		}
		owned.Instances[i].Selects = firsts
		if len(firsts) > 0 {
			if config.Selects == nil {
				config.Selects = map[string]map[behavior.AnswerKey]behavior.Method{}
			}
			config.Selects[spec.ID] = maps.Clone(firsts)
		}
		for beat, definition := range vocabularyFor(&spec.Recipe).Beats {
			vocab.Beats[beat] = definition
		}
		for name, definition := range vocabularyFor(&spec.Recipe).Facts {
			vocab.Facts[name] = definition
		}
		for key, on := range bound.Completions {
			if on == "" || len(spec.Table[key]) == 0 {
				return nil, fmt.Errorf("behaviors %q: completion %q needs an existing table and beat", spec.ID, key)
			}
			if _, exists := vocab.Beats[on]; exists && !completionBeats[on] {
				return nil, fmt.Errorf("behaviors %q: completion %q collides with occurrence %q", spec.ID, key, on)
			}
			vocab.Beats[on] = machine.BeatSpec{}
			completionBeats[on] = true
			if err := validateCompletionRows(spec.Table[key]); err != nil {
				return nil, fmt.Errorf("behaviors %q completion %q: %w", spec.ID, key, err)
			}
		}
		config.Instances = append(config.Instances, spec)
	}
	if owned.BodyInstance != "" {
		if _, exists := byID[owned.BodyInstance]; !exists {
			return nil, fmt.Errorf("behaviors: unknown body instance %q", owned.BodyInstance)
		}
	}
	var composer *behavior.Composer
	var err error
	if progress == nil {
		composer, err = behavior.NewComposer(&config)
	} else {
		composer, err = behavior.LoadComposer(&behavior.LoadComposerInput{Config: config, Data: *progress})
	}
	if err != nil {
		if progress != nil {
			if why := selectChangeUnderRun(&config, progress); why != "" {
				return nil, fmt.Errorf("behaviors: %s: %w", why, err)
			}
		}
		return nil, fmt.Errorf("behaviors: %w", err)
	}
	raw, err := json.Marshal(owned, json.Deterministic(true))
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(raw)
	return &behaviorRuntime{input: owned, composer: composer, byID: byID, definition: hex.EncodeToString(digest[:])}, nil
}

func (b *behaviorRuntime) bodyRecipe() *machine.Recipe {
	if b == nil || b.input.BodyInstance == "" {
		return nil
	}
	return &b.input.Instances[b.byID[b.input.BodyInstance]].Instance.Recipe
}

func (m *memberRecord) bodyState() string {
	if m.behaviors == nil || m.behaviors.input.BodyInstance == "" {
		return ""
	}
	state, err := m.behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: m.behaviors.input.BodyInstance})
	if err != nil {
		panic(err) // installation/load validated the immutable body identity
	}
	return state.State
}

func (b *behaviorRuntime) toData() *BehaviorData {
	if b == nil || len(b.input.Instances) == 0 {
		return nil
	}
	// The configuration is plain canonical JSON already validated at ingress.
	// Round-tripping here detaches all recipe/table/reference data from callers.
	raw, err := json.Marshal(b.input)
	if err != nil {
		panic(err)
	}
	var detached BehaviorInput
	if err := json.Unmarshal(raw, &detached); err != nil {
		panic(err)
	}
	return &BehaviorData{Definition: b.definition, Instances: detached.Instances, BodyInstance: detached.BodyInstance, Progress: b.composer.ToData(), SymbolsRecorded: b.symbolsRecorded}
}

// checkPickBeats refuses a `pick` that its beat does not carry out. A world
// beat may pick only where the table says so ([MachineWords]), and only from a
// list that answers to the world; a sender's moment may pick only if its
// sender says it carries the answer out ([BeatWord.Picks], which its [MomentPickers]
// hook may refuse for the creature being checked), and only from a list that answers to
// that sender. Refused at the site, never dropped at run
// time (rpg-project#1583, "The sender").
func checkPickBeats(spec *behavior.InstanceSpec, lists map[behavior.AnswerKey]SenderName, picks []string, moments map[string]BeatWord, senders SenderSet, creature MemberID) error {
	for _, name := range slices.Sorted(maps.Keys(spec.Recipe.States)) {
		for index, transition := range spec.Recipe.States[name].Transitions {
			for j, act := range transition.Do {
				if act.Pick == "" {
					continue
				}
				if why := pickRefusal(transition.On, behavior.AnswerKey(act.Pick), lists, picks, moments, senders, creature); why != "" {
					return fmt.Errorf("behaviors %q %w", spec.ID, &StepRefusal{State: name, Transition: index,
						Leaf:    []machine.Segment{{Name: "do", Index: j, Indexed: true}},
						Message: why})
				}
			}
		}
	}
	return nil
}

// pickRefusal is why a step on beat may not pick list, or "" when it may.
func pickRefusal(on machine.Beat, list behavior.AnswerKey, lists map[behavior.AnswerKey]SenderName, picks []string, moments map[string]BeatWord, senders SenderSet, creature MemberID) string {
	owner := lists[list]
	if owner == "" {
		owner = SenderWorld
	}
	if moment, ok := moments[string(on)]; ok {
		// A SENDER THAT SAYS, PER CREATURE, WHETHER A MOMENT PICKS may only NARROW
		// the word ([MomentPickers]): it is asked only when the word picks, and may
		// refuse the pick for a creature, in its own words. A word that does not pick
		// stays not picking whatever the hook says, because the runtime ([Land]) decides
		// by the word and a pick accepted here would never be carried out.
		if moment.Picks {
			if picks, why, asked := momentPicksFor(senders, moment.Sender, string(on), creature); asked && !picks {
				if why == "" {
					return fmt.Sprintf("the moment %q does not pick for %s", on, creature)
				}

				return fmt.Sprintf("the moment %q does not pick for %s: %s", on, creature, why)
			}
		}
		switch {
		case !moment.Picks:
			return fmt.Sprintf("the moment %q is not carried out by %s: a step on it may not pick", on, moment.Sender)
		case owner != moment.Sender:
			return fmt.Sprintf("the moment %q is %s's and picks only from its lists, and the list %q answers to %s", on, moment.Sender, list, owner)
		}
		return ""
	}
	if !beatAllowed(picks, on) {
		return fmt.Sprintf("selection is only authorized on %s, not %q", joinWords(picks, "or"), on)
	}
	if owner != SenderWorld {
		return fmt.Sprintf("the world's moment %q picks only from the world's lists, and the list %q answers to %s", on, list, owner)
	}
	return ""
}

// checkListSenders refuses a list that answers to a sender nobody registered,
// asked first so a save that names a sender loads only where the host passes
// it, whatever else its moments would have refused.
func checkListSenders(spec *behavior.InstanceSpec, bound *BoundBehavior, senders SenderSet) error {
	for _, key := range slices.Sorted(maps.Keys(bound.Lists)) {
		if _, known := senders.Of(bound.Lists[key]); !known {
			return fmt.Errorf("behaviors %q: the list %q answers to the sender %q, and none by that name is registered: %w",
				spec.ID, key, bound.Lists[key], ErrBadSender)
		}
	}
	return nil
}

// judgeLists asks each list of a routine's table its sender's rules: the
// world's unless [BoundBehavior.Lists] names another.
func judgeLists(spec *behavior.InstanceSpec, bound *BoundBehavior, senders SenderSet, moments map[string]BeatWord, creature MemberID) error {
	for key := range bound.Lists {
		if _, has := spec.Table[key]; !has {
			return fmt.Errorf("behaviors %q: %q names a sender for the list %q, and the routine has no such list: %w",
				spec.ID, bound.Lists[key], key, ErrInvalidData)
		}
	}
	for key, rows := range spec.Table {
		sender, known := senders.Of(bound.Lists[key])
		if !known {
			return fmt.Errorf("behaviors %q: the list %q answers to the sender %q, and none by that name is registered: %w",
				spec.ID, key, bound.Lists[key], ErrBadSender)
		}
		if isOptionKey(key) || IsRetiredTableKey(key) {
			return fmt.Errorf("behaviors %q: invalid ordinary table key %q: %w", spec.ID, key, ErrBadAnswer)
		}
		if err := checkNumberRows(spec, key, rows, sender); err != nil {
			return err
		}
		if err := checkNotedRows(spec, key, rows, moments); err != nil {
			return err
		}
		for index, row := range rows {
			if err := validateRowFor(sender, creature, key, index, row); err != nil {
				return fmt.Errorf("behaviors %q: %w", spec.ID, err)
			}
		}
	}
	return nil
}

func (e *Encounter) useBehaviors(m *memberRecord, in *BehaviorInput, data *BehaviorData, blocking []string) error {
	var progress *behavior.ComposerData
	if data != nil {
		in = &BehaviorInput{Instances: data.Instances, BodyInstance: data.BodyInstance}
		progress = &data.Progress
	}
	b, err := newBehaviorRuntimeFor(in, progress, e.senders, m.ID)
	if err != nil {
		return fmt.Errorf("member %q: %w: %w", m.ID, ErrBadMember, err)
	}
	if data != nil && data.Definition != b.definition {
		return fmt.Errorf("member %q: original behavior configuration changed: %w", m.ID, ErrInvalidData)
	}
	if err := validateBlockingStates(b.bodyRecipe(), blocking); err != nil {
		return fmt.Errorf("member %q: %w: %w", m.ID, ErrBadMember, err)
	}
	if data != nil {
		b.symbolsRecorded = data.SymbolsRecorded
	}
	m.behaviors = b
	m.BlockingStates = slices.Clone(blocking)
	return nil
}

type selectedBehavior struct {
	decision Decision
	instance string
	work     *BehaviorWork
	trace    *behaviorDecisionTrace
}

func (e *Encounter) selectDecision(m *memberRecord, view MonsterView, opportunity moment) (selectedBehavior, error) {
	d, err := e.driver.Act(view)
	if err != nil {
		return selectedBehavior{}, err
	}
	tracing := m.behaviors != nil && len(m.behaviors.input.Instances) > 0
	if _, delegated := d.Intent.(Delegated); !delegated {
		out := selectedBehavior{decision: d}
		if tracing {
			out.trace = &behaviorDecisionTrace{on: opportunity.on, now: opportunity.now, operation: behaviorTraceDriver}
		}
		return out, nil
	}
	if d.Pick != nil {
		return selectedBehavior{}, fmt.Errorf("delegation with an already-selected pick: %w", ErrBadIntent)
	}
	chosen, err := e.landMoment(m, opportunity, &landWith{facts: factsFromView(view), temper: view.Temper, die: e.roller, answer: true})
	if err != nil {
		return selectedBehavior{}, err
	}
	var trace *behaviorDecisionTrace
	if tracing {
		trace = &behaviorDecisionTrace{on: opportunity.on, now: opportunity.now, operation: behaviorTraceDecide, outcomes: chosen.outcomes}
	}
	if chosen.pick == nil {
		return selectedBehavior{decision: Decision{Intent: Pass{}}, trace: trace}, nil
	}
	translated, err := IntentForAnswer(&IntentForAnswerInput{View: view, Answer: chosen.pick.Answer})
	if err != nil {
		// The [TableDriver]'s rule, for its reason (ruling 26a): the
		// composition picked an answer it cannot carry out, and would every
		// turn. The creature stands, told; its machine has stepped, and the
		// pick is not handed back, so nothing is answered and no work is
		// tracked.
		if stand, ok := unworkableStand(fmt.Sprintf("behaviors %q", m.ID), chosen.pick, err); ok {
			return selectedBehavior{decision: Decision{Intent: stand}, trace: trace}, nil
		}
		return selectedBehavior{}, err
	}
	work, err := m.behaviors.workFor(chosen.decided)
	if err != nil {
		return selectedBehavior{}, err
	}
	return selectedBehavior{decision: Decision{Intent: translated.Intent, Pick: chosen.pick}, instance: chosen.instance, work: work.Work, trace: trace}, nil
}

// behaviorStepped lands what a machine's steps change. named is the one the
// beat that stepped it names, empty for nobody, and now the round: a step
// into a state that has outcomes does them ([Encounter.enteredState]).
func (e *Encounter) behaviorStepped(m *memberRecord, steps []behavior.InstanceStep, named MemberID, now uint64) error {
	var reads []pendingRead
	for _, result := range steps {
		step := result.Step
		if step.To == "" {
			continue
		}
		if result.ID != m.behaviors.input.BodyInstance {
			if err := e.appendRoleStateBeat(m, result.ID, step); err != nil {
				return err
			}
			// ITS OWN ROUTINE'S LIST, NEVER THE BODY'S (rpg-project#989, 8n):
			// two routines may each have a state of one name.
			entered, err := e.enteredState(m, step.To, m.RoleOutcomes[result.ID][step.To], named, now)
			if err != nil {
				return err
			}
			reads = append(reads, entered...)
			continue
		}
		if err := e.appendStateBeat(m.ID, step); err != nil {
			return err
		}
		entered, err := e.enteredState(m, step.To, m.Outcomes[step.To], named, now)
		if err != nil {
			return err
		}
		reads = append(reads, entered...)
		from, had := m.postIn(step.From)
		to, has := m.postIn(step.To)
		if m.blocksIn(step.From) != m.blocksIn(step.To) || !samePost(from, had, to, has) {
			if cell, placed := e.canvas.GetEntityPosition(string(m.ID)); placed {
				e.noteChanged(cell)
				e.blockingTurned = true
			}
		}
	}
	e.relistBehavior(m)
	// THE READS, AFTER THE STEP'S OWN RELIST: what he reads is news to the
	// state that read it, judged by the listeners just written; every other
	// outcome was judged before, as it always was.
	for _, read := range reads {
		if err := e.readFromThing(read.m, read.r, read.line); err != nil {
			return fmt.Errorf("member %s state outcome: %w", read.m.ID, err)
		}
	}
	return nil
}

func behaviorInputOf(data *BehaviorData) *BehaviorInput {
	if data == nil {
		return nil
	}
	return &BehaviorInput{Instances: data.Instances, BodyInstance: data.BodyInstance}
}

// behaviorRoutes carries the route-on-demand contract across canonical
// attachments. Before selection, any attachment may supply the winning table,
// so use their conservative union without stepping guards or choosing twice.
// Without attachments, keep all routes. With attachments, opaque drivers
// retain the previous all-or-none projection.
func (m *memberRecord) behaviorRoutes(driver Driver) routeDemand {
	if m.behaviors == nil || len(m.behaviors.input.Instances) == 0 {
		return allRoutes
	}
	var demand routeDemand
	for _, bound := range m.behaviors.input.Instances {
		for _, rows := range bound.Instance.Table {
			demand |= tableRoutes(rows)
		}
	}
	// A host can inspect the view before delegating. Keep the old all-or-none
	// projection unless we know only the attached tables consume paths.
	if demand == 0 {
		return 0
	}
	switch d := driver.(type) {
	case BehaviorDriver, *BehaviorDriver:
		return demand
	case BehaviorRouteDriver:
		if d.UsesOnlyBehaviorRoutes() {
			return demand
		}
	}
	return allRoutes
}

func (m *memberRecord) behaviorNamesThreat() bool {
	if m.behaviors == nil {
		return false
	}
	for _, bound := range m.behaviors.input.Instances {
		for _, rows := range bound.Instance.Table {
			if tableNamesThreat(rows) {
				return true
			}
		}
	}
	return false
}

// checkNotedRows refuses a `noted` row in a list that a moment naming nobody
// picks: a row asks what he has noted about the one the moment is about, so
// every moment that picks the list must name one. It is the guard side's rule
// ([GuardWordsRefusalAt]) and says its sentence. The pickers are the beats of
// the routine's steps that `pick` the list, and `time` and `turn` for the
// world's own `time` list, which the clock picks.
func checkNotedRows(spec *behavior.InstanceSpec, key AnswerKey, rows []Answer, moments map[string]BeatWord) error {
	if !rowsAskNoted(rows) {
		return nil
	}
	pickers := pickersOf(&spec.Recipe, key)
	if key == AnswerTime {
		pickers = append(pickers, beatTime, beatTurn)
	}
	for _, on := range pickers {
		named := false
		if m, ok := moments[string(on)]; ok {
			named = m.Names
		} else if b, ok := BeatWordOf(string(on)); ok {
			named = b.Names
		}
		if !named {
			return fmt.Errorf("behaviors %q: the list %q has a row that asks what he has `noted` about the one the moment is about, and `%s` picks it and is about nobody: "+
				"a `noted` row is read on a list picked only on %s: %w", spec.ID, key, on, joinWords(namingPickers(moments), "and"), ErrBadAnswer)
		}
	}

	return nil
}

// pickersOf is the beats of a recipe's steps that pick the list.
func pickersOf(r *machine.Recipe, key AnswerKey) []machine.Beat {
	var out []machine.Beat
	for _, name := range slices.Sorted(maps.Keys(r.States)) {
		for _, t := range r.States[name].Transitions {
			for _, act := range t.Do {
				if act.Pick == string(key) && !slices.Contains(out, t.On) {
					out = append(out, t.On)
				}
			}
		}
	}

	return out
}

// namingPickers is the beats a `noted` row may be picked on: those that may
// pick and name who they are about, the world's then each sender's.
func namingPickers(moments map[string]BeatWord) []string {
	var out []string
	for _, b := range machineBeatWords {
		if b.Picks && b.Names {
			out = append(out, b.Word)
		}
	}
	var senderBeats []string
	for word, b := range moments {
		if b.Picks && b.Names {
			senderBeats = append(senderBeats, word)
		}
	}
	slices.Sort(senderBeats)

	return append(out, senderBeats...)
}

// rowsAskNoted is whether any row, a group's rows and a `not` included, asks a
// `noted` condition.
func rowsAskNoted(rows []Answer) bool {
	var asks func(w *When) bool
	asks = func(w *When) bool {
		return w != nil && (!w.Noted.IsZero() || asks(w.Not))
	}
	for _, row := range rows {
		for i := range row.When {
			if asks(&row.When[i]) {
				return true
			}
		}
		if rowsAskNoted(row.Rows) {
			return true
		}
	}

	return false
}

// MomentPickers is the optional hook of a [Sender]: it says, for one creature,
// whether a moment of its own picks for him, and when it does not, why, in the
// sender's own words. IT MAY ONLY NARROW: it is asked only for a moment whose word
// picks ([BeatWord.Picks]), and a word that does not pick stays not picking whatever
// the hook says (the runtime decides by the word). A sender that does not implement
// it is judged by each moment's word. A live saved run is judged again when it loads,
// so a creature whose machine already picks on a moment the hook now refuses fails to
// load ([ErrBadMember]). The encounter knows no table: it asks.
type MomentPickers interface {
	MomentPicks(moment string, creature MemberID) (picks bool, why string)
}

// momentPicksFor asks the sender, when it has the hook and the creature is known;
// asked is false when it was not asked.
func momentPicksFor(senders SenderSet, name SenderName, moment string, creature MemberID) (picks bool, why string, asked bool) {
	if creature == "" {
		return false, "", false
	}
	sender, ok := senders.Of(name)
	if !ok {
		return false, "", false
	}
	hook, ok := sender.(MomentPickers)
	if !ok {
		return false, "", false
	}
	picks, why = hook.MomentPicks(moment, creature)

	return picks, why, true
}

// RetiredNumbers is the optional hook of a [Sender]: it says what a number it
// no longer hands became ("" for a name it never handed), so a row that asks the
// old name is told what to write instead of that the sender does not hand it.
type RetiredNumbers interface {
	RetiredNumber(name string) string
}

// checkNumberRows refuses a row that asks a `number` its list's sender does not
// hand: a condition is refused in a list where nothing could ever make it true.
// The world hands no numbers (a number is a sender's notice, handed to a
// landing), so a `number` row in a world list could never hold; another sender
// declares the numbers it hands ([Sender.Notices]). A group's rows, a group's
// own `when` and a `not` are asked as the row is.
func checkNumberRows(spec *behavior.InstanceSpec, key AnswerKey, rows []Answer, sender Sender) error {
	handed := sender.Notices()
	var asked func(w *When) error
	asked = func(w *When) error {
		if w == nil {
			return nil
		}
		if w.Number != nil && !slices.Contains(handed, w.Number.Name) {
			// A number the sender used to hand says what it became, before the
			// generic refusal: a retired name is not one it never handed.
			if retired, ok := sender.(RetiredNumbers); ok {
				if hint := retired.RetiredNumber(w.Number.Name); hint != "" {
					return fmt.Errorf("behaviors %q: the list %q has a row that asks `number: %s`, which is retired: %s: %w",
						spec.ID, key, w.Number.Name, hint, ErrBadAnswer)
				}
			}
			if sender.Name() == SenderWorld {
				return fmt.Errorf("behaviors %q: the list %q has a row that asks `number: %s`, and the world hands no numbers, so it could never be true: "+
					"a number is handed by a sender, in a list that states one (`from: <sender>`): %w", spec.ID, key, w.Number.Name, ErrBadAnswer)
			}
			hands := "none"
			if len(handed) > 0 {
				hands = joinWords(handed, "and")
			}
			return fmt.Errorf("behaviors %q: the list %q has a row that asks `number: %s`, which the sender %q does not hand (it hands %s): %w",
				spec.ID, key, w.Number.Name, sender.Name(), hands, ErrBadAnswer)
		}

		return asked(w.Not)
	}
	for _, row := range rows {
		for i := range row.When {
			if err := asked(&row.When[i]); err != nil {
				return err
			}
		}
		if err := checkNumberRows(spec, key, row.Rows, sender); err != nil {
			return err
		}
	}

	return nil
}

// selectChangeUnderRun names the list whose method differs from the one a saved
// run was made under (rpg-project#1717), or "" when no single list explains the
// refusal. The composer folds each non-roll method into the routine's
// definition, so a run saved selecting one way refuses to load selecting the
// other, and says only that the definition differs; this finds the list by
// loading again with each list's method turned over, one at a time. It runs
// only on the way to a refusal.
func selectChangeUnderRun(config *behavior.ComposerConfig, progress *behavior.ComposerData) string {
	for _, spec := range config.Instances {
		for _, key := range slices.Sorted(maps.Keys(spec.Table)) {
			now := config.Selects[spec.ID][key]
			if now == "" {
				now = behavior.MethodRoll
			}
			was := behavior.MethodFirst
			if now == behavior.MethodFirst {
				was = behavior.MethodRoll
			}
			turned := *config
			turned.Selects = map[string]map[behavior.AnswerKey]behavior.Method{}
			for id, selects := range config.Selects {
				turned.Selects[id] = maps.Clone(selects)
			}
			if turned.Selects[spec.ID] == nil {
				turned.Selects[spec.ID] = map[behavior.AnswerKey]behavior.Method{}
			}
			turned.Selects[spec.ID][key] = was
			if _, err := behavior.LoadComposer(&behavior.LoadComposerInput{Config: turned, Data: *progress}); err == nil {
				return fmt.Sprintf("the list %q of %q selects by %q, and the run was saved selecting by %q: a run keeps the method it began with",
					key, spec.ID, now, was)
			}
		}
	}
	return ""
}
