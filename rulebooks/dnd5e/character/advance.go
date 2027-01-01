// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// AdvanceInput contains everything a level needs that the toolkit cannot
// derive for itself.
type AdvanceInput struct {
	// ClassID is the class the new level is taken in. Until multiclassing
	// exists it must equal the character's own class (R2.4); it is stated
	// rather than assumed so the caller that opens that seam is the one that
	// changes, not this signature.
	ClassID classes.Class

	// HitPointMethod selects how the hit point gain is produced. The toolkit
	// computes the VALUE; the caller never supplies it (R4.3), because a
	// caller-supplied number would put a game rule in the orchestrator.
	// [HitPointMethodMax] is level 1 only and is refused here.
	HitPointMethod HitPointMethod

	// Choices are the selections this level requires. May be empty — and must
	// be, for a level that requires none: a choice nobody asked for would be
	// written into an append-only record that can never be corrected.
	Choices []choices.ChoiceData

	// Roller supplies the randomness for [HitPointMethodRolled]. Nil defaults
	// to dice.NewRoller(), the same contract [saves.SavingThrowInput] and
	// [saves.DeathSaveInput] carry. It is a source of faces, not a hit point
	// total, so it does not put the rule in the caller.
	Roller dice.Roller
}

// AdvanceOutput reports what the level did.
type AdvanceOutput struct {
	// Entry is the record entry that was appended.
	Entry LevelEntry

	// Gained describes what this level added, for display. DERIVED from the
	// entry plus the current rules, never stored — see [LevelEntry].
	Gained GainedAtLevel
}

// GainedAtLevel is what one level added to a character, as the character can
// describe it immediately afterwards.
//
// It is a projection for display and nothing reads it back: every field here
// is recomputable from the level record and the current rules, which is the
// whole point of storing inputs rather than effects (design §7.1).
type GainedAtLevel struct {
	// CharacterLevel is the level the character now holds — the total number
	// of levels taken.
	CharacterLevel int

	// ClassLevel is the number of levels now taken in the class this level was
	// taken in. Grants and class resources are indexed by this, never by
	// CharacterLevel (R4.6).
	ClassLevel int

	// Features are the refs of the features this level granted.
	Features []core.Ref

	// Statuses are the ids of the statuses this level gave the character to
	// hold, leaving out any it already held.
	Statuses []string

	// HitPointGain is what this level added to maximum hit points.
	HitPointGain int

	// ProficiencyBonus is the bonus the character now has, derived from
	// CharacterLevel (R4.7). Reported because it is the number most likely to
	// have moved without anything visible granting it.
	ProficiencyBonus int

	// Resources are the pools whose maximum this level moved, in key order.
	//
	// A slot increase is not a question and is applied without asking (R4.6),
	// which means nothing on the level-up screen would mention it unless the
	// engine says so. This is what lets a response read "1st-level spell slots
	// 2 to 3" instead of leaving the player to notice (R4.7).
	Resources []ResourceChange
}

// ResourceChange is one pool whose maximum a level moved.
//
// From is 0 for a pool the character did not have before, which is the same
// thing said about a maximum that rose from nothing; To is 0 for a pool the
// level removed (rage at barbarian 20, which is unlimited).
type ResourceChange struct {
	// Key names the pool.
	Key coreResources.ResourceKey

	// From is the maximum before this level.
	From int

	// To is the maximum after it.
	To int
}

// Advance takes one more level in a class, appending it to the character's
// record and applying what that level grants.
//
// This is the primitive character advancement was missing: until it existed a
// [classes.Grant] was consumed only by draft compilation, so nothing could
// apply one to a character that already exists. The same act is what a
// subclass at 3, an ability score improvement at 4, a feat, or a boon will
// each use — level 2 is the cheapest thing that proves it, not the goal.
//
// What it does, in order (design §4.1): validate everything and reject before
// mutating anything; count the character level and the class level separately;
// take the grants gained AT that class level, never the cumulative set, which
// would grant every level-1 feature a second time (R3.2); build the features
// those grants name; give the statuses they name; then, for a level that
// chose a subclass, build and give what that subclass's rows give at the
// class level ([classes.GetSubclassGrantsGainedAtLevel]) and record the
// subclass on the sheet ([Character.Subclass]); resize the class pools; add
// the hit points; append the entry. A built feature is a value on the sheet;
// nothing goes on a bus.
//
// **It is atomic.** Everything that can fail happens before anything is
// mutated. A failed Advance leaves the character exactly as it was, record
// included (R4.2).
//
// It refuses a character that is in combat (R4.1): advancement is a
// between-run act, and granting a feature to a character mid-turn is a
// different problem this design does not solve.
//
// Returns a populated output or an error, never (nil, nil) (R4.4).
func (c *Character) Advance(ctx context.Context, input *AdvanceInput) (*AdvanceOutput, error) {
	if input == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "advance input is required")
	}
	if err := c.checkCanAdvance(input); err != nil {
		return nil, err
	}

	characterLevel := len(c.levels) + 1
	classLevel := c.ClassLevel(input.ClassID) + 1

	grants := levelRows.grants(input.ClassID, classLevel)
	if err := checkGrantsApplicable(grants, input.ClassID, classLevel); err != nil {
		return nil, err
	}
	if err := c.checkLevelChoices(input, classLevel); err != nil {
		return nil, err
	}

	// The subclass this level chose, if it asked for one, else the one the
	// sheet holds, and what that subclass's rows give at this class level.
	// What a subclass brings comes only from its rows
	// ([classes.GetSubclassGrants]); each status records the subclass as
	// what it came from. A subclass row is held to what advancement applies
	// the same way the class's are.
	chosen := chosenSubclass(input.Choices)
	sub := c.levelSubclass(input)
	subclassGrants := levelRows.subclassGrants(sub, classLevel)
	if err := checkGrantsApplicable(subclassGrants, input.ClassID, classLevel); err != nil {
		return nil, err
	}

	// What the level's choices become on the sheet, built through the compiler
	// creation uses (R4.4c). Built with the rest of the validation because a
	// choice naming something this build cannot turn into a ref is a content
	// defect and must stop the level rather than produce a sheet quietly
	// missing a spell — the same reason finalization compiles before it builds.
	chosenCantrips, err := compileKnownSpells(input.Choices, shared.ChoiceCantrips, "cantrip")
	if err != nil {
		return nil, err
	}
	chosenSpells, err := compileKnownSpells(input.Choices, shared.ChoiceSpells, "spell")
	if err != nil {
		return nil, err
	}
	if err := c.checkNothingAlreadyKnown(chosenCantrips, chosenSpells); err != nil {
		return nil, err
	}
	// What the level's rows grant outright (a cleric domain's spells at 3),
	// beside what was chosen; one already known is left out.
	grantedCantrips, grantedSpells := spellsGranted(slices.Concat(grants, subclassGrants))
	chosenCantrips, err = appendSpellGrants(chosenCantrips, withoutKnown(grantedCantrips, c.knownCantrips))
	if err != nil {
		return nil, err
	}
	chosenSpells, err = appendSpellGrants(chosenSpells, withoutKnown(grantedSpells, c.knownSpells))
	if err != nil {
		return nil, err
	}

	newFeatures, err := c.buildGranted(grants)
	if err != nil {
		return nil, err
	}
	// The level's statuses, given now so a giving the rulebook refuses fails
	// the level before anything is committed. One the sheet already holds is
	// left out: a grant's status is held once.
	newStatuses, err := c.buildGrantedStatuses(grants, input.ClassID)
	if err != nil {
		return nil, err
	}

	// The fighting style this level chose, if it asked for one, given the way
	// creation gives a fighter's ([fightingStyleGiving]): its status, with
	// the class being advanced as what it came from.
	if style := chosenFightingStyle(input.Choices); style != nil {
		giving, err := fightingStyleGiving(*style, input.ClassID)
		if err != nil {
			return nil, err
		}
		styled, err := giveStatuses([]classes.StatusRef{giving})
		if err != nil {
			return nil, err
		}
		newStatuses = append(newStatuses, withoutHeld(slices.Concat(c.statuses, newStatuses), styled)...)
	}

	subclassFeatures, err := c.buildGranted(subclassGrants)
	if err != nil {
		return nil, err
	}
	newFeatures = append(newFeatures, subclassFeatures...)
	subclassStatuses, err := statusesGainedFrom(
		slices.Concat(c.statuses, newStatuses), subclassGrants, subclassRef(sub))
	if err != nil {
		return nil, err
	}
	newStatuses = append(newStatuses, subclassStatuses...)

	// The proficiencies the level's rows grant and its answers chose, added
	// to the sheet's by the applier creation uses ([gainOf]); an answer
	// naming one already held has been refused above, and the expertise was
	// judged over this same gain ([Character.checkExpertiseHeld]).
	proficient := c.levelGain(input, classLevel).onto(c.proficiencies())

	hitPointGain, err := c.rollHitPointGain(ctx, input)
	if err != nil {
		return nil, err
	}

	entry := LevelEntry{
		Level:          characterLevel,
		ClassID:        input.ClassID,
		HitPointGain:   hitPointGain,
		HitPointMethod: input.HitPointMethod,
		Choices:        cloneChoices(input.Choices),
	}

	// How much the hit point maximum grows with this level, read from the
	// sheet as it is and as the level will make it. A maximum that cannot be
	// read refuses the level here, before anything is committed.
	// The commit writes this same sheet, so the growth read is the growth
	// written.
	made := maximumSheet{
		base:   c.maxHitPoints + hitPointGain,
		levels: append(slices.Clone(c.levels), entry),
		held:   slices.Concat(c.statuses, newStatuses),
	}
	grew, err := c.maximumGrowth(
		maximumSheet{base: c.maxHitPoints, levels: c.levels, held: c.statuses}, made)
	if err != nil {
		return nil, rpgerr.Wrapf(err, "%s level %d", input.ClassID, classLevel)
	}

	resourceChanges := c.commitLevel(commitLevelInput{
		entry:          entry,
		made:           made,
		newFeatures:    newFeatures,
		subclass:       chosen,
		knownCantrips:  chosenCantrips,
		knownSpells:    chosenSpells,
		proficient:     proficient,
		classLevel:     classLevel,
		characterLevel: characterLevel,
		maximumGrowth:  grew,
	})

	// The record the caller is handed is a copy: the entry on the sheet is
	// append-only, and a shared Choices slice would let a reader edit it.
	reported := entry
	reported.Choices = cloneChoices(entry.Choices)

	return &AdvanceOutput{
		Entry: reported,
		Gained: GainedAtLevel{
			CharacterLevel:   characterLevel,
			ClassLevel:       classLevel,
			Features:         grantedFeatureRefs(newFeatures),
			Statuses:         grantedStatusIDs(newStatuses),
			HitPointGain:     hitPointGain,
			ProficiencyBonus: c.ProficiencyBonus(),
			Resources:        resourceChanges,
		},
	}, nil
}

// checkCanAdvance holds every refusal that depends only on the input and the
// character's current state, so that Advance reads as validate-then-act.
func (c *Character) checkCanAdvance(input *AdvanceInput) error {
	if len(c.levels) == 0 {
		return rpgerr.NewfWithOpts(rpgerr.CodeInvalidState, []rpgerr.Option{
			rpgerr.WithMeta("character_id", c.id),
		}, "character %q has no level record, so there is no level to advance FROM", c.id)
	}

	if input.ClassID == "" {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "class is required")
	}

	// R2.4: every entry names the character's own class. This is the seam
	// multiclassing will open, and refusing here is what keeps a record from
	// recording a level nothing else in the engine believes in.
	if input.ClassID != c.classID {
		return rpgerr.NewfWithOpts(rpgerr.CodeNotAllowed, []rpgerr.Option{
			rpgerr.WithMeta("character_id", c.id),
			rpgerr.WithMeta("requested_class", string(input.ClassID)),
			rpgerr.WithMeta("character_class", string(c.classID)),
		}, "cannot take a level in %q: character %q is a %q and multiclassing does not exist yet",
			input.ClassID, c.id, c.classID)
	}

	switch input.HitPointMethod {
	case HitPointMethodRolled, HitPointMethodAverage:
	case HitPointMethodMax:
		return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
			rpgerr.WithMeta("character_id", c.id),
		}, "hit point method %q is level 1 only; a level gained later is rolled or averaged",
			input.HitPointMethod)
	default:
		return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
			rpgerr.WithMeta("character_id", c.id),
		}, "unknown hit point method %q", input.HitPointMethod)
	}

	// R4.11: a level must be EARNED. Entitlement is derived from the experience
	// total by the 2014 threshold table, and the gap between it and the record
	// is the whole of the "level up available" signal — there is no flag to go
	// stale. The rule lives here because the toolkit owns rules: the same check
	// in the orchestrator would be a game rule in the API, and an API that can
	// decide when a level is earned is one that can grant one.
	if taking := len(c.levels) + 1; taking > c.EntitledLevel() {
		return rpgerr.NewfWithOpts(rpgerr.CodePrerequisiteNotMet, []rpgerr.Option{
			rpgerr.WithMeta("character_id", c.id),
			rpgerr.WithMeta("experience", c.experience),
			rpgerr.WithMeta("required_experience", ExperienceThresholdForLevel(taking)),
			rpgerr.WithMeta("entitled_level", c.EntitledLevel()),
		}, "character %q has %d experience and level %d needs %d",
			c.id, c.experience, taking, ExperienceThresholdForLevel(taking))
	}

	// R4.1. InCombat is what the sheet itself can answer: it holds a live
	// action economy from its first turn in a fight until the session clears
	// it when the fight dissolves. A character seated in an encounter that has
	// not yet reached its first turn is not visible from here — the sheet does
	// not know what an encounter is — so this refusal is narrower than the
	// rule it enforces. It is the only signal on this side of the seam.
	if c.InCombat() {
		return rpgerr.NewfWithOpts(rpgerr.CodeTimingRestriction, []rpgerr.Option{
			rpgerr.WithMeta("character_id", c.id),
		}, "character %q is in combat; advancement is a between-run act", c.id)
	}

	return nil
}

// checkGrantsApplicable refuses a grant this primitive would only half apply.
//
// A grant carries proficiencies, languages, equipment and spells as well as
// features and statuses. Advancement applies features, statuses, the
// proficiencies and languages a row grants (through [gainOf], as creation
// does) and its spells ([spellsGranted]: a domain's spells at 3); it does
// not apply a row's equipment. It is run over the class's grants and over
// the level's subclass's grants. No grant above level 1 carries equipment
// today, so this forbids nothing that exists: it is here so that the day
// one does, the level fails loudly instead of quietly dropping half of
// what it granted.
func checkGrantsApplicable(grants []classes.Grant, classID classes.Class, classLevel int) error {
	for _, grant := range grants {
		var carried string
		switch {
		case len(grant.Equipment) > 0:
			carried = "equipment"
		default:
			continue
		}

		return rpgerr.NewfWithOpts(rpgerr.CodeNotAllowed, []rpgerr.Option{
			rpgerr.WithMeta("class", string(classID)),
			rpgerr.WithMeta("class_level", classLevel),
			rpgerr.WithMeta("carries", carried),
		}, "%s level %d grants %s, which advancement cannot apply; "+
			"applying the rest would leave the character quietly incomplete",
			classID, classLevel, carried)
	}

	return nil
}

// checkLevelChoices is the whole of what a level asks of its input: that the
// choices this level requires are the choices it was given, that they are
// legal answers, and that advancement can actually apply them.
//
// It used to check PRESENCE only — a set of supplied ids against a set of
// required ids — so three off-list spells under the right id passed, and so did
// one spell where the level asked for two. Creation validates through
// [choices.Validator]; advancement now validates through the same one, against
// the requirements that level gained (design R4.4b: "Presence is not
// validation").
//
// A level that grants nothing is a valid level — several classes have them —
// so an empty requirement set is not by itself an error.
func (c *Character) checkLevelChoices(input *AdvanceInput, classLevel int) error {
	required := c.levelRequirements(input.ClassID, classLevel, c.levelSubclass(input))
	ids := required.ChoiceIDs()
	// What an answer may name: the asked ids and a subclass choice that is
	// not asked (none of its subclasses plays), so an answer to it reaches
	// the judge and is refused in its words ("… is not available yet").
	answerable := ids
	if required.Subclass != nil && len(required.Subclass.Options) == 0 {
		answerable = append(slices.Clone(ids), required.Subclass.ID)
	}

	if len(answerable) == 0 {
		if len(input.Choices) > 0 {
			return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
				rpgerr.WithMeta("class", string(input.ClassID)),
				rpgerr.WithMeta("class_level", classLevel),
			}, "%s level %d requires no choices, but %d were supplied; the record is append-only "+
				"and a choice nothing asked for could never be taken back",
				input.ClassID, classLevel, len(input.Choices))
		}
		return nil
	}

	if err := checkRequirementsApplicable(required, input.ClassID, classLevel); err != nil {
		return err
	}
	if err := checkRequirementsAnswerable(required, input.ClassID, classLevel); err != nil {
		return err
	}
	if err := checkNothingUnasked(input, answerable, classLevel); err != nil {
		return err
	}
	// An answer that selects nothing is left out of the submissions, so the
	// validator below never sees it; refused here, it is never appended to
	// the record (rpg-project#2038).
	if empty := choices.NothingChosen(input.Choices); empty != nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, empty.Message,
			rpgerr.WithMeta("class", string(input.ClassID)),
			rpgerr.WithMeta("class_level", classLevel),
			rpgerr.WithMeta("choice_id", string(empty.ChoiceID)))
	}

	// A proficiency already held is refused in its own words first, then
	// the answers are judged against what the level offers THIS character
	// ([Character.offerProficiencies]), the view [Character.NextLevelRequirements]
	// shows: a question whose count shrank to what is left is answered by
	// what is left.
	if err := c.checkNothingAlreadyProficient(input.Choices, input.ClassID, classLevel); err != nil {
		return err
	}
	if err := c.checkExpertiseHeld(input, classLevel); err != nil {
		return err
	}
	c.offerProficiencies(required)
	result := choices.NewValidator().Validate(required, choices.SubmissionsFrom(input.Choices))
	if !result.Valid && len(result.Errors) > 0 {
		first := result.Errors[0]
		return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
			rpgerr.WithMeta("class", string(input.ClassID)),
			rpgerr.WithMeta("class_level", classLevel),
			rpgerr.WithMeta("choice_id", string(first.ChoiceID)),
			rpgerr.WithMeta("category", string(first.Category)),
		}, "%s level %d: %s", input.ClassID, classLevel, first.Message)
	}

	return nil
}

// NextLevelRequirements returns what the level this character would take next
// asks OF IT — the class's row for that level, with everything it already knows
// removed from the spell and cantrip options. Its subclass requirement
// offers only the subclasses that play ([choices.SubclassPlays]); one that
// offers none is not asked, and says so
// ([choices.SubclassRequirement.NotAvailable]).
//
// [choices.GetClassRequirementsGainedAtLevel] answers for a CLASS at a level,
// which is the right question at creation and an incomplete one afterwards: it
// cannot know that this particular bard already holds four of the five spells
// its level-2 row offers. A screen driven by the class answer offers a spell
// the character knows, and the player only finds out it was not a choice after
// picking it. The class function is unchanged and is still what creation reads;
// this is the character's own view of the same row.
//
// The COUNT is not reduced with the options, because how many spells a level
// teaches is the class's rule and not a property of who is taking it. A level
// whose remaining options cannot satisfy its count is unanswerable, and
// [Character.Advance] refuses it rather than teaching half of one.
//
// There is no class parameter: R2.4 forces every level into the character's own
// class, and a parameter that can hold exactly one correct value is one a
// caller can get wrong with no error to refuse it. When multiclassing opens
// that seam this gains the class the level is taken in, the way [AdvanceInput]
// already states it.
func (c *Character) NextLevelRequirements() *choices.Requirements {
	next := c.ClassLevel(c.classID) + 1
	reqs := c.levelRequirements(c.classID, next, c.subclassID)
	c.offerKnown(reqs)
	c.offerProficiencies(reqs)
	// What each offered subclass asks at this level, as the sheet would be
	// asked it once the subclass is picked: a client asks it after the pick,
	// and [Character.Advance] judges it with the pick, in the same level.
	if reqs.Subclass != nil {
		for _, sub := range reqs.Subclass.Options {
			asks := choices.GetSubclassRequirementsGainedAtLevel(sub, next)
			if asks == nil {
				continue
			}
			choices.ExcludeGrantedSpellChoices(asks, sub, next)
			c.offerKnown(asks)
			c.offerProficiencies(asks)
			if reqs.Subclass.Asks == nil {
				reqs.Subclass.Asks = map[classes.Subclass]*choices.Requirements{}
			}
			reqs.Subclass.Asks[sub] = asks
		}
	}
	return reqs
}

// levelRequirements is what class asks at classLevel with sub as the
// level's subclass: the class's row, what sub's row asks then
// ([choices.ApplySubclassRequirements]), and what sub's rows grant outright
// kept out of the paid spell choices. The requirements are built fresh, so
// a caller may trim them.
func (c *Character) levelRequirements(class classes.Class, classLevel int, sub classes.Subclass) *choices.Requirements {
	reqs := levelRows.requirements(class, classLevel)
	choices.ApplySubclassRequirements(reqs, sub, classLevel)
	choices.ExcludeGrantedSpellChoices(reqs, sub, classLevel)
	return reqs
}

// levelSubclass is the subclass a level taken with input is taken as: the
// one its answers choose, else the one the sheet holds, else none.
func (c *Character) levelSubclass(input *AdvanceInput) classes.Subclass {
	if chosen := chosenSubclass(input.Choices); chosen != "" {
		return chosen
	}
	return c.subclassID
}

// offerKnown takes what the sheet already knows out of reqs's spell and
// cantrip options.
func (c *Character) offerKnown(reqs *choices.Requirements) {
	if reqs.Cantrips != nil {
		reqs.Cantrips.Options = withoutKnown(reqs.Cantrips.Options, c.knownCantrips)
	}
	if reqs.Spellbook != nil {
		reqs.Spellbook.Options = withoutKnown(reqs.Spellbook.Options, c.knownSpells)
	}
}

// spellsGranted is the cantrips and the leveled spells grants give
// outright, in row order.
func spellsGranted(grants []classes.Grant) (cantrips, leveled []spells.Spell) {
	for _, grant := range grants {
		for _, sp := range grant.Spells {
			id := sp.Ref
			if parsed, err := core.ParseString(sp.Ref); err == nil {
				id = string(parsed.ID)
			}
			if sp.SpellLevel == 0 {
				cantrips = append(cantrips, spells.Spell(id))
			} else {
				leveled = append(leveled, spells.Spell(id))
			}
		}
	}
	return cantrips, leveled
}

// offerProficiencies is reqs as the sheet's level offers them
// ([offerHeld]): what it already holds is not offered.
func (c *Character) offerProficiencies(reqs *choices.Requirements) {
	offerHeld(reqs, heldNow{
		skill:    func(s skills.Skill) bool { _, had := c.skills[s]; return had },
		tool:     func(t string) bool { return slices.Contains(c.toolProficiencies, proficiencies.Tool(t)) },
		language: func(l languages.Language) bool { return slices.Contains(c.languages, l) },
		unavailable: func(option choices.EquipmentOption) string {
			return choices.ProficiencyNeeded(option, c.weaponProficiencies, c.armorProficiencies)
		},
	})
}

// heldNow says what a sheet or a draft already has, by kind, and which
// step after the one offered already picked an option.
type heldNow struct {
	skill    func(skills.Skill) bool
	tool     func(string) bool
	language func(languages.Language) bool
	// later is the name of the later step that picked id ("Bard"), or ""
	// when none did. Nil asks it of nobody: a sheet's level has no later
	// step.
	later func(kind shared.ChoiceCategory, id string) string
	// sibling is the name of another question at the step offered whose
	// recorded pick includes id and which would refuse it beside
	// question's ("Nature Domain cantrip", "cleric cantrip"), or "" when
	// none did. Nil asks it of nobody: a sheet's level answers its
	// questions together, as one.
	sibling func(kind shared.ChoiceCategory, question choices.ChoiceID, id string) string
	// unavailable is why an equipment option cannot be taken by what is
	// held now ([choices.ProficiencyNeeded]), or "" when it can. Nil
	// marks nothing.
	unavailable func(option choices.EquipmentOption) string
}

// offerHeld is the one trim every door that offers proficiencies reads, at
// a level ([Character.NextLevelRequirements], which [Character.Advance]
// judges by) and at creation ([Draft.ClassRequirements] and its race and
// background twins): a skill, tool or language held is not offered, for in
// 2014 a choice names something new. A list left nil ("any skill", "any
// pickable language") is written out whole first, so what is held can be
// taken out of it.
//
// When anything is left out the label says what and why ("Choose 2 skills
// (Stealth is already yours)"). An offer never asks for more than it
// offers: when fewer are left than the count, the count is what is left
// and the label is said again for it ("Choose 1 skill (Stealth is already
// yours)"); when none is left the question is not asked at all (a level
// whose every option is held asks nothing of that kind), so no question is
// put that no answer can meet.
//
// AN OPTION A LATER STEP PICKED STAYS OFFERED AND IS NAMED. At creation a
// duplicate is the later step's to change ([Draft.duplicate]), so the
// earlier step may take it; the label says whose pick it already is, beside
// what is held, in one parenthesis ("Choose a musical instrument
// proficiency (Bagpipes is your Bard pick)"). Picking it sends the player
// back to the Bard with the words.
//
// A subclass's skill question at proficiency (the Nature domain's) is
// trimmed the same way; one at a rank (the Knowledge domain's expertise)
// is not, for its pick of a held skill is the point. reqs is changed in
// place, but no question it points at is: each trimmed question is a copy,
// for some are the rulebook's own (a subclass's added questions).
func offerHeld(reqs *choices.Requirements, held heldNow) {
	reqs.Skills = offerSkills(reqs.Skills, held)
	var additional []*choices.SkillRequirement
	for _, req := range reqs.AdditionalSkills {
		if req.Proficiency != shared.Expert {
			req = offerSkills(req, held)
		}
		if req != nil {
			additional = append(additional, req)
		}
	}
	reqs.AdditionalSkills = additional
	if reqs.Tools != nil {
		options := reqs.Tools.Options
		has := func(t string) bool { return held.tool(t) }
		left := slices.DeleteFunc(slices.Clone(options), has)
		later := append(laterPicks(shared.ChoiceToolProficiency, left, held),
			siblingPicks(shared.ChoiceToolProficiency, reqs.Tools.ID, left, held)...)
		if len(left) < len(options) || len(later) > 0 {
			tools := *reqs.Tools
			tools.Options = left
			tools.Count, tools.Label = offerAtMost(tools.Count, tools.Label, len(left), "tool",
				namesOf(shared.ChoiceToolProficiency, options, has), later)
			reqs.Tools = &tools
		}
		if reqs.Tools.Count == 0 {
			reqs.Tools = nil
		}
	}
	var asked []*choices.LanguageRequirement
	for _, lang := range reqs.Languages {
		options := lang.Options
		if options == nil {
			options = languages.Pickable()
		}
		left := slices.DeleteFunc(slices.Clone(options), held.language)
		later := append(laterPicks(shared.ChoiceLanguages, left, held), siblingPicks(shared.ChoiceLanguages, lang.ID, left, held)...)
		if len(left) < len(options) || len(later) > 0 {
			trimmed := *lang
			if len(left) < len(options) {
				trimmed.Options = left
			}
			trimmed.Count, trimmed.Label = offerAtMost(trimmed.Count, trimmed.Label, len(left), "language",
				namesOf(shared.ChoiceLanguages, options, held.language), later)
			lang = &trimmed
		}
		if lang.Count > 0 {
			asked = append(asked, lang)
		}
	}
	reqs.Languages = asked
	reqs.Equipment = offerToolEquipment(reqs.Equipment, held)
	reqs.Equipment = offerUnavailable(reqs.Equipment, held)
	reqs.Cantrips = offerCantrips(reqs.Cantrips, held)
	var cantrips []*choices.CantripRequirement
	for _, c := range reqs.AdditionalCantrips {
		cantrips = append(cantrips, offerCantrips(c, held))
	}
	reqs.AdditionalCantrips = cantrips
}

// offerCantrips is req saying which of its cantrips another question at
// the same step already picked ([siblingPicks]): a copy when it says
// anything, nil when req is. Nothing is left out: the note warns, and the
// judge still refuses a cantrip chosen by both.
func offerCantrips(req *choices.CantripRequirement, held heldNow) *choices.CantripRequirement {
	if req == nil {
		return nil
	}
	clauses := siblingPicks(shared.ChoiceCantrips, req.ID, req.Options, held)
	if len(clauses) == 0 {
		return req
	}
	noted := *req
	noted.Label = withNote(req.Label, clauses)
	return &noted
}

// siblingPicks is what another question at the same step already picked
// of options, one clause a question, in the order offered ("Guidance is
// your Nature Domain cantrip pick"); nil when held asks no sibling or none
// picked. Two questions at one step that can refuse each other's picks
// each say the other's, whichever was answered first.
func siblingPicks[T ~string](kind shared.ChoiceCategory, question choices.ChoiceID, options []T, held heldNow) []string {
	if held.sibling == nil {
		return nil
	}
	var names []string
	picks := map[string][]string{}
	for _, o := range options {
		name := held.sibling(kind, question, string(o))
		if name == "" {
			continue
		}
		if picks[name] == nil {
			names = append(names, name)
		}
		picks[name] = append(picks[name], proficiencyName(kind, string(o)))
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		if len(picks[name]) == 1 {
			out = append(out, fmt.Sprintf("%s is your %s pick", picks[name][0], name))
			continue
		}
		out = append(out, fmt.Sprintf("%s are your %s picks", joinAnd(picks[name]), name))
	}
	return out
}

// withNote is label with clauses said in its parenthesis: inside the one
// it ends with ("Choose 1 druid cantrip (Nature Domain; Guidance is your
// cleric cantrip pick)"), else in a new one.
func withNote(label string, clauses []string) string {
	said := strings.Join(clauses, "; ")
	if strings.HasSuffix(label, ")") {
		return label[:len(label)-1] + "; " + said + ")"
	}
	return label + " (" + said + ")"
}

// offerUnavailable is equipment with each option the character cannot take
// marked so, with why ([choices.EquipmentOption] Unavailable): still
// listed, to be shown unavailable, and refused by the judge in the same
// words. A question it changes is a copy, its options too, and so is the
// list of questions.
func offerUnavailable(equipment []*choices.EquipmentRequirement, held heldNow) []*choices.EquipmentRequirement {
	if held.unavailable == nil {
		return equipment
	}
	var out []*choices.EquipmentRequirement
	for i, eq := range equipment {
		var options []choices.EquipmentOption
		for j, option := range eq.Options {
			why := held.unavailable(option)
			if why == "" {
				continue
			}
			if options == nil {
				options = slices.Clone(eq.Options)
			}
			options[j].Unavailable = why
		}
		if options == nil {
			continue
		}
		if out == nil {
			out = slices.Clone(equipment)
		}
		marked := *eq
		marked.Options = options
		out[i] = &marked
	}
	if out == nil {
		return equipment
	}
	return out
}

// offerToolEquipment is equipment with each question whose pick is a tool
// proficiency (choices.EquipmentRequirement.GivesToolProficiency) saying
// which of its tools' proficiencies she already has and which a later step
// picked: "Choose your artisan's tools (you already have the Smith's Tools
// proficiency)", "Choose your musical instrument (Bagpipes is your Bard
// pick)". Nothing is left out: the pick is the ITEM as well as the
// proficiency, so a held tool is still hers to carry, and the proficiency
// is held once (Kirk, rpg-project#2077: "cannot double proficiency but
// inventory could be sold"). A question whose every tool is held is still
// asked, for the item. A question it changes is a copy, and so is the list
// of questions.
func offerToolEquipment(equipment []*choices.EquipmentRequirement, held heldNow) []*choices.EquipmentRequirement {
	has := func(id shared.EquipmentID) bool { return held.tool(string(id)) }
	var out []*choices.EquipmentRequirement
	for i, eq := range equipment {
		if !eq.GivesToolProficiency {
			continue
		}
		var ids []shared.EquipmentID
		for _, option := range eq.Options {
			for _, category := range option.CategoryChoices {
				for _, item := range category.Options {
					ids = append(ids, item.ID)
				}
			}
		}
		heldNames := namesOf(shared.ChoiceToolProficiency, ids, has)
		later := laterPicks(shared.ChoiceToolProficiency, slices.DeleteFunc(slices.Clone(ids), has), held)
		if len(heldNames) == 0 && len(later) == 0 {
			continue
		}
		var why []string
		switch {
		case len(heldNames) == len(ids):
			why = append(why, "you already have every one of these proficiencies")
		case len(heldNames) == 1:
			why = append(why, "you already have the "+heldNames[0]+" proficiency")
		case len(heldNames) > 1:
			why = append(why, "you already have the "+joinAnd(heldNames)+" proficiencies")
		}
		if out == nil {
			out = slices.Clone(equipment)
		}
		noted := *eq
		noted.Label = eq.Label + " (" + strings.Join(append(why, later...), "; ") + ")"
		out[i] = &noted
	}
	if out == nil {
		return equipment
	}
	return out
}

// offerSkills is req with what is held left out ([offerHeld]): a copy when
// anything is, nil when nothing is left to choose or req is nil.
func offerSkills(req *choices.SkillRequirement, held heldNow) *choices.SkillRequirement {
	if req == nil {
		return nil
	}
	options := req.Options
	if options == nil {
		options = slices.Sorted(maps.Values(skills.All))
	}
	left := slices.DeleteFunc(slices.Clone(options), held.skill)
	later := append(laterPicks(shared.ChoiceSkills, left, held), siblingPicks(shared.ChoiceSkills, req.ID, left, held)...)
	if len(left) < len(options) || len(later) > 0 {
		trimmed := *req
		if len(left) < len(options) {
			trimmed.Options = left
		}
		trimmed.Count, trimmed.Label = offerAtMost(trimmed.Count, trimmed.Label, len(left), "skill",
			namesOf(shared.ChoiceSkills, options, held.skill), later)
		req = &trimmed
	}
	if req.Count == 0 {
		return nil
	}
	return req
}

// offerAtMost is a question's count and label when left options remain of
// what it offered, held were left out and later names what a later step
// already picked ([laterPicks]): the count as it was when enough are left,
// its label saying why in one parenthesis ("Choose 2 skills (History is
// already yours; Arcana is your Wizard pick)"); otherwise the count is what
// is left and the label is said again for that count ("Choose 1 skill
// (History is already yours)"), so the level asks only what an answer can
// give, and says why.
func offerAtMost(count int, label string, left int, noun string, held, later []string) (int, string) {
	var why []string
	if len(held) > 0 {
		verb := "is"
		if len(held) > 1 {
			verb = "are"
		}
		why = append(why, fmt.Sprintf("%s %s already yours", joinAnd(held), verb))
	}
	said := "(" + strings.Join(append(why, later...), "; ") + ")"
	if left >= count {
		return count, label + " " + said
	}
	return left, shrunkLabel(label, count, left, noun) + " " + said
}

// shrunkLabel is label, a question asking count of noun, said again for
// left: its count and its noun's number changed, everything else it says
// kept ("Choose 3 skills (College of Lore)" asks "Choose 2 skills (College
// of Lore)"; "Choose 2 Knowledge Domain skills (…)" asks "Choose 1
// Knowledge Domain skill (…)"). A label not written "Choose <count> …"
// with the noun among its words is said plainly: "Choose 1 skill".
func shrunkLabel(label string, count, left int, noun string) string {
	form := noun
	if left != 1 {
		form += "s"
	}
	plain := fmt.Sprintf("Choose %d %s", left, form)
	rest, ok := strings.CutPrefix(label, fmt.Sprintf("Choose %d ", count))
	if !ok {
		return plain
	}
	words := strings.Split(rest, " ")
	for i, w := range words {
		if w == noun || w == noun+"s" {
			words[i] = form
			return fmt.Sprintf("Choose %d %s", left, strings.Join(words, " "))
		}
	}
	return plain
}

// laterPicks is what a later step already picked of options, one clause a
// step, in the order offered ("Bagpipes is your Bard pick", "Drum and Lute
// are your Bard picks"); nil when held asks no later step or none picked.
func laterPicks[T ~string](kind shared.ChoiceCategory, options []T, held heldNow) []string {
	if held.later == nil {
		return nil
	}
	var steps []string
	names := map[string][]string{}
	for _, o := range options {
		step := held.later(kind, string(o))
		if step == "" {
			continue
		}
		if names[step] == nil {
			steps = append(steps, step)
		}
		names[step] = append(names[step], proficiencyName(kind, string(o)))
	}
	out := make([]string, 0, len(steps))
	for _, step := range steps {
		if len(names[step]) == 1 {
			out = append(out, fmt.Sprintf("%s is your %s pick", names[step][0], step))
			continue
		}
		out = append(out, fmt.Sprintf("%s are your %s picks", joinAnd(names[step]), step))
	}
	return out
}

// namesOf is each of options that held says the sheet holds, as a player
// reads it, in the order offered.
func namesOf[T ~string](kind shared.ChoiceCategory, options []T, held func(T) bool) []string {
	var out []string
	for _, o := range options {
		if held(o) {
			out = append(out, proficiencyName(kind, string(o)))
		}
	}
	return out
}

// joinAnd is words joined as a sentence lists them: "A", "A and B", "A, B
// and C".
func joinAnd(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// chosenSubclass is the subclass a level's choices name, or empty when it
// names none. The validator has already held the choice to one option of
// the level's requirement.
func chosenSubclass(supplied []choices.ChoiceData) classes.Subclass {
	for _, choice := range supplied {
		if choice.Category == shared.ChoiceSubclass && choice.SubclassSelection != nil {
			return *choice.SubclassSelection
		}
	}
	return ""
}

// chosenFightingStyle is the fighting style a level's choices name, or nil
// when they name none. The validator has already held the choice to one
// answer, one of the level's options: a second submission for the same
// choice is refused before this runs (rpg-toolkit#3147).
func chosenFightingStyle(recorded []choices.ChoiceData) *fightingstyles.FightingStyle {
	for _, choice := range recorded {
		if choice.Category == shared.ChoiceFightingStyle && choice.FightingStyleSelection != nil {
			style := *choice.FightingStyleSelection
			return &style
		}
	}
	return nil
}

// withoutKnown returns the options that are not already on a known list.
//
// A ref's ID *is* the spell id — everything after the second separator — so the
// chosen vocabulary and the stored one compare directly, without composing a
// ref out of a string or parsing one back into an id.
func withoutKnown(options []spells.Spell, known []*core.Ref) []spells.Spell {
	if len(known) == 0 || len(options) == 0 {
		return options
	}

	held := make(map[spells.Spell]struct{}, len(known))
	for _, ref := range known {
		if ref != nil {
			held[spells.Spell(ref.ID)] = struct{}{}
		}
	}

	out := make([]spells.Spell, 0, len(options))
	for _, option := range options {
		if _, had := held[option]; !had {
			out = append(out, option)
		}
	}
	return out
}

// checkNothingAlreadyKnown refuses a level that would teach this character a
// spell or cantrip it already has.
//
// Found on the walk: a bard created with four of the five spells its level-2
// row offers was offered all five, because the class function answers for a
// class at a level and cannot know what one character holds. Nothing refused
// the duplicate, so choosing Bane appended a second Bane to the known list —
// a sheet holding one spell twice against a table that says five.
//
// [Character.NextLevelRequirements] keeps the duplicate off the screen. This
// keeps it off the sheet, because a screen is a courtesy and not a rule: the
// client sends what it likes and the engine decides what is legal.
func (c *Character) checkNothingAlreadyKnown(chosenCantrips, chosenSpells []*core.Ref) error {
	if err := refuseAlreadyKnown(c.id, c.knownCantrips, chosenCantrips, "cantrip"); err != nil {
		return err
	}
	return refuseAlreadyKnown(c.id, c.knownSpells, chosenSpells, "spell")
}

// refuseAlreadyKnown names the first chosen ref that is already held.
//
// Each accepted choice joins the held set as it passes, so one level naming the
// same spell through two requirements is refused by the same rule that refuses
// a repeat of something learned years ago.
func refuseAlreadyKnown(characterID string, held, chosen []*core.Ref, role string) error {
	if len(chosen) == 0 {
		return nil
	}

	known := make(map[core.ID]struct{}, len(held)+len(chosen))
	for _, ref := range held {
		if ref != nil {
			known[ref.ID] = struct{}{}
		}
	}

	for _, ref := range chosen {
		if ref == nil {
			continue
		}
		if _, had := known[ref.ID]; had {
			return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
				rpgerr.WithMeta("character_id", characterID),
				rpgerr.WithMeta("role", role),
				rpgerr.WithMeta("spell", string(ref.ID)),
			}, "character %q already knows the %s %q", characterID, role, ref.ID)
		}
		known[ref.ID] = struct{}{}
	}

	return nil
}

// checkRequirementsApplicable refuses a level whose question advancement could
// take an answer to and then do nothing with.
//
// This wave applies spells, cantrips, a fighting style, a subclass (the
// requirement offers only subclasses that play, [choices.SubclassPlays]),
// skills, tools and languages (a subclass's skills among them: the College
// of Lore's three), and expertise (the bard's at 3, by the rule creation
// applies, [expertOnto]). Every other kind is refused — a skill question at
// a rank (the Knowledge domain's, asked only at creation), equipment —
// until a level that asks for it arrives with the compiler that applies it
// (R4.4c). It is the shape [checkGrantsApplicable] already has
// for the other half of a level, and for the same reason: failing closed and
// loudly beats a sheet that is quietly missing half a level.
func checkRequirementsApplicable(
	required *choices.Requirements, classID classes.Class, classLevel int,
) error {
	var asks string
	switch {
	case slices.ContainsFunc(required.AdditionalSkills, func(req *choices.SkillRequirement) bool {
		return req.Proficiency == shared.Expert
	}):
		asks = "skills at a rank"
	case len(required.Equipment) > 0:
		asks = "equipment"
	default:
		return nil
	}

	return rpgerr.NewfWithOpts(rpgerr.CodeNotAllowed, []rpgerr.Option{
		rpgerr.WithMeta("class", string(classID)),
		rpgerr.WithMeta("class_level", classLevel),
		rpgerr.WithMeta("asks", asks),
	}, "%s level %d requires choosing %s, which advancement cannot apply; "+
		"taking the level would record the choice and change nothing on the sheet",
		classID, classLevel, asks)
}

// checkRequirementsAnswerable refuses a question with no answers.
//
// A class table can say a spell is learned at a level this build has no spells
// for — a wizard's 2nd-level spells, a ranger's first — and an option list of
// nothing is not a choice anyone can make. The requirement is still posed,
// because the class really does learn a spell there; refusing it names the gap
// instead of handing the player a level that taught them nothing.
func checkRequirementsAnswerable(
	required *choices.Requirements, classID classes.Class, classLevel int,
) error {
	if req := required.Cantrips; req != nil && req.Count > 0 && len(req.Options) == 0 {
		return unansweredContent(classID, classLevel, string(req.ID), "cantrips")
	}
	if req := required.Spellbook; req != nil && req.Count > 0 && len(req.Options) == 0 {
		return unansweredContent(classID, classLevel, string(req.ID),
			fmt.Sprintf("%d%s-level spells", req.SpellLevel, ordinalSuffix(req.SpellLevel)))
	}
	return nil
}

// unansweredContent is the refusal for a requirement this build has no content
// to answer with.
func unansweredContent(classID classes.Class, classLevel int, choiceID, missing string) error {
	return rpgerr.NewfWithOpts(rpgerr.CodeNotAllowed, []rpgerr.Option{
		rpgerr.WithMeta("class", string(classID)),
		rpgerr.WithMeta("class_level", classLevel),
		rpgerr.WithMeta("choice_id", choiceID),
	}, "%s level %d requires choosing from the %s %s knows, and this build has none",
		classID, classLevel, missing, classID)
}

// ordinalSuffix names a spell level the way a message should read.
func ordinalSuffix(n int) string {
	switch n {
	case 1:
		return "st"
	case 2:
		return "nd"
	case 3:
		return "rd"
	default:
		return "th"
	}
}

// checkNothingUnasked refuses a choice this level did not ask for.
//
// The client sends the choices it was asked for and nothing else (R4.15). The
// record is append-only, so a choice nothing asked for is one no correction can
// ever take back — the same reason a level that requires none refuses any.
func checkNothingUnasked(input *AdvanceInput, required []choices.ChoiceID, classLevel int) error {
	asked := make(map[choices.ChoiceID]struct{}, len(required))
	for _, id := range required {
		asked[id] = struct{}{}
	}

	for _, choice := range input.Choices {
		if _, ok := asked[choice.ChoiceID]; !ok {
			return rpgerr.NewfWithOpts(rpgerr.CodeInvalidArgument, []rpgerr.Option{
				rpgerr.WithMeta("class", string(input.ClassID)),
				rpgerr.WithMeta("class_level", classLevel),
				rpgerr.WithMeta("choice_id", string(choice.ChoiceID)),
			}, "%s level %d did not ask for choice %q", input.ClassID, classLevel, choice.ChoiceID)
		}
	}

	return nil
}

// buildGranted constructs everything the grants name. It fails on bad content
// and has nothing to undo: a built feature is a value nobody has seen.
func (c *Character) buildGranted(grants []classes.Grant) ([]features.Feature, error) {
	newFeatures := make([]features.Feature, 0)

	for _, grant := range grants {
		for _, featureRef := range grant.Features {
			output, err := features.CreateFromRef(&features.CreateFromRefInput{
				Ref:         featureRef.Ref,
				Config:      featureRef.Config,
				CharacterID: c.id,
			})
			if err != nil {
				return nil, rpgerr.Wrapf(err, "failed to create feature from ref %s", featureRef.Ref)
			}
			newFeatures = append(newFeatures, output.Feature)
		}
	}

	return newFeatures, nil
}

// buildGrantedStatuses gives the statuses this level's grants name, from the
// rulebook's statuses, leaving out any the sheet already holds. Like
// [Character.buildGranted] it fails on bad content and mutates nothing. Each
// records classID as what it came from.
func (c *Character) buildGrantedStatuses(grants []classes.Grant, classID classes.Class) ([]status.Data, error) {
	return statusesGained(c.statuses, grants, classID)
}

// grantedStatusIDs is the ids of the statuses a level gave, nil for none.
func grantedStatusIDs(given []status.Data) []string {
	if len(given) == 0 {
		return nil
	}
	ids := make([]string, len(given))
	for i, d := range given {
		ids[i] = d.ID
	}
	return ids
}

// commitLevelInput is everything a committed level writes to the sheet, named
// rather than positional because eight parameters of which three are ints is a
// signature two of them can be swapped in silently.
type commitLevelInput struct {
	entry LevelEntry

	// made is the base maximum, level record and held statuses the level
	// makes, the value Advance read the maximum's growth from; the commit
	// writes it as it is.
	made maximumSheet

	newFeatures []features.Feature

	// subclass is the subclass this level chose, or empty for a level that
	// asked for none.
	subclass classes.Subclass

	// knownCantrips and knownSpells are what this level's choices compiled to.
	knownCantrips []*core.Ref
	knownSpells   []*core.Ref

	// proficient is the sheet's proficiencies with the level's added.
	proficient sheetProficiencies

	// classLevel sizes what the class grants; characterLevel sizes hit dice.
	classLevel     int
	characterLevel int

	// maximumGrowth is how much the effective hit point maximum grows with
	// this level ([Character.maximumGrowth]), read before the commit.
	maximumGrowth int
}

// commitLevel performs every mutation this level makes. Nothing here can fail,
// which is what makes [Character.Advance] atomic: by the time it is called
// every step that can fail has already succeeded.
//
// It returns the pools whose maximum moved, because that is knowable only here
// — the sizing happens against the pools as they were a statement earlier.
func (c *Character) commitLevel(input commitLevelInput) []ResourceChange {
	c.levels = input.made.levels

	c.features = append(c.features, input.newFeatures...)

	c.statuses = input.made.held

	if input.subclass != "" {
		c.subclassID = input.subclass
	}

	// The level's choices reach the sheet, not just the record (R4.4c). A spell
	// chosen at a level-up used to be written into an append-only entry and
	// nowhere else: not the known list, not the cast menu, not the sheet.
	c.knownCantrips = append(c.knownCantrips, input.knownCantrips...)
	c.knownSpells = append(c.knownSpells, input.knownSpells...)
	c.setProficiencies(input.proficient)

	changes := c.resizeClassResources(input.entry.ClassID, input.classLevel, input.characterLevel)

	c.maxHitPoints = input.made.base

	// A level raises the pool, and raises what is in it by as much as the
	// effective maximum grew: the level's gain, plus any raise that grew with
	// the level (a Draconic sorcerer's one more), read before the commit. It
	// never lifts a character off zero.
	c.hitPointsFollowTheMaximum(input.maximumGrowth)

	// The pools and the hit points both moved, and a sheet that did not report
	// itself dirty would have the whole level discarded by the next write-back
	// (rpg-toolkit#1087).
	c.poolChanged()

	return changes
}

// resizeClassResources brings this character's class pools to what its new
// level grants and reports every maximum that moved.
//
// Every class pool comes from a row of the class or of the sheet's subclass
// ([classes.GetPoolsForClassAndSubclass]): rage, Second Wind, Action Surge,
// Bardic Inspiration, ki, hit dice and a cleric domain's reaction uses. Each is
// replaced by the freshly built one (buildClassResources), full at its new
// size, its size resolved from the named numbers at the new class level,
// the new character level and the character's ability modifiers, its refill
// lines the row's: a level is taken at a long rest, never inside an
// encounter, so the pool meets its new size full. A row's pool whose size
// now answers zero (rage at barbarian 20) is removed, and reported as a
// maximum moved to zero.
//
// Spell slots, which come from the class's spell progression table and not
// from a row, grow WITHOUT refilling what was already spent: a level that
// raises a slot pool's maximum hands over the difference unspent. A slot
// pool the character does not have yet arrives full.
func (c *Character) resizeClassResources(
	classID classes.Class, classLevel, characterLevel int,
) []ResourceChange {
	if c.resources == nil {
		c.resources = pools.Pool{}
	}

	changes := make([]ResourceChange, 0)
	built := buildClassResources(c, classID, classLevel, characterLevel)

	fromRow := make(map[coreResources.ResourceKey]bool)
	for _, pool := range classes.GetPoolsForClassAndSubclass(classID, c.subclassID, classLevel) {
		fromRow[pool.Key] = true
		if _, held := built[pool.Key]; held {
			continue
		}
		if existing, had := c.resources[string(pool.Key)]; had {
			delete(c.resources, string(pool.Key))
			changes = append(changes, ResourceChange{Key: pool.Key, From: existing.Max, To: 0})
		}
	}

	for key, resized := range built {
		existing, had := c.resources[string(key)]
		if !had {
			c.resources[string(key)] = resized
			changes = append(changes, ResourceChange{Key: key, From: 0, To: resized.Max})
			continue
		}

		if fromRow[key] {
			c.resources[string(key)] = resized
			if resized.Max != existing.Max {
				changes = append(changes, ResourceChange{
					Key: key, From: existing.Max, To: resized.Max,
				})
			}
			continue
		}

		gain := resized.Max - existing.Max
		if gain <= 0 {
			// Not a level this pool grows on. Leave the character's own pool
			// alone rather than replacing it with a fresh full one.
			continue
		}

		resized.Have = min(existing.Have+gain, resized.Max)
		c.resources[string(key)] = resized
		changes = append(changes, ResourceChange{
			Key: key, From: existing.Max, To: resized.Max,
		})
	}

	// Map iteration is unordered and this is a projection someone reads, so it
	// is sorted rather than left to vary between two runs of the same level.
	sort.Slice(changes, func(i, j int) bool { return changes[i].Key < changes[j].Key })

	return changes
}

// rollHitPointGain produces the hit points this level adds, inside the toolkit
// (R4.3), from the class hit die and the Constitution modifier.
//
// A level never costs hit points: a Constitution modifier worse than the die
// roll floors the gain at zero rather than shrinking the character.
func (c *Character) rollHitPointGain(ctx context.Context, input *AdvanceInput) (int, error) {
	classData := classes.GetData(input.ClassID)
	if classData == nil {
		return 0, rpgerr.Newf(rpgerr.CodeNotFound, "unknown class: %s", input.ClassID)
	}

	var rolled int
	switch input.HitPointMethod {
	case HitPointMethodAverage:
		// PHB p.15: the fixed value a class takes instead of rolling.
		rolled = classData.HitDice/2 + 1
	case HitPointMethodRolled:
		roller := input.Roller
		if roller == nil {
			roller = dice.NewRoller()
		}
		roll, err := roller.Roll(ctx, classData.HitDice)
		if err != nil {
			return 0, rpgerr.Wrapf(err, "failed to roll hit die d%d", classData.HitDice)
		}
		rolled = roll
	case HitPointMethodMax:
		// Refused by checkCanAdvance; named so the switch is exhaustive.
		return 0, rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"hit point method %q is level 1 only", input.HitPointMethod)
	default:
		return 0, rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"unknown hit point method %q", input.HitPointMethod)
	}

	gain := rolled + c.GetAbilityModifier(abilities.CON)
	if gain < 0 {
		gain = 0
	}
	return gain, nil
}

// cloneChoices copies the choices an entry records, so the caller's slice and
// the character's history are not the same memory: each selection pointer
// is copied too, so no entry shares a selection with another.
func cloneChoices(supplied []choices.ChoiceData) []choices.ChoiceData {
	if len(supplied) == 0 {
		return nil
	}
	out := make([]choices.ChoiceData, len(supplied))
	copy(out, supplied)
	for i := range out {
		out[i].NameSelection = clonePointer(out[i].NameSelection)
		out[i].FightingStyleSelection = clonePointer(out[i].FightingStyleSelection)
		out[i].SubclassSelection = clonePointer(out[i].SubclassSelection)
		out[i].BackgroundSelection = clonePointer(out[i].BackgroundSelection)
	}
	return out
}

// clonePointer is a new pointer to a copy of what p points at, or nil for a
// nil p, so a copied choice shares no selection with the one it came from.
func clonePointer[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

// grantedFeatureRefs names each feature for the derived display output.
func grantedFeatureRefs(list []features.Feature) []core.Ref {
	refs := make([]core.Ref, 0, len(list))
	for _, feature := range list {
		refs = append(refs, *feature.Ref())
	}
	return refs
}

// rowSource is where a level's rows are read from; see [levelRows].
type rowSource struct {
	grants         func(classes.Class, int) []classes.Grant
	subclassGrants func(classes.Subclass, int) []classes.Grant
	requirements   func(classes.Class, int) *choices.Requirements
}

// levelRows is where [Character.Advance] and [Character.NextLevelRequirements]
// read a level's rows: the class's grants at a class level, the chosen
// subclass's, and what the class's level asks. They are the rulebook's
// tables; a test in this package puts a row the rulebook does not have yet in
// their place, to prove a path before a real row uses it, and puts them back.
var levelRows = rowSource{
	grants:         classes.GetGrantsGainedAtLevel,
	subclassGrants: classes.GetSubclassGrantsGainedAtLevel,
	requirements:   choices.GetClassRequirementsGainedAtLevel,
}
