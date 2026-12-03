// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package refs

import "github.com/KirkDiggler/rpg-toolkit/core"

// ruleUntrained is the house rule that a character without proficiency in the
// skill a verb uses rolls that check at disadvantage (rpg-project#457 R2).
var ruleUntrained = &core.Ref{Module: Module, Type: TypeRules, ID: "untrained"}

// ruleHitDieFloor is the letter that a hit die never heals less than zero.
var ruleHitDieFloor = &core.Ref{Module: Module, Type: TypeRules, ID: "hit_die_floor"}

// ruleWatchingAndCheating is the disadvantage a table seat takes when it both
// watches and turns a die in one hand (rpg-project#851, the earlier ruling
// that both rolls are at disadvantage).
var ruleWatchingAndCheating = &core.Ref{Module: Module, Type: TypeRules, ID: "watching_and_cheating"}

// rulesNS is the namespace for refs that name a RULE rather than a piece of
// content — a thing that modifies a roll and is not a feature, a condition or
// a spell anybody carries.
//
// Its members are deliberately few. A rule earns a ref here only when it has
// to appear in a roll's source list, because that list names WHO changed the
// roll and "nobody, it is just how we play" is an answer a player cannot
// read. Everything else a rule does is arithmetic nobody needs a handle for.
type rulesNS struct{}

// Rules is the namespace for rule refs. Type refs.Rules.<tab> to discover them.
//
// Methods return singleton pointers enabling identity comparison
// (ref == refs.Rules.Untrained()).
var Rules = rulesNS{}

// Untrained is the untrained-skill rule: a character with no proficiency in
// the skill a verb rolls takes disadvantage on that check.
//
// A HOUSE RULE, AND A DIVERGENCE FROM THE 2014 LETTER, ruled by Kirk on
// rpg-project#457 and scoped to SKILL VERBS (Intimidate, Persuade, later
// Deceive). RAW puts no penalty on an untrained check. The divergence exists
// so that taking Intimidation at character creation changes something at the
// table.
//
// IT IS NAMED SO THE LOG CAN NAME IT. A check that silently rolls two dice
// tells a player their luck was bad; a disadvantage source called "Untrained"
// tells them what to take next level. The rule itself lives in ONE function
// in rulebooks/dnd5e/resolution, and returning to the letter is deleting that
// function — this ref is the handle it hangs its source on, nothing more.
func (n rulesNS) Untrained() *core.Ref { return ruleUntrained }

// HitDieFloor is the rule that a spent hit die heals at least zero: each die's
// roll plus the Constitution modifier is floored on its own (PHB p.186), so a
// low roll under a negative modifier heals nothing rather than costing hit
// points. It appears in a short rest's roll as the line that lifts a floored
// die back to zero, so the log says why that die healed nothing.
func (n rulesNS) HitDieFloor() *core.Ref { return ruleHitDieFloor }

// ruleInitiative is the rule that a creature entering a fight rolls for its
// place in the order.
var ruleInitiative = &core.Ref{Module: Module, Type: TypeRules, ID: "initiative"}

// Initiative is the rule that a creature entering a fight rolls a d20 for its
// place in the order. It is here because that d20 appears in a roll's record
// and the record has to say what rule threw it.
func (n rulesNS) Initiative() *core.Ref { return ruleInitiative }

// WatchingAndCheating is the rule that a seat which watches and turns a die in
// one hand rolls both checks at disadvantage. It is here because that rule
// appears in the roll's source list.
func (n rulesNS) WatchingAndCheating() *core.Ref { return ruleWatchingAndCheating }
