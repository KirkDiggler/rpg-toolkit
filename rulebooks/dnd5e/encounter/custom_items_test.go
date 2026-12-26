// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// custom_items_test.go is the encounter's half of A SITE FILE SAYS CUSTOM
// ITEMS (rpg-project#850, rpg-project#1166): a member's equipment and a placed
// prop's item are checked at construction and survive save/load. Loot can
// take the prop, and observers are told it is lootable. The site is
// dungeonspec/testdata/custom-items.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const (
	cloakSite   = "dungeonspec/testdata/custom-items/site.yaml"
	cloakPlayer = encounter.MemberID("scout")
	cloakProp   = encounter.PropID("cloak-on-the-peg")
	cloakJSON   = `{"charges":{"max":1,"refills":{"on":["short rest","long rest"]}},` +
		`"lets":[{"cost":{"charges":1},"use":"second wind","with":{"level":1}}],` +
		`"name":"Lieutenant's cloak","slot":"cloak"}`
)

func cloakCompiled(t *testing.T) dungeonspec.Compiled {
	t.Helper()
	raw, err := os.ReadFile(cloakSite) //nolint:gosec // a test reading its own fixture
	require.NoError(t, err)
	c, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	return c
}

// cloakMembers is the player and the site's creatures, handed over the way a
// host does: each placement's fields copied onto a member input. withEquipment
// is whether the host hands the placement's Equipment across; arrives makes the
// creature wait in reserve.
func cloakMembers(c dungeonspec.Compiled, withEquipment bool, arrives encounter.Trigger) []encounter.MemberInput {
	members := []encounter.MemberInput{{ID: cloakPlayer, Kind: encounter.KindPlayer, Position: c.PartyStart[0].At}}
	for _, m := range c.Monsters {
		in := encounter.MemberInput{
			ID: encounter.MemberID(m.MemberID), Kind: encounter.KindMonster, Position: m.At,
			Faction: encounter.FactionID(m.Faction), Arrives: arrives,
		}
		if withEquipment {
			in.Equipment = m.Equipment
		}
		members = append(members, in)
	}
	return members
}

func cloakCapabilities(standing encounter.Participation) encounter.Capabilities {
	return encounter.Capabilities{
		Sight:         &sightList{fallback: 24},
		Equipment:     encounter.UnobservedEquipment{},
		HeldStatuses:  encounter.UnobservedEquipment{},
		Sheets:        zeroSheets{},
		Participation: standing,
		Initiative:    orderAsGiven{},
		Driver:        passDriver{},
		Roller:        rollsLowest{},
		CheckResolver: findsNothing{},
		Witness:       nobodyPerceives{},
		Actors:        encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
	}
}

func cloakSetup(c dungeonspec.Compiled, members []encounter.MemberInput, standing encounter.Participation) *encounter.SetupInput {
	return &encounter.SetupInput{
		Field:        c.Field,
		Members:      members,
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: cloakCapabilities(standing),
		Retention:    encounter.RetentionUnbounded,
		IDs:          newFixedIDs(),
	}
}

func openCloak(t *testing.T, c dungeonspec.Compiled, members []encounter.MemberInput, standing encounter.Participation) *encounter.Encounter {
	t.Helper()
	enc, err := encounter.NewEncounter(cloakSetup(c, members, standing))
	require.NoError(t, err)
	return enc
}

func saved(t *testing.T, enc *encounter.Encounter) []byte {
	t.Helper()
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	return raw
}

func loadCloak(t *testing.T, raw []byte, standing encounter.Participation) *encounter.Encounter {
	t.Helper()
	var data encounter.EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data, Capabilities: cloakCapabilities(standing), IDs: newFixedIDs(),
	})
	require.NoError(t, err)
	return enc
}

// Test 5: the encounter keeps what it was told, through ToData, JSON and Load,
// byte for byte; and one with neither has no new key at all.
func TestCustomItems_TheEncounterKeepsWhoHasThemAndWhichPropIsOne(t *testing.T) {
	c := cloakCompiled(t)
	standing := everyoneStanding{}
	enc := openCloak(t, c, cloakMembers(c, true, nil), standing)

	data := enc.ToData()
	var lieutenant *encounter.MemberData
	for i := range data.Members {
		if data.Members[i].ID == encounter.MemberID(c.Monsters[0].MemberID) {
			lieutenant = &data.Members[i]
		}
	}
	require.NotNil(t, lieutenant)
	require.Len(t, lieutenant.Equipment, 1)
	require.Equal(t, "lieutenants-cloak", lieutenant.Equipment[0].ID)
	require.Equal(t, cloakJSON, string(lieutenant.Equipment[0].Item))

	// The prop is part of the SITE, which a host stores as its own piece: it
	// compiles, writes, reads back and writes the same bytes.
	site, err := encounter.CompileSite(&encounter.CompileSiteInput{Field: &c.Field})
	require.NoError(t, err)
	siteData := site.Site.Data()
	var cloak *encounter.PlacedPropData
	for i := range siteData.Field.Placed {
		if siteData.Field.Placed[i].ID == cloakProp {
			cloak = &siteData.Field.Placed[i]
		}
	}
	require.NotNil(t, cloak)
	require.NotNil(t, cloak.Item)
	require.Equal(t, cloakJSON, string(cloak.Item.Item))
	siteRaw, err := json.Marshal(siteData)
	require.NoError(t, err)
	var back encounter.SiteData
	require.NoError(t, json.Unmarshal(siteRaw, &back))
	again, err := encounter.CompileSite(&encounter.CompileSiteInput{Data: &back})
	require.NoError(t, err)
	againRaw, err := json.Marshal(again.Site.Data())
	require.NoError(t, err)
	require.Equal(t, string(siteRaw), string(againRaw), "the site: written, read, written: byte for byte")
	require.Equal(t, site.Site.Hash(), again.Site.Hash())

	first := saved(t, enc)
	reloaded := saved(t, loadCloak(t, first, standing))
	require.Equal(t, string(first), string(reloaded), "saved, loaded and saved again: byte for byte")
	require.Contains(t, string(reloaded), `"equipment":[{"id":"lieutenants-cloak","name":"Lieutenant's cloak","item":`+cloakJSON+`}]`)
}

// The member who waits in reserve keeps its equipment across a save too: its
// facts are the same facts, and a save must not lose them.
func TestCustomItems_AMemberInReserveKeepsItsEquipment(t *testing.T) {
	c := cloakCompiled(t)
	standing := everyoneStanding{}
	enc := openCloak(t, c, cloakMembers(c, true, encounter.TriggerRound{Round: 6}), standing)

	data := enc.ToData()
	require.Len(t, data.Reserve, 1, "the lieutenant waits")
	require.Len(t, data.Reserve[0].Equipment, 1)
	require.Equal(t, cloakJSON, string(data.Reserve[0].Equipment[0].Item))

	first := saved(t, enc)
	require.Equal(t, string(first), string(saved(t, loadCloak(t, first, standing))))
}

// Nothing new is written for an encounter with no equipment and no item prop:
// the saved shape of every encounter before these words.
func TestCustomItems_AnEncounterWithNeitherWritesNoNewKey(t *testing.T) {
	c := cloakCompiled(t)
	// The same site, with the host not handing the equipment across and the
	// prop's item taken off the placement.
	for i := range c.Field.Placed {
		c.Field.Placed[i].Item = nil
	}
	enc := openCloak(t, c, cloakMembers(c, false, nil), everyoneStanding{})
	raw := string(saved(t, enc))
	require.NotContains(t, raw, `"equipment"`)
	require.NotContains(t, raw, "lieutenants-cloak")
	site, err := encounter.CompileSite(&encounter.CompileSiteInput{Field: &c.Field})
	require.NoError(t, err)
	siteRaw, err := json.Marshal(site.Site.Data())
	require.NoError(t, err)
	require.NotContains(t, string(siteRaw), `"item":{`, "the site writes no item key for a prop that is none")
	require.NotContains(t, string(siteRaw), "lieutenants-cloak")

	reserved := openCloak(t, c, cloakMembers(c, false, encounter.TriggerRound{Round: 6}), everyoneStanding{})
	require.NotContains(t, string(saved(t, reserved)), `"equipment"`)
}

// Test 6: construction refuses a grant nobody could author on purpose.
func TestCustomItems_ConstructionRefusesAMalformedGrant(t *testing.T) {
	c := cloakCompiled(t)
	good := encounter.ItemGrant{ID: "lieutenants-cloak", Item: json.RawMessage(cloakJSON)}
	for name, tc := range map[string]struct {
		equipment []encounter.ItemGrant
		message   string
	}{
		"an empty id":      {[]encounter.ItemGrant{{ID: "", Item: good.Item}}, "has an item with no id"},
		"empty item JSON":  {[]encounter.ItemGrant{{ID: "x", Item: nil}}, `item "x", whose authored block is not a JSON object`},
		"not an object":    {[]encounter.ItemGrant{{ID: "x", Item: json.RawMessage(`[1]`)}}, `item "x", whose authored block is not a JSON object`},
		"invalid JSON":     {[]encounter.ItemGrant{{ID: "x", Item: json.RawMessage(`{"a":`)}}, `item "x", whose authored block is not a JSON object`},
		"one id twice":     {[]encounter.ItemGrant{good, good}, `item "lieutenants-cloak" equipped twice`},
		"two ids are fine": {nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			members := cloakMembers(c, false, nil)
			members[1].Equipment = tc.equipment
			_, err := encounter.NewEncounter(cloakSetup(c, members, everyoneStanding{}))
			if tc.message == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorIs(t, err, encounter.ErrBadMember)
			require.ErrorContains(t, err, tc.message)
		})
	}

	t.Run("a prop's item with no id", func(t *testing.T) {
		c := cloakCompiled(t)
		for i := range c.Field.Placed {
			if c.Field.Placed[i].ID == cloakProp {
				c.Field.Placed[i].Item = &encounter.ItemGrant{ID: "", Item: good.Item}
			}
		}
		_, err := encounter.NewEncounter(cloakSetup(c, cloakMembers(c, false, nil), everyoneStanding{}))
		require.ErrorIs(t, err, encounter.ErrNoField)
		require.ErrorContains(t, err, "has an item with no id")
	})
	t.Run("a prop's item that is not an object", func(t *testing.T) {
		c := cloakCompiled(t)
		for i := range c.Field.Placed {
			if c.Field.Placed[i].ID == cloakProp {
				c.Field.Placed[i].Item = &encounter.ItemGrant{ID: "x", Item: json.RawMessage(`"cloak"`)}
			}
		}
		_, err := encounter.NewEncounter(cloakSetup(c, cloakMembers(c, false, nil), everyoneStanding{}))
		require.ErrorIs(t, err, encounter.ErrNoField)
	})
}

// A saved grant that is malformed is refused at load, as at construction.
func TestCustomItems_LoadRefusesAMalformedGrant(t *testing.T) {
	c := cloakCompiled(t)
	raw := saved(t, openCloak(t, c, cloakMembers(c, true, nil), everyoneStanding{}))
	broken := strings.Replace(string(raw), `"equipment":[{"id":"lieutenants-cloak"`, `"equipment":[{"id":""`, 1)
	require.NotEqual(t, string(raw), broken)
	var data encounter.EncounterData
	require.NoError(t, json.Unmarshal([]byte(broken), &data))
	_, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: cloakCapabilities(everyoneStanding{})})
	require.ErrorIs(t, err, encounter.ErrInvalidData)
}

// An item binding adds prop testimony and its sighted notification, not a
// different Hold reply. Everything unrelated to the item's presence and
// observation stays byte-identical (rpg-project#1839).
func TestCustomItems_AnItemPlacementChangesSightNotHold(t *testing.T) {
	c := cloakCompiled(t)
	lieutenant := encounter.MemberID(c.Monsters[0].MemberID)

	run := func(equipped bool) (hold string, story, state []byte, sweeps map[encounter.MemberID]string) {
		cc := cloakCompiled(t)
		if !equipped {
			for i := range cc.Field.Placed {
				cc.Field.Placed[i].Item = nil
			}
		}
		down := &downList{}
		enc := openCloak(t, cc, cloakMembers(cc, equipped, nil), down)
		down.down = []encounter.MemberID{lieutenant}
		_, err := aRound(enc)
		require.NoError(t, err)

		holdOut, holdErr := enc.Hold(&encounter.HoldInput{Member: cloakPlayer, Target: cloakProp, Range: 50})
		hold = string(mustJSON(t, holdOut)) + "|" + errTextOrOK(holdErr)

		beats, err := enc.Story(&encounter.StoryInput{Audience: cloakPlayer})
		require.NoError(t, err)
		if equipped {
			for i := range beats {
				beats[i].Payload = withoutCloakKnowledgeChanged(t, beats[i].Seq, beats[i].Payload)
			}
		}
		story = mustJSON(t, beats)

		// Compare the whole checkpoint after asserting and removing only the
		// known differences, including the new testimony (rpg-project#1839).
		var data encounter.EncounterData
		require.NoError(t, json.Unmarshal(saved(t, enc), &data))
		if equipped {
			assertAndRemoveCloakTestimony(t, &data, cloakPlayer, lieutenant)
			for i := range data.Log.Entries {
				entry := &data.Log.Entries[i]
				entry.Payload = withoutCloakKnowledgeChanged(t, entry.Seq, entry.Payload)
			}
		}
		for i := range data.Members {
			data.Members[i].Equipment = nil
		}
		// The two sites differ by the item the prop is, and by nothing else: so the
		// site's hash differs, and the one beat that names it (the scene's content).
		data.SiteHash = ""
		// ONE TERM OF THE SIGHT SWEEP KEY DIFFERS, and it cannot be subtracted: an
		// item prop is now one the sweep re-reads off the journal, because Loot can
		// take it off the floor (rpg-project#1825), so each observer's key gains
		// `|placed:<id>=<on the floor>@<origin>` — but a key is a SHA-256 of the
		// whole opacity string, so the term cannot be removed from the saved hash.
		// Everything else is compared: the same observers are keyed, and below
		// each observer's key differs between the two sites (the term is there).
		sweeps = data.SightSweeps
		data.SightSweeps = map[encounter.MemberID]string{}
		for id := range sweeps {
			data.SightSweeps[id] = "keyed"
		}
		kept := data.Log.Entries[:0:0]
		for _, entry := range data.Log.Entries {
			if !strings.Contains(string(entry.Payload), "site_hash") {
				kept = append(kept, entry)
			}
		}
		require.Len(t, kept, len(data.Log.Entries)-1, "exactly one beat names the site's hash")
		data.Log.Entries = kept
		state = mustJSON(t, data)
		return hold, story, state, sweeps
	}

	holdWith, storyWith, stateWith, sweepsWith := run(true)
	holdWithout, storyWithout, stateWithout, sweepsWithout := run(false)
	require.Equal(t, holdWithout, holdWith, "holding the prop: the same answer")
	require.Equal(t, string(storyWithout), string(storyWith), "no other changes to the member's story")
	require.Equal(t, string(stateWithout), string(stateWith), "no other changes to the saved encounter")
	require.Contains(t, holdWith, "|", "the hold was asked, and answered")
	require.NotEmpty(t, sweepsWith)
	for id, key := range sweepsWith {
		require.Contains(t, sweepsWithout, id, "the same observers are keyed")
		require.NotEqual(t, sweepsWithout[id], key, "and the item prop's term is in %s's key", id)
	}
}

// withoutCloakKnowledgeChanged asserts exactly what the item adds to the
// fixture's two first-contact beats. The byte comparisons still cover every
// entry, including sequence, audience, tags, and the rest of each payload.
func withoutCloakKnowledgeChanged(t *testing.T, seq uint64, payload []byte) []byte {
	t.Helper()
	switch seq {
	case 5:
		require.Equal(t, `{"beat":"sighted","gained":["scout"],"knowledge_changed":true,"observer":"lieutenant"}`, string(payload))
	case 6:
		require.Equal(t, `{"beat":"sighted","gained":["lieutenant"],"knowledge_changed":true,"observer":"scout"}`, string(payload))
	default:
		return payload
	}
	return []byte(strings.Replace(string(payload), `"knowledge_changed":true,`, "", 1))
}

func assertAndRemoveCloakTestimony(t *testing.T, data *encounter.EncounterData, viewers ...encounter.MemberID) {
	t.Helper()
	const subject = "prop|cloak-on-the-peg"
	const payload = `{
		"placed": {
			"ID": "cloak-on-the-peg",
			"Placement": {
				"Footprint": {"box": {"w": 0.8660254037844387, "d": 0.8660254037844387}},
				"Origin": {"x": -4.330127018922194, "y": 2.165063509461097},
				"Facing": 0, "LocalOffset": {"x": 0, "y": 0}
			},
			"Cells": [{"x": -1, "y": 0}],
			"BlocksMovement": false, "BlocksLineOfSight": false, "Holdable": false, "Lootable": true
		},
		"presentation": {
			"id": "cloak-on-the-peg", "ref": "dnd5e:props:scroll",
			"origin": {"x": -4.330127018922194, "y": 2.165063509461097},
			"elevation": 0, "facing_degrees": 0, "height_scale": 1, "label": "The Lieutenant's Cloak"
		}
	}`
	for _, viewer := range viewers {
		subjects := data.Perception.Intel.Holdings[perception.Qualify("member", viewer)]
		topics := subjects[subject]
		require.Len(t, topics, 1, "%s holds only sight testimony of the prop", viewer)
		h, ok := topics[""]
		require.True(t, ok, "sight testimony uses the default topic")
		require.Equal(t, "sight", string(h.Channel))
		require.Len(t, h.CurrentVia, 1)
		require.Equal(t, "sight", string(h.CurrentVia[0]))
		require.Zero(t, h.Observed)
		require.Zero(t, h.Confirmed)
		require.JSONEq(t, payload, string(h.Payload))
		delete(subjects, subject)
	}
}

func errTextOrOK(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
