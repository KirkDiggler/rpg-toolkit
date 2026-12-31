// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
)

// LevelRequirements is what one class level ADDS to what a character is asked.
//
// It is the same shape [classes.Grant] already had for what a level gives: a
// level-tagged row, authored as data (design R4.1). Requirements used to be one
// value per class with no level in it at all, so the only thing any class could
// gain above level 1 was its subclass — a level-up screen driven by that
// surface would have rendered an empty form forever.
//
// A row says what THIS level adds, never a running total. Rogue expertise at 1
// and again at 6 is two rows of the same kind, which a cumulative total could
// not hold in one singular field without losing one of them.
type LevelRequirements struct {
	// Level is the class level these requirements are gained at.
	Level int

	// Requirements is what the level asks for.
	Requirements
}

// ChoiceIDs returns the identifier of every choice these requirements ask for,
// in a stable order.
//
// One list rather than eleven fields, so that a caller comparing two sets of
// requirements — "what does THIS level newly ask for?" — does not have to know
// which kinds of requirement exist, and does not silently miss a kind added
// later.
func (r *Requirements) ChoiceIDs() []ChoiceID {
	if r == nil {
		return nil
	}

	ids := make([]ChoiceID, 0)

	if r.Skills != nil {
		ids = append(ids, r.Skills.ID)
	}
	for _, req := range r.AdditionalSkills {
		if req != nil {
			ids = append(ids, req.ID)
		}
	}
	for _, req := range r.Equipment {
		if req != nil {
			ids = append(ids, req.ID)
		}
	}
	for _, req := range r.Languages {
		if req != nil {
			ids = append(ids, req.ID)
		}
	}
	if r.Tools != nil {
		ids = append(ids, r.Tools.ID)
	}
	if r.FightingStyle != nil {
		ids = append(ids, r.FightingStyle.ID)
	}
	if r.Expertise != nil {
		ids = append(ids, r.Expertise.ID)
	}
	// A subclass choice none of whose subclasses plays is not asked: it
	// stays on the row only to say so (SubclassRequirement.NotAvailable).
	if r.Subclass != nil && len(r.Subclass.Options) > 0 {
		ids = append(ids, r.Subclass.ID)
	}
	if r.Cantrips != nil {
		ids = append(ids, r.Cantrips.ID)
	}
	for _, req := range r.AdditionalCantrips {
		if req != nil {
			ids = append(ids, req.ID)
		}
	}
	if r.Spellbook != nil {
		ids = append(ids, r.Spellbook.ID)
	}

	return ids
}

// GetClassRequirementsGainedAtLevel returns everything a class asks for AT a
// class level and did not ask for before it.
//
// This is the primitive both creation and advancement read (design R4.2).
// Creation asks at level 1, where "gained at" and "has in total" are the same
// answer; advancement asks at level N, where every choice an earlier level
// required has already been made and only the difference is a question.
//
// Three sources compose into the answer, each owning exactly one fact:
//
//   - the class's authored row for that level, which is data;
//   - the spell and cantrip questions, DERIVED from the class's progression
//     table rather than authored beside it (R4.6);
//   - the subclass, derived from [classes.Data].SubclassLevel rather than
//     restated per class (R4.3: one fact, one home).
//
// Returns an empty (non-nil) Requirements for a level that asks nothing, which
// is most levels of most classes and is a valid level, not an error.
func GetClassRequirementsGainedAtLevel(classID classes.Class, classLevel int) *Requirements {
	reqs := &Requirements{}
	if classLevel < 1 {
		return reqs
	}

	for _, row := range classLevelRequirements(classID) {
		if row.Level == classLevel {
			*reqs = row.Requirements
			break
		}
	}

	addDerivedSpellRequirements(reqs, classID, classLevel)

	// The subclass is chosen at exactly one level, and that level is a field on
	// the class rather than a row here: cleric at 1, wizard at 2, fighter at 3,
	// one fact with three answers and no branching (design §2).
	classData := classes.ClassData[classID]
	if classData != nil && classData.SubclassLevel == classLevel {
		reqs.Subclass = subclassRequirement(classID, classData, classLevel)
	}

	return reqs
}

// GetClassChoiceIDsGainedAtLevel names the choices a class asks for at a class
// level and did not ask for before it.
//
// It was the difference between two cumulative totals while requirements were
// level-blind; now the level's own row IS the answer, so the subtraction is
// gone along with the function it subtracted.
func GetClassChoiceIDsGainedAtLevel(classID classes.Class, classLevel int) []ChoiceID {
	if classLevel < 1 {
		return nil
	}
	return GetClassRequirementsGainedAtLevel(classID, classLevel).ChoiceIDs()
}

// SubclassPlays reports whether sub plays when its class chooses it, at
// level (rpg-project#2062): whether the rulebook holds something sub gives
// then. That is a row at that level ([classes.GetSubclassGrantsGainedAtLevel]),
// or, for a choice made at creation (level 1), what creation gives it
// ([GetSubclassModifications]: a cleric domain's spells, proficiencies and
// bonus picks). A subclass with neither would be recorded and change
// nothing on the sheet, so it is not offered.
//
// It is the one definition the subclass choice is narrowed by, read from
// the data: a subclass is offered by giving it a row, never by a list.
// What it reads is the data, not whether what that data names is built: a
// row giving a mark with no effect (Open Hand Technique) plays, as does a
// domain whose signature feature says "Not yet implemented."; substance
// written in code outside the rows and the modifications (the draft's
// cleric switches, Disciple of Life) is not seen, and no subclass has only
// that today.
func SubclassPlays(sub classes.Subclass, level int) bool {
	if len(classes.GetSubclassGrantsGainedAtLevel(sub, level)) > 0 {
		return true
	}
	return level == 1 && GetSubclassModifications(sub) != nil
}

// SubclassNotAvailable is the one line a class's subclass choice says when
// none of the class's subclasses plays ([SubclassPlays]): "Choosing your
// Bard College is not available yet." Empty for a class that offers one,
// or chooses none. The level that asks is taken without the choice, and
// nothing is owed later: a character is created new to get one.
func SubclassNotAvailable(class classes.Class) string {
	data := classes.ClassData[class]
	if data == nil || data.SubclassLevel == 0 {
		return ""
	}
	for _, sub := range data.Subclasses {
		if SubclassPlays(sub, data.SubclassLevel) {
			return ""
		}
	}
	return "Choosing your " + data.SubclassLabel + " is not available yet."
}

// subclassRequirement is class's subclass choice at level, the level the
// class chooses at: its subclasses that play offered, the rest held back,
// and the line [SubclassNotAvailable] when none plays. The class's own list
// is copied, never edited.
func subclassRequirement(class classes.Class, data *classes.Data, level int) *SubclassRequirement {
	req := &SubclassRequirement{
		ID:           ChoiceID(data.SubclassChoiceID),
		Options:      []classes.Subclass{},
		Label:        data.SubclassLabel,
		NotAvailable: SubclassNotAvailable(class),
	}
	for _, sub := range data.Subclasses {
		if SubclassPlays(sub, level) {
			req.Options = append(req.Options, sub)
			if req.Gives == nil {
				req.Gives = map[classes.Subclass][]Given{}
			}
			req.Gives[sub] = SubclassGives(sub, level)
		} else {
			req.HeldBack = append(req.HeldBack, sub)
		}
	}
	return req
}
