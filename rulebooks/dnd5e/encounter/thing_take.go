// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// thing_take.go is A ROW TAKES AN ITEM OR COINS (rpg-project#1470, story
// #1448): a line's row, or a prop's, takes an item an author wrote, or an
// amount of coins, from the one who said the line. The author's word is `take`;
// the Go names are HANDED OVER, because [BeatTaken] and [LootOutput] already
// mean a thing a member took off a body, the opposite direction.
//
// THE ENCOUNTER TAKES NOTHING OFF A SHEET (C1): when the row lands it RETURNS
// what was handed over on the verb's output ([SpeakOutput.HandedOver],
// [InteractOutput.HandedOver]) and its host takes it off the sheet, as it
// lands what a row [GivenThing] gave.
//
// A TAKE IS SAFE BECAUSE THE LINE REQUIRES WHAT IT TAKES: the compiler adds a
// [TriggerHas] for every thing a row of the line takes, so the offer and every
// door that weighs the line admit it only for a member the host says has the
// thing ([SpeakInput.Has]). Nothing here asks a door again.
//
// NOT ONCE PER RUN: a toll is paid each time its row lands.

// TakeGrant is what a row takes: exactly one of an item and an amount of
// coins, as its author wrote it, carried unread.
type TakeGrant struct {
	// Item is the item taken, carried unread. Nil for coins.
	Item *ItemGrant `json:"item,omitzero"`

	// Coins is the amount taken, as written: "5 gp". Empty for an item.
	Coins string `json:"coins,omitzero"`

	// Prop is a held prop the speaker hands the creature spoken to, who holds
	// it from then on (thing_hand.go, rpg-project#1496). Empty for an item or
	// coins.
	Prop PropID `json:"prop,omitzero"`
}

// HandedOverThing is a thing a landed row took: who handed it over, and an item
// as its author wrote it or an amount of coins as its author wrote it. Exactly
// one of Item and Coins is set.
type HandedOverThing struct {
	// Member is who handed it over: the member who said the line.
	Member MemberID

	// Item is the item handed over, a deep copy, carried unread. Nil for coins.
	Item *ItemGrant

	// Coins is the amount handed over, as written: "5 gp". Empty for an item.
	Coins string
}

// validateTakeGrant refuses a take nobody could author on purpose: neither an
// item nor coins, both, an item that is no item, and a sum with the wrong shape.
func validateTakeGrant(what string, g TakeGrant) error {
	switch {
	case g.Prop != "" && g.Coins != "":
		return fmt.Errorf("%s takes a prop and coins: one take is one thing", what)
	case g.Prop != "" && g.Item != nil:
		return fmt.Errorf("%s takes a prop and an item: one take is one thing", what)
	case g.Prop != "":
		return nil
	case g.Item != nil && g.Coins != "":
		return fmt.Errorf("%s takes an item and coins: one take is one thing", what)
	case g.Item == nil && g.Coins == "":
		return fmt.Errorf("%s takes nothing: name an item or coins", what)
	case g.Item != nil:
		return validateItemGrant(what, *g.Item)
	}
	if refusal := CoinsRefusal(g.Coins); refusal != "" {
		return fmt.Errorf("%s takes coins %q: %s", what, g.Coins, refusal)
	}

	return nil
}

// cloneTakeGrant is a take whose item no caller's slice can reach.
func cloneTakeGrant(g TakeGrant) TakeGrant {
	if g.Item != nil {
		item := cloneItemGrant(*g.Item)
		g.Item = &item
	}

	return g
}

// writeHandedOverBeat records one thing a landed row took, for the run's
// record only, told to the one who handed it over alone.
func (e *Encounter) writeHandedOverBeat(thing HandedOverThing, at uint64) error {
	body := map[string]interface{}{"beat": BeatHandedOver, "member": string(thing.Member)}
	if thing.Item != nil {
		body["item"], body["name"] = thing.Item.ID, thing.Item.Name
	} else {
		body["coins"] = thing.Coins
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal handed over beat: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: []MemberID{thing.Member},
		Tags:     map[string]string{"tag": BeatHandedOver},
		Payload:  payload,
	}); err != nil {
		return fmt.Errorf("append handed over beat: %w", err)
	}

	return nil
}
