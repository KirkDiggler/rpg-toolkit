// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package pieces

import (
	"fmt"
	"maps"
)

// Face is one side of a source: a name, the value it counts, and further marks
// the module never reads. Value is a plain int; 0 is a real value.
type Face struct {
	Name  string
	Value int
	Marks map[string]string
}

// Kind names what a source is. Die is the only kind in v1.
type Kind string

// KindDie is a source that gives a face again each time it is rolled.
const KindDie Kind = "die"

// Source is where pieces come from: its faces, in order. A piece's Face indexes them.
type Source struct {
	ID    string
	Kind  Kind
	Faces []Face
}

// Seen says who may see the pieces in a place (design: View).
type Seen string

const (
	// SeenOwner shows the pieces to the player the place belongs to.
	SeenOwner Seen = "owner"
	// SeenEveryone shows the pieces to every viewer.
	SeenEveryone Seen = "everyone"
	// SeenNobody shows the pieces to no viewer; only Pieces tells the truth.
	SeenNobody Seen = "nobody"
)

// Place is where pieces sit. Every place is per player in v1.
type Place struct {
	ID                string
	Seen              Seen
	CountOnly         bool // a view shows a count and never the pieces
	ShownAfterSeconds int  // a reveal from here waits this long after the place was filled by a roll
}

// Holding is Count faceless pieces of Source placed at Place for every player.
type Holding struct {
	Source string
	Count  int
	Place  string
}

// Rules is configuration: the sources, the places and what each player starts with.
type Rules struct {
	Sources []Source
	Places  []Place
	Start   []Holding
}

func (r Rules) clone() Rules {
	out := Rules{
		Sources: make([]Source, len(r.Sources)),
		Places:  append([]Place(nil), r.Places...),
		Start:   append([]Holding(nil), r.Start...),
	}
	for i, src := range r.Sources {
		out.Sources[i] = Source{ID: src.ID, Kind: src.Kind, Faces: make([]Face, len(src.Faces))}
		for j, f := range src.Faces {
			out.Sources[i].Faces[j] = Face{Name: f.Name, Value: f.Value, Marks: maps.Clone(f.Marks)}
		}
	}
	return out
}

func badRules(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrBadRules, fmt.Sprintf(format, args...))
}

// validate refuses a Rules value that breaks a bound, naming the field.
func (r Rules) validate() error {
	sources := map[string]bool{}
	for i, src := range r.Sources {
		if src.ID == "" {
			return badRules("Sources[%d].ID is empty", i)
		}
		if sources[src.ID] {
			return badRules("Sources[%d].ID %q is repeated", i, src.ID)
		}
		sources[src.ID] = true
		if src.Kind != KindDie {
			return badRules("Sources[%d].Kind %q is unknown", i, src.Kind)
		}
		if len(src.Faces) == 0 {
			return badRules("Sources[%d].Faces is empty", i)
		}
		names := map[string]bool{}
		for j, f := range src.Faces {
			if f.Name == "" {
				return badRules("Sources[%d].Faces[%d].Name is empty", i, j)
			}
			if names[f.Name] {
				return badRules("Sources[%d].Faces[%d].Name %q is repeated", i, j, f.Name)
			}
			names[f.Name] = true
		}
	}
	places := map[string]bool{}
	for i, pl := range r.Places {
		if pl.ID == "" {
			return badRules("Places[%d].ID is empty", i)
		}
		if places[pl.ID] {
			return badRules("Places[%d].ID %q is repeated", i, pl.ID)
		}
		places[pl.ID] = true
		switch pl.Seen {
		case SeenOwner, SeenEveryone, SeenNobody:
		default:
			return badRules("Places[%d].Seen %q is unknown", i, pl.Seen)
		}
		if pl.ShownAfterSeconds < 0 {
			return badRules("Places[%d].ShownAfterSeconds is negative", i)
		}
	}
	for i, h := range r.Start {
		if !sources[h.Source] {
			return badRules("Start[%d].Source %q is not a source", i, h.Source)
		}
		if !places[h.Place] {
			return badRules("Start[%d].Place %q is not a place", i, h.Place)
		}
		if h.Count <= 0 {
			return badRules("Start[%d].Count must be positive", i)
		}
	}
	return nil
}
