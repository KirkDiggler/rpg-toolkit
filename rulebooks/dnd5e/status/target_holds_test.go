// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TargetHoldsSuite holds the one check of a target's statuses
// (rpg-project#2066): a when asks whether the target holds any status by
// its id ([status.TargetHolds]), the game collects every id its statuses
// ask ([status.Game.AsksHolding]), and an event's facts say yes or no for
// each ([status.TargetHoldsFacts]); and the quiet status, which declares
// that no player is told of it ([status.ToldNever], [status.Game.Quiet]).
// Each door a world author writes through is the compile and the load
// check ([status.CompileStatus], [status.CheckAuthored]).
type TargetHoldsSuite struct {
	suite.Suite
}

func TestTargetHoldsSuite(t *testing.T) { suite.Run(t, new(TargetHoldsSuite)) }

const (
	// opportunistDoc asks whether the target is poisoned, as an author
	// writes it.
	opportunistDoc = `{"name":"Opportunist","changes":[{"advantage":"attacks","when":{"target_holds":"poisoned"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	// huntedDoc is a mark no player is told of.
	huntedDoc = `{"name":"Hunted","told":"never","maintenance":[{"ends_on":"rest"}]}`
	// huntingDoc asks whether the target holds hunted, another world
	// status.
	huntingDoc = `{"name":"Hunting","changes":[{"damage":2,"when":{"target_holds":"hunted"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
)

// world is a game of the rulebook and words, a world's list.
func (s *TargetHoldsSuite) world(words map[string]string) *status.Game {
	list := map[string]json.RawMessage{}
	for id, doc := range words {
		list[id] = json.RawMessage(doc)
	}
	g, err := status.RulebookGame().WithWorld(list)
	s.Require().NoError(err)
	return g
}

// authored is the load check of words as a site writes them.
func (s *TargetHoldsSuite) authored(words map[string]string) []error {
	var blocks []status.Authored
	for id, doc := range words {
		blocks = append(blocks, status.Authored{ID: id, Status: json.RawMessage(doc), At: "site." + id})
	}
	return status.CheckAuthored(nil, blocks)
}

// Catches a world author unable to ask about a target's status, or the ask
// answered "depends" when the target holds nothing: target_holds: poisoned
// compiles to the facet [status.TargetHolds] of poisoned, Yes; it loads;
// the game lists poisoned as asked; and the facts of a target holding it,
// and of one holding nothing, are a yes and a real no.
func (s *TargetHoldsSuite) TestAnAuthoredStatusAsksWhetherTheTargetIsPoisoned() {
	out, err := status.CompileStatus(&status.CompileInput{ID: "opportunist", Status: json.RawMessage(opportunistDoc)})
	s.Require().NoError(err)
	st, err := status.Decode("opportunist", out.Status)
	s.Require().NoError(err)
	s.Require().Len(st.Effects, 1)
	s.Equal([]effects.When{{status.TargetHolds("poisoned"): {status.Yes}}}, st.Effects[0].When)
	s.Empty(s.authored(map[string]string{"opportunist": opportunistDoc}))

	g := s.world(map[string]string{"opportunist": opportunistDoc})
	s.Contains(g.AsksHolding(), "poisoned")
	held := status.Held{given(s.T(), g, "opportunist", nil)}
	poisoned := status.Held{given(s.T(), g, "poisoned", map[string]any{status.GiverHole: "someone"})}

	yes := held.Ask(event(status.Attack, status.TargetHoldsFacts(g.AsksHolding(), poisoned)))
	s.Require().Len(yes, 1)
	s.Equal(effects.Applies, yes[0].State)
	no := held.Ask(event(status.Attack, status.TargetHoldsFacts(g.AsksHolding(), nil)))
	s.Require().Len(no, 1)
	s.Equal(effects.DoesNotApply, no[0].State, "a target holding nothing is a real no, never depends")
}

// Catches an asked id left out of the facts, or answered wrong: every asked
// id is a yes when the target holds a copy of it and a no otherwise, so the
// held list, which is complete, is the whole answer.
func (s *TargetHoldsSuite) TestTheFactsAreAYesOrANoForEveryAskedID() {
	held := status.Held{{Name: "poisoned"}, {Name: "yet_to_act"}}
	s.Equal(effects.Facts{
		status.TargetHolds("poisoned"):   status.Yes,
		status.TargetHolds("prone"):      status.No,
		status.TargetHolds("yet_to_act"): status.Yes,
	}, status.TargetHoldsFacts([]string{"poisoned", "prone", "yet_to_act"}, held))
	s.Empty(status.TargetHoldsFacts(nil, held), "nothing asked, nothing said")
	id, ok := status.HoldsAsked(status.TargetHolds("poisoned"))
	s.True(ok)
	s.Equal("poisoned", id)
	for _, facet := range []effects.Facet{status.FacetTargetHurt, "target_holds", "target_holds:"} {
		_, ok := status.HoldsAsked(facet)
		s.False(ok, facet)
	}
}

// Catches a world author unable to write a status no player is told of, or
// one that is told anyway: told: never compiles to the declaration; the
// game reads it ([status.Game.Quiet]); no sheet lists it and no row says it.
// Another world status may ask whether the target holds it, and that loads.
func (s *TargetHoldsSuite) TestAnAuthoredQuietStatusIsNeverListedAndMayBeAsked() {
	words := map[string]string{"hunted": huntedDoc, "hunting": huntingDoc}
	s.Empty(s.authored(words))
	g := s.world(words)
	s.True(g.Quiet("hunted"))
	s.False(g.Quiet("hunting"))
	s.Equal([]string{"hunted"}, g.AsksHolding())

	hunted := status.Held{given(s.T(), g, "hunted", nil)}
	s.Empty(g.View(hunted))
	s.Empty(g.Rows(&status.RowsInput{Who: "deer", Held: hunted, Asked: []effects.Subject{status.Attacked},
		Gone: []effects.Gone{{Status: "hunted", Why: status.ReasonRested}}}), "not even its ending")
	told := status.Held{given(s.T(), g, "hunting", nil)}
	s.NotEmpty(g.Rows(&status.RowsInput{Who: "wolf", Held: told, Gone: []effects.Gone{{Status: "hunting", Why: status.ReasonRested}}}),
		"a status a player is told of has its ending's row")

	hunter := status.Held{given(s.T(), g, "hunting", nil)}
	amount := bonusAmount(asked(hunter, event(status.Damage, status.TargetHoldsFacts(g.AsksHolding(), hunted))))
	s.Equal(2, amount, "the hunter asks the deer's quiet mark by its id")
	amount = bonusAmount(asked(hunter, event(status.Damage, status.TargetHoldsFacts(g.AsksHolding(), nil))))
	s.Zero(amount)
}

// Catches a quiet status that changes a roll or a sheet: what it answered
// would have no row to say why, so the compiler refuses told: never beside
// changes, and a status shape declaring it with an answer is refused as it
// is read.
func (s *TargetHoldsSuite) TestAQuietStatusThatWouldAnswerIsRefused() {
	_, err := status.CompileStatus(&status.CompileInput{ID: "lurking", Status: json.RawMessage(
		`{"name":"Lurking","told":"never","changes":[{"advantage":"attacks"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Contains(err.Error(), "told: never: a status no player is told of answers nothing")
	_, err = status.CompileStatus(&status.CompileInput{ID: "lurking", Status: json.RawMessage(`{"name":"Lurking","told":"always","maintenance":[{"ends_on":"rest"}]}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	_, err = status.Decode("lurking", []byte(`{"told":"sometimes","again":"ignore"}`))
	s.Require().Error(err)
	s.Contains(err.Error(), `told cannot be "sometimes"`)
}

// Catches the stall: a status asking about a status no one defines would
// load, and its when would ask a fact no event can answer yes to. It is
// refused where the whole list is read (the load: [status.CheckAuthored],
// [status.CheckWorld], [status.Game.Check]), never at the strike. The
// compile alone does not refuse it: a status may ask about a world status
// the rulebook does not have, and the compile reads against the rulebook.
func (s *TargetHoldsSuite) TestAskingAStatusNoOneDefinesIsRefusedAtLoad() {
	typo := `{"name":"Opportunist","changes":[{"advantage":"attacks","when":{"target_holds":"poisond"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	_, err := status.CompileStatus(&status.CompileInput{ID: "opportunist", Status: json.RawMessage(typo)})
	s.Require().NoError(err, "the compile reads against the rulebook alone")

	problems := s.authored(map[string]string{"opportunist": typo})
	s.Require().Len(problems, 1)
	s.Contains(problems[0].Error(), `site.opportunist: opportunist: asks whether the target holds "poisond", which the game does not have`)

	list := map[string]json.RawMessage{"opportunist": json.RawMessage(typo)}
	problems = status.CheckWorld(list, "opportunist")
	s.Require().Len(problems, 1)
	s.Contains(problems[0].Error(), `asks whether the target holds "poisond"`)

	reader := status.Status{Name: "reader", Again: effects.Ignore, Effects: []status.Effect{{
		On: []effects.Subject{status.Attack}, When: []effects.When{{status.TargetHolds("nobody_defines"): {status.Yes}}},
		Do: []status.Do{status.Mode{Toward: status.ModeAdvantage}},
	}}}
	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{reader}})
	s.Require().NoError(err)
	problems = g.Check()
	s.Require().Len(problems, 1)
	s.Contains(problems[0].Error(), `reader: asks whether the target holds "nobody_defines", which the game does not have`)

	_, err = status.CompileStatus(&status.CompileInput{ID: "opportunist", Status: json.RawMessage(
		`{"name":"Opportunist","changes":[{"advantage":"attacks","when":{"target_holds":"$id"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus, "an asked id is never a hole")
}

// Catches the other stall: a when asking target_holds on an event that has
// no target would depend every time it is asked. It is refused as the
// status is read, on an effect and on an ending, naming the events that
// carry it; on each of those it reads.
func (s *TargetHoldsSuite) TestAskingOnAnEventWithNoTargetIsRefusedAsItIsRead() {
	for _, on := range []string{"save", "can", "turn_start", "check"} {
		_, err := status.Decode("asker", []byte(`{"again":"ignore","effects":[{"on":["`+on+`"],"when":[{"target_holds:poisoned":["yes"]}],"do":[{"kind":"mode","toward":"advantage"}]}]}`))
		s.Require().Error(err, on)
		s.Contains(err.Error(), `asks whether the target holds "poisoned" on "`+on+`", which has no target to ask`)
	}
	_, err := status.Decode("asker", []byte(`{"again":"ignore","ends":[{"on":["turn_start"],"when":[{"target_holds:poisoned":["yes"]}]}]}`))
	s.Require().Error(err)
	s.Contains(err.Error(), "ending 0 asks whether the target holds")
	for _, on := range []string{"attack", "declares_attack", "attacked", "attack_proceeds", "hit", "other_attacked", "damage", "damaged", "hurt", "dropped_to_zero"} {
		_, err := status.Decode("asker", []byte(`{"again":"ignore","effects":[{"on":["`+on+`"],"when":[{"target_holds:poisoned":["yes"]}],"do":[{"kind":"drain","amount":0}]}]}`))
		if err != nil {
			s.NotContains(err.Error(), "has no target to ask", on)
		}
	}
	_, err = status.Decode("asker", []byte(`{"again":"ignore","effects":[{"on":["attack"],"when":[{"target_holds:poisoned":["maybe"]}],"do":[{"kind":"mode","toward":"advantage"}]}]}`))
	s.Require().Error(err)
	s.Contains(err.Error(), `"target_holds:poisoned" cannot be "maybe"`)
}

// Catches the leak: a row's words naming a status of the target the
// attacker's sheet would not show. Today a sheet shows every status but a
// quiet one to every reader, so the words name a rulebook status that is
// not quiet (poisoned), and say a quiet one (yet_to_act, or the world's
// hunted said with the world's game) as something not shown; said with no
// world, a world status is a status of the target's, unnamed.
func (s *TargetHoldsSuite) TestTheWordsNameOnlyAStatusTheSheetWouldShow() {
	words := func(state effects.State, id string, got effects.Value) string {
		return status.WhyInWords(status.Answer{State: state, Why: "leaf words", Facet: status.TargetHolds(id), Got: got}, "")
	}
	s.Equal("Depends on whether the target is under Poisoned", words(effects.Depends, "poisoned", ""))
	s.Equal("The target is not under Poisoned", words(effects.DoesNotApply, "poisoned", status.No))
	met := status.WhyInWords(status.Answer{State: effects.Applies, Met: effects.Facts{status.TargetHolds("poisoned"): status.Yes}}, "")
	s.Equal("The target is under Poisoned", met)
	s.Equal("Something about the target you are not shown is not so", words(effects.DoesNotApply, "yet_to_act", status.No))
	s.Equal("Depends on something about the target you are not shown", words(effects.Depends, "yet_to_act", ""))
	met = status.WhyInWords(status.Answer{State: effects.Applies, Met: effects.Facts{status.TargetHolds("yet_to_act"): status.Yes}}, "")
	s.Equal("Something about the target you are not shown is so", met)
	s.NotContains(met, "Yet to Act")

	g := s.world(map[string]string{"hunted": huntedDoc})
	met = g.WhyInWords(status.Answer{State: effects.Applies, Met: effects.Facts{status.TargetHolds("hunted"): status.Yes}}, "")
	s.Equal("Something about the target you are not shown is so", met, "the world's quiet mark, said with the world's game")
	s.NotContains(met, "Hunted")
	plain := status.WhyInWords(status.Answer{State: effects.Applies, Met: effects.Facts{status.TargetHolds("hunted"): status.Yes}}, "")
	s.Equal("The target holds a status this asks about", plain, "said with no world, the mark is unnamed")
}

// Catches one place deciding quietness by an id's shape again: the
// compiler's records declare told: never, and the game reads the
// declaration; a record whose world entry has left the list is quiet by
// its reserved name, which only the compiler writes; any other id the game
// does not have is told, as gone.
func (s *TargetHoldsSuite) TestTheRecordsDeclareTheyAreNeverTold() {
	out, err := status.CompileStatus(&status.CompileInput{ID: "tune", Status: json.RawMessage(musicDoc)})
	s.Require().NoError(err)
	for id, text := range out.Statuses {
		var fields map[string]json.RawMessage
		s.Require().NoError(json.Unmarshal(text, &fields))
		if id == "tune" {
			s.NotContains(fields, "told", "the status itself is told")
			continue
		}
		s.JSONEq(`"never"`, string(fields["told"]), id)
	}
	s.True(status.RulebookGame().Quiet("tune-kept"), "a record whose entry is gone")
	s.True(status.RulebookGame().Quiet("group-music"))
	s.True(status.RulebookGame().Quiet("burning-floor" + status.TouchedSuffix))
	s.False(status.RulebookGame().Quiet("tune"), "gone, and told as gone")
	s.False(status.RulebookGame().Quiet("poisoned"))
}

// secretBrandDoc is a quiet mark a second giving is refused for.
const secretBrandDoc = `{"name":"Secret Brand","told":"never","maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// Catches a refused second giving telling a quiet status by name: the
// refusal still happens (the door must not take a price for a giving the
// holder would ignore), and its words are [status.QuietRefusalWords],
// which name nothing; a host or a log tells a quiet refusal apart by those
// words. when_refused beside told: never is refused at load, so an author
// cannot write words that tell it.
func (s *TargetHoldsSuite) TestARefusalOfAQuietStatusNamesNothing() {
	words, refused, err := status.RulebookGame().RefusesGiving([]status.Data{{ID: "yet_to_act"}}, "yet_to_act")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal(status.QuietRefusalWords, words)
	s.NotContains(words, "Yet to Act")

	g := s.world(map[string]string{"secret_brand": secretBrandDoc})
	words, refused, err = g.RefusesGiving([]status.Data{{ID: "secret_brand"}}, "secret_brand")
	s.Require().NoError(err)
	s.True(refused)
	s.Equal(status.QuietRefusalWords, words)

	warded, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{"warded": json.RawMessage(
		`{"told":"never","again":"ignore","effects":[{"on":["given"],"when":[{"status":["poisoned"]}],"do":[{"kind":"cancel"}]}]}`)})
	s.Require().NoError(err)
	words, refused, err = warded.RefusesGiving([]status.Data{{ID: "warded"}}, "poisoned")
	s.Require().NoError(err)
	s.True(refused, "a quiet status still stops a giving")
	s.Equal(status.QuietRefusalWords, words, "and the words name nothing")

	words, refused, err = g.RefusesGiving([]status.Data{{ID: "dodging"}}, "dodging")
	s.Require().NoError(err)
	if refused {
		s.NotEqual(status.QuietRefusalWords, words, "a status a player is told of is refused in its own words")
	}

	_, err = status.CompileStatus(&status.CompileInput{ID: "secret_brand", Status: json.RawMessage(
		`{"name":"Secret Brand","told":"never","maintenance":[{"ends_on":"rest"}],"again":"refused","when_refused":"It is already marked."}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Contains(err.Error(), "when_refused")
	_, err = status.Decode("secret_brand", []byte(`{"told":"never","again":"ignore","refused":"It is already marked."}`))
	s.Require().Error(err)
	s.Contains(err.Error(), "a status told \"never\" has no refused words")
}

// Catches a quiet status reaching a player through any other word door:
// its ending is not worded (a host asks [status.Game.Quiet] first), a
// status a quiet giving ended says the reason's line and not its name, a
// giver is not told what it gives, the rulebook's names leave it out, it
// asks no player a choice, and an author's quiet mark asks no save.
func (s *TargetHoldsSuite) TestNoOtherWordDoorNamesAQuietStatus() {
	g := s.world(map[string]string{"secret_brand": secretBrandDoc,
		"branded_off": `{"name":"Unbranded","changes":[{"advantage":"checks"}],"maintenance":[{"ends_when_given":"secret_brand"}],"again":"refused"}`})
	for _, id := range []string{"yet_to_act", "secret_brand"} {
		_, err := g.EndedWords(&status.EndedWordsInput{Status: id, Why: status.ReasonRested})
		s.Require().ErrorIs(err, status.ErrQuiet, id)
		_, err = g.SayGiven(id)
		s.Require().ErrorIs(err, status.ErrQuiet, id)
	}
	ended, err := g.EndedWords(&status.EndedWordsInput{Status: "branded_off", Why: status.ReasonGiven, GivenBy: "secret_brand"})
	s.Require().NoError(err)
	s.Equal("something given to its holder ended it", ended.Words)
	s.NotContains(ended.Words, "Secret Brand")
	s.NotContains(status.StatusNames(), "yet_to_act")
	s.Contains(status.StatusNames(), "poisoned")

	_, err = status.Decode("asker", []byte(`{"told":"never","again":"ignore","effects":[{"on":["turn_start"],"do":[{"kind":"offer","label":"Go","says":"go"}]}]}`))
	s.Require().Error(err)
	s.Contains(err.Error(), "asks its holder")
	_, err = status.CompileStatus(&status.CompileInput{ID: "secret_brand", Status: json.RawMessage(
		`{"name":"Secret Brand","told":"never","maintenance":[{"save_when":{"on":"turn ends","ability":"wisdom","dc":12,"ends_on":"success"}}]}`)})
	s.Require().ErrorIs(err, status.ErrBadStatus)
	s.Contains(err.Error(), "save_when")
}

// Catches the false sentence: a world status that is not quiet is listed on
// its holder's sheet by name, so words said with the world's game name it
// too ([status.Game.WhyInWords]; a moment's rows are said so). Words said
// with no game ([status.WhyInWords], the rulebook's) cannot know a world
// status: they say it as a status of the target's, which is true either
// way, and never "not shown".
func (s *TargetHoldsSuite) TestWordsSaidWithTheWorldNameAWorldStatusTheSheetShows() {
	blessed := `{"name":"Blessed by the King","maintenance":[{"ends_on":"rest"}]}`
	courtier := `{"name":"Courtier","changes":[{"damage":1,"when":{"target_holds":"blessed_by_the_king"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	g := s.world(map[string]string{"blessed_by_the_king": blessed, "courtier": courtier, "secret_brand": secretBrandDoc})
	met := status.Answer{State: effects.Applies, Met: effects.Facts{status.TargetHolds("blessed_by_the_king"): status.Yes}}
	s.Equal("The target is under Blessed by the King", g.WhyInWords(met, ""))
	quiet := status.Answer{State: effects.Applies, Met: effects.Facts{status.TargetHolds("secret_brand"): status.Yes}}
	s.Equal("Something about the target you are not shown is so", g.WhyInWords(quiet, ""))
	plain := status.WhyInWords(met, "")
	s.NotContains(plain, "not shown")
	s.Equal("The target holds a status this asks about", plain)

	held := status.Held{given(s.T(), g, "courtier", nil)}
	rows := g.Rows(&status.RowsInput{Who: "courtier-1", Held: held, Asked: []effects.Subject{status.Damage},
		Answers: held.Ask(event(status.Damage, status.TargetHoldsFacts(g.AsksHolding(), status.Held{given(s.T(), g, "blessed_by_the_king", nil)})))})
	s.Require().NotEmpty(rows)
	s.Equal("The target is under Blessed by the King", rows[0].Why)
}

// Catches a world game's own check passing a world status that asks an id
// the game lacks: every door that checks a game reads the world's asks,
// [status.Game.Check] of a world game as [status.CheckWorld] does.
func (s *TargetHoldsSuite) TestAWorldGamesOwnCheckRefusesAnAskNoStatusDefines() {
	typo := `{"name":"Opportunist","changes":[{"advantage":"attacks","when":{"target_holds":"poisond"}}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	g := s.world(map[string]string{"opportunist": typo})
	problems := g.Check()
	s.Require().NotEmpty(problems)
	s.Contains(errorsText(problems), `opportunist: asks whether the target holds "poisond", which the game does not have`)
	s.Empty(s.world(map[string]string{"opportunist": opportunistDoc}).Check())
}

// Catches a consumer asking the rulebook's game whether an authored mark is
// quiet: only the game with the world's list has the mark, so the
// rulebook's says it is not quiet (told, as gone). A host asks the world
// game.
func (s *TargetHoldsSuite) TestOnlyTheWorldGameKnowsAnAuthoredMarkIsQuiet() {
	s.False(status.RulebookGame().Quiet("hunted"), "the rulebook does not have the world's mark")
	s.True(s.world(map[string]string{"hunted": huntedDoc}).Quiet("hunted"))
}

// errorsText is every problem's words, one per line.
func errorsText(problems []error) string {
	var out string
	for _, p := range problems {
		out += p.Error() + "\n"
	}
	return out
}

// brokenHuntedDoc is hunted as an owner left it mid-edit: on the list, and
// it does not compile.
const brokenHuntedDoc = `{"name":"Hunted","told":"sometimes","maintenance":[{"ends_on":"rest"}]}`

// Catches a quiet world mark shown on its holder's sheet by its title once
// its entry leaves the world's list or stops compiling (a world owner
// editing the list mid-campaign): the held copy carries its own quietness
// as it carries its title, saved with it ([status.ToData]) and read back
// by an inert load, so every door that tells of a held copy
// ([status.Game.View], [status.Game.Rows], [status.Game.EndedWords] by
// [status.TellingOf]) asks the copy when its entry cannot.
func (s *TargetHoldsSuite) TestAQuietCopyStaysQuietWhenItsEntryIsGoneOrBroken() {
	saved, err := status.ToData(given(s.T(), s.world(map[string]string{"hunted": huntedDoc}), "hunted", nil))
	s.Require().NoError(err)
	text, err := json.Marshal(saved)
	s.Require().NoError(err)
	var read status.Data
	s.Require().NoError(json.Unmarshal(text, &read))

	for _, later := range []struct {
		name string
		game *status.Game
		why  status.InertReason
	}{
		{"gone from the list", s.world(map[string]string{"hunting": huntingDoc}), status.InertGone},
		{"broken on the list", s.world(map[string]string{"hunted": brokenHuntedDoc}), status.InertBroken},
	} {
		out, err := later.game.Load(&status.LoadInput{Saved: read})
		s.Require().NoError(err, later.name)
		why, inert := status.InertOf(out.Status)
		s.Require().True(inert, later.name)
		s.Equal(later.why, why, later.name)
		held := status.Held{out.Status}
		s.Equal([]status.InertStatus{{ID: "hunted", Why: later.why, Told: status.ToldNever}}, status.Inert(held), later.name)
		s.True(later.game.QuietHeld(out.Status), later.name)
		s.Empty(later.game.View(held), later.name)
		s.Empty(later.game.Rows(&status.RowsInput{Who: "deer", Held: held,
			Gone: []effects.Gone{{Status: "hunted", Why: status.ReasonRested}}}), later.name+": not even its ending")
		_, err = later.game.EndedWords(&status.EndedWordsInput{Status: "hunted", Why: status.ReasonRested,
			Inert: why, Told: status.TellingOf(out.Status)})
		s.ErrorIs(err, status.ErrQuiet, later.name)

		again, err := status.ToData(out.Status)
		s.Require().NoError(err, later.name)
		reloaded, err := later.game.Load(&status.LoadInput{Saved: again})
		s.Require().NoError(err, later.name)
		s.Empty(later.game.View(status.Held{reloaded.Status}), later.name+": saved again inert, still quiet")
	}

	// Its entry back on the list and told now: the live entry decides, as
	// its title is read live; the saved quietness is not carried over it.
	told := s.world(map[string]string{"hunted": `{"name":"Hunted","maintenance":[{"ends_on":"rest"}]}`})
	out, err := told.Load(&status.LoadInput{Saved: read})
	s.Require().NoError(err)
	s.Empty(status.TellingOf(out.Status))
	s.Equal([]string{"Hunted"}, viewTitles(told.View(status.Held{out.Status})))

	// Its entry on the list and compiling, but no longer fitting the copy
	// (changed): the live entry decides, quiet or told, whatever the copy
	// carries.
	changed := status.Data{ID: "hunted", Title: "Hunted", Have: map[string]int{"uses": 1}, Marks: read.Marks}
	shown, err := told.Load(&status.LoadInput{Saved: changed})
	s.Require().NoError(err)
	s.Equal([]status.InertStatus{{ID: "hunted", Why: status.InertChanged, Told: status.ToldNever}}, status.Inert(status.Held{shown.Status}))
	s.Equal([]string{"Hunted"}, viewTitles(told.View(status.Held{shown.Status})), "told now: shown")
	quietNow := s.world(map[string]string{"hunted": huntedDoc})
	still, err := quietNow.Load(&status.LoadInput{Saved: status.Data{ID: "hunted", Title: "Hunted", Have: map[string]int{"uses": 1}}})
	s.Require().NoError(err)
	s.Empty(quietNow.View(status.Held{still.Status}), "quiet now: hidden, though the copy says nothing")
	_, err = quietNow.EndedWords(&status.EndedWordsInput{Status: "hunted", Why: status.ReasonRested, Inert: status.InertChanged})
	s.ErrorIs(err, status.ErrQuiet)

	// An ending of a gone record's copy that says nothing of its telling
	// is still quiet by the record's reserved name; a telling that is no
	// telling is refused.
	_, err = told.EndedWords(&status.EndedWordsInput{Status: "prayer-kept", Why: status.ReasonRested, Inert: status.InertGone})
	s.ErrorIs(err, status.ErrQuiet)
	_, err = told.EndedWords(&status.EndedWordsInput{Status: "hunted", Why: status.ReasonRested, Inert: status.InertGone, Told: "sometimes"})
	s.Require().Error(err)
	s.Contains(err.Error(), `told cannot be "sometimes"`)

	gone := s.world(map[string]string{"hunting": huntingDoc})
	// A record's copy saved before copies carried their quietness is
	// still quiet when its entry is gone: no author may take its name.
	record, err := gone.Load(&status.LoadInput{Saved: status.Data{ID: "prayer-kept"}})
	s.Require().NoError(err)
	s.True(gone.QuietHeld(record.Status))
	s.Empty(gone.View(status.Held{record.Status}))

	// A copy saved before copies carried their quietness says nothing of
	// it: it loads, and is told, as gone.
	old, err := gone.Load(&status.LoadInput{Saved: status.Data{ID: "hunted", Title: "Hunted"}})
	s.Require().NoError(err)
	s.False(gone.QuietHeld(old.Status))
	s.Equal([]string{"Hunted"}, viewTitles(gone.View(status.Held{old.Status})))
}

// Catches a quiet status that shows something: a show step puts words or
// a screen act before its holder, or a sight before whoever draws the
// scene, which tells of it. Decode refuses every show on a status told
// never; the compiler reaches the same refusal for when_given words.
func (s *TargetHoldsSuite) TestAQuietStatusShowsNothing() {
	for name, show := range map[string]string{
		"words":  `{"kind":"show","screen":"words","words":"You feel watched."}`,
		"screen": `{"kind":"show","screen":"fade_out"}`,
		"what":   `{"kind":"show","what":"a glint"}`,
	} {
		_, err := status.Decode("watched", []byte(`{"told":"never","again":"ignore","effects":[{"on":["given"],"do":[`+show+`]}]}`))
		s.Require().Error(err, name)
		s.Contains(err.Error(), "shows nothing", name)
	}
	_, err := status.Decode("watched", []byte(`{"again":"ignore","effects":[{"on":["given"],"do":[{"kind":"show","screen":"words","words":"You feel watched."}]}]}`))
	s.NoError(err, "a status a player is told of may show")
}

// Catches a world game's check passing an entry that does not compile:
// [status.Game.Check] of a world game reports it, by its id.
func (s *TargetHoldsSuite) TestAWorldGamesOwnCheckReportsAnEntryThatDoesNotCompile() {
	problems := s.world(map[string]string{"hunted": brokenHuntedDoc}).Check()
	s.Require().NotEmpty(problems)
	s.Contains(errorsText(problems), "hunted")
	s.Contains(errorsText(problems), "sometimes")
}

// Catches an ending's row worded without the game: a world status an
// ending asks about is named on that row as on any other
// ([status.Game.Rows] says both through [status.Game.WhyInWords]).
func (s *TargetHoldsSuite) TestAnEndingRowNamesAWorldStatusTheSheetShows() {
	blessed := `{"name":"Blessed by the King","maintenance":[{"ends_on":"rest"}]}`
	courtier := `{"name":"Courtier","maintenance":[{"ends_on":"rest"}],"again":"refused"}`
	g := s.world(map[string]string{"blessed_by_the_king": blessed, "courtier": courtier})
	held := status.Held{given(s.T(), g, "courtier", nil)}
	rows := g.Rows(&status.RowsInput{Who: "courtier-1", Held: held, Asked: []effects.Subject{status.Damage},
		Answers: []status.Answer{{Status: "courtier", Ending: true, State: effects.Depends, Facet: status.TargetHolds("blessed_by_the_king")}}})
	s.Require().NotEmpty(rows)
	s.Equal("Depends on whether the target is under Blessed by the King", rows[0].Why)
}

// viewTitles is each row's title, in order.
func viewTitles(rows []status.StatusRow) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Title)
	}
	return out
}
