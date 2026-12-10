// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import "encoding/json"

// THE KIND WORDS. They are placeholders of ours (rpg-project#1651) until the
// operator rules the author's spelling, and they are ALL HERE: nothing else in
// this package spells a kind, so a ruling changes this file and the tests that
// write them. The table learns no word of any game; these are the table's own
// vocabulary with its host.
const (
	// The reads.
	KindSkillCheck  = "skill_check"            // body skillBody: a roll of a skill, for a total
	KindSavingThrow = "saving_throw"           // body savingThrowBody: a roll of a save, for a total
	KindPassive     = "passive_score"          // body passiveBody: a seat's passive score, as a total
	KindRemake      = "remake_at_disadvantage" // body remakeBody: a standing roll made again, for a total
	KindCoinHeld    = "coin_held"              // no body: the coin the member holds, in copper, as the total

	// The changes.
	KindPay        = "pay"         // body payBody: a cost, asked "would you?" then "do it"
	KindGiveStatus = "give_status" // body: the rulebook's own StatusGiving, written by the game, never read here
)

// skillBody is the body of a skill_check: the skill's id, and the situations the
// table brings to the roll.
type skillBody struct {
	Skill   string      `json:"skill"`
	Imposed []Situation `json:"imposed,omitempty"`
}

// savingThrowBody is the body of a saving_throw: the ability.
type savingThrowBody struct {
	Ability string `json:"ability"`
}

// passiveBody is the body of a passive_score: the skill whose passive score is read.
type passiveBody struct {
	Skill string `json:"skill"`
}

// remakeBody is the body of a remake_at_disadvantage: the standing roll, and the
// situation the roll is made again under.
type remakeBody struct {
	Standing  Score     `json:"standing"`
	Situation Situation `json:"situation"`
}

// payBody is the body of a pay: the key the game calls the cost, and the cost as
// the rulebook writes it.
type payBody struct {
	Key     string          `json:"key"`
	Profile json.RawMessage `json:"profile"`
}

// requiredKinds are the kinds every table needs of its host: the stake and the
// coin a guard holds. A game of pieces needs the rest (its watch and its cheats ask
// skill checks, its catch reads a passive score, a worsened watch is made again).
func requiredKinds(authored bool) []KindInfo {
	out := []KindInfo{{Kind: KindPay, Changes: true}, {Kind: KindCoinHeld}}
	if !authored {
		out = append(out, KindInfo{Kind: KindSkillCheck}, KindInfo{Kind: KindPassive}, KindInfo{Kind: KindRemake})
	}

	return out
}
