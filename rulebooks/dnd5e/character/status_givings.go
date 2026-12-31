// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// giveStatuses gives each StatusRef from the rulebook's statuses, in order,
// and returns them as they are saved. A giving the rulebook refuses — no such
// status, a hole left empty, a pool with nothing to size it — fails, naming
// the id: a wrong giving is a bug in the giver and is caught at creation, not
// at the first verb. Each With is copied, so the saved status never shares a
// map with the grant table it came from.
func giveStatuses(givings []classes.StatusRef) ([]status.Data, error) {
	if len(givings) == 0 {
		return nil, nil
	}
	// A creature is created holding rulebook statuses only: a site's are
	// given in play.
	game := status.RulebookGame()
	out := make([]status.Data, 0, len(givings))
	for _, giving := range givings {
		given, err := game.Give(&status.GiveInput{ID: giving.ID, With: maps.Clone(giving.With)})
		if err != nil {
			return nil, rpgerr.Wrapf(err, "give status %q", giving.ID)
		}
		data, err := status.ToData(given.Status)
		if err != nil {
			return nil, rpgerr.Wrapf(err, "save status %q", giving.ID)
		}
		out = append(out, data)
	}
	return out, nil
}

// givenFrom is giving recording that it came from from ([status.FromHole]),
// its With copied so the grant table is never written to.
func givenFrom(giving classes.StatusRef, from *core.Ref) classes.StatusRef {
	with := maps.Clone(giving.With)
	if with == nil {
		with = map[string]any{}
	}
	with[status.FromHole] = status.OriginOfRef(from).String()
	return classes.StatusRef{ID: giving.ID, With: with}
}

// raceSenses is the givings of the senses race's and subrace's traits list,
// each with its feet ([races.Trait.Feet]), recording the race it came from.
func raceSenses(race races.Race, subrace races.Subrace) []classes.StatusRef {
	data := races.GetData(race)
	if data == nil {
		return nil
	}
	traits := data.Traits
	if sub := races.GetSubraceData(race, subrace); sub != nil {
		traits = append(slices.Clone(traits), sub.Traits...)
	}
	from := &core.Ref{Module: refs.Module, Type: refs.TypeRaces, ID: core.ID(race)}
	var out []classes.StatusRef
	for _, trait := range traits {
		if trait.Feet > 0 {
			out = append(out, givenFrom(classes.StatusRef{ID: trait.ID, With: map[string]any{status.NumberFeet: trait.Feet}}, from))
		}
	}
	return out
}

// classRef is class's ref, what its grants' statuses came from.
func classRef(class classes.Class) *core.Ref {
	return &core.Ref{Module: refs.Module, Type: refs.TypeClasses, ID: core.ID(class)}
}

// subclassRef is sub's ref, what its grants' statuses came from: a
// Champion's improved_critical records the Champion, not the fighter.
func subclassRef(sub classes.Subclass) *core.Ref {
	return &core.Ref{Module: refs.Module, Type: refs.TypeSubclasses, ID: core.ID(sub)}
}

// withoutHeld is more with every status whose id held already holds, or that
// appears earlier in more, left out. Every status a class or a choice grants
// is held once and never taken a second time (the rulebook's Again is Ignore
// for each), so a second grant of one is no change rather than a second
// holding.
func withoutHeld(held, more []status.Data) []status.Data {
	seen := make(map[string]bool, len(held)+len(more))
	for _, d := range held {
		seen[d.ID] = true
	}
	out := make([]status.Data, 0, len(more))
	for _, d := range more {
		if seen[d.ID] {
			continue
		}
		seen[d.ID] = true
		out = append(out, d)
	}
	return out
}

// StatusesAtLevelInput names a character by what decides the statuses it
// holds: its class, its level in that class, its subclass (a cleric's domain
// gives its reaction), its fighting style if it chose one, and its final
// ability scores.
type StatusesAtLevelInput struct {
	// Class is the character's class. Required.
	Class classes.Class
	// Level is its level in Class, 1 through 20.
	Level int
	// Subclass is its subclass, or empty. It gives what its rows
	// ([classes.GetSubclassGrants]) give at each level, from level 1 (a
	// Draconic sorcerer's draconic_resilience) to a Champion's
	// improved_critical at 3; a cleric's domain also gives its reaction at
	// creation.
	Subclass classes.Subclass
	// FightingStyle is its chosen fighting style, or nil. It is given at the
	// class level whose requirement row asks for a style: a fighter's 1, a
	// paladin's 2.
	FightingStyle *fightingstyles.FightingStyle
	// Scores are its final ability scores. No status given here reads them:
	// a domain reaction's uses, which they sized, are a pool the domain's
	// row brings the sheet (classes.GetPoolsForClassAndSubclass).
	Scores shared.AbilityScores
	// Race and Subrace are its race and subrace, or empty: the senses
	// their traits list ([races.Trait.Feet]) are statuses it is born
	// holding (a dwarf's darkvision).
	Race    races.Race
	Subrace races.Subrace
}

// StatusesAtLevelOutput is what such a character holds, as it is saved.
type StatusesAtLevelOutput struct {
	// Statuses are held in the order they are given: creation's, then each
	// level's from 2 up.
	Statuses []status.Data
}

// StatusesAtLevel is what a character of in's class, subclass, style and
// scores holds at in.Level, made the way the rules make it: what creation
// gives at level 1 (its class's level-1 grant statuses, the chosen fighting
// style's status when the class asks for its style at level 1, a Light or
// Tempest cleric's reaction, its subclass's level 1 row statuses (a Draconic
// sorcerer's draconic_resilience), and what every combatant holds,
// [status.FreeReactions]), then what each level from 2 up gives
// ([Character.Advance]'s statuses: its class's grants, then the chosen
// fighting style's status at the level the class's requirements ask for it,
// a paladin's 2, then its subclass's, [classes.GetSubclassGrantsGainedAtLevel]),
// each held once. A style is given at the level its class's requirement rows
// ask for it and at no other: a style named for a class that never asks for
// one is given at no level. Creation
// calls it at level 1, so a host's fixture and a created sheet cannot say
// different things. It needs no event bus and changes nothing.
//
// Errors: a nil input or a level outside 1..20 (CodeInvalidArgument), an
// unknown fighting style, and a giving the rulebook refuses (a bug in the
// grant table, named by its id).
func StatusesAtLevel(in *StatusesAtLevelInput) (*StatusesAtLevelOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "no character to say the statuses of")
	}
	if in.Level < 1 || in.Level > 20 {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "level %d is not 1 through 20", in.Level)
	}
	if in.FightingStyle != nil {
		// An unknown style is refused whatever the level, also one below the
		// level the class asks for its style.
		if _, err := fightingStyleGiving(*in.FightingStyle, in.Class); err != nil {
			return nil, err
		}
	}
	held, err := bornHolding(in)
	if err != nil {
		return nil, err
	}
	for level := 2; level <= in.Level; level++ {
		gained, err := statusesGained(held, classes.GetGrantsGainedAtLevel(in.Class, level), in.Class)
		if err != nil {
			return nil, err
		}
		held = append(held, gained...)

		if in.FightingStyle != nil && styleAskedAt(in.Class, level) {
			giving, err := fightingStyleGiving(*in.FightingStyle, in.Class)
			if err != nil {
				return nil, err
			}
			styled, err := giveStatuses([]classes.StatusRef{giving})
			if err != nil {
				return nil, err
			}
			held = append(held, withoutHeld(held, styled)...)
		}

		subGrants := classes.GetSubclassGrantsGainedAtLevel(in.Subclass, level)
		if len(subGrants) == 0 {
			continue
		}
		gained, err = statusesGainedFrom(held, subGrants, subclassRef(in.Subclass))
		if err != nil {
			return nil, err
		}
		held = append(held, gained...)
	}
	return &StatusesAtLevelOutput{Statuses: held}, nil
}

// bornHolding is what a new character holds at level 1: its class's level-1
// grant statuses, the status of its chosen fighting style when its class asks
// for the style at level 1 ([fightingStyleGiving]), its domain's
// reaction (given with nothing: its uses are the sheet's pool, which the
// domain's row brings), its subclass's level 1 row statuses, the senses its
// race lists, and what every combatant holds. Each records what
// it came from ([status.FromHole]): a grant's and a fighting style's, the
// class (a style has no ref of its own; the class is what offers it); a
// domain's reaction, its feature; a subclass row's, the subclass. The free reactions record nothing: no
// thing gives them, every combatant holds them.
func bornHolding(in *StatusesAtLevelInput) ([]status.Data, error) {
	givings := make([]classes.StatusRef, 0)
	class := classRef(in.Class)
	for _, grant := range classes.GetGrantsForLevel(in.Class, 1) {
		for _, giving := range grant.Statuses {
			givings = append(givings, givenFrom(giving, class))
		}
	}

	if in.FightingStyle != nil && styleAskedAt(in.Class, 1) {
		giving, err := fightingStyleGiving(*in.FightingStyle, in.Class)
		if err != nil {
			return nil, err
		}
		givings = append(givings, giving)
	}

	if in.Class == classes.Cleric {
		switch in.Subclass {
		case classes.LightDomain:
			givings = append(givings, givenFrom(classes.StatusRef{
				ID: refs.Features.WardingFlare().ID,
			}, refs.Features.WardingFlare()))
		case classes.TempestDomain:
			// No save DC: Wrath reads its holder's own from the event.
			givings = append(givings, givenFrom(classes.StatusRef{
				ID: refs.Features.WrathOfTheStorm().ID,
			}, refs.Features.WrathOfTheStorm()))
		}
	}

	// A level 1 subclass row's statuses, recorded from the subclass (the
	// Draconic Bloodline's draconic_resilience). The cleric domains' level 1
	// rows carry pools only; their reactions are given above.
	sub := subclassRef(in.Subclass)
	for _, grant := range classes.GetSubclassGrantsGainedAtLevel(in.Subclass, 1) {
		for _, giving := range grant.Statuses {
			givings = append(givings, givenFrom(giving, sub))
		}
	}

	givings = append(givings, raceSenses(in.Race, in.Subrace)...)

	for _, free := range status.FreeReactions() {
		givings = append(givings, classes.StatusRef{ID: free.ID, With: free.With})
	}

	given, err := giveStatuses(givings)
	if err != nil {
		return nil, err
	}
	return withoutHeld(nil, given), nil
}

// fightingStyleGiving is the status a chosen fighting style gives a
// character of class: the style's status, recording the class as what it
// came from (a style has no ref of its own; the class is what offers it).
// Creation and [Character.Advance] both give a style through it. It fails
// on a style [fightingstyles.StatusID] does not name.
func fightingStyleGiving(style fightingstyles.FightingStyle, class classes.Class) (classes.StatusRef, error) {
	id, ok := fightingstyles.StatusID(style)
	if !ok {
		return classes.StatusRef{}, rpgerr.Newf(rpgerr.CodeInvalidArgument, "unknown fighting style: %s", style)
	}
	return givenFrom(classes.StatusRef{ID: id}, classRef(class)), nil
}

// styleAskedAt reports whether class's requirement row at classLevel asks
// for a fighting style: the level its style is given at, read from the
// requirements ([choices.GetClassRequirementsGainedAtLevel]).
func styleAskedAt(class classes.Class, classLevel int) bool {
	return choices.GetClassRequirementsGainedAtLevel(class, classLevel).FightingStyle != nil
}

// statusesGained gives the statuses grants of class name, from the
// rulebook's statuses, each recording the class it came from, leaving out
// any held already holds. It fails on bad content and changes nothing.
func statusesGained(held []status.Data, grants []classes.Grant, class classes.Class) ([]status.Data, error) {
	return statusesGainedFrom(held, grants, classRef(class))
}

// statusesGainedFrom gives the statuses grants name, from the rulebook's
// statuses, each recording from as what it came from (a class's ref or a
// subclass's), leaving out any held already holds. It fails on bad content
// and changes nothing.
func statusesGainedFrom(held []status.Data, grants []classes.Grant, from *core.Ref) ([]status.Data, error) {
	givings := make([]classes.StatusRef, 0)
	for _, grant := range grants {
		for _, giving := range grant.Statuses {
			givings = append(givings, givenFrom(giving, from))
		}
	}
	given, err := giveStatuses(givings)
	if err != nil {
		return nil, err
	}
	return withoutHeld(held, given), nil
}

// compileStatuses is what a new character holds: [StatusesAtLevel] at level
// 1. scores are the character's final ability scores. It gives no
// condition: a character is created holding statuses only.
func (d *Draft) compileStatuses(scores shared.AbilityScores) ([]status.Data, error) {
	out, err := StatusesAtLevel(&StatusesAtLevelInput{
		Class: d.class, Level: 1, Subclass: d.subclass,
		FightingStyle: d.GetFightingStyleSelection(), Scores: scores,
		Race: d.race, Subrace: d.subrace,
	})
	if err != nil {
		return nil, err
	}
	return out.Statuses, nil
}
