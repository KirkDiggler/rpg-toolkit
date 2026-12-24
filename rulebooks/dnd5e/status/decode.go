// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// statusData is a status as it is written, read by Decode and written by
// Encode.
type statusData struct {
	Title         string                  `json:"title,omitempty"`
	Detail        string                  `json:"detail,omitempty"`
	Fleeting      bool                    `json:"fleeting,omitempty"`
	Again         effects.Again           `json:"again,omitempty"`
	Resources     map[string]resourceData `json:"resources,omitempty"`
	EndsWhenEmpty []string                `json:"ends_when_empty,omitempty"`
	Ends          []endingData            `json:"ends,omitempty"`
	Effects       []effectData            `json:"effects,omitempty"`
}

// resourceData is one resource as it is written: its max and where it
// starts.
type resourceData struct {
	Max   int `json:"max"`
	Start int `json:"start"`
}

// endingData is one ending as it is written.
type endingData struct {
	Name   string            `json:"name,omitempty"`
	On     []effects.Subject `json:"on,omitempty"`
	When   []effects.When    `json:"when,omitempty"`
	Unless []effects.Subject `json:"unless,omitempty"`
	Grace  bool              `json:"grace,omitempty"`
}

// effectData is one effect as it is written.
type effectData struct {
	Name    string                       `json:"name,omitempty"`
	OncePer effects.Subjects             `json:"once_per,omitempty"`
	On      []effects.Subject            `json:"on,omitempty"`
	When    []effects.When               `json:"when,omitempty"`
	From    string                       `json:"from,omitempty"`
	Drain   map[string]amountData        `json:"drain,omitempty"`
	Fill    map[string]amountData        `json:"fill,omitempty"`
	Do      []map[string]json.RawMessage `json:"do,omitempty"`
}

// amountData is a pool amount as it is written: a number, "all", or the
// name of a number the event carries.
type amountData pools.Amount

// UnmarshalJSON reads a as pools.Amount reads it.
func (a *amountData) UnmarshalJSON(data []byte) error {
	return (*pools.Amount)(a).UnmarshalJSON(data)
}

// MarshalJSON writes a as a number, "all", or a name.
func (a amountData) MarshalJSON() ([]byte, error) {
	switch {
	case a.All:
		return json.Marshal("all")
	case a.From != "":
		return json.Marshal(a.From)
	}
	return json.Marshal(a.N)
}

// Decode reads one status written as data: its "title" and "detail" (what
// players call it and what it says of itself), whether it is "fleeting"
// (never held: it does what it does on "taken" and is gone), what happens
// when it is given "again" ("replace", "stack", "overlap" or "ignore"; it
// must be written), its "resources" (each with "max" and "start"; a
// resource may start empty), the resources it "ends_when_empty", its
// "ends" (each with "name", "on", "when", "unless" and "grace"), and its
// "effects" (each with "name", "on", "when", "from", "drain", "fill",
// "once_per", an event or a list of them, and "do"). An amount drained or filled is a
// number, "all", or the name of a number the event carries. Each do is
// named by "kind", with that kind's fields beside it.
//
// It fails on a field no part has, on a do with a missing or unknown kind,
// on an event or fact name this package does not have (a "when" may also
// name one of the status's own resources, and anything at all under
// "from"), and on whatever [effects.Status.Check] refuses. The status it
// returns has no Name: [Game.Give] names it.
func Decode(data []byte) (Status, error) {
	var in statusData
	if err := strict(data, &in); err != nil {
		return Status{}, fmt.Errorf("decode status: %w", err)
	}
	out := Status{Title: in.Title, Detail: in.Detail, Fleeting: in.Fleeting, EndsWhenEmpty: in.EndsWhenEmpty, Again: in.Again}
	for i, ending := range in.Ends {
		for _, subject := range slices.Concat(ending.On, ending.Unless) {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("ending %d: unknown event %q", i, subject)
			}
		}
		if len(ending.On) == 0 {
			return Status{}, fmt.Errorf("ending %d is on no event", i)
		}
		out.Ends = append(out.Ends, effects.Ending{Name: ending.Name, On: ending.On, When: ending.When, Unless: ending.Unless, Grace: ending.Grace})
	}
	for name, r := range in.Resources {
		if out.Resources == nil {
			out.Resources = pools.Pool{}
		}
		out.Resources[name] = pools.Resource{Max: r.Max, Have: r.Start}
	}
	for i, r := range in.Effects {
		for _, subject := range r.On {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("effect %d: unknown event %q", i, subject)
			}
		}
		for _, when := range r.When {
			for _, facet := range slices.Sorted(maps.Keys(when)) {
				if _, own := in.Resources[string(facet)]; !facets[facet] && !own && r.From == "" {
					return Status{}, fmt.Errorf("effect %d: unknown fact %q", i, facet)
				}
			}
		}
		for _, subject := range r.OncePer {
			if !subjects[subject] {
				return Status{}, fmt.Errorf("effect %d: once per unknown event %q", i, subject)
			}
		}
		effect := Effect{Name: r.Name, On: r.On, When: r.When, From: r.From, OncePer: r.OncePer,
			Change: pools.Change{Drain: amounts(r.Drain), Fill: amounts(r.Fill)}}
		for j, rec := range r.Do {
			d, err := decodeDo(rec)
			if err != nil {
				return Status{}, fmt.Errorf("effect %d, do %d%w", i, j, err)
			}
			effect.Do = append(effect.Do, d)
		}
		out.Effects = append(out.Effects, effect)
	}
	if err := out.Check(); err != nil {
		return Status{}, err
	}
	return out, nil
}

// decodeDo reads one do by its "kind". Its error starts with what goes
// after "do <n>" in Decode's message.
func decodeDo(rec map[string]json.RawMessage) (Do, error) {
	var name string
	if err := json.Unmarshal(rec["kind"], &name); err != nil {
		return nil, errors.New(": no kind")
	}
	k, ok := kindNamed(name)
	if !ok {
		return nil, fmt.Errorf(": unknown kind %q", name)
	}
	fields := maps.Clone(rec)
	delete(fields, "kind")
	text, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf(" (%s): %w", name, err)
	}
	d, err := k.read(text)
	if err != nil {
		return nil, fmt.Errorf(" (%s): %w", name, err)
	}
	return d, nil
}

// amounts is written amounts as the pool reads them; nil stays nil.
func amounts(written map[string]amountData) map[string]pools.Amount {
	if written == nil {
		return nil
	}
	out := make(map[string]pools.Amount, len(written))
	for name, a := range written {
		out[name] = pools.Amount(a)
	}
	return out
}

// Encode writes st as data, the form [Decode] reads: its definition only
// (title, detail, fleeting, again, resources, endings and effects), never its Name, Link, Given or
// Marks, which belong to one giving. Decode of what Encode writes is st's
// definition again. It is how a status written as a Go value joins a
// [Game], and how a site's compiled statuses are saved with a game. It
// fails on a nil do.
func Encode(st Status) ([]byte, error) {
	out := statusData{Title: st.Title, Detail: st.Detail, Fleeting: st.Fleeting, Again: st.Again, EndsWhenEmpty: st.EndsWhenEmpty}
	for name, r := range st.Resources {
		if out.Resources == nil {
			out.Resources = map[string]resourceData{}
		}
		out.Resources[name] = resourceData{Max: r.Max, Start: r.Have}
	}
	for _, ending := range st.Ends {
		out.Ends = append(out.Ends, endingData{Name: ending.Name, On: ending.On, When: ending.When, Unless: ending.Unless, Grace: ending.Grace})
	}
	for i, effect := range st.Effects {
		written := effectData{Name: effect.Name, OncePer: effect.OncePer, On: effect.On, When: effect.When,
			From: effect.From, Drain: writtenAmounts(effect.Drain), Fill: writtenAmounts(effect.Fill)}
		for j, d := range effect.Do {
			rec, err := encodeDo(d)
			if err != nil {
				return nil, fmt.Errorf("effect %d, do %d: %w", i, j, err)
			}
			written.Do = append(written.Do, rec)
		}
		out.Effects = append(out.Effects, written)
	}
	return json.Marshal(out)
}

// encodeDo writes d as an object with its "kind" beside its fields.
func encodeDo(d Do) (map[string]json.RawMessage, error) {
	name, ok := nameOf(d)
	if !ok {
		return nil, fmt.Errorf("%T is not a kind", d)
	}
	text, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	rec := map[string]json.RawMessage{}
	if err := json.Unmarshal(text, &rec); err != nil {
		return nil, err
	}
	rec["kind"], err = json.Marshal(name)
	return rec, err
}

// writtenAmounts is pool amounts as they are written; nil stays nil.
func writtenAmounts(in map[string]pools.Amount) map[string]amountData {
	if in == nil {
		return nil
	}
	out := make(map[string]amountData, len(in))
	for name, a := range in {
		out[name] = amountData(a)
	}
	return out
}

// strict decodes data into v, refusing a field v does not have.
func strict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
