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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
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
	// else, which behaves as it always did.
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

	// Game is the game's statuses, built by the host's session. With it and
	// no condition held, the call is on the statuses path ([callOnStatuses]);
	// otherwise it runs legacy and held statuses are carried untouched.
	Game *status.Game

	// Chooser answers a status's offer made during this check on the
	// statuses path (Guidance's die). An offer it does not answer, or any when
	// it is nil, pauses the check ([CheckOutput.Posed], [PauseStatusOffer]).
	Chooser StatusChooser

	// Places are the standing places' held statuses, as the host saves them
	// ([Input.Places]): a place's status hears and ends here as a
	// participant's does (a link that ends takes the place's status with it).
	Places []Place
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
	// actually faced.
	Applied encounter.CheckApproach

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
// load the character, attach their conditions, select their best listed
// approach, and roll it with the AbilityCheckChain firing on resolution's own
// bus. Records in, answers out — the caller holds no sheet, no bus, and no
// rule.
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

	checker, err := attachChecker(ctx, surf, in.Character, in.Monster, in.Others, in.Game, in.Places)
	if err != nil {
		return nil, err
	}
	one, cast, sheet := checker.one, checker.cast, checker.sheet

	// THE SAME DOOR, with a cast of one and no world. Not a second installer
	// and not a lighter one — there is exactly one function that may do this,
	// and this is a caller of it.
	ctx = installTruth(ctx, nil, cast, nil)
	if callShape(cast) == shapeStatuses {
		return makeStatusCheck(ctx, in, checker, surf)
	}

	applied, modifier, skill, selErr := bestApproach(sheet, in.Approaches)
	if selErr != nil {
		return nil, errors.Join(
			fmt.Errorf("resolution: check for %q: %w", one.ID(), selErr),
			surf.teardown(ctx),
		)
	}

	// The chain folds exactly once, inside the rules entry that owns the
	// arithmetic, on THIS interaction's bus — the surface delegates every
	// publish to the one bus this entry created. Same custody shape as the
	// save machine's Gather (see save.go): the rules package requires the bus
	// and this package is the only lawful supplier.
	ref, name := checkApproachSource(applied, skill)
	route := dnd5eEvents.RollSource{Ref: ref, Name: name}
	// A bare-ability route (a lock's Strength check) names its ability, so an
	// effect guarded on an ability answers for it; a skill route's ability is
	// the skill's, which the rules package fills in. The route may spell the
	// ability long ("strength"); the check carries the canonical id ("str")
	// that an ability guard compares against.
	var ability abilities.Ability
	if skill == "" {
		canonical, err := abilities.GetByID(applied.Ability)
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("resolution: check for %q: %w: %w", one.ID(), ErrBadCheck, err),
				surf.teardown(ctx),
			)
		}
		ability = canonical
	}
	result, checkErr := checks.MakeAbilityCheck(ctx, &checks.AbilityCheckInput{
		Roller:    in.Roller,
		EventBus:  surf,
		CheckerID: one.ID(),
		Skill:     skill,
		Ability:   ability,
		DC:        applied.DC,
		Modifier:  modifier,
		// The route names both the die and the modifier; the rules package
		// writes the CHECKER's id onto the die itself (rpg-project#462 R7).
		D20Source:      route,
		ModifierSource: route,
		// The situation's own sources; checks clones them, so none is made here.
		Granted: in.Granted,
		Imposed: in.Imposed,
	})
	if checkErr != nil {
		return nil, errors.Join(
			fmt.Errorf("resolution: check for %q: %w", one.ID(), checkErr),
			surf.teardown(ctx),
		)
	}

	calculation := result.Calculation

	// Folded on THIS interaction's bus, same custody as the ability-check
	// chain above — anyone holding an offer against the checker's own roll
	// (Guidance is the first) puts it on the table here, before the bus is
	// torn down. Nothing is spent yet: an offer nobody answers costs nothing.
	offers, offerErr := gatherCheckOffers(ctx, surf, one.ID(), result.Roll, calculation.Total)
	if offerErr != nil {
		return nil, errors.Join(
			fmt.Errorf("resolution: check for %q: %w", one.ID(), offerErr),
			surf.teardown(ctx),
		)
	}

	if len(offers) > 0 && in.Monster != nil {
		// A pause asks a player a question, and a monster has no player.
		return nil, errors.Join(
			fmt.Errorf("resolution: check for %q: %w: monster %q is offered a die, and a monster has no player to ask",
				one.ID(), ErrNotOffered, one.ID()),
			surf.teardown(ctx),
		)
	}

	var posed *Pause
	if len(offers) > 0 {
		posed, err = poseCheck(poseCheckInput{
			checkerID: one.ID(), applied: applied, result: result, calculation: calculation, offers: offers,
		})
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("resolution: check for %q: %w", one.ID(), err),
				surf.teardown(ctx),
			)
		}
	}

	// Revoked on every exit whether or not the roll worked, and whether or
	// not it posed — R5's rule made mechanical for checks, the same as
	// [resolveOn]'s teardown around driveStep.
	tearErr := surf.teardown(ctx)
	if tearErr != nil {
		return nil, fmt.Errorf("resolution: teardown: %w", tearErr)
	}

	if posed != nil {
		return &CheckOutput{Posed: posed}, nil
	}

	out := &CheckOutput{Result: result, Applied: applied, Calculation: calculation}
	out.DirtyCharacter, out.DirtyCharacters, err = checkDirty(cast, one.ID())
	if err != nil {
		return nil, err
	}
	out.DirtyMonsters = dirtyMonsters(cast)

	return out, nil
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
	places []Place,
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
		Game:   game,
		Places: places,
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

// gatherCheckOffers folds [dnd5eEvents.PostCheckRollOfferChain] on the
// interaction's own bus and hands back what was put on the table — the check
// sibling of [gatherPostRollOffers].
func gatherCheckOffers(
	ctx context.Context, bus events.EventBus, checkerID string, roll, total int,
) ([]dnd5eEvents.Offer, error) {
	event := &dnd5eEvents.PostCheckRollOfferEvent{CheckerID: checkerID, Roll: roll, Total: total}
	chain := events.NewStagedChain[*dnd5eEvents.PostCheckRollOfferEvent](combat.ModifierStages)
	modified, err := dnd5eEvents.PostCheckRollOfferChain.On(bus).PublishWithChain(ctx, event, chain)
	if err != nil {
		return nil, fmt.Errorf("publish post check roll offers: %w", err)
	}
	folded, err := modified.Execute(ctx, event)
	if err != nil {
		return nil, fmt.Errorf("execute post check roll offers: %w", err)
	}
	return folded.Offers, nil
}

// bestApproach selects the character's best listed route and reads their
// modifier for it: modifier minus DC, highest wins, ties to authored order —
// the strictly-greater comparison IS the tie rule, and a test pins it.
//
// Every route is validated whether or not it wins, deliberately: an authored
// list where route three names no rulebook skill or ability is broken content
// today, not broken content on the day somebody's modifiers make route three
// best.
func bestApproach(
	ch checkSheet, approaches []encounter.CheckApproach,
) (encounter.CheckApproach, int, skills.Skill, error) {
	best := -1
	bestModifier := 0
	var bestSkill skills.Skill

	for i, a := range approaches {
		if a.DC < 1 {
			// CheckApproach's own well-formedness rule ("a check with nothing
			// to beat is not a check, and zero is what an undeclared one would
			// look like"), enforced where the DC is about to be faced.
			return encounter.CheckApproach{}, 0, "", fmt.Errorf(
				"%w: approach %q has no difficulty (DC %d)", ErrBadCheck, a.Ability, a.DC)
		}

		modifier, skill, err := approachModifier(ch, a)
		if err != nil {
			return encounter.CheckApproach{}, 0, "", err
		}

		if best < 0 || modifier-a.DC > bestModifier-approaches[best].DC {
			best, bestModifier, bestSkill = i, modifier, skill
		}
	}

	return approaches[best], bestModifier, bestSkill, nil
}

// approachModifier reads the character's modifier for one authored route off
// their real sheet: a skill ref rolls the skill (ability modifier plus
// proficiency, [character.Character.GetSkillModifier]'s own arithmetic), a
// bare ability ref rolls the raw ability. An identifier the rulebook has
// neither skill nor ability for is a CONTENT defect refused loudly — never a
// silent zero from an unknown key.
//
// The returned skill is what the chain event carries: empty for a bare
// ability route, honestly, because "no skill" is what a raw STR check is —
// a subscriber whose predicate reads the skill declines an empty one on its
// own, which is applicability staying the effect's business.
func approachModifier(
	ch checkSheet, a encounter.CheckApproach,
) (int, skills.Skill, error) {
	if skill, err := skills.GetByID(a.Ability); err == nil {
		return ch.GetSkillModifier(skill), skill, nil
	}

	ability, err := abilities.GetByID(a.Ability)
	if err != nil {
		return 0, "", fmt.Errorf(
			"%w: approach names no rulebook skill or ability (%q)", ErrBadCheck, a.Ability)
	}

	return ch.GetAbilityModifier(ability), "", nil
}
