// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// world_statuses_live_test.go: a thing's own status is the WORLD'S
// (rpg-project#1932). The run is launched in a world (the session's own id,
// as a host without world ids passes it) over the toolkit's interim list,
// [session.RunWorldStatuses], which gathers the blocks of the things in
// play. On the statuses path a thing's status is given under its world id
// and read from the world's list, so it outlives the thing: a potion drunk,
// a cloak worn and handed away, a goblin holding a status it never carried.
// Two carried-in things of one name with different rules cannot share a
// run. A held world status whose entry is gone refuses its holder's own
// verbs in a sentence naming it. NOT YET: the holder as a bystander still
// fails another member's verb that loads her (a check she could help, an
// Afford that lists her as a target): every cast that loads her sheet
// refuses it, and the fix is the root's reading of a gone entry, not ten
// session casts each dropping her.

// worldBulls is the world id the site's things give Bull's strength under.
const worldBulls = status.WorldPrefix + "bulls-strength"

// takeCloakLine is a line by which guard-1 takes the cloak from its speaker:
// the cloak is handed away.
const takeCloakLine = `      - id: take-cloak
        say: I will hand over the cloak.
        success:
          - say: Thank you.
            take: { item: bulls-cloak }
      - id: bull-me
`

// launchWorldScene is [launchStatusScene] live, in the world "sess", over
// the interim world list kept in the scene's session store, every sheet on
// statuses.
func launchWorldScene(t *testing.T, changes []string, sheets ...*character.Data) *statusScene {
	t.Helper()
	s := &statusScene{
		usedUpScene: &usedUpScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), run: "sess"},
		acts:        &actCapture{}, d20: &queueDice{},
	}
	s.chars = newFakeCharacters(sheets...)
	var err error
	s.mgr, err = session.NewManager(&session.Config{
		StatusesLive: true, WorldStatuses: session.RunWorldStatuses(s.sess),
		Record: session.DiscardRecord{}, Acts: session.Told(s.acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.d20,
		TurnDriver: session.Pass{}, Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(t, err)
	s.compiled = worldSite(t, changes)
	party := make([]string, 0, len(sheets))
	for _, sheet := range sheets {
		party = append(party, sheet.ID)
	}
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: s.run, DungeonKey: "status-site", Dungeon: &s.compiled, Party: party, World: s.run,
	})
	require.NoError(t, err)
	holdNoConditions(s.chars, s.sess, s.run)
	return s
}

// worldSite is the thing-gives-a-status site with changes made to its text
// as pairs of text and replacement.
func worldSite(t *testing.T, changes []string) dungeonspec.Compiled {
	t.Helper()
	raw, err := os.ReadFile(statusSitePath)
	require.NoError(t, err)
	text := string(raw)
	for i := 0; i < len(changes); i += 2 {
		require.Contains(t, text, changes[i], "the site has the text being changed")
		text = strings.Replace(text, changes[i], changes[i+1], 1)
	}
	compiled, err := dungeonspec.Load([]byte(text))
	require.NoError(t, err, "the site loads")
	return compiled
}

// heldIDs is the ids of the world statuses the member's stored sheet holds
// ([status.IsWorldID]); the rulebook's a sheet keeps beside them
// (opportunity_attack) are left out.
func (s *statusScene) heldIDs(member string) []string {
	s.t.Helper()
	var ids []string
	for _, d := range s.stored(member).Statuses {
		if status.IsWorldID(d.ID) {
			ids = append(ids, d.ID)
		}
	}
	return ids
}

// heldWorld is the member's one held world status, as saved.
func (s *statusScene) heldWorld(member string) status.Data {
	s.t.Helper()
	var found []status.Data
	for _, d := range s.stored(member).Statuses {
		if status.IsWorldID(d.ID) {
			found = append(found, d)
		}
	}
	require.Len(s.t, found, 1, "%s holds one world status", member)
	return found[0]
}

// dropFromWorld edits id out of the run's world list, as an author's edit
// to the list would, while the game runs.
func (s *statusScene) dropFromWorld(id string) {
	s.t.Helper()
	ctx := context.Background()
	list, err := session.RunWorldStatuses(s.sess).GetWorldStatuses(ctx, s.run)
	require.NoError(s.t, err)
	require.Contains(s.t, list, id, "precondition: the world's list has it")
	kept, err := s.sess.GetSession(ctx, "world-statuses/"+s.run)
	require.NoError(s.t, err)
	delete(kept.Statuses, id)
	require.NoError(s.t, s.sess.SaveSession(ctx, kept))
}

// TestTheSitesThingsAreGatheredIntoTheWorld: at Launch the interim list
// holds every status the site's things give, under the world id, and the
// site's own statuses keep their own ids.
func TestTheSitesThingsAreGatheredIntoTheWorld(t *testing.T) {
	s := launchWorldScene(t, nil, fighter("alice", 40))

	list, err := session.RunWorldStatuses(s.sess).GetWorldStatuses(context.Background(), s.run)
	require.NoError(t, err)
	require.Len(t, list, 1, "the tonic, the quick tonic and the cloak give one status")
	require.Contains(t, list, worldBulls)
	saved, err := s.sess.GetSession(context.Background(), s.run)
	require.NoError(t, err)
	require.Equal(t, s.run, saved.World, "the world id is saved on the session")
	require.Contains(t, saved.Statuses, "bulls-strength", "the site's own status, a line's, keeps its id")
	require.NotContains(t, saved.Statuses, worldBulls, "the world's list is never saved with the game")
}

// TestADrunkPotionsStatusIsTheWorldsAndOutlivesIt: alice drinks the tonic
// (it is used up); she holds the world's Bull's strength, and her strength
// check at the door is two d20s, read from the world's list.
func TestADrunkPotionsStatusIsTheWorldsAndOutlivesIt(t *testing.T) {
	s := launchWorldScene(t, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")

	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)

	require.Empty(t, held(s.stored("alice"), "bulls-tonic"), "the tonic is drunk")
	require.Equal(t, []string{worldBulls}, s.heldIDs("alice"), "she holds the world's status")
	require.Equal(t, 1, s.holds("alice", bullsName), "read by its title")
	s.unlock(statusDoor, "alice", 4, 17)
	rolled, kept := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{4, 17}, rolled, "two d20s")
	require.Equal(t, []int{17}, kept)
	require.Equal(t, []string{bullsName}, influences(s.doorRoll("alice"), session.InfluenceAdvantage))
}

// TestAWornCloakHandedAwayKeepsItsStatusWorking: alice wears the cloak,
// uses it, unequips it and hands it to the guard; the status it gave her is
// still held and still gives her two d20s at the door.
func TestAWornCloakHandedAwayKeepsItsStatusWorking(t *testing.T) {
	s := launchWorldScene(t, []string{"      - id: bull-me\n", takeCloakLine}, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-cloak")
	cloak := held(s.stored("alice"), "bulls-cloak")
	require.Len(t, cloak, 1)
	ctx := context.Background()
	_, err := s.mgr.Equip(ctx, &session.EquipInput{Character: "alice", Slot: string(character.SlotCloak), Item: cloak[0].ID})
	require.NoError(t, err)
	s.activate("alice", s.rowsNamed("alice", cloakRow)[0].ID)
	require.Equal(t, []string{worldBulls}, s.heldIDs("alice"))

	_, err = s.mgr.Unequip(ctx, &session.UnequipInput{Character: "alice", Slot: string(character.SlotCloak)})
	require.NoError(t, err)
	s.say("alice", "guard-1", "take-cloak")

	require.Empty(t, held(s.stored("alice"), "bulls-cloak"), "the cloak is handed away")
	require.Equal(t, 1, s.holds("alice", bullsName), "its status is still held")
	s.unlock(statusDoor, "alice", 4, 17)
	rolled, _ := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{4, 17}, rolled, "and still gives two d20s")
}

// TestAGoblinHoldingAThingsStatusLoads: guard-1, a goblin who never carried
// the tonic, holds the world's Bull's strength as alice's tonic left it on
// her; the goblin is read from the world's list (its row titled), and
// alice's line to it is answered.
func TestAGoblinHoldingAThingsStatusLoads(t *testing.T) {
	s := launchWorldScene(t, nil, fighter("alice", 40))
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
	given := s.heldWorld("alice")
	goblin := s.sess.byID[s.run]
	for i := range goblin.NPCs {
		if goblin.NPCs[i].ID == "guard-1" {
			goblin.NPCs[i].Statuses = append(goblin.NPCs[i].Statuses, given)
		}
	}

	read := heldOf(t, s.mgr, s.run, "guard-1")
	require.True(t, read.Statuses)
	require.Equal(t, 1, titled(read.Rows, bullsName), "the goblin's status is read from the world's list")
	s.givenBy("alice", "give-cloak")
	require.Len(t, held(s.stored("alice"), "bulls-cloak"), 1, "the goblin answers")
}

// TestATwoThingsOfOneNameWithDifferentRulesCannotShareARun: bob carries a
// tonic from a run whose Bull's strength works otherwise (dexterity, not
// strength); he is refused when he joins alice's run, in words naming the
// thing and the status, and nothing of his is written.
func TestATwoThingsOfOneNameWithDifferentRulesCannotShareARun(t *testing.T) {
	other := launchWorldScene(t, []string{"when: { ability: strength }", "when: { ability: dexterity }"},
		fighter("bob", 40))
	other.givenBy("bob", "give-tonic")
	carried := other.stored("bob")
	require.Len(t, held(carried, "bulls-tonic"), 1)

	s := launchWorldScene(t, nil, fighter("alice", 40))
	require.NoError(t, s.chars.SaveCharacter(context.Background(), carried))
	_, err := s.mgr.Join(context.Background(), &session.JoinInput{Session: s.run, Member: "bob", Position: hexCell(-4, 12)})

	require.ErrorIs(t, err, session.ErrWorldStatusClash)
	var clash *session.WorldStatusClashError
	require.ErrorAs(t, err, &clash)
	require.Equal(t, `Bull's tonic gives "bulls-strength", and this world already has a status of that name that works `+
		`otherwise; it cannot be brought here`, clash.Error())
	t.Logf("join refused with: %v", err)
	before, getErr := session.RunWorldStatuses(other.sess).GetWorldStatuses(context.Background(), other.run)
	require.NoError(t, getErr)
	after, getErr := session.RunWorldStatuses(s.sess).GetWorldStatuses(context.Background(), s.run)
	require.NoError(t, getErr)
	require.NotEqual(t, string(before[worldBulls]), string(after[worldBulls]), "precondition: the two are written otherwise")
	require.Len(t, after, 1, "the run's world is as it was")
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
	require.Equal(t, []string{worldBulls}, s.heldIDs("alice"), "and alice plays on")
}

// TestAHeldWorldStatusGoneFromTheListDoesNothingAndBlocksNobody: alice
// holds the world's Bull's strength and the author edits it off the list
// while the run goes on. Missing is simply missing: she acts as ever and
// the status does nothing (her strength check at the door is one d20, not
// two); her sheet's row says it is gone, titled by its id; it stays saved,
// as it was.
func TestAHeldWorldStatusGoneFromTheListDoesNothingAndBlocksNobody(t *testing.T) {
	s := launchWorldScene(t, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
	saved := s.heldWorld("alice")
	s.dropFromWorld(worldBulls)

	s.unlock(statusDoor, "alice", 17)
	rolled, _ := rolledD20(t, s.doorRoll("alice"))
	require.Equal(t, []int{17}, rolled, "one d20: the gone status gives nothing")
	require.Empty(t, influences(s.doorRoll("alice"), session.InfluenceAdvantage))
	_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: s.run, Member: "alice"})
	require.NoError(t, err, "her own wait is not refused")

	require.Equal(t, saved, s.heldWorld("alice"), "still held, as saved")
	var row *session.StatusRow
	for i, r := range heldOf(t, s.mgr, s.run, "alice").Rows {
		if r.Gone {
			row = &heldOf(t, s.mgr, s.run, "alice").Rows[i]
		}
	}
	require.NotNil(t, row, "her sheet shows a gone row")
	require.Equal(t, worldBulls, row.Title, "titled by its id")
}

// TestAGoneWorldStatusInTheCastBlocksNobodyElse: alice holds the world's
// Bull's strength, gone from the list; bob's verbs that load her sheet
// into their cast (an Afford, an Unlock, a line said) answer as ever.
func TestAGoneWorldStatusInTheCastBlocksNobodyElse(t *testing.T) {
	s := launchWorldScene(t, nil, fighter("alice", 40), fighter("bob", 40))
	s.givenBy("alice", "give-tonic")
	s.activate("alice", s.rowsNamed("alice", tonicRow)[0].ID)
	s.dropFromWorld(worldBulls)

	require.NotEmpty(t, s.offered("bob"), "bob's Afford answers")
	s.unlock(statusDoor, "bob", 12)
	rolled, _ := rolledD20(t, s.doorRoll("bob"))
	require.Equal(t, []int{12}, rolled, "bob's Unlock rolls")
	s.givenBy("bob", "bull-me")
	require.Equal(t, 1, s.holds("bob", bullsName), "bob's line gives him its status")
}
