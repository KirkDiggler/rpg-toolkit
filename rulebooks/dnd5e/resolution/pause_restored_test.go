// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 pause_test.go, information_preservation_test.go
// and attack_roll_reaction_test.go, their fixtures ported to statuses: the
// storm and the flare are the cleric's statuses with two uses, held by the
// hero, and a use is read off the status's own pool.

// postRollPause is a live post-roll pause: the inspired hero's swing, stopped
// on its own die.
func postRollPause(t *testing.T) Pause {
	t.Helper()
	out, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{11}})
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	return *out.Posed
}

// wrathHero holds Wrath of the Storm with two uses and one reaction.
func wrathHero(t *testing.T) *character.Data {
	t.Helper()
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 2}, With: map[string]any{"uses": 2, "save_dc": 13}}}
	hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
	return hero
}

// flareHero holds Warding Flare with two uses and one reaction.
func flareHero(t *testing.T) *character.Data {
	t.Helper()
	hero := actionHero()
	hero.Statuses = []status.Data{{ID: "warding_flare", Have: map[string]int{"uses": 2}, With: map[string]any{"uses": 2}}}
	hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
	return hero
}

// heroUses is what out wrote back of the hero's status id's uses, or -1.
func heroUses(out *Output, id string) int {
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID != heroID {
			continue
		}
		for _, d := range sheet.Statuses {
			if d.ID == id {
				return d.Have["uses"]
			}
		}
	}
	return -1
}

func wolfStrikesHero(t *testing.T, hero *character.Data, machine Machine) (*Output, error) {
	t.Helper()
	return resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: hero}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Driver: passDriver{}, Roller: dice.NewRoller(), Actors: Actors},
	}, newSurface(events.NewEventBus()))
}

// TestAnAnswerTheOfferDoesNotAcceptIsRefused: the zero Answer, Decline with an
// option, Take with an unlisted option, and Take with an option on a
// choiceless offer are each ErrNotOffered — through the answer's own check and
// through Resume, before anything is charged.
func TestAnAnswerTheOfferDoesNotAcceptIsRefused(t *testing.T) {
	choiceless := Offer{Name: "Bardic Inspiration"}
	listed := Offer{Name: "Wrath of the Storm", Choices: []Choice{{ID: "lightning"}, {ID: "thunder"}}}

	for name, tc := range map[string]struct {
		answer Answer
		offer  Offer
	}{
		"the zero Answer":                       {Answer{}, choiceless},
		"Decline with an option":                {Answer{given: true, option: "thunder"}, listed},
		"Take with an unlisted option":          {Take("acid"), listed},
		"Take with no option on a listed offer": {Take(""), listed},
		"Take with an option on a choiceless":   {Take("lightning"), choiceless},
	} {
		t.Run(name, func(t *testing.T) {
			require.ErrorIs(t, tc.answer.accepts(tc.offer), ErrNotOffered)
		})
	}

	for name, answer := range map[string]Answer{
		"Take on its choice":         Take("lightning"),
		"Decline":                    Decline(),
		"Take on a choiceless offer": Take(""),
	} {
		t.Run("accepted: "+name, func(t *testing.T) {
			offer := listed
			if answer.Option() == "" {
				offer = choiceless
			}
			require.NoError(t, answer.accepts(offer))
		})
	}

	pause := postRollPause(t)
	for name, answer := range map[string]Answer{
		"the zero Answer":                     {},
		"Take with an option on a choiceless": Take("counterspell"),
	} {
		t.Run("through Resume: "+name, func(t *testing.T) {
			machine, err := Resume(&ResumeInput{Pause: pause, Answer: answer, Roller: dice.NewRoller()})
			require.ErrorIs(t, err, ErrNotOffered)
			require.Nil(t, machine)
		})
	}
}

// TestAStaleHeaderIsRefusedBeforeAnythingLoads: a header written with an
// earlier version, and a verbatim pre-E frozen strike with no header at all,
// each refuse with ErrStalePause from Resume. No machine comes back, so no
// world is loaded and no sheet can be dirtied.
func TestAStaleHeaderIsRefusedBeforeAnythingLoads(t *testing.T) {
	pause := postRollPause(t)
	h, err := readFrozen(pause.Frozen)
	require.NoError(t, err)

	versionThree, err := json.Marshal(frozenHeader{V: 3, Machine: h.Machine, Kind: h.Kind, State: h.State})
	require.NoError(t, err)

	// The shape the strike wrote before the envelope: its own kind and
	// version fields inline, no header.
	preE := []byte(`{"kind":"strike.post_roll","version":3,"attacker_id":"hero","target_id":"wolf",` +
		`"roll":11,"total":15,"offer":{"Audience":"hero","Die":"1d6"}}`)

	for name, frozen := range map[string][]byte{"a version-3 header": versionThree, "a pre-E frozen strike": preE} {
		t.Run(name, func(t *testing.T) {
			stale := pause
			stale.Frozen = frozen
			machine, err := Resume(&ResumeInput{Pause: stale, Answer: Take(""), Roller: dice.NewRoller()})
			require.ErrorIs(t, err, ErrStalePause)
			require.Nil(t, machine, "nothing to resolve, so nothing loads and nothing is charged")
		})
	}
}

// usesPrice is the price a pause on held's offer states for payer: one
// reaction, and n of held's uses.
func usesPrice(payer, held string, n int) *Cost {
	return withUses(reactionCost(payer, ""), payer, []StatusUse{{Holder: payer, Status: held, Resource: "uses", N: n}})
}

// TestTakingAPostHitReactionChargesTheFrozenPrice: the pause states one
// reaction and one Wrath point; taking it spends exactly that, once, at the
// resume. A price edited on the pause before resuming is a blob nobody should
// act on.
func TestTakingAPostHitReactionChargesTheFrozenPrice(t *testing.T) {
	out, err := wolfStrikesHero(t, wrathHero(t), NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
		Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
	}))
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	assert.Equal(t, PausePostHit, out.Posed.Kind)
	assert.Equal(t, usesPrice(heroID, "wrath_of_the_storm", 1), out.Posed.Cost, "one reaction, and one use of the storm stated beside it")
	for _, sheet := range out.DirtyCharacters {
		if sheet.ID == heroID && sheet.ActionEconomy != nil {
			require.Equal(t, 1, sheet.ActionEconomy.ReactionsRemaining, "nothing is charged at the pause")
		}
	}

	t.Run("an edited price is refused", func(t *testing.T) {
		for name, cost := range map[string]*Cost{
			"free":           nil,
			"cheaper":        usesPrice(heroID, "wrath_of_the_storm", 0),
			"no use stated":  reactionCost(heroID, ""),
			"someone else":   usesPrice(wolfID, "wrath_of_the_storm", 1),
			"another status": usesPrice(heroID, "warding_flare", 1),
		} {
			t.Run(name, func(t *testing.T) {
				edited := *out.Posed
				edited.Cost = cost
				_, err := Resume(&ResumeInput{Pause: edited, Answer: Take(stormLightning), Roller: dice.NewRoller()})
				require.ErrorIs(t, err, ErrBadFrozen)
			})
		}
	})

	machine, err := Resume(&ResumeInput{
		Pause: *out.Posed, Answer: Take(stormLightning),
		Roller: &actionRoller{damage: [][]int{{5, 5}, {3}}, singles: []int{20}},
	})
	require.NoError(t, err)
	resumed, err := wolfStrikesHero(t, wrathHero(t), machine)
	require.NoError(t, err)

	var paid *character.Data
	for _, sheet := range resumed.DirtyCharacters {
		if sheet.ID == heroID {
			paid = sheet
		}
	}
	require.NotNil(t, paid, "the reactor's sheet was charged")
	require.Equal(t, 0, paid.ActionEconomy.ReactionsRemaining, "one reaction")
	require.Equal(t, 1, heroUses(resumed, "wrath_of_the_storm"), "one Wrath point, of two")

	struck := resumed.Outcome.(StrikeOutcome)
	require.True(t, struck.Continued, "the resume tells the retaliation, not the hit again")
	require.NotEmpty(t, struck.StatusDamage, "the storm's damage is the retaliation")
	require.False(t, struck.Hit)
	require.Zero(t, struck.Damage)
	require.Zero(t, struck.Roll)
}

// TestABeforeRollAnswerIsCheckedAgainstTheFrozenOffer: a host that edits
// the stored choices cannot Take one the frozen offer never listed — the
// answer is checked against the frozen offer, not the pause's copy.
func TestABeforeRollAnswerIsCheckedAgainstTheFrozenOffer(t *testing.T) {
	out, err := wolfStrikesHero(t, flareHero(t), NewStrike(&StrikeInput{
		AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
		Roller: &actionRoller{singles: []int{15}, pairs: [][]int{{15, 2}}, damage: [][]int{{3}}},
	}))
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	edited := *out.Posed
	edited.Ask.Offer.Choices = []Choice{{ID: "planted"}}

	machine, err := Resume(&ResumeInput{Pause: edited, Answer: Take("planted"), Roller: dice.NewRoller()})
	if err == nil {
		_, err = wolfStrikesHero(t, flareHero(t), machine)
	}
	require.ErrorIs(t, err, ErrNotOffered)
}

func TestPostHitChoicesKeepDescriptionAcrossFreeze(t *testing.T) {
	hero := wrathHero(t)
	hitRoller := func() *actionRoller { return &actionRoller{singles: []int{15}, damage: [][]int{{3}}} }
	out, err := wolfStrikesHero(t, hero, NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: hitRoller()}))
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	assert.Equal(t, PausePostHit, out.Posed.Kind, "precondition: the post-hit reaction posed")

	ask := out.Posed.Ask
	require.NotEmpty(t, ask.Offer.Description, "the offer carries the feature's prose")
	require.Len(t, ask.Offer.Choices, 2)
	for _, choice := range ask.Offer.Choices {
		require.NotEmpty(t, choice.Description, choice.ID)
	}

	// Before and after the serialized freeze: every word the ask carries is
	// in the frozen payload, and survives the wire.
	for _, choice := range ask.Offer.Choices {
		quoted, err := json.Marshal(choice.Description)
		require.NoError(t, err)
		require.Contains(t, string(out.Posed.Frozen), string(quoted), choice.ID)
	}
	wire, err := json.Marshal(ask)
	require.NoError(t, err)
	var thawed Ask
	require.NoError(t, json.Unmarshal(wire, &thawed))
	for i := range ask.Offer.Choices {
		require.Equal(t, ask.Offer.Choices[i].Description, thawed.Offer.Choices[i].Description)
	}

	// Resuming reads frozen mechanics, not prose: rewriting every description
	// in the payload (the offer's own and each option's) resumes to the same
	// outcome.
	resume := func(payload []byte) string {
		pause := *out.Posed
		pause.Frozen = payload
		machine, rerr := Resume(&ResumeInput{Pause: pause, Answer: Take(stormLightning), Roller: &actionRoller{damage: [][]int{{5, 5}, {3}}, singles: []int{20}}})
		require.NoError(t, rerr)
		resumed, rerr := wolfStrikesHero(t, wrathHero(t), machine)
		require.NoError(t, rerr)
		outcome := resumed.Outcome.(StrikeOutcome)
		assert.NotEmpty(t, outcome.StatusDamage, "the reaction resolved: the storm's damage is on the strike")
		encoded, rerr := json.Marshal(outcome)
		require.NoError(t, rerr)
		return string(encoded)
	}
	original := resume(out.Posed.Frozen)
	rewritten := string(out.Posed.Frozen)
	descriptions := make([]string, 0, 1+len(ask.Offer.Choices))
	descriptions = append(descriptions, ask.Offer.Description)
	for _, choice := range ask.Offer.Choices {
		descriptions = append(descriptions, choice.Description)
	}
	for i, words := range descriptions {
		quoted, merr := json.Marshal(words)
		require.NoError(t, merr)
		replacement, merr := json.Marshal("rewritten prose " + string(rune('a'+i)))
		require.NoError(t, merr)
		assert.Contains(t, rewritten, string(quoted), "precondition: the prose is in the frozen payload")
		rewritten = strings.ReplaceAll(rewritten, string(quoted), string(replacement))
	}
	require.Equal(t, original, resume([]byte(rewritten)))
}

func TestBeforeRollOfferKeepsDescription(t *testing.T) {
	roller := &actionRoller{singles: []int{15}, pairs: [][]int{{15, 2}}, damage: [][]int{{3}}}
	out, err := wolfStrikesHero(t, flareHero(t), NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: roller}))
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	assert.Equal(t, PauseBeforeRoll, out.Posed.Kind)

	require.NotEmpty(t, out.Posed.Ask.Offer.Description)
	quoted, err := json.Marshal(out.Posed.Ask.Offer.Description)
	require.NoError(t, err)
	require.Contains(t, string(out.Posed.Frozen), string(quoted), "the frozen offer carries the same words")
}

func TestPostRollOfferKeepsDescription(t *testing.T) {
	out, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{11}})
	require.NoError(t, err)
	require.NotNil(t, out.Posed)

	require.NotEmpty(t, out.Posed.Ask.Offer.Description)
	quoted, err := json.Marshal(out.Posed.Ask.Offer.Description)
	require.NoError(t, err)
	require.Contains(t, string(out.Posed.Frozen), string(quoted))
}

func TestWardingFlarePausesBeforeDiceAndResumesOnlyOnce(t *testing.T) {
	for name, answer := range map[string]Answer{"take": Take(""), "decline": Decline()} {
		t.Run(name, func(t *testing.T) {
			hero := flareHero(t)
			roller := &actionRoller{singles: []int{15}, pairs: [][]int{{15, 2}}, damage: [][]int{{3}}}
			out, err := wolfStrikesHero(t, hero, NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: roller}))
			require.NoError(t, err)
			require.NotNil(t, out.Posed)
			assert.Equal(t, PauseBeforeRoll, out.Posed.Kind)
			require.Nil(t, out.Outcome)
			require.Zero(t, roller.calls)
			require.Equal(t, heroID, out.Posed.Ask.Audience)
			assert.Equal(t, usesPrice(heroID, "warding_flare", 1), out.Posed.Cost,
				"the price is stated on the pause: one reaction and one flare")
			resumed, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: answer, Roller: roller})
			require.NoError(t, err)
			out, err = wolfStrikesHero(t, hero, resumed)
			require.NoError(t, err)
			require.Nil(t, out.Posed)
			struck := out.Outcome.(StrikeOutcome)
			require.Equal(t, 1, len(roller.singles)+len(roller.pairs), "the attack's d20 is thrown once, after the answer: one of its two scripts is left")
			if answer.Taken() {
				require.Equal(t, 2, struck.Roll)
				require.False(t, struck.Hit)
				keep := struck.Calculation.Components[0].Dice.Keep
				require.NotNil(t, keep)
				require.Len(t, keep.Imposed, 1)
				require.Equal(t, 1, heroUses(out, "warding_flare"))
				require.Zero(t, out.DirtyCharacters[0].ActionEconomy.ReactionsRemaining)
			} else {
				require.Equal(t, 15, struck.Roll)
				require.True(t, struck.Hit)
				require.Nil(t, struck.Calculation.Components[0].Dice.Keep)
				if uses := heroUses(out, "warding_flare"); uses != -1 {
					require.Equal(t, 2, uses, "nothing of the flare was spent")
				}
				require.Equal(t, 1, out.DirtyCharacters[0].ActionEconomy.ReactionsRemaining)
			}
		})
	}
}

func TestWardingFlareSequenceCanDeclineFirstAndSpendOnSecond(t *testing.T) {
	hero := flareHero(t)
	roller := &actionRoller{singles: []int{15}, pairs: [][]int{{17, 2}}, damage: [][]int{{3}}}
	out, err := resolveSequenceAgainst(t, twoClaws(), []combatActions.Definition{validMeleeDefinition()}, hero, roller)
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	require.Zero(t, roller.calls)
	resume := func(answer Answer) {
		machine, e := Resume(&ResumeInput{Pause: *out.Posed, Answer: answer, Roller: roller})
		require.NoError(t, e)
		for _, sheet := range out.DirtyCharacters {
			if sheet.ID == heroID {
				hero = sheet
			}
		}
		out, e = Resolve(context.Background(), &Input{Game: rulebookGame(), World: out.World, Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: hero}}, Machine: machine, Capabilities: encounter.Capabilities{Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Driver: passDriver{}, Roller: dice.NewRoller(), Actors: Actors}})
		require.NoError(t, e)
	}
	resume(Decline())
	require.NotNil(t, out.Posed)
	first := out.Outcome.(SequenceOutcome)
	require.Equal(t, 0, first.From)
	require.Len(t, first.Steps, 1, "the first swing settled in this call and is told with the second pause")
	require.Equal(t, 15, first.Steps[0].Strike.Roll)
	require.Equal(t, 2, roller.calls)
	resume(Take(""))
	require.Nil(t, out.Posed)
	sequence := out.Outcome.(SequenceOutcome)
	require.Equal(t, 1, sequence.From)
	require.Len(t, sequence.Steps, 1, "only the second swing settled after the pause")
	require.Equal(t, 2, sequence.Steps[0].Strike.Roll)
	require.Equal(t, 3, roller.calls, "first swing was not replayed")
	require.Equal(t, 1, heroUses(out, "warding_flare"))
}
