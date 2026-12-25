package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/chain"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type actionRoller struct {
	singles []int
	pairs   [][]int
	damage  [][]int
	calls   int
}

func (r *actionRoller) Roll(_ context.Context, _ int) (int, error) {
	r.calls++
	if len(r.singles) == 0 {
		return 0, errors.New("no scripted single")
	}
	value := r.singles[0]
	r.singles = r.singles[1:]
	return value, nil
}

func (r *actionRoller) RollN(_ context.Context, count, sides int) ([]int, error) {
	r.calls++
	var queue *[][]int
	if sides == 20 && count == 2 {
		queue = &r.pairs
	} else {
		queue = &r.damage
	}
	if len(*queue) == 0 {
		return nil, errors.New("no scripted roll group")
	}
	values := (*queue)[0]
	*queue = (*queue)[1:]
	return values, nil
}

func actionWorld(t *testing.T, targetX float64) encounter.EncounterData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room", 0, 30, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 1, Y: 1}},
			{ID: heroID, Kind: encounter.KindPlayer, Position: spatial.Position{X: targetX, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)
	return enc.ToData()
}

func actionHero() *character.Data {
	return &character.Data{
		ID: heroID, PlayerID: "player", Name: "Hero", Level: 1, ClassID: "fighter", RaceID: races.Human,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
		HitPoints: 20, MaxHitPoints: 20, ProficiencyBonus: 2,
	}
}

func resolveActionDefinition(
	t *testing.T, definition combatActions.Definition, targetX float64, roller dice.Roller,
) (*Output, error) {
	machine, err := NewAction(&ActionInput{
		Definition: definition, AttackerID: wolfID, TargetID: heroID, Roller: roller,
	})
	require.NoError(t, err)
	return Resolve(context.Background(), &Input{Game: rulebookGame(),
		World: actionWorld(t, targetX),
		Participants: []Participant{
			{Monster: monsters.NewWolf(wolfID).ToData()},
			{Character: actionHero()},
		},
		Machine: machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})
}

func resolveActionDefinitionAgainstMonster(
	t *testing.T, definition combatActions.Definition, roller dice.Roller,
) (*Output, error) {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  hexCanvas(),
			Regions: []encounter.RegionInput{rectRegion("room", 0, 10, 10)},
		},
		Members: []encounter.MemberInput{
			{ID: wolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 1, Y: 1}},
			{ID: secondWolfID, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors: encounter.Actors{
				Striker:   noAttacksExpected{},
				Mover:     encounter.RefusingMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)
	machine, err := NewAction(&ActionInput{
		Definition: definition, AttackerID: wolfID, TargetID: secondWolfID, Roller: roller,
	})
	require.NoError(t, err)
	return Resolve(context.Background(), &Input{Game: rulebookGame(),
		World: enc.ToData(),
		Participants: []Participant{
			{Monster: monsters.NewWolf(wolfID).ToData()},
			{Monster: monsters.NewSkeleton(secondWolfID).ToData()},
		},
		Machine: machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	})
}

func TestAttackRequiresItsRollerDuringPurePreflight(t *testing.T) {
	hero := actionHero()
	hero.ActionEconomy = &character.ActionEconomyData{ActionsRemaining: 1}
	machine := NewStrike(&StrikeInput{
		Definition: validMeleeDefinition(), AttackerID: heroID, TargetID: wolfID,
	})
	bus := events.NewEventBus()
	folds := 0
	_, err := dnd5eEvents.AttackChain.On(bus).SubscribeWithChain(context.Background(),
		func(_ context.Context, event dnd5eEvents.AttackChainEvent,
			c chain.Chain[dnd5eEvents.AttackChainEvent],
		) (chain.Chain[dnd5eEvents.AttackChainEvent], error) {
			folds++
			return c, nil
		})
	require.NoError(t, err)
	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: hero}, {Monster: monsters.NewWolf(wolfID).ToData()}},
		Machine:      machine,
		Cost:         &Cost{PayerID: heroID, Profile: oneAction(), Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	}, newSurface(bus))
	require.ErrorIs(t, err, ErrNoRoller)
	require.Nil(t, out)
	require.Zero(t, folds, "a missing operation roller is refused before payment or attack-chain work")
	require.Equal(t, 1, hero.ActionEconomy.ActionsRemaining)
}

func TestBaneAttackUsesOneSelectedContributionAndRecordsCalculation(t *testing.T) {
	baneA := fixtureNamed(t, namedFixtureInput{Ref: refs.Conditions.Baned(), Member: wolfID, Source: "caster-a", Origin: refs.Spells.Bane()})
	baneB := fixtureNamed(t, namedFixtureInput{Ref: refs.Conditions.Baned(), Member: wolfID, Source: "caster-b", Origin: refs.Spells.Bane()})
	baneAJSON, err := baneA.ToJSON()
	require.NoError(t, err)
	baneBJSON, err := baneB.ToJSON()
	require.NoError(t, err)
	attacker := monsters.NewWolf(wolfID).ToData()
	attacker.Conditions = []json.RawMessage{baneAJSON, baneBJSON}
	roller := &actionRoller{singles: []int{15}, damage: [][]int{{3}, {4}}}
	machine, err := NewAction(&ActionInput{
		Definition: validMeleeDefinition(), AttackerID: wolfID, TargetID: heroID, Roller: roller,
	})
	require.NoError(t, err)
	out, err := Resolve(context.Background(), &Input{Game: rulebookGame(),
		World: actionWorld(t, 2),
		Participants: []Participant{{Monster: attacker}, {Character: actionHero()},
			fixtureOwnerParticipant(t, "caster-a", refs.Spells.Bane(), baneA.ConditionAddress()),
			fixtureOwnerParticipant(t, "caster-b", refs.Spells.Bane(), baneB.ConditionAddress())},
		Machine: machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	})
	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.NotNil(t, outcome.Calculation)
	require.Equal(t, 16, outcome.Total)
	require.Equal(t, 16, outcome.Calculation.Total)
	require.Len(t, outcome.Calculation.Components, 3)
	require.True(t, outcome.Calculation.Components[2].SubtractDice)
	require.Equal(t, "caster-a", outcome.Calculation.Components[2].Source.SourceID)
	require.Equal(t, []int{3}, outcome.Calculation.Components[2].Dice.FinalRolls)
	require.Equal(t, 3, roller.calls, "one d20, one selected Bane d4, and one damage pool")
}

func TestBaneWithAdvantageRollsTwoD20FacesAndOneD4(t *testing.T) {
	bane := fixtureNamed(t, namedFixtureInput{Ref: refs.Conditions.Baned(), Member: wolfID, Source: "caster-a", Origin: refs.Spells.Bane()})
	baneJSON, err := bane.ToJSON()
	require.NoError(t, err)
	trueStrikeJSON, err := conditions.NewTrueStrikeCondition(wolfID, heroID, "").ToJSON()
	require.NoError(t, err)
	attacker := monsters.NewWolf(wolfID).ToData()
	attacker.Conditions = []json.RawMessage{baneJSON, trueStrikeJSON}
	roller := &actionRoller{pairs: [][]int{{10, 15}}, damage: [][]int{{3}, {4}}}
	machine, err := NewAction(&ActionInput{
		Definition: validMeleeDefinition(), AttackerID: wolfID, TargetID: heroID, Roller: roller,
	})
	require.NoError(t, err)
	out, err := Resolve(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: attacker}, {Character: actionHero()}, fixtureOwnerParticipant(t, "caster-a", refs.Spells.Bane(), bane.ConditionAddress())},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	})
	require.NoError(t, err)
	calculation := out.Outcome.(StrikeOutcome).Calculation
	require.Equal(t, []int{10, 15}, calculation.Components[0].Dice.OriginalRolls)
	require.Equal(t, []int{1}, calculation.Components[0].Dice.KeptIndices)
	require.Equal(t, []int{3}, calculation.Components[2].Dice.FinalRolls)
	require.Equal(t, 3, roller.calls)
}

func TestUnknownContentRefResolvesByProfile(t *testing.T) {
	definition := validMeleeDefinition()
	definition.Ref.ID = "unknown-claw"
	roller := &actionRoller{singles: []int{15}, damage: [][]int{{3}}}

	out, err := resolveActionDefinition(t, definition, 2, roller)

	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.True(t, outcome.Hit)
	require.Equal(t, 5, outcome.Damage)
}

func TestDeliveryRangeAndLongRangeDisadvantage(t *testing.T) {
	t.Run("melee beyond reach refuses before dice", func(t *testing.T) {
		roller := &actionRoller{}
		_, err := resolveActionDefinition(t, validMeleeDefinition(), 3, roller)
		require.ErrorIs(t, err, ErrOutOfRange)
		require.Zero(t, roller.calls)
	})

	t.Run("ranged inside normal range rolls once", func(t *testing.T) {
		definition := validMeleeDefinition()
		definition.Attack.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 40}}
		roller := &actionRoller{singles: []int{15}, damage: [][]int{{3}}}
		out, err := resolveActionDefinition(t, definition, 4, roller)
		require.NoError(t, err)
		outcome := out.Outcome.(StrikeOutcome)
		require.Empty(t, outcome.Folded.DisadvantageSources)
		require.Equal(t, contributions.Frame{}, outcome.Folded.Frame,
			"the authoritative frame stays inside resolution; the outcome carries none")
	})

	t.Run("ranged beyond long range refuses before dice", func(t *testing.T) {
		definition := validMeleeDefinition()
		definition.Attack.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 40}}
		roller := &actionRoller{}
		_, err := resolveActionDefinition(t, definition, 10, roller)
		require.ErrorIs(t, err, ErrOutOfRange)
		require.Contains(t, err.Error(), "distance 9 cells exceeds maximum 8 cells (40 feet)")
		require.Zero(t, roller.calls)
	})

	t.Run("ranged long range takes lower die with attribution", func(t *testing.T) {
		definition := validMeleeDefinition()
		definition.Attack.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 40}}
		roller := &actionRoller{pairs: [][]int{{17, 4}}, damage: [][]int{{3}}}
		out, err := resolveActionDefinition(t, definition, 7, roller)
		require.NoError(t, err)
		outcome := out.Outcome.(StrikeOutcome)
		require.Equal(t, 4, outcome.Roll)
		require.Len(t, outcome.Folded.DisadvantageSources, 1)
		require.Equal(t, definition.Ref, *outcome.Folded.DisadvantageSources[0].SourceRef)

		// The pair the fold decided on reaches the log intact, and the record
		// says which rule kept the lower face (rpg-project#462 R1).
		die := outcome.Calculation.Components[0].Dice
		require.Equal(t, "2d20", die.Notation)
		require.Equal(t, []int{17, 4}, die.FinalRolls, "the discarded 17 is kept, not thrown away")
		require.Equal(t, []int{1}, die.KeptIndices)
		require.NotNil(t, die.Keep)
		require.Equal(t, dnd5eEvents.KeepDisadvantage, die.Keep.Rule)
		require.Len(t, die.Keep.Imposed, 1)
		require.Equal(t, "target is beyond normal range", die.Keep.Imposed[0].Name)
		require.Equal(t, wolfID, die.Keep.Imposed[0].SourceID)
		require.Equal(t, wolfID, outcome.Calculation.Components[0].Source.SourceID,
			"and the d20 itself is the attacker's, not the weapon definition's")
	})

	t.Run("inside normal range records no keep rule", func(t *testing.T) {
		definition := validMeleeDefinition()
		definition.Attack.Delivery = combatActions.AttackDelivery{Ranged: &combatActions.RangedDelivery{NormalFeet: 20, LongFeet: 40}}
		roller := &actionRoller{singles: []int{15}, damage: [][]int{{3}}}
		out, err := resolveActionDefinition(t, definition, 4, roller)
		require.NoError(t, err)
		outcome := out.Outcome.(StrikeOutcome)

		die := outcome.Calculation.Components[0].Dice
		require.Equal(t, "1d20", die.Notation)
		require.Nil(t, die.Keep, "nobody touched the pool, and the zero value says so")
	})
}

func TestConditionDeclarationsApplyInOrder(t *testing.T) {
	definition := validMeleeDefinition()
	definition.Attack.OnHit = []combatActions.ConditionApplication{
		{Ref: *refs.Conditions.Prone()},
		{Ref: *refs.Conditions.Disengaging(), Save: saves.NewSaveGate(abilities.STR, 30)},
	}
	roller := &actionRoller{singles: []int{20, 2}, damage: [][]int{{3}, {2}}}

	out, err := resolveActionDefinition(t, definition, 2, roller)

	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.Len(t, outcome.Conditions, 2)
	require.Equal(t, refs.Conditions.Prone(), &outcome.Conditions[0].Ref)
	require.True(t, outcome.Conditions[0].Applied)
	require.Nil(t, outcome.Conditions[0].Contest)
	require.Equal(t, refs.Conditions.Disengaging(), &outcome.Conditions[1].Ref)
	require.True(t, outcome.Conditions[1].Applied)
	require.NotNil(t, outcome.Conditions[1].Contest)
}

func TestConditionOnlyAttackSkipsDamageAndStillApplies(t *testing.T) {
	definition := validMeleeDefinition()
	definition.Attack.Damage = nil
	definition.Attack.OnHit = []combatActions.ConditionApplication{{Ref: *refs.Conditions.Prone()}}
	roller := &actionRoller{singles: []int{20}}

	out, err := resolveActionDefinition(t, definition, 2, roller)

	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.Zero(t, outcome.Damage)
	require.Len(t, outcome.Conditions, 1)
	require.True(t, outcome.Conditions[0].Applied)
}

func TestAutomaticConditionPersistsOnAMonsterTarget(t *testing.T) {
	definition := validMeleeDefinition()
	definition.Attack.Damage = nil
	definition.Attack.OnHit = []combatActions.ConditionApplication{{Ref: *refs.Conditions.Prone()}}

	out, err := resolveActionDefinitionAgainstMonster(t, definition, &actionRoller{singles: []int{20}})

	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.Len(t, outcome.Conditions, 1)
	require.True(t, outcome.Conditions[0].Applied)
	require.Len(t, out.DirtyMonsters, 1)
	require.Equal(t, secondWolfID, out.DirtyMonsters[0].ID)
	// What was written back is what the catalog holds plus the one condition
	// this strike applied, last. Attach grants nothing, so nothing else joins
	// the stored sheet on the way past (rpg-toolkit#1965).
	persisted := out.DirtyMonsters[0].Conditions
	require.Equal(t,
		append(storedRefs(t, monsters.NewSkeleton(secondWolfID).ToData().Conditions), refs.Conditions.Prone().String()),
		storedRefs(t, persisted))
	require.Contains(t, string(persisted[len(persisted)-1]), refs.Conditions.Prone().ID)
}

func TestSpellAttackDamageKeepsItsSpellSource(t *testing.T) {
	definition := validMeleeDefinition()
	definition.Attack.Category = combatActions.AttackCategorySpell

	out, err := resolveActionDefinition(t, definition, 2, &actionRoller{
		singles: []int{15}, damage: [][]int{{3}},
	})

	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.Len(t, outcome.DamageComponents, 1)
	require.Equal(t, dnd5eEvents.DamageSourceSpell, outcome.DamageComponents[0].Source)
}

func TestCancelledAttackStopsBeforeDiceAndDamage(t *testing.T) {
	definition := validMeleeDefinition()
	roller := &actionRoller{singles: []int{20}, damage: [][]int{{6}}}
	bus := events.NewEventBus()
	_, err := dnd5eEvents.AttackChain.On(bus).SubscribeWithChain(context.Background(),
		func(_ context.Context, _ dnd5eEvents.AttackChainEvent,
			c chain.Chain[dnd5eEvents.AttackChainEvent],
		) (chain.Chain[dnd5eEvents.AttackChainEvent], error) {
			cancel := func(_ context.Context, event dnd5eEvents.AttackChainEvent) (dnd5eEvents.AttackChainEvent, error) {
				event.CancellationSources = append(event.CancellationSources, dnd5eEvents.AttackModifierSource{
					SourceRef: &definition.Ref,
					SourceID:  heroID,
					Reason:    "test cancellation",
				})
				return event, nil
			}
			return c, c.Add(combat.StageConditions, "cancel_test_attack", cancel)
		})
	require.NoError(t, err)
	machine, err := NewAction(&ActionInput{
		Definition: definition, AttackerID: wolfID, TargetID: heroID, Roller: roller,
	})
	require.NoError(t, err)

	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World: actionWorld(t, 2),
		Participants: []Participant{
			{Monster: monsters.NewWolf(wolfID).ToData()},
			{Character: actionHero()},
		},
		Machine: machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	}, newSurface(bus))

	require.NoError(t, err)
	outcome := out.Outcome.(StrikeOutcome)
	require.Len(t, outcome.Folded.CancellationSources, 1)
	require.False(t, outcome.Hit)
	require.Zero(t, outcome.Damage)
	require.Zero(t, roller.calls)
	require.Empty(t, out.DirtyCharacters)
	require.Empty(t, out.DirtyMonsters)
}

func TestStrikeAtZeroUpdatesAuthoritativeDeathSaveProgress(t *testing.T) {
	tests := []struct {
		name     string
		state    *saves.DeathSaveState
		roller   *actionRoller
		critical bool
		rolls    []int
		want     *saves.DeathSaveState
	}{
		{
			name:   "normal damage adds one failure",
			state:  &saves.DeathSaveState{Successes: 1},
			roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
			rolls:  []int{3},
			want:   &saves.DeathSaveState{Successes: 1, Failures: 1},
		},
		{
			name:     "critical damage adds two failures",
			state:    &saves.DeathSaveState{},
			roller:   &actionRoller{singles: []int{20}, damage: [][]int{{3}, {4}}},
			critical: true,
			rolls:    []int{3, 4},
			want:     &saves.DeathSaveState{Failures: 2},
		},
		{
			name:   "damage removes stabilization before adding a failure",
			state:  &saves.DeathSaveState{Successes: 3, Stabilized: true},
			roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
			rolls:  []int{3},
			want:   &saves.DeathSaveState{Successes: 3, Failures: 1},
		},
		{
			name:   "the third failure makes the character dead",
			state:  &saves.DeathSaveState{Failures: 2},
			roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
			rolls:  []int{3},
			want:   &saves.DeathSaveState{Failures: 3, Dead: true},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			target := deathSaveStrikeTarget(tc.state)
			original := *target.DeathSaveState
			definition := validMeleeDefinition()

			out, err := resolveStrikeAgainstDeathSaveTarget(t, target, definition, tc.roller, nil)

			require.NoError(t, err)
			struck := out.Outcome.(StrikeOutcome)
			require.True(t, struck.Hit)
			require.Positive(t, struck.Damage)
			require.Equal(t, tc.critical, struck.Critical)
			require.Len(t, struck.DamageComponents, 1)
			trace := struck.DamageComponents[0].Roll
			require.NotNil(t, trace.Source.Ref)
			require.Equal(t, definition.Ref, *trace.Source.Ref)
			require.Equal(t, definition.Name, trace.Source.Name)
			require.NotNil(t, trace.Dice)
			require.Equal(t, tc.rolls, trace.Dice.FinalRolls,
				"death-save damage keeps #1474's sourced roll trace")
			require.Len(t, out.DirtyCharacters, 1,
				"the authoritative death-save transition must be returned for persistence")
			require.Equal(t, heroID, out.DirtyCharacters[0].ID)
			require.Equal(t, tc.want, out.DirtyCharacters[0].DeathSaveState)
			require.Equal(t, original, *target.DeathSaveState,
				"the persisted input remains caller-owned")
		})
	}
}

func TestStrikeAtAnAlreadyDeadCharacterIsACompleteNoOp(t *testing.T) {
	state := &saves.DeathSaveState{Successes: 2, Failures: 3, Dead: true}
	target := deathSaveStrikeTarget(state)
	before := *target.DeathSaveState

	out, err := resolveStrikeAgainstDeathSaveTarget(t, target, validMeleeDefinition(),
		&actionRoller{singles: []int{15}, damage: [][]int{{3}}}, nil)

	require.NoError(t, err)
	struck := out.Outcome.(StrikeOutcome)
	require.True(t, struck.Hit)
	require.Positive(t, struck.Damage, "the no-op is the Dead life state, not an attack that failed to land")
	require.Empty(t, out.DirtyCharacters, "nothing about the already-Dead sheet changed")
	require.Equal(t, before, *target.DeathSaveState)
}

// Neither regression installs or observes a DamageReceivedEvent subscriber.
// The direct Strike -> Character.ApplyDamage path owns the death-save decision:
// only positive applied damage may change progress.
func TestStrikeWithNoAppliedDamageLeavesDeathSaveProgressUnchanged(t *testing.T) {
	t.Run("zero final damage", func(t *testing.T) {
		definition := validMeleeDefinition()
		definition.Attack.Damage[0].FlatBonus = -1
		target := deathSaveStrikeTarget(&saves.DeathSaveState{Successes: 1, Failures: 1})
		before := *target.DeathSaveState

		out, err := resolveStrikeAgainstDeathSaveTarget(t, target, definition,
			&actionRoller{singles: []int{15}, damage: [][]int{{1}}}, nil)

		require.NoError(t, err)
		struck := out.Outcome.(StrikeOutcome)
		require.True(t, struck.Hit)
		require.Zero(t, struck.Damage)
		require.Len(t, struck.DamageComponents, 1)
		require.NotNil(t, struck.DamageComponents[0].Roll.Dice)
		require.Equal(t, 1, struck.DamageComponents[0].Roll.Dice.Subtotal)
		require.NotNil(t, struck.DamageComponents[0].Roll.Modifier)
		require.Equal(t, -1, *struck.DamageComponents[0].Roll.Modifier)
		require.Empty(t, out.DirtyCharacters)
		require.Equal(t, before, *target.DeathSaveState)
	})

	t.Run("full immunity", func(t *testing.T) {
		bus := events.NewEventBus()
		immunityRef := &core.Ref{Module: "test", Type: "conditions", ID: "full-immunity"}
		_, err := dnd5eEvents.IncomingDamageChain.On(bus).SubscribeWithChain(context.Background(),
			func(_ context.Context, _ *dnd5eEvents.IncomingDamageEvent,
				c chain.Chain[*dnd5eEvents.IncomingDamageEvent],
			) (chain.Chain[*dnd5eEvents.IncomingDamageEvent], error) {
				return c, c.Add(combat.StageFinal, "test_full_immunity",
					func(_ context.Context, event *dnd5eEvents.IncomingDamageEvent) (*dnd5eEvents.IncomingDamageEvent, error) {
						event.Multipliers = append(event.Multipliers, dnd5eEvents.DamageMultiplier{
							Category:   dnd5eEvents.DamageSourceCondition,
							Source:     dnd5eEvents.RollSource{Ref: immunityRef, Name: "Full Immunity", SourceID: heroID},
							DamageType: damage.Slashing,
							Factor:     dnd5eEvents.DamageFactorImmunity,
						})
						return event, nil
					})
			})
		require.NoError(t, err)
		target := deathSaveStrikeTarget(&saves.DeathSaveState{Successes: 1, Failures: 1})
		before := *target.DeathSaveState

		out, err := resolveStrikeAgainstDeathSaveTarget(t, target, validMeleeDefinition(),
			&actionRoller{singles: []int{15}, damage: [][]int{{3}}}, bus)

		require.NoError(t, err)
		struck := out.Outcome.(StrikeOutcome)
		require.True(t, struck.Hit)
		require.Zero(t, struck.Damage)
		require.Len(t, struck.DamageComponents, 2)
		require.Equal(t, immunityRef, struck.DamageComponents[1].Roll.Source.Ref)
		require.NotSame(t, immunityRef, struck.DamageComponents[1].Roll.Source.Ref,
			"the #1474 outcome owns its sourced trace")
		require.Equal(t, "Full Immunity", struck.DamageComponents[1].Roll.Source.Name)
		require.Empty(t, out.DirtyCharacters)
		require.Equal(t, before, *target.DeathSaveState)
	})
}

func deathSaveStrikeTarget(state *saves.DeathSaveState) *character.Data {
	target := actionHero()
	target.HitPoints = 0
	target.DeathSaveState = state
	return target
}

func resolveStrikeAgainstDeathSaveTarget(
	t *testing.T,
	target *character.Data,
	definition combatActions.Definition,
	roller dice.Roller,
	bus events.EventBus,
) (*Output, error) {
	t.Helper()
	in := &Input{Game: rulebookGame(),
		World: actionWorld(t, 2),
		Participants: []Participant{
			{Monster: monsters.NewWolf(wolfID).ToData()},
			{Character: target},
		},
		Machine: NewStrike(&StrikeInput{
			AttackerID: wolfID,
			TargetID:   heroID,
			Definition: definition,
			Roller:     roller,
		}),
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	}
	if bus != nil {
		return resolveOn(context.Background(), in, newSurface(bus))
	}
	return Resolve(context.Background(), in)
}

// A claw that knocks down an already-prone target goes through the same
// replacement every other condition goes through: the sheet ends with ONE
// prone rather than two entries sharing one address, which is what made a
// single later removal strip both.
//
// The STRIKE'S OWN SUMMARY says nothing about it, and that is the documented
// choice rather than an oversight: ConditionOutcome reports per declared
// condition whether it landed, and a replacement has no lane in that
// vocabulary. The bus fact still goes out, which is what this pins — the sheet
// and every subscriber are right even while the summary is silent.
func TestKnockingDownAnAlreadyProneTargetLeavesOneProne(t *testing.T) {
	definition := validMeleeDefinition()
	definition.Attack.Damage = nil
	definition.Attack.OnHit = []combatActions.ConditionApplication{{Ref: *refs.Conditions.Prone()}}
	standing, err := conditions.NewProneCondition(heroID).ToJSON()
	require.NoError(t, err)
	hero := actionHero()
	hero.Conditions = []json.RawMessage{standing}

	bus := events.NewEventBus()
	var removals []string
	_, err = dnd5eEvents.ConditionRemovedTopic.On(bus).Subscribe(context.Background(),
		func(_ context.Context, event dnd5eEvents.ConditionRemovedEvent) error {
			removals = append(removals, event.ConditionRef+":"+event.Reason)
			return nil
		})
	require.NoError(t, err)

	machine, err := NewAction(&ActionInput{
		Definition: definition, AttackerID: wolfID, TargetID: heroID,
		// A pair, because the target is already on the floor and the wolf is
		// standing over them: prone's own second rule gives the attacker
		// advantage, which is the scene this test is about.
		Roller: &actionRoller{pairs: [][]int{{20, 20}}},
	})
	require.NoError(t, err)
	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: hero}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Driver:        passDriver{},
			Roller:        dice.NewRoller(),
			Actors:        Actors,
		},
	}, newSurface(bus))
	require.NoError(t, err)

	require.Equal(t, []string{refs.Conditions.Prone().String() + ":" + ConditionReplacedReason}, removals,
		"the one they were already carrying came off on the bus")

	outcome := out.Outcome.(StrikeOutcome)
	require.Len(t, outcome.Conditions, 1)
	require.True(t, outcome.Conditions[0].Applied,
		"the summary reports the declared condition landing and says nothing about the replacement")

	prone := 0
	for _, raw := range sheetFor(t, out, heroID).Conditions {
		var peek struct {
			Ref core.Ref `json:"ref"`
		}
		require.NoError(t, json.Unmarshal(raw, &peek))
		if peek.Ref.Equals(refs.Conditions.Prone()) {
			prone++
		}
	}
	require.Equal(t, 1, prone, "one instance per address per member")
}

// sheetFor is the dirty character this scene is about, and it fails rather than
// returning nil: a target that never came back to be saved is a missing
// assertion, not an absent one.
func sheetFor(t *testing.T, out *Output, id string) *character.Data {
	t.Helper()
	for _, data := range out.DirtyCharacters {
		if data.ID == id {
			return data
		}
	}
	require.FailNowf(t, "no dirty sheet", "%q did not come back to be saved", id)

	return nil
}

// A natural 1 misses and a natural 20 hits, whatever the total says: the d20
// decides at the extremes, through the one decision a straight strike and a
// resumed one share.
func TestTheExtremesOfTheD20DecideTheBlowWhateverTheTotalSays(t *testing.T) {
	t.Run("a natural 1 with a winning total misses", func(t *testing.T) {
		definition := validMeleeDefinition()
		definition.Attack.AttackBonus = 40
		out, err := resolveActionDefinition(t, definition, 2, &actionRoller{singles: []int{1}})
		require.NoError(t, err)
		outcome := out.Outcome.(StrikeOutcome)
		require.Equal(t, 41, outcome.Total, "the total far exceeds any armour class")
		require.False(t, outcome.Hit)
		require.False(t, outcome.Critical)
	})

	t.Run("a natural 20 with a losing total hits", func(t *testing.T) {
		definition := validMeleeDefinition()
		definition.Attack.AttackBonus = -30
		out, err := resolveActionDefinition(t, definition, 2,
			&actionRoller{singles: []int{20}, damage: [][]int{{3}, {5}}})
		require.NoError(t, err)
		outcome := out.Outcome.(StrikeOutcome)
		require.Equal(t, -10, outcome.Total, "the total is below any armour class")
		require.True(t, outcome.Hit)
		require.True(t, outcome.Critical)
	})
}
