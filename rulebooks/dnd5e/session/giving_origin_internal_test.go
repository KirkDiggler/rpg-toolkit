package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAGivingRecordsTheThingElseTheDefinition: what a definition's status
// records it came from (rpg-project#1932). A creature's ability, and a
// player's feature, use no thing, so the status records the definition's
// own ref; a used thing records the thing, not the ability its grant is
// described as.
//
// The creature's arm is pinned here and not end to end: no creature word
// reaches it today. A creature's activation owes a status
// ([resolution.Output.DueStatuses]) only when its definition gives a
// self-status down the rules' effect path, and none of the words a
// creature's row may name does (Rage gives Raging through its own machine,
// pinned in TestTheLieutenantRagesOnHisFirstTurnAndStillFights).
func TestAGivingRecordsTheThingElseTheDefinition(t *testing.T) {
	ability := &combatActions.Definition{Ref: *refs.Features.RecklessAttack(), Name: "Reckless Attack"}

	require.Equal(t, status.OriginOfRef(refs.Features.RecklessAttack()), givingOrigin(nil, ability),
		"with no thing, the definition gave it")

	tonic := &core.Ref{Module: "site", Type: "items", ID: "bulls-tonic"}
	require.Equal(t, status.Origin{Kind: status.OriginRef, ID: "site:items:bulls-tonic"}, givingOrigin(tonic, ability),
		"a used thing gave it, not the ability its grant is described as")
}
