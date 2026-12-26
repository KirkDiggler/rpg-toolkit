package actions

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCastAttackContract(t *testing.T) {
	p := CastProfile{RangeFeet: 120, Target: CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
		Attack: &AttackProfile{Category: AttackCategorySpell, Delivery: AttackDelivery{Ranged: &RangedDelivery{NormalFeet: 120}}, OnHitStatuses: []StatusGiving{{ID: "guiding_bolt", With: map[string]any{"source_id": "caster"}}}}}
	require.NoError(t, p.Validate())
	copy := p.Clone()
	copy.Attack.Delivery.Ranged.NormalFeet = 30
	copy.Attack.OnHitStatuses[0].With["source_id"] = "someone"
	require.Equal(t, 120, p.Attack.Delivery.Ranged.NormalFeet)
	require.Equal(t, "caster", p.Attack.OnHitStatuses[0].With["source_id"])
	p.Stabilize = true
	require.Error(t, p.Validate())
	p.Stabilize = false
	p.Attack.Category = AttackCategoryWeapon
	require.Error(t, p.Validate())
}
