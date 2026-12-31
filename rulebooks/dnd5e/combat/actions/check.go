// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// CheckGate is an ability check the user makes before an effect lands: "make
// a check; on a pass, the effect follows". The effect lands on a pass and
// nothing lands on a fail. The price is paid either way, because whoever runs
// the description charges before the check. Hide is Stealth against the
// passive Perception of everyone watching; stabilising with Medicine is DC 10.
//
// It is data. Nothing in this module rolls it: resolution throws it on the
// one road every d20 test takes, beside the save. Whoever runs a description
// must ask [EffectProfile.Parts] and refuse a part it does not read, so that a
// runner that does not know the gate refuses a gated description rather than
// giving its effect unchecked. Resolution's effect machine does not ask yet
// (rpg-project#2025 adds it), so no description the rulebook hands out may
// carry a gate until resolution reads it.
//
// It is the check's one spelling at the description layer. A save a target
// makes is [saves.SaveGate], the gate casts and attacks already carry; the
// effect's save, when a use case brings it, is that type, not a sibling of
// this one. Their difficulties differ in kind: a save's is one number
// ([saves.DCSource]), and a check against watchers is met once per watcher,
// each with a verdict of its own.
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
	// them. A passive score is one side of a contest that takes 10, so it is
	// named by whose score it is and never handed in as a number.
	Passive *PassiveScore `json:"passive,omitempty"`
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

// CheckOfWatchers is every creature hostile to the user that can see the
// user when the check is made: who a Hide must beat. Resolution decides who
// that is.
const CheckOfWatchers CheckOf = "watchers"

// checkOfWords is the player's words for each CheckOf this rulebook knows.
// An Of absent here is unknown and is refused by [CheckGate.validate].
var checkOfWords = map[CheckOf]string{
	CheckOfWatchers: "everyone watching",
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
	against := g.Against
	switch {
	case against.DC != 0 && against.Passive != nil:
		return fmt.Errorf("it is against both a DC and a passive score; name one")
	case against.DC == 0 && against.Passive == nil:
		return fmt.Errorf("it is against nothing; name a DC or a passive score")
	case against.DC < 0:
		return fmt.Errorf("its DC is %d; a check with nothing to beat is not a check", against.DC)
	case against.Passive != nil:
		return against.Passive.validate()
	}
	return nil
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
// Perception of everyone watching", "Medicine against DC 10". It is meant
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
