// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// An ending's reason says itself in plain words (rpg-project#1689).

func (s *sayPartSuite) sayReason(reason string) SayEndReasonOutput {
	out, err := SayEndReason(&SayEndReasonInput{Reason: reason})
	s.Require().NoError(err)
	return *out
}

// Each reason a part declares, by its exact words; the two with an id say it as written.
func (s *sayPartSuite) TestEveryDeclaredReasonSaysItselfByItsExactWords() {
	for reason, words := range map[string]string{
		"duration":                "its turns ran out",
		"rounds_passed":           "its rounds were up",
		"given_coffee":            "its holder was given coffee",
		"given_blessing-of-kathy": "its holder was given blessing-of-kathy",
		"after_given_coffee":      "its turns after coffee ran out",
		"members_empty":           "the last one sharing it has left",
		"no_combat_activity":      "its holder's turn ended with no attack made and no damage taken",
		"caster_down":             "the one keeping it up dropped to zero hit points",
		"damage":                  "the one keeping it up lost its hold by taking damage",
		"recast":                  "a new giving replaced it",
		"saved":                   "its holder made the saving throw",
	} {
		s.Run(reason, func() { s.Equal(SayEndReasonOutput{Words: words, Declared: true}, s.sayReason(reason)) })
	}
}

// A reason no part declares is the author's own: the reason itself, its
// underscores as spaces. Declared is false for exactly these; the same test
// has declared reasons, whose Declared is true, just above.
func (s *sayPartSuite) TestAnAuthorsOwnReasonIsSaidAsItIsWrittenWithSpacesForUnderscores() {
	s.Equal(SayEndReasonOutput{Words: "its holder was given coffee", Declared: true}, s.sayReason("given_coffee"))
	s.Equal(SayEndReasonOutput{Words: "rested"}, s.sayReason("rested"))
	s.Equal(SayEndReasonOutput{Words: "fight started"}, s.sayReason("fight_started"))
}

// reasonsBeyondRecipes are the reasons the rules give that no recipe carries,
// so the walk cannot find them and they are listed by hand:
//   - "damage" is given by the concentration part's damage reaction
//     (concentration_part.go, attachConcentration), as the reason of the
//     consequence of a failed concentration save;
//   - "recast" is given by a replaced giving: the removal of the old one in
//     resolution (cast_application.go, castMachine.beginApplication, and
//     give_status.go, giveStatusMachine.Start);
//   - "saved" is given by the end_on_save part's follow-up (end_on_save_part.go,
//     attachEndOnSave): the reason its success consequence names, which a host
//     publishes as the owner's removal.
var reasonsBeyondRecipes = []string{"damage", "recast", "saved"}

// A WALK THAT KEEPS IT WHOLE: for every kind, every reason its recipe can end
// with, and every reason given outside a recipe, has words of its own, not the
// fall-through. A new part whose reason has no words fails here.
func (s *sayPartSuite) TestEveryReasonAPartCanEndWithHasWordsOfItsOwn() {
	reasons := map[generic.KindName][]string{}
	for _, row := range sayings() {
		if row.part.Kind == KindEndOn {
			// Its reason is a parameter: the author's own, said as written.
			continue
		}
		bound, err := BindPart(&BindPartInput{Declaration: row.part, Ref: sayRef, HolderID: "holder", ApplicationID: "application-1",
			DisplayName: "Said", Origin: dndevents.ConditionOrigin{Ref: core.Ref{Module: "example", Type: "features", ID: "said"}, EntityID: "holder"},
			Owner: sayOwner(), Address: sayOwner()})
		s.Require().NoError(err, row.name)
		for _, state := range bound.Part.Compose.Recipe.States {
			for _, t := range state.Transitions {
				if t.Reason != "" && !slices.Contains(reasons[row.part.Kind], t.Reason) {
					reasons[row.part.Kind] = append(reasons[row.part.Kind], t.Reason)
				}
			}
		}
	}
	s.Require().NotEmpty(reasons[KindDuration], "the walk finds a reason in a recipe it reads")
	for kind, found := range reasons {
		for _, reason := range found {
			s.True(s.sayReason(reason).Declared, "%s ends with %q, which has no words of its own", kind, reason)
		}
	}
	for _, reason := range reasonsBeyondRecipes {
		s.True(s.sayReason(reason).Declared, "%q has no words of its own", reason)
	}
}
