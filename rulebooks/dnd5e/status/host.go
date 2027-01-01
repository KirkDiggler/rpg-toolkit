// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// The rulebook's readers for a host: what a host (the session, character
// and monster) reads of the statuses a creature holds, without owning a
// rule. A host reads held statuses two ways. By id, with no game: [Find]
// over the saved []Data. By the rulebook's questions: [ReadSheet] over the
// statuses loaded with [Game.LoadHeld].

// Find is the first saved status with that id, and whether there is one.
// What a host needs beyond "held" it reads from the found Data: its Link
// (the giving it belongs to; what a concentrating status keeps up is its
// Link) or its With (the giver is With["giver"], [GiverHole]). It replaces
// the old conditions.HoldsRef and the concentration query.
func Find(saved []Data, id string) (Data, bool) {
	at := slices.IndexFunc(saved, func(d Data) bool { return d.ID == id })
	if at < 0 {
		return Data{}, false
	}
	return saved[at], true
}

// FreeReactions is what every combatant holds from its creation with no
// giving of its own: the opportunity attack, given with nothing. It is the
// one list (the old conditions.FreeReactions); a caller that wants the ids
// reads each Data's ID. Each call returns a new slice.
func FreeReactions() []Data {
	return []Data{{ID: standardOpportunityAttack.Name}}
}

// StatusNames is every rulebook status's title by its id, for a host that
// names a status it does not hold loaded (the old conditions.StatusNames).
// A held status's title is [TitleOf] over what is held.
func StatusNames() map[string]string {
	out := map[string]string{}
	for _, st := range Rulebook() {
		if untoldStatuses[st.Name] == ToldNever {
			continue // No player is told of it ([Game.Quiet]).
		}
		out[st.Name] = cmpTitle(st)
	}
	return out
}

// cmpTitle is st's Title, or its Name when it has none.
func cmpTitle(st Status) string {
	if st.Title != "" {
		return st.Title
	}
	return st.Name
}

// LoadHeld is each saved status loaded from g ([Game.Load]), in order: what
// a creature holds, ready to be asked. It fails on the first that does not
// load, naming its id and place, and on a status held twice whose repeat
// play never keeps ([heldOnce]).
func (g *Game) LoadHeld(saved []Data) (Held, error) {
	held := make(Held, 0, len(saved))
	for i, d := range saved {
		out, err := g.Load(&LoadInput{Saved: d})
		if err != nil {
			return nil, fmt.Errorf("status: held status %d (%q) does not load: %w", i, d.ID, err)
		}
		held = append(held, out.Status)
	}
	if err := heldOnce(held); err != nil {
		return nil, err
	}
	return held, nil
}

// heldOnce refuses held when it holds two of a status whose second giving
// play never keeps: Again Ignore (refused: raging, a guidance die), Again
// Replace (a refresh, which ends the old one, so never leaves two) or
// Again Deepen (exhaustion: a second giving deepens the one held).
// Such a sheet is inconsistent data, and reading it would answer for a
// creature play cannot make, so the read fails closed, naming the status.
// Stack and Overlap statuses are held as many times as given (the
// animated armor's two immunities), and an inert status, whose kind the
// game no longer knows, is never counted.
func heldOnce(held Held) error {
	seen := map[string]bool{}
	for _, st := range held {
		if _, inert := InertOf(st); inert || (st.Again != effects.Ignore && st.Again != effects.Replace && st.Again != effects.Deepen) {
			continue
		}
		if seen[st.Name] {
			return fmt.Errorf("status: %q (%s) is held twice, and a second one is never kept", st.Name, cmpTitle(st))
		}
		seen[st.Name] = true
	}
	return nil
}

// Sourced is one status's flat amount toward a number on the sheet
// (initiative, maximum hit points): the status, its title, and the amount.
type Sourced struct {
	Status, Title string
	Amount        int
}

// Said is a yes/no fact a sheet may leave unsaid: [Unsaid] (the zero
// value) when the sheet does not know, rather than a guessed no.
type Said uint8

const (
	// Unsaid is a fact the sheet does not know: it is left out of the
	// question, so an answer that needs it depends and is refused by name.
	Unsaid Said = iota
	// SaysYes is the fact said yes.
	SaysYes
	// SaysNo is the fact said no.
	SaysNo
)

// SaidOf is b said: SaysYes or SaysNo.
func SaidOf(b bool) Said {
	if b {
		return SaysYes
	}
	return SaysNo
}

// SheetFacts is what a host knows of the creature's own sheet, for the
// sheet's questions: whether it wears armor and has a shield in hand
// ([FacetArmored], [FacetShield], asked on [ArmorClass]; [Unsaid] when the
// sheet does not know, as a stat block's written armor class does not say
// whether armor is in it), its armor class before any status (Sheet: the
// armor's or 10 plus Dexterity, or the stat block's), and its own numbers
// (ability modifiers such as "dex_mod", class levels, "proficiency"),
// which fill what a status reads by name. Speed is its own speed in feet
// before any status (a race's walking speed, a stat block's), asked on
// [Speed] with the same armor facts.
type SheetFacts struct {
	Armored, Shield Said
	Sheet           int
	Speed           int
	Numbers         map[string]int
}

// SheetRead is what a creature's statuses say of its sheet, asked with no
// facts but the thing asked and the sheet's own.
type SheetRead struct {
	// Cannot is, for each of move, act, react, notice, see and speak
	// ([CanMove] and the rest) that is taken away, the statuses that take
	// it, in order ([CannotAny]); react counts what takes acting too. What
	// is not taken is left out.
	Cannot map[effects.Value][]string
	// Seen is how the creature is seen ([SeenFrom] over [Appearance]).
	Seen Seen
	// Compelled is what compels its turn ([CompelledBy] over [Sheet]), nil
	// when nothing does; CompelledBy is the status it came from.
	Compelled   *Compelled
	CompelledBy string
	// Initiative is each status's flat bonus on [Initiative], in the order
	// held.
	Initiative []Sourced
	// MaxHitPoints is each status's flat bonus on [MaxHitPoints], in the
	// order held.
	MaxHitPoints []Sourced
	// ArmorClass is the creature's armor class: [ArmorClassOf] over the
	// facts' Sheet and every answer to [ArmorClass].
	ArmorClass int
	// WithoutSight is how far, in feet, the creature perceives without
	// sight: the most Feet of any [SeesThrough] on [Sight] whose Veil is
	// [VeilAny] (blindsight), 0 when none.
	WithoutSight int
	// Speed is the creature's speed now, with its breakdown: [SpeedOf] over
	// the facts' Speed and every answer to [Speed]. It is what the sheet's
	// speed line, a turn's movement and a Dash's grant read.
	Speed SpeedRead
}

// PassivePerception is the creature's passive Perception as its statuses
// leave it: sheet, the sheet's own score (10 plus its Perception modifier,
// or a stat block's), or zero when a status takes noticing away
// (Cannot[CanNotice]), the same zero a held condition that takes it gives.
// The rule is written once, here, for every kind of creature: a host asks
// the sheet for its number and the statuses for this.
func (r SheetRead) PassivePerception(sheet int) int {
	if r.cannotNotice() {
		return 0
	}
	return sheet
}

// SightFeet is how far the creature perceives as its statuses leave it:
// sheet, the sheet's own range; zero when a status takes noticing away
// (asleep, unconscious: it perceives nothing, blindsight or not); and,
// when a status takes seeing away (blinded, [CanSee]), only as far as it
// perceives without sight ([SheetRead.WithoutSight], blindsight), zero
// when it does not.
func (r SheetRead) SightFeet(sheet int) int {
	switch {
	case r.cannotNotice():
		return 0
	case len(r.Cannot[CanSee]) > 0:
		return r.WithoutSight
	}
	return sheet
}

// cannotNotice is whether a held status takes noticing away.
func (r SheetRead) cannotNotice() bool {
	return len(r.Cannot[CanNotice]) > 0
}

// sheetCans are the things [ReadSheet] asks [Can] about.
var sheetCans = []effects.Value{CanMove, CanAct, CanReact, CanNotice, CanSee, CanSpeak}

// ErrNotInGame is a held status the game reading it does not have: a
// world's status read over [RulebookGame], which only a game with its
// world's list can read. A reader that meets one fails closed and wraps this, so a
// caller can tell "cannot, because a status says so" from "cannot, because
// a status could not be read" with errors.Is. A giving of a world id not
// on the world's list ([Game.Give]) wraps it too, in its own words, since
// nothing is held yet ([errNotOnTheList]).
var ErrNotInGame = errors.New("status: a held status is not the game's")

// ErrBroken is a world status whose entry is on the world's list and does
// not compile, or compiles to something the game cannot hold: every door
// that gives it or asks about giving it ([Game.Give], [Game.RefusesGiving],
// [Game.ForPlaces], [Game.AgainOf], [Game.SayGiven]) refuses with it, in
// the compiler's own words, so a host tells "on the list but broken" from
// "not on the list" ([ErrNotInGame]) and never reads it as nothing to give.
// One already held loads inert ([InertBroken]).
var ErrBroken = errors.New("status: its entry on the world's list does not compile")

// errNotOnTheList is a giving of a world status whose entry is not on the
// game's world list. It reads in its own words, a giving's rather than a
// held status's, and is [ErrNotInGame] to errors.Is.
type errNotOnTheList struct{ id string }

// Error is the words a player reads.
func (e errNotOnTheList) Error() string {
	return fmt.Sprintf("status: no status called %q on the world's list", e.id)
}

// Is makes the giving [ErrNotInGame] to errors.Is.
func (e errNotOnTheList) Is(target error) bool { return target == ErrNotInGame }

// Limits is what a live creature's statuses say with no facts but its own
// numbers: what they take away and what they add to its maximum hit
// points and its initiative. It is the part of [SheetRead] a sheet answers
// for itself in play (can it act, move, notice, speak; its maximum; its
// initiative), with no armor question,
// so a status that needs the sheet's armor does not stop it being read.
type Limits struct {
	// Cannot is, for each of move, act, notice and speak taken away, the
	// statuses that take it, in order, as [SheetRead].Cannot.
	Cannot map[effects.Value][]string
	// Titles is the title a player is shown ([TitleOf]) of each status
	// named in Cannot, by its id.
	Titles map[string]string
	// MaxHitPoints is each status's flat bonus on [MaxHitPoints], in the
	// order held, as [SheetRead].MaxHitPoints.
	MaxHitPoints []Sourced
	// Initiative is each status's flat bonus on [Initiative], in the order
	// held, as [SheetRead].Initiative.
	Initiative []Sourced
}

// ReadLimits loads saved over g ([Game.LoadHeld]) and asks the held
// statuses for their [Limits], each answer's steps filled from numbers. A
// held status that is not the rulebook's and cannot play in g (gone from
// the world's list, changed, broken or clashing) loads inert and adds
// nothing: one creature's stale status never refuses a verb that reads
// her. It fails on a rulebook status that does not load; on an answer
// that Depends; and on a bonus on maximum hit points with dice, as
// [ReadSheet] does. Out of play, where no game is handed, read with
// [RulebookLimits].
func (g *Game) ReadLimits(saved []Data, numbers map[string]int) (Limits, error) {
	held, err := g.LoadHeld(saved)
	if err != nil {
		return Limits{}, err
	}
	return readLimits(held, numbers)
}

// readLimits is held's [Limits], its steps filled from numbers.
func readLimits(held Held, numbers map[string]int) (Limits, error) {
	out := Limits{Cannot: map[effects.Value][]string{}}
	ask := func(e effects.Event) ([]Answer, error) { return askSheet(held, e, numbers) }
	for _, what := range sheetCans {
		answers, err := ask(effects.Event{Subject: Can, Facts: effects.Facts{FacetWhat: what}})
		if err != nil {
			return Limits{}, err
		}
		if taken, by := CannotAny(answers, what); taken {
			out.Cannot[what] = by
			for _, id := range by {
				if out.Titles == nil {
					out.Titles = map[string]string{}
				}
				out.Titles[id] = TitleOf(held, id)
			}
		}
	}
	var err error
	if out.MaxHitPoints, err = sourced(held, MaxHitPoints, ask); err != nil {
		return Limits{}, err
	}
	if out.Initiative, err = sourced(held, Initiative, ask); err != nil {
		return Limits{}, err
	}
	return out, nil
}

// ReadSheet asks held the sheet's questions: [Can] for move, act, notice
// and speak, [Appearance], [Sheet], [Initiative], [MaxHitPoints] and
// [ArmorClass] and [Speed], each with the facts [QuestionFacts] builds
// from facts: FacetWhat alone on Can, FacetArmored and FacetShield on
// ArmorClass and Speed, each left out when [Unsaid], and none on the rest. Each answer's steps are filled from the
// facts' Numbers with the numbers its own status was given over them
// ([FillFor]). It fails
// on an answer that Depends (law 9: a sheet question has no facts to give,
// so a status that needs one cannot be read here), naming the status, the
// question and the missing fact; on an answer that does not fill; and on a
// bonus on initiative or maximum hit points with dice, which a sheet
// cannot show as one number; as [ArmorClassOf] does; and as [SpeedOf]
// does.
func ReadSheet(held Held, facts SheetFacts) (SheetRead, error) {
	limits, err := readLimits(held, facts.Numbers)
	if err != nil {
		return SheetRead{}, err
	}
	out := SheetRead{Cannot: limits.Cannot, MaxHitPoints: limits.MaxHitPoints, Initiative: limits.Initiative}
	ask := func(e effects.Event) ([]Answer, error) { return askSheet(held, e, facts.Numbers) }
	answers, err := ask(effects.Event{Subject: Appearance})
	if err != nil {
		return SheetRead{}, err
	}
	out.Seen = SeenFrom(answers)
	if answers, err = ask(effects.Event{Subject: Sheet}); err != nil {
		return SheetRead{}, err
	}
	if c, by, ok := CompelledBy(answers); ok {
		out.Compelled, out.CompelledBy = &c, by
	}
	if answers, err = ask(effects.Event{Subject: ArmorClass, Facts: QuestionFacts(ArmorClass, facts)}); err != nil {
		return SheetRead{}, err
	}
	var said []Do
	for _, a := range answers {
		if a.State == effects.Applies {
			said = append(said, a.Do...)
		}
	}
	if out.ArmorClass, err = ArmorClassOf(facts.Sheet, said, facts.Numbers); err != nil {
		return SheetRead{}, fmt.Errorf("status: armor class: %w", err)
	}
	if answers, err = ask(effects.Event{Subject: Speed, Facts: QuestionFacts(Speed, facts)}); err != nil {
		return SheetRead{}, err
	}
	var speedSaid []SpeedSaid
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		for _, d := range a.Do {
			speedSaid = append(speedSaid, SpeedSaid{Status: a.Status, Title: answerTitle(held, a), Do: d})
		}
	}
	speed, err := SpeedOf(&SpeedInput{Base: facts.Speed, Said: speedSaid})
	if err != nil {
		return SheetRead{}, err
	}
	out.Speed = *speed
	sight, err := sightSays(held)
	if err != nil {
		return SheetRead{}, err
	}
	out.WithoutSight = reachThrough(Of[SeesThrough](sight), VeilAny)
	return out, nil
}

// sourced is each status's flat bonus on subject, in the order held, with
// its title; a status whose bonuses come to nothing is left out.
func sourced(held Held, subject effects.Subject, ask func(effects.Event) ([]Answer, error)) ([]Sourced, error) {
	answers, err := ask(effects.Event{Subject: subject})
	if err != nil {
		return nil, err
	}
	var out []Sourced
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		t := Tally(Of[Bonus](a.Do))
		if len(t.Dice)+len(t.Kept)+len(t.Minus)+len(t.Typed) > 0 {
			return nil, fmt.Errorf("status: %q answers %s with dice or a typed bonus, which a sheet cannot show as one number", a.Status, subject)
		}
		if t.Amount == 0 {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Status == a.Status {
			out[n-1].Amount += t.Amount
			continue
		}
		out = append(out, Sourced{Status: a.Status, Title: answerTitle(held, a), Amount: t.Amount})
	}
	return out, nil
}

// askHeld is held's answers to e, each answer that applies or depends
// with its steps filled from numbers with the numbers its own status was given over them
// ([FillFor]). It is the one loop every sheet read asks through: the sheet's
// own questions ([askSheet]) and the roll's check ([Game.ReadCheck]).
// Held.Ask says once for each effect on e's subject, status by status in
// order, so each answer is matched to the status that said it by walking
// held the same way; the leaf says every ending whose When depends after
// the effects' answers, and those are returned after them. An answer that
// Depends is returned filled (so what it would do can be said), for the
// asker to rule on. A read that
// cannot be made is an error: an answer that does not fill, and more
// effects than answers.
//
// A status no player is told of ([Game.Quiet]) answers nothing ([Decode]
// refuses an answer on it), so it says nothing here and no asker names it.
func askHeld(held Held, e effects.Event, numbers map[string]int) ([]Answer, error) {
	answers := held.Ask(e)
	at := 0
	for _, st := range held {
		for _, effect := range st.Effects {
			if !slices.Contains(effect.On, e.Subject) {
				continue
			}
			if at >= len(answers) {
				return nil, fmt.Errorf("status: %q has more effects on %s than answers", st.Name, e.Subject)
			}
			a := &answers[at]
			at++
			if a.State != effects.Applies && a.State != effects.Depends {
				continue
			}
			filled, err := FillFor(st, a.Do, numbers)
			if err != nil {
				return nil, fmt.Errorf("status: %q on %s: %w", st.Name, e.Subject, err)
			}
			a.Do = filled
		}
	}
	return answers, nil
}

// askSheet is [askHeld] for one of the sheet's own questions, which the
// sheet asks with every fact it is ever asked with ([askedWith]): no later
// roll asks it again with more, so what the sheet reads is the answer, and
// there is nothing to leave to a roll. An answer or an ending that Depends
// there is a broken read, and an error naming the status and the fact.
// [Game.Check] refuses such an effect in a game before it is held (it
// narrows the question by a fact the question is never asked with), so only
// a held list built outside a game reaches this refusal.
func askSheet(held Held, e effects.Event, numbers map[string]int) ([]Answer, error) {
	answers, err := askHeld(held, e, numbers)
	if err != nil {
		return nil, err
	}
	for _, a := range answers {
		if a.State != effects.Depends {
			continue
		}
		if a.Ending {
			return nil, fmt.Errorf("status: %q cannot be read on the sheet: its ending %q on %s depends: %s", a.Status, a.Effect, e.Subject, a.Why)
		}
		return nil, fmt.Errorf("status: %q cannot be read on the sheet: its %q on %s depends: %s", a.Status, a.Effect, e.Subject, a.Why)
	}
	return answers, nil
}

// yesOrNo is b as a yes/no fact value.
func yesOrNo(b bool) effects.Value {
	if b {
		return Yes
	}
	return No
}

// WieldFacts is the weapon attack being assembled, as the [Wield] question
// needs it: the hand it is made from (Slot, [FacetSlot]), the weapon's item
// id (Item, [FacetItem]; empty for an unarmed strike), whether it is an
// unarmed strike ([FacetUnarmed]) and whether the weapon is a monk weapon
// ([FacetMonkWeapon]). Every facet is set, an empty Slot or Item as the
// empty value, so a status that asks after a hand or an item does not
// apply to an attack made without one rather than depending on it.
type WieldFacts struct {
	Slot, Item          string
	Unarmed, MonkWeapon bool
}

// SourcedUse is one status's [Use] for a weapon attack: the status, its
// title, and its Use, filled.
type SourcedUse struct {
	Status, Title string
	Use           Use
}

// ReadWield asks held [Wield] with facts and returns one [SourcedUse] per
// status that applies, in the order held: each status's own Uses taken as
// one ([UseOf]), filled from numbers with the numbers the status was given
// over them ([FillFor]). It is ReadSheet's twin for the attack assembly,
// which needs to see who offered what: [UseOf] over every answer folds
// two statuses' offers only when they are the same, and refuses competing
// ones (Martial Arts and Shillelagh on one club), which are the player's
// pick. It fails on an
// answer that depends on a fact, naming the status, on an answer that
// does not fill, and on one status whose own Uses set different dice
// ([*UseConflict]).
func ReadWield(held Held, facts WieldFacts, numbers map[string]int) ([]SourcedUse, error) {
	answers, err := askSheet(held, effects.Event{Subject: Wield, Facts: effects.Facts{
		FacetSlot:       effects.Value(facts.Slot),
		FacetItem:       effects.Value(facts.Item),
		FacetUnarmed:    yesOrNo(facts.Unarmed),
		FacetMonkWeapon: yesOrNo(facts.MonkWeapon),
	}}, numbers)
	if err != nil {
		return nil, err
	}
	var out []SourcedUse
	var uses []SourcedUse
	flush := func() error {
		if n := len(out); n > 0 {
			use, err := UseOf(uses)
			if err != nil {
				return err
			}
			out[n-1].Use = use
		}
		uses = nil
		return nil
	}
	for _, a := range answers {
		if a.State != effects.Applies {
			continue
		}
		said := Of[Use](a.Do)
		if len(said) == 0 {
			continue
		}
		if n := len(out); n == 0 || out[n-1].Status != a.Status {
			if err := flush(); err != nil {
				return nil, err
			}
			out = append(out, SourcedUse{Status: a.Status, Title: answerTitle(held, a)})
		}
		for _, u := range said {
			uses = append(uses, SourcedUse{Status: a.Status, Title: out[len(out)-1].Title, Use: u})
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return out, nil
}

// StatusRow is one line a sheet shows for one held status: its ref
// ([RefOf]), what a player is shown ([TitleOf] and its Detail), who gave it
// (its With[[GiverHole]], empty when none was named), what it came from
// (its With[[FromHole]] as an [Origin], the zero Origin when none was
// recorded), the spell a
// concentrating status keeps up (its [ConcentratingSpellName], empty for
// every other status), what each of its resources has left (nil when it
// has none), and what its effects do, one entry per effect that does
// something, as "<effect>: <words>" in [SayDo]'s words, the words [Rows]
// uses.
type StatusRow struct {
	Ref           *core.Ref
	Title, Detail string
	Giver         string
	From          Origin
	// Inert is why the status loaded inert ([InertOf]), empty for one
	// that plays: its Title is then its id, its Detail its reason's words,
	// and it does nothing.
	Inert InertReason
	Spell string
	Have  map[string]int
	Does  []string
}

// View is the rows a sheet shows for what held holds, one per status in
// the order held, leaving out every status no player is told of
// ([Game.QuietHeld]): a keeper's records, which are no status the
// creature is under, and a status that declares [ToldNever], a copy
// whose entry is gone or broken included (it keeps its own quietness).
// It asks nothing and cannot fail.
func (g *Game) View(held Held) []StatusRow {
	rows := make([]StatusRow, 0, len(held))
	for _, st := range held {
		if g.QuietHeld(st) {
			continue
		}
		title := st.Title
		if title == "" {
			title = st.Name
		}
		row := StatusRow{Ref: RefOf(st.Name), Title: title, Detail: st.Detail}
		row.Giver, _ = st.Given[GiverHole].(string)
		row.From, _, _ = fromOf(st.Given)
		row.Inert, _ = InertOf(st)
		if st.Name == ConcentratingID {
			row.Spell, _ = st.Given[ConcentratingSpellName].(string)
		}
		for _, name := range slices.Sorted(maps.Keys(st.Resources)) {
			if row.Have == nil {
				row.Have = map[string]int{}
			}
			row.Have[name] = st.Resources[name].Have
		}
		for _, effect := range st.Effects {
			if len(effect.Do) == 0 {
				continue
			}
			words := make([]string, len(effect.Do))
			for i, do := range effect.Do {
				words[i] = SayDo(do)
			}
			row.Does = append(row.Does, effect.Name+": "+strings.Join(words, ", "))
		}
		rows = append(rows, row)
	}
	return rows
}

// RulebookLimits is [Game.ReadLimits] out of play, where no game was
// handed: saved read over [RulebookGame]. It fails closed on a saved
// status the rulebook does not have, wrapping [ErrNotInGame] and naming
// it: with no game there is no world's list to say whether it is a world
// status or stale, so it is not read as nothing. A sheet that holds one
// is read in its game ([Game.ReadLimits]).
func RulebookLimits(saved []Data, numbers map[string]int) (Limits, error) {
	if err := rulebookOnly(saved); err != nil {
		return Limits{}, err
	}
	return RulebookGame().ReadLimits(saved, numbers)
}

// rulebookOnly refuses a saved status the rulebook does not have, as
// [ErrNotInGame], naming it.
func rulebookOnly(saved []Data) error {
	g := RulebookGame()
	for i, d := range saved {
		if _, ok := g.written[d.ID]; !ok {
			return fmt.Errorf("%w: held status %d (%q) is not the rulebook's: only the game it was given in can read it", ErrNotInGame, i, d.ID)
		}
	}
	return nil
}

// ReadSheetOf is a sheet read over g: saved loaded over g
// ([Game.LoadHeld]), then [ReadSheet] with facts and [View]. A held status
// that is not the rulebook's and cannot play in g (gone from the world's
// list, changed, broken or clashing) loads inert: it answers nothing and
// its row says why ([StatusRow].Inert), so one stale status never refuses
// the read. It fails on whatever LoadHeld or ReadSheet refuses (a rulebook
// status that does not load, an answer that Depends). A host that shows a
// character it holds a game for (its world's) reads it here; with no game
// at all, [RulebookSheet].
func (g *Game) ReadSheetOf(saved []Data, facts SheetFacts) (SheetRead, []StatusRow, error) {
	held, err := g.LoadHeld(saved)
	if err != nil {
		return SheetRead{}, nil, err
	}
	read, err := ReadSheet(held, facts)
	if err != nil {
		return SheetRead{}, nil, err
	}
	return read, g.View(held), nil
}

// RulebookSheet is a sheet read out of play, where no game was handed:
// [Game.ReadSheetOf] over [RulebookGame]. It fails closed on a saved
// status the rulebook does not have (a world's, which only a game with its
// list can read), wrapping [ErrNotInGame] and naming it, as
// [RulebookLimits] does: with no game there is no world's list to say
// whether it is a world status or stale. It fails too on whatever
// ReadSheetOf refuses.
func RulebookSheet(saved []Data, facts SheetFacts) (SheetRead, []StatusRow, error) {
	if err := rulebookOnly(saved); err != nil {
		return SheetRead{}, nil, err
	}
	return RulebookGame().ReadSheetOf(saved, facts)
}

// CheckFacts is the facts an ability check is asked with ([Check]): the
// ability it rolls and whether it already adds the checker's proficiency
// bonus. It is the one builder: the sheet's skills ([ReadCheck]) and the
// roll's check door ask with it, so what a held status adds to a check is
// shown where it is added.
func CheckFacts(ability Ability, proficient bool) effects.Facts {
	return effects.Facts{FacetAbility: ability, FacetProficient: yesOrNo(proficient)}
}

// CheckRead is what a creature's held statuses do to an ability check
// ([Check]) as a sheet can show it: the flat amounts the roll adds, each
// status once, and, named, what only the roll can say.
type CheckRead struct {
	// Bonuses is each status's flat amount, by its title, in the order
	// held: what the roll adds as a flat line, its statuses' effects that
	// apply taken together.
	Bonuses []Sourced
	// Left is each effect the sheet's number does not count because only
	// the roll can say it, in the order held: one that waits on a fact the
	// sheet is not asked (whether she is seen), and a die, which is rolled.
	Left []LeftToRoll
}

// LeftToRoll is one held status's effect a sheet number does not count,
// because only the roll can say it: its status, the status's title, what it does
// ([SayDo]'s words: "-3", "+1d4") and why it was left, in a player's words
// ([Game.WhyInWords] for the fact it waits on, or [WhyRolled]).
type LeftToRoll struct {
	Status, Title string
	Does, Why     string
}

// WhyRolled is why a sheet leaves a die to the roll: it is rolled there.
const WhyRolled = "Rolled at the check"

// ReadCheck loads saved over g ([Game.LoadHeld]) and asks the held
// statuses what they do to an ability check asked with facts
// ([CheckFacts]), each answer's steps filled from numbers ([askHeld]).
//
// THE CHECK IS THE ROLL'S QUESTION, which the sheet asks with less than
// the roll has. So the sheet shows what the roll adds as a flat line, and
// NAMES what only the roll can say ([CheckRead].Left), never counting it
// and never failing on it:
//   - an answer that Depends on a fact the sheet is not asked (whether she
//     is seen), with what it does in words;
//   - a bonus's dice, which the roll rolls; a flat amount beside a die is
//     shown, as the roll adds it as its own line.
//
// A typed bonus adds as an untyped one, as the roll adds it: a test is not
// damage. A mode (exhaustion's disadvantage, rage's advantage on Strength)
// is the roll's too, and is not named here. So the sheet's number is what
// the roll adds before what the row names: when nothing is named, it is
// exactly what the roll adds. A held status that is not the rulebook's and
// cannot play in g loads inert and adds nothing.
//
// A read that cannot be made is an error the caller sees: what
// [Game.LoadHeld] refuses, and a step that reads a number the sheet does
// not have. Out of play, where no game is handed, read with
// [RulebookCheck].
func (g *Game) ReadCheck(saved []Data, numbers map[string]int, facts effects.Facts) (CheckRead, error) {
	held, err := g.LoadHeld(saved)
	if err != nil {
		return CheckRead{}, err
	}
	answers, err := askHeld(held, effects.Event{Subject: Check, Facts: facts}, numbers)
	if err != nil {
		return CheckRead{}, err
	}
	var out CheckRead
	for _, a := range answers {
		switch a.State {
		case effects.Depends:
			// An ending that depends does nothing to the number and says no
			// bonus, so it is not named: its ending is the roll's business.
			if does := sayBonuses(Of[Bonus](a.Do)); does != "" {
				out.Left = append(out.Left, LeftToRoll{Status: a.Status, Title: answerTitle(held, a), Does: does, Why: g.WhyInWords(a, "")})
			}
		case effects.Applies:
			t := TallyTest(Of[Bonus](a.Do))
			if t.Amount != 0 {
				if n := len(out.Bonuses); n > 0 && out.Bonuses[n-1].Status == a.Status {
					out.Bonuses[n-1].Amount += t.Amount
				} else {
					out.Bonuses = append(out.Bonuses, Sourced{Status: a.Status, Title: answerTitle(held, a), Amount: t.Amount})
				}
			}
			if dice := sayDice(t); dice != "" {
				out.Left = append(out.Left, LeftToRoll{Status: a.Status, Title: answerTitle(held, a), Does: dice, Why: WhyRolled})
			}
		}
	}
	return out, nil
}

// TallyTest is [Tally] for a test (an ability check, a save, an attack
// roll), which is not damage: a typed bonus adds as an untyped one, so
// Typed is always empty. It is the rule the roll's courier adds a test's
// bonuses by, written once for the sheet and the roll.
func TallyTest(pushes []Bonus) Tallied {
	untyped := make([]Bonus, len(pushes))
	for i, p := range pushes {
		p.Type = ""
		untyped[i] = p
	}
	return Tally(untyped)
}

// sayBonuses is bonuses in [SayDo]'s words, joined by ", ".
func sayBonuses(bonuses []Bonus) string {
	said := make([]string, 0, len(bonuses))
	for _, b := range bonuses {
		said = append(said, SayDo(b))
	}
	return strings.Join(said, ", ")
}

// sayDice is t's dice in words, each signed ("+1d4", "-1d6"), joined by
// ", "; empty when it has none.
func sayDice(t Tallied) string {
	var said []string
	for _, d := range append(append([]string{}, t.Dice...), t.Kept...) {
		said = append(said, "+"+d)
	}
	for _, d := range t.Minus {
		said = append(said, "-"+d)
	}
	return strings.Join(said, ", ")
}

// RulebookCheck is [Game.ReadCheck] over [RulebookGame], for a sheet with
// no game: a held status the rulebook does not have fails closed
// ([ErrNotInGame]).
func RulebookCheck(saved []Data, numbers map[string]int, facts effects.Facts) (CheckRead, error) {
	if err := rulebookOnly(saved); err != nil {
		return CheckRead{}, err
	}
	return RulebookGame().ReadCheck(saved, numbers, facts)
}
