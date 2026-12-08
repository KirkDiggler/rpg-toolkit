// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// MadeData records a OncePerHand move a player has made.
type MadeData struct {
	Player core.EntityID `json:"player"`
	Move   string        `json:"move"`
}

// GameData is the serializable state of a Game. The definition is
// configuration, re-supplied to Load, and is not part of it.
type GameData struct {
	Players   []core.EntityID                  `json:"players"`
	Folded    []core.EntityID                  `json:"folded,omitempty"`
	Shared    map[string]int                   `json:"shared"`
	PerPlayer map[string]map[core.EntityID]int `json:"per_player"`
	Made      []MadeData                       `json:"made,omitempty"`
	Ask       *Ask                             `json:"ask,omitempty"`
}

// ToData returns a deep copy of the game's state.
func (g *Game) ToData() GameData {
	d := GameData{
		Players:   slices.Clone(g.players),
		Folded:    slices.Clone(g.folded),
		Shared:    maps.Clone(g.shared),
		PerPlayer: map[string]map[core.EntityID]int{},
	}
	for name, m := range g.per {
		d.PerPlayer[name] = maps.Clone(m)
	}
	for _, k := range g.made {
		d.Made = append(d.Made, MadeData{Player: k.player, Move: k.move})
	}
	if g.ask != nil {
		a := *g.ask
		d.Ask = &a
	}
	return d
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidData, fmt.Sprintf(format, args...))
}

// Load rebuilds a game from data and the definition it plays. It returns
// whatever Check returns for the definition, and otherwise rejects, wrapping
// ErrInvalidData, any state no verb can produce: no players, a zero or
// repeated player, a folded stranger, a score the definition lacks or lacks a
// value for, a per-player score not held for exactly the players, a move made
// that is unknown, not once-per-hand or by a stranger, and an ask that names no
// ask move, the wrong key, a stranger, or a once-per-hand move not marked made.
func Load(data GameData, def Definition) (*Game, error) {
	if err := Check(&CheckInput{Definition: def}); err != nil {
		return nil, err
	}
	g := &Game{def: def.clone(), shared: map[string]int{}, per: map[string]map[core.EntityID]int{}}
	if len(data.Players) == 0 {
		return nil, invalid("no players")
	}
	for i, p := range data.Players {
		if p == "" {
			return nil, invalid("player %d is the zero ID", i)
		}
		if slices.Contains(data.Players[:i], p) {
			return nil, invalid("player %s is repeated", p)
		}
	}
	g.players = slices.Clone(data.Players)
	for i, p := range data.Folded {
		if !slices.Contains(g.players, p) {
			return nil, invalid("folded %s is not playing", p)
		}
		if slices.Contains(data.Folded[:i], p) {
			return nil, invalid("%s folded twice", p)
		}
	}
	g.folded = slices.Clone(data.Folded)

	if err := g.loadScores(data); err != nil {
		return nil, err
	}
	if err := g.loadMade(data); err != nil {
		return nil, err
	}
	if err := g.loadAsk(data); err != nil {
		return nil, err
	}
	return g, nil
}

func (g *Game) loadScores(data GameData) error {
	for _, s := range g.def.Scores {
		if !s.PerPlayer {
			v, ok := data.Shared[s.Name]
			if !ok {
				return invalid("shared score %q is missing", s.Name)
			}
			if _, bad := data.PerPlayer[s.Name]; bad {
				return invalid("score %q is shared, not per player", s.Name)
			}
			g.shared[s.Name] = v
			continue
		}
		m, ok := data.PerPlayer[s.Name]
		if !ok {
			return invalid("per-player score %q is missing", s.Name)
		}
		if _, bad := data.Shared[s.Name]; bad {
			return invalid("score %q is per player, not shared", s.Name)
		}
		if len(m) != len(g.players) {
			return invalid("score %q is held for %d players of %d", s.Name, len(m), len(g.players))
		}
		for p := range m {
			if !slices.Contains(g.players, p) {
				return invalid("score %q is held for %s, who is not playing", s.Name, p)
			}
		}
		g.per[s.Name] = maps.Clone(m)
	}
	for name := range data.Shared {
		if _, ok := g.shared[name]; !ok {
			return invalid("shared score %q is not in the definition", name)
		}
	}
	for name := range data.PerPlayer {
		if _, ok := g.per[name]; !ok {
			return invalid("per-player score %q is not in the definition", name)
		}
	}

	return nil
}

func (g *Game) loadMade(data GameData) error {
	for _, k := range data.Made {
		m, ok := g.def.move(k.Move)
		switch {
		case !ok:
			return invalid("made move %q is unknown", k.Move)
		case !m.OncePerHand:
			return invalid("move %q is not once per hand, so it is never marked made", k.Move)
		case !slices.Contains(g.players, k.Player):
			return invalid("%s made %q and is not playing", k.Player, k.Move)
		case slices.Contains(g.made, madeKey{k.Player, k.Move}):
			return invalid("%s made %q twice", k.Player, k.Move)
		}
		g.made = append(g.made, madeKey{k.Player, k.Move})
	}
	return nil
}

func (g *Game) loadAsk(data GameData) error {
	if a := data.Ask; a != nil {
		m, ok := g.def.move(a.Move)
		switch {
		case !ok || m.Ask == "":
			return invalid("ask names move %q, which asks nothing", a.Move)
		case m.Ask != a.Key:
			return invalid("ask key %q is not move %q's key", a.Key, a.Move)
		case !slices.Contains(g.players, a.Player):
			return invalid("ask is for %s, who is not playing", a.Player)
		case slices.Contains(g.folded, a.Player):
			return invalid("ask is for %s, who folded, and folding cancels the ask", a.Player)
		case m.OncePerHand && !slices.Contains(g.made, madeKey{a.Player, m.Name}):
			return invalid("ask for %q is open but the move was never made", m.Name)
		}
		c := *a
		g.ask = &c
	}
	return nil
}
