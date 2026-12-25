// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// holdings_test.go drives the seam's half of living-world SLICE 2
// (rpg-toolkit#1496; ruled on rpg-project#368): Loot, Hold, the atlas facts
// the wire needs, the three new beats, and the ending that fires when
// somebody walks out of a bound exit carrying the artifact.
//
// conceal_test.go's shape, and for its reason. The composition's own laws —
// the probe law, "a body with nothing gives the same bytes", the transfer
// routine, the drop — are pinned in the encounter suite; what is pinned HERE
// is that they SURVIVE THE SEAM: same secrecy through per-recipient delivery,
// same bytes through translate, with the session's real standing seam
// answering out of real sheets instead of a scripted stand-in.
//
// # The fixture
//
// concealedWorld's geometry with the slice's cast added, everything the
// scenes touch laid out on ONE AUTHORED ROW so adjacency is not a question
// the reader has to answer: in an offset frame, (c,r) and (c±1,r) are
// neighbours whatever the parity of r.
//
//	row 1:  (1) alice   (2) captain   (3) heirloom   (4) bob   (5) chalice
//
// alice and bob are players. The CAPTAIN is a monster who knows the veil —
// the concealed door between the hall and the vault — and who is DOWN,
// because the session's own standing seam reads its stored sheet and the
// sheet says zero. The RELIC and the URN stand inside the concealed vault,
// where the probe-law scenes need them: one holdable, one not, and neither
// visible to anybody standing in the hall.
//
// FRONT-GATE is the authored exit at alice's own cell, and the one the
// scenario binds; SIDE-DOOR is a second authored exit at bob's cell that
// NOTHING binds — the sharper version of "anywhere but the exit" (R9's
// reason is the hole, not the cell).

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	heirloomID = "heirloom"
	chaliceID  = "chalice"
	relicID    = "relic"
	scrollID   = "hall-scroll"
	urnID      = "urn"
	pillarID   = "pillar"
	frontGate  = "front-gate"
	sideDoor   = "side-door"
	recovered  = "recovered"
)

var (
	aliceCell    = cell(1, 1)
	captainCell  = cell(2, 1)
	heirloomCell = cell(3, 1)
	bobCell      = cell(4, 1)
	chaliceCell  = cell(5, 1)

	// Inside the concealed vault: nobody in the hall is shown these cells.
	relicCell = cell(8, 2)
	// scrollCell is beside alice, so reading it needs no walk and no fight.
	scrollCell = cell(1, 1)
	urnCell    = cell(9, 2)

	// In the hall corner, where everybody can see it: the prop that says
	// nothing about being holdable, which is what every prop was before this
	// slice, and the one target ErrNotHoldable is reachable through.
	pillarCell = cell(0, 5)
)

func noBlocking() *bool  { v := false; return &v }
func yesBlocking() *bool { v := true; return &v }

// holdable is a prop somebody can pick up: named, in nobody's way, and saying
// both blocking answers out loud as every prop must.
func holdable(id, ref string, at spatial.Position) encounter.PropInput {
	return encounter.PropInput{
		ID: encounter.PropID(id), Holdable: true, Ref: ref, At: at,
		BlocksMovement: noBlocking(), BlocksLineOfSight: noBlocking(),
	}
}

// scenery is a prop nobody declared holdable — which is every prop that
// existed before this slice.
func scenery(id, ref string, at spatial.Position) encounter.PropInput {
	return encounter.PropInput{
		ID: encounter.PropID(id), Ref: ref, At: at,
		BlocksMovement: yesBlocking(), BlocksLineOfSight: yesBlocking(),
	}
}

// veilMap is the fixture's one intel record: the way through the veil. What
// the captain HOLDS is this id; what it reveals is the field's to say
// (rpg-project#372).
const veilMap = "veil-map"

// fallenFaction is the captain's own side, neutral to the party.
const fallenFaction encounter.FactionID = "fallen"

// heirloomWorld is the fixture described at the top of this file. holds says
// whether the captain was authored holding the veil map — the ONE difference
// the secrecy scenes vary, so that everything else about the two worlds is
// identical by construction rather than by inspection.
func heirloomWorld(holds bool) scene {
	// The captain is a skeleton of its own faction, neutral to the party, so
	// the launch's one look forms no fight with it before start floors its
	// sheet: a captain standing beside two players at full hit points would
	// put all three in a bubble before any scene had run. What makes it a
	// BODY is still only its sheet (see start).
	captain := monsterAt("captain", refs.Monsters.Skeleton().String(), int(captainCell.X), int(captainCell.Y))
	captain.Faction = fallenFaction
	if holds {
		captain.Holds = []string{veilMap}
	}

	return scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(),
			Regions: []encounter.RegionInput{
				rectRegion("hall", 0, 0, 6, 6),
				rectRegion("vault", 6, 0, 6, 6),
			},
			Factions: []encounter.FactionInput{{ID: fallenFaction}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{fallenFaction, encounter.FactionParty}, Stance: encounter.StanceNeutral,
			}},
			Walls:        axialSeam(0),
			Concealments: []encounter.ConcealmentInput{vaultConcealment()},
			Intel: []encounter.IntelRecord{
				// A RECORD NAMES THE SECRET, NOT THE HINGE (rpg-project#490
				// R7). `Reveals.Door` was what this reached for and could
				// never quite say: the map is worth looting because it gives
				// away the VAULT, and a door nothing hides gives away nothing.
				{ID: veilMap, Reveals: encounter.RevealTargets{Concealment: vaultSecret}},
			},
			Doors: []encounter.DoorInput{{
				ID:    "veil",
				Edges: []encounter.DoorEdge{{From: cell(5, 0), To: cell(6, 0)}},
				State: encounter.DoorIsClosed(),
			}},
			Props: []encounter.PropInput{
				holdable(heirloomID, "dnd5e:props:reliquary", heirloomCell),
				holdable(chaliceID, "dnd5e:props:chalice", chaliceCell),
				holdable(relicID, "dnd5e:props:relic", relicCell),
				// A scroll carrying the veil map (design R6): intel a party
				// can reach without a fight, and the shape the walk uses.
				func() encounter.PropInput {
					p := holdable(scrollID, "dnd5e:props:scroll", scrollCell)
					p.Holds = []encounter.IntelID{veilMap}
					return p
				}(),
				scenery(urnID, "dnd5e:props:urn", urnCell),
				scenery(pillarID, "dnd5e:props:pillar", pillarCell),
			},
			Exits: []encounter.FieldExit{
				{ID: frontGate, At: aliceCell},
				{ID: sideDoor, At: bobCell},
			},
		},
		Party:    []sceneSeat{{ID: "alice", At: aliceCell}, {ID: "bob", At: bobCell}},
		Monsters: []dungeonspec.MonsterPlacement{captain},
		Endings: []encounter.EndingInput{{Key: "out", Trigger: encounter.TriggerExternal{}}, {Key: recovered, Trigger: encounter.TriggerExitedHolding{
			Exit: frontGate, Item: heirloomID,
		}}},
	}
}

type HoldingsSuite struct {
	suite.Suite

	stream     *fakeStream
	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager
	// members are the cast; since is, per member, the last beat they held
	// at the last [HoldingsSuite.mark] — what a scene reads after.
	members []string
	since   map[string]uint64
}

func TestHoldingsSuite(t *testing.T) { suite.Run(t, new(HoldingsSuite)) }

// start wires a fresh manager around the fixture and floors the captain's
// sheet at zero, which is what makes the body a body.
func (s *HoldingsSuite) start(knows bool, cast ...*character.Data) {
	s.launchHeirloom(knows, nil, cast...)
}

// launchHeirloom is start with more monsters placed on the board at launch.
func (s *HoldingsSuite) launchHeirloom(
	knows bool, monsters []dungeonspec.MonsterPlacement, cast ...*character.Data,
) *session.LaunchOutput {
	if len(cast) == 0 {
		cast = []*character.Data{sharpEyed("alice"), dullEyed("bob")}
	}
	s.stream = &fakeStream{}
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	s.characters = newFakeCharacters(cast...)

	s.members = s.members[:0]
	for _, c := range cast {
		s.members = append(s.members, c.ID)
	}

	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(s.stream), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters,
		Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	sc := heirloomWorld(knows)
	sc.Monsters = append(sc.Monsters, monsters...)
	launched := launchScene(s.T(), mgr, sc)
	lookAgainLive(s.T(), mgr, s.characters, s.sessions, "sess")

	// THE BODY IS A BODY BECAUSE ITS SHEET SAYS SO. The session's standing
	// seam reads this record, so a captain whose sheet said otherwise would
	// be reported UP — and Loot would refuse with ErrNotDown before any
	// scene got going.
	stored := s.sessions.byID["sess"]
	floored := false
	for i := range stored.NPCs {
		if stored.NPCs[i].ID == "captain" {
			stored.NPCs[i].HitPoints = 0
			floored = true
		}
	}
	s.Require().True(floored, "the launch recorded the captain's sheet")
	// The run is told the captain changed, so it falls here, before any
	// scene: every scene below starts beside a body, as the authored world
	// always did, rather than watching it fall on its first verb.
	_, err = mgr.Recheck(context.Background(), &session.RecheckInput{Session: "sess", Members: []string{"captain"}})
	s.Require().NoError(err)

	s.mark()
	return launched
}

// mark starts a fresh window: every scene read after it ([HoldingsSuite.beats])
// is what each member witnessed from here on.
func (s *HoldingsSuite) mark() {
	s.T().Helper()
	s.since = map[string]uint64{}
	for _, member := range s.members {
		s.since[member] = lastSeq(storyBeats(s.T(), s.mgr, "sess", member))
	}
	s.stream.published = nil
}

// beats is everything one recipient witnessed since the last mark, in order.
func (s *HoldingsSuite) beats(recipient string) []witnessed {
	s.T().Helper()
	since, ok := s.since[recipient]
	s.Require().True(ok, "%s is not in the cast", recipient)
	return storyBeatsAfter(s.T(), s.mgr, "sess", recipient, since)
}

// kinds names the beats one recipient was told about since the last mark, in
// order — the shape most of these scenes assert on, since WHAT reached a
// member and what did not is the whole claim.
func (s *HoldingsSuite) kinds(recipient string) []string {
	return beatNames(s.beats(recipient))
}

// atlasOf is one member's own map.
func (s *HoldingsSuite) atlasOf(member string) *session.Atlas {
	s.T().Helper()
	atlas, err := s.mgr.Atlas(context.Background(), &session.AtlasInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return atlas
}

// propsOf is the supplied renderable prop knowledge, not live world truth.
func (s *HoldingsSuite) propsOf(member string) map[string]session.AtlasProp {
	s.T().Helper()
	return knownCellProps(s.T(), s.mgr, "sess", member)
}

func knownCellProps(t *testing.T, mgr *session.Manager, id, member string) map[string]session.AtlasProp {
	t.Helper()
	atlas, err := mgr.Atlas(context.Background(), &session.AtlasInput{Session: id, Member: member})
	require.NoError(t, err)
	view, err := mgr.View(context.Background(), &session.ViewInput{Session: id, Member: member})
	require.NoError(t, err)
	out := make(map[string]session.AtlasProp)
	for _, prop := range atlas.Props {
		out[prop.ID] = prop
	}
	for _, sighting := range view.Props {
		if sighting.Prop != nil && !sighting.ObservedEmpty {
			out[sighting.Prop.ID] = *sighting.Prop
		}
	}
	return out
}

// propIDs names the props on a member's map, in the order the map lists them.
func propIDs(atlas *session.Atlas) []string {
	out := make([]string, 0, len(atlas.Props))
	for _, p := range atlas.Props {
		out = append(out, p.ID)
	}
	return out
}

// atlasBytes is one member's whole map as bytes — the comparison the secrecy
// scenes make, because "these two are equal" is a claim about every field,
// including ones added after this test was written.
func (s *HoldingsSuite) atlasBytes(member string) string {
	s.T().Helper()
	raw, err := json.Marshal(s.atlasOf(member))
	s.Require().NoError(err)
	return string(raw)
}

// beatOf decodes the one beat named name a recipient witnessed since the last
// mark into v, failing if there is not exactly one.
func (s *HoldingsSuite) beatOf(recipient, name string, v any) {
	s.T().Helper()
	found := beatsNamed(s.beats(recipient), name)
	s.Require().Len(found, 1, "%s should have exactly one %s", recipient, name)
	found[0].decode(s.T(), v)
}

// absolute converts an AUTHORED cell to the dungeon-absolute one every read
// and every beat speaks — the field's own conversion, applied exactly once,
// so a scene's expectation is DERIVED from the fixture rather than echoed
// back from whatever the code produced.
func absolute(p spatial.Position) spatial.Position { return hexCell(int(p.X), int(p.Y)) }

func aliceCellAbsolute() spatial.Position { return absolute(aliceCell) }
func bobCellAbsolute() spatial.Position   { return absolute(bobCell) }

// storyBytes is one member's whole story, as the payload bytes of each beat.
// A stronger claim than the window since the last mark for the secrecy
// scenes: a beat that was there in one run and not the other would itself
// be an oracle.
func (s *HoldingsSuite) storyBytes(member string) string {
	s.T().Helper()
	return payloadBytes(s.T(), storyBeats(s.T(), s.mgr, "sess", member))
}

// payloadBytes is beats' payloads, in order, as one string — the record's own
// sequence and act ids left out, since neither ever reaches a viewer (R30).
func payloadBytes(t *testing.T, beats []witnessed) string {
	t.Helper()
	payloads := make([]json.RawMessage, 0, len(beats))
	for _, beat := range beats {
		payloads = append(payloads, beat.Payload)
	}
	raw, err := json.Marshal(payloads)
	require.NoError(t, err)
	return string(raw)
}
