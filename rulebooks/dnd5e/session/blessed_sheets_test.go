// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// blessedSheets is a cleric, carol, who has cast Bless on target (alice or
// bob), as the session's own cast leaves their sheets: the target carries Blessed, kept up by
// carol's concentration. The sheets are taken from a real cast, with the ids
// the table scenes use, so a table scene can seat them.
func blessedSheets(t *testing.T, target string) (blessed, carol *character.Data) {
	t.Helper()
	cast := new(CastSuite)
	cast.SetT(t)
	cleric := blessCleric()
	cleric.ID, cleric.PlayerID, cleric.Name = "carol", "player-carol", "carol"
	cast.sceneWithAllies(cleric, []*character.Data{armedFighter(target)}, 4)
	cast.configureBless(session.StaleTargetRefuse)
	row := cast.castRow(spells.Bless)
	_, err := cast.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "carol", DeclarationID: row.ID, Targets: []string{target, "carol"},
	})
	cast.Require().NoError(err)

	return cast.characters.byID[target], cast.characters.byID["carol"]
}

// blessedHand is the cheat site with carol, the cleric, blessing one player
// once the hand is dealt: alice, bob and carol seated, a hand dealt and alice's roll under her
// cup. The d20s for what comes after are the dice's to hand out.
func blessedHand(t *testing.T, target string, d20s ...int) *tableScene {
	t.Helper()
	blessed, carol := blessedSheets(t, target)
	s := cheatSite(t, cheatTable)
	script := append(append([]int{}, handScript()[:10]...), 3, 3, 3, 3, 3)
	s.script(append(script, d20s...)...)
	for _, who := range []string{"alice", "bob", "carol"} {
		s.move(who, session.TableMoveSit)
	}
	s.move("alice", session.TableMoveDeal)
	s.move("alice", session.TableMoveRoll)
	// BLESSED MID-HAND, after the stakes are paid: the door's payment hands in no
	// other sheets either (resolution.PayInput has no Others), so a blessed player
	// cannot be dealt in at all; that is the module below's to change.
	s.bless(target, blessed, carol)

	return s
}

// bless puts the blessed sheets in the store AFTER the launch: a launch's first
// admission is a long rest, which would end the blessing.
func (s *tableScene) bless(target string, blessed, carol *character.Data) {
	s.t.Helper()
	blessed.Wallet, carol.Wallet = currency.FromCopper(100), currency.FromCopper(100)
	s.chars.byID[target], s.chars.byID["carol"] = blessed, carol
}
