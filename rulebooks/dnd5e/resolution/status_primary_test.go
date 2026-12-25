package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE PRIMARY IS THE WEAPON'S OWN DAMAGE, NOT THE FIRST COMPONENT. A real
// strike whose profile lists a fire rider before its weapon damage rolls
// them in that order, so Components[0] is the rider; the dealer's damage
// event still names the weapon's type, its total and its die.
func (s *DamageCustodyTestSuite) TestTheDealersBlowIsTheWeaponsOwnDamage() {
	var folded *dnd5eEvents.DamageChainEvent
	bus := events.NewEventBus()
	_, err := dnd5eEvents.DamageChain.On(bus).SubscribeWithChain(s.ctx,
		func(_ context.Context, e *dnd5eEvents.DamageChainEvent,
			c chain.Chain[*dnd5eEvents.DamageChainEvent],
		) (chain.Chain[*dnd5eEvents.DamageChainEvent], error) {
			folded = e
			return c, nil
		})
	s.Require().NoError(err)

	definition := oozeProfile(
		damage.Damage{Dice: "1d4", Type: damage.Fire},
		damage.Damage{Dice: "1d8", Type: damage.Bludgeoning, FlatBonus: 2,
			Properties: []damage.Property{damage.AddsAttackAbilityModifier}},
	)
	definition.Attack.Ability = &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 3}

	target := monsters.NewWolf(secondWolfID).ToData()
	_, err = resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        s.roomWith(encounter.MemberID(target.ID)),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Monster: target}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: wolfID,
			TargetID:   target.ID,
			Definition: definition,
			Roller:     &sequenceRoller{singles: []int{15}, pair: []int{3, 5}},
		}),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	}, newSurface(bus))
	s.Require().NoError(err)
	s.Require().NotNil(folded)
	s.Require().Len(folded.Components, 3, "rider, weapon, Strength")
	s.Equal(damage.Fire, folded.Components[0].DamageType, "the rider is rolled first")

	attacker, err := monster.LoadFromData(s.ctx, monsters.NewWolf(wolfID).ToData(), events.NewEventBus())
	s.Require().NoError(err)
	struck, err := monster.LoadFromData(s.ctx, target, events.NewEventBus())
	s.Require().NoError(err)
	cast := &Participants{
		monsters: map[string]*monster.Monster{wolfID: attacker, secondWolfID: struck},
		order:    []string{wolfID, secondWolfID},
	}

	event, err := statusDamageEvent(&statusDamageInput{Dealt: folded, Attack: definition.Attack, Cast: cast})
	s.Require().NoError(err)
	s.Equal(status.Bludgeoning, event.Facts[status.FacetType])
	s.Equal(7, event.Numbers[status.NumberDamage], "5 on the d8 + 2 flat; Strength is its own component")
	s.Equal(8, event.Numbers[status.NumberWeaponDie])
}
