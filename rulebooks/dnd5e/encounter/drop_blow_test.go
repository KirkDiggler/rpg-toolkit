// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// DropBlowSuite is A BLOW FROM THE DROP STARTS THE FIGHT (rpg-project#2066,
// under rpg-project#785 R3): "the deed lands on the world clock, the fight
// forms inside the deed, then the world is charged its round: the swinger
// gets the first blow for free, the surprise flag records who was caught."
// A landed hostile attack engages the attacker and its target even when the
// target never saw the attacker, after the blow; who is surprised is read
// from current view as every formation reads it.
type DropBlowSuite struct {
	suite.Suite
}

func TestDropBlowSuite(t *testing.T) { suite.Run(t, new(DropBlowSuite)) }

const (
	dbGoblin = core.EntityID("goblin")
	dbAlly   = core.EntityID("goblin-ally")
	dbKobold = core.EntityID("kobold")
)

// dropScene is the far-sighted tomb with alice seeing farther than anyone.
type dropScene struct {
	extra         []encounter.MemberInput
	participation encounter.Participation
	aliceReach    int // 0 is darkvision; below 0 is blind
	// neutral seats the goblin side as a faction neutral to the party.
	neutral bool
	// goblin names the struck goblin; empty is dbGoblin.
	goblin encounter.MemberID
}

const dbGoblins = encounter.FactionID("db-goblins")

func (sc dropScene) goblinID() encounter.MemberID {
	if sc.goblin != "" {
		return sc.goblin
	}
	return dbGoblin
}

func (s *DropBlowSuite) open(sc dropScene, log *boundaryLog) *encounter.Encounter {
	members := append([]encounter.MemberInput{
		{ID: alice, Kind: encounter.KindPlayer, Position: tombSeat(tombEntranceOrigin, 0, tombDoorRow)},
		{ID: sc.goblinID(), Kind: encounter.KindMonster, Position: tombSeat(tombChamberOrigin, 6, tombDoorRow)},
	}, sc.extra...)
	participation := sc.participation
	if participation == nil {
		participation = everyoneStanding{}
	}
	reach := sc.aliceReach
	switch {
	case reach == 0:
		reach = darkvision
	case reach < 0:
		reach = 0
	}
	field := tombField()
	if sc.neutral {
		field.Factions = []encounter.FactionInput{{ID: dbGoblins}}
		field.Dispositions = []encounter.DispositionInput{{
			Between: [2]encounter.FactionID{dbGoblins, encounter.FactionParty},
			Stance:  encounter.StanceNeutral,
		}}
		for i := range members {
			if members[i].Kind == encounter.KindMonster {
				members[i].Faction = dbGoblins
			}
		}
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:   field,
		Members: members,
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         &sightList{reach: map[encounter.MemberID]int{alice: reach}, fallback: torchlight},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: participation,
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: log,
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

func (s *DropBlowSuite) clock(enc *encounter.Encounter, m encounter.MemberID) encounter.ClockKind {
	out, err := enc.ClockOf(&encounter.ClockOfInput{Member: m})
	s.Require().NoError(err)
	return out.Kind
}

func (s *DropBlowSuite) sees(enc *encounter.Encounter, observer, subject encounter.MemberID) bool {
	view, err := enc.View(&encounter.ViewInput{Member: observer})
	s.Require().NoError(err)
	for _, h := range view {
		if h.Subject == subject {
			return h.CurrentOn(perception.Sight)
		}
	}
	return false
}

// toTheDrop walks alice halfway down the hall, where she has the goblin and
// it does not have her.
func (s *DropBlowSuite) toTheDrop(enc *encounter.Encounter) {
	s.toTheDropOn(enc, dbGoblin)
}

func (s *DropBlowSuite) toTheDropOn(enc *encounter.Encounter, goblin encounter.MemberID) {
	out, err := enc.Step(&encounter.StepInput{Member: alice, To: tombAt(tombHallOrigin, 5, tombDoorRow)})
	s.Require().NoError(err)
	s.Require().Nil(out.Formed, "precondition: she has the drop, so nothing formed")
	s.Require().True(s.sees(enc, alice, goblin), "precondition: she has the goblin")
	s.Require().False(s.sees(enc, goblin, alice), "precondition: it does not have her")
}

func (s *DropBlowSuite) blow(enc *encounter.Encounter, kind encounter.OutcomeKind, target encounter.MemberID) {
	in := &encounter.RecordInput{Kind: kind, Actor: alice, Targets: []encounter.MemberID{target}}
	if kind == encounter.OutcomeStruck {
		in.Values = map[encounter.OutcomeValue]int{encounter.ValueAmount: 3}
	}
	_, err := recordOne(enc, in)
	s.Require().NoError(err)
}

// Catches a miss treated as no deed: #785 R3's deed is the swing, and an
// attack roll provokes hit or miss ([hostileIntent]), so a miss from the
// drop starts the fight exactly as a hit does.
func (s *DropBlowSuite) TestAMissFromTheDropStartsTheFightToo() {
	log := &boundaryLog{}
	enc := s.open(dropScene{}, log)
	s.toTheDrop(enc)

	s.blow(enc, encounter.OutcomeMissed, dbGoblin)

	s.Equal(map[encounter.MemberID]bool{alice: false, dbGoblin: true}, startsOf(s.T(), log))
}

// Catches a fight formed with a creature the blow put down: the kill lands,
// the struck goblin is out of contact, and a fight with nobody opposed in it
// is no fight. Alice stays on the world clock and nobody hears a start.
func (s *DropBlowSuite) TestABlowThatKillsOutrightStartsNothing() {
	log := &boundaryLog{}
	down := &downList{}
	enc := s.open(dropScene{participation: down}, log)
	s.toTheDrop(enc)

	down.down = []encounter.MemberID{dbGoblin}
	s.blow(enc, encounter.OutcomeStruck, dbGoblin)

	s.Equal(encounter.ClockWorld, s.clock(enc, alice))
	s.Empty(startsOf(s.T(), log))
}

// Catches a formation that needs the attacker close: from the tomb's mouth,
// far outside the goblin's torchlight, the same blow starts the same fight.
func (s *DropBlowSuite) TestARangedBlowFromFarOutOfSightStartsTheFight() {
	log := &boundaryLog{}
	enc := s.open(dropScene{aliceReach: 30}, log)
	s.Require().True(s.sees(enc, alice, dbGoblin), "precondition: she has it from the mouth")
	s.Require().False(s.sees(enc, dbGoblin, alice), "precondition: it does not have her")
	s.Require().Empty(startsOf(s.T(), log), "precondition: no fight")

	s.blow(enc, encounter.OutcomeStruck, dbGoblin)

	s.Equal(map[encounter.MemberID]bool{alice: false, dbGoblin: true}, startsOf(s.T(), log))
}

// The struck goblin's ally beside it. It is on the goblin's side, so it is
// opposed to alice, not to the goblin: watching the goblin pulls nobody in
// (pullInWatchers follows opposed links only), and it never saw alice. It
// stays on the world clock, and joins later by contact, never surprised:
// the 2014 departure the lead's pick 5 names.
func (s *DropBlowSuite) TestAnAllyWhoNoticedNothingStaysOut() {
	log := &boundaryLog{}
	enc := s.open(dropScene{extra: []encounter.MemberInput{
		{ID: dbAlly, Kind: encounter.KindMonster, Position: tombSeat(tombChamberOrigin, 7, tombDoorRow)},
	}}, log)
	s.toTheDrop(enc)
	s.Require().False(s.sees(enc, dbAlly, alice), "precondition: the ally does not have her")

	s.blow(enc, encounter.OutcomeStruck, dbGoblin)

	s.Equal(map[encounter.MemberID]bool{alice: false, dbGoblin: true}, startsOf(s.T(), log))
	s.Equal(encounter.ClockWorld, s.clock(enc, dbAlly), "the ally stays out")
}

// The struck goblin's ally that DID notice her: neutral, it watched alice
// walk in and had no quarrel. The blow turns the goblins' side, the ally
// sees an enemy, and it comes in with the fight, not caught; the struck
// goblin, which still sees nobody, is the one caught.
func (s *DropBlowSuite) TestAnAllyWhoNoticedHerComesInNotCaught() {
	log := &boundaryLog{}
	enc := s.open(dropScene{neutral: true, extra: []encounter.MemberInput{
		{ID: dbAlly, Kind: encounter.KindMonster, Position: tombSeat(tombHallOrigin, 7, tombDoorRow)},
	}}, log)
	s.toTheDrop(enc)
	s.Require().True(s.sees(enc, dbAlly, alice), "precondition: the ally has her")

	s.blow(enc, encounter.OutcomeStruck, dbGoblin)

	s.Equal(map[encounter.MemberID]bool{alice: false, dbGoblin: true, dbAlly: false}, startsOf(s.T(), log))
}

// A FINDING, NOT A RULE (the review of rpg-toolkit#3269, item 3). A fight
// already running elsewhere: bob and the kobold met at first light. One
// fight runs per encounter, and classify answers "join" before it reads
// surprise whenever any fight exists, so the blow's pair joins as stragglers
// and the struck goblin, as unaware as any, is not marked caught. The rule
// owed is "a joiner who was already in contact is not surprised"; the one
// built is "nobody, if anything is fighting", an accident of the one-fight
// policy that forecloses an ambush in another room, reinforcements struck
// unaware and an Assassin's opener while anything fights. Left, named on
// rpg-project#2066; this pins today.
func (s *DropBlowSuite) TestABlowNearAFightAlreadyRunningJoinsItUncaught() {
	log := &boundaryLog{}
	enc := s.open(dropScene{extra: []encounter.MemberInput{
		{ID: bob, Kind: encounter.KindPlayer, Position: tombSeat(tombChamberOrigin, 11, 7)},
		{ID: dbKobold, Kind: encounter.KindMonster, Position: tombSeat(tombChamberOrigin, 11, 6)},
	}}, log)
	s.Require().Equal(encounter.ClockTurn, s.clock(enc, bob), "precondition: bob is fighting the kobold")
	s.toTheDrop(enc)
	s.Require().Equal(encounter.ClockWorld, s.clock(enc, alice), "precondition: alice is not in it")

	s.blow(enc, encounter.OutcomeStruck, dbGoblin)

	s.Equal(encounter.ClockTurn, s.clock(enc, alice))
	s.Equal(encounter.ClockTurn, s.clock(enc, dbGoblin))
	starts := startsOf(s.T(), log)
	s.False(starts[alice], "alice joined")
	s.False(starts[dbGoblin], "the goblin joined, and a joiner is never surprised")
}

// The attacker already in a fight, swinging at a creature outside it that
// never saw her: the struck creature joins her fight, not surprised.
func (s *DropBlowSuite) TestAFighterStrikingAnUnawareCreatureOutsideBringsItIn() {
	log := &boundaryLog{}
	enc := s.open(dropScene{aliceReach: 30, extra: []encounter.MemberInput{
		{ID: dbKobold, Kind: encounter.KindMonster, Position: tombSeat(tombEntranceOrigin, 1, tombDoorRow)},
	}}, log)
	s.Require().Equal(encounter.ClockTurn, s.clock(enc, alice), "precondition: alice is fighting the kobold")
	s.Require().True(s.sees(enc, alice, dbGoblin), "precondition: she has the goblin")
	s.Require().False(s.sees(enc, dbGoblin, alice), "precondition: it does not have her")
	s.Require().Equal(encounter.ClockWorld, s.clock(enc, dbGoblin))

	s.blow(enc, encounter.OutcomeStruck, dbGoblin)

	s.Equal(encounter.ClockTurn, s.clock(enc, dbGoblin), "the struck goblin is in her fight")
	s.False(startsOf(s.T(), log)[dbGoblin], "joined, not surprised")
}

// A target that already sees the attacker is exactly today's: a hostile pair
// in view is already fighting, so the blow changes nobody's clock and tells
// no second start.
func (s *DropBlowSuite) TestABlowAtACreatureThatSeesYouIsTodays() {
	log := &boundaryLog{}
	enc := s.open(dropScene{extra: []encounter.MemberInput{
		{ID: dbKobold, Kind: encounter.KindMonster, Position: tombSeat(tombEntranceOrigin, 1, tombDoorRow)},
	}}, log)
	s.Require().Equal(encounter.ClockTurn, s.clock(enc, dbKobold), "precondition: they are fighting")
	before := len(log.crossed)

	s.blow(enc, encounter.OutcomeStruck, dbKobold)

	for _, b := range log.crossed[before:] {
		s.NotEqual(encounter.CombatStarted, b.Kind, "no second start: %+v", b)
	}
}

// Catches a blow read in one direction only: the pair is a pair whichever of
// the two the roster walks first. A goblin whose name sorts before the
// swinger's is struck from the drop exactly as one whose name sorts after.
func (s *DropBlowSuite) TestTheBlowsPairIsAPairWhicheverSortsFirst() {
	const early = encounter.MemberID("aa-goblin")
	s.Require().Less(string(early), string(alice), "precondition: the target sorts first")
	log := &boundaryLog{}
	enc := s.open(dropScene{goblin: early}, log)
	s.toTheDropOn(enc, early)

	s.blow(enc, encounter.OutcomeStruck, early)

	s.Equal(map[encounter.MemberID]bool{alice: false, early: true}, startsOf(s.T(), log))
}

// Catches a blow formed twice: a blow that turns a neutral pair forms its
// fight inside the turning, and the deed does not ask again. Measured on a
// hostile twin, whose blow forms by the deed's own door: both ask who is in
// contact the same number of times.
func (s *DropBlowSuite) TestATurningBlowFormsItsFightOnce() {
	asked := func(neutral bool) int {
		standing := &countingStanding{}
		enc := s.open(dropScene{neutral: neutral, participation: standing}, &boundaryLog{})
		s.toTheDrop(enc)
		before := standing.calls
		s.blow(enc, encounter.OutcomeStruck, dbGoblin)
		return standing.calls - before
	}
	s.Equal(asked(false), asked(true))
}

// A BLIND SWING AT A NEUTRAL CREATURE THAT SEES THE SWINGER (the review of
// rpg-toolkit#3265, probe). Alice sees nothing; the neutral goblin beside
// her sees her and has no quarrel. Her blow turns the pair, the goblin sees
// an enemy, and the fight forms. Surprise is read from current view, as for
// every formation, and alice's view holds nobody, so the start marks the
// SWINGER surprised and not the goblin she struck. This pins what is true,
// not what is right: whether a creature who chose to attack can be caught
// by the fight its own blow started is a call (a blow-aware verdict would
// exempt the attacker). Session cannot reach this today, because its Attack
// needs sight of the target.
func (s *DropBlowSuite) TestABlindSwingAtANeutralCreatureThatSeesHerMarksHerSurprised() {
	log := &boundaryLog{}
	enc := s.open(dropScene{neutral: true, aliceReach: -1}, log)
	out, err := enc.Step(&encounter.StepInput{Member: alice, To: tombAt(tombChamberOrigin, 5, tombDoorRow)})
	s.Require().NoError(err)
	s.Require().Nil(out.Formed, "precondition: a neutral pair forms nothing")
	s.Require().False(s.sees(enc, alice, dbGoblin), "precondition: she sees nothing")
	s.Require().True(s.sees(enc, dbGoblin, alice), "precondition: it sees her")

	s.blow(enc, encounter.OutcomeStruck, dbGoblin)

	s.Equal(map[encounter.MemberID]bool{alice: true, dbGoblin: false}, startsOf(s.T(), log))
}

// A FINDING (the review, item 5): a deed names one target, so a swing
// recorded against two engages only the first. The second is struck and
// stays on the world clock, in no fight. Pinned as found, not chosen.
func (s *DropBlowSuite) TestTheSecondTargetOfOneSwingStaysOutsideTheFight() {
	log := &boundaryLog{}
	enc := s.open(dropScene{extra: []encounter.MemberInput{
		{ID: dbAlly, Kind: encounter.KindMonster, Position: tombSeat(tombChamberOrigin, 7, tombDoorRow)},
	}}, log)
	s.toTheDrop(enc)

	_, err := recordOne(enc, &encounter.RecordInput{
		Kind: encounter.OutcomeStruck, Actor: alice, Targets: []encounter.MemberID{dbGoblin, dbAlly},
		Values: map[encounter.OutcomeValue]int{encounter.ValueAmount: 3},
	})
	s.Require().NoError(err)

	s.Equal(encounter.ClockTurn, s.clock(enc, dbGoblin))
	s.Equal(encounter.ClockWorld, s.clock(enc, dbAlly), "struck, and in no fight")
}

// Catches casts taken into this first version: a hostile cast from the drop
// keeps the path it had (the lead's pick 3: attacks only). The goblin hit by
// a spell attack it never saw coming is in no fight and nobody hears a start,
// exactly as before. An area cast's second recipient would join a fight the
// first started, uncaught; one formation per cast is owed when casts come in.
func (s *DropBlowSuite) TestAHostileCastFromTheDropStartsNoFightYet() {
	log := &boundaryLog{}
	enc := s.open(dropScene{}, log)
	s.toTheDrop(enc)

	save := failedSave()
	save.Saver = dbGoblin
	hurt := psychicDamage()
	hurt.Target = dbGoblin
	_, err := enc.RecordCast(&encounter.RecordCastInput{
		Actor: alice, Spell: viciousMockery,
		Targets: []encounter.CastTargetResult{{
			Target: dbGoblin, Save: save, Results: []encounter.ActivationResult{hurt},
		}},
	})
	s.Require().NoError(err)

	s.Equal(encounter.ClockWorld, s.clock(enc, alice))
	s.Equal(encounter.ClockWorld, s.clock(enc, dbGoblin))
	s.Empty(startsOf(s.T(), log))
}

// Catches a swing inside a running fight paying for a formation it cannot
// make (the review of rpg-toolkit#3269: +8% on the in-fight swing): the pair
// already shares the one fight, so the miss asks who is in contact exactly
// as often as it did on main before blows formed fights, measured there:
// twice.
func (s *DropBlowSuite) TestASwingInsideTheFightAsksNothingMore() {
	standing := &countingStanding{}
	enc := s.open(dropScene{participation: standing, extra: []encounter.MemberInput{
		{ID: dbKobold, Kind: encounter.KindMonster, Position: tombSeat(tombEntranceOrigin, 1, tombDoorRow)},
	}}, &boundaryLog{})
	s.Require().Equal(encounter.ClockTurn, s.clock(enc, dbKobold), "precondition: they are fighting")

	before := standing.calls
	s.blow(enc, encounter.OutcomeMissed, dbKobold)

	s.Equal(2, standing.calls-before, "as on main: the swing inside the fight forms nothing")
}

// Catches a blow in plain sight after a fight ended by decision that starts
// nothing (rpg-project#2066, Kirk: "we have to ensure we can do things"; the
// review of rpg-toolkit#3276's probe). Alice and the kobold see each other,
// the fight is called off, and watching is not news: no fight. Her blow, a
// hit or a miss, is the contact that starts one, and nobody is caught.
func (s *DropBlowSuite) TestABlowInPlainSightAfterADecisionEndStartsAFight() {
	for _, kind := range []encounter.OutcomeKind{encounter.OutcomeStruck, encounter.OutcomeMissed} {
		log := &boundaryLog{}
		enc := s.open(dropScene{extra: []encounter.MemberInput{
			{ID: dbKobold, Kind: encounter.KindMonster, Position: tombSeat(tombEntranceOrigin, 1, tombDoorRow)},
		}}, log)
		s.Require().Equal(encounter.ClockTurn, s.clock(enc, dbKobold), "%s: precondition: they are fighting", kind)
		_, err := enc.Dissolve(&encounter.DissolveInput{Member: alice})
		s.Require().NoError(err)
		s.Require().Equal(encounter.ClockWorld, s.clock(enc, alice), "%s: precondition: called off", kind)
		s.Require().True(s.sees(enc, alice, dbKobold), "%s: precondition: she sees it", kind)
		s.Require().True(s.sees(enc, dbKobold, alice), "%s: precondition: it sees her", kind)
		before := len(log.crossed)

		s.blow(enc, kind, dbKobold)

		s.Equal(encounter.ClockTurn, s.clock(enc, alice), kind)
		s.Equal(encounter.ClockTurn, s.clock(enc, dbKobold), kind)
		s.Equal(map[encounter.MemberID]bool{alice: false, dbKobold: false},
			startsOf(s.T(), &boundaryLog{crossed: log.crossed[before:]}), "%s: a start, nobody caught", kind)
	}
}

// A BLOW AT AN ALLY starts nothing, as before: what decides is the side.
// Aggression turns only a NEUTRAL pair (rpg-project#493 R3: "An allied pair
// is NOT turned by an attack (friendly fire is not betrayal in this cut; it
// can be its own use case)"), and a fight forms only between opposed
// members, so alice's blow at bob, both of the party, turns no stance and
// leaves both on the world clock. A neutral target is turned and fights
// (TestAnAllyWhoNoticedHerComesInNotCaught); a world NPC is refused as a
// target before any of this (R4).
func (s *DropBlowSuite) TestABlowAtAnAllyStartsNoFight() {
	log := &boundaryLog{}
	enc := s.open(dropScene{extra: []encounter.MemberInput{
		{ID: bob, Kind: encounter.KindPlayer, Position: tombSeat(tombEntranceOrigin, 1, tombDoorRow)},
	}}, log)
	s.Require().Equal(encounter.ClockWorld, s.clock(enc, alice), "precondition: no fight")

	s.blow(enc, encounter.OutcomeStruck, bob)

	s.Equal(encounter.ClockWorld, s.clock(enc, alice))
	s.Equal(encounter.ClockWorld, s.clock(enc, bob))
	s.Empty(startsOf(s.T(), log))
	for _, beat := range storyBeats(s.T(), enc, alice) {
		s.NotEqual("stance", beat["beat"], "no side turned on itself: %v", beat)
	}
}

// startsOf is each combat-started boundary's Surprised, by subject; a
// subject told twice fails.
func startsOf(t *testing.T, l *boundaryLog) map[encounter.MemberID]bool {
	t.Helper()
	out := map[encounter.MemberID]bool{}
	for _, b := range l.crossed {
		if b.Kind != encounter.CombatStarted {
			continue
		}
		if _, twice := out[b.Subject]; twice {
			t.Fatalf("a start told twice to %q", b.Subject)
		}
		out[b.Subject] = b.Surprised
	}
	return out
}
