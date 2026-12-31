// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// social.go is THE MACHINE THE ONE SOCIAL VERB RUNS ([Manager.Speak],
// rpg-project#569). It began as the machine Intimidate and Persuade shared
// (rpg-project#454, rpg-project#458): the clock gate, the audience refusal,
// the price, the staged check, the pose window and the landing. What differed
// between those two verbs — the skill, the authored list, the composition op
// — is now data on the OPTION, so the machine has one caller and no table of
// verbs.
//
// # The rule this file exists to hold in one place
//
// Speaking is offered on BOTH clocks (R3, rpg-project#457). On the turn clock
// it is the actor's turn and it costs the standard action, exactly as a swing
// does. On the WORLD clock it costs nothing at all — not because talk is free,
// but because the world clock has no economy to charge against: that is
// Move's own rule in move.go, and inventing a second answer here would be
// this seam holding two opinions about what free roam means.
//
// # The offer comes from the target
//
// A creature or prop is spoken to ONLY through the options its binding
// authored, filtered by what THIS speaker holds (R1, R9). There is no derived
// difficulty and no default line. [linesOffered] is the one read that says
// which lines are offered, and both the offer (Afford) and the door (the
// verb) go through it, so the panel and the refusal cannot disagree.

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// speakCost compiles what a line costs on the TURN clock: the standard
// action, read off the sheet by the rulebook's own compiler.
//
// THE RULEBOOK'S APPEAL PRICE, BORROWED BY NAME. The character package prices
// a social action in [character.CostOfPersuade] (and its twin
// [character.CostOfIntimidate], the same standard action). A line is that
// same action, and this module may not edit the rulebook's to rename it; the
// price stays the rulebook's either way, which is the point of not writing a
// SpendProfile here.
var speakCost = character.CostOfPersuade

// speakLanding is one settled verdict on its way into the composition.
type speakLanding struct {
	Actor    encounter.MemberID
	Target   encounter.MemberID
	Prop     encounter.PropID
	OptionID string

	// Revision is the interaction revision the line was offered at — or,
	// for a resumed line, the one it was reserved at (rpg-project#924).
	Revision uint64

	// Skill is the applied route's ability — what the composition decides
	// the deed by (R3) and what the `spoke` beat reports.
	Skill string

	Beaten bool
	DC     int
	Total  int

	// Calculation is the roll behind Total, keep record and all. It rides the
	// beat so the table reads "2d20 [7, 18] kept 7 · disadvantage: Poisoned"
	// rather than one number (rpg-project#462).
	Calculation *encounter.RollCalculation

	// Verb is which composition op lands it: [VerbSpeak] for a line said,
	// [VerbInteract] for a thing done to a prop (rpg-project#959). Empty is
	// a line.
	Verb Verb

	// RollWindow is the opened beat's Seq of the roll window this verdict
	// lands for (rpg-project#989), or zero for a line landed as it is said:
	// the encounter lands it in the scene the window recorded, and reach and
	// sight are not asked again.
	RollWindow uint64
}

// landSpoken hands one settled verdict to the composition: a line to its one
// social op, which appends the `spoke` beat, lands the skill's deed, and
// rolls the option's answer rows with this session's dice; a thing done to
// a prop to [encounter.Encounter.Interact], which does the same seen and not
// heard (rpg-project#959). Only the verdict comes back: whether it beat the
// check.
//
// A ROW THAT GIVES A STATUS (rpg-project#1024, statuses.go) returns it here,
// on both landing paths — a line landed at once and a staged check landed
// when its window is answered — and it is given before the verdict comes
// back, so the verb's one commit carries the sheet it changed.
func (m *Manager) landSpoken(ctx context.Context, scope *writeScope, in *speakLanding) (bool, error) {
	enc := scope.enc
	source := string(in.Target)
	if source == "" {
		source = string(in.Prop)
	}
	// WHAT THE SPEAKER HAS NOW (rpg-project#1448): worked out fresh at the
	// landing, so a waiting line lands for whoever still holds what it
	// requires, and a thing given earlier in this verb is seen.
	has, err := m.scopeHasKeys(ctx, scope, string(in.Actor))
	if err != nil {
		return false, err
	}
	if in.Verb == VerbInteract {
		done, err := enc.Interact(&encounter.InteractInput{
			Actor: in.Actor, Prop: in.Prop,
			OptionID: in.OptionID, Revision: in.Revision, Skill: in.Skill,
			Range:  InteractionReach,
			Beaten: in.Beaten, DC: in.DC, Total: in.Total, Calculation: in.Calculation,
			Roller: &diceSeam{roller: m.dice}, RollWindow: in.RollWindow,
			Has: has,
		})
		if err != nil {
			return false, spokenRefusal(err)
		}
		if err := m.giveStatuses(ctx, scope, source, done.Statuses); err != nil {
			return false, err
		}
		if err := m.landGiven(ctx, scope, source, in.OptionID, done.HandedOver, done.Given); err != nil {
			return false, err
		}
		// THE PLACES THE ROW OPENED OR CLOSED (rpg-project#1932), after what
		// it gave ([Manager.landPlaceChanges]).
		if err := m.landPlaceChanges(ctx, scope, done.Places); err != nil {
			return false, err
		}
		return done.Beaten, nil
	}
	out, err := enc.Speak(ctx, &encounter.SpeakInput{
		Actor: in.Actor, Target: in.Target, Prop: in.Prop,
		OptionID: in.OptionID, Revision: in.Revision, Skill: in.Skill,
		// THE INTERACTION REACH, on every line: the composition's zero
		// means adjacent, and the menu was read within this reach.
		Range:  InteractionReach,
		Beaten: in.Beaten, DC: in.DC, Total: in.Total, Calculation: in.Calculation,
		Roller: &diceSeam{roller: m.dice}, RollWindow: in.RollWindow, Has: has,
	})
	if err != nil {
		return false, spokenRefusal(err)
	}
	if err := m.giveStatuses(ctx, scope, source, out.Statuses); err != nil {
		return false, err
	}
	if err := m.landGiven(ctx, scope, source, in.OptionID, out.HandedOver, out.Given); err != nil {
		return false, err
	}
	if err := m.landPlaceChanges(ctx, scope, out.Places); err != nil {
		return false, err
	}
	return out.Beaten, nil
}

// spokenRefusal is the composition's Speak or Interact refusal in this
// seam's words where it means something only a landing can mean: a line or
// a thing done whose verdict would set somebody down where there is no room
// for them — a passage's far end full (rpg-project#958), or the cells a jail
// marches the party to (rpg-project#925) — is refused whole as
// [ErrNoRoom]. The composition names both ErrBadPlacement; it cannot be a
// bad coordinate here, because the reply door
// ([encounter.Encounter.ChooseOption]) already placed the actor before
// anything was charged. ONE NEUTRAL SENTENCE FOR BOTH, because at this
// encounter the two refusals carry the same sentinel and only their text
// tells them apart, which is no honest thing to branch on
// (rpg-toolkit#2429 item 1). Every other refusal is returned as it came, for
// the caller's translate.
func spokenRefusal(err error) error {
	if err != nil && errors.Is(err, encounter.ErrBadPlacement) {
		return fmt.Errorf("%w", ErrNoRoom)
	}
	return err
}

// speak runs the one social verb end to end.
//
// Validation order, and nothing is charged on the way to a refusal: the input
// names a speaker, exactly one target and a line; the session opens; the
// clock is read; an off-turn actor ON THE TURN CLOCK is refused; a downed
// actor is refused; the line is looked up among those offered to this
// speaker; a creature target is checked to be able to SEE the actor; a
// creature is checked to stand within [InteractionReach] and a prop to be on
// the menu's universe; and only then is the action spent — because a line the target could never have
// heard must not cost the actor their turn on the way to being told so.
//
// Errors: ErrNoMemberID, ErrNoOption, ErrNoSession, ErrNoEncounter,
// ErrNotYourTurn, ErrDowned, ErrNoMember, ErrNoProp, ErrCannotAfford,
// ErrUnwitnessed, ErrOutOfRange (a creature), ErrStaleDeclaration (a prop
// no longer on the menu).
func (m *Manager) social(ctx context.Context, verb Verb, in *SpeakInput) (*SpeakOutput, error) {
	member := in.Member
	if member == "" {
		return nil, fmt.Errorf("%s: %w", verb, ErrNoMemberID)
	}
	if (in.Target == "") == (in.Prop == "") {
		return nil, fmt.Errorf("%s: a line is said to exactly one creature or prop: %w", verb, ErrNoMemberID)
	}
	if in.OptionID == "" {
		return nil, fmt.Errorf("%s: no line named: %w", verb, ErrNoOption)
	}

	scope, err := m.openForChangeBy(ctx, string(verb), in.Session, member)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}

	clock, err := scope.enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, translate(err))
	}
	// REFUSED OUTSIDE THE ACTOR'S TURN *ON THE TURN CLOCK ONLY* (R3, Kirk,
	// 2026-09-17: "this will be the first getting verbs outside combat"). A
	// front room has no turn to be out of, so the world clock is not gated.
	if ClockKind(clock.Kind) == ClockTurn && string(clock.Active) != member {
		return nil, fmt.Errorf("%s: %w", verb, ErrNotYourTurn)
	}
	if err := refuseIfDown(scope, "member", member); err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}

	// ASKED BEFORE ANYTHING IS CHARGED, AND BEFORE ANYTHING IS ROLLED, through
	// the read the offer lists by. A line the target does not carry, or one
	// whose `requires` this speaker does not meet, is refused here — so a
	// stale client echoing a line that has since stopped being offered gets
	// the panel's own answer rather than a check against a number nobody
	// offered them.
	// WHAT THE SPEAKER HAS is read off their sheet and told to every door below
	// (rpg-project#1448): a line that requires a thing is offered, and admitted,
	// to who holds it.
	has, err := m.scopeHasKeys(ctx, scope, member)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}
	lines, err := linesOffered(scope.enc, member, in.Target, in.Prop, has)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}
	idx := slices.IndexFunc(lines, func(o encounter.OfferedOption) bool { return o.ID == in.OptionID })
	if idx < 0 {
		// A LINE ANOTHER MEMBER HAS JUST SAID is left out of the offer while their
		// roll waits (rpg-project#989), so it is absent here like a gated one.
		// The encounter's door tells the two apart: it asks the line door first,
		// so a line this speaker is not offered at all still answers ErrNoOption,
		// and only a line being weighed answers its own refusal, with its
		// sentence. Any other answer keeps today's refusal.
		if _, err := scope.enc.ChooseOption(&encounter.ChooseOptionInput{
			Actor: encounter.MemberID(member), Target: encounter.MemberID(in.Target), Prop: encounter.PropID(in.Prop),
			OptionID: in.OptionID, Revision: in.Revision, Range: InteractionReach, Has: has,
		}); errors.Is(err, encounter.ErrLineWeighed) {
			return nil, fmt.Errorf("%s: %w", verb, translate(err))
		}
		return nil, fmt.Errorf("%s: %q is not a line this speaker is offered: %w", verb, in.OptionID, ErrNoOption)
	}
	line := lines[idx]
	// SAID OR DONE (rpg-project#959): a line is Speak's and a thing to do is
	// Interact's, and the other verb refuses it here, before anything is
	// charged or rolled, as a line not offered.
	if line.Does() != (verb == VerbInteract) {
		return nil, fmt.Errorf("%s: %q is not one this verb takes: %w", verb, in.OptionID, ErrNoOption)
	}

	if in.Target != "" {
		witnesses, err := scope.enc.Witnesses(encounter.MemberID(member))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", verb, translate(err))
		}
		if !slices.Contains(witnesses, encounter.MemberID(in.Target)) {
			// THIS SEAM'S OWN SENTINEL, not the composition's. A raw
			// encounter error crossing here is the S2 leak.
			return nil, fmt.Errorf("%s: target %q cannot see the actor: %w", verb, in.Target, ErrUnwitnessed)
		}
	}
	// REACH LAST OF THE DOORS, BEFORE THE PRICE (rpg-project#753 R4): only a
	// target this speaker is shown and that witnesses them is measured — so
	// a hidden thing far off still answers "no such thing" — and a line the
	// target is too far to hear must not cost the actor their action on the
	// way to being told so. The composition asks again at its own door.
	if err := refuseSpeakOutOfReach(scope.enc, member, in.Target, in.Prop); err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}
	// THE COMPOSITION'S REPLY DOOR, LAST BEFORE THE PRICE (rpg-project#924):
	// the one door its Speak and Reserve ask, read-only. It adds the one
	// refusal only the composition can judge — a reply at an older revision
	// of what the creature has noted about the speaker (ErrStaleOption) —
	// which spends nothing, rolls nothing and records nothing.
	if _, err := scope.enc.ChooseOption(&encounter.ChooseOptionInput{
		Actor: encounter.MemberID(member), Target: encounter.MemberID(in.Target), Prop: encounter.PropID(in.Prop),
		OptionID: in.OptionID, Revision: in.Revision, Range: InteractionReach, Has: has,
	}); err != nil {
		return nil, fmt.Errorf("%s: %w", verb, translate(err))
	}

	// A PLAIN LINE IS FREE ON BOTH CLOCKS (rpg-project#785 R5: "the check is
	// the action… speaking with no check would be a free action"). It spends
	// no action slot, rolls nothing, and the composition pays the world no
	// round for it. Asked after every door above, so a plain line is refused
	// exactly where a checked one would be.
	if !line.Checked() {
		return m.speakPlain(ctx, scope, verb, in)
	}

	// A CHECKED LINE IS THE ACTION: the standard action on the turn clock,
	// charged here; on the world clock the composition charges its round when
	// the line lands ([encounter.Encounter.Speak]), so nothing is spent here.
	if ClockKind(clock.Kind) == ClockTurn {
		if err := m.spendOnSocial(ctx, scope, member, clock.Round); err != nil {
			return nil, fmt.Errorf("%s: %w", verb, err)
		}
	}

	if err := m.stageCheck(ctx, scope, "member", member); err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}
	// A character with no proficiency in the skill the applied route rolls
	// simply adds no proficiency bonus: one d20, no rule imposed
	// (rpg-project#569).
	outcome, verr := m.resolveStagedCheckPoseable(scope, member, line.Check, nil)
	if verr != nil {
		return nil, fmt.Errorf("%s %q: %w", verb, in.OptionID, verr)
	}
	// WHAT THE CHECK TOOK is told first: the line's beat, or the window the
	// check poses, is what it caused ([recordTakes]).
	if err := recordTakes(scope.enc, outcome.Takes); err != nil {
		return nil, fmt.Errorf("%s %q: %w", verb, in.OptionID, err)
	}

	// THE ATTEMPT STOPPED TO ASK. The checker holds something that could join
	// the roll and resolution posed rather than settling. Nothing has reached
	// the target yet, so there is no deed and no beat beyond the pause itself
	// — but the action, if one was spent, is spent and stays spent.
	if outcome.Posed != nil {
		return m.poseSocialWindow(ctx, scope, verb, in, outcome.Posed)
	}

	verdict := outcome.Verdict
	if err := requireCalculation(string(verb), member, verdict.Calculation); err != nil {
		return nil, err
	}

	spoken, err := m.landSpoken(ctx, scope, &speakLanding{
		Actor:       encounter.MemberID(member),
		Target:      encounter.MemberID(in.Target),
		Prop:        encounter.PropID(in.Prop),
		OptionID:    in.OptionID,
		Revision:    in.Revision,
		Skill:       verdict.Applied.Ability,
		Beaten:      verdict.Beaten,
		DC:          verdict.Applied.DC,
		Total:       verdict.Total,
		Calculation: verdict.Calculation,
		Verb:        verb,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, translate(err))
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}

	return &SpeakOutput{
		Beaten:   spoken,
		Total:    verdict.Total,
		DC:       verdict.Applied.DC,
		Applied:  projectApproach(verdict.Applied),
		Target:   in.Target,
		Prop:     in.Prop,
		OptionID: in.OptionID,
		Saved:    report,
		Delivery: delivery,
	}, nil
}

// speakPlain lands a line that rolls no check (rpg-project#785 R5): nothing
// is spent, nothing is staged or rolled, and the composition answers it from
// its success rows with no deed. Every door was asked by the caller.
func (m *Manager) speakPlain(ctx context.Context, scope *writeScope, verb Verb, in *SpeakInput) (*SpeakOutput, error) {
	spoken, err := m.landSpoken(ctx, scope, &speakLanding{
		Actor:    encounter.MemberID(in.Member),
		Target:   encounter.MemberID(in.Target),
		Prop:     encounter.PropID(in.Prop),
		OptionID: in.OptionID,
		Revision: in.Revision,
		Verb:     verb,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, translate(err))
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}

	return &SpeakOutput{
		Beaten:   spoken,
		Target:   in.Target,
		Prop:     in.Prop,
		OptionID: in.OptionID,
		Saved:    report,
		Delivery: delivery,
	}, nil
}

// refuseSpeakOutOfReach is the session's reach door for a line, asked before
// anything is charged.
//
// A CREATURE IS MEASURED by the encounter's one distance from the speaker's
// cell to its own, the measure [encounter.Encounter.Speak] refuses by:
// [ErrOutOfRange] beyond [InteractionReach].
//
// A PROP IS NOT MEASURED HERE; the session has no footprint to measure it by
// without the atlas, and inventing a reach rule the encounter does not have
// would refuse lines the encounter would hear. Instead the prop must be on
// the speaker's menu universe ([speakUniverse]: carried, or on a cell within
// reach that the speaker sees now). One that is not is a row no longer
// offered — the speaker stepped behind a pillar, or walked off, since the
// Afford that listed it — and is refused [ErrStaleDeclaration], so the
// caller refreshes Afford rather than being told to come closer.
func refuseSpeakOutOfReach(enc *encounter.Encounter, member, target, prop string) error {
	if prop != "" {
		_, props, err := speakUniverse(enc, member)
		if err != nil {
			return err
		}
		if !slices.Contains(props, encounter.PropID(prop)) {
			return fmt.Errorf("prop %q is not on this speaker's menu now: %w", prop, ErrStaleDeclaration)
		}
		return nil
	}
	roster, err := enc.Members()
	if err != nil {
		return translate(err)
	}
	positions := rosterPositions(roster)
	from, okFrom := positions[member]
	to, okTo := positions[target]
	if !okFrom || !okTo {
		return fmt.Errorf("speaker %q or target %q is not placed: %w", member, target, ErrBadPosition)
	}
	if enc.Distance(from, to) > float64(InteractionReach) {
		return fmt.Errorf("target %q is beyond reach %d: %w", target, InteractionReach, ErrOutOfRange)
	}
	return nil
}

// linesOffered is THE ONE READ of which lines a target offers one speaker —
// the law both the offer and the door go through (rpg-project#569 R1, R9).
//
// THE COMPOSITION ANSWERS IT. Which options a binding carries, and whether
// each one's `requires` holds for this speaker's own holdings, are the
// composition's to judge ([encounter.Encounter.OptionsFor],
// [encounter.Encounter.PropOptionsFor]); this seam forwards the question and
// translates the refusal. An empty list is a target with nothing to say to
// THIS speaker — no options, or none they qualify for — and the two are
// deliberately indistinguishable, on the probe law's reason: telling them
// apart would confirm a line the author hid behind a fact.
//
// A prop is asked under the probe law: one this speaker cannot be shown is
// ErrNoProp, exactly as an id that names nothing.
func linesOffered(
	enc *encounter.Encounter, member, target, prop string, has []encounter.HasKey,
) ([]encounter.OfferedOption, error) {
	if prop != "" {
		lines, err := enc.PropOptionsForHaving(encounter.MemberID(member), encounter.PropID(prop), has)
		if err != nil {
			return nil, translate(err)
		}
		return lines, nil
	}
	lines, err := enc.OptionsForHaving(encounter.MemberID(member), encounter.MemberID(target), has)
	if err != nil {
		return nil, translate(err)
	}
	return lines, nil
}

// spendOnSocial charges a line's price on the actor's own sheet and writes it
// back, through the same readying and the same [combat.Pay] gate a walk goes
// through (economy.go).
//
// TURN CLOCK ONLY — its one caller is gated. SAVED BEFORE THE CHECK IS
// STAGED, not after the verb finishes: stageCheck fetches the checker's record
// from the repository, so a spend still sitting in memory here would be staged
// away, and a paused attempt would resume against a sheet that never paid.
func (m *Manager) spendOnSocial(
	ctx context.Context, scope *writeScope, member string, round int,
) error {
	game, err := scope.game()
	if err != nil {
		return err
	}
	record, sheet, err := m.loadAttackRecord(ctx, member, game)
	if err != nil {
		return err
	}
	// The line may be her first act of the turn: a turn seeded here banks her
	// speed as her statuses give it ([turnSpeed]).
	speed, err := turnSpeed(ctx, member, record, game)
	if err != nil {
		return err
	}
	if err := resolution.ReadyForTurn(ctx, sheet, resolution.Turn{Number: round, Speed: speed}); err != nil {
		return fmt.Errorf("member %q: %w: %v", member, ErrBadCost, err)
	}

	profile, err := speakCost(sheet)
	if err != nil {
		return fmt.Errorf("member %q: %w: %v", member, ErrBadCost, err)
	}
	if err := combat.Pay(sheet, profile); err != nil {
		game, gameErr := scope.game()
		if gameErr != nil {
			return gameErr
		}
		if refusal := shortfallForPay(sheet, profile, game).refusal; refusal != nil {
			return refusal
		}
		return fmt.Errorf("member %q: %w: the action is already spent", member, ErrCannotAfford)
	}

	// saveWalker is the scope-reporting character write, named for its first
	// caller rather than for what it does.
	return m.saveWalker(ctx, scope, sheet)
}

// poseSocialWindow commits the half of the attempt that happened and asks the
// member the question resolution stopped on — [Manager.poseUnlockWindow]'s
// shape, for a line instead of a lock.
//
// THE STORY CARRIES THE LINE. A resume must land the option the member
// picked, on the target they picked, so the window names both; nothing about
// the check is re-read on the way back except the composition's own door,
// which asks again whether the line is still offered.
func (m *Manager) poseSocialWindow(
	ctx context.Context, scope *writeScope, verb Verb, in *SpeakInput, posed *resolution.Pause,
) (*SpeakOutput, error) {
	member := in.Member
	ask := posed.Ask
	if ask.Audience != member {
		return nil, fmt.Errorf("%s: %w: the machine asked %q on %q's roll",
			verb, ErrInvalidWorld, ask.Audience, member)
	}
	if ask.Offer.Ref.ID == "" || ask.Offer.Name == "" {
		return nil, fmt.Errorf("%s: %w: the machine asked about an unnamed offer", verb, ErrInvalidWorld)
	}

	if err := requirePosedCalculation(string(verb), member, ask.Calculation); err != nil {
		return nil, err
	}

	offer := reactionRefOf(ask.Offer)
	story := windowStory{Kind: storyCheck, Target: in.Target, Prop: in.Prop, Verb: verb, Option: in.OptionID}

	// THE ENCOUNTER KEEPS WHAT THE ROLL IS FOR (rpg-project#989): recording
	// the roll window asks the line's own doors before anything is written,
	// refusing a line that rolls no check, and keeps the scene the line was
	// said in. The story keeps the revision the line was offered at, which
	// the settle carries, and the window's seq, which finds the record.
	story.Revision = in.Revision
	has, err := m.scopeHasKeys(ctx, scope, member)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}
	opened, err := scope.enc.RecordRollWindow(&encounter.RollWindowInput{
		Has:      has,
		Audience: encounter.MemberID(ask.Audience),
		Offer:    encounter.ReactionIdentity{Ref: offer.Ref, Name: offer.Name, Origin: originTextOf(offer.OriginKind, offer.OriginID)},
		Roll:     ask.Roll,
		Total:    ask.Total,
		// The beat that asks shows the whole roll, not the one face the two
		// scalars could carry (rpg-project#462 R5).
		Calculation: rollCalculationFor(ask.Calculation),
		For: &encounter.RollFor{
			Target: encounter.MemberID(in.Target), Prop: encounter.PropID(in.Prop),
			OptionID: in.OptionID, Revision: in.Revision, Range: InteractionReach,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, translate(err))
	}
	story.RollWindow = opened.Seq
	if err := poseWindow(scope, *posed, story); err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", verb, err)
	}

	// The PRE-OFFER total rides out beside the roll, and the DC does not —
	// [poseUnlockWindow]'s shape and [SpeakOutput.Paused]'s reasoning.
	roll := ask.Roll

	return &SpeakOutput{
		Paused:   true,
		Total:    ask.Total,
		Roll:     &roll,
		Target:   in.Target,
		Prop:     in.Prop,
		OptionID: in.OptionID,
		Saved:    report,
		Delivery: delivery,
	}, nil
}

// socialPlacement is the half of a placement that says what the creature
// OFFERS and what it DOES — the lines an author wrote on it, and the table it
// answers from.
//
// A STRUCT RATHER THAN MORE POSITIONAL ARGUMENTS on [place], which already
// takes thirteen.
type socialPlacement struct {
	// Options is the lines a character can say to this creature
	// (rpg-project#569), carried off the compiled placement. Nil is a
	// creature nobody wrote a line for, which cannot be spoken to.
	Options []encounter.Option

	// Behaviors is the producer's canonical materialized policy, carried
	// without adding defaults, expanding definitions or owning progress.
	Behaviors *encounter.BehaviorInput

	// Temper is its temperament with the profile already filled in from the
	// rulebook, or a faction's mix for the composition to deal one from
	// ([resolvedTemper]).
	Temper encounter.Temper
}
