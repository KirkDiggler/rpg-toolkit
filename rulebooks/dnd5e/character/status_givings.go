// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// opportunityAttack is the reaction every combatant holds from creation: the
// one entry of the old conditions.FreeReactions.
//
// TODO(statuses-are-data C0): status.FreeReactions() when it lands.
const opportunityAttack = "opportunity_attack"

// rulebookGame is a game over the rulebook's statuses alone, which is all a
// creature is created holding: a site's statuses are given in play.
//
// TODO(statuses-are-data C0): status.RulebookGame() when it lands.
func rulebookGame() (*status.Game, error) {
	return status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
}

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
	game, err := rulebookGame()
	if err != nil {
		return nil, rpgerr.Wrap(err, "build the rulebook's statuses")
	}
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

// clericUses is how many uses a cleric's Warding Flare or Wrath of the Storm
// holds: the Wisdom modifier, at least one — the number the sheet's own pool
// is sized by today.
func clericUses(scores shared.AbilityScores) int {
	return max(1, scores.Modifier(abilities.WIS))
}

// compileStatuses is what a new character holds: its class's level-1 grant
// statuses, the status of its chosen fighting style, its domain's reaction
// with its uses, and the opportunity attack every combatant holds. scores are
// the character's final ability scores. During the statuses wave the
// character is also given the matching conditions ([Draft.compileConditions]);
// those go when the readers flip.
func (d *Draft) compileStatuses(scores shared.AbilityScores) ([]status.Data, error) {
	givings := make([]classes.StatusRef, 0)
	for _, grant := range classes.GetGrantsForLevel(d.class, 1) {
		givings = append(givings, grant.Statuses...)
	}

	if style := d.GetFightingStyleSelection(); style != nil {
		id, ok := fightingstyles.StatusID(*style)
		if !ok {
			return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "unknown fighting style: %s", *style)
		}
		givings = append(givings, classes.StatusRef{ID: id})
	}

	if d.class == classes.Cleric {
		switch d.subclass {
		case classes.LightDomain:
			givings = append(givings, classes.StatusRef{
				ID: refs.Features.WardingFlare().ID, With: map[string]any{status.NumberUses: clericUses(scores)},
			})
		case classes.TempestDomain:
			// No save DC: Wrath reads its holder's own from the event.
			givings = append(givings, classes.StatusRef{
				ID: refs.Features.WrathOfTheStorm().ID, With: map[string]any{status.NumberUses: clericUses(scores)},
			})
		}
	}

	givings = append(givings, classes.StatusRef{ID: opportunityAttack})

	given, err := giveStatuses(givings)
	if err != nil {
		return nil, err
	}
	return withoutHeld(nil, given), nil
}

// holdsStatus reports whether the character holds a status with this id.
//
// TODO(statuses-are-data C0): status.Find when it lands.
func (c *Character) holdsStatus(id string) bool {
	for _, d := range c.statuses {
		if d.ID == id {
			return true
		}
	}
	return false
}
