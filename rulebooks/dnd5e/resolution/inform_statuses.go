// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// informOnStatuses refuses a call with no game: every call is on the
// statuses path.
//
// Errors: [ErrNoGame].
func informOnStatuses(in *InformAttackInput) error {
	if in.Game == nil {
		return fmt.Errorf("%w: every call is given the game", ErrNoGame)
	}
	return nil
}

// informStatuses is [InformAttack] on the statuses path: the preview (design
// F, law 14). Every status in the actor's view is asked with [status.Held]'s
// Ask, the walk the strike's hearing makes, and never heard, so a row that
// applies here is a do the strike joins with the same facts and a row that
// depends here is one the strike refuses.
//
// What is asked, all from what the actor knows (K1, K4):
//   - the actor's own statuses, loaded from its sheet through Game, hear the
//     declared attack ([status.DeclaresAttack], which says what the attempt
//     ends: Sanctuary's ward), the attack ([status.Attack]), its own d20
//     ([status.Rolled]) and its damage ([status.Damage]): once with no
//     target (StatusRows) and once per candidate (StatusRowsByTarget);
//   - the candidate's statuses as the actor SAW them, each given again from
//     Game by its id under the link it was seen with, hear being attacked
//     ([status.Attacked]) and each kind of damage the attack deals
//     ([status.Damaged]) (StatusRowsHeldByTarget);
//   - every other sighted creature's seen statuses hear the candidate
//     attacked ([status.OtherAttacked]), a protector's moment
//     (StatusRowsOthersByTarget).
//
// Each holder's events are one moment, read by one [status.Rows] call: a
// row carries its ID, Detail, To, Takes and State as the root wrote them.
// A row for an effect the moment did not ask ([status.NotBearing]: Dodging's
// harder-to-hit on its holder's own swing) is in StatusRows alone, never in
// StatusRowsByTarget or StatusRowsOthersByTarget: a bystander's list is
// only what hears the candidate attacked. The candidate's own seen list
// (StatusRowsHeldByTarget) keeps its NotBearing rows.
//
// The facts are the facts maker's over an information frame built from
// Observed alone; a fact the actor does not know is left out and its "when"
// depends. Damage has not been rolled, so the number damage and the fact
// critical are left out. Whether the roll has advantage is cancelled from the
// applying mode rows ([status.Cancel]) and left out when it is not settled: a
// row that would push it depends, an offer that could (a protector's or a
// warding flare's choice) applies or depends, the candidate's or a sighted
// bystander's holdings are unknown, a seen status cannot be given again, or
// there is no target. A do whose number is missing is shown as depending,
// with the reason ([status.FillFor]).
//
// A seen status is given again with what it was given with when the
// sighting carries that ([sightedGiven]); one that cannot be given again
// (a hole or a size its giving filled, and the sighting does not carry it)
// is one depending row, naming why.
//
// Errors: a saved status the game refuses; an empty or repeated target; an
// information frame that fails validation.
func informStatuses(in *InformAttackInput) (*InformAttackOutput, error) {
	p, err := newPreview(in)
	if err != nil {
		return nil, err
	}
	rows, err := p.untargetedRows()
	if err != nil {
		return nil, err
	}
	out := &InformAttackOutput{
		StatusRows:               rows,
		StatusRowsByTarget:       make(map[string][]status.Row, len(in.Targets)),
		StatusRowsHeldByTarget:   make(map[string][]status.Row, len(in.Targets)),
		StatusRowsOthersByTarget: make(map[string][]status.Row, len(in.Targets)),
	}
	for _, target := range in.Targets {
		if target == "" {
			return nil, fmt.Errorf("inform attack: an empty target")
		}
		if _, repeated := out.StatusRowsByTarget[target]; repeated {
			return nil, fmt.Errorf("inform attack: target %q appears twice", target)
		}
		got, err := p.against(target)
		if err != nil {
			return nil, err
		}
		out.StatusRowsByTarget[target] = got.mine
		out.StatusRowsHeldByTarget[target] = got.theirs
		out.StatusRowsOthersByTarget[target] = got.others
	}
	return out, nil
}

// preview is one call on the statuses path: the input, the actor alone as a
// cast (its sheet is the only one a preview may read), what the actor holds,
// and what each sighted member was seen holding.
type preview struct {
	in   *InformAttackInput
	cast *Participants
	held status.Held
	seen map[string]seenHeld
}

// sightedGiven is what a sighting row says its status was given with: the
// saved [status.Data] With as [status.GivenKey] writes it (link left out,
// the row's source carries it), "" when it was given with nothing.
func sightedGiven(seen encounter.SeenStatus) string { return seen.Given }

// seenHeld is what one sighted member was seen holding: the statuses given
// again from the game, whether its holdings are known at all, and a
// depending row for each seen status that could not be given again.
type seenHeld struct {
	held    status.Held
	known   bool
	refused []status.Row
}

// newPreview loads the actor's statuses from its own sheet and what every
// sighted member was seen holding, each given again with what its row says
// it was given with ([sightedGiven]). It is only reached on the statuses path
// ([informOnStatuses]).
//
// Errors: a saved status the game refuses.
func newPreview(in *InformAttackInput) (*preview, error) {
	actor := in.Actor.GetID()
	cast := &Participants{
		characters: map[string]*character.Character{actor: in.Actor},
		order:      []string{actor},
	}
	if err := loadCourier(cast, in.Game); err != nil {
		return nil, fmt.Errorf("inform attack: %w", err)
	}
	p := &preview{in: in, cast: cast, held: cast.courier.heldBy(actor), seen: map[string]seenHeld{}}
	for _, member := range in.Observed.Members {
		id := string(member.ID)
		if id == actor {
			continue
		}
		got, err := p.seenHolding(id, member.Statuses)
		if err != nil {
			return nil, err
		}
		p.seen[id] = got
	}
	return p, nil
}

// seenHolding is what member was seen holding (sighting), each status given
// again from the game by its id under the link it was seen with, with what
// the sighting says it was given with when it says ([sightedGiven]). A
// nil sighting observed nothing: the holdings are unknown. A status that
// cannot be given again is a depending row in a player's words, never the
// refusal's own text: one the game no longer has
// ([status.WhyNoLongerKnown]), one seen without what only a giving
// supplies ([status.WhyNotGiven]), and one whose given does not read
// ([status.WhyCannotRead]).
//
// It is only reached with a game ([informOnStatuses]). A sighting naming
// what the game does not have is one depending row, as any status the
// game no longer knows ([status.WhyNoLongerKnown]).
func (p *preview) seenHolding(member string, sighting *encounter.StatusSet) (seenHeld, error) {
	if sighting == nil {
		return seenHeld{}, nil
	}
	out := seenHeld{known: true}
	prefix := status.RefOf("").String()
	rulebook := status.Rulebook() // built once per sighting, not once per key
	for at, key := range sighting.Statuses {
		id, _ := strings.CutPrefix(key.StatusRef, prefix)
		if p.in.Game.Quiet(id) {
			// A status no player is told of is no sighting: it has no row,
			// depending or not, and its name is said nowhere. A sighting
			// carries an id and no copy, so this is the game's word on the
			// id ([status.Game.Quiet]).
			continue
		}
		title, holder := status.TitleOf(rulebook, id), p.cast.nameOf(member)
		refused := func(why string) {
			out.refused = append(out.refused, status.UnreadRow(&status.UnreadInput{
				Who: member, Status: id, Link: key.Link, At: at, Title: title, Why: why,
			}))
		}
		if !p.in.Game.Has(id) {
			refused(status.WhyNoLongerKnown(title, holder))
			continue
		}
		var with map[string]any
		if written := sightedGiven(key); written != "" {
			if err := json.Unmarshal([]byte(written), &with); err != nil {
				refused(status.WhyCannotRead(title, holder))
				continue
			}
		}
		given, err := p.in.Game.Give(&status.GiveInput{ID: id, With: with})
		if errors.Is(err, status.ErrNothingGiven) {
			refused(status.WhyNotGiven(holder))
			continue
		}
		if err != nil {
			refused(status.WhyCannotRead(title, holder))
			continue
		}
		st := given.Status
		st.Link = key.Link
		out.held = append(out.held, st)
	}
	return out, nil
}

// frame is the information frame for target ("" for none).
func (p *preview) frame(target string) (contributions.Frame, error) {
	framed, err := informationFrame(&informationFrameInput{
		Observed: p.in.Observed, Attack: p.in.Attack, Target: target,
		ActorClassLevels: p.in.Actor.ClassLevels(),
	})
	if err != nil {
		return contributions.Frame{}, err
	}
	return framed.Frame, nil
}

// untargetedRows is the actor's rows with no target: one moment
// ([moment]) of its answers to declares_attack, the attack, its own d20
// ([preview.rolledEvent]) and the damage with its mode unknown. Rows for
// what the moment did not ask ([status.NotBearing]) stay: this is the one
// list that shows what the actor's statuses carry beyond the swing.
//
// Errors: an information frame that fails validation.
func (p *preview) untargetedRows() ([]status.Row, error) {
	frame, err := p.frame("")
	if err != nil {
		return nil, err
	}
	m := p.moment(p.in.Actor.GetID(), p.held)
	m.ask(p.attackerEvent(status.DeclaresAttack, frame, ""))
	m.ask(p.attackerEvent(status.Attack, frame, ""))
	m.ask(p.rolledEvent(frame))
	m.ask(p.attackerEvent(status.Damage, frame, ""))
	return m.rows(), nil
}

// rolledEvent is the actor's own attack's d20 as it is heard before its
// outcome ([status.Rolled], roll_kind attack): an offer a held status makes
// after the roll — a Bardic Inspiration die — is a later choice the attack
// carries, so it is a row before the dice fall. The face is not known, so
// the number roll is left out and a when that reads it depends.
func (p *preview) rolledEvent(frame contributions.Frame) generic.Event {
	base := p.attackerEvent(status.Attack, frame, "")
	facts := maps.Clone(base.Facts)
	facts[status.FacetRollKind] = status.RollAttack
	return generic.Event{Subject: status.Rolled, Facts: facts, Numbers: base.Numbers}
}

// moment is one holder's events at one preview, gathered for one
// [status.Rows] call: each event previewed ([previewAsk]), its subject
// asked, its answers and what it would end kept in order. Rows are read
// once per holder, never once per event, so a status's rows are grouped
// under it and an effect a later event asks is not shown as not bearing.
type moment struct {
	in   status.RowsInput
	game *status.Game
}

// moment is an empty moment for who holding held, with who's own numbers
// ([statusHolderNumbers], the ones its events carry; none for a holder
// with no sheet in the cast), so a row the moment did not ask still says
// its number from them or from what its status was given with (Darkvision's
// feet).
func (p *preview) moment(who string, held status.Held) *moment {
	return &moment{in: status.RowsInput{Who: who, Held: held, Numbers: statusHolderNumbers(p.cast, who)}, game: p.in.Game}
}

// ask previews e against the moment's held statuses and keeps what it
// said; it returns the answers, for a caller that weighs them (the mode).
func (m *moment) ask(e generic.Event) []status.Answer {
	said, gone := previewAsk(m.in.Held, e)
	m.in.Asked = append(m.in.Asked, e.Subject)
	m.in.Answers = append(m.in.Answers, said...)
	m.in.Gone = append(m.in.Gone, gone...)
	return said
}

// rows is the moment's rows as a preview shows them ([previewRows]).
func (m *moment) rows() []status.Row { return previewRows(m.game, &m.in) }

// previewed is one candidate's rows: the actor's own (without the rows for
// what the moment did not ask, which the untargeted list carries), the
// candidate's seen statuses', and every other sighted creature's, each
// holder's read as one moment ([moment]).
type previewed struct {
	mine, theirs, others []status.Row
}

// against is the rows for target: [previewQuestions] asked in the strike's
// order, each answer a row under its holder.
//
// Errors: an information frame that fails validation; an event that cannot
// be built.
func (p *preview) against(target string) (previewed, error) {
	frame, err := p.frame(target)
	if err != nil {
		return previewed{}, err
	}
	asked, err := p.questions(frame, target)
	if err != nil {
		return previewed{}, err
	}
	seen := p.seen[target]
	settled := seen.known && len(seen.refused) == 0
	for _, member := range p.in.Observed.Members {
		id := string(member.ID)
		if id == frame.Actor || id == target {
			continue
		}
		if bystander := p.seen[id]; !bystander.known || len(bystander.refused) > 0 {
			settled = false
		}
	}

	actor := p.in.Actor.GetID()
	mine, theirs := p.moment(actor, p.held), p.moment(target, seen.held)
	var bystanders []*moment
	pushes := make([][]status.Answer, 0, len(asked))
	for _, q := range asked {
		switch q.holder {
		case frame.Actor:
			pushes = append(pushes, mine.ask(q.event))
		case target:
			pushes = append(pushes, theirs.ask(q.event))
		default:
			m := p.moment(q.holder, q.held)
			pushes = append(pushes, m.ask(q.event))
			bystanders = append(bystanders, m)
		}
	}
	mode := generic.Value("")
	if settled {
		mode = settledMode(pushes...)
	}

	mine.ask(p.rolledEvent(frame))
	mine.ask(p.attackerEvent(status.Damage, frame, mode))
	for _, e := range p.damagedEvents(frame, mode) {
		theirs.ask(e)
	}
	out := previewed{
		mine:   slices.DeleteFunc(mine.rows(), notBearing),
		theirs: append(theirs.rows(), seen.refused...),
	}
	for _, m := range bystanders {
		out.others = append(out.others, slices.DeleteFunc(m.rows(), notBearing)...)
	}
	return out, nil
}

// seenTargetHolds sets target_holds as the actor saw target before she
// strikes: for every id the game's statuses ask ([courier.asksHolding])
// that a player is told of, yes when target was seen holding it and no
// when its holdings were seen without it. Left out, so a when that asks
// depends, are: every id when target's holdings were not seen; an id
// whose sighted copy could not be given again (its row depends already);
// and every id no player is told of ([status.Game.Quiet]), which no
// sighting carries ([preview.seenHolding]), so a preview never says
// whether the target holds a quiet status, yes or no: the actor learns
// that only by striking ([statusTargetHolds]).
func (p *preview) seenTargetHolds(facts generic.Facts, target string) {
	seen := p.seen[target]
	if target == "" || !seen.known {
		return
	}
	var told []string
	for _, id := range p.cast.courier.asksHolding() {
		unread := slices.ContainsFunc(seen.refused, func(r status.Row) bool { return r.Status == id })
		if !unread && !p.in.Game.Quiet(id) {
			told = append(told, id)
		}
	}
	maps.Copy(facts, status.TargetHoldsFacts(told, seen.held))
}

// notBearing is whether r is a row for an effect its moment did not ask
// ([status.NotBearing]).
func notBearing(r status.Row) bool {
	return r.State == status.NotBearing
}

// previewQuestion is one event the preview asks before the d20: the strike
// phase it stands for, who hears it and what they were seen (or are known)
// to hold.
type previewQuestion struct {
	phase  strikePhase
	holder string
	held   status.Held
	event  generic.Event
}

// questions is what the preview asks of an attack at target, before the
// d20, in the strike's own order ([strikeBeforeTheDie]): declares_attack and
// attack at the actor, attacked and attack_proceeds at the target, and
// other_attacked at every other sighted creature seen holding a status, in
// sighting order. A bystander whose hands were seen has the fact shield
// from them ([previewShield]); one whose hands were not seen leaves it out.
//
// Errors: an event that cannot be built; a phase this list does not know.
func (p *preview) questions(frame contributions.Frame, target string) ([]previewQuestion, error) {
	in := &statusAttackInput{Frame: frame, Attack: p.in.Attack, Cast: p.cast}
	seen := p.seen[target].held
	var out []previewQuestion
	for _, phase := range strikeBeforeTheDie {
		var (
			holder string
			held   status.Held
			e      generic.Event
			err    error
		)
		switch phase {
		case strikeDeclares:
			holder, held = frame.Actor, p.held
			e, err = statusDeclaresAttackEvent(in)
		case strikeAttacked:
			holder, held = target, seen
			e, err = statusAttackedEvent(in)
		case strikeAttack:
			holder, held = frame.Actor, p.held
			e, err = statusAttackEvent(in)
		case strikeProceeds:
			holder, held = target, seen
			e, err = statusAttackProceedsEvent(in)
		case strikeOthers:
			others, err := p.otherQuestions(in, target)
			if err != nil {
				return nil, err
			}
			out = append(out, others...)
			continue
		default:
			return nil, fmt.Errorf("%w: a preview has no phase %q", ErrBadStep, phase)
		}
		if err != nil {
			return nil, err
		}
		p.seenTargetHolds(e.Facts, target)
		out = append(out, previewQuestion{phase: phase, holder: holder, held: held, event: e})
	}
	return out, nil
}

// otherQuestions is other_attacked at every sighted creature but the actor
// and target that was seen holding a status, in sighting order.
//
// Errors: an event that cannot be built.
func (p *preview) otherQuestions(in *statusAttackInput, target string) ([]previewQuestion, error) {
	var out []previewQuestion
	for _, member := range p.in.Observed.Members {
		id := string(member.ID)
		if id == in.Frame.Actor || id == target {
			continue
		}
		bystander := p.seen[id]
		if len(bystander.held) == 0 {
			continue
		}
		e, err := statusOtherAttackedEvent(in, id)
		if err != nil {
			return nil, err
		}
		previewShield(e.Facts, member.Equipment)
		p.seenTargetHolds(e.Facts, target)
		out = append(out, previewQuestion{phase: strikeOthers, holder: id, held: bystander.held, event: e})
	}
	return out, nil
}

// previewShield sets the fact shield from the hands a sighting saw: yes when
// either hand holds an item the armor table files as a shield, as
// [character.Character.HasShieldEquipped] reads the sheet; no when the hands
// were seen without one. Hands not seen (nil) leave the fact out, and a when
// that reads it depends.
func previewShield(facts generic.Facts, hands *encounter.HeldEquipment) {
	if hands == nil {
		return
	}
	shield := false
	for _, item := range []string{hands.MainHand, hands.OffHand} {
		if a, err := armor.GetByID(armor.ArmorID(item)); err == nil && a.Category == armor.CategoryShield {
			shield = true
		}
	}
	facts[status.FacetShield] = pick(shield, status.Yes, status.No)
}

// attackerEvent is the attack as the actor hears it under subject (attack or
// damage), with frame's target when it is known: the facts maker's attack
// facts, seen and holder_seen from frame, the actor's other hand and armor,
// and its numbers ([statusHolderNumbers], ability_mod, weapon_die). Damage
// adds type, the primary damage's, and mode when it is known; the number
// damage and the fact critical are not known before the roll and are left
// out.
func (p *preview) attackerEvent(subject generic.Subject, frame contributions.Frame, mode generic.Value) generic.Event {
	attack := p.in.Attack
	actor := frame.Actor
	target, _ := frame.Target.Get()
	facts := statusAttackFacts(frame, attack, p.cast)
	setYesNo(facts, status.FacetSeen, frame.Pair(actor, target).Sees)
	if subject != status.Damage {
		setYesNo(facts, status.FacetHolderSeen, frame.Pair(target, actor).Sees)
	}
	statusOtherHand(facts, frame, p.cast)
	statusArmored(facts, p.cast, actor)
	p.seenTargetHolds(facts, target)

	numbers := statusHolderNumbers(p.cast, actor)
	statusAbilityModifier(numbers, frame)
	primary, ok := primaryDamage(attack)
	if ok && attack.Category == combatActions.AttackCategoryWeapon {
		statusWeaponDie(numbers, primary.Dice)
	}
	if subject == status.Damage {
		if ok {
			setDamageType(facts, primary.Type)
		}
		if mode != "" {
			facts[status.FacetMode] = mode
		}
	}
	return generic.Event{Subject: subject, Facts: facts, Numbers: numbers}
}

// damagedEvents is the attack's damage as the target hears it, one
// [status.Damaged] per damage the attack deals: the attack facts, mode when
// known, the damage's type, radiant (whether any damage the attack deals is
// radiant), seen from the target and the target's armor — which, with no
// sheet of the target's, is left out. The number damage and the fact
// critical are not known before the roll and are left out.
func (p *preview) damagedEvents(frame contributions.Frame, mode generic.Value) []generic.Event {
	actor := frame.Actor
	target, _ := frame.Target.Get()
	radiant := status.No
	for _, d := range p.in.Attack.Damage {
		if d.Type == damage.Radiant {
			radiant = status.Yes
		}
	}
	out := make([]generic.Event, 0, len(p.in.Attack.Damage))
	for _, d := range p.in.Attack.Damage {
		facts := statusAttackFacts(frame, p.in.Attack, p.cast)
		if mode != "" {
			facts[status.FacetMode] = mode
		}
		setDamageType(facts, d.Type)
		facts[status.FacetRadiant] = radiant
		setYesNo(facts, status.FacetSeen, frame.Pair(target, actor).Sees)
		statusArmored(facts, p.cast, target)
		p.seenTargetHolds(facts, target)
		out = append(out, generic.Event{
			Subject: status.Damaged, Facts: facts, Numbers: statusHolderNumbers(p.cast, target),
		})
	}
	return out
}

// primaryDamage is the attack's primary damage, as the facts maker reads it
// for weapon_die: the first damage that adds the attack's ability modifier,
// else the first. ok is false for an attack that deals none.
func primaryDamage(attack *combatActions.AttackProfile) (damage.Damage, bool) {
	if len(attack.Damage) == 0 {
		return damage.Damage{}, false
	}
	for _, d := range attack.Damage {
		if d.HasProperty(damage.AddsAttackAbilityModifier) {
			return d, true
		}
	}
	return attack.Damage[0], true
}

// previewAsk is what held answers to e, asked and never heard, and what
// it would end ([status.Held.Preview]'s Gones): each answer's
// dos filled with e's numbers beneath the numbers its status was given with
// ([status.FillFor]). An applying answer whose number is missing is shown as
// depending, with the reason; another answer whose dos do not fill keeps them
// as written.
func previewAsk(held status.Held, e generic.Event) ([]status.Answer, []generic.Gone) {
	if len(held) == 0 {
		return nil, nil
	}
	said, _, gone := held.Preview(e)
	for i, a := range said {
		st, ok := heldNamed(held, a.Status)
		if !ok {
			continue
		}
		filled, err := status.FillFor(st, a.Do, maps.Clone(e.Numbers))
		switch {
		case err == nil:
			said[i].Do = filled
		case a.State == generic.Applies:
			said[i].State, said[i].Why = generic.Depends, err.Error()
		}
	}
	return said, gone
}

// heldNamed is the first status in held called name: the one whose answer
// counts when two of a name overlap.
func heldNamed(held status.Held, name string) (status.Status, bool) {
	for _, st := range held {
		if st.Name == name {
			return st, true
		}
	}
	return status.Status{}, false
}

// settledMode is the attack's mode as the answers settle it: the modes of
// the answers that apply, cancelled ([status.Cancel]); "" (unknown) when an
// answer that would push the mode depends, or when an offer applies or
// depends — its choice, not yet made, may push it (a protector's, a warding
// flare's).
func settledMode(said ...[]status.Answer) generic.Value {
	var pushes []status.Mode
	for _, answers := range said {
		for _, a := range answers {
			if a.State != generic.Applies && a.State != generic.Depends {
				continue
			}
			if len(status.Of[status.Offer](a.Do)) > 0 {
				return ""
			}
			modes := status.Of[status.Mode](a.Do)
			if a.State == generic.Depends && len(modes) > 0 {
				return ""
			}
			if a.State == generic.Applies {
				pushes = append(pushes, modes...)
			}
		}
	}
	return status.Cancel(pushes)
}

// previewRows is [status.Game.Rows] for one holder's moment as a preview
// shows them, said with the call's game (the world's, when the host built
// one), so a world status the sheet shows is named and a quiet one has no
// row: a row that does not
// apply carries no benefit text (its Does is ""), since nothing it would do
// happens; its Why says why not.
func previewRows(game *status.Game, in *status.RowsInput) []status.Row {
	rows := game.Rows(in)
	for i := range rows {
		if rows[i].State == generic.DoesNotApply {
			rows[i].Does = ""
		}
	}
	return rows
}

// nameOf is member's name as a player is shown it: its sheet's name when
// the cast holds one, and its id otherwise (a creature seen but not cast).
func (p *Participants) nameOf(member string) string {
	if ch, ok := p.characters[member]; ok && ch.GetName() != "" {
		return ch.GetName()
	}
	if m, ok := p.monsters[member]; ok && m.Name() != "" {
		return m.Name()
	}
	return member
}
