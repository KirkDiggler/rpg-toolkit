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
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// bothName names the source that puts both rolls of a seat that watches and
// cheats in one hand at disadvantage.
const bothName = "Watching and cheating at once"

// Cheat is one cheat a game defines. The only kind is "turn". An empty Skill
// is rolled as sleight of hand.
type Cheat struct {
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
// applies once). A member may turn as many times as the cheat's UsesPerHand
// allows (0 is no limit), and the same die may be turned again; each turn is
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
// the face-turning moves a seat may make.
func allowedCheats(settings Settings) []Cheat {
	var out []Cheat
	for _, name := range settings.Cheats {
		for _, c := range settings.Game.Cheats {
			if c.Name == name && c.Kind == cheatKindTurn {
				out = append(out, c)
			}
		}
	}

	return out
}

// cheatNamed is the face-turning move a Turn names: ErrCheatNotAllowed when the
// table allows none by that name, and with no name the one it allows, or
// ErrNotOffered naming them when it allows two or more.
func (w *work) cheatNamed(move string) (Cheat, error) {
	allowed := allowedCheats(w.data.Settings)
	if move != "" {
		for _, c := range allowed {
			if c.Name == move {
				return c, nil
			}
		}

		return Cheat{}, fmt.Errorf("%w: %s", ErrCheatNotAllowed, move)
	}
	switch len(allowed) {
	case 0:
		return Cheat{}, fmt.Errorf("%w: %s", ErrCheatNotAllowed, cheatKindTurn)
	case 1:
		return allowed[0], nil
	}
	names := make([]string, len(allowed))
	for i, c := range allowed {
		names[i] = c.Name
	}

	return Cheat{}, fmt.Errorf("%w: %d moves turn a face (%s): name one", ErrNotOffered, len(allowed), strings.Join(names, ", "))
}

// allowedCheat is the first cheat the table allows, and whether it allows one.
func allowedCheat(settings Settings) (Cheat, bool) {
	for _, name := range settings.Cheats {
		for _, c := range settings.Game.Cheats {
			if c.Name == name && c.Kind == cheatKindTurn {
				return c, true
			}
		}
	}

	return Cheat{}, false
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
func (w *work) mayCheat(member string, cheat Cheat) (int, error) {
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
func (w *work) made(member string, cheat Cheat) (int, error) {
	n, err := w.table.Score(madeScore(cheat.Name), core.EntityID(member))
	if err != nil {
		return 0, fmt.Errorf("tableplay: %w", err)
	}

	return n, nil
}

// madeAny is how many times the seat has made any face-turning move this hand.
func (w *work) madeAny(member string) (int, error) {
	total := 0
	for _, c := range allowedCheats(w.data.Settings) {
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

// cheat is the one cheat, a player's Turn and a guard's alike: the refusals
// (mayCheat, then the leaf's ErrBadPick or ErrBadFace, then the Door's
// willingness to pay, a [doorWontPay]), the use paid at the Door before the
// game moves a piece, the die turned, the skill rolled through the Checker (at
// disadvantage while the seat watches, and a standing watch score re-made on
// the seat's first turn of the hand), the compare, and what is told. Every
// refusal comes before any roll and any move. WHO CHOOSES: the caller picks
// the die and the face; a guard's caller turns a refusal into no turn.
func (w *work) cheat(ctx context.Context, member string, index, face int) error {
	cheat, allowed := allowedCheat(w.data.Settings)
	if !allowed {
		return fmt.Errorf("%w: %s", ErrCheatNotAllowed, cheatKindTurn)
	}

	return w.cheatMade(ctx, member, cheat, index, face)
}

// cheatMade is [work.cheat] for the move named: the one path a Turn that names
// its move takes, and the first allowed cheat takes through cheat.
func (w *work) cheatMade(ctx context.Context, member string, cheat Cheat, index, face int) error {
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

// turnWorst is a guard's turn of a die under his cup, before he shows it: the
// worst-scoring die rolled is set to the best-scoring face and the turn goes
// through the one path a player's does: his cheat skill rolled through the
// Checker (at disadvantage while he watches, and a standing watch score
// re-made on his first turn), the compare against every other seat, compared
// record only, spotted to each player who beat it, the note following
// caughtTopic. The turned step is told to him alone, like his rolled step.
//
// It makes no turn, and says why in a few words, when the table allows none,
// the guard has none left this hand, the Door will not pay for one, or there is nothing to improve; those are
// no error. A turn that needs a Checker and was given none is ErrNilInput.
func (w *work) turnWorst(ctx context.Context, guard string) (turned bool, why string, err error) {
	cheat, allowed := allowedCheat(w.data.Settings)
	if !allowed {
		return false, "the table allows no turn", nil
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
	index, face, ok := worstToBest(w.data.Settings.Game.Rules, rolled)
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

// worstToBest is the die to turn and the face to turn it to: the die showing
// the worst-scoring face (ties to the lower index) to the best-scoring face of
// the die (ties to the lower face), and false when the worst die is already as
// good as that face, so there is nothing to improve.
func worstToBest(rules tablegame.Rules, rolled []int) (index, face int, ok bool) {
	if len(rolled) == 0 {
		return 0, 0, false
	}
	better := func(a, b int) bool {
		if rules.Low {
			return a < b
		}
		return a > b
	}
	face = 1
	for f := 2; f <= rules.Sides; f++ {
		if better(rules.FaceScores[f-1], rules.FaceScores[face-1]) {
			face = f
		}
	}
	for i, shown := range rolled {
		if better(rules.FaceScores[rolled[index]-1], rules.FaceScores[shown-1]) {
			index = i
		}
	}
	if !better(rules.FaceScores[face-1], rules.FaceScores[rolled[index]-1]) {
		return 0, 0, false
	}

	return index, face, true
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

// turnTargets is the one rule for a turn: the dice a seat may turn (every index
// of the roll under its cup, counting from 0) and the faces it may turn one to
// (every face of the die, 1..sides, the face a die already shows included: the
// table takes a turn to the face shown). seated is whether the seat is in the
// hand at all. checkTurn judges a Turn by it and the offer lists it, so what is
// offered and what is accepted are read from this one place.
func turnTargets(hand *handplay.HandView, member string, sides int) (pieces, faces []int, seated bool) {
	for _, hs := range hand.Seats {
		if string(hs.Seat) != member {
			continue
		}
		seated = true
		for i := range hs.Rolled {
			pieces = append(pieces, i)
		}
	}
	for f := 1; f <= sides; f++ {
		faces = append(faces, f)
	}

	return pieces, faces, seated
}

// checkTurn refuses a turn of a die that is not under the cup, or to a face the
// die does not have, in the table's own words.
func (w *work) checkTurn(member, move string, index, face int) error {
	hand, err := w.hand()
	if err != nil {
		return err
	}
	sides := w.data.Settings.Game.Rules.Sides
	pieces, faces, seated := turnTargets(hand, member, sides)
	if seated && !slices.Contains(pieces, index) {
		return fmt.Errorf("tableplay: %w: index %d of %d in rolled", tablegame.ErrBadPick, index, len(pieces))
	}
	if !slices.Contains(faces, face) {
		return fmt.Errorf("tableplay: %w: %d is outside 1..%d", tablegame.ErrBadFace, face, sides)
	}
	// the move's own rule: its die and the faces it turns to, judged before
	// anything is paid or rolled.
	if _, _, err := w.table.TurnOf(core.EntityID(member), move, index, face); err != nil {
		return oldName(err)
	}

	return nil
}
