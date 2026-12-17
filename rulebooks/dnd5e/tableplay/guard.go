// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// guardPicks is how a guard keeps by default, the way named best-two: of the
// faces showing, keep every face that scores the best or the second-best
// distinct score any face of the die can have; when there is none, keep the
// single best-scoring face showing; then, while fewer than min(KeepAtLeast,
// faces showing) are kept, add the best-scoring face not yet kept. Best is
// lowest when Rules.Low, else highest; ties go to the lower index. The picks are
// indexes into showing, ascending.
func guardPicks(rules diceFacts, showing []int) []int {
	return keepBest(rules, showing, 2)
}

// keepBest keeps every face that scores one of the best n distinct scores any
// face of the die can have; when there is none, the single best-scoring face
// showing; then tops up with the best-scoring face not yet kept until
// min(KeepAtLeast, faces showing) are kept. Ties go to the lower index; the
// picks are indexes into showing, ascending.
func keepBest(rules diceFacts, showing []int, n int) []int {
	if len(showing) == 0 {
		return nil
	}
	score := func(face int) int { return rules.FaceScores[face-1] }
	better := func(a, b int) bool {
		if rules.Low {
			return a < b
		}
		return a > b
	}

	distinct := slices.Clone(rules.FaceScores)
	sort.Ints(distinct)
	distinct = slices.Compact(distinct)
	if !rules.Low {
		slices.Reverse(distinct)
	}
	top := distinct[:min(n, len(distinct))]

	picked := make([]bool, len(showing))
	count := 0
	for i, face := range showing {
		if slices.Contains(top, score(face)) {
			picked[i] = true
			count++
		}
	}

	// bestUnpicked is the best-scoring index not yet picked, lowest on a tie.
	bestUnpicked := func() int {
		best := -1
		for i, face := range showing {
			if picked[i] {
				continue
			}
			if best < 0 || better(score(face), score(showing[best])) {
				best = i
			}
		}
		return best
	}
	if count == 0 {
		picked[bestUnpicked()] = true
		count++
	}
	for count < keepFloor(rules.KeepAtLeast, len(showing)) {
		picked[bestUnpicked()] = true
		count++
	}

	picks := make([]int, 0, count)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}
	return picks
}

// finish plays the guards on while a guard is the active seat, then settles
// the hand when it is ready. Every verb that can pass the turn calls it.
func (w *work) finish(ctx context.Context, roller Roller) error {
	if err := w.playOn(ctx, roller); err != nil {
		return err
	}
	if err := w.settleIfReady(); err != nil {
		return err
	}

	return w.carryEndings(ctx)
}

// playOn starts the go of the active seat while the hand is open, not ready,
// and the active seat is a guard's, and then stops: his roll goes under his cup,
// stamped with the verb's time (w.at), and WAITS there for the game's beat like
// a player's (ruling 33, rpg-project#851). Before his first roll of a hand the
// guard is told he is dealt in ([MomentDealt]) and may answer that he watches;
// before every roll he is told the turn passes to him ([MomentTurn]). The rest
// of his go (the `rolled` moment, his cheat, the show and the keep) is
// [work.resume], made by the nudge ([PlayOn]) once the wait has passed. A guard
// whose cup is already down is waiting, and nothing here moves him. A roller or
// teller error ends the verb; an answer the table cannot carry out ends it with
// [ErrBadAnswer].
//
// THE ORDER OF DRAWS: roll, then each ask (see teller.go); the draws now fall
// in several moves, in the order they always had.
func (w *work) playOn(ctx context.Context, roller Roller) error {
	if w.data.Settings.Game.pieceless() {
		return w.playAuthored(ctx)
	}
	rules := factsOf(w.data.Settings.Game).Rules
	defer func() { w.rolling = "" }()
	for {
		hand, err := w.table.Hand()
		if errors.Is(err, handplay.ErrNotNow) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		active := string(hand.Active)
		if hand.Ready || !isGuard(w.data.Settings, active) {
			return nil
		}
		if w.data.Cup != nil && w.data.Cup.Seat == active {
			if playerSeated(w.data) {
				return nil
			}
			// NOBODY IS SEATED TO NUDGE (the last player has just left): his
			// roll does not wait, and his go is played through now.
			if err := w.resume(ctx); err != nil {
				return err
			}
			continue
		}
		kept := 0
		for _, hs := range hand.Seats {
			if hs.Seat == hand.Active {
				kept = len(hs.Kept)
			}
		}
		// WATCHING IS DECIDED ONCE PER HAND, before the guard's first roll of
		// it (a guard keeps at least one die from every roll, so none kept is
		// the first roll). A guard who watches does it through the same seam a
		// player's Watch uses.
		w.rolling = active
		if kept == 0 {
			cannot, err := w.guardDealt(ctx, active)
			if err != nil {
				return err
			}
			if cannot {
				if err := w.foldGuard(active); err != nil {
					return err
				}
				continue
			}
		}
		// THE TURN PASSES TO HIM before every roll he makes, as a player is
		// told it. A creature that cannot act folds, and nothing is rolled.
		_, cannot, err := w.tell(ctx, active, MomentTurn, "", false)
		if err != nil {
			return err
		}
		if cannot {
			if err := w.foldGuard(active); err != nil {
				return err
			}
			continue
		}
		faces, err := roller.RollN(ctx, rules.Dice-kept, rules.Sides)
		if err != nil {
			return fmt.Errorf("tableplay: guard %s rolls: %w", active, err)
		}
		// EVERY GUARD ROLL GOES UNDER THE CUP, as a player's does, whether or
		// not his answer would turn it: rolled (told to him alone, so in
		// effect the record), then cupped (told to the table). If the cup
		// appeared only for an answer that turns, the step count would tell
		// the table which guards may cheat (rpg-project#1562, ruling 18). The
		// cup is stamped with this verb's time and the table plays on when
		// the wait has passed: the roll waits, whoever's it is.
		if err := w.rollUnderCup(active, faces, w.at); err != nil {
			return err
		}
		// with a player seated the roll waits (the loop returns at the top); with
		// none it is played through (see playerSeated).
	}
}

// resume is the rest of a guard's go once his cup's wait has passed: he is told
// what is under it ([MomentRolled]) and his answer, if any, drives a turn (the
// cheat: the Door's use, the skill roll, the compare against every seat as it
// is NOW, so a watch made during the wait counts) and a keep; no answer keeps
// the best two, turns nothing. Then the cup comes up and the keep is made.
// A turn is decided here and never at the roll.
func (w *work) resume(ctx context.Context) error {
	rules := factsOf(w.data.Settings.Game).Rules
	hand, err := w.table.Hand()
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	active := string(hand.Active)
	defer func() { w.rolling = "" }()
	w.rolling = active
	rule, answered, cannot, err := w.guardRolled(ctx, active)
	if err != nil {
		return err
	}
	if cannot {
		// his creature cannot act now: he folds, his cup is cleared unseen, and
		// no use is spent and no skill is rolled.
		return w.foldGuard(active)
	}
	// THE ENGINE'S CUP WAITS 0, so it is handed a time no earlier than the roll.
	at := time.Unix(0, max(engineAt(w.at).UnixNano(), engineAt(w.data.Cup.RolledAt).UnixNano())).UTC()
	if err := w.lift(active, at, false); err != nil {
		return err
	}
	// WHAT HE KEEPS IS KEPT FROM THE FACES AS THEY ARE NOW, a turned die
	// included.
	faces, err := w.rolledFaces(active)
	if err != nil {
		return err
	}
	picks := guardPicks(rules, faces)
	if answered {
		picks = keepPicks(rules, faces, &rule)
	}
	keep, err := w.move(&handplay.MoveInput{Player: hand.Active, Move: moveKeep, Picks: picks, At: engineAt(time.Time{})})
	if err != nil {
		return err
	}

	return w.record(keep.Events, "")
}

// playerSeated says whether a player (a non-guard member) holds a seat: THE ONE
// PLACE the rule of who can nudge lives. A guard's roll waits under his cup so
// that the players seated can watch and then nudge the table on; PlayOn is sent
// by a seated member and a guard is not one. With no player seated there is
// nobody to watch and nobody to nudge, so nothing waits: the guards play
// through inside the verb that left them alone (a leave, an unseat), exactly as
// they did before a guard's roll waited, and the hand settles. Without this rule
// the hand would sit open with its pot until someone new sat down.
func playerSeated(data SittingData) bool {
	return slices.ContainsFunc(data.Seats, func(seat core.EntityID) bool { return !isGuard(data.Settings, string(seat)) })
}

// foldGuard folds a guard's seat for the hand through the path FoldSeat uses:
// his cup cleared, the leaf's fold recorded and told as any fold is. Nothing is
// rolled for him, the turn passes, and his stake stays in the pot.
func (w *work) foldGuard(guard string) error {
	if w.data.Cup != nil && w.data.Cup.Seat == guard {
		w.data.Cup = nil
	}
	folded, err := w.fold(guard)
	if err != nil {
		return err
	}

	return w.record(folded, "")
}

// settleIfReady settles a ready hand: every payout, a guard's too, becomes a wallet
// change, and the hand is counted.
func (w *work) settleIfReady() error {
	hand, err := w.table.Hand()
	if errors.Is(err, handplay.ErrNotNow) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	if !hand.Ready {
		return nil
	}
	settled, err := w.table.Settle(&handplay.SettleInput{})
	if err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	for _, p := range settled.Shares {
		w.wallets = append(w.wallets, WalletChange{Member: string(p.Player), Delta: p.Amount})
		w.credit(string(p.Player), p.Amount)
	}
	w.data.Hands++
	result := HandResult{Hand: w.data.Hands, Pot: hand.Pot, Carry: settled.Carry}
	if result.Scores, err = closingScores(w.data, w.table); err != nil {
		return err
	}
	for _, r := range hand.Seats {
		result.Seats = append(result.Seats, ResultSeat{
			Member: string(r.Seat), Kept: slices.Clone(r.Kept), Done: r.Done, Total: r.Total,
		})
	}
	for _, winner := range settled.Winners {
		result.Winners = append(result.Winners, string(winner))
	}
	for _, p := range settled.Shares {
		result.Paid = append(result.Paid, Payment{Member: string(p.Player), Amount: p.Amount})
	}
	w.data.Results = keepResult(w.data.Results, result)
	return w.record(append(settled.Events, w.passButton()), "")
}

// maxGoAskings is the most times a guard's machine is asked within one go (a
// placeholder of ours): a game whose go can never end is bounded here.
const maxGoAskings = 20

// playAuthored plays the guards of an authored game on while a guard is the
// active seat. A game with no pieces has no cup to wait under, so his go is played
// through inside the verb, as a guard's was before his roll waited (see
// [playerSeated]). Each go: he is told his turn ([MomentTurn]), and a creature
// that cannot act is folded; then he makes the FIRST on-turn move the game lists
// that it offers him and that moves no piece, his default (see [work.defaultMove]).
// A game that offers him none he can make folds him, and the reason is recorded.
// His move is made through the one path a player's Play uses, and a failed save
// asks for the game's status as it does there.
func (w *work) playAuthored(ctx context.Context) error {
	var last string // the guard whose asking this is, and how many askings of his go it is
	askings := 0
	for {
		hand, err := w.table.Hand()
		if errors.Is(err, handplay.ErrNotNow) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("tableplay: %w", err)
		}
		active := string(hand.Active)
		if hand.Ready || !isGuard(w.data.Settings, active) {
			return nil
		}
		// ONE MOVE PER ASKING, AND AN ASKING AGAIN WHILE IT IS STILL HIS GO, as a
		// player would move again: a game may write a go that takes several moves
		// (a `turns` step done at a score). A go that can never end must not loop:
		// past maxGoAskings he is put out, the count in the record.
		if active == last {
			askings++
		} else {
			last, askings = active, 1
		}
		if askings > maxGoAskings {
			if err := w.noteMoved(active, MomentTurn, []string{fmt.Sprintf("folded: his go did not end after %d askings", maxGoAskings)}); err != nil {
				return err
			}
			if err := w.foldGuard(active); err != nil {
				return err
			}
			last, askings = "", 0
			continue
		}
		// HIS OWN MACHINE CHOOSES (S27a): in a game with no pieces the turn asks, and a
		// row that `make`s a move of the game is carried out through the one path a
		// player's Play uses, after the same checks the default's pick runs.
		raw, cannot, err := w.tell(ctx, active, MomentTurn, "", true)
		if err != nil {
			return err
		}
		if cannot {
			if err := w.foldGuard(active); err != nil {
				return err
			}
			continue
		}
		move, detail, err := w.chosenMove(ctx, active, raw)
		if err != nil {
			return err
		}
		if move == "" {
			var why string
			if move, why, err = w.defaultMove(ctx, active); err != nil {
				return err
			}
			if move != "" && w.teller != nil {
				detail = append(detail, "played the default: "+move)
			}
			if move == "" {
				detail = append(detail, "folded: "+why)
			}
		}
		if len(detail) > 0 {
			if err := w.noteMoved(active, MomentTurn, detail); err != nil {
				return err
			}
		}
		if move == "" {
			if err := w.foldGuard(active); err != nil {
				return err
			}
			continue
		}
		if !w.canRead() {
			return fmt.Errorf("%w: guard %s makes %q, which asks a save, and no Checker was given", ErrNilInput, active, move)
		}
		// A GUARD HAS NO ONE TO REFUSE FOR: the pick already asked the host "would you?"
		// for his move's changes, before any roll, and a host that would not made him
		// try the next move, or folded him with the reasons in the record.
		out, err := w.playAsk(ctx, active, move)
		if err != nil {
			return err
		}
		if out {
			if err := w.doEffects(ctx, active, move); err != nil {
				return err
			}
		}
	}
}

// chosenMove is the move his own machine chose at his turn, and the record's
// words about it: "" when no answer named one (no answer, or none that makes a
// move), or when the move he named cannot be made now, the skip and its reason in
// the words. The same checks the default's pick runs judge it (it is offered him
// now, Play accepts it, the host answers the kinds its failing ask names and
// would make those changes), never a second rule. An answer illegal for the game
// itself is ErrBadAnswer, as at the roll. A watch or a keep at his turn is skipped
// and recorded: there is nothing to watch or keep yet.
func (w *work) chosenMove(ctx context.Context, guard string, raw json.RawMessage) (move string, detail []string, err error) {
	if raw == nil {
		return "", nil, nil
	}
	a, err := w.answerFor(guard, MomentTurn, raw)
	if err != nil {
		return "", nil, err
	}

	return w.chosenFrom(ctx, guard, a)
}

// chosenFrom is chosenMove for an answer already read and judged against the game
// ([work.answerFor]): the one filter and the default's own checks, the skip and its
// reason in the record's words.
func (w *work) chosenFrom(ctx context.Context, guard string, a Answer) (move string, detail []string, err error) {
	if a.Watch || a.Keep != nil {
		detail = append(detail, "skipped the watch and the keep: his go has none")
	}
	for named := range a.Make {
		if why, ok := guardMakes(w.table.Rules(), named); !ok {
			return "", append(detail, "skipped "+named+": "+why), nil
		}
		offered, err := w.table.Offered(&handplay.OfferedInput{Player: core.EntityID(guard)})
		if err != nil {
			return "", nil, fmt.Errorf("tableplay: %w", err)
		}
		if !slices.Contains(offered, named) {
			return "", append(detail, "skipped "+named+": it is not offered him now"), nil
		}
		made, whys, err := w.firstMakeable(ctx, guard, []string{named})
		if err != nil {
			return "", nil, err
		}
		if made == "" {
			return "", append(detail, "skipped "+named+": "+strings.Join(whys, "; ")), nil
		}

		return made, detail, nil
	}

	return "", detail, nil
}

// guardMakes says whether a guard may make the move on his go at all, and why
// not: it is made on a turn (so it ends his go) and moves no piece. The ONE
// filter both the default's pick and a row's choice are judged by.
func guardMakes(rules handplay.Rules, name string) (why string, ok bool) {
	at := slices.IndexFunc(rules.Play.Moves, func(m game.Move) bool { return m.Name == name })
	switch {
	case at < 0:
		return "the game has no such move", false
	case !rules.Play.Moves[at].OnTurn:
		return "it is not made on a turn, so it never ends his go", false
	case slices.ContainsFunc(rules.Verbs, func(v handplay.MoveVerbs) bool { return v.Move == name }):
		return "it moves a piece", false
	}

	return "", true
}

// defaultMove is the move an authored game's guard makes on his go: the first
// move the game lists for the round, in the author's order, that is offered him,
// moves no piece, and the table can make. It returns "" and why when there is
// none to make.
//
// WHO CHOOSES FOR A GUARD IS A LEAD CALL, EASY TO CHANGE (S23c): the author's
// order is the guard's preference. The creature's own behaviour (its answer keys)
// is not consulted at a table today; asking it would be a new seam from the table
// to the creature's machine, and this function is the one place it would go.
func (w *work) defaultMove(ctx context.Context, guard string) (move, why string, err error) {
	rules := w.table.Rules()
	offered, err := w.table.Offered(&handplay.OfferedInput{Player: core.EntityID(guard)})
	if err != nil {
		return "", "", fmt.Errorf("tableplay: %w", err)
	}
	// offered is in the order the round lists its moves: the game's own order.
	var candidates []string
	for _, name := range offered {
		if _, ok := guardMakes(rules, name); ok {
			candidates = append(candidates, name)
		}
	}
	if len(candidates) == 0 {
		return "", "no default move: the game offers him no on-turn move that moves no piece", nil
	}
	move, whys, err := w.firstMakeable(ctx, guard, candidates)
	if err != nil {
		return "", "", err
	}
	if move == "" {
		return "", "no default move he can make: " + strings.Join(whys, "; "), nil
	}

	return move, "", nil
}

// firstMakeable is the first of the moves, in order, that a player in the
// guard's seat could make: Play accepts it, the host answers the kinds its failing
// asks, and the host WOULD make those changes ("would you?" is asked before any
// roll, as Play asks it). A refusal is a reason to try the next; a fault is not,
// and ends the pick. When none can be made it returns "" and each reason, in order.
func (w *work) firstMakeable(ctx context.Context, guard string, moves []string) (move string, whys []string, err error) {
	return firstPlayable(moves, func(name string) (string, error) {
		if _, err := w.movePlayable(name); err != nil {
			return err.Error(), nil
		}
		if err := w.needsEffects(guard, name); err != nil {
			return "", err
		}
		if err := w.wouldEffects(ctx, guard, name); err != nil {
			if errors.Is(err, ErrRefused) {
				return err.Error(), nil
			}
			return "", err
		}

		return "", nil
	})
}

// firstPlayable is the first of the moves, in the order given, that try accepts
// (an empty reason). A reason skips the move and is kept; an error ends the pick.
// When none is accepted it returns "" and each reason, in the same order.
func firstPlayable(moves []string, try func(string) (why string, err error)) (move string, whys []string, err error) {
	for _, name := range moves {
		why, err := try(name)
		if err != nil {
			return "", nil, err
		}
		if why == "" {
			return name, nil, nil
		}
		whys = append(whys, why)
	}

	return "", whys, nil
}
