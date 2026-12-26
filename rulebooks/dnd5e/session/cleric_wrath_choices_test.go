package session_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestWrathsRowListsItsChoicesAndABareTakeIsRefused: on statuses the
// courier poses Wrath of the Storm as one offer whose choices are lightning
// and thunder. The seated cleric's react row lists them as its options, by
// the courier's ids; a take naming none is refused (the seat chooser's
// default is for an unseated audience only) and spends nothing; a take
// naming thunder pays one use and strikes the attacker.
func (s *CastSuite) TestWrathsRowListsItsChoicesAndABareTakeIsRefused() {
	ctx := context.Background()
	s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 3, 1, 4, 5)
	s.onStatuses()
	afford, err := s.mgr.Afford(ctx, &session.AffordInput{Session: "sess", Member: "aaron"})
	s.Require().NoError(err)
	var attack session.Declaration
	for _, row := range afford.Declarations {
		if row.Verb == session.VerbAttack && row.Available {
			attack = row
			break
		}
	}
	s.Require().NotEmpty(attack.ID)
	out, err := s.mgr.Attack(ctx, &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric", DeclarationID: attack.ID})
	s.Require().NoError(err)
	s.Require().True(out.Paused, "the hit stops to ask the seated cleric")
	s.onStatuses()

	rows := s.flareReactionRows()
	s.Require().Len(rows, 1)
	react := rows[0]
	s.Equal("dnd5e:statuses:wrath_of_the_storm", react.Reaction.Ref)
	ids := make([]string, 0, len(react.Options))
	for _, option := range react.Options {
		ids = append(ids, option.ID)
	}
	s.ElementsMatch([]string{"wrath of the storm: lightning", "wrath of the storm: thunder"}, ids,
		"the row lists the offer's choices, by the courier's ids")

	rolls, hp := s.dice.next, s.characters.byID["aaron"].HitPoints
	_, err = s.mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: react.ID, Answer: session.Take("")})
	s.Require().ErrorIs(err, session.ErrNotOffered, "a seated player's take must name a choice")
	s.Equal(rolls, s.dice.next, "the refusal rolls nothing")
	s.Equal(3, s.wrathUses(), "and spends nothing")
	s.Require().Len(s.flareReactionRows(), 1, "the question still stands")

	_, err = s.mgr.React(ctx, &session.ReactInput{
		Session: "sess", Member: "cleric", DeclarationID: react.ID, Answer: session.Take("wrath of the storm: thunder"),
	})
	s.Require().NoError(err)
	s.Equal(2, s.wrathUses(), "taking pays one use")
	s.Less(s.characters.byID["aaron"].HitPoints, hp, "the storm strikes the attacker")
	s.Empty(s.flareReactionRows(), "nothing is asked any more")
}

// wrathUses is the uses the cleric's Wrath of the Storm status has left, as
// saved: on statuses the pool is the domain status's own.
func (s *CastSuite) wrathUses() int {
	for _, held := range s.characters.byID["cleric"].Statuses {
		if held.ID == refs.Features.WrathOfTheStorm().ID {
			return held.Have[status.NumberUses]
		}
	}
	s.FailNow("the cleric holds no Wrath of the Storm")
	return 0
}
