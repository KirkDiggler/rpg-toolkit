// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ApplySuite is the bench's apply_test.go, as far as the statuses go:
// statuses that give and end statuses. The suite carries each apply and
// end out by hand with Held.Take and Held.Leave, which is what the
// courier (the plan's task 5) does.
type ApplySuite struct{ suite.Suite }

func TestApplySuite(t *testing.T) { suite.Run(t, new(ApplySuite)) }

func (s *ApplySuite) TestStatusesThatGiveStatuses() {
	g := siteGame(s.T(), benchBook)
	squire := status.Held{given(s.T(), g, "cowards-buckler", nil)}
	ac := func() int { return bonusAmount(asked(squire, event(status.ArmorClass, nil))) }
	take := func(held status.Held, dos []status.Do) status.Held {
		for _, apply := range status.Of[status.Apply](dos) {
			_, held, _ = took(s.T(), held, given(s.T(), g, apply.Status, apply.With))
		}
		return held
	}

	dos, squire := squire.Fire(event(status.TurnStart, nil))
	s.Equal([]status.Do{status.Apply{Status: "guard-up", To: "holder"}}, dos)
	squire = take(squire, dos)
	s.Equal([]string{"cowards-buckler", "guard-up"}, heldNames(squire), "squire's turn starts")
	s.Equal(2, ac())
	dos, squire = squire.Fire(event(status.TurnStart, nil))
	squire = take(squire, dos)
	s.Equal([]string{"cowards-buckler", "guard-up"}, heldNames(squire), "given again while held: replaced")
	s.Equal(2, ac())
	_, squire = squire.Fire(event(status.Attack, nil))
	s.Equal([]string{"cowards-buckler"}, heldNames(squire), "squire attacks")
	s.Equal(0, ac())

	wolf := status.Held{given(s.T(), g, "wolfs-bite", nil)}
	squire = take(squire, asked(wolf, event(status.Damage, nil)))
	s.Equal([]string{"cowards-buckler", "prone"}, heldNames(squire), "the wolf bites")
	s.Equal(status.ModeAdvantage, rollMode(asked(squire, event(status.Attacked, facts{status.FacetReach: status.Melee}))))

	dos, squire = squire.Fire(event(status.TurnStart, nil))
	squire = take(squire, dos)
	s.Equal([]string{"cowards-buckler", "prone", "guard-up"}, heldNames(squire), "squire's next turn")
	s.Equal(2, ac())
	_, squire = squire.Fire(event(status.StoodUp, nil))
	s.Equal([]string{"cowards-buckler", "guard-up"}, heldNames(squire), "squire stands")

	// A status that says it stacks: two cuts bleed twice.
	bandit := status.Held{given(s.T(), g, "rusty-blade", nil)}
	for range 2 {
		wolf = take(wolf, asked(bandit, event(status.Damage, nil)))
	}
	s.Equal([]string{"wolfs-bite", "bleeding", "bleeding"}, heldNames(wolf), "cut twice")
	s.Equal([]status.DealDamage{{Amount: 1, Type: status.Slashing, To: "holder"}, {Amount: 1, Type: status.Slashing, To: "holder"}},
		status.Of[status.DealDamage](asked(wolf, event(status.TurnStart, nil))))
}

// Burning with holes, and three things that set a creature alight.
func (s *ApplySuite) TestApplyWith() {
	g := siteGame(s.T(), benchFires)
	burn := func(source string, with map[string]any) (turns int, each []int) {
		dos := asked(status.Held{given(s.T(), g, source, with)}, event(status.Damage, nil))
		apply := status.Of[status.Apply](dos)[0]
		goblin := status.Held{given(s.T(), g, apply.Status, apply.With)}
		for len(goblin) > 0 {
			dos, goblin = goblin.Fire(event(status.TurnStart, nil))
			for _, dealt := range status.Of[status.DealDamage](dos) {
				each = append(each, dealt.Amount)
			}
			turns++
		}
		return turns, each
	}
	turns, each := burn("alchemists-fire", nil)
	s.Equal(2, turns, "alchemists-fire")
	s.Equal([]int{1, 1}, each)
	turns, each = burn("dragons-breath", nil)
	s.Equal(3, turns, "dragons-breath")
	s.Equal([]int{5, 5, 5}, each)
	turns, each = burn("flame-tongue", map[string]any{"heat": 4})
	s.Equal(1, turns, "flame-tongue")
	s.Equal([]int{4}, each)

	dos := asked(status.Held{given(s.T(), g, "wet-match", nil)}, event(status.Damage, nil))
	apply := status.Of[status.Apply](dos)[0]
	_, err := g.Give(&status.GiveInput{ID: apply.Status, With: apply.With})
	s.EqualError(err, `burning: nothing given for "$damage"`, "wet-match")
}

// A frenzy leaves exhaustion behind however it ends.
func (s *ApplySuite) TestEnd() {
	g := siteGame(s.T(), benchEndings)
	var berserker status.Held
	take := func(dos []status.Do) {
		for _, apply := range status.Of[status.Apply](dos) {
			_, berserker, _ = took(s.T(), berserker, given(s.T(), g, apply.Status, apply.With))
		}
	}

	_, berserker, _ = took(s.T(), berserker, given(s.T(), g, "frenzy", nil))
	s.Equal([]string{"frenzy"}, heldNames(berserker), "frenzies")
	dos, after, gone := berserker.Hear(event(status.TurnEnd, nil))
	berserker = after
	take(dos)
	s.Empty(gone)
	s.Equal([]string{"frenzy"}, heldNames(berserker), "turn ends")
	dos, berserker, gone = berserker.Hear(event(status.TurnEnd, nil))
	take(dos)
	s.Equal([]effects.Gone{{Status: "frenzy", Why: effects.Emptied}}, gone)
	s.Equal([]string{"exhaustion"}, heldNames(berserker), "frenzy runs out")

	_, berserker, _ = took(s.T(), berserker, given(s.T(), g, "frenzy", nil))
	s.Equal([]string{"exhaustion", "frenzy"}, heldNames(berserker), "frenzies again")
	cleric := status.Held{given(s.T(), g, "calm-emotions", nil)}
	calm := status.Of[status.End](asked(cleric, event(status.Cast, nil)))
	s.Equal([]status.End{{Status: "frenzy", To: "target"}}, calm)
	dos, berserker, gone = berserker.Leave(func(held status.Status) bool { return held.Name == calm[0].Status }, effects.Ended)
	take(dos)
	s.Equal([]effects.Gone{{Status: "frenzy", Why: effects.Ended}}, gone)
	s.Equal([]string{"exhaustion", "exhaustion"}, heldNames(berserker), "the cleric calms it")
}
