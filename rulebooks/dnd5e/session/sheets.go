// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"sort"
	"sync/atomic"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// How fast everyone is, what they swing, how far they see and how hard they
// listen, answered where the sheets are (rpg-project#538, "Sheet facts asked
// at use time"; passive Perception rpg-project#569 R5).
//
// The composition holds no speed, sight, attack or targeting and cannot hold
// any (law C1, R6), so it asks through two capabilities — [encounter.Sheets]
// for speed, attacks and targeting, [encounter.Sight] for how far — and this
// file answers both from the sheets the verb holds: the host's character
// store for a player, the session's own stat blocks for a monster, and the
// session's recorded content for a world NPC. It is the same wire
// [standingSeam] and [equipmentSeam] are, built the same way.
//
// # One owner per fact, no copies
//
// Join, Launch and PlaceNPC hand the composition none of these facts; it asks
// at the moment it paces a walk, budgets a driven turn, tests reach, builds a
// driver's view or refreshes a percept. A level gained, a weapon swapped or a
// stat block changed is read at the next ask without any verb owning a
// refresh. This package's own push budget (castmove.go) asks the same answer.

// monsterWatchResetCells is the seeded re-arm distance, in cells, for a
// monster watcher (rpg-project#606, design R10 and open item O6): a sneaker
// must stand this far outside the monster's zone before the next entry rolls
// again, so a zone edge pacing over a still sneaker does not roll every step.
// A content fact with nowhere to live yet — the stat block states no watch
// terms — and it leaves when `senses` can say it.
const monsterWatchResetCells = 2

// monsterWatchArc is the seeded watch arc, in degrees centred on its facing,
// for a monster watcher (rpg-project#621, design R14 and open item O6): its
// sneak watch zone keeps only the cells within half this arc of the way it
// faces, so a sneaker behind it is outside the zone and rolls nothing. A
// content fact with nowhere to live yet — the stat block states no
// `senses.watch_arc` — so the session seeds it until content does; the value
// is tuned on the castle walk (O6). The encounter holds no arc of its own:
// its only built-in answer is zero, all round.
const monsterWatchArc = 120

// sheetSeam answers the composition's sheet and sight questions out of the
// sheets this one verb holds.
//
// COMPILE-TIME PROOF that this package satisfies the composition's contract.
var _ encounter.Sheets = sheetSeam{}

// # It is per call, and it has to be
//
// The context rides on the struct for [standingSeam]'s reason: the
// capability's methods take no context because the composition calling them
// has none to give, so the verb's own is captured when the seam is built, and
// the seam is built fresh for every verb (S1, S4).
//
// # Read once per verb, never kept past it
//
// A member's sheet facts ([Sheets]) are read at most once per verb, through
// the verb's [sheetFactsMemo] (rpg-toolkit#2493), and forgotten the moment
// the verb writes that member's sheet at either door — the sheet store's
// save, or [writeScope.replaceMonsterSheet]. A verb that equips a weapon,
// levels a character, or gives or ends a hold therefore reads the written
// sheet at its next consult, never an answer from the top of the call: the
// copy rpg-project#538 retired from the composition is not brought back one
// layer up. Nothing is kept past the verb and nothing is saved: what follows
// from a creature's effects is worked out when read
// (https://github.com/KirkDiggler/rpg-project/issues/990#issuecomment-7034098169),
// and the memo only spares one verb working it out twice from the same sheet.
// Sight and initiative still re-read the sheet on every consult.
//
// THE SAME FIELDS AS [standingSeam], AND NONE OF ITS METHODS: a defined type
// over it, so the two capabilities share where the sheets are and which verb
// is asking while staying separate contracts answering separate questions.
type sheetSeam standingSeam

// unhalved is this seam answering as if nobody sneaks: the live encounter
// slot cleared on a copy, so every other fact is read exactly as before and
// the shared slot itself is untouched. For a move imposed on a member, which
// is not the member's own walking (see the halving in [sheetSeam.factsOf]).
func (s sheetSeam) unhalved() sheetSeam {
	s.live = nil
	return s
}

// sheetsBeside builds the sheet capability from the verb-scoped facts a
// [standingSeam] already carries, for [equipmentBeside]'s reason: the roster
// kind snapshot is the verb's one classification, and a second snapshot could
// disagree with it. The kinds map is shared, not copied, so a member [place]
// classifies mid-verb is known here before its own Join asks about it.
func sheetsBeside(s standingSeam) sheetSeam {
	return sheetSeam(s)
}

// Sheets reports each given member's speed, attacks and targeting, read off
// its sheet at this moment.
//
//   - A player answers from the resolution door's projection of its record:
//     walking speed from its race, and its attack from the main-hand fold
//     (an empty hand is an unarmed strike) — the same projection Join reads.
//     A player has no targeting strategy; empty is what its sheet says. Its
//     passive Perception is the loaded sheet's own answer.
//   - A monster answers from its stat block: SpeedData.Walk, every executable
//     action definition in author order, the targeting word the author's
//     placement wrote onto it at spawn, and the block's passive Perception.
//   - A world NPC is stationary and non-acting by construction (design N4):
//     its recorded content states no speed, no actions and no senses, so the
//     true answer from that content is zero speed, nothing to swing and a
//     passive Perception of zero. Answered only when its content is recorded.
//
// ONLY ABOUT WHO WAS ASKED: the loop is over the question, because the
// composition refuses a stranger in the answer (ErrNotMember).
//
// A member the verb holds no sheet for is refused, never answered with zero
// (zero is a real speed): [ErrNoCharacter] for a player whose record is not
// found, [ErrNoSheet] for a monster or world NPC the session never recorded.
// Any error aborts whatever verb was running, atomically (R5).
func (s sheetSeam) Sheets(members []encounter.MemberID) (map[encounter.MemberID]encounter.SheetFacts, error) {
	out := make(map[encounter.MemberID]encounter.SheetFacts, len(members))
	for _, id := range members {
		facts, err := s.factsOf(id)
		if err != nil {
			return nil, err
		}
		out[id] = facts
	}

	return out, nil
}

// factsOf reads one member's sheet facts: what the sheet says, read at most
// once per verb ([sheetFactsMemo]), and then the one fact the session answers
// from the encounter's own state, the sneaker's halved speed.
func (s sheetSeam) factsOf(id encounter.MemberID) (encounter.SheetFacts, error) {
	facts, err := s.facts.read(id, s.readFacts)
	if err != nil {
		return encounter.SheetFacts{}, err
	}
	// HALF SPEED WHILE SNEAKING (rpg-project#606, design R8): the cost is
	// time, so the answer every pace and budget asks for is the session's,
	// and the encounter never learns the rule. Integer feet, rounded down. A
	// fight engaging the sneaker ends the mode before any turn budget asks
	// (R7), so only free-roam pace sees the half. Asked of the live
	// encounter at every read, never kept: sneaking is not on the sheet.
	//
	// ONLY THE SNEAKER'S OWN WALKING (lead ruling on rpg-toolkit#2079,
	// operator may veto): a move imposed on the sneaker — a cast push that
	// runs it at its speed, any MoveImposed — runs at full speed, the same
	// own-steps line facing draws (R17). The push budget asks [sheetSpeeds],
	// which reads this seam with the slot cleared ([sheetSeam.unhalved]).
	if s.kinds[string(id)] == encounter.KindPlayer && s.live.sneaking(id) {
		facts.SpeedFeet /= 2
	}
	return facts, nil
}

// readFacts reads one member's sheet facts from its stored sheet.
func (s sheetSeam) readFacts(id encounter.MemberID) (encounter.SheetFacts, error) {
	held, err := s.sheetOf(id)
	if err != nil {
		return encounter.SheetFacts{}, err
	}

	switch {
	case held.character != nil:
		game, gameErr := standingSeam(s).statusGame()
		if gameErr != nil {
			return encounter.SheetFacts{}, gameErr
		}
		projected, projectErr := projectCharacter(s.ctx, string(id), held.character, game)
		if projectErr != nil {
			return encounter.SheetFacts{}, projectErr
		}
		passive, reads, readErr := characterHeldReads(s.ctx, string(id), held.character, game)
		if readErr != nil {
			return encounter.SheetFacts{}, readErr
		}
		return encounter.SheetFacts{
			SpeedFeet:         projected.Sheet.SpeedFeet,
			Actions:           memberActionsOf(projected.Actions),
			PassivePerception: passive,
			// A character is never a watcher (design R9), so it re-arms
			// nobody; zero is the encounter's no-hysteresis answer.
			WatchResetCells: 0,
			// What holds it so that it cannot move under its own power
			// (rpg-project#990), asked of the sheet with its held effects
			// loaded; empty when nothing does.
			CannotMove:   reads.cannotMove,
			CannotSpeak:  reads.cannotSpeak,
			CannotAct:    reads.cannotAct,
			CannotNotice: reads.cannotNotice,
			// The site statuses it holds (rpg-project#1561), read off the same
			// loaded sheet: what a creature's own `status` condition reads.
			Statuses: reads.statuses,
			// The rulebook conditions it holds, READ by the same word but not
			// told as statuses (rpg-project#1654).
			HeldConditions: reads.heldConditions,
			// Nobody's zone is a character's (design R9, R14), so it states
			// no arc; zero is the encounter's no-arc, all-round answer.
			WatchArc: 0,
			// HitPoints and MaxHitPoints stay zero for the same reason: the
			// encounter never drives a player's turn from a table, so it
			// reads no hit points of theirs.
			// Turn stays nil on purpose: a player's turn is paid through the
			// player's own verbs from its own sheet's economy, and the
			// encounter never drives a player's swing, Disengage or run, so
			// it has nothing to ask the facts about. Nil is a full turn.
		}, nil
	case held.monster != nil:
		game, err := standingSeam(s).statusGame()
		if err != nil {
			return encounter.SheetFacts{}, err
		}
		bonusDisengage, err := bonusDisengageOf(held.monster, registryName, game)
		if err != nil {
			return encounter.SheetFacts{}, err
		}
		reads, err := monsterHeldReads(s.ctx, string(id), held.monster, game)
		if err != nil {
			return encounter.SheetFacts{}, err
		}
		// THE SAVED SHEET READS ITS STATUSES OVER THE VERB'S GAME
		// ([playMonsterData]): its slots, its capacity and which of its
		// abilities it can pay for are its statuses' answer as well as its
		// conditions', so an asleep creature has no action to plan.
		played := playMonsterData(held.monster, game)
		abilities, err := abilityFactsOf(played)
		if err != nil {
			return encounter.SheetFacts{}, err
		}
		return encounter.SheetFacts{
			CannotMove:        reads.cannotMove,
			CannotSpeak:       reads.cannotSpeak,
			CannotAct:         reads.cannotAct,
			CannotNotice:      reads.cannotNotice,
			Statuses:          reads.statuses,
			HeldConditions:    reads.heldConditions,
			SpeedFeet:         held.monster.Speed.Walk,
			Actions:           memberActionsOf(held.monster.Actions),
			Targeting:         held.monster.Targeting.String(),
			BonusDisengage:    bonusDisengage,
			PassivePerception: reads.passive,
			// What is left of its turn, read off the stored sheet beside its
			// speed for the speed's reason: it is a stored fact (rpg-project#1131,
			// 2026-11-27). The encounter asks for a swing, a Disengage or a run
			// only when these say the sheet can pay, and the door charges the
			// same economy, so there is one count and it is the sheet's. The
			// verb's facts memo forgets a monster the moment its sheet is
			// written ([writeScope.replaceMonsterSheet]), so a second ask in
			// the same verb reads the spent sheet.
			Turn: &encounter.TurnFacts{
				ActionsLeft:      played.SlotsLeft(coreCombat.ActionStandard),
				BonusActionsLeft: played.SlotsLeft(coreCombat.ActionBonus),
			},
			// What its kit lets it use, and whether its sheet can pay for each
			// now (rpg-project#1131, 2026-11-28, ADR-0051): the rules' own
			// reading of the stored sheet, in the order the rules give. Read
			// beside Turn for Turn's reason: a stored fact, so the verb's facts
			// memo forgetting a monster the moment its sheet is written
			// ([writeScope.replaceMonsterSheet]) means a second ask in the
			// same verb reads the spent sheet, and the use is off the table.
			// A character states none: the encounter never drives a player, a
			// player's own ability is its own Activate verb.
			Abilities: abilities,
			// Its own hit points and the most it can hold, off the stored
			// sheet (rpg-project#1131, 2026-11-28): a `hit_points` condition
			// on a table row compares them, and the encounter is told them
			// here because it holds no sheet. Read for Turn's reason: the
			// verb's facts memo forgets a monster the moment its sheet is
			// written ([writeScope.replaceMonsterSheet]), so a creature hurt
			// or healed in the same verb is read at its new hit points. The
			// encounter refuses a negative count and hit points with no
			// maximum; a stored sheet holds neither, and if one did, that
			// refusal is returned as it is.
			HitPoints:    held.monster.HitPoints,
			MaxHitPoints: held.monster.MaxHitPoints,
			// How far a sneaker must stand outside this watcher's zone
			// before the pair re-arms (design R10, O6). SEEDED HERE until
			// content states it on the stat block; the encounter picks no
			// distance of its own.
			WatchResetCells: monsterWatchResetCells,
			// How wide this watcher's zone opens around its facing (design
			// R14, O6). SEEDED HERE until the stat block states
			// `senses.watch_arc`; then that field answers and the seed is
			// only the fallback for a block that states none.
			WatchArc: monsterWatchArc,
		}, nil
	default:
		return encounter.SheetFacts{}, nil
	}
}

// characterSheetReads is what the encounter is told from a player's loaded
// sheet: how hard they listen without trying, and what holds them so that
// they cannot move under their own power (rpg-project#990,
// [character.Character.CannotMove]: the names of the held effects that take
// moving away, empty when none does).
//
// The listening is the sheet's own answer ([character.Character.PassivePerception]: 10 plus
// its Perception modifier, proficiency and expertise included), asked of the
// stored record at this consult (rpg-project#569 R5).
//
// THE SHEET ANSWERS; THIS SEAM DOES NO ARITHMETIC. character.Load is
// bus-free — the same reconstitution [Manager.loadAttackSheet] makes — so it
// attaches nothing and subscribes nothing; it only turns the record into the
// sheet that knows its own skills.
//
// A record that will not load is refused as [ErrBadCharacter], never
// answered zero: zero is a real answer (deaf above DC 0), and a sheet that
// cannot be read has given none.
func characterSheetReads(ctx context.Context, id string, record *character.Data) (int, []string, error) {
	passive, reads, err := characterHeldReads(ctx, id, record, nil)

	return passive, reads.cannotMove, err
}

type heldReads struct {
	cannotMove, cannotSpeak, cannotAct, cannotNotice []string
	statuses, heldConditions                         []string
}

type monsterReads struct {
	heldReads
	passive int
}

// characterHeldReads reads perception and the held facts from one load: from
// the statuses the sheet holds when [readsStatuses] says so for game (passive
// Perception as [status.SheetRead.PassivePerception] leaves the sheet's own),
// and from its conditions otherwise.
func characterHeldReads(ctx context.Context, id string, record *character.Data, game *status.Game) (int, heldReads, error) {
	sheet, err := playCharacter(ctx, record, game)
	if err != nil {
		return 0, heldReads{}, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, err)
	}
	if readsStatuses(game, len(record.Conditions) > 0) {
		read, err := readStatuses(game, record.Statuses, sheet.SheetFacts())
		if err != nil {
			return 0, heldReads{}, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, err)
		}
		return read.read.PassivePerception(sheet.PassivePerception()), read.heldReads(), nil
	}
	move, err := sheet.CannotMove()
	if err != nil {
		return 0, heldReads{}, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, err)
	}
	speak, err := sheet.CannotSpeak()
	if err != nil {
		return 0, heldReads{}, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, err)
	}
	act, err := sheet.CannotAct()
	if err != nil {
		return 0, heldReads{}, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, err)
	}
	notice, err := sheet.CannotNotice()
	if err != nil {
		return 0, heldReads{}, fmt.Errorf("character %q: %w: %v", id, ErrBadCharacter, err)
	}
	held := sheet.GetConditions()
	return sheet.PassivePerception(), heldReads{cannotMove: move.Sources, cannotSpeak: speak.Sources, cannotAct: act.Sources,
		cannotNotice: notice.Sources, statuses: heldStatusIDs(held), heldConditions: heldConditionIDs(held)}, nil
}

// monsterCannotMove is what holds a monster so that it cannot move under its
// own power (rpg-project#990, [monster.Monster.CannotMove]), asked of its
// stored record.
//
// LOADED WITH ITS CONDITIONS, NEVER BARE. monster.Load only carries a
// record's condition blobs, unapplied, and a monster read that way holds
// nothing — it would answer "may move" for a held one. So the record is
// reconstituted by [monstertraits.LoadMonster], which prepares every carried
// condition onto the sheet (bus-free; nothing is subscribed) before it is
// asked: a monster saved and loaded while held answers held. A record that
// carries no condition holds nothing, and is answered without a load.
func monsterCannotMove(ctx context.Context, id string, record *monster.Data) ([]string, error) {
	reads, err := monsterHeldReads(ctx, id, record, nil)

	return reads.cannotMove, err
}

// monsterHeldReads reads passive Perception and held facts from one load.
// With no conditions, passive Perception is the stat block's stored number;
// loading a sheet just to read that number would be the longer road. With
// conditions, the sheet is already being loaded and its answer can differ.
//
// When [readsStatuses] says so for game, the held facts are the statuses the
// stat block holds instead, read over the loaded sheet's facts, and passive
// Perception is the loaded sheet's as those statuses leave it
// ([status.SheetRead.PassivePerception]: zero when one takes noticing away).
func monsterHeldReads(ctx context.Context, id string, record *monster.Data, game *status.Game) (monsterReads, error) {
	if readsStatuses(game, len(record.Conditions) > 0) {
		sheet, err := playMonster(ctx, record, game)
		if err != nil {
			return monsterReads{}, fmt.Errorf("monster %q: %w", id, err)
		}
		read, err := readStatuses(game, record.Statuses, sheet.SheetFacts())
		if err != nil {
			return monsterReads{}, fmt.Errorf("monster %q: %w: %v", id, ErrBadNPC, err)
		}
		return monsterReads{passive: read.read.PassivePerception(sheet.PassivePerception()), heldReads: read.heldReads()}, nil
	}
	if len(record.Conditions) == 0 {
		return monsterReads{passive: record.Senses.PassivePerception}, nil
	}
	sheet, err := playMonster(ctx, record, game)
	if err != nil {
		return monsterReads{}, fmt.Errorf("monster %q: %w", id, err)
	}
	move, err := sheet.CannotMove()
	if err != nil {
		return monsterReads{}, fmt.Errorf("monster %q: %w", id, err)
	}
	speak, err := sheet.CannotSpeak()
	if err != nil {
		return monsterReads{}, fmt.Errorf("monster %q: %w", id, err)
	}
	act, err := sheet.CannotAct()
	if err != nil {
		return monsterReads{}, fmt.Errorf("monster %q: %w", id, err)
	}
	notice, err := sheet.CannotNotice()
	if err != nil {
		return monsterReads{}, fmt.Errorf("monster %q: %w", id, err)
	}
	held := sheet.GetConditions()
	return monsterReads{
		passive: sheet.PassivePerception(),
		heldReads: heldReads{cannotMove: move.Sources, cannotSpeak: speak.Sources, cannotAct: act.Sources,
			cannotNotice: notice.Sources, statuses: heldStatusIDs(held), heldConditions: heldConditionIDs(held)},
	}, nil
}

// bonusDisengageOf names the trait that lets a monster Disengage as a bonus
// action, or the zero identity when its stat block carries none
// (rpg-toolkit#2032). The stored ref is the fact — read with
// [conditions.HoldsRef] off the sheet, loading nothing — and the name is the
// conditions registry's own rendering of it, so the story says what the
// descriptor says.
//
// A PLAYER IS NEVER ASKED: its bonus actions are its sheet's own economy,
// spent through Activate, so [sheetSeam.factsOf] leaves its identity zero.
//
// WHETHER THE BONUS ACTION IS LEFT IS NOT THIS FUNCTION'S, AND NOT THE
// ENCOUNTER'S (rpg-project#1131, 2026-11-27): the trait only says the monster
// MAY Disengage as a bonus action. The encounter keeps no count of bonus
// actions any more; it reads [encounter.SheetFacts.Turn], which
// [sheetSeam.readFacts] fills from the stored sheet beside this answer, and
// the door charges the same sheet.
//
// nameOf is the registry's name lookup — [registryName] in production —
// taken as a parameter so the refusal below is testable against a registry
// that lacks the trait.
//
// Refuses a stat block whose stored conditions cannot be read
// ([ErrBadNPC]), and a trait with no registry descriptor
// ([ErrUnknownContent]) rather than telling a nameless beat.
//
// When [readsStatuses] says so for game, the trait is the nimble_escape
// status among the ones the stat block holds ([status.Find], by id, loading
// nothing), named by its ref and its rulebook title ([status.StatusNames]).
func bonusDisengageOf(
	block *monster.Data, nameOf func(core.Ref) (string, bool), game *status.Game,
) (encounter.ActivationIdentity, error) {
	trait := refs.MonsterTraits.NimbleEscape()
	if readsStatuses(game, len(block.Conditions) > 0) {
		if _, held := status.Find(block.Statuses, trait.ID); !held {
			return encounter.ActivationIdentity{}, nil
		}
		name, known := status.StatusNames()[trait.ID]
		if !known {
			return encounter.ActivationIdentity{}, fmt.Errorf("monster %q: status %q is no status of the rules: %w",
				block.ID, trait.ID, ErrUnknownContent)
		}
		return encounter.ActivationIdentity{Ref: status.RefOf(trait.ID).String(), Name: name}, nil
	}
	held, err := conditions.HoldsRef(block.Conditions, trait)
	if err != nil {
		return encounter.ActivationIdentity{}, fmt.Errorf("monster %q: %w: %v", block.ID, ErrBadNPC, err)
	}
	if !held {
		return encounter.ActivationIdentity{}, nil
	}
	name, known := nameOf(*trait)
	if !known {
		return encounter.ActivationIdentity{}, fmt.Errorf("monster %q: trait %s has no display descriptor: %w",
			block.ID, trait.String(), ErrUnknownContent)
	}
	return encounter.ActivationIdentity{Ref: trait.String(), Name: name}, nil
}

// registryName is the conditions registry's display name for ref, and
// whether the registry knows it ([conditions.DisplayFor]).
func registryName(ref core.Ref) (string, bool) {
	display, known := conditions.DisplayFor(ref)
	return display.Name, known
}

// heldSheet is the one record a member's sheet facts are read from: exactly
// one of character or monster is set, or neither for a world NPC whose
// content was found.
type heldSheet struct {
	character *character.Data
	monster   *monster.Data
}

// sheetOf finds the sheet behind one member, by the verb's authoritative
// roster kind — never by guessing from whichever store happens to answer.
//
// It refuses, by name, a member it holds no sheet for: a player whose record
// the host's store does not have ([ErrNoCharacter]), and a monster or world
// NPC the session never recorded ([ErrNoSheet]). This is where it differs
// from [standingSeam.recordsFor], which tolerates a sheetless member because
// "is it down" has a true answer for a body nobody can read; "how fast is it"
// does not.
func (s sheetSeam) sheetOf(id encounter.MemberID) (heldSheet, error) {
	name := string(id)
	kind, ok := s.kinds[name]
	if !ok {
		return heldSheet{}, fmt.Errorf("member %q has no roster kind: %w", name, ErrInvalidSession)
	}

	switch kind {
	case encounter.KindWorld:
		if s.data == nil {
			return heldSheet{}, fmt.Errorf("world npc %q: %w", name, ErrNoSheet)
		}
		if _, err := findWorldNPCIndex(s.data, name); err != nil {
			return heldSheet{}, err
		}
		return heldSheet{}, nil
	case encounter.KindMonster:
		sheet, found := npcSheet(s.data, name)
		if !found {
			return heldSheet{}, fmt.Errorf("monster %q: %w", name, ErrNoSheet)
		}
		return heldSheet{monster: sheet}, nil
	case encounter.KindPlayer:
	default:
		return heldSheet{}, fmt.Errorf("member %q has unknown roster kind %q: %w", name, kind, ErrInvalidSession)
	}

	data, err := s.sheets.load(s.ctx, "character", name)
	if err != nil {
		return heldSheet{}, err
	}

	return heldSheet{character: data}, nil
}

// abilityFactsOf is what a stored sheet's kit lets its creature use, as the
// encounter is told it: the rules' own reading ([monster.AbilitiesOf]), the
// word, the story's name and whether it can be asked right now: the sheet can
// pay the whole price and nothing the creature holds refuses it (a creature
// already raging is not asked to rage). A creature with no kit has none. The rules' error returns as it is.
func abilityFactsOf(sheet *monster.Data) ([]encounter.AbilityFacts, error) {
	read, err := monster.AbilitiesOf(&monster.AbilitiesOfInput{Sheet: sheet})
	if err != nil {
		return nil, err
	}
	if len(read.Abilities) == 0 {
		return nil, nil
	}
	facts := make([]encounter.AbilityFacts, 0, len(read.Abilities))
	for _, a := range read.Abilities {
		facts = append(facts, encounter.AbilityFacts{Word: a.Word, Name: a.Name, Payable: a.Payable && a.Refused == ""})
	}
	return facts, nil
}

// readsStatuses is THE ONE DECISION every sheet read in this package makes
// about which system it reads: the statuses a sheet holds when the verb has a
// game (statuses are live, [Config.StatusesLive]) and the sheet holds no
// condition, and its conditions otherwise. It is the courier's interim rule
// read per sheet (a sheet still holding a condition is read as today), so no
// read reads both systems. It goes away at the flip, when every read is the
// statuses one.
func readsStatuses(game *status.Game, holdsCondition bool) bool {
	switch {
	case game == nil:
		FlipTrialTally[0].Add(1)
	case holdsCondition:
		FlipTrialTally[1].Add(1)
	default:
		FlipTrialTally[2].Add(1)
	}
	return game != nil && !holdsCondition
}

// FlipTrialTally counts readsStatuses answers: no game, holds a condition,
// statuses. FLIP TRIAL ONLY, never merged.
var FlipTrialTally [3]atomic.Int64

// characterStatuses is a loaded character's held statuses read the
// rulebook's way, or nil when [readsStatuses] says the character is read from
// its conditions. Errors: those of [readStatuses].
func characterStatuses(sheet *character.Character, game *status.Game) (*statusSheet, error) {
	if !readsStatuses(game, len(sheet.GetConditions()) > 0) {
		return nil, nil //nolint:nilnil // nil is the answer "read the conditions"
	}
	return readStatuses(game, sheet.Statuses(), sheet.SheetFacts())
}

// statusSheet is one sheet's held statuses read the rulebook's way: as
// saved, as loaded from the game ([status.Game.LoadHeld]) and as the sheet's
// questions answer them ([status.ReadSheet]).
type statusSheet struct {
	saved []status.Data
	held  status.Held
	read  status.SheetRead
}

// readStatuses loads saved from game and asks the sheet's questions with the
// sheet's own facts (what the sheet does not know is left unsaid by the
// sheet's SheetFacts, never guessed here). Errors: a saved status the game
// will not load, and a status the sheet cannot answer for, as ReadSheet
// refuses them.
func readStatuses(game *status.Game, saved []status.Data, facts status.SheetFacts) (*statusSheet, error) {
	held, err := game.LoadHeld(saved)
	if err != nil {
		return nil, err
	}
	read, err := status.ReadSheet(held, facts)
	if err != nil {
		return nil, err
	}
	return &statusSheet{saved: saved, held: held, read: read}, nil
}

// titles is each of ids as a player is shown it ([status.TitleOf]), in order.
func (r *statusSheet) titles(ids []string) []string {
	if len(ids) == 0 {
		return nil
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = status.TitleOf(r.held, id)
	}
	return out
}

// heldReads is the sheet's held facts as the encounter is told them: what
// takes moving, speaking, acting and noticing away, by title, in the order
// held; the site's statuses it holds and the rulebook's, each by id, once,
// in id order, a bookkeeping record ([status.IsBookkeeping]) left out (the split [heldStatusIDs] and [heldConditionIDs] make of
// conditions, here by who owns the id).
func (r *statusSheet) heldReads() heldReads {
	out := heldReads{
		cannotMove:   r.titles(r.read.Cannot[status.CanMove]),
		cannotSpeak:  r.titles(r.read.Cannot[status.CanSpeak]),
		cannotAct:    r.titles(r.read.Cannot[status.CanAct]),
		cannotNotice: r.titles(r.read.Cannot[status.CanNotice]),
	}
	seen := map[string]bool{}
	for _, d := range r.saved {
		if seen[d.ID] {
			continue
		}
		seen[d.ID] = true
		if status.IsBookkeeping(d.ID) {
			continue // A keeper's or a group's record, not a status she is under.
		}
		if isRulebookStatus(d.ID) {
			out.heldConditions = append(out.heldConditions, d.ID)
		} else {
			out.statuses = append(out.statuses, d.ID)
		}
	}
	sort.Strings(out.statuses)
	sort.Strings(out.heldConditions)
	return out
}

// participantStatuses is a resolution participant's held statuses read the
// rulebook's way, over its loaded sheet's facts, or nil when [readsStatuses]
// says it is read from its conditions (and for a participant with no sheet).
// Errors: a sheet that will not load, and those of [readStatuses].
func participantStatuses(ctx context.Context, p resolution.Participant, game *status.Game) (*statusSheet, error) {
	switch {
	case p.Character != nil:
		if !readsStatuses(game, len(p.Character.Conditions) > 0) {
			return nil, nil //nolint:nilnil // nil is the answer "read the conditions"
		}
		sheet, err := playCharacter(ctx, p.Character, game)
		if err != nil {
			return nil, fmt.Errorf("character %q: %w: %v", p.Character.ID, ErrBadCharacter, err)
		}
		return readStatuses(game, p.Character.Statuses, sheet.SheetFacts())
	case p.Monster != nil:
		if !readsStatuses(game, len(p.Monster.Conditions) > 0) {
			return nil, nil //nolint:nilnil // nil is the answer "read the conditions"
		}
		sheet, err := playMonster(ctx, p.Monster, game)
		if err != nil {
			return nil, fmt.Errorf("monster %q: %w", p.Monster.ID, err)
		}
		return readStatuses(game, p.Monster.Statuses, sheet.SheetFacts())
	default:
		return nil, nil //nolint:nilnil // no sheet, nothing held
	}
}

// sheetStatusRows are the rows a sheet shows for the statuses it holds
// ([status.View], which leaves bookkeeping out), each with its status ref,
// in the order held; nil when
// [readsStatuses] says the sheet is read from its conditions.
// Errors: a held status the game does not have, as [status.Game.LoadHeld]
// reports it.
func sheetStatusRows(game *status.Game, holdsCondition bool, saved []status.Data) ([]StatusRow, error) {
	if !readsStatuses(game, holdsCondition) {
		return nil, nil
	}
	held, err := game.LoadHeld(saved)
	if err != nil {
		return nil, err
	}
	views := status.View(held)
	rows := make([]StatusRow, 0, len(views))
	for _, view := range views {
		row := StatusRow{Title: view.Title, Detail: view.Detail, Giver: view.Giver, Inert: string(view.Inert), Have: view.Have, Does: view.Does}
		if view.Ref != nil {
			row.Ref = view.Ref.String()
		}
		if !view.From.IsZero() {
			row.From = view.From.String()
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// oneSystemOf is a monster's stored sheet as one system holds it, for a
// rulebook reader that would otherwise read both: the sheet itself when
// [readsStatuses] says it is read from its statuses (it holds no condition),
// and a copy holding no statuses when it is read from its conditions.
func oneSystemOf(sheet *monster.Data, game *status.Game) *monster.Data {
	if readsStatuses(game, len(sheet.Conditions) > 0) {
		return sheet
	}
	conditionsOnly := *sheet
	conditionsOnly.Statuses = nil
	return &conditionsOnly
}
