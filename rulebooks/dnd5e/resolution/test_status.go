// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"math"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// test_status.go throws a door's own d20 test on the statuses path (courier
// plan R8, section G): the save door's, the check door's, and through the
// save door a contest's. The roller hears its test (save or check) and what
// it answers joins before the die; the die is thrown through the one d20
// roller with the statuses that granted and imposed named; the roller hears
// rolled, and what it answers (an offer taken: Resistance's die, Guidance's,
// Bardic Inspiration's) joins after the die; then the test settles. No
// chain is published on this path.
//
// A door's own test can pause: an offer its chooser does not answer stops
// the call, the door freezes the test where it stands ([openTest]) beside
// the frozen courier, and the resume carries it on ([courier.resumeTest]).
// A status's save pauses the same way, held on the frame of the hearing
// that asked it ([statusSave]). Every save thrown, a door's or a status's
// ([courier.firedSave]), is recorded in one place ([courier.recordSave]).

// doorTest is one d20 test a door throws on the statuses path.
//
// Kind is status.RollSave or RollCheck; Roller who throws it; Event the save
// or check event its roller hears; Against its DC. Source names the die (the
// door's cause) and Modifier is what the roller's sheet adds, named on the
// calculation by ModifierSource (the source the legacy path gives it). Granted and
// Imposed are the door's own advantage and disadvantage sources (the
// caller's), which cancel with the statuses' like any other. Parts names
// the test's participants for the statuses' steps. Dice is the door's
// roller and Chooser its chooser; nil keeps the courier's own.
type doorTest struct {
	Kind     generic.Value
	Roller   string
	Event    generic.Event
	Against  int
	Source   dnd5eEvents.RollSource
	Modifier int
	// ModifierSource names Modifier on the calculation.
	ModifierSource dnd5eEvents.RollSource
	Granted        []dnd5eEvents.RollSource
	Imposed        []dnd5eEvents.RollSource
	Parts          map[string][]string
	Dice           dice.Roller
	Chooser        StatusChooser
}

// testStage is the hearing a door's d20 test stands at on the statuses
// path: its event, before the die; rolled, after it; or settled.
type testStage string

const (
	// stageEvent is the roller hearing its test's event (save or check),
	// the die not yet thrown.
	stageEvent testStage = "event"
	// stageRolled is the after-the-roll moment, the die thrown: the roller
	// hearing rolled, then each other creature other_rolled
	// ([openTest.After], [courier.afterTheRoll]).
	stageRolled testStage = "rolled"
	// stageSettled is the test settled.
	stageSettled testStage = "settled"
)

// openTest is a door's d20 test in progress: the test so far and the
// hearing it stands at. A pause freezes it whole beside the courier.
type openTest struct {
	Test  *pendingTest `json:"test"`
	Stage testStage    `json:"stage"`
	// Joined is how many of the rolled hearing's answers have joined Test
	// while the hearing is carried ([courier.pastTheDC]); the rest join
	// when it ends.
	Joined int `json:"joined,omitempty"`
	// Asked is how many offers the rolled hearing has put so far.
	Asked int `json:"asked,omitempty"`
	// Base is the rolled hearing's place on the courier's stack of
	// hearings, kept for the resume.
	Base int `json:"base,omitempty"`
	// After is the after-the-roll hearing the test stands at: 0 the
	// roller's own rolled, i the i-th bystander's other_rolled
	// ([courier.afterTheRoll]). Only the roller's is watched by the stop
	// rule ([courier.pastTheDC]).
	After int `json:"after,omitempty"`
}

// rolledHearing is a door's test whose rolled hearing is being carried,
// and the index of that hearing's frame on the courier's stack.
type rolledHearing struct {
	open *openTest
	base int
}

// watchRolled has the courier watch open's rolled hearing, the frame at
// base, until the returned func is called. Only the roller's own rolled
// hearing is watched: a test standing at a bystander's other_rolled
// ([openTest.After] past 0), resumed there, is carried on with no watch
// at all, so the roller's stop rule never decides a bystander's offer.
func (c *courier) watchRolled(open *openTest, base int) func() {
	before := c.rolled
	if open.After > 0 {
		c.rolled = nil
		return func() { c.rolled = before }
	}
	open.Base = base
	c.rolled = &rolledHearing{open: open, base: base}
	return func() { c.rolled = before }
}

// pastTheDC is the stop rule the legacy check kept at its door
// (check_pose.go, resumeCheckOn: "a die that makes the check pass lands the
// verdict and the offers still left are never asked and never spent"): in
// a door's rolled hearing, once one offer has been put, another is put
// only while the test still fails. What the hearing has joined so far
// joins the test now, its dice rolled as they join (the legacy die was
// rolled as it was taken), and the test is settled to read whether it
// passes; settling again when the hearing ends changes nothing already
// rolled. The first offer is always put, as legacy posed it whatever the
// roll. Outside a door's rolled hearing it says nothing.
//
// Errors: an answer out of place ([ErrAnswerOutOfPlace]); the roller's.
func (c *courier) pastTheDC(ctx context.Context) (bool, error) {
	w := c.rolled
	if w == nil || w.base >= len(c.frames) {
		return false, nil
	}
	open, joined := w.open, c.frames[w.base].Joined
	if open.Joined < len(joined) {
		if err := open.Test.join(joined[open.Joined:], phaseAfterDie); err != nil {
			return false, err
		}
		open.Joined = len(joined)
		if err := c.settleTest(ctx, open.Test); err != nil {
			return false, err
		}
	}
	if open.Asked > 0 && open.Test.Die != nil && open.Test.Die.Calc != nil && open.Test.passed() {
		return true, nil
	}
	open.Asked++
	return false, nil
}

// newOpenTest is in's test, not yet heard: the door's own advantage and
// disadvantage sources joined.
func newOpenTest(in *doorTest) *openTest {
	t := newPendingTest(in.Kind, in.Roller, in.Against)
	t.GrantedBy = append(t.GrantedBy, in.Granted...)
	t.ImposedBy = append(t.ImposedBy, in.Imposed...)
	return &openTest{Test: t, Stage: stageEvent}
}

// throwTest throws in on c in hearings that cannot pause and hands back the
// settled test: a roll door's test that no door freezes. An offer no
// chooser answers there is passed over ([PassedOffer]).
//
// Errors: [courier.carryTest]'s.
func (c *courier) throwTest(ctx context.Context, in *doorTest) (*pendingTest, error) {
	c.sealed++
	defer func() { c.sealed-- }()
	open := newOpenTest(in)
	if err := c.carryTest(ctx, in, open, nil); err != nil {
		return nil, err
	}
	return open.Test, nil
}

// useDoor makes in's roller and chooser, when given, the courier's, and
// returns what puts the courier's own back, so a door nested in another (a
// contest's save inside a cast) leaves the outer door's alone.
func (c *courier) useDoor(in *doorTest) func() {
	roller, chooser := c.roller, c.chooser
	if in.Dice != nil {
		c.roller = in.Dice
	}
	if in.Chooser != nil {
		c.chooser = in.Chooser
	}
	return func() { c.roller, c.chooser = roller, chooser }
}

// carryTest carries open from the hearing it stands at to settled: the
// roller hears its event and what it answers joins before the die; the die
// is thrown; the roller hears rolled, then each other creature hears
// other_rolled ([courier.afterTheRoll], the strike's path too), and what
// each answers joins after the die; the test settles. resumed, when not nil, is what a resumed hearing
// gathered at open's stage ([courier.resumeTest]), joined in place of
// hearing it again. A pause ([courierPaused]) leaves open at the hearing
// that paused, for its door to freeze.
//
// Errors: the hearings' ([courierPaused], [ErrStatusCannotAnswer],
// [ErrStepLimit]); [ErrAnswerOutOfPlace]; the roller's.
func (c *courier) carryTest(ctx context.Context, in *doorTest, open *openTest, resumed []sourced) error {
	defer c.useDoor(in)()
	t := open.Test
	heard := resumed != nil
	for open.Stage != stageSettled {
		answers := resumed
		if !heard {
			var h hearing
			var err error
			if open.Stage == stageRolled {
				h, _, err = c.afterTheRoll(ctx, rolledD20{
					Kind: in.Kind, Roller: in.Roller, Base: in.Event, Face: t.Die.Face, Parts: in.Parts, open: open,
				}, open.After)
			} else {
				h, err = c.hear(ctx, courierEvent{Holder: in.Roller, Event: in.Event, Parts: in.Parts})
			}
			if err != nil {
				return err
			}
			answers = h.Answers
		}
		heard = false
		switch open.Stage {
		case stageEvent:
			if err := t.join(answers, phaseBeforeDie); err != nil {
				return err
			}
			if err := c.rollTest(ctx, t, in.Source, in.ModifierSource, in.Modifier); err != nil {
				return err
			}
			open.Stage = stageRolled
		case stageRolled:
			if open.Joined > len(answers) {
				return fmt.Errorf("%w: a rolled hearing joined %d answers and gathered %d", ErrBadFrozen, open.Joined, len(answers))
			}
			if err := t.join(answers[open.Joined:], phaseAfterDie); err != nil {
				return err
			}
			open.Joined = 0
			if open.After < len(c.rollBystanders(in.Roller)) {
				open.After++
				continue
			}
			if err := c.settleTest(ctx, t); err != nil {
				return err
			}
			open.Stage = stageSettled
		default:
			return fmt.Errorf("%w: a test at %q", ErrBadFrozen, open.Stage)
		}
	}
	return nil
}

// resumeTest takes open up again at its pause: the frozen courier f is
// carried on with the chooser's answer a ([courier.resume]) and what its
// hearing gathered joins open at its stage; then the test is carried on to
// settled ([courier.carryTest]). A new pause leaves open where it stopped.
//
// Errors: [courier.resume]'s; [courier.carryTest]'s.
func (c *courier) resumeTest(ctx context.Context, in *doorTest, open *openTest, f *frozenCourier, a Answer) error {
	if open == nil || open.Test == nil || (open.Stage == stageRolled) != (open.Test.Die != nil) {
		return fmt.Errorf("%w: a test frozen with no die at its rolled hearing, or one at its event", ErrBadFrozen)
	}
	restore := c.useDoor(in)
	stop := func() {}
	if open.Stage == stageRolled {
		stop = c.watchRolled(open, open.Base)
	}
	joined, err := c.resume(ctx, f, a)
	stop()
	restore()
	if err != nil {
		return err
	}
	if joined == nil {
		joined = []sourced{}
	}
	return c.carryTest(ctx, in, open, joined)
}

// doorSave is one saving throw on the statuses path: who saves, with which
// ability, against what, the source that names its die, and the status that
// asked for it (By), or nil for a door's own save. Dice and Chooser are
// [doorTest]'s.
type doorSave struct {
	Saver   string
	Ability abilities.Ability
	DC      int
	Source  dnd5eEvents.RollSource
	Parts   map[string][]string
	By      *heldSource
	Dice    dice.Roller
	Chooser StatusChooser
}

// saveTest is in as the d20 test its saver throws: the save event at the
// saver, with whether the saver sees the save's source ([courier.saverSees]), and
// the saver's modifier named by the ability.
//
// Errors: the saver's sheet ([ErrNoSaver]); [courier.saverSees]'s; the event's.
func (c *courier) saveTest(ctx context.Context, in *doorSave) (*doorTest, error) {
	modifier, err := savingThrowModifier(c.cast, in.Saver, in.Ability)
	if err != nil {
		return nil, err
	}
	seen, err := c.saverSees(ctx, in.Saver, in.Source.SourceID)
	if err != nil {
		return nil, err
	}
	e, err := statusSaveEvent(&statusSaveInput{SaverID: in.Saver, Ability: in.Ability, Cast: c.cast, Seen: seen})
	if err != nil {
		return nil, err
	}
	return &doorTest{
		Kind: status.RollSave, Roller: in.Saver, Event: e, Against: in.DC,
		Source: in.Source, Modifier: modifier, ModifierSource: abilitySource(in.Ability),
		Parts: in.Parts, Dice: in.Dice, Chooser: in.Chooser,
	}, nil
}

// saverSees is whether saver can see source, the creature a save came from
// ([dnd5eEvents.RollSource.SourceID]), as the installed visibility says.
//
// No when source is the saver herself or a place ([courier.isPlace]): no
// creature is behind the save, so there is none the saver sees. A
// host-raised save and a bare save roll name the saver; a status that asks
// a save names whoever gave it, or its holder when nobody did
// ([courier.statusSaveInput]), so the saver's own ungiven status names her;
// a place an author put in the room names itself ([courier.madeBy]).
//
// Otherwise the visibility answers. Unknown when it cannot say (a source
// off the map, a call with no world), as an attack frame leaves its Sees
// ([strikeMachine.attackRollFrame]) and [reactorSight] leaves its answer.
//
// Errors: no installed visibility for a save from another creature
// ([ErrBadWorld]), as the attack frame and [reactorSight] refuse it.
func (c *courier) saverSees(ctx context.Context, saver, source string) (contributions.Fact[bool], error) {
	if source == saver || c.isPlace(source) {
		return contributions.Known(false), nil
	}
	sight, ok := gamectx.Visibility(ctx)
	if !ok {
		return contributions.Fact[bool]{}, fmt.Errorf("%w: saving throw: no visibility installed", ErrBadWorld)
	}
	if visible, known := sight.SeesWithin(saver, source, math.MaxInt); known {
		return contributions.Known(visible), nil
	}
	return contributions.Unknown[bool](), nil
}

// gateSave is the saving throw a gate asks of a creature, as the courier
// throws it: a cast's save and a strike's on-hit save are both made
// through it, so there is one save mechanism. The gate is one ability
// (the cast and the attack refuse more before they start); its DC is read
// with what the input knows (the damage the hit dealt, for a DC that
// rises with it).
type gateSave struct {
	Saver  string
	Gate   *saves.SaveGate
	DC     saves.DCInput
	Source dnd5eEvents.RollSource
	Parts  map[string][]string
}

// gateTest is in as the d20 test its saver throws ([courier.saveTest]).
//
// Errors: a gate of no ability ([ErrBadStep]); [courier.saveTest]'s.
func (c *courier) gateTest(ctx context.Context, in *gateSave) (*doorTest, error) {
	if in.Gate == nil || len(in.Gate.Abilities) != 1 {
		return nil, fmt.Errorf("%w: a gated save names exactly one ability", ErrBadStep)
	}
	return c.saveTest(ctx, &doorSave{
		Saver: in.Saver, Ability: in.Gate.Abilities[0], DC: in.Gate.DC.DC(in.DC),
		Source: in.Source, Parts: in.Parts,
	})
}

// gateOutcome is the settled gated save t as a contest outcome: the DC,
// the ability, whether it was made, and the throw.
func (c *courier) gateOutcome(gate *saves.SaveGate, t *pendingTest) *ContestOutcome {
	return &ContestOutcome{
		DC: t.Against, Ability: gate.Abilities[0], Succeeded: t.passed(),
		Save: SaveOutcome{Result: c.savingThrow(t)},
	}
}

// recordSave is the one place every save the courier throws is recorded:
// on the courier's saves ([courier.lastSave]), and, when a status asked for
// it, told on the interaction's Saved. A door's own save is told on its
// door's outcome ([SaveOutcome]), and a concentration save on its check or
// break ([courier.concentrationRecord]), so neither is told twice.
func (c *courier) recordSave(in *doorSave, t *pendingTest) {
	thrown := savedThrow{Saver: in.Saver, Ability: in.Ability, Test: t}
	if in.By != nil {
		thrown.By = *in.By
	}
	c.saves = append(c.saves, thrown)
	// A door's own save is told on its outcome, and a concentration save on
	// the check or the break it made ([courier.concentrationRecord]).
	if in.By == nil || isConcentrationSave(thrown) {
		return
	}
	ref := ""
	if in.Source.Ref != nil {
		ref = in.Source.Ref.String()
	}
	c.cast.saved = append(c.cast.saved, SaveToTell{
		Source: encounter.SpellIdentity{Ref: ref, Name: in.Source.Name},
		Save: encounter.CastSave{
			Saver: encounter.MemberID(in.Saver), Ability: string(in.Ability), Roll: t.Die.Face, Total: t.Die.Total,
			DC: in.DC, Calculation: encounterRollCalculation(t.Die.Calc), Succeeded: t.passed(),
		},
	})
}

// gateSaves marks every save told in this call from index from on as one
// that gated the act after it ([SaveToTell.Gates]), and returns how many
// are told, the mark the next gate starts from.
func (cast *Participants) gateSaves(from int) int {
	for i := from; i < len(cast.saved); i++ {
		cast.saved[i].Gates = true
	}
	return len(cast.saved)
}

// wardSaveTold takes off the saves this call tells the last gating save
// saver made against the status named ref: a ward's save that stopped its
// act is told on the ward outcome ([WardOutcome.Save]) and not on
// [Output.Saved] too. A ward save that is made, so that the act goes
// ahead, stays on Saved, marked as gating.
func (cast *Participants) wardSaveTold(saver, ref string) {
	for i := len(cast.saved) - 1; i >= 0; i-- {
		told := cast.saved[i]
		if told.Gates && string(told.Save.Saver) == saver && told.Source.Ref == ref {
			cast.saved = append(cast.saved[:i], cast.saved[i+1:]...)
			return
		}
	}
}

// autoFailed is the statuses that failed t whatever it rolled, as roll
// sources.
func (c *courier) autoFailed(t *pendingTest) []dnd5eEvents.RollSource {
	if len(t.AutoFail) == 0 {
		return nil
	}
	return c.rollSources(t.AutoFail)
}

// abilitySource is ability as the source of a saving throw's modifier, as
// the legacy save names it.
func abilitySource(ability abilities.Ability) dnd5eEvents.RollSource {
	return dnd5eEvents.RollSource{Ref: attackAbilityRef(ability), Name: ability.Display()}
}
