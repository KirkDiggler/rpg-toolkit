// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"sort"
	"strings"
)

// SheetFacts is what one member's sheet says about how it moves and what it
// can do on its own turn: its speed, its actions with their reach, and its
// target-selection strategy. The composition carries every value and
// interprets none (C1).
//
// ONE TYPE FOR BOTH KINDS OF SHEET. A session answers a character from the
// character sheet — walking speed from its race, the equipped weapon's swing
// (or the unarmed strike when the main hand is empty) — and a monster from its
// stat block — SpeedData.Walk, its authored actions, and the targeting word
// the author's placement wrote onto it at spawn. Nothing here asks which kind
// of sheet answered.
//
// THE ZERO VALUE IS A CLAIM, NOT A GAP: a SpeedFeet of 0 is a true speed of
// zero — a creature that cannot move on its own — and the walks it takes on
// the world clock pace nothing. Nothing on the sheet is optional to answer.
// A player is answered from its own sheet exactly as a monster is: its
// walking speed paces its walks (rpg-project#538), and an empty Actions or
// Targeting is what that sheet actually says, not what a host happened to
// have to hand. A host that cannot read a member's sheet refuses the ask
// (see [Sheets]); it never answers zero in its place.
//
// Sight is NOT here. How far a member sees is asked through [Sight], at the
// percept refresh, with light applied; it is a different question asked at a
// different moment.
type SheetFacts struct {
	// SpeedFeet is how far this member moves on its own turn, in FEET — a
	// character's walking speed or a monster's SpeedData.Walk. It paces a walk
	// on the world clock (one round every CellsFromFeet(SpeedFeet) cells) and
	// is a driven turn's movement budget. Zero is legal: this member paces
	// nothing and never moves on its own turn. Negative is refused
	// (ErrInvalidData).
	SpeedFeet int

	// Actions are what this member can attack with on its own turn, each with
	// its reach in feet ([ActionView.RangeFeet]) — a character's equipped
	// weapon's swing, or a monster's authored action definitions. Read for a
	// driven member's [MonsterView.Actions], its [SeenMember.InReach] and the
	// `enemy: reach` band of its [Facts]. A negative range is refused
	// (ErrInvalidData).
	Actions []ActionView

	// Targeting is a monster's target-selection strategy in the rulebook's own
	// words — "closest", "lowest-health", "lowest-ac" — handed to its driver as
	// [MonsterView.Targeting]. Empty for a member with no strategy, which is
	// every player today. Opaque here (C1).
	Targeting string

	// BonusDisengage names the trait that lets this member take the Disengage
	// action as a BONUS action, and is the zero value when nothing does
	// (rpg-toolkit#2032). A session fills it for a monster whose stat block
	// carries Nimble Escape, from that trait's own ref and display name; the
	// next trait that grants a bonus-action Disengage answers the same field,
	// with no change here.
	//
	// AN IDENTITY RATHER THAN A FLAG, for law C1: the encounter decides WHEN
	// to ask for the bonus action (before a driven walk any step of which
	// leaves a standing hostile's melee reach, while [SheetFacts.Turn] says one
	// is left — see [Disengager]), and the story it tells about that spend has
	// to name the trait. This module cannot know
	// a rulebook ref or its name, so the sheet that knows them hands both
	// over, and they travel verbatim onto the [BeatActivated] beat.
	//
	// BOTH OR NEITHER: a Ref without a Name, or a Name without a Ref, is
	// refused (ErrInvalidData) — a half-named trait cannot be told.
	BonusDisengage ActivationIdentity

	// PassivePerception is how hard this member listens without trying —
	// 10 plus its Wisdom (Perception) modifier, the rulebook's arithmetic,
	// handed over as the number (rpg-project#569 R5). A sound reaches this
	// member when PassivePerception >= the sound's DC plus 5 per region hop
	// ([Encounter.hearersOf]); nobody rolls.
	//
	// FAIL CLOSED: ZERO HEARS NOTHING, not even a boom at DC 0 in its own
	// room. A session that has not filled this field answers a member who is
	// deaf to every sound this build makes — visible on the first walk as a
	// guard that never turns — rather than one who hears everything. No
	// passive Perception the rules produce is zero, so zero only ever means
	// "not supplied". The session must supply it, from the monster's stat
	// block and the character's sheet alike.
	//
	// ASKED, NEVER STORED, like every other answer here: a listener whose
	// Wisdom changed hears with the new number at the next sound.
	//
	// IT IS ALSO A SNEAKER'S DC (rpg-project#606 R10): a sneaking mover's
	// Stealth is rolled against this watcher's passive Perception through
	// [CheckResolver.ResolveDiscoveryCheck]. Zero fails closed here too: a
	// watcher with no passive supplied judges no sneak — no roll, no verdict
	// — and sees a sneaker by ordinary sight, as it sees anyone (sneak.go).
	PassivePerception int

	// WatchResetCells is how far, in cells, a sneaker must stand outside this
	// watcher's zone before the pair re-arms and the next entry rolls again
	// (sneak.go, rpg-project#606 R10). SUPPLIED, never picked here: the
	// session seeds it until content states it (design O6). Zero re-arms on
	// the first refresh the sneaker stands outside the zone; negative is
	// refused (ErrInvalidData). Read only for a watcher a sneaker has a
	// standing verdict against.
	WatchResetCells int

	// WatchArc is how wide this watcher watches, in degrees, centred on its
	// facing (sneaking design R14): its zone keeps only the cells whose
	// bearing from where it stands lies within WatchArc/2 of [Member.Facing],
	// edge inclusive. A sneaker behind a watcher with an arc is outside its
	// zone, so nothing rolls and that watcher does not see them (sneak.go).
	//
	// SUPPLIED, NEVER PICKED HERE. Zero is no arc — the watcher watches all
	// round, 360, which is this module's only built-in answer; 1 to 360 is an
	// arc; anything else is refused (ErrInvalidData). The session answers a
	// monster's from its stat block, seeding one until content states it
	// (design O6), and a character's as zero.
	//
	// THE ZONE ONLY, NEVER SIGHT (R2, R14). Nothing but the watch zone reads
	// it: fog of war's seen-now cells, a mover who is not sneaking, and every
	// other sight question are answered by the one sight test, all round.
	//
	// NO PASSIVE, NO CONE (lead ruling R29 on rpg-project#621). A watcher
	// whose PassivePerception is zero judges no sneak and sees a sneaker by
	// ordinary sight, so its arc is not read: its zone stays its sight, and
	// the red floor never shows less than what sees the sneaker (R22).
	WatchArc int

	// CannotMove names what holds this member so that it cannot move under
	// its own power — the display names of the held effects that take moving
	// away, in the order the sheet holds them (rpg-project#990). EMPTY, the
	// zero value, MEANS IT MAY MOVE, so a host that has never heard of a hold
	// keeps every member walking.
	//
	// UNDER ITS OWN POWER, willing or compelled. A non-empty list refuses
	// every move the member makes on its own legs: a player's [Encounter.Step]
	// (a dash included), a cast whose landing moves its own caster, and a
	// driven member's [Move] or [Routed] walk of any kind — its own choice or
	// a compulsion's order (that walk does not happen; the member stays, told
	// by a stayed beat, and its turn ends), and a compelled [Encounter.Direct]
	// (the same: it stays, told, and the compeller's action stands). It
	// refuses NOTHING done to the member: a push or a pull (a displaced
	// [Encounter.Direct]), [Encounter.Relocate], being set down somewhere. Attacking, being attacked, speaking, sneaking and
	// a fight forming are untouched.
	//
	// The names are carried verbatim into the refusal's sentence
	// ([CannotMoveError]); this module does not read them (C1). A blank name
	// is refused (ErrInvalidData): a hold nobody can name cannot be told.
	CannotMove []string

	// CannotSpeak names what holds this member so that it cannot speak: the
	// display names in the sheet's order. Empty means the member may speak.
	// The encounter asks the sheet anew and carries the names verbatim into
	// the refusal without interpreting them (C1). A blank name is invalid
	// ([ErrInvalidData]).
	//
	// A hold refuses the member's line to a creature and a line addressed to
	// the member at the line door. It does not affect the encounter's offers,
	// prop use, a creature's own speech (including hails), or witnessing.
	CannotSpeak []string

	// CannotAct names what holds this member so that it cannot act: the
	// display names in the sheet's order. Empty means the member may act.
	// The encounter asks the sheet anew and carries the names verbatim into
	// the refusal without interpreting them (C1). A blank name is invalid
	// ([ErrInvalidData]).
	//
	// On either clock a hold refuses a named member's [Encounter.Unlock],
	// [Encounter.Loot], world [Encounter.Interact], and a line or prop option
	// that rolls a check. It does not change the cost or offer of any option.
	// Waiting, plain lines and prop options, stepping, opening or closing a
	// door, holding and sneaking do not ask this fact. Acts already priced
	// by the rulebook still ask its own paying door.
	CannotAct []string

	// CannotNotice names what holds this member so that it cannot notice:
	// display names in the sheet's order. Empty leaves ordinary perception
	// to the member's sight, passive Perception and the reach of the words.
	// The encounter reads the sheet anew and does not interpret the names.
	// A blank name is invalid ([ErrInvalidData]).
	//
	// In a live utterance a held listener perceives nothing: no sight of
	// the speaker or addressee, no words and no noticed voice. A speaker
	// still perceives its own line. This fact does not shorten sight or
	// stop noise; [Sight] and [SheetFacts.PassivePerception] remain the
	// host's separate answers for those senses.
	CannotNotice []string

	// Statuses are the ids of the site statuses this member holds, each as
	// written in its site's `statuses:`, empty when it holds none
	// (rpg-project#1561). The host fills it from the member's own record, each
	// time it is asked: a pull, never remembered here, so a status given or
	// ended between two picks is read at the second.
	//
	// What a table's `status` condition reads, through [Facts.Statuses]. This
	// module does not read inside an id (C1): which statuses exist and what
	// holding one means are the host's and the author's. A host that tells
	// nothing, and a member with no sheet, hold none, and a `status` condition
	// is then false, never an error. A blank id is refused (ErrInvalidData):
	// a status nobody can name cannot be asked for.
	Statuses []string

	// HeldConditions are the ids of the rulebook's conditions this member holds
	// (rpg-project#1654, ruling 37): `blessed`, `prone`. Read, never told: a
	// guard's `status:<id>` and a table's `status` condition read them
	// beside [SheetFacts.Statuses], but they are not statuses the member is
	// told it holds, so that list is unchanged. The host fills it from the
	// member's own record, as it does Statuses; one id once. This module does
	// not read inside an id (C1). A blank id is refused (ErrInvalidData).
	HeldConditions []string

	// Turn is what is left of this member's OWN turn on its sheet: the actions
	// and bonus actions it can still pay for (rpg-project#1131). A driven
	// creature's turn is its sheet's, as a player's is, so this module keeps
	// no count of its own and asks here every time it builds the creature's
	// view and before it judges a swing, a run or a Disengage.
	//
	// NIL IS A FULL TURN: ONE ACTION AND ONE BONUS ACTION. It is the statement
	// the rules make one layer down, where a sheet that has spent nothing
	// saves no account. A host that keeps no account for a member says nothing,
	// and that member has a full turn every time it is asked. Only a host that
	// keeps a turn fills it, and then it says what is left, never what a full
	// turn is.
	//
	// ON THE WORLD CLOCK IT IS NOT READ: a round of the world carries no action
	// economy at all, so a driven creature there has no attack and no bonus
	// action whatever this says.
	//
	// A negative number is refused (ErrInvalidData).
	Turn *TurnFacts

	// Abilities is what this member can USE on its own turn, beyond its
	// attacks: each named ability its sheet holds, by the word an author
	// writes in a row (`activate: second wind`), with whether the sheet can
	// pay its whole price this moment (rpg-toolkit ADR-0051). Empty for a
	// member with none, which is every member of a host that says nothing.
	//
	// THREE FACTS AND NO RULE (law C1): this module does not learn what an
	// ability costs or does. It learns the word, a name to tell it by, and
	// whether it can be paid for now.
	//
	// A Word or a Name that is empty, and the same Word twice, are refused
	// (ErrInvalidData).
	Abilities []AbilityFacts

	// HitPoints and MaxHitPoints are this member's hit points now and at
	// most, as its sheet has them. A row's `hit_points` condition reads both
	// (rpg-project#1131). Told for a driven member; a host that tells neither
	// (zero and zero) has a creature no such row ever fires for.
	//
	// A negative number is refused, and so are hit points with no maximum
	// (ErrInvalidData). Hit points ABOVE the maximum are not refused:
	// temporary hit points and oddities are the rulebook's, and the condition
	// just does not hold. This module is told the two numbers and compares
	// nothing itself.
	HitPoints    int
	MaxHitPoints int
}

// AbilityFacts is one ability a member's sheet holds, as its host tells it.
type AbilityFacts struct {
	// Word is the ability as an author writes it in a row and on a stat
	// block's `lets`: `second wind`.
	Word string
	// Name is how the story names it: "Second Wind".
	Name string
	// Payable is whether the sheet can pay the ability's whole price right
	// now: every slot and every count it costs.
	Payable bool
}

// TurnFacts is what is left of a member's own turn on its sheet.
type TurnFacts struct {
	// ActionsLeft is how many actions the member can still pay for.
	ActionsLeft int
	// BonusActionsLeft is how many bonus actions it can still pay for.
	BonusActionsLeft int
}

// turnNumbers is THE ONE PLACE the two numbers a driver's view shows are
// assigned: how many actions and bonus actions a member has left, read from its
// sheet. On the world clock both are zero ("a round of the world carries no
// action economy at all"); on a turn they are the sheet's own, or one and one
// when the sheet keeps no account ([SheetFacts.Turn] nil).
func turnNumbers(facts SheetFacts, kind ClockKind) (actions, bonus int) {
	if kind == ClockWorld {
		return 0, 0
	}
	if facts.Turn == nil {
		return 1, 1
	}

	return facts.Turn.ActionsLeft, facts.Turn.BonusActionsLeft
}

// Sheets reports each given member's [SheetFacts]. The composition asks; the
// rulebook answers from the sheets it holds.
//
// Injected rather than held, exactly as [Equipment] and [Sight] are: this
// module's go.mod cannot import the rulebook (law C1), so how fast a creature
// is and what it can hit with are facts it can only be TOLD.
//
// # It is a pull, and it is never remembered
//
// The composition stores no speed, action or targeting, in memory or in its
// blob (rpg-project#538). It asks at the moment it uses one: pacing a walk on
// the world clock, budgeting a driven turn, building a driver's view, and
// testing whether an enemy is in reach. Being a pull is what makes it
// complete: a weapon swapped, a level gained, a speed changed by a rule nobody
// has written yet — each is read at the next use without that route knowing
// this interface exists. A copy taken at Join would be a wrong answer nobody
// refreshes. A budget already handed to a turn in progress is that turn's
// value and is not re-asked mid-turn.
//
// # What an implementation owes
//
// Answer about every member asked, and nobody else. A member missing from the
// answer is refused (ErrNoSheets): its speed and reach would have to be
// invented, which rpg-toolkit#1033 forbids. A stranger in the answer is
// refused (ErrNotMember). A host that holds no sheet for a member it placed
// should fail here, by name, rather than answer zero — zero is a real answer
// (see [SheetFacts]) and a missing sheet is not.
//
// The roster is asked SORTED and WHOLE, for [Encounter.equipmentNow]'s
// reasons: the question a rulebook receives does not depend on which verb is
// running or which member it happens to care about. Errors abort whatever
// verb was running, atomically (R5).
type Sheets interface {
	// Sheets reports each given member's facts. Every member asked about
	// must appear in the answer and nobody else may.
	Sheets(members []MemberID) (map[MemberID]SheetFacts, error)
}

// sheetsNow asks the capability for every member's sheet facts, right now,
// and returns the answer keyed by member — [Encounter.equipmentNow]'s shape,
// with its two refusals: a stranger in the answer (ErrNotMember) and a member
// the answer skipped (ErrNoSheets). It also refuses a negative speed or
// action range (ErrInvalidData): [CellsFromFeet] divides those, and a
// negative one is not a shorter distance but a defect that would produce a
// nonsense budget or reach — and a negative passive Perception, which no
// arithmetic of 10 plus a modifier produces, and a watch arc no circle holds.
func (e *Encounter) sheetsNow() (map[MemberID]SheetFacts, error) {
	if len(e.members) == 0 {
		// The projection of nobody is empty, not absent (#2220: zero values
		// tell the truth — no news to carry).
		return map[MemberID]SheetFacts{}, nil
	}

	roster := make([]MemberID, 0, len(e.members))
	for id := range e.members {
		roster = append(roster, id)
	}
	sort.Slice(roster, func(i, j int) bool { return roster[i] < roster[j] })

	reported, err := e.sheets.Sheets(roster)
	if err != nil {
		return nil, fmt.Errorf("sheets: %w", err)
	}

	for id := range reported {
		if _, ok := e.members[id]; !ok {
			return nil, fmt.Errorf("sheets: reported a sheet for %q, who is not a member: %w", id, ErrNotMember)
		}
	}

	for _, id := range roster {
		facts, ok := reported[id]
		if !ok {
			return nil, fmt.Errorf("sheets: did not answer for %q: %w", id, ErrNoSheets)
		}
		if err := validateSheetFacts(facts); err != nil {
			return nil, fmt.Errorf("sheets: %q: %w: %w", id, err, ErrInvalidData)
		}
	}

	return reported, nil
}

// sheetOf is [Encounter.sheetsNow] read for one member — the whole roster is
// still asked, so a mis-wired capability fails the same way whichever member
// the verb cared about. An id outside the roster is refused (ErrNotMember)
// rather than answered with a zero sheet nobody gave.
func (e *Encounter) sheetOf(id MemberID) (SheetFacts, error) {
	all, err := e.sheetsNow()
	if err != nil {
		return SheetFacts{}, err
	}
	facts, ok := all[id]
	if !ok {
		return SheetFacts{}, fmt.Errorf("sheets: %q is not a member: %w", id, ErrNotMember)
	}

	return facts, nil
}

// validateSheetFacts refuses a negative speed, a negative passive Perception, a
// negative watch reset distance, a watch arc outside 0–360, a negative action
// range, a half-named [SheetFacts.BonusDisengage], a blank [SheetFacts.CannotMove],
// [SheetFacts.CannotSpeak], [SheetFacts.CannotAct] or [SheetFacts.CannotNotice]
// name or [SheetFacts.Statuses] id, a negative count of what is left of a turn,
// and an ability with no word or no name or a word listed twice.
func validateSheetFacts(facts SheetFacts) error {
	if t := facts.Turn; t != nil && (t.ActionsLeft < 0 || t.BonusActionsLeft < 0) {
		return fmt.Errorf("turn left %d actions and %d bonus actions: a count is negative",
			t.ActionsLeft, t.BonusActionsLeft)
	}
	seen := make(map[string]bool, len(facts.Abilities))
	for _, a := range facts.Abilities {
		switch {
		case a.Word == "":
			return fmt.Errorf("abilities list one with no word")
		case a.Name == "":
			return fmt.Errorf("ability %q has no name", a.Word)
		case seen[a.Word]:
			return fmt.Errorf("ability %q is listed twice", a.Word)
		}
		seen[a.Word] = true
	}
	if facts.HitPoints < 0 {
		return fmt.Errorf("hit points %d are negative", facts.HitPoints)
	}
	if facts.MaxHitPoints < 0 {
		return fmt.Errorf("maximum hit points %d are negative", facts.MaxHitPoints)
	}
	if facts.HitPoints > 0 && facts.MaxHitPoints == 0 {
		return fmt.Errorf("%d hit points with no maximum", facts.HitPoints)
	}
	if facts.SpeedFeet < 0 {
		return fmt.Errorf("speed %d feet is negative", facts.SpeedFeet)
	}
	if facts.PassivePerception < 0 {
		return fmt.Errorf("passive Perception %d is negative", facts.PassivePerception)
	}
	if facts.WatchResetCells < 0 {
		return fmt.Errorf("watch reset %d cells is negative", facts.WatchResetCells)
	}
	if facts.WatchArc < 0 || facts.WatchArc > 360 {
		return fmt.Errorf("watch arc %d degrees is not 0 (none) or an arc of 1 to 360", facts.WatchArc)
	}
	for _, a := range facts.Actions {
		if a.RangeFeet < 0 {
			return fmt.Errorf("action %q range %d feet is negative", a.Ref, a.RangeFeet)
		}
	}
	for _, name := range facts.CannotMove {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("cannot move names a hold with no name")
		}
	}
	for _, name := range facts.CannotSpeak {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("cannot speak names a hold with no name")
		}
	}
	for _, name := range facts.CannotAct {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("cannot act names a hold with no name")
		}
	}
	for _, name := range facts.CannotNotice {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("cannot notice names a hold with no name")
		}
	}
	for _, id := range facts.Statuses {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("statuses names a status with no id")
		}
	}
	for _, id := range facts.HeldConditions {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("held conditions names a condition with no id")
		}
	}
	if (facts.BonusDisengage.Ref == "") != (facts.BonusDisengage.Name == "") {
		return fmt.Errorf("bonus disengage %q/%q names only half a trait",
			facts.BonusDisengage.Ref, facts.BonusDisengage.Name)
	}

	return nil
}
