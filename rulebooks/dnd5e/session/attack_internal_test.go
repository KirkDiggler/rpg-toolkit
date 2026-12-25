// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type aggregateRecordOrderAsGiven struct{}

func (aggregateRecordOrderAsGiven) RollInitiative(
	members []encounter.MemberID,
) ([]encounter.InitiativeRoll, error) {
	return encounter.PlacedInOrder(members), nil
}

type aggregateRecordEveryoneStanding struct{}

func (aggregateRecordEveryoneStanding) Standing(
	_ []encounter.MemberID,
) ([]encounter.MemberID, error) {
	return nil, nil
}

// Assess answers that nobody is ever down, so every asked member waits
// in contact and conscious.
func (aggregateRecordEveryoneStanding) Assess(members []encounter.MemberID) (*encounter.ParticipationAssessment, error) {
	return assessmentFromDown(members, nil), nil
}

type aggregateRecordEveryoneSees struct{}

func (aggregateRecordEveryoneSees) Sight(
	members []encounter.MemberID,
) (map[encounter.MemberID]int, error) {
	out := make(map[encounter.MemberID]int, len(members))
	for _, member := range members {
		out[member] = 1_000_000
	}
	return out, nil
}

type scriptedDice struct {
	rolls []int
	next  int
}

// Roll clamps the scripted face to the die (behavior v0.23.0 refuses a face
// above the die size; the die's top face is the row the old picker landed).
func (d *scriptedDice) Roll(_ context.Context, size int) (int, error) {
	if d.next >= len(d.rolls) {
		return 0, fmt.Errorf("scriptedDice: asked for roll %d of %d", d.next+1, len(d.rolls))
	}
	roll := d.rolls[d.next]
	d.next++
	if size >= 1 {
		roll = min(roll, size)
	}
	return roll, nil
}

func recordedStrikeCalculation(roll, modifier int) *dnd5eEvents.RollCalculation {
	return &dnd5eEvents.RollCalculation{
		Components: []dnd5eEvents.RollComponent{
			{
				Source: dnd5eEvents.RollSource{Ref: refs.Weapons.Longsword(), Name: "Longsword", SourceID: "alice"},
				Dice: &dnd5eEvents.DiceTrace{
					Notation: "1d20", DieSize: 20,
					OriginalRolls: []int{roll}, FinalRolls: []int{roll}, Subtotal: roll,
				},
			},
			{Source: dnd5eEvents.RollSource{Ref: refs.Weapons.Longsword(), Name: "Longsword"}, Modifier: &modifier},
		},
		Total: roll + modifier,
	}
}

// TestRecordProjectsSelectedStrikeDetail pins the one session-to-encounter
// projection. Resolution keeps richer internal evidence; the replay carrier
// receives only the approved ordered subset and never modifier prose.
func TestRecordProjectsSelectedStrikeDetail(t *testing.T) {
	immune := -4
	zero := 0
	struck := resolution.StrikeOutcome{
		Roll: 15, Total: 20, Calculation: recordedStrikeCalculation(15, 5),
		TargetAC: 12, Hit: true, Damage: 9,
		DamageInstances: []damage.Instance{
			{Amount: 5, Type: damage.Slashing},
			{Amount: 4, Type: damage.Fire},
		},
		DamageComponents: []dnd5eEvents.DamageComponent{
			{
				Source: dnd5eEvents.DamageSourceWeapon,
				Roll: dnd5eEvents.RollComponent{
					Source: dnd5eEvents.RollSource{Ref: refs.Weapons.Longsword(), Name: "Longsword", SourceID: "alice"},
					Dice: &dnd5eEvents.DiceTrace{
						Notation: "d8", DieSize: 8, OriginalRolls: []int{2}, FinalRolls: []int{4},
						Rerolls: []dnd5eEvents.DiceReroll{{
							DieIndex: 0, Before: 2, After: 4,
							Source: dnd5eEvents.RollSource{
								Ref:   refs.Conditions.FightingStyleGreatWeaponFighting(),
								Name:  "Great Weapon Fighting",
								Label: "reroll",
							},
						}},
						Subtotal: 4,
					},
					Modifier: &zero,
				},
				DamageType: damage.Slashing,
				Properties: []damage.Property{damage.AddsAttackAbilityModifier}, IsCritical: true,
			},
			{
				Source: dnd5eEvents.DamageSourceMonsterTrait,
				Roll: dnd5eEvents.RollComponent{
					Source:   dnd5eEvents.RollSource{Ref: refs.MonsterTraits.Immunity(), Name: "Immunity", Label: "immune"},
					Modifier: &immune,
				},
				DamageType: damage.Slashing,
			},
		},
		Folded: dnd5eEvents.AttackChainEvent{
			AdvantageSources: []dnd5eEvents.AttackModifierSource{
				{SourceRef: refs.Conditions.Hidden(), SourceID: "alice", Reason: "Hidden"},
			},
			DisadvantageSources: []dnd5eEvents.AttackModifierSource{
				{SourceRef: refs.Conditions.Dodging(), SourceID: "bob", Reason: "Dodging"},
			},
		},
	}

	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)},
		},
		Members: []encounter.MemberInput{
			{ID: "alice", Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: "bob", Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sheets:        encStandStill{},
			Sight:         aggregateRecordEveryoneSees{},
			Equipment:     encNoHandsObserved{},
			Conditions:    encNoHandsObserved{},
			Participation: aggregateRecordEveryoneStanding{},
			Initiative:    aggregateRecordOrderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   encounter.RefusingStriker{},
				Mover:     encounter.RefusingMover{},
				Announcer: encQuietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)

	definition := combatActions.Definition{Ref: *refs.Weapons.Longsword(), Name: "Longsword"}
	recorded, err := recordOne(enc, recordFor(
		&AttackInput{Attacker: "alice", Target: "bob"}, struck, definition, "roll-abc",
		concentration{},
	))
	require.NoError(t, err)
	require.NotZero(t, recorded.Seq)

	story, err := enc.Story(&encounter.StoryInput{Audience: "bob"})
	require.NoError(t, err)
	payload := string(lastStruck(t, story).Payload)
	require.JSONEq(t,
		`{"beat":"struck","actor":"alice","targets":["bob"],"roll":15,"total":20,"against":12,"amount":9,`+
			`"critical":false,"attack":{"ref":"dnd5e:weapons:longsword","name":"Longsword","damage_type":""},`+
			`"calculation":{"components":[`+
			`{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword","source_id":"alice"},"dice":{"notation":"1d20","die_size":20,"original_rolls":[15],"final_rolls":[15],"subtotal":15}},`+
			`{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword"},"modifier":5}],"total":20},`+
			`"damage_components":[`+
			`{"source":"weapon","roll":{"source":{"ref":"dnd5e:weapons:longsword","name":"Longsword","source_id":"alice"},`+
			`"dice":{"notation":"d8","die_size":8,"original_rolls":[2],"final_rolls":[4],`+
			`"rerolls":[{"die_index":0,"before":2,"after":4,"source":{"ref":"dnd5e:conditions:fighting_style_great_weapon_fighting","name":"Great Weapon Fighting","label":"reroll"}}],"subtotal":4},"modifier":0},`+
			`"damage_type":"slashing"},`+
			`{"source":"monster_trait","roll":{"source":{"ref":"dnd5e:monster_traits:immunity","name":"Immunity","label":"immune"},"modifier":-4},"damage_type":"slashing"}],`+
			`"presentation_id":"roll-abc"}`,
		payload,
	)
	for _, excluded := range []string{
		`"original_dice_rolls"`, `"properties"`, `"is_critical"`, `"reason"`, `"flat_bonus"`, `"multiplier"`,
	} {
		require.NotContains(t, payload, excluded)
	}
}

// TestRecordDamageComponentsCloneEveryRollFact pins the persistence adapter's
// whole shape: every face list, ordered reroll with its source and label, the
// zero-modifier pointer presence, the subtotal, and the multiplier-only trait
// component are copied one-for-one — and NOTHING aliases. A provider mutating
// its published graph after the projection cannot rewrite what was recorded.
func TestRecordDamageComponentsCloneEveryRollFact(t *testing.T) {
	immune := -4
	zero := 0
	in := []dnd5eEvents.DamageComponent{
		{
			Source: dnd5eEvents.DamageSourceWeapon,
			Roll: dnd5eEvents.RollComponent{
				Source: dnd5eEvents.RollSource{
					Ref: refs.Weapons.Longsword(), Name: "Longsword", Label: "primary",
				},
				Dice: &dnd5eEvents.DiceTrace{
					Notation: "2d6", DieSize: 6,
					OriginalRolls: []int{2, 5},
					Rerolls: []dnd5eEvents.DiceReroll{{
						DieIndex: 0, Before: 2, After: 5,
						Source: dnd5eEvents.RollSource{
							Ref:   refs.Conditions.FightingStyleGreatWeaponFighting(),
							Name:  "Great Weapon Fighting",
							Label: "reroll",
						},
					}},
					FinalRolls: []int{5, 5},
					Subtotal:   10,
				},
				Modifier: &zero,
			},
			DamageType: damage.Slashing,
		},
		{
			Source: dnd5eEvents.DamageSourceMonsterTrait,
			Roll: dnd5eEvents.RollComponent{
				Source:   dnd5eEvents.RollSource{Ref: refs.MonsterTraits.Immunity(), Name: "Immunity", Label: "immune"},
				Modifier: &immune,
			},
			DamageType: damage.Slashing,
		},
	}

	out := recordDamageComponents(in)
	require.Len(t, out, 2)

	weapon := out[0]
	require.Equal(t, "weapon", weapon.Source)
	require.Equal(t, "slashing", weapon.DamageType)
	require.Equal(t, "dnd5e:weapons:longsword", weapon.Roll.Source.Ref)
	require.Equal(t, "Longsword", weapon.Roll.Source.Name)
	require.Equal(t, "primary", weapon.Roll.Source.Label)
	require.NotNil(t, weapon.Roll.Modifier, "a present zero modifier stays present")
	require.Zero(t, *weapon.Roll.Modifier)
	require.NotNil(t, weapon.Roll.Dice)
	require.Equal(t, "2d6", weapon.Roll.Dice.Notation)
	require.Equal(t, []int{2, 5}, weapon.Roll.Dice.OriginalRolls)
	require.Equal(t, []int{5, 5}, weapon.Roll.Dice.FinalRolls)
	require.Equal(t, 10, weapon.Roll.Dice.Subtotal)
	require.Len(t, weapon.Roll.Dice.Rerolls, 1)
	require.Equal(t, encounter.DiceReroll{
		DieIndex: 0, Before: 2, After: 5,
		Source: encounter.RollSource{
			Ref:  "dnd5e:conditions:fighting_style_great_weapon_fighting",
			Name: "Great Weapon Fighting", Label: "reroll",
		},
	}, weapon.Roll.Dice.Rerolls[0])

	trait := out[1]
	require.Equal(t, "monster_trait", trait.Source)
	require.Nil(t, trait.Roll.Dice, "a target's answer rolls nothing")
	require.Equal(t, "dnd5e:monster_traits:immunity", trait.Roll.Source.Ref)
	require.Equal(t, "immune", trait.Roll.Source.Label, "the answer is told by its labelled line")
	require.NotNil(t, trait.Roll.Modifier)
	require.Equal(t, -4, *trait.Roll.Modifier, "and the line carries the change it made")
	require.Nil(t, trait.Multiplier, "no raw multiplier leaves resolution, so none is recorded")

	// No aliasing in either direction: mutating the provider's graph after the
	// projection cannot rewrite the recorded carrier, and the carrier's own
	// pointers are fresh.
	in[0].Roll.Dice.OriginalRolls[0] = 99
	in[0].Roll.Dice.FinalRolls[0] = 99
	in[0].Roll.Dice.Rerolls[0].After = 99
	in[0].Roll.Dice.Rerolls[0].Source.Name = "mutated"
	in[0].Roll.Modifier = nil
	in[1].Roll.Source.Name = "mutated"
	*in[1].Roll.Modifier = 9
	require.Equal(t, []int{2, 5}, out[0].Roll.Dice.OriginalRolls)
	require.Equal(t, []int{5, 5}, out[0].Roll.Dice.FinalRolls)
	require.Equal(t, 5, out[0].Roll.Dice.Rerolls[0].After)
	require.Equal(t, "Great Weapon Fighting", out[0].Roll.Dice.Rerolls[0].Source.Name)
	require.NotNil(t, out[0].Roll.Modifier, "the recorded zero modifier is independently owned")
	require.Zero(t, *out[0].Roll.Modifier)
	require.Equal(t, "Immunity", out[1].Roll.Source.Name)
	require.Equal(t, -4, *out[1].Roll.Modifier)
	require.NotSame(t, in[0].Roll.Dice, out[0].Roll.Dice)
	require.NotSame(t, in[0].Roll.Modifier, out[0].Roll.Modifier)
	require.NotSame(t, in[1].Roll.Modifier, out[1].Roll.Modifier)
}

// TestRollCalculationForClonesComponentsInOrder pins the healing calculation's
// persistence projection: components in production order, label carried, every
// pointer fresh — a provider mutation after capture cannot rewrite the record.
func TestRollCalculationForClonesComponentsInOrder(t *testing.T) {
	zero := 0
	three := 3
	in := &dnd5eEvents.RollCalculation{
		Components: []dnd5eEvents.RollComponent{
			{
				Source: dnd5eEvents.RollSource{Ref: refs.Features.SecondWind(), Name: "Second Wind", SourceID: "alice"},
				Dice: &dnd5eEvents.DiceTrace{
					Notation: "1d10", DieSize: 10,
					OriginalRolls: []int{7}, FinalRolls: []int{7}, Subtotal: 7,
				},
			},
			{
				Source: dnd5eEvents.RollSource{
					Ref: refs.Classes.Fighter(), Name: "Fighter", Label: "Fighter level",
				},
				Modifier: &three,
			},
		},
		Total: 10,
	}

	out := rollCalculationFor(in)
	require.NotNil(t, out)
	require.Len(t, out.Components, 2)
	require.Equal(t, 10, out.Total)
	require.Equal(t, "dnd5e:features:second_wind", out.Components[0].Source.Ref)
	require.Equal(t, []int{7}, out.Components[0].Dice.OriginalRolls)
	require.Equal(t, "dnd5e:classes:fighter", out.Components[1].Source.Ref)
	require.Equal(t, "Fighter level", out.Components[1].Source.Label)
	require.NotNil(t, out.Components[1].Modifier)
	require.Equal(t, 3, *out.Components[1].Modifier)

	in.Components[0].Dice.OriginalRolls[0] = 99
	in.Components[1].Source.Label = "mutated"
	in.Components[1].Modifier = &zero
	require.Equal(t, []int{7}, out.Components[0].Dice.OriginalRolls)
	require.Equal(t, "Fighter level", out.Components[1].Source.Label)
	require.Equal(t, 3, *out.Components[1].Modifier)
	require.Nil(t, rollCalculationFor(nil))
}

// halfBrokenCharacters writes the first sheet and refuses the second.
type halfBrokenCharacters struct {
	written []string
	err     error
}

func (h *halfBrokenCharacters) GetCharacter(context.Context, string) (*character.Data, error) {
	return nil, ErrNotFound
}

func (h *halfBrokenCharacters) SaveCharacter(_ context.Context, data *character.Data) error {
	if len(h.written) > 0 {
		return h.err
	}
	h.written = append(h.written, data.ID)
	return nil
}

// TestAPartialCharacterSaveNamesWhatLanded pins S6 across MULTIPLE sheets.
//
// One swing can dirty both sides — the target takes damage, and an effect that
// writes the attacker's own sheet dirties them too. If the second write fails,
// the first is ALREADY DURABLE, and a caller told only about the failure would
// retry a write that succeeded. Naming both halves is the difference between
// repair and retry, which is the whole reason the report exists.
//
// Tested against saveDirty directly rather than through a swing, because no v1
// interaction dirties two character sheets: the strike damages its target and
// nothing yet writes the attacker back. A test that drove this through Attack
// would skip, and a skipping test proves nothing. When an effect that writes
// the swinger arrives, this pin is already here and already honest.
func TestAPartialCharacterSaveNamesWhatLanded(t *testing.T) {
	broken := errors.New("store is down")
	store := &halfBrokenCharacters{err: broken}
	m := &Manager{characters: store}

	err := m.saveDirty(context.Background(), &writeScope{data: &SessionData{}}, &resolution.Output{
		DirtyCharacters: []*character.Data{{ID: "alice"}, {ID: "bob"}},
	})

	require.Error(t, err)
	var saved *SaveError
	require.ErrorAs(t, err, &saved)
	require.ErrorIs(t, err, broken)

	require.Equal(t, []string{"character:alice"}, saved.Report.Written,
		"alice's sheet is durable and the caller must not be told to retry it")
	require.Equal(t, []string{"character:bob"}, saved.Report.Failed,
		"and bob's is the one that needs repair")
}

func cloneFixture[T any](in *T) (*T, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type strikeSessions struct {
	byID  map[string]*SessionData
	saves int
}

func (s *strikeSessions) GetSession(_ context.Context, id string) (*SessionData, error) {
	data, ok := s.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneFixture(data)
}

func (s *strikeSessions) SaveSession(_ context.Context, data *SessionData) error {
	s.saves++
	s.byID[data.ID] = data
	return nil
}

type strikeEncounters struct {
	byID    map[string]*encounter.EncounterData
	saves   int
	records int
}

func (s *strikeEncounters) GetEncounter(_ context.Context, id string) (*encounter.EncounterData, error) {
	data, ok := s.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneFixture(data)
}

func (s *strikeEncounters) SaveEncounter(_ context.Context, id string, data *encounter.EncounterData) error {
	s.saves++
	if previous, ok := s.byID[id]; ok {
		before, after := strikeNextSeq(previous), strikeNextSeq(data)
		if after > before {
			s.records += int(after - before)
		}
	}
	s.byID[id] = data
	return nil
}

func strikeNextSeq(data *encounter.EncounterData) uint64 {
	if data == nil || data.Log.NextSeq == 0 {
		return 1
	}
	return data.Log.NextSeq
}

type strikeCharacters struct {
	byID  map[string]*character.Data
	saves int
}

func (s *strikeCharacters) GetCharacter(_ context.Context, id string) (*character.Data, error) {
	data, ok := s.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneFixture(data)
}

func (s *strikeCharacters) SaveCharacter(_ context.Context, data *character.Data) error {
	s.saves++
	s.byID[data.ID] = data
	return nil
}

func TestProjectCandidatesDefensivelyCopiesWhy(t *testing.T) {
	why := &Shortfall{Reason: ShortfallTargetOutOfReach, Text: "original"}
	projected := projectCandidates([]targetPreflight{{member: "bob", available: false, why: why}})
	require.Len(t, projected, 1)
	require.NotSame(t, why, projected[0].Why)
	projected[0].Why.Text = "mutated by caller"
	require.Equal(t, "original", why.Text)
}

// TestMoveRegenerationSkipsAttackTargetPreflight proves a current Move
// selector does not inherit Attack's target dependencies. The selector comes
// from a normal full Afford compilation; after that, Attack's shared target
// gate is made unreadable. Regenerating Move must neither ask that gate nor
// fail because the unrelated Attack can no longer compile.
func TestMoveRegenerationSkipsAttackTargetPreflight(t *testing.T) {
	ctx := context.Background()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	characters := &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"),
		"bob":   strikeFixtureFighter("bob"),
	}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{}, TurnDriver: Pass{}, Sessions: sessions, Encounters: encounters,
		Characters: characters,
	})
	require.NoError(t, err)

	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
	}
	launchScene(t, mgr, sc)
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")
	authorTurnClock(t, encounters.byID["sess"], []string{"alice", "bob"}, 0)

	afford, err := mgr.Afford(ctx, &AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	var move Declaration
	for _, declaration := range afford.Declarations {
		if declaration.Verb == VerbMove {
			move = declaration
			break
		}
	}
	require.True(t, move.Available)
	require.NotEmpty(t, move.ID)

	calls := 0
	mgr.targetPreflight = func(
		_ *encounter.Encounter, _ map[string]spatial.Position, _ []perception.Holding, _ string, _ int,
	) ([]targetPreflight, error) {
		calls++
		return nil, errors.New("injected Attack target preflight failure")
	}

	moved, err := mgr.Move(ctx, &MoveInput{
		Session: "sess", Member: "alice", DeclarationID: move.ID,
		Path: []spatial.Position{{X: 1, Y: 2}},
	})
	require.NoError(t, err)
	require.Len(t, moved.Steps, 1)
	require.Zero(t, calls, "Move regeneration must not read Attack target dependencies")
}

// TestInjectedTargetPreflightRefusalChangesAffordAndAttack proves projection
// and execution share one target gate. The injected refusal appears verbatim
// on Afford's candidate and makes the echoed Attack selector stale before any
// die rolls; an independent execution preflight would let the attack through.
func TestInjectedTargetPreflightRefusalChangesAffordAndAttack(t *testing.T) {
	ctx := context.Background()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	characters := &strikeCharacters{byID: map[string]*character.Data{
		"alice": strikeFixtureFighter("alice"),
		"bob":   strikeFixtureFighter("bob"),
	}}
	roller := &scriptedDice{rolls: []int{17, 4}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: roller, TurnDriver: Pass{}, Sessions: sessions, Encounters: encounters,
		Characters: characters,
	})
	require.NoError(t, err)

	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
	}
	launchScene(t, mgr, sc)
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")
	authorTurnClock(t, encounters.byID["sess"], []string{"alice", "bob"}, 0)

	injected := Shortfall{Reason: ShortfallTargetOutOfReach, Text: "injected target refusal"}
	calls := 0
	mgr.targetPreflight = func(
		_ *encounter.Encounter, _ map[string]spatial.Position, _ []perception.Holding, member string, _ int,
	) ([]targetPreflight, error) {
		calls++
		require.Equal(t, "alice", member)
		why := injected
		return []targetPreflight{{member: "bob", available: false, why: &why}}, nil
	}

	afford, err := mgr.Afford(ctx, &AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	var attack Declaration
	for _, declaration := range afford.Declarations {
		if declaration.Verb == VerbAttack {
			attack = declaration
			break
		}
	}
	require.NotEmpty(t, attack.ID)
	require.False(t, attack.Available)
	require.Len(t, attack.Candidates, 1)
	require.Equal(t, injected, *attack.Candidates[0].Why)

	// Isolate the attempted Attack from setup and Afford. Counters prove no
	// repository or story mutation occurred; the state comparison separately
	// pins position and clock.
	sessions.saves, encounters.saves, encounters.records, characters.saves = 0, 0, 0, 0
	beforeState, err := json.Marshal(struct {
		Clock   any
		Bubbles any
		Members any
	}{encounters.byID["sess"].Clock, encounters.byID["sess"].Bubbles, encounters.byID["sess"].Members})
	require.NoError(t, err)

	out, err := mgr.Attack(ctx, &AttackInput{
		Session: "sess", Attacker: "alice", Target: "bob", DeclarationID: attack.ID,
	})
	require.ErrorIs(t, err, ErrStaleDeclaration)
	require.Nil(t, out)
	require.Equal(t, 2, calls, "Afford and regenerated Attack each use the shared seam")
	require.Zero(t, roller.next, "the injected refusal precedes every attack roll")
	require.Zero(t, characters.saves, "target preflight refusal writes no character")
	require.Zero(t, sessions.saves, "target preflight refusal writes no session")
	require.Zero(t, encounters.saves, "target preflight refusal writes no encounter")
	require.Zero(t, encounters.records, "target preflight refusal records no story beat")
	afterState, err := json.Marshal(struct {
		Clock   any
		Bubbles any
		Members any
	}{encounters.byID["sess"].Clock, encounters.byID["sess"].Bubbles, encounters.byID["sess"].Members})
	require.NoError(t, err)
	require.JSONEq(t, string(beforeState), string(afterState), "target preflight refusal changes no position or clock")
}

func TestAttackVariantsShareOneTargetPreflight(t *testing.T) {
	ctx := context.Background()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	alice := strikeFixtureFighter("alice")
	alice.Inventory = []character.InventoryItemData{
		{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Shortsword), Quantity: 1},
		{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Scimitar), Quantity: 1},
	}
	alice.EquipmentSlots = character.EquipmentSlots{
		character.SlotMainHand: string(weapons.Shortsword),
		character.SlotOffHand:  string(weapons.Scimitar),
	}
	alice.ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 0, BonusActionsRemaining: 1,
		ReactionsRemaining: 1, MovementRemaining: 30,
		Granted: map[character.GrantedActionKey]int{character.GrantedOffHandStrikes: 1},
	}
	characters := &strikeCharacters{byID: map[string]*character.Data{
		"alice": alice,
		"bob":   strikeFixtureFighter("bob"),
	}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{}, TurnDriver: Pass{}, Sessions: sessions, Encounters: encounters,
		Characters: characters,
	})
	require.NoError(t, err)

	sc := scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1)},
	}
	launchScene(t, mgr, sc)
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")
	authorTurnClock(t, encounters.byID["sess"], []string{"alice", "bob"}, 0)
	// Launch long-rests alice, which restores the action this fixture spent;
	// the spent economy is written back after it.
	characters.byID["alice"] = alice

	calls := 0
	mgr.targetPreflight = func(
		_ *encounter.Encounter, _ map[string]spatial.Position, _ []perception.Holding, _ string, _ int,
	) ([]targetPreflight, error) {
		calls++
		return []targetPreflight{{member: "bob", available: true}}, nil
	}

	afford, err := mgr.Afford(ctx, &AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	attacks := make([]Declaration, 0, 2)
	for _, declaration := range afford.Declarations {
		if declaration.Verb == VerbAttack {
			attacks = append(attacks, declaration)
		}
	}
	require.Len(t, attacks, 2)
	require.Equal(t, 1, calls, "all Attack variants share one target preflight snapshot")
	require.Equal(t, attacks[0].Candidates, attacks[1].Candidates)
}

func strikeFixtureFighter(id string) *character.Data {
	return &character.Data{
		ID:       id,
		PlayerID: "player-" + id,
		Name:     id,
		Level:    3,
		Levels: []character.LevelEntry{
			{Level: 1, ClassID: classes.Fighter, HitPointGain: 12, HitPointMethod: character.HitPointMethodMax},
			{Level: 2, ClassID: classes.Fighter, HitPointGain: 8, HitPointMethod: character.HitPointMethodAverage},
			{Level: 3, ClassID: classes.Fighter, HitPointGain: 8, HitPointMethod: character.HitPointMethodAverage},
		},
		ClassID: classes.Fighter,
		RaceID:  races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints:           24,
		MaxHitPoints:        28,
		ProficiencyBonus:    2,
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponMartial},
		Inventory: []character.InventoryItemData{{
			Type: shared.EquipmentTypeWeapon, ID: string(weapons.Longsword), Quantity: 1,
		}},
		EquipmentSlots: character.EquipmentSlots{character.SlotMainHand: string(weapons.Longsword)},
		Statuses:       createdStatuses(classes.Fighter, 3),
	}
}

// TestAPersistedMonsterPriceIsPaidFromItsSheetOrRefusedBeforeRolling guards
// the same danger the test of its older name did: a monster's action that
// states a price must never be a free hit.
//
// BEFORE (until 2026-11-26): the door refused a monster as a payer, so the seam
// refused the strike before any die rolled. NOW (rpg-project#1131, resolver
// v0.83.0): the door charges the monster's own sheet, so the guard is that a
// priced strike is PAID, and one that cannot be paid is refused before any die
// rolls. The fixture is the same: a skeleton whose stored actions each state a
// price of one action, and a fighter. The brief is
// https://github.com/KirkDiggler/rpg-project/issues/1198 (Amendment 1).
func TestAPersistedMonsterPriceIsPaidFromItsSheetOrRefusedBeforeRolling(t *testing.T) {
	ctx := context.Background()
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	characters := &strikeCharacters{byID: map[string]*character.Data{"fighter": strikeFixtureFighter("fighter")}}
	roller := &scriptedDice{rolls: []int{17, 4, 17, 4}}

	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: roller, TurnDriver: Pass{},
		Sessions: sessions, Encounters: encounters, Characters: characters,
	})
	require.NoError(t, err)

	launchScene(t, mgr, scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("tomb", 0, 0, 12, 6)}},
		Party:    []sceneSeat{seatAt("fighter", 0, 0)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("skel-1", refs.Monsters.Skeleton().String(), 1, 0)},
		Endings:  []encounter.EndingInput{{Key: "withdraw", Trigger: encounter.TriggerExternal{}}},
	})
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")

	stored, err := sessions.GetSession(ctx, "sess")
	require.NoError(t, err)
	var actionRef *core.Ref
	for i := range stored.NPCs {
		if stored.NPCs[i].ID != "skel-1" {
			continue
		}
		for j := range stored.NPCs[i].Actions {
			stored.NPCs[i].Actions[j].Cost = &combat.SpendProfile{
				Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
			}
		}
		actionRef = refs.Weapons.Shortsword()
	}
	require.NotNil(t, actionRef, "the spawned skeleton must be the persisted attacker under test")
	require.NoError(t, sessions.SaveSession(ctx, stored))

	roller.next = 0 // isolate the strike: Join/Spawn already spent formation dice.

	scope, err := mgr.openForWrite(ctx, "sess")
	require.NoError(t, err)
	seam := strikerSeam{m: mgr, scope: scope}
	beforeStory, err := scope.enc.Story(&encounter.StoryInput{Audience: "fighter"})
	require.NoError(t, err)

	// The first strike is paid, not refused: the dice roll, the story gains
	// the strike's beat, and the sheet shows the action spent.
	require.NoError(t, seam.Strike(ctx, scope.enc, "skel-1", "fighter", *actionRef))
	require.Positive(t, roller.next, "the paid strike rolled its dice")
	afterFirst, err := scope.enc.Story(&encounter.StoryInput{Audience: "fighter"})
	require.NoError(t, err)
	require.Greater(t, len(afterFirst), len(beforeStory), "the strike told its beat")
	sheet, found := npcSheet(scope.data, "skel-1")
	require.True(t, found)
	require.Equal(t, 0, sheet.SlotsLeft(coreCombat.ActionStandard), "the stored sheet paid its action")
	require.Equal(t, 1, sheet.SlotsLeft(coreCombat.ActionBonus))
	require.Equal(t, 1, sheet.SlotsLeft(coreCombat.ActionReaction))
	sheetAfterFirst, err := json.Marshal(sheet)
	require.NoError(t, err)
	rolledAfterFirst := roller.next
	fighter, err := mgr.sheetsFor(nil).load(ctx, "participant", "fighter")
	require.NoError(t, err)
	hpAfterFirst := fighter.HitPoints

	// A second strike before its turn start cannot be paid: refused before
	// any die rolls, and nothing changes.
	err = seam.Strike(ctx, scope.enc, "skel-1", "fighter", *actionRef)
	require.Error(t, err)
	require.ErrorIs(t, err, ErrCannotAfford)
	require.Equal(t, rolledAfterFirst, roller.next, "the refused strike rolls nothing")
	fighter, err = mgr.sheetsFor(nil).load(ctx, "participant", "fighter")
	require.NoError(t, err)
	require.Equal(t, hpAfterFirst, fighter.HitPoints, "no free hit lands")
	afterSecond, err := scope.enc.Story(&encounter.StoryInput{Audience: "fighter"})
	require.NoError(t, err)
	require.Len(t, afterSecond, len(afterFirst), "a refusal appends no strike beat")
	sheet, found = npcSheet(scope.data, "skel-1")
	require.True(t, found)
	sheetAfterSecond, err := json.Marshal(sheet)
	require.NoError(t, err)
	require.JSONEq(t, string(sheetAfterFirst), string(sheetAfterSecond), "the stored sheet is as the first strike left it")
}

// recordOne tells one outcome as a train of one, the shape every lone record
// in the seam takes.
func recordOne(enc *encounter.Encounter, in *encounter.RecordInput) (*encounter.TrainLanded, error) {
	out, err := enc.RecordTrain(&encounter.RecordTrainInput{Units: []encounter.TrainUnit{{Outcome: in}}})
	if err != nil {
		return nil, err
	}
	return &out.Units[0], nil
}

// lastStruck is the latest struck beat in a story. Since an attack turns its
// attacker toward its target (sneaking R13), the strike is followed by the
// watchers' re-look at the attacker, so the strike is no longer always last.
func lastStruck(t *testing.T, story []record.Entry) record.Entry {
	t.Helper()
	for i := len(story) - 1; i >= 0; i-- {
		var beat struct {
			Beat string `json:"beat"`
		}
		if json.Unmarshal(story[i].Payload, &beat) == nil && beat.Beat == "struck" {
			return story[i]
		}
	}
	t.Fatalf("the story holds no struck beat")
	return record.Entry{}
}
