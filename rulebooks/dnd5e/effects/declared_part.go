// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// toldApplication names the unattached runtime a declared part is answered
// with. It stands for no giving; the answer never carries it.
const toldApplication = "told-before-the-roll"

// AssessDeclaredPartInput names one fixed part of a named entry and the record
// a member holds of that entry. Ref is the entry's ref; HolderID and SourceID
// are the held record's member and address source. With a nil Frame nothing is
// answered: the output only says whether the part bears on attacks against its
// holder.
type AssessDeclaredPartInput struct {
	Declaration PartDeclaration
	Ref         core.Ref
	HolderID    string
	SourceID    string
	DisplayName string
	Frame       *contributions.Frame
}

// AssessDeclaredPartOutput is the part's answer for the frame, and whether the
// part bears on attacks against its holder. Effect is empty when no frame was
// asked about.
type AssessDeclaredPartOutput struct {
	AgainstHolder bool
	Effect        contributions.Effect
}

// AssessDeclaredPart answers a part DECLARATION against a frame with no
// holder's runtime: it builds the part's output the way binding does, composes
// it unattached, and asks the same assessment the part's attachment asks at the
// roll, so the answer told before a roll is the one applied at it. It attaches,
// rolls, spends and publishes nothing.
//
// Errors: a nil input, an invalid declaration, a kind with no output to answer
// (an ending or other upkeep), an invalid frame, an identity the vocabulary
// refuses (an invalid Ref, an empty HolderID or DisplayName, and for a part
// against its holder an empty SourceID), or the assessment's own refusal.
func AssessDeclaredPart(in *AssessDeclaredPartInput) (*AssessDeclaredPartOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("declared part assessment requires input")
	}
	if err := ValidatePart(&ValidatePartInput{Declaration: in.Declaration}); err != nil {
		return nil, err
	}
	def := kindTable[in.Declaration.Kind]
	if def.payload == nil {
		return nil, fmt.Errorf("part %q has no output to answer before a roll", in.Declaration.Key)
	}
	output, err := def.payload(in.Declaration)
	if err != nil {
		return nil, err
	}
	result := &AssessDeclaredPartOutput{}
	if isRollEdge(output.Kind) {
		m, err := rollEdgeMeaning(output.Kind, output.Params)
		if err != nil {
			return nil, err
		}
		result.AgainstHolder = m.domain == domainAttack && m.side == sideAgainstHolder
	}
	if in.Frame == nil {
		return result, nil
	}
	if err := in.Frame.Validate(); err != nil {
		return nil, err
	}
	identity := &AttachmentIdentity{
		Address:       dndevents.ConditionAddress{MemberID: in.HolderID, ConditionRef: in.Ref.String(), SourceID: in.SourceID},
		ApplicationID: toldApplication,
	}
	origin := dndevents.ConditionOrigin{Ref: in.Ref, EntityID: in.HolderID}
	vocab, err := Bind(&BindInput{Origin: origin, DisplayName: in.DisplayName, Attachment: identity})
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(output)
	if err != nil {
		return nil, err
	}
	composed, err := generic.Compose(generic.ComposeInput{
		Recipe: machine.Recipe{Ref: in.Ref, Initial: partStateActive, Bag: machine.Bag{},
			States: map[string]machine.State{partStateActive: {Outputs: []jsontext.Value{raw}}}},
		HolderID: in.HolderID, MachineVocabulary: vocab.Machine, OutputVocabulary: vocab.Outputs,
	})
	if err != nil {
		return nil, err
	}
	frame := in.Frame.Clone()
	answered, err := Assess(&AssessInput{Output: composed.CurrentOutputs()[0], Query: Query{Action: &frame},
		Origin: origin, DisplayName: in.DisplayName, Attachment: identity})
	if err != nil {
		return nil, err
	}
	result.Effect = answered.Effect
	return result, nil
}
