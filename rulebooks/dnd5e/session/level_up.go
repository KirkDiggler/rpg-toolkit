// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// level_up.go is the write half of [Manager.NextLevel] and the narrowest
// write verb in the package: ONE aggregate, no world, no story.
//
// It has no writeScope and calls no commit, and that is a fact about the verb
// rather than a shortcut. A scope exists to keep an encounter, a session and a
// set of sheets consistent across one call and to hold the freeze gate; a
// level touches one sheet between runs, so there is nothing to keep consistent
// with it and no window that could be open. What it still owes the host is the
// report — [SaveReport] out on success, a *[SaveError] on failure — because S6
// is about telling a caller what landed, not about how many things did.
//
// EVERY RULE BELOW IS THE RULEBOOK'S. What a level grants, what it may ask,
// how many hit points a die and a Constitution produce, and whether the
// experience has been earned are all [character.Character.Advance]'s. This
// file loads, translates in both directions, saves, and reports.

// LevelUp takes the level this character has earned, appends it to the sheet's
// own level record, and saves the sheet.
//
// The character's class is read off the sheet rather than taken from the
// caller: multiclassing is not open (R2.4), so a class parameter here could
// hold exactly one correct value and could be got wrong with nothing to refuse
// it. The day that seam opens, this input gains the class, the way the
// rulebook's own AdvanceInput already states it.
//
// **It acts under the seat's guard** (rpg-project#542, "The seat"): the
// character's own guard while no run holds it, the run's session guard while
// one does, so a level and a verb inside the run never write the sheet over
// each other. The seat does not add a refusal: the rulebook refuses a level to
// a sheet that is [character.Character.InCombat], and that remains exactly
// this verb's in-combat refusal, no narrower and no wider.
//
// Returns ErrNilInput, ErrNoMemberID (empty character), ErrBadLevelRequest (an
// unknown hit point method, a choice the level did not ask for, a selection
// that is not a canonical spell ref, a subclass or fighting style choice that
// is not exactly one canonical ref of its kind, or anything the rulebook calls
// an invalid argument, such as a subclass or style it does not offer),
// ErrLevelNotOffered (a requirement kind this seam cannot
// translate), ErrCannotAdvance (not enough experience, in a fight, nothing to
// advance from), ErrNoCharacter / ErrBadCharacter / ErrBadRepository (loading
// the stored sheet or the seat), or ErrSaveFailed with a populated report.
func (m *Manager) LevelUp(ctx context.Context, in *LevelUpInput) (*LevelUpOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("level up: %w", ErrNilInput)
	}
	if in.Character == "" {
		return nil, fmt.Errorf("level up: %w", ErrNoMemberID)
	}

	// Before any I/O, the same "reject cheap" pattern Unpack's catalog lookup
	// and Trade's price check already keep: a method nobody offers is a shape
	// refusal, and reading a sheet to discover it would be work spent on a
	// call that was never going to land.
	method, err := advanceHitPointMethod(in.HitPointMethod)
	if err != nil {
		return nil, fmt.Errorf("level up: %w", err)
	}

	// UNDER THE SEAT'S GUARD (rpg-project#542): the character's own guard
	// while unseated, its session's while a run holds it, so a level and a
	// verb inside the run can never write the sheet over each other. The
	// refusals are the sheet's own, unchanged.
	guard, err := m.guardBySeat(ctx, in.Character)
	if err != nil {
		return nil, fmt.Errorf("level up: %w", err)
	}
	defer guard.release()

	data, err := m.sheetsFor(nil).load(ctx, "character", in.Character)
	if err != nil {
		return nil, fmt.Errorf("level up: %w", err)
	}

	// The sheet is read in its run's game, as a play verb reads it
	// ([playCharacter]): the rulebook refuses a level whose maximum hit
	// points it cannot read before and after (a growth it cannot see is
	// lost), and a held world status is readable only in the game it was
	// given in (rpg-project#2020).
	game, err := m.levelGame(ctx, guard.session)
	if err != nil {
		return nil, fmt.Errorf("level up: character %q: %w", in.Character, err)
	}
	sheet, err := playCharacter(ctx, data, game)
	if err != nil {
		return nil, fmt.Errorf("level up: character %q: %w: %v", in.Character, ErrBadCharacter, err)
	}

	submitted, err := levelChoiceData(
		sheet.NextLevelRequirements(), data.ClassID, sheet.ClassLevel(data.ClassID)+1, in.Choices)
	if err != nil {
		return nil, fmt.Errorf("level up: character %q: %w", in.Character, err)
	}

	advanced, err := sheet.Advance(ctx, &character.AdvanceInput{
		ClassID:        data.ClassID,
		HitPointMethod: method,
		Choices:        submitted,
		Roller:         &diceSeam{roller: m.dice},
	})
	if err != nil {
		return nil, fmt.Errorf("level up: character %q: %w", in.Character, translateAdvance(err))
	}

	record, err := sheet.ToData()
	if err != nil {
		return nil, fmt.Errorf("level up: character %q: %w: %v", in.Character, ErrBadCharacter, err)
	}
	if guard.session != "" && m.fenced != nil {
		// Seated under a fenced host: the level rides a fenced save of the
		// run that holds the character (checkpoint.go).
		saved, err := m.saveSeatedSheetFenced(ctx, guard.session, record)
		if err != nil {
			return nil, fmt.Errorf("level up: %w", err)
		}
		return &LevelUpOutput{Saved: saved, Gained: levelGained(data.ClassID, advanced.Gained)}, nil
	}
	report := &writeScope{}
	if err := m.sheetsFor(report).save(ctx, record); err != nil {
		return nil, fmt.Errorf("level up: %w", err)
	}

	return &LevelUpOutput{
		Saved:  SaveReport{Written: report.written},
		Gained: levelGained(data.ClassID, advanced.Gained),
	}, nil
}

// advanceHitPointMethod maps this package's method onto the rulebook's.
//
// The rulebook has a third, HitPointMethodMax, which is level 1 only and which
// it refuses for any later level. This seam does not offer it at all: an enum
// that carries a value every call rejects invites a host to wire it, and the
// refusal is cheaper and clearer one layer up, before a sheet has been read.
func advanceHitPointMethod(method LevelUpHitPointMethod) (character.HitPointMethod, error) {
	switch method {
	case HitPointsRolled:
		return character.HitPointMethodRolled, nil
	case HitPointsAverage:
		return character.HitPointMethodAverage, nil
	default:
		return "", fmt.Errorf(
			"%w: hit point method %q is not one this verb offers (%q or %q)",
			ErrBadLevelRequest, method, HitPointsRolled, HitPointsAverage)
	}
}

// levelChoiceData translates the host's submissions into the rulebook's
// choice vocabulary, using the KIND EACH REQUIREMENT CARRIES.
//
// The client never sends a category, which is the point: it names a choice and
// its selections, and what kind of question that id was is read back off the
// level's own row. A client that could name the category could name the wrong
// one, and a level whose question changed kind would need every client to
// change with it.
//
// The row is projected through [levelChoicesOf], the same function
// [Manager.NextLevel] returns, so a submission is measured against exactly
// what the read offered — including its refusal of a kind this seam cannot
// translate, which therefore fires on the write too even for a caller that
// never read.
//
// A [LevelChoiceSubclass] submission becomes a SubclassSelection
// ([selectedSubclass]), a [LevelChoiceFightingStyle] submission a
// FightingStyleSelection ([selectedFightingStyle]); every other kind becomes a
// SpellSelection ([selectedSpells]).
func levelChoiceData(
	required *choices.Requirements, classID classes.Class, classLevel int,
	submissions []LevelChoiceSubmission,
) ([]choices.ChoiceData, error) {
	asked, err := levelChoicesOf(required, classID, classLevel)
	if err != nil {
		return nil, err
	}

	if len(submissions) == 0 {
		// Not an error here. A level that asks nothing takes nothing, and a
		// level that asks something and got nothing is the rulebook's refusal
		// to make — it is the one that knows a count was unmet.
		return nil, nil
	}

	byID := make(map[string]LevelChoice, len(asked))
	for _, choice := range asked {
		byID[choice.ID] = choice
	}

	translated := make([]choices.ChoiceData, 0, len(submissions))
	for _, submission := range submissions {
		choice, ok := byID[submission.ChoiceID]
		if !ok {
			return nil, fmt.Errorf(
				"%w: this level did not ask for choice %q", ErrBadLevelRequest, submission.ChoiceID)
		}

		category, err := choiceCategoryOf(choice.Kind)
		if err != nil {
			return nil, err
		}

		data := choices.ChoiceData{
			Category: category,
			Source:   shared.SourceClass,
			ChoiceID: choices.ChoiceID(submission.ChoiceID),
		}
		switch choice.Kind {
		case LevelChoiceSubclass:
			subclass, err := selectedSubclass(submission)
			if err != nil {
				return nil, err
			}
			data.SubclassSelection = &subclass
		case LevelChoiceFightingStyle:
			style, err := selectedFightingStyle(submission)
			if err != nil {
				return nil, err
			}
			data.FightingStyleSelection = &style
		default:
			selected, err := selectedSpells(submission)
			if err != nil {
				return nil, err
			}
			data.SpellSelection = selected
		}

		translated = append(translated, data)
	}

	return translated, nil
}

// choiceCategoryOf maps a projected kind onto the rulebook's category.
//
// The default arm is unreachable through [levelChoicesOf], which mints only
// the kinds below — and it is here for the day it mints another: a new
// kind whose translation nobody wrote is refused rather than silently sent
// down as a spell selection.
func choiceCategoryOf(kind LevelChoiceKind) (shared.ChoiceCategory, error) {
	switch kind {
	case LevelChoiceCantrip:
		return shared.ChoiceCantrips, nil
	case LevelChoiceSpell:
		return shared.ChoiceSpells, nil
	case LevelChoiceSubclass:
		return shared.ChoiceSubclass, nil
	case LevelChoiceFightingStyle:
		return shared.ChoiceFightingStyle, nil
	default:
		return "", fmt.Errorf(
			"%w: choices of kind %q cannot be submitted through this seam yet", ErrLevelNotOffered, kind)
	}
}

// selectedSpells reads a submission's canonical refs back as the bare spell ids
// the rulebook's choice vocabulary uses.
//
// The rulebook refuses an unknown spell too, and this refuses it FIRST on
// purpose: by the time Advance sees a selection it has already been folded
// into a category and a choice id, and the message that comes back names the
// validation that failed rather than the string the host actually sent.
func selectedSpells(submission LevelChoiceSubmission) ([]spells.Spell, error) {
	if len(submission.Selections) == 0 {
		return nil, nil
	}

	selected := make([]spells.Spell, 0, len(submission.Selections))
	for _, selection := range submission.Selections {
		parsed, err := core.ParseString(selection)
		if err != nil {
			return nil, fmt.Errorf(
				"%w: choice %q selected %q, which is not a ref: %v",
				ErrBadLevelRequest, submission.ChoiceID, selection, err)
		}
		if parsed.Module != refs.Module || parsed.Type != refs.TypeSpells {
			return nil, fmt.Errorf(
				"%w: choice %q selected %q, which does not name a spell",
				ErrBadLevelRequest, submission.ChoiceID, selection)
		}
		if refs.Spells.ByID(string(parsed.ID)) == nil {
			return nil, fmt.Errorf(
				"%w: choice %q selected %q, which names no spell this build carries",
				ErrBadLevelRequest, submission.ChoiceID, selection)
		}
		selected = append(selected, spells.Spell(parsed.ID))
	}

	return selected, nil
}

// selectedSubclass reads a subclass submission's one canonical ref back as the
// bare subclass id the rulebook's choice vocabulary uses.
//
// It checks the SHAPE only — exactly one selection, a ref, of type
// [refs.TypeSubclasses] — and leaves whether that subclass is on offer to
// [character.Character.Advance], which holds the choice to its own narrowed
// list and refuses anything else as an invalid argument. Checking the list here
// too would put a second copy of the rulebook's offer in the seam.
//
// Returns ErrBadLevelRequest for no selection or more than one, a selection
// that is not a ref, or a ref that does not name a subclass.
func selectedSubclass(submission LevelChoiceSubmission) (classes.Subclass, error) {
	id, err := selectedOneRef(submission, refs.TypeSubclasses, "subclass")
	return classes.Subclass(id), err
}

// selectedFightingStyle reads a fighting style submission's one canonical ref
// back as the bare style id the rulebook's choice vocabulary uses.
//
// It checks the SHAPE only — exactly one selection, a ref, of type
// [refs.TypeFightingStyles] — and leaves whether that style is on offer to
// [character.Character.Advance], which refuses a style its row does not list
// as an invalid argument. The seam keeps no copy of the offer.
//
// Returns ErrBadLevelRequest for no selection or more than one, a selection
// that is not a ref, or a ref that does not name a fighting style.
func selectedFightingStyle(submission LevelChoiceSubmission) (fightingstyles.FightingStyle, error) {
	id, err := selectedOneRef(submission, refs.TypeFightingStyles, "fighting style")
	return fightingstyles.FightingStyle(id), err
}

// selectedOneRef is the shape check a one-pick choice shares: exactly one
// selection, a ref, in this module and of type want. noun names the kind in
// the refusal. It returns the ref's bare id, or "" with ErrBadLevelRequest.
func selectedOneRef(submission LevelChoiceSubmission, want core.Type, noun string) (core.ID, error) {
	if len(submission.Selections) != 1 {
		return "", fmt.Errorf(
			"%w: choice %q selects one %s and %d were sent",
			ErrBadLevelRequest, submission.ChoiceID, noun, len(submission.Selections))
	}

	selection := submission.Selections[0]
	parsed, err := core.ParseString(selection)
	if err != nil {
		return "", fmt.Errorf(
			"%w: choice %q selected %q, which is not a ref: %v",
			ErrBadLevelRequest, submission.ChoiceID, selection, err)
	}
	if parsed.Module != refs.Module || parsed.Type != want {
		return "", fmt.Errorf(
			"%w: choice %q selected %q, which does not name a %s",
			ErrBadLevelRequest, submission.ChoiceID, selection, noun)
	}

	return parsed.ID, nil
}

// translateAdvance maps the rulebook's coded refusals onto this package's own
// sentinels.
//
// The same argument translateResolution makes for the composition's sentinels,
// one module over: a host matching on rpgerr codes would be coupled to a
// package this seam exists to keep replaceable (S2). The rulebook's own words
// ride along as TEXT — "%v", never "%w" — so the refusal a player reads still
// names the spell or the experience total, while the only thing a host can
// branch on is this package's vocabulary.
//
// An error with no code this switch knows passes through UNCHANGED, for the
// reason translateResolution's default arm does: a failing host Roller reaches
// the hit point roll and comes back out through here, and flattening the
// host's own error to protect it from us would break its matching on it.
func translateAdvance(err error) error {
	switch rpgerr.GetCode(err) {
	case rpgerr.CodeInvalidArgument:
		// The request was wrong: a choice nobody asked for, a count unmet, a
		// spell already known, a hit point method for level 1 only.
		return fmt.Errorf("%w: %v", ErrBadLevelRequest, err)
	case rpgerr.CodePrerequisiteNotMet, rpgerr.CodeTimingRestriction,
		rpgerr.CodeNotAllowed, rpgerr.CodeInvalidState:
		// The request was fine and the answer is no. Each of these clears on
		// its own, which is why they are one sentinel and not four.
		//
		// Which of the four this verb can actually produce today, since a
		// reviewer asked rather than assuming (and the answer is not "all"):
		//
		//   PrerequisiteNotMet  LIVE — the experience is not earned yet.
		//   TimingRestriction   LIVE — the sheet holds a live action economy.
		//                       The headline caveat of this verb, pinned by
		//                       TestASheetInAFightIsRefusedAsATimingRestriction.
		//   InvalidState        LIVE — a stored sheet with no level record to
		//                       advance from.
		//   NotAllowed          NOT REACHABLE THROUGH THIS VERB, two ways over.
		//                       The rulebook raises it for a level taken in
		//                       another class, and this verb reads the class
		//                       off the sheet it just loaded, so the mismatch
		//                       cannot arise — until LevelUpInput gains a
		//                       class, which is the stated multiclassing plan
		//                       and one line away. It also raises it for a
		//                       requirement this build has no content to
		//                       answer, which levelChoicesOf now refuses
		//                       earlier and with its own message (see #1795).
		//
		// The arm stays for both: one is a seam whose opening is planned, and
		// the other is a rule this package is deliberately holding early and
		// intends to hand back.
		return fmt.Errorf("%w: %v", ErrCannotAdvance, err)
	default:
		return err
	}
}

// levelGained projects the rulebook's account of a level into this package's.
//
// The class is passed in rather than read off the account: GainedAtLevel says
// what a level added and not which class it went into, and a host that wrote
// without reading first has nothing else to learn it from.
func levelGained(classID classes.Class, gained character.GainedAtLevel) LevelGained {
	out := LevelGained{
		CharacterLevel:   gained.CharacterLevel,
		ClassLevel:       gained.ClassLevel,
		HitPointGain:     gained.HitPointGain,
		ProficiencyBonus: gained.ProficiencyBonus,
		Class:            classRef(classID),
		ClassName:        classes.Name(classID),
	}

	if len(gained.Features) > 0 {
		out.Features = make([]string, 0, len(gained.Features))
		for _, feature := range gained.Features {
			out.Features = append(out.Features, feature.String())
		}
	}

	if len(gained.Resources) > 0 {
		out.Resources = make([]ResourceMaximumChange, 0, len(gained.Resources))
		for _, change := range gained.Resources {
			out.Resources = append(out.Resources, ResourceMaximumChange{
				Key:  string(change.Key),
				Name: resourceDisplayName(change.Key),
				From: change.From,
				To:   change.To,
			})
		}
	}

	return out
}

// resourceDisplayName names a pool, falling back to its own key.
//
// A pool the rulebook's display table has never heard of still ships, named by
// its key. Dropping it would be the worse answer: a level that moved a
// maximum and reported nothing reads exactly like a level that moved nothing.
func resourceDisplayName(key coreResources.ResourceKey) string {
	if name, ok := resources.DisplayName(key); ok {
		return name
	}
	return string(key)
}

// levelGame is the game a level is taken in: the run's that seats the
// character, by the lookup [Manager.WorldOf] makes (the seat names the run,
// the run names its world). A character with no seat, or whose seat names a
// run that is gone, has no world, and its game is the rulebook's alone: a
// held world status then reads inert ("gone") rather than failing the read.
// Errors: the session repository's and [Manager.statusesGame]'s.
func (m *Manager) levelGame(ctx context.Context, seat string) (*status.Game, error) {
	if seat == "" {
		return m.statusesGame(ctx, nil)
	}
	data, err := m.loadSessionData(ctx, seat)
	if errors.Is(err, ErrNoSession) {
		return m.statusesGame(ctx, nil)
	}
	if err != nil {
		return nil, err
	}
	return m.statusesGame(ctx, data)
}
