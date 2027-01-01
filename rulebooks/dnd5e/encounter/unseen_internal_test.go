// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// unseen_internal_test.go is A FIGHT ENDS WHEN THE HUNT IS GIVEN UP
// (rpg-project#2066; unseen.go). Every scene is one room in the dark
// ([lightsUp]) with its fight formed by hand, so who places whom is exactly
// what each test gives its members: sight for a while, then lights out, then
// a memory given up or lost by hand — the composition's own rewrites
// ([Encounter.giveUpSearch], [Encounter.loseMemory]), called directly where a
// driven search would call them. The goblin and the wolf are driven; alice,
// bob and carol are players, so a scene with the goblin in its fight reads
// the goblin's memory and every member's live sight, and a scene of players
// only reads every member's memory.

// keepOrder is the participation answer of a rulebook keeping a one-sided
// order for ordered follow-up (death saves): everyone standing, and
// KeepTurnOrder.
type keepOrder struct{}

func (keepOrder) Standing([]MemberID) ([]MemberID, error) { return nil, nil }

func (keepOrder) Assess(members []MemberID) (*ParticipationAssessment, error) {
	out := testAssessmentFromDown(members, nil)
	out.KeepTurnOrder = true
	return out, nil
}

// shifting is a participation answer a test changes mid-scene: members
// down (out of contact, removed from the fight) and members whose turns
// pass by themselves.
type shifting struct {
	down     map[MemberID]bool
	autoPass map[MemberID]bool
}

func (p *shifting) Standing([]MemberID) ([]MemberID, error) { return nil, nil }

func (p *shifting) Assess(members []MemberID) (*ParticipationAssessment, error) {
	var down []MemberID
	for _, id := range members {
		if p.down[id] {
			down = append(down, id)
		}
	}
	out := testAssessmentFromDown(members, down)
	for i := range out.Members {
		if p.autoPass[out.Members[i].Member] {
			out.Members[i].Turn = TurnParticipationAutoPass
		}
	}
	return out, nil
}

type unseenScene struct {
	participation Participation
	// renegade puts bob in a faction hostile to the party: a player the
	// players fight.
	renegade bool
	// wolfNextDoor puts a wolf beside carol, behind the wall.
	wolfNextDoor bool
	// announcer hears the boundaries; nil is nobody listening.
	announcer Announcer
	// driver, mover and sheets replace the passing driver, the quiet mover
	// and zero sheets when set.
	driver Driver
	mover  Mover
	sheets Sheets
}

func unseenCaps(sc unseenScene) Capabilities {
	participation := sc.participation
	if participation == nil {
		participation = everyoneStanding{}
	}
	var announcer Announcer = quietAnnouncer{}
	if sc.announcer != nil {
		announcer = sc.announcer
	}
	var driver Driver = passDriver{}
	if sc.driver != nil {
		driver = sc.driver
	}
	var mover Mover = quietMover{}
	if sc.mover != nil {
		mover = sc.mover
	}
	var sheets Sheets = zeroSheets{}
	if sc.sheets != nil {
		sheets = sc.sheets
	}
	return Capabilities{
		Sight: &lightsUp{}, Equipment: UnobservedEquipment{}, HeldStatuses: UnobservedEquipment{},
		Sheets: sheets, Participation: participation, Initiative: orderAsGiven{},
		Driver: driver, Actors: Actors{Striker: passStriker{}, Mover: mover, Announcer: announcer},
	}
}

// newUnseenEnc is players alice and bob and a goblin in one dark room, and
// carol behind a sealed wall in the next, to join by hand.
func newUnseenEnc(t *testing.T, sc unseenScene) *Encounter {
	t.Helper()
	field := FieldInput{
		Canvas:  CanvasInput{Void: VoidIsOpaque(), Orientation: HexesArePointyTop()},
		Regions: []RegionInput{rectRegion("r1", 0, 0, 8, 8), rectRegion("r2", 8, 0, 8, 8)}, Walls: sealedSeam(7, 8),
	}
	bob := MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 1}}
	if sc.renegade {
		field.Factions = []FactionInput{{ID: "renegades"}}
		field.Dispositions = []DispositionInput{{Between: [2]FactionID{FactionParty, "renegades"}, Stance: StanceHostile}}
		bob.Faction = "renegades"
	}
	members := []MemberInput{
		{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
		bob,
		{ID: "goblin", Kind: KindMonster, Position: spatial.Position{X: 5, Y: 6}},
		{ID: "carol", Kind: KindPlayer, Position: spatial.Position{X: 12, Y: 1}},
	}
	if sc.wolfNextDoor {
		members = append(members, MemberInput{ID: "wolf", Kind: KindMonster, Position: spatial.Position{X: 13, Y: 6}})
	}
	enc, err := NewEncounter(&SetupInput{
		Field:        field,
		Members:      members,
		Endings:      []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: unseenCaps(sc),
	})
	require.NoError(t, err)
	return enc
}

func formUnseen(t *testing.T, enc *Encounter, order ...MemberID) {
	t.Helper()
	_, err := enc.form(&FormInput{Order: order})
	require.NoError(t, err)
}

func clockOf(t *testing.T, enc *Encounter, member MemberID) ClockKind {
	t.Helper()
	out, err := enc.ClockOf(&ClockOfInput{Member: member})
	require.NoError(t, err)
	return out.Kind
}

func endTurnOf(t *testing.T, enc *Encounter, member MemberID) {
	t.Helper()
	_, err := enc.EndTurn(&EndTurnInput{Member: member})
	require.NoError(t, err, "end turn %q", member)
}

// endedCauses is every fight-ended beat's cause, in order.
func endedCauses(t *testing.T, enc *Encounter) []string {
	t.Helper()
	var out []string
	for _, beat := range beatsTagged(t, enc, BeatFightEnded) {
		cause, _ := beat["cause"].(string)
		out = append(out, cause)
	}
	return out
}

// placeOf is the observer's own sight testimony state of the subject.
func placeOf(t *testing.T, enc *Encounter, observer, subject MemberID) LocationState {
	t.Helper()
	holdings, err := enc.memberIntel(observer)
	require.NoError(t, err)
	for _, h := range holdings {
		if MemberID(h.Subject) == subject {
			testimony, ok := DecodeSightTestimony(h.Payload)
			require.True(t, ok)
			return testimony.State
		}
	}
	require.FailNow(t, "no testimony", "%s holds nothing of %s", observer, subject)
	return ""
}

// sawThenDark lights the named members long enough to see each other, then
// puts the lights out: each holds what it saw as a remembered place.
func sawThenDark(t *testing.T, enc *Encounter, members ...MemberID) {
	t.Helper()
	lightUp(t, enc, members...)
	lightsOut(t, enc)
}

func roundTrip(t *testing.T, enc *Encounter, sc unseenScene) *Encounter {
	t.Helper()
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var saved EncounterData
	require.NoError(t, json.Unmarshal(raw, &saved))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: saved, Capabilities: unseenCaps(sc)})
	require.NoError(t, err)
	return loaded
}

// Catches a fight nobody places anybody in held forever, and one ended
// early: in the dark from the start, nobody holds anything; after alice's
// turn the fight goes on, and once bob and the goblin have had theirs it is
// over, told once with the cause `unseen`, and everyone is back on the world
// clock.
func TestAFightNobodyPlacesAnybodyInEndsOnceEveryMemberHasHadATurn(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")

	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "one turn of three is not every member's")
	require.Empty(t, endedCauses(t, enc))

	endTurnOf(t, enc, "bob")
	for _, m := range []MemberID{"alice", "bob", "goblin"} {
		require.Equal(t, ClockWorld, clockOf(t, enc, m), m)
	}
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches Unknown counted as a place, and a remembered place not counted:
// the three see each other, then the dark. Each remembers the other side
// (Known) and the fight goes on for rounds; once every one of those memories
// is given up (Unknown), a round later it is over.
func TestOnlyUnknownLetsItEnd(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")
	sawThenDark(t, enc, "alice", "bob", "goblin")
	players := []MemberID{"alice", "bob"}
	for _, player := range players {
		require.Equal(t, LocationKnown, placeOf(t, enc, player, "goblin"), "precondition: %s remembers it", player)
		require.Equal(t, LocationKnown, placeOf(t, enc, "goblin", player), "precondition: it remembers %s", player)
	}

	for range 3 {
		endTurnOf(t, enc, "alice")
		endTurnOf(t, enc, "bob")
	}
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "a remembered place keeps the fight")

	for _, player := range players {
		require.NoError(t, enc.giveUpSearch(player, "goblin"))
		require.NoError(t, enc.giveUpSearch("goblin", player))
		require.Equal(t, LocationUnknown, placeOf(t, enc, player, "goblin"), "precondition")
		require.Equal(t, LocationUnknown, placeOf(t, enc, "goblin", player), "precondition")
	}
	endTurnOf(t, enc, "alice")
	endTurnOf(t, enc, "bob")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches a search (Lost) not counted, a give-up not ending it, and an end
// before every member's turn after the give-up: the players have given the
// goblin up; the goblin has lost both of them and searches. While it
// searches the fight goes on; once it gives up, the fight ends when bob and
// the goblin have had their turns after alice's — not on alice's alone.
// Alice and bob still remember each other (Known): an ally's place keeps
// nothing.
func TestASearchKeepsItUntilItIsGivenUp(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")
	sawThenDark(t, enc, "alice", "bob", "goblin")
	for _, player := range []MemberID{"alice", "bob"} {
		require.NoError(t, enc.giveUpSearch(player, "goblin"))
		require.NoError(t, enc.loseMemory("goblin", player))
		require.Equal(t, LocationLost, placeOf(t, enc, "goblin", player), "precondition: it searches for %s", player)
	}
	require.Equal(t, LocationKnown, placeOf(t, enc, "alice", "bob"), "precondition: allies remember each other")

	for range 2 {
		endTurnOf(t, enc, "alice")
		endTurnOf(t, enc, "bob")
	}
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "a search keeps the fight")

	require.NoError(t, enc.giveUpSearch("goblin", "alice"))
	require.NoError(t, enc.giveUpSearch("goblin", "bob"))
	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "not before every member has had its turn since")
	endTurnOf(t, enc, "bob")
	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "over after the round the search was given up in")
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches the count measured against the order as it was: after alice's turn
// carol joins; the fight is not over when bob and the goblin have had their
// turns, only once carol has had hers too.
func TestAMemberWhoJoinsMidCountIsWaitedFor(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")
	endTurnOf(t, enc, "alice")

	_, err := enc.Transfer(&TransferInput{Member: "carol", To: ClockTurn})
	require.NoError(t, err)
	order, err := enc.bubbles[0].Order()
	require.NoError(t, err)
	require.Len(t, order, 4, "precondition: carol joined")

	endTurnOf(t, enc, "bob")
	require.Equal(t, ClockTurn, clockOf(t, enc, "carol"), "three turns of four: alice's, bob's, the goblin's")
	d := enc.bubbles[0].ToData()
	require.EqualValues(t, "carol", d.Order[d.ActiveIdx], "precondition: carol's turn is next")
	endTurnOf(t, enc, "carol")
	require.Equal(t, ClockWorld, clockOf(t, enc, "carol"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches the count lost at the storage boundary: a host loads the encounter
// per verb. Alice ends her turn, the encounter is saved and loaded, and the
// fight ends when bob and the goblin have had theirs — the turn counted
// before the save still counts.
func TestTheCountSurvivesASaveAndALoad(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")
	endTurnOf(t, enc, "alice")

	loaded := roundTrip(t, enc, unseenScene{})
	endTurnOf(t, loaded, "bob")

	require.Equal(t, ClockWorld, clockOf(t, loaded, "alice"))
}

// Catches blows not counting: nobody places anybody, but alice swings at the
// goblin every turn. A fight in which blows land is not over; the round
// after the last swing, it is.
func TestBlowsKeepItGoingWhenNobodyPlacesAnybody(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")
	swing := func(e *Encounter) {
		_, err := recordOne(e, &RecordInput{Kind: OutcomeMissed, Actor: "alice", Targets: []MemberID{"goblin"}})
		require.NoError(t, err)
	}

	for range 3 {
		swing(enc)
		endTurnOf(t, enc, "alice")
	}
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "she swung every turn")

	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "a round with no blow, and it is over")
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches the blow forgotten between verbs: alice swings in one verb and
// ends her turn in the next, after a save and a load. Her turn ends as
// contact, so the goblin's turn alone does not end it.
func TestABlowEarlierInTheTurnSurvivesASaveAndALoad(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")
	_, err := recordOne(enc, &RecordInput{Kind: OutcomeMissed, Actor: "alice", Targets: []MemberID{"goblin"}})
	require.NoError(t, err)

	loaded := roundTrip(t, enc, unseenScene{})
	endTurnOf(t, loaded, "alice")

	require.Equal(t, ClockTurn, clockOf(t, loaded, "alice"), "her turn ended as contact; one unseen turn is not every member's")
}

// Catches the rule reading kinds instead of sides: alice fights bob, a player
// of a faction hostile to the party, and neither places the other. It ends
// as any fight does.
func TestAFightOfAPlayerAgainstAPlayerNobodyPlacesEnds(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{renegade: true})
	require.True(t, enc.opposed("alice", "bob"), "precondition: bob is hostile to the party")
	formUnseen(t, enc, "alice", "bob")

	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"))
	endTurnOf(t, enc, "bob")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches the rule ending an order the rulebook keeps (death saves): with
// KeepTurnOrder, nobody placing anybody ends nothing.
func TestKeepTurnOrderKeepsAFightNobodyPlacesAnybodyIn(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{participation: keepOrder{}})
	formUnseen(t, enc, "alice", "bob", "goblin")

	for range 3 {
		endTurnOf(t, enc, "alice")
		endTurnOf(t, enc, "bob")
	}

	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"))
	require.Empty(t, endedCauses(t, enc))
}

// Catches the fight coming straight back: a fight that ended here ended with
// nobody in sight of anybody, and formation reads only first contact, so
// looking again starts nothing. A new sighting does: that is the next fight,
// formed as any is.
func TestItDoesNotReFormUntilSomebodyIsSeen(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")
	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "precondition: it ended")

	_, formed, err := enc.refreshSight(enc.rosterIDs())
	require.NoError(t, err)
	require.Nil(t, formed, "looking again in the dark forms nothing")
	require.Empty(t, enc.bubbles)

	lightUp(t, enc, "alice", "goblin")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "a new sighting is a new fight")
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc), "the old one ended once")
}

// Catches a member in sight not counted: alice sees the goblin, which sees
// nothing. Her sighting places it, so the fight goes on.
func TestOneSideSeeingKeepsItGoing(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")
	lightUp(t, enc, "alice")
	require.Equal(t, LocationKnown, placeOf(t, enc, "alice", "goblin"), "precondition: a sighting places its subject")

	for range 3 {
		endTurnOf(t, enc, "alice")
	}

	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"))
	require.Empty(t, endedCauses(t, enc))
}

// Catches a turn that passes by itself not counted: bob's turns auto-pass
// (a rulebook's reason). One EndTurn of alice runs hers, bob's and the
// goblin's, and that is every member's: over.
func TestAnAutoPassedTurnCounts(t *testing.T) {
	sc := unseenScene{participation: &shifting{autoPass: map[MemberID]bool{"bob": true}}}
	enc := newUnseenEnc(t, sc)
	formUnseen(t, enc, "alice", "bob", "goblin")

	endTurnOf(t, enc, "alice")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches a downed opponent's place counted: alice saw the goblin and
// remembers it; it goes down and out of the fight, and the wolf behind the
// wall, which nobody places, is what she fights now. Her memory of the
// goblin keeps nothing, so once she and the wolf have had their turns it is
// over.
func TestAPlaceForAnOpponentOutOfContactKeepsNothing(t *testing.T) {
	part := &shifting{down: map[MemberID]bool{}}
	enc := newUnseenEnc(t, unseenScene{participation: part, wolfNextDoor: true})
	formUnseen(t, enc, "alice", "goblin", "wolf")
	sawThenDark(t, enc, "alice")
	require.Equal(t, LocationKnown, placeOf(t, enc, "alice", "goblin"), "precondition: she remembers the goblin")
	part.down["goblin"] = true

	endTurnOf(t, enc, "alice")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches a blow counted only by its actor's fight: the wolf, in no fight
// and on the goblin's own side, swings at the goblin every turn. An allied
// pair is not turned and forms no fight (rpg-project#493 R3: "friendly fire
// is not betrayal in this cut"), so the wolf stays out — and a blow ON a
// member is contact too.
func TestABlowOnAMemberFromOutsideKeepsItGoing(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{wolfNextDoor: true})
	formUnseen(t, enc, "alice", "goblin")

	for range 3 {
		_, err := recordOne(enc, &RecordInput{Kind: OutcomeMissed, Actor: "wolf", Targets: []MemberID{"goblin"}})
		require.NoError(t, err)
		require.Equal(t, ClockWorld, clockOf(t, enc, "wolf"), "precondition: the wolf is in no fight")
		endTurnOf(t, enc, "alice")
	}

	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"))
}

// Catches a blow from outside a fight that leaves its striker outside
// (rpg-project#2066, Kirk: "we have to ensure we can do things"): carol,
// behind a sealed wall, in no fight, misses the goblin in alice's. The blow
// is contact, so she is in the fight it landed in, and it goes on.
func TestABlowFromOutsideBringsTheStrikerIn(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")

	_, err := recordOne(enc, &RecordInput{Kind: OutcomeMissed, Actor: "carol", Targets: []MemberID{"goblin"}})
	require.NoError(t, err)

	require.Equal(t, ClockTurn, clockOf(t, enc, "carol"), "the blow brought her in")
	order, err := enc.bubbles[0].Order()
	require.NoError(t, err)
	require.Contains(t, order, core.EntityID("carol"))
	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "the fight a blow landed in goes on")
}

// Catches a saved count naming a member the fight does not hold, loaded as
// if it were a turn that member ended.
func TestASavedQuietTurnOfAStrangerIsRefused(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")
	data := enc.ToData()
	data.Initiative[0].QuietTurns = []MemberID{"carol"}

	_, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: unseenCaps(unseenScene{})})

	require.ErrorIs(t, err, ErrInvalidData)
}

// Catches a pair parted by an ended hunt left standing in plain sight with no
// fight (Kirk, rpg-project#2066: "seeing an enemy can start a fight. we have
// to ensure we can do things"): the three saw each other, gave each other up
// and parted. When they see each other again it is contact, as first contact
// is — the reacquired opponent forms the next fight.
func TestSeeingAgainAfterAnEndedHuntFormsAFight(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")
	sawThenDark(t, enc, "alice", "bob", "goblin")
	for _, player := range []MemberID{"alice", "bob"} {
		require.NoError(t, enc.giveUpSearch("goblin", player))
	}
	endTurnOf(t, enc, "alice")
	endTurnOf(t, enc, "bob")
	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "precondition: it ended")

	lightUp(t, enc, "alice", "bob", "goblin")

	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "seeing an enemy again starts a fight")
	require.Equal(t, ClockTurn, clockOf(t, enc, "goblin"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc), "the old one ended once")
}

// Catches a reacquisition that forms a fight the goblin never sees: after
// the ended hunt alice alone sees again, the goblin does not see her. That is
// the drop, as at first contact — she stays hidden and no fight forms.
func TestSeeingAgainUnseenAfterAnEndedHuntFormsNothing(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")
	sawThenDark(t, enc, "alice", "goblin")
	for _, player := range []MemberID{"alice", "bob"} {
		require.NoError(t, enc.giveUpSearch("goblin", player), "it saw bob too, who joined, and gives him up")
	}
	endTurnOf(t, enc, "alice")
	endTurnOf(t, enc, "bob")
	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "precondition: it ended")

	lightUp(t, enc, "alice")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "the goblin never saw her: no fight")
	require.Empty(t, enc.bubbles)
}

// Catches the watcher left unable to start what she sees (rpg-project#2066,
// Kirk: "seeing an enemy can start a fight. we have to ensure we can do
// things"; the hidden watcher, kept by his ruling): the goblin gave alice up
// and the fight ended; she sees it again from the dark and it does not see
// her, which forms nothing. She strikes the goblin that gave her up — a hit
// or a miss — and the blow is the contact: a fight forms with both in it.
func TestTheWatcherStrikesTheGoblinThatGaveHerUp(t *testing.T) {
	for _, kind := range []OutcomeKind{OutcomeStruck, OutcomeMissed} {
		t.Run(string(kind), func(t *testing.T) {
			enc := newUnseenEnc(t, unseenScene{})
			formUnseen(t, enc, "alice", "goblin")
			sawThenDark(t, enc, "alice", "goblin")
			for _, player := range []MemberID{"alice", "bob"} {
				require.NoError(t, enc.giveUpSearch("goblin", player), "it saw bob too, who joined, and gives him up")
			}
			endTurnOf(t, enc, "alice")
			endTurnOf(t, enc, "bob")
			require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "precondition: it ended")
			lightUp(t, enc, "alice")
			require.Empty(t, enc.bubbles, "precondition: watching from the dark forms nothing")

			in := &RecordInput{Kind: kind, Actor: "alice", Targets: []MemberID{"goblin"}}
			if kind == OutcomeStruck {
				in.Values = map[OutcomeValue]int{ValueAmount: 3}
			}
			_, err := recordOne(enc, in)
			require.NoError(t, err)

			require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "her blow starts a fight")
			require.Equal(t, ClockTurn, clockOf(t, enc, "goblin"))
		})
	}
}

// Catches a player's memory holding a fight nobody hunts in (rpg-project#2066,
// Kirk: "combat is over when they go back to their patrol"): the three saw
// each other, then the dark; the goblin gives both players up, while each
// player still remembers it where it stood (Known, a ghost — her own look
// has not seen that cell empty). The players' memory is not the hunt: a
// round later the fight is over.
func TestAPlayersMemoryDoesNotHoldAFightTheHuntGaveUp(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")
	sawThenDark(t, enc, "alice", "bob", "goblin")
	for _, player := range []MemberID{"alice", "bob"} {
		require.NoError(t, enc.giveUpSearch("goblin", player))
		require.Equal(t, LocationKnown, placeOf(t, enc, player, "goblin"), "precondition: %s still remembers it", player)
	}

	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "not before every member has had a turn")
	endTurnOf(t, enc, "bob")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
	require.Equal(t, LocationKnown, placeOf(t, enc, "alice", "goblin"), "her memory is not rewritten, only not read")
}

// Catches the narrowed read applied to a fight with no driven member in it:
// alice fights bob, a renegade player, and each remembers the other. With no
// driven member to hunt, every member's memory is read, as before the
// narrowing — the whole-round rule — so the fight goes on.
func TestAFightWithNoDrivenMemberReadsEveryMemory(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{renegade: true})
	formUnseen(t, enc, "alice", "bob")
	sawThenDark(t, enc, "alice", "bob")
	require.Equal(t, LocationKnown, placeOf(t, enc, "alice", "bob"), "precondition")

	for range 3 {
		endTurnOf(t, enc, "alice")
		endTurnOf(t, enc, "bob")
	}

	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"))
	require.Empty(t, endedCauses(t, enc))
}

// Catches the count ending a fight before a remaining member has had a turn
// (review m1): alice and carol end their turns, carol leaves, and bob ends
// his. Three turns for three members, but the goblin has had none since:
// the fight goes on through the goblin's turn and ends after it.
func TestALeaverDoesNotEndItBeforeTheRestHaveHadATurn(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "carol", "bob", "goblin")
	endTurnOf(t, enc, "alice")
	endTurnOf(t, enc, "carol")
	_, err := enc.Transfer(&TransferInput{Member: "carol", To: ClockWorld})
	require.NoError(t, err)

	endTurnOf(t, enc, "bob")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "over once the goblin has had its turn")
	story, err := enc.Story(&StoryInput{Audience: "alice"})
	require.NoError(t, err)
	var order []string
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		switch beat["beat"] {
		case BeatFightEnded:
			order = append(order, "ended")
		case BeatTurnEnded:
			order = append(order, beat["member"].(string))
		}
	}
	require.Equal(t, []string{"alice", "carol", "bob", "goblin", "ended"}, order)
}

// heardBoundaries keeps every boundary announced, in order.
type heardBoundaries struct{ heard []Boundary }

func (h *heardBoundaries) Announce(_ context.Context, _ *Encounter, crossed []Boundary) error {
	h.heard = append(h.heard, crossed...)
	return nil
}

// Catches a turn announced that nobody takes (review m3): the fight ends at
// the goblin's turn's end, so alice's next turn never starts — the last
// boundaries heard are the goblin's turn ending and the fight ending, with
// no turn start between them.
func TestTheEndingAnnouncesNoTurnNobodyTakes(t *testing.T) {
	heard := &heardBoundaries{}
	enc := newUnseenEnc(t, unseenScene{announcer: heard})
	formUnseen(t, enc, "alice", "goblin")
	heard.heard = nil

	endTurnOf(t, enc, "alice")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "precondition: it ended")
	var kinds []string
	for _, b := range heard.heard {
		switch b.Kind {
		case TurnStarted, TurnEnded, CombatEnded:
			kinds = append(kinds, string(b.Kind)+":"+string(b.Subject))
		}
	}
	require.Equal(t, []string{
		string(TurnEnded) + ":alice", string(TurnStarted) + ":goblin", string(TurnEnded) + ":goblin",
		string(CombatEnded) + ":alice", string(CombatEnded) + ":goblin",
	}, kinds)
}

// Catches sight gained with nobody moving left unread (review m2): the
// goblin's eyes come back (a light lit, a blindness lapsing) with no step to
// look again. At the boundary the fight would end on, one last look sees
// alice, and the fight goes on.
func TestALastLookBeforeTheEndReadsSightGainedStandingStill(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "bob", "goblin")
	sight, ok := enc.sight.(*lightsUp)
	require.True(t, ok)
	sight.seeing = map[MemberID]bool{"goblin": true}

	endTurnOf(t, enc, "alice")
	endTurnOf(t, enc, "bob")

	order, err := enc.bubbles[0].Order()
	require.NoError(t, err)
	require.Len(t, order, 3, "precondition: the look pulled nobody in")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "the goblin sees her: the hunt is on")
	require.Equal(t, LocationKnown, placeOf(t, enc, "goblin", "alice"))
	require.Empty(t, endedCauses(t, enc))
}

// Catches a hunt between two quiet turns left out of the count: alice ends a
// quiet turn; bob, a renegade player, remembers her when his turn ends (the
// hunt is on), gives her up, and she remembers him when hers ends (on again).
// Once both have given each other up, bob's quiet turn is the only one since:
// alice's earlier one does not count, and the fight goes on until hers.
func TestAHuntBetweenQuietTurnsStartsTheCountAgain(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{renegade: true})
	formUnseen(t, enc, "alice", "bob")
	endTurnOf(t, enc, "alice")

	sawThenDark(t, enc, "bob")
	require.NoError(t, enc.giveUpSearch("bob", "goblin"), "the goblin, out of this fight, is no part of it")
	require.Equal(t, LocationKnown, placeOf(t, enc, "bob", "alice"), "precondition: he remembers her")
	endTurnOf(t, enc, "bob")
	require.NoError(t, enc.giveUpSearch("bob", "alice"))
	sawThenDark(t, enc, "alice")
	require.NoError(t, enc.giveUpSearch("alice", "goblin"))
	endTurnOf(t, enc, "alice")
	require.NoError(t, enc.giveUpSearch("alice", "bob"))

	endTurnOf(t, enc, "bob")

	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "one quiet turn since the hunt, of two members")
	require.Empty(t, endedCauses(t, enc))
	endTurnOf(t, enc, "alice")
	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "and both, a round on")
}

// Catches a place told rather than seen read as the hunt: the goblin is told
// where alice stands (a report on another channel than sight). The hunt is
// what its own eyes hold (rpg-project#668 R3), so a round later it is over.
func TestAPlaceToldIsNotTheHunt(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "goblin")
	payload, err := EncodeSightTestimony(SightTestimony{State: LocationKnown, Position: spatial.Position{X: 1, Y: 1}})
	require.NoError(t, err)
	_, err = enc.intelLog.Report(perception.ReportInput{
		Observer: sightMember("goblin"), Channel: "told", At: 1,
		Reports: []perception.Presence{{ID: "alice", Payload: payload}},
	})
	require.NoError(t, err)

	endTurnOf(t, enc, "alice")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// Catches an ally's place read as the hunt: alice and carol fight bob, a
// renegade player, with no driven member, so every memory is read. Alice
// remembers carol and has given bob up: an ally's place hunts nobody, and a
// round later it is over.
func TestAnAllysPlaceIsNotTheHunt(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{renegade: true})
	formUnseen(t, enc, "alice", "carol", "bob")
	sawThenDark(t, enc, "alice")
	for _, gone := range []MemberID{"bob", "goblin"} {
		require.NoError(t, enc.giveUpSearch("alice", gone))
	}
	// Behind the wall carol is never seen; alice is told by sight where she
	// stands, as a look would leave it.
	payload, err := EncodeSightTestimony(SightTestimony{State: LocationKnown, Position: spatial.Position{X: 12, Y: 1}})
	require.NoError(t, err)
	_, err = enc.intelLog.Report(perception.ReportInput{
		Observer: sightMember("alice"), Channel: perception.Sight, At: 1,
		Reports: []perception.Presence{{ID: sightMember("carol"), Payload: payload}},
	})
	require.NoError(t, err)
	require.Equal(t, LocationKnown, placeOf(t, enc, "alice", "carol"), "precondition: allies remember each other")

	endTurnOf(t, enc, "alice")
	endTurnOf(t, enc, "carol")
	endTurnOf(t, enc, "bob")

	require.Equal(t, ClockWorld, clockOf(t, enc, "alice"))
	require.Equal(t, []string{string(DissolveByUnseen)}, endedCauses(t, enc))
}

// outOfContact is a participation answer with members kept in the order but
// out of contact (unconscious, say), their turns passing by themselves.
type outOfContact map[MemberID]bool

func (outOfContact) Standing([]MemberID) ([]MemberID, error) { return nil, nil }

func (o outOfContact) Assess(members []MemberID) (*ParticipationAssessment, error) {
	out := testAssessmentFromDown(members, nil)
	for i := range out.Members {
		if o[out.Members[i].Member] {
			out.Members[i].Contact = false
			out.Members[i].Turn = TurnParticipationAutoPass
		}
	}
	return out, nil
}

// Catches a driven member out of contact counted as the fight's hunter: the
// goblin is kept in the order but out of contact, so the fight of alice
// against bob, a renegade player, has no driven member in it, and every
// memory is read — alice remembers bob, and it goes on.
func TestADrivenMemberOutOfContactHuntsNobody(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{renegade: true, participation: outOfContact{"goblin": true}})
	formUnseen(t, enc, "alice", "bob", "goblin")
	sawThenDark(t, enc, "alice")
	require.NoError(t, enc.giveUpSearch("alice", "goblin"))
	require.Equal(t, LocationKnown, placeOf(t, enc, "alice", "bob"), "precondition: she remembers him")

	for range 3 {
		endTurnOf(t, enc, "alice")
		endTurnOf(t, enc, "bob")
	}

	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"))
	require.Empty(t, endedCauses(t, enc))
}

// Catches a saved count that still names a member who left: alice and carol
// end their turns, carol leaves the fight, and the encounter is saved and
// loaded. The count keeps only members still in the fight, so the world
// loads (a saved quiet turn of a stranger is refused).
func TestASaveAfterALeaverLoads(t *testing.T) {
	enc := newUnseenEnc(t, unseenScene{})
	formUnseen(t, enc, "alice", "carol", "bob", "goblin")
	endTurnOf(t, enc, "alice")
	endTurnOf(t, enc, "carol")
	_, err := enc.Transfer(&TransferInput{Member: "carol", To: ClockWorld})
	require.NoError(t, err)

	loaded := roundTrip(t, enc, unseenScene{})

	endTurnOf(t, loaded, "bob")
	require.Equal(t, ClockWorld, clockOf(t, loaded, "alice"), "the count survived: over after the goblin's turn")
}

// lastTurnEnded is the story's last turn-ended beat.
func lastTurnEnded(t *testing.T, enc *Encounter) map[string]any {
	t.Helper()
	ended := beatsTagged(t, enc, BeatTurnEnded)
	require.NotEmpty(t, ended)
	return ended[len(ended)-1]
}

// Catches a turn end the fight ends on telling a next turn and a wrapped
// round that never start: whether the ending turn is the caller's own, a
// driven one or one that passes by itself, its turn-ended beat names no next
// member and the caller is told no round wrapped.
func TestTheEndingTurnTellsNoNextTurnAndNoWrap(t *testing.T) {
	for _, tc := range []struct {
		name  string
		order []MemberID
		sc    unseenScene
	}{
		{"the caller's own", []MemberID{"goblin", "alice"}, unseenScene{}},
		{"a driven turn", []MemberID{"alice", "goblin"}, unseenScene{}},
		{"a turn that passes", []MemberID{"alice", "goblin"}, unseenScene{participation: &shifting{autoPass: map[MemberID]bool{"goblin": true}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enc := newUnseenEnc(t, tc.sc)
			formUnseen(t, enc, tc.order...)

			out, err := enc.EndTurn(&EndTurnInput{Member: "alice"})
			require.NoError(t, err)

			require.Equal(t, ClockWorld, clockOf(t, enc, "alice"), "precondition: it ended")
			last := lastTurnEnded(t, enc)
			require.Equal(t, string(tc.order[len(tc.order)-1]), last["member"], "precondition: the round's last turn")
			require.NotContains(t, last, "next", "no next turn starts")
			require.False(t, out.RoundWrapped, "no next round starts")
		})
	}
}

// Catches the last look's news lost before it reaches the caller: the
// goblin's eyes come back with nobody moving, and the look before the end
// sees alice. Whether the boundary it is taken at is the caller's own turn,
// a driven turn or one that passes by itself, what it saw reaches the
// caller's IntelDeltas.
func TestTheLastLooksDeltasReachTheCaller(t *testing.T) {
	for _, tc := range []struct {
		name  string
		order []MemberID
		sc    unseenScene
	}{
		{"the caller's own", []MemberID{"goblin", "bob", "alice"}, unseenScene{}},
		{"a driven turn", []MemberID{"bob", "alice", "goblin"}, unseenScene{}},
		{"a turn that passes", []MemberID{"bob", "alice", "goblin"}, unseenScene{participation: &shifting{autoPass: map[MemberID]bool{"goblin": true}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			enc := newUnseenEnc(t, tc.sc)
			formUnseen(t, enc, tc.order...)
			if active, err := enc.bubbles[0].Active(); err == nil && active == "bob" {
				endTurnOf(t, enc, "bob")
			}
			sight, ok := enc.sight.(*lightsUp)
			require.True(t, ok)
			sight.seeing = map[MemberID]bool{"goblin": true}

			out, err := enc.EndTurn(&EndTurnInput{Member: "alice"})
			require.NoError(t, err)

			require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "precondition: the look found the hunt")
			delta := out.IntelDeltas["goblin"]
			require.NotNil(t, delta, "the goblin's look reaches the caller")
			var seen []MemberID
			for _, p := range delta.FirstContact {
				seen = append(seen, MemberID(p.ID))
			}
			require.Contains(t, seen, MemberID("alice"))
		})
	}
}

// pausesOnce is a mover that asks somebody about its first step, then lets
// every step happen.
type pausesOnce struct{ calls int }

func (m *pausesOnce) Move(context.Context, *Encounter, MoveStep) error {
	m.calls++
	if m.calls == 1 {
		return &StepPausedError{Windows: []PausedWindow{{Audience: "alice"}}}
	}
	return nil
}

// routedOnce walks its member toward a cell, once: a turn whose walk is the
// whole of it, so its resume ends the turn ([Routed]).
type routedOnce struct{ to spatial.Position }

func (d routedOnce) Act(MonsterView) (Decision, error) {
	return Decision{Intent: Routed{Policy: MoveToward, AnchorAt: &d.to, Kind: MoveOwn,
		Cause: core.Ref{Module: "dnd5e", Type: "conditions", ID: "commanded"}}}, nil
}

// lightsAtTheHunt gives the goblin its eyes back when standing is asked
// with the goblin already on the cell its walk ends on: after the walk and
// its own look, when the turn's end reads the hunt.
type lightsAtTheHunt struct {
	everyoneStanding
	enc   *Encounter
	sight *lightsUp
	at    spatial.Position
}

func (p *lightsAtTheHunt) Assess(members []MemberID) (*ParticipationAssessment, error) {
	if p.enc != nil {
		if m, ok := p.enc.members["goblin"]; ok {
			if cell, err := p.enc.cellOf(m); err == nil && cell == p.at {
				p.sight.seeing = map[MemberID]bool{"goblin": true}
			}
		}
	}
	return p.everyoneStanding.Assess(members)
}

// Catches the last look's news lost when a paused driven turn is finished
// by Resume (the review of rpg-toolkit#3292; pause.go's endDrivenTurn): the
// goblin's walk pauses on a window, and its eyes come back with nobody
// moving after the walk is done. The look before the end sees alice, and
// what it saw reaches Resume's IntelDeltas.
func TestAResumedDrivenTurnsLastLookReachesTheCaller(t *testing.T) {
	to := spatial.Position{X: 5, Y: 4}
	assess := &lightsAtTheHunt{at: to}
	enc := newUnseenEnc(t, unseenScene{
		participation: assess,
		driver:        routedOnce{to: to},
		mover:         &pausesOnce{},
		sheets:        sheetFacts{"goblin": {SpeedFeet: 30}, "alice": {}, "bob": {}, "carol": {}},
	})
	sight, ok := enc.sight.(*lightsUp)
	require.True(t, ok)
	assess.sight = sight
	assess.enc = enc
	formUnseen(t, enc, "bob", "alice", "goblin")
	endTurnOf(t, enc, "bob")
	_, err := enc.EndTurn(&EndTurnInput{Member: "alice"})
	require.NoError(t, err)
	require.True(t, enc.Paused(), "precondition: the goblin's walk is asking somebody")
	require.NotEqual(t, to, enc.cellOfMember(t, "goblin"), "precondition: not there yet")

	out, err := enc.Resume(context.Background())
	require.NoError(t, err)

	require.False(t, out.Paused, "precondition: the walk and the turn finished")
	require.Equal(t, ClockTurn, clockOf(t, enc, "alice"), "precondition: the look found the hunt")
	delta := out.IntelDeltas["goblin"]
	require.NotNil(t, delta, "the goblin's look reaches the caller")
	var seen []MemberID
	for _, p := range delta.FirstContact {
		seen = append(seen, MemberID(p.ID))
	}
	require.Contains(t, seen, MemberID("alice"))
}
