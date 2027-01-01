// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// song is rest_song as the bard "bard-1" gives it, with die, saved.
func song(t *testing.T, die string) status.Data {
	t.Helper()
	given, err := status.RulebookGame().Give(&status.GiveInput{ID: status.RestSongID,
		With: map[string]any{"die": die, status.GiverHole: "bard-1"}})
	require.NoError(t, err)
	given.Status.Link = "song_of_rest"
	data, err := status.ToData(given.Status)
	require.NoError(t, err)
	return data
}

// lineNamed is the calculation's one component named name.
func lineNamed(t *testing.T, calc *dnd5eEvents.RollCalculation, name string) dnd5eEvents.RollComponent {
	t.Helper()
	var found []dnd5eEvents.RollComponent
	for _, c := range calc.Components {
		if c.Source.Name == name {
			found = append(found, c)
		}
	}
	require.Len(t, found, 1, "one line named %q", name)
	return found[0]
}

// A rester holding the song who spends hit dice heals the song's die once
// more: its own line, named Song of Rest, sourced to the bard, the song's
// ref on it. Two dice spent roll the song once.
func TestSpentHitDiceHealTheSongOnce(t *testing.T) {
	char := restFighter(t)
	char.statuses = append(char.statuses, song(t, "1d6"))
	roller := &mockHitDiceRoller{rolls: []int{3, 8, 4}}

	out, err := char.ShortRest(context.Background(), &ShortRestInput{HitDice: 2, Roller: roller})
	require.NoError(t, err)

	require.Equal(t, 19, out.Requested, "3 + 8 + 2*2 + the song's 4")
	line := lineNamed(t, out.Healing, "Song of Rest")
	require.Equal(t, "bard-1", line.Source.SourceID, "sourced to the bard who sang")
	require.Equal(t, status.RefOf(status.RestSongID), line.Source.Ref)
	require.NotNil(t, line.Dice)
	require.Equal(t, "1d6", line.Dice.Notation)
	require.Equal(t, 6, line.Dice.DieSize)
	require.Equal(t, []int{4}, line.Dice.FinalRolls)
	require.Equal(t, 4, line.Dice.Subtotal)
	require.NoError(t, dnd5eEvents.ValidateRollCalculation(out.Healing))
}

// With no hit die spent the song heals nothing: the question is asked only
// when dice are rolled.
func TestNoHitDieSpentHealsNoSong(t *testing.T) {
	char := restFighter(t)
	char.statuses = append(char.statuses, song(t, "1d6"))
	roller := &mockHitDiceRoller{rolls: []int{6}}

	out, err := char.ShortRest(context.Background(), &ShortRestInput{Roller: roller})
	require.NoError(t, err)
	require.Nil(t, out.Healing)
	require.Zero(t, out.Requested)
	require.Zero(t, roller.calls)
}

// periaptGame is a game with a Periapt of Wound Closure written as data
// (a scale of 2 on hit_dice) beside the rulebook's statuses; it is a
// fixture, not shipped.
func periaptGame(t *testing.T) (*status.Game, status.Data) {
	t.Helper()
	periapt := status.Status{Name: "periapt", Title: "Periapt of Wound Closure", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "doubles", On: []effects.Subject{status.HitDice},
			Do: []status.Do{status.Scale{Num: 2, Den: 1}}}}}
	g, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), periapt)})
	require.NoError(t, err)
	given, err := g.Give(&status.GiveInput{ID: "periapt"})
	require.NoError(t, err)
	data, err := status.ToData(given.Status)
	require.NoError(t, err)
	return g, data
}

// A doubling joins the calculation as its own line, after every addition,
// the song's die included: (3 + 8 + 4 + 4) doubled is 38.
func TestADoublingDoublesTheWholeHealingAsItsOwnLine(t *testing.T) {
	char := restFighter(t)
	g, periapt := periaptGame(t)
	char.ReadStatusesIn(g)
	char.statuses = append(char.statuses, song(t, "1d6"), periapt)
	roller := &mockHitDiceRoller{rolls: []int{3, 8, 4}}

	out, err := char.ShortRest(context.Background(), &ShortRestInput{HitDice: 2, Roller: roller})
	require.NoError(t, err)

	require.Equal(t, 38, out.Requested)
	line := lineNamed(t, out.Healing, "Periapt of Wound Closure")
	require.NotNil(t, line.Modifier)
	require.Equal(t, 19, *line.Modifier, "the doubling adds what was there again")
	require.Equal(t, status.RefOf("periapt"), line.Source.Ref)
	require.Equal(t, char.GetID(), line.Source.SourceID, "given by nobody, it is the rester's own")
	require.NoError(t, dnd5eEvents.ValidateRollCalculation(out.Healing))
}

// A held status the sheet cannot read refuses the rest before anything
// moves: no die is rolled, none is spent.
func TestAnUnreadableSongRefusesTheRest(t *testing.T) {
	char := restFighter(t)
	char.statuses = append(char.statuses, status.Data{ID: "not_a_status"})
	roller := &mockHitDiceRoller{rolls: []int{3, 8}}

	_, err := char.ShortRest(context.Background(), &ShortRestInput{HitDice: 2, Roller: roller})
	require.ErrorIs(t, err, status.ErrNotInGame)
	require.Equal(t, 2, heldPool(char, "hit_dice").Have, "nothing spent")
}

// A flat amount on hit_dice (a fixture, not shipped) joins the calculation
// once, as its own line: 3 + 8 + 2*2 + 2.
func TestAFlatAmountJoinsTheHealingOnce(t *testing.T) {
	hearty := status.Status{Name: "hearty", Title: "Hearty", Again: effects.Ignore,
		Effects: []status.Effect{{Name: "adds", On: []effects.Subject{status.HitDice},
			Do: []status.Do{status.Bonus{Amount: 2}}}}}
	g, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), hearty)})
	require.NoError(t, err)
	given, err := g.Give(&status.GiveInput{ID: "hearty"})
	require.NoError(t, err)
	data, err := status.ToData(given.Status)
	require.NoError(t, err)
	char := restFighter(t)
	char.ReadStatusesIn(g)
	char.statuses = append(char.statuses, data)

	out, err := char.ShortRest(context.Background(), &ShortRestInput{HitDice: 2, Roller: &mockHitDiceRoller{rolls: []int{3, 8}}})
	require.NoError(t, err)
	require.Equal(t, 17, out.Requested)
	line := lineNamed(t, out.Healing, "Hearty")
	require.NotNil(t, line.Modifier)
	require.Equal(t, 2, *line.Modifier)
}
