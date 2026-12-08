package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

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
	// TableMoveShow shows a roll that is under the cup to the whole table,
	// once the game's beat has passed.
	TableMoveShow TableMoveKind = "show"
	// TableMoveWatch rolls the member's Perception once for the hand.
	TableMoveWatch TableMoveKind = "watch"
	// TableMoveTurn turns one die under the member's own cup.
	TableMoveTurn TableMoveKind = "turn"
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
	// Index and Face are the die turned and the face it is turned to (turn
	// only): Index counts from 0 into the roll showing.
	Index, Face int
	// At is the time of the move. THE HOST MUST SET IT FROM ITS OWN CLOCK, as
	// it binds Member; a time a client sent is never read. Roll and show need
	// it (a roll is stamped with it, and a show is judged against that
	// stamp); a roll or a show with no time is refused, never judged by an
	// empty clock.
	At time.Time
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
// sit out or in, deal, roll, show or keep. Coins move through the verb's one sheet
// store and every step the table takes is recorded as a table_step beat.
//
// Returns ErrNilInput, ErrNoMemberID, ErrNoTable (also for no id), ErrBadTableMove,
// ErrNoMember (not a player of the run), ErrOutOfRange (sit, with no guard of
// the table in reach), ErrAlreadyAtTable, ErrNotAtTable, ErrTableFull,
// ErrHandOpen, ErrNoHand, ErrNotEnoughSeats, ErrCannotCover, ErrNotYourTurn,
// ErrNoCup, ErrBeatNotPassed, ErrNotShown, ErrTableFromBeforeTheChange (a
// table the member sees, saved before the table changed; sight is judged first),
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
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrNoTable, "No table was named."))
	case (in.Kind == TableMoveRoll || in.Kind == TableMoveShow) && in.At.IsZero():
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, "The table has no time for this move."))
	case !knownTableMove(in.Kind):
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, "That is not a move a table accepts."))
	case len(in.Picks) > 0 && in.Kind != TableMoveKeep:
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, "Dice can only be picked when keeping."))
	}

	scope, err := m.openForChangeBy(ctx, "table_move", in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	if scope.standing.kinds[in.Member] != encounter.KindPlayer {
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrNoMember, "Only a player of this run can move at a table."))
	}

	at := -1
	for i := range scope.data.Tables {
		if scope.data.Tables[i].Settings.ID == in.Table {
			at = i
			break
		}
	}
	// A table the member neither sits at nor can see a seat of answers exactly
	// as an id that names no table, for every move, before anything else is
	// read or rolled: a guessed id must not say that a table exists. A seated
	// member is never refused this way. (The lead's call under ruling 16
	// rpg-project#1544; Kirk can overturn it.)
	if at < 0 {
		return nil, fmt.Errorf("table move: %w", noSuchTable())
	}
	sitting := scope.data.Tables[at]
	// SIGHT FIRST: a table the member cannot see is no such table, in an old run
	// as in a new one, so the old-table sentence never says a table exists.
	if !seesTable(scope.enc, sittingMembers(sitting), in.Member) {
		return nil, fmt.Errorf("table move: %w", noSuchTable())
	}
	if fromBeforeTheChange(sitting) {
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrTableFromBeforeTheChange, tableFromBeforeWords))
	}
	if _, err := tableplay.ViewFor(sitting, in.Member); err != nil {
		return nil, fmt.Errorf("table move: %w: %v", ErrInvalidSession, err)
	}

	if in.Kind == TableMoveSit {
		if err := refuseOutOfReachOfTable(scope, in.Member, sitting); err != nil {
			if errors.Is(err, ErrOutOfRange) {
				return nil, fmt.Errorf("table move: %w", tableRefusal(ErrOutOfRange, "You are too far from the table's guards to sit down."))
			}
			// Not a player's refusal (a guard no longer placed): a sentence with
			// no ids, and the cause after it.
			return nil, fmt.Errorf("table move: %w: The table's guards cannot be reached right now: %v",
				ErrInvalidSession, err)
		}
	}

	sheets := m.sheetsFor(scope)
	held := &pendingSheets{}
	out, err := m.playTableMove(ctx, scope, sheets, held, in, sitting)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	if err := applyWallets(ctx, scope, sheets, held, out.Wallets); err != nil {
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
	view, err := viewWithPurses(scope.data, out.Data, in.Member)
	if err != nil {
		return nil, fmt.Errorf("table move: %w: %v", ErrInvalidSession, err)
	}
	return &TableMoveOutput{Table: view, Saved: report, Delivery: delivery}, nil
}

// viewWithPurses is the table as a member sees it, with each guard's purse
// filled from his monster sheet: ViewFor leaves it 0 for the host (the guard's
// coin is the session's, on his sheet).
func viewWithPurses(data *SessionData, sitting tableplay.SittingData, member string) (tableplay.View, error) {
	view, err := tableplay.ViewFor(sitting, member)
	if err != nil {
		return view, err
	}
	for i := range view.Seats {
		if !view.Seats[i].Guard {
			continue
		}
		if sheet, ok := npcSheet(data, view.Seats[i].Member); ok {
			view.Seats[i].Purse = sheet.Wallet.Copper
		}
	}

	return view, nil
}

// tableFromBeforeWords is what a player reads about a table saved before the
// table held its guards' coin on their sheets. THE ONE PLACE these words are
// written: they are the operator's to change.
const tableFromBeforeWords = "This table was saved before the table changed; start a new run to play at it."

// fromBeforeTheChange is whether a stored sitting is in a shape this table no
// longer reads: it carries a key only an older table wrote (its guards' coin
// under `purses`, its table, the old record of watches and turns). Such a
// sitting is refused by name, never migrated (a hand in progress could not be
// carried over) and never reset (that would hide lost coin); every other part
// of the run works.
func fromBeforeTheChange(sitting tableplay.SittingData) bool {
	return len(sitting.Purses) > 0 || len(sitting.Table) > 0 ||
		len(sitting.OldWatch) > 0 || len(sitting.OldTurns) > 0 || len(sitting.OldTurned) > 0
}

// noSuchTable is the one refusal for a table that is not there, and for one
// that is there and cannot be seen: the same words, so no move can tell them
// apart.
func noSuchTable() error {
	return tableRefusal(ErrNoTable, "There is no such table in this run.")
}

// knownTableMove is whether kind is one of the seven moves.
func knownTableMove(kind TableMoveKind) bool {
	switch kind {
	case TableMoveSit, TableMoveLeave, TableMoveSitOut, TableMoveSitIn,
		TableMoveDeal, TableMoveRoll, TableMoveKeep, TableMoveShow, TableMoveWatch, TableMoveTurn:
		return true
	}
	return false
}

// refuseOutOfReachOfTable passes a member who can reach any guard seated at
// the table, by the session's own reach door for a creature (no beat). The
// first guard that answers without error passes. Otherwise the refusal is
// ErrOutOfRange when any guard gave it, since "too far" is what a player can
// act on; failing that, the last error.
func refuseOutOfReachOfTable(scope *writeScope, member string, sitting tableplay.SittingData) error {
	var last, tooFar error
	for _, seat := range sitting.Settings.Seats {
		last = refuseSpeakOutOfReach(scope.enc, member, seat.Member, "")
		if last == nil {
			return nil
		}
		if errors.Is(last, ErrOutOfRange) {
			tooFar = last
		}
	}
	if tooFar != nil {
		return tooFar
	}
	return last
}

// playTableMove calls the one tableplay verb the move names and answers its
// output in the one shape. A refusal is told in this package's words.
func (m *Manager) playTableMove(
	ctx context.Context, scope *writeScope, sheets sheetStore, held *pendingSheets, in *TableMoveInput,
	sitting tableplay.SittingData,
) (*tableOutput, error) {
	dice := &diceSeam{roller: m.dice}
	// THE CHECKER every verb that plays guards on takes: a guard's answer
	// watches or turns needs it (refused up front otherwise), and a guard's
	// watch or turn is rolled through it, as a player's is.
	checker := &tableChecker{scope: scope, sheets: sheets, held: held, dice: dice}
	// THE TELLER: each guard seat is told what a player in his seat would be
	// told, through his own machine (table_teller.go).
	teller := tableTeller{enc: scope.enc, dice: dice}
	// THE DOOR every verb takes: coin is paid at it, from the sheets this verb
	// holds, and lands only when the verb returns nil (table_door.go).
	door := &tableDoor{scope: scope, sheets: sheets, held: held}
	var (
		data    tableplay.SittingData
		steps   []tableplay.Step
		wallets []tableplay.WalletChange
		err     error
	)
	switch in.Kind {
	case TableMoveSit:
		var o *tableplay.SitOutput
		if o, err = tableplay.Sit(ctx, &tableplay.SitInput{Data: sitting, Member: in.Member, Teller: teller, Door: door}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveLeave:
		var o *tableplay.LeaveOutput
		if o, err = tableplay.Leave(ctx, &tableplay.LeaveInput{
			Data: sitting, Member: in.Member, Roller: dice, Teller: teller,
			Checker: checker, Door: door,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveSitOut, TableMoveSitIn:
		var o *tableplay.SitOutOutput
		out := in.Kind == TableMoveSitOut
		if o, err = tableplay.SitOut(ctx, &tableplay.SitOutInput{Data: sitting, Member: in.Member, Out: out, Door: door}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveDeal:
		var o *tableplay.DealOutput
		if o, err = tableplay.Deal(ctx, &tableplay.DealInput{
			Data: sitting, Member: in.Member, Roller: dice, Teller: teller,
			Checker: checker, Door: door,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveRoll:
		var o *tableplay.RollOutput
		// THE TIME IS THE SERVER'S, NEVER THE CLIENT'S. rpg-project#851: "right
		// now we run on a single server instance ... an in memory spot like we
		// have for our cache i think would unlock that and keep it server
		// authoritative. we will never trust the client. that means we took a
		// shortcut and we will need to do it properly before it ever hits the
		// released version." The roll is stamped with in.At, which the host set
		// from its own clock, and the beat is judged by this one server's
		// clock: that is the shortcut.
		if o, err = tableplay.Roll(ctx, &tableplay.RollInput{
			Data: sitting, Member: in.Member, Roller: dice, At: in.At, Door: door,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveShow:
		var o *tableplay.ShowOutput
		if o, err = tableplay.Show(ctx, &tableplay.ShowInput{Data: sitting, Member: in.Member, At: in.At, Door: door}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveWatch:
		var o *tableplay.WatchOutput
		if o, err = tableplay.Watch(ctx, &tableplay.WatchInput{Data: sitting, Member: in.Member, Checker: checker, Door: door}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveTurn:
		var o *tableplay.TurnOutput
		if o, err = tableplay.Turn(ctx, &tableplay.TurnInput{
			Data: sitting, Member: in.Member, Index: in.Index, Face: in.Face, Checker: checker, Teller: teller, Door: door,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveKeep:
		var o *tableplay.KeepOutput
		if o, err = tableplay.Keep(ctx, &tableplay.KeepInput{
			Data: sitting, Member: in.Member, Picks: in.Picks, Roller: dice, Teller: teller,
			Checker: checker, Door: door,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	}
	if err != nil {
		return nil, translateTable(err, in.Member, sitting)
	}
	return &tableOutput{Data: data, Steps: steps, Wallets: wallets}, nil
}

// tableOutput is the one shape every tableplay verb's output is read in.
type tableOutput struct {
	Data    tableplay.SittingData
	Steps   []tableplay.Step
	Wallets []tableplay.WalletChange
}

// applyWallets applies each change to the member's coin, in order: a guard's
// to his monster sheet in the verb's scope (a guard has no character sheet, and
// none is ever loaded or made for him), a player's to the sheet the verb's one
// holder keeps. Nothing is saved here: a refusal returns before the caller
// saves, so a short wallet saves nothing.
func applyWallets(
	ctx context.Context, scope *writeScope, sheets sheetStore, held *pendingSheets, changes []tableplay.WalletChange,
) error {
	for _, change := range changes {
		if change.Delta == 0 {
			continue
		}
		if sheet, ok := npcSheet(scope.data, change.Member); ok {
			wallet, err := withCoin(sheet.Wallet, change.Delta)
			if err != nil {
				return err
			}
			dirty := *sheet
			dirty.Wallet = wallet
			scope.replaceMonsterSheet(&dirty)
			continue
		}
		record, err := held.load(ctx, sheets, "table seat", change.Member)
		if err != nil {
			return err
		}
		wallet, err := withCoin(record.Wallet, change.Delta)
		if err != nil {
			return err
		}
		record.Wallet = wallet
		held.hold(record)
	}
	return nil
}

// withCoin is a wallet moved by delta copper; a delta the wallet cannot cover
// is ErrInsufficientFunds.
func withCoin(wallet currency.Money, delta int) (currency.Money, error) {
	if delta < 0 {
		next, err := wallet.Sub(currency.FromCopper(-delta))
		if err != nil {
			return wallet, fmt.Errorf("%w: %w", ErrInsufficientFunds, err)
		}
		return next, nil
	}
	return wallet.Add(currency.FromCopper(delta)), nil
}

// translateTable is the one map from a table's refusals to this package's
// words, so no inner sentinel is reachable through the host's error. The
// message is the sentinel's own words, then a sentence a player can read: it
// names no package and no member, and says a fact the inner error carried (who
// is not dealt in, what the stake is) in words. member is who moved, and
// sitting the table they moved at, so a refusal about "you" can say which.
func translateTable(err error, member string, sitting tableplay.SittingData) error {
	var (
		sentinel error
		sentence string
	)
	switch {
	case errors.Is(err, tableplay.ErrAlreadySeated):
		sentinel, sentence = ErrAlreadyAtTable, "You are already sitting at this table."
	case errors.Is(err, tableplay.ErrNotSeated):
		sentinel, sentence = ErrNotAtTable, notSeatedWords(member, sitting)
	case errors.Is(err, tableplay.ErrGuardSeat):
		sentinel, sentence = ErrNotAtTable, "That seat belongs to a guard, not to you."
	case errors.Is(err, tableplay.ErrTableFull):
		sentinel, sentence = ErrTableFull, "Every seat at this table is taken."
	case errors.Is(err, tableplay.ErrHandOpen):
		sentinel, sentence = ErrHandOpen, "A hand is being played, so a new one cannot be dealt until it ends."
	case errors.Is(err, tableplay.ErrNoHand):
		sentinel, sentence = ErrNoHand, "No hand is being played. Someone must deal first."
	case errors.Is(err, tableplay.ErrNotEnoughSeats):
		sentinel, sentence = ErrNotEnoughSeats, "A hand needs at least two players who can be dealt in."
	case errors.Is(err, tableplay.ErrCannotCover):
		sentinel, sentence = ErrCannotCover, cannotCoverWords(member, sitting)
	case errors.Is(err, tableplay.ErrNoCup):
		sentinel, sentence = ErrNoCup, "You have no roll under the cup to show."
	case errors.Is(err, tableplay.ErrBeatNotPassed):
		sentinel, sentence = ErrBeatNotPassed, "The roll has not been under the cup long enough to show yet."
	case errors.Is(err, tableplay.ErrNotShown):
		sentinel, sentence = ErrNotShown, "Show the roll under the cup to the table first."
	case errors.Is(err, tableplay.ErrBarred):
		sentinel, sentence = ErrBarred, "You are barred from this table."
	case errors.Is(err, tableplay.ErrTableClosed):
		sentinel, sentence = ErrTableClosed, "This table is closed."
	case errors.Is(err, tableplay.ErrAlreadyWatching):
		sentinel, sentence = ErrAlreadyWatching, "You are already watching this hand."
	case errors.Is(err, tableplay.ErrAlreadyTurned):
		sentinel, sentence = ErrAlreadyTurned, turnLimitWords(sitting)
	case errors.Is(err, tableplay.ErrCheatNotAllowed):
		sentinel, sentence = ErrCheatNotAllowed, "This table does not allow that."
	case errors.Is(err, tableplay.ErrNotYourTurn):
		sentinel, sentence = ErrNotYourTurn, "It is not your turn at this table."
	case errors.Is(err, tableplay.ErrBadAnswer):
		sentinel, sentence = ErrUnknownContent, "This table's guard gave an answer the game cannot carry out."
	case errors.Is(err, tablegame.ErrMustRoll):
		sentinel, sentence = ErrBadTableMove, "You must roll your dice first."
	case errors.Is(err, tablegame.ErrMustKeep):
		sentinel, sentence = ErrBadTableMove, "You must keep dice from your roll before you roll again."
	case errors.Is(err, tablegame.ErrBadPick):
		sentinel, sentence = ErrBadTableMove, "Those dice cannot be kept. Pick dice that are showing, each only once."
	case errors.Is(err, tablegame.ErrKeepTooFew):
		sentinel, sentence = ErrBadTableMove, "You must keep more dice than that."
	default:
		// Not a player's refusal: a table no verb made, a failing dice seam, a
		// cancelled context. The cause stays after the sentence, in the
		// module's %v pattern, so no inner sentinel is reachable and none is lost.
		return fmt.Errorf("%w: This table is in a state it cannot be played from: %v", ErrInvalidSession, err)
	}
	return tableRefusal(sentinel, sentence)
}

// tableRefusal is a refusal told as the sentinel's own words, then a sentence a
// player can read.
func tableRefusal(sentinel error, sentence string) error {
	return fmt.Errorf("%w: %s", sentinel, sentence)
}

// turnLimitWords says how many dice the seat has turned and that this is the
// most the table's game allows. The number is the limit the sitting's turn
// cheat writes; a refusal only comes at a written limit.
func turnLimitWords(sitting tableplay.SittingData) string {
	for _, cheat := range sitting.Settings.Game.Cheats {
		if cheat.Kind == "turn" && cheat.UsesPerHand > 0 {
			noun := "dice"
			if cheat.UsesPerHand == 1 {
				noun = "die"
			}

			return fmt.Sprintf("You have turned %d %s this hand, the most this table's game allows.", cheat.UsesPerHand, noun)
		}
	}

	return "You have turned as many dice this hand as this table's game allows."
}

// notSeatedWords says why a member is refused as not seated: not at the table
// at all, or seated but not dealt in to the hand being played.
func notSeatedWords(member string, sitting tableplay.SittingData) string {
	view, err := tableplay.ViewFor(sitting, member)
	if err == nil && view.Hand != nil {
		atTable := slices.ContainsFunc(view.Seats, func(s tableplay.SeatView) bool { return s.Member == member })
		inHand := slices.ContainsFunc(view.Hand.Seats, func(s tableplay.HandSeatView) bool { return s.Member == member })
		if atTable && !inHand {
			return "You were not dealt in to this hand, so you cannot do that."
		}
	}

	return "You are not sitting at this table. Sit down first."
}

// cannotCoverWords says why the dealer is not dealt in: sitting out, or short
// of the stake, with the stake in coins.
func cannotCoverWords(member string, sitting tableplay.SittingData) string {
	if slices.Contains(sitting.SittingOut, member) {
		return "You are sitting out of this hand, so you cannot deal it."
	}
	return "You cannot cover the stake of " + coinWords(sitting.Settings.Stake.Copper) +
		", so you cannot be dealt in."
}

// coinWords is an amount of copper as a player reads coins, largest first.
func coinWords(copper int) string {
	parts := currency.FromCopper(copper).Breakdown()
	var out []string
	for _, coin := range []struct {
		n    int
		name string
	}{
		{parts.Platinum, "platinum"}, {parts.Gold, "gold"}, {parts.Electrum, "electrum"},
		{parts.Silver, "silver"}, {parts.Copper, "copper"},
	} {
		if coin.n > 0 {
			out = append(out, fmt.Sprintf("%d %s", coin.n, coin.name))
		}
	}
	if len(out) == 0 {
		return "0 copper"
	}
	return strings.Join(out, ", ")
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
		// The audience is the rulebook's: who a step is told to, or no one.
		told := make([]encounter.MemberID, 0, len(step.Told))
		for _, member := range step.Told {
			told = append(told, encounter.MemberID(member))
		}
		units = append(units, encounter.TrainUnit{Outcome: &encounter.RecordInput{
			Kind:  encounter.OutcomeTableStep,
			Actor: encounter.MemberID(actor),
			Table: &encounter.TableStepDetail{
				Table: table, Step: string(step.Kind), Data: data, Told: told, RecordOnly: step.RecordOnly,
				Note: noteOf(step.Note), Seats: seatsOf(step),
			},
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
		// A table saved before the table changed cannot be left (its verbs refuse
		// it by name), and the run's exit must not wait on it: it is skipped,
		// untouched.
		if fromBeforeTheChange(scope.data.Tables[i]) {
			continue
		}
		for _, leaver := range ordered {
			view, err := tableplay.ViewFor(scope.data.Tables[i], leaver)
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
			// A CLOSED RUN ASKS NO ONE: its guards finish as best-two, since a
			// closed encounter records no beat and nobody is there to see how a
			// guard plays.
			dice := &diceSeam{roller: m.dice}
			var teller tableplay.Teller
			if tell {
				teller = tableTeller{enc: scope.enc, dice: dice}
			}
			out, err := tableplay.Leave(ctx, &tableplay.LeaveInput{
				Data: scope.data.Tables[i], Member: leaver, Roller: dice, Teller: teller,
				Checker: &tableChecker{scope: scope, sheets: sheets, held: held, dice: dice},
				Door:    &tableDoor{scope: scope, sheets: sheets, held: held},
			})
			if err != nil {
				// A leaver's refusal here is no player's move: the caller is an
				// Exit or End, so no "you" sentence is told, only the cause.
				return fmt.Errorf("%w: %v", ErrInvalidSession, err)
			}
			if err := applyWallets(ctx, scope, sheets, held, out.Wallets); err != nil {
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

// noteOf is a step's note as the record door takes it: the topic, who it is
// about, and who holds it. Nil when the step leaves none.
func noteOf(note *tableplay.StepNote) *encounter.TableNote {
	if note == nil {
		return nil
	}
	holders := make([]encounter.MemberID, 0, len(note.Holders))
	for _, holder := range note.Holders {
		holders = append(holders, encounter.MemberID(holder))
	}

	return &encounter.TableNote{
		Topic: encounter.TopicID(note.Topic), Subject: encounter.MemberID(note.Subject), Holders: holders,
	}
}

// seatsOf is the seats of a PUBLIC step: every seat at the table after it,
// guards and players. A step told to named seats, or to the record only, names
// no seats, so the encounter keeps that audience. What a public step does with
// the seats is the encounter's: it tells them, and those who can see one.
func seatsOf(step tableplay.Step) []encounter.MemberID {
	if len(step.Told) > 0 || step.RecordOnly {
		return nil
	}
	seats := make([]encounter.MemberID, 0, len(step.View.Seats)+1)
	for _, seat := range step.View.Seats {
		seats = append(seats, encounter.MemberID(seat.Member))
	}
	// A leaver is told her own step: the view after it no longer lists her,
	// and the encounter tells the seats named and those who see them, so she is
	// named. She did it, so it is hers to be told.
	if step.Kind == tableplay.StepLeft && step.Seat != "" && !slices.Contains(seats, encounter.MemberID(step.Seat)) {
		seats = append(seats, encounter.MemberID(step.Seat))
	}

	return seats
}
