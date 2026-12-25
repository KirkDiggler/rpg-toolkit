// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"os"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

const (
	bodyArmsRun = "arms"
	armsGuard   = "watch-guard"
	armsOfficer = "lieutenant"
	armsArcher  = "archer"
)

type bodyArmsScene struct {
	mgr        *session.Manager
	chars      *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
	acts       *actCapture
	dice       *faceDice
}

func launchBodyArms(t *testing.T, party ...string) bodyArmsScene {
	t.Helper()
	return launchBodyArmsAt(t, party, nil)
}

func launchBodyArmsAt(t *testing.T, party []string, edit func(*dungeonspec.Compiled)) bodyArmsScene {
	t.Helper()
	return launchBodyArmsOn(t, true, party, edit)
}

// launchBodyArmsOn is launchBodyArmsAt with statuses live or not: off is
// kept only for a test whose subject is the legacy shape itself.
func launchBodyArmsOn(t *testing.T, live bool, party []string, edit func(*dungeonspec.Compiled)) bodyArmsScene {
	t.Helper()
	raw, err := os.ReadFile("testdata/a-body-gives-up-its-arms.yaml")
	require.NoError(t, err)
	dungeon, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	if edit != nil {
		edit(&dungeon)
	}
	var sheets []*character.Data
	for _, id := range party {
		sheet := armedFighter(id)
		sheet.Inventory[0].ID = "club"
		sheet.EquipmentSlots[character.SlotMainHand] = "club"
		sheets = append(sheets, sheet)
	}
	s := bodyArmsScene{
		chars: newFakeCharacters(sheets...), sessions: newFakeSessions(), encounters: newFakeEncounters(),
		acts: &actCapture{}, dice: &faceDice{face: 10},
	}
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: live,
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: s.dice, TurnDriver: session.Driver(), Sessions: s.sessions, Encounters: s.encounters, Characters: s.chars,
	})
	require.NoError(t, err)
	_, err = s.mgr.Launch(t.Context(), &session.LaunchInput{
		Session: bodyArmsRun, DungeonKey: dungeon.Key, Dungeon: &dungeon, Party: party,
	})
	require.NoError(t, err)
	if live {
		lookAgainLive(t, s.mgr, s.chars, s.sessions, bodyArmsRun)
	}
	return s
}

func (s bodyArmsScene) npc(t *testing.T, id string) *monster.Data {
	t.Helper()
	saved, err := s.sessions.GetSession(t.Context(), bodyArmsRun)
	require.NoError(t, err)
	for i := range saved.NPCs {
		if saved.NPCs[i].ID == id {
			return &saved.NPCs[i]
		}
	}
	t.Fatalf("no saved creature %q", id)
	return nil
}

func (s bodyArmsScene) gear(t *testing.T, id string) []encounter.ItemGrant {
	t.Helper()
	saved, err := s.encounters.GetEncounter(t.Context(), bodyArmsRun)
	require.NoError(t, err)
	for _, member := range saved.Members {
		if string(member.ID) == id {
			return member.Equipment
		}
	}
	t.Fatalf("no saved encounter member %q", id)
	return nil
}

func (s bodyArmsScene) setHP(t *testing.T, id string, hp int) {
	t.Helper()
	saved, err := s.sessions.GetSession(t.Context(), bodyArmsRun)
	require.NoError(t, err)
	for i := range saved.NPCs {
		if saved.NPCs[i].ID == id {
			require.Positive(t, saved.NPCs[i].HitPoints)
			saved.NPCs[i].HitPoints = hp
			require.NoError(t, s.sessions.SaveSession(t.Context(), saved))
			return
		}
	}
	t.Fatalf("no creature to set HP for: %q", id)
}

// down puts the target within one hit, then actually downs it through Attack.
func (s bodyArmsScene) down(t *testing.T, id string) {
	t.Helper()
	s.setHP(t, id, 1)
	s.dice.face = 20
	attack := currentDeclaration(t, s.mgr, bodyArmsRun, "alice", session.VerbAttack)
	require.Truef(t, attack.Available, "attack on %s: %+v", id, attack)
	_, err := s.mgr.Attack(t.Context(), &session.AttackInput{
		Session: bodyArmsRun, Attacker: "alice", Target: id, DeclarationID: attack.ID,
	})
	require.NoError(t, err)
	s.dice.face = 10
	require.Zero(t, s.npc(t, id).HitPoints, "loot is of a downed creature")
}

// finishBodyFight ends Alice's spent turn and Bob's, if present in that
// fight, before Alice attacks again.
func (s bodyArmsScene) finishBodyFight(t *testing.T) {
	t.Helper()
	turn, err := s.mgr.Turn(t.Context(), &session.TurnInput{Session: bodyArmsRun, Member: "alice"})
	require.NoError(t, err)
	for _, player := range []string{"alice", "bob"} {
		if turn.Clock != session.ClockTurn || turn.Active != player {
			return
		}
		_, err = s.mgr.EndTurn(t.Context(), &session.EndTurnInput{
			Session: bodyArmsRun, Member: player, DeclarationID: currentEndTurnID(t, s.mgr, bodyArmsRun, player),
		})
		require.NoError(t, err)
		turn, err = s.mgr.Turn(t.Context(), &session.TurnInput{Session: bodyArmsRun, Member: "alice"})
		require.NoError(t, err)
	}
}

func (s bodyArmsScene) loot(t *testing.T, looter, target string) {
	t.Helper()
	_, err := s.mgr.Loot(t.Context(), &session.LootInput{Session: bodyArmsRun, Member: looter, Target: target})
	require.NoError(t, err)
}

func (s bodyArmsScene) inventory(t *testing.T) []character.InventoryItemData {
	t.Helper()
	return storedSheet(t, s.chars, "alice").Inventory
}

func (s bodyArmsScene) guardSwings(t *testing.T) {
	t.Helper()
	guard := s.npc(t, armsGuard)
	require.Positive(t, guard.HitPoints)
	require.NotEmpty(t, guard.Actions)
	require.Equal(t, "dnd5e:weapons:scimitar", guard.Actions[0].Ref.String(), "the plain guard has its stock scimitar")
	_, err := s.mgr.EndTurn(t.Context(), &session.EndTurnInput{
		Session: bodyArmsRun, Member: "alice", DeclarationID: currentEndTurnID(t, s.mgr, bodyArmsRun, "alice"),
	})
	require.NoError(t, err)
	for _, act := range s.acts.of("alice") {
		if attack, ok := act.Body.(session.AttackAct); ok && attack.By.ID == armsGuard {
			require.Equal(t, "dnd5e:weapons:scimitar", attack.Attack.Ref)
			return
		}
	}
	t.Fatal("the upright guard did not swing in its driven turn")
}

func TestBodyArmsLoot(t *testing.T) {
	s := launchBodyArms(t, "alice")
	t.Run("PlainGuard", func(t *testing.T) {
		s.guardSwings(t)
		s.down(t, armsGuard)
		before := s.inventory(t)
		s.loot(t, "alice", armsGuard)
		require.Equal(t, before, s.inventory(t), "the stock guard gives neither a weapon nor armor")
		s.loot(t, "alice", armsGuard)
		s.finishBodyFight(t)
		require.Equal(t, before, s.inventory(t), "the second loot also gives nothing")
	})
	t.Run("Lieutenant", func(t *testing.T) {
		s.down(t, armsOfficer)
		want := append(s.inventory(t),
			character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1},
			character.InventoryItemData{Type: shared.EquipmentTypeArmor, ID: "chain-shirt", Quantity: 1},
		)
		s.loot(t, "alice", armsOfficer)
		first := s.inventory(t)
		s.loot(t, "alice", armsOfficer)
		s.finishBodyFight(t)
		require.ElementsMatch(t, want, first, "the saved sheet gains one sword and one shirt")
		require.ElementsMatch(t, want, s.inventory(t), "the second loot adds neither again")
	})
	t.Run("Archer", func(t *testing.T) {
		s.down(t, armsArcher)
		before := s.inventory(t)
		s.loot(t, "alice", armsArcher)
		first := s.inventory(t)
		bow := character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: "shortbow", Quantity: 1}
		require.Contains(t, first, bow, "the binding's added bow reaches the saved sheet")
		require.False(t, slices.ContainsFunc(first, func(item character.InventoryItemData) bool { return item.ID == "spear" }),
			"the removed spear never reaches the looter")
		authored := heldAuthored(storedSheet(t, s.chars, "alice"))
		require.Len(t, authored, 1, "the worn custom item lands beside the bow, not instead of it")
		require.Equal(t, "archer-cloak", authored[0].From.Item)
		require.Equal(t, "Archer cloak", authored[0].Description.Name)
		require.ElementsMatch(t, append(before, bow, character.InventoryItemData{Authored: authored[0]}), first)
		s.loot(t, "alice", armsArcher)
		require.Equal(t, first, s.inventory(t), "the second loot adds nothing")
	})
}

func TestBodyArmsTakenBeatsArePrivate(t *testing.T) {
	s := launchBodyArms(t, "alice", "bob")
	s.down(t, armsGuard)
	s.loot(t, "alice", armsGuard)
	s.finishBodyFight(t)
	s.down(t, armsOfficer)
	s.loot(t, "alice", armsOfficer)
	s.finishBodyFight(t)
	s.down(t, armsArcher)
	s.loot(t, "alice", armsArcher)

	alice := storyBeats(t, s.mgr, bodyArmsRun, "alice")
	taken := beatsNamed(alice, encounter.BeatTaken)
	require.Len(t, taken, 4, "Alice hears one private taken beat per item")
	require.JSONEq(t, `{"beat":"taken","from":"lieutenant","item":"dnd5e:armor:chain-shirt","member":"alice","name":"Chain Shirt"}`, string(taken[0].Payload))
	require.JSONEq(t, `{"beat":"taken","from":"lieutenant","item":"dnd5e:weapons:longsword","member":"alice","name":"Longsword"}`, string(taken[1].Payload))
	require.JSONEq(t, `{"beat":"taken","from":"archer","item":"archer-cloak","member":"alice","name":"Archer cloak"}`, string(taken[2].Payload))
	require.JSONEq(t, `{"beat":"taken","from":"archer","item":"dnd5e:weapons:shortbow","member":"alice","name":"Shortbow"}`, string(taken[3].Payload))

	bob := storyBeats(t, s.mgr, bodyArmsRun, "bob")
	public := beatsNamed(bob, encounter.BeatLooted)
	require.Len(t, public, 3, "Bob witnesses all three loots")
	require.Equal(t, []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: "club", Quantity: 1}},
		storedSheet(t, s.chars, "bob").Inventory, "the witness receives no inventory row")
	require.Empty(t, beatsNamed(bob, encounter.BeatTaken), "Bob hears no private taken beat")
	require.Equal(t, `{"beat":"looted","member":"alice","target":"watch-guard"}`, string(public[0].Payload))
	require.Equal(t, `{"beat":"looted","member":"alice","target":"lieutenant"}`, string(public[1].Payload))
	var names []string
	for _, act := range s.acts.of("bob") {
		if loot, ok := act.Body.(session.LootAct); ok {
			names = append(names, loot.From.ID)
		}
	}
	require.Equal(t, []string{armsGuard, armsOfficer, armsArcher}, names, "Bob receives all live looted acts")
}

func TestBodyArmsCreatureLooterTakesNothing(t *testing.T) {
	// Leave the hostile guard off this board and stage the body without
	// starting a fight: this case exercises loot on the world clock.
	s := launchBodyArmsAt(t, []string{"alice"}, func(dungeon *dungeonspec.Compiled) {
		dungeon.Monsters = slices.DeleteFunc(dungeon.Monsters, func(p dungeonspec.MonsterPlacement) bool {
			return p.MemberID == armsGuard
		})
		dungeon.Field.Dispositions = append(dungeon.Field.Dispositions, encounter.DispositionInput{
			Between: [2]encounter.FactionID{encounter.FactionParty, encounter.FactionMonsters},
			Stance:  encounter.StanceNeutral,
		})
	})
	s.setHP(t, armsOfficer, 0)
	turn, err := s.mgr.Turn(t.Context(), &session.TurnInput{Session: bodyArmsRun, Member: armsArcher})
	require.NoError(t, err)
	require.Equal(t, session.ClockWorld, turn.Clock)
	gear := s.gear(t, armsOfficer)
	require.Len(t, gear, 2, "the body actually holds both grants before the creature loots")
	s.loot(t, armsArcher, armsOfficer)
	require.Equal(t, gear, s.gear(t, armsOfficer), "the creature leaves both grants on the body")
	story := storyBeats(t, s.mgr, bodyArmsRun, armsArcher)
	require.Len(t, beatsNamed(story, encounter.BeatLooted), 1, "the creature did loot")
	require.Empty(t, beatsNamed(story, encounter.BeatTaken))

	before := s.inventory(t)
	s.loot(t, "alice", armsOfficer)
	require.ElementsMatch(t, append(before,
		character.InventoryItemData{Type: shared.EquipmentTypeArmor, ID: "chain-shirt", Quantity: 1},
		character.InventoryItemData{Type: shared.EquipmentTypeWeapon, ID: "longsword", Quantity: 1}), s.inventory(t))
}

func TestBodyArmsGrantsDoNotChangeTheLivingCreature(t *testing.T) {
	// LEGACY SUBJECT: the creature's record is compared blob for blob with
	// a rulebook creature holding the free reactions as conditions, the
	// legacy shape itself. On statuses the creature holds no condition.
	s := launchBodyArmsOn(t, false, []string{"alice"}, nil)
	require.ElementsMatch(t, []encounter.ItemGrant{
		{ID: "dnd5e:armor:chain-shirt", Name: "Chain Shirt"},
		{ID: "dnd5e:weapons:longsword", Name: "Longsword"},
	}, s.gear(t, armsOfficer), "the live creature actually has the grants seated")

	// Build the same creature directly through the rulebook, without the loot
	// grants; its sheet is the independent baseline for living mechanics.
	shirt := armor.ChainShirt
	baseline, err := monster.FromTemplate(&monster.FromTemplateInput{
		ID: armsOfficer, Ref: &core.Ref{Module: refs.Module, Type: refs.TypeMonsters, ID: "sparring-lieutenant"}, Base: monsters.Human,
		Template: monster.Template{Base: refs.Monsters.Human(), Name: "sparring-lieutenant",
			Armor: &shirt, Actions: []weapons.WeaponID{weapons.Longsword}},
	})
	require.NoError(t, err)
	want := baseline.ToData()
	for _, reaction := range conditions.FreeReactions(armsOfficer) {
		raw, marshalErr := reaction.ToJSON()
		require.NoError(t, marshalErr)
		want.Conditions = append(want.Conditions, raw)
	}
	got := s.npc(t, armsOfficer)
	require.Positive(t, got.HitPoints)
	require.Equal(t, want.ArmorClass, got.ArmorClass)
	require.Equal(t, want.Actions, got.Actions)
	require.Equal(t, want.Conditions, got.Conditions)

	view, err := s.mgr.View(t.Context(), &session.ViewInput{Session: bodyArmsRun, Member: "alice"})
	require.NoError(t, err)
	seen := findSighting(view, armsOfficer)
	require.NotNil(t, seen)
	require.NotNil(t, seen.Seen)
	require.Equal(t, &session.SeenEquipment{MainHand: "longsword"}, seen.Seen.Equipment,
		"the sighting still reports only the sheet's presented weapon")
}
