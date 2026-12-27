// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func intPtr(v int) *int { return &v }

// validRollCalculation builds the representative sourced calculation with
// canonical string refs: a 2d6 greatsword trace whose die 0 was rerolled 1→4
// by Great Weapon Fighting, a +3 Strength modifier, and a participating zero
// Dexterity modifier, totaling 12. Every mutation test below starts from this
// and breaks exactly one fact, so a case that fails for the wrong reason
// cannot hide behind the others.
func validRollCalculation() *encounter.RollCalculation {
	zero := 0
	return &encounter.RollCalculation{
		Components: []encounter.RollComponent{
			{
				Source: encounter.RollSource{Ref: "dnd5e:weapons:greatsword", Name: "Greatsword", SourceID: "hero-1"},
				Dice: &encounter.DiceTrace{
					Notation:      "2d6",
					DieSize:       6,
					OriginalRolls: []int{1, 5},
					Rerolls: []encounter.DiceReroll{{
						DieIndex: 0,
						Before:   1,
						After:    4,
						Source: encounter.RollSource{
							Ref:  "dnd5e:conditions:fighting_style_great_weapon_fighting",
							Name: "Great Weapon Fighting",
						},
					}},
					FinalRolls: []int{4, 5},
					Subtotal:   9,
				},
			},
			{
				Source:   encounter.RollSource{Ref: "dnd5e:abilities:strength", Name: "Strength"},
				Modifier: intPtr(3),
			},
			{
				Source:   encounter.RollSource{Ref: "dnd5e:abilities:dexterity", Name: "Dexterity"},
				Modifier: &zero,
			},
		},
		Total: 12,
	}
}

func TestRollCalculationValid(t *testing.T) {
	t.Run("representative trace with participating zero modifier", func(t *testing.T) {
		require.NoError(t, encounter.ValidateRollCalculation(validRollCalculation()))
	})

	t.Run("explicit single-die spelling", func(t *testing.T) {
		calc := validRollCalculation()
		calc.Components[0].Dice.Notation = "1d6"
		calc.Components[0].Dice.OriginalRolls = []int{5}
		calc.Components[0].Dice.Rerolls = nil
		calc.Components[0].Dice.FinalRolls = []int{5}
		calc.Components[0].Dice.Subtotal = 5
		calc.Total = 8

		require.NoError(t, encounter.ValidateRollCalculation(calc))
	})

	t.Run("ordered rerolls and kept dice", func(t *testing.T) {
		calc := validRollCalculation()
		calc.Components[0].Dice.Rerolls = append(calc.Components[0].Dice.Rerolls, encounter.DiceReroll{
			DieIndex: 0,
			Before:   4,
			After:    6,
			Source: encounter.RollSource{
				Ref:  "dnd5e:conditions:fighting_style_great_weapon_fighting",
				Name: "Great Weapon Fighting",
			},
		})
		calc.Components[0].Dice.FinalRolls = []int{6, 5}
		calc.Components[0].Dice.KeptIndices = []int{0}
		calc.Components[0].Dice.Subtotal = 6
		calc.Total = 9

		require.NoError(t, encounter.ValidateRollCalculation(calc))
	})

	t.Run("dice and modifier on one component", func(t *testing.T) {
		calc := validRollCalculation()
		calc.Components[0].Modifier = intPtr(2)
		calc.Total = 14

		require.NoError(t, encounter.ValidateRollCalculation(calc))
	})

	t.Run("negative modifier", func(t *testing.T) {
		calc := validRollCalculation()
		calc.Components[1].Modifier = intPtr(-3)
		calc.Total = 6

		require.NoError(t, encounter.ValidateRollCalculation(calc))
	})
}

func TestRollCalculationValidation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*encounter.RollCalculation)
	}{
		{
			name: "calculation has no components",
			change: func(calc *encounter.RollCalculation) {
				*calc = encounter.RollCalculation{}
			},
		},
		{
			name: "invalid notation",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Notation = "not dice"
			},
		},
		{
			name: "die size does not match notation",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.DieSize = 8
			},
		},
		{
			name: "die size is not positive",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.DieSize = 0
			},
		},
		{
			name: "face is outside die range",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.OriginalRolls[0] = 0
			},
		},
		{
			name: "final face is outside die range",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.FinalRolls[0] = 9
			},
		},
		{
			name: "original face is outside die range with consistent reroll",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.OriginalRolls = []int{7, 5}
				calc.Components[0].Dice.Rerolls[0].Before = 7
				calc.Components[0].Dice.Rerolls[0].After = 4
				calc.Components[0].Dice.FinalRolls = []int{4, 5}
				calc.Components[0].Dice.Subtotal = 9
			},
		},
		{
			name: "original rolls are empty",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.OriginalRolls = nil
				calc.Components[0].Dice.Rerolls = nil
				calc.Components[0].Dice.FinalRolls = nil
				calc.Components[0].Dice.Subtotal = 0
				calc.Total = 3
			},
		},
		{
			name: "notation cardinality does not match rolls",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Notation = "1d6"
			},
		},
		{
			name: "signed negative notation",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Notation = "-d6"
				calc.Components[0].Dice.OriginalRolls = []int{5}
				calc.Components[0].Dice.Rerolls = nil
				calc.Components[0].Dice.FinalRolls = []int{5}
				calc.Components[0].Dice.Subtotal = 5
				calc.Total = 8
			},
		},
		{
			name: "signed composite notation",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Notation = "-d6+2d6"
			},
		},
		{
			name: "original and final cardinality differ",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.FinalRolls = []int{4}
			},
		},
		{
			name: "reroll index is outside rolls",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Rerolls[0].DieIndex = 2
			},
		},
		{
			name: "reroll index is negative",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Rerolls[0].DieIndex = -1
			},
		},
		{
			name: "reroll before does not match current face",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Rerolls[0].Before = 2
			},
		},
		{
			name: "reroll after is outside die range",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Rerolls[0].After = 7
			},
		},
		{
			name: "reroll after is not propagated to final rolls",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.FinalRolls[0] = 3
			},
		},
		{
			name: "kept index is duplicated",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.KeptIndices = []int{0, 0}
			},
		},
		{
			name: "kept index is outside final rolls",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.KeptIndices = []int{2}
			},
		},
		{
			name: "kept index is negative",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.KeptIndices = []int{-1}
			},
		},
		{
			name: "subtotal does not equal kept faces",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Subtotal = 8
			},
		},
		{
			name: "component source ref is missing",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Source.Ref = ""
			},
		},
		{
			name: "component source ref has too few segments",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Source.Ref = "dnd5e:weapons"
			},
		},
		{
			// Five, because four is a ref now: core caps a ref at four
			// segments and "dnd5e:weapons:greatsword:v2" is one
			// (rpg-toolkit#1536). What this case is about is the cap
			// still being there, so it moved up with it.
			name: "component source ref has too many segments",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Source.Ref = "dnd5e:weapons:greatsword:v2:blessed"
			},
		},
		{
			name: "component source ref has invalid characters",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Source.Ref = "dnd5e:weapons:great sword"
			},
		},
		{
			name: "component source name is missing",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Source.Name = ""
			},
		},
		{
			name: "component source name is whitespace",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Source.Name = "   "
			},
		},
		{
			name: "reroll source ref is missing",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Rerolls[0].Source.Ref = ""
			},
		},
		{
			name: "reroll source name is missing",
			change: func(calc *encounter.RollCalculation) {
				calc.Components[0].Dice.Rerolls[0].Source.Name = ""
			},
		},
		{
			name: "component has neither dice nor modifier",
			change: func(calc *encounter.RollCalculation) {
				calc.Components = append(calc.Components, encounter.RollComponent{
					Source: encounter.RollSource{Ref: "dnd5e:abilities:constitution", Name: "Constitution"},
				})
			},
		},
		{
			name: "total does not equal component results",
			change: func(calc *encounter.RollCalculation) {
				calc.Total = 11
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calc := validRollCalculation()
			tt.change(calc)

			require.ErrorIs(t, encounter.ValidateRollCalculation(calc), encounter.ErrInvalidData)
		})
	}

	t.Run("nil pointer", func(t *testing.T) {
		require.ErrorIs(t, encounter.ValidateRollCalculation(nil), encounter.ErrInvalidData)
	})
}

// TestRollCalculationPersistenceShape pins the JSON the encounter writes for
// a calculation: canonical ref strings, snake_case keys, and pointer presence
// semantics — a participating zero modifier survives as `"modifier":0` while
// an absent one writes no key at all.
func TestRollCalculationPersistenceShape(t *testing.T) {
	t.Run("dice component omits the absent modifier", func(t *testing.T) {
		component := encounter.RollComponent{
			Source: encounter.RollSource{Ref: "dnd5e:weapons:greatsword", Name: "Greatsword", SourceID: "hero-1"},
			Dice: &encounter.DiceTrace{
				Notation:      "1d8",
				DieSize:       8,
				OriginalRolls: []int{4},
				FinalRolls:    []int{4},
				Subtotal:      4,
			},
		}

		b, err := json.Marshal(component)
		require.NoError(t, err)
		require.JSONEq(t, `{
			"source": {"ref": "dnd5e:weapons:greatsword", "name": "Greatsword", "source_id": "hero-1"},
			"dice": {
				"notation": "1d8", "die_size": 8,
				"original_rolls": [4], "final_rolls": [4], "subtotal": 4
			}
		}`, string(b))
	})

	t.Run("modifier component keeps a participating zero", func(t *testing.T) {
		zero := 0
		component := encounter.RollComponent{
			Source:   encounter.RollSource{Ref: "dnd5e:abilities:dexterity", Name: "Dexterity"},
			Modifier: &zero,
		}

		b, err := json.Marshal(component)
		require.NoError(t, err)
		require.JSONEq(t, `{
			"source": {"ref": "dnd5e:abilities:dexterity", "name": "Dexterity"},
			"modifier": 0
		}`, string(b))
	})

	t.Run("a status's source carries its recorded origin, and none omits the key", func(t *testing.T) {
		blessed := encounter.RollComponent{
			Source: encounter.RollSource{
				Ref: "dnd5e:statuses:divine-favor", Name: "Divine Favor", SourceID: "paladin-1",
				Origin: "ref:dnd5e:spells:divine-favor",
			},
			Modifier: intPtr(2),
		}
		b, err := json.Marshal(blessed)
		require.NoError(t, err)
		require.JSONEq(t, `{
			"source": {"ref": "dnd5e:statuses:divine-favor", "name": "Divine Favor", "source_id": "paladin-1",
				"origin": "ref:dnd5e:spells:divine-favor"},
			"modifier": 2
		}`, string(b))
		var back encounter.RollComponent
		require.NoError(t, json.Unmarshal(b, &back))
		require.Equal(t, blessed, back)

		blessed.Source.Origin = ""
		b, err = json.Marshal(blessed)
		require.NoError(t, err)
		require.NotContains(t, string(b), "origin")
	})

	t.Run("rerolls and kept indices persist when present", func(t *testing.T) {
		calc := validRollCalculation()
		calc.Components[0].Dice.KeptIndices = []int{0}

		b, err := json.Marshal(calc)
		require.NoError(t, err)
		require.Contains(t, string(b), `"kept_indices":[0]`)
		require.Contains(t, string(b),
			`"rerolls":[{"die_index":0,"before":1,"after":4,"source":`+
				`{"ref":"dnd5e:conditions:fighting_style_great_weapon_fighting","name":"Great Weapon Fighting"}}]`)
	})
}

// TestRollTraceCarrierShapes pins the field sets of the neutral carriers so a
// new field needs an argument here, where its persistence meaning is decided.
func TestRollTraceCarrierShapes(t *testing.T) {
	require.Equal(t, []string{"Ref", "Name", "Label", "SourceID", "Origin"}, structFieldNames(encounter.RollSource{}),
		"Origin is where a held status's fact came from; Ref is the status")
	require.Equal(t, []string{"DieIndex", "Before", "After", "Source"}, structFieldNames(encounter.DiceReroll{}))
	require.Equal(t, []string{
		"Notation", "DieSize", "OriginalRolls", "Rerolls", "FinalRolls", "KeptIndices", "Subtotal", "Keep",
	}, structFieldNames(encounter.DiceTrace{}),
		"Keep is the sibling of Rerolls: Rerolls says why the faces changed, Keep says why one of them counted")
	require.Equal(t, []string{"Rule", "Granted", "Imposed"}, structFieldNames(encounter.DiceKeep{}),
		"the rule, and the sources on each side of it — a cancellation names both")
	require.Equal(t, []string{"Source", "Dice", "Modifier", "SubtractDice"}, structFieldNames(encounter.RollComponent{}))
	require.Equal(t, []string{"Components", "Total"}, structFieldNames(encounter.RollCalculation{}))
	require.Equal(t, []string{"Source", "Roll", "DamageType", "Multiplier"},
		structFieldNames(encounter.DamageComponent{}),
		"a damage component carries its category, its roll facts, its damage type, and its multiplier — nothing else")
}

func TestRollCalculationPreservesQualifiedSubtractiveComponents(t *testing.T) {
	modifier := 4
	calculation := &encounter.RollCalculation{
		Components: []encounter.RollComponent{
			{
				Source: encounter.RollSource{
					Ref: "dnd5e:weapons:longsword", Name: "Longsword", SourceID: "hero-1",
				},
				Dice: &encounter.DiceTrace{Notation: "1d20", DieSize: 20,
					OriginalRolls: []int{14}, FinalRolls: []int{14}, Subtotal: 14},
			},
			{
				Source:   encounter.RollSource{Ref: "dnd5e:weapons:longsword", Name: "Longsword"},
				Modifier: &modifier,
			},
			{
				Source: encounter.RollSource{
					Ref: "dnd5e:spells:generic-penalty", Name: "Generic Penalty", SourceID: "caster-a",
				},
				Dice: &encounter.DiceTrace{Notation: "1d4", DieSize: 4,
					OriginalRolls: []int{3}, FinalRolls: []int{3}, Subtotal: 3},
				SubtractDice: true,
			},
		},
		Total: 15,
	}

	require.NoError(t, encounter.ValidateRollCalculation(calculation))
	encoded, err := json.Marshal(calculation)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"source_id":"caster-a"`)
	require.Contains(t, string(encoded), `"subtract_dice":true`)

	var decoded encounter.RollCalculation
	require.NoError(t, json.Unmarshal(encoded, &decoded))
	require.Equal(t, *calculation, decoded)
}

func TestRollCalculationRejectsMalformedOperatorsAndSources(t *testing.T) {
	t.Run("subtractive dice requires a responsible source entity", func(t *testing.T) {
		calculation := validRollCalculation()
		calculation.Components[0].SubtractDice = true
		calculation.Components[0].Source.SourceID = ""
		calculation.Total = -6
		require.ErrorIs(t, encounter.ValidateRollCalculation(calculation), encounter.ErrInvalidData)
	})

	// R7: EVERY dice pool names the entity whose rule threw it, not only a
	// subtractive one. The narrower rule above was the first case of this and
	// is now one instance of it — this is the additive pool that used to reach
	// persistence with nobody behind it, and a decoder validating through here
	// would have let it back out again.
	t.Run("any dice pool requires a responsible source entity", func(t *testing.T) {
		calculation := validRollCalculation()
		calculation.Components[0].Source.SourceID = ""
		require.ErrorContains(t, encounter.ValidateRollCalculation(calculation),
			"dice source id is required")
	})

	// The control that keeps the rule narrow: a component contributing only a
	// modifier has no pool, so it names no entity and is not asked to.
	t.Run("a modifier-only component needs no entity", func(t *testing.T) {
		calculation := validRollCalculation()
		calculation.Components[1].Source.SourceID = ""
		require.NoError(t, encounter.ValidateRollCalculation(calculation))
	})

	t.Run("subtract cannot appear without dice", func(t *testing.T) {
		calculation := validRollCalculation()
		calculation.Components[1].SubtractDice = true
		require.ErrorIs(t, encounter.ValidateRollCalculation(calculation), encounter.ErrInvalidData)
	})

	t.Run("subtractive total is validated rather than repaired", func(t *testing.T) {
		calculation := validRollCalculation()
		calculation.Components[0].Source.SourceID = "source-a"
		calculation.Components[0].SubtractDice = true
		calculation.Total = 12
		require.ErrorIs(t, encounter.ValidateRollCalculation(calculation), encounter.ErrInvalidData)
	})
}

// keepSource is a well-formed keep source: a rule, and the entity that brought
// it. A keep rule was BROUGHT by somebody, so its sources name one even though
// the general RollSource contract does not require it.
func keepSource(ref, name, entity string) encounter.RollSource {
	return encounter.RollSource{Ref: ref, Name: name, Label: "rule", SourceID: entity}
}

// disadvantagedCalculation is the shape an untrained check persists: two d20
// faces, the lower kept, and the record naming the rule that decided it.
func disadvantagedCalculation() *encounter.RollCalculation {
	return &encounter.RollCalculation{Components: []encounter.RollComponent{{
		Source: encounter.RollSource{
			Ref: "dnd5e:skills:persuasion", Name: "Persuasion", SourceID: "hero-1",
		},
		Dice: &encounter.DiceTrace{
			Notation: "2d20", DieSize: 20,
			OriginalRolls: []int{7, 18}, FinalRolls: []int{7, 18},
			KeptIndices: []int{0}, Subtotal: 7,
			Keep: &encounter.DiceKeep{
				Rule:    encounter.KeepDisadvantage,
				Imposed: []encounter.RollSource{keepSource("dnd5e:rules:untrained", "Untrained", "hero-1")},
			},
		},
	}}, Total: 7}
}

func TestRollCalculationAcceptsAWellFormedKeepRecord(t *testing.T) {
	require.NoError(t, encounter.ValidateRollCalculation(disadvantagedCalculation()))
}

// TestAnOriginRidesEverySourceUnread: Origin is carried on a component's
// source, a reroll's and a keep's alike, and the validator neither requires
// nor reads it — any text passes, as Ref's meaning is never checked either.
func TestAnOriginRidesEverySourceUnread(t *testing.T) {
	calc := validRollCalculation()
	calc.Components[0].Dice.Rerolls[0].Source.Origin = "ref:dnd5e:classes:fighter"
	calc.Components[1].Source.Origin = "prop:altar"
	require.NoError(t, encounter.ValidateRollCalculation(calc))

	kept := disadvantagedCalculation()
	kept.Components[0].Dice.Keep.Imposed[0].Origin = "place:smoke"
	require.NoError(t, encounter.ValidateRollCalculation(kept))
	b, err := json.Marshal(kept)
	require.NoError(t, err)
	require.Contains(t, string(b), `"origin":"place:smoke"`)
}

// TestRollCalculationRefusesAKeepRecordThatDoesNotDescribeItsDice is the
// mirror's half of the fail-closed rule. A record filled by hand and got wrong
// is refused at the seam rather than persisted and rendered wrong forever.
func TestRollCalculationRefusesAKeepRecordThatDoesNotDescribeItsDice(t *testing.T) {
	tests := []struct {
		name   string
		change func(*encounter.DiceTrace)
	}{
		{
			// THE ONE WITH TEETH. No kept indices means every face counts, so
			// a cancellation over a pair persists a subtotal of both dice
			// added together under the one label implying a single die was
			// thrown. RAW rolls one die when the two rules meet.
			name: "cancelled over a pair of dice",
			change: func(trace *encounter.DiceTrace) {
				trace.KeptIndices = nil
				trace.Subtotal = 25
				trace.Keep = &encounter.DiceKeep{
					Rule:    encounter.KeepCancelled,
					Granted: []encounter.RollSource{keepSource("dnd5e:conditions:helped", "Help", "alice")},
					Imposed: []encounter.RollSource{keepSource("dnd5e:rules:untrained", "Untrained", "hero-1")},
				}
			},
		},
		{
			name: "disadvantage kept the higher face",
			change: func(trace *encounter.DiceTrace) {
				trace.KeptIndices = []int{1}
				trace.Subtotal = 18
			},
		},
		{
			name: "disadvantage nobody imposed",
			change: func(trace *encounter.DiceTrace) {
				trace.Keep.Imposed = nil
			},
		},
		{
			name: "a rule brought by nobody",
			change: func(trace *encounter.DiceTrace) {
				trace.Keep.Imposed[0].SourceID = ""
			},
		},
		{
			name: "a rule nobody has heard of",
			change: func(trace *encounter.DiceTrace) {
				trace.Keep.Rule = "lucky"
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calculation := disadvantagedCalculation()
			test.change(calculation.Components[0].Dice)
			calculation.Total = calculation.Components[0].Dice.Subtotal
			require.ErrorIs(t, encounter.ValidateRollCalculation(calculation), encounter.ErrInvalidData)
		})
	}
}

// A cancellation over ONE die is the shape that is meant to exist: the trace
// reads like a straight roll and only the record says two rules met.
func TestRollCalculationAcceptsACancellationOverOneDie(t *testing.T) {
	calculation := disadvantagedCalculation()
	trace := calculation.Components[0].Dice
	trace.Notation = "1d20"
	trace.OriginalRolls = []int{11}
	trace.FinalRolls = []int{11}
	trace.KeptIndices = nil
	trace.Subtotal = 11
	trace.Keep = &encounter.DiceKeep{
		Rule:    encounter.KeepCancelled,
		Granted: []encounter.RollSource{keepSource("dnd5e:conditions:helped", "Help", "alice")},
		Imposed: []encounter.RollSource{keepSource("dnd5e:rules:untrained", "Untrained", "hero-1")},
	}
	calculation.Total = 11

	require.NoError(t, encounter.ValidateRollCalculation(calculation))
}
