// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// EffectTest is the d20 test an effect waits on: the effect lands when its
// user wins and nothing lands when she loses. The price is paid either way,
// because whoever runs the description charges before the test. A check and
// a save on an effect mean that one thing, with one "then", and no rule needs
// both, so an effect carries one test, a one-of: exactly one arm is set.
//
// The check ([CheckGate]) is its one built arm. The save is the arm a use
// case brings (Stunning Strike, Trip Attack, Turn Undead as descriptions):
// it is [saves.SaveGate], the gate casts and attacks already carry, and
// Validate refuses Half and a recurrence on a status body. It is not built:
// no description needs it yet.
type EffectTest struct {
	// Check is an ability check the user makes ([CheckGate]).
	Check *CheckGate `json:"check,omitempty"`
}

// validate reports whether exactly one arm is set and that arm is valid. It
// counts the arms, so a second arm added later is refused beside the first
// by this rule, not by a "not both" of its own.
func (t EffectTest) validate() error {
	arms := 0
	if t.Check != nil {
		arms++
	}
	switch {
	case arms == 0:
		return fmt.Errorf("effect test is empty: name the check its user makes")
	case arms > 1:
		return fmt.Errorf("effect test names %d tests; an effect waits on one", arms)
	}
	if err := t.Check.validate(); err != nil {
		return fmt.Errorf("effect check is invalid: %w", err)
	}
	return nil
}

// Words is the test as a player reads it: its arm's words
// ([CheckGate.Words]), or empty for an empty test.
func (t EffectTest) Words() string {
	if t.Check != nil {
		return t.Check.Words()
	}
	return ""
}

// Clone returns a copy whose arm is not the original's.
func (t EffectTest) Clone() EffectTest {
	if t.Check != nil {
		check := t.Check.Clone()
		t.Check = &check
	}
	return t
}

// CheckGate is an ability check the user makes before an effect lands: "make
// a check; on a pass, the effect follows". It is the check arm of an
// [EffectTest]. The effect lands on a pass and
// nothing lands on a fail. The price is paid either way, because whoever runs
// the description charges before the check. Hide is Stealth against the
// passive Perception of the watchers (combatabilities.HideCheck, its one
// definition); stabilising with Medicine is DC 10.
//
// It is data. Nothing in this module rolls it: resolution throws it on the
// one road every d20 test takes, beside the save. Whoever runs a description
// must ask [EffectProfile.Parts] and refuse a part it does not read, so that a
// runner that does not know the gate refuses a gated description rather than
// giving its effect unchecked. Resolution's effect machine reads the gate and
// makes the check (resolution v0.117.11, rpg-project#2025), refusing before
// the charge an arm, a passive skill or an Of word it does not read; its
// activation path reads no test and refuses one. The rulebook hands out one
// check today, Hide's, and
// features.TestEveryTestTheRulebookHandsOutIsHidesCheck fails if a
// description carries any other.
//
// It is the check's one spelling at the description layer. A save a target
// makes is [saves.SaveGate], the gate casts and attacks already carry; the
// effect's save, when a use case brings it, is that type in the test's save
// arm, not a sibling of this one. Their difficulties differ in kind: a save's
// is one number ([saves.DCSource]), and a check against watchers is met once
// per watcher, each with a verdict of its own.
type CheckGate struct {
	// Skill is what the user rolls: one of the rulebook's skills.
	Skill skills.Skill `json:"skill"`
	// Against is what the check must meet. Exactly one arm is set.
	Against CheckAgainst `json:"against"`
}

// CheckAgainst is what a check must meet. Exactly one arm is set; a zero
// CheckAgainst is against nothing and is refused.
type CheckAgainst struct {
	// DC is a number to meet, at least 1 (Medicine to stabilise: 10). Zero
	// means no number, the value an undeclared one would have.
	DC int `json:"dc,omitempty"`
	// Passive is other creatures' passive score: a pass meets every one of
	// them. Each passive score is a DC, 10 plus the creature's own bonuses,
	// and a total that meets it beats it, as any DC is met (rpg-project#2025):
	// it is not one side of a contest, where a tie would go to the watcher. It is named by
	// whose score it is and never handed in as a number.
	Passive *PassiveScore `json:"passive,omitempty"`
}

// CheckArm names which arm a [CheckAgainst] holds, by the field's JSON key.
// The list is closed and lives with the type: a field added to CheckAgainst
// without an arm fails this package's own test.
type CheckArm string

const (
	// CheckArmDC is [CheckAgainst.DC]: a number to meet.
	CheckArmDC CheckArm = "dc"
	// CheckArmPassive is [CheckAgainst.Passive]: the passive scores of
	// whoever [PassiveScore.Of] names.
	CheckArmPassive CheckArm = "passive"
)

// checkArmWords is how each arm reads in a refusal, in the type's field order.
var checkArmWords = map[CheckArm]string{
	CheckArmDC:      "a DC",
	CheckArmPassive: "a passive score",
}

// Arm names the one arm this CheckAgainst holds. Whoever runs a check gate
// switches on it and refuses an arm it does not read, so an arm the rulebook
// adds later is refused by a runner that predates it rather than read as
// another (a gate with no passive score is not, by that alone, a DC).
//
// Errors: against nothing ("it is against nothing; name a DC or a passive
// score"), or against more than one arm ("it is against both a DC and a
// passive score; name one"). A negative DC is the DC arm; [CheckGate]'s
// validation refuses it.
func (a CheckAgainst) Arm() (CheckArm, error) {
	var arms []CheckArm
	if a.DC != 0 {
		arms = append(arms, CheckArmDC)
	}
	if a.Passive != nil {
		arms = append(arms, CheckArmPassive)
	}
	switch len(arms) {
	case 1:
		return arms[0], nil
	case 0:
		return "", fmt.Errorf("it is against nothing; name a DC or a passive score")
	case 2:
		return "", fmt.Errorf("it is against both %s and %s; name one", checkArmWords[arms[0]], checkArmWords[arms[1]])
	default:
		words := make([]string, 0, len(arms))
		for _, arm := range arms {
			words = append(words, checkArmWords[arm])
		}
		return "", fmt.Errorf("it is against %s; name one", strings.Join(words, ", "))
	}
}

// PassiveScore is the passive score in Skill of every creature Of names. One
// roll is compared with each, and each has its own verdict.
type PassiveScore struct {
	// Skill is the skill whose passive score is met: one of the rulebook's.
	Skill skills.Skill `json:"skill"`
	// Of names whose scores they are.
	Of CheckOf `json:"of"`
}

// CheckOf names WHO a check is measured against. It is only a word with a
// meaning written down: who it is at a given moment is decided by the
// resolution that runs the check, from the world's facts. No rule about
// sight or hostility lives in this module.
//
// Only [CheckOfWatchers] is built. The rules a full rulebook brings name
// others, each added with the use case that needs it: the target of the use
// (a Shove's opposed check), each creature in an area (Turn Undead, as a
// save), and the giver of a status the user holds (escaping a grapple).
type CheckOf string

// CheckOfWatchers is every creature not on the user's side that can see the
// user when the check is made: who a Hide must beat. A neutral guard who sees
// her watches; an ally does not (rpg-project#2051). Resolution decides who
// that is, from the world's facts.
const CheckOfWatchers CheckOf = "watchers"

// checkOfWords is the player's words for each CheckOf this rulebook knows:
// the closed list [CheckOfs] reports. An Of absent here is unknown and is
// refused by [CheckGate.validate].
var checkOfWords = map[CheckOf]string{
	CheckOfWatchers: "everyone not on your side who can see you",
}

// CheckOfs is the closed list of words a [PassiveScore.Of] may hold, sorted.
// A gate whose Of is not one of them does not validate. Whoever runs a check
// gate switches on its Of and refuses a word it does not read, so a word the
// rulebook adds later is refused by name by a runner that predates it, never
// read as "watchers". The returned slice is the caller's.
func CheckOfs() []CheckOf {
	words := make([]CheckOf, 0, len(checkOfWords))
	for of := range checkOfWords {
		words = append(words, of)
	}
	slices.Sort(words)
	return words
}

// validate reports whether the gate is a check someone could make: a skill
// of the rulebook's, against exactly one thing, a number of at least 1 or a
// passive score of a rulebook skill and of someone this rulebook names.
func (g CheckGate) validate() error {
	if g.Skill == "" {
		return fmt.Errorf("it names no skill to roll")
	}
	if _, err := skills.GetByID(g.Skill); err != nil {
		return fmt.Errorf("%q is not one of the rulebook's skills", g.Skill)
	}
	arm, err := g.Against.Arm()
	if err != nil {
		return err
	}
	switch arm {
	case CheckArmDC:
		if g.Against.DC < 0 {
			return fmt.Errorf("its DC is %d; a check with nothing to beat is not a check", g.Against.DC)
		}
		return nil
	case CheckArmPassive:
		return g.Against.Passive.validate()
	default:
		return fmt.Errorf("it is against %q, which this rulebook cannot judge", arm)
	}
}

// validate judges one passive score: see [CheckGate.validate].
func (p PassiveScore) validate() error {
	if p.Skill == "" {
		return fmt.Errorf("its passive score names no skill")
	}
	if _, err := skills.GetByID(p.Skill); err != nil {
		return fmt.Errorf("its passive score's %q is not one of the rulebook's skills", p.Skill)
	}
	if _, ok := checkOfWords[p.Of]; !ok {
		return fmt.Errorf("its passive score is of %q, which names nobody this rulebook knows; the one it knows is %q",
			p.Of, CheckOfWatchers)
	}
	return nil
}

// Words is the gate as a player reads it: "Stealth against the passive
// Perception of everyone not on your side who can see you", "Medicine
// against DC 10". It is meant
// for a valid gate; an invalid one reads as well as its parts allow.
func (g CheckGate) Words() string {
	skill := skills.Display(g.Skill)
	if p := g.Against.Passive; p != nil {
		return fmt.Sprintf("%s against the passive %s of %s", skill, skills.Display(p.Skill), checkOfWords[p.Of])
	}
	return fmt.Sprintf("%s against DC %d", skill, g.Against.DC)
}

// Clone returns a copy whose passive score is not the original's.
func (g CheckGate) Clone() CheckGate {
	if g.Against.Passive != nil {
		passive := *g.Against.Passive
		g.Against.Passive = &passive
	}
	return g
}
