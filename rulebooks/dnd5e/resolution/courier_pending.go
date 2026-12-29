// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_pending.go holds a d20 test and a blow while they are still open:
// what the statuses' answers have joined to them so far. Each is plain data,
// so a door can freeze it at a pause and take it up again on the resume.
// An answer joins only at the phase where it means something
// ([joinPhase]); anywhere else it is [ErrAnswerOutOfPlace].

// joinPhase is the point a pending test or blow has reached.
type joinPhase string

const (
	// phaseBeforeDie is before the d20: attack, attacked, other_attacked,
	// save, check and the results of steps carried from them.
	phaseBeforeDie joinPhase = "before the die"
	// phaseAfterDie is after the d20, before its outcome: rolled and the
	// choices it brings back.
	phaseAfterDie joinPhase = "after the die"
	// phaseAfterHit is after the hit, before the blow: hit and its results.
	phaseAfterHit joinPhase = "after the hit"
	// phaseDamage is the dealer's damage, once per blow.
	phaseDamage joinPhase = "the blow, dealt"
	// phaseDamaged is the target asked about one damage component.
	phaseDamaged joinPhase = "the blow, taken"
	// phaseDroppedToZero is a blow that drops its target to 0, before it
	// lands.
	phaseDroppedToZero joinPhase = "before the blow lands"
)

// sourcedAmount is a flat amount one status added to a test.
type sourcedAmount struct {
	Source heldSource `json:"source"`
	Amount int        `json:"amount"`
}

// sourcedDice is a pool of dice one status added to (or took from) a test,
// and the roll once it is thrown.
type sourcedDice struct {
	Source   heldSource                 `json:"source"`
	Dice     string                     `json:"dice"`
	Subtract bool                       `json:"subtract,omitempty"`
	Rolled   *dnd5eEvents.RollComponent `json:"rolled,omitempty"`
}

// d20Rolled is a test's d20 once thrown: every face thrown, the face kept
// and the mode it was kept by, the die's trace and its source, and the
// modifier the roller's sheet adds with the source that names it.
type d20Rolled struct {
	Faces    []int                  `json:"faces"`
	Face     int                    `json:"face"`
	Mode     generic.Value          `json:"mode"`
	Trace    *dnd5eEvents.DiceTrace `json:"trace,omitempty"`
	Source   dnd5eEvents.RollSource `json:"source"`
	Modifier int                    `json:"modifier"`
	// ModifierSource names Modifier on the calculation: the source the
	// legacy path gives the sheet's own part (the weapon for an attack, the
	// ability for a save, the approach for a check). Encounter refuses a
	// component without a ref when it records the outcome.
	ModifierSource dnd5eEvents.RollSource       `json:"modifier_source"`
	Total          int                          `json:"total"`
	Calc           *dnd5eEvents.RollCalculation `json:"calculation,omitempty"`
}

// pendingTest is a d20 test still open: what has joined it so far. Test is
// status.RollAttack, RollSave or RollCheck; Roller who rolls; Against the
// armor class or DC; CritFrom the lowest face that is a critical (20 when
// no status says otherwise). GrantedBy and ImposedBy are advantage and
// disadvantage no status gave: the door's own (a target beyond normal
// range, a target the attacker cannot see, the caller's imposed sources);
// they cancel with the statuses' like any other.
type pendingTest struct {
	Test      generic.Value            `json:"test"`
	Roller    string                   `json:"roller"`
	Granted   []heldSource             `json:"granted,omitempty"`
	Imposed   []heldSource             `json:"imposed,omitempty"`
	GrantedBy []dnd5eEvents.RollSource `json:"granted_by,omitempty"`
	ImposedBy []dnd5eEvents.RollSource `json:"imposed_by,omitempty"`
	Amounts   []sourcedAmount          `json:"amounts,omitempty"`
	Dice      []sourcedDice            `json:"dice,omitempty"`
	AutoFail  []heldSource             `json:"auto_fail,omitempty"`
	Stopped   *heldSource              `json:"stopped,omitempty"`
	CritFrom  int                      `json:"crit_from"`
	Against   int                      `json:"against"`
	Die       *d20Rolled               `json:"die,omitempty"`
}

// newPendingTest is a test of kind test by roller against against, nothing
// joined yet.
func newPendingTest(test generic.Value, roller string, against int) *pendingTest {
	return &pendingTest{Test: test, Roller: roller, Against: against, CritFrom: 20}
}

// join adds answers to t at phase. Before the die: Mode, Bonus, AutoFail,
// Stop, and CritRange on an attack. After the die: Bonus and Mode (the
// courier throws one more d20 when the mode changes, [courier.settleTest]).
// After the hit: Stop.
//
// Errors: [ErrAnswerOutOfPlace], naming the status and the kind; nothing of
// answers has joined then.
func (t *pendingTest) join(answers []sourced, phase joinPhase) error {
	for _, a := range answers {
		if !t.fits(a.Do, phase) {
			return outOfPlace(a, phase)
		}
	}
	for _, a := range answers {
		src := a.answerSource()
		switch d := a.Do.(type) {
		case status.Mode:
			switch d.Toward {
			case status.ModeAdvantage:
				t.Granted = append(t.Granted, src)
			case status.ModeDisadvantage:
				t.Imposed = append(t.Imposed, src)
			}
		case status.Bonus:
			t.addBonus(src, d)
		case status.AutoFail:
			t.AutoFail = append(t.AutoFail, src)
		case status.Stop:
			if t.Stopped == nil {
				t.Stopped = &src
			}
		case status.CritRange:
			if d.From > 0 && d.From < t.CritFrom {
				t.CritFrom = d.From
			}
		}
	}
	return nil
}

// fits says whether d may join a test at phase.
func (t *pendingTest) fits(d status.Do, phase joinPhase) bool {
	switch phase {
	case phaseBeforeDie:
		switch d.(type) {
		case status.Mode, status.Bonus, status.AutoFail, status.Stop:
			return true
		case status.CritRange:
			return t.Test == status.RollAttack
		}
	case phaseAfterDie:
		switch d.(type) {
		case status.Mode, status.Bonus:
			return true
		}
	case phaseAfterHit:
		_, ok := d.(status.Stop)
		return ok
	}
	return false
}

// addBonus adds a filled bonus to t: its flat amount, its dice to add and
// its dice to take away. A test is not damage, so a typed bonus adds the
// same way and a critical's doubling does not arise.
func (t *pendingTest) addBonus(src heldSource, b status.Bonus) {
	tallied := status.Tally([]status.Bonus{b})
	for _, typed := range tallied.Typed {
		typed.Type = ""
		tallied = addTallied(tallied, status.Tally([]status.Bonus{typed}))
	}
	if tallied.Amount != 0 {
		t.Amounts = append(t.Amounts, sourcedAmount{Source: src, Amount: tallied.Amount})
	}
	for _, d := range append(append([]string{}, tallied.Dice...), tallied.Kept...) {
		t.Dice = append(t.Dice, sourcedDice{Source: src, Dice: d})
	}
	for _, d := range tallied.Minus {
		t.Dice = append(t.Dice, sourcedDice{Source: src, Dice: d, Subtract: true})
	}
}

// addTallied is a and b added.
func addTallied(a, b status.Tallied) status.Tallied {
	a.Amount += b.Amount
	a.Dice = append(a.Dice, b.Dice...)
	a.Kept = append(a.Kept, b.Kept...)
	a.Minus = append(a.Minus, b.Minus...)
	return a
}

// mode is the test's mode as its granted and imposed sources cancel.
func (t *pendingTest) mode() generic.Value {
	modes := make([]status.Mode, 0, len(t.Granted)+len(t.Imposed)+len(t.GrantedBy)+len(t.ImposedBy))
	for range len(t.Granted) + len(t.GrantedBy) {
		modes = append(modes, status.Mode{Toward: status.ModeAdvantage})
	}
	for range len(t.Imposed) + len(t.ImposedBy) {
		modes = append(modes, status.Mode{Toward: status.ModeDisadvantage})
	}
	return status.Cancel(modes)
}

// Passed says whether a thrown save or check met its DC: its total at least
// Against and no status making it fail.
func (t *pendingTest) passed() bool {
	return t.Die != nil && len(t.AutoFail) == 0 && t.Die.Total >= t.Against
}

// leaveAt is the fewest hit points a status leaves a blow's target at.
type leaveAt struct {
	HP int        `json:"hp"`
	By heldSource `json:"by"`
}

// sourcedBonus is a bonus one status adds to a blow, as data.
type sourcedBonus struct {
	Source heldSource   `json:"source"`
	Bonus  status.Bonus `json:"bonus"`
}

// sourcedReroll is a reroll one status asks of a blow's dice.
type sourcedReroll struct {
	Source heldSource    `json:"source"`
	Reroll status.Reroll `json:"reroll"`
}

// sourcedTaking is how one status changes the damage of one component:
// resistance, immunity or vulnerability.
type sourcedTaking struct {
	Source    heldSource `json:"source"`
	Component int        `json:"component"`
	Kind      string     `json:"kind"`
}

// pendingBlow is one blow's damage still open: its components as rolled,
// whether it was a critical, and what has joined it so far. The damage door
// (R7) applies what joined.
type pendingBlow struct {
	Components []dnd5eEvents.DamageComponent `json:"components"`
	Critical   bool                          `json:"critical"`
	Bonuses    []sourcedBonus                `json:"bonuses,omitempty"`
	Rerolls    []sourcedReroll               `json:"rerolls,omitempty"`
	Takings    []sourcedTaking               `json:"takings,omitempty"`
	LeaveAt    *leaveAt                      `json:"leave_at,omitempty"`
	Stopped    *heldSource                   `json:"stopped,omitempty"`
}

// join adds answers to b at phase: on the dealer's damage, Bonus and Reroll;
// on dropped_to_zero, LeaveAt (the lowest wins) and Stop. Damaged is asked
// per component and joins through [pendingBlow.joinTaken].
//
// Errors: [ErrAnswerOutOfPlace]; nothing of answers has joined then.
func (b *pendingBlow) join(answers []sourced, phase joinPhase) error {
	for _, a := range answers {
		ok := false
		switch a.Do.(type) {
		case status.Bonus, status.Reroll:
			ok = phase == phaseDamage
		case status.LeaveAt, status.Stop:
			ok = phase == phaseDroppedToZero
		}
		if !ok {
			return outOfPlace(a, phase)
		}
	}
	for _, a := range answers {
		src := a.answerSource()
		switch d := a.Do.(type) {
		case status.Bonus:
			b.Bonuses = append(b.Bonuses, sourcedBonus{Source: src, Bonus: d})
		case status.Reroll:
			b.Rerolls = append(b.Rerolls, sourcedReroll{Source: src, Reroll: d})
		case status.LeaveAt:
			if b.LeaveAt == nil || d.HP < b.LeaveAt.HP {
				b.LeaveAt = &leaveAt{HP: d.HP, By: src}
			}
		case status.Stop:
			if b.Stopped == nil {
				b.Stopped = &src
			}
		}
	}
	return nil
}

// joinTaken adds the answers to damaged, asked of component, to b:
// Resistance, Immunity and Vulnerability, and LeaveAt (the lowest wins).
//
// Errors: a component b does not have ([ErrBadStep]); [ErrAnswerOutOfPlace].
func (b *pendingBlow) joinTaken(component int, answers []sourced) error {
	if component < 0 || component >= len(b.Components) {
		return fmt.Errorf("%w: the blow has no component %d", ErrBadStep, component)
	}
	var takings []sourcedTaking
	var leave *leaveAt
	for _, a := range answers {
		var kind string
		switch d := a.Do.(type) {
		case status.LeaveAt:
			if leave == nil || d.HP < leave.HP {
				leave = &leaveAt{HP: d.HP, By: a.source()}
			}
			continue
		case status.Resistance:
			kind = "resistance"
		case status.Immunity:
			kind = "immunity"
		case status.Vulnerability:
			kind = "vulnerability"
		default:
			return outOfPlace(a, phaseDamaged)
		}
		takings = append(takings, sourcedTaking{Source: a.answerSource(), Component: component, Kind: kind})
	}
	b.Takings = append(b.Takings, takings...)
	if leave != nil && (b.LeaveAt == nil || leave.HP < b.LeaveAt.HP) {
		b.LeaveAt = leave
	}
	return nil
}

// outOfPlace is [ErrAnswerOutOfPlace] for a at phase.
func outOfPlace(a sourced, phase joinPhase) error {
	return fmt.Errorf("%w: %s's %s answered %s %s", ErrAnswerOutOfPlace, a.Holder, a.Status, status.SayDo(a.Do), phase)
}

// checkFrozen refuses a frozen test a host could have edited into
// something no throw makes: a kept face, or any face thrown, outside 1 to
// 20; a kept face that is not among those thrown; a calculation that does
// not validate or whose total is not the test's. A test not yet thrown
// passes. Read before anything is loaded or charged.
//
// Errors: [ErrBadFrozen], naming what disagrees.
func (t *pendingTest) checkFrozen() error {
	if t == nil || t.Die == nil {
		return nil
	}
	d := t.Die
	if d.Face < 1 || d.Face > 20 {
		return fmt.Errorf("%w: a d20 does not read %d", ErrBadFrozen, d.Face)
	}
	for _, f := range d.Faces {
		if f < 1 || f > 20 {
			return fmt.Errorf("%w: a d20 does not read %d", ErrBadFrozen, f)
		}
	}
	if len(d.Faces) > 0 && !slices.Contains(d.Faces, d.Face) {
		return fmt.Errorf("%w: the kept face %d is not among the faces thrown %v", ErrBadFrozen, d.Face, d.Faces)
	}
	if d.Calc != nil {
		if err := dnd5eEvents.ValidateRollCalculation(d.Calc); err != nil {
			return fmt.Errorf("%w: calculation: %v", ErrBadFrozen, err)
		}
		if d.Calc.Total != d.Total {
			return fmt.Errorf("%w: total %d does not match the frozen calculation's %d", ErrBadFrozen, d.Total, d.Calc.Total)
		}
	}
	return nil
}
