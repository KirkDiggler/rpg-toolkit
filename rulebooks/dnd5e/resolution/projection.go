// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ProjectCharacterInput is the one character a projection folds, on the way in.
type ProjectCharacterInput struct {
	// Character is the sheet as the host stored it. A RECORD, not a live sheet:
	// the seam fetches records and only records, and truth is built down here.
	// Handing a live *character.Character across this boundary instead would be
	// the caller holding the thing this entry exists to keep it from holding.
	Character *character.Data

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game
}

// ProjectCharacterOutput is what the projection derived. All of it is data.
//
// NOTHING HERE HAS A ToData(). That is the rule this entry is shaped by rather
// than a happy accident: handing back a *character.Character would hand the
// caller a serialization affordance outside the keeper discipline, and a seam
// holding one has stopped holding records and started holding sheets.
type ProjectCharacterOutput struct {
	// ArmorClass is the AC, carrying every contributor's component — the same
	// breakdown an interaction reads, because it is read the same way: for a
	// sheet that holds statuses, the sheet's own with the statuses' answers
	// ([Participants.armorClass]); for one that does not, folded on a bus
	// with the same subscribers ([projectArmorClass]).
	ArmorClass *combat.ACBreakdown

	// Sheet is what the record reconstituted into, as numbers and strings.
	Sheet CharacterFacts

	// Actions is every attack definition this character can make, in the
	// order [character.AssembleAttack] compiled them: the main hand, then the
	// off hand when it holds a weapon. A monster answers every definition it
	// carries; a character answers every definition it can make, by the same
	// rule, so a host projects both with one function.
	//
	// Never nil for a sheet that projects: an empty main hand is an unarmed
	// strike, so there is always at least one.
	Actions []combatActions.Definition

	// Equipment is the sheet's equipment display — items, slots, the folded AC
	// total and its note, the main-hand damage — computed on the same context
	// the door installed for ArmorClass. Its main-hand damage line is read
	// off Actions, the attacks as the statuses wield them
	// ([wieldedDamageLine]), so it shows the dice a strike rolls. [character.Character.EquipmentView]
	// folds the AC, and the fold needs the cast: called on a host's own bare
	// context it refuses for an unarmoured monk or barbarian
	// ([gamectx.ErrNotInCast]), so a host reads it from here instead.
	Equipment *character.EquipmentView

	// Unavailable is every attack the sheet compiled but cannot swing as
	// its statuses stand, left out of Actions with why, so one weapon's
	// refusal does not refuse the sheet. The refusals are a
	// [WieldedAttack.Refused]'s, in its shape ([RefusedStep]): a conflict
	// between statuses setting the swing ([status.ErrUseConflict]: two
	// statuses offering different abilities or dice for one club, the
	// player's choice with none made), a status that reads a number the
	// holder does not have ([status.ErrNoNumber]: Martial Arts on a creature
	// with no monk level), and a status that cannot answer the attack
	// ([ErrStatusCannotAnswer]). Any other refusal still refuses the
	// projection whole. Empty when every attack projects.
	Unavailable []ActionRefusal
}

// ActionRefusal is one attack a projection could not offer: the hand it is
// swung from, the attack's ref, and why, in the shape every refused step
// is told in ([WieldedAttack.Refused]).
type ActionRefusal struct {
	// Slot is the hand the attack is swung from.
	Slot character.InventorySlot
	// Action is the attack's ref.
	Action core.Ref
	// Refused is why, one step per held copy that refuses the swing; a
	// host shows [RefusalWords].
	Refused []RefusedStep
	// RefusedFor is which refusal it is ([RefusalKind]), for a host to
	// branch on without parsing words.
	RefusedFor RefusalKind
}

// CharacterFacts is the static half of a character, read off the reconstituted
// sheet rather than echoed out of the record.
//
// Every field here could be echoed except one, and that one is why this is
// derived at all: Speed is NOT stored on the record — it comes from race when
// asked — so a caller reading the bytes it already holds cannot produce it.
// The rest come from the same sheet so that one load answers the whole
// question and two reads cannot disagree.
type CharacterFacts struct {
	// ID is the character this describes. Returned so a caller holding several
	// projections can tell them apart without tracking call order.
	ID string

	// Name, Level, HitPoints, MaxHitPoints and ProficiencyBonus are the sheet's
	// own answers.
	Name             string
	Level            int
	HitPoints        int
	MaxHitPoints     int
	ProficiencyBonus int

	// Speed is the walking speed the sheet has now, with its breakdown: the
	// race's speed, then what its statuses answer to the speed question
	// ([Participants.speed]).
	Speed status.SpeedRead
}

// ProjectCharacter folds one character's armour class outside any interaction:
// attach the one character, install the truth, fold, tear down.
//
// FOLDS LIVE IN RESOLUTION. A fold needs game context, game context is only
// ever installed by the one door, and the door is in here — so when a
// computation needs truth, the computation comes to resolution rather than the
// truth being carried out to it. The caller this was written for is session's
// Join, which held an attached sheet and called Character.EffectiveAC (since
// retired) where it
// stood: a fold outside resolution, reading whatever ambient context its caller
// happened to have, which was none at all. This is the entry that lets such a
// caller obey the law without being handed anything it should not hold.
//
// THE CAST STAYS SEALED. attachAll and Participants are internal and stay
// internal. What crosses this boundary is a record on the way in and numbers on
// the way out; a caller holding a cast would be a caller able to fold without a
// door, which is the disease rather than the cure.
//
// # It reads strictly, because its answer is written back
//
// A record carrying a condition this build cannot parse, or one that parses
// and then refuses to Apply, does not project. The attach fails and the error
// names the condition ref, the same refusal [Resolve] gives the same record.
//
// It used to read leniently: what parsed was folded, what did not was dropped
// with a warning, on the reasoning that "nothing on this path writes a sheet
// back". That stopped being true: rpg-project#538 makes this projection the
// only armour class a character has — the sheet stores none, and rpg-api fills
// every armour class it returns from ArmorClass.Total. A fold that silently
// left out a condition would be reported as though it were the whole answer —
// the rpg-toolkit#1276 shape behind a log line (rpg-api#1078 review). So the
// projection takes the policy that cannot write a wrong number: the zero value
// of DropUnreadable on [attachAllInput], which is what Resolve takes too.
// TestTheProjectionRefusesWhatResolveRefuses pins the two answers side by side.
//
// # There is no world here, and that is an answer rather than a gap
//
// A character joining a session is not standing anywhere — a join is not an
// encounter and may never become one — so the room this installs is ABSENT.
// Absence is the honest value, not a placeholder: [gamectx.Room] answers
// (nil, false) and [gamectx.RequireRoom] answers ErrNoRoom, so a reader that
// needs the world fails closed with the reason readable where it failed. That
// is the tenant-admission rule about absent values doing what the author meant,
// and it is why this does not install some empty room to keep a shape tidy — an
// empty room would answer "you are nowhere, and there is nothing here", which
// is a different and false statement. Nothing answering the armor class asks
// for the room in any case.
//
// This is NOT the defect rpg-toolkit#1090 named, and the difference is worth
// stating precisely because that pin is still green over this code. #1090 was
// an interaction that HAD a world and, on a branch, chose not to install it.
// The install below is as unconditional as every other; what differs is the
// value, and the value tells the truth.
func ProjectCharacter(ctx context.Context, in *ProjectCharacterInput) (*ProjectCharacterOutput, error) {
	// One bus for this fold, created here and nowhere else — the same claim
	// Resolve makes one file over, made the same way.
	return projectCharacterOn(ctx, in, newSurface(events.NewEventBus()))
}

// projectCharacterOn is [ProjectCharacter] with the surface handed in, so a
// test can hold the bus underneath and check what is left on it afterwards.
//
// Unexported for the reason resolveOn is unexported: a caller supplying its own
// bus would be a caller keeping one alive, which is the thing this package
// exists to prevent.
func projectCharacterOn(
	ctx context.Context, in *ProjectCharacterInput, surf *surface,
) (*ProjectCharacterOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	ctx, cast, ch, err := projectionCast(ctx, surf, in.Game, in.Character)
	if err != nil {
		return nil, err
	}
	one := Participant{Character: in.Character}

	breakdown, equipment, foldErr := projectArmorClass(cast, ch)

	// Read off the SAME sheet the fold ran against, before it goes out of
	// scope. A second load would be a second answer to the same question, and
	// the two can disagree the moment anything about loading stops being pure.
	// Each attack is shown as the sheet's statuses wield it, the way a strike
	// swings it ([wieldedAttack]).
	facts, actions, slots, factsErr := factsOf(ch)
	var unavailable []ActionRefusal
	if foldErr == nil && factsErr == nil {
		actions, unavailable, factsErr = wieldAll(cast, ch.GetID(), actions, slots)
	}
	if foldErr == nil && factsErr == nil {
		var speed *status.SpeedRead
		if speed, factsErr = cast.speed(ch.GetID()); factsErr == nil {
			facts.Speed = *speed
		}
	}
	if factsErr == nil && equipment != nil && equipment.MainHandDamage != "" {
		equipment.MainHandDamage = wieldedDamageLine(actions, slots, unavailable)
	}

	// Revoked on every exit whether or not the fold worked, because a
	// subscription that outlives its interaction is the leak this package
	// exists to prevent, and a projection is a very short interaction.
	tearErr := surf.teardown(ctx)

	if foldErr != nil {
		return nil, errors.Join(
			fmt.Errorf("resolution: project character %q: %w", one.ID(), foldErr),
			tearErr,
		)
	}
	if tearErr != nil {
		return nil, fmt.Errorf("resolution: teardown: %w", tearErr)
	}

	if factsErr != nil {
		return nil, fmt.Errorf("resolution: project character %q: %w", one.ID(), factsErr)
	}

	return &ProjectCharacterOutput{
		ArmorClass: breakdown, Sheet: facts, Actions: actions, Equipment: equipment, Unavailable: unavailable,
	}, nil
}

// projectionCast is the cast of one a projection reads: record attached by
// the same door every interaction uses ([attachAll], local, a roller that
// refuses), its held statuses loaded from game, and the truth installed on
// ctx ([installTruth]) with no world. Both read-only entries take it:
// [ProjectCharacter] and [WieldAttacks], so a sheet is read the same way by
// each. On an error whatever attached is torn down; on success the caller
// tears down surf.
//
// Errors: the record's validation ([Participant.validate]); what
// [attachAll] or loading the held statuses refuses; [ErrBadParticipant] if
// the record is not in the cast it was put into.
func projectionCast(
	ctx context.Context, surf *surface, game *status.Game, record *character.Data,
) (context.Context, *Participants, *character.Character, error) {
	// The same validation every participant gets, from the same function, for
	// the same reason: a sheet with no ID cannot be read back out of the cast
	// it was just put into.
	one := Participant{Character: record}
	if err := one.validate(); err != nil {
		return ctx, nil, nil, err
	}

	cast, err := attachAll(ctx, surf, &attachAllInput{
		LocalProjection: true,
		Participants:    []Participant{one},
		Roller:          refusingRoller{},
		// DropUnreadable stays at its zero value: this entry's answer is
		// written back by its callers, so it refuses what it cannot attach.
		Game: game,
	})
	if err == nil && cast.courier == nil {
		// The local attach does not load held statuses from the game (only
		// the interaction attach does), so the projection loads them here:
		// a sheet's statuses load wherever its game is handed in. Once the
		// local attach loads them itself this is skipped.
		err = loadCourier(cast, game)
	}
	if err != nil {
		// Tear down whatever did attach before giving up, exactly as the
		// interaction path does: a half-attached bus is garbage either way, and
		// leaving revocation to an error path's silence is how leaks become
		// normal.
		_ = surf.teardown(ctx)

		return ctx, nil, nil, err
	}

	// THE SAME DOOR, with a cast of one and no world. Not a second installer
	// and not a lighter one — there is exactly one function that may do this,
	// and this is a caller of it.
	ctx = installTruth(ctx, nil, cast, nil)

	ch, ok := cast.Character(one.ID())
	if !ok {
		// attachAll put it there one statement ago, under this exact ID, so
		// this is unreachable rather than unlikely. It refuses anyway: the day
		// that stops being true, a nil dereference is the worst available way
		// to find out.
		return ctx, nil, nil, errors.Join(
			fmt.Errorf("%w: %q attached but is not in the cast", ErrBadParticipant, one.ID()),
			surf.teardown(ctx),
		)
	}

	return ctx, cast, ch, nil
}

// projectArmorClass is ch's armor class and equipment view: the one
// effective armor class. It is the courier's ([Participants.armorClass]):
// the sheet's own ([character.Character.SheetAC]) with the statuses'
// answers to the armor class question on top, and the equipment view's
// total and note are that same breakdown's, so the two cannot disagree.
//
// Errors: what [Participants.armorClass] refuses.
func projectArmorClass(cast *Participants, ch *character.Character) (*combat.ACBreakdown, *character.EquipmentView, error) {
	breakdown, err := cast.armorClass(ch.GetID())
	if err != nil {
		return nil, nil, err
	}
	equipment := ch.EquipmentView()
	// The view carries the sheet's own armor class; the one shown is the
	// courier's.
	equipment.ACTotal, equipment.ACNote = breakdown.Total, character.ACNote(breakdown)
	return breakdown, equipment, nil
}

// factsOf reads a loaded sheet's static answers and compiles every attack it
// can make.
//
// Read through the character's own accessors, never through ToData(). ToData is
// a SERIALIZATION rather than a getter: it clones several maps, marshals every
// feature and condition to JSON, and stamps UpdatedAt with the current time.
// Calling it to read six integers would put a write's cost on a read and make
// the read non-deterministic for no reason.
//
// The main hand is always compiled: an empty one is an unarmed strike, so an
// empty hand is an ordinary state and not a missing attack. The off hand is
// compiled when it holds a weapon, because a shield or an empty hand makes no
// attack of its own. A hand that holds a weapon and will not compile is a sheet
// nobody can act with, and it is returned rather than flattened into "no
// attack".
//
// Anything the assembly refuses is [ErrBadAttack], the finer word for a
// weapon that will not compile, where the coarser ErrBadParticipant would
// report the whole character as corrupt. Competing offers for one swing are
// not the assembly's: the statuses answer them ([status.ErrUseConflict],
// [wieldAll]).
func factsOf(ch *character.Character) (CharacterFacts, []combatActions.Definition, []character.InventorySlot, error) {
	facts := CharacterFacts{
		ID:               ch.GetID(),
		Name:             ch.GetName(),
		Level:            ch.GetLevel(),
		HitPoints:        ch.GetHitPoints(),
		MaxHitPoints:     ch.GetMaxHitPoints(),
		ProficiencyBonus: ch.ProficiencyBonus(),
	}

	slots := []character.InventorySlot{character.SlotMainHand}
	if held := ch.GetEquippedSlot(character.SlotOffHand); held != nil && held.AsWeapon() != nil {
		slots = append(slots, character.SlotOffHand)
	}

	actions := make([]combatActions.Definition, 0, len(slots))
	for _, slot := range slots {
		definition, err := character.AssembleAttack(ch, &character.AssembleAttackInput{Slot: slot})
		if err != nil {
			return facts, nil, nil, fmt.Errorf("%w: %s: %v", ErrBadAttack, slot, err)
		}
		actions = append(actions, definition)
	}

	return facts, actions, slots, nil
}

// wieldAll is each of actions (swung from the slot at its index) as the
// sheet's statuses wield it ([wieldedAttack]), the way a strike swings it.
// An attack its statuses refuse ([wieldOne]: two conflicting over the swing,
// one reading a number the wielder does not have, one that cannot answer
// it) is left out and returned refused, with its steps
// ([WieldedAttack.Refused]); the rest are kept.
//
// Errors: any other refusal [wieldedAttack] makes.
func wieldAll(
	cast *Participants, wielder string, actions []combatActions.Definition, slots []character.InventorySlot,
) ([]combatActions.Definition, []ActionRefusal, error) {
	kept := make([]combatActions.Definition, 0, len(actions))
	var refused []ActionRefusal
	for i, action := range actions {
		w, err := wieldOne(cast, wielder, action)
		if err != nil {
			return nil, nil, err
		}
		if len(w.Refused) > 0 {
			refused = append(refused, ActionRefusal{Slot: slots[i], Action: action.Ref, RefusedFor: w.RefusedFor, Refused: w.Refused})
			continue
		}
		kept = append(kept, w.Definition)
	}
	return kept, refused, nil
}

// wieldedDamageLine is the equipment view's main-hand damage line read off
// the attacks as the sheet's statuses wield them (rpg-project#2053), so the
// line a player reads and the dice a strike rolls are one decision
// ([wieldedAttack]): a druid's club under Shillelagh shows 1d8, a level-5
// monk's dagger 1d6. The sheet composes the same line from the weapon and
// the grip alone ([character.Character.EquipmentView]), status-blind by its
// seam; the words are the sheet's ("1d8 bludgeoning damage · off-hand 1d4
// piercing damage"), and with no status changing a weapon the two lines
// are equal. A hand whose attack is refused ([ActionRefusal]) rolls
// nothing, so its part says why in the refusal's words
// ([RefusedStep.Words]), labelled with its hand ("main hand unavailable:
// Martial Arts may use dex, …: cannot be used by this creature",
// "off-hand unavailable: …"), and the other hand's
// part stays: a refused club never empties the line over a dagger that
// rolls, and never shows the dagger's damage under the club's name.
//
// actions are wieldAll's kept attacks and slots the hands they were
// compiled for, in the same order, less the refused ones.
func wieldedDamageLine(actions []combatActions.Definition, slots []character.InventorySlot, refused []ActionRefusal) string {
	part := make(map[character.InventorySlot]string, len(slots))
	next := 0
	for _, slot := range slots {
		if r, ok := refusedIn(refused, slot); ok {
			part[slot] = "unavailable: " + RefusalWords(r.Refused)
			continue
		}
		if next < len(actions) {
			part[slot] = damagePoolLine(actions[next].Attack)
			next++
		}
	}
	line := part[character.SlotMainHand]
	if _, refusedMain := refusedIn(refused, character.SlotMainHand); refusedMain {
		// The off hand's part carries its own label; so does this one, or
		// a line starting "unavailable" reads as if all of it were.
		line = "main hand " + line
	}
	if off, ok := part[character.SlotOffHand]; ok && line != "" {
		line += " · off-hand " + off
	}
	return line
}

// refusedIn is the refusal of slot's attack in refused, if there is one.
func refusedIn(refused []ActionRefusal, slot character.InventorySlot) (ActionRefusal, bool) {
	if i := slices.IndexFunc(refused, func(r ActionRefusal) bool { return r.Slot == slot }); i >= 0 {
		return refused[i], true
	}
	return ActionRefusal{}, false
}

// damagePoolLine is an attack's damage in the sheet's words: each pool as
// "{dice} {type} damage", joined by ", ".
func damagePoolLine(attack *combatActions.AttackProfile) string {
	if attack == nil {
		return ""
	}
	parts := make([]string, len(attack.Damage))
	for i, pool := range attack.Damage {
		parts[i] = fmt.Sprintf("%s %s damage", pool.Dice, pool.Type)
	}
	return strings.Join(parts, ", ")
}

// refusingRoller is the roller handed to attachAll on a path where nothing may
// roll.
//
// The same argument [Actors] makes for the actors a resolution loads with. A
// projection attaches exactly one CHARACTER, and the roller exists for the
// monster branch — traits like Undead Fortitude that roll when triggered. This
// path builds its own participant and never builds a monster one, so the
// capability is unreachable by construction. A nil would express the same
// belief and cash it out as a panic the moment somebody proved it wrong;
// refusing names the violation instead, which is the difference between
// failing closed and failing over.
type refusingRoller struct{}

// Ensure refusingRoller is a complete dice.Roller — an incomplete one would not
// compile at the attachAll call above, which is the point of stating it here.
var _ dice.Roller = refusingRoller{}

// Roll refuses, naming the path that reached it.
func (refusingRoller) Roll(_ context.Context, size int) (int, error) {
	return 0, fmt.Errorf("%w: a projection reached a d%d — projections fold, they do not roll",
		ErrNoRoller, size)
}

// RollN refuses, naming the path that reached it.
func (refusingRoller) RollN(_ context.Context, count, size int) ([]int, error) {
	return nil, fmt.Errorf("%w: a projection reached %dd%d — projections fold, they do not roll",
		ErrNoRoller, count, size)
}
