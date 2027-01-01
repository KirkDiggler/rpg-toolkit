package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// compileSubclassChoices admits only choices declared by this subclass. Host
// supplied source tags cannot promote a class skill to a subclass bonus.
func compileSubclassChoices(subclass classes.Subclass, submitted []choices.Submission) ([]choices.ChoiceData, error) {
	// What the subclass's row asks at creation (level 1).
	allowed := map[choices.ChoiceID]shared.ChoiceCategory{}
	if asks := choices.GetSubclassRequirementsGainedAtLevel(subclass, 1); asks != nil {
		for _, req := range asks.AdditionalCantrips {
			allowed[req.ID] = shared.ChoiceCantrips
		}
		for _, req := range asks.AdditionalSkills {
			allowed[req.ID] = shared.ChoiceSkills
		}
		for _, req := range asks.Languages {
			allowed[req.ID] = shared.ChoiceLanguages
		}
	}
	seen := map[choices.ChoiceID]bool{}
	result := make([]choices.ChoiceData, 0, len(submitted))
	for _, sub := range submitted {
		category, ok := allowed[sub.ChoiceID]
		if !ok || category != sub.Category {
			return nil, rpgerr.New(rpgerr.CodeInvalidArgument,
				choices.NotDeclared(shared.SourceSubclass, sub.Category))
		}
		if seen[sub.ChoiceID] {
			return nil, rpgerr.New(rpgerr.CodeInvalidArgument,
				choices.AnsweredTwice(shared.SourceSubclass, category))
		}
		seen[sub.ChoiceID] = true
		record := choices.ChoiceData{Source: shared.SourceSubclass, Category: category, ChoiceID: sub.ChoiceID}
		values := append([]shared.SelectionID(nil), sub.Values...)
		switch category {
		case shared.ChoiceCantrips:
			record.SpellSelection = values
		case shared.ChoiceSkills:
			record.SkillSelection = values
		case shared.ChoiceLanguages:
			record.LanguageSelection = values
		}
		result = append(result, record)
	}
	return result, nil
}

// validateSubclassCantrips requires a bonus pick to add a spell. It compares
// canonical spell IDs across all sources, so selection order cannot permit a
// duplicate cleric/druid spell such as Guidance or Resistance.
func (d *Draft) validateSubclassCantrips() error {
	known := map[string]bool{}
	for _, choice := range d.choices {
		if choice.Category == shared.ChoiceCantrips && choice.Source != shared.SourceSubclass {
			for _, id := range choice.SpellSelection {
				known[id] = true
			}
		}
	}
	for _, choice := range d.choices {
		if choice.Category == shared.ChoiceCantrips && choice.Source == shared.SourceSubclass {
			for _, id := range choice.SpellSelection {
				if known[id] {
					return rpgerr.Newf(rpgerr.CodeInvalidArgument, "subclass cantrip %s is already known", id)
				}
				known[id] = true
			}
		}
	}
	return nil
}
