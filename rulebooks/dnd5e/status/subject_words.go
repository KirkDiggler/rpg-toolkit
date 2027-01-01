// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// subjectWords is what an effect on each subject does its thing to, in a
// player's words: a row's To. "It" is the creature holding the status, so
// the words read the same to the holder and to anyone else. The test holds
// every subject an effect may name to one entry.
var subjectWords = map[effects.Subject]string{
	Attack:            "to the attack roll",
	Attacked:          "to attack rolls against it",
	AttackProceeds:    "when an attack against it goes ahead",
	DeclaresAttack:    "when it declares an attack",
	Damage:            "to the damage it deals",
	Damaged:           "to the damage it takes",
	Hurt:              "when it is hurt",
	Save:              "to its saving throws",
	Check:             "to its ability checks",
	Hit:               "when it is hit",
	AbilityScore:      "to its ability scores",
	Speed:             "to its speed",
	ArmorClass:        "to its armor class",
	Sheet:             "to its sheet",
	TurnStart:         "at the start of its turn",
	TurnEnd:           "at the end of its turn",
	OtherTurnStart:    "at the start of another creature's turn",
	OtherTurnEnd:      "at the end of another creature's turn",
	ShortRest:         "after a short rest",
	ShortRestFinished: "when it finishes a short rest",
	LongRest:          "during a long rest",
	LongRestFinished:  "when it finishes a long rest",

	Cast:              "when it casts a spell",
	CastSeen:          "when it sees a spell cast",
	Inspire:           "when it inspires someone",
	Doused:            "when it is doused",
	StoodUp:           "when it stands up",
	LeftReach:         "when someone leaves its reach",
	Given:             "when a status is given to it",
	LinkEnded:         "when a status it shares a link with ends",
	SaveResult:        "on the save it asked for",
	RollResult:        "on the roll it asked for",
	Choice:            "on the choice it offered",
	effects.Ends:      "as it ends",
	effects.Taken:     "as it is given",
	FightStart:        "when a fight starts",
	FightEnd:          "when the fight ends",
	LeftFight:         "when its holder is out of the fight",
	RunEnd:            "when the run ends",
	Relocated:         "when it is moved to another place",
	Lapsed:            "when a count runs out",
	DroppedToZero:     "when it drops to 0 hit points",
	Initiative:        "to its initiative",
	MaxHitPoints:      "to its hit point maximum",
	HitDice:           "to the hit points its spent hit dice heal",
	Can:               "to what it can do",
	Appearance:        "to how it looks",
	Wield:             "to the weapon it attacks with",
	Rolled:            "once its d20 is rolled",
	OtherAttacked:     "when another creature is attacked",
	OtherRolled:       "once another creature's d20 is rolled",
	LeavingReach:      "when it leaves another creature's reach",
	Targeted:          "when a spell names it as a target (not when it is only caught in a spell's area)",
	Sight:             "when it looks",
	Entered:           "when a creature enters it",
	Left:              "when a creature leaves it",
	OccupantTurnStart: "when a creature in it starts its turn",
	OccupantRound:     "at each round of the world, for each creature in it",
}

// subjectsWords is each subject's words, joined by " or ": "to the attack
// roll or to the damage it deals". A subject with no words is named as it
// is written; none gives "".
func subjectsWords(on []effects.Subject) string {
	words := make([]string, len(on))
	for i, subject := range on {
		said, ok := subjectWords[subject]
		if !ok {
			said = string(subject)
		}
		words[i] = said
	}
	return strings.Join(words, " or ")
}
