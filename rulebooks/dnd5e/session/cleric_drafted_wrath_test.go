// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// draftedTempestCleric is a level-1 Tempest cleric with WIS 16 made the
// real way, stored as the draft wrote it: testdata/drafted_tempest_cleric.json
// is character.Draft.ToCharacter(...).ToData() at the rulebook this module
// pins (48f7f158), the draft set through name (Mercy), race (human, Dwarvish),
// class (cleric, Tempest Domain; Medicine and Religion; Sacred Flame,
// Guidance, Light; Bane, Command, Healing Word, Sanctuary; mace, chain mail,
// shortbow, explorer's pack, amulet), background (hermit) and point-buy
// scores (STR 14, DEX 10, CON 13, INT 12, WIS 16, CHA 12). It is stored
// rather than drafted here because finalizing a draft takes a bus, and no
// file in this module imports one (TestNoBusLivesInThisModule). Nothing on
// the sheet is written by hand but the turn's economy the scene starts from.
func (s *CastSuite) draftedTempestCleric() *character.Data {
	s.T().Helper()
	encoded, err := os.ReadFile("testdata/drafted_tempest_cleric.json")
	s.Require().NoError(err)
	var sheet character.Data
	s.Require().NoError(json.Unmarshal(encoded, &sheet))
	s.Require().Equal(classes.TempestDomain, sheet.SubclassID, "the stored draft is the Tempest cleric")
	sheet.ActionEconomy = &character.ActionEconomyData{ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1}
	return &sheet
}

// TestADraftedTempestClericIsOfferedWrathAtTheSheetsDC: the lead's ask on
// Wrath's save DC. A level-1 Tempest cleric made through the draft holds
// Wrath of the Storm from the draft alone; struck by Inflict Wounds she is
// asked, and the attacker's save against her lightning is at the DC her
// own sheet states, 8 + proficiency 2 + WIS 3 = 13, with nothing filled
// in by session or a giving.
func (s *CastSuite) TestADraftedTempestClericIsOfferedWrathAtTheSheetsDC() {
	cleric := s.draftedTempestCleric()
	held := false
	for _, d := range cleric.Statuses {
		if d.ID == "wrath_of_the_storm" {
			held = true
			s.NotContains(d.With, "save_dc", "the draft fills no DC: the sheet states it at the moment")
		}
	}
	s.Require().True(held, "the draft gives the Tempest cleric Wrath of the Storm")

	s.sceneWithAllies(castingBardWithSpells("aaron", spells.InflictWounds), []*character.Data{cleric}, 6, 15, 1, 1, 1, 1, 1, 1)
	s.onStatuses()
	out, err := s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "aaron",
		DeclarationID: s.castRow(spells.InflictWounds).ID, Targets: []string{"cleric"}})
	s.Require().NoError(err)
	s.Require().True(out.Posed, "the drafted cleric is asked about Wrath")

	row := s.statusReactRow("cleric", "wrath_of_the_storm")
	s.Equal([]string{wrathLightning, wrathThunder}, reactOptionIDs(row))
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric", DeclarationID: row.ID, Answer: session.Take(wrathLightning)})
	s.Require().NoError(err)
	saved := s.beats("saved")
	s.Require().Len(saved, 1)
	s.Equal("aaron", saved[0].Fields["saver"])
	s.EqualValues(13, saved[0].Fields["dc"], "the save is at the DC the cleric's sheet states")
	source, _ := saved[0].Fields["source"].(map[string]any)
	s.Equal(status.RefOf("wrath_of_the_storm").String(), source["ref"])
}
