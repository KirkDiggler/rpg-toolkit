// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

const (
	// KindUntilEmpty ends after the last linked member actually leaves.
	KindUntilEmpty generic.KindName = "until_empty"
	// KindLapse ends the one application whose giver's rounds are up and can
	// ask the keeper of world time to halve what is left.
	KindLapse generic.KindName = "lapse"
	// KindEndOn supplies explicit holder-event endings independently of concentration.
	KindEndOn generic.KindName = "end_on"
	// KindEndWhenGiven ends the status when its holder is given the one named.
	KindEndWhenGiven generic.KindName = "end_when_given"

	beatMembersChanged machine.Beat     = "members_changed"
	factApplication    machine.FactName = "application.id"
	factOwnerRef       machine.FactName = "application.owner_ref"
	factOwnerSource    machine.FactName = "application.owner_source"
	factMembersBefore  machine.FactName = "application.members_before"
	factMembersAfter   machine.FactName = "application.members_after"
)

type endOnParams struct {
	Beat   machine.Beat `json:"beat"`
	Reason string       `json:"reason"`
}

// endWhenGivenParams is the one thing an end_when_given part holds: the id of
// the status or condition it waits for, as an author writes it in `status:`.
type endWhenGivenParams struct {
	Given string `json:"given"`
}

func parseEndWhenGiven(declaration PartDeclaration) (endWhenGivenParams, error) {
	if declaration.OnTerminal != generic.EndApplication && declaration.OnTerminal != generic.EndAttachment {
		return endWhenGivenParams{}, fmt.Errorf("end policy must end its attachment or application")
	}
	params, err := decodeParams[endWhenGivenParams](jsontext.Value(declaration.Params))
	if err != nil {
		return endWhenGivenParams{}, err
	}
	if strings.TrimSpace(params.Given) == "" {
		return endWhenGivenParams{}, fmt.Errorf("end_when_given requires the name of the status it waits for")
	}
	return params, nil
}

// bindEndWhenGivenPart ends its status when ITS HOLDER is given the one named.
// The part subscribes when it is bound, after the giving that holds its status
// has been published, so it reacts only to later givings.
func bindEndWhenGivenPart(in *BindPartInput) (boundPart, error) {
	params, err := parseEndWhenGiven(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	return boundPart{recipe: endPartRecipe(in.Ref, machine.Transition{
		On: BeatConditionGiven, About: Holder, To: partStateEnded, Reason: "given_" + params.Given,
		When: guardOf(givenAsRecipient(params.Given)),
	})}, nil
}

func validateEndWhenGivenPart(declaration PartDeclaration) error {
	_, err := parseEndWhenGiven(declaration)
	return err
}

func inspectEndWhenGivenPart(in *InspectPartInput) (*PartInfo, error) {
	if _, err := parseEndWhenGiven(in.Declaration); err != nil {
		return nil, err
	}
	return inspectEmptyPartState(in.Snapshot)
}

func endPartRecipe(ref core.Ref, transition machine.Transition) machine.Recipe {
	return machine.Recipe{Ref: ref, Initial: partStateActive, Bag: machine.Bag{},
		States: map[string]machine.State{
			partStateActive: {Transitions: []machine.Transition{transition}},
			partStateEnded:  {Terminal: true},
		}}
}

func parseEndOn(declaration PartDeclaration) (endOnParams, error) {
	if declaration.OnTerminal != generic.EndApplication && declaration.OnTerminal != generic.EndAttachment {
		return endOnParams{}, fmt.Errorf("end policy must end its attachment or application")
	}
	params, err := decodeParams[endOnParams](jsontext.Value(declaration.Params))
	if err != nil {
		return endOnParams{}, err
	}
	if !slices.Contains([]machine.Beat{BeatRest, BeatCombatStart, BeatRelocated, BeatCombatEnd, BeatRunEnd, BeatTurnStart, BeatDroppedToZero, BeatDamageReceived}, params.Beat) || strings.TrimSpace(params.Reason) == "" {
		return endOnParams{}, fmt.Errorf("end policy requires a supported holder beat and an explicit reason")
	}
	return params, nil
}

func bindEndOnPart(in *BindPartInput) (boundPart, error) {
	params, err := parseEndOn(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	part := boundPart{recipe: endPartRecipe(in.Ref, machine.Transition{
		On: params.Beat, About: Holder, To: partStateEnded, Reason: params.Reason,
	})}
	if params.Beat != BeatTurnStart {
		return part, nil
	}
	active := part.recipe.States[partStateActive]
	active.Transitions = append(active.Transitions,
		machine.Transition{On: BeatStatusLapsed, About: Holder, To: partStateEnded, Reason: params.Reason,
			When: guardOf(lapseFor(in.ApplicationID, in.Declaration.Key))},
		// Re-enter active to report the wait again, without a new saved state.
		machine.Transition{On: BeatCombatEnd, About: Holder, To: partStateActive},
	)
	part.recipe.States[partStateActive] = active
	wait := dndevents.NextTurnAwaitedEvent{SubjectID: in.HolderID, ApplicationID: in.ApplicationID, CountName: in.Declaration.Key}
	part.nextTurnAwaited = func(snapshot generic.Snapshot) (dndevents.NextTurnAwaitedEvent, bool) {
		return wait, snapshot.State == partStateActive
	}
	return part, nil
}

func bindUntilEmptyPart(in *BindPartInput) (boundPart, error) {
	if err := checkUnparameterizedMaintenance(in.Declaration); err != nil {
		return boundPart{}, err
	}
	if in.Owner.MemberID != in.HolderID || in.Owner.SourceID != in.ApplicationID {
		return boundPart{}, fmt.Errorf("until_empty must bind its exact application coordinator")
	}
	if _, err := core.ParseString(in.Owner.ConditionRef); err != nil {
		return boundPart{}, fmt.Errorf("until_empty owner ref: %w", err)
	}
	return boundPart{recipe: endPartRecipe(in.Ref, machine.Transition{
		On: beatMembersChanged, About: Holder, To: partStateEnded, Reason: "members_empty",
		When: &machine.Guard{All: []machine.Guard{
			{Fact: &machine.FactLeaf{Name: factApplication, Op: machine.OpEq, Value: machine.StringScalar(in.ApplicationID)}},
			{Fact: &machine.FactLeaf{Name: factOwnerRef, Op: machine.OpEq, Value: machine.StringScalar(in.Owner.ConditionRef)}},
			{Fact: &machine.FactLeaf{Name: factOwnerSource, Op: machine.OpEq, Value: machine.StringScalar(in.Owner.SourceID)}},
			{Fact: &machine.FactLeaf{Name: factMembersBefore, Op: machine.OpGte, Value: machine.IntScalar(1)}},
			{Fact: &machine.FactLeaf{Name: factMembersAfter, Op: machine.OpEq, Value: machine.IntScalar(0)}},
		}},
	})}, nil
}

func inspectEndOnPart(in *InspectPartInput) (*PartInfo, error) {
	if _, err := parseEndOn(in.Declaration); err != nil {
		return nil, err
	}
	return inspectEmptyPartState(in.Snapshot)
}

type lapseParams struct {
	HalvedBy []string `json:"halved_by"`
}

// keyHalving records which giving triggered the committed change; it is never
// the number of rounds left. The keeper of time owns that number.
const keyHalving = "halving"

func parseLapse(declaration PartDeclaration) (lapseParams, error) {
	if declaration.OnTerminal != generic.EndApplication {
		return lapseParams{}, fmt.Errorf("maintenance must end its application")
	}
	if len(declaration.Params) == 0 {
		return lapseParams{}, nil
	}
	params, err := decodeParams[lapseParams](jsontext.Value(declaration.Params))
	if err != nil {
		return lapseParams{}, err
	}
	for i, name := range params.HalvedBy {
		if strings.TrimSpace(name) == "" {
			return lapseParams{}, fmt.Errorf("lapse requires the name of each status that halves it")
		}
		if slices.Contains(params.HalvedBy[:i], name) {
			return lapseParams{}, fmt.Errorf("lapse lists %s twice in halved_by", name)
		}
	}
	return params, nil
}

func validateLapsePart(declaration PartDeclaration) error {
	_, err := parseLapse(declaration)
	return err
}

// lapseFor matches only this application and this count on the holder's beat.
func lapseFor(application, count string) machine.Guard {
	return machine.Guard{All: []machine.Guard{
		{Fact: &machine.FactLeaf{Name: factLapsedApplication, Op: machine.OpEq, Value: machine.StringScalar(application)}},
		{Fact: &machine.FactLeaf{Name: factLapsedCount, Op: machine.OpEq, Value: machine.StringScalar(count)}},
	}}
}

func bindLapsePart(in *BindPartInput) (boundPart, error) {
	params, err := parseLapse(in.Declaration)
	if err != nil {
		return boundPart{}, err
	}
	natural := machine.Transition{On: BeatStatusLapsed, About: Holder, To: partStateEnded,
		Reason: "rounds_passed", When: guardOf(lapseFor(in.ApplicationID, ""))}
	part := boundPart{recipe: endPartRecipe(in.Ref, natural)}
	if len(params.HalvedBy) == 0 {
		return part, nil // the legacy lapse still stores an empty bag
	}
	part.recipe.Bag[keyHalving] = ""
	active := machine.State{}
	for _, name := range params.HalvedBy {
		early := lapseFor(in.ApplicationID, "")
		early.All = append(early.All, machine.Guard{Fact: &machine.FactLeaf{Name: factLapsedCause, Op: machine.OpEq, Value: machine.StringScalar(name)}})
		active.Transitions = append(active.Transitions,
			machine.Transition{On: BeatStatusLapsed, About: Holder, To: partStateEnded, Reason: "given_" + name, When: &early},
			// Re-enter active so each giving notifies Changed, even if the
			// same name was last given and setting it does not change the bag.
			machine.Transition{On: BeatConditionGiven, About: Holder, To: partStateActive, When: guardOf(givenAsRecipient(name)),
				Do: []machine.Act{{Set: &machine.SetAct{Key: keyHalving, Value: machine.StringScalar(name)}}}})
	}
	active.Transitions = append(active.Transitions, natural)
	part.recipe.States[partStateActive] = active
	part.roundCountChange = func(snapshot generic.Snapshot) (dndevents.StatusRoundCountChangedEvent, bool) {
		cause, _ := snapshot.Bag[keyHalving].(string)
		return dndevents.StatusRoundCountChangedEvent{SubjectID: in.HolderID, ApplicationID: in.ApplicationID,
			Numerator: 1, Denominator: 2, RoundDown: true, Cause: cause}, snapshot.State == partStateActive && cause != ""
	}
	return part, nil
}

func inspectLapsePart(in *InspectPartInput) (*PartInfo, error) {
	params, err := parseLapse(in.Declaration)
	if err != nil {
		return nil, err
	}
	if len(params.HalvedBy) == 0 {
		return inspectEmptyPartState(in.Snapshot)
	}
	cause, ok := in.Snapshot.Bag[keyHalving].(string)
	if !ok || len(in.Snapshot.Bag) != 1 || (cause != "" && !slices.Contains(params.HalvedBy, cause)) ||
		(in.Snapshot.State != partStateActive && in.Snapshot.State != partStateEnded) {
		return nil, fmt.Errorf("lapse requires a known state and a valid last halving")
	}
	return &PartInfo{}, nil
}

func inspectUntilEmptyPart(in *InspectPartInput) (*PartInfo, error) {
	if err := checkUnparameterizedMaintenance(in.Declaration); err != nil {
		return nil, err
	}
	return inspectEmptyPartState(in.Snapshot)
}

func inspectEmptyPartState(snapshot generic.Snapshot) (*PartInfo, error) {
	if snapshot.Bag == nil || len(snapshot.Bag) != 0 || (snapshot.State != partStateActive && snapshot.State != partStateEnded) {
		return nil, fmt.Errorf("end policy requires known state and an explicit empty bag")
	}
	return &PartInfo{}, nil
}

// The status ref a site's statuses are given under: a condition carrying it
// on its origin is the site's status of that id.
const (
	siteStatusModule = "site"
	siteStatusType   = "statuses"
)

// givenIdentity is which status or condition a ConditionAppliedEvent gave, as
// an author writes it in `status: <id>`: the id on the origin of a site's
// status (every site status lands as the same carrier condition, so its own
// ref cannot say which), and for any other condition the id of its ref.
func givenIdentity(e dndevents.ConditionAppliedEvent) (string, bool) {
	if e.Condition == nil {
		return "", false
	}
	if provider, ok := e.Condition.(dndevents.ConditionOriginProvider); ok {
		origin := provider.ConditionOrigin()
		if origin.Ref.Module == siteStatusModule && origin.Ref.Type == siteStatusType && origin.Ref.ID != "" {
			return origin.Ref.ID, true
		}
	}
	ref := e.Condition.Ref()
	if ref == nil || ref.ID == "" {
		return "", false
	}
	return ref.ID, true
}

func membershipFact(kind machine.ScalarKind, read func(dndevents.ApplicationMembersChangedEvent) any) machine.FactSpec {
	return machine.FactSpec{Kind: kind, Read: func(frame any) (any, bool) {
		fact, ok := frame.(dndevents.ApplicationMembersChangedEvent)
		if !ok {
			return nil, false
		}
		return read(fact), true
	}}
}
