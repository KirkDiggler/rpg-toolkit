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
	var out []KindInfo
	if l.checker != nil {
		out = append(out, KindInfo{Kind: KindSkillCheck}, KindInfo{Kind: KindSavingThrow}, KindInfo{Kind: KindPassive}, KindInfo{Kind: KindRemake})
	}
	if l.door != nil {
		out = append(out, KindInfo{Kind: KindCoinHeld}, KindInfo{Kind: KindPay, Changes: true})
	}
	if l.statuses != nil {
		out = append(out, KindInfo{Kind: KindGiveStatus, Changes: true})
	}

	return out
}

func (l *legacyHost) Read(ctx context.Context, in *Request) (*Reading, error) {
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
