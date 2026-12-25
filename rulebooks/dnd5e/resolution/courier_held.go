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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_held.go is the held door: the statuses a call's participants hold
// are loaded from the game once the sheets load, worked on as a copy for the
// whole call, and written back to the sheets only when the call succeeded or
// paused ([dirtyCharacters]). A call that fails returns no sheets, so what
// the courier changed is dropped with it.
//
// It also holds the one rule that picks a call's path until the flip (M5,
// R13) ([callOnStatuses]): the statuses path when the call is given a game
// and no participant holds a condition; otherwise the legacy path, on which
// held statuses are a shadow, carried untouched and never read. Nothing is
// refused for being mixed until R13, when [ErrNoGame], [ErrLegacyHeld] and
// [ErrStatusesUnheard] return as hard refusals.

// courier holds the statuses one call works on, keyed by participant id
// (only participants that hold statuses have an entry), and carries what
// they do ([courier.hear]).
type courier struct {
	// rolled is the door's d20 test whose rolled hearing is being carried,
	// and the frame that hearing is: an offer posed in it after another
	// was answered is not posed once the test passes
	// ([courier.pastTheDC]). Nil outside such a hearing.
	rolled *rolledHearing
	game   *status.Game
	held   map[string]status.Held

	// cast is the call's participants: their sheets and ids.
	cast *Participants
	// roller throws every die the courier throws: a status's steps', a
	// test's d20, a blow's bonus dice. It is the door's own roller once the
	// door starts ([courier.useRoller]); until then the call's.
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
	// taking is the offer just taken, waiting for the hearing its answer
	// is heard in to claim it ([courierFrame.Taking]); nil otherwise.
	taking *ContinuedTaking
	// sealed counts the hearings in progress that cannot pause: an offer
	// heard inside one is passed over ([PassedOffer]).
	sealed int
	// passed is every offer passed over in this call, in order.
	passed []PassedOffer
	// chooser answers an offer without pausing, when a door gives one.
	chooser StatusChooser

	// carriesDamage says the courier carries a DealDamage step
	// ([courier.dealDamageStep]), set when the call's participants are
	// attached; unset, a DealDamage step is [ErrStepNotHere].
	carriesDamage bool
	// makeAttack carries a MakeAttack step; nil until the strike door sets
	// it, and a MakeAttack step is [ErrStepNotHere] until then.
	makeAttack func(ctx context.Context, from heldSource, step status.MakeAttack, to string) ([]sourced, error)
	// dealt is the damage the statuses' own steps dealt in this call, in
	// order ([courier.dealStatusDamage]); a door reports it.
	dealt []StatusDamage
	// places is the places the courier holds for, beside the participants
	// (courier_places.go).
	places placeHolders
}

// OnStatuses is the interim rule that picks a call's path, as a host can
// ask it before building an input: the statuses path if and only if the
// call is given a game and no participant's sheet holds a condition. Every
// door and entry reads it ([callOnStatuses]); a host that must know the
// path ahead (to say who chooses, or which record to expect) calls it with
// the sheets and the game it will hand in, so the two never drift.
//
// It goes away at the final deletion of the legacy path (courier plan
// R13), when every call is on the statuses path.
func OnStatuses(game *status.Game, sheets []Participant) bool {
	if game == nil {
		return false
	}
	for _, p := range sheets {
		if p.Character != nil && len(p.Character.Conditions) > 0 {
			return false
		}
		if p.Monster != nil && len(p.Monster.Conditions) > 0 {
			return false
		}
	}
	return true
}

// callOnStatuses is [OnStatuses] over cast's attached sheets, as they
// loaded: the one rule every door and entry reads.
//
// Errors: a sheet whose conditions cannot be read.
func callOnStatuses(cast *Participants, game *status.Game) (bool, error) {
	if cast == nil {
		return false, nil
	}
	if game == nil {
		return false, fmt.Errorf("%w: every call is given the game", ErrNoGame)
	}
	for _, id := range cast.order {
		blobs, err := conditionBlobs(cast, id)
		if err != nil {
			return false, err
		}
		if len(blobs) > 0 {
			return false, fmt.Errorf("%w: %q holds %s", ErrLegacyHeld, id, blobRef(blobs[0]))
		}
	}
	sheets := make([]Participant, 0, len(cast.order))
	for _, id := range cast.order {
		blobs, err := conditionBlobs(cast, id)
		if err != nil {
			return false, err
		}
		sheets = append(sheets, Participant{Character: &character.Data{ID: id, Conditions: blobs}})
	}
	return OnStatuses(game, sheets), nil
}

// useRoller makes r the dice of everything the courier throws from here
// on. A door that rolls carries its own roller, and it is the one source
// of the call's dice, as it is on the legacy path; [Input]'s Roller only
// reconstitutes effects at attach. A nil r, a door that names none, leaves
// the call's.
func (c *courier) useRoller(r dice.Roller) {
	if r != nil {
		c.roller = r
	}
}

// loadCourier builds cast's courier from game when the call is on the
// statuses path ([callOnStatuses]): each participant's saved statuses, in
// cast order, loaded through [status.Game.Load]. On the legacy path it builds
// none, and the statuses held are carried untouched: never loaded, read or
// written.
//
// Errors: a sheet whose conditions cannot be read; a saved status the game
// refuses, naming the participant and the status id.
func loadCourier(cast *Participants, game *status.Game) error {
	on, err := callOnStatuses(cast, game)
	if err != nil || !on {
		return err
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
// loadCourier, and aborts; otherwise, on the statuses path, a participant
// whose statuses will not load is appended to refusals and dropped from
// cast, as a sheet that will not attach is, and the rest load.
//
// Errors: loadCourier's, only when refusals is nil.
func loadCourierCollecting(cast *Participants, game *status.Game, refusals *[]ParticipantRefusal) error {
	if refusals == nil {
		return loadCourier(cast, game)
	}
	on, err := callOnStatuses(cast, game)
	if err != nil || !on {
		return err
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
		if err := c.writeHeld(cast, id); err != nil {
			return err
		}
	}
	return nil
}

// writeHeld is [courier.writeBack] for participant id alone: what it holds
// now, written to its sheet when it changed. A step that has the sheet read
// what its statuses change (a heal, capped at the maximum a status raises)
// writes its holder first, so the sheet reads the status just taken.
//
// Errors: a status [status.ToData] cannot save, naming the participant.
func (c *courier) writeHeld(cast *Participants, id string) error {
	var data []status.Data
	for _, st := range c.held[id] {
		d, err := status.ToData(st)
		if err != nil {
			return fmt.Errorf("resolution: write %q's status %q: %w", id, st.Name, err)
		}
		data = append(data, d)
	}
	if reflect.DeepEqual(data, savedStatuses(cast, id)) {
		return nil
	}
	if ch, ok := cast.characters[id]; ok {
		ch.SetStatuses(data)
	} else if m, ok := cast.monsters[id]; ok {
		m.SetStatuses(data)
	}
	return nil
}

// heldData is what the courier holds for id now, each status as saved
// ([status.ToData]), in held order. A nil courier (the legacy path) holds
// nothing.
//
// Errors: a held status [status.ToData] cannot save.
func (c *courier) heldData(id string) ([]status.Data, error) {
	if c == nil {
		return nil, nil
	}
	held := c.heldBy(id)
	out := make([]status.Data, 0, len(held))
	for _, st := range held {
		d, err := status.ToData(st)
		if err != nil {
			return nil, fmt.Errorf("%s holds %s: %w", id, st.Name, err)
		}
		out = append(out, d)
	}
	return out, nil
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

// doorShape is which system a door reads a participant's effects from.
type doorShape int

const (
	// shapeLegacy is a door on the condition path: it reads condition blobs,
	// and held statuses are carried untouched.
	shapeLegacy doorShape = iota
	// shapeStatuses is a door on the statuses path: it reads held statuses,
	// and condition blobs are carried untouched.
	shapeStatuses
)

// shaped is a machine that names its door's shape. A machine that does not
// is [shapeLegacy], which is every machine until its door flips.
type shaped interface {
	doorShape() doorShape
}

// castShaped is a machine that runs on either path, the call's
// ([callOnStatuses], read as whether its cast carries a courier).
type castShaped interface {
	perCallShape()
}

// shapeOf is machine's door shape for cast: a [castShaped] machine's is the
// call's, statuses when cast carries a courier; a [shaped] machine's is its
// own; any other is [shapeLegacy].
func shapeOf(machine Machine, cast *Participants) doorShape {
	if _, ok := machine.(castShaped); ok {
		return callShape(cast)
	}
	if s, ok := machine.(shaped); ok {
		return s.doorShape()
	}
	return shapeLegacy
}

// callShape is the path cast's call is on: statuses when it carries a
// courier ([loadCourier] builds one only on that path).
func callShape(cast *Participants) doorShape {
	if cast != nil && cast.courier != nil {
		return shapeStatuses
	}
	return shapeLegacy
}

// requireShape is the guard run before every machine starts ([start]).
// Until R13 it refuses one thing: a door that runs only on statuses (a
// [shaped] door saying [shapeStatuses]) in a call on the legacy path, which
// has no courier for it to read. It names why the call is on the legacy
// path: a condition blob ([ErrLegacyHeld]) or no game ([ErrNoGame]). A
// legacy door on a statuses call, or a mixed cast, is never refused.
//
// Errors: [ErrLegacyHeld], [ErrNoGame], and a sheet whose blobs cannot be
// read.
func requireShape(cast *Participants, shape doorShape) error {
	if shape != shapeStatuses || callShape(cast) == shapeStatuses || cast == nil {
		return nil
	}
	for _, id := range cast.order {
		blobs, err := conditionBlobs(cast, id)
		if err != nil {
			return err
		}
		if len(blobs) > 0 {
			return fmt.Errorf("%w: %q holds %s", ErrLegacyHeld, id, blobRef(blobs[0]))
		}
	}
	return fmt.Errorf("%w: a door that reads only statuses was given no game", ErrNoGame)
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
