// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
)

// Row is one line a player can be shown about one effect of one held
// status, or about the status ending.
//
// ID names the row for one copy's one answer: "who:status@link:effect", or
// "who:status#at:effect" for a copy with no link (at its index in the held
// asked, valid for that held only), with "(ends)" in place of the effect on
// the row that says the status would end, and "(may end:<ending>)" on the
// row for an ending whose When depends on a fact the moment did not carry
// (the ending's name, or "#" and its index): its State is
// [effects.Depends], its Does "may end", its Takes [TakesNow] and its Why
// what it depends on. An unnamed effect is named by
// "#" and its index in the status's effects, in definition order: an
// unnamed answer is matched to the first unnamed effect on an asked
// subject that does the same kinds and no earlier answer of the copy took
// (the first such effect when all are taken). Status is the status's id, Title what a player is shown (the
// status's Title, or its id when it has none) and Detail the status's own
// description. State is whether it applies ([effects.Applies],
// [effects.DoesNotApply], [effects.Depends]), or [NotBearing] for an effect
// the moment asked nothing of. Does is what it does in words, To what it
// does that to (the words for the effect's subjects), Takes whether it
// takes effect now or is a choice the player makes, and Why why it does or
// does not apply ([WhyInWords], spoken to the holder). From is what the
// status came from ([FromHole]; the zero [Origin] when its giving recorded
// nothing). Giver is who gave the copy (its [GiverHole], as the sheet's
// [StatusRow] says it; empty when its giving named nobody).
type Row struct {
	ID     string
	Who    string
	Status string
	Title  string
	Detail string
	State  effects.State
	Does   string
	To     string
	Takes  Takes
	Why    string
	From   Origin
	Giver  string
}

// NotBearing is a row's State for an effect whose subjects are all outside
// the moment asked: it was never asked, so no when was weighed. It is not
// [effects.DoesNotApply], which is an effect asked and refused: Rage's
// advantage on Strength saves is NotBearing on a swing.
const NotBearing effects.State = "not bearing"

// Takes is when a row's effect takes effect.
type Takes string

const (
	// TakesNow is an effect that takes effect with the moment it answers.
	TakesNow Takes = "now"
	// TakesChoice is an effect that offers a choice ([Offer]): it takes
	// effect only if the player takes it up.
	TakesChoice Takes = "choice"
	// TakesUnknown is a row for a status that cannot be read
	// ([UnreadRow]): what it does, and so when, is not known.
	TakesUnknown Takes = "unknown"
)

// rowEnds is the effect part of the ID of a row that says a status would
// end.
const rowEnds = "(ends)"

// rowMayEnd is the start of the effect part of the ID of a row that says
// a status may end, on one of its endings whose When depends on a fact
// the moment did not carry; the ending's name, or "#" and its index,
// follows it, then ")".
const rowMayEnd = "(may end:"

// mayEnd is the Does of a row for an ending that depends.
const mayEnd = "may end"

// rowUnread is the effect part of the ID of a row for a status that cannot
// be read ([UnreadRow]).
const rowUnread = "(unread)"

// copyID is the part of a row's ID that names one held copy: who holds it,
// the status, and its link ("who:status@link:"), or its index at for a
// copy with no link ("who:status#at:").
func copyID(who, name, link string, at int) string {
	if link == "" {
		return fmt.Sprintf("%s:%s#%d:", who, name, at)
	}
	return fmt.Sprintf("%s:%s@%s:", who, name, link)
}

// UnreadInput is a held copy whose status cannot be read: who holds it
// (Who), the status's id (Status), its link (Link; empty for a copy with
// none, which is then named by At, its index in what was held or seen),
// what a player is shown for it (Title; the id when empty), and why it
// cannot be read, in a player's words (Why: [WhyNoLongerKnown],
// [WhyNotGiven] or [WhyCannotRead]).
type UnreadInput struct {
	Who, Status, Link string
	At                int
	Title, Why        string
}

// UnreadRow is the one row for a held copy whose status cannot be read: a
// status the game no longer has, one seen without what only a giving
// supplies, or one whose given does not read. Its ID names the copy as
// [Rows] does, with "(unread)" in place of the effect; its State is
// [effects.Depends] and its Takes [TakesUnknown], since what it does is not
// known. A nil input has the zero row.
func UnreadRow(in *UnreadInput) Row {
	if in == nil {
		return Row{}
	}
	title := in.Title
	if title == "" {
		title = in.Status
	}
	return Row{
		ID: copyID(in.Who, in.Status, in.Link, in.At) + rowUnread, Who: in.Who, Status: in.Status,
		Title: title, State: effects.Depends, Takes: TakesUnknown, Why: in.Why,
	}
}

// RowsInput is what [Rows] reads: who holds the statuses (Who), what they
// hold (Held), the subjects the moment asked (Asked), what the statuses
// answered to it (Answers, each [effects.Held.Preview]'s first value, in
// order, for the events of the moment), what would end (Gone, Preview's
// Gones for the same events), and the holder's own numbers (Numbers: its
// ability modifiers and levels, as the courier puts them on an event),
// which every row's dos are filled with ([FillFor]) before they are said.
type RowsInput struct {
	Who     string
	Held    Held
	Asked   []effects.Subject
	Answers []Answer
	Gone    []effects.Gone
	Numbers map[string]int
}

// Rows is the rows for one holder's statuses at one moment, grouped by held
// status in held order. Every row's Does is said with its dos filled from
// the status's given numbers and Numbers, and without a number that
// neither holds. For each status it lists, in this order:
//
//   - a row per answer it gave, in order, left out when it applies and does
//     nothing a player sees (no Do, as a drain), and when it is refused
//     while a sibling applies: another effect of the same copy, on a
//     subject they share, doing the same kinds, so that of two alternatives
//     only the one that applied is shown;
//   - a [NotBearing] row for each effect that answers a question (one of
//     its dos is an answer kind, such as [Mode], [Bonus] or [Resistance],
//     not a step) whose subjects are all outside Asked, with its To and no
//     when weighed: what the status carries that this moment did not ask
//     about. A step on another event (a count started on taken, a save
//     asked at the turn's end) is how the status runs, not what it
//     carries, and has no row;
//   - a row saying it ends when Gone names it, whatever ended it.
//
// A status no player is told of ([Game.QuietHeld]) has no rows: a keeper's
// record, which is no status the creature is under, and a status that
// declares [ToldNever]. An answer or Gone that names no status
// in Held is left out. A nil input has no rows.
func (g *Game) Rows(in *RowsInput) []Row {
	if in == nil {
		return nil
	}
	byCopy := make([][]Answer, len(in.Held))
	for _, a := range in.Answers {
		if i := copyOf(in.Held, a.Status, a.Link, a.At); i >= 0 {
			byCopy[i] = append(byCopy[i], a)
		}
	}
	ending := make([]bool, len(in.Held))
	for _, g := range in.Gone {
		if i := goneCopy(in.Held, g, ending); i >= 0 {
			ending[i] = true
		}
	}
	var rows []Row
	for i, st := range in.Held {
		if g.QuietHeld(st) {
			continue
		}
		head := Row{Who: in.Who, Status: st.Name, Title: TitleOf(Held{st}, st.Name), Detail: st.Detail}
		head.From, _, _ = fromOf(st.Given)
		head.Giver, _ = st.Given[GiverHole].(string)
		copyID := copyID(in.Who, st.Name, st.Link, i)
		said := byCopy[i]
		taken := map[int]bool{}
		for _, a := range said {
			if a.Ending {
				rows = append(rows, g.endingRow(head, copyID, st, a, in.Asked))
				continue
			}
			at := answerEffect(st, a, in.Asked, taken)
			if a.State == effects.Applies && len(a.Do) == 0 {
				continue
			}
			if a.State == effects.DoesNotApply && siblingApplies(st, a, said) {
				continue
			}
			row := head
			row.ID, row.State, row.Does, row.Takes, row.Why = copyID+a.Effect, a.State, sayDos(fillEach(st, a.Do, in.Numbers)), takes(a.Do), g.WhyInWords(a, "")
			if at >= 0 {
				e := st.Effects[at]
				row.ID = copyID + effectKey(at, e)
				row.To = rowTo(e.Do, slices.DeleteFunc(slices.Clone(e.On), func(on effects.Subject) bool { return !slices.Contains(in.Asked, on) }))
			}
			rows = append(rows, row)
		}
		for j, e := range st.Effects {
			if !slices.ContainsFunc(e.Do, isAnswer) || slices.ContainsFunc(e.On, func(on effects.Subject) bool { return slices.Contains(in.Asked, on) }) {
				continue
			}
			row := head
			row.ID, row.State, row.Does, row.To, row.Takes = copyID+effectKey(j, e), NotBearing, sayDos(fillEach(st, e.Do, in.Numbers)), rowTo(e.Do, e.On), takes(e.Do)
			rows = append(rows, row)
		}
		if ending[i] {
			row := head
			row.ID, row.State, row.Does, row.Takes = copyID+rowEnds, effects.Applies, "ends", TakesNow
			rows = append(rows, row)
		}
	}
	return rows
}

// endingRow is the row for a, an answer the leaf gives for one of st's
// endings whose When depends on a fact the moment did not carry: the
// status may end, now, and Why says on what. It is never dropped: an
// ending that cannot be decided is shown as one.
func (g *Game) endingRow(head Row, copyID string, st Status, a Answer, asked []effects.Subject) Row {
	row := head
	key := a.Effect
	at := slices.IndexFunc(st.Ends, func(e effects.Ending) bool { return e.Name == a.Effect && len(e.When) > 0 })
	if key == "" && at >= 0 {
		key = "#" + strconv.Itoa(at)
	}
	row.ID, row.State, row.Does, row.Takes, row.Why = copyID+rowMayEnd+key+")", effects.Depends, mayEnd, TakesNow, g.WhyInWords(a, "")
	if at >= 0 {
		row.To = subjectsWords(slices.DeleteFunc(slices.Clone(st.Ends[at].On), func(on effects.Subject) bool { return !slices.Contains(asked, on) }))
	}
	return row
}

// copyOf is the index in held of the copy that gave an answer naming name
// with link at at: at itself when the copy there is called name with that
// link, as an answer of this held says; otherwise the first copy called
// name with that link; -1 when none is.
func copyOf(held Held, name, link string, at int) int {
	if at >= 0 && at < len(held) && held[at].Name == name && held[at].Link == link {
		return at
	}
	return slices.IndexFunc(held, func(st Status) bool { return st.Name == name && st.Link == link })
}

// goneCopy is the index in held of the copy g names that is not yet
// marked in taken: Gones come in held order, so two unlinked copies of one
// name that both end are told apart by order. -1 when none is left.
func goneCopy(held Held, g effects.Gone, taken []bool) int {
	for i, st := range held {
		if st.Name == g.Status && st.Link == g.Link && !taken[i] {
			return i
		}
	}
	return -1
}

// effectNamed is st's effect called name, and whether it has one. An
// unnamed effect is never found: two of them cannot be told apart.
func effectNamed(st Status, name string) (Effect, bool) {
	if name == "" {
		return Effect{}, false
	}
	i := slices.IndexFunc(st.Effects, func(e Effect) bool { return e.Name == name })
	if i < 0 {
		return Effect{}, false
	}
	return st.Effects[i], true
}

// effectKey is how a row's ID names the effect at index i of its status:
// its name, or "#" and i for an unnamed one.
func effectKey(i int, e Effect) string {
	if e.Name != "" {
		return e.Name
	}
	return "#" + strconv.Itoa(i)
}

// answerEffect is the index in st's effects of the effect that gave a, or
// -1 when it cannot be told: the one named a.Effect; for an unnamed answer,
// the first unnamed effect on a subject in asked doing the same kinds that
// taken does not hold, or the first such effect when taken holds them all.
// It marks the index it gives in taken.
func answerEffect(st Status, a Answer, asked []effects.Subject, taken map[int]bool) int {
	if a.Effect != "" {
		return slices.IndexFunc(st.Effects, func(e Effect) bool { return e.Name == a.Effect })
	}
	first := -1
	for i, e := range st.Effects {
		if e.Name != "" || !slices.ContainsFunc(e.On, func(on effects.Subject) bool { return slices.Contains(asked, on) }) ||
			!slices.Equal(doKinds(e.Do), doKinds(a.Do)) {
			continue
		}
		if !taken[i] {
			taken[i] = true
			return i
		}
		if first < 0 {
			first = i
		}
	}
	return first
}

// siblingApplies reports whether a refused answer a of st has a sibling in
// said (the answers of the same copy) that applies: another effect of st
// that shares a subject with a's and does the same kinds of thing.
func siblingApplies(st Status, a Answer, said []Answer) bool {
	mine, ok := effectNamed(st, a.Effect)
	if !ok {
		return false
	}
	for _, other := range said {
		if other.State != effects.Applies || other.Effect == a.Effect {
			continue
		}
		theirs, ok := effectNamed(st, other.Effect)
		if !ok || !slices.ContainsFunc(mine.On, func(on effects.Subject) bool { return slices.Contains(theirs.On, on) }) {
			continue
		}
		if slices.Equal(doKinds(mine.Do), doKinds(theirs.Do)) {
			return true
		}
	}
	return false
}

// doKinds is the kind of each do, in order, as written in data.
func doKinds(dos []Do) []string {
	names := make([]string, len(dos))
	for i, d := range dos {
		names[i] = kindName(d)
	}
	return names
}

// kindName is d's kind as written in data, or "" when d is no kind.
func kindName(d Do) string {
	for _, k := range kinds {
		if k.is(d) {
			return k.name
		}
	}
	return ""
}

// rowTo is a row's To: what its effect answers, in words
// ([subjectsWords]), or nothing when every do is a [Scale], whose own
// words already name what it scales ([sayScale]: "speed halved"), so the
// row never reads "speed halved to its speed".
func rowTo(dos []Do, on []effects.Subject) string {
	if len(dos) > 0 && !slices.ContainsFunc(dos, func(d Do) bool { _, scale := d.(Scale); return !scale }) {
		return ""
	}
	return subjectsWords(on)
}

// isAnswer reports whether d answers a question ([answersQuestions]; a
// [Show] when it has Does or Drawn) rather than asks the courier to do
// something or is read only where an event is heard.
func isAnswer(d Do) bool {
	if show, ok := d.(Show); ok {
		return show.Does != "" || show.Drawn != ""
	}
	return answersQuestions(kindName(d))
}

// fillEach is each of dos filled for st with numbers ([FillFor]), one by
// one: a do that cannot be filled (a number only an event carries, such as
// the damage dealt) is kept as it is, and [SayDo] says it without the
// number.
func fillEach(st Status, dos []Do, numbers map[string]int) []Do {
	out := make([]Do, len(dos))
	for i, d := range dos {
		out[i] = d
		if filled, err := FillFor(st, []Do{d}, numbers); err == nil {
			out[i] = filled[0]
		}
	}
	return out
}

// sayDos is each do in [SayDo]'s words, joined by ", ".
func sayDos(dos []Do) string {
	words := make([]string, len(dos))
	for i, d := range dos {
		words[i] = SayDo(d)
	}
	return strings.Join(words, ", ")
}

// takes is [TakesChoice] when one of dos is an [Offer], and [TakesNow]
// otherwise.
func takes(dos []Do) Takes {
	if slices.ContainsFunc(dos, func(d Do) bool { _, ok := d.(Offer); return ok }) {
		return TakesChoice
	}
	return TakesNow
}

// TitleOf is what a player is shown for the status called name in held:
// the held copy's Title; else, when it is not held or its copy has no
// title, the rulebook's own title for name; else name in words
// ([NameOf]). A copy titled by its own id (an inert copy that saved no
// title is) counts as untitled, so an id is never what a player is shown.
func TitleOf(held Held, name string) string {
	for _, st := range held {
		if st.Name == name && st.Title != "" && st.Title != st.Name {
			return st.Title
		}
	}
	if title := rulebookTitles()[name]; title != "" {
		return title
	}
	return NameOf(name)
}

// NameOf is a status's id said as a player reads it, for a status that
// gave itself no title (a world status may not): each word of the id,
// split at "_" and "-", its first letter capitalized as a title
// ("giant_grip" is "Giant Grip", "élan_vital" is "Élan Vital"). It is
// the one fallback every place that shows a player a status's name reads
// (a row's title, a conflict's words, a refusal's), so an id is never what
// a player is shown.
func NameOf(id string) string {
	words := strings.FieldsFunc(id, func(r rune) bool { return r == '_' || r == '-' })
	for i, w := range words {
		first, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToTitle(first)) + w[size:]
	}
	return strings.Join(words, " ")
}

// abilityWords is an ability a Do names as a player reads it: the
// rulebook's own name for it ([abilities.Ability.Display]: "Wisdom"), or,
// for a hole not yet filled, what it stands for ("the ability it was
// given"), never the hole's name.
func abilityWords(a effects.Value) string {
	if strings.HasPrefix(string(a), "$") {
		return "the ability it was given"
	}
	return abilities.Ability(a).Display()
}

// answerTitle is what a player is shown for the status that gave a: the
// Title of the held copy whose effect a.Effect does what a does, so two
// copies of one id titled apart ("Poison Immunity", "Psychic Immunity")
// keep their own titles; [TitleOf] when no copy matches.
func answerTitle(held Held, a Answer) string {
	for _, st := range held {
		if st.Name != a.Status || st.Title == "" {
			continue
		}
		for _, e := range st.Effects {
			if e.Name == a.Effect && reflect.DeepEqual(e.Do, a.Do) {
				return st.Title
			}
		}
	}
	return TitleOf(held, a.Status)
}

// typedTitles is each damage answer's kind by the title a status keeps
// when it is not typed: a status titled one of these whose damage answers
// all name one type is titled by that type instead ([typedTitle]).
var typedTitles = map[string]string{
	"Damage Immunity":      "Immunity",
	"Damage Resistance":    "Resistance",
	"Damage Vulnerability": "Vulnerability",
}

// typedTitle is st's title once given: a status titled "Damage Immunity",
// "Damage Resistance" or "Damage Vulnerability" whose damage answers
// ([Immunity], [Resistance], [Vulnerability]) are all of that kind and all
// name one Type is titled by it ("Poison Immunity"), since what the copy
// is lives only in what it was given with; every other title, and one
// with no type or more than one, stands. An author's own title always
// stands.
func typedTitle(st Status) string {
	kind, ok := typedTitles[st.Title]
	if !ok {
		return st.Title
	}
	var typ DamageType
	for _, e := range st.Effects {
		for _, d := range e.Do {
			var k string
			var t DamageType
			switch d := d.(type) {
			case Immunity:
				k, t = "Immunity", d.Type
			case Resistance:
				k, t = "Resistance", d.Type
			case Vulnerability:
				k, t = "Vulnerability", d.Type
			default:
				continue
			}
			if k != kind || t == "" || (typ != "" && t != typ) {
				return st.Title
			}
			typ = t
		}
	}
	if typ == "" {
		return st.Title
	}
	return strings.ToUpper(string(typ[:1])) + string(typ[1:]) + " " + kind
}

// SayDo is do in a player's words, such as "+1d4", "half damage" or
// "gives prone to saver". Every kind has its words here, beside what it
// means; a value that is not a kind is named by its Go type. A do still
// naming a number it has not been filled from ([Fill]) is said without
// that number, never with the number's name: "sees through darkness" for
// darkvision whose feet are unknown.
func SayDo(do Do) string {
	switch do := do.(type) {
	case Mode:
		return string(do.Toward)
	case Bonus:
		return sayBonus(do)
	case Resistance:
		return typed("half", do.Type)
	case Immunity:
		return typed("no", do.Type)
	case Vulnerability:
		return typed("double", do.Type)
	case Reroll:
		if do.Weapon {
			return fmt.Sprintf("rerolls weapon damage dice of %d or less", do.Below)
		}
		return fmt.Sprintf("rerolls damage dice of %d or less", do.Below)
	case AutoFail:
		return "fails"
	case Stop:
		return "stops it"
	case Apply:
		return fmt.Sprintf("gives %s to %s%s", do.Status, do.To, onlyWords(do.Only))
	case End:
		if do.Why != "" {
			return fmt.Sprintf("ends %s%s on %s (%s)", do.Status, do.Link, do.To, do.Why)
		}
		return fmt.Sprintf("ends %s%s on %s", do.Status, do.Link, do.To)
	case AskSave:
		if do.DCFrom != "" {
			return fmt.Sprintf("%s saves with %s", do.To, abilityWords(do.Ability))
		}
		return fmt.Sprintf("%s saves with %s against %d", do.To, abilityWords(do.Ability), do.DC)
	case AskRoll:
		return fmt.Sprintf("%s rolls against %d", do.To, do.Against)
	case Offer:
		called := string(do.For)
		if do.Label != "" {
			called = do.Label
		}
		if do.Adds != "" {
			called += " (+" + do.Adds + ")"
		}
		if do.Says != "" {
			return fmt.Sprintf("offers %s: %s", called, do.Says)
		}
		return "offers " + called
	case MakeAttack:
		what := "attacks"
		if do.Opportunity {
			what = "makes an opportunity attack on"
		}
		if do.Reach != "" {
			return fmt.Sprintf("%s %s, %s", what, do.To, do.Reach)
		}
		return fmt.Sprintf("%s %s", what, do.To)
	case DealDamage:
		amount := fmt.Sprint(do.Amount)
		switch {
		case do.AmountFrom != "" && do.Amount == 0 && do.Dice == "":
			if do.Half {
				return fmt.Sprintf("half the %s damage to %s", do.Type, do.To)
			}
			return fmt.Sprintf("%s damage to %s", do.Type, do.To)
		case do.Dice != "" && do.Amount != 0:
			amount = fmt.Sprintf("%d and %s", do.Amount, do.Dice)
		case do.Dice != "":
			amount = do.Dice
		}
		if do.Half {
			amount = "half of " + amount
		}
		return fmt.Sprintf("%s %s damage to %s", amount, do.Type, do.To)
	case Move:
		return fmt.Sprintf("moves %s feet away from %s", do.Feet, do.Away)
	case Show:
		return sayShow(do)
	case Cannot:
		words := make([]string, len(do.What))
		for i, w := range do.What {
			words[i] = string(w)
		}
		return "cannot " + strings.Join(words, " or ")
	case Scale:
		return sayScale(do)
	case Base:
		return "armor class " + strings.Join(append([]string{fmt.Sprint(do.Amount)}, do.AmountFrom...), " + ")
	case Use:
		var parts []string
		if len(do.Ability) > 0 {
			words := make([]string, len(do.Ability))
			for i, a := range do.Ability {
				words[i] = abilityWords(a)
			}
			parts = append(parts, "may use "+strings.Join(words, " or "))
		}
		switch {
		case do.Dice != "":
			parts = append(parts, "damage die "+do.Dice)
		case do.DiceBy != nil:
			parts = append(parts, "a different damage die")
		case do.DiceAtLeast != "":
			parts = append(parts, "damage die "+do.DiceAtLeast+" or the weapon's own, whichever is higher")
		case do.DiceAtLeastBy != nil:
			parts = append(parts, "a damage die or the weapon's own, whichever is higher")
		}
		if do.Magical {
			parts = append(parts, "magical")
		}
		return strings.Join(parts, ", ")
	case CritRange:
		if do.FromNumber != "" {
			return "a wider critical range"
		}
		return fmt.Sprintf("critical on %d-20", do.From)
	case Count:
		if do.Halve {
			return fmt.Sprintf("halves the count %s", do.Name)
		}
		text := fmt.Sprintf("counts %d rounds as %s", do.Rounds, do.Name)
		if do.RoundsFrom != "" {
			text = "counts rounds as " + do.Name
		}
		if do.OutsideFight {
			text += " outside a fight"
		}
		return text
	case LeaveAt:
		return fmt.Sprintf("left at %d hit points", do.HP)
	case Heal:
		switch {
		case do.Ceiling != nil && do.Amount == 0 && do.AmountFrom == "":
			return "heals up to " + do.Ceiling.Words()
		case do.Ceiling != nil && do.AmountFrom != "":
			return "heals, no higher than " + do.Ceiling.Words()
		case do.Ceiling != nil:
			return fmt.Sprintf("heals %d, no higher than %s", do.Amount, do.Ceiling.Words())
		case do.AmountFrom != "":
			return "heals"
		}
		return fmt.Sprintf("heals %d", do.Amount)
	case Pass:
		return fmt.Sprintf("%d rounds pass", do.Rounds)
	case Grant:
		return "grants " + do.Words()
	case Relocate:
		return "moves to " + do.To
	case Compelled:
		return sayCompelled(do)
	case Obscures:
		return fmt.Sprintf("obscures sight: %s", do.Veil)
	case SeesThrough:
		if do.FeetFrom != "" {
			return fmt.Sprintf("sees through %s", do.Veil)
		}
		return fmt.Sprintf("sees through %s for %d feet", do.Veil, do.Feet)
	}
	return fmt.Sprintf("%T", do)
}

// sayBonus is a bonus in a player's words: "+2", "+1d4", "-1d4",
// "+1 and 1d4", "+1d4 radiant". A bonus still naming a number it has not
// been filled from ([Fill]: AmountFrom, DieFrom, By) never speaks the
// number's name: dice of a size not yet known are "+2 dice", or "extra
// dice" when their count is stepped; an amount not yet known is said as
// "and more" after what is filled; and a bonus with nothing filled is "a
// bonus" ("a penalty" subtracted, "a radiant bonus" typed).
func sayBonus(b Bonus) string {
	unfilled := b.AmountFrom != "" || b.DieFrom != "" || b.By != nil
	sign := "+"
	if b.Subtract {
		sign = "-"
	}
	var out string
	switch {
	case b.Amount != 0 && b.Dice != "" && !b.Subtract:
		out = fmt.Sprintf("%+d and %s", b.Amount, b.Dice)
	case b.Dice != "" && b.Amount != 0:
		out = fmt.Sprintf("%s%d and %s", sign, b.Amount, b.Dice)
	case b.Dice != "":
		out = sign + b.Dice
	case b.Subtract && (b.Amount != 0 || !unfilled):
		out = fmt.Sprintf("-%d", b.Amount)
	case b.Amount != 0 || !unfilled:
		out = fmt.Sprintf("%+d", b.Amount)
	}
	if b.DieFrom != "" {
		dice := "extra dice"
		if b.By == nil {
			dice = fmt.Sprintf("%s%d dice", sign, b.Count)
		}
		if out == "" {
			out = dice
		} else {
			out += ", " + dice
		}
		unfilled = b.AmountFrom != ""
	}
	typed := ""
	if b.Type != "" {
		typed = string(b.Type) + " "
	}
	if out == "" {
		if b.Subtract {
			return "a " + typed + "penalty"
		}
		return "a " + typed + "bonus"
	}
	if unfilled {
		out += " and more"
	}
	if b.Type != "" {
		out += " " + string(b.Type)
	}
	return out
}

// sayShow is a show in a player's words.
func sayShow(s Show) string {
	switch {
	case s.Does != "":
		return "its body does " + s.Does
	case s.Drawn != "":
		return "drawn on it: " + s.Drawn
	case s.Screen == ScreenFadeOut:
		return "the screen fades out"
	case s.Screen == ScreenFadeIn:
		return "the screen fades in"
	case s.Screen == ScreenWords:
		return "shows: " + s.Words
	}
	return s.What
}

// typed is how much damage, of the type when one is named: "no poison
// damage", or "no damage".
func typed(how string, t DamageType) string {
	if t == "" {
		return how + " damage"
	}
	return fmt.Sprintf("%s %s damage", how, t)
}

// sayScale is a [Scale] in words: "speed halved", "speed 0", or "speed
// times 2/3".
func sayScale(do Scale) string {
	switch {
	case do.Num == 0:
		return "speed 0"
	case do.Num == 1 && do.Den == 2:
		return "speed halved"
	case do.Num == do.Den:
		return "speed unchanged"
	}
	return fmt.Sprintf("speed times %d/%d", do.Num, do.Den)
}

// sayCompelled is a compulsion in words: its way from whom, its pace and
// what it does cornered, then its word ("compelled to go away from
// cleric-1, dashing, and to dodge when cornered (turned)"). A word-only
// compulsion reads as it always did. A value is said as written when it
// is not one of its words (an unfilled hole).
func sayCompelled(do Compelled) string {
	if do.Direction == "" {
		return fmt.Sprintf("compelled to %s by %s", do.Word, do.By)
	}
	say := func(v effects.Value, words map[effects.Value]string) string {
		if w, ok := words[v]; ok {
			return w
		}
		return string(v)
	}
	out := "compelled to go " + say(do.Direction, map[effects.Value]string{CompelToward: "toward", CompelAway: "away from"}) + " " + do.By
	if do.Pace != "" {
		out += ", " + say(do.Pace, map[effects.Value]string{PaceWalk: "walking", PaceDash: "dashing"})
	}
	if do.Cornered != "" {
		out += ", and to " + say(do.Cornered, map[effects.Value]string{CorneredDodge: "dodge", CorneredStand: "stand"}) + " when cornered"
	}
	if do.Word != "" {
		out += fmt.Sprintf(" (%s)", do.Word)
	}
	return out
}
