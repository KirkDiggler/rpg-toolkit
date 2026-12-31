// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// ClericReactionStatusSuite holds Warding Flare and Wrath of the Storm to
// reporting the owner's pool: the sheet's warding_flare and
// wrath_of_the_storm, read through the reader they are handed, never a
// count in a held status.
type ClericReactionStatusSuite struct{ suite.Suite }

func TestClericReactionStatusSuite(t *testing.T) { suite.Run(t, new(ClericReactionStatusSuite)) }

// statusReporter is a feature that reports its pool.
type statusReporter interface {
	Status(*StatusInput) (*StatusOutput, error)
}

// clericReaction is one of the two features, with the pool it reports.
type clericReaction struct {
	feature statusReporter
	key     coreResources.ResourceKey
	name    string
}

func clericReactions() []clericReaction {
	return []clericReaction{
		{&WardingFlare{id: refs.Features.WardingFlare().ID, name: "Warding Flare", characterID: "cleric-1"}, resources.WardingFlare, "Warding Flare"},
		{&WrathOfTheStorm{id: refs.Features.WrathOfTheStorm().ID, name: "Wrath of the Storm", characterID: "cleric-1"}, resources.WrathOfTheStorm, "Wrath of the Storm"},
	}
}

func (s *ClericReactionStatusSuite) TestEachReportsTheOwnersPool() {
	for _, r := range clericReactions() {
		owner := stubResourceReader{values: map[coreResources.ResourceKey][2]int{r.key: {2, 3}}}
		out, err := r.feature.Status(&StatusInput{Owner: owner})
		s.Require().NoError(err, r.name)
		s.Equal(&ResourceStatus{Key: r.key, Name: r.name, Current: 2, Maximum: 3}, out.Status.Resource, r.name)
		s.Equal(r.name, out.Status.Name)
	}
}

func (s *ClericReactionStatusSuite) TestAnOwnerWithoutThePoolIsRefused() {
	for _, r := range clericReactions() {
		out, err := r.feature.Status(&StatusInput{Owner: stubResourceReader{}})
		s.Error(err, "%s: an owner that does not carry the pool", r.name)
		s.Nil(out)
		_, err = r.feature.Status(&StatusInput{})
		s.Error(err, "%s: no owner", r.name)
		_, err = r.feature.Status(nil)
		s.Error(err, "%s: no input", r.name)
	}
}
