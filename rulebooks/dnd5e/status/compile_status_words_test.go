// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CompileStatusWordsSuite holds one case for every word and every value of
// the author's word table (AllWords, held-back words included): what
// CompileStatus writes for it in the new status shape, or the gap it
// refuses with. TestEveryWordHasACase fails when the table grows a word
// this suite has no case for.
type CompileStatusWordsSuite struct {
	suite.Suite
}

func TestCompileStatusWordsSuite(t *testing.T) { suite.Run(t, new(CompileStatusWordsSuite)) }

// compileStatusWordCase is a status that writes one word, and what its
// compiled status must be.
type compileStatusWordCase struct {
	doc   string
	until *status.Until
	// with is what the giving supplies beside its link (a relocate's place).
	with map[string]any
	// check reads the compiled status (and the keeper's record, for a kept
	// status); nil means the word is a gap.
	check func(st, keeper status.Status, out *status.CompileStatusOutput)
}

// compileStatusDoc is a status with these changes and rules, and an again
// of ignored; an empty part stands for a plain one.
func compileStatusDoc(change, rule string) string {
	if change == "" {
		change = `{"advantage":"checks"}`
	}
	if rule == "" {
		rule = `{"ends_on":"rest"}`
	}
	return fmt.Sprintf(`{"name":"Worded","changes":[%s],"maintenance":[%s],"again":"refused"}`, change, rule)
}

// effectNamed is the effect of st called name.
func (s *CompileStatusWordsSuite) effectNamed(st status.Status, name string) status.Effect {
	for _, e := range st.Effects {
		if e.Name == name {
			return e
		}
	}
	s.Failf("no effect", "no effect %q in %+v", name, st.Effects)
	return status.Effect{}
}

// endingNamed is the ending of st called name.
func (s *CompileStatusWordsSuite) endingNamed(st status.Status, name string) effects.Ending {
	for _, e := range st.Ends {
		if e.Name == name {
			return e
		}
	}
	s.Failf("no ending", "no ending %q in %+v", name, st.Ends)
	return effects.Ending{}
}

// change is the check that change-0 is this effect.
func (s *CompileStatusWordsSuite) change(want status.Effect) func(st, _ status.Status, _ *status.CompileStatusOutput) {
	want.Name = "change-0"
	return func(st, _ status.Status, _ *status.CompileStatusOutput) { s.Equal(want, s.effectNamed(st, "change-0")) }
}

// subjects is a list of subjects.
func subjects(on ...effects.Subject) []effects.Subject { return on }

// compileStatusAbilities is each ability word and its value.
var compileStatusAbilities = map[string]effects.Value{
	"strength": "str", "dexterity": "dex", "constitution": "con",
	"intelligence": "int", "wisdom": "wis", "charisma": "cha",
}

func (s *CompileStatusWordsSuite) TestEveryWordHasACase() {
	cases := s.cases()
	for _, w := range status.AllWords(nil).Words {
		if len(w.Values) == 0 {
			s.Contains(cases, fmt.Sprintf("%s/%s", w.Place, w.Word))
		}
		for _, v := range w.Values {
			s.Contains(cases, fmt.Sprintf("%s/%s=%s", w.Place, w.Word, v.Word))
		}
	}
}

func (s *CompileStatusWordsSuite) TestEachWord() {
	for key, tc := range s.cases() {
		out, err := status.CompileStatus(&status.CompileInput{ID: "authored", Status: json.RawMessage(tc.doc), Until: tc.until, AllowUnreleased: true})
		if tc.check == nil {
			s.ErrorIs(err, status.ErrStatusGap, key)
			continue
		}
		s.Require().NoError(err, key)
		g, err := status.RulebookGame().WithShapes(out.Statuses)
		s.Require().NoError(err, key)
		// CompileStatus checked out.Statuses against the rulebook.
		with := map[string]any{status.LinkHole: "giving#1"}
		for k, v := range tc.with {
			with[k] = v
		}
		st := given(s.T(), g, "authored", with)
		var keeper status.Status
		if out.KeeperID != "" {
			keeper = given(s.T(), g, out.KeeperID, map[string]any{status.LinkHole: "giving#1"})
		}
		tc.check(st, keeper, out)
	}
}

// TestTheGivingsUntil is the giving's own length: rounds, turns and a save.
func (s *CompileStatusWordsSuite) TestTheGivingsUntil() {
	out, err := status.CompileStatus(&status.CompileInput{ID: "authored", Status: json.RawMessage(compileStatusDoc("", "")),
		Until: &status.Until{Rounds: 3, Turns: compileStatusTurns(2), Save: &status.UntilSave{Ability: "wisdom", DC: 11}}})
	s.Require().NoError(err)
	st := decoded(s.T(), string(out.Status))
	s.Equal(status.Effect{Name: "lapse starts", On: subjects(effects.Taken), Do: []status.Do{status.Count{Name: status.CountRounds, Rounds: 3}}},
		s.effectNamed(st, "lapse starts"))
	s.Equal(effects.Ending{Name: "lapse", On: subjects(status.Lapsed), When: []effects.When{{status.FacetCount: {status.CountRounds}}}, Why: status.ReasonExpired},
		s.endingNamed(st, "lapse"))
	s.Equal(pools.Resource{Max: 2, Have: 2}, st.Resources["turns"])
	s.Equal(status.Effect{Name: "save", On: subjects(status.TurnEnd), When: []effects.When{{"turns": {"2+"}}},
		Do: []status.Do{status.AskSave{To: "holder", Ability: "wis", DC: 11, For: status.ForThrowOff}}}, s.effectNamed(st, "save"))
	s.Equal(effects.Ending{Name: "save", On: subjects(status.SaveResult), When: []effects.When{{status.FacetFor: {status.ForThrowOff}, status.FacetSave: {status.Passed}}}, Why: status.ReasonSaved},
		s.endingNamed(st, "save"))
}

// TestTheSameRefusals is a mistake of each kind refused by both compilers
// in the same words, and a gap refused by CompileStatus alone.
func (s *CompileStatusWordsSuite) TestTheSameRefusals() {
	for _, doc := range []string{
		`{"name":"X","maintenance":[{"ends_on":"rest"}],"changes":[]}`,
		`{"name":"X","changes":[{"advantage":"checks"}]}`,
		`{"name":"X","changes":[{"advantage":"sometimes"}],"maintenance":[{"ends_on":"rest"}]}`,
		`{"name":"X","changes":[{"cannot":["move"],"when":{"ability":"strength"}}],"maintenance":[{"ends_on":"rest"}]}`,
		`{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"concentration":"constitution"},{"concentration":"wisdom"}]}`,
		`{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"save_when":{"on":"turn ends","ability":"wisdom","dc":"half the damage","ends_on":"success"}}]}`,
		`{"name":"X","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"sometimes"}`,
		`[]`,
	} {
		in := &status.CompileInput{ID: "authored", Status: json.RawMessage(doc)}
		_, got := status.CompileStatus(in)
		s.Require().Error(got, doc)
		var b *status.Refusal
		s.Require().ErrorAs(got, &b, doc)
		s.ErrorIs(got, status.ErrBadStatus, doc)
	}
	_, err := status.CompileStatus(&status.CompileInput{ID: " x", Status: json.RawMessage(compileStatusDoc("", ""))})
	s.EqualError(err, "status: not a status this engine can run: a status needs an id without surrounding spaces")
	_, err = status.CompileStatus(nil)
	s.ErrorIs(err, status.ErrBadStatus)
	_, err = status.CompileStatus(&status.CompileInput{ID: "x", Status: json.RawMessage(compileStatusDoc("", "")), Until: &status.Until{Rounds: 0, Turns: compileStatusTurns(0)}})
	s.ErrorIs(err, status.ErrBadStatus)
	_, err = status.CompileStatus(&status.CompileInput{ID: "x", Status: json.RawMessage(compileStatusDoc("", `{"turns_halve_when_given":"coffee"},{"ends_on":"rest"}`)), Until: &status.Until{Turns: compileStatusTurns(4)}, AllowUnreleased: true})
	s.ErrorIs(err, status.ErrStatusGap)
	s.ErrorIs(err, status.ErrBadStatus, "a gap is still the author's refusal")
}

// A status with several wrong words is refused at the same word every
// time: the words are read in order, not in a map's order. Before, which of
// two unknown top-level words Compile named varied from run to run.
func (s *CompileStatusWordsSuite) TestTheRefusalIsTheSameEveryRun() {
	for name, raw := range map[string]string{
		"two unknown top-level words":   `{"name": "Odd", "zzz": 1, "aaa": 2, "changes": [{"damage": 1}]}`,
		"two changes in one entry":      `{"name": "Odd", "changes": [{"initiative": 1, "damage": 1}]}`,
		"two unknown words in a change": `{"name": "Odd", "changes": [{"zzz": 1, "aaa": 2}]}`,
	} {
		in := &status.CompileInput{ID: "odd", Status: json.RawMessage(raw)}
		_, first := status.CompileStatus(in)
		s.Require().Error(first, name)
		for range 50 {
			_, again := status.CompileStatus(in)
			s.Equal(first.Error(), again.Error(), name)
		}
	}
	_, err := status.CompileStatus(&status.CompileInput{ID: "odd", Status: json.RawMessage(`{"name": "Odd", "zzz": 1, "aaa": 2, "changes": [{"damage": 1}]}`)})
	s.ErrorContains(err, "unknown word aaa", "the first word in order")
}

// An author's id the game keeps for its own statuses is refused, one form
// at a time, in the author's words.
func (s *CompileStatusWordsSuite) TestReservedIDsAreRefused() {
	doc := json.RawMessage(compileStatusDoc("", ""))
	for id, says := range map[string]string{
		status.ConcentratingID:       `the id "concentrating" is a rulebook status's id; choose another id`,
		"prone":                      `the id "prone" is a rulebook status's id; choose another id`,
		status.GroupPrefix + "song":  `the id "group-song" starts with "group-", which names the status a keeper holds for a group (one_at_a_time); choose an id that does not`,
		"song" + status.KeptSuffix:   `the id "song-kept" ends with "-kept", which names the record a giver keeps (kept_by: giver); choose an id that does not`,
		"pit" + status.TouchedSuffix: `the id "pit-touched" ends with "-touched", which names the marker a place gives whoever is in it (occupants); choose an id that does not`,
		status.TurnCost:              `the id "turn" is the turn's economy ("turn"); choose another id`,
		status.PoolCost:              `the id "pool" is the payer's pools in a cost ("pool"); choose another id`,
	} {
		_, err := status.CompileStatus(&status.CompileInput{ID: id, Status: doc})
		var refusal *status.Refusal
		s.Require().ErrorAs(err, &refusal, id)
		s.Equal(says, refusal.Says, id)
		s.ErrorIs(err, status.ErrBadStatus, id)
	}
	_, err := status.CompileStatus(&status.CompileInput{ID: "songs-kept-up", Status: doc})
	s.NoError(err, "only the forms themselves are reserved")
}

// cases is a case for every word and value.
func (s *CompileStatusWordsSuite) cases() map[string]compileStatusWordCase {
	c := map[string]compileStatusWordCase{}
	plain := compileStatusDoc("", "")
	c["status/name"] = compileStatusWordCase{doc: plain, check: func(st, _ status.Status, out *status.CompileStatusOutput) {
		s.Equal("Worded", st.Title)
		s.Equal("Worded", out.Name)
	}}
	c["status/changes"] = compileStatusWordCase{doc: plain, check: s.change(status.Effect{On: subjects(status.Check),
		Do: []status.Do{status.Mode{Toward: status.ModeAdvantage}}})}
	c["status/maintenance"] = compileStatusWordCase{doc: plain, check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
		s.Equal(effects.Ending{Name: "ends-0", On: subjects(status.ShortRest, status.LongRest), Why: status.ReasonRested}, s.endingNamed(st, "ends-0"))
	}}
	c["status/when_given"] = compileStatusWordCase{doc: `{"name":"Worded","when_given":[{"heal":3}]}`,
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
			s.True(st.Fleeting, "a status that holds nothing is fleeting")
			s.Equal(effects.Again(""), st.Again)
			s.Equal(status.Effect{Name: "when_given", On: subjects(effects.Taken), Do: []status.Do{status.Heal{Amount: 3}}},
				s.effectNamed(st, "when_given"))
		}}
	c["again/again=refused"] = compileStatusWordCase{doc: plain, check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
		s.Equal(effects.Ignore, st.Again)
	}}
	c["again/again=starts over"] = compileStatusWordCase{doc: strings.Replace(plain, `"refused"`, `"starts over"`, 1),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) { s.Equal(effects.Replace, st.Again) }}
	c["again/again=stacks"] = compileStatusWordCase{doc: strings.Replace(plain, `"refused"`, `"stacks"`, 1),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) { s.Equal(effects.Stack, st.Again) }}
	c["again/again=one applies"] = compileStatusWordCase{doc: strings.Replace(plain, `"refused"`, `"one applies"`, 1),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) { s.Equal(effects.Overlap, st.Again) }}
	c["status/when_refused"] = compileStatusWordCase{doc: `{"name":"Worded","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused","when_refused":"already feasted"}`,
		check: func(st, _ status.Status, out *status.CompileStatusOutput) {
			s.Equal(effects.Ignore, st.Again)
			s.Contains(string(out.Status), `"refused":"already feasted"`, "written beside the status for RefusesGiving")
		}}
	c["status/kept_by=giver"] = compileStatusWordCase{doc: `{"name":"Worded","kept_by":"giver","changes":[{"advantage":"checks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`,
		check: func(st, keeper status.Status, out *status.CompileStatusOutput) {
			s.Equal("authored"+status.KeptSuffix, out.KeeperID)
			s.Empty(st.Ends, "the receiver's status ends only with its link")
			s.Equal(effects.Overlap, keeper.Again, "each giving keeps its own record")
			s.Equal(effects.Ending{Name: "ends-0", On: subjects(status.ShortRest, status.LongRest), Why: status.ReasonRested}, s.endingNamed(keeper, "ends-0"))
			s.Equal(effects.Ending{Name: "empty", On: subjects(status.LinkEnded), When: []effects.When{{status.FacetLink: {"giving#1"}, status.FacetLeft: {"0"}}},
				Why: status.ReasonMembersEmpty}, s.endingNamed(keeper, "empty"), "its own link, emptied")
			s.Equal(status.Effect{Name: "empty", On: subjects(effects.Ends), Do: []status.Do{status.End{Link: "giving#1", To: "everyone", Why: status.WhyAsKeptEnded}}},
				s.effectNamed(keeper, "empty"))
		}}
	c["status/told=never"] = compileStatusWordCase{doc: `{"name":"Worded","told":"never","maintenance":[{"ends_on":"rest"}]}`,
		check: func(st, _ status.Status, out *status.CompileStatusOutput) {
			s.Equal("Worded", st.Title)
			s.JSONEq(`"never"`, string(mustField(s.Require(), out.Status, "told")), "the declaration is written beside the status")
			g, err := status.RulebookGame().WithShapes(out.Statuses)
			s.Require().NoError(err)
			s.True(g.Quiet("authored"), "the game reads it")
		}}
	rolls := map[string]effects.Subject{"checks": status.Check, "saves": status.Save, "attacks": status.Attack, "attacks against you": status.Attacked}
	for word, toward := range map[string]effects.Value{"advantage": status.ModeAdvantage, "disadvantage": status.ModeDisadvantage} {
		for value, on := range rolls {
			c["change/"+word+"="+value] = compileStatusWordCase{doc: compileStatusDoc(fmt.Sprintf(`{%q:%q}`, word, value), ""),
				check: s.change(status.Effect{On: subjects(on), Do: []status.Do{status.Mode{Toward: toward}}})}
		}
	}
	for _, t := range []string{"acid", "bludgeoning", "cold", "fire", "force", "lightning", "necrotic", "piercing", "poison",
		"psychic", "radiant", "slashing", "thunder"} {
		c["change/resistance="+t] = compileStatusWordCase{doc: compileStatusDoc(fmt.Sprintf(`{"resistance":[%q]}`, t), ""),
			check: s.change(status.Effect{On: subjects(status.Damaged), When: []effects.When{{status.FacetType: {effects.Value(t)}}},
				Do: []status.Do{status.Resistance{Type: effects.Value(t)}}})}
	}
	c["change/damage"] = compileStatusWordCase{doc: compileStatusDoc(`{"damage":2}`, ""),
		check: s.change(status.Effect{On: subjects(status.Damage), Do: []status.Do{status.Bonus{Amount: 2}}})}
	c["change/max_hit_points"] = compileStatusWordCase{doc: compileStatusDoc(`{"max_hit_points":2}`, ""),
		check: s.change(status.Effect{On: subjects(status.MaxHitPoints), Do: []status.Do{status.Bonus{Amount: 2}}})}
	c["change/initiative"] = compileStatusWordCase{doc: compileStatusDoc(`{"initiative":1}`, ""),
		check: s.change(status.Effect{On: subjects(status.Initiative), Do: []status.Do{status.Bonus{Amount: 1}}})}
	for _, w := range []string{"move", "act", "react", "notice", "see", "speak"} {
		c["change/cannot="+w] = compileStatusWordCase{doc: compileStatusDoc(fmt.Sprintf(`{"cannot":[%q]}`, w), ""),
			check: s.change(status.Effect{On: subjects(status.Can), Do: []status.Do{status.Cannot{What: []effects.Value{effects.Value(w)}}}})}
	}
	c["change/body_does"] = compileStatusWordCase{doc: compileStatusDoc(`{"body_does":"dnd5e:activities:slumped"}`, ""),
		check: s.change(status.Effect{On: subjects(status.Appearance), Do: []status.Do{status.Show{Does: "dnd5e:activities:slumped"}}})}
	c["change/drawn_on"] = compileStatusWordCase{doc: compileStatusDoc(`{"drawn_on":"dnd5e:visuals:flames"}`, ""),
		check: s.change(status.Effect{On: subjects(status.Appearance), Do: []status.Do{status.Show{Drawn: "dnd5e:visuals:flames"}}})}
	compelled := func(moves, pace, cornered string, want status.Compelled) compileStatusWordCase {
		want.By = "giver-1"
		return compileStatusWordCase{
			doc:   compileStatusDoc(fmt.Sprintf(`{"compelled":{"moves":%q,"pace":%q,"cornered":%q}}`, moves, pace, cornered), ""),
			with:  map[string]any{status.GiverHole: "giver-1"},
			check: s.change(status.Effect{On: subjects(status.Sheet), Do: []status.Do{want}}),
		}
	}
	c["change/compelled"] = compelled("away", "walk", "stand", status.Compelled{Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand})
	c["compelled/moves=away"] = c["change/compelled"]
	c["compelled/moves=toward"] = compelled("toward", "walk", "stand", status.Compelled{Direction: status.CompelToward, Pace: status.PaceWalk, Cornered: status.CorneredStand})
	c["compelled/pace=walk"] = c["change/compelled"]
	c["compelled/pace=dash"] = compelled("away", "dash", "stand", status.Compelled{Direction: status.CompelAway, Pace: status.PaceDash, Cornered: status.CorneredStand})
	c["compelled/cornered=stand"] = c["change/compelled"]
	c["compelled/cornered=dodge"] = compelled("away", "walk", "dodge", status.Compelled{Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredDodge})
	c["compelled/whom"] = compileStatusWordCase{
		doc:   compileStatusDoc(`{"compelled":{"moves":"toward","pace":"dash","cornered":"dodge","whom":"siren-1"}}`, ""),
		check: s.change(status.Effect{On: subjects(status.Sheet), Do: []status.Do{status.Compelled{By: "siren-1", Direction: status.CompelToward, Pace: status.PaceDash, Cornered: status.CorneredDodge}}}),
	}
	c["change/when"] = compileStatusWordCase{doc: compileStatusDoc(`{"advantage":"attacks","when":{"ability":"strength","attack":"melee"}}`, ""),
		check: s.change(status.Effect{On: subjects(status.Attack), When: []effects.When{{status.FacetAbility: {"str"}, status.FacetReach: {status.Melee}}},
			Do: []status.Do{status.Mode{Toward: status.ModeAdvantage}}})}
	c["when/ability=no ability"] = compileStatusWordCase{doc: compileStatusDoc(`{"damage":1,"when":{"ability":"no ability"}}`, ""),
		check: s.change(status.Effect{On: subjects(status.Damage), When: []effects.When{{status.FacetAbility: {status.NoAbility}}}, Do: []status.Do{status.Bonus{Amount: 1}}})}
	for word, ability := range compileStatusAbilities {
		c["when/ability="+word] = compileStatusWordCase{doc: compileStatusDoc(fmt.Sprintf(`{"damage":1,"when":{"ability":%q}}`, word), ""),
			check: s.change(status.Effect{On: subjects(status.Damage), When: []effects.When{{status.FacetAbility: {ability}}}, Do: []status.Do{status.Bonus{Amount: 1}}})}
		c["maintenance rule/concentration="+word] = compileStatusWordCase{doc: compileStatusDoc("", fmt.Sprintf(`{"concentration":%q}`, word)),
			check: s.concentrates(ability)}
		c["save when/ability="+word] = compileStatusWordCase{
			doc: compileStatusDoc("", fmt.Sprintf(`{"save_when":{"on":"turn ends","ability":%q,"dc":12,"ends_on":"success"}}`, word)),
			check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
				s.Equal(status.Effect{Name: "save-when", On: subjects(status.TurnEnd),
					Do: []status.Do{status.AskSave{To: "holder", Ability: ability, DC: 12, For: status.ForSaveWhen}}}, s.effectNamed(st, "save-when"))
			}}
	}
	c["when/target_holds"] = compileStatusWordCase{doc: compileStatusDoc(`{"damage":1,"when":{"target_holds":"poisoned"}}`, ""),
		check: s.change(status.Effect{On: subjects(status.Damage), When: []effects.When{{status.TargetHolds("poisoned"): {status.Yes}}}, Do: []status.Do{status.Bonus{Amount: 1}}})}
	c["when/attack=melee"] = compileStatusWordCase{doc: compileStatusDoc(`{"damage":1,"when":{"attack":"melee"}}`, ""),
		check: s.change(status.Effect{On: subjects(status.Damage), When: []effects.When{{status.FacetReach: {status.Melee}}}, Do: []status.Do{status.Bonus{Amount: 1}}})}
	for word, want := range map[string]effects.Ending{
		"run":             {On: subjects(status.RunEnd), Why: status.ReasonRunEnded},
		"rest":            {On: subjects(status.ShortRest, status.LongRest), Why: status.ReasonRested},
		"fight starts":    {On: subjects(status.FightStart), Why: status.ReasonFightStarted},
		"fight ends":      {On: subjects(status.FightEnd), Why: status.ReasonFightEnded},
		"relocated":       {On: subjects(status.Relocated), Why: status.ReasonRelocated},
		"next turn":       {On: subjects(status.TurnStart), Why: status.ReasonNextTurn},
		"dropped to zero": {On: subjects(status.DroppedToZero), Why: status.ReasonDroppedToZero},
		"damaged":         {On: subjects(status.Hurt), Why: status.ReasonDamaged},
		"doused":          {On: subjects(status.Doused), Why: status.ReasonDoused},
	} {
		want.Name = "ends-0"
		c["maintenance rule/ends_on="+word] = compileStatusWordCase{doc: compileStatusDoc("", fmt.Sprintf(`{"ends_on":%q}`, word)),
			check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
				s.Equal(want, s.endingNamed(st, "ends-0"))
				if word == "next turn" {
					s.Equal(status.Effect{Name: "ends-0 starts", On: subjects(effects.Taken), Do: []status.Do{status.Count{Name: "ends-0", Rounds: 1, OutsideFight: true}}},
						s.effectNamed(st, "ends-0 starts"), "or one world round for a holder outside a fight")
					s.Equal(status.Effect{Name: "ends-0 after the fight", On: subjects(status.FightEnd), Do: []status.Do{status.Count{Name: "ends-0", Rounds: 1}}},
						s.effectNamed(st, "ends-0 after the fight"), "or one world round after its fight ends")
					s.Equal(effects.Ending{Name: "ends-0 lapses", On: subjects(status.Lapsed), When: []effects.When{{status.FacetCount: {"ends-0"}}},
						Why: status.ReasonNextTurn}, s.endingNamed(st, "ends-0 lapses"))
				}
			}}
	}
	c["maintenance rule/ends_when_given"] = compileStatusWordCase{doc: compileStatusDoc("", `{"ends_when_given":"blessing"}`),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
			s.Equal(effects.Ending{Name: "ends-0", On: subjects(status.Given), When: []effects.When{{status.FacetStatus: {"blessing"}}}, Why: status.ReasonGiven},
				s.endingNamed(st, "ends-0"))
		}}
	c["maintenance rule/turns_halve_when_given"] = compileStatusWordCase{doc: compileStatusDoc("", `{"ends_on":"rest"},{"turns_halve_when_given":"coffee"}`),
		until: &status.Until{Turns: compileStatusTurns(8)}}
	c["maintenance rule/rounds_halve_when_given"] = compileStatusWordCase{doc: compileStatusDoc("", `{"ends_on":"rest"},{"rounds_halve_when_given":"coffee"}`),
		until: &status.Until{Rounds: 8},
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
			s.Equal(status.Effect{Name: "lapse halved by coffee", On: subjects(status.Given), When: []effects.When{{status.FacetStatus: {"coffee"}}},
				Do: []status.Do{status.Count{Name: status.CountRounds, Halve: true}}}, s.effectNamed(st, "lapse halved by coffee"))
			s.Equal(effects.Ending{Name: "lapse halved away", On: subjects(status.Lapsed),
				When: []effects.When{{status.FacetCount: {status.CountRounds}, status.FacetHalved: {status.Yes}}}, Why: status.ReasonGiven},
				s.endingNamed(st, "lapse halved away"))
		}}
	c["maintenance rule/one_at_a_time"] = compileStatusWordCase{doc: compileStatusDoc("", `{"ends_on":"rest"},{"one_at_a_time":"song"}`),
		check: func(st, _ status.Status, out *status.CompileStatusOutput) {
			s.Equal(status.Effect{Name: "group", On: subjects(effects.Taken), Do: []status.Do{status.Apply{Status: status.GroupPrefix + "song", To: "holder",
				Link: "giving#1", With: map[string]any{status.LinkHole: "giving#1"}}}}, s.effectNamed(st, "group"))
			s.Contains(out.Statuses, status.GroupPrefix+"song", "the group's status joins the site")
		}}
	afterTurns := compileStatusWordCase{doc: compileStatusDoc("", `{"ends_after_given":{"status":"coffee","turns":4}}`),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
			s.Equal(pools.Resource{Max: 4}, st.Resources["after-given"], "it starts empty")
			s.Equal([]string{"after-given"}, st.EndsWhenEmpty)
			s.Equal(status.Effect{Name: "after-given starts", On: subjects(status.Given),
				When:   []effects.When{{status.FacetStatus: {"coffee"}, "after-given": {effects.Empty}}},
				Change: pools.Change{Fill: map[string]pools.Amount{"after-given": {All: true}}}}, s.effectNamed(st, "after-given starts"))
			s.Equal(status.Effect{Name: "after-given counts", On: subjects(status.TurnEnd), When: []effects.When{{"after-given": {effects.Some}}},
				Change: pools.Change{Drain: map[string]pools.Amount{"after-given": {N: 1}}}}, s.effectNamed(st, "after-given counts"))
		}}
	c["maintenance rule/ends_after_given"] = afterTurns
	c["ends after given/status"] = afterTurns
	c["ends after given/turns"] = afterTurns
	c["ends after given/rounds"] = compileStatusWordCase{doc: compileStatusDoc("", `{"ends_after_given":{"status":"coffee","rounds":4}}`),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
			s.Equal(status.Effect{Name: "after-given starts", On: subjects(status.Given),
				When:   []effects.When{{status.FacetStatus: {"coffee"}, "after-given started": {effects.Empty}}},
				Change: pools.Change{Fill: map[string]pools.Amount{"after-given started": {All: true}}},
				Do:     []status.Do{status.Count{Name: "after-given", Rounds: 4}}}, s.effectNamed(st, "after-given starts"))
			s.Equal(effects.Ending{Name: "after-given", On: subjects(status.Lapsed), When: []effects.When{{status.FacetCount: {"after-given"}}},
				Why: status.ReasonExpired}, s.endingNamed(st, "after-given"))
		}}
	saveWhen := func(on, dc, endsOn string, want status.Effect, answer, why effects.Value) compileStatusWordCase {
		return compileStatusWordCase{
			doc: compileStatusDoc("", fmt.Sprintf(`{"save_when":{"on":%q,"ability":"wisdom","dc":%s,"ends_on":%q}}`, on, dc, endsOn)),
			check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
				want.Name = "save-when"
				s.Equal(want, s.effectNamed(st, "save-when"))
				s.Equal(effects.Ending{Name: "save-when", On: subjects(status.SaveResult),
					When: []effects.When{{status.FacetFor: {status.ForSaveWhen}, status.FacetSave: {answer}}}, Why: why}, s.endingNamed(st, "save-when"))
			}}
	}
	ask := func(on effects.Subject, save status.AskSave) status.Effect {
		save.To, save.Ability, save.For = "holder", "wis", status.ForSaveWhen
		return status.Effect{On: subjects(on), Do: []status.Do{save}}
	}
	c["maintenance rule/save_when"] = saveWhen("turn ends", "13", "failure", ask(status.TurnEnd, status.AskSave{DC: 13}), status.Failed, status.ReasonSaveFailed)
	c["save when/on=turn ends"] = c["maintenance rule/save_when"]
	c["save when/on=damaged"] = saveWhen("damaged", "12", "success", ask(status.Hurt, status.AskSave{DC: 12}), status.Passed, status.ReasonSaved)
	c["save when/dc=half the damage"] = saveWhen("damaged", `"half the damage"`, "failure",
		ask(status.Hurt, status.AskSave{DC: 10, DCFrom: status.NumberDamage, DCHalf: true}), status.Failed, status.ReasonSaveFailed)
	c["save when/ends_on=success"] = c["save when/on=damaged"]
	c["save when/ends_on=failure"] = c["maintenance rule/save_when"]
	given := func(act string, want ...status.Do) compileStatusWordCase {
		return compileStatusWordCase{doc: fmt.Sprintf(`{"name":"Worded","changes":[{"advantage":"checks"}],"when_given":[%s],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`, act),
			check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
				s.False(st.Fleeting)
				s.Equal(status.Effect{Name: "when_given", On: subjects(effects.Taken), Do: want}, s.effectNamed(st, "when_given"))
			}}
	}
	c["when given/heal"] = given(`{"heal":2}`, status.Heal{Amount: 2})
	c["when given/heal_to=half"] = given(`{"heal_to":"half"}`, status.Heal{Ceiling: &status.Ceiling{Numerator: 1, Denominator: 2}})
	c["when given/words"] = given(`"fade_out",{"words":"You wake."},"fade_in"`, status.Show{Screen: status.ScreenFadeOut},
		status.Show{Screen: status.ScreenWords, Words: "You wake."}, status.Show{Screen: status.ScreenFadeIn})
	c["when given/rounds"] = given(`{"rounds":5}`, status.Pass{Rounds: 5})
	relocate := given(`"relocate"`, status.Relocate{To: "region-cells"})
	relocate.with = map[string]any{status.PlaceHole: "region-cells"}
	c["when given/relocate"] = relocate
	c["when given/fade_in"] = given(`"fade_out","fade_in"`, status.Show{Screen: status.ScreenFadeOut}, status.Show{Screen: status.ScreenFadeIn})
	c["when given/fade_out"] = c["when given/fade_in"]
	s.placeCases(c)
	return c
}

// placeDoc is a place's status with these occupants (none when empty)
// and obscures (none when empty).
func placeDoc(occupants, obscures string) string {
	doc := `{"name":"Worded","maintenance":[{"ends_on":"doused"}]`
	if occupants != "" {
		doc += `,"occupants":` + occupants
	}
	if obscures != "" {
		doc += `,"obscures":` + obscures
	}
	return doc + "}"
}

// placeCases is a case for every word of a place's status: obscures and
// occupants with what it holds, compiled to the place's effects and its
// marker (authored-touched).
func (s *CompileStatusWordsSuite) placeCases(c map[string]compileStatusWordCase) {
	c["status/obscures=heavy"] = compileStatusWordCase{doc: placeDoc("", `"heavy"`),
		check: func(st, _ status.Status, out *status.CompileStatusOutput) {
			s.Equal(status.Effect{Name: "obscures", On: subjects(status.Sight), Do: []status.Do{status.Obscures{Veil: status.VeilHeavy}}},
				s.effectNamed(st, "obscures"))
			s.Equal(effects.Ignore, st.Again, "a place's status that does not say is refused a second giving")
			s.Len(out.Statuses, 1, "obscures writes no marker")
		}}
	c["status/obscures=light"] = compileStatusWordCase{doc: placeDoc("", `"light"`),
		check: func(st, _ status.Status, out *status.CompileStatusOutput) {
			s.Equal(status.Effect{Name: "obscures", On: subjects(status.Sight), Do: []status.Do{status.Obscures{Veil: status.VeilLight}}},
				s.effectNamed(st, "obscures"))
			s.Len(out.Statuses, 1, "obscures writes no marker")
		}}
	marker := func(want ...status.Effect) func(st, _ status.Status, out *status.CompileStatusOutput) {
		return func(st, _ status.Status, out *status.CompileStatusOutput) {
			s.Contains(out.Statuses, "authored"+status.TouchedSuffix)
			touched := decoded(s.T(), string(out.Statuses["authored"+status.TouchedSuffix]))
			s.Equal(effects.Ignore, touched.Again)
			s.Equal("Worded", touched.Title)
			for _, w := range want {
				s.Equal(w, s.effectNamed(touched, w.Name))
			}
		}
	}
	burn := status.DealDamage{Dice: "2d6", Type: status.Fire, To: "holder"}
	plain := `{"on":["entered"],"damage":{"dice":"2d6","type":"fire"}}`
	saved := `{"on":["entered"],"damage":{"dice":"2d6","type":"fire"},"save":{"ability":"dexterity","dc":13,"success":%q}}`
	apply := []status.Do{status.Apply{Status: "authored" + status.TouchedSuffix, To: status.PartOccupant}}
	c["status/occupants"] = compileStatusWordCase{doc: placeDoc(plain, ""),
		check: marker(status.Effect{Name: "hurts", On: subjects(effects.Taken), Do: []status.Do{burn}})}
	c["occupants/on=entered"] = compileStatusWordCase{doc: placeDoc(plain, ""),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
			s.Equal(status.Effect{Name: "touches on entered", On: subjects(status.Entered), Do: apply}, s.effectNamed(st, "touches on entered"))
		}}
	c["occupants/on=turn starts"] = compileStatusWordCase{doc: placeDoc(`{"on":["turn starts"],"damage":{"dice":"2d6","type":"fire"}}`, ""),
		check: func(st, _ status.Status, _ *status.CompileStatusOutput) {
			s.Equal(status.Effect{Name: "touches on occupant_turn_start", On: subjects(status.OccupantTurnStart, status.OccupantRound), Do: apply},
				s.effectNamed(st, "touches on occupant_turn_start"), "a turn's start in a fight, each world round outside one")
		}}
	c["occupants/damage"] = c["status/occupants"]
	c["occupant damage/dice"] = c["status/occupants"]
	for _, w := range status.AllWords(nil).Words {
		if w.Place != status.PlaceOccupantDamage || w.Word != "type" {
			continue
		}
		for _, v := range w.Values {
			c["occupant damage/type="+v.Word] = compileStatusWordCase{doc: placeDoc(fmt.Sprintf(`{"on":["entered"],"damage":{"dice":"1d4","type":%q}}`, v.Word), ""),
				check: marker(status.Effect{Name: "hurts", On: subjects(effects.Taken),
					Do: []status.Do{status.DealDamage{Dice: "1d4", Type: effects.Value(v.Word), To: "holder"}}})}
		}
	}
	half := burn
	half.Half = true
	asks := func(ability effects.Value) status.Effect {
		return status.Effect{Name: "asks", On: subjects(effects.Taken), Do: []status.Do{status.AskSave{To: "holder", Ability: ability, DC: 13, For: "authored"}}}
	}
	hurts := status.Effect{Name: "hurts", On: subjects(status.SaveResult), When: []effects.When{{status.FacetFor: {"authored"}, status.FacetSave: {status.Failed}}},
		Do: []status.Do{burn}}
	c["occupants/save"] = compileStatusWordCase{doc: placeDoc(fmt.Sprintf(saved, "half"), ""),
		check: marker(asks("dex"), hurts, status.Effect{Name: "hurts half", On: subjects(status.SaveResult),
			When: []effects.When{{status.FacetFor: {"authored"}, status.FacetSave: {status.Passed}}}, Do: []status.Do{half}})}
	c["occupant save/success=half"] = c["occupants/save"]
	c["occupant save/dc"] = c["occupants/save"]
	c["occupant save/success=nothing"] = compileStatusWordCase{doc: placeDoc(fmt.Sprintf(saved, "nothing"), ""),
		check: func(st, keeper status.Status, out *status.CompileStatusOutput) {
			marker(asks("dex"), hurts)(st, keeper, out)
			touched := decoded(s.T(), string(out.Statuses["authored"+status.TouchedSuffix]))
			for _, e := range touched.Effects {
				s.NotEqual("hurts half", e.Name, "a success takes nothing")
			}
		}}
	for word, ability := range compileStatusAbilities {
		c["occupant save/ability="+word] = compileStatusWordCase{
			doc:   placeDoc(fmt.Sprintf(`{"on":["entered"],"damage":{"dice":"2d6","type":"fire"},"save":{"ability":%q,"dc":13,"success":"half"}}`, word), ""),
			check: marker(asks(ability))}
	}
}

// concentrates is the check that a status kept by concentration gives the
// concentrating status, saving with ability, under its giving's link (the
// hole "$link" filled with the giving's link, giving#1).
func (s *CompileStatusWordsSuite) concentrates(ability effects.Value) func(st, _ status.Status, out *status.CompileStatusOutput) {
	return func(st, _ status.Status, out *status.CompileStatusOutput) {
		s.Equal(status.Effect{Name: "concentration", On: subjects(effects.Taken), Do: []status.Do{status.Apply{Status: status.ConcentratingID,
			To: "holder", Link: "giving#1", With: map[string]any{status.LinkHole: "giving#1", status.AbilityHole: string(ability),
				status.ConcentratingSpellRef: status.RefOf("authored").String(), status.ConcentratingSpellName: "Worded"}}}},
			s.effectNamed(st, "concentration"))
		s.NotContains(out.Statuses, status.ConcentratingID, "the rulebook's concentrating, never the site's")
		g, err := status.RulebookGame().WithShapes(out.Statuses)
		s.Require().NoError(err)
		// The author's concentration says its own status: its ref and title.
		apply, ok := s.effectNamed(st, "concentration").Do[0].(status.Apply)
		s.Require().True(ok)
		focus := given(s.T(), g, status.ConcentratingID, apply.With)
		data, err := status.ToData(focus)
		s.Require().NoError(err)
		ref, name, ok := status.ConcentratingOn(data)
		s.True(ok)
		s.Equal("dnd5e:statuses:authored", ref)
		s.Equal("Worded", name)
		s.Equal(effects.Replace, focus.Again, "one concentration at a time")
		s.Equal([]status.Do{status.AskSave{To: "holder", Ability: ability, DC: 10, DCFrom: status.NumberDamage, DCHalf: true, For: status.ForConcentration}},
			s.effectNamed(focus, "hit").Do)
	}
}

// mustField is the field called name of the JSON object text.
func mustField(r *require.Assertions, text []byte, name string) json.RawMessage {
	var fields map[string]json.RawMessage
	r.NoError(json.Unmarshal(text, &fields))
	r.Contains(fields, name)
	return fields[name]
}
