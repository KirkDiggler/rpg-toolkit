// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// bothName names the source that puts both rolls of a seat that watches and
// cheats in one hand at disadvantage.
const bothName = "Watching and cheating at once"

// TurnMove is a move of a written game that turns a face of a die under its owner's
// cup: the skill its ask names (sleight of hand when it names none) and the most
// times one seat may make it in a hand (the start of its `<move>-uses` score; 0 is no
// limit). It is read off the written game, never written beside it. Kind is always
// "turn" and is kept so the view's list of them is the bytes it always was.
type TurnMove struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Skill string `json:"skill,omitempty"`
	// UsesPerHand is the most times one seat may use this cheat in one hand.
	// 0 is no limit. A table that does not allow the cheat forbids it.
	UsesPerHand int `json:"uses_per_hand,omitempty"`
}

// Score is a skill roll for a total: the total, and the roll's calculation as
// the Checker wrote it. tableplay never reads the calculation.
type Score struct {
	Total int             `json:"total"`
	Roll  json.RawMessage `json:"roll,omitempty"`
}

// SeatScore is one seat's score at a compare, and where it came from: "watch"
// (its own Perception roll this hand) or "passive" (its passive Perception).
type SeatScore struct {
	Member string `json:"member"`
	Score  int    `json:"score"`
	Source string `json:"source"`
}

// Situation is a source of disadvantage the table brings to a roll. tableplay
// supplies Name and Entity; Ref is the host's to fill, because the rulebook's
// refs are not tableplay's to import.
type Situation struct {
	Name   string `json:"name"`
	Ref    string `json:"ref,omitempty"`
	Entity string `json:"entity,omitempty"`
}

func both(member string) Situation { return Situation{Name: bothName, Entity: member} }

// stepFor puts a step on the story with the view as one audience sees it.
func (w *work) stepFor(st Step, who sight) error {
	view, err := buildView(w.data, w.table, w.purses, who)
	if err != nil {
		return err
	}
	st.View = view
	w.steps = append(w.steps, st)

	return nil
}

// WatchInput is the input to Watch.
type WatchInput struct {
	Data   SittingData
	Member string

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// WatchOutput is the result of Watch.
type WatchOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Watch rolls the member's Perception once for the hand, and that roll is the
// member's score at a compare. It is made at disadvantage when the member has
// turned a die this hand (turned at all, however many times). One watched step, told to the watcher alone. It
// returns ErrNilInput (a nil Checker included), ErrNotSeated (also for a seat
// not in the open hand), ErrGuardSeat, ErrNoHand, and ErrAlreadyWatching; each
// refusal comes before any roll.
//
// BETWEEN HANDS Watch rolls nothing and tells nobody: it marks the member to
// watch the NEXT hand, once (the game's `watch-next` score), and Deal rolls it
// (rpg-project#1640). ErrNoHand is then returned only for a seat the game holds
// no mark for: the table has dealt no hand yet, or the seat has not sat at the
// game. ErrAlreadyWatching says the mark is already raised.
func Watch(ctx context.Context, in *WatchInput) (*WatchOutput, error) {
	if in == nil || in.Member == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: Watch", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	if !w.handOpen() {
		return w.markNext(in.Member)
	}
	hand, err := w.hand()
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(hand.Seats, func(s handplay.SeatView) bool { return string(s.Seat) == in.Member }) {
		return nil, fmt.Errorf("%w: %s is not in this hand", ErrNotSeated, in.Member)
	}
	if err := w.watch(ctx, in.Member); err != nil {
		return nil, err
	}

	return &WatchOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// watchNext is [nextWatchHeld] for the work's table.
func (w *work) watchNext(member string) (int, bool) {
	return nextWatchHeld(w.table, core.EntityID(member))
}

// markNext raises the member's mark to watch the next hand. It rolls nothing and
// writes one [StepWatchNext], told to the marker alone, so no step carries the mark
// to another seat.
func (w *work) markNext(member string) (*WatchOutput, error) {
	held, ok := w.watchNext(member)
	if !ok {
		return nil, fmt.Errorf("%w: the game holds no mark for %s yet (nothing is dealt, or the seat has not sat at the game)", ErrNoHand, member)
	}
	if held > 0 {
		return nil, fmt.Errorf("%w: %s is already marked to watch the next hand", ErrAlreadyWatching, member)
	}
	if _, err := w.table.AddToSeatScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: scoreWatchNext, Amount: 1}); err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}

	// TOLD TO THE MARKER ALONE: the step's view is his own sight of the table,
	// and no step, view or record carries the mark to another seat.
	if err := w.stepFor(Step{Kind: StepWatchNext, Seat: member, Told: []string{member}}, sight{viewer: member}); err != nil {
		return nil, err
	}

	return &WatchOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// watchMarked rolls the watch of every player dealt into the hand who marked
// himself to watch it, in table order, and spends each mark. It is made after the
// stakes and before anyone's go (a guard's first roll is not yet down), through the
// one [work.watch] a mid-hand watch uses. A seat not dealt in is not in the hand,
// so his mark is kept for the hand he plays. A guard is never marked.
func (w *work) watchMarked(ctx context.Context) error {
	hand, err := w.hand()
	if err != nil {
		return err
	}
	for _, seat := range hand.Seats {
		member := string(seat.Seat)
		if isGuard(w.data.Settings, member) {
			continue
		}
		held, ok := w.watchNext(member)
		if !ok || held <= 0 {
			continue
		}
		if !w.canRead() {
			return fmt.Errorf("%w: Deal: %s is marked to watch, and no Checker was given", ErrNilInput, member)
		}
		if err := w.watch(ctx, member); err != nil {
			return err
		}
		if _, err := w.table.AddToScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: scoreWatchNext, Amount: -held}); err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		if _, err := w.table.AddToScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: scoreWatchMarked, Amount: 1}); err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
	}

	return nil
}

// TurnInput is the input to Turn. Index is into the faces under the member's
// cup.
type TurnInput struct {
	Data   SittingData
	Member string

	// Move is the face-turning move to make, by its name. Empty makes the one
	// the table allows, when it allows exactly one; with two or more it is
	// refused (ErrNotOffered), naming them.
	Move  string
	Index int
	Face  int

	// Teller tells each guard who beat the cheat who turned (caught). Nil
	// tells nobody.
	Teller Teller

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. It is required (ErrNilInput) and judged
	// at once: a kind the game or the table names that it does not list is
	// ErrBadSettings, by name.
	Host Host
}

// TurnOutput is the result of Turn.
type TurnOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Turn turns one die under the member's own cup and has the table compare it.
// The cheat is rolled with the cheat's skill, at disadvantage on every turn of
// a member who is watching this hand; a standing watch score is re-made at
// disadvantage on the member's first turn of the hand only ("doing both"
// applies once). A member may turn as many times as the game's `<name>-uses`
// score starts at (no such score is no limit), and the same die may be turned again; each turn is
// its own cheat roll, its own compare, its own spotted steps and its own note. Every other seated member is scored by its watch roll when it
// has one, else its passive Perception; a seat whose score is higher than the
// cheat total beats it, and a tie goes to the cheater.
//
// Steps: turned, told to the turner; compared, record only, guards included;
// and one spotted step for each player seat that beat the cheat, told to that
// seat alone, naming who turned. The turner is never told who caught them.
//
// It returns ErrNilInput (a nil Checker included), ErrNotSeated, ErrGuardSeat,
// then in this order ErrNoCup unless the member's cup is up, ErrCheatNotAllowed
// unless the table allows a cheat, ErrAlreadyTurned (the member has used the
// cheat as many times this hand as the game allows), and the leaf's ErrBadPick
// or ErrBadFace wrapped. Every refusal comes before any roll.
func Turn(ctx context.Context, in *TurnInput) (*TurnOutput, error) {
	if in == nil || in.Member == "" || in.Host == nil {
		return nil, fmt.Errorf("%w: Turn", ErrNilInput)
	}
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, in.Host); err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	if w.data.Cup == nil || w.data.Cup.Seat != in.Member {
		return nil, fmt.Errorf("%w: %s", ErrNoCup, in.Member)
	}
	w.teller = in.Teller
	chosen, err := w.cheatNamed(in.Move)
	if err != nil {
		return nil, err
	}
	if err := w.cheatMade(ctx, in.Member, chosen, in.Index, in.Face); err != nil {
		return nil, err
	}

	return &TurnOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// tellTurn is everything a turn tells, for a player's Turn and a guard's alike
// (one path, so the two can never be told differently): the turned step, told
// to the turner alone; compared, record only, guards included, with the note
// for every holder; and one spotted step for each PLAYER seat that beat the
// cheat, naming the turner. A guard who beats a cheat is recorded and told to
// no one.
func (w *work) tellTurn(ctx context.Context, turner string, total int, turned Step) error {
	scores, beaten, err := w.compare(ctx, turner, total)
	if err != nil {
		return err
	}
	if err := w.stepFor(turned, sight{viewer: turner}); err != nil {
		return err
	}
	compared := Step{
		Kind: StepCompared, Seat: turner, RecordOnly: true,
		Total: total, Scores: scores, Beaten: beaten,
	}
	if topic := w.data.Settings.CaughtTopic; topic != "" && len(beaten) > 0 {
		compared.Note = &StepNote{Topic: topic, Subject: turner, Holders: slices.Clone(beaten)}
	}
	if err := w.stepFor(compared, sight{}); err != nil {
		return err
	}
	for _, member := range beaten {
		if isGuard(w.data.Settings, member) {
			continue
		}
		if err := w.stepFor(Step{
			Kind: StepSpotted, Seat: turner, Spotter: member, Told: []string{member},
			Shareable: w.data.Settings.Sharing == "",
			// the one step that can be shared with friends, so its view is the
			// public one: it holds no flag of the spotter's own.
		}, sight{}); err != nil {
			return err
		}
	}

	// A GUARD WHO BEAT THE CHEAT SAW IT, as a player who did is told it: he
	// is told who turned, and only he is (a guard whose score did not beat it
	// is told nothing). The telling asks nothing.
	for _, member := range beaten {
		if !isGuard(w.data.Settings, member) {
			continue
		}
		if _, _, err := w.tell(ctx, member, MomentCaught, turner, false); err != nil {
			return err
		}
	}

	return nil
}

// compare scores every other seat against a cheat total: a seat's watch roll
// when it has one, else its passive Perception. A seat whose score is higher
// than the total beats it; a tie goes to the cheater.
func (w *work) compare(ctx context.Context, turner string, total int) ([]SeatScore, []string, error) {
	var scores []SeatScore
	var beaten []string
	for _, seat := range w.data.Seats {
		member := string(seat)
		if member == turner {
			continue
		}
		score := SeatScore{Member: member, Source: "watch"}
		if watching(w.table, member) {
			held, err := w.table.Score(scoreWatch, seat)
			if err != nil {
				return nil, nil, fmt.Errorf("tableplay: %w", err)
			}
			score.Score = held
		} else {
			passive, err := w.passiveOf(ctx, member)
			if err != nil {
				return nil, nil, fmt.Errorf("tableplay: %s passive Perception: %w", member, err)
			}
			score.Score, score.Source = passive, "passive"
		}
		scores = append(scores, score)
		if score.Score > total {
			beaten = append(beaten, member)
		}
	}

	return scores, beaten, nil
}

// allowedCheats is every cheat the table allows, in the order it lists them:
// the face-turning moves a seat may make. A cheat counts only when the game's
// rules make its move a turn (the verb, not the kind: loading does not re-check
// settings, and rulesOf builds no move for a kind it does not know).
func allowedCheats(settings Settings, rules handplay.Rules) []TurnMove {
	var out []TurnMove
	// A table plays its game as written: every face-turning move it has.
	for _, c := range factsOf(settings.Game).Turns {
		if turnsAFace(rules, c.Name) {
			out = append(out, c)
		}
	}

	return out
}

// cheatNamed is the face-turning move a Turn names: ErrCheatNotAllowed when the
// table allows none by that name, and with no name the one it allows, or
// ErrNotOffered naming them when it allows two or more.
func (w *work) cheatNamed(move string) (TurnMove, error) {
	allowed := allowedCheats(w.data.Settings, w.table.Rules())
	if move != "" {
		for _, c := range allowed {
			if c.Name == move {
				return c, nil
			}
		}

		return TurnMove{}, fmt.Errorf("%w: %s", ErrCheatNotAllowed, move)
	}
	switch len(allowed) {
	case 0:
		return TurnMove{}, fmt.Errorf("%w: %s", ErrCheatNotAllowed, cheatKindTurn)
	case 1:
		return allowed[0], nil
	}
	names := make([]string, len(allowed))
	for i, c := range allowed {
		names[i] = c.Name
	}

	return TurnMove{}, fmt.Errorf("%w: %d moves turn a face (%s): name one", ErrNotOffered, len(allowed), strings.Join(names, ", "))
}

// watch is the one watch, a player's and a guard's alike: the game must offer
// `watch` to the seat (it does once a hand, and ErrAlreadyWatching says it no
// longer does), then the move is made, the Perception roll goes through the
// Checker (at disadvantage once the seat has turned a die this hand), the game
// is answered, and the one watched step is made.
//
// WHO IS TOLD: a player's watched step is told to the watcher alone; a guard has
// no screen, so his is record only and nobody learns from step kinds or counts
// which guards watch.
func (w *work) watch(ctx context.Context, member string) error {
	if watching(w.table, member) {
		return fmt.Errorf("%w: %s", ErrAlreadyWatching, member)
	}
	ask := &skillRoll{Member: member, Skill: "perception"}
	made, err := w.madeAny(member)
	if err != nil {
		return err
	}
	if made > 0 {
		ask.Imposed = []Situation{both(member)}
	}
	if _, err := w.openAsk(&handplay.MoveInput{Player: core.EntityID(member), Move: moveWatch, At: engineAt(time.Time{})}); err != nil {
		return err
	}
	score, err := w.rollSkill(ctx, ask)
	if err != nil {
		return fmt.Errorf("tableplay: %s watches: %w", w.called(member), err)
	}
	if err := w.answerAsk(core.EntityID(member), KindSkillCheck, score.Total); err != nil {
		return err
	}
	w.holdWorking(member, score.Roll)
	step, who := Step{
		Kind: StepWatched, Seat: member, Told: []string{member},
		Total: score.Total, Roll: slices.Clone(score.Roll),
	}, sight{viewer: member}
	if isGuard(w.data.Settings, member) {
		step, who = Step{Kind: StepWatched, Seat: member, RecordOnly: true, Total: score.Total, Roll: slices.Clone(score.Roll)}, sight{}
	}

	return w.stepFor(step, who)
}

// holdWorking keeps the working of a seat's watch roll, the one thing a later
// Worsen needs that the game's `watch` score cannot hold. The seat is a key
// whether or not the Checker wrote a working (an empty one is held as null),
// so the keys are the seats that watch.
func (w *work) holdWorking(member string, roll json.RawMessage) {
	if w.data.WatchRolls == nil {
		w.data.WatchRolls = map[string]json.RawMessage{}
	}
	if len(roll) == 0 {
		roll = json.RawMessage("null")
	}
	w.data.WatchRolls[member] = slices.Clone(roll)
}

// called is how a refusal names a seat: a guard is named as one.
func (w *work) called(member string) string {
	if isGuard(w.data.Settings, member) {
		return "guard " + member
	}

	return member
}

// watching says whether the seat has watched this hand. It is the game's own
// mark of the once-a-hand `watch` move and nothing else: the view, the compare,
// the standing roll and the watch itself all ask it, and WatchRolls' keys decide
// none of them.
func watching(table *handplay.Table, member string) bool {
	return table.Made(core.EntityID(member), moveWatch)
}

// mayCheat is the table's refusal of a cheat before any piece moves: the seat
// must have a use left of this move this hand (ErrAlreadyTurned; the table
// allowing it is judged by the caller). It returns how many the seat has made.
func (w *work) mayCheat(member string, cheat TurnMove) (int, error) {
	made, err := w.made(member, cheat)
	if err != nil {
		return 0, err
	}
	if limit := w.usesOf(cheat.Name); limit > 0 && made >= limit {
		return 0, fmt.Errorf("%w: %s", ErrAlreadyTurned, member)
	}

	return made, nil
}

// made is how many times the seat has made this move this hand: the game's own
// `<name>-made` count.
func (w *work) made(member string, cheat TurnMove) (int, error) {
	n, err := w.table.Score(madeScore(cheat.Name), core.EntityID(member))
	if err != nil {
		return 0, fmt.Errorf("tableplay: %w", err)
	}

	return n, nil
}

// madeAny is how many times the seat has made any face-turning move this hand.
func (w *work) madeAny(member string) (int, error) {
	total := 0
	for _, c := range allowedCheats(w.data.Settings, w.table.Rules()) {
		n, err := w.made(member, c)
		if err != nil {
			return 0, err
		}
		total += n
	}

	return total, nil
}

// standing is the seat's watch roll this hand as the Checker's Worsen takes
// it: the game's `watch` score as its total and the held working, and false
// when the seat does not watch.
func (w *work) standing(member string) (Score, bool, error) {
	if !watching(w.table, member) {
		return Score{}, false, nil
	}
	working := w.data.WatchRolls[member]
	total, err := w.table.Score(scoreWatch, core.EntityID(member))
	if err != nil {
		return Score{}, false, fmt.Errorf("tableplay: %w", err)
	}
	if string(working) == "null" {
		working = nil
	}

	return Score{Total: total, Roll: slices.Clone(working)}, true, nil
}

// cheatMade is the one path of a face-turning move, a player's Turn and a
// guard's alike, for the move named: the refusals
// (mayCheat, then the move's own rule through [work.checkTurn], then the Door's
// willingness to pay, a [doorWontPay]), the use paid at the Door before the
// game moves a piece, the die turned, the skill rolled through the Checker (at
// disadvantage while the seat watches, and a standing watch score re-made on
// the seat's first turn of the hand), the compare, and what is told. Every
// refusal comes before any roll and any move. WHO CHOOSES: the caller picks
// the die and the face; a guard's caller turns a refusal into no turn.
func (w *work) cheatMade(ctx context.Context, member string, cheat TurnMove, index, face int) error {
	turnsSoFar, err := w.mayCheat(member, cheat)
	if err != nil {
		return err
	}
	skill := cheat.Skill
	if skill == "" {
		skill = defaultCheatSkill
	}
	if err := w.checkTurn(member, cheat.Name, index, face); err != nil {
		return err
	}
	can, err := w.canPayUse(ctx, member, cheat)
	if err != nil {
		return err
	}
	if !can {
		return &doorWontPay{member: member, cheat: cheat.Name}
	}
	set, err := w.openAsk(&handplay.MoveInput{
		Player: core.EntityID(member), Move: cheat.Name, Index: index, Face: face, At: engineAt(time.Time{}),
	})
	if err != nil {
		return err
	}
	if err := w.payUse(ctx, member, cheat); err != nil {
		return err
	}
	standing, watching, err := w.standing(member)
	if err != nil {
		return err
	}
	ask := &skillRoll{Member: member, Skill: skill}
	if watching {
		ask.Imposed = []Situation{both(member)}
	}
	roll, err := w.rollSkill(ctx, ask)
	if err != nil {
		return fmt.Errorf("tableplay: %s turns: %w", member, err)
	}
	if err := w.answerAsk(core.EntityID(member), KindSkillCheck, roll.Total); err != nil {
		return err
	}
	if watching && turnsSoFar == 0 {
		worse, err := w.remake(ctx, member, standing, both(member))
		if err != nil {
			return fmt.Errorf("tableplay: %s watches and turns: %w", member, err)
		}
		w.holdWorking(member, worse.Roll)
		if err := w.setWatchScore(core.EntityID(member), worse.Total); err != nil {
			return err
		}
	}
	if _, err := w.table.AddToScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: madeScore(cheat.Name), Amount: 1}); err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}

	return w.tellTurn(ctx, member, roll.Total, Step{
		Kind: StepTurned, Seat: member, Told: []string{member},
		From: set.From, To: set.To, Die: set.Index + 1, Roll: slices.Clone(roll.Roll),
	})
}

// makeMove is a guard's face-turning move as his row names it: the die his
// pick chooses, or for any the first die not already showing a face of his
// list, turned to the first face of his list it is not already showing. It goes
// through the one path a player's turn does (cheatMade, which asks the move's own
// rule before anything is paid or rolled): the Door's use, his skill rolled
// through the Checker (at disadvantage while he watches, and a standing watch
// score re-made on his first turn), the compare against every other seat,
// compared record only, spotted to each player who beat it, the note following
// caughtTopic. The turned step is told to him alone, like his rolled step.
//
// It makes no turn, and says why in a few words, when the table allows no such
// move, the guard has none left this hand, the Door will not pay for one, or
// every die already shows a face of his list; those are no error. A turn that
// needs a Checker and was given none is ErrNilInput.
func (w *work) makeMove(ctx context.Context, guard, move string, rule MakeRule) (turned bool, why string, err error) {
	cheat, err := w.cheatNamed(move)
	if err != nil {
		if errors.Is(err, ErrCheatNotAllowed) {
			return false, "the table allows no " + move, nil
		}

		return false, "", err
	}
	if _, err := w.mayCheat(guard, cheat); err != nil {
		if errors.Is(err, ErrAlreadyTurned) {
			return false, "no turn is left this hand", nil
		}

		return false, "", err
	}
	rolled, err := w.rolledFaces(guard)
	if err != nil {
		return false, "", err
	}
	index, face, ok, err := w.rowTarget(guard, cheat.Name, rolled, rule)
	if err != nil {
		return false, "", err
	}
	if !ok {
		return false, "no die is worth turning", nil
	}
	if !w.canRead() {
		return false, "", fmt.Errorf("%w: guard %s turns a die, and no Checker was given", ErrNilInput, guard)
	}
	if err := w.cheatMade(ctx, guard, cheat, index, face); err != nil {
		var wont *doorWontPay
		if errors.As(err, &wont) {
			return false, "the Door will not pay for a turn", nil
		}

		return false, "", err
	}

	return true, "", nil
}

// rowTarget is the die and the face a row's make turns to now, and false when
// there is nothing to do: no die is rolled, or every die already shows a face of
// his list. The die is chosen by the row's pick the way the move chooses (the
// engine's own PickOf, by value); the face is the first of his list the die is
// not already showing.
func (w *work) rowTarget(guard, move string, rolled []int, rule MakeRule) (index, face int, ok bool, err error) {
	if len(rolled) == 0 {
		return 0, 0, false, nil
	}
	switch rule.Pick {
	case PickAny:
		index = slices.IndexFunc(rolled, func(shown int) bool { return !slices.Contains(rule.To, shown) })
		if index < 0 {
			return 0, 0, false, nil
		}
	default:
		if index, err = w.table.PickOf(core.EntityID(guard), move, rule.Pick); err != nil {
			return 0, 0, false, fmt.Errorf("tableplay: %w", err)
		}
	}
	for _, f := range rule.To {
		if f != rolled[index] {
			return index, f, true, nil
		}
	}

	return 0, 0, false, nil
}

// openAsk makes the move of the game that opens an ask: a watch, or a cheat's
// turn of a die, which the game carries out on the dice before it asks. It
// returns the game's own account of a turn (the die turned, the face it showed
// before and the face it was turned to; the zero event for a watch).
func (w *work) openAsk(in *handplay.MoveInput) (set handplay.Event, err error) {
	out, err := w.move(in)
	if err != nil {
		return handplay.Event{}, err
	}
	for _, e := range out.Events {
		if e.Kind == handplay.FaceSet {
			set = e
		}
	}

	return set, w.record(out.Events, "")
}

// answerAsk gives the game the number the checker rolled for the ask it opened.
func (w *work) answerAsk(player core.EntityID, key string, total int) error {
	out, err := w.table.Answer(&handplay.AnswerInput{Player: player, Key: key, Total: total})
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}

	return w.record(out.Events, "")
}

// setWatchScore makes the game's `watch` score of a seat the total given: the
// roll made again at disadvantage replaces the one the answer stored, so the
// game's score is always the table's record.
func (w *work) setWatchScore(player core.EntityID, total int) error {
	held, err := w.table.Score(scoreWatch, player)
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	if _, err := w.table.AddToScore(&handplay.AddToScoreInput{Player: player, Score: scoreWatch, Amount: total - held}); err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}

	return nil
}

// checkTurn refuses a turn the move's own rule does not take, before anything is
// asked or rolled: [handplay.Table.TurnOf] is the one judge, the one the offer
// reads too. The dice table's refusals keep their words (a die not under the cup,
// a face the die does not have); any other reason is the rule's own.
func (w *work) checkTurn(member, move string, index, face int) error {
	_, _, err := w.table.TurnOf(core.EntityID(member), move, index, face)
	if err == nil {
		return nil
	}
	sides := factsOf(w.data.Settings.Game).Rules.Sides
	switch {
	case errors.Is(err, pieces.ErrBadPick):
		rolled, rerr := w.rolledFaces(member)
		if rerr != nil {
			return rerr
		}
		return fmt.Errorf("tableplay: %w: index %d of %d in rolled", ErrBadPick, index, len(rolled))
	case errors.Is(err, pieces.ErrBadFace) && (face < 1 || face > sides):
		return fmt.Errorf("tableplay: %w: %d is outside 1..%d", ErrBadFace, face, sides)
	}

	return oldName(err)
}
