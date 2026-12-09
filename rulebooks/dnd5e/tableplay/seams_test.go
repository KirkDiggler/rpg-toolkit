// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// THE OLD SEAMS, NOW A FIXTURE. A Checker, a Door and Statuses were the three seams
// the table was built with; the table now asks one Host. The tests still script a
// Checker, a Door and a Statuses (their fixtures are many and good), and HostOf
// answers every kind through them. It lives in the package's tests: nothing in the
// table reads these types. A seam left nil answers its kinds with an error.

// SkillAsk is a request for one seat's skill roll.
type SkillAsk struct {
	Member  string
	Skill   string
	Imposed []Situation
}

// WorsenAsk is a request to re-make a standing roll at disadvantage.
type WorsenAsk struct {
	Score     Score
	Situation Situation
}

// Checker is the check seam, handed in like Roller. It rolls with the host's
// dice and speaks tableplay's own types, so tableplay imports no check engine.
// An error from it ends the verb with that error wrapped and changes nothing.
type Checker interface {
	// RollSkill rolls the seat's skill for a total, with no difficulty.
	RollSkill(ctx context.Context, in *SkillAsk) (*Score, error)
	// Worsen re-makes a standing roll at disadvantage.
	Worsen(ctx context.Context, in *WorsenAsk) (*Score, error)
	// Passive is the seat's passive Perception.
	Passive(ctx context.Context, member string) (int, error)
	// RollSave rolls the seat's saving throw with the ability asked, for a
	// total: no difficulty is passed, for the game judges the total.
	RollSave(ctx context.Context, in *SaveAsk) (*Score, error)
}

// SaveAsk is a request for one seat's saving throw: the ability it is made
// with, from the game's own ask key `save:<ability>`. There is no difficulty:
// the game holds it and judges the total.
type SaveAsk struct {
	Member  string
	Ability string
}

// PayAsk is one payment the table asks its Door for: who pays, what the game
// calls the cost, and what it costs.
type PayAsk struct {
	// Member is the seat that pays.
	Member string
	// Key is the opaque cost key the game named: the open step's cost for a
	// stake ("stake"), the move's name for a cheat's use.
	Key string
	// Profile is the cost, in keyed pools: coin in copper under
	// [combat.CoinPool], a cheat's uses under its own "<name>-uses".
	Profile *combat.SpendProfile
	// Budget is the pools the GAME owns and the payer does not: a cheat's uses
	// are the hand's own score. The Door spends them there through SpendPool,
	// and a pool the budget does not own is the payer's. Nil for coin.
	Budget combat.PoolSource
}

// Paid is the Door's answer to a Pay.
type Paid struct {
	// Refused is empty when the cost was paid; otherwise it is the reason, in
	// words, from the host.
	Refused string
}

// Door is the host's side of every payment: the table asks, and is told paid or
// refused with a reason. It is handed in like the Checker and speaks
// tableplay's own types. An error from it ends the verb with that error
// wrapped and changes nothing at the table. A refusal is not an error at a
// stake (the seat is not dealt in); at a cheat it is the verb's refusal,
// ErrCannotPay wrapping the reason.
//
// A PAY IS PROVISIONAL UNTIL THE VERB RETURNS. The table cannot take a Pay
// back, and a verb can fail after its stakes are paid (a later seat's Pay
// refused, a roller, teller or checker error, a guard's bad answer). The host
// applies what its Door took only when the verb returns without error, and
// drops it when the verb returns an error. A deal asks CanPay of every seat
// first and then Pay of each.
type Door interface {
	// CanPay reports whether the Pay would be paid, and changes nothing.
	CanPay(ctx context.Context, in *PayAsk) (bool, error)
	// Pay takes the cost: coin from the payer's wallet or purse, a use from the
	// budget. A refusal returns Paid with Refused set and a nil error.
	Pay(ctx context.Context, in *PayAsk) (*Paid, error)
	// Holds reads the coin of the members asked of, in copper, once at the
	// start of a verb. The table follows it through that verb (stakes taken,
	// payouts, fines, awards) so that every step's view shows each guard's purse
	// as it stood at that step, and saves none of it. An error from it ends the
	// verb with nothing changed.
	Holds(ctx context.Context, in *HoldsAsk) (*Holdings, error)
}

// HoldsAsk is the members whose coin the table reads.
type HoldsAsk struct {
	Members []string
}

// Holdings is what the Door holds for the members asked of: their coin in
// copper. A member the Door has no coin for is left out, and reads as 0.
type Holdings struct {
	Coin map[string]int
}

// GiveStatus is one status the table asks its host to give: to whom, which
// (the name the game writes, as the site declares it) and why.
type GiveStatus struct {
	// Member is the seat that gets the status.
	Member string
	// Status is the status's name, as the game writes it. The table never builds
	// or holds the status, and reads no part of its name.
	Status string
	// Why is the reason, in words: the game and the move that put the seat out.
	Why string
}

// Statuses is the host's side of a status a game gives: the table asks, and the
// host gives it through the one machinery it already gives every status with. It
// is handed in like the Door and speaks tableplay's own types. A status outlasts
// the game, and is never a copy the game holds. It is the old seam, bridged into
// the one [Host] by [HostOf]: a give_status change is a Give.
//
// A GIVE IS PROVISIONAL UNTIL THE VERB RETURNS, as a Door's Pay is: the table
// cannot take a Give back, and a verb can fail after it (a guard's go, a later
// ask). The host applies what its Statuses took only when the verb returns
// without error, and drops it when the verb returns an error. An error from Give
// is the host's refusal, and does NOT end the verb: the failed save stands (the
// seat is out), and the refusal is written as a record-only [StepStatusRefused]
// with its reason. An error that is no refusal (the host's store failing) is
// treated the same, for failing the verb would let the seat roll again.
type Statuses interface {
	Give(ctx context.Context, in *GiveStatus) error
}

// HostOf is a Host over the three seams the table was built with (a Checker, a
// Door and Statuses), for a caller that still holds them. A seam that is nil
// answers no kind. THIS IS THE BRIDGE and it goes with the seams: a host answers
// the kinds itself.
func HostOf(c Checker, d Door, s Statuses) Host { return &legacyHost{checker: c, door: d, statuses: s} }

type legacyHost struct {
	checker  Checker
	door     Door
	statuses Statuses
}

func (l *legacyHost) Kinds() []KindInfo {
	return []KindInfo{
		{Kind: KindSkillCheck}, {Kind: KindSavingThrow}, {Kind: KindPassive}, {Kind: KindRemake}, {Kind: KindCoinHeld},
		{Kind: KindPay, Changes: true}, {Kind: KindGiveStatus, Changes: true},
	}
}

var (
	errNoChecker  = fmt.Errorf("%w: no Checker was given", ErrNilInput)
	errNoDoor     = fmt.Errorf("%w: no Door was given", ErrNilInput)
	errNoStatuses = fmt.Errorf("%w: no Statuses was given", ErrNilInput)
)

func (l *legacyHost) Read(ctx context.Context, in *Request) (*Reading, error) {
	if in.Kind == KindCoinHeld && l.door == nil {
		return nil, errNoDoor
	}
	if in.Kind != KindCoinHeld && l.checker == nil {
		return nil, errNoChecker
	}
	switch in.Kind {
	case KindSkillCheck:
		var b skillBody
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a skill_check body: %w", err)
		}
		s, err := l.checker.RollSkill(ctx, &SkillAsk{Member: in.Member, Skill: b.Skill, Imposed: b.Imposed})
		return reading(s, err)
	case KindSavingThrow:
		var b savingThrowBody
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a saving_throw body: %w", err)
		}
		s, err := l.checker.RollSave(ctx, &SaveAsk{Member: in.Member, Ability: b.Ability})
		return reading(s, err)
	case KindPassive:
		n, err := l.checker.Passive(ctx, in.Member)
		if err != nil {
			return nil, err
		}
		return &Reading{Total: n}, nil
	case KindRemake:
		var b remakeBody
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a remake_at_disadvantage body: %w", err)
		}
		s, err := l.checker.Worsen(ctx, &WorsenAsk{Score: b.Standing, Situation: b.Situation})
		return reading(s, err)
	case KindCoinHeld:
		held, err := l.door.Holds(ctx, &HoldsAsk{Members: []string{in.Member}})
		if err != nil {
			return nil, err
		}
		if held == nil {
			return nil, fmt.Errorf("the Door answered nothing")
		}
		return &Reading{Total: held.Coin[in.Member]}, nil
	}

	return nil, fmt.Errorf("no read kind %q", in.Kind)
}

func reading(s *Score, err error) (*Reading, error) {
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, errors.New("the Checker answered nothing")
	}

	return &Reading{Total: s.Total, Roll: s.Roll}, nil
}

// payAsk is the Door's ask for a pay request.
func payAsk(in *Request) (*PayAsk, error) {
	var b payBody
	if err := json.Unmarshal(in.Body, &b); err != nil {
		return nil, fmt.Errorf("a pay body: %w", err)
	}
	var profile combat.SpendProfile
	if err := json.Unmarshal(b.Profile, &profile); err != nil {
		return nil, fmt.Errorf("a pay profile: %w", err)
	}

	return &PayAsk{Member: in.Member, Key: b.Key, Profile: &profile, Budget: in.Budget}, nil
}

func (l *legacyHost) Would(ctx context.Context, in *Request) (*Verdict, error) {
	if in.Kind == KindPay && l.door == nil {
		return nil, errNoDoor
	}
	switch in.Kind {
	case KindPay:
		ask, err := payAsk(in)
		if err != nil {
			return nil, err
		}
		ok, err := l.door.CanPay(ctx, ask)
		if err != nil {
			return nil, err
		}
		if !ok {
			return &Verdict{Refused: "the Door will not pay it"}, nil
		}
		return &Verdict{}, nil
	case KindGiveStatus:
		return &Verdict{}, nil // a Statuses has no way to be asked first
	}

	return nil, fmt.Errorf("no change kind %q", in.Kind)
}

func (l *legacyHost) Do(ctx context.Context, in *Request) (*Done, error) {
	if (in.Kind == KindPay && l.door == nil) || (in.Kind == KindGiveStatus && l.statuses == nil) {
		return nil, map[string]error{KindPay: errNoDoor, KindGiveStatus: errNoStatuses}[in.Kind]
	}
	switch in.Kind {
	case KindPay:
		ask, err := payAsk(in)
		if err != nil {
			return nil, err
		}
		paid, err := l.door.Pay(ctx, ask)
		if err != nil {
			return nil, err
		}
		if paid == nil {
			return nil, errors.New("the Door answered nothing")
		}
		return &Done{Refused: paid.Refused}, nil
	case KindGiveStatus:
		var b struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(in.Body, &b); err != nil {
			return nil, fmt.Errorf("a give_status body: %w", err)
		}
		if err := l.statuses.Give(ctx, &GiveStatus{Member: in.Member, Status: b.ID, Why: in.Why}); err != nil {
			return &Done{Refused: fmt.Sprintf("the host did not give the status %q: %s", b.ID, err.Error())}, nil
		}
		return &Done{}, nil
	}

	return nil, fmt.Errorf("no change kind %q", in.Kind)
}
