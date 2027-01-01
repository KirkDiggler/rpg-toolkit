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

	"github.com/stretchr/testify/assert"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// TestEveryOfferAnsweredFromItselfIsAccepted holds rpg-project#2077's own
// sentence at creation, exhaustively: an offer never asks for more than it
// offers, and never offers what is refused. For every class with each of
// its level-1 subclasses, every race and subrace with each of its picks,
// and every background, a draft answered from its own offers (the race's,
// then the background's, then the class's) is accepted at every door,
// answered three ways ([sweepAnswers]): each question's first options up
// to its count, its last, and those the draft already holds first: ValidateChoices, each step's
// completeness, Progress and ToCharacter. A race pick that a later grant
// gives makes the race incomplete in words; the race's own offer then
// answers it, and the steps after it re-answer from theirs, as a player
// would. A draft no offer can complete is stranded, and none may be but a
// known gap ([knownGaps]), each of which must still strand one.
//
// BY DEFAULT IT SAMPLES, DETERMINISTICALLY. Every combination is
// enumerated in a fixed order, and one draft in [sweepStride] of each
// class's is built: the first, then every 151st, each answered one way,
// the ways in turn ([answersFor]). No seed and no randomness, so a
// stranded draft is the same draft on every run, every class runs, and the
// drafts it takes fall across its subclasses, races, picks and
// backgrounds. Beside the sample, the drafts each bug the sweep has found
// stranded ([sweepPinned]) are built every run and answered every way, so
// no stride can drift off them. The count of drafts enumerated is checked
// beside the strandings, so a content change that moves it is said
// together with any draft it strands. The whole sweep, every draft
// answered every way, is a flag
// away and is what a change to an offer or a judge runs before it is
// pushed:
//
//	go test ./character -run TestEveryOfferAnsweredFromItselfIsAccepted -sweep.full
func TestEveryOfferAnsweredFromItselfIsAccepted(t *testing.T) {
	stride := sweepStride
	if *sweepFull {
		stride = 1
	}
	var mu sync.Mutex
	swept, enumerated, stranded := 0, 0, []stranding{}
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
	t.Logf("%d answers tried on %d drafts enumerated, %d stranded", swept, enumerated, len(stranded))
	// The count is checked beside the strandings, not before them: a
	// content change that moves it must not hide a draft it strands.
	assert.Equal(t, sweepEnumerated, enumerated, enumerationMoved(enumerated))
	unknown, known := strandedByGap(stranded)
	assert.Empty(t, unknown[:min(len(unknown), 20)], "%d of %d answers leave a step no offer completes", len(unknown), swept)
	for _, gap := range knownGaps {
		if *sweepFull {
			assert.Equal(t, gap.full, known[gap.why], "%s strands %d answers in the full run: if it moved, say why on its issue", gap.why, gap.full)
			continue
		}
		assert.NotZero(t, known[gap.why], "%s no longer strands a draft: take it off knownGaps", gap.why)
	}
}

// stranding is one answer no offer completes: how it was answered, the
// draft, and the refusal's whole words.
type stranding struct {
	answering answering
	class     classes.Class
	subclass  classes.Subclass
	draft     string
	why       string
}

func (s stranding) String() string {
	return fmt.Sprintf("%s %s/%s %s: %s", s.answering, s.class, s.subclass, s.draft, s.why)
}

// knownGap is a stranding the sweep found that is not yet fixed: the
// answering, class and subclass it strands, the refusal's whole words, and
// how many answers it strands in the full run. Each is a real offer that is
// refused, written on its issue; the list only shrinks, for a gap that
// strands nothing fails the sweep until it is taken off, and the full run
// holds each to its count, so another refusal in the same words is not
// hidden behind it.
type knownGap struct {
	answering answering
	class     classes.Class
	subclass  classes.Subclass
	why       string
	full      int
}

// knownGaps are the strandings the sweep has found and not yet fixed. It is
// empty: the two the widened sweep found (rpg-project#2083) are fixed
// (rpg-project#2077). The Life cleric's warhammer without its proficiency
// (820 answers in the full run) is now offered unavailable, with why, and
// is not taken; the Nature cleric's two cantrip questions (1,463) each
// note the other's pick, and are answered without it.
var knownGaps = []knownGap{}

// strandedByGap is stranded split into what no known gap names, said, and
// how many each known gap strands, by its words: a gap names a stranding
// of its answering, class and subclass whose refusal is its words whole.
func strandedByGap(stranded []stranding) (unknown []string, known map[string]int) {
	known = map[string]int{}
	for _, st := range stranded {
		gap := slices.IndexFunc(knownGaps, func(g knownGap) bool {
			return g.answering == st.answering && g.class == st.class && g.subclass == st.subclass && g.why == st.why
		})
		if gap < 0 {
			unknown = append(unknown, st.String())
			continue
		}
		known[knownGaps[gap].why]++
	}
	return unknown, known
}

// sweepFull runs [TestEveryOfferAnsweredFromItselfIsAccepted] on every
// draft rather than its sample.
var sweepFull = flag.Bool("sweep.full", false, "answer every creation draft from its offers, not a sample")

// enumerationMoved is what the sweep says when it enumerated got drafts,
// not [sweepEnumerated]: which way it moved, and what that means.
func enumerationMoved(got int) string {
	if got < sweepEnumerated {
		return fmt.Sprintf("sweepEnumerated is %d and the sweep enumerated %d: it SHRANK. Either content was removed "+
			"(a race, a background, a question's options), and sweepEnumerated is set to %d, or the content did not change "+
			"and an enumeration lost drafts as the sweep ran: look for an offer that trims the rulebook's own question in place.",
			sweepEnumerated, got, got)
	}
	return fmt.Sprintf("sweepEnumerated is %d and the sweep enumerated %d: it GREW, so content was added "+
		"(a race, a background, a question's options). Set sweepEnumerated to %d.", sweepEnumerated, got, got)
}

// sweepEnumerated is how many drafts the sweep enumerates, the sample and
// the full run alike. Counted, not estimated: an offer that changes the
// rulebook's own questions shrinks the enumeration as the sweep runs, and
// only an exact count sees it in the sample. A change to the content (a
// race, a background, a question's options) states its new count here:
// 25,232 until the Dark Elf, a subrace with no row, stopped being offered
// (306 drafts, rpg-project#2089).
const sweepEnumerated = 24926

// sweepStride is the sample: one draft in this many of each class's is
// built. Prime, so it does not fall into step with the thirteen
// backgrounds or a race's picks; sized so the sample stays under the
// five-second test budget under race in CI, and still finds the
// background's artisan's tools offered to a Dwarf who picked them (199
// does not).
const sweepStride = 151

// pinnedDraft is a draft the sweep builds every run, answered every way,
// whatever the stride: a class and subclass, a race and subrace, the
// race's skill picks (nil for every pick the sweep enumerates for it), and
// a background. found is the bug or gap that stranded it.
type pinnedDraft struct {
	class      classes.Class
	subclass   classes.Subclass
	race       races.Race
	subrace    races.Subrace
	skills     []skills.Skill
	background backgrounds.Background
	found      string
}

// sweepPinned are the drafts each bug the sweep has found stranded, built
// beside the stride's sample on every run, so the sample cannot drift off
// them as the content grows. THE RULE: every bug the sweep finds adds its
// draft here, with what it found.
var sweepPinned = []pinnedDraft{
	{classes.Fighter, "", races.Dwarf, races.HillDwarf, nil, backgrounds.FolkHero,
		"rpg-toolkit#3272: the background's artisan's tools offered the Dwarf's own tool pick (held-first)"},
	{classes.Fighter, "", races.Dwarf, races.MountainDwarf, nil, backgrounds.GuildArtisan,
		"rpg-toolkit#3272: the background's artisan's tools offered the Dwarf's own tool pick (held-first)"},
	{classes.Cleric, classes.LifeDomain, races.HalfElf, "", []skills.Skill{skills.History, skills.Medicine}, backgrounds.Acolyte,
		"rpg-toolkit#3270: the offer asked for more skills than it offered; the judge read the class's raw rows; " +
			"the Life domain's warhammer without its proficiency (rpg-project#2077)"},
	{classes.Cleric, classes.NatureDomain, races.HalfElf, "", []skills.Skill{skills.History, skills.Medicine}, backgrounds.Acolyte,
		"rpg-toolkit#3270: the same two, at the Nature domain; its two cantrip questions both list Resistance (rpg-project#2077)"},
	{classes.Cleric, classes.NatureDomain, races.HalfElf, "", []skills.Skill{skills.Acrobatics, skills.AnimalHandling}, backgrounds.Acolyte,
		"rpg-toolkit#3270: the Nature domain's skill question not trimmed of a skill the race gave"},
	{classes.Cleric, classes.TrickeryDomain, races.Human, "", nil, backgrounds.Acolyte,
		"rpg-project#2077: chain mail and the warhammer taken without their proficiencies, which nothing refused (last)"},
	{classes.Cleric, classes.TrickeryDomain, races.Dwarf, races.HillDwarf, nil, backgrounds.Acolyte,
		"rpg-project#2077: the warhammer is the Dwarf's by its training, asked of what the draft holds"},
}

// pinned reports whether the draft is one of [sweepPinned].
func pinned(class classes.Class, subclass classes.Subclass, race races.Race, subrace races.Subrace,
	picks RaceChoices, background backgrounds.Background,
) bool {
	return slices.ContainsFunc(sweepPinned, func(p pinnedDraft) bool {
		return p.class == class && p.subclass == subclass && p.race == race && p.subrace == subrace &&
			p.background == background && (p.skills == nil || slices.Equal(p.skills, picks.Skills))
	})
}

// answering is how a sweep answers a question from what its offer lists.
type answering string

const (
	// answerFirst takes each question's first options.
	answerFirst answering = "first"
	// answerLast takes each question's last options.
	answerLast answering = "last"
	// answerHeldFirst takes first what the draft already holds or picked
	// (a granted skill, a tool another step chose), so an offer that lists
	// what the judge refuses as a duplicate is answered with it.
	answerHeldFirst answering = "held-first"
)

// sweepAnswers is every way the sweep answers each draft it builds. First
// and last options reach both ends of every list; held-first reaches what
// neither end does but a duplicate needs: the one option a list shares
// with what is already held.
var sweepAnswers = []answering{answerFirst, answerLast, answerHeldFirst}

// choose is n of options as a answers them, holds being what the draft
// holds ([holdingsFor]): kind names what an option is a proficiency of,
// for held-first ("" for none).
func choose[T ~string](a answering, holds map[[2]string]bool, kind shared.ChoiceCategory, options []T, n int) []T {
	n = min(n, len(options))
	switch a {
	case answerLast:
		return slices.Clone(options[len(options)-n:])
	case answerHeldFirst:
		ordered := slices.Clone(options)
		slices.SortStableFunc(ordered, func(x, y T) int {
			return heldRank(holds, kind, string(x)) - heldRank(holds, kind, string(y))
		})
		return ordered[:n]
	default:
		return slices.Clone(options[:n])
	}
}

// holdingsFor is every proficiency d holds, granted or chosen, by kind and
// id, when a answers held-first; nil otherwise. A step's answer reads it
// once: its own answers do not change it.
func holdingsFor(a answering, d *Draft) map[[2]string]bool {
	if a != answerHeldFirst {
		return nil
	}
	out := map[[2]string]bool{}
	for _, g := range append(d.granted(), d.chosen()...) {
		out[[2]string{string(g.kind), g.id}] = true
	}
	return out
}

func heldRank(holds map[[2]string]bool, kind shared.ChoiceCategory, id string) int {
	if kind != "" && holds[[2]string{string(kind), id}] {
		return 0
	}
	return 1
}

// answersFor is the ways the built-th draft of a class's is answered: all
// of [sweepAnswers] when every draft is built, else one, in turn, so the
// sample spends one answer a draft and still answers every way.
func answersFor(built, stride int) []answering {
	if stride == 1 {
		return sweepAnswers
	}
	return sweepAnswers[(built-1)%len(sweepAnswers) : (built-1)%len(sweepAnswers)+1]
}

// sweepClass is the sweep for one class, one draft in stride: the answers
// it tried (each draft built once a way, [sweepAnswers]), the drafts it
// enumerated, and each one stranded, named.
func sweepClass(class classes.Class, stride int) (swept, seen int, stranded []stranding) {
	ctx := context.Background()
	built := 0
	for _, subclass := range levelOneSubclasses(class) {
		reqs := choices.GetClassRequirementsWithSubclass(class, 1, subclass)
		for _, race := range sortedRaces() {
			parent, subrace := race, races.Race("")
			if race.IsSubrace() {
				parent, subrace = race.ParentRace(), race
			}
			for _, background := range sortedBackgrounds() {
				for _, picks := range racePicks(parent, subrace, relevantTo(class, subclass, reqs, parent, subrace, background)) {
					seen++
					sampled := (seen-1)%stride == 0
					isPinned := pinned(class, subclass, parent, subrace, picks, background)
					if !sampled && !isPinned {
						continue
					}
					ways := sweepAnswers
					if sampled {
						built++
						if !isPinned {
							ways = answersFor(built, stride)
						}
					}
					for _, a := range ways {
						swept++
						if why := answeredFromOffers(ctx, a, parent, subrace, picks, background, class, subclass); why != "" {
							stranded = append(stranded, stranding{a, class, subclass, fmt.Sprintf("%s/%s %v %s", parent, subrace, picks, background), why})
						}
					}
				}
			}
		}
	}
	return swept, seen, stranded
}

// answeredFromOffers builds the draft and answers it from its offers; it
// is "" when every door accepts, else what refused.
func answeredFromOffers(ctx context.Context, a answering, race races.Race, subrace races.Subrace, picks RaceChoices,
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
	if err := draft.SetBackground(backgroundAnswered(a, draft, background)); err != nil {
		return "SetBackground: " + err.Error()
	}
	if err := draft.SetClass(classAnswered(a, draft, class, subclass)); err != nil {
		return "SetClass: " + err.Error()
	}
	if err := draft.SetAbilityScores(&SetAbilityScoresInput{Scores: shared.AbilityScores{
		abilities.STR: 14, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 14, abilities.WIS: 14, abilities.CHA: 14,
	}, Method: "standard-array"}); err != nil {
		return err.Error()
	}
	for range 3 {
		if !draft.IsRaceComplete() {
			if err := draft.SetRace(&SetRaceInput{RaceID: race, SubraceID: subrace, Choices: raceAnswered(a, draft, picks)}); err != nil {
				return "SetRace again: " + err.Error()
			}
		}
		if !draft.IsBackgroundComplete() {
			if err := draft.SetBackground(backgroundAnswered(a, draft, background)); err != nil {
				return "SetBackground again: " + err.Error()
			}
		}
		if !draft.IsClassComplete() {
			if err := draft.SetClass(classAnswered(a, draft, class, subclass)); err != nil {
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

// relevantTo is what a race pick can meet beside class, subclass (whose
// level-1 questions are reqs) and background ([relevant]).
func relevantTo(class classes.Class, subclass classes.Subclass, reqs *choices.Requirements, race races.Race,
	subrace races.Subrace, background backgrounds.Background,
) relevant {
	out := relevant{skills: map[skills.Skill]bool{}, languages: map[languages.Language]bool{}}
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

// raceAnswered is the race's answer from its offer as the draft stands,
// answered as a says, keeping picks' cantrips.
func raceAnswered(a answering, d *Draft, picks RaceChoices) RaceChoices {
	holds := holdingsFor(a, d)
	out := RaceChoices{Cantrips: picks.Cantrips}
	for _, r := range d.RaceRequirements() {
		if r.Skills != nil {
			out.Skills = choose(a, holds, shared.ChoiceSkills, skillOptions(r.Skills), r.Skills.Count)
		}
		for _, l := range r.Languages {
			out.Languages = append(out.Languages, choose(a, holds, shared.ChoiceLanguages, languageOptions(l), l.Count)...)
		}
		if r.Tools != nil {
			out.Tools = toolSelections(choose(a, holds, shared.ChoiceToolProficiency, r.Tools.Options, r.Tools.Count))
		}
	}
	return out
}

// backgroundFromOffer is background answered from its offer as d stands:
// its first options.
func backgroundFromOffer(d *Draft, background backgrounds.Background) *SetBackgroundInput {
	return backgroundAnswered(answerFirst, d, background)
}

// backgroundAnswered is background answered from its offer as d stands, as
// a says.
func backgroundAnswered(a answering, d *Draft, background backgrounds.Background) *SetBackgroundInput {
	probe := d.background
	d.background = background
	reqs := d.BackgroundRequirements()
	d.background = probe
	in := &SetBackgroundInput{BackgroundID: background}
	if reqs == nil {
		return in
	}
	holds := holdingsFor(a, d)
	if reqs.Tools != nil {
		in.Choices.Tools = toolSelections(choose(a, holds, shared.ChoiceToolProficiency, reqs.Tools.Options, reqs.Tools.Count))
	}
	for _, l := range reqs.Languages {
		in.Choices.Languages = append(in.Choices.Languages, choose(a, holds, shared.ChoiceLanguages, languageOptions(l), l.Count)...)
	}
	in.Choices.Equipment = equipmentAnswered(a, holds, reqs.Equipment)
	return in
}

// classFromOffer is class with subclass answered from its offer as d
// stands ([Draft.classRequirementsFor]): its first options.
func classFromOffer(d *Draft, class classes.Class, subclass classes.Subclass) *SetClassInput {
	return classAnswered(answerFirst, d, class, subclass)
}

// classAnswered is class with subclass answered from its offer as d stands,
// as a says.
func classAnswered(a answering, d *Draft, class classes.Class, subclass classes.Subclass) *SetClassInput {
	reqs := d.classRequirementsFor(class, subclass)
	holds := holdingsFor(a, d)
	in := &SetClassInput{ClassID: class, SubclassID: subclass}
	answer := &in.Choices
	if reqs.Skills != nil {
		answer.Skills = choose(a, holds, shared.ChoiceSkills, skillOptions(reqs.Skills), reqs.Skills.Count)
	}
	if reqs.Expertise != nil {
		answer.Expertise = answer.Skills[:reqs.Expertise.Count]
	}
	if reqs.FightingStyle != nil {
		answer.FightingStyle = choose(a, holds, "", reqs.FightingStyle.Options, 1)[0]
	}
	if reqs.Tools != nil {
		answer.Tools = toolSelections(choose(a, holds, shared.ChoiceToolProficiency, reqs.Tools.Options, reqs.Tools.Count))
	}
	if reqs.Cantrips != nil {
		answer.Cantrips = choose(a, holds, "", reqs.Cantrips.Options, reqs.Cantrips.Count)
	}
	if reqs.Spellbook != nil {
		answer.Spells = choose(a, holds, "", reqs.Spellbook.Options, reqs.Spellbook.Count)
	}
	answer.Equipment = equipmentAnswered(a, holds, reqs.Equipment)
	mods := choices.GetSubclassRequirementsGainedAtLevel(subclass, 1)
	if mods == nil {
		return in
	}
	// A second cantrip question at the step says which of its cantrips the
	// first took (offerCantrips), and is answered as a player reading it
	// would: without them.
	for _, c := range mods.AdditionalCantrips {
		left := slices.DeleteFunc(slices.Clone(c.Options), func(sp spells.Spell) bool { return slices.Contains(answer.Cantrips, sp) })
		answer.SubclassChoices = append(answer.SubclassChoices, choices.Submission{
			Category: shared.ChoiceCantrips, ChoiceID: c.ID, Values: choose(a, holds, "", left, c.Count),
		})
	}
	for _, s := range reqs.AdditionalSkills {
		answer.SubclassChoices = append(answer.SubclassChoices, choices.Submission{
			Category: shared.ChoiceSkills, ChoiceID: s.ID, Values: choose(a, holds, shared.ChoiceSkills, skillOptions(s), s.Count),
		})
	}
	for _, l := range reqs.Languages {
		if slices.ContainsFunc(mods.Languages, func(m *choices.LanguageRequirement) bool { return m.ID == l.ID }) {
			answer.SubclassChoices = append(answer.SubclassChoices, choices.Submission{
				Category: shared.ChoiceLanguages, ChoiceID: l.ID, Values: choose(a, holds, shared.ChoiceLanguages, languageOptions(l), l.Count),
			})
		}
	}
	return in
}

// firstEquipment answers each equipment question with its first option.
func firstEquipment(reqs []*choices.EquipmentRequirement) []EquipmentChoiceSelection {
	return equipmentAnswered(answerFirst, nil, reqs)
}

// equipmentAnswered answers each equipment question as a says, from the
// options it may take (an option the offer marks unavailable is shown, not
// takeable): its first, its last, or the first listing a tool already held
// (holds, [holdingsFor]); and each of that option's lists the same way.
func equipmentAnswered(a answering, holds map[[2]string]bool, reqs []*choices.EquipmentRequirement) []EquipmentChoiceSelection {
	var out []EquipmentChoiceSelection
	for _, eq := range reqs {
		takeable := slices.DeleteFunc(slices.Clone(eq.Options), func(o choices.EquipmentOption) bool { return o.Unavailable != "" })
		option := takeable[0]
		switch a {
		case answerLast:
			option = takeable[len(takeable)-1]
		case answerHeldFirst:
			for _, o := range takeable {
				if slices.ContainsFunc(o.CategoryChoices, func(c choices.EquipmentCategoryChoice) bool {
					return slices.ContainsFunc(c.Options, func(item choices.EquipmentItem) bool {
						return heldRank(holds, shared.ChoiceToolProficiency, string(item.ID)) == 0
					})
				}) {
					option = o
					break
				}
			}
		}
		selection := EquipmentChoiceSelection{ChoiceID: eq.ID, OptionID: shared.SelectionID(option.ID)}
		for _, category := range option.CategoryChoices {
			ids := make([]shared.EquipmentID, len(category.Options))
			for i, item := range category.Options {
				ids[i] = item.ID
			}
			selection.CategorySelections = append(selection.CategorySelections,
				choose(a, holds, shared.ChoiceToolProficiency, ids, category.Choose)...)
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

// sortedRaces is every race and subrace a draft may take ([races.Offered]),
// in order.
func sortedRaces() []races.Race {
	out := slices.DeleteFunc(slices.Collect(maps.Values(races.AllIncludingSubraces)), func(r races.Race) bool { return !races.Offered(r) })
	slices.Sort(out)
	return slices.Compact(out)
}

func sortedBackgrounds() []backgrounds.Background {
	return sortedKeys(backgrounds.BackgroundData)
}
