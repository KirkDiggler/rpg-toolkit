// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// compileStatusCastle is every status of the real castle content,
// rpg-api's content/the-mad-king.yaml (statuses:, as of rpg-api 873804c5),
// each as its YAML reads into JSON, by id.
var compileStatusCastle = map[string]string{
	"marched-to-the-cells": `{"name":"Marched to the cells","when_given":["fade_out",{"words":"The guards march you to the cells."},{"rounds":5},"relocate","fade_in"]}`,
	"warmed-up":            `{"name":"Warmed up","changes":[{"initiative":1}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
	"feasted":              `{"name":"Feasted","changes":[{"max_hit_points":2}],"when_given":[{"heal":2}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
	"prayed":               `{"name":"Prayed","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"run"}],"again":"refused"}`,
	"held":                 `{"name":"Held","changes":[{"cannot":["move"]}],"maintenance":[{"ends_on":"relocated"},{"ends_on":"fight starts"},{"ends_on":"run"}],"again":"refused"}`,
}

// CompileStatusCastleSuite compiles the castle's statuses as a site and
// plays what the castle does with each.
type CompileStatusCastleSuite struct {
	suite.Suite
	b *compileStatusBench
}

func TestCompileStatusCastleSuite(t *testing.T) { suite.Run(t, new(CompileStatusCastleSuite)) }

func (s *CompileStatusCastleSuite) SetupTest() {
	var authored []compileStatusAuthored
	for _, id := range []string{"marched-to-the-cells", "warmed-up", "feasted", "prayed", "held"} {
		authored = append(authored, compileStatusAuthored{id: id, doc: compileStatusCastle[id]})
	}
	s.b = newCompileStatusBench(s.Require(), authored...)
}

func (s *CompileStatusCastleSuite) TestEveryStatusCompilesForASite() {
	site := map[string]json.RawMessage{}
	for id, doc := range compileStatusCastle {
		out, err := status.CompileStatus(&status.CompileInput{ID: id, Status: json.RawMessage(doc)})
		s.Require().NoError(err, id)
		s.Empty(out.KeeperID, id)
		maps.Copy(site, out.Statuses)
	}
	g, err := status.RulebookGame().WithShapes(site)
	s.Require().NoError(err)
	s.Empty(g.Check())
}

func (s *CompileStatusCastleSuite) TestMarchedToTheCells() {
	s.b.giveWith("guard", "Alice", "marched-to-the-cells", map[string]any{status.PlaceHole: "region-cells"})
	s.Equal([]status.Do{
		status.Show{Screen: status.ScreenFadeOut},
		status.Show{Screen: status.ScreenWords, Words: "The guards march you to the cells."},
		status.Pass{Rounds: 5},
		status.Relocate{To: "region-cells"},
		status.Show{Screen: status.ScreenFadeIn},
	}, s.b.acts["Alice"])
	s.Empty(s.b.names("Alice"))
}

func (s *CompileStatusCastleSuite) TestWarmedUp() {
	s.b.give("cook", "Alice", "warmed-up")
	s.Equal(1, bonusAmount(asked(s.b.held["Alice"], event(status.Initiative, nil))))
	s.b.give("cook", "Alice", "warmed-up")
	s.Equal([]string{"warmed-up"}, s.b.names("Alice"), "it does not stack with itself")
	s.b.hear("Alice", status.RunEnd, nil, nil)
	s.Empty(s.b.names("Alice"))
	s.Equal(status.ReasonRunEnded, s.b.whys("Alice")["warmed-up"])
}

func (s *CompileStatusCastleSuite) TestFeasted() {
	s.b.give("cook", "Alice", "feasted")
	s.Equal([]status.Do{status.Heal{Amount: 2}}, s.b.acts["Alice"], "2 healed once, when first given")
	s.Equal(2, bonusAmount(asked(s.b.held["Alice"], event(status.MaxHitPoints, nil))))
	s.b.give("cook", "Alice", "feasted")
	s.Equal([]status.Do{status.Heal{Amount: 2}}, s.b.acts["Alice"], "a second feast is ignored, and heals nothing")
}

func (s *CompileStatusCastleSuite) TestPrayed() {
	s.b.give("altar", "Alice", "prayed")
	s.Equal(status.ModeAdvantage, s.b.mode("Alice", status.Check))
	s.Equal(status.ModeNormal, s.b.mode("Alice", status.Attack), "not on attacks")
	s.Equal(status.ModeNormal, s.b.mode("Alice", status.Save), "nor saving throws")
}

func (s *CompileStatusCastleSuite) TestHeld() {
	for _, ending := range []struct {
		on  effects.Subject
		why effects.Value
	}{{status.Relocated, status.ReasonRelocated}, {status.FightStart, status.ReasonFightStarted}, {status.RunEnd, status.ReasonRunEnded}} {
		s.SetupTest()
		s.b.give("guard", "Alice", "held")
		cannot := status.Of[status.Cannot](asked(s.b.held["Alice"], event(status.Can, nil)))
		s.Equal([]status.Cannot{{What: []effects.Value{"move"}}}, cannot, "cannot move, can still speak and fight")
		s.b.hear("Alice", ending.on, nil, nil)
		s.Empty(s.b.names("Alice"), ending.on)
		s.Equal(ending.why, s.b.whys("Alice")["held"])
	}
}
