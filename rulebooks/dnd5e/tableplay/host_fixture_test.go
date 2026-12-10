// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// recordingHost is a Host that writes down every request, in order, and answers
// through an inner Host: the old seams' fixtures, behind the kinds. A test pulls
// its levers: the kinds it lists, a refusal of a "would you?" or of a "do it".
type recordingHost struct {
	inner tableplay.Host
	// only, when set, is what Kinds says instead of the inner host's.
	only []tableplay.KindInfo
	// extra are kinds listed beside the inner host's.
	extra []tableplay.KindInfo
	// wouldRefuse and doRefuse refuse a change kind with the reason given.
	wouldRefuse map[string]string
	doRefuse    map[string]string
	// wouldFault makes a "would you?" of a kind fail with an error that is no
	// refusal: the host could not say.
	wouldFault map[string]error
	// doFault makes a change kind fail with an error that is no refusal: a store
	// down, a context cancelled.
	doFault map[string]error
	// doNothing makes a change kind answer nothing at all (a nil Done, no error).
	doNothing map[string]bool
	// doNothingApplied makes a change kind answer "made, and nothing applied" (a
	// creature immune to the status, or already holding it).
	doNothingApplied map[string]bool
	// spendOnWould makes the host spend the game's budget while it is only being
	// asked "would you?", as a host that did the change too early would.
	spendOnWould bool

	log                []string // "read:<kind>:<member>", "would:...", "do:..."
	reads, woulds, dos []tableplay.Request
}

func newRecordingHost(inner tableplay.Host) *recordingHost { return &recordingHost{inner: inner} }

var _ tableplay.Host = (*recordingHost)(nil)

func (h *recordingHost) Kinds() []tableplay.KindInfo {
	if h.only != nil {
		return slices.Clone(h.only)
	}
	return append(h.inner.Kinds(), h.extra...)
}

// without is a copy of the host that does not list the kind.
func (h *recordingHost) without(kind string) *recordingHost {
	cp := *h
	cp.only = slices.DeleteFunc(h.Kinds(), func(k tableplay.KindInfo) bool { return k.Kind == kind })
	return &cp
}

func note(r *tableplay.Request) tableplay.Request {
	cp := *r
	cp.Others = slices.Clone(r.Others)
	cp.Body = slices.Clone(r.Body)
	return cp
}

func (h *recordingHost) Read(ctx context.Context, in *tableplay.Request) (*tableplay.Reading, error) {
	h.log = append(h.log, fmt.Sprintf("read:%s:%s", in.Kind, in.Member))
	h.reads = append(h.reads, note(in))
	return h.inner.Read(ctx, in)
}

func (h *recordingHost) Would(ctx context.Context, in *tableplay.Request) (*tableplay.Verdict, error) {
	h.log = append(h.log, fmt.Sprintf("would:%s:%s", in.Kind, in.Member))
	h.woulds = append(h.woulds, note(in))
	if h.spendOnWould && in.Budget != nil {
		var body struct {
			Profile struct {
				Pools map[string]int `json:"pools"`
			} `json:"profile"`
		}
		_ = json.Unmarshal(in.Body, &body)
		for pool, n := range body.Profile.Pools {
			in.Budget.SpendPool(resources.ResourceKey(pool), n)
		}
	}
	if err, ok := h.wouldFault[in.Kind]; ok {
		return nil, err
	}
	if why, ok := h.wouldRefuse[in.Kind]; ok {
		return &tableplay.Verdict{Refused: why}, nil
	}
	return h.inner.Would(ctx, in)
}

func (h *recordingHost) Do(ctx context.Context, in *tableplay.Request) (*tableplay.Done, error) {
	h.log = append(h.log, fmt.Sprintf("do:%s:%s", in.Kind, in.Member))
	h.dos = append(h.dos, note(in))
	if err, ok := h.doFault[in.Kind]; ok {
		return nil, err
	}
	if h.doNothingApplied[in.Kind] {
		return &tableplay.Done{NothingApplied: true}, nil
	}
	if h.doNothing[in.Kind] {
		return nil, nil //nolint:nilnil // the fixture is a host that answers nothing
	}
	if why, ok := h.doRefuse[in.Kind]; ok {
		return &tableplay.Done{Refused: why}, nil
	}
	return h.inner.Do(ctx, in)
}

// count is how many requests of the kind the host was asked, of any sort.
func (h *recordingHost) count(prefix, kind string) int {
	n := 0
	for _, l := range h.log {
		if strings.HasPrefix(l, prefix+":"+kind+":") {
			n++
		}
	}
	return n
}

// every is every request the host was asked, reads, woulds and dos.
func (h *recordingHost) every() []tableplay.Request {
	return slices.Concat(h.reads, h.woulds, h.dos)
}

// kindsOnly answers every kind there is and does nothing about any: for a call
// that only reads what a host lists (a view, the build of a sitting).
type kindsOnly struct{}

var errKindsOnly = errors.New("a host that only lists its kinds was asked to answer one")

func (kindsOnly) Kinds() []tableplay.KindInfo {
	return []tableplay.KindInfo{
		{Kind: tableplay.KindSkillCheck}, {Kind: tableplay.KindSavingThrow}, {Kind: tableplay.KindPassive},
		{Kind: tableplay.KindRemake}, {Kind: tableplay.KindCoinHeld},
		{Kind: tableplay.KindPay, Changes: true}, {Kind: tableplay.KindGiveStatus, Changes: true},
	}
}

func (kindsOnly) Read(context.Context, *tableplay.Request) (*tableplay.Reading, error) {
	return nil, errKindsOnly
}

func (kindsOnly) Would(context.Context, *tableplay.Request) (*tableplay.Verdict, error) {
	return nil, errKindsOnly
}

func (kindsOnly) Do(context.Context, *tableplay.Request) (*tableplay.Done, error) {
	return nil, errKindsOnly
}

var (
	allKinds tableplay.Host = kindsOnly{}
	anyHost  tableplay.Host = kindsOnly{}
)
