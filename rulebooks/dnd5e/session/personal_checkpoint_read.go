// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/interrupt"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// ErrUnavailablePersonalCheckpoint identifies a current cut the supported
// personal Story cannot certify, not permission to issue a partial snapshot.
var ErrUnavailablePersonalCheckpoint = errors.New("personal checkpoint evidence unavailable")

// PersonalCheckpointInput names an authenticated seat. Player is supplied by
// the host, never by the requesting player.
type PersonalCheckpointInput struct {
	Session string
	Member  string
	Player  string
}

// PersonalCheckpointOutput is the detached complete supported snapshot and
// the retained identifier of the actual complete personal delivery it includes.
// EvidenceID is for the host's boundary index, not a player-facing identifier.
type PersonalCheckpointOutput struct {
	Knowledge  KnowledgeOutput
	Owner      PersonalOwnerSnapshot
	Scene      PersonalSceneSnapshot
	EvidenceID string
	Index      PersonalStoryIndex
}

// PersonalSceneSnapshot contains the addressed run's disclosed active scene.
// This projection refuses a scene with ongoing offers, waits or tables.
type PersonalSceneSnapshot struct {
	Members   []string
	Sharing   PartySharing
	WorldTick uint64
}

// PersonalCheckpoint holds one session guard while loading the exact seat,
// validating the head delivery and projecting current state. It never saves,
// drives the engine or supplies a fallback cursor. An unsupported head or
// scene is ErrUnavailablePersonalCheckpoint, even if current state can load.
func (m *Manager) PersonalCheckpoint(ctx context.Context, in *PersonalCheckpointInput) (*PersonalCheckpointOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Session == "" {
		return nil, ErrNoSessionID
	}
	if in.Member == "" || in.Player == "" {
		return nil, ErrNotSeated
	}
	unlock, err := m.acquireSession(ctx, in.Session)
	if err != nil {
		return nil, err
	}
	defer unlock()

	enc, data, err := m.openWithRecord(ctx, in.Session)
	if err != nil {
		return nil, err
	}
	owner, err := m.personalOwner(ctx, in)
	if err != nil {
		return nil, err
	}
	knowledge, err := m.knowledgeFrom(ctx, enc, data, &KnowledgeInput{Session: in.Session, Member: in.Member, Player: in.Player})
	if err != nil {
		return nil, err
	}
	// A captured door state does not disclose its authored lock approaches.
	for i := range knowledge.View.Doors {
		door := &knowledge.View.Doors[i].Door
		*door = Door{ID: door.ID, State: door.State}
	}
	scene, err := capturePersonalScene(enc, data)
	if err != nil {
		return nil, err
	}
	held, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(in.Member)})
	if err != nil {
		return nil, translate(err)
	}
	if held.Kind != encounter.ClockWorld {
		return nil, fmt.Errorf("%w: not on the world clock", ErrUnavailablePersonalCheckpoint)
	}
	snapshot, err := m.capturePersonalOwner(ctx, data, owner)
	if err != nil {
		return nil, err
	}
	replay, err := personalReplayFor(enc, data, encounter.MemberID(in.Member))
	if err != nil {
		return nil, err
	}
	head, err := replay.head()
	if err != nil {
		return nil, err
	}
	index := replay.index()
	if index.RunEvidenceID == "" {
		return nil, fmt.Errorf("%w: missing run origin", ErrUnavailablePersonalCheckpoint)
	}
	return &PersonalCheckpointOutput{Knowledge: *knowledge, Owner: *snapshot, Scene: *scene, EvidenceID: head, Index: index}, nil
}

func capturePersonalScene(enc *encounter.Encounter, data *SessionData) (*PersonalSceneSnapshot, error) {
	state, err := enc.Status()
	if err != nil {
		return nil, translate(err)
	}
	if !projectStatus(state).Open || enc.Paused() || len(data.Tables) != 0 {
		return nil, fmt.Errorf("%w: scene is not a quiet open run", ErrUnavailablePersonalCheckpoint)
	}
	ledger, err := interrupt.LoadLedger(data.Windows)
	if err != nil {
		return nil, fmt.Errorf("personal checkpoint windows: %w", err)
	}
	open, err := ledger.Open()
	if err != nil {
		return nil, fmt.Errorf("personal checkpoint windows: %w", err)
	}
	if len(open) != 0 {
		return nil, fmt.Errorf("%w: open reaction window", ErrUnavailablePersonalCheckpoint)
	}
	out := &PersonalSceneSnapshot{Sharing: PartySharing(enc.Sharing()), WorldTick: uint64(enc.WorldRound())}
	for _, member := range enc.RosterView().Members {
		if member.Kind == encounter.KindPlayer {
			out.Members = append(out.Members, string(member.ID))
		}
	}
	return out, nil
}

// personalOwner checks ownership and seat while the caller holds this run's guard.
func (m *Manager) personalOwner(ctx context.Context, in *PersonalCheckpointInput) (*character.Data, error) {
	if in.Member == "" || in.Player == "" {
		return nil, ErrNotSeated
	}
	seat, err := m.seatOf(ctx, in.Member)
	if err != nil {
		return nil, err
	}
	if seat != in.Session {
		return nil, ErrNotSeated
	}
	owner, err := m.sheetsFor(nil).load(ctx, "personal story", in.Member)
	if errors.Is(err, ErrNoCharacter) || (err == nil && owner.PlayerID != in.Player) {
		return nil, ErrNotSeated
	}
	if err != nil {
		return nil, err
	}
	return owner, nil
}
