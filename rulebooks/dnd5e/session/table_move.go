package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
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
	// TableMovePlay makes a move of the table's game by the game's own offered name
	// (Move): the one generic kind, so no game has a kind of its own.
	TableMovePlay TableMoveKind = "play"
	// TableMovePlayOn is the nudge: any member seated as a player sends it once
	// a guard's wait under the cup has ended, and the table plays on. Nothing
	// due, it changes nothing and is no refusal.
	TableMovePlayOn TableMoveKind = "play_on"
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
	// Move is the game's own name for the move a play makes (play), or the cheat a
	// turn is made by (turn: empty when the table allows exactly one), as the
	// table's offers name it. Never read for any other kind.
	Move string
	// Index and Face are the die turned and the face it is turned to (turn
	// only): Index counts from 0 into the roll showing.
	Index, Face int
	// At is the time of the move. THE HOST MUST SET IT FROM ITS OWN CLOCK, as
	// it binds Member; a time a client sent is never read. Roll and show need
	// it (a roll is stamped with it, and a show is judged against that
	// stamp); a roll or a show with no time is refused, never judged by an
	// empty clock. A deal, a keep, a leave and a nudge need it too: it stamps
	// the cup of a guard whose roll the move puts down, and the nudge is judged
	// against that stamp.
	At time.Time
}

// TableOffers is what one viewer may do at one table now, built for that
// viewer alone from the table's per-viewer view. It is a type of its own
// because the wire tells "this viewer may make no move" from "the server did
// not say", and a slice cannot: tableplay.View.Offered is nil in both.
//
// A *TableOffers is therefore the answer, and its PRESENCE is the fact:
//
//   - nil: NOT BUILT. The session did not say which moves the viewer may make.
//     No answer of this package leaves it nil today; a zero value of an output
//     is the only place it is seen. A host never reads nil as "no move".
//   - non-nil, Moves empty: the viewer MAY MAKE NO MOVE now (not seated and the
//     table closed, full or barring them).
//   - non-nil, Moves listed: the whole list, in the order the game lists them,
//     then the table's own. What is offered the table accepts, bar the
//     refusals the wire names.
//
// Offers ride on the two per-viewer answers ([TableMoveOutput.Offers],
// [TablesOutput.Offers]) and on nothing else: never on a step, an act, an
// event or the record, which one viewer's list would hand to a whole audience.
type TableOffers struct {
	// Moves is the viewer's own moves, never another seat's.
	Moves []tableplay.OfferedMove
}

// TableMoveOutput is the result of Manager.TableMove.
type TableMoveOutput struct {
	// Table is the whole table after the move, as the mover sees it. Its
	// Offered is the mover's own moves; use Offers to tell "no move" from "not
	// built".
	Table tableplay.View
	// Offers is the mover's own moves at this table after the move: see
	// [TableOffers] for what nil and empty each say. Not in the JSON form: it
	// restates Table.Offered and adds only presence, which JSON (omitempty)
	// cannot carry, and the player paths' golden is a byte-for-byte pin.
	Offers *TableOffers `json:"-"`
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
// ErrHandOpen, ErrNoHand, ErrFightAtTable (a deal while a seated creature is in a
// fight), ErrNotEnoughSeats, ErrCannotCover, ErrNotYourTurn,
// ErrNoCup, ErrBeatNotPassed, ErrNotShown, ErrTableFromBeforeTheChange (a
// table the member sees, saved before the table changed; sight is judged first),
// ErrInsufficientFunds (nothing saved) and ErrInvalidSession for a stored
// table no verb could have made.
func (m *Manager) TableMove(ctx context.Context, in *TableMoveInput) (*TableMoveOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("table move: %w", ErrNilInput)
	}
	// A client that has already gone is refused before anything is read or rolled:
	// once the lock is held the move can no longer be cancelled.
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	ctx, cancel := tableMoveContext(ctx)
	defer cancel()

	return m.tableMove(ctx, in, m.playTableMove)
}

// logFaults writes each fault the table handed back as ONE structured line at
// error level: the kind of the change, the member it was for, the move and the
// cause. THE CAUSE IS FOR THE HOST'S LOG AND NOBODY ELSE: the record carries only
// the table's fixed sentence, and no act, story or read ever carries the error.
func (m *Manager) logFaults(table string, faults []tableplay.Fault) {
	for _, fault := range faults {
		m.log().Error("table host fault",
			"table_id", table, "kind", fault.Kind, "member", fault.Member, "move", fault.Move, "cause", fault.Err)
	}
}

// contextFault is the first fault the table handed back that is a context
// ending, or nil. THE SESSION'S DECISION ON A FAULT (rpg-project#1652): the table
// has already written a fixed sentence and left the failed save standing, because
// failing the verb would hand the seat a second roll; so a fault stands, and the
// record carries nothing of its error, EXCEPT a context that ended, which fails the
// verb whole: nothing is saved and nothing given. With the move on tableMoveContext
// that is only the server's own timeout (the client's cancel no longer reaches
// it), and the client sees the deadline error and nothing changed.
func contextFault(faults []tableplay.Fault) error {
	for _, fault := range faults {
		if errors.Is(fault.Err, context.Canceled) || errors.Is(fault.Err, context.DeadlineExceeded) {
			return fault.Err
		}
	}

	return nil
}

// tableMoveTimeout is the most a table move may take once it holds the session's
// lock (rpg-toolkit#2897). The session has no operation timeout of its own to
// reuse (the host's context carries any deadline), so this is a small default
// of ours: long enough for any move on a real store, short enough that a stuck
// store cannot hold the lock for ever.
var tableMoveTimeout = 30 * time.Second

// tableMoveContext is the context a table move runs on once it holds the
// session's lock: THE CLIENT'S CANCEL NO LONGER REACHES IT, and the server's own
// timeout does. A verb's length depends on what it rolled (a failed save
// that gives a status runs longer than a pass), so a client who can cancel at a
// chosen moment could turn a failure into a no-op and retry for a fresh die.
// EVERY ENTRY THAT RUNS A TABLE MOVE takes its context from here, after the
// lock: Manager.TableMove, and S19f's production entry for a game's move.
func tableMoveContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), tableMoveTimeout)
}

// tableVerb is the one tableplay verb a table move calls, with the session's
// seams, answering its output in the one shape.
type tableVerb func(
	ctx context.Context, scope *writeScope, sheets sheetStore, held *pendingSheets, in *TableMoveInput,
	sitting tableplay.SittingData,
) (*tableOutput, error)

// tableMove is [Manager.TableMove] with the verb it calls handed in, UNDER THE
// SESSION'S LOCK (the caller holds it): the guards on the move, the scope, the
// verb, then everything a verb lands (wallets, steps, sheets, the commit) in the
// one order.
func (m *Manager) tableMove(ctx context.Context, in *TableMoveInput, verb tableVerb) (*TableMoveOutput, error) {
	switch {
	case in.Member == "":
		return nil, fmt.Errorf("table move: %w", ErrNoMemberID)
	case in.Table == "":
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrNoTable, wordsNoTableNamed))
	case needsATime(in.Kind) && in.At.IsZero():
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, wordsNoTimeForTheMove))
	case !knownTableMove(in.Kind):
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, wordsNotATableMove))
	case len(in.Picks) > 0 && in.Kind != TableMoveKeep:
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, wordsPicksOnlyOnAKeep))
	case in.Move != "" && in.Kind != TableMovePlay && in.Kind != TableMoveTurn:
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, wordsMoveNameOnlyOnAPlay))
	case in.Kind == TableMovePlay && in.Move == "":
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrBadTableMove, wordsNoMoveNamed))
	}

	scope, err := m.openForChangeBy(ctx, "table_move", in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	if scope.standing.kinds[in.Member] != encounter.KindPlayer {
		return nil, fmt.Errorf("table move: %w", tableRefusal(ErrNoMember, wordsOnlyPlayersMove))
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
	if _, err := tableplay.ViewFor(sitting, in.Member, readHost()); err != nil {
		return nil, fmt.Errorf("table move: %w: %v", ErrInvalidSession, err)
	}

	if in.Kind == TableMoveSit {
		if err := refuseOutOfReachOfTable(scope, in.Member, sitting); err != nil {
			if errors.Is(err, ErrOutOfRange) {
				return nil, fmt.Errorf("table move: %w", tableRefusal(ErrOutOfRange, wordsTooFarToSit))
			}
			// Not a player's refusal (a guard no longer placed): a sentence with
			// no ids, and the cause after it.
			return nil, fmt.Errorf("table move: %w: %s: %v",
				ErrInvalidSession, wordsGuardsOutOfReach, err)
		}
	}

	sheets := m.sheetsFor(scope)
	held := &pendingSheets{}
	out, err := verb(ctx, scope, sheets, held, in, sitting)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	// A NUDGE WITH NOTHING DUE (no hand, no guard's cup down, the wait not yet
	// over) changes nothing and is no refusal: it answers the table as it was,
	// and the run saves and tells nothing, so two clients nudging at once
	// collapse to one.
	if in.Kind == TableMovePlayOn && len(out.Steps) == 0 && len(out.Wallets) == 0 {
		view, err := viewWithPurses(scope.enc, scope.data, sitting, in.Member, readHost())
		if err != nil {
			return nil, fmt.Errorf("table move: %w: %v", ErrInvalidSession, err)
		}
		return &TableMoveOutput{Table: view, Offers: offersOf(view)}, nil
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
	if err := out.statuses.failure(); err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	m.logFaults(in.Table, out.faults)
	if err := contextFault(out.faults); err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	// WHAT THE TABLE'S GAME GAVE is given now, the verb having returned nil, and
	// after the sheets it changed are saved: a status is given on the sheet as
	// the store holds it.
	if err := out.statuses.apply(ctx); err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("table move: %w", err)
	}
	view, err := viewWithPurses(scope.enc, scope.data, out.Data, in.Member, out.host)
	if err != nil {
		return nil, fmt.Errorf("table move: %w: %v", ErrInvalidSession, err)
	}
	return &TableMoveOutput{Table: view, Offers: offersOf(view), Saved: report, Delivery: delivery}, nil
}

// offersOf is the viewer's own moves from the view built for them: built
// (non-nil) even when the viewer may make no move, so the answer can say so.
func offersOf(view tableplay.View) *TableOffers {
	moves := make([]tableplay.OfferedMove, 0, len(view.Offered))
	for _, move := range view.Offered {
		move.UsesLeft = cloneInt(move.UsesLeft)
		move.Pieces, move.Faces = slices.Clone(move.Pieces), slices.Clone(move.Faces)
		moves = append(moves, move)
	}

	return &TableOffers{Moves: moves}
}

// viewWithPurses is the table as a member sees it, with each guard's purse
// filled from his monster sheet: ViewFor leaves it 0 for the host (the guard's
// coin is the session's, on his sheet). WHAT IS OFFERED IS WHAT IS ACCEPTED:
// while any creature seated at the table is in a fight the table's deal is
// refused ([seatedInAFight]), so it is dropped from the moves offered.
func viewWithPurses(
	enc *encounter.Encounter, data *SessionData, sitting tableplay.SittingData, member string, host tableplay.Host,
) (tableplay.View, error) {
	view, err := tableplay.ViewFor(sitting, member, host)
	if err != nil {
		return view, err
	}
	fighting, err := seatedInAFight(enc, sitting)
	if err != nil {
		return view, err
	}
	if len(fighting) > 0 {
		view.Offered = slices.DeleteFunc(slices.Clone(view.Offered), func(move tableplay.OfferedMove) bool {
			return move.Name == string(TableMoveDeal)
		})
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

// fromBeforeTheChange is whether a stored sitting is in a shape this table no
// longer reads: it carries a key only an older table wrote (its guards' coin
// under `purses`, its table, the old record of watches and turns), or its game
// was dealt before the table counted each seat's rolls or kept each seat's mark
// to watch the next hand, or its game is in the old dice shape (the settings, no
// written game: a table is set up again from the site). Such a
// sitting is refused by name, never migrated (a hand in progress could not be
// carried over) and never reset (that would hide lost coin); every other part
// of the run works.
func fromBeforeTheChange(sitting tableplay.SittingData) bool {
	return sitting.Settings.Game.Authored == nil || len(sitting.Purses) > 0 || len(sitting.Table) > 0 ||
		len(sitting.OldWatch) > 0 || len(sitting.OldTurns) > 0 || len(sitting.OldTurned) > 0 ||
		dealtBeforeRollsWereCounted(sitting) || dealtBeforeTheMarkWasKept(sitting)
}

// rollsScore is the name of the score a game dealt by this table holds for each
// seat's rolls this hand (tableplay's own, pinned by a test against a sitting
// dealt now). A guard's go held across moves needs it.
const rollsScore = "rolls"

// watchNextScore is the name of the score a game dealt by this table holds for
// each seat's mark to watch the next hand (tableplay's own, pinned by a test
// against a sitting dealt now).
const watchNextScore = "watch-next"

// isAuthored is whether the sitting holds a written game (Settings.Game.Authored),
// as every table a site launches does. The two "dealt before" checks below judge
// only a sitting with no written game: a written game of pieces gets its count of
// rolls and its mark to watch the next hand from the table's build
// (tableplay.WrittenGame), and a game with no pieces has neither, so neither is
// looked for in a written game. A sitting with no written game is also refused by
// fromBeforeTheChange on its own.
func isAuthored(sitting tableplay.SittingData) bool {
	return sitting.Settings.Game.Authored != nil
}

// dealtBeforeTheMarkWasKept is whether the sitting's game was dealt by a build
// whose table kept no mark to watch the next hand (rulebooks/dnd5e before
// v0.284.0): refused by name and never migrated, as the one before it.
func dealtBeforeTheMarkWasKept(sitting tableplay.SittingData) bool {
	if sitting.Play.Game == nil || isAuthored(sitting) {
		return false
	}
	_, kept := sitting.Play.Game.PerPlayer[watchNextScore]

	return !kept
}

// dealtBeforeRollsWereCounted is whether the sitting's game was dealt by a
// build whose table did not count each seat's rolls (rulebooks/dnd5e before
// v0.283.10): the table refuses it by name and does not migrate it.
func dealtBeforeRollsWereCounted(sitting tableplay.SittingData) bool {
	if sitting.Play.Game == nil || isAuthored(sitting) {
		return false
	}
	_, counted := sitting.Play.Game.PerPlayer[rollsScore]

	return !counted
}

// needsATime is whether a move is judged by, or stamps, the host's clock.
func needsATime(kind TableMoveKind) bool {
	switch kind {
	case TableMoveRoll, TableMoveShow, TableMoveDeal, TableMoveKeep, TableMoveLeave, TableMovePlayOn, TableMovePlay:
		return true
	}
	return false
}

// knownTableMove is whether kind is one of the table's moves.
func knownTableMove(kind TableMoveKind) bool {
	switch kind {
	case TableMoveSit, TableMoveLeave, TableMoveSitOut, TableMoveSitIn,
		TableMoveDeal, TableMoveRoll, TableMoveKeep, TableMoveShow, TableMoveWatch, TableMoveTurn, TableMovePlayOn, TableMovePlay:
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
	seams := m.tableSeamsFor(scope, sheets, held, in.Table)
	dice, teller, door, statuses, host := seams.dice, seams.teller, seams.door, seams.statuses, seams.host
	var (
		data    tableplay.SittingData
		steps   []tableplay.Step
		wallets []tableplay.WalletChange
		faults  []tableplay.Fault
		err     error
	)
	switch in.Kind {
	case TableMoveSit:
		var o *tableplay.SitOutput
		if o, err = tableplay.Sit(ctx, &tableplay.SitInput{Data: sitting, Member: in.Member, Teller: teller, Host: host}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveLeave:
		var o *tableplay.LeaveOutput
		if o, err = tableplay.Leave(ctx, &tableplay.LeaveInput{
			Data: sitting, Member: in.Member, Roller: dice, At: in.At, Teller: teller,
			Host: host,
		}); err == nil {
			data, steps, wallets, faults = o.Data, o.Steps, o.Wallets, o.Faults
		}
	case TableMoveSitOut, TableMoveSitIn:
		var o *tableplay.SitOutOutput
		out := in.Kind == TableMoveSitOut
		if o, err = tableplay.SitOut(ctx, &tableplay.SitOutInput{Data: sitting, Member: in.Member, Out: out, Host: host}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveDeal:
		// NO HAND IS DEALT WHILE ANYONE AT THE TABLE IS IN A FIGHT (ruling 32),
		// asked of the encounter now and kept nowhere, and of a seat only: a
		// member not seated is told to sit down, as at any table, and learns
		// nothing of a fight she may not see. A seat that is sitting out hears
		// of the fight, the table being shut to every seat.
		if slices.ContainsFunc(sitting.Seats, func(seat core.EntityID) bool { return string(seat) == in.Member }) {
			if fighting, ferr := seatedInAFight(scope.enc, sitting); ferr != nil {
				return nil, ferr
			} else if len(fighting) > 0 {
				return nil, fightAtTable()
			}
		}
		var o *tableplay.DealOutput
		if o, err = tableplay.Deal(ctx, &tableplay.DealInput{
			Data: sitting, Member: in.Member, Roller: dice, At: in.At, Teller: teller,
			Host: host,
		}); err == nil {
			data, steps, wallets, faults = o.Data, o.Steps, o.Wallets, o.Faults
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
			Data: sitting, Member: in.Member, Roller: dice, At: in.At, Host: host,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveShow:
		var o *tableplay.ShowOutput
		if o, err = tableplay.Show(ctx, &tableplay.ShowInput{Data: sitting, Member: in.Member, At: in.At, Host: host}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveWatch:
		var o *tableplay.WatchOutput
		if o, err = tableplay.Watch(ctx, &tableplay.WatchInput{Data: sitting, Member: in.Member, Host: host}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveTurn:
		var o *tableplay.TurnOutput
		if o, err = tableplay.Turn(ctx, &tableplay.TurnInput{
			Data: sitting, Member: in.Member, Move: in.Move, Index: in.Index, Face: in.Face, Teller: teller, Host: host,
		}); err == nil {
			data, steps, wallets = o.Data, o.Steps, o.Wallets
		}
	case TableMoveKeep:
		var o *tableplay.KeepOutput
		if o, err = tableplay.Keep(ctx, &tableplay.KeepInput{
			Data: sitting, Member: in.Member, Picks: in.Picks, Roller: dice, At: in.At, Teller: teller,
			Host: host,
		}); err == nil {
			data, steps, wallets, faults = o.Data, o.Steps, o.Wallets, o.Faults
		}
	case TableMovePlay:
		// A GAME'S OWN MOVE, BY THE NAME THE TABLE OFFERED IT: the one generic kind.
		// tableplay refuses a name that is not offered to this member now (never the
		// client's word for it), before anything is rolled.
		var o *tableplay.PlayOutput
		if o, err = tableplay.Play(ctx, &tableplay.PlayInput{
			Data: sitting, Member: in.Member, Move: in.Move, At: in.At, Teller: teller, Host: host,
		}); err == nil {
			data, steps, wallets, faults = o.Data, o.Steps, o.Wallets, o.Faults
		}
	case TableMovePlayOn:
		// THE NUDGE (ruling 33): any member seated as a player plays the table on
		// once a guard's wait has ended. The time is the host's own, as for a
		// roll. Nothing due answers the sitting as it was.
		var o *tableplay.PlayOnOutput
		if o, err = tableplay.PlayOn(ctx, &tableplay.PlayOnInput{
			Data: sitting, Member: in.Member, Roller: dice, At: in.At, Teller: teller,
			Host: host,
		}); err == nil {
			data, steps, wallets, faults = o.Data, o.Steps, o.Wallets, o.Faults
		}
	}
	if err != nil {
		return nil, translateTableAt(err, in.Member, in.Kind, in.Move, sitting, door.refused)
	}
	return &tableOutput{Data: data, Steps: steps, Wallets: wallets, faults: faults, statuses: statuses, host: host}, nil
}

// tableOutput is the one shape every tableplay verb's output is read in.
type tableOutput struct {
	Data    tableplay.SittingData
	Steps   []tableplay.Step
	Wallets []tableplay.WalletChange
	// statuses is the status giver the verb was handed, holding what it took
	// provisionally: the host gives it only once the verb has returned nil.
	statuses *tableStatuses
	// faults are the changes the host failed to make with an error that was no
	// refusal, as the table handed them back: see [contextFault].
	faults []tableplay.Fault
	// host is the very Host the verb was handed, which the answer's view is judged by.
	host tableplay.Host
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
	ctx context.Context, scope *writeScope, leavers []string, held *pendingSheets, tell bool, at time.Time,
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
			view, err := tableplay.ViewFor(scope.data.Tables[i], leaver, readHost())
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
			seams := m.tableSeamsFor(scope, sheets, held, scope.data.Tables[i].Settings.ID)
			var teller tableplay.Teller
			if tell {
				teller = seams.teller
			}
			out, err := tableplay.Leave(ctx, &tableplay.LeaveInput{
				Data: scope.data.Tables[i], Member: leaver, Roller: seams.dice, At: at, Teller: teller,
				Host: seams.host,
			})
			if err != nil {
				// A leaver's refusal here is no player's move: the caller is an
				// Exit or End, so no "you" sentence is told, only the cause.
				return fmt.Errorf("%w: %v", ErrInvalidSession, err)
			}
			if err := seams.statuses.failure(); err != nil {
				return fmt.Errorf("%w: %v", ErrInvalidSession, err)
			}
			m.logFaults(scope.data.Tables[i].Settings.ID, out.Faults)
			if err := contextFault(out.Faults); err != nil {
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
			// What the leave's guards gave is given once the verb has returned nil,
			// as a table move gives it. A closed run asks no guard, so it takes none.
			if tell {
				if err := seams.statuses.apply(ctx); err != nil {
					return err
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
