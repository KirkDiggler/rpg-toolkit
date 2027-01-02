// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ShortRestInput is the persisted character to rest through the root D&D
// short-rest rules, and the hit dice it spends.
type ShortRestInput struct {
	// Character is a record, not a live sheet. The entry clones, strictly
	// loads and attaches it on its own transient interaction surface.
	Character *character.Data

	// HitDice is how many hit dice to spend. Zero rests without spending any
	// and still refills what a short rest refills; a negative count, or more
	// than remain, is the rulebook's refusal.
	HitDice int

	// Roller throws the hit dice: the world's roller, threaded to
	// character.ShortRest unchanged. Required when HitDice is above zero; no
	// default randomness is substituted for missing session wiring
	// (rpg-toolkit#1033).
	Roller dice.Roller

	// Others are the other sheets of the run the character rests in, every
	// one of them (R3). A concentration the rest ends takes its effects off
	// whoever carries them, and only a sheet passed in can receive that
	// removal. A hold that reaches a member or place left out (its reach,
	// [status.ReachOf]), or a status the rest ends whose giver is left out,
	// refuses the rest with [ErrHolderNotHandedIn] before anything is
	// written, unless the holder is named in NotHandedIn.
	Others []Participant

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game

	// Places are the standing places' held statuses, as the host saves them
	// ([Input.Places]): a place's status hears and ends here as a
	// participant's does (a link that ends takes the place's status with it).
	Places []Place

	// NotHandedIn are holders the host affirms it cannot hand in, each with
	// why ([HolderNotHandedIn]): a member with no sheet. Each counts as
	// holding nothing: a hold reaching it ends
	// over the rest, and a receiver whose giver it is ends without telling
	// the giver; every reach let go of because of one is told in
	// ReachDropped ([Input.NotHandedIn]). A reached holder (or a giver to tell) neither handed in
	// nor named here refuses the call with [ErrHolderNotHandedIn]. An id
	// also handed in is [ErrBadParticipant].
	NotHandedIn []HolderNotHandedIn

	// Voices is the encounter the rest is taken in, asked who hears the
	// rester ([VoiceHearing]) when a status the rester holds gives to
	// everyone who does: a bard's Song of Rest gives its song to every
	// hearer, the bard among them ([status.PartHearers]). Asked only then;
	// a rest no held status sings in never reads it. A song with no Voices
	// to ask, or one that cannot tell, refuses the rest
	// ([ErrUnknownHearers]): guessing "the bard alone" would silently take
	// the song from every ally a host forgot to wire.
	Voices VoiceHearing

	// Live is the encounter the rest is taken in, as the host already holds
	// it loaded, lent to be read, as [CheckInput.Live]: it installs no room.
	// It answers who is on whose side, which a giving with a condition on
	// its recipients reads ([status.Apply.Only]): Song of Rest gives only to
	// hearers on the singer's side, so a hearer the singer is allied with
	// holds the song, a neutral or hostile one does not. Nil lends nothing:
	// every side is unknown and the song reaches the singer alone, every
	// other hearer reported left out ([ShortRestOutput.Unaffected]). It is
	// the same encounter Voices asks; a host lends both.
	Live LiveWorld
}

// VoiceHearing is the one question a short rest asks its encounter: who
// hears speaker at her ordinary voice, speaker included, and whether that
// can be told. [encounter.Encounter] answers it ([LiveWorld.VoiceHearers]).
type VoiceHearing interface {
	VoiceHearers(speaker encounter.MemberID) ([]encounter.MemberID, bool)
}

// ShortRestOutput contains the rested record and the root rulebook's complete
// typed result.
type ShortRestOutput struct {
	// DirtyPlaces are the places whose held statuses changed
	// ([Output.DirtyPlaces]); one now holding nothing is here with no
	// statuses, and its area ends.
	DirtyPlaces []Place
	// PlacesEnded is every status a place held that ended in this call,
	// told as the place's ([PlaceEnded]) and never as a member's ending.
	PlacesEnded []PlaceEnded

	// ReachDropped is every reach this call let go of because a holder (or a
	// giver) was named in NotHandedIn ([ReachDrop]), in order; empty when
	// none was.
	ReachDropped []ReachDrop

	// Character is an independently owned persistence snapshot taken after the
	// rest and before registration teardown.
	Character *character.Data

	// Result is character.ShortRest's answer by value. Result.Healing is the
	// trace: every hit die thrown, each naming the resting character as its
	// SourceID (rpg-project#462 R7), and the Constitution modifier for the
	// whole count. Nil when no die was spent.
	Result character.ShortRestOutput

	// ConcentrationBreaks are the holds the rest ended on the character, each
	// naming the effects that came off with it — the same record a Resolve
	// returns. A short rest is an hour, and the rulebook ends every
	// combat-scoped condition on any rest, a hold among them (reason "rested").
	// The host closes any runtime area the caster opened, as it does for a
	// Resolve's breaks.
	ConcentrationBreaks []encounter.ConcentrationBreak

	// Ended are the other effects the rest took off the character — every
	// effect that ends on a rest of any kind, combat-scoped conditions and
	// until-rest effects alike — in the order they ended. A hold and its
	// effects are in [ShortRestOutput.ConcentrationBreaks], not here.
	Ended []encounter.ActivationResult

	// Refused is every held status's step a sheet refused during the rest,
	// as [LongRestOutput.Refused]. Empty is the ordinary case.
	Refused []RefusedStep

	// Given is every status a held status's step gave during the rest,
	// as [LongRestOutput.Given]. Empty is the ordinary case.
	Given []ImposedEffect

	// Unaffected is every recipient a giving's condition left out, as
	// [Output.Unaffected]. Empty is the ordinary case.
	Unaffected []UnaffectedRecipient

	// DirtyCharacters and DirtyMonsters are the [ShortRestInput.Others] the
	// rest changed, and only those: a sheet that lost an effect of an ended
	// hold. The resting character is [ShortRestOutput.Character].
	DirtyCharacters []*character.Data
	DirtyMonsters   []*monster.Data

	// StatusRoundCountChanges is every round count the rest began, scaled
	// or cleared, in order, as [Output.StatusRoundCountChanges] (the same
	// shape), netted ([NetRoundCounts]): a song given to a hearer begins
	// its hour; a song that paid and ended here clears its hour. A count
	// begun and cleared within this rest (the bard's own song) keeps only
	// its clearing. A host resting a party joins the rests' lists in the
	// order the rests were taken, nets them again with [NetRoundCounts], and
	// lands the result once, before it passes the rest's hour, so the hour
	// of a song nobody spent runs in it. Empty when no count changed.
	StatusRoundCountChanges []StatusRoundCountChange
}

// ShortRest strictly clones, loads, attaches, rests, snapshots, and tears
// down one character taking a short rest. It is the sibling of [LongRest].
//
// The rest is an hour. The rulebook's rest publishes the rest event, and
// every effect that ends on a rest ends itself: each combat-scoped condition,
// each until-rest effect, and each concentration the character holds, which
// strips its effects from every sheet passed in. The entry collects and reports
// the removals.
//
// It installs no encounter room: whether the character may rest (not in a fight)
// and the hour the rest takes are the encounter's and the session's
// (rpg-project#542 R5). The encounter lent ([ShortRestInput.Live]) is read
// for sides only. No runtime character or event bus crosses this data
// boundary.
//
// A status the rester holds that gives as the rest is taken gives before
// any hit die is rolled, to the rest's hearers when it names them
// ([ShortRestInput.Voices]); after the sheet recovers, the rester's
// statuses hear [status.ShortRestFinished], so a song heard for this rest
// pays on its roll and then ends.
//
// Returns [ErrNilInput], [ErrNoRoller] when dice are asked with no roller,
// [ErrUnknownHearers] when a held status gives to the rest's hearers and
// who hears cannot be told,
// [ErrBadParticipant] for a record that is not one sheet (or a holder both
// handed in and named in NotHandedIn), [ErrHolderNotHandedIn] (a
// [HolderNotHandedInError]) for a hold that reaches a holder not passed in
// or a status ending whose giver was not passed in, or the rulebook's
// own refusal wrapped (a negative count, more dice than remain, a dead
// character), with nothing spent.
func ShortRest(ctx context.Context, in *ShortRestInput) (*ShortRestOutput, error) {
	return shortRestOn(ctx, in, newSurface(events.NewEventBus()))
}

// shortRestOn is ShortRest with its transient surface supplied for lifecycle
// tests. It stays unexported so a caller cannot retain the operation's bus.
func shortRestOn(
	ctx context.Context, in *ShortRestInput, surf *surface,
) (out *ShortRestOutput, err error) {
	// Teardown on every exit; errors.Join keeps operation and teardown
	// failures independently reachable.
	defer func() {
		tearErr := surf.teardown(ctx)
		if tearErr == nil {
			return
		}

		out = nil
		if err != nil {
			err = errors.Join(err, tearErr)
			return
		}
		err = fmt.Errorf("resolution: teardown: %w", tearErr)
	}()

	if in == nil {
		return nil, ErrNilInput
	}
	if in.HitDice > 0 && in.Roller == nil {
		return nil, fmt.Errorf("%w: a short rest rolls the hit dice it spends", ErrNoRoller)
	}

	one := Participant{Character: cloneCharacterData(in.Character)}
	participants, err := castWithOthers(one, in.Others)
	if err != nil {
		return nil, err
	}

	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants: participants,
		// The hit dice are thrown by in.Roller through the rulebook's own
		// operation; nothing attached is expected to roll during a rest.
		Roller: refusingRoller{},
		// Strict: this entry writes the sheet back, so a dropped effect would
		// be persisted as a deletion.
		Game:        in.Game,
		Places:      in.Places,
		NotHandedIn: in.NotHandedIn,
	})
	if err != nil {
		return nil, err
	}

	ctx = installTruth(ctx, nil, cast, lentOrNone(in.Live))

	ch, ok := cast.Character(one.ID())
	if !ok {
		return nil, fmt.Errorf("%w: %q attached but is not in the cast", ErrBadParticipant, one.ID())
	}

	// A rest the rulebook refuses (a negative count, more dice than remain, a
	// dead character) refuses before anything moves, and returns no record.
	out, err = restAnHour(ctx, cast, ch, in)
	if err != nil {
		return nil, err
	}

	dirty, err := dirtyCharacters(cast)
	if err != nil {
		return nil, err
	}
	for _, record := range dirty {
		if record.ID != one.ID() {
			out.DirtyCharacters = append(out.DirtyCharacters, record)
		}
	}
	out.DirtyMonsters = dirtyMonsters(cast)
	if out.DirtyPlaces, err = dirtyPlaces(cast); err != nil {
		return nil, err
	}
	if out.PlacesEnded, err = cast.courier.placesEnded(); err != nil {
		return nil, err
	}
	out.ReachDropped = cast.courier.reachDrops()

	return out, nil
}

// restAnHour checks the holds can reach every sheet they strip, rests, and
// snapshots the resting character with what ended.
func restAnHour(
	ctx context.Context, cast *Participants, ch *character.Character, in *ShortRestInput,
) (*ShortRestOutput, error) {
	// The long rest's order ([restInOrder], rpg-project#2064): leave the
	// fight, hear the rest pass ([status.ShortRest], with its hearers), then
	// recover. A song is given as the rest passes, so it is held before any
	// hit die is rolled. The rest is finished ([status.ShortRestFinished])
	// only after the sheet recovers: a song ends then, once it has paid.
	parts, err := restParts(cast, ch.GetID(), in)
	if err != nil {
		return nil, fmt.Errorf("resolution: short rest %q: %w", ch.GetID(), err)
	}
	var result *character.ShortRestOutput
	if err := restInOrder(ctx, cast, ch, parts, func() error {
		var err error
		result, err = ch.ShortRest(ctx, &character.ShortRestInput{HitDice: in.HitDice, Roller: in.Roller})
		return err
	}, status.ShortRest); err != nil {
		return nil, fmt.Errorf("resolution: short rest %q: %w", ch.GetID(), err)
	}
	if err := hearAtEntry(ctx, cast, ch.GetID(), status.ShortRestFinished, nil); err != nil {
		return nil, fmt.Errorf("resolution: short rest %q: %w", ch.GetID(), err)
	}

	// Snapshot before the deferred teardown. Cleanup is never called: it would
	// erase conditions from the record about to cross the persistence boundary.
	rested, err := ch.ToData()
	if err != nil {
		return nil, fmt.Errorf("resolution: short rest %q: %w", ch.GetID(), err)
	}

	_, breaks, err := cast.courier.concentrationRecord()
	if err != nil {
		return nil, err
	}
	ended, err := cast.courier.endedResults()
	if err != nil {
		return nil, err
	}

	out := &ShortRestOutput{
		Character:           rested,
		Result:              *result,
		ConcentrationBreaks: breaks,
		Ended:               ended,
		Refused:             cast.courier.refusedSteps(),
		Unaffected:          cast.courier.unaffectedRecipients(),
		Given:               cast.courier.untoldGivings(),
		// The courier's counts are all there is: nothing on a rest's bus
		// publishes a count ([Output.StatusRoundCountChanges] also reads the
		// bus, for a Resolve's attached sheets).
		StatusRoundCountChanges: NetRoundCounts(cast.counts...),
	}
	witness(cast.courier, nil, out)
	return out, nil
}

// restParts is the parts rester's short rest is heard with. When a status
// rester holds gives, as the rest passes, to the rest's hearers
// ([status.PartHearers]), the encounter is asked who hears rester (in.Voices):
// rester first, then every other hearer it names. A hearer named in
// in.NotHandedIn holds nothing (a seated monster with no sheet) and is
// passed over. Otherwise no hearer is asked for and the parts are empty.
//
// Errors: [ErrUnknownHearers] when hearers are asked for and in.Voices is
// nil or cannot tell; a [HolderNotHandedInError] for a hearer neither handed
// in nor named in in.NotHandedIn, naming the status that gives to it;
// whatever asking the rester's statuses returns.
func restParts(cast *Participants, rester string, in *ShortRestInput) (map[string][]string, error) {
	parts := map[string][]string{}
	if cast.courier == nil {
		return parts, nil
	}
	singer, sings, err := givesToHearers(cast.courier, rester)
	if err != nil {
		return nil, err
	}
	if !sings {
		return parts, nil
	}
	if in.Voices == nil {
		return nil, fmt.Errorf("%w: %s gives to everyone who hears %s, and no encounter was handed in to tell who does",
			ErrUnknownHearers, singer.Status, rester)
	}
	heard, known := in.Voices.VoiceHearers(encounter.MemberID(rester))
	if !known {
		return nil, fmt.Errorf("%w: %s gives to everyone who hears %s, and the encounter cannot tell who does",
			ErrUnknownHearers, singer.Status, rester)
	}
	hearers := []string{rester}
	for _, id := range heard {
		who := string(id)
		if slices.Contains(hearers, who) {
			continue
		}
		if _, named := cast.courier.notHandedIn[who]; named {
			continue
		}
		if !slices.Contains(cast.courier.cast.order, who) {
			link := singer.Do.(status.Apply).Link
			return nil, &HolderNotHandedInError{Missing: []string{who}, Givers: []string{rester}, Link: link, Status: singer.Status}
		}
		hearers = append(hearers, who)
	}
	parts[status.PartHearers] = hearers
	return parts, nil
}

// givesToHearers is the step of rester's held statuses that gives, as
// rester's short rest passes, to the rest's hearers ([status.PartHearers]),
// and whether there is one: the first, when several do. Asking changes
// nothing.
//
// Errors: a held status that cannot answer the rest ([ErrStatusCannotAnswer],
// in the game's words).
func givesToHearers(c *courier, rester string) (sourced, bool, error) {
	asked, err := c.ask(courierEvent{Holder: rester, Event: generic.Event{
		Subject: status.ShortRest, Facts: generic.Facts{},
	}})
	if err != nil {
		return sourced{}, false, err
	}
	at := slices.IndexFunc(asked, func(a sourced) bool {
		give, ok := a.Do.(status.Apply)
		return ok && give.To == status.PartHearers
	})
	if at < 0 {
		return sourced{}, false, nil
	}
	return asked[at], true, nil
}

// GivesAtShortRest is whether a status record holds gives, as its short
// rest passes, to everyone who hears it ([status.PartHearers]): today, a
// bard's Song of Rest. It is the question [ShortRest] asks before it asks
// the encounter who hears, put to a sheet alone.
//
// A host resting a party one rester at a time rests the sheets this names
// first, so every hearer holds the song before rolling its hit dice (a
// stable sort: the host needs to know no rule and no status id). When a
// song is given by an act instead of the rest (a Perform act, where order
// is by design), the same read tells the host who gives.
//
// It attaches record alone on a surface of its own and tears it down;
// nothing is written and no encounter is asked.
//
// Errors: [ErrNilInput] for no record; [ErrNoGame] for no game; a record
// that will not load; a held status that cannot answer the rest
// ([ErrStatusCannotAnswer], in the game's words).
func GivesAtShortRest(ctx context.Context, game *status.Game, record *character.Data) (gives bool, err error) {
	if record == nil {
		return false, ErrNilInput
	}
	surf := newSurface(events.NewEventBus())
	defer func() {
		if tearErr := surf.teardown(ctx); tearErr != nil {
			gives, err = false, errors.Join(err, fmt.Errorf("resolution: teardown: %w", tearErr))
		}
	}()
	one := Participant{Character: cloneCharacterData(record)}
	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants: []Participant{one}, Roller: refusingRoller{}, Game: game,
	})
	if err != nil {
		// No game is refused here ([ErrNoGame]); with one, the attach
		// always builds the courier asked below.
		return false, err
	}
	_, gives, err = givesToHearers(cast.courier, one.ID())
	if err != nil {
		return false, fmt.Errorf("resolution: does %q give at a short rest: %w", one.ID(), err)
	}
	return gives, nil
}
