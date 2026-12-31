// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GrantSuite holds the grant step: a held status gives its holder's turn
// capacity, in the same vocabulary a price's Grants uses (package capacity).
// Its doors in this package are the written form (Decode, Encode, NewGame,
// WithShapes), the status's own hearing (Held.Hear, Held.Take) and the words a
// sheet row says (SayDo). Banking it on a sheet is the character package's
// door (the sheets' GrantFromStatus); carrying it from a hearing to the sheet is
// resolution's courier (rpg-project#2013), which this package does not reach.
type GrantSuite struct {
	suite.Suite
	game *status.Game
}

func TestGrantSuite(t *testing.T) { suite.Run(t, new(GrantSuite)) }

// striking is a test status that grants one bonus melee attack at each of
// its holder's turn starts: Frenzy's "strikes again", without Frenzy.
const striking = `{"again": "ignore", "effects": [{"name": "strikes again", "on": ["turn_start"],
	"do": [{"kind": "grant", "capacity": {"bonus_melee_attack": 1}}]}]}`

func (s *GrantSuite) SetupTest() {
	game, err := status.RulebookGame().WithShapes(map[string]json.RawMessage{"striking": json.RawMessage(striking)})
	s.Require().NoError(err)
	s.game = game
}

// Door: Decode, then Encode and Decode again.
func (s *GrantSuite) TestAGrantStepRoundTrips() {
	st, err := status.Decode("striking", []byte(striking))
	s.Require().NoError(err)
	want := status.Grant{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}}
	s.Require().Len(st.Effects, 1)
	s.Equal([]status.Do{want}, st.Effects[0].Do)

	text, err := status.Encode(st)
	s.Require().NoError(err)
	again, err := status.Decode("striking", text)
	s.Require().NoError(err)
	s.Equal(st.Effects, again.Effects, "Encode keeps the grant: %s", text)
}

// Door: Decode. A grant names a capacity spent as part of an action, each a
// whole number above zero. A grant of the turn's own capacities is not built
// (a haste-like status would bring it) and is refused in words that say so,
// as are an unknown capacity and an empty grant.
func (s *GrantSuite) TestAGrantIsRefusedWhatIsNotBuiltAndWhatIsNoCapacity() {
	for _, bad := range []struct{ grant, err string }{
		{`{"bonus_melee_atack": 1}`,
			`effect 0, do 0 ("grant"): "bonus_melee_atack" is no capacity`},
		{`{"movement": 30}`,
			`effect 0, do 0 ("grant"): "movement" is not built as a grant: no status grants the turn's own capacity (movement, the object interaction, a death save) yet, as a status giving movement each turn, like Haste's doubled speed, would`},
		{`{"object_interaction": 1}`,
			`effect 0, do 0 ("grant"): "object_interaction" is not built as a grant: no status grants the turn's own capacity (movement, the object interaction, a death save) yet, as a status giving movement each turn, like Haste's doubled speed, would`},
		{`{"death_save": 1}`,
			`effect 0, do 0 ("grant"): "death_save" is not built as a grant: no status grants the turn's own capacity (movement, the object interaction, a death save) yet, as a status giving movement each turn, like Haste's doubled speed, would`},
		{`{"attack_action_taken": 1}`,
			`effect 0, do 0 ("grant"): "attack_action_taken" is a record, never a grant: it says what was done this turn, and only doing it banks one`},
		{`{"bonus_melee_attack": 0}`,
			`effect 0, do 0 ("grant"): grants 0 of "bonus_melee_attack": a grant is a whole number above zero`},
		{`{"attack": -1}`,
			`effect 0, do 0 ("grant"): grants -1 of "attack": a grant is a whole number above zero`},
		{`{}`,
			`effect 0, do 0 ("grant"): grants nothing: name a capacity and how many`},
	} {
		data := `{"again": "ignore", "effects": [{"on": ["turn_start"], "do": [{"kind": "grant", "capacity": ` + bad.grant + `}]}]}`
		_, err := status.Decode("granting", []byte(data))
		s.EqualError(err, bad.err, bad.grant)
	}
}

// Door: Decode. Every capacity spent as part of an action may be granted:
// the bonus melee attack Great Weapon Master grants on a critical hit or a
// kill, as well as an attack, an off-hand or Martial Arts attack and a
// flurry strike.
func (s *GrantSuite) TestAGrantMayNameEveryCapacityAnActionBanks() {
	for _, key := range capacity.Types() {
		if !capacity.IsActionBanked(key) {
			continue
		}
		data := `{"again": "ignore", "effects": [{"on": ["turn_start"], "do": [{"kind": "grant", "capacity": {"` + string(key) + `": 2}}]}]}`
		_, err := status.Decode("granting", []byte(data))
		s.NoError(err, key)
	}
}

// Door: Held.Hear. The held status says its grant when its holder's turn
// starts, and says nothing at the turn's end.
func (s *GrantSuite) TestAHeldStatusGrantsAtItsHoldersTurnStart() {
	held := status.Held{given(s.T(), s.game, "striking", nil)}

	dos, after, gone := held.Hear(event(status.TurnStart, nil))
	s.Empty(gone)
	s.Equal(held, after)
	s.Equal([]status.Grant{{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}}}, status.Of[status.Grant](dos))

	dos, _, _ = held.Hear(event(status.TurnEnd, nil))
	s.Empty(status.Of[status.Grant](dos), "nothing at the turn's end")
}

// Door: Held.Take. Taking the status grants nothing: the first grant comes at
// the holder's next turn start, which is Frenzy's "each of your turns after
// this one". Whether the holder's next TurnStart is heard after the turn's
// seed is the boundary's order, resolution's (rpg-project#2013 R1).
func (s *GrantSuite) TestTakingAGrantingStatusGrantsNothingYet() {
	dos, held, gone := took(s.T(), nil, given(s.T(), s.game, "striking", nil))
	s.Empty(gone)
	s.Len(held, 1)
	s.Empty(status.Of[status.Grant](dos))
}

// Door: SayDo, the words a sheet row says of a step, in the words a price's
// grant is said in.
func (s *GrantSuite) TestAGrantIsSaidInTheCapacitysWords() {
	s.Equal("grants 1 bonus melee attack", status.SayDo(status.Grant{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}}))
	s.Equal("grants 2 attacks and 1 off-hand attack", status.SayDo(status.Grant{Capacity: map[capacity.Type]int{
		capacity.OffHandAttack: 1, capacity.Attack: 2,
	}}))
}
