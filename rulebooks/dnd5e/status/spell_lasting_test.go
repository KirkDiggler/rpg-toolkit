// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// SpellLastingSuite is a cast's one duration: spell_lasting on the caster
// starts a count of rounds on the caster's clock (rounds, rpg-project#1932),
// and as it lapses or a rest comes it ends every status under the cast's
// link, the targets' included. A fight's end does not end it.
type SpellLastingSuite struct{ suite.Suite }

func TestSpellLastingSuite(t *testing.T) { suite.Run(t, new(SpellLastingSuite)) }

// give is id from the rulebook, given by cleric-1 under link with with.
func (s *SpellLastingSuite) give(id, link string, with map[string]any) status.Status {
	all := map[string]any{status.GiverHole: "cleric-1", status.LinkHole: link}
	for k, v := range with {
		all[k] = v
	}
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: id, With: all})
	s.Require().NoError(err, id)
	st := out.Status
	st.Link = link
	return st
}

// bless is the caster holding a bless under link (concentrating and
// spell_lasting for rounds) and three targets each holding blessed under
// that link.
func (s *SpellLastingSuite) bless(link string, rounds int) (status.Held, []status.Held) {
	caster := status.Held{}
	for _, st := range []status.Status{
		s.give(status.SpellLastingID, link, map[string]any{status.NumberRounds: rounds}),
		s.give(status.ConcentratingID, link, map[string]any{status.AbilityHole: "con", status.ConcentratingSpellRef: "dnd5e:spells:bless", status.ConcentratingSpellName: "Bless"}),
	} {
		var err error
		_, caster, _, err = caster.Take(st)
		s.Require().NoError(err)
	}
	targets := make([]status.Held, 3)
	for i := range targets {
		var err error
		_, targets[i], _, err = status.Held{}.Take(s.give("blessed", link, nil))
		s.Require().NoError(err)
	}
	return caster, targets
}

// endsLink is what an ending keeper says: end every status under link, on
// everyone, telling why.
func endsLink(link string, why effects.Value) status.End {
	return status.End{Link: link, To: "everyone", Why: why}
}

// carry is the courier carrying end, a step of a status that ended with
// the reason ended, to each holder: every status under its link leaves,
// with the reason the step gives ([status.End.Reason]).
func carry(holders []status.Held, end status.End, ended effects.Value) ([]status.Held, []effects.Gone) {
	var all []effects.Gone
	out := make([]status.Held, len(holders))
	for i, held := range holders {
		_, after, gone := held.Leave(func(st status.Status) bool { return st.Link == end.Link }, end.Reason(ended))
		out[i] = after
		all = append(all, gone...)
	}
	return out, all
}

// lapsed is the host telling the caster its count called name ran out.
func lapsed(name string) effects.Event {
	return event(status.Lapsed, facts{status.FacetCount: effects.Value(name), status.FacetHalved: status.No})
}

// Bless's lasting is armed as a count of its ten rounds on the caster, as
// it is taken, under the cast's link; the caster's turn ends count nothing
// of it, and only its own count's lapse is its duration.
func (s *SpellLastingSuite) TestBlessIsArmedAsRoundsOnTheCaster() {
	lasting := s.give(status.SpellLastingID, "bless#1", map[string]any{status.NumberRounds: 10})
	dos, caster, gone, err := status.Held{}.Take(lasting)
	s.Require().NoError(err)
	s.Empty(gone)
	filled, err := status.FillFor(lasting, dos, nil)
	s.Require().NoError(err)
	s.Equal([]status.Do{status.Count{Name: "lasting", Rounds: 10}}, filled, "ten rounds, nothing added for the casting turn")
	s.Equal("bless#1", caster[0].Link)
	for range 20 {
		_, caster, gone = caster.Hear(event(status.TurnEnd, nil))
		s.Empty(gone, "a turn end counts nothing")
	}
	_, caster, gone = caster.Hear(lapsed("rage"))
	s.Empty(gone, "another count's lapse")
	s.Len(caster, 1)
}

// Its count's lapse ends it expired, and every target's blessed goes with
// the link: nobody loses Bless without the others.
func (s *SpellLastingSuite) TestBlessLapsingEndsEveryTarget() {
	caster, targets := s.bless("bless#1", 10)
	dos, caster, gone := caster.Hear(lapsed("lasting"))
	s.Equal([]effects.Gone{{Status: status.SpellLastingID, Link: "bless#1", Why: status.ReasonExpired}}, gone)
	s.Contains(dos, endsLink("bless#1", status.WhyAsEnded))

	held, gone := carry(append([]status.Held{caster}, targets...), endsLink("bless#1", status.WhyAsEnded), status.ReasonExpired)
	s.Equal(effects.Gone{Status: status.ConcentratingID, Link: "bless#1", Why: status.ReasonExpired}, gone[0], "the caster's concentration goes with it")
	for i, g := range gone[1:] {
		s.Equal(effects.Gone{Status: "blessed", Link: "bless#1", Why: status.ReasonExpired}, g, "target %d: the duration ran out", i)
	}
	s.Len(gone, 4)
	for _, h := range held {
		s.Empty(h)
	}
}

// Breaking concentration earlier ends the link, the lasting and the
// targets' statuses with it.
func (s *SpellLastingSuite) TestBreakingConcentrationEarlierEndsThem() {
	caster, targets := s.bless("bless#1", 10)
	dos, caster, gone := caster.Hear(event(status.SaveResult, facts{status.FacetFor: status.ForConcentration, status.FacetSave: status.Failed}))
	s.Equal([]effects.Gone{{Status: status.ConcentratingID, Link: "bless#1", Why: status.ReasonDamaged}}, gone)
	s.Contains(dos, endsLink("bless#1", status.ReasonConcentrationBroken))
	_, gone = carry(append([]status.Held{caster}, targets...), endsLink("bless#1", status.ReasonConcentrationBroken), status.ReasonDamaged)
	s.Equal(effects.Gone{Status: status.SpellLastingID, Link: "bless#1", Why: status.ReasonConcentrationBroken}, gone[0])
	s.Equal(effects.Gone{Status: "blessed", Link: "bless#1", Why: status.ReasonConcentrationBroken}, gone[1], "concentration broke")
	s.Len(gone, 4)
}

// A fight's end no longer ends it: the spell outlasts the fight, on the
// world clock. A rest ends it, with its reason, and ends the link.
func (s *SpellLastingSuite) TestARestEndsItAndTheFightsEndDoesNot() {
	_, caster, _, err := status.Held{}.Take(s.give(status.SpellLastingID, "bless#1", map[string]any{status.NumberRounds: 10}))
	s.Require().NoError(err)
	dos, after, gone := caster.Hear(event(status.FightEnd, nil))
	s.Empty(gone, "the fight's end")
	s.Empty(dos)
	s.Len(after, 1)
	for _, subject := range []effects.Subject{status.ShortRest, status.LongRest} {
		dos, after, gone := caster.Hear(event(subject, nil))
		s.Empty(after, string(subject))
		s.Equal([]effects.Gone{{Status: status.SpellLastingID, Link: "bless#1", Why: status.ReasonRested}}, gone, string(subject))
		s.Contains(dos, endsLink("bless#1", status.WhyAsEnded), string(subject))
	}
}

// A second concentration replaces the first, which ends its link: the
// first cast's lasting and targets go, the second's lasting stays.
func (s *SpellLastingSuite) TestASecondConcentrationReplacesTheFirst() {
	caster, targets := s.bless("bless#1", 10)
	_, caster, _, err := caster.Take(s.give(status.SpellLastingID, "fire#2", map[string]any{status.NumberRounds: 10}))
	s.Require().NoError(err)
	dos, caster, gone, err := caster.Take(s.give(status.ConcentratingID, "fire#2", map[string]any{status.AbilityHole: "con", status.ConcentratingSpellRef: "dnd5e:spells:faerie-fire", status.ConcentratingSpellName: "Faerie Fire"}))
	s.Require().NoError(err)
	s.Equal([]effects.Gone{{Status: status.ConcentratingID, Link: "bless#1", Why: effects.Replaced}}, gone)
	s.Contains(dos, endsLink("bless#1", status.ReasonConcentrationBroken))
	held, gone := carry(append([]status.Held{caster}, targets...), endsLink("bless#1", status.ReasonConcentrationBroken), effects.Replaced)
	s.Equal(effects.Gone{Status: status.SpellLastingID, Link: "bless#1", Why: status.ReasonConcentrationBroken}, gone[0])
	s.Len(gone, 4)
	s.Len(held[0], 2, "the second cast's lasting and concentrating")
}

// It ends itself when nothing else carries its link: every target's
// status gone by its own rules, and no concentration.
func (s *SpellLastingSuite) TestItLetsGoWhenItsLinkEmpties() {
	_, caster, _, err := status.Held{}.Take(s.give(status.SpellLastingID, "bless#1", map[string]any{status.NumberRounds: 10}))
	s.Require().NoError(err)
	_, _, gone := caster.Hear(event(status.LinkEnded, facts{status.FacetLink: "bless#1", status.FacetLeft: "0"}))
	s.Equal([]effects.Gone{{Status: status.SpellLastingID, Link: "bless#1", Why: status.ReasonMembersEmpty}}, gone)
}

// The rounds are given-only: a giving without them is refused, naming the
// number.
func (s *SpellLastingSuite) TestWithoutRoundsItIsRefused() {
	_, err := status.RulebookGame().Give(&status.GiveInput{ID: status.SpellLastingID,
		With: map[string]any{status.LinkHole: "bless#1"}})
	s.ErrorContains(err, `"rounds"`)
	s.ErrorIs(err, status.ErrNothingGiven)
}

// An End's Why: its own reason, the reason its status ended with when it
// passes that on, and ended when it names none.
func (s *SpellLastingSuite) TestAnEndTellsWhy() {
	s.Equal(status.ReasonLetGo, status.End{Why: status.ReasonLetGo}.Reason(status.ReasonRested))
	s.Equal(status.ReasonExpired, status.End{Why: status.WhyAsEnded}.Reason(status.ReasonExpired))
	s.Equal(effects.Ended, status.End{Why: status.WhyAsEnded}.Reason(""), "passing on nothing")
	s.Equal(effects.Ended, status.End{}.Reason(status.ReasonExpired), "naming none")

	// A kept record: its receivers end as it did when a time or an
	// occasion ended it, and as let go when anything else did.
	kept := status.End{Why: status.WhyAsKeptEnded}
	for _, why := range []effects.Value{status.ReasonExpired, status.ReasonNextTurn, status.ReasonRested, status.ReasonFightEnded,
		status.ReasonFightStarted, status.ReasonRunEnded, status.ReasonDeparted} {
		s.Equal(why, kept.Reason(why), "the duration or the occasion: %s", why)
	}
	for _, why := range []effects.Value{effects.Ended, effects.Replaced, status.ReasonGiven, status.ReasonDamaged,
		status.ReasonDroppedToZero, status.ReasonMembersEmpty, status.ReasonConsumed, status.ReasonRecast, effects.Emptied, ""} {
		s.Equal(status.ReasonLetGo, kept.Reason(why), "let go: %s", why)
	}

	_, err := status.Decode("decoded", []byte(`{"again":"replace","effects":[{"on":["ends"],"do":[{"kind":"end","link":"x","to":"everyone","why":"bored"}]}]}`))
	s.ErrorContains(err, `why cannot be "bored"`)
	_, err = status.Decode("decoded", []byte(`{"again":"replace","effects":[{"on":["ends"],"do":[{"kind":"end","link":"x","to":"everyone","why":"as_ended"}]}]}`))
	s.NoError(err)
}
