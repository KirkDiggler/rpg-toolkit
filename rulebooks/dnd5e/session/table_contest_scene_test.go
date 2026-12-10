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

// contestJSON is the contest as the spelling page writes it (section 5), giving the status
// named: the one definition of the contest the scenes play. Every call is a fresh copy.
func contestJSON(status string) string {
	return `{"scores":{"kitty":{"shared":true},"dc":{"perHand":true,"start":12},"drinks":{"perPlayer":true,"perHand":true}},` +
		`"steps":[{"open":{"cost":"stake","into":"kitty"}},{"repeat":{"until":[{"playersLeft":1}],"raise":{"dc":1},"steps":[{"round":{"moves":["drink"]}}]}},{"settle":{"from":"kitty"}}],` +
		`"moves":{"drink":{"onYourTurn":true,"asks":{"save":"constitution"},"sets":"drinks","outBelow":"dc"}},` +
		`"on":[{"moment":"ask_failed","move":"drink","to":"the_player","give":{"status":"` + status + `"}}],` +
		`"winner":{"highest":"total"},"tie":"split"}`
}

// toastJSON is liar's toast written in keys (a second game, a placeholder of ours): the
// contest, but on his go a seat chooses between a drink (a Constitution save) and a
// bluff (a Charisma save), the bluff once a hand.
func toastJSON(status string) string {
	return `{"scores":{"kitty":{"shared":true},"dc":{"perHand":true,"start":12},"drinks":{"perPlayer":true,"perHand":true}},` +
		`"steps":[{"open":{"cost":"stake","into":"kitty"}},{"repeat":{"until":[{"playersLeft":1}],"raise":{"dc":1},"steps":[{"round":{"moves":["drink","bluff"]}}]}},{"settle":{"from":"kitty"}}],` +
		`"moves":{"drink":{"onYourTurn":true,"asks":{"save":"constitution"},"sets":"drinks","outBelow":"dc"},` +
		`"bluff":{"onYourTurn":true,"oncePerHand":true,"asks":{"save":"charisma"},"sets":"drinks","outBelow":"dc"}},` +
		`"on":[{"moment":"ask_failed","move":"drink","to":"the_player","give":{"status":"` + status + `"}},` +
		`{"moment":"ask_failed","move":"bluff","to":"the_player","give":{"status":"` + status + `"}}],` +
		`"winner":{"highest":"total"},"tie":"split"}`
}

// stopAtOneRules is the contest with the round itself ending the moment one seat is
// left: a variant (test-side), so both endings of a round stay proven through the session.
func stopAtOneRules(t *testing.T, built tableplay.Game) tableplay.Game {
	t.Helper()
	rules := built.Authored.Clone()
	round := &rules.Play.Steps[1].Steps[0]
	require.Equal(t, game.StepRound, round.Word, "positive first: the round is where the test goes")
	round.Until = []game.Test{{Kind: game.TestPlayersLeft, N: 1}}
	built.Authored = &rules

	return built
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
	// stopAtOne makes the contest the variant that ends a round the moment one seat is
	// left (the round step carries the test). Left off, it is the contest as written,
	// which plays the round out: the survivor still drinks.
	stopAtOne bool
	// mark gives the name-only status instead of the one with changes.
	mark bool
	// toast plays the second written game, liar's toast, instead of the contest.
	toast bool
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
	settings.Game = gameFor(s.t, seats)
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

// gameFor is the game of the scene's contest: the contest, its stop-at-one variant or the toast.
func gameFor(t *testing.T, seats contestSeats) tableplay.Game {
	t.Helper()
	if seats.toast {
		return writtenGame(t, "liars-toast", "Liar's toast (placeholder)", toastJSON(seats.status()))
	}
	built := writtenGame(t, "drinking-contest", "The drinking contest (placeholder)", contestJSON(seats.status()))
	if seats.stopAtOne {
		return stopAtOneRules(t, built)
	}

	return built
}

func writtenGame(t *testing.T, id, name, written string) tableplay.Game {
	t.Helper()
	built, err := tableplay.WrittenGame(&tableplay.WrittenGameInput{ID: id, Name: name, Written: []byte(written)})
	require.NoError(t, err)

	return built
}
