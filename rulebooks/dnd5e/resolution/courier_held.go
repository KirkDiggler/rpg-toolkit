// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_held.go is the held door: the statuses a call's participants hold
// are loaded from the game once the sheets load, worked on as a copy for the
// whole call, and written back to the sheets only when the call succeeded or
// paused ([dirtyCharacters]). A call that fails returns no sheets, so what
// the courier changed is dropped with it.
//
// It also holds the one-flip guard ([requireShape]): within one call no
// participant carries both systems into a door, and no door silently ignores
// either.

// courier holds the statuses one call works on, keyed by participant id
// (only participants that hold statuses have an entry), and carries what
// they do ([courier.hear]).
type courier struct {
	game *status.Game
	held map[string]status.Held

	// cast is the call's participants: their sheets and ids.
	cast *Participants
	// roller throws the dice a status's steps ask for.
	roller dice.Roller
	// bus is the call's own bus, which a heal is published on.
	bus events.EventBus

	// steps is how many steps one interaction has carried, across its
	// resumes ([courierStepLimit]).
	steps int
	// gone is every status that ended in this call, in order.
	gone []goneRecord
	// acts is every act a step asked for, in order ([Output.Acts]).
	acts []StatusAct
	// given is every giving a step made, landed or stopped.
	given []givenRecord
	// saves is every saving throw a step asked for, in order.
	saves []savedThrow
	// frames is the stack of hearings being carried, outermost first.
	frames []*courierFrame
	// sealed counts the hearings in progress that cannot pause: an offer
	// heard inside one is refused ([ErrStepNotHere]).
	sealed int
	// chooser answers an offer without pausing, when a door gives one.
	chooser StatusChooser

	// dealDamage carries a DealDamage step ([courier.dealStatusDamage],
	// set when the call's participants are attached); nil, a DealDamage
	// step is [ErrStepNotHere].
	dealDamage func(ctx context.Context, from heldSource, step status.DealDamage, to string) ([]sourced, error)
	// makeAttack carries a MakeAttack step; nil until the strike door sets
	// it, and a MakeAttack step is [ErrStepNotHere] until then.
	makeAttack func(ctx context.Context, from heldSource, step status.MakeAttack, to string) ([]sourced, error)
	// dealt is the damage the statuses' own steps dealt in this call, in
	// order ([courier.dealStatusDamage]); a door reports it.
	dealt []StatusDamage
}

// loadCourier builds cast's courier from game: each participant's saved
// statuses, in cast order, loaded through [status.Game.Load]. With no game it
// builds none, and refuses a participant that holds statuses ([ErrNoGame]).
//
// Errors: [ErrNoGame]; a saved status the game refuses, naming the
// participant and the status id.
func loadCourier(cast *Participants, game *status.Game) error {
	if game == nil {
		for _, id := range cast.order {
			if len(savedStatuses(cast, id)) > 0 {
				return fmt.Errorf("%w: %q holds statuses", ErrNoGame, id)
			}
		}
		return nil
	}
	c := &courier{game: game, held: map[string]status.Held{}, cast: cast}
	if err := c.load(cast); err != nil {
		return err
	}
	cast.courier = c
	return nil
}

// loadCourierCollecting is [loadCourier] for an attach that may collect
// refusals ([attachAllInput.Refusals]): with refusals nil it is
// loadCourier, and aborts; otherwise a participant whose statuses will not
// load (or who holds statuses with no game) is appended to refusals and
// dropped from cast, as a sheet that will not attach is, and the rest load.
//
// Errors: loadCourier's, only when refusals is nil.
func loadCourierCollecting(cast *Participants, game *status.Game, refusals *[]ParticipantRefusal) error {
	if refusals == nil {
		return loadCourier(cast, game)
	}
	kept := cast.order[:0:0]
	for _, id := range cast.order {
		one := &Participants{characters: cast.characters, monsters: cast.monsters, order: []string{id}}
		if err := loadCourier(one, game); err != nil {
			*refusals = append(*refusals, ParticipantRefusal{Member: id, Reason: err})
			delete(cast.characters, id)
			delete(cast.monsters, id)
			continue
		}
		kept = append(kept, id)
	}
	cast.order = kept
	return loadCourier(cast, game)
}

// load gives each participant's saved statuses again from the courier's
// game, in cast order.
//
// Errors: a saved status the game refuses, naming the participant and the
// status id.
func (c *courier) load(cast *Participants) error {
	for _, id := range cast.order {
		saved := savedStatuses(cast, id)
		if len(saved) == 0 {
			continue
		}
		held := make(status.Held, 0, len(saved))
		for _, d := range saved {
			loaded, err := c.game.Load(&status.LoadInput{Saved: d})
			if err != nil {
				return fmt.Errorf("%w: %q holds status %q: %w", ErrBadParticipant, id, d.ID, err)
			}
			held = append(held, loaded.Status)
		}
		c.held[id] = held
	}
	return nil
}

// heldBy is what participant id holds now; nil when it holds nothing. A nil
// courier holds nothing.
func (c *courier) heldBy(id string) status.Held {
	if c == nil {
		return nil
	}
	return c.held[id]
}

// writeBack writes what each participant holds back to its sheet, as
// [status.ToData] saves it. A sheet whose statuses did not change is left
// alone, so it does not turn dirty. A nil courier writes nothing.
//
// Errors: a status [status.ToData] cannot save, naming the participant.
func (c *courier) writeBack(cast *Participants) error {
	if c == nil {
		return nil
	}
	for _, id := range cast.order {
		held := c.held[id]
		var data []status.Data
		for _, st := range held {
			d, err := status.ToData(st)
			if err != nil {
				return fmt.Errorf("resolution: write %q's status %q: %w", id, st.Name, err)
			}
			data = append(data, d)
		}
		if reflect.DeepEqual(data, savedStatuses(cast, id)) {
			continue
		}
		if ch, ok := cast.characters[id]; ok {
			ch.SetStatuses(data)
		} else if m, ok := cast.monsters[id]; ok {
			m.SetStatuses(data)
		}
	}
	return nil
}

// savedStatuses is what participant id's sheet holds as saved.
func savedStatuses(cast *Participants, id string) []status.Data {
	if ch, ok := cast.characters[id]; ok {
		return ch.Statuses()
	}
	if m, ok := cast.monsters[id]; ok {
		return m.Statuses()
	}
	return nil
}

// requireGame refuses participants that hold statuses when no game was
// given ([ErrNoGame]). It is the validation every entry input with a Game
// field runs.
func requireGame(game *status.Game, participants ...Participant) error {
	if game != nil {
		return nil
	}
	for _, p := range participants {
		var held []status.Data
		switch {
		case p.Character != nil:
			held = p.Character.Statuses
		case p.Monster != nil:
			held = p.Monster.Statuses
		}
		if len(held) > 0 {
			return fmt.Errorf("%w: %q holds statuses", ErrNoGame, p.ID())
		}
	}
	return nil
}

// doorShape is which system a door reads a participant's effects from.
type doorShape int

const (
	// shapeLegacy is a door still on the condition path: it reads condition
	// blobs and refuses held statuses ([ErrStatusesUnheard]).
	shapeLegacy doorShape = iota
	// shapeStatuses is a door on the statuses path: it reads held statuses
	// and refuses condition blobs ([ErrLegacyHeld]).
	shapeStatuses
)

// shaped is a machine that names its door's shape. A machine that does not
// is [shapeLegacy], which is every machine until its door flips.
type shaped interface {
	doorShape() doorShape
}

// castShaped is a machine whose door shape depends on the call's cast.
type castShaped interface {
	doorShapeFor(cast *Participants) doorShape
}

// shapeOf is machine's door shape for cast.
func shapeOf(machine Machine, cast *Participants) doorShape {
	if s, ok := machine.(castShaped); ok {
		return s.doorShapeFor(cast)
	}
	if s, ok := machine.(shaped); ok {
		return s.doorShape()
	}
	return shapeLegacy
}

// requireShape is the one-flip guard, run before every machine starts
// ([start]). A legacy door refuses a participant holding statuses; a
// statuses door refuses a participant carrying a condition blob, naming its
// ref.
//
// Errors: [ErrStatusesUnheard], [ErrLegacyHeld], and a sheet that cannot be
// written to read its blobs.
func requireShape(cast *Participants, shape doorShape) error {
	if cast == nil {
		return nil
	}
	for _, id := range cast.order {
		switch shape {
		case shapeLegacy:
			if held := savedStatuses(cast, id); len(held) > 0 {
				return fmt.Errorf("%w: %q holds %s", ErrStatusesUnheard, id, status.RefOf(held[0].ID))
			}
			if held := cast.courier.heldBy(id); len(held) > 0 {
				return fmt.Errorf("%w: %q holds %s", ErrStatusesUnheard, id, status.RefOf(held[0].Name))
			}
		case shapeStatuses:
			blobs, err := conditionBlobs(cast, id)
			if err != nil {
				return err
			}
			if len(blobs) > 0 {
				return fmt.Errorf("%w: %q holds %s", ErrLegacyHeld, id, blobRef(blobs[0]))
			}
		}
	}
	return nil
}

// conditionBlobs is participant id's condition blobs as its sheet saves them.
func conditionBlobs(cast *Participants, id string) ([]json.RawMessage, error) {
	if ch, ok := cast.characters[id]; ok {
		data, err := ch.ToData()
		if err != nil {
			return nil, fmt.Errorf("resolution: read %q's conditions: %w", id, err)
		}
		return data.Conditions, nil
	}
	if m, ok := cast.monsters[id]; ok {
		return m.ToData().Conditions, nil
	}
	return nil, nil
}

// blobRef is a condition blob's ref, read as a [core.Ref] and written as
// its canonical string, or "a blob with no ref".
func blobRef(blob json.RawMessage) string {
	var peek struct {
		Ref *core.Ref `json:"ref"`
	}
	if json.Unmarshal(blob, &peek) != nil || peek.Ref == nil || peek.Ref.ID == "" {
		return "a blob with no ref"
	}
	return peek.Ref.String()
}
