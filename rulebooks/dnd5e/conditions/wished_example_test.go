// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later
package conditions_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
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
	worlds := []*definitionWorld{}
	defer func() {
		for _, w := range worlds {
			_ = w.close()
		}
	}()
	for _, give := range []func(*definitionWorld) error{byHand, wished} {
		w, err := newDefinitionWorld()
		if err != nil {
			return nil, err
		}
		worlds = append(worlds, w)
		if err := give(w); err != nil {
			return nil, err
		}
	}
	lines := []string{}
	for _, step := range steps {
		answers := []string{}
		for _, w := range worlds {
			answer, err := step.do(w)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", step.say, err)
			}
			answers = append(answers, answer)
		}
		lines = append(lines, fmt.Sprintf("%s: by hand %s, wished %s", step.say, answers[0], answers[1]))
	}
	return lines, nil
}

func Example_wishedDodging() {
	lines, err := playWished(
		func(w *definitionWorld) error { return w.giveByHand("B", conditions.NewDodgingCondition("B")) },
		func(w *definitionWorld) error { return w.giveWished("dodging", "B") },
		[]wishedStep{
			{"an attack against the holder", func(w *definitionWorld) (string, error) { return w.attackEdge("C", "B", nil) }},
			{"the holder's dex save", func(w *definitionWorld) (string, error) { return w.saveEdge("B", abilities.DEX) }},
			{"the holder's str save", func(w *definitionWorld) (string, error) { return w.saveEdge("B", abilities.STR) }},
			{"the holder's own attack", func(w *definitionWorld) (string, error) { return w.attackEdge("B", "C", nil) }},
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
			{"the holder told before its own attack", func(w *definitionWorld) (string, error) {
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
	// an attack against the holder: by hand disadvantage, wished disadvantage
	// the holder's dex save: by hand advantage, wished advantage
	// the holder's str save: by hand nothing, wished nothing
	// the holder's own attack: by hand nothing, wished nothing
	// told before attacking the holder: by hand [Dodging applies: Disadvantage on the attack roll], wished [Configured effects depends: The target holds configured effects whose details are not known.] [Configured effects depends: The target holds configured effects whose details are not known.]
	// the holder told before its own attack: by hand nothing, wished [Dodging does_not_apply: Advantage on matching saving throws.]
	// after the holder's turn starts: by hand gone, wished gone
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
