// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// unseen_bench_internal_test.go is WHAT THE HUNT READ COSTS A TURN'S END
// ([ByUnseen], rpg-project#2066): one EndTurn of the active player in a fight
// of n players against n goblins in one room, the goblins' turns driven after
// it. Lit, everyone sees everyone, so the hunt is on at every turn's end. Dark,
// nobody sees anybody and the player swings each turn, so a blow keeps the
// fight. The file uses nothing this rule added, so the same benchmark runs on
// a tree without it for the comparison.

// huntBenchSight is a Sight that sees the whole room, or nothing.
type huntBenchSight struct{ lit *bool }

func (s huntBenchSight) Sight(members []MemberID) (map[MemberID]int, error) {
	out := make(map[MemberID]int, len(members))
	for _, id := range members {
		out[id] = 0
		if *s.lit {
			out[id] = 1_000_000
		}
	}
	return out, nil
}

func newBenchFight(b *testing.B, n int, lit bool) *Encounter {
	b.Helper()
	sees := false
	members := make([]MemberInput, 0, 2*n)
	order := make([]MemberID, 0, 2*n)
	for i := 0; i < n; i++ {
		p := MemberID(fmt.Sprintf("p%02d", i))
		g := MemberID(fmt.Sprintf("g%02d", i))
		members = append(members,
			MemberInput{ID: p, Kind: KindPlayer, Position: spatial.Position{X: float64(1 + i%10), Y: float64(1 + i/10)}},
			MemberInput{ID: g, Kind: KindMonster, Position: spatial.Position{X: float64(1 + i%10), Y: float64(15 + i/10)}},
		)
		order = append(order, p, g)
	}
	enc, err := NewEncounter(&SetupInput{
		Field: FieldInput{
			Canvas:  CanvasInput{Void: VoidIsOpaque(), Orientation: HexesArePointyTop()},
			Regions: []RegionInput{rectRegion("hall", 0, 0, 20, 20)},
		},
		Members: members,
		Endings: []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: Capabilities{
			Sight: huntBenchSight{lit: &sees}, Equipment: UnobservedEquipment{}, HeldStatuses: UnobservedEquipment{},
			Sheets: zeroSheets{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{},
			Driver: passDriver{}, Actors: Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	})
	if err != nil {
		b.Fatal(err)
	}
	if _, err := enc.form(&FormInput{Order: order}); err != nil {
		b.Fatal(err)
	}
	if lit {
		sees = true
		if _, _, err := enc.refreshSight(enc.rosterIDs()); err != nil {
			b.Fatal(err)
		}
	}
	return enc
}

func BenchmarkEndTurnInAFight(b *testing.B) {
	for _, n := range []int{2, 8, 24} {
		for _, lit := range []bool{true, false} {
			name := fmt.Sprintf("per_side=%d/dark_with_blows", n)
			if lit {
				name = fmt.Sprintf("per_side=%d/lit", n)
			}
			b.Run(name, func(b *testing.B) {
				enc := newBenchFight(b, n, lit)
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					active, err := enc.bubbles[0].Active()
					if err != nil {
						b.Fatal(err)
					}
					player := MemberID(active)
					if !lit {
						target := MemberID("g" + string(player[1:]))
						if _, err := recordOne(enc, &RecordInput{Kind: OutcomeMissed, Actor: player, Targets: []MemberID{target}}); err != nil {
							b.Fatal(err)
						}
					}
					if _, err := enc.EndTurn(&EndTurnInput{Member: player}); err != nil {
						b.Fatal(err)
					}
					if len(enc.bubbles) == 0 {
						b.Fatal("the fight ended")
					}
				}
			})
		}
	}
}
