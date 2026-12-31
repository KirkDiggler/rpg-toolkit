// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"flag"
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// TestEveryOfferAnsweredFromItselfIsAccepted holds rpg-project#2077's own
// sentence at creation, exhaustively: an offer never asks for more than it
// offers, and never offers what is refused. For every class with each of
// its level-1 subclasses, every race and subrace with each of its picks,
// and every background, a draft answered from its own offers (the race's,
// then the background's, then the class's, each its first options up to
// its count) is accepted at every door: ValidateChoices, each step's
// completeness, Progress and ToCharacter. A race pick that a later grant
// gives makes the race incomplete in words; the race's own offer then
// answers it, and the steps after it re-answer from theirs, as a player
// would. A draft no offer can complete is stranded, and none may be.
//
// BY DEFAULT IT SAMPLES, DETERMINISTICALLY. Every combination is
// enumerated in a fixed order, and one draft in [sweepStride] of each
// class's is built and answered: the first, then every 61st. No seed and
// no randomness, so a stranded draft is the same draft on every run, every
// class runs, and the drafts it takes fall across its subclasses, races,
// picks and backgrounds. The whole sweep is a flag away and is what a change to an
// offer or a judge runs before it is pushed:
//
//	go test ./character -run TestEveryOfferAnsweredFromItselfIsAccepted -sweep.full
func TestEveryOfferAnsweredFromItselfIsAccepted(t *testing.T) {
	stride := sweepStride
	if *sweepFull {
		stride = 1
	}
	var mu sync.Mutex
	swept, enumerated, stranded := 0, 0, []string{}
	t.Run("classes", func(t *testing.T) {
		for _, class := range sortedKeys(classes.ClassData) {
			t.Run(string(class), func(t *testing.T) {
				t.Parallel()
				n, seen, bad := sweepClass(class, stride)
				mu.Lock()
				defer mu.Unlock()
				swept += n
				enumerated += seen
				stranded = append(stranded, bad...)
			})
		}
	})
	t.Logf("%d drafts swept of %d enumerated, %d stranded", swept, enumerated, len(stranded))
	require.Empty(t, stranded[:min(len(stranded), 20)], "%d of %d drafts have a step no offer completes", len(stranded), swept)
	require.Equal(t, sweepEnumerated, enumerated, "the sweep enumerates every combination, sampled or not")
}

// sweepFull runs [TestEveryOfferAnsweredFromItselfIsAccepted] on every
// draft rather than its sample.
var sweepFull = flag.Bool("sweep.full", false, "answer every creation draft from its offers, not a sample")

// sweepEnumerated is how many drafts the sweep enumerates, the sample and
// the full run alike. Counted, not estimated: an offer that changes the
// rulebook's own questions shrinks the enumeration as the sweep runs, and
// only an exact count sees it in the sample. A change to the content (a
// race, a background, a question's options) states its new count here.
const sweepEnumerated = 25232

// sweepStride is the sample: one draft in this many of each class's is
// built. Prime, so it does not fall into step with the thirteen
// backgrounds or a race's picks.
const sweepStride = 61

// sweepClass is the sweep for one class, one draft in stride: the drafts it
// built, the drafts it enumerated, and each one stranded, named.
func sweepClass(class classes.Class, stride int) (swept, seen int, stranded []string) {
	ctx := context.Background()
	for _, subclass := range levelOneSubclasses(class) {
		for _, race := range sortedRaces() {
			parent, subrace := race, races.Race("")
			if race.IsSubrace() {
				parent, subrace = race.ParentRace(), race
			}
			for _, background := range sortedBackgrounds() {
				for _, picks := range racePicks(parent, subrace, relevantTo(class, subclass, parent, subrace, background)) {
					seen++
					if (seen-1)%stride != 0 {
						continue
					}
					swept++
					if why := answeredFromOffers(ctx, parent, subrace, picks, background, class, subclass); why != "" {
						stranded = append(stranded, fmt.Sprintf("%s/%s %s/%s %v %s: %s", class, subclass, parent, subrace, picks, background, why))
					}
				}
			}
		}
	}
	return swept, seen, stranded
}

// answeredFromOffers builds the draft and answers it from its offers; it
// is "" when every door accepts, else what refused.
func answeredFromOffers(ctx context.Context, race races.Race, subrace races.Subrace, picks RaceChoices,
	background backgrounds.Background, class classes.Class, subclass classes.Subclass,
) string {
	draft, err := NewDraft(&DraftConfig{ID: "sweep", PlayerID: "player-1"})
	if err != nil {
		return err.Error()
	}
	_ = draft.SetName(&SetNameInput{Name: "Sweep"})
	if err := draft.SetRace(&SetRaceInput{RaceID: race, SubraceID: subrace, Choices: picks}); err != nil {
		return "SetRace: " + err.Error()
	}
	if err := draft.SetBackground(backgroundFromOffer(draft, background)); err != nil {
		return "SetBackground: " + err.Error()
	}
	if err := draft.SetClass(classFromOffer(draft, class, subclass)); err != nil {
		return "SetClass: " + err.Error()
	}
	if err := draft.SetAbilityScores(&SetAbilityScoresInput{Scores: shared.AbilityScores{
		abilities.STR: 14, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 14, abilities.WIS: 14, abilities.CHA: 14,
	}, Method: "standard-array"}); err != nil {
		return err.Error()
	}
	for range 3 {
		if !draft.IsRaceComplete() {
			if err := draft.SetRace(&SetRaceInput{RaceID: race, SubraceID: subrace, Choices: raceFromOffer(draft, picks)}); err != nil {
				return "SetRace again: " + err.Error()
			}
		}
		if !draft.IsBackgroundComplete() {
			if err := draft.SetBackground(backgroundFromOffer(draft, background)); err != nil {
				return "SetBackground again: " + err.Error()
			}
		}
		if !draft.IsClassComplete() {
			if err := draft.SetClass(classFromOffer(draft, class, subclass)); err != nil {
				return "SetClass again: " + err.Error()
			}
		}
	}
	if err := draft.ValidateChoices(); err != nil {
		return "ValidateChoices: " + err.Error()
	}
	for step, done := range map[string]bool{
		"race": draft.IsRaceComplete(), "background": draft.IsBackgroundComplete(), "class": draft.IsClassComplete(),
		"progress race":  draft.Progress().Has(ProgressRace),
		"progress class": draft.Progress().Has(ProgressClass), "progress background": draft.Progress().Has(ProgressBackground),
	} {
		if !done {
			return step + " is not complete"
		}
	}
	if _, err := draft.ToCharacter(ctx, "sweep", events.NewEventBus()); err != nil {
		return "ToCharacter: " + err.Error()
	}
	return ""
}

// relevant is the skills and languages a race pick can meet in one class,
// subclass and background: their questions' options and every grant.
type relevant struct {
	skills    map[skills.Skill]bool
	languages map[languages.Language]bool
}

// relevantTo is what a race pick can meet beside class, subclass and
// background ([relevant]).
func relevantTo(class classes.Class, subclass classes.Subclass, race races.Race, subrace races.Subrace,
	background backgrounds.Background,
) relevant {
	out := relevant{skills: map[skills.Skill]bool{}, languages: map[languages.Language]bool{}}
	reqs := choices.GetClassRequirementsWithSubclass(class, 1, subclass)
	for _, req := range append([]*choices.SkillRequirement{reqs.Skills}, reqs.AdditionalSkills...) {
		if req != nil {
			for _, sk := range skillOptions(req) {
				out.skills[sk] = true
			}
		}
	}
	for _, req := range reqs.Languages {
		for _, l := range languageOptions(req) {
			out.languages[l] = true
		}
	}
	if g := backgrounds.GetGrants(background); g != nil {
		for _, sk := range g.SkillProficiencies {
			out.skills[sk] = true
		}
		for _, l := range g.Languages {
			out.languages[l] = true
		}
	}
	if data := races.GetData(race); data != nil {
		for _, sk := range data.Skills {
			out.skills[sk] = true
		}
		if sub, ok := data.Subraces[subrace]; ok && sub != nil {
			for _, sk := range sub.Skills {
				out.skills[sk] = true
			}
		}
	}
	for _, g := range append(levelRows.grants(class, 1), levelRows.subclassGrants(subclass, 1)...) {
		for _, sk := range g.SkillProficiencies {
			out.skills[sk] = true
		}
	}
	return out
}

// racePicks is every answer the race and subrace's questions take that can
// differ beside what is relevant, varied one question at a time: every set
// of skills a skill question offers, every language, every tool, each
// beside the first options of the rest. Two skills (or languages) that
// meet nothing relevant, no question's option and no grant, are
// interchangeable for every door, so the offered ones outside it are
// represented by the first of them: the sweep is exhaustive up to that
// renaming.
func racePicks(race races.Race, subrace races.Subrace, rel relevant) []RaceChoices {
	base := RaceChoices{}
	reqs := choices.RaceRequirementsFor(race, subrace)
	for _, r := range reqs {
		if r.Skills != nil {
			base.Skills = firstOf(skillOptions(r.Skills), r.Skills.Count)
		}
		for _, l := range r.Languages {
			base.Languages = append(base.Languages, firstOf(languageOptions(l), l.Count)...)
		}
		if r.Tools != nil {
			base.Tools = toolSelections(firstOf(r.Tools.Options, r.Tools.Count))
		}
		if r.Cantrips != nil {
			base.Cantrips = firstOf(r.Cantrips.Options, r.Cantrips.Count)
		}
	}
	out := []RaceChoices{base}
	for _, r := range reqs {
		if r.Skills != nil {
			for _, set := range combinations(representatives(skillOptions(r.Skills), rel.skills, r.Skills.Count), r.Skills.Count) {
				v := base
				v.Skills = set
				out = append(out, v)
			}
		}
		if len(r.Languages) == 1 && r.Languages[0].Count == 1 {
			for _, l := range representatives(languageOptions(r.Languages[0]), rel.languages, 1) {
				v := base
				v.Languages = []languages.Language{l}
				out = append(out, v)
			}
		}
		if r.Tools != nil && r.Tools.Count == 1 {
			for _, tool := range r.Tools.Options {
				v := base
				v.Tools = toolSelections([]string{tool})
				out = append(out, v)
			}
		}
	}
	return out
}

// representatives is options with those outside rel cut to the first n of
// them: enough to fill any set of n alone.
func representatives[T ~string](options []T, rel map[T]bool, n int) []T {
	var out []T
	outside := 0
	for _, o := range options {
		if rel[o] {
			out = append(out, o)
		} else if outside < n {
			out = append(out, o)
			outside++
		}
	}
	return out
}

// raceFromOffer is the race's answer from its offer as the draft stands,
// keeping picks' cantrips.
func raceFromOffer(d *Draft, picks RaceChoices) RaceChoices {
	out := RaceChoices{Cantrips: picks.Cantrips}
	for _, r := range d.RaceRequirements() {
		if r.Skills != nil {
			out.Skills = firstOf(skillOptions(r.Skills), r.Skills.Count)
		}
		for _, l := range r.Languages {
			out.Languages = append(out.Languages, firstOf(languageOptions(l), l.Count)...)
		}
		if r.Tools != nil {
			out.Tools = toolSelections(firstOf(r.Tools.Options, r.Tools.Count))
		}
	}
	return out
}

// backgroundFromOffer is background answered from its offer as d stands.
func backgroundFromOffer(d *Draft, background backgrounds.Background) *SetBackgroundInput {
	probe := d.background
	d.background = background
	reqs := d.BackgroundRequirements()
	d.background = probe
	in := &SetBackgroundInput{BackgroundID: background}
	if reqs == nil {
		return in
	}
	if reqs.Tools != nil {
		in.Choices.Tools = toolSelections(firstOf(reqs.Tools.Options, reqs.Tools.Count))
	}
	for _, l := range reqs.Languages {
		in.Choices.Languages = append(in.Choices.Languages, firstOf(languageOptions(l), l.Count)...)
	}
	in.Choices.Equipment = firstEquipment(reqs.Equipment)
	return in
}

// classFromOffer is class with subclass answered from its offer as d
// stands ([Draft.classRequirementsFor]).
func classFromOffer(d *Draft, class classes.Class, subclass classes.Subclass) *SetClassInput {
	reqs := d.classRequirementsFor(class, subclass)
	in := &SetClassInput{ClassID: class, SubclassID: subclass}
	answer := &in.Choices
	if reqs.Skills != nil {
		answer.Skills = firstOf(skillOptions(reqs.Skills), reqs.Skills.Count)
	}
	if reqs.Expertise != nil {
		answer.Expertise = answer.Skills[:reqs.Expertise.Count]
	}
	if reqs.FightingStyle != nil {
		answer.FightingStyle = reqs.FightingStyle.Options[0]
	}
	if reqs.Tools != nil {
		answer.Tools = toolSelections(firstOf(reqs.Tools.Options, reqs.Tools.Count))
	}
	if reqs.Cantrips != nil {
		answer.Cantrips = firstOf(reqs.Cantrips.Options, reqs.Cantrips.Count)
	}
	if reqs.Spellbook != nil {
		answer.Spells = firstOf(reqs.Spellbook.Options, reqs.Spellbook.Count)
	}
	answer.Equipment = firstEquipment(reqs.Equipment)
	mods := choices.GetSubclassModifications(subclass)
	if mods == nil {
		return in
	}
	for _, c := range mods.AdditionalCantrips {
		answer.SubclassChoices = append(answer.SubclassChoices, choices.Submission{
			Category: shared.ChoiceCantrips, ChoiceID: c.ID, Values: firstOf(c.Options, c.Count),
		})
	}
	for _, s := range reqs.AdditionalSkills {
		answer.SubclassChoices = append(answer.SubclassChoices, choices.Submission{
			Category: shared.ChoiceSkills, ChoiceID: s.ID, Values: firstOf(skillOptions(s), s.Count),
		})
	}
	for _, l := range reqs.Languages {
		if slices.ContainsFunc(mods.AdditionalLanguages, func(m *choices.LanguageRequirement) bool { return m.ID == l.ID }) {
			answer.SubclassChoices = append(answer.SubclassChoices, choices.Submission{
				Category: shared.ChoiceLanguages, ChoiceID: l.ID, Values: firstOf(languageOptions(l), l.Count),
			})
		}
	}
	return in
}

// firstEquipment answers each equipment question with its first option.
func firstEquipment(reqs []*choices.EquipmentRequirement) []EquipmentChoiceSelection {
	var out []EquipmentChoiceSelection
	for _, eq := range reqs {
		option := eq.Options[0]
		selection := EquipmentChoiceSelection{ChoiceID: eq.ID, OptionID: shared.SelectionID(option.ID)}
		for _, category := range option.CategoryChoices {
			for _, item := range category.Options[:category.Choose] {
				selection.CategorySelections = append(selection.CategorySelections, item.ID)
			}
		}
		out = append(out, selection)
	}
	return out
}

// skillOptions is what a skill question offers; nil options are any skill.
func skillOptions(req *choices.SkillRequirement) []skills.Skill {
	if req.Options != nil {
		return req.Options
	}
	return slices.Sorted(maps.Values(skills.All))
}

// languageOptions is what a language question offers, less what its
// source already speaks.
func languageOptions(req *choices.LanguageRequirement) []languages.Language {
	options := req.Options
	if options == nil {
		options = languages.Pickable()
	}
	return slices.DeleteFunc(slices.Clone(options), func(l languages.Language) bool { return slices.Contains(req.Known, l) })
}

func toolSelections(tools []string) []shared.SelectionID {
	out := make([]shared.SelectionID, len(tools))
	for i, t := range tools {
		out[i] = shared.SelectionID(t)
	}
	return out
}

// firstOf is the first n of options, all of them when there are fewer.
func firstOf[T any](options []T, n int) []T {
	return slices.Clone(options[:min(n, len(options))])
}

// combinations is every set of n of options, in order.
func combinations[T any](options []T, n int) [][]T {
	if n == 0 {
		return [][]T{nil}
	}
	var out [][]T
	for i := range options {
		for _, rest := range combinations(options[i+1:], n-1) {
			out = append(out, append([]T{options[i]}, rest...))
		}
	}
	return out
}

// levelOneSubclasses is each subclass class offers at level 1, or "" alone.
func levelOneSubclasses(class classes.Class) []classes.Subclass {
	if reqs := choices.GetClassRequirements(class); reqs != nil && reqs.Subclass != nil && len(reqs.Subclass.Options) > 0 {
		return reqs.Subclass.Options
	}
	return []classes.Subclass{""}
}

func sortedKeys[K ~string, V any](m map[K]V) []K {
	out := slices.Collect(maps.Keys(m))
	slices.Sort(out)
	return out
}

func sortedRaces() []races.Race {
	out := slices.Collect(maps.Values(races.AllIncludingSubraces))
	slices.Sort(out)
	return slices.Compact(out)
}

func sortedBackgrounds() []backgrounds.Background {
	return sortedKeys(backgrounds.BackgroundData)
}
