// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// loot.go is the Loot verb at the seam: looter and target in, the
// composition decides whether the target can be taken from. The seam lands
// any returned item grants on the looter's sheet.
//
// # The answer never leaks the question (design P3)
//
// Loot is offered on EVERY downed member. A body with nothing to give
// transfers nothing, and this verb's response is IDENTICAL either way: no
// found list, no transferred count, no flag. What the looter gained reaches
// them as recipient-scoped `concealment_revealed` for intel or `taken` for
// an item off the body. The public `looted` beat names looter and body and
// says nothing of what moved.
//
// That is why there is no Seq here and no Found. LootOutput is
// the two host-facing reports and nothing else.

// LootInput declares looting a downed member or a placed item.
type LootInput struct {
	// Session is the session to act in.
	Session string

	// Member is who loots.
	//
	// THE HOST MUST BIND Member TO THE AUTHENTICATED CALLER — the acting-as
	// gate every verb carries: this package takes IDs, not identities, so a
	// host that wires a client-supplied member through unchecked lets one
	// player loot as another.
	Member string

	// Target is a downed member id or placed item id, passed unchanged to
	// the encounter. A standing member is refused with ErrNotDown.
	Target string

	// Range is the maximum distance, in cells, Target may lie from Member.
	// Zero (the default) means adjacent — one cell, as InteractInput.Range
	// does. RANGE IS THE HOST'S TRUTH: it is supplied here and forwarded
	// untouched, and the negative-range refusal lives at the rule half so
	// this seam holds no second copy of it to drift from the first.
	Range int

	// Leave lists item grant IDs to leave on a body in addition to owned
	// one-per-character items. Nil or empty adds no exclusions, and unknown
	// IDs are ignored. It does not select among held props or affect placed items.
	Leave []string
}

// LootOutput acknowledges that the loot happened, and deliberately nothing
// about what moved.
//
// The composition's item grants go to the looter's sheet, never into these
// host-facing reports. A half-failed save is still an error with a report —
// Saved says what landed — but the successful report does not distinguish a
// body that gave something from one that gave nothing.
type LootOutput struct {
	// Saved names what was persisted.
	Saved SaveReport `json:"saved"`

	// Delivery names what reached the event stream.
	Delivery DeliveryReport `json:"delivery"`
}

// Loot takes from a downed member or removes a placed item from the floor.
//
// Load-act-save like every verb, and the act is one call. A body can yield
// intel (copied through the reveal path), a held prop (moved to the looter),
// or item grants (custom equipment and authored weapons or armor). A placed
// item leaves the floor without a holder. Any item grant the encounter
// returns is delivered to the looter's inventory, and the encounter tells
// the `looted` beat to its own audience. Use [Manager.LootPreview] to inspect
// items and held props privately before taking.
//
// There is deliberately no downed gate on the LOOTER and no check on the
// loot. R1 ruled the transfer free, and a rule the seam invented for Loot
// alone would be a rule, which this package does not own. What the
// composition does gate is the turn clock: in a fight, a member loots on
// their own turn and not otherwise (design §4.4), which arrives here as
// ErrNotYourTurn.
//
// Returns ErrNilInput, ErrNoMemberID (empty member or target), ErrNoSessionID,
// ErrNoSession, ErrNoEncounter, ErrClosed, ErrNoMember (no such looter or
// unknown target), ErrNotDown, ErrNotYourTurn, ErrOutOfRange, ErrBadPosition
// (a roster member with no cell — an internal inconsistency rather than an
// ordinary caller mistake), or ErrSaveFailed with a populated report.
func (m *Manager) Loot(ctx context.Context, in *LootInput) (*LootOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("loot: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	if in.Member == "" || in.Target == "" {
		return nil, fmt.Errorf("loot: %w", ErrNoMemberID)
	}

	scope, err := m.openForChangeBy(ctx, "loot", in.Session, in.Member)
	if err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}

	// WHAT THE LOOTER OWNS is read from their sheet BEFORE the loot, so the
	// encounter can be told which equipped items they leave on the body
	// (rpg-project#850, #1177): a character owns at most one of a custom item.
	// The sheet is loaded once; it is the one delivered to and saved.
	sheet, err := m.loadLooter(ctx, in.Member)
	if err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}

	taken, err := scope.enc.Loot(&encounter.LootInput{
		Member: encounter.MemberID(in.Member),
		Target: encounter.MemberID(in.Target),
		Range:  in.Range,
		Leave:  lootLeave(scope.data.Dungeon, sheet, in.Leave),
	})
	if err != nil {
		return nil, fmt.Errorf("loot: %w", translate(err))
	}

	// What was taken reaches the looter's saved sheet. The sheet is loaded
	// and saved on EVERY loot by a player, so the answer's save report does
	// not reveal what a body held (design P3). A delivery refusal leaves the
	// loot uncommitted.
	if err := m.deliverLoot(ctx, scope, in, sheet, taken.Items); err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}

	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, fmt.Errorf("loot: %w", err)
	}

	return &LootOutput{Saved: report, Delivery: delivery}, nil
}

// lootLeave joins the items the looter already owns with the caller's choices.
// The encounter treats this list as a set of exclusions from body equipment.
func lootLeave(siteKey string, sheet *character.Data, chosen []string) []string {
	return append(leaveFor(siteKey, sheet), chosen...)
}

// loadLooter loads the looter's sheet. A looter with no sheet of its own (not
// a player) has none, and answers a nil sheet with no error: the caller never
// sees ErrNoCharacter here.
func (m *Manager) loadLooter(ctx context.Context, member string) (sheet *character.Data, err error) {
	sheet, err = m.sheetsFor(nil).load(ctx, "looter", member)
	if errors.Is(err, ErrNoCharacter) {
		return nil, nil //nolint:nilnil // no sheet is an ordinary answer for a looter that is not a player
	}
	return sheet, err
}

// deliverLoot lands what was taken on the looter's sheet and saves it. A
// looter with no sheet (nil) takes nothing from the encounter and gets no
// save; a sheet that is missing while something WAS taken is
// ErrNoCharacter.
func (m *Manager) deliverLoot(ctx context.Context, scope *writeScope, in *LootInput, sheet *character.Data, taken []encounter.TakenItem) error {
	if sheet == nil {
		if len(taken) == 0 {
			return nil
		}
		return fmt.Errorf("looter %q: %w", in.Member, ErrNoCharacter)
	}
	// THE SITE'S VERSION is the content hash of the compiled site this run was
	// launched from, which the encounter records at launch (SiteHash): a copy
	// is stamped with it, as an opaque string. A run with no site stamps
	// nothing and the loot is refused, never given an invented version.
	version := ""
	if site := scope.enc.Site(); site != nil {
		version = string(site.Hash())
	}
	game, err := scope.game()
	if err != nil {
		return err
	}
	if err := deliverTaken(scope.session, scope.data.Dungeon, version, in.Target, sheet, taken, game); err != nil {
		return err
	}
	return m.sheetsFor(scope).save(ctx, sheet)
}
