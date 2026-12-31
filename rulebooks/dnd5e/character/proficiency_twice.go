// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
)

// A proficiency that comes from two sources (rpg-project#2077). 2014: when
// two sources would give the same skill or tool proficiency, the character
// may take a different one of the same kind instead.
//
//   - Chosen when a grant already gives it, or chosen in two places: refused
//     at creation ([Draft.checkNothingChosenTwice]) as [Character.Advance]
//     refuses a choice the sheet already holds. A choice names something new.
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

// granted is one proficiency one source gives outright.
type granted struct {
	kind   shared.ChoiceCategory
	id     string
	source string
}

// grantsOf is what race, background and rows grant outright, skills and
// tools and languages, each named by source, in that order. rows are each
// level's grants with the name of what gave them.
func grantsOf(race races.Race, background backgrounds.Background, rows []namedGrants) []granted {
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
	if grant := races.GetGrants(race); grant != nil {
		add(shared.ChoiceToolProficiency, race.Name(), strs(grant.ToolProficiencies)...)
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
	return twice(grantsOf(c.raceID, c.backgroundID, rows))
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

// checkNothingChosenTwice refuses a draft whose answers choose a skill, tool
// or language that a grant already gives (its race, its background, or the
// class's and subclass's level-1 rows), or that two answers both choose,
// naming it and where it comes from. It reads the finished set, so the order
// the race, class and background were set in does not matter. A skill
// chosen at a rank (the Knowledge domain's two, doubled) is not judged: it
// asks for the rank, which the sheet's own proficiency does not give.
//
// Errors: [rpgerr.CodeInvalidArgument], in a player's words: "Stealth is
// already yours from Criminal; choose another", "Dwarvish is chosen twice
// (Human and Knowledge Domain); choose another".
func (d *Draft) checkNothingChosenTwice() error {
	var rows []namedGrants
	if d.class != "" {
		rows = append(rows, namedGrants{name: classes.Name(d.class), grants: levelRows.grants(d.class, 1)})
	}
	if d.subclass != "" {
		rows = append(rows, namedGrants{name: classes.SubClassName(d.subclass), grants: levelRows.subclassGrants(d.subclass, 1)})
	}
	from := map[[2]string]string{}
	for _, g := range grantsOf(d.race, d.background, rows) {
		k := [2]string{string(g.kind), g.id}
		if _, had := from[k]; !had {
			from[k] = g.source
		}
	}
	chosenBy := map[[2]string]string{}
	for _, c := range d.chosen() {
		k := [2]string{string(c.kind), c.id}
		name := proficiencyName(c.kind, c.id)
		if source, had := from[k]; had {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s is already yours from %s; choose another", name, source)
		}
		if first, had := chosenBy[k]; had {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s is chosen twice (%s and %s); choose another", name, first, c.source)
		}
		chosenBy[k] = c.source
	}
	return nil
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
	if reqs := choices.GetClassRequirementsWithSubclass(d.class, 1, d.subclass); reqs != nil {
		for _, req := range reqs.AdditionalSkills {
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
				out = append(out, granted{kind: kind, id: id, source: source})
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
			if choice.Source == shared.SourceBackground {
				switch choice.ChoiceID {
				case choices.EntertainerInstrument, choices.FolkHeroArtisanTools, choices.GuildArtisanTools:
					add(shared.ChoiceToolProficiency, strs(choice.EquipmentSelection)...)
				}
			}
		}
	}
	return out
}

// sourceOrder is the order a sheet takes its sources in, the order a
// refusal naming two of them names them.
var sourceOrder = []shared.ChoiceSource{
	shared.SourceRace, shared.SourceSubrace, shared.SourceBackground, shared.SourceClass, shared.SourceSubclass,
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
