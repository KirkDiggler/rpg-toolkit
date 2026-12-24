// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	walkFighterID  = "walk-fighter"
	walkSkeletonID = "walk-skeleton"
	walkUndead     = encounter.FactionID("undead")
)

// WalkTestSuite is W0, the smallest walk (statuses-are-data session plan,
// "The root module's own flip"): creatures made through the real creation
// path, stripped to their statuses ([statusesOnly]), struck through
// [Resolve] with the game, and the same swing previewed.
type WalkTestSuite struct {
	suite.Suite
	ctx    context.Context
	game   *status.Game
	roller *facesRoller
}

func TestWalkSuite(t *testing.T) {
	suite.Run(t, new(WalkTestSuite))
}

func (s *WalkTestSuite) SetupTest() {
	s.ctx = context.Background()
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.game = game
	s.roller = &facesRoller{}
}

// statusesOnly strips what the legacy path reads from a character's and a
// monster's records, the condition blobs (a monster's traits are among
// them), so only their statuses remain. It is the bridge every courier test
// on a really-created creature uses until M5 deletes it.
func statusesOnly(ch *character.Data, m *monster.Data) {
	if ch != nil {
		ch.Conditions = nil
	}
	if m != nil {
		m.Conditions = nil
	}
}

// duelingFighter is a level-1 human fighter finalized through the draft
// with the Dueling style, chain mail, a warhammer and a shield, then
// equipped with all three: the warhammer in the main hand, one-handed.
func (s *WalkTestSuite) duelingFighter() *character.Character {
	draft, err := character.NewDraft(&character.DraftConfig{ID: "walk-draft", PlayerID: "walk-player"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Brand"}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human, Choices: character.RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	s.Require().NoError(draft.SetClass(&character.SetClassInput{ClassID: classes.Fighter, Choices: character.ClassChoices{
		Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
		Equipment: []character.EquipmentChoiceSelection{
			{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
			{
				ChoiceID: choices.FighterWeaponsPrimary, OptionID: choices.FighterWeaponMartialShield,
				CategorySelections: []shared.EquipmentID{weapons.Warhammer},
			},
			{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
			{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
		},
		FightingStyle: fightingstyles.Dueling,
	}}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{BackgroundID: backgrounds.Hermit}))
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 12, abilities.CON: 15,
			abilities.INT: 8, abilities.WIS: 10, abilities.CHA: 14,
		},
		Method: "standard-array",
	}))
	fighter, err := draft.ToCharacter(s.ctx, walkFighterID, events.NewEventBus())
	s.Require().NoError(err)
	s.Require().NoError(fighter.EquipItem(character.SlotArmor, "chain-mail"))
	s.Require().NoError(fighter.EquipItem(character.SlotMainHand, string(weapons.Warhammer)))
	s.Require().NoError(fighter.EquipItem(character.SlotOffHand, "shield"))
	return fighter
}

// walkScene seats the fighter beside the skeleton, hostile to the party;
// seen is what the conditions capability reports each member holding.
func (s *WalkTestSuite) walkScene(seen previewSeen) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:   hexCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("crypt", 0, 6, 4)},
			Factions: []encounter.FactionInput{{ID: walkUndead}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{walkUndead, encounter.FactionParty}, Stance: encounter.StanceHostile,
			}},
		},
		Members: []encounter.MemberInput{
			{ID: walkFighterID, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: walkSkeletonID, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}, Faction: walkUndead},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: seen,
			Sheets: standStillSheets{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	s.Require().NoError(err)
	return enc
}

// statusComponents are the damage components a status added, by status id.
func statusComponents(components []dnd5eEvents.DamageComponent) map[string][]int {
	out := map[string][]int{}
	for _, c := range components {
		if c.Roll.Source.Ref == nil || c.Roll.Modifier == nil {
			continue
		}
		if id, ok := strings.CutPrefix(c.Roll.Source.Ref.String(), status.RefOf("").String()); ok {
			out[id] = append(out[id], *c.Roll.Modifier)
		}
	}
	return out
}

// savedWith is a sighting's Given as the host would fill it from saved: each
// status's With, written as JSON, by status ref ([sightedGiven]).
func (s *WalkTestSuite) savedWith(saved []status.Data) func(encounter.ConditionKey) string {
	written := map[string]string{}
	for _, d := range saved {
		if len(d.With) == 0 {
			continue
		}
		raw, err := json.Marshal(d.With)
		s.Require().NoError(err)
		written[status.RefOf(d.ID).String()] = string(raw)
	}
	return func(key encounter.ConditionKey) string { return written[key.ConditionRef] }
}

// TestAFinalizedFighterStrikesACatalogSkeleton is W0: a dueling fighter
// finalized through the draft swings its warhammer one-handed at the
// catalog skeleton, both holding only their statuses, through [Resolve]
// with the game.
//   - Dueling adds +2 once, and the skeleton's vulnerability to bludgeoning
//     doubles the line after it: 5 + 3 + 2 = 10, doubled to 20.
//   - The armor class hit is the skeleton's sheet's, and the fighter's own
//     armor class is its sheet's: chain mail and a shield, 18.
//   - 20 kills a 13 hit point skeleton.
//   - opportunity_attack is held and silent.
//   - The preview of the same swing shows Dueling's row as what fired. The
//     skeleton's statuses, as the fighter sees them today, depend: a
//     sighting carries a status's id and link, not the damage type its
//     giving filled. When the sighting carries what each was given with
//     ([sightedGiven], filled here by hand as the host will), the preview
//     says the swing doubles, as it fired.
func (s *WalkTestSuite) TestAFinalizedFighterStrikesACatalogSkeleton() {
	fighter := s.duelingFighter()
	fighterData, err := fighter.ToData()
	s.Require().NoError(err)
	skeleton := monsters.NewSkeleton(walkSkeletonID).ToData()
	statusesOnly(fighterData, skeleton)
	s.Require().Equal([]status.Data{{ID: "fighting_style_dueling"}, {ID: "opportunity_attack"}}, fighterData.Statuses,
		"creation gives the style and the reaction as statuses")
	stripped, err := character.Load(s.ctx, fighterData)
	s.Require().NoError(err)
	swing, err := character.AssembleAttack(stripped, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)

	projected, err := ProjectCharacter(s.ctx, &ProjectCharacterInput{Character: fighterData, Game: s.game})
	s.Require().NoError(err)
	s.Equal(18, projected.ArmorClass.Total, "chain mail's 16 and the shield's 2, from the sheet")

	seen := previewSeen{}
	for _, held := range skeleton.Statuses {
		seen[walkSkeletonID] = append(seen[walkSkeletonID], previewSeenStatus(held.ID, held.Link))
	}
	enc := s.walkScene(seen)
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: walkFighterID})
	s.Require().NoError(err)
	preview, err := InformAttack(&InformAttackInput{
		Observed: observed, Actor: stripped, Attack: swing.Attack, Targets: []string{walkSkeletonID}, Game: s.game,
	})
	s.Require().NoError(err)
	dueling := status.Row{Who: walkFighterID, Status: "fighting_style_dueling", Title: "Dueling", State: generic.Applies, Does: "+2"}
	s.Equal([]status.Row{dueling}, preview.StatusRows, "Dueling applies; opportunity_attack says nothing of a swing")
	s.Equal([]status.Row{dueling}, preview.StatusRowsByTarget[walkSkeletonID])
	held := preview.StatusRowsHeldByTarget[walkSkeletonID]
	s.Require().Len(held, 2)
	for _, row := range held {
		s.Equal(generic.Depends, row.State, "%s as seen: its damage type was filled at its giving", row.Status)
	}

	carried, err := informStatusesWith(&InformAttackInput{
		Observed: observed, Actor: stripped, Attack: swing.Attack, Targets: []string{walkSkeletonID}, Game: s.game,
	}, s.savedWith(skeleton.Statuses))
	s.Require().NoError(err)
	s.Equal([]status.Row{
		{Who: walkSkeletonID, Status: "vulnerability", Title: "Damage Vulnerability", State: generic.Applies, Does: "double damage"},
		{
			Who: walkSkeletonID, Status: "immunity", Title: "Damage Immunity", State: generic.DoesNotApply, Does: "no damage",
			Why: `type is "bludgeoning", not poison`,
		},
	}, carried.StatusRowsHeldByTarget[walkSkeletonID], "a sighting carrying what was given says the swing doubles")

	s.roller.faces = []int{10, 5}
	out, err := Resolve(s.ctx, &Input{
		World: enc.ToData(), Game: s.game,
		Participants: []Participant{{Character: fighterData}, {Monster: skeleton}},
		Machine: NewStrike(&StrikeInput{
			AttackerID: walkFighterID, TargetID: walkSkeletonID, Definition: swing,
			Chooser: takeEveryOffer{}, Roller: s.roller,
		}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: s.roller, Actors: Actors,
		},
	})
	s.Require().NoError(err)
	s.Empty(s.roller.faces, "one d20 and one d8")
	o, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.True(o.Hit)
	s.Equal(15, o.Total, "10 + Strength's 3 + proficiency's 2")
	s.Equal(skeleton.ArmorClass, o.TargetAC, "the skeleton's sheet")
	s.Equal(20, o.Damage, "(5 + 3 + 2) doubled")
	s.Equal(map[string][]int{"fighting_style_dueling": {2}, "vulnerability": {10}}, statusComponents(o.DamageComponents),
		"Dueling's +2 once, and the doubling after it")
	s.Require().Len(out.DirtyMonsters, 1)
	s.Equal(0, out.DirtyMonsters[0].HitPoints, "the skeleton is destroyed")

	s.Equal(fmt.Sprintf("%+d", statusComponents(o.DamageComponents)["fighting_style_dueling"][0]), dueling.Does,
		"the preview's row is what fired")
	s.Equal(o.Damage/2, statusComponents(o.DamageComponents)["vulnerability"][0],
		"and the vulnerability the carried sighting previewed doubled the line")
}
