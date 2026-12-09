// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// Roller is the one die source a verb rolls with.
type Roller interface {
	RollN(ctx context.Context, count, size int) ([]int, error)
}

// DealInput is the input to Deal.
type DealInput struct {
	Data   SittingData
	Member string
	Roller Roller

	// At is the verb's time on the host's own clock, which stamps the cup of a
	// guard whose roll this verb puts down (he waits his beat there, like a
	// player). THE HOST MUST SET IT; a value a client sent is never read. Zero is
	// legal.
	At time.Time

	// Teller tells each guard what a player in his seat would be told and
	// carries out his answer. Nil: no seat answers, and every guard keeps the
	// best two.
	Teller Teller

	// Checker rolls a guard's Perception and a guard's turn, the same seam a
	// player's Watch and Turn use. Nil is fine until an answer needs it; the
	// verb is then refused (ErrNilInput) and changes nothing.
	Checker Checker

	// Statuses is asked for the status an authored game gives when a guard's
	// save fails in this verb's go. Nil is fine for a game that gives none; for
	// a game that does, a guard's move that may give one with no Statuses is
	// ErrNilInput, refused before the save is rolled.
	Statuses Statuses

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. When it is given it is judged at once
	// (a kind the game names that it does not list is ErrBadSettings) and the old
	// seams below are not read. When it is nil they are bridged into one ([HostOf]).
	Host Host

	// Door takes every coin and every use the verb pays, and says paid or
	// refused. Nil is ErrNilInput: this verb can pay or pay out.
	Door Door
}

// DealOutput is the result of Deal.
type DealOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
	// Faults are the changes the host failed to make with an error that was no
	// refusal; the verb went on (see [Fault]).
	Faults []Fault
}

// Deal opens the next hand for any seated player. Dealt in, in table order:
// every guard whose purse covers the stake, and every player not sitting out
// whose wallet covers it. The stake is taken: a WalletChange of minus the
// stake per player, the purse reduced per guard. Steps: dealt, turn, then the
// first guard's roll goes under his cup and waits (see [PlayOn]).
//
// It returns ErrNilInput (a nil Roller included), ErrHandOpen, ErrNotSeated,
// ErrGuardSeat, ErrCannotCover when a player not sitting out has no wallet
// entry or a negative one or when the dealer is not dealt in, and
// ErrNotEnoughSeats when fewer than two seats are dealt in, judged before any
// guard is told. When the guards' own answers (that their creatures cannot act)
// leave fewer than two, no hand is opened and no error is returned: the seats
// that sat out are told, and no coin moves. A roller error is returned wrapped.
func Deal(ctx context.Context, in *DealInput) (*DealOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || missingDoor(in.Host, in.Door) {
		return nil, fmt.Errorf("%w: Deal", ErrNilInput)
	}
	if err := needsChecker(in.Teller, !missingChecker(in.Host, in.Checker), "Deal"); err != nil {
		return nil, err
	}
	host, explicit := resolve(in.Host, in.Checker, in.Door, in.Statuses)
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	w.at = in.At
	w.teller = in.Teller
	if err := w.begin(ctx, host, explicit); err != nil {
		return nil, err
	}
	if w.data.Closed {
		return nil, fmt.Errorf("%w", ErrTableClosed)
	}
	if w.handOpen() {
		return nil, fmt.Errorf("%w", ErrHandOpen)
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	// A MARKED SEAT'S WATCH IS ROLLED THROUGH THE CHECKER at this deal, so a deal
	// that would roll one with no Checker is refused before anything changes.
	// Judged from the seats that would be tried (a seat that then cannot pay
	// still refuses it: the host always hands the Checker it has).
	if missingChecker(in.Host, in.Checker) {
		for _, seat := range dealCandidates(w.data) {
			if held, _ := w.watchNext(string(seat)); held > 0 && !isGuard(w.data.Settings, string(seat)) {
				return nil, fmt.Errorf("%w: Deal: %s is marked to watch, and no Checker was given", ErrNilInput, seat)
			}
		}
	}
	stake := w.data.Settings.Stake.Copper
	var in2 []core.EntityID
	dealerIn := false
	for _, seat := range dealCandidates(w.data) {
		member := string(seat)
		dealt, err := w.canPay(ctx, member, costStake, stake)
		if err != nil {
			return nil, err
		}
		if dealt {
			in2 = append(in2, seat)
			dealerIn = dealerIn || member == in.Member
		}
	}
	if !dealerIn {
		return nil, fmt.Errorf("%w: dealer %s is not dealt in", ErrCannotCover, in.Member)
	}
	if len(in2) < 2 {
		return nil, fmt.Errorf("%w: %d dealt in", ErrNotEnoughSeats, len(in2))
	}
	// EACH GUARD SEAT THAT WOULD BE DEALT IN IS TOLD a hand is being dealt,
	// before his stake is taken. A creature that cannot act sits the hand out:
	// no stake, no dice. The refusals above come first, so a deal that cannot
	// happen tells nobody.
	var notDealt []string
	if w.teller != nil {
		in3 := in2[:0:0]
		for _, seat := range in2 {
			member := string(seat)
			if isGuard(w.data.Settings, member) {
				_, cannot, err := w.tell(ctx, member, MomentDealing, "", false)
				if err != nil {
					return nil, err
				}
				if cannot {
					notDealt = append(notDealt, member)
					continue
				}
			}
			in3 = append(in3, seat)
		}
		in2 = in3
		if len(in2) < 2 {
			// THE DEAL IS NOT REFUSED: the guards were told, and a telling can
			// step a machine, so a refusal now would have changed NPC state for
			// a hand that never started. The hand is not opened; every seat is
			// told who sat it out, and no coin moves. A shortage the table can
			// see without asking was refused above, before anyone was told.
			for _, member := range notDealt {
				if err := w.stepFor(Step{Kind: StepNotDealt, Seat: member}, sight{}); err != nil {
					return nil, err
				}
			}

			why := fmt.Sprintf("only %d %s could play the hand, and a hand needs two; no stake was taken",
				len(in2), plural(len(in2), "seat", "seats"))
			if err := w.stepFor(Step{Kind: StepNoHand, Detail: []string{why}}, sight{}); err != nil {
				return nil, err
			}

			return &DealOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
		}
	}
	opened, err := w.openHand(ctx, in2, stake)
	if err != nil {
		return nil, err
	}
	if err := w.record(opened, in.Member); err != nil {
		return nil, err
	}
	for _, member := range notDealt {
		if err := w.stepFor(Step{Kind: StepNotDealt, Seat: member}, sight{}); err != nil {
			return nil, err
		}
	}
	if err := w.watchMarked(ctx); err != nil {
		return nil, err
	}
	if err := w.finish(ctx, in.Roller); err != nil {
		return nil, err
	}
	return &DealOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
}

// dealCandidates is the seats a Deal would try to deal in, judged from the
// sitting alone, in table order: every seated guard and every seated player not
// sitting out. The Door then answers which of them can pay. Deal and the offers
// read it, so the two cannot disagree on who is a candidate.
func dealCandidates(data SittingData) []core.EntityID {
	var out []core.EntityID
	for _, seat := range data.Seats {
		member := string(seat)
		if slices.Contains(data.SittingOut, member) && !isGuard(data.Settings, member) {
			continue
		}
		out = append(out, seat)
	}

	return out
}

// RollInput is the input to Roll.
type RollInput struct {
	Data   SittingData
	Member string
	Roller Roller

	// At is when the roll goes under the cup. THE HOST MUST SET IT FROM ITS
	// OWN CLOCK; a value a client sent is never read. Show judges the beat
	// against it.
	At time.Time

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. When it is given it is judged at once
	// (a kind the game names that it does not list is ErrBadSettings) and the old
	// seams below are not read. When it is nil they are bridged into one ([HostOf]).
	Host Host

	// Door is read for each guard's coin, which the steps' views show. Nil is ErrNilInput.
	Door Door
}

// RollOutput is the result of Roll.
type RollOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Roll rolls the active player's unkept dice and puts them under the cup: the
// faces are told only to the roller (step rolled), every other seated member
// is told a roll is down (step cupped), and Show brings them up after the
// game's beat. A roll never ends a turn, so no guard's roll goes down. It returns
// ErrNilInput (a nil Roller included), ErrNotSeated, ErrGuardSeat, ErrNoHand
// between hands, ErrNotYourTurn unless the member is the hand's active seat,
// ErrNotShown while a roll is still under the cup, and the leaf's ErrMustKeep
// wrapped, returned before the roller is asked when faces are already showing.
func Roll(ctx context.Context, in *RollInput) (*RollOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || missingDoor(in.Host, in.Door) {
		return nil, fmt.Errorf("%w: Roll", ErrNilInput)
	}
	host, explicit := resolve(in.Host, nil, in.Door, nil)
	w, hand, err := loadForPlay(in.Data, in.Member)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, host, explicit); err != nil {
		return nil, err
	}
	if w.data.Cup != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotShown, w.data.Cup.Seat)
	}
	kept := 0
	for _, hs := range hand.Seats {
		if string(hs.Seat) == in.Member {
			kept = len(hs.Kept)
			if len(hs.Rolled) > 0 {
				// a refused act rolls nothing: the faces are showing, so keep first.
				return nil, fmt.Errorf("tableplay: %w", tablegame.ErrMustKeep)
			}
		}
	}
	rules := w.data.Settings.Game.Rules
	faces, err := in.Roller.RollN(ctx, rules.Dice-kept, rules.Sides)
	if err != nil {
		return nil, fmt.Errorf("tableplay: %s rolls: %w", in.Member, err)
	}
	if err := w.rollUnderCup(in.Member, faces, in.At); err != nil {
		return nil, err
	}
	return &RollOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// KeepInput is the input to Keep. Picks index the faces showing.
type KeepInput struct {
	Data   SittingData
	Member string
	Picks  []int
	Roller Roller

	// At is the verb's time on the host's own clock, which stamps the cup of a
	// guard whose roll this verb puts down (he waits his beat there, like a
	// player). THE HOST MUST SET IT; a value a client sent is never read. Zero is
	// legal.
	At time.Time

	// Teller tells each guard what a player in his seat would be told and
	// carries out his answer. Nil: no seat answers, and every guard keeps the
	// best two.
	Teller Teller

	// Checker rolls a guard's Perception and a guard's turn, the same seam a
	// player's Watch and Turn use. Nil is fine until an answer needs it; the
	// verb is then refused (ErrNilInput) and changes nothing.
	Checker Checker

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. When it is given it is judged at once
	// (a kind the game names that it does not list is ErrBadSettings) and the old
	// seams below are not read. When it is nil they are bridged into one ([HostOf]).
	Host Host

	// Door takes every coin and every use the verb pays, and says paid or
	// refused. Nil is ErrNilInput: this verb can pay or pay out.
	Door Door
}

// KeepOutput is the result of Keep.
type KeepOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
	// Faults are the changes the host failed to make with an error that was no
	// refusal; the verb went on (see [Fault]).
	Faults []Fault
}

// Keep keeps dice from the active player's roll once it has been shown. Steps: kept, then turn; then
// when a guard has the turn his roll goes under his cup and waits ([PlayOn]);
// a ready hand settles: paid per winner in play
// order, settled, button. It returns ErrNilInput (a nil Roller included),
// ErrNotSeated, ErrGuardSeat, ErrNoHand, ErrNotYourTurn, ErrNotShown while a roll is still under the cup, and the leaf's
// ErrMustRoll, ErrBadPick and ErrKeepTooFew wrapped.
func Keep(ctx context.Context, in *KeepInput) (*KeepOutput, error) {
	if in == nil || in.Member == "" || in.Roller == nil || missingDoor(in.Host, in.Door) {
		return nil, fmt.Errorf("%w: Keep", ErrNilInput)
	}
	if err := needsChecker(in.Teller, !missingChecker(in.Host, in.Checker), "Keep"); err != nil {
		return nil, err
	}
	host, explicit := resolve(in.Host, in.Checker, in.Door, nil)
	w, hand, err := loadForPlay(in.Data, in.Member)
	if err != nil {
		return nil, err
	}
	w.at = in.At
	w.teller = in.Teller
	if err := w.begin(ctx, host, explicit); err != nil {
		return nil, err
	}
	if w.data.Cup != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotShown, w.data.Cup.Seat)
	}
	if err := w.checkKeep(hand, in.Member, in.Picks); err != nil {
		return nil, err
	}
	keep, err := w.move(&handplay.MoveInput{Player: core.EntityID(in.Member), Move: moveKeep, Picks: in.Picks, At: engineAt(time.Time{})})
	if err != nil {
		return nil, err
	}
	if err := w.record(keep.Events, ""); err != nil {
		return nil, err
	}
	if err := w.finish(ctx, in.Roller); err != nil {
		return nil, err
	}
	return &KeepOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets, Faults: w.faults}, nil
}

// loadForPlay is the start of Roll and Keep: load, the seat checks, an open
// hand, and the member being the active seat.
func loadForPlay(data SittingData, member string) (*work, *handplay.HandView, error) {
	w, err := load(data)
	if err != nil {
		return nil, nil, err
	}
	if err := w.refuseSeat(member); err != nil {
		return nil, nil, err
	}
	hand, err := w.hand()
	if err != nil {
		return nil, nil, err
	}
	if string(hand.Active) != member {
		return nil, nil, fmt.Errorf("%w: %s", ErrNotYourTurn, member)
	}
	return w, hand, nil
}

// ShowInput is the input to Show.
type ShowInput struct {
	Data   SittingData
	Member string

	// At is when the roll is shown. THE HOST MUST SET IT FROM ITS OWN CLOCK; a
	// value a client sent is never read.
	At time.Time

	// Host is what every request the verb makes is asked of: one seam for the
	// rolls, the payments and the statuses. When it is given it is judged at once
	// (a kind the game names that it does not list is ErrBadSettings) and the old
	// seams below are not read. When it is nil they are bridged into one ([HostOf]).
	Host Host

	// Door is read for each guard's coin, which the steps' views show. Nil is ErrNilInput.
	Door Door
}

// ShowOutput is the result of Show.
type ShowOutput struct {
	Data    SittingData
	Steps   []Step
	Wallets []WalletChange
}

// Show brings the member's roll up from under the cup, in front of the whole
// table: one public shown step carrying the faces, marked Slow when it comes
// after twice the game's beat (a game with no beat is never slow). It never takes faces from the caller: the faces
// are the ones rolled. It returns ErrNilInput, ErrNotSeated, ErrGuardSeat,
// ErrNoCup unless the cup is this member's, and ErrBeatNotPassed while At is
// before the roll's time plus the beat.
func Show(ctx context.Context, in *ShowInput) (*ShowOutput, error) {
	if in == nil || in.Member == "" || missingDoor(in.Host, in.Door) {
		return nil, fmt.Errorf("%w: Show", ErrNilInput)
	}
	host, explicit := resolve(in.Host, nil, in.Door, nil)
	w, err := load(in.Data)
	if err != nil {
		return nil, err
	}
	if err := w.begin(ctx, host, explicit); err != nil {
		return nil, err
	}
	if err := w.refuseSeat(in.Member); err != nil {
		return nil, err
	}
	cup := w.data.Cup
	if cup == nil || cup.Seat != in.Member {
		return nil, fmt.Errorf("%w: %s", ErrNoCup, in.Member)
	}
	beat := beatOf(w.data.Settings)
	if beat > 0 && in.At.Before(cup.notBefore(beat)) {
		return nil, fmt.Errorf("%w: %s", ErrBeatNotPassed, in.Member)
	}
	// A game with no beat has nothing to be slow against.
	slow := beat > 0 && in.At.After(cup.slowAfter(beat))
	// THE ENGINE'S CUP WAITS 0, so it is handed a time no earlier than the roll.
	at := max(engineAt(in.At).UnixNano(), engineAt(cup.RolledAt).UnixNano())
	if err := w.lift(in.Member, time.Unix(0, at).UTC(), slow); err != nil {
		return nil, err
	}

	return &ShowOutput{Data: w.save(), Steps: w.steps, Wallets: w.wallets}, nil
}

// rollUnderCup puts a roll under the member's cup, a player's Roll and a guard's
// roll alike: the faces go to the game's roll, the cup is the member's from `at`
// (the host's clock for a player; a guard has none, so the zero time), and the
// roll is recorded as told to the roller with a cupped step for everyone else.
func (w *work) rollUnderCup(member string, faces []int, at time.Time) error {
	rolled, err := w.move(&handplay.MoveInput{Player: core.EntityID(member), Move: moveRoll, Faces: faces, At: engineAt(at)})
	if err != nil {
		return err
	}
	// THE GAME COUNTS THE ROLL: a telling's `roll` reads this score.
	if _, err := w.table.AddToScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: scoreRolls, Amount: 1}); err != nil {
		return fmt.Errorf("tableplay: %w", err)
	}
	w.data.Cup = &Cup{Seat: member, RolledAt: at}
	w.cupper = member
	err = w.record(rolled.Events, "")
	w.cupper = ""

	return err
}

// lift brings the member's roll up from under the cup in front of the whole
// table, a player's Show and a guard's alike: one public shown step carrying
// the faces as they are now. THE BEAT IS NOT ASKED HERE: it is the table's rule
// on a player's own Show (ruling A), judged before this is called, and a guard's
// wait is judged by [PlayOn] against the same cup stamp. `at` is the time the engine is handed.
func (w *work) lift(member string, at time.Time, slow bool) error {
	if _, err := w.move(&handplay.MoveInput{Player: core.EntityID(member), Move: moveShow, At: at}); err != nil {
		return err
	}
	hand, err := w.hand()
	if err != nil {
		return err
	}
	var faces []int
	for _, hs := range hand.Seats {
		if string(hs.Seat) == member {
			faces = slices.Clone(hs.Rolled)
		}
	}
	w.data.Cup = nil
	view, err := buildView(w.data, w.table, w.purses, sight{})
	if err != nil {
		return err
	}
	w.steps = append(w.steps, Step{Kind: StepShown, Seat: member, Faces: faces, Slow: slow, View: view})

	return nil
}

// openHand deals the seats in, in play order from the button, and has each pay
// the stake at the game's pay wait, all in the one verb: the hand opens with
// the last stake. Each seat the game waits on is asked of the Door by the open
// step's cost key and, once paid, recorded with the engine's paid verb. It
// returns the events in the order the table has always told them.
//
// A Pay the Door refuses after its CanPay said yes ends the verb with
// ErrCannotPay: the table is dropped, so the sitting is unchanged, and the Pays
// the Door made before it stand with the Door.
func (w *work) openHand(ctx context.Context, in []core.EntityID, stake int) ([]handplay.Event, error) {
	var order []core.EntityID
	start := slices.Index(w.data.Seats, w.data.Button)
	for k := range w.data.Seats {
		seat := w.data.Seats[(start+k)%len(w.data.Seats)]
		if slices.Contains(in, seat) {
			order = append(order, seat)
		}
	}
	dealt, err := w.table.Deal(&handplay.DealInput{Players: order})
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	events := dealt.Events
	wait, err := w.table.Next()
	if err != nil {
		return nil, fmt.Errorf("tableplay: %w", err)
	}
	if wait.Kind != game.WaitPay {
		return nil, fmt.Errorf("tableplay: the game waits on %q after a deal, not on a payment", wait.Kind)
	}
	for _, seat := range wait.Players {
		if err := w.payCoin(ctx, string(seat), wait.Key, stake); err != nil {
			return nil, err
		}
		paid, err := w.table.Paid(&handplay.PaidInput{Player: seat, Amount: stake})
		if err != nil {
			return nil, fmt.Errorf("tableplay: %w", err)
		}
		events = append(events, paid.Events...)
	}

	return events, nil
}

// move makes one move of the game. A refusal the table has always given by a
// name keeps that name (tablegame's), and the game's own stays reachable.
func (w *work) move(in *handplay.MoveInput) (*handplay.Output, error) {
	out, err := w.table.Move(in)
	if err != nil {
		return nil, oldName(err)
	}

	return out, nil
}

// oldName wraps a refusal of the game or the pieces with the sentinel the table
// has always refused with, so errors.Is holds for both (until S15 moves them).
func oldName(err error) error {
	var old error
	switch {
	case errors.Is(err, handplay.ErrKeepTooFew):
		old = tablegame.ErrKeepTooFew
	case errors.Is(err, pieces.ErrBadPick):
		return fmt.Errorf("tableplay: %w: an index of the dice is out of range or repeated (%w)", tablegame.ErrBadPick, err)
	case errors.Is(err, pieces.ErrBadFaces):
		old = tablegame.ErrBadDice
	case errors.Is(err, pieces.ErrBadFace):
		old = tablegame.ErrBadFace
	default:
		return fmt.Errorf("tableplay: %w", err)
	}

	return fmt.Errorf("tableplay: %w: %w", old, err)
}

// checkKeep refuses a keep the table has always refused, in the table's own
// words and in the order it did: nothing showing, a pick out of range or
// repeated, too few kept. The engine refuses the same keeps (with its own
// words), so this is only the sentences.
func (w *work) checkKeep(hand *handplay.HandView, member string, picks []int) error {
	for _, hs := range hand.Seats {
		if string(hs.Seat) != member {
			continue
		}
		showing := len(hs.Rolled)
		if showing == 0 {
			return fmt.Errorf("tableplay: %w: %s", tablegame.ErrMustRoll, member)
		}
		for i, p := range picks {
			if p < 0 || p >= showing {
				return fmt.Errorf("tableplay: %w: index %d of %d faces showing", tablegame.ErrBadPick, p, showing)
			}
			if slices.Contains(picks[:i], p) {
				return fmt.Errorf("tableplay: %w: index %d picked twice", tablegame.ErrBadPick, p)
			}
		}
		if need := keepFloor(w.data.Settings.Game.Rules.KeepAtLeast, showing); len(picks) < need {
			return fmt.Errorf("tableplay: %w: kept %d, need at least %d", tablegame.ErrKeepTooFew, len(picks), need)
		}
	}

	return nil
}

// keepFloor is the fewest dice a keep takes: the rule's minimum, or every die
// showing when fewer show. Keep enforces it, the offer carries it, and a
// guard's keeps top up to it, so all read the one number.
func keepFloor(atLeast, showing int) int { return min(atLeast, showing) }
