// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const cook = `{"name":"Well fed",
 "changes":[{"advantage":"checks","when":{"ability":"charisma"}}],
 "maintenance":[{"ends_on":"run"}],
 "again":"refused"}`

type statusSuite struct{ suite.Suite }

func TestStatusSuite(t *testing.T) { suite.Run(t, new(statusSuite)) }

// world is the custody a status needs to run: loaded sheets, one bus and the
// application binding over all of them, as resolution supplies it.
type world struct {
	sheets  []*character.Character
	bus     events.EventBus
	binding *conditions.ApplicationBinding
}

func (s *statusSuite) world() *world {
	w := &world{bus: events.NewEventBus()}
	for _, id := range []string{"A", "B"} {
		c, err := character.Load(context.Background(), &character.Data{ID: id, PlayerID: "player-" + id, Name: id, Level: 1, ProficiencyBonus: 2, ClassID: classes.Fighter, RaceID: races.Human, HitPoints: 20, MaxHitPoints: 20, AbilityScores: shared.AbilityScores{abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8}})
		s.Require().NoError(err)
		w.sheets = append(w.sheets, c)
	}
	binding, err := conditions.BindApplications(&conditions.BindApplicationsInput{Participants: w.held(), Bus: w.bus})
	s.Require().NoError(err)
	w.binding = binding
	for _, c := range w.sheets {
		s.Require().NoError(character.Attach(context.Background(), c, w.bus))
	}
	s.T().Cleanup(func() { s.NoError(w.binding.Close(context.Background())) })
	return w
}

func (w *world) held() []conditions.ParticipantConditions {
	var out []conditions.ParticipantConditions
	for _, c := range w.sheets {
		out = append(out, conditions.ParticipantConditions{MemberID: c.GetID(), Conditions: c.GetConditions()})
	}
	return out
}

// give applies a compiled status to B the way resolution's GiveStatus does:
// user and recipient are the holder, coordinator first, then each benefit.
func (s *statusSuite) give(w *world, compiled *status.CompileOutput) {
	s.giveAs(w, compiled, "give")
}

// giveAs is give under an application id of its own, so a second status can
// be given to the same holder beside the first.
func (s *statusSuite) giveAs(w *world, compiled *status.CompileOutput, applicationID string) {
	ctx := context.Background()
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	s.Require().NoError(err)
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: compiled.DefinitionID}, EntityID: "cook"}
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{Definitions: defs.Definitions, DefinitionID: compiled.DefinitionID, UserID: "B", RecipientID: "B", ApplicationID: applicationID, Origin: origin})
	s.Require().NoError(err)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{ID: applicationID, CoordinatorID: bound.CoordinatorID, Spec: bound.Spec, Origin: origin, Existing: w.held()})
	s.Require().NoError(err)
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	s.Require().NoError(err)
	holder := w.sheets[1]
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: holder, Condition: owner.Condition, ApplicationID: applicationID}))
	for i := range bound.Spec.Recipients {
		made, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: i})
		s.Require().NoError(err)
		s.Require().NoError(dndevents.ConditionAppliedTopic.On(w.bus).Publish(ctx, dndevents.ConditionAppliedEvent{Target: holder, Condition: made.Condition, ApplicationID: applicationID}))
		_, err = w.binding.FinalizeRecipient(ctx, &conditions.FinalizeRecipientInput{ApplicationID: applicationID, Key: made.Candidate.Key, Delivered: true})
		s.Require().NoError(err)
	}
	s.Require().NoError(w.binding.CheckComplete())
}

// checkAdvantage reports whether a skill check by B carries the status.
func (s *statusSuite) checkAdvantage(w *world, skill skills.Skill, name string) bool {
	ctx := context.Background()
	e := &dndevents.AbilityCheckChainEvent{CheckerID: "B", Skill: skill, DC: 10}
	c, err := dndevents.AbilityCheckChain.On(w.bus).PublishWithChain(ctx, e, events.NewStagedChain[*dndevents.AbilityCheckChainEvent](combat.ModifierStages))
	s.Require().NoError(err)
	out, err := c.Execute(ctx, e)
	s.Require().NoError(err)
	for _, source := range out.AdvantageSources {
		if strings.Contains(source.Name, name) {
			return true
		}
	}
	return false
}

// THE COOK'S STATUS DOES WHAT ITS WORDS SAY: advantage on a Charisma check, not
// on a Strength check, until the holder's run ends.
func (s *statusSuite) TestTheCookExampleDoesWhatItSays() {
	compiled, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(cook)})
	s.Require().NoError(err)
	s.Equal("Well fed", compiled.Name)
	s.Equal("well-fed", compiled.DefinitionID)

	w := s.world()
	s.give(w, compiled)
	s.True(s.checkAdvantage(w, skills.Persuasion, "Well fed"), "a Charisma check carries it")
	s.False(s.checkAdvantage(w, skills.Athletics, "Well fed"), "a Strength check does not")

	s.Require().NoError(dndevents.RunEndTopic.On(w.bus).Publish(context.Background(), dndevents.RunEndEvent{SubjectID: "A"}))
	s.NotEmpty(w.sheets[1].GetConditions(), "another member's run ending leaves it")
	s.Require().NoError(dndevents.RunEndTopic.On(w.bus).Publish(context.Background(), dndevents.RunEndEvent{SubjectID: "B"}))
	s.Empty(w.sheets[1].GetConditions(), "the holder's run ending ends it")
	s.False(s.checkAdvantage(w, skills.Persuasion, "Well fed"))
}

// EVERY ABILITY, BY ITS LONG NAME, REACHES THE ENGINE'S FACT: an author
// writes "charisma" and the guard compares the canonical id the check and the
// save carry, so the advantage lands on that ability's check and save and on
// no other ability's.
func (s *statusSuite) TestEachAbilityByNameGuardsItsOwnRolls() {
	ids := map[string]abilities.Ability{
		"strength": abilities.STR, "dexterity": abilities.DEX, "constitution": abilities.CON,
		"intelligence": abilities.INT, "wisdom": abilities.WIS, "charisma": abilities.CHA,
	}
	for name, id := range ids {
		s.Run(name, func() {
			doc := `{"name":"Sharp","changes":[{"advantage":"checks","when":{"ability":"` + name + `"}},` +
				`{"advantage":"saves","when":{"ability":"` + name + `"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
			compiled, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "sharp", Status: json.RawMessage(doc)})
			s.Require().NoError(err)
			w := s.world()
			s.give(w, compiled)
			for _, other := range ids {
				s.Equal(other == id, s.abilityCheck(w, other, "Sharp"), "%s check under a %s status", other, name)
				s.Equal(other == id, s.save(w, other, "Sharp"), "%s save under a %s status", other, name)
			}
		})
	}
}

// abilityCheck reports whether a bare-ability check by B carries the status.
func (s *statusSuite) abilityCheck(w *world, ability abilities.Ability, name string) bool {
	ctx := context.Background()
	e := &dndevents.AbilityCheckChainEvent{CheckerID: "B", Ability: ability, DC: 10}
	c, err := dndevents.AbilityCheckChain.On(w.bus).PublishWithChain(ctx, e, events.NewStagedChain[*dndevents.AbilityCheckChainEvent](combat.ModifierStages))
	s.Require().NoError(err)
	out, err := c.Execute(ctx, e)
	s.Require().NoError(err)
	for _, source := range out.AdvantageSources {
		if strings.Contains(source.Name, name) {
			return true
		}
	}
	return false
}

// save reports whether a saving throw by B carries the status.
func (s *statusSuite) save(w *world, ability abilities.Ability, name string) bool {
	ctx := context.Background()
	e := &dndevents.SavingThrowChainEvent{SaverID: "B", Ability: ability, DC: 10}
	c, err := dndevents.SavingThrowChain.On(w.bus).PublishWithChain(ctx, e, events.NewStagedChain[*dndevents.SavingThrowChainEvent](combat.ModifierStages))
	s.Require().NoError(err)
	out, err := c.Execute(ctx, e)
	s.Require().NoError(err)
	for _, source := range out.AdvantageSources {
		if strings.Contains(source.Name, name) {
			return true
		}
	}
	return false
}

// documents is one authored status per word and value in the table, so every
// word Compile accepts is exercised.
func documents(words []status.Word) map[string]string {
	base := func(change, rule, again string) string {
		return `{"name":"Test","changes":[` + change + `],"maintenance":[` + rule + `],"again":` + again + `}`
	}
	const change, rule, again = `{"advantage":"checks"}`, `{"ends_on":"run"}`, `"refused"`
	out := map[string]string{}
	for _, w := range words {
		for _, v := range w.Values {
			quoted, _ := json.Marshal(v.Word)
			name := fmt.Sprintf("%s %s=%s", w.Place, w.Word, v.Word)
			switch w.Place {
			case status.PlaceChange:
				if w.Shape == status.ShapeListOf {
					out[name] = base(`{"`+w.Word+`":[`+string(quoted)+`]}`, rule, again)
				} else {
					out[name] = base(`{"`+w.Word+`":`+string(quoted)+`}`, rule, again)
				}
			case status.PlaceWhen:
				out[name] = base(`{"advantage":"attacks","when":{"`+w.Word+`":`+string(quoted)+`}}`, rule, again)
			case status.PlaceMaintenance:
				out[name] = base(change, `{"`+w.Word+`":`+string(quoted)+`}`, again)
			case status.PlaceAgain:
				out[name] = base(change, rule, string(quoted))
			case status.PlaceStatus:
				// A word written on the status itself beside the others (kept_by).
				out[name] = strings.Replace(base(change, rule, again), `"again":"refused"}`, `"again":"refused","`+w.Word+`":`+string(quoted)+`}`, 1)
			}
		}
		if w.Place == status.PlaceMaintenance && w.Shape == status.ShapeText {
			rules := `{"` + w.Word + `":"kathys-blessing"}`
			if w.Word == "turns_halve_when_given" || w.Word == "rounds_halve_when_given" || w.Word == "one_at_a_time" {
				// Not an ending: it needs one beside it.
				rules = rule + "," + rules
			}
			out[string(w.Place)+" "+w.Word] = base(change, rules, again)
		}
		if w.Place == status.PlaceStatus && w.Word == "when_refused" {
			out[string(w.Place)+" "+w.Word] = base(change, rule, again+`,"when_refused":"already feasted"`)
		}
		if w.Place == status.PlaceChange && w.Shape == status.ShapeText {
			// body_does and drawn_on: an id of the word's type.
			id := `"dnd5e:activities:drunken-sway"`
			if w.Word == "drawn_on" {
				id = `"dnd5e:visuals:flames"`
			}
			out[string(w.Place)+" "+w.Word] = base(`{"`+w.Word+`":`+id+`}`, rule, again)
		}
		if w.Place == status.PlaceMaintenance && w.Shape == status.ShapeEntries {
			example := `{"status":"coffee","turns":4}`
			if w.Word == "save_when" {
				example = `{"on":"damaged","ability":"charisma","dc":"half the damage","ends_on":"failure"}`
			}
			out[string(w.Place)+" "+w.Word] = base(change, `{"`+w.Word+`":`+example+`}`, again)
			if w.Word == "ends_after_given" {
				out["maintenance rule ends_after_given (rounds)"] = base(change, `{"ends_after_given":{"status":"coffee","rounds":4}}`, again)
			}
		}
		if w.Shape == status.ShapeWholeNumber {
			out[string(w.Place)+" "+w.Word+"=+2"] = base(`{"`+w.Word+`":2}`, rule, again)
			out[string(w.Place)+" "+w.Word+"=-1"] = base(`{"`+w.Word+`":-1,"when":{"attack":"melee","ability":"strength"}}`, rule, again)
		}
		if w.Place == status.PlaceWhenGiven && w.Shape != status.ShapePositiveWholeNumber {
			entries, _ := whenGivenExample(w)
			out[string(w.Place)+" "+w.Word] = base(change, rule, again+`,"when_given":[`+entries+`]`)
		}
		if w.Shape == status.ShapePositiveWholeNumber {
			for _, n := range []string{"1", "2"} {
				name := string(w.Place) + " " + w.Word + "=" + n
				switch w.Place {
				case status.PlaceChange:
					out[name] = base(`{"`+w.Word+`":`+n+`}`, rule, again)
				case status.PlaceWhenGiven:
					out[name] = base(change, rule, again+`,"when_given":[{"`+w.Word+`":`+n+`}]`)
				}
			}
		}
	}
	out["two rules, two whens"] = base(`{"advantage":"attacks against you","when":{"ability":"dexterity","attack":"melee"}},{"resistance":["fire","cold"]}`, `{"ends_on":"rest"},{"ends_on":"next turn"}`, again)
	return out
}

// EVERY WORD AND VALUE COMPILES, and the library it produces is accepted by
// the conditions package and can be given to a holder.
func (s *statusSuite) TestEveryWordAndValueCompilesAndRuns() {
	for name, doc := range documents(status.AllWords(&status.WordsInput{}).Words) {
		if name == "again again=stacks" || name == "again again=one applies" {
			// The conditions library cannot carry them (Compile refuses them
			// as a gap); the statuses path's own suite compiles and runs them
			// (TestEachAnswerIsItsLeafAgain, compile_status_words_test.go).
			continue
		}
		s.Run(name, func() {
			compiled, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "test", Status: json.RawMessage(doc)})
			s.Require().NoError(err, doc)
			_, err = conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
			s.Require().NoError(err)
			s.give(s.world(), compiled)
		})
	}
}

// THE TABLE AND THE COMPILER AGREE: every word in the table appears in a
// compiled document above, and every key Compile read in those documents is
// a word in the table. Where a word is written, and what a list's entries are
// written with, are read from the table's own WrittenIn and Holds.
func (s *statusSuite) TestWordsAndCompileAgree() {
	words := status.AllWords(&status.WordsInput{}).Words
	known := map[string]bool{}
	writtenIn := map[string]status.Word{}
	for _, w := range words {
		s.NotEmpty(w.Label, w.Word)
		s.Equal(strings.ToLower(w.Label[:1]), w.Label[:1], "%s label starts lower-case", w.Word)
		known[string(w.Place)+":"+w.Word] = true
		writtenIn[string(w.WrittenIn)+":"+w.Word] = w
		for _, v := range w.Values {
			s.NotEmpty(v.Label)
			s.Equal(strings.ToLower(v.Label[:1]), v.Label[:1], "%s label starts lower-case", v.Word)
		}
	}
	used := map[string]bool{}
	var walk func(in status.Place, raw json.RawMessage)
	walk = func(in status.Place, raw json.RawMessage) {
		var fields map[string]json.RawMessage
		if json.Unmarshal(raw, &fields) != nil {
			// An entry written alone is a string: the word of the place the
			// list holds.
			var word string
			if json.Unmarshal(raw, &word) == nil {
				w, ok := writtenIn[string(in)+":"+word]
				s.Require().True(ok, "Compile accepted %s written in %s, which Words does not list", word, in)
				used[string(w.Place)+":"+word] = true
			}
			return
		}
		for key, value := range fields {
			w, ok := writtenIn[string(in)+":"+key]
			s.Require().True(ok, "Compile accepted %s written in %s, which Words does not list", key, in)
			used[string(w.Place)+":"+key] = true
			switch w.Shape {
			case status.ShapeList:
				var items []json.RawMessage
				s.Require().NoError(json.Unmarshal(value, &items))
				for _, item := range items {
					walk(w.Holds, item)
				}
			case status.ShapeEntries:
				walk(w.Holds, value)
			}
		}
	}
	for _, doc := range documents(words) {
		walk(status.PlaceStatus, json.RawMessage(doc))
	}
	for key := range used {
		s.True(known[key], "Compile accepted %s, which Words does not list", key)
	}
	for key := range known {
		s.True(used[key], "Words lists %s, which no compiled document used", key)
	}
}

// THE WORDS TELL A FORM WHAT EACH TAKES: where each is written, what a list's
// entries are written with, which are required, which only narrow, the bounds
// of a number and the when words a change may use. Each is checked against
// what Compile does, so a field cannot say what the compiler does not.
func (s *statusSuite) TestWordsTellAFormWhatEachTakes() {
	words := status.AllWords(&status.WordsInput{}).Words
	holds := map[string]status.Place{
		"changes": status.PlaceChange, "maintenance": status.PlaceMaintenance,
		"when_given": status.PlaceWhenGiven, "when": status.PlaceWhen, "ends_after_given": status.PlaceEndsAfterGiven, "save_when": status.PlaceSaveWhen,
	}
	var required, requiredWith, narrows []string
	for _, w := range words {
		s.NotEmpty(w.WrittenIn, w.Word)
		if w.Word == "again" {
			s.Equal(status.PlaceStatus, w.WrittenIn)
		} else {
			s.Equal(w.Place, w.WrittenIn, w.Word)
		}
		if w.Shape == status.ShapeList || w.Shape == status.ShapeEntries {
			s.Equal(holds[w.Word], w.Holds, w.Word)
		} else {
			s.Empty(w.Holds, w.Word)
		}
		if w.Required {
			required = append(required, w.Word)
		}
		if w.RequiredWith != "" {
			s.Equal("changes", w.RequiredWith, w.Word)
			requiredWith = append(requiredWith, w.Word)
		}
		if w.Narrows {
			narrows = append(narrows, w.Word)
		}
		number := w.Shape == status.ShapeWholeNumber || w.Shape == status.ShapePositiveWholeNumber
		if number != (w.Bounds != nil) {
			s.Failf("bounds", "%s: bounds are set exactly for number words", w.Word)
		}
		if w.Bounds != nil {
			s.numberEdges(w)
		}
		if w.Place == status.PlaceChange && !w.Narrows {
			s.whenWords(words, w)
		}
	}
	s.ElementsMatch([]string{"name"}, required)
	s.ElementsMatch([]string{"maintenance", "again"}, requiredWith)
	s.Equal([]string{"when"}, narrows)
}

// numberEdges checks a number word's bounds against what Compile accepts.
func (s *statusSuite) numberEdges(w status.Word) {
	doc := func(n int) string {
		change := fmt.Sprintf(`{"%s":%d}`, w.Word, n)
		if w.Place == status.PlaceEndsAfterGiven {
			rule := fmt.Sprintf(`{"ends_after_given":{"status":"coffee","%s":%d}}`, w.Word, n)
			return `{"name":"Test","changes":[{"advantage":"checks"}],"maintenance":[` + rule + `],"again":"refused"}`
		}
		if w.Place == status.PlaceWhenGiven {
			return strings.Replace(cook, `"again":"refused"`, fmt.Sprintf(`"again":"refused","when_given":[%s]`, change), 1)
		}
		return s.withChange(change)
	}
	compiles := func(n int) bool {
		_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "t", Status: json.RawMessage(doc(n))})
		return err == nil
	}
	s.True(compiles(w.Bounds.Min), "%s min", w.Word)
	s.True(compiles(w.Bounds.Max), "%s max", w.Word)
	s.False(compiles(w.Bounds.Min-1), "%s below min", w.Word)
	s.False(compiles(w.Bounds.Max+1), "%s above max", w.Word)
	s.Equal(w.Bounds.ZeroAllowed, compiles(0), "%s zero", w.Word)
}

// whenWords checks a change word's when words against what Compile accepts:
// a when word compiles exactly when it is in the word's When, or, for a word
// whose when depends on its value, in that value's When.
func (s *statusSuite) whenWords(words []status.Word, w status.Word) {
	type variant struct {
		change string
		allow  []string
	}
	var variants []variant
	switch w.Shape {
	case status.ShapeOneOf:
		s.Empty(w.When, "%s: a one of word's when words belong to its values", w.Word)
		for _, v := range w.Values {
			variants = append(variants, variant{fmt.Sprintf(`"%s":%q`, w.Word, v.Word), v.When})
		}
	case status.ShapeListOf:
		variants = append(variants, variant{fmt.Sprintf(`"%s":[%q]`, w.Word, w.Values[0].Word), w.When})
	default:
		variants = append(variants, variant{fmt.Sprintf(`"%s":2`, w.Word), w.When})
	}
	for _, v := range variants {
		for _, when := range words {
			if when.Place != status.PlaceWhen {
				continue
			}
			doc := s.withChange(fmt.Sprintf(`{%s,"when":{"%s":%q}}`, v.change, when.Word, when.Values[0].Word))
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "t", Status: json.RawMessage(doc)})
			s.Equal(slices.Contains(v.allow, when.Word), err == nil, "%s: when %s", v.change, when.Word)
		}
	}
}

// EVERY REFUSAL NAMES THE AUTHOR'S PATH and the words allowed there.
func (s *statusSuite) TestRefusalsNameThePathAndTheWords() {
	for name, tc := range map[string]struct{ doc, says, path string }{
		"unknown change":             {strings.Replace(cook, `"advantage":"checks"`, `"inspiration":"checks"`, 1), "changes[0].inspiration: not a change; a change is one of: advantage, disadvantage, resistance, damage", "changes[0].inspiration"},
		"unknown value":              {strings.Replace(cook, `"advantage":"checks"`, `"advantage":"skills"`, 1), `changes[0].advantage: "skills" is not one of: "checks"`, "changes[0].advantage"},
		"unknown when key":           {strings.Replace(cook, `"ability":"charisma"`, `"skill":"persuasion"`, 1), "changes[0].when.skill: not a when word; one of: ability, attack", "changes[0].when.skill"},
		"unknown when value":         {strings.Replace(cook, `"charisma"`, `"cha"`, 1), `changes[0].when.ability: "cha" is not one of: "strength"`, "changes[0].when.ability"},
		"when the kind can't use":    {strings.Replace(cook, `"ability":"charisma"`, `"attack":"melee"`, 1), "changes[0].when.attack: advantage cannot be narrowed by attack; it can use ability", "changes[0].when.attack"},
		"resistance takes no when":   {strings.Replace(cook, `"advantage":"checks"`, `"resistance":["fire"]`, 1), "changes[0].when.ability: resistance cannot be narrowed by ability; it can use nothing", "changes[0].when.ability"},
		"cannot takes no when":       {strings.Replace(cook, `"advantage":"checks"`, `"cannot":["move"]`, 1), "changes[0].when: cannot takes no when; it is in force while held", "changes[0].when"},
		"cannot an unknown thing":    {strings.Replace(cook, `"advantage":"checks","when":{"ability":"charisma"}`, `"cannot":["fly"]`, 1), `changes[0].cannot[0]: "fly" is not one of: "move", "act", "notice", "see", "speak"`, "changes[0].cannot[0]"},
		"cannot nothing":             {strings.Replace(cook, `"advantage":"checks","when":{"ability":"charisma"}`, `"cannot":[]`, 1), `changes[0].cannot: must be a non-empty list of: "move"`, "changes[0].cannot"},
		"cannot move twice":          {strings.Replace(cook, `"advantage":"checks","when":{"ability":"charisma"}`, `"cannot":["move","move"]`, 1), `changes[0].cannot[1]: "move" is listed twice`, "changes[0].cannot[1]"},
		"cannot a single word":       {strings.Replace(cook, `"advantage":"checks","when":{"ability":"charisma"}`, `"cannot":"move"`, 1), `changes[0].cannot: must be a non-empty list of: "move"`, "changes[0].cannot"},
		"unknown damage type":        {strings.Replace(cook, `"advantage":"checks","when":{"ability":"charisma"}`, `"resistance":["sonic"]`, 1), `changes[0].resistance[0]: "sonic" is not one of`, "changes[0].resistance[0]"},
		"zero damage":                {strings.Replace(cook, `"advantage":"checks","when":{"ability":"charisma"}`, `"damage":0`, 1), "changes[0].damage: must be a whole number other than zero", "changes[0].damage"},
		"fractional damage":          {strings.Replace(cook, `"advantage":"checks","when":{"ability":"charisma"}`, `"damage":1.5`, 1), "changes[0].damage: must be a whole number", "changes[0].damage"},
		"two changes in one":         {strings.Replace(cook, `"advantage":"checks"`, `"advantage":"checks","damage":2`, 1), "changes[0]: one change per entry", "changes[0]"},
		"empty maintenance":          {strings.Replace(cook, `[{"ends_on":"run"}]`, `[]`, 1), "maintenance: needs at least one rule", "maintenance"},
		"unknown rule":               {strings.Replace(cook, `"ends_on":"run"`, `"lasts":"run"`, 1), "maintenance[0].lasts: not a maintenance rule; one of: ends_on", "maintenance[0].lasts"},
		"unknown rule value":         {strings.Replace(cook, `"ends_on":"run"`, `"ends_on":"dawn"`, 1), `maintenance[0].ends_on: "dawn" is not one of: "run"`, "maintenance[0].ends_on"},
		"unknown again":              {strings.Replace(cook, `"again":"refused"`, `"again":"refresh"`, 1), `again: "refresh" is not one of: "refused", "starts over", "stacks", "one applies"`, "again"},
		"missing name":               {strings.Replace(cook, `"name":"Well fed",`, ``, 1), "the status has no name", "name"},
		"blank name":                 {strings.Replace(cook, `"Well fed"`, `" "`, 1), "name: must be non-empty text", "name"},
		"unknown top-level word":     {strings.Replace(cook, `"again":"refused"`, `"again":"refused","lasts":"forever"`, 1), "the status: unknown word lasts; one of: name, changes, maintenance, when_given, again", "lasts"},
		"no changes":                 {strings.Replace(cook, `[{"advantage":"checks","when":{"ability":"charisma"}}]`, `[]`, 1), "changes: needs at least one change", "changes"},
		"unknown change list":        {strings.Replace(cook, `"advantage":"checks"`, `"inspiration":"checks"`, 1), "a change is one of: advantage, disadvantage, resistance, damage, max_hit_points, initiative", "changes[0].inspiration"},
		"unknown when_given word":    {strings.Replace(cook, `"again":"refused"`, `"again":"refused","when_given":[{"feed":2}]`, 1), "when_given[0].feed: not something done when given; one of: heal, fade_out, words, rounds, relocate, fade_in", "when_given[0].feed"},
		"when_given not a list":      {strings.Replace(cook, `"again":"refused"`, `"again":"refused","when_given":{"heal":2}`, 1), "when_given: must be a list", "when_given"},
		"two acts in one entry":      {strings.Replace(cook, `"again":"refused"`, `"again":"refused","when_given":[{"heal":2,"feed":1}]`, 1), "when_given[0]: one act per entry", "when_given[0]"},
		"when_given without changes": {strings.Replace(strings.Replace(cook, `[{"advantage":"checks","when":{"ability":"charisma"}}]`, `[]`, 1), `"again":"refused"`, `"again":"refused","when_given":[{"heal":2}]`, 1), "changes: needs at least one change", "changes"},
		"repeated key":               {strings.Replace(cook, `"again":"refused"`, `"again":"refused","again":"refused"`, 1), "the status: must be an object of", ""},
	} {
		s.Run(name, func() {
			s.refused(tc.doc, tc.says)
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(tc.doc)})
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.Equal(tc.path, refusal.Path)
		})
	}
}

// EACH NEW NUMBER IS A WHOLE NUMBER OF ONE OR MORE: zero, a negative, a
// fraction and text are refused for max_hit_points, initiative and heal; and
// neither new change takes a when. Catches a shape that allows a sign, a
// fraction or a guard.
func (s *statusSuite) TestNewNumbersRefuseWhatIsNotOneOrMore() {
	numbers := map[string]func(string) string{
		"changes[0].max_hit_points": func(v string) string { return s.withChange(`{"max_hit_points":` + v + `}`) },
		"changes[0].initiative":     func(v string) string { return s.withChange(`{"initiative":` + v + `}`) },
		"when_given[0].heal": func(v string) string {
			return strings.Replace(cook, `"again":"refused"`, `"again":"refused","when_given":[{"heal":`+v+`}]`, 1)
		},
	}
	for path, doc := range numbers {
		for _, v := range []string{"0", "-2", "1.5", `"two"`, "2.0", "true", "null"} {
			s.Run(path+"="+v, func() { s.refused(doc(v), path+": must be a whole number of one or more, at most 1000") })
		}
	}
	for _, word := range []string{"max_hit_points", "initiative"} {
		s.Run(word+" with a when", func() {
			s.refused(s.withChange(`{"`+word+`":2,"when":{"ability":"strength"}}`),
				"changes[0].when.ability: "+word+" cannot be narrowed by ability; it can use nothing: it takes no when")
		})
	}
}

// EVERY AUTHORED NUMBER IS BOUNDED BY ITS SHAPE: the bound itself compiles,
// one past it is refused naming the largest allowed, and the int64 maximum is
// refused. Catches an unbounded number, which would wrap a raised maximum or a
// heal negative on the sheet and leave its holder dead.
func (s *statusSuite) TestEveryNumberIsBounded() {
	numbers := map[string]struct {
		doc     func(string) string
		bounds  []string
		past    []string
		refusal string
	}{
		"changes[0].max_hit_points": {func(v string) string { return s.withChange(`{"max_hit_points":` + v + `}`) },
			[]string{"1000"}, []string{"1001"}, "must be a whole number of one or more, at most 1000"},
		"changes[0].initiative": {func(v string) string { return s.withChange(`{"initiative":` + v + `}`) },
			[]string{"1000"}, []string{"1001"}, "must be a whole number of one or more, at most 1000"},
		"when_given[0].heal": {func(v string) string {
			return strings.Replace(cook, `"again":"refused"`, `"again":"refused","when_given":[{"heal":`+v+`}]`, 1)
		}, []string{"1000"}, []string{"1001"}, "must be a whole number of one or more, at most 1000"},
		"changes[0].damage": {func(v string) string { return s.withChange(`{"damage":` + v + `}`) },
			[]string{"1000", "-1000"}, []string{"1001", "-1001", "-9223372036854775808", "2.0", "true", "null"}, "must be a whole number other than zero, from -1000 to 1000"},
	}
	for path, tc := range numbers {
		for _, v := range tc.bounds {
			s.Run(path+"="+v+" is allowed", func() {
				_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(tc.doc(v))})
				s.Require().NoError(err)
			})
		}
		for _, v := range append(tc.past, "9223372036854775807") {
			s.Run(path+"="+v+" is refused", func() { s.refused(tc.doc(v), path+": "+tc.refusal) })
		}
	}
}

// EACH WHEN_GIVEN WORD COMES BACK AS ITS OWN KIND: the act's kind is the word
// the author wrote. Catches a second word mapped to heal (or any act's kind
// fixed rather than read from the word matched).
func (s *statusSuite) TestEachWhenGivenWordIsItsOwnKind() {
	found := 0
	for _, w := range status.AllWords(&status.WordsInput{}).Words {
		if w.Place != status.PlaceWhenGiven {
			continue
		}
		found++
		entries, want := whenGivenExample(w)
		doc := strings.Replace(cook, `"again":"refused"`, `"again":"refused","when_given":[`+entries+`]`, 1)
		out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(doc)})
		s.Require().NoError(err, w.Word)
		s.Equal(want, out.WhenGiven)
		s.True(slices.ContainsFunc(out.WhenGiven, func(a status.WhenGivenAct) bool { return string(a.Kind) == w.Word }), "%s comes back as its own kind", w.Word)
	}
	s.Positive(found, "the table has a when_given word")
	s.Equal(status.WhenGivenKind("heal"), status.WhenGivenHeal)
}

// textExamples is the text each text word is shown with.
var textExamples = map[string]string{"words": guardsWords, "relocate": "region-cells"}

const guardsWords = "The guards march you to the cells."

// whenGivenExample is the when_given entries that exercise one word, written by
// its shape, and the acts they compile to. A number is written as a number; text
// is written inside a fade, which a words entry needs and a relocate allows; a
// word written alone is written as the fade pair.
func whenGivenExample(w status.Word) (string, []status.WhenGivenAct) {
	out, in := status.WhenGivenAct{Kind: status.WhenGivenFadeOut}, status.WhenGivenAct{Kind: status.WhenGivenFadeIn}
	switch w.Shape {
	case status.ShapeText:
		text := textExamples[w.Word]
		return `"fade_out",{"` + w.Word + `":"` + text + `"},"fade_in"`,
			[]status.WhenGivenAct{out, {Kind: status.WhenGivenKind(w.Word), Text: text}, in}
	case status.ShapeAlone:
		return `"fade_out","fade_in"`, []status.WhenGivenAct{out, in}
	}
	return `{"` + w.Word + `":3}`, []status.WhenGivenAct{{Kind: status.WhenGivenKind(w.Word), Amount: 3}}
}

// withChange is the cook's status with its one change replaced.
func (s *statusSuite) withChange(change string) string {
	return strings.Replace(cook, `{"advantage":"checks","when":{"ability":"charisma"}}`, change, 1)
}

// refused asserts Compile refuses doc, wrapping ErrBadStatus and saying says.
func (s *statusSuite) refused(doc, says string) {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(doc)})
	s.Require().ErrorIs(err, status.ErrBadStatus, doc)
	s.Nil(out)
	s.Contains(err.Error(), says)
}

// given is the cook's status with a when_given of the entries written.
func (s *statusSuite) given(entries string) string {
	return strings.Replace(cook, `"again":"refused"`, `"again":"refused","when_given":[`+entries+`]`, 1)
}

const guardsList = `"fade_out",{"words":"The guards march you to the cells."},{"rounds":5},{"relocate":"region-cells"},"fade_in"`

// THE WHOLE LIST COMES BACK IN THE ORDER WRITTEN: five acts, each with what it
// carries, and a library that is the same bytes as the status without them.
// Catches acts sorted by word, a text dropped, and a when_given that leaks into
// the library.
func (s *statusSuite) TestWhenGivenComesBackInTheOrderWritten() {
	with, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(s.given(guardsList))})
	s.Require().NoError(err)
	s.Equal([]status.WhenGivenAct{
		{Kind: status.WhenGivenFadeOut},
		{Kind: status.WhenGivenWords, Text: "The guards march you to the cells."},
		{Kind: status.WhenGivenRounds, Amount: 5},
		{Kind: status.WhenGivenRelocate, Text: "region-cells"},
		{Kind: status.WhenGivenFadeIn},
	}, with.WhenGiven)
	without, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(cook)})
	s.Require().NoError(err)
	s.Equal(string(without.Library), string(with.Library), "when_given acts are not effect parts")
}

// EACH WORD STANDS WHERE IT IS ALLOWED: rounds, relocate and heal need no
// fade, a fade pair needs nothing between, and two fades one after the other
// are two fades.
func (s *statusSuite) TestWhenGivenWordsStandWhereTheyAreAllowed() {
	for name, entries := range map[string]string{
		"rounds alone":            `{"rounds":3}`,
		"relocate alone":          `{"relocate":"region-cells"}`,
		"heal alone":              `{"heal":2}`,
		"a fade pair":             `"fade_out","fade_in"`,
		"all three inside a fade": `"fade_out",{"heal":2},{"rounds":1},{"relocate":"x"},"fade_in"`,
		"two fades in turn":       `"fade_out","fade_in","fade_out","fade_in"`,
		"words in each of two":    `"fade_out",{"words":"a"},"fade_in",{"rounds":1},"fade_out",{"words":"b"},"fade_in"`,
	} {
		s.Run(name, func() {
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(s.given(entries))})
			s.NoError(err)
		})
	}
}

// THE FADES KEEP THEIR ORDER: each refusal names the entry that breaks it.
func (s *statusSuite) TestTheFadesKeepTheirOrder() {
	for name, tc := range map[string]struct{ entries, says, path string }{
		"fade_in with nothing out": {`"fade_in"`, "when_given[0]: fade_in has no fade_out before it", "when_given[0]"},
		"fade_in after a fade_in":  {`"fade_out","fade_in","fade_in"`, "when_given[2]: fade_in has no fade_out before it", "when_given[2]"},
		"fade_out twice":           {`"fade_out","fade_out","fade_in"`, "when_given[1]: fade_out is already in force from when_given[0]; write fade_in first", "when_given[1]"},
		"fade_out never ends":      {`"fade_out",{"rounds":2}`, "when_given[0]: fade_out is never followed by fade_in, and the screen would stay black", "when_given[0]"},
		"words with no fade":       {`{"words":"x"}`, "when_given[0]: words are shown on a faded screen: write fade_out before it and fade_in after", "when_given[0]"},
		"words after the fade":     {`"fade_out","fade_in",{"words":"x"}`, "when_given[2]: words are shown on a faded screen: write fade_out before it and fade_in after", "when_given[2]"},
	} {
		s.Run(name, func() {
			doc := s.given(tc.entries)
			s.refused(doc, tc.says)
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(doc)})
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.Equal(tc.path, refusal.Path)
		})
	}
}

// AN ENTRY IS READ STRICTLY: a word that takes a value is written with one, a
// word that takes none is written alone, text is non-empty text, and a number
// is bounded as heal's is.
func (s *statusSuite) TestAWhenGivenEntryIsReadStrictly() {
	const words = "heal, fade_out, words, rounds, relocate, fade_in"
	for name, tc := range map[string]struct{ entries, says, path string }{
		"a string that is no word":     {`"x"`, `when_given[0]: "x" is not something done when given; one of: ` + words, "when_given[0]"},
		"a valued word written alone":  {`"heal"`, "when_given[0]: heal takes a value: write heal: <value>", "when_given[0]"},
		"rounds written alone":         {`"rounds"`, "when_given[0]: rounds takes a value: write rounds: <value>", "when_given[0]"},
		"an alone word given a value":  {`{"fade_out":true}`, "when_given[0].fade_out: is written alone, with no value: - fade_out", "when_given[0].fade_out"},
		"fade_in given a value":        {`"fade_out",{"fade_in":1}`, "when_given[1].fade_in: is written alone, with no value: - fade_in", "when_given[1].fade_in"},
		"empty words":                  {`"fade_out",{"words":""},"fade_in"`, "when_given[1].words: must be non-empty text", "when_given[1].words"},
		"blank relocate":               {`{"relocate":"  "}`, "when_given[0].relocate: must be non-empty text", "when_given[0].relocate"},
		"words that are a number":      {`"fade_out",{"words":3},"fade_in"`, "when_given[1].words: must be non-empty text", "when_given[1].words"},
		"relocate that is null":        {`{"relocate":null}`, "when_given[0].relocate: must be non-empty text", "when_given[0].relocate"},
		"rounds of zero":               {`{"rounds":0}`, "when_given[0].rounds: must be a whole number of one or more, at most 1000", "when_given[0].rounds"},
		"rounds past the bound":        {`{"rounds":1001}`, "when_given[0].rounds: must be a whole number of one or more, at most 1000", "when_given[0].rounds"},
		"rounds below zero":            {`{"rounds":-1}`, "when_given[0].rounds: must be a whole number of one or more, at most 1000", "when_given[0].rounds"},
		"rounds that is text":          {`{"rounds":"five"}`, "when_given[0].rounds: must be a whole number of one or more, at most 1000", "when_given[0].rounds"},
		"two words in one entry":       {`{"rounds":1,"heal":1}`, "when_given[0]: one act per entry", "when_given[0]"},
		"an entry that is a number":    {`3`, "when_given[0]: must be an object of", "when_given[0]"},
		"an unknown word in an object": {`{"feed":2}`, "when_given[0].feed: not something done when given; one of: " + words, "when_given[0].feed"},
	} {
		s.Run(name, func() {
			doc := s.given(tc.entries)
			s.refused(doc, tc.says)
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "well-fed", Status: json.RawMessage(doc)})
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.Equal(tc.path, refusal.Path)
		})
	}
}

// THE TABLE TELLS A FORM THE FIVE WORDS: where, in what order, with what shape,
// and bounds only where a number is taken. Catches a word at the wrong place or
// shape, a shape Words cannot return, and bounds on a word that takes none.
func (s *statusSuite) TestTheTableTellsAFormTheNewWhenGivenWords() {
	var given []status.Word
	for _, w := range status.AllWords(&status.WordsInput{}).Words {
		if w.Place == status.PlaceWhenGiven {
			given = append(given, w)
		}
	}
	shapes := map[string]status.Shape{
		"heal": status.ShapePositiveWholeNumber, "fade_out": status.ShapeAlone, "words": status.ShapeText,
		"rounds": status.ShapePositiveWholeNumber, "relocate": status.ShapeText, "fade_in": status.ShapeAlone,
	}
	var order []string
	for _, w := range given {
		order = append(order, w.Word)
		s.Equal(shapes[w.Word], w.Shape, w.Word)
		s.Equal(status.PlaceWhenGiven, w.WrittenIn, w.Word)
		if w.Shape == status.ShapePositiveWholeNumber {
			s.Require().NotNil(w.Bounds, w.Word)
			s.Equal(status.Bounds{Min: 1, Max: 1000}, *w.Bounds, w.Word)
		} else {
			s.Nil(w.Bounds, w.Word)
		}
	}
	s.Equal([]string{"heal", "fade_out", "words", "rounds", "relocate", "fade_in"}, order)
	s.Equal(status.Shape("alone"), status.ShapeAlone)
}

const (
	// march is a status that does only what it does when given.
	march = `{"name":"Marched to the cells","when_given":[` + guardsList + `]}`
	// castleFeastedLibrary is the castle's Feasted library, byte for byte, as
	// it is compiled before a status could hold nothing.
	castleFeastedLibrary = `{"benefit_sets":{"changes":["change-0"]},"definitions":{"feasted":{"benefits":[{"key":"changes","set":"changes"}],"coordinator":"recipient","maintenance":[{"key":"ends-0","part":"ends-0"}],"name":"Feasted"}},"parts":{"change-0":{"amount":{"fixed":2},"kind":"hit_point_maximum"},"ends-0":{"kind":"end_on","params":{"beat":"run_end","reason":"run_ended"}}}}`
)

// A STATUS MAY BE ONLY WHAT IT DOES WHEN GIVEN: the march compiles to its five
// acts in order and no library, and says it holds nothing. Catches a
// compiler that still wants changes, a library built from nothing, and a
// HoldsNothing that stays false.
func (s *statusSuite) TestAStatusWithNoChangesHoldsNothing() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "marched-to-the-cells", Status: json.RawMessage(march)})
	s.Require().NoError(err)
	s.True(out.HoldsNothing)
	s.Empty(out.Library)
	s.Empty(out.DefinitionID)
	s.Equal("Marched to the cells", out.Name)
	s.Equal([]status.WhenGivenAct{
		{Kind: status.WhenGivenFadeOut},
		{Kind: status.WhenGivenWords, Text: "The guards march you to the cells."},
		{Kind: status.WhenGivenRounds, Amount: 5},
		{Kind: status.WhenGivenRelocate, Text: "region-cells"},
		{Kind: status.WhenGivenFadeIn},
	}, out.WhenGiven)
}

// A STATUS WITH CHANGES IS AS IT WAS: the castle's Feasted holds something, and
// its library, definition id and acts are what they were. Catches a change to
// what a status with changes compiles to.
func (s *statusSuite) TestAStatusWithChangesIsAsItWas() {
	out, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "feasted", Status: json.RawMessage(castleFeasted)})
	s.Require().NoError(err)
	s.False(out.HoldsNothing)
	s.Equal("feasted", out.DefinitionID)
	s.Equal([]status.WhenGivenAct{{Kind: status.WhenGivenHeal, Amount: 2}}, out.WhenGiven)
	s.Equal(castleFeastedLibrary, string(out.Library))
}

// THE REFUSALS OF A STATUS WITH NO CHANGES, each at the word it is about, in
// order; and changes: [] beside a when_given is still a status with changes.
func (s *statusSuite) TestAStatusWithNoChangesIsRefusedWhereItWritesWhatItCannotHold() {
	for name, tc := range map[string]struct{ doc, says, path string }{
		"nothing at all":      {`{"name":"Nothing"}`, "a status that changes nothing needs an end: write maintenance, what ends it", "maintenance"},
		"maintenance written": {`{"name":"M","when_given":[{"rounds":1}],"maintenance":[{"ends_on":"run"}]}`, "maintenance: a status with no changes holds nothing, so nothing ends it: remove maintenance", "maintenance"},
		"again written":       {`{"name":"M","when_given":[{"rounds":1}],"again":"refused"}`, "again: a status with no changes holds nothing, so every giving does its when_given: remove again", "again"},
		"both written":        {`{"name":"M","when_given":[{"rounds":1}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`, "maintenance: a status with no changes holds nothing", "maintenance"},
		"no name":             {`{"when_given":[{"rounds":1}]}`, "the status has no name", "name"},
		"when_given empty":    {`{"name":"M","when_given":[]}`, "when_given: a status with no changes does something when given: write at least one act", "when_given"},
		"changes empty":       {`{"name":"M","changes":[],"when_given":[{"rounds":1}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`, "changes: needs at least one change", "changes"},
	} {
		s.Run(name, func() {
			s.refused(tc.doc, tc.says)
			_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "m", Status: json.RawMessage(tc.doc)})
			var refusal *status.Refusal
			s.Require().ErrorAs(err, &refusal)
			s.Equal(tc.path, refusal.Path)
		})
	}
	s.Run("given with an until", func() {
		_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "m", Status: json.RawMessage(march), Until: &status.Until{Rounds: 3}})
		s.Require().ErrorIs(err, status.ErrBadStatus)
		s.Contains(err.Error(), "until: a status with no changes holds nothing, so it has no time to last")
		var refusal *status.Refusal
		s.Require().ErrorAs(err, &refusal)
		s.Equal("", refusal.Path)
	})
}

// A FADE IS STILL CHECKED in a status that holds nothing.
func (s *statusSuite) TestAStatusThatHoldsNothingKeepsTheFadesInOrder() {
	doc := `{"name":"M","when_given":["fade_out",{"rounds":2}]}`
	s.refused(doc, "when_given[0]: fade_out is never followed by fade_in, and the screen would stay black")
	_, err := status.Compile(&status.CompileInput{AllowUnreleased: true, ID: "m", Status: json.RawMessage(doc)})
	var refusal *status.Refusal
	s.Require().ErrorAs(err, &refusal)
	s.Equal("when_given[0]", refusal.Path)
}

// THE TABLE TELLS THE TRUTH about what is required: only name is required of
// every status; maintenance and again go with changes. Each claim is checked
// against Compile, so the field cannot say what the compiler does not.
func (s *statusSuite) TestTheTableSaysWhichWordsGoWithChanges() {
	var required, with []string
	for _, w := range status.AllWords(&status.WordsInput{}).Words {
		if w.Required {
			required = append(required, w.Word)
		}
		if w.RequiredWith != "" {
			with = append(with, w.Word)
			s.Equal("changes", w.RequiredWith, w.Word)
		}
	}
	s.ElementsMatch([]string{"name"}, required)
	s.ElementsMatch([]string{"maintenance", "again"}, with)

	for _, word := range with {
		missing := cook
		written := march
		switch word {
		case "maintenance":
			missing = strings.Replace(cook, `"maintenance":[{"ends_on":"run"}],`, ``, 1)
			written = strings.Replace(march, `"when_given"`, `"maintenance":[{"ends_on":"run"}],"when_given"`, 1)
		case "again":
			missing = strings.Replace(cook, `,
 "again":"refused"`, ``, 1)
			written = strings.Replace(march, `"when_given"`, `"again":"refused","when_given"`, 1)
		}
		s.NotEqual(cook, missing, word)
		s.refused(missing, "the status has no "+word)
		s.refused(written, word+": a status with no changes holds nothing")
	}
}

// THE TABLE LISTS THE RELOCATED ENDING with its label, so the studio offers it.
func (s *statusSuite) TestTheTableListsEndsOnRelocated() {
	for _, w := range status.AllWords(&status.WordsInput{}).Words {
		if w.Word != "ends_on" {
			continue
		}
		for _, v := range w.Values {
			if v.Word == "relocated" {
				s.Equal("ends when the holder is relocated", v.Label)
				return
			}
		}
	}
	s.Fail("the ends_on word does not list relocated")
}
