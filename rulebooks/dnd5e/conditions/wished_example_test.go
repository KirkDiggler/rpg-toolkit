// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later
package conditions_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// A wished definition is played beside its hand-written condition: the same
// member (B) holds one in each world, the same steps run in both, and each
// step prints both answers. Where the two differ, the output pins what each
// does today; neither is changed here.

// wishedStep is one thing done in a world; it answers in words.
type wishedStep struct {
	say string
	do  func(*definitionWorld) (string, error)
}

// edgeWord names what a fold left: advantage, disadvantage, both or nothing.
func edgeWord(advantage, disadvantage int) string {
	switch {
	case advantage > 0 && disadvantage > 0:
		return "both"
	case advantage > 0:
		return "advantage"
	case disadvantage > 0:
		return "disadvantage"
	default:
		return "nothing"
	}
}

// giveByHand hands a hand-written condition to its holder the way a giving
// lands: one ConditionAppliedEvent the holder's sheet applies.
func (w *definitionWorld) giveByHand(holder string, condition dndevents.ConditionBehavior) error {
	return dndevents.ConditionAppliedTopic.On(w.bus).Publish(context.Background(), dndevents.ConditionAppliedEvent{Target: w.holder(holder), Condition: condition})
}

// giveWished compiles one wished file and gives its definition to holder,
// with the holder as its user.
func (w *definitionWorld) giveWished(file, holder string) error {
	raw, err := os.ReadFile(filepath.Join(wishedDir, file+".json"))
	if err != nil {
		return err
	}
	out, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: raw})
	if err != nil {
		return err
	}
	prepared, _, err := w.prepare(out.Definitions, file, holder, holder, "wished")
	if err != nil {
		return err
	}
	return w.apply(prepared)
}

// saveEdge folds a saving throw by holder on ability.
func (w *definitionWorld) saveEdge(holder string, ability abilities.Ability) (string, error) {
	e := &dndevents.SavingThrowChainEvent{SaverID: holder, Ability: ability, DC: 10}
	ctx := context.Background()
	c, err := dndevents.SavingThrowChain.On(w.bus).PublishWithChain(ctx, e, events.NewStagedChain[*dndevents.SavingThrowChainEvent](combat.ModifierStages))
	if err != nil {
		return "", err
	}
	out, err := c.Execute(ctx, e)
	if err != nil {
		return "", err
	}
	return edgeWord(len(out.AdvantageSources), len(out.DisadvantageSources)), nil
}

// attackEdge folds one attack by actor on target, its frame shaped by edit.
func (w *definitionWorld) attackEdge(actor, target string, edit func(*contributions.Frame)) (string, error) {
	frame, err := w.frame(actor, target)
	if err != nil {
		return "", err
	}
	if edit != nil {
		edit(&frame)
	}
	out, err := w.attack(frame)
	if err != nil {
		return "", err
	}
	return edgeWord(len(out.AdvantageSources), len(out.DisadvantageSources)), nil
}

// afterTurnStart starts holder's turn and says whether it still holds anything.
func (w *definitionWorld) afterTurnStart(holder string) (string, error) {
	if err := w.turnStart(holder); err != nil {
		return "", err
	}
	if len(w.holder(holder).GetConditions()) == 0 {
		return "gone", nil
	}
	return "kept", nil
}

// tellingFrame is the frame an attack is told with before its roll, shaped as
// resolution's informationFrame (resolution/frame.go) shapes it: what each
// member holds is named, and no details of any holding are carried. It is
// this world's frame with its holding details taken away, as
// TestSausageInformationMatchesBothAttackBearings builds its "unknown" frame.
func (w *definitionWorld) tellingFrame(actor, target string) (contributions.Frame, error) {
	frame, err := w.frame(actor, target)
	if err != nil {
		return contributions.Frame{}, err
	}
	frame.HeldEffects = nil
	return frame, nil
}

// toldRows says what a telling door answered, from each row's own fields:
// the source's name, its state, and the benefit it carries, or its
// description when it carries no benefit. No rows is "nothing".
func toldRows(rows []contributions.Effect) string {
	if len(rows) == 0 {
		return "nothing"
	}
	said := make([]string, 0, len(rows))
	for _, row := range rows {
		carries := row.Benefit
		if carries == "" {
			carries = row.Description
		}
		said = append(said, fmt.Sprintf("[%s %s: %s]", row.Source.Name, row.State, carries))
	}
	return strings.Join(said, " ")
}

// playWished runs the steps in a world holding the hand-written condition and
// in a world holding the wished definition, one printed line per step.
func playWished(byHand func(*definitionWorld) error, wished func(*definitionWorld) error, steps []wishedStep) ([]string, error) {
	return playColumns([]string{"by hand", "wished"}, []func(*definitionWorld) error{byHand, wished}, steps)
}

// playColumns runs the steps in one world per give, one printed line per step
// with each world's answer after its label.
func playColumns(labels []string, gives []func(*definitionWorld) error, steps []wishedStep) ([]string, error) {
	answers, err := playAnswers(gives, steps)
	if err != nil {
		return nil, err
	}
	lines := []string{}
	for i, step := range steps {
		said := make([]string, 0, len(labels))
		for column, label := range labels {
			said = append(said, label+" "+answers[i][column])
		}
		lines = append(lines, step.say+": "+strings.Join(said, ", "))
	}
	return lines, nil
}

// playAnswers runs the steps in one world per give and returns each step's
// answers, one per world in the order given.
func playAnswers(gives []func(*definitionWorld) error, steps []wishedStep) ([][]string, error) {
	worlds := []*definitionWorld{}
	defer func() {
		for _, w := range worlds {
			_ = w.close()
		}
	}()
	for _, give := range gives {
		w, err := newDefinitionWorld()
		if err != nil {
			return nil, err
		}
		worlds = append(worlds, w)
		if err := give(w); err != nil {
			return nil, err
		}
	}
	all := [][]string{}
	for _, step := range steps {
		answers := []string{}
		for _, w := range worlds {
			answer, err := step.do(w)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", step.say, err)
			}
			answers = append(answers, answer)
		}
		all = append(all, answers)
	}
	return all, nil
}

// toldRowsWithReasons is toldRows with each row's reason after it, so a
// telling line says why it answered as it did.
func toldRowsWithReasons(rows []contributions.Effect) string {
	if len(rows) == 0 {
		return "nothing"
	}
	said := make([]string, 0, len(rows))
	for _, row := range rows {
		carries := row.Benefit
		if carries == "" {
			carries = row.Description
		}
		said = append(said, fmt.Sprintf("[%s %s: %s; because %q]", row.Source.Name, row.State, carries, row.Reason))
	}
	return strings.Join(said, " ")
}

// toldAgainst is what an attacker is told before attacking target.
func (w *definitionWorld) toldAgainst(actor, target string) (string, error) {
	frame, err := w.tellingFrame(actor, target)
	if err != nil {
		return "", err
	}
	out, err := conditions.AssessTargetHeldEffects(&conditions.AssessTargetHeldEffectsInput{Frame: frame})
	if err != nil {
		return "", err
	}
	return toldRowsWithReasons(out.Effects), nil
}

// toldOwn is what actor is told, from what it holds, before attacking target.
func (w *definitionWorld) toldOwn(actor, target string) (string, error) {
	frame, err := w.tellingFrame(actor, target)
	if err != nil {
		return "", err
	}
	out, err := conditions.AssessActionEffects(&conditions.AssessActionEffectsInput{Conditions: w.holder(actor).GetConditions(), Frame: frame})
	if err != nil {
		return "", err
	}
	return toldRowsWithReasons(out.Effects), nil
}

// endsOn does happen and says whether holder still holds anything, with the
// reason of every removal published for holder while it happened.
func (w *definitionWorld) endsOn(holder string, happen func() error) (string, error) {
	ctx := context.Background()
	reasons := []string{}
	id, err := dndevents.ConditionRemovedTopic.On(w.bus).Subscribe(ctx, func(_ context.Context, e dndevents.ConditionRemovedEvent) error {
		if e.MemberID == holder {
			reasons = append(reasons, e.Reason)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if err := happen(); err != nil {
		return "", errors.Join(err, w.bus.Unsubscribe(ctx, id))
	}
	if err := w.bus.Unsubscribe(ctx, id); err != nil {
		return "", err
	}
	state := "kept"
	if len(w.holder(holder).GetConditions()) == 0 {
		state = "gone"
	}
	if len(reasons) == 0 {
		return state + ", no removal published", nil
	}
	return fmt.Sprintf("%s, removed because %s", state, strings.Join(reasons, ", ")), nil
}

// heldness says what a sheet's stored conditions answer for Dodging's ref,
// and, for each record holder holds, whether it counts as its holder's own:
// a record that does not answer is its holder's own
// (events.ConditionHoldingProvider).
func (w *definitionWorld) heldness(holder string) (string, error) {
	data, err := w.holder(holder).ToData()
	if err != nil {
		return "", err
	}
	holds, err := conditions.HoldsRef(data.Conditions, refs.Conditions.Dodging())
	if err != nil {
		return "", err
	}
	own := []string{}
	for _, condition := range w.holder(holder).GetConditions() {
		answer, ok := condition.(dndevents.ConditionHoldingProvider)
		own = append(own, fmt.Sprint(!ok || answer.IsHeldByHolder()))
	}
	if len(own) == 0 {
		own = append(own, "no records")
	}
	return fmt.Sprintf("holds dodging %v, held by its holder %s", holds, strings.Join(own, " ")), nil
}

// dodgingDisplay is what the registry's display says for Dodging's ref.
func dodgingDisplay(*definitionWorld) (string, error) {
	display, ok := conditions.DisplayFor(*refs.Conditions.Dodging())
	if !ok {
		return "no display", nil
	}
	return fmt.Sprintf("%q: %q", display.Name, display.Detail), nil
}

// dodgingGives are the two ways Dodging is given to B, each remembered by its
// world so a step can give it again: the registry's Dodging, made through
// the registry's door with the identity the Dodge ability gives it, and the
// wished file given as an author's status.
func dodgingGives() (rebuilt, wished func(*definitionWorld) error, again map[*definitionWorld]func(*definitionWorld) error) {
	again = map[*definitionWorld]func(*definitionWorld) error{}
	remembered := func(give func(*definitionWorld) error) func(*definitionWorld) error {
		return func(w *definitionWorld) error {
			again[w] = give
			return give(w)
		}
	}
	rebuilt = remembered(func(w *definitionWorld) error {
		made, err := conditions.CreateFromRef(combatabilities.DodgingIdentity("B", "B-dodge"))
		if err != nil {
			return err
		}
		return w.giveByHand("B", made.Condition)
	})
	wished = remembered(func(w *definitionWorld) error { return w.giveWished("dodging", "B") })
	return rebuilt, wished, again
}

// dodgingSteps are everything the hand-written Dodging did that a player or
// the game can observe, one step each; its answers at the judge's commit are
// testdata/wished/dodging_judge.txt.
func dodgingSteps(gives map[*definitionWorld]func(*definitionWorld) error) []wishedStep {
	return []wishedStep{
		{"an attack against the holder", func(w *definitionWorld) (string, error) { return w.attackEdge("C", "B", nil) }},
		{"the holder's dex save", func(w *definitionWorld) (string, error) { return w.saveEdge("B", abilities.DEX) }},
		{"the holder's str save", func(w *definitionWorld) (string, error) { return w.saveEdge("B", abilities.STR) }},
		{"the holder's own attack", func(w *definitionWorld) (string, error) { return w.attackEdge("B", "C", nil) }},
		{"an attack by the holder's attacker on a third member", func(w *definitionWorld) (string, error) { return w.attackEdge("C", "A", nil) }},
		{"told before attacking the holder", func(w *definitionWorld) (string, error) { return w.toldAgainst("C", "B") }},
		{"the holder told before its own attack", func(w *definitionWorld) (string, error) { return w.toldOwn("B", "C") }},
		{"a self-attack, told against its target", func(w *definitionWorld) (string, error) { return w.toldAgainst("B", "B") }},
		{"a self-attack, told to its actor", func(w *definitionWorld) (string, error) { return w.toldOwn("B", "B") }},
		{"held", func(w *definitionWorld) (string, error) { return w.heldness("B") }},
		{"the registry's display", dodgingDisplay},
		{"saved and loaded while held", func(w *definitionWorld) (string, error) {
			if err := w.reload(); err != nil {
				return "", err
			}
			return w.heldness("B")
		}},
		{"after loading, an attack against the holder", func(w *definitionWorld) (string, error) { return w.attackEdge("C", "B", nil) }},
		{"another member's turn starts", func(w *definitionWorld) (string, error) {
			return w.endsOn("B", func() error { return w.turnStart("C") })
		}},
		{"the holder's turn starts", func(w *definitionWorld) (string, error) {
			return w.endsOn("B", func() error { return w.turnStart("B") })
		}},
		{"held after it ends", func(w *definitionWorld) (string, error) { return w.heldness("B") }},
		{"given again, then the holder rests", func(w *definitionWorld) (string, error) {
			if err := gives[w](w); err != nil {
				return "", err
			}
			return w.endsOn("B", func() error { return w.rest("B") })
		}},
	}
}

// The hand-written Dodging is gone. Its answers to these steps, printed by
// running this example at the judge's commit, are
// testdata/wished/dodging_judge.txt; TestTheRebuiltDodgingAnswersAsTheJudge
// holds the rebuilt column to them, word for word.
func Example_wishedDodging() {
	rebuilt, wished, again := dodgingGives()
	lines, err := playColumns([]string{"rebuilt", "wished"}, []func(*definitionWorld) error{rebuilt, wished}, dodgingSteps(again))
	if err != nil {
		panic(err)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	// Output:
	// an attack against the holder: rebuilt disadvantage, wished disadvantage
	// the holder's dex save: rebuilt advantage, wished advantage
	// the holder's str save: rebuilt nothing, wished nothing
	// the holder's own attack: rebuilt nothing, wished nothing
	// an attack by the holder's attacker on a third member: rebuilt nothing, wished nothing
	// told before attacking the holder: rebuilt [Dodging applies: Disadvantage on the attack roll; because "The target is dodging"], wished [Configured effects depends: The target holds configured effects whose details are not known.; because "Depends on the target's configured effects"] [Configured effects depends: The target holds configured effects whose details are not known.; because "Depends on the target's configured effects"]
	// the holder told before its own attack: rebuilt nothing, wished [Dodging does_not_apply: Advantage on matching saving throws.; because "This effect applies to saving_throw, not outgoing_damage"]
	// a self-attack, told against its target: rebuilt [Dodging applies: Disadvantage on the attack roll; because "The target is dodging"], wished [Configured effects depends: The target holds configured effects whose details are not known.; because "Depends on the target's configured effects"] [Configured effects depends: The target holds configured effects whose details are not known.; because "Depends on the target's configured effects"]
	// a self-attack, told to its actor: rebuilt nothing, wished [Dodging does_not_apply: Advantage on matching saving throws.; because "This effect applies to saving_throw, not outgoing_damage"]
	// held: rebuilt holds dodging true, held by its holder true, wished holds dodging false, held by its holder false true
	// the registry's display: rebuilt "Dodging": "Attack rolls against a dodging creature have disadvantage, and it has advantage on Dexterity saving throws.", wished "Dodging": "Attack rolls against a dodging creature have disadvantage, and it has advantage on Dexterity saving throws."
	// saved and loaded while held: rebuilt holds dodging true, held by its holder true, wished holds dodging false, held by its holder false true
	// after loading, an attack against the holder: rebuilt disadvantage, wished disadvantage
	// another member's turn starts: rebuilt kept, no removal published, wished kept, no removal published
	// the holder's turn starts: rebuilt gone, removed because turn_start, wished gone, removed because turn_start, turn_start
	// held after it ends: rebuilt holds dodging false, held by its holder no records, wished holds dodging false, held by its holder no records
	// given again, then the holder rests: rebuilt gone, removed because rest, wished gone, removed because rest, rest
}

func Example_wishedRecklessAttack() {
	lines, err := playWished(
		func(w *definitionWorld) error {
			return w.giveByHand("B", conditions.NewRecklessAttackCondition("B"))
		},
		func(w *definitionWorld) error { return w.giveWished("reckless_attack", "B") },
		[]wishedStep{
			{"the holder's melee attack", func(w *definitionWorld) (string, error) { return w.attackEdge("B", "C", nil) }},
			{"the holder's ranged attack", func(w *definitionWorld) (string, error) {
				return w.attackEdge("B", "C", func(f *contributions.Frame) { f.Action.Melee = contributions.Known(false) })
			}},
			{"the holder's opportunity attack", func(w *definitionWorld) (string, error) {
				return w.attackEdge("B", "C", func(f *contributions.Frame) { f.Action.Opportunity = contributions.Known(true) })
			}},
			{"an attack against the holder", func(w *definitionWorld) (string, error) { return w.attackEdge("C", "B", nil) }},
			{"told before attacking the holder", func(w *definitionWorld) (string, error) {
				frame, err := w.tellingFrame("C", "B")
				if err != nil {
					return "", err
				}
				out, err := conditions.AssessTargetHeldEffects(&conditions.AssessTargetHeldEffectsInput{Frame: frame})
				if err != nil {
					return "", err
				}
				return toldRows(out.Effects), nil
			}},
			{"control, the wished definition is told at all: the holder told before its own melee attack", func(w *definitionWorld) (string, error) {
				frame, err := w.tellingFrame("B", "C")
				if err != nil {
					return "", err
				}
				out, err := conditions.AssessActionEffects(&conditions.AssessActionEffectsInput{Conditions: w.holder("B").GetConditions(), Frame: frame})
				if err != nil {
					return "", err
				}
				return toldRows(out.Effects), nil
			}},
			{"after the holder's turn starts", func(w *definitionWorld) (string, error) { return w.afterTurnStart("B") }},
		})
	if err != nil {
		panic(err)
	}
	for _, line := range lines {
		fmt.Println(line)
	}
	// Output:
	// the holder's melee attack: by hand advantage, wished advantage
	// the holder's ranged attack: by hand nothing, wished nothing
	// the holder's opportunity attack: by hand nothing, wished nothing
	// an attack against the holder: by hand advantage, wished advantage
	// told before attacking the holder: by hand [Reckless Attack applies: Advantage on the attack roll], wished [Configured effects depends: The target holds configured effects whose details are not known.] [Configured effects depends: The target holds configured effects whose details are not known.]
	// control, the wished definition is told at all: the holder told before its own melee attack: by hand [Reckless Attack applies: Advantage on the attack roll], wished [Reckless Attack applies: Advantage on the attack roll]
	// after the holder's turn starts: by hand gone, wished gone
}
