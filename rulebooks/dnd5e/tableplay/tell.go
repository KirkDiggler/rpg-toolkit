// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// tell.go is the table telling its guards and carrying out what they answer.
//
// A TELLING IS BUILT FROM THE VIEW A PLAYER IN THAT SEAT WOULD HAVE
// ([buildView] with the guard as the viewer), never from the table's whole
// truth, so what a guard is handed can only ever be what that seat sees: his
// own dice and the open pot, never another seat's cupped dice.

// numbersFor is the numbers handed to a seat, by name, from the view that seat
// would have: a fresh map, every key present at every telling (zero when there
// is nothing to count). Beside the fixed numbers it hands every score of the
// game by its own name (a seat's own value for a per-player score) and, for each
// place the seat sees, `<place>.<face>`: how many of its own pieces there show
// that face.
func (w *work) numbersFor(member string, roll int) (map[string]int, error) {
	view, err := buildView(w.data, w.table, w.purses, sight{viewer: member})
	if err != nil {
		return nil, err
	}
	rules := factsOf(w.data.Settings.Game).Rules
	out := map[string]int{
		NumberPot: 0, NumberStake: view.Stake, NumberKept: 0, NumberDiceLeft: 0,
		NumberRoll: roll, NumberBestShowing: 0,
	}
	// The numbers are read from the table's own rules when the game is written
	// (the settings' dice game, whose rules hold only the cheats the table allows,
	// builds its own).
	named, ok := w.table.Rules(), true
	if w.data.Settings.Game.Authored == nil {
		named, ok = rulesForNumbers(w.data.Settings.Game)
	}
	if !ok {
		return out, nil
	}
	for _, def := range scoreNumbers(named) {
		out[def.Name] = 0
	}
	places := seenPlaces(named)
	for _, place := range places {
		for face := 1; face <= rules.Sides; face++ {
			out[placeNumber(place, face)] = 0
		}
	}
	if view.Hand == nil {
		return out, nil
	}
	out[NumberPot] = view.Hand.Pot
	held := w.table.ScoreDefs()
	for _, def := range scoreNumbers(named) {
		if !slices.ContainsFunc(held, func(d game.Score) bool { return d.Name == def.Name }) {
			continue // a move the table does not allow: its score is not in this game
		}
		who := core.EntityID("")
		if def.PerPlayer {
			who = core.EntityID(member)
		}
		n, err := w.table.Score(def.Name, who)
		if err != nil {
			return nil, fmt.Errorf("tableplay: %w", err)
		}
		out[def.Name] = n
	}
	for _, seat := range view.Hand.Seats {
		if seat.Member != member {
			continue
		}
		out[NumberKept] = len(seat.Kept)
		out[NumberDiceLeft] = rules.Dice - len(seat.Kept)
		best := 0
		for i, face := range seat.Rolled {
			score := rules.FaceScores[face-1]
			if i == 0 || (rules.Low && score < best) || (!rules.Low && score > best) {
				best = score
			}
		}
		out[NumberBestShowing] = best
	}
	for _, place := range places {
		faces, err := w.table.FacesIn(core.EntityID(member), place)
		if err != nil {
			return nil, fmt.Errorf("tableplay: %w", err)
		}
		for _, face := range faces {
			out[placeNumber(place, face)]++
		}
	}

	return out, nil
}

// needsChecker is the first act of every verb that takes a Teller and plays
// guards on: a Teller may answer with a watch or a turn, and both roll through
// the Checker, so a verb given one and no Checker is refused (ErrNilInput)
// before any die is rolled or any guard is told. A refusal must not consume
// randomness.
func needsChecker(teller Teller, host Host, verb string) error {
	if teller != nil && !lists(host, KindSkillCheck) {
		return fmt.Errorf("%w: %s: a Teller may answer with a watch or a turn, and no Checker was given", ErrNilInput, verb)
	}

	return nil
}

// tell tells a guard something and returns the bytes of his answer, nil for
// none. A nil Teller tells nobody. An answer to a telling that does not ask is
// dropped. It also reports whether he answered that his creature cannot act,
// read at [MomentDealing], [MomentDealt] and [MomentTurn] only. Asking writes
// no step.
func (w *work) tell(ctx context.Context, guard string, moment Moment, about string, asks bool) (json.RawMessage, bool, error) {
	if w.teller == nil {
		return nil, false, nil
	}
	// THE ROLL IS THE GAME'S OWN COUNT of the guard's rolls this hand, read only
	// while his go is being played: a telling about another guard's turn (a
	// caught, a sat) carries no roll of his.
	roll := 0
	if w.rolling == guard {
		n, err := w.table.Score(scoreRolls, core.EntityID(guard))
		if err != nil {
			return nil, false, fmt.Errorf("tableplay: %w", err)
		}
		roll = n
	}
	numbers, err := w.numbersFor(guard, roll)
	if err != nil {
		return nil, false, err
	}
	in := &Telling{
		Member: guard, Table: w.data.Settings.ID, Moment: moment, About: about,
		Numbers: numbers, Asks: asks,
	}
	told, err := w.teller.Tell(ctx, in)
	if err != nil {
		return nil, false, fmt.Errorf("tableplay: guard %s is told %s: %w", guard, moment, err)
	}
	if told == nil {
		return nil, false, nil
	}
	cannot := told.CannotAct && (moment == MomentDealing || moment == MomentDealt || moment == MomentTurn || moment == MomentRolled)
	if cannot || !asks || len(told.Answer) == 0 {
		return nil, cannot, nil
	}

	return slices.Clone(told.Answer), false, nil
}

// answerFor reads a guard's answer and refuses it with ErrBadAnswer when the
// table cannot carry it out: it cannot be read, asks for what the game cannot
// do, or is closed now (a turn with none left).
func (w *work) answerFor(guard string, moment Moment, raw json.RawMessage) (Answer, error) {
	a, err := readAnswer(raw)
	if err == nil {
		held := w.table.Rules()
		err = checkAnswer(w.data.Settings.Game, &held, raw)
	}
	if err != nil {
		return Answer{}, fmt.Errorf("tableplay: guard %s answers %s: %w", guard, moment, err)
	}
	// HAVING NO TURN LEFT IS AN ORDINARY STATE OF A HAND, not an illegal answer:
	// an answer that asks for a turn he cannot make is carried out without it,
	// the skip and its reason recorded, so a guard's row never fails the verb
	// of the player whose move it is. What is refused here is an answer illegal
	// for the game itself (it cannot be read, a face the die lacks, a count out
	// of range): that can only arrive if the site check was bypassed.
	return a, nil
}

// tellSat tells every guard seated that someone sat down.
func (w *work) tellSat(ctx context.Context, sitter string) error {
	for _, seat := range w.data.Seats {
		guard := string(seat)
		if guard == sitter || !isGuard(w.data.Settings, guard) {
			continue
		}
		if _, _, err := w.tell(ctx, guard, MomentSat, sitter, false); err != nil {
			return err
		}
	}

	return nil
}

// noteMoved writes the record-only step that says what the table did with an
// answer.
func (w *work) noteMoved(guard string, moment Moment, detail []string) error {
	return w.stepFor(Step{Kind: StepMoved, Seat: guard, RecordOnly: true, Moment: string(moment), Detail: detail}, sight{})
}

// guardDealt tells a guard he is dealt in, once a hand before his first roll.
// A watch he answers is made through the Checker (he is told this once a hand,
// before anything else he does, so he cannot be watching already);
// a keep or a turn is skipped, there being nothing rolled yet. No answer does
// nothing and records nothing.
func (w *work) guardDealt(ctx context.Context, guard string) (cannotAct bool, err error) {
	raw, cannot, err := w.tell(ctx, guard, MomentDealt, "", true)
	if err != nil || cannot || raw == nil {
		return cannot, err
	}
	a, err := w.answerFor(guard, MomentDealt, raw)
	if err != nil {
		return false, err
	}
	var detail []string
	if a.Watch {
		if !w.canRead() {
			return false, fmt.Errorf("%w: guard %s watches, and no Checker was given", ErrNilInput, guard)
		}
		if err := w.watch(ctx, guard); err != nil {
			return false, err
		}
		detail = append(detail, "watches")
	}
	if a.Make != nil || a.Keep != nil {
		detail = append(detail, "skipped the turn and the keep: nothing is rolled yet")
	}

	return false, w.noteMoved(guard, MomentDealt, detail)
}

// guardRolled tells a guard what is under his cup and carries out his answer,
// asking again after a turn that keeps nothing. THE ASKS ARE BOUNDED BY THE
// TURNS: an ask that goes on has just made a turn, a turn improves a die, and a
// turn that cannot be made (none left, nothing to improve) is skipped, which
// ends the asking, so no answer can keep him asking. It
// returns the keep rule he answered, and whether he answered one: without, the
// default (best two) is kept.
//
// A turn the table cannot make (none left, nothing to improve) is skipped,
// the reason recorded, and a keep on the same answer is still made. An answer
// that only turned is asked again, with fresh numbers; when the turn could not
// be made, or when he answers nothing after the first,
// the default keep is made and the fall back is recorded. No answer to the
// first ask is today's default and records nothing.
func (w *work) guardRolled(ctx context.Context, guard string) (rule KeepRule, kept, cannot bool, err error) {
	for ask := 1; ; ask++ {
		raw, cannotAct, err := w.tell(ctx, guard, MomentRolled, "", true)
		if err != nil {
			return KeepRule{}, false, false, err
		}
		// A GUARD WHO CANNOT ACT WHEN HIS WAIT ENDS is read at the first telling
		// only: the caller folds him, and nothing of his answer is carried out.
		if ask == 1 && cannotAct {
			return KeepRule{}, false, true, nil
		}
		if raw == nil {
			if ask == 1 {
				return KeepRule{}, false, false, nil
			}

			return KeepRule{}, false, false, w.fallBack(guard, "no answer after a turn")
		}
		a, err := w.answerFor(guard, MomentRolled, raw)
		if err != nil {
			return KeepRule{}, false, false, err
		}
		var detail []string
		if a.Watch {
			detail = append(detail, "skipped the watch: it is decided before the first roll")
		}
		turned := false
		for move, rule := range a.Make {
			made, why, err := w.makeMove(ctx, guard, move, rule)
			if err != nil {
				return KeepRule{}, false, false, err
			}
			turned = made
			if made {
				detail = append(detail, "made "+move+" on his "+rule.Pick+" die")
			} else {
				detail = append(detail, "skipped "+move+": "+why)
			}
		}
		if a.Keep != nil {
			detail = append(detail, "kept")
			return *a.Keep, true, false, w.noteMoved(guard, MomentRolled, detail)
		}
		if err := w.noteMoved(guard, MomentRolled, detail); err != nil {
			return KeepRule{}, false, false, err
		}
		if !turned {
			return KeepRule{}, false, false, w.fallBack(guard, "he kept nothing and made no turn")
		}
	}
}

// fallBack records that the default keep is made, and why.
func (w *work) fallBack(guard, why string) error {
	return w.noteMoved(guard, MomentRolled, []string{"fell back to keeping the best two: " + why})
}

// rolledFaces is the faces a guard has rolled and not kept, as they are now.
func (w *work) rolledFaces(guard string) ([]int, error) {
	hand, err := w.table.Hand()
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	for _, hs := range hand.Seats {
		if hs.Seat == core.EntityID(guard) {
			return slices.Clone(hs.Rolled), nil
		}
	}

	return nil, nil
}
