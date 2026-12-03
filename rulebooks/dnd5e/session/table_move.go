package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_move.go is the host verb for a game table (rpg-project#1458). The
// session owns no rule of the game: it loads the sitting, hands it to
// tableplay with the session's dice, applies the wallet changes tableplay
// hands back, records each step, and saves.

// TableMoveKind is one move a player makes at a game table.
type TableMoveKind string

const (
	// TableMoveSit takes the next seat at the table.
	TableMoveSit TableMoveKind = "sit"
	// TableMoveLeave leaves the table.
	TableMoveLeave TableMoveKind = "leave"
	// TableMoveSitOut asks not to be dealt in.
	TableMoveSitOut TableMoveKind = "sit_out"
	// TableMoveSitIn asks to be dealt in again.
	TableMoveSitIn TableMoveKind = "sit_in"
	// TableMoveDeal opens the next hand.
	TableMoveDeal TableMoveKind = "deal"
	// TableMoveRoll rolls the active seat's unkept dice.
	TableMoveRoll TableMoveKind = "roll"
	// TableMoveKeep keeps dice from the roll.
	TableMoveKeep TableMoveKind = "keep"
)

// TableMoveInput is the input to Manager.TableMove.
type TableMoveInput struct {
	// Session is the run.
	Session string
	// Member is the player moving. THE HOST MUST BIND Member TO THE
	// AUTHENTICATED CALLER.
	Member string
	// Table is the table's id.
	Table string
	// Kind is the move.
	Kind TableMoveKind
	// Picks are the dice kept, counted from 0 into the roll (keep only).
	Picks []int
}

// TableMoveOutput is the result of Manager.TableMove.
type TableMoveOutput struct {
	// Table is the whole table after the move.
	Table tableplay.View
	// Saved is what the commit wrote.
	Saved SaveReport
	// Delivery is what the commit told the run.
	Delivery DeliveryReport
}

// the session's dice roll the table's dice.
var _ tableplay.Roller = &diceSeam{}

// TableMove is one player's move at one of the run's game tables: sit, leave,
// sit out or in, deal, roll or keep. Coins move through the verb's one sheet
// store and every step the table takes is recorded as a table_step beat.
//
// Returns ErrNilInput, ErrNoMemberID, ErrNoTable (also for no id), ErrBadTableMove,
// ErrNoMember (not a player of the run), ErrOutOfRange (sit, with no guard of
// the table in reach), ErrAlreadyAtTable, ErrNotAtTable, ErrTableFull,
// ErrHandOpen, ErrNoHand, ErrNotEnoughSeats, ErrCannotCover, ErrNotYourTurn,
// ErrInsufficientFunds (nothing saved) and ErrInvalidSession for a stored
// table no verb could have made.
func (m *Manager) TableMove(ctx context.Context, in *TableMoveInput) (*TableMoveOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("table move: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()

	switch {
	case in.Member == "":
		return nil, fmt.Errorf("table move: %w", ErrNoMemberID)
	case in.Table == "":
		return nil, fmt.Errorf("table move: %w", ErrNoTable)
	case !knownTableMove(in.Kind):
		return nil, fmt.Errorf("table move: kind %q: %w", in.Kind, ErrBadTableMove)
	case len(in.Picks) > 0 && in.Kind != TableMoveKeep:
		return nil, fmt.Errorf("table move: picks on a %q move: %w", in.Kind, ErrBadTableMove)
	}

	scope, err := m.openForChangeBy(ctx, "table_move", in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	if scope.standing.kinds[in.Member] != encounter.KindPlayer {
		return nil, fmt.Errorf("table move: member %q is not a player: %w", in.Member, ErrNoMember)
	}

	at := -1
	for i := range scope.data.Tables {
		if scope.data.Tables[i].Settings.ID == in.Table {
			at = i
			break
		}
	}
	if at < 0 {
		return nil, fmt.Errorf("table move: table %q: %w", in.Table, ErrNoTable)
	}
	sitting := scope.data.Tables[at]

	if in.Kind == TableMoveSit {
		if err := refuseOutOfReachOfTable(scope, in.Member, sitting); err != nil {
			return nil, fmt.Errorf("table move: %w", err)
		}
	}

	sheets := m.sheetsFor(scope)
	held := &pendingSheets{}
	out, err := m.playTableMove(ctx, sheets, held, in, sitting)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	if err := applyWallets(ctx, sheets, held, out.Wallets); err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	scope.data.Tables[at] = out.Data
	scope.touched = true

	if len(out.Steps) > 0 {
		units, err := tableStepUnits(in.Table, in.Member, out.Steps)
		if err != nil {
			return nil, fmt.Errorf("table move: %w", err)
		}
		if _, err := scope.enc.RecordTrain(&encounter.RecordTrainInput{Units: units}); err != nil {
			return nil, fmt.Errorf("table move: %w", reportUnrecorded(scope, translate(err)))
		}
	}
	for _, record := range held.ordered() {
		if err := sheets.save(ctx, record); err != nil {
			return nil, fmt.Errorf("table move: %w", err)
		}
	}
	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	view, err := tableplay.ViewOf(out.Data)
	if err != nil {
		return nil, fmt.Errorf("table move: %w: %v", ErrInvalidSession, err)
	}
	return &TableMoveOutput{Table: view, Saved: report, Delivery: delivery}, nil
}

// knownTableMove is whether kind is one of the seven moves.
func knownTableMove(kind TableMoveKind) bool {
	switch kind {
	case TableMoveSit, TableMoveLeave, TableMoveSitOut, TableMoveSitIn,
		TableMoveDeal, TableMoveRoll, TableMoveKeep:
		return true
	}
	return false
}

// refuseOutOfReachOfTable passes a member who can reach any guard seated at
// the table, by the session's own reach door for a creature (no beat). The
// first guard that answers without error passes; otherwise the last error.
func refuseOutOfReachOfTable(scope *writeScope, member string, sitting tableplay.SittingData) error {
	var last error
	for _, seat := range sitting.Settings.Seats {
		last = refuseSpeakOutOfReach(scope.enc, member, seat.Member, "")
		if last == nil {
			return nil
		}
	}
	return last
}

// playTableMove calls the one tableplay verb the move names and answers its
// output in the one shape. A refusal is told in this package's words.
func (m *Manager) playTableMove(
	ctx context.Context, sheets sheetStore, held *pendingSheets, in *TableMoveInput, sitting tableplay.SittingData,
) (*tableOutput, error) {
	dice := &diceSeam{roller: m.dice}
	var (
		data    tableplay.SittingData
		steps   []tableplay.Step
		wallets []tableplay.WalletChange
		err     error
	)
	switch in.Kind {
	case TableMoveSit:
		var o *tableplay.SitOutput
		if o, err = tableplay.Sit(ctx, &tableplay.SitInput{Data: sitting, Member: in.Member}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveLeave:
		var o *tableplay.LeaveOutput
		if o, err = tableplay.Leave(ctx, &tableplay.LeaveInput{Data: sitting, Member: in.Member, Roller: dice}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveSitOut, TableMoveSitIn:
		var o *tableplay.SitOutOutput
		out := in.Kind == TableMoveSitOut
		if o, err = tableplay.SitOut(ctx, &tableplay.SitOutInput{Data: sitting, Member: in.Member, Out: out}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveDeal:
		var wallet map[string]int
		if wallet, err = tableWallets(ctx, sheets, held, sitting); err != nil {
			return nil, err
		}
		var o *tableplay.DealOutput
		if o, err = tableplay.Deal(ctx, &tableplay.DealInput{
			Data: sitting, Member: in.Member, Wallets: wallet, Roller: dice,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveRoll:
		var o *tableplay.RollOutput
		if o, err = tableplay.Roll(ctx, &tableplay.RollInput{Data: sitting, Member: in.Member, Roller: dice}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveKeep:
		var o *tableplay.KeepOutput
		if o, err = tableplay.Keep(ctx, &tableplay.KeepInput{
			Data: sitting, Member: in.Member, Picks: in.Picks, Roller: dice,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	}
	if err != nil {
		return nil, translateTable(err)
	}
	return &tableOutput{Data: data, Steps: steps, Wallets: wallets}, nil
}

// tableOutput is the one shape every tableplay verb's output is read in.
type tableOutput struct {
	Data    tableplay.SittingData
	Steps   []tableplay.Step
	Wallets []tableplay.WalletChange
}

// tableWallets is every seated player's coins in copper, read through the
// verb's store, for a deal to judge who is covered.
func tableWallets(
	ctx context.Context, sheets sheetStore, held *pendingSheets, sitting tableplay.SittingData,
) (map[string]int, error) {
	view, err := tableplay.ViewOf(sitting)
	if err != nil {
		return nil, translateTable(err)
	}
	wallets := map[string]int{}
	for _, seat := range view.Seats {
		if seat.Guard {
			continue
		}
		record, err := held.load(ctx, sheets, "table seat", seat.Member)
		if err != nil {
			return nil, err
		}
		wallets[seat.Member] = record.Wallet.Copper
	}
	return wallets, nil
}

// applyWallets applies each change to the member's sheet, in order, through
// the verb's one holder. Nothing is saved here: a refusal returns before the
// caller saves, so a short wallet saves nothing.
func applyWallets(
	ctx context.Context, sheets sheetStore, held *pendingSheets, changes []tableplay.WalletChange,
) error {
	for _, change := range changes {
		if change.Delta == 0 {
			continue
		}
		record, err := held.load(ctx, sheets, "table seat", change.Member)
		if err != nil {
			return err
		}
		if change.Delta < 0 {
			next, err := record.Wallet.Sub(currency.FromCopper(-change.Delta))
			if err != nil {
				return fmt.Errorf("%w: %w", ErrInsufficientFunds, err)
			}
			record.Wallet = next
		} else {
			record.Wallet = record.Wallet.Add(currency.FromCopper(change.Delta))
		}
		held.hold(record)
	}
	return nil
}

// translateTable is the one map from a table's refusals to this package's
// words, so no inner sentinel is reachable through the host's error.
func translateTable(err error) error {
	switch {
	case errors.Is(err, tableplay.ErrAlreadySeated):
		return fmt.Errorf("%w: %v", ErrAlreadyAtTable, err)
	case errors.Is(err, tableplay.ErrNotSeated), errors.Is(err, tableplay.ErrGuardSeat):
		return fmt.Errorf("%w: %v", ErrNotAtTable, err)
	case errors.Is(err, tableplay.ErrTableFull):
		return fmt.Errorf("%w: %v", ErrTableFull, err)
	case errors.Is(err, tableplay.ErrHandOpen):
		return fmt.Errorf("%w: %v", ErrHandOpen, err)
	case errors.Is(err, tableplay.ErrNoHand):
		return fmt.Errorf("%w: %v", ErrNoHand, err)
	case errors.Is(err, tableplay.ErrNotEnoughSeats):
		return fmt.Errorf("%w: %v", ErrNotEnoughSeats, err)
	case errors.Is(err, tableplay.ErrCannotCover):
		return fmt.Errorf("%w: %v", ErrCannotCover, err)
	case errors.Is(err, tableplay.ErrNotYourTurn):
		return fmt.Errorf("%w: %v", ErrNotYourTurn, err)
	case errors.Is(err, tablegame.ErrMustRoll), errors.Is(err, tablegame.ErrMustKeep),
		errors.Is(err, tablegame.ErrBadPick), errors.Is(err, tablegame.ErrKeepTooFew):
		return fmt.Errorf("%w: %v", ErrBadTableMove, err)
	default:
		return fmt.Errorf("%w: %v", ErrInvalidSession, err)
	}
}

// tableStepUnits is one record unit per step, in order. The actor is the
// step's seat, or the mover when the step has none.
func tableStepUnits(table, mover string, steps []tableplay.Step) ([]encounter.TrainUnit, error) {
	units := make([]encounter.TrainUnit, 0, len(steps))
	for _, step := range steps {
		actor := step.Seat
		if actor == "" {
			actor = mover
		}
		data, err := json.Marshal(step)
		if err != nil {
			return nil, fmt.Errorf("table step %q: %w", step.Kind, err)
		}
		units = append(units, encounter.TrainUnit{Outcome: &encounter.RecordInput{
			Kind:  encounter.OutcomeTableStep,
			Actor: encounter.MemberID(actor),
			Table: &encounter.TableStepDetail{Table: table, Step: string(step.Kind), Data: data},
		}})
	}
	return units, nil
}

// leaveTables takes each leaver off every table they sit at, in table order
// and leaver id order, through tableplay.Leave with the session's dice. It
// saves nothing: the caller's held is the departure's changed sheets, so one
// copy of each sheet carries both the departure and the coins, and the
// departure saves it after the encounter accepts. With tell, the steps are
// recorded; a closed encounter refuses a train, so a closed run passes false
// (the coins still move and the sittings still drop the players).
func (m *Manager) leaveTables(
	ctx context.Context, scope *writeScope, leavers []string, held *pendingSheets, tell bool,
) error {
	ordered := append([]string(nil), leavers...)
	sort.Strings(ordered)
	sheets := m.sheetsFor(scope)
	for i := range scope.data.Tables {
		for _, leaver := range ordered {
			view, err := tableplay.ViewOf(scope.data.Tables[i])
			if err != nil {
				return fmt.Errorf("%w: %v", ErrInvalidSession, err)
			}
			seated := false
			for _, seat := range view.Seats {
				if seat.Member == leaver && !seat.Guard {
					seated = true
					break
				}
			}
			if !seated {
				continue
			}
			out, err := tableplay.Leave(ctx, &tableplay.LeaveInput{
				Data: scope.data.Tables[i], Member: leaver, Roller: &diceSeam{roller: m.dice},
			})
			if err != nil {
				return translateTable(err)
			}
			if err := applyWallets(ctx, sheets, held, out.Wallets); err != nil {
				return err
			}
			scope.data.Tables[i] = out.Data
			scope.touched = true
			if tell && len(out.Steps) > 0 {
				units, err := tableStepUnits(scope.data.Tables[i].Settings.ID, leaver, out.Steps)
				if err != nil {
					return err
				}
				if _, err := scope.enc.RecordTrain(&encounter.RecordTrainInput{Units: units}); err != nil {
					return reportUnrecorded(scope, translate(err))
				}
			}
		}
	}
	return nil
}
