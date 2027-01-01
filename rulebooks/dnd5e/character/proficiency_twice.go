// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
)

// A proficiency that comes from two sources (rpg-project#2077). 2014: when
// two sources would give the same skill or tool proficiency, the character
// may take a different one of the same kind instead.
//
//   - Chosen when a grant already gives it, or chosen in two places: one
//     judge ([Draft.duplicate]) every creation door asks and says in the
//     same words, as [Character.Advance]'s doors ask one. The step whose
//     answer must change (the later source in the sheet's order) is the
//     incomplete one, whatever order the steps were set in, and no setter
//     refuses for it. Each creation offer ([Draft.ClassRequirements],
//     [Draft.RaceRequirements], [Draft.BackgroundRequirements]) leaves out
//     what the draft already has, by the trim a level's offer uses
//     ([offerHeld]).
//   - This departs from 2014, deliberately: 2014 keeps a chosen duplicate
//     and lets ANY skill (or tool) replace it; this build asks the player
//     for another from the same question's own options. What a player
//     loses against the rule is the reach beyond those options (a cleric
//     beside an Acolyte picks from the cleric's list, not any skill).
//     Grants alone never leave a class's list short of its count. Which
//     way a world rules
//     is an edition or world-owner pick, not yet a setting.
//   - Granted by two sources: held once, and said on the sheet
//     ([Character.GrantedTwice]). The replacement choice is not offered: it
//     needs a question that can follow another answer in the same level (the
//     Assassin's kits come with the subclass chosen at that level), more
//     than one tool or skill question from one source, and a host that asks
//     and sends it.

// sameKind is what may be taken in the place of a proficiency granted
// twice, by its kind, in the words the sheet says it. 2014's rule is "the
// same kind (skill or tool)": any skill for a skill, any tool for a tool.
// Narrowing a tool to its own category (artisan's tools for artisan's
// tools) is an edition or world-owner pick, and it is this table's entry.
// Languages, armor and weapons are not in it: the rule names skills and
// tools only, so a language granted twice is held once and owes nothing.
var sameKind = map[shared.ChoiceCategory]string{
	shared.ChoiceSkills:          "skill",
	shared.ChoiceToolProficiency: "tool",
}

// GrantedTwice is one skill or tool proficiency two sources grant: held
// once, with what 2014 owes for it said in words.
type GrantedTwice struct {
	// Kind is the proficiency's kind: [shared.ChoiceSkills] or
	// [shared.ChoiceToolProficiency].
	Kind shared.ChoiceCategory
	// ID is the skill's or tool's id.
	ID string
	// Name is what a player is shown for it ("Thieves' Tools").
	Name string
	// Sources names each source that grants it, in a player's words, in
	// the order the sheet takes them: race, background, then the class's and
	// subclass's rows by level.
	Sources []string
	// Words is the whole line for the sheet: what was granted twice, by
	// whom, and what may be taken in its place.
	Words string
}

// granted is one proficiency one source gives outright, or one a draft's
// answer chooses ([Draft.chosen]); from is the choosing answer's source,
// empty for a grant.
type granted struct {
	kind   shared.ChoiceCategory
	id     string
	source string
	from   shared.ChoiceSource
	// choice is the id of the question a pick answers; empty for a grant.
	choice choices.ChoiceID
	// item is a pick that is an item as well as a proficiency (a
	// background's artisan's tools): it is held for a later step, and is
	// never itself refused as a duplicate, for the item is hers whatever
	// she already holds.
	item bool
}

// grantsOf is what race (with its subrace's training, [races.Training]),
// background and rows grant outright, skills and tools and languages, each
// named by source, in that order. rows are each
// level's grants with the name of what gave them.
func grantsOf(race races.Race, subrace races.Subrace, background backgrounds.Background, rows []namedGrants) []granted {
	var out []granted
	add := func(kind shared.ChoiceCategory, source string, ids ...string) {
		for _, id := range ids {
			out = append(out, granted{kind: kind, id: id, source: source})
		}
	}
	if data := races.GetData(race); data != nil {
		add(shared.ChoiceSkills, race.Name(), strs(data.Skills)...)
		add(shared.ChoiceLanguages, race.Name(), strs(data.Languages)...)
	}
	if _, _, tools := races.Training(race, subrace); len(tools) > 0 {
		add(shared.ChoiceToolProficiency, raceSourceName(race, subrace), strs(tools)...)
	}
	if grant := backgrounds.GetGrants(background); grant != nil {
		add(shared.ChoiceSkills, background.Name(), strs(grant.SkillProficiencies)...)
		add(shared.ChoiceToolProficiency, background.Name(), strs(grant.ToolProficiencies)...)
	}
	for _, row := range rows {
		g := gainOf(row.grants, nil)
		add(shared.ChoiceSkills, row.name, strs(g.skills)...)
		add(shared.ChoiceToolProficiency, row.name, strs(g.tools)...)
		add(shared.ChoiceLanguages, row.name, strs(g.languages)...)
	}
	return out
}

// raceSourceName is the words a player is shown for what a race's
// training came from: the subrace when there is one ("Rock Gnome"), whose
// row holds it with the race's, else the race.
func raceSourceName(race races.Race, subrace races.Subrace) string {
	if subrace != "" && subrace != races.SubraceNone {
		return subrace.Name()
	}
	return race.Name()
}

// namedGrants is one level's rows with the name of what gave them.
type namedGrants struct {
	name   string
	grants []classes.Grant
}

// GrantedTwice is each skill and tool proficiency the sheet holds that two
// of its sources grant: its race, its background, and the rows of every
// class and subclass level taken. It is read from what the sheet is, never
// stored, so a save and a load say the same and a corrected row corrects
// it. Nil when nothing is granted twice. The sheet holds each once
// ([proficiencyGain.onto]); the replacement 2014 gives is not offered yet,
// and Words says so.
func (c *Character) GrantedTwice() []GrantedTwice {
	var rows []namedGrants
	for level := 1; level <= c.ClassLevel(c.classID); level++ {
		rows = append(rows, namedGrants{name: classes.Name(c.classID), grants: levelRows.grants(c.classID, level)})
		if c.subclassID != "" {
			rows = append(rows, namedGrants{name: classes.SubClassName(c.subclassID), grants: levelRows.subclassGrants(c.subclassID, level)})
		}
	}
	return twice(grantsOf(c.raceID, c.subraceID, c.backgroundID, rows))
}

// twice is each skill or tool in all that two different sources grant, in
// the order first granted.
func twice(all []granted) []GrantedTwice {
	type key struct {
		kind shared.ChoiceCategory
		id   string
	}
	var order []key
	sources := map[key][]string{}
	for _, g := range all {
		if _, owed := sameKind[g.kind]; !owed {
			continue
		}
		k := key{g.kind, g.id}
		if _, seen := sources[k]; !seen {
			order = append(order, k)
		}
		if !slices.Contains(sources[k], g.source) {
			sources[k] = append(sources[k], g.source)
		}
	}
	var out []GrantedTwice
	for _, k := range order {
		if len(sources[k]) < 2 {
			continue
		}
		name := proficiencyName(k.kind, k.id)
		out = append(out, GrantedTwice{
			Kind: k.kind, ID: k.id, Name: name, Sources: sources[k],
			Words: fmt.Sprintf("%s: granted by %s; another %s may be taken in its place, which is not offered yet",
				name, strings.Join(sources[k], " and by "), sameKind[k.kind]),
		})
	}
	return out
}

// proficiencyName is what a player is shown for the proficiency id of kind:
// a skill's display name, a tool's title, a language's name; the id itself
// for one the rulebook does not name.
func proficiencyName(kind shared.ChoiceCategory, id string) string {
	switch kind {
	case shared.ChoiceSkills:
		return skills.Display(skills.Skill(id))
	case shared.ChoiceToolProficiency:
		return toolTitle(proficiencies.Tool(id))
	case shared.ChoiceLanguages:
		return languages.Display(languages.Language(id))
	case shared.ChoiceCantrips:
		return spells.Name(spells.Spell(id))
	}
	return id
}

// toolTitle is the tool's title ("Herbalism Kit"), or its id when the
// rulebook has no such tool.
func toolTitle(tool proficiencies.Tool) string {
	if t, err := tools.GetByID(tools.ToolID(tool)); err == nil && t.Name != "" {
		return t.Name
	}
	return string(tool)
}

// strs is xs as plain strings.
func strs[T ~string](xs []T) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return out
}

// checkNothingChosenTwice is the one creation judge of a proficiency chosen
// twice ([Draft.duplicate]): every creation door asks it and says its words
// ([Draft.ValidateChoices], the Is*Complete checks and so [Draft.Progress],
// the setter of the source that owns it, [Draft.ToCharacter]), as
// [Character.Advance]'s doors ask one judge.
//
// Errors: [rpgerr.CodeInvalidArgument], in a player's words: "Stealth is
// already yours from Criminal; choose another", "Perception is chosen twice
// (Half-Elf and Rogue); choose another".
func (d *Draft) checkNothingChosenTwice() error {
	if dup := d.duplicate(); dup != nil {
		return dup.err
	}
	return nil
}

// duplicateChoice is the first answer that chooses what the draft already
// has: owner is the source of the answer that must change, err the words.
type duplicateChoice struct {
	owner shared.ChoiceSource
	err   error
}

// duplicate is the first answer, in the order the sheet takes its sources
// ([sourceOrder]), that chooses a skill, tool or language a grant already
// gives (the race, the background, or the class's and subclass's level-1
// rows), or that an earlier answer chose; nil when there is none. It reads
// the draft as it stands, so the source that owns a duplicate is the same
// whatever order the race, class and background were set in: the class's
// Stealth beside a Criminal background is the class's to change, whether
// the background came first or last. A skill chosen at a rank (the
// Knowledge domain's two, doubled) is not judged: it asks for the rank,
// which the sheet's own proficiency does not give.
//
// 2014 departs here: its rule keeps a chosen duplicate and lets any other
// skill (or tool) be taken in its place. This build asks for another from
// the same question's own options instead, so a player loses only the
// reach beyond those options; which way a world rules is an edition or
// world-owner pick, not yet a setting.
func (d *Draft) duplicate() *duplicateChoice {
	from := map[[2]string]string{}
	for _, g := range d.granted() {
		k := [2]string{string(g.kind), g.id}
		if _, had := from[k]; !had {
			from[k] = g.source
		}
	}
	chosenBy := map[[2]string]granted{}
	for _, c := range d.chosen() {
		k := [2]string{string(c.kind), c.id}
		name := proficiencyName(c.kind, c.id)
		// A pick that is an item too is the item's, held or not: it is
		// held for a later step's pick, and is not refused itself.
		if c.item {
			if _, had := chosenBy[k]; !had {
				chosenBy[k] = c
			}
			continue
		}
		if source, had := from[k]; had {
			return &duplicateChoice{owner: c.from,
				err: rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s is already yours from %s; choose another", name, source)}
		}
		// One question answered with the same thing twice, or answered
		// twice, is a malformed answer, and its question's own validation
		// names it; a duplicate is two questions choosing one thing.
		if first, had := chosenBy[k]; had && (first.from != c.from || first.choice != c.choice) {
			return &duplicateChoice{owner: c.from,
				err: rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s is chosen twice (%s and %s); choose another", name, first.source, c.source)}
		}
		chosenBy[k] = c
	}
	return nil
}

// duplicateOwnedBy is the draft's duplicate when one of sources owns it
// ([Draft.duplicate]), or nil.
func (d *Draft) duplicateOwnedBy(sources ...shared.ChoiceSource) error {
	if dup := d.duplicate(); dup != nil && slices.Contains(sources, dup.owner) {
		return dup.err
	}
	return nil
}

// granted is what the draft's race, background and level-1 class and
// subclass rows grant outright ([grantsOf]).
func (d *Draft) granted() []granted {
	var rows []namedGrants
	if d.class != "" {
		rows = append(rows, namedGrants{name: classes.Name(d.class), grants: levelRows.grants(d.class, 1)})
	}
	if d.subclass != "" {
		rows = append(rows, namedGrants{name: classes.SubClassName(d.subclass), grants: levelRows.subclassGrants(d.subclass, 1)})
	}
	return grantsOf(d.race, d.subrace, d.background, rows)
}

// chosen is every skill, tool and language the draft's answers choose, each
// named by the source that asked, in the order the sheet takes its sources
// (race, subrace, background, class, subclass; [sourceOrder]), whatever
// order they were set in: the tool an
// Entertainer's, Folk Hero's or Guild Artisan's equipment pick makes is one
// ([Draft.compileProficiencies]). A skill chosen at a rank is left out
// ([Draft.checkNothingChosenTwice]).
func (d *Draft) chosen() []granted {
	ranked := map[choices.ChoiceID]bool{}
	if asks := choices.GetSubclassRequirementsGainedAtLevel(d.subclass, 1); asks != nil {
		for _, req := range asks.AdditionalSkills {
			if req.Proficiency == shared.Expert {
				ranked[req.ID] = true
			}
		}
	}
	recorded := slices.Clone(d.choices)
	slices.SortStableFunc(recorded, func(a, b choices.ChoiceData) int {
		return slices.Index(sourceOrder, a.Source) - slices.Index(sourceOrder, b.Source)
	})
	var out []granted
	for _, choice := range recorded {
		source := d.sourceName(choice.Source)
		add := func(kind shared.ChoiceCategory, ids ...string) {
			for _, id := range ids {
				out = append(out, granted{kind: kind, id: id, source: source, from: choice.Source, choice: choice.ChoiceID,
					item: choice.Category == shared.ChoiceEquipment})
			}
		}
		switch choice.Category {
		case shared.ChoiceSkills:
			if choice.Source != shared.SourceSubclass || !ranked[choice.ChoiceID] {
				add(shared.ChoiceSkills, strs(choice.SkillSelection)...)
			}
		case shared.ChoiceToolProficiency:
			add(shared.ChoiceToolProficiency, strs(choice.ToolSelection)...)
		case shared.ChoiceLanguages:
			add(shared.ChoiceLanguages, strs(choice.LanguageSelection)...)
		case shared.ChoiceEquipment:
			if choice.Source == shared.SourceBackground && givesToolProficiency(d.background, choice.ChoiceID) {
				add(shared.ChoiceToolProficiency, strs(choice.EquipmentSelection)...)
			}
		}
	}
	return out
}

// givesToolProficiency reports whether background's equipment question id
// gives the tool it picks as a proficiency
// (choices.EquipmentRequirement.GivesToolProficiency): the judge and the
// sheet read the question itself, as the offer does, so no list of ids
// names them.
func givesToolProficiency(background backgrounds.Background, id choices.ChoiceID) bool {
	return toolGivingQuestions()[background][id]
}

// toolGivingQuestions is, for every background, its equipment questions
// that give the tool they pick, read once from the rulebook's questions.
var toolGivingQuestions = sync.OnceValue(func() map[backgrounds.Background]map[choices.ChoiceID]bool {
	out := map[backgrounds.Background]map[choices.ChoiceID]bool{}
	for bg := range backgrounds.BackgroundData {
		reqs := choices.GetBackgroundRequirements(bg)
		if reqs == nil {
			continue
		}
		for _, eq := range reqs.Equipment {
			if !eq.GivesToolProficiency {
				continue
			}
			if out[bg] == nil {
				out[bg] = map[choices.ChoiceID]bool{}
			}
			out[bg][eq.ID] = true
		}
	}
	return out
})

// sourceOrder is the order a sheet takes its sources in, the order a
// refusal naming two of them names them.
var sourceOrder = []shared.ChoiceSource{
	shared.SourceRace, shared.SourceSubrace, shared.SourceBackground, shared.SourceClass, shared.SourceSubclass,
}

// chosenCantrips are the cantrips the draft's questions recorded, each
// named by its source as [Draft.chosen] names a proficiency: the cantrip
// questions a step asks together are judged against each other
// (choices.Validator), so each notes the other's ([heldNow] sibling).
func (d *Draft) chosenCantrips() []granted {
	var out []granted
	for _, choice := range d.choices {
		if choice.Category != shared.ChoiceCantrips {
			continue
		}
		for _, sp := range choice.SpellSelection {
			out = append(out, granted{kind: shared.ChoiceCantrips, id: string(sp), source: d.sourceName(choice.Source),
				from: choice.Source, choice: choice.ChoiceID})
		}
	}
	return out
}

// questionName is the question c answered, as a player names it beside a
// pick: its source and kind, the class's in lower case ("cleric cantrip",
// "Nature Domain cantrip").
func (d *Draft) questionName(c granted) string {
	source := c.source
	if c.from == shared.SourceClass {
		source = strings.ToLower(source)
	}
	noun := map[shared.ChoiceCategory]string{
		shared.ChoiceCantrips: "cantrip", shared.ChoiceSkills: "skill",
		shared.ChoiceLanguages: "language", shared.ChoiceToolProficiency: "tool",
	}[c.kind]
	return source + " " + noun
}

// sourceName is what a player is shown for the draft's source.
func (d *Draft) sourceName(source shared.ChoiceSource) string {
	switch source {
	case shared.SourceRace:
		return d.race.Name()
	case shared.SourceSubrace:
		return d.subrace.Name()
	case shared.SourceClass:
		return classes.Name(d.class)
	case shared.SourceSubclass:
		return classes.SubClassName(d.subclass)
	case shared.SourceBackground:
		return d.background.Name()
	}
	return string(source)
}

// ClassRequirements is what the draft's class asks at creation, as this
// draft offers it, and the one requirement every creation door judges the
// class by: SetClass's count, ValidateChoices, [Draft.IsClassComplete] and
// Progress, and so ToCharacter. One function, so an offer can never ask
// what a judge refuses, nor offer what one refuses
// ([TestEveryOfferAnsweredFromItselfIsAccepted]).
//
// What the draft already has before the class is left out ([offerHeld]):
// every grant, and every pick of a source the sheet takes before it (race,
// subrace, background; [sourceOrder]). The label says what is left out
// ("Choose 4 skills (Deception and Stealth are already yours)"); when
// fewer are left than the count, the count is what is left; when none,
// the question is not asked. Asked before the background exists, it is
// the class's whole list; a background set later that gives a skill
// already picked leaves the class incomplete in words ([Draft.duplicate]),
// and the class is then asked again from this trimmed offer. Nil when no
// class is set.
func (d *Draft) ClassRequirements() *choices.Requirements {
	if d.class == "" {
		return nil
	}
	return d.classRequirementsFor(d.class, d.subclass)
}

// classRequirementsFor is [Draft.ClassRequirements] for class with
// subclass, which SetClass reads before it records them.
func (d *Draft) classRequirementsFor(class classes.Class, subclass classes.Subclass) *choices.Requirements {
	reqs := choices.GetClassRequirementsWithSubclass(class, 1, subclass)
	if reqs != nil {
		probe := *d
		probe.class, probe.subclass = class, subclass
		offerHeld(reqs, probe.heldBefore(shared.SourceClass, shared.SourceSubclass))
	}
	return reqs
}

// RaceRequirements is what the draft's race and subrace ask, as this draft
// offers them, and what every creation door judges the race by
// ([Draft.ClassRequirements]): every grant is left out. The race is the
// first source the sheet takes, so no other source's pick is.
func (d *Draft) RaceRequirements() []*choices.Requirements {
	if d.race == "" {
		return nil
	}
	out := choices.RaceRequirementsFor(d.race, d.subrace)
	held := d.heldBefore(shared.SourceRace, shared.SourceSubrace)
	for _, reqs := range out {
		if reqs != nil {
			offerHeld(reqs, held)
		}
	}
	return out
}

// BackgroundRequirements is what the draft's background asks, as this
// draft offers it, and what every creation door judges the background by
// ([Draft.ClassRequirements]): every grant and the race's picks are left
// out. A class pick is not: the class comes after, so a background pick
// it also chose is the class's to change.
func (d *Draft) BackgroundRequirements() *choices.Requirements {
	if d.background == "" {
		return nil
	}
	reqs := choices.GetBackgroundRequirements(d.background)
	if reqs != nil {
		offerHeld(reqs, d.heldBefore(shared.SourceBackground))
	}
	return reqs
}

// heldBefore is what the draft has before the answers of own: every
// grant, and the picks of every source the sheet takes before own
// ([sourceOrder]). A duplicate is the later source's to change
// ([Draft.duplicate]), so this is exactly what own's offer must leave out:
// a pick a later source also chose is still offered, and the later source
// is the one judged incomplete. Which later source chose it is said
// ([heldNow.later]), so the offer can name it.
func (d *Draft) heldBefore(own ...shared.ChoiceSource) heldNow {
	first, last := len(sourceOrder), -1
	for _, o := range own {
		first = min(first, slices.Index(sourceOrder, o))
		last = max(last, slices.Index(sourceOrder, o))
	}
	has := map[[2]string]bool{}
	for _, g := range d.granted() {
		has[[2]string{string(g.kind), g.id}] = true
	}
	later := map[[2]string]string{}
	// siblings are the picks the step's own questions recorded, which the
	// judge refuses when two of them choose one thing: by kind and id.
	siblings := map[[2]string][]granted{}
	for _, c := range append(d.chosen(), d.chosenCantrips()...) {
		at := slices.Index(sourceOrder, c.from)
		key := [2]string{string(c.kind), c.id}
		switch {
		case at < first:
			has[key] = true
		case at > last:
			later[key] = c.source
		default:
			siblings[key] = append(siblings[key], c)
		}
	}
	return heldNow{
		skill:    func(s skills.Skill) bool { return has[[2]string{string(shared.ChoiceSkills), string(s)}] },
		tool:     func(t string) bool { return has[[2]string{string(shared.ChoiceToolProficiency), t}] },
		language: func(l languages.Language) bool { return has[[2]string{string(shared.ChoiceLanguages), string(l)}] },
		later:    func(kind shared.ChoiceCategory, id string) string { return later[[2]string{string(kind), id}] },
		sibling: func(kind shared.ChoiceCategory, question choices.ChoiceID, id string) string {
			for _, c := range siblings[[2]string{string(kind), id}] {
				if c.choice != question {
					return d.questionName(c)
				}
			}
			return ""
		},
		unavailable: func(option choices.EquipmentOption) string {
			if !option.IfProficient {
				return ""
			}
			armorProfs, weaponProfs, _ := d.compileProficiencies(backgrounds.GetGrants(d.background))
			return choices.ProficiencyNeeded(option, weaponProfs, armorProfs)
		},
	}
}
