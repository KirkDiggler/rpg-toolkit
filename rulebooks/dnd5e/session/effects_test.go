// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	erSession = "sess"
	erAlly    = "fighter"
	erGoblin1 = "goblin-1"
	erGoblin2 = "goblin-2"
	erGoblins = "goblins"
)

// EffectRowsSuite pins rpg-project#520's session half: Afford carries each
// Attack declaration's, and each spell-attack Cast declaration's, effect rows,
// with the answers that change by target on the candidates.
//
// Session carries and projects; every name, reason, benefit and description
// asserted here is the rulebook's own answer, so a test that fails here on a
// wording change is reading the content owner's change, not this seam's.
type EffectRowsSuite struct {
	suite.Suite

	ctx        context.Context
	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager
	actor      string
	// live sets [session.Config.StatusesLive] for the cave.
	live bool
}

func TestEffectRowsSuite(t *testing.T) { suite.Run(t, new(EffectRowsSuite)) }

func (s *EffectRowsSuite) SetupTest() { s.ctx = context.Background() }

// cave seats the actor beside goblin one, the ally on goblin one's far side,
// and goblin two alone across the room — resolution's own Sneak Attack scene,
// played through the seam. The goblins are a declared faction with nothing
// said about the party, which the composition reads as hostile.
//
// testDice answers 10 on every d20; each actor fixture carries DEX 16 and an
// ID that wins the tie-break against the ally, so the actor acts first — and
// the scene asserts it rather than trusting the arithmetic.
func (s *EffectRowsSuite) cave(actor *character.Data) {
	s.T().Helper()
	s.actor = actor.ID
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	initial := *actor
	initial.Statuses = nil
	withFreeStatuses(&initial)
	s.characters = newFakeCharacters(&initial, withFreeStatuses(armedFighter(erAlly)))
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	sc := scene{
		Field: encounter.FieldInput{
			Canvas:   pointyCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("cave", 0, 0, 10, 5)},
			Factions: []encounter.FactionInput{{ID: erGoblins}},
		},
		Party:   []sceneSeat{seatAt(actor.ID, 1, 1), seatAt(erAlly, 3, 1)},
		Session: erSession,
	}
	for _, goblin := range []struct {
		id string
		at spatial.Position // axial
	}{
		{erGoblin1, spatial.Position{X: 2, Y: 1}},
		{erGoblin2, spatial.Position{X: 7, Y: 3}},
	} {
		at := authoredOf(goblin.at)
		placement := monsterAt(goblin.id, refs.Monsters.Goblin().String(), int(at.X), int(at.Y))
		placement.Faction = erGoblins
		sc.Monsters = append(sc.Monsters, placement)
	}
	held := slices.Clone(actor.Statuses)
	launchScene(s.T(), mgr, sc)
	s.Require().NoError(npcsToStatuses(s.sessions))
	s.restoreStatuses(actor.ID, held)

	turn, err := mgr.Turn(s.ctx, &session.TurnInput{Session: erSession, Member: actor.ID})
	s.Require().NoError(err)
	s.Require().Equal(session.ClockTurn, turn.Clock, "precondition: the goblins started a fight")
	s.Require().Equal(actor.ID, turn.Active, "precondition: the actor acts first")
}

// restoreStatuses puts back the statuses a fixture's sheet held before the
// launch, whose first-admission long rest ends them: every scene here is
// about a status the actor holds mid-fight. They go first, in the fixture's
// own order; whatever the launch itself added (the free reactions) stays
// after them, each id once.
func (s *EffectRowsSuite) restoreStatuses(id string, held []status.Data) {
	s.T().Helper()
	stored := s.characters.byID[id]
	merged := slices.Clone(held)
	for _, d := range stored.Statuses {
		if !slices.ContainsFunc(merged, func(h status.Data) bool { return h.ID == d.ID }) {
			merged = append(merged, d)
		}
	}
	stored.Statuses = merged
}

func (s *EffectRowsSuite) afford(member string) *session.AffordOutput {
	s.T().Helper()
	out, err := s.mgr.Afford(s.ctx, &session.AffordInput{Session: erSession, Member: member})
	s.Require().NoError(err)
	return out
}

// mainAttack is the actor's main-hand Attack declaration.
func (s *EffectRowsSuite) mainAttack(out *session.AffordOutput) session.Declaration {
	s.T().Helper()
	for _, declaration := range out.Declarations {
		if declaration.Verb == session.VerbAttack && declaration.Attack != nil {
			return declaration
		}
	}
	s.Require().Fail("no compiled Attack declaration", "%+v", out.Declarations)
	return session.Declaration{}
}

// castOf is the Cast declaration for one spell.
func (s *EffectRowsSuite) castOf(out *session.AffordOutput, spell spells.Spell) session.Declaration {
	s.T().Helper()
	want := refs.Spells.ByID(string(spell)).String()
	for _, declaration := range out.Declarations {
		if declaration.Verb == session.VerbCast && declaration.Spell != nil && declaration.Spell.Ref == want {
			return declaration
		}
	}
	s.Require().Fail("no Cast declaration", "for %s in %+v", spell, out.Declarations)
	return session.Declaration{}
}

// candidate finds one candidate on a declaration.
func (s *EffectRowsSuite) candidate(declaration session.Declaration, member string) session.TargetCandidate {
	s.T().Helper()
	for _, candidate := range declaration.Candidates {
		if candidate.Member == member {
			return candidate
		}
	}
	s.Require().Fail("no candidate", "%s in %+v", member, declaration.Candidates)
	return session.TargetCandidate{}
}

// blessedBy is Bless's blessed status on a member, given by source under
// the cast's link.
func (s *EffectRowsSuite) blessedBy(source string) status.Data {
	s.T().Helper()
	blessed := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Blessed().ID,
		With: map[string]any{status.GiverHole: source}})[0]
	blessed.Link = "bless-1"
	return blessed
}

// inspiredBy is a Bardic Inspiration d6 on a member, given by source.
func (s *EffectRowsSuite) inspiredBy(source string) status.Data {
	s.T().Helper()
	return session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Inspired().ID,
		With: map[string]any{status.GiverHole: source, "die": "1d6"}})[0]
}

// landStatus adds a status to a member's stored sheet, the way a cast that
// landed between two reads leaves it.
func (s *EffectRowsSuite) landStatus(member string, d status.Data) {
	s.T().Helper()
	stored, err := s.characters.GetCharacter(s.ctx, member)
	s.Require().NoError(err)
	stored.Statuses = append(stored.Statuses, d)
	s.Require().NoError(s.characters.SaveCharacter(s.ctx, stored))
}

// rogue is a level-1 rogue with a shortsword and Sneak Attack, as resolution's
// own information test seats one.
func (s *EffectRowsSuite) rogue() *character.Data {
	return &character.Data{
		ID: "alice", PlayerID: "player-alice", Name: "alice", Level: 1,
		Levels: syntheticLevels(classes.Rogue, 1), ClassID: classes.Rogue, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 16, abilities.CON: 12,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 10,
		},
		HitPoints: 10, MaxHitPoints: 10, ProficiencyBonus: 2,
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponShortsword},
		Inventory: []character.InventoryItemData{
			{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Shortsword), Quantity: 1},
		},
		EquipmentSlots: character.EquipmentSlots{character.SlotMainHand: string(weapons.Shortsword)},
		Statuses:       session.CreatedStatusesForTest(classes.Rogue, 1),
	}
}

// barbarian is a raging level-1 barbarian swinging a greataxe.
func (s *EffectRowsSuite) barbarian() *character.Data {
	return &character.Data{
		ID: "alice", PlayerID: "player-alice", Name: "alice", Level: 1,
		Levels: syntheticLevels(classes.Barbarian, 1), ClassID: classes.Barbarian, RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 16, abilities.CON: 14,
			abilities.INT: 8, abilities.WIS: 10, abilities.CHA: 8,
		},
		HitPoints: 14, MaxHitPoints: 14, ProficiencyBonus: 2,
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		Inventory: []character.InventoryItemData{
			{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Greataxe), Quantity: 1},
		},
		EquipmentSlots: character.EquipmentSlots{character.SlotMainHand: string(weapons.Greataxe)},
		Statuses:       []status.Data{startedRage("alice")},
	}
}

// fighter is armedFighter quick enough to act first.
func (s *EffectRowsSuite) fighter(held ...status.Data) *character.Data {
	alice := armedFighter("alice")
	alice.AbilityScores[abilities.DEX] = 16
	alice.Conditions = nil
	alice.Statuses = held
	return alice
}

// blessedCleric knows Guiding Bolt (a spell attack) and Sacred Flame (a save)
// and has blessed themself.
func (s *EffectRowsSuite) blessedCleric() *character.Data {
	cleric := healingCleric()
	cleric.AbilityScores[abilities.DEX] = 16
	cleric.KnownSpells = append(cleric.KnownSpells, refs.Spells.GuidingBolt().String())
	cleric.Conditions = nil
	cleric.Statuses = append(blessConcentration(), s.blessedBy(cleric.ID))
	return cleric
}

// Courier findings: what the old effect rows said that a status row
// ([session.StatusPreviewRow]) has no field for. A ported test asserts every
// claim the status rows can make and then fails on the claim they cannot,
// naming it, until the courier's row carries it (the lead's ruling on the
// EffectRows port: claim by claim, a missing field is a finding, the test
// left failing).
const (
	// findingRowID: a status row has no id of its own, so two rows can be
	// told apart only by holder and ref, and a target's row and the actor's
	// for one status share both but the holder.
	findingRowID = "courier finding: a status row carries no row id"
	// findingGiver: a status row names its holder and what the status came
	// from (from_kind, from_id: the spell), but not the member who gave it
	// (the Bless from the ally, the light from the cleric), which a sheet's
	// row carries as its Giver.
	findingGiver = "courier finding: a status row carries no giver (the member who gave it)"
	// findingDescription: a status row carries no description of the
	// status (the rulebook's Detail).
	findingDescription = "courier finding: a status row carries no description"
	// findingParticipation: a status row does not say whether it adds now or
	// is a choice after the roll (Bardic Inspiration's later choice).
	findingParticipation = "courier finding: a status row carries no participation"
	// findingAppliesTo: a status row's Does says the amount but not what it
	// applies to ("+2", not "+2 damage"; "+1d4", not "+1d4 to the attack
	// roll"), and an applying answer carries no reason.
	findingAppliesTo = "courier finding: a status row's words do not say what its benefit applies to"
	// findingEveryCandidate: the actor's rows ride every candidate whether or
	// not the answer changes by target, where the old rows rode a candidate
	// only where its answer differed from the declaration's.
	findingEveryCandidate = "courier finding: the actor's rows repeat on every candidate, changed or not"
	// findingOnlyAnswers: a status lists only the answers that bear on the
	// attack, never its other effects as not applying (Rage's save, check and
	// resistance benefits).
	findingOnlyAnswers = "courier finding: a status row lists only what bears, never a status's other benefits"
	// findingEndedByTheAttack: a status the attack would end (Sanctuary ends
	// if its holder attacks) shows no row at all, where the old row showed it
	// unavailable, never dropped.
	findingEndedByTheAttack = "courier finding: a status the attack would end shows no row"
)

// ragingRow is the actor's one Raging row on declaration, applying.
func (s *EffectRowsSuite) ragingRow(declaration session.Declaration) session.StatusPreviewRow {
	s.T().Helper()
	return s.statusRow(declaration.StatusRows, "alice", "raging")
}

// statusRow is the one row in rows of the status id held by holder.
func (s *EffectRowsSuite) statusRow(rows []session.StatusPreviewRow, holder, id string) session.StatusPreviewRow {
	s.T().Helper()
	ref := status.RefOf(id).String()
	var found []session.StatusPreviewRow
	for _, row := range rows {
		if row.Ref == ref && row.Holder == holder {
			found = append(found, row)
		}
	}
	s.Require().Len(found, 1, "one %s row held by %s in %+v", ref, holder, rows)
	return found[0]
}

// requireNoRows requires a declaration and its candidates to carry no row of
// either kind.
func (s *EffectRowsSuite) requireNoRows(declaration session.Declaration, why string) {
	s.T().Helper()
	s.Empty(declaration.Effects, "%s: %s", why, declaration.Verb)
	s.Empty(declaration.StatusRows, "%s: %s", why, declaration.Verb)
	for _, candidate := range declaration.Candidates {
		s.Empty(candidate.Effects, "%s: %s -> %s", why, declaration.Verb, candidate.Member)
		s.Empty(candidate.HeldEffects, "%s: %s -> %s", why, declaration.Verb, candidate.Member)
		s.Empty(candidate.StatusRows, "%s: %s -> %s", why, declaration.Verb, candidate.Member)
		s.Empty(candidate.HeldStatusRows, "%s: %s -> %s", why, declaration.Verb, candidate.Member)
		s.Empty(candidate.OthersStatusRows, "%s: %s -> %s", why, declaration.Verb, candidate.Member)
	}
}

// findings fails the test on each courier finding a ported claim met.
func (s *EffectRowsSuite) findings(found ...string) {
	s.T().Helper()
	for _, finding := range found {
		s.Fail(finding)
	}
}

// TestAttackDeclarationCarriesRageRow: a raging barbarian's attack carries
// Raging as a row the rulebook titles and answers: it applies, +2.
func (s *EffectRowsSuite) TestAttackDeclarationCarriesRageRow() {
	s.cave(s.barbarian())

	attack := s.mainAttack(s.afford("alice"))
	s.Empty(attack.Effects, "the legacy rows stay empty")
	rage := s.ragingRow(attack)
	s.Equal("Raging", rage.Title)
	at := slices.IndexFunc(status.Rulebook(), func(entry status.Status) bool { return entry.Name == "raging" })
	s.Require().GreaterOrEqual(at, 0)
	s.Equal(status.Rulebook()[at].Title, rage.Title, "the rulebook's own title")
	s.Equal(session.EffectApplies, rage.State)
	s.Equal("+2", rage.Does)

	s.findings(findingOnlyAnswers, findingAppliesTo, findingParticipation, findingDescription, findingEveryCandidate)
}

// TestSneakAttackAnswersPerTarget: Sneak Attack depends with no target in
// mind, applies against the goblin with the fighter beside it, and still
// depends against the goblin alone, each answer the rulebook's.
func (s *EffectRowsSuite) TestSneakAttackAnswersPerTarget() {
	s.cave(s.rogue())

	attack := s.mainAttack(s.afford("alice"))
	sneak := s.statusRow(attack.StatusRows, "alice", "sneak_attack")
	s.Equal(session.EffectDepends, sneak.State)
	s.Equal("Depends on whether the attack has advantage", sneak.Why)

	beside := s.statusRow(s.candidate(attack, erGoblin1).StatusRows, "alice", "sneak_attack")
	s.Equal(session.EffectApplies, beside.State)
	s.Equal("+1d6", beside.Does)

	alone := s.statusRow(s.candidate(attack, erGoblin2).StatusRows, "alice", "sneak_attack")
	s.Equal(session.EffectDepends, alone.State)
	s.Equal("Depends on whether another enemy of the target is within 5 feet of it", alone.Why)

	s.findings(findingEveryCandidate, findingAppliesTo)
}

// TestBlessAndInspirationRows: Bless adds its die now and Bardic Inspiration
// offers its die after the roll, both applying.
func (s *EffectRowsSuite) TestBlessAndInspirationRows() {
	s.cave(s.fighter(s.blessedBy(erAlly), s.inspiredBy(erAlly)))

	attack := s.mainAttack(s.afford("alice"))

	bless := s.statusRow(attack.StatusRows, "alice", "blessed")
	s.Equal(session.EffectApplies, bless.State)
	s.Equal("+1d4", bless.Does)

	inspired := s.statusRow(attack.StatusRows, "alice", "inspired")
	s.Equal(session.EffectApplies, inspired.State)
	s.Contains(inspired.Does, "After seeing the roll", "the offer's own words say when it is taken")
	s.Contains(inspired.Does, "1d6")

	s.findings(findingGiver, findingAppliesTo, findingParticipation)
}

// TestUnavailableAttackStillCarriesRows: availability and applicability are
// independent; the spent swing still shows Raging applying.
func (s *EffectRowsSuite) TestUnavailableAttackStillCarriesRows() {
	s.cave(s.barbarian())
	_, err := s.mgr.Attack(s.ctx, &session.AttackInput{
		Session: erSession, Attacker: "alice", Target: erGoblin1,
		DeclarationID: s.mainAttack(s.afford("alice")).ID,
	})
	s.Require().NoError(err)

	attack := s.mainAttack(s.afford("alice"))
	s.Require().False(attack.Available, "precondition: the turn's one swing is spent")
	s.Equal(session.EffectApplies, s.ragingRow(attack).State,
		"availability and applicability are independent")
}

// TestNoRowsOffTurnOrWhileFrozen: no row is carried off turn, nor by anybody
// while Bardic Inspiration's post-roll offer holds the table.
func (s *EffectRowsSuite) TestNoRowsOffTurnOrWhileFrozen() {
	s.cave(s.fighter(s.inspiredBy(erAlly)))
	s.Require().NotEmpty(s.mainAttack(s.afford("alice")).StatusRows, "precondition: on turn the swing has rows")

	for _, declaration := range s.afford(erAlly).Declarations {
		s.requireNoRows(declaration, "off turn")
	}

	// Inspiration's post-roll offer opens a window: the table waits on alice.
	out, err := s.mgr.Attack(s.ctx, &session.AttackInput{
		Session: erSession, Attacker: "alice", Target: erGoblin1,
		DeclarationID: s.mainAttack(s.afford("alice")).ID,
	})
	s.Require().NoError(err)
	s.Require().True(out.Paused, "precondition: the roll paused on the offer")

	for _, member := range []string{"alice", erAlly} {
		for _, declaration := range s.afford(member).Declarations {
			s.requireNoRows(declaration, member+" while frozen")
		}
	}
}

// TestNonAttackDeclarationsCarryNoRows: Move, End Turn, Activate and a save
// cast carry no rows; the same blessed cleric's spell attack does.
func (s *EffectRowsSuite) TestNonAttackDeclarationsCarryNoRows() {
	s.cave(s.blessedCleric())
	out := s.afford("cleric")

	seen := map[session.Verb]bool{}
	for _, declaration := range out.Declarations {
		switch declaration.Verb {
		case session.VerbMove, session.VerbEndTurn, session.VerbActivate:
			seen[declaration.Verb] = true
			s.requireNoRows(declaration, "no action content to describe")
		}
	}
	s.True(seen[session.VerbMove] && seen[session.VerbEndTurn] && seen[session.VerbActivate],
		"precondition: Move, EndTurn and Activate were offered: %v", seen)
	s.Require().NotEmpty(s.castOf(out, spells.GuidingBolt).StatusRows,
		"precondition: the same blessed cleric's spell attack does carry rows")

	s.requireNoRows(s.castOf(out, spells.SacredFlame), "a save cast makes no attack roll")
}

// TestSpellAttackCastCarriesBlessRow: a spell attack carries the caster's
// Bless as it does a swing.
func (s *EffectRowsSuite) TestSpellAttackCastCarriesBlessRow() {
	s.cave(s.blessedCleric())

	guidingBolt := s.castOf(s.afford("cleric"), spells.GuidingBolt)
	bless := s.statusRow(guidingBolt.StatusRows, "cleric", "blessed")
	s.Equal(session.EffectApplies, bless.State)
	s.Equal("+1d4", bless.Does)

	s.findings(findingGiver, findingAppliesTo)
}

// TestUnansweringEffectShownUnavailable: Sanctuary ends if its holder
// attacks. The old row showed it unavailable, never dropped; a status row is
// not shown at all, so the swing still compiles and the finding stands.
func (s *EffectRowsSuite) TestUnansweringEffectShownUnavailable() {
	ward := session.GivenStatusesForTest(classes.StatusRef{ID: refs.Conditions.Sanctuary().ID,
		With: map[string]any{status.GiverHole: erAlly, status.NumberCasterSaveDC: 13}})
	s.cave(s.fighter(ward...))

	attack := s.mainAttack(s.afford("alice"))
	s.True(attack.Available, "the warded fighter's swing is offered")
	for _, row := range attack.StatusRows {
		s.NotEqual(status.RefOf("sanctuary").String(), row.Ref, "today: no Sanctuary row")
	}

	s.findings(findingEndedByTheAttack, findingDescription)
}

// TestReadingRowsChangesNothing: reading the rows saves and spends nothing,
// and the swing still rolls Sneak Attack.
func (s *EffectRowsSuite) TestReadingRowsChangesNothing() {
	s.cave(s.rogue())
	saves := s.characters.saves
	before, err := json.Marshal(s.characters.byID["alice"])
	s.Require().NoError(err)

	first := s.mainAttack(s.afford("alice"))
	s.Require().NotEmpty(first.StatusRows, "precondition: there were rows to read")
	s.mainAttack(s.afford("alice"))

	s.Equal(saves, s.characters.saves, "reading rows saves nothing")
	after, err := json.Marshal(s.characters.byID["alice"])
	s.Require().NoError(err)
	s.JSONEq(string(before), string(after), "and spends nothing: Sneak Attack is still unused")

	mark := lastSeq(storyBeats(s.T(), s.mgr, erSession, "alice"))
	_, err = s.mgr.Attack(s.ctx, &session.AttackInput{
		Session: erSession, Attacker: "alice", Target: erGoblin1, DeclarationID: first.ID,
	})
	s.Require().NoError(err)
	struck := beatsNamed(storyBeatsAfter(s.T(), s.mgr, erSession, "alice", mark), string(encounter.OutcomeStruck))
	s.Require().Len(struck, 1)
	var body struct {
		DamageComponents []struct {
			Roll struct {
				Source struct {
					Ref string `json:"ref"`
				} `json:"source"`
			} `json:"roll"`
		} `json:"damage_components"`
	}
	struck[0].decode(s.T(), &body)
	sneak := false
	for _, component := range body.DamageComponents {
		if component.Roll.Source.Ref == status.RefOf("sneak_attack").String() {
			sneak = true
		}
	}
	s.True(sneak, "the swing still rolled Sneak Attack: %s", struck[0].Payload)
}

// TestEffectsAreNotSelectorMaterial: a Bless landing between two reads adds
// a row and leaves the declaration's id as it was.
func (s *EffectRowsSuite) TestEffectsAreNotSelectorMaterial() {
	s.cave(s.fighter())
	before := s.mainAttack(s.afford("alice"))
	s.Empty(before.StatusRows)

	s.landStatus("alice", s.blessedBy(erAlly))

	after := s.mainAttack(s.afford("alice"))
	s.Require().NotEmpty(after.StatusRows, "precondition: Bless landed")
	s.Equal(before.ID, after.ID, "rows describe the offer; they are not part of what selects it")
}

// TestEffectRowWireKeys: the declaration's and a candidate's status rows go
// out under status_rows with the row's keys, the state in the seam's word.
func (s *EffectRowsSuite) TestEffectRowWireKeys() {
	s.cave(s.rogue())
	attack := s.mainAttack(s.afford("alice"))

	raw, err := json.Marshal(attack)
	s.Require().NoError(err)
	var wire struct {
		StatusRows []map[string]json.RawMessage `json:"status_rows"`
		Candidates []struct {
			Member     string                       `json:"member"`
			StatusRows []map[string]json.RawMessage `json:"status_rows"`
		} `json:"candidates"`
	}
	s.Require().NoError(json.Unmarshal(raw, &wire))
	s.Require().NotEmpty(wire.StatusRows, "%s", raw)
	for _, key := range []string{"holder", "ref", "title", "state", "does", "why"} {
		s.Contains(wire.StatusRows[0], key, "%s", raw)
	}
	s.JSONEq(`"depends"`, string(wire.StatusRows[0]["state"]))

	answered := false
	for _, candidate := range wire.Candidates {
		if candidate.Member != erGoblin1 {
			continue
		}
		s.Require().Len(candidate.StatusRows, 1, "%s", raw)
		for _, key := range []string{"holder", "ref", "title", "state", "does"} {
			s.Contains(candidate.StatusRows[0], key, "%s", raw)
		}
		s.JSONEq(`"applies"`, string(candidate.StatusRows[0]["state"]))
		answered = true
	}
	s.True(answered, "goblin one answered: %s", raw)

	s.findings(findingRowID, findingDescription, findingParticipation, findingEveryCandidate)
}

// TestAttachRunsOnlyInAfford is the structural half of "rows can never refuse
// a command": across every non-test source file in this package, the one call
// to attachEffects sits inside Manager.Afford. The execution callers of
// compileOffersFor (attack, cast, activate, move, death save) therefore never
// compute a row, so nothing they decide can read one.
func (s *EffectRowsSuite) TestAttachRunsOnlyInAfford() {
	files, err := filepath.Glob("*.go")
	s.Require().NoError(err)
	callers := map[string]int{}
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		s.Require().NoError(err)
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "attachEffects" {
						callers[fn.Name.Name]++
					}
				}
				return true
			})
		}
	}
	s.Equal(map[string]int{"Afford": 1}, callers)
}

// World-priced attacks carry their current rows; unrelated declarations do
// not acquire attack rows merely because the actor is blessed.
func (s *EffectRowsSuite) TestWorldClockAttackKeepsRowsAndOtherDeclarationsDoNot() {
	held := s.blessedBy("bob")
	alice := s.fighter()
	withFreeStatuses(alice)
	s.characters = newFakeCharacters(alice, withFreeStatuses(armedFighter("bob")))
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: s.characters,
	})
	s.Require().NoError(err)
	sc := freeRoamDuelWorld()
	sc.Session = erSession
	launchScene(s.T(), mgr, sc)
	s.restoreStatuses("alice", []status.Data{held})

	out, err := mgr.Afford(s.ctx, &session.AffordInput{Session: erSession, Member: "alice"})
	s.Require().NoError(err)
	s.Require().Equal(session.ClockWorld, out.Clock, "precondition: free roam")
	s.Require().NotEmpty(out.Declarations, "precondition: world-clock verbs are offered")
	sawAttack := false
	for _, declaration := range out.Declarations {
		if declaration.Verb == session.VerbAttack {
			sawAttack = true
			s.Equal(session.EffectApplies, s.statusRow(declaration.StatusRows, "alice", "blessed").State)
			continue
		}
		s.requireNoRows(declaration, "world clock")
	}
	s.True(sawAttack, "the existing world-priced attack remains offered")

	s.findings(findingGiver)
}

// TestAffordFailsClosedWhenRowsCannotBeRead pins the fail-closed contract on
// a genuinely inconsistent sheet: a doubled Raging, which play cannot make
// (the rulebook holds a status once, and Rage refuses while one stands), is
// staged as stored data after the fight starts. The rulebook refuses to load
// the sheet ("held twice"), so no row is listed, and by the lead's ruling on
// EffectRows finding 3 an actor's own status that will not load blocks the
// panel per action rather than failing it: every action is unavailable as
// unreadable naming the doubled status, with no rows, and End Turn stands.
// An empty row list never reads as "nothing bears on this attack" because no
// attack is offered at all.
func (s *EffectRowsSuite) TestAffordFailsClosedWhenRowsCannotBeRead() {
	s.cave(s.barbarian())
	stored := s.characters.byID["alice"]
	stored.Statuses = append(stored.Statuses, stored.Statuses[0])

	out := s.afford("alice")
	sawEndTurn := false
	for _, declaration := range out.Declarations {
		s.requireNoRows(declaration, "an unreadable sheet")
		if declaration.Verb == session.VerbEndTurn {
			sawEndTurn = true
			s.True(declaration.Available, "ending the turn is still possible")
			continue
		}
		s.False(declaration.Available, "%s is not offered", declaration.Verb)
		s.Require().NotNil(declaration.Why, declaration.Verb)
		s.Equal(session.ShortfallUnreadable, declaration.Why.Reason, declaration.Verb)
		s.Contains(declaration.Why.Text, `"raging" (Raging) is held twice`, declaration.Verb)
		s.Nil(declaration.Attack, "no compiled attack to swing: %s", declaration.Verb)
	}
	s.True(sawEndTurn, "the panel offers End Turn")
}

// TestRagingAgainIsRefusedAndThePanelSurvives drives the play path that once
// produced a doubled Rage, with nothing planted: a barbarian with two charges
// rages and swings, the turn comes back round, and the rulebook refuses the
// second Rage. The Rage row reads unavailable with that reason, activating it
// anyway is refused, the sheet still holds one Raging and one spent charge,
// and Afford keeps returning the whole panel with the Raging row on Attack.
//
// The old test also decoded the stored raging condition's runtime bag (its
// first-turn progress and origin). That subject is the legacy condition blob
// and retires; its twins on statuses are
// TestALiveRagesFirstTurnProgressSurvivesTheSaveAndReload (the progress
// survives the save) and TestALiveSecondDodgeWhileHeldRenewsItAndItsCount
// (a status is held once).
func (s *EffectRowsSuite) TestRagingAgainIsRefusedAndThePanelSurvives() {
	barbarian := ragingBarbarian("alice", 2)
	barbarian.AbilityScores[abilities.DEX] = 16
	barbarian.WeaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial}
	s.cave(barbarian)
	rageRef := refs.Features.Rage().String()

	rage := activationFor(s.T(), s.afford("alice").Declarations, rageRef)
	s.Require().True(rage.Available, "precondition: the first Rage is offered")
	_, err := s.mgr.Activate(s.ctx, &session.ActivateInput{Session: erSession, Member: "alice", DeclarationID: rage.ID})
	s.Require().NoError(err)
	// A swing keeps the rage up past the turn's end.
	_, err = s.mgr.Attack(s.ctx, &session.AttackInput{
		Session: erSession, Attacker: "alice", Target: erGoblin1,
		DeclarationID: s.mainAttack(s.afford("alice")).ID,
	})
	s.Require().NoError(err)

	for _, member := range []string{"alice", erAlly} {
		_, err := s.mgr.EndTurn(s.ctx, &session.EndTurnInput{
			Session: erSession, Member: member, DeclarationID: currentEndTurnID(s.T(), s.mgr, erSession, member),
		})
		s.Require().NoError(err, "ending %s's turn", member)
	}
	turn, err := s.mgr.Turn(s.ctx, &session.TurnInput{Session: erSession, Member: "alice"})
	s.Require().NoError(err)
	s.Require().Equal("alice", turn.Active, "precondition: the turn came back round")
	s.Require().Equal(2, turn.Round)

	out := s.afford("alice")
	again := activationFor(s.T(), out.Declarations, rageRef)
	s.False(again.Available, "a barbarian already raging is not offered a second Rage")
	s.Require().NotNil(again.Why)
	s.Contains(again.Why.Text, "already raging", "the rulebook's own reason, carried verbatim")

	_, err = s.mgr.Activate(s.ctx, &session.ActivateInput{Session: erSession, Member: "alice", DeclarationID: again.ID})
	s.Require().Error(err, "and activating it anyway is refused")

	stored := storedSheet(s.T(), s.characters, "alice")
	ragings := 0
	for _, d := range stored.Statuses {
		if d.ID == "raging" {
			ragings++
		}
	}
	s.Equal(1, ragings, "the sheet holds one Raging")
	s.Equal(1, stored.Resources[resources.RageCharges].Current, "one charge spent, by the first Rage only")

	for _, panel := range []*session.AffordOutput{out, s.afford("alice")} {
		verbs := map[session.Verb]bool{}
		for _, declaration := range panel.Declarations {
			verbs[declaration.Verb] = true
		}
		s.True(verbs[session.VerbAttack] && verbs[session.VerbEndTurn] && verbs[session.VerbMove],
			"the whole panel survives: %v", verbs)
		s.Equal(session.EffectApplies, s.ragingRow(s.mainAttack(panel)).State)
	}
}
