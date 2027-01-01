// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The spells that mark their holder: shillelagh, sanctuary, sanctuary's
// immunity and commanded.

// shillelagh is the caster holding shillelagh on the club in its main hand.
func (s *SpellsclocksSuite) shillelagh() status.Held {
	return s.hold(refs.Statuses.Shillelagh().ID, map[string]any{"slot": "main_hand", "item": "club", "ability": "wis"})
}

// wield is the one Use held answers for a weapon attack with f.
func (s *SpellsclocksSuite) wield(held status.Held, f facts) status.Use {
	return useOf(s.T(), status.Of[status.Use](asked(held, event(status.Wield, f))))
}

// The bound weapon gets 1d8, the better of its own ability and the
// spellcasting one, and magical damage; another hand or item gets nothing.
func (s *SpellsclocksSuite) TestShillelaghEnchantsTheBoundWeaponOnly() {
	held := s.shillelagh()
	s.Equal(status.Use{Ability: []effects.Value{status.Wis}, Dice: "1d8", Magical: true},
		s.wield(held, facts{status.FacetSlot: "main_hand", status.FacetItem: "club"}))
	s.Equal(status.Use{}, s.wield(held, facts{status.FacetSlot: "off_hand", status.FacetItem: "club"}), "the other hand")
	s.Equal(status.Use{}, s.wield(held, facts{status.FacetSlot: "main_hand", status.FacetItem: "dagger"}), "another item")
	s.Equal(effects.Depends, held.Ask(event(status.Wield, facts{status.FacetSlot: "main_hand"}))[0].State, "no item named")
}

// The bound hand cannot put its weapon away; the other hand can.
func (s *SpellsclocksSuite) TestShillelaghKeepsItsHandEquipped() {
	held := s.shillelagh()
	cannot, by := status.CannotAny(held.Ask(event(status.Can, facts{status.FacetWhat: status.CanUnequip, status.FacetSlot: "main_hand"})), status.CanUnequip)
	s.True(cannot)
	s.Equal([]string{refs.Statuses.Shillelagh().ID}, by)

	cannot, by = status.CannotAny(held.Ask(event(status.Can, facts{status.FacetWhat: status.CanUnequip, status.FacetSlot: "off_hand"})), status.CanUnequip)
	s.False(cannot)
	s.Empty(by)

	cannot, _ = status.CannotAny(held.Ask(event(status.Can, facts{status.FacetWhat: status.CanMove})), status.CanMove)
	s.False(cannot, "it takes nothing else away")
}

// Ports TestShillelaghClockSurvivesReloadAndIgnoresOtherTurns: others'
// turn ends are ignored, the casting turn's end is the extra one, the count
// survives a reload, ten more end it, and nothing is enchanted after.
func (s *SpellsclocksSuite) TestShillelaghClock() {
	held := s.shillelagh()
	_, held, _ = s.hear(held, status.OtherTurnEnd, facts{status.FacetWhose: "other"})
	s.Equal(11, s.left(held, "turns"))
	_, held, _ = s.hear(held, status.TurnEnd, nil)
	s.Equal(10, s.left(held, "turns"), "the casting turn's end, which the old code skipped")

	held = s.reload(held)
	for range 9 {
		_, held, _ = s.hear(held, status.TurnEnd, nil)
	}
	s.Equal(1, s.left(held, "turns"))
	_, held, gone := s.hear(held, status.TurnEnd, nil)
	s.Equal([]effects.Gone{{Status: refs.Statuses.Shillelagh().ID, Why: effects.Emptied}}, gone)
	s.Equal(status.Use{}, s.wield(held, facts{status.FacetSlot: "main_hand", status.FacetItem: "club"}))
}

// A recast replaces the first (one per caster).
func (s *SpellsclocksSuite) TestShillelaghRecastReplaces() {
	_, held, gone := took(s.T(), s.shillelagh(), given(s.T(), s.game, refs.Statuses.Shillelagh().ID,
		map[string]any{"slot": "off_hand", "item": "quarterstaff", "ability": "wis"}))
	s.Equal([]effects.Gone{{Status: refs.Statuses.Shillelagh().ID, Why: effects.Replaced}}, gone)
	s.Equal("off_hand", held[0].Given["slot"])
}

// warded is a creature holding cleric-a's sanctuary, cast at DC 13.
func (s *SpellsclocksSuite) warded() status.Held {
	return s.hold(refs.Statuses.Sanctuary().ID, map[string]any{"giver": "cleric-a", status.NumberCasterSaveDC: 13})
}

// wardSave is the save each ward held asks of an attacker, filled as the
// courier fills it ([status.FillFor]): from the ward's giving, over the
// event's numbers. The ward hears an attack as attacked and a spell as
// targeted.
func (s *SpellsclocksSuite) wardSave(held status.Held, on effects.Subject, f facts, numbers map[string]int) ([]status.Do, error) {
	var out []status.Do
	for _, st := range held {
		dos, err := status.FillFor(st, asked(status.Held{st}, event(on, f)), numbers)
		if err != nil {
			return nil, err
		}
		out = append(out, dos...)
	}
	return out, nil
}

// Ports Sanctuary TestWardSaveDCIsTheWardsOwn: whoever targets the ward
// with an attack saves with Wisdom against the ward's DC.
func (s *SpellsclocksSuite) TestSanctuaryAsksTheAttackerToSave() {
	dos, err := s.wardSave(s.warded(), status.Attacked, facts{status.FacetAttacker: "goblin-1"}, map[string]int{status.NumberSaveDC: 11})
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "attacker", Ability: status.Wis, DC: 13, For: "sanctuary"}}, dos,
		"the caster's 13, never the warded creature's own 11 on the event")
}

// A harmful spell asks the save too, whether it is rolled or saved; a
// spell that harms nobody does not.
func (s *SpellsclocksSuite) TestSanctuaryWardsAgainstHarmfulSpells() {
	harm := facts{status.FacetAttacker: "goblin-1", status.FacetBy: status.BySave, status.FacetSpell: "sacred-flame", status.FacetHarms: status.Yes}
	dos, err := s.wardSave(s.warded(), status.Targeted, harm, nil)
	s.Require().NoError(err)
	s.Equal([]status.Do{status.AskSave{To: "attacker", Ability: status.Wis, DC: 13, For: "sanctuary"}}, dos)

	harm[status.FacetHarms] = status.No
	s.Empty(asked(s.warded(), event(status.Targeted, harm)), "a spell that harms nobody")
}

// Ports Sanctuary TestRefusesAWardWithNoSaveDC and
// TestAWardStoredWithoutADCLoadsButRefusesItsDC: a ward given without its
// caster's DC is refused at the giving, never left to read the warded
// creature's own; a ward given with it keeps it through a save and a load.
func (s *SpellsclocksSuite) TestSanctuaryWithoutADCRefusesItsSave() {
	_, err := s.game.Give(&status.GiveInput{ID: refs.Statuses.Sanctuary().ID, With: map[string]any{"giver": "cleric-a"}})
	s.ErrorContains(err, `reads "caster_save_dc", which only its giving supplies`)
	held := s.reload(s.warded())
	dos, err := s.wardSave(held, status.Attacked, nil, map[string]int{status.NumberSaveDC: 11})
	s.Require().NoError(err)
	s.Equal(13, dos[0].(status.AskSave).DC, "kept through a save and a load")
}

// On a failed save the attack or spell is lost; a passed one goes on.
func (s *SpellsclocksSuite) TestSanctuaryStopsAFailedSaver() {
	held := s.warded()
	dos, held, gone := s.hear(held, status.SaveResult, facts{status.FacetFor: "sanctuary", status.FacetSave: status.Failed})
	s.Equal([]status.Do{status.Stop{}}, dos)
	s.Empty(gone)
	dos, held, _ = s.hear(held, status.SaveResult, facts{status.FacetFor: "sanctuary", status.FacetSave: status.Passed})
	s.Empty(dos)
	s.Len(held, 1, "the ward stands either way")
}

// The ward breaks when its holder declares an attack or casts a spell that
// harms another creature, and not for a harmless spell.
func (s *SpellsclocksSuite) TestSanctuaryBreaksWhenItsHolderAttacksOrHarms() {
	_, held, gone := s.hear(s.warded(), status.Cast, facts{status.FacetSpell: "cure-wounds", status.FacetHarms: status.No})
	s.Empty(gone, "a harmless spell")
	_, _, gone = s.hear(held, status.Cast, facts{status.FacetSpell: "sacred-flame", status.FacetHarms: status.Yes})
	s.Equal([]effects.Gone{{Status: refs.Statuses.Sanctuary().ID, Why: status.ReasonBroken}}, gone)
	_, _, gone = s.hear(s.warded(), status.DeclaresAttack, facts{status.FacetTarget: "goblin-1"})
	s.Equal([]effects.Gone{{Status: refs.Statuses.Sanctuary().ID, Why: status.ReasonBroken}}, gone,
		"the attempt breaks it, whether or not the attack then proceeds")
}

// Two casters' wards both stand, and an attacker saves against each.
func (s *SpellsclocksSuite) TestSanctuaryFromTwoCastersAsksTwoSaves() {
	_, held, _ := took(s.T(), s.warded(), given(s.T(), s.game, refs.Statuses.Sanctuary().ID, map[string]any{"giver": "cleric-b", status.NumberCasterSaveDC: 15}))
	dos, err := s.wardSave(held, status.Attacked, nil, nil)
	s.Require().NoError(err)
	save := status.AskSave{To: "attacker", Ability: status.Wis, DC: 13, For: "sanctuary"}
	other := save
	other.DC = 15
	s.Equal([]status.Do{save, other}, dos, "each against its own caster's DC")
}

// Ports Sanctuary TestRoundTripAndDisplay (its round trip) and
// TestLongRestRemovesIt.
func (s *SpellsclocksSuite) TestSanctuaryRoundTripsAndEndsOnALongRest() {
	held := s.warded()
	held[0].Link = "sanctuary#1"
	held = s.reload(held)
	s.Equal("sanctuary#1", held[0].Link)
	s.Equal(map[string]any{"giver": "cleric-a", status.NumberCasterSaveDC: 13}, held[0].Given)
	_, held, gone := s.hear(held, status.LongRest, nil)
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Statuses.Sanctuary().ID, Link: "sanctuary#1", Why: status.ReasonRested}}, gone)
}

// immune is a creature holding sanctuary's immunity from cleric-a.
func (s *SpellsclocksSuite) immune() status.Held {
	return s.hold(refs.Statuses.SanctuaryImmune().ID, map[string]any{"giver": "cleric-a"})
}

// While immune, another sanctuary does not take hold; anything else does.
func (s *SpellsclocksSuite) TestSanctuaryImmuneBlocksAnotherSanctuary() {
	dos, _, _ := s.hear(s.immune(), status.Given, facts{status.FacetStatus: effects.Value(refs.Statuses.Sanctuary().ID), status.FacetGiver: "cleric-b"})
	s.Equal([]status.Do{status.Stop{}}, dos)
	dos, _, _ = s.hear(s.immune(), status.Given, facts{status.FacetStatus: effects.Value(refs.Statuses.TrueStrike().ID), status.FacetGiver: "cleric-b"})
	s.Empty(dos)
}

// Ports SanctuaryImmune TestRoundTripAndDisplay (its count) and
// TestEveryTickPublishesPersistedStateChange (the count it would publish).
func (s *SpellsclocksSuite) TestSanctuaryImmuneSavesItsCount() {
	held := s.immune()
	data, err := status.ToData(held[0])
	s.Require().NoError(err)
	s.Equal(status.Data{ID: "sanctuary_immune", With: map[string]any{"giver": "cleric-a"}, Have: map[string]int{"turns": 20}}, data)

	_, held, _ = s.hear(held, status.OtherTurnEnd, facts{status.FacetWhose: "someone-else"})
	s.Equal(20, s.left(held, "turns"))
	_, held, _ = s.hear(held, status.TurnEnd, nil)
	s.Equal(19, s.left(s.reload(held), "turns"))
}

// Ports SanctuaryImmune TestItExpiresAfterItsOwnTurnEndsRunOut and
// TestSomebodyElsesTurnEndDoesNotSpendIt.
func (s *SpellsclocksSuite) TestSanctuaryImmuneExpiresAfterTwentyOwnTurnEnds() {
	held := s.immune()
	held[0].Link = "sanctuary#1"
	for range 25 {
		_, held, _ = s.hear(held, status.OtherTurnEnd, facts{status.FacetWhose: "someone-else"})
	}
	s.Equal(20, s.left(held, "turns"), "other members' turns do not own this clock")
	for range 19 {
		_, held, _ = s.hear(held, status.TurnEnd, nil)
	}
	s.Equal(1, s.left(held, "turns"), "it survives every turn end but its last")
	_, held, gone := s.hear(held, status.TurnEnd, nil)
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Statuses.SanctuaryImmune().ID, Link: "sanctuary#1", Why: effects.Emptied}}, gone)
}

// Ports SanctuaryImmune TestItEndsWithTheFight and TestItEndsOnAnyRest
// (see also TestTheFightAndEveryRestEndThem).
func (s *SpellsclocksSuite) TestSanctuaryImmuneEndsWithTheFightOrARest() {
	for _, subject := range []effects.Subject{status.FightEnd, status.ShortRest, status.LongRest} {
		_, held, gone := s.hear(s.immune(), subject, nil)
		s.Empty(held, string(subject))
		s.Equal([]effects.Gone{{Status: refs.Statuses.SanctuaryImmune().ID, Why: ruleWhy(subject)}}, gone, string(subject))
	}
}

// commanded is a creature cleric-1 commanded to flee.
func (s *SpellsclocksSuite) commanded() status.Held {
	return s.hold(refs.Statuses.Commanded().ID, map[string]any{"giver": "cleric-1", "word": "flee", "direction": "away", "pace": "walk", "cornered": "stand", status.NumberTurnEnds: 1})
}

// Ports Commanded TestItCarriesTheAnchorAndTheWord and
// TestTheFactoryBuildsAFullyBoundCompulsion.
func (s *SpellsclocksSuite) TestCommandedCarriesTheWordAndTheCaster() {
	compelled, from, ok := status.CompelledBy(s.commanded().Ask(event(status.Sheet, nil)))
	s.True(ok)
	s.Equal(status.Compelled{Word: "flee", By: "cleric-1", Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand}, compelled)
	s.Equal(refs.Statuses.Commanded().ID, from)

	_, _, ok = status.CompelledBy(status.Held{}.Ask(event(status.Sheet, nil)))
	s.False(ok, "nothing held, nothing compels")
}

// Ports Commanded TestTheCommandedCreaturesOwnTurnEndSpendsIt and
// TestSomebodyElsesTurnEndDoesNotSpendIt.
func (s *SpellsclocksSuite) TestCommandedEndsAtItsOwnTurnEnd() {
	_, held, gone := s.hear(s.commanded(), status.OtherTurnEnd, facts{status.FacetWhose: "cleric-1"})
	s.Empty(gone, "the caster's turn end")
	held[0].Link = "command#1"
	_, held, gone = s.hear(held, status.TurnEnd, nil)
	s.Empty(held)
	s.Equal([]effects.Gone{{Status: refs.Statuses.Commanded().ID, Link: "command#1", Why: effects.Emptied}}, gone)
}

// Ports Commanded TestCombatEndTakesIt and, for what Gone carries,
// TestEveryRemovalCarriesTheSameAddressItWasAppliedUnder.
func (s *SpellsclocksSuite) TestCommandedEndsWithTheFight() {
	held := s.commanded()
	held[0].Link = "command#1"
	_, _, gone := s.hear(held, status.FightEnd, nil)
	s.Equal([]effects.Gone{{Status: refs.Statuses.Commanded().ID, Link: "command#1", Why: status.ReasonFightEnded}}, gone)
}

// Ports Commanded TestTheCasterIsPartOfItsIdentity, and the old decoder's
// "the word already in force" through CompelledBy: two casters' commands
// stand side by side, and the first given drives the turn.
func (s *SpellsclocksSuite) TestCommandedFromTwoCastersStandsSideBySide() {
	_, held, _ := took(s.T(), s.commanded(), given(s.T(), s.game, refs.Statuses.Commanded().ID, map[string]any{"giver": "cleric-2", "word": "grovel", "direction": "", "pace": "", "cornered": "", status.NumberTurnEnds: 1}))
	var words []string
	for _, a := range held.Ask(event(status.Sheet, nil)) {
		for _, c := range status.Of[status.Compelled](a.Do) {
			words = append(words, c.By+" "+c.Word)
		}
	}
	s.Equal([]string{"cleric-1 flee", "cleric-2 grovel"}, words)
	compelled, _, ok := status.CompelledBy(held.Ask(event(status.Sheet, nil)))
	s.True(ok)
	s.Equal(status.Compelled{Word: "flee", By: "cleric-1", Direction: status.CompelAway, Pace: status.PaceWalk, Cornered: status.CorneredStand}, compelled)
}

// Ports Commanded TestItPersistsTheExactWireShape and
// TestAHandAuthoredBlobKeepsItsAnchorWordAndClock.
func (s *SpellsclocksSuite) TestCommandedSavesAndLoads() {
	data, err := status.ToData(s.commanded()[0])
	s.Require().NoError(err)
	s.Equal(status.Data{ID: "commanded", With: map[string]any{"giver": "cleric-1", "word": "flee", "direction": "away", "pace": "walk", "cornered": "stand", status.NumberTurnEnds: 1}, Have: map[string]int{"turns": 1}}, data)

	loaded, err := s.game.Load(&status.LoadInput{Saved: status.Data{
		ID: "commanded", With: map[string]any{"giver": "cleric-9", "word": "grovel", "direction": "", "pace": "", "cornered": "", status.NumberTurnEnds: 1}, Have: map[string]int{"turns": 1},
	}})
	s.Require().NoError(err)
	held := status.Held{loaded.Status}
	compelled, _, ok := status.CompelledBy(held.Ask(event(status.Sheet, nil)))
	s.True(ok)
	s.Equal(status.Compelled{Word: "grovel", By: "cleric-9"}, compelled)
	_, _, gone := s.hear(held, status.TurnEnd, nil)
	s.Equal([]effects.Gone{{Status: "commanded", Why: effects.Emptied}}, gone)
}

// Ports Commanded TestTheConstructorRefusesACompulsionNobodyCouldObey,
// TestTheFactoryRefusesEachMissingFieldRatherThanDefaultingIt and
// TestTheLoaderRefusesABlobTheConstructorWouldHaveRefused (the caster and
// the word; see the ledger for the count).
func (s *SpellsclocksSuite) TestCommandedRefusesAMissingCasterOrWord() {
	id := refs.Statuses.Commanded().ID
	_, err := s.game.Give(&status.GiveInput{ID: id, With: map[string]any{"giver": "cleric-1", "direction": "away", "pace": "walk", "cornered": "stand"}})
	s.EqualError(err, `commanded: nothing given for "$word"`)
	_, err = s.game.Give(&status.GiveInput{ID: id, With: map[string]any{"word": "flee", "direction": "away", "pace": "walk", "cornered": "stand"}})
	s.EqualError(err, `commanded: nothing given for "$giver"`)
	_, err = s.game.Load(&status.LoadInput{Saved: status.Data{ID: id, With: map[string]any{"giver": "cleric-1", "direction": "away", "pace": "walk", "cornered": "stand"}, Have: map[string]int{"turns": 1}}})
	s.EqualError(err, `commanded: nothing given for "$word"`)
}

// Ports Commanded TestTheLoaderKeepsASpentClock: a saved count of nothing
// loads as nothing. Unlike the old code, its next own turn end does not
// end it: an empty pool cannot be drained, so the status ends only when
// the fight does or a rest comes (a status whose pool emptied has already
// ended, so such a save does not arise from ToData).
func (s *SpellsclocksSuite) TestCommandedLoadsASpentClock() {
	loaded, err := s.game.Load(&status.LoadInput{Saved: status.Data{
		ID: "commanded", With: map[string]any{"giver": "cleric-1", "word": "flee", "direction": "away", "pace": "walk", "cornered": "stand", status.NumberTurnEnds: 1}, Have: map[string]int{"turns": 0},
	}})
	s.Require().NoError(err)
	held := status.Held{loaded.Status}
	s.Equal(0, s.left(held, "turns"))
	_, held, gone := s.hear(held, status.TurnEnd, nil)
	s.Empty(gone)
	s.Len(held, 1)
}

// A second sanctuary from the same caster on a creature still immune
// changes nothing it holds, as the old cast was refused whole
// (RecipientBlockedBy): the ward's giving is stopped when Given is asked,
// so Given is not heard and the first ward's recast ending does not fire;
// the immunity's giving lands on a held immunity and is ignored, so its
// count is not refreshed.
func (s *SpellsclocksSuite) TestASecondSanctuaryOnAnImmuneCreatureChangesNothing() {
	_, held, _ := took(s.T(), s.warded(), given(s.T(), s.game, refs.Statuses.SanctuaryImmune().ID, map[string]any{"giver": "cleric-a"}))
	_, held, _ = s.hear(held, status.TurnEnd, nil)
	before := s.saved(held)

	again := facts{status.FacetStatus: effects.Value(refs.Statuses.Sanctuary().ID), status.FacetGiver: "cleric-a"}
	s.Contains(asked(held, event(status.Given, again)), status.Do(status.Stop{}), "the ward's giving is stopped, so Given is not heard")

	immunity := facts{status.FacetStatus: effects.Value(refs.Statuses.SanctuaryImmune().ID), status.FacetGiver: "cleric-a"}
	s.Empty(asked(held, event(status.Given, immunity)), "the immunity's giving is not stopped")
	_, held, gone := s.hear(held, status.Given, immunity)
	s.Empty(gone)
	_, held, gone = took(s.T(), held, given(s.T(), s.game, refs.Statuses.SanctuaryImmune().ID, map[string]any{"giver": "cleric-a"}))
	s.Empty(gone)

	s.Equal(before, s.saved(held), "the first ward and the immunity's count are as they were")
}

// saved is every status held as it is saved.
func (s *SpellsclocksSuite) saved(held status.Held) []status.Data {
	out := make([]status.Data, len(held))
	for i, st := range held {
		data, err := status.ToData(st)
		s.Require().NoError(err)
		out[i] = data
	}
	return out
}
