// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// BehaviorVocabularyInput names the open fact IDs and clock names a producer
// needs while materializing definitions. These are declarations, not readings.
type BehaviorVocabularyInput struct {
	Facts  []FactID
	Clocks []string
	// Topics are the topics a guard may ask about: about anybody as
	// `topic:<id>` (rpg-project#929), about the one the beat names as
	// `noted:<id>` (rpg-project#1000).
	Topics []TopicID
	// Statuses are the status ids a step may wait on as `status_given:<id>` and
	// `status_ended:<id>` (rpg-project#1656): the site's own and the rulebook's
	// readable conditions.
	Statuses []string
}

// BehaviorVocabularyOutput supplies the encounter-owned beat/fact vocabulary.
// Binding may validate against it but never executes its world-dependent readers.
type BehaviorVocabularyOutput struct {
	Vocabulary machine.Vocabulary
}

// BehaviorVocabulary returns fresh maps for bind-time production. Nil input
// returns ErrNilInput; empty fact/clock names are refused. Fixed sound, enemy,
// opportunity and named deed words come from their existing encounter owners.
func BehaviorVocabulary(in *BehaviorVocabularyInput) (*BehaviorVocabularyOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	v := machineVocabulary()
	for _, deed := range WhenDeeds {
		v.Beats[machine.Beat(deedPrefix+deed)] = v.Beats[beatDeed]
	}
	for _, name := range in.Clocks {
		if name == "" {
			return nil, fmt.Errorf("behavior vocabulary: empty clock name")
		}
		v.Beats[clockBeat(name)] = machine.BeatSpec{Round: wakeRound}
	}
	for _, id := range in.Facts {
		if id == "" {
			return nil, fmt.Errorf("behavior vocabulary: empty fact ID")
		}
		addGuardFacts(v.Facts, &machine.Guard{Fact: &machine.FactLeaf{Name: MachineFact(string(id))}})
	}
	for _, id := range in.Topics {
		if id == "" {
			return nil, fmt.Errorf("behavior vocabulary: empty topic ID")
		}
		v.Beats[topicBeatOf(id)] = v.Beats[beatTopic]
		addGuardFacts(v.Facts, &machine.Guard{Fact: &machine.FactLeaf{Name: MachineTopic(string(id))}})
		addGuardFacts(v.Facts, &machine.Guard{Fact: &machine.FactLeaf{Name: MachineNoted(string(id))}})
		addGuardFacts(v.Facts, &machine.Guard{Fact: &machine.FactLeaf{Name: MachineNotedAs(string(id))}})
	}
	for _, id := range in.Statuses {
		if id == "" {
			return nil, fmt.Errorf("behavior vocabulary: empty status ID")
		}
		v.Beats[machine.Beat(statusGivenPrefix+id)] = machine.BeatSpec{Round: wakeRound}
		v.Beats[machine.Beat(statusEndedPrefix+id)] = machine.BeatSpec{Round: wakeRound}
	}
	return &BehaviorVocabularyOutput{Vocabulary: v}, nil
}

// CheckBehaviorsInput is canonical materialized policy plus its physical-state
// bindings. Geometry and source names belong to the producing dungeon compiler.
type CheckBehaviorsInput struct {
	Behaviors      BehaviorInput
	BlockingStates []string
	Posts          map[string]Post
	Outcomes       map[string][]Consequence
	// RoleOutcomes is [MemberInput.RoleOutcomes]: by routine, then by state.
	RoleOutcomes map[string]map[string][]Consequence

	// Senders are the senders the behaviours' lists may answer to besides the
	// world ([BoundBehavior.Lists]); none is the world only. A list that
	// states a sender not given is refused.
	Senders []Sender

	// Creature is the member whose behaviours these are, where the check
	// knows it ([CheckRowInput.Creature]); empty for a definition judged
	// unplaced.
	Creature MemberID
}

// CheckBehaviorsOutput identifies the resolved body instance, if any. No live
// progress or callback-bearing runtime crosses the producer boundary.
type CheckBehaviorsOutput struct{ BodyInstance string }

// CheckBehaviors validates the same configuration/physical state relationship as
// installation without constructing an encounter, rolling or reading facts.
// Nil input returns ErrNilInput; malformed composition/state names wrap ErrBadMember.
func CheckBehaviors(in *CheckBehaviorsInput) (*CheckBehaviorsOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	senders, err := newSenderSet(in.Senders)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadMember, err)
	}
	bound, err := newBehaviorRuntimeFor(&in.Behaviors, nil, senders, in.Creature)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadMember, err)
	}
	if err := validateBlockingStates(bound.bodyRecipe(), in.BlockingStates); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadMember, err)
	}
	if err := validatePostStates(bound.bodyRecipe(), in.Posts); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadMember, err)
	}
	if err := validateStateOutcomesWith(bound.bodyRecipe(), in.Outcomes, senders.namingMoments()); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadMember, err)
	}
	if err := validateRoleOutcomes(bound, in.RoleOutcomes, senders.namingMoments()); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadMember, err)
	}
	return &CheckBehaviorsOutput{BodyInstance: bound.input.BodyInstance}, nil
}
