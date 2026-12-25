package monster_test

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/stretchr/testify/suite"
)

type EffectiveACSuite struct{ suite.Suite }

func TestEffectiveACSuite(t *testing.T) { suite.Run(t, new(EffectiveACSuite)) }

// An unattached monster refuses its effective AC; attached, it reads its stat block.
func (s *EffectiveACSuite) TestUnattachedRefusesAndAttachedReadsTheStatBlock() {
	ctx := context.Background()
	data := &monster.Data{ID: "skeleton", Name: "Skeleton", HitPoints: 13, MaxHitPoints: 13, ArmorClass: 13}
	unloaded, err := monster.Load(ctx, data)
	s.Require().NoError(err)
	_, err = unloaded.EffectiveAC(ctx)
	s.Error(err, "never silently ignore persisted but unattached effects")
	bus := events.NewEventBus()
	m, err := monster.LoadFromData(ctx, data, bus)
	s.Require().NoError(err)
	ac, err := combat.GetEffectiveAC(ctx, m)
	s.Require().NoError(err)
	s.Equal(13, ac)
}
