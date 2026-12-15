// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects_test

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	fx "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// A part that ends its status when its holder is given another, by name
// (rpg-project#1675).

// someone is an entity a condition can be given to.
type someone string

func (e someone) GetID() string            { return string(e) }
func (e someone) GetType() core.EntityType { return "character" }

// given is a condition as the rules give one: the ref it names itself by and,
// when a site's status wrote it, the origin that says which status it is.
type given struct {
	ref    core.Ref
	origin *dndevents.ConditionOrigin
}

func (g *given) Ref() *core.Ref                                { r := g.ref; return &r }
func (g *given) IsApplied() bool                               { return true }
func (g *given) Apply(context.Context, events.EventBus) error  { return nil }
func (g *given) Remove(context.Context, events.EventBus) error { return nil }
func (g *given) ToJSON() (json.RawMessage, error)              { return json.RawMessage(`{}`), nil }

// givenStatus is a site's status given: the carrier condition every site
// status lands as, with the status's own id on its origin.
type givenStatus struct{ given }

func (g *givenStatus) ConditionOrigin() dndevents.ConditionOrigin { return *g.origin }

func siteStatus(id string) dndevents.ConditionBehavior {
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "site", Type: "statuses", ID: id}, EntityID: "site"}
	return &givenStatus{given{ref: core.Ref{Module: "dnd5e", Type: "conditions", ID: "linked-effects"}, origin: &origin}}
}

func rulebookCondition(id string) dndevents.ConditionBehavior {
	return &given{ref: core.Ref{Module: "dnd5e", Type: "conditions", ID: id}}
}

func (s *partsSuite) givenAssembly(params string, reasons *[]string) *fx.Assembly {
	assembly, err := fx.Assemble(fx.AssemblyInput{Key: "application-1", Parts: []fx.PartInput{s.bind(partInput("ends-0", dndfx.KindEndWhenGiven, params))},
		Lifecycle: fx.AssemblyLifecycle{End: func(_ context.Context, _ events.EventBus, end fx.AssemblyEnd) error {
			*reasons = append(*reasons, end.Reason)
			return nil
		}}})
	s.Require().NoError(err)
	return assembly
}

func (s *partsSuite) give(bus events.EventBus, to string, condition dndevents.ConditionBehavior) {
	s.Require().NoError(dndevents.ConditionAppliedTopic.On(bus).Publish(context.Background(),
		dndevents.ConditionAppliedEvent{Target: someone(to), Condition: condition}))
}

// The holder is given a site's status by the id the part names: it ends, and
// the reason names the giving that ended it.
func (s *partsSuite) TestAPartEndsWhenItsHolderIsGivenTheStatusItNames() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"kathys-blessing"}`, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))

	s.give(bus, "maintainer", siteStatus("kathys-blessing"))

	s.Equal([]string{"given_kathys-blessing"}, reasons)
}

// Only the one it names: another status does not match, and the named one
// after it still ends the part, so the list is exactly one reason.
func (s *partsSuite) TestAPartEndsOnlyForTheOneItNames() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"kathys-blessing"}`, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))

	s.give(bus, "maintainer", siteStatus("a-different-blessing"))
	s.True(assembly.IsApplied(), "a different status given leaves the part attached")
	s.give(bus, "maintainer", siteStatus("kathys-blessing"))

	s.Equal([]string{"given_kathys-blessing"}, reasons)
}

// Only its own holder: the named status given to someone else does not match;
// given to the holder, it ends the part.
func (s *partsSuite) TestAGivenPartReactsOnlyToGivingsToItsHolder() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"kathys-blessing"}`, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))

	s.give(bus, "someone-else", siteStatus("kathys-blessing"))
	s.True(assembly.IsApplied(), "the named status given to another leaves the part attached")
	s.give(bus, "maintainer", siteStatus("kathys-blessing"))

	s.Equal([]string{"given_kathys-blessing"}, reasons)
}

// A rulebook condition is named by the id its ref carries.
func (s *partsSuite) TestAPartEndsWhenItsHolderIsGivenARulebookCondition() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"dodging"}`, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))

	s.give(bus, "maintainer", rulebookCondition("prone"))
	s.True(assembly.IsApplied(), "another rulebook condition leaves the part attached")
	s.give(bus, "maintainer", rulebookCondition("dodging"))

	s.Equal([]string{"given_dodging"}, reasons)
}

// A part attached after the status was given does not react to that giving.
func (s *partsSuite) TestAGivenPartDoesNotReactToGivingsBeforeAttachment() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"kathys-blessing"}`, &reasons)
	bus := events.NewEventBus()
	s.give(bus, "maintainer", siteStatus("kathys-blessing"))
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	s.True(assembly.IsApplied())

	s.give(bus, "maintainer", siteStatus("kathys-blessing"))

	s.Equal([]string{"given_kathys-blessing"}, reasons, "only the giving after it was attached ended it")
}

func (s *partsSuite) TestAGivenPartIsRefusedWithoutAName() {
	for params, says := range map[string]string{
		`{}`:             `end_when_given requires the name of the status it waits for`,
		`{"given":""}`:   `end_when_given requires the name of the status it waits for`,
		`{"given":"  "}`: `end_when_given requires the name of the status it waits for`,
	} {
		_, err := dndfx.BindPart(partInput("ends-0", dndfx.KindEndWhenGiven, params))
		s.Require().Error(err, params)
		s.Equal(says, err.Error(), params)
	}
	_, err := dndfx.BindPart(partInput("ends-0", dndfx.KindEndWhenGiven, `{"given":"kathys-blessing"}`))
	s.Require().NoError(err, "the same part with its name binds")

	// An unknown member is refused in the JSON library's words, which differ
	// from run to run: pin the type that is ours and the part that names the
	// fault, and nothing of the library's wording around them.
	_, err = dndfx.BindPart(partInput("ends-0", dndfx.KindEndWhenGiven, `{"given":"a","x":1}`))
	s.Require().Error(err)
	s.Contains(err.Error(), `Go effects.endWhenGivenParams`)
	s.Contains(err.Error(), `unknown object member name "x"`)
}

// "Given" means being a recipient (rpg-project#1687): a giving is two records
// and two events with one name, and the coordinator's record is the keeper's
// bookkeeping, not a giving to whoever holds it.

// The coordinator's record of the named thing changes nothing: the part's
// state is the same exact value before and after.
func (s *partsSuite) TestAGivenPartIsNotEndedByTheCoordinatorsRecordOfTheNamedThing() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"kathys-blessing"}`, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)

	s.give(bus, "maintainer", coordinatorCopy{siteStatus("kathys-blessing").(*givenStatus)})

	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)
	s.True(assembly.IsApplied())
}

// The recipient's record, after the coordinator's, ends it, with its reason.
func (s *partsSuite) TestAGivenPartIsEndedByTheRecipientsRecordOfTheNamedThing() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"kathys-blessing"}`, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	s.give(bus, "maintainer", coordinatorCopy{siteStatus("kathys-blessing").(*givenStatus)})
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)

	s.give(bus, "maintainer", siteStatus("kathys-blessing"))

	s.Equal([]string{"given_kathys-blessing"}, reasons)
}

// A rulebook condition is one record, not a linked record, and counts as given.
func (s *partsSuite) TestAGivenPartCountsARulebookConditionAsARecipientsRecord() {
	var reasons []string
	assembly := s.givenAssembly(`{"given":"prone"}`, &reasons)
	bus := events.NewEventBus()
	s.Require().NoError(assembly.Apply(context.Background(), bus))
	s.Equal("active", assembly.Snapshot().Parts["ends-0"].State)

	s.give(bus, "maintainer", rulebookCondition("prone"))

	s.Equal([]string{"given_prone"}, reasons)
}
