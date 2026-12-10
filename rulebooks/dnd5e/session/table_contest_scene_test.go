// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE CONTEST SCENE (rpg-project#1647, S19e). The table must not learn the
// contest, so every name and number here is a PLACEHOLDER OF OURS, written the
// way an author would write the game: the pot is called "kitty", the first bar
// is 12 and rises by 1 each round, the move is "drink" and asks a constitution
// save, and the status a failed save asks for is "drunk", a site status that a
// line of the site (the-gifts: drink-me) also gives. None is the operator's.
const (
	contestMove   = "drink"  // (placeholder)
	contestStatus = "drunk"  // (placeholder) declared by the site
	contestBarAt  = 12       // (placeholder)
	contestPot    = "kitty"  // (placeholder)
	contestBar    = "dc"     // (placeholder)
	contestDrinks = "drinks" // (placeholder)
)

// contestRules is the contest as an author writes it. Every call is a fresh copy.
// contestRulesWith is the contest giving the status named, and, when stopAtOne,
// ending a round the moment one seat is left (the survivor wins without a final
// drink); without it everyone still in drinks the round out.
func contestRulesWith(status string, stopAtOne bool) *tableplay.GameRules {
	rules := &tableplay.GameRules{
		Play: game.Definition{
			ID:   "drinking-contest",
			Name: "The drinking contest (placeholder)",
			Steps: []game.Step{
				{Word: game.StepOpen, Cost: "stake", Into: contestPot},
				{
					Word:  game.StepRepeat,
					Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
					Raise: []game.Raise{{Score: contestBar, Amount: 1}},
					Steps: []game.Step{{Word: game.StepRound, Moves: []string{contestMove}}},
				},
				{Word: game.StepSettle, From: contestPot},
			},
			Moves: []game.Move{
				{Name: contestMove, OnTurn: true, Ask: &game.Request{Kind: tableplay.KindSavingThrow, Body: []byte(`{"ability":"constitution"}`)}, Sets: contestDrinks, OutBelow: contestBar},
			},
			Scores: []game.Score{
				{Name: contestPot},
				{Name: contestBar, PerHand: true, Start: contestBarAt},
				{Name: contestDrinks, PerPlayer: true, PerHand: true},
			},
			Winner: game.WinHighest,
			Tie:    game.TieSplit,
			On:     []game.Effect{failEffect(status)},
		},
	}
	if stopAtOne {
		rules.Play.Steps[1].Steps[0].Until = []game.Test{{Kind: game.TestPlayersLeft, N: 1}}
	}

	return rules
}

// drunkStatus is the site's declared status and the line that gives it, spliced
// into the table site: the table gives the status the site declares, never one
// of its own.
var drunkStatus = []string{
	"games:\n  ladys-favor:", `statuses:
  drunk:
    name: Drunk
    changes:
      - disadvantage: attacks
    maintenance: [ { ends_on: rest } ]
    again: ignored
games:
  ladys-favor:`,
	"      - id: hand-key\n", `      - id: drink-me
        say: Pour me a drink.
        success:
          - say: There you go.
            apply_status: { status: drunk, to: speaker }
      - id: hand-key
`,
}

// markStatus is a status that is only a name and an end (placeholder): the mark.
const markStatus = "tipsy" // (placeholder)

// tipsyStatus is the site with the mark declared and a line that gives it.
var tipsyStatus = []string{
	"games:\n  ladys-favor:", `statuses:
  tipsy:
    name: Tipsy
    maintenance: [ { ends_on: rest } ]
games:
  ladys-favor:`,
	"      - id: hand-key\n", `      - id: drink-me
        say: Pour me a drink.
        success:
          - say: There you go.
            apply_status: { status: tipsy, to: speaker }
      - id: hand-key
`,
}

// newContestScene is the table site with the contest played at its first table:
// alice and bob sit (carol, who stands by the table and sits nowhere, is the
// bystander), alice holds the button, the guards' purses are empty
// (placeholder) so neither is dealt in, and alice deals. The next move is alice's.
func newContestScene(t *testing.T) *tableScene {
	t.Helper()

	return newContestSceneWith(t, contestSeats{bob: true})
}

// contestSeats is who is at a contest scene: bob sits beside alice, and the
// guards are dealt in (their purses are 300 copper, placeholder) or not.
type contestSeats struct {
	bob, guards bool
	// stopAtOne ends a round the moment one seat is left.
	stopAtOne bool
	// mark gives the name-only status instead of the one with changes.
	mark bool
	// blessed is the player carol (a cleric) has cast Bless on, before the deal.
	blessed string
}

// status is the status this scene's contest gives.
func (c contestSeats) status() string {
	if c.mark {
		return markStatus
	}

	return contestStatus
}

// newContestSceneWith is [newContestScene] for the seats given.
func newContestSceneWith(t *testing.T, seats contestSeats) *tableScene {
	t.Helper()

	site := drunkStatus
	if seats.mark {
		site = tipsyStatus
	}

	return newContestSceneOn(t, seats, site)
}

// newContestSceneOn is [newContestSceneWith] on the site's replacements given.
func newContestSceneOn(t *testing.T, seats contestSeats, site []string) *tableScene {
	t.Helper()
	s := cheatSite(t, cheatStake, site...)
	// A restart of the host with a live act stream kept, so what a commit
	// publishes as it lands can be read beside what is read back.
	s.live = &actCapture{}
	s.manager()
	s.useTheContest(seats)
	if seats.blessed != "" {
		blessed, carol := blessedSheets(t, seats.blessed)
		s.bless(seats.blessed, blessed, carol)
	}
	s.script()
	sitting := []string{"alice"}
	if seats.bob {
		sitting = append(sitting, "bob")
	}
	for _, member := range sitting {
		_, err := s.rawMove(member, session.TableMoveSit)
		require.NoError(t, err)
	}
	s.sess.byID["sess"].Tables[0].Button = "alice"
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "positive first: the contest is dealt, and the first go is alice's")

	return s
}

// useTheContest swaps the first table's game for the contest, and empties each
// guard's purse (placeholder: they are not dealt in), or fills it with 300
// copper when the guards play.
func (s *tableScene) useTheContest(seats contestSeats) {
	guards := seats.guards
	s.t.Helper()
	stored := s.sess.byID["sess"]
	settings := stored.Tables[0].Settings
	settings.Game = tableplay.Game{ID: "drinking-contest", Name: "The drinking contest (placeholder)", Authored: contestRulesWith(seats.status(), seats.stopAtOne)}
	settings.Cheats = nil
	purse := currency.Money{}
	if guards {
		purse = currency.FromCopper(300)
	}
	for i := range settings.Seats {
		settings.Seats[i].Purse = purse
	}
	made, err := tableplay.NewSitting(context.Background(), &tableplay.NewSittingInput{Settings: settings, Host: session.ReadHostForTest()})
	require.NoError(s.t, err)
	stored.Tables[0] = made.Data
	for i := range stored.NPCs {
		stored.NPCs[i].Wallet = purse
	}
}

// loadedStatusView is the names of the conditions a stored sheet's status view
// shows, as the host reads it.
func loadedStatusView(t *testing.T, chars *fakeCharacters, member string) ([]string, error) {
	t.Helper()
	stored, err := chars.GetCharacter(context.Background(), member)
	if err != nil {
		return nil, err
	}
	loaded, err := character.Load(context.Background(), stored)
	if err != nil {
		return nil, err
	}
	view, err := loaded.StatusView(&character.StatusViewInput{})
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(view.View.Conditions))
	for _, c := range view.View.Conditions {
		names = append(names, c.Name)
	}

	return names, nil
}

// drunkStartsOver is the same site whose status says a second giving starts the
// count over, which is TOLD: so a status given twice is visible in the record.
func drunkStartsOver() []string {
	site := append([]string(nil), drunkStatus...)
	site[1] = strings.Replace(site[1], "again: ignored", "again: starts over", 1)

	return site
}

// failEffect is what a failed drink asks: the status given to the player who
// failed, as the game writes it (a request of the give_status kind, the body the
// rulebook's own shape).
func failEffect(status string) game.Effect {
	return game.Effect{
		Moment:  game.AskFailed,
		Move:    contestMove,
		To:      game.ThePlayer,
		Request: game.Request{Kind: tableplay.KindGiveStatus, Body: []byte(`{"id":"` + status + `"}`)},
	}
}
