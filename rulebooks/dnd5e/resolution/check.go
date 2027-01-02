// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CheckInput is one character against one authored check, on the way in.
//
// The checker is a RECORD, not a live sheet, for [ProjectCharacterInput]'s
// reason: the seam fetches records and only records, and truth is built down
// here. The record is either a character's or a monster's, and exactly one is
// set. A character's modifier is its sheet's; a monster's is its stat block's
// ([monster.Monster.GetSkillModifier]): the ability modifier, plus the bonus
// the block trains the skill at. Either checker's conditions fold on the same
// check chain, so nothing a monster rolls is rolled unaided. A monster is
// never posed an offer: a pause asks a player a question, and a monster has
// no player.
type CheckInput struct {
	// Character is the checker's sheet as the host stored it, when the
	// checker is a character.
	Character *character.Data

	// Monster is the checker when it is a monster. Exactly one of Character
	// and Monster is set; both, or neither, is refused (ErrBadParticipant).
	Monster *monster.Data

	// Others are the other participants of the scene, every one of them (R3):
	// whoever keeps up an effect the check can end, such as the caster whose
	// cast holds the checker's Guidance die. Attached beside the checker so
	// that spending the die tells the cast. Empty is a check with nobody
	// else, which behaves as it always did. Each of them whose status
	// listens hears the check's other_rolled as a bystander; a check
	// installs no room, so a status there reading how far off the roller is
	// (Cutting Words) is refused and told on [CheckOutput.Refused], unless
	// a fact it reads that the lent encounter knows ([CheckInput.Live]: the
	// roller is its ally) already excludes it, when it is no offer at all.
	Others []Participant

	// Approaches are the check's authored routes, each with its own DC —
	// [encounter.CheckApproach]'s contract, carried in that vocabulary
	// because that is the vocabulary the authored world already speaks and a
	// second spelling of the same fact is the dual representation this repo
	// bans. This entry applies the character's best listed one (the standing
	// ruling: slice 1 pushes no approach choice to the player).
	//
	// TWO PAYLOAD SHAPES ARRIVE HERE and both are lawful: a find check lists
	// SKILL refs (perception, investigation), a lock check lists BARE ABILITY
	// refs (str, dex) with tool refs riding alongside. Which is which is not
	// a case split this entry makes — every route resolves through the same
	// dispatch, skill first, then ability (see [approachModifier]).
	//
	// An approach's Tool is carried unread: tool proficiency is shelved with
	// the tomb's authoring (rpg-project#269 §6.4), and a modifier invented
	// for it here would be a rule nobody wrote.
	Approaches []encounter.CheckApproach

	// Granted are advantage sources the situation brings (a seat watched for
	// the rest of a sitting), handed to the rules entry unchanged. The
	// checker's own conditions and features still fold beside them, so an
	// opposing source cancels by the usual rule. Each needs a ref, a name and
	// the entity it belongs to. Empty is a check with no situation, which
	// behaves as it always did.
	Granted []dnd5eEvents.CheckModifierSource

	// Imposed are disadvantage sources the situation brings (watching and
	// cheating in the same hand), handed over and folded the same way as
	// Granted.
	Imposed []dnd5eEvents.CheckModifierSource

	// Roller rolls the check. REQUIRED — supplied, never defaulted, for
	// [ErrNoRoller]'s standing reason: a silent default puts untestable
	// randomness into a result that looks fine.
	Roller dice.Roller

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
	Game *status.Game

	// Chooser answers a status's offer made during this check on the
	// statuses path (Guidance's die). An offer it does not answer, or any when
	// it is nil, pauses the check ([CheckOutput.Posed], [PauseStatusOffer]).
	Chooser StatusChooser

	// Places are the standing places' held statuses, as the host saves them
	// ([Input.Places]): a place's status hears and ends here as a
	// participant's does (a link that ends takes the place's status with it).
	Places []Place
	// NotHandedIn are holders the host affirms it cannot hand in
	// ([Input.NotHandedIn]): the same behaviour, told in ReachDropped.
	NotHandedIn []HolderNotHandedIn

	// Live is the encounter the roll is made in, as the host already holds
	// it loaded, lent to be read; nil lends nothing, as before. It answers
	// what the encounter knows of the roller to each bystander: who is
	// whose ally, sight and voice. It answers no distance: a worldless roll
	// installs no room, so a fact read from positions (within 60 feet) is
	// still missing and refuses its firing, told ([CheckOutput.Refused]). Lent, a
	// bystander's status a KNOWN fact excludes (Cutting Words on an ally's
	// roll: roller_ally is yes) is no offer and nothing is told of it,
	// where lent nothing every ally's roll was told as a refusal
	// (rpg-toolkit#3211, review 6587444357, item 4).
	Live LiveWorld

	// Notice, when set, makes this check a notice by sight: what the
	// places say about the observer seeing what is noticed is asked of the
	// rulebook ([status.Veils.Notice]) and applied ([CheckNotice]). Nil
	// leaves the check exactly as it is.
	Notice *CheckNotice
}

// CheckNotice is a check that is someone noticing something: who notices,
// whether it is their passive Perception or a roll, where what is noticed
// stands, and how far off. The host sets it only for a notice by sight (a
// sneak's watcher, a member's own search for what is hidden).
//
// A rolled notice (the checker is the observer, rolling an approach) is
// rolled at disadvantage when the rulebook says so, the reason told among
// the roll's disadvantage sources. A passive one (the checker sneaks past
// the observer, whose passive Perception is the one approach's DC) has
// that DC shifted by the rulebook's passive number, never written here.
// Either way [CheckOutput.Dimmed] names the place's status that did it.
type CheckNotice struct {
	// Observer is who notices: the checker for a rolled notice, a
	// participant in Others for a passive one. Its statuses (its senses)
	// say how far it perceives without sight.
	Observer string
	// Passive is whether the notice is the observer's passive Perception,
	// the DC of the check's one approach.
	Passive bool
	// In is every place what is noticed stands in, each handed in on
	// [CheckInput.Places]; empty when it stands in none.
	In []string
	// Feet is how far what is noticed is from the observer. Zero is a
	// distance, not "unknown": an observer who perceives nothing without
	// sight is dimmed at zero feet too ([status.Veils.Notice]), so a caller
	// fills it.
	Feet int
}

// CheckDimmed is what a place did to a notice ([CheckNotice]): the place,
// its status that lightly obscures what stands in it, and what the
// rulebook made of it: a roll at disadvantage, or a shift to the passive
// DC.
type CheckDimmed struct {
	// Source is the place's status: its ref and title, the place as its
	// SourceID.
	Source dnd5eEvents.RollSource
	// Disadvantage is whether the rolled notice was made at disadvantage.
	Disadvantage bool
	// PassiveShift is what was added to the passive DC
	// ([status.PassiveDisadvantage]); 0 for a rolled notice.
	PassiveShift int
}

// CheckOutput is the check's verdict. All of it is data.
type CheckOutput struct {
	// Result is the roll, its total, whether it beat the DC — and the record
	// of *which* effects granted advantage, imposed disadvantage, or added a
	// bonus, in its source lists. Per-source for [SaveOutcome]'s reason: a
	// total alone can say "there was advantage" but not "Raging granted it",
	// and the difference is the whole point of a bus.
	//
	// The margin is the caller's to read off Total and DC if it wants one;
	// band vocabulary is campaign-scale and stays OUT of resolution — the
	// integration boundary holds.
	Result *checks.AbilityCheckResult

	// Applied is the route this entry selected and rolled — exactly one of
	// the listed approaches, carried so the verdict can name the DC that was
	// actually faced (a passive notice's DC as the places shifted it).
	Applied encounter.CheckApproach

	// Dimmed is what a place did to the check as a notice
	// ([CheckInput.Notice]); nil when the check is no notice, or nothing
	// dimmed it.
	Dimmed *CheckDimmed

	// DirtyCharacter is the checker's record after the check, when the check
	// changed it. READ [CheckOutput.DirtyCharacters] INSTEAD: this is the
	// checker's own sheet alone, kept for callers that read only it. Nil means the sheet came through untouched, which is
	// today's every case. Returned rather than dropped because nothing may
	// survive this call that is not returned: the day a condition spends
	// itself on a check (guidance is the canonical one), the write-back is
	// already in the caller's hands instead of silently lost down here.
	DirtyCharacter *character.Data

	// DirtyCharacters is every sheet the check changed, the checker's
	// included: read this one. [CheckOutput.DirtyCharacter] is the checker's
	// own sheet alone and stays for the callers that read only it.
	DirtyCharacters []*character.Data

	// DirtyMonsters is every monster sheet the check changed, the checker's
	// own included when the checker is a monster. DirtyCharacter stays the
	// checker's own sheet when the checker is a character, and nil when it is
	// a monster.
	DirtyMonsters []*monster.Data

	// DirtyPlaces are the places whose held statuses changed
	// ([Output.DirtyPlaces]); one now holding nothing is here with no
	// statuses, and its area ends.
	DirtyPlaces []Place
	// PlacesEnded is every status a place held that ended in this call,
	// told as the place's ([PlaceEnded]) and never as a member's ending.
	PlacesEnded []PlaceEnded

	// ReachDropped is every reach let go of because a holder (or a giver)
	// was named in NotHandedIn ([Output.ReachDropped]).
	ReachDropped []ReachDrop

	// Refused is every held status's step refused in this check, as
	// [Output.Refused] tells it: above all a bystander's (one of Others)
	// that cannot answer the check's other_rolled. A standalone check
	// installs no room, so how far off the one rolling is stays unknown to
	// every bystander (and its stance, sight and hearing too, lent no
	// encounter: [CheckInput.Live]), and a status that reads one and that
	// no known fact excludes (Cutting Words on an enemy's check) is refused
	// here, told in its own words so a host can show its author why it did
	// nothing, rather than passed over in silence. Told once, by the call
	// that made it, as on [Output].
	Refused []RefusedStep

	// Given is every status a held status's step gave during this check (a
	// status whose apply step fires on the roll), told as a boundary's
	// [BoundaryOutcome.Given] is: its ref and title, its holder, its
	// address, its giver, and a deepening ([ImposedEffect.Deepened]). Told
	// once, by the call that gave it: a pause tells what was given before
	// it, and the resume tells only what it gave. A giving to a place and a
	// giving stopped before it landed are not here. Empty is the ordinary
	// case.
	Given []ImposedEffect

	// Unaffected is every recipient a giving's condition left out, as
	// [Output.Unaffected]. Empty is the ordinary case.
	Unaffected []UnaffectedRecipient

	// Calculation is the check's sourced arithmetic — the d20 pool, the
	// modifier and any chain-granted bonuses. It is [checks.AbilityCheckResult]'s
	// own Calculation, carried here unchanged.
	//
	// IT USED TO BE ASSEMBLED HERE, and that was the break this slice closes
	// (rpg-project#462 R3). The rules package returned a single settled Roll,
	// so this side could only fabricate a one-face trace for the pair it had
	// actually rolled — and said so in its own comment. Checks build their
	// calculation where saves do now; attacks still build theirs here, because
	// an offer rewrites an attack's after the roll. Nil when
	// [CheckOutput.Posed] is set.
	Calculation *dnd5eEvents.RollCalculation

	// Posed is the question this check stopped on, mirroring [Output.Posed]'s
	// presence law: every other field on this struct is the zero value when
	// this is set, and this is nil when the check ran to a finished result.
	// Set only when the checker holds an offer (Guidance is the first) —
	// every check without one finishes exactly as it does today. The
	// statuses path's pause also carries the route, the sheets written back
	// before it and [CheckOutput.Acts].
	Posed *Pause

	// Acts is every act a held status's step asked for in this call, in
	// order, as [Output.Acts]: an offer taken ([TakenOffer]: a Guidance,
	// Resistance or Bardic Inspiration a chooser took, told once, by the call
	// that heard the answer, the immediate one or the resume), and any other
	// act a step asked for. Set on a finished check and on a pause alike: a
	// resume that hears a yes and then stops on the next offer tells the yes
	// on that pause. Empty on the legacy path, and the ordinary case.
	Acts []StatusAct
}

// MakeCheck is the lawful way to make an ability check for a stored character:
// load the character, hear their held statuses, select their best listed
// approach, and roll it on the one test road, the courier throwing the die
// once the statuses answered ([courier.carryTest]). Records in, answers out
// — the caller holds no sheet, no bus, and no rule.
//
// THERE IS NO UNAIDED CHECK. For a real character nobody can prove no
// condition applies, so a check made without the chain is a claim the rules
// packages refuse to express (rpg-toolkit#1357, the checks package's own
// door) — and this entry is where the lawful call lives, because the bus
// lives here and nowhere else (ADR-0038). The session's CheckResolver
// capability is implemented by calling this entry; the seam carries refs and
// records, never sheets (rpg-toolkit#1380).
//
// BEST is the approach that maximises the chance of success: the character's
// modifier for the route minus the route's own DC, highest wins, ties broken
// by authored order so the answer cannot move between calls. That is a
// mechanism ruling inside the ruled principle (rpg-project#350, which prices
// routes separately — best cannot mean best modifier alone: a +1 route at
// DC 10 beats a +3 route at DC 15). Selection reads the raw sheet and the
// fold modifies the roll: a condition can change what the d20 lands on, not
// which route is walked. Approach choice by the PLAYER is postponed by the
// same ruling; nothing here forecloses it.
//
// # It reads strictly, unlike the projection, and the difference is the ruling
//
// [ProjectCharacter] drops a condition blob it cannot parse and warns,
// because a projection only reads and refusing would put one unreadable blob
// between a player and their AC display. This entry REFUSES the same record:
// its output is a rules verdict, and a check rolled past a condition that
// could not load is exactly the unaided check the ruling forbids — silently
// missing disadvantage is a found door that should have stayed hidden. One
// attach mechanism, policy per entry; this entry keeps [attachAllInput]'s
// zero-value strictness.
//
// # There is no world here, and that is v1's honest answer
//
// The room this installs is ABSENT, [ProjectCharacter]'s move: what crosses
// the seam is a record and a route list, and inventing a room to keep a shape
// tidy would answer "there is nothing here", which is a different and false
// statement. A check effect that needs the world fails closed with ErrNoRoom
// readable where it failed, and the first such effect brings the world input
// with it — load-bearing or deferred, not defaulted.
func MakeCheck(ctx context.Context, in *CheckInput) (*CheckOutput, error) {
	// One bus for this check, created here and nowhere else — the same claim
	// Resolve and ProjectCharacter make, made the same way.
	return makeCheckOn(ctx, in, newSurface(events.NewEventBus()))
}

// makeCheckOn is [MakeCheck] with the surface handed in, so a test can hold
// the bus underneath and check what is left on it afterwards. Unexported for
// resolveOn's reason: a caller supplying its own bus would be a caller
// keeping one alive, which is the thing this package exists to prevent.
func makeCheckOn(ctx context.Context, in *CheckInput, surf *surface) (*CheckOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Roller == nil {
		return nil, fmt.Errorf("%w: a check rolls a d20", ErrNoRoller)
	}
	if len(in.Approaches) == 0 {
		// A check with no route through it is content this entry cannot
		// judge — the composition validates this out of authored doors, so
		// reaching it here is a defect, not a failed roll.
		return nil, fmt.Errorf("%w: check lists no approaches", ErrBadCheck)
	}

	checker, err := attachChecker(ctx, surf, in.Character, in.Monster, in.Others, in.Game, in.Places, in.NotHandedIn)
	if err != nil {
		return nil, err
	}
	cast := checker.cast

	// THE SAME DOOR, with a cast of one and no world. Not a second installer
	// and not a lighter one — there is exactly one function that may do this,
	// and this is a caller of it.
	ctx = installTruth(ctx, nil, cast, lentOrNone(in.Live))
	return makeStatusCheck(ctx, in, checker, surf)
}

// checker is one attached checker: the participant, the cast it sits in and
// the sheet a check reads.
type checker struct {
	one   Participant
	cast  *Participants
	sheet checkSheet
}

// attachChecker is the step every roll of a skill or an ability shares:
// validate the one checker, attach it beside Others and the places with a
// refusing roller,
// and pick the sheet a check reads. It does NOT install the truth: the door is
// called by each entry itself, once and unconditionally, because the truth pin
// holds every entry that runs attached behaviour to that (truth_test.go). On
// every error the surface is torn down here, so the caller returns the error
// as it is. [makeCheckOn] and [RollSkill] both call it, then the door.
func attachChecker(
	ctx context.Context, surf *surface, char *character.Data, mon *monster.Data, others []Participant, game *status.Game,
	places []Place, notHandedIn []HolderNotHandedIn,
) (*checker, error) {
	// The same validation every participant gets, from the same function, for
	// the same reason: a sheet with no ID cannot be read back out of the cast
	// it was just put into.
	one := Participant{Character: char, Monster: mon}
	if err := one.validate(); err != nil {
		return nil, err
	}

	// The checker and everyone handed in beside them, attached together as an
	// attack attaches its cast: a check can end a condition that another
	// member's cast keeps up, and that cast must react to the removal and be saved.
	participants, err := castWithOthers(one, others)
	if err != nil {
		return nil, errors.Join(err, surf.teardown(ctx))
	}

	cast, err := attachAll(ctx, surf, &attachAllInput{
		Participants: participants,
		// A monster checker's own traits are attached with a roller that
		// refuses, exactly as a monster in Others is. The CHECK's roller is
		// in.Roller, handed only to the rules entry below; conflating the two
		// would let a trait roll with the caller's check dice.
		Roller: refusingRoller{},
		// DropUnreadable stays at its zero value: this entry refuses what it
		// cannot read. See the strictness section of [MakeCheck]'s doc.
		Game:        game,
		Places:      places,
		NotHandedIn: notHandedIn,
	})
	if err != nil {
		// Tear down whatever did attach before giving up, exactly as every
		// other entry does: leaving revocation to an error path's silence is
		// how leaks become normal.
		_ = surf.teardown(ctx)

		return nil, err
	}

	var sheet checkSheet
	var found bool
	if char != nil {
		sheet, found = castSheet(cast.Character(one.ID()))
	} else {
		sheet, found = castSheet(cast.Monster(one.ID()))
	}
	if !found {
		// attachAll put it there one statement ago, under this exact ID, so
		// this is unreachable rather than unlikely. It refuses anyway: the day
		// that stops being true, a nil dereference is the worst available way
		// to find out.
		return nil, errors.Join(
			fmt.Errorf("%w: %q attached but is not in the cast", ErrBadParticipant, one.ID()),
			surf.teardown(ctx),
		)
	}

	return &checker{one: one, cast: cast, sheet: sheet}, nil
}

// checkSheet is what a check reads off a checker's sheet, character or
// monster: the modifier for a skill, for a bare ability and for a save.
type checkSheet interface {
	GetSkillModifier(skill skills.Skill) int
	GetAbilityModifier(ability abilities.Ability) int
	GetSavingThrowModifier(ability abilities.Ability) int
	// CheckImposed is the disadvantage the sheet's own worn gear brings to
	// check, each source named for the item (rpg-project#2043).
	CheckImposed(check checks.Check) []dnd5eEvents.RollSource
}

var (
	_ checkSheet = (*character.Character)(nil)
	_ checkSheet = (*monster.Monster)(nil)
)

// castSheet lifts a cast lookup to a checkSheet, so a missing entry stays a
// missing entry instead of a typed nil.
func castSheet[T checkSheet](sheet T, ok bool) (checkSheet, bool) {
	if !ok {
		return nil, false
	}

	return sheet, true
}

// checkDirty is every sheet a check changed, and the checker's own among them
// apart: the check's one way to build both.
func checkDirty(cast *Participants, checkerID string) (*character.Data, []*character.Data, error) {
	all, err := dirtyCharacters(cast)
	if err != nil {
		return nil, nil, err
	}
	for _, sheet := range all {
		if sheet.ID == checkerID {
			return sheet, all, nil
		}
	}

	return nil, all, nil
}

// checkApproachSource names the route a check was rolled through — a skill
// when the approach resolved one, the bare ability otherwise — for the d20
// and modifier components' [dnd5eEvents.RollSource]. Every [RollComponent]
// requires a ref (rpg-toolkit#1357's strictness extended to calculations), so
// an ordinary check needs an identity here the way a spell or a weapon
// already has one.
func checkApproachSource(applied encounter.CheckApproach, skill skills.Skill) (*core.Ref, string) {
	if ref := skillRef(skill); ref != nil {
		return ref, skills.Display(skill)
	}
	if ability, err := abilities.GetByID(applied.Ability); err == nil {
		return attackAbilityRef(ability), ability.Display()
	}
	return nil, applied.Ability
}

// skillRef maps a resolved skill to its ref, or nil for a bare-ability route
// (no skill was involved) or an unrecognised one. A switch rather than a
// lookup table: refs.Skills is itself hand-authored accessors, and this is
// the first caller that needs the reverse direction.
func skillRef(skill skills.Skill) *core.Ref {
	switch skill {
	case skills.Acrobatics:
		return refs.Skills.Acrobatics()
	case skills.AnimalHandling:
		return refs.Skills.AnimalHandling()
	case skills.Arcana:
		return refs.Skills.Arcana()
	case skills.Athletics:
		return refs.Skills.Athletics()
	case skills.Deception:
		return refs.Skills.Deception()
	case skills.History:
		return refs.Skills.History()
	case skills.Insight:
		return refs.Skills.Insight()
	case skills.Intimidation:
		return refs.Skills.Intimidation()
	case skills.Investigation:
		return refs.Skills.Investigation()
	case skills.Medicine:
		return refs.Skills.Medicine()
	case skills.Nature:
		return refs.Skills.Nature()
	case skills.Perception:
		return refs.Skills.Perception()
	case skills.Performance:
		return refs.Skills.Performance()
	case skills.Persuasion:
		return refs.Skills.Persuasion()
	case skills.Religion:
		return refs.Skills.Religion()
	case skills.SleightOfHand:
		return refs.Skills.SleightOfHand()
	case skills.Stealth:
		return refs.Skills.Stealth()
	case skills.Survival:
		return refs.Skills.Survival()
	default:
		return nil
	}
}

// bestApproach selects the character's best listed route, reads their
// modifier for it and names it as a check ([approachModifier]): modifier minus DC, highest wins. At an equal margin, a
// route the sheet's worn gear imposes disadvantage on
// ([checkSheet.CheckImposed]) ranks below one it does not (plate hinders
// Stealth, not Acrobatics); any other tie goes to authored order, the
// strictly-better comparison being the tie rule, and a test pins it.
//
// Every route is validated whether or not it wins, deliberately: an authored
// list where route three names no rulebook skill or ability is broken content
// today, not broken content on the day somebody's modifiers make route three
// best.
func bestApproach(
	ch checkSheet, approaches []encounter.CheckApproach,
) (encounter.CheckApproach, int, checks.Check, error) {
	best := -1
	bestModifier := 0
	var bestCheck checks.Check
	bestHindered := false

	for i, a := range approaches {
		if a.DC < 1 {
			// CheckApproach's own well-formedness rule ("a check with nothing
			// to beat is not a check, and zero is what an undeclared one would
			// look like"), enforced where the DC is about to be faced.
			return encounter.CheckApproach{}, 0, checks.Check{}, fmt.Errorf(
				"%w: approach %q has no difficulty (DC %d)", ErrBadCheck, a.Ability, a.DC)
		}

		modifier, check, err := approachModifier(ch, a)
		if err != nil {
			return encounter.CheckApproach{}, 0, checks.Check{}, err
		}
		hindered := len(ch.CheckImposed(check)) > 0

		margin := modifier - a.DC
		switch {
		case best < 0, margin > bestModifier-approaches[best].DC,
			margin == bestModifier-approaches[best].DC && bestHindered && !hindered:
			best, bestModifier, bestCheck, bestHindered = i, modifier, check, hindered
		}
	}

	return approaches[best], bestModifier, bestCheck, nil
}

// approachModifier reads the character's modifier for one authored route off
// their real sheet: a skill ref rolls the skill (ability modifier plus
// proficiency, [character.Character.GetSkillModifier]'s own arithmetic), a
// bare ability ref rolls the raw ability. An identifier the rulebook has
// neither skill nor ability for is a CONTENT defect refused loudly — never a
// silent zero from an unknown key.
//
// The returned check is the route as the rulebook names a check: a skill
// route's skill and the ability it rolls, a bare ability route's ability
// with no skill. Its skill is what the chain event carries: empty for a
// bare ability route, honestly, because "no skill" is what a raw STR check
// is — a subscriber whose predicate reads the skill declines an empty one
// on its own, which is applicability staying the effect's business.
func approachModifier(
	ch checkSheet, a encounter.CheckApproach,
) (int, checks.Check, error) {
	if skill, err := skills.GetByID(a.Ability); err == nil {
		return ch.GetSkillModifier(skill), checks.Check{Ability: skills.Ability(skill), Skill: skill}, nil
	}

	ability, err := abilities.GetByID(a.Ability)
	if err != nil {
		return 0, checks.Check{}, fmt.Errorf(
			"%w: approach names no rulebook skill or ability (%q)", ErrBadCheck, a.Ability)
	}

	return ch.GetAbilityModifier(ability), checks.Check{Ability: ability}, nil
}
