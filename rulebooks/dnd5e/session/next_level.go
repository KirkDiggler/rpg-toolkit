// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// next_level.go is the read half of taking a level, and the reason both halves
// live in this package at all is a ruling: *"the API is dumb … we added the
// session package to act as the SDK to the API. So we should not need an
// orchestrator in API anymore and our level up should be contained in our
// session package."* (Kirk, 2026-09-16; level-up design §6, R6.1 and R6.2.)
// The first build put "load, Advance, save" in the host's orchestrator, which
// made the host hold the one thing a seam exists to absorb — the ordering.
//
// THIS VERB IS NOT SEATED. Every other verb on this Manager opens a session
// first; a level is taken between runs, so this one takes a character id and
// nothing else. That is why it has no Session field and no writeScope: there
// is no world to freeze and no story to tell.
//
// IT ALSO DECIDES NOTHING, which is the charter test for a seam. It projects
// what the sheet says and what the class tables say, side by side, and the
// comparison that means "a level is waiting" — EntitledLevel above Level — is
// the host's to make. A boolean here would be a rule, and this is the package
// that owns no rules.

// NextLevel reports the level this character would take next: what its sheet
// says about its right to take one, what the level grants, and what it asks.
//
// It loads the stored sheet and puts nothing on a bus — character.Load is
// bus-free, and reconstituting a sheet onto a bus is resolution's job, never
// this package's (entities.go's "THERE IS NO BUS HERE").
//
// A subclass is offered as a [LevelChoiceSubclass] when the rulebook hands it
// at least one option (a fighter's Martial Archetype at 3, the Champion). A
// requirement kind this seam cannot offer — a subclass with no option left, as
// at wizard or druid 2 — is REFUSED here with [ErrLevelNotOffered] rather than
// dropped, and so is a spell option the ref catalog cannot name. A fighting
// style is offered as a [LevelChoiceFightingStyle] (a paladin's at 2). Refusing
// at the read is what keeps a client from being shown a confirmation
// [Manager.LevelUp] would go on to refuse.
//
// Returns ErrNilInput, ErrNoMemberID (empty character), ErrNoCharacter /
// ErrBadCharacter / ErrBadRepository (loading the stored sheet),
// ErrUnknownContent (a class with no table) or ErrLevelNotOffered.
func (m *Manager) NextLevel(ctx context.Context, in *NextLevelInput) (*NextLevelOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("next level: %w", ErrNilInput)
	}
	if in.Character == "" {
		return nil, fmt.Errorf("next level: %w", ErrNoMemberID)
	}

	data, err := m.sheetsFor(nil).load(ctx, "character", in.Character)
	if err != nil {
		return nil, fmt.Errorf("next level: %w", err)
	}

	sheet, err := character.Load(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("next level: character %q: %w: %v", in.Character, ErrBadCharacter, err)
	}

	classID := data.ClassID
	classData := classes.GetData(classID)
	if classData == nil {
		return nil, fmt.Errorf(
			"next level: character %q: class %q has no table: %w", in.Character, classID, ErrUnknownContent)
	}

	// The two arithmetics are separate on purpose. They agree while
	// multiclassing is shut (R2.4) and the day it opens they stop agreeing,
	// so a caller reading one for the other would be right until it was
	// silently wrong.
	classLevel := sheet.ClassLevel(classID) + 1
	characterLevel := sheet.GetLevel() + 1

	// Past the top of the advancement table there is no next level to
	// describe, and describing one anyway is the exact shape this verb exists
	// to prevent: the sheet would report a level 21 with a hit die and no
	// choices, and LevelUp would refuse it. It stayed reachable because the
	// availability signal hides it — at 20 the gap between Level and
	// EntitledLevel is zero, so no client built to R4.10 ever asks — and
	// "nobody asks" is not a refusal.
	//
	// The bound is [character.MaxCharacterLevel], READ from the rulebook and
	// never spelled here. A literal 20 in this file would be a game number in
	// the seam, which is the charter's mechanical test for a rule in the wrong
	// place; the day an edition adds levels, this line is already right.
	if characterLevel > character.MaxCharacterLevel {
		return nil, fmt.Errorf(
			"next level: character %q: there is no level %d in this table: %w",
			in.Character, characterLevel, ErrLevelNotOffered)
	}

	required := sheet.NextLevelRequirements()
	asked, err := levelChoicesOf(required, classID, classLevel)
	if err != nil {
		return nil, fmt.Errorf(
			"next level: character %q taking %s level %d: %w", in.Character, classID, classLevel, err)
	}

	return &NextLevelOutput{
		Level:              sheet.GetLevel(),
		ClassLevel:         classLevel,
		CharacterLevel:     characterLevel,
		Class:              classRef(classID),
		ClassName:          classes.Name(classID),
		Experience:         sheet.Experience(),
		EntitledLevel:      sheet.EntitledLevel(),
		NextLevelThreshold: sheet.NextLevelThreshold(),
		HitDie:             classData.HitDice,
		Features:           grantedFeatureRefs(classID, classLevel),
		Choices:            asked,
		NotAvailable:       notAvailableOf(required),
	}, nil
}

// notAvailableOf is the lines the level's requirements say in place of a
// choice none of whose options plays yet ([choices.SubclassRequirement]'s
// NotAvailable), carried as the rulebook wrote them; nil when there is none.
func notAvailableOf(reqs *choices.Requirements) []string {
	if reqs == nil || reqs.Subclass == nil || reqs.Subclass.NotAvailable == "" {
		return nil
	}
	return []string{reqs.Subclass.NotAvailable}
}

// classRef names a class the way every other piece of content is named.
//
// Composed rather than looked up, and that is the one place this file builds a
// ref without a catalog behind it — refs.Classes has named methods and no
// ByID, so there is nothing to ask. It is safe here because the CALLER has
// already asked the real catalog: classes.GetData refuses a class with no
// table one line above, so a ref is only built for a class the rulebook knows.
// The rulebook composes the same string for a grant's source ref
// ("dnd5e:classes:" + the id, character/advance.go's buildGranted); going
// through core.Ref keeps the grammar the type's business rather than this
// file's.
func classRef(classID classes.Class) string {
	ref := core.Ref{Module: refs.Module, Type: refs.TypeClasses, ID: core.ID(classID)}
	return ref.String()
}

// levelChoicesOf projects a level's requirement row into this package's own
// vocabulary, refusing anything it cannot say.
//
// ONE projection, read by BOTH verbs: [Manager.NextLevel] returns it and
// [Manager.LevelUp] reads the kind of each id back off it. That is not thrift
// — it is the guarantee that what a client is offered is exactly what the
// write accepts. Two walks of the same row would be free to drift, and the
// drift would show up as a confirmed level-up that failed.
//
// The completeness check is [choices.Requirements.ChoiceIDs], which the
// rulebook keeps as the one list precisely so a caller comparing rows "does
// not silently miss a kind added later". Anything in it this function did not
// translate is refused, so a twelfth requirement kind arriving in the rulebook
// fails loudly here rather than vanishing from a player's menu.
//
// It translates cantrips, the spellbook, and a subclass requirement with at
// least one option — which becomes a [LevelChoiceSubclass] with a count of 1
// and the rulebook's options as canonical subclass refs, in the rulebook's
// order. A subclass requirement with no options is not asked (the rulebook
// leaves it out of ChoiceIDs and says why on NotAvailable), as at wizard 2. A fighting style requirement becomes a
// [LevelChoiceFightingStyle] with a count of 1 and the rulebook's options as
// canonical fighting style refs, in the rulebook's order; with no option it
// fails the count check below. Which subclasses and styles are offered is the
// rulebook's answer (NextLevelRequirements), never this function's.
//
// A row whose options cannot satisfy its count is refused too (R4.4f), and the
// class and level are parameters for no other reason than to name the class and
// level in that refusal.
func levelChoicesOf(
	reqs *choices.Requirements, classID classes.Class, classLevel int,
) ([]LevelChoice, error) {
	if reqs == nil {
		return nil, nil
	}

	asked := make([]LevelChoice, 0, 4)
	translated := make(map[choices.ChoiceID]struct{}, 4)

	if reqs.Cantrips != nil {
		options, err := spellRefOptions(reqs.Cantrips.Options)
		if err != nil {
			return nil, err
		}
		asked = append(asked, LevelChoice{
			ID:      string(reqs.Cantrips.ID),
			Label:   reqs.Cantrips.Label,
			Kind:    LevelChoiceCantrip,
			Count:   reqs.Cantrips.Count,
			Options: options,
		})
		translated[reqs.Cantrips.ID] = struct{}{}
	}

	if reqs.Spellbook != nil {
		options, err := spellRefOptions(reqs.Spellbook.Options)
		if err != nil {
			return nil, err
		}
		asked = append(asked, LevelChoice{
			ID:         string(reqs.Spellbook.ID),
			Label:      reqs.Spellbook.Label,
			Kind:       LevelChoiceSpell,
			Count:      reqs.Spellbook.Count,
			SpellLevel: reqs.Spellbook.SpellLevel,
			Options:    options,
		})
		translated[reqs.Spellbook.ID] = struct{}{}
	}

	// A subclass is offered only when the rulebook hands it at least one
	// option. With none — a wizard's tradition at 2, every option of which
	// the rulebook narrowed away — the rulebook does not ask it (ChoiceIDs
	// leaves it out) and says so on NotAvailable, which NextLevel carries
	// ([notAvailableOf]); the level is taken.
	if reqs.Subclass != nil && len(reqs.Subclass.Options) > 0 {
		asked = append(asked, LevelChoice{
			ID:      string(reqs.Subclass.ID),
			Label:   reqs.Subclass.Label,
			Kind:    LevelChoiceSubclass,
			Count:   1,
			Options: subclassRefOptions(reqs.Subclass.Options),
		})
		translated[reqs.Subclass.ID] = struct{}{}
	}

	// A fighting style is one pick from the rulebook's list. A row with no
	// option is still translated, and the count check below refuses it.
	if reqs.FightingStyle != nil {
		asked = append(asked, LevelChoice{
			ID:      string(reqs.FightingStyle.ID),
			Label:   reqs.FightingStyle.Label,
			Kind:    LevelChoiceFightingStyle,
			Count:   1,
			Options: fightingStyleRefOptions(reqs.FightingStyle.Options),
		})
		translated[reqs.FightingStyle.ID] = struct{}{}
	}

	for _, choice := range asked {
		if len(choice.Options) >= choice.Count {
			continue
		}
		return nil, fmt.Errorf(
			"%w: %s level %d asks for %s and this build offers %d",
			ErrLevelNotOffered, classID, classLevel, choiceDemand(choice), len(choice.Options))
	}

	for _, id := range reqs.ChoiceIDs() {
		if _, ok := translated[id]; ok {
			continue
		}
		return nil, fmt.Errorf(
			"%w: this level requires choosing a %s, which this seam cannot offer yet",
			ErrLevelNotOffered, requirementKindOf(reqs, id))
	}

	return asked, nil
}

// choiceDemand says what a row is asking for, in the words a refusal needs:
// the count and the kind, with the spell level folded into the noun.
//
// "level-1 spells" rather than "1st-level spells" on purpose. The rulebook
// writes the ordinal form and keeps the table that produces it unexported;
// copying that table here to phrase an error would put a second spelling of a
// content fact in the seam, and the two would drift. This form needs no table
// and loses nothing a reader needs.
func choiceDemand(choice LevelChoice) string {
	switch choice.Kind {
	case LevelChoiceSubclass:
		// Always one: levelChoicesOf mints a subclass row with a count of 1.
		return fmt.Sprintf("%d subclass", choice.Count)
	case LevelChoiceFightingStyle:
		// Always one, for the same reason.
		return fmt.Sprintf("%d fighting style", choice.Count)
	}
	noun := "cantrips"
	if choice.Kind == LevelChoiceSpell {
		noun = fmt.Sprintf("level-%d spells", choice.SpellLevel)
	}
	if choice.Count == 1 {
		noun = strings.TrimSuffix(noun, "s")
	}
	return fmt.Sprintf("%d %s", choice.Count, noun)
}

// requirementKindOf names the kind of requirement an id belongs to, so a
// refusal says "subclass" rather than an identifier nobody outside the
// rulebook can read.
//
// The fallback is the id itself, and it is the honest answer for a kind added
// to the rulebook after this switch was written: the refusal still fires —
// ChoiceIDs is what fires it — and still says which question it could not ask,
// which is enough to find the row. A default that guessed a name would be the
// only part of the refusal that could be wrong.
func requirementKindOf(reqs *choices.Requirements, id choices.ChoiceID) string {
	switch {
	case reqs.Skills != nil && reqs.Skills.ID == id:
		return "skill"
	case reqs.Tools != nil && reqs.Tools.ID == id:
		return "tool proficiency"
	case reqs.FightingStyle != nil && reqs.FightingStyle.ID == id:
		return "fighting style"
	case reqs.Expertise != nil && reqs.Expertise.ID == id:
		return "expertise"
	case reqs.Subclass != nil && reqs.Subclass.ID == id:
		return "subclass"
	}

	for _, req := range reqs.AdditionalSkills {
		if req != nil && req.ID == id {
			return "skill"
		}
	}
	for _, req := range reqs.Equipment {
		if req != nil && req.ID == id {
			return "piece of equipment"
		}
	}
	for _, req := range reqs.Languages {
		if req != nil && req.ID == id {
			return "language"
		}
	}

	return fmt.Sprintf("%q", id)
}

// spellRefOptions turns the rulebook's bare spell ids into the canonical refs
// this seam trades in, refusing any the catalog cannot name.
//
// A REF IS CONSTRUCTED HERE, and that is why an unnameable option is refused
// rather than carried: refs.Spells.ByID is the catalog, and composing
// "dnd5e:spells:" + id by hand would mint a ref that cannot be wrong and
// points at nothing — the exact failure the catalog's own doc names. Dropping
// the option instead would leave a menu whose missing row is indistinguishable
// from a row that never existed, and would silently make a choice whose count
// equals its option list unanswerable.
//
// Contrast [grantedFeatureRefs], which does not validate: a granted feature
// arrives as an authored ref STRING and is carried, not built.
func spellRefOptions(options []spells.Spell) ([]string, error) {
	if len(options) == 0 {
		return nil, nil
	}

	out := make([]string, 0, len(options))
	for _, option := range options {
		ref := refs.Spells.ByID(string(option))
		if ref == nil {
			return nil, fmt.Errorf(
				"%w: spell %q is on this level's list and has no ref in the catalog", ErrLevelNotOffered, option)
		}
		out = append(out, ref.String())
	}

	return out, nil
}

// subclassRefOptions writes the subclasses the rulebook offers as canonical
// refs, e.g. "dnd5e:subclasses:champion".
//
// Composed rather than looked up, for the reason [classRef] is: refs has no
// subclass catalog to ask, and the rulebook composes the same string for the
// subclass a status records as its source. Every option came from the
// rulebook's own list, so nothing here can name a subclass it does not know.
func subclassRefOptions(options []classes.Subclass) []string {
	out := make([]string, 0, len(options))
	for _, option := range options {
		ref := core.Ref{Module: refs.Module, Type: refs.TypeSubclasses, ID: core.ID(option)}
		out = append(out, ref.String())
	}
	return out
}

// fightingStyleRefOptions writes the fighting styles the rulebook offers as
// canonical refs, e.g. "dnd5e:fighting_styles:defense".
//
// Composed rather than looked up, for the reason [subclassRefOptions] is:
// refs has no fighting style catalog to ask. Every option came from the
// rulebook's own list, so nothing here can name a style it does not know.
func fightingStyleRefOptions(options []fightingstyles.FightingStyle) []string {
	out := make([]string, 0, len(options))
	for _, option := range options {
		ref := core.Ref{Module: refs.Module, Type: refs.TypeFightingStyles, ID: core.ID(option)}
		out = append(out, ref.String())
	}
	return out
}

// grantedFeatureRefs names what a class level grants, as the canonical ref
// strings its authored rows already carry.
func grantedFeatureRefs(classID classes.Class, classLevel int) []string {
	grants := classes.GetGrantsGainedAtLevel(classID, classLevel)
	if len(grants) == 0 {
		return nil
	}

	granted := make([]string, 0, len(grants))
	for _, grant := range grants {
		for _, feature := range grant.Features {
			granted = append(granted, feature.Ref)
		}
	}
	if len(granted) == 0 {
		return nil
	}

	return granted
}
