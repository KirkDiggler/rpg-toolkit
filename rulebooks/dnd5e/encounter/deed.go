// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/deed"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/stage"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// DeedAttack is the verb an attack lands under on the deeds channel: what a
// witness would say they saw somebody DO when a swing, a shot or a harmful
// spell resolved. Struck, missed, saved against or simply landed, it is the
// same deed — a miss is still a shot at you, and so is a spell you shrugged
// off (rpg-project#493, R5; [hostileIntent]).
const DeedAttack = "attack"

// DeedIntimidate is the verb a beaten Intimidation check lands under: what a
// witness would say they saw somebody DO when a character threatened a
// monster and the threat landed (rpg-project#454,
// ideas/shenanigans/intimidate.md; since rpg-project#569 any option whose
// check was made with Intimidation, [deedForSkill]).
//
// A MISSED THREAT LANDS NOTHING, which is the difference between this verb
// and [DeedAttack]. A miss is still a shot at you; a threat nobody was
// frightened by is a sentence in the air. Whether a failed attempt provokes
// anyone is an open item on rpg-project#454, deliberately not a hidden
// default here.
//
// What the deed is WORTH is the mind's business and not this module's: the
// coward reads it as fear, the berserker as a provocation, the retaliator
// as nothing at all (rulebooks/dnd5e/behavior). This composition lands the
// testimony and forms no opinion — there is no flee flag, and rule A2 is
// why (the design's first broken cut).
const DeedIntimidate = "intimidate"

// DeedPersuade is the verb a beaten Persuasion check lands under ([deedForSkill]): what a witness
// would say they saw somebody DO when a character talked a creature round and
// the appeal landed (rpg-project#458,
// ideas/shenanigans/front-room-goblin.md).
//
// [DeedIntimidate]'S TWIN, deliberately its own verb and not a flag on that
// one. A mind reads the verb: the coward's fear keys on being threatened and
// nothing about being reasoned with, and a single "social" deed with a
// polarity field would make every preset ask a second question before it knew
// what happened to it. What a held `persuade` deed is WORTH is the preset's
// business, and today every shipped preset holds it and does nothing — which
// is the zero value telling the truth, not a gap.
//
// A MISSED APPEAL LANDS NOTHING, [DeedIntimidate]'s rule for
// [DeedIntimidate]'s reason.
const DeedPersuade = "persuade"

// DeedUse is the verb a thing done to a prop lands under on the deeds
// channel (rpg-project#959): what a witness would say they saw — somebody
// used something, there. It names no thing (a concealed one is never named
// to a witness who does not know it) and no target; its place is where the
// doer stood. Landed on every witness, done or missed. No table reads it
// yet: a guard reacting to seeing something done waits for a use.
const DeedUse = "use"

// deedForSkill is the deed a BEATEN check of one skill lands on its witnesses
// (rpg-project#569, R3 — "the deed is the skill"): Intimidation lands
// [DeedIntimidate], Persuasion lands [DeedPersuade], and every other skill
// lands nothing at all. The second return says whether there is one.
//
// THE SKILL, NOT THE LINE. A line that reads as a threat and rolls
// Performance frightens nobody, and a polite line that rolls Intimidation
// still lands `intimidate` — what the witnesses saw is the check that was
// made, whatever the words were.
//
// THE WORDS ARE THE AUTHORED APPROACH'S, carried as [CheckApproach.Ability]
// writes them (`intimidation`, `persuasion`). This is the one place this
// composition reads that word, and only to choose between the two deed verbs
// it already declares; what the skill MEANS — its modifier, its proficiency,
// the untrained rule — stays in resolution.
func deedForSkill(skill string) (string, bool) {
	switch skill {
	case "intimidation":
		return DeedIntimidate, true
	case "persuasion":
		return DeedPersuade, true
	default:
		return "", false
	}
}

// DeedFled is the verb a creature's own memory of having been made to run
// lands under: what the creature would say happened TO IT when a `flee` entry
// fired (rpg-project#465, ideas/creature-table/design.md §2).
//
// ACTOR IS WHO CAUSED IT, not who ran. That is the rule every deed a `when`
// condition reads keeps — [DeedAttack], [DeedIntimidate] and [DeedPersuade]
// all name the doer in Actor and the creature in Target — and it is what
// makes `away: actor` on the creature's own `time` table run away from the
// one who scared it rather than from itself.
//
// IT LANDS ON THE CREATURE AND NOBODY ELSE ([Encounter.landFled]), which is
// the difference between this verb and the other three. A deed is normally
// what a witness SAW; this one is what the creature KNOWS about itself, and
// telling the room would publish a goblin's private state.
//
// THERE IS NO RUNNING IN IT. The deed is the whole of what `flee` does: the
// verb that scared the creature pays a round on the world clock, and the
// creature's own `time` table reading `fled: { within: N }` is what walks it
// away, for as many rounds as the author wrote.
const DeedFled = "fled"

// DeedFell is the verb a member going down lands under: what a witness
// would say they saw happen when somebody in sight fell (rpg-project#716,
// lane rpg-project#722 D1). It is read by `when: { fell: { within: N } }`,
// with `who: <placement>` to name which member, and is the one deed whose
// condition may name its target ([behavior.WhoDeeds]).
//
// ACTOR IS WHO CAUSED IT, TARGET IS WHO FELL. That is the rule every verb
// here keeps — [DeedAttack], [DeedIntimidate], [DeedPersuade] and [DeedFled]
// all name the doer in Actor — so `away: actor` on a `fell` row runs from
// the one who dropped the king, and `as: actor` reads a fall the creature
// caused. The cause is the last attack landed on the fallen in the verb that
// noticed the fall ([Encounter.landFell]). A fall no attack in that verb
// explains (a death save, a hazard, a fall noticed at a turn boundary) has
// no doer this composition knows, and is filed as the fallen's own: the
// actor keys the subject a deed is held under, so it cannot be empty.
//
// TESTIMONY, NEVER A WORLD FLAG (D1). It lands on every member whose sight
// reaches the fallen's cell when the fall is noticed, through the same door
// every deed goes through, so a witness who could not see who did it holds
// a fall naming no actor, and a loyalist in the far wing holds nothing at
// all. A row reads only what its own creature holds; there is no `down`
// leaf inside `when` that could not be wrong.
//
// FILED BY WHO FELL (ruled on rpg-project#716): the deeds channel keys a fall
// by its target as well as its actor ([deed.FiledUnder]), so a hero who drops
// the king and then a loyalist leaves every witness holding both.
//
// ONE DOWN BEAT, ONE FALL. It lands where the down beat is written
// ([Encounter.noticeDown]), so the story's ledger that keeps a death from
// being told twice keeps it from being witnessed twice.
//
// WHILE THE BEAT IS RETAINED, and that is the limit. The ledger is the
// RETAINED story, so under a bounded [SetupInput.Retention] a down beat that
// ages out is told again, and its fall lands again: freshly stamped, filed as
// the fallen's own (no blow in that verb explains it), told to whoever sees
// the body then. The session host runs unbounded, so no live run meets it; a
// told-ledger retention cannot trim is rpg-toolkit#2158.
const DeedFell = deed.VerbFell

// DeedRelation is how a creature stands to a deed: it did it, it was done
// to it, or it was done by someone else to someone else. A row's deed
// condition reads one of them ([DeedScope]): the default reads deeds done to
// the creature, `on: ally` deeds done to someone else on its side (which it
// may have done itself), `as: actor` deeds it did.
type DeedRelation string

// The three ways a creature stands to a deed.
const (
	// RelationDoer is the creature that did it (the deed's actor).
	RelationDoer DeedRelation = "doer"
	// RelationTarget is the creature it was done to.
	RelationTarget DeedRelation = "target"
	// RelationOther is any other creature.
	RelationOther DeedRelation = "other"
)

// DeedReach is how a creature in one relation to a deed comes to hold it.
type DeedReach string

// The ways a deed reaches a creature today. A deed that is told would add
// "learned" (word spreading, rpg-project#992); none is told yet.
const (
	// ReachNever: a creature in this relation never holds it.
	ReachNever DeedReach = "never"
	// ReachSaw: it holds it when it saw the deed done (it sees the doer;
	// for a fall, the one who fell), and not otherwise.
	ReachSaw DeedReach = "saw"
	// ReachDid: it always holds it, because it did it; for a fall, even
	// when it cannot see the one who fell ([Encounter.landFell]).
	ReachDid DeedReach = "did"
	// ReachOwn: it always holds it, with no sight asked: the deed is its own
	// ([DeedFled], its own fall).
	ReachOwn DeedReach = "own"
)

// DeedWay is how one deed verb reaches a creature in each relation, beside
// the landing code that makes it so. A test drives a real encounter for each
// verb and checks every member's holding against this record, so the record
// cannot drift from the landing.
type DeedWay struct {
	// Verb is the deed's verb on the deeds channel ([DeedAttack]).
	Verb string
	// Word is the `when` word that reads it ([WhenDeeds]); empty for a verb
	// no row can ask (`use`).
	Word string
	// Doer, Target and Other are how a creature in each relation holds it.
	Doer, Target, Other DeedReach
}

// Reach is how a creature in relation r comes to hold the deed.
func (w DeedWay) Reach(r DeedRelation) DeedReach {
	switch r {
	case RelationDoer:
		return w.Doer
	case RelationTarget:
		return w.Target
	default:
		return w.Other
	}
}

// deedWays is every deed verb this composition lands, and how each reaches
// a creature:
//   - attack ([Encounter.landAttack]): everyone who sees the attacker, the
//     attacker included; the one attacked only if it saw who did it.
//   - intimidate, persuade ([Encounter.landSpokenDeed]): who caught the
//     words and saw the speaker, the speaker included.
//   - use ([Encounter.Interact]): who saw the doer; no one is its target.
//   - fled ([Encounter.landFled]): the one that ran, and nobody else; its
//     actor is who made it run, and is never told.
//   - fell ([Encounter.landFell]): who sees the one who fell; the one who
//     fell; and its cause, even unseen.
var deedWays = []DeedWay{
	{Verb: DeedAttack, Word: "attacked", Doer: ReachDid, Target: ReachSaw, Other: ReachSaw},
	{Verb: DeedIntimidate, Word: "intimidated", Doer: ReachDid, Target: ReachSaw, Other: ReachSaw},
	{Verb: DeedPersuade, Word: "persuaded", Doer: ReachDid, Target: ReachSaw, Other: ReachSaw},
	{Verb: DeedUse, Doer: ReachDid, Target: ReachNever, Other: ReachSaw},
	{Verb: DeedFled, Word: "fled", Doer: ReachNever, Target: ReachOwn, Other: ReachNever},
	{Verb: DeedFell, Word: "fell", Doer: ReachDid, Target: ReachOwn, Other: ReachSaw},
}

// DeedWays is every deed verb this composition lands, with how each reaches
// a creature. The slice is a copy.
func DeedWays() []DeedWay {
	return slices.Clone(deedWays)
}

// DeedWayOf is how the deed a `when` word reads reaches a creature; false
// for a word no deed answers.
func DeedWayOf(word string) (DeedWay, bool) {
	for _, w := range deedWays {
		if w.Word != "" && w.Word == word {
			return w, true
		}
	}
	return DeedWay{}, false
}

// NeverTrue is why a deed condition with this word and scope can never be
// true, or "" when it can: a creature in the relation the scope reads never
// holds the deed. `on: ally` reads another's relation or the doer's, and
// `as: actor` the doer's; the default reads the target's, which every `when`
// word reaches.
func NeverTrue(word string, scope DeedScope) string {
	w, ok := DeedWayOf(word)
	if !ok {
		return ""
	}
	switch scope {
	case ScopeActor:
		if w.Doer == ReachNever {
			return fmt.Sprintf("`%s` is held only by the creature it was done to, never by the one who did it, so `as: actor` can never be true", word)
		}
	case ScopeAlly:
		if w.Other == ReachNever && w.Doer == ReachNever {
			return fmt.Sprintf("`%s` is held only by the creature it was done to, so `on: ally` can never be true", word)
		}
	}
	return ""
}

// landFell tells every member whose sight reaches the fallen's cell that it
// fell, naming its cause where the witness could see it ([DeedFell]). The
// fallen witnesses its own fall, the way a target knows it was struck, and
// the cause witnesses what it did. Stamped at the clock's high-water, the
// down beat's own reading.
func (e *Encounter) landFell(fallen MemberID) error {
	cause, ok := e.struckBy[fallen]
	if !ok {
		cause = fallen
	}

	where, witnesses, err := e.audienceOf(fallen)
	if err != nil {
		return err
	}
	if cause != fallen && !slices.Contains(witnesses, cause) {
		if _, member := e.members[cause]; member {
			witnesses = append(witnesses, cause)
		}
	}

	return e.landDeed(DeedFell, cause, fallen, where, witnesses)
}

// landAttack tells every member whose senses reach the actor's cell that
// the actor attacked, through perception's own Report door, in each
// witness's terms (mind/behavior rule A4: a deed is landed where the fact
// is known and nowhere else, and a recorded outcome is where an attack is
// known).
//
// A deed names one target. When an outcome has several, the first in
// sorted order is the one named; the others are the outcome beat's to
// tell. No use case has paid for more than one yet.
//
// A SPELL COMES THROUGH HERE TOO (rpg-project#493, R5; [hostileIntent]).
// [Encounter.RecordTrain]'s struck and missed kinds are one door and
// [Encounter.RecordCast] is the other, and the cast's door is not any one of
// its arms: a spell attack, a save asked against a harmful effect, and a
// delivery that lands its harm with no gate at all each land the same
// [DeedAttack] on the same recipient, so `attacked: { within: N }` and the
// `attacker` selector see a spell however it arrived. The verb is the same
// because the testimony is: a witness saw somebody try to hurt somebody.
//
// THE AGGRESSION LAW RUNS FIRST (rpg-project#493, R3; turning.go): hostile
// intent across a neutral pair makes it hostile, and it has to make it
// hostile BEFORE this testimony lands, or the very pick the deed provokes
// reads `enemy: none` on a camp that is already at war. The audience is asked
// afterwards for the same reason it is asked at all — a fight forming is a
// sight refresh, and the witnesses of the deed are the ones there are now.
//
// A SWING FROM THE DROP STARTS THE FIGHT, A CAST NOT YET (rpg-project#2066,
// under #785 R3; [deedBlow]). swing is true for a recorded strike or miss:
// its blow is a contact, so the pair forms (or joins) a fight whether the
// target saw it coming or not. A cast passes false and keeps the path it had:
// hostile casts are out of this first version, and an area cast's recipients
// would each land a deed of their own, so the first would form the fight and
// the rest join it uncaught, where one formation for the whole cast is owed.
//
// AN UNTOLD TARGET'S DEED IS ITS OWN (rpg-project#1949, ruling 22a;
// [CastTargetResult.Untold]). untold is true for a cast's recipient the
// caster cannot perceive: the law turns its pair and the blow lands as for
// any target, and the testimony lands on the target alone, when it is a
// witness. Every other witness, the caster included, would hold a deed
// naming a creature nobody is told of.
func (e *Encounter) landAttack(actor MemberID, targets []MemberID, swing, untold bool) error {
	var target MemberID
	if len(targets) > 0 {
		target = targets[0]
	}

	var blow *deedBlow
	if swing {
		blow = &deedBlow{actor: actor, target: target}
	}
	unturned := e.stanceTable()
	if err := e.aggression(actor, target, blow, uint64(e.clock.ToData().HighWater)); err != nil {
		return err
	}
	if blow != nil {
		// A pair already hostile has no stance to turn, so nothing formed
		// above: the blow forms its own fight, by the same door — unless the
		// two already share the one fight (a swing inside a fight, or a pair
		// the turning just brought in together), where there is nothing to
		// form and the swing asks nothing more.
		together, err := e.inOneFight(actor, target)
		if err != nil {
			return err
		}
		if !together {
			if err := e.formOnStance(unturned, unturned, blow); err != nil {
				return err
			}
		}
	}
	// A FIGHT IN WHICH BLOWS LAND IS NOT OVER ([ByUnseen]): blind or in the
	// dark, a blow on or by a member of a fight is contact.
	if err := e.blowLanded(actor, target); err != nil {
		return err
	}
	if target != "" && target != actor {
		if e.struckBy == nil {
			e.struckBy = make(map[MemberID]MemberID)
		}
		e.struckBy[target] = actor
	}

	where, witnesses, err := e.audienceOf(actor)
	if err != nil {
		return err
	}
	if untold {
		witnesses = slices.DeleteFunc(witnesses, func(id core.EntityID) bool { return id != target })
	}

	return e.landDeed(DeedAttack, actor, target, where, witnesses)
}

// audienceOf answers where a member is standing and who can see that cell —
// the two facts every deed needs before it can be landed, asked once so
// [Encounter.Speak] can refuse on the audience it is about to land on rather
// than computing it a second time.
func (e *Encounter) audienceOf(actor MemberID) (spatial.Position, []core.EntityID, error) {
	record, ok := e.members[actor]
	if !ok {
		return spatial.Position{}, nil, fmt.Errorf("deed: actor %q: %w", actor, ErrNotMember)
	}

	where, err := e.cellOf(record)
	if err != nil {
		return spatial.Position{}, nil, fmt.Errorf("deed: actor %q: %w", actor, err)
	}

	// THE ONE SIGHT ANSWER (lead ruling on rpg-toolkit#2078): who sees the
	// actor is asked of a [sightReach], as a pass and [Encounter.subjectSeers]
	// ask it, so a watcher a sneaker beat witnesses nothing the sneaker does —
	// no deed, no line, no equip, no rest — and a sight area screens a deed as
	// it screens a sighting. The actor always witnesses its own act.
	reach, err := e.placedSightReach()
	if err != nil {
		return spatial.Position{}, nil, fmt.Errorf("deed: witnesses: %w", err)
	}
	witnesses := make([]core.EntityID, 0, len(reach.positions))
	for _, id := range e.rosterIDs() {
		if _, placed := reach.positions[id]; !placed {
			continue
		}
		if id != actor && !reach.Reaches(perception.Sight, id, actor) {
			continue
		}
		witnesses = append(witnesses, id)
	}

	return where, witnesses, nil
}

// landDeed puts one deed on every witness, at the clock's high-water mark.
//
// THE VERB IS THE CALLER'S, and so is the audience. Every deed this
// composition publishes goes through here, so "a witness keeps an actor's
// latest deed only" and the clock reading a deed is stamped with are one
// answer rather than one per verb.
func (e *Encounter) landDeed(
	verb string, actor, target MemberID, where spatial.Position, witnesses []core.EntityID,
) error {
	return e.landDeedAt(verb, actor, target, where, witnesses, uint64(e.clock.ToData().HighWater))
}

// landSpokenDeed lands a deed a line did — intimidated, persuaded, deceived
// — on whoever caught its words, and wakes only those of them who listen for
// it (rpg-project#933): the deed says the line worked, which is the verdict,
// and a verdict travels with the words. One who only saw the line said, or
// only heard a voice, holds nothing of it and is not woken by it.
func (e *Encounter) landSpokenDeed(
	verb string, actor, target MemberID, where spatial.Position, catchers []MemberID, at uint64,
) error {
	if err := stage.Land(&stage.LandInput{
		Store:     memberReportStore{e},
		Deed:      deed.Deed{Verb: verb, Actor: actor, Target: target, Where: where.String()},
		Witnesses: catchers,
		At:        at,
	}); err != nil {
		return fmt.Errorf("deed: %w", err)
	}
	named := machine.Beat(deedPrefix + deedWord(verb))
	for _, b := range []machine.Beat{named, beatDeed} {
		if b == deedPrefix || !e.listened(b) {
			continue
		}
		for _, id := range catchers {
			if id == actor {
				continue // the doer is not woken by its own deed
			}
			if _, ok := e.listensFor(id, b); !ok {
				continue
			}
			cell := where
			e.land(wakeBeat{Beat: b, Cell: &cell, Subject: actor, Member: id, At: at})
		}
	}

	return nil
}

// landDeedAt is [Encounter.landDeed] with the stamp named rather than read.
//
// THE STAMP IS THE CAUSE'S, NOT THE LANDING'S. A verb reads the clock once at
// its start and every beat and deed it produces carries that one reading, so
// a verb that advances the world clock on its way out cannot leave its own
// deed stamped a round after the thing that caused it. Every caller that has
// a reading in hand passes it; landDeed is the name for "now".
func (e *Encounter) landDeedAt(
	verb string, actor, target MemberID, where spatial.Position, witnesses []core.EntityID, at uint64,
) error {
	if err := stage.Land(&stage.LandInput{
		Store:     memberReportStore{e},
		Deed:      deed.Deed{Verb: verb, Actor: actor, Target: target, Where: where.String()},
		Witnesses: witnesses,
		At:        at,
	}); err != nil {
		return fmt.Errorf("deed: %w", err)
	}
	// AND FOR WHOEVER LISTENS FOR DEEDS (rpg-project#766 S4), within the
	// scope their state names of where it was done (wakebeats.go).
	e.landDeedBeat(verb, actor, where, at)

	return nil
}
