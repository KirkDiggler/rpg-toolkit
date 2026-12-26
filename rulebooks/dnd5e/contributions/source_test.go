package contributions_test

import (
	"encoding/json"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/stretchr/testify/suite"
)

type sourceSuite struct{ suite.Suite }

func TestSourceSuite(t *testing.T) { suite.Run(t, new(sourceSuite)) }

func (s *sourceSuite) TestDetachedSourceAndEventAlias() {
	original := contributions.Source{
		Ref:  &core.Ref{Module: "dnd5e", Type: "conditions", ID: "blessed"},
		Name: "Bless", Label: "Attack roll", SourceID: "caster",
	}
	cloned := contributions.CloneSource(original)
	s.Equal(original, cloned)
	s.NotSame(original.Ref, cloned.Ref)
	cloned.Ref.ID = "changed"
	s.Equal("blessed", original.Ref.ID)
	// Passing both directions requires aliases, not a similar second DTO.
	eventSource := dndevents.CloneRollSource(original)
	leafSource := contributions.CloneSource(eventSource)
	s.Equal(original, leafSource)
	s.NotSame(original.Ref, leafSource.Ref)
}

func (s *sourceSuite) TestAbsentRefRemainsAbsent() {
	original := contributions.Source{Name: "A sourced fact"}
	s.Equal(original, contributions.CloneSource(original))
	s.Nil(contributions.CloneSource(original).Ref)
}

func (s *sourceSuite) TestUnresolvedDiceAndKindAliases() {
	value := contributions.DiceContribution{
		Source: contributions.Source{Name: "Bane", SourceID: "caster"},
		Dice:   "1d4", Subtract: true,
	}
	described := []dndevents.DiceContribution{value}
	s.Equal(value, described[0])
	s.Equal(dndevents.RollKindAttack, contributions.RollKindAttack)
	s.Equal(dndevents.RollKindSavingThrow, contributions.RollKindSavingThrow)
}

// A status's fact carries what its giving recorded it came from beside the
// status's own ref; cloning keeps it, and a source with none recorded has
// the zero Origin.
func (s *sourceSuite) TestAStatusSourceCarriesItsOrigin() {
	bless := status.OriginOfRef(&core.Ref{Module: "dnd5e", Type: "spells", ID: "bless"})
	original := contributions.Source{
		Ref: status.RefOf("blessed"), Name: "Blessed", SourceID: "cleric-1", Origin: bless,
	}
	cloned := dndevents.CloneRollSource(original)
	s.Equal(bless, cloned.Origin)
	s.Equal(status.RefOf("blessed"), cloned.Ref, "the ref stays the status")
	s.Equal("ref:dnd5e:spells:bless", cloned.Origin.String())

	none := contributions.Source{Ref: status.RefOf("raging"), Name: "Raging", SourceID: "barbarian-1"}
	s.True(none.Origin.IsZero(), "none recorded")
	s.Equal(dndevents.DamageSourceType("status"), dndevents.DamageSourceStatus, "a status's damage line's kind")
}

// Encoded, a source with no origin is as it was before Origin, and one with
// an origin carries it.
func (s *sourceSuite) TestAnAbsentOriginIsLeftOutOfTheEncoding() {
	raw, err := json.Marshal(contributions.Source{Name: "Raging", SourceID: "b"})
	s.Require().NoError(err)
	s.JSONEq(`{"Ref":null,"Name":"Raging","Label":"","SourceID":"b"}`, string(raw))
	raw, err = json.Marshal(contributions.Source{Name: "Blessed", Origin: status.OriginOfMember("cleric-1")})
	s.Require().NoError(err)
	s.JSONEq(`{"Ref":null,"Name":"Blessed","Label":"","SourceID":"","Origin":{"Kind":"member","ID":"cleric-1"}}`, string(raw))
	var back contributions.Source
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(status.OriginOfMember("cleric-1"), back.Origin)
}
