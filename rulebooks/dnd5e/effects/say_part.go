// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"encoding/json/jsontext"
	"fmt"
	"strconv"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
)

// SayPartInput names an authored declaration and its exact saved runtime, as
// [InspectPartInput] does.
type SayPartInput struct {
	Declaration PartDeclaration
	Snapshot    generic.Snapshot
}

// SayPartOutput is one part said in plain words. Each of the three is plain
// words or empty.
type SayPartOutput struct {
	// Does is what the part does while the status is held ("disadvantage on
	// attacks"). Empty for a part that only ends the status.
	Does string
	// Ends is what the part ends the status on ("at a rest"), written to follow
	// the word "ends". Empty for a part that does not end it.
	Ends string
	// Left is what the part has left, for a part that keeps a count ("2 of its
	// holder's turns left"). Empty for a part that keeps none.
	Left string
}

// SayPart says one bound part in plain words, from its declaration and its
// saved state. It refuses what [InspectPart] refuses, in the same way, and a
// kind that has no words (which a test forbids) is refused, never skipped.
func SayPart(in *SayPartInput) (*SayPartOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("part saying is required")
	}
	info, err := InspectPart(&InspectPartInput{Declaration: in.Declaration, Snapshot: in.Snapshot})
	if err != nil {
		return nil, err
	}
	say, ok := sayTable[in.Declaration.Kind]
	if !ok {
		return nil, fmt.Errorf("effect part %q has no words", in.Declaration.Kind)
	}
	out, err := say(in.Declaration, info)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// sayTable is each kind's words. kindTable owns the kinds; a test walks it and
// fails for a registered kind that is not here, or that says nothing.
var sayTable = map[generic.KindName]func(PartDeclaration, *PartInfo) (SayPartOutput, error){
	KindCombatActivity: sayActivity,
	KindDamageBonus:    sayDamage,
	KindResistance:     sayResistance,
	KindAdvantage:      func(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) { return sayRollEdge(d) },
	KindDisadvantage:   func(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) { return sayRollEdge(d) },
	KindConcentration:  sayConcentration,
	KindOneAtATime:     sayOneAtATime,
	KindSeenAs:         saySeenAs,
	KindDuration:       sayDuration,
	KindUntilEmpty: func(PartDeclaration, *PartInfo) (SayPartOutput, error) {
		return ends("when the last one sharing it has left"), nil
	},
	KindLapse:           sayLapse,
	KindEndOn:           sayEndOn,
	KindEndWhenGiven:    sayEndWhenGiven,
	KindEndOnSave:       sayEndOnSave,
	KindEndAfterGiven:   sayEndAfterGiven,
	KindRollModifier:    sayRollModifier,
	KindHitPointMaximum: sayHitPointMaximum,
	KindInitiativeBonus: sayInitiative,
	KindCannot:          sayCannot,
}

// SayEndReasonInput is the reason an ending carries, as the ended event does.
type SayEndReasonInput struct {
	Reason string
}

// SayEndReasonOutput is an ending's reason in plain words, to follow "<Name>
// ends on <Holder>: ".
type SayEndReasonOutput struct {
	// Words say the reason.
	Words string
	// Declared is whether a part (or the rules' own giving) declares this
	// reason. False is an author's own reason, said as it is written with its
	// underscores as spaces.
	Declared bool
}

// endReasonWords is the plain words of each reason a part declares, by code.
// The given and after-given reasons carry an id, said as it is written.
var endReasonWords = map[string]string{
	reasonDuration:       "its turns ran out",
	"rounds_passed":      "its rounds were up",
	"members_empty":      "the last one sharing it has left",
	"no_combat_activity": "its holder's turn ended with no attack made and no damage taken",
	reasonMaintainerDown: "the one keeping it up dropped to zero hit points",
	// Given outside a recipe: a failed concentration save (concentration_part.go)
	// and a replaced giving (resolution).
	reasonConcentrationDamage: "the one keeping it up lost its hold by taking damage",
	"recast":                  "a new giving replaced it",
	reasonSaved:               "its holder made the saving throw",
	reasonSaveFailed:          "its holder failed the saving throw",
}

// SayEndReason says an ending's reason in plain words, from the reason alone. It
// refuses a missing input and an empty reason. A reason no part declares is an
// author's own: it comes back as written, underscores as spaces, not declared.
func SayEndReason(in *SayEndReasonInput) (*SayEndReasonOutput, error) {
	if in == nil || strings.TrimSpace(in.Reason) == "" {
		return nil, fmt.Errorf("an ending reason is required")
	}
	if words, ok := endReasonWords[in.Reason]; ok {
		return &SayEndReasonOutput{Words: words, Declared: true}, nil
	}
	if id, ok := strings.CutPrefix(in.Reason, "after_given_"); ok && id != "" {
		return &SayEndReasonOutput{Words: "its turns after " + id + " ran out", Declared: true}, nil
	}
	if id, ok := strings.CutPrefix(in.Reason, "rounds_after_given_"); ok && id != "" {
		return &SayEndReasonOutput{Words: "its rounds after " + id + " ran out", Declared: true}, nil
	}
	if id, ok := strings.CutPrefix(in.Reason, "given_"); ok && id != "" {
		return &SayEndReasonOutput{Words: "its holder was given " + id, Declared: true}, nil
	}
	return &SayEndReasonOutput{Words: strings.ReplaceAll(in.Reason, "_", " ")}, nil
}

// lapseWords says a lapse: the world counts the rounds, the part keeps no count.
const lapseWords = "when its rounds are up (the world counts them; it keeps no count itself)"

func sayLapse(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseLapse(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	out := ends(lapseWords)
	if len(params.HalvedBy) > 0 {
		out.Ends += ", halved each time its holder is given " + strings.Join(params.HalvedBy, " or ")
	}
	return out, nil
}

func does(words string) SayPartOutput { return SayPartOutput{Does: words} }
func ends(words string) SayPartOutput { return SayPartOutput{Ends: words} }

// sayEdge is the words of an advantage or disadvantage on one kind of roll.
// They are the words the status package gives an author's status; a test in
// that package compares the two, so they cannot drift.
func sayEdge(imposed bool, on domain, side string) (string, error) {
	word := "advantage"
	if imposed {
		word = "disadvantage"
	}
	switch {
	case on == domainCheck:
		return word + " on checks", nil
	case on == domainSave:
		return word + " on saving throws", nil
	case on == domainAttack && side == sideByHolder:
		return word + " on attacks", nil
	case on == domainAttack && side == sideAgainstHolder:
		return "attacks against the holder have " + word, nil
	}
	return "", fmt.Errorf("%s on %q has no words", word, on)
}

func sayRollEdge(d PartDeclaration) (SayPartOutput, error) {
	route, err := decodeParams[advantageRoute](jsontext.Value(d.Params))
	if err != nil {
		return SayPartOutput{}, err
	}
	// The kind's own meaning knows the direction and a refused domain.
	m, err := rollEdgeMeaning(d.Kind, jsontext.Value(d.Params))
	if err != nil {
		return SayPartOutput{}, err
	}
	side := m.side
	words, err := sayEdge(m.imposed, route.On, side)
	if err != nil {
		return SayPartOutput{}, err
	}
	return does(words + sayNarrowing(d.When)), nil
}

func sayCannot(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	taken, err := parseCannot(jsontext.Value(d.Params))
	if err != nil {
		return SayPartOutput{}, err
	}
	said := make([]string, 0, len(taken))
	for _, what := range taken {
		switch what {
		case TakenMove:
			said = append(said, "cannot move by its own will")
		case TakenAct:
			said = append(said, "cannot act")
		case TakenNotice:
			said = append(said, "notices nothing")
		case TakenSee:
			said = append(said, "cannot see")
		case TakenSpeak:
			said = append(said, "cannot speak")
		default:
			return SayPartOutput{}, fmt.Errorf("nothing says what taking away %q means", what)
		}
	}
	return does(strings.Join(said, " and ")), nil
}

func sayResistance(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := decodeParams[resistanceParams](jsontext.Value(d.Params))
	if err != nil {
		return SayPartOutput{}, err
	}
	said := make([]string, 0, len(params.Types))
	for _, kind := range params.Types {
		said = append(said, "resistance to "+string(kind)+" damage")
	}
	return does(strings.Join(said, " and ")), nil
}

// sayAmount is a part's amount in words: a fixed number or dice as written,
// an ability's modifier by its name, anything else by what kind it is.
func sayAmount(a *generic.Amount) string {
	switch {
	case a == nil:
		return "a bonus"
	case a.Fixed != nil:
		return strconv.Itoa(*a.Fixed)
	case a.Dice != "":
		return a.Dice
	case a.AbilityModifier != nil:
		return "the holder's " + strings.ToLower(abilities.Ability(a.AbilityModifier.Ability).Display()) + " modifier"
	}
	return "a bonus"
}

func sayDamage(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	return does(sayAmount(d.Amount) + " to the damage the holder deals" + sayNarrowing(d.When)), nil
}

func sayHitPointMaximum(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	return does("raises the holder's hit point maximum by " + sayAmount(d.Amount)), nil
}

func sayInitiative(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	return does("adds " + sayAmount(d.Amount) + " to the holder's initiative"), nil
}

func sayRollModifier(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := decodeParams[rollPartParams](jsontext.Value(d.Params))
	if err != nil {
		return SayPartOutput{}, err
	}
	rolls := make([]string, 0, len(params.Rolls))
	for _, roll := range params.Rolls {
		switch roll {
		case contributions.RollKindAttack:
			rolls = append(rolls, "attack rolls")
		case contributions.RollKindSavingThrow:
			rolls = append(rolls, "saving throws")
		default:
			return SayPartOutput{}, fmt.Errorf("nothing says what a roll of %q is", roll)
		}
	}
	if params.Subtract {
		return does("takes " + params.Dice + " from the holder's " + strings.Join(rolls, " and ")), nil
	}
	return does("adds " + params.Dice + " to the holder's " + strings.Join(rolls, " and ")), nil
}

func sayActivity(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseActivity(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	words := "when a turn of its holder's ends with no attack made and no damage taken"
	if params.SkipFirst {
		words += ", not counting the first"
	}
	return ends(words), nil
}

func sayDuration(d PartDeclaration, info *PartInfo) (SayPartOutput, error) {
	params, err := parseDuration(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	out := ends(fmt.Sprintf("after %d of its holder's turns", params.TurnEnds))
	if len(params.HalvedBy) > 0 {
		out.Ends += ", halved each time its holder is given " + strings.Join(params.HalvedBy, " or ")
	}
	if params.SkipFirst {
		out.Ends += ", not counting the first"
	}
	if info != nil && info.Duration != nil && info.Duration.Remaining > 0 {
		out.Left = fmt.Sprintf("%d of its holder's turns left", info.Duration.Remaining)
	}
	return out, nil
}

// endOnWords is each holder beat an end_on part can end on, in words.
var endOnWords = map[machine.Beat]string{
	BeatRest:           "at a rest",
	BeatCombatEnd:      "when the fight ends",
	BeatCombatStart:    "when a fight starts",
	BeatRelocated:      "when its holder is moved to another place",
	BeatRunEnd:         "when the run ends",
	BeatTurnStart:      "when its holder's next turn starts or, outside a fight, after one world round",
	BeatDroppedToZero:  "when its holder drops to zero hit points",
	BeatDamageReceived: "when its holder takes damage",
}

func sayEndOn(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseEndOn(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	words, ok := endOnWords[params.Beat]
	if !ok {
		return SayPartOutput{}, fmt.Errorf("ending on %q has no words", params.Beat)
	}
	return ends(words), nil
}

func sayEndWhenGiven(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseEndWhenGiven(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	return ends("when its holder is given " + params.Given), nil
}

// sayNarrowing says the facts a guard narrows a change by, in the words the
// author's status uses, ability first. A guard it cannot word is said as
// "only in some cases": never left out.
func sayNarrowing(g *machine.Guard) string {
	if g == nil {
		return ""
	}
	leaves := []machine.Guard{*g}
	if len(g.All) > 0 {
		leaves = g.All
	}
	var ability, melee, other bool
	var abilityWord string
	for _, leaf := range leaves {
		fact := leaf.Fact
		if fact == nil || fact.Op != machine.OpEq {
			other = true
			continue
		}
		switch fact.Name {
		case FactAbility:
			id, _ := fact.Value.Text()
			if a, err := abilities.GetByID(id); err == nil && id != "" {
				ability, abilityWord = true, strings.ToLower(a.Display())
				continue
			}
			other = true
		case FactMelee:
			if on, ok := fact.Value.Bool(); ok && on {
				melee = true
				continue
			}
			other = true
		default:
			other = true
		}
	}
	var said []string
	if ability {
		said = append(said, "only when the ability is "+abilityWord)
	}
	if melee {
		said = append(said, "only for melee attacks")
	}
	if other {
		said = append(said, "only in some cases")
	}
	return ", " + strings.Join(said, " and ")
}

// sayConcentration says what ends a concentration: the one keeping it up fails
// the saving throw it is asked for after a hit, or goes down.
func sayConcentration(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseConcentration(d)
	if err != nil {
		return SayPartOutput{}, err
	}
	ability, err := abilities.GetByID(string(concentrationAbility(params.Ability)))
	if err != nil {
		return SayPartOutput{}, err
	}
	return ends(fmt.Sprintf("when the one keeping it up takes damage and fails a %s saving throw, or drops to zero hit points", ability.Display())), nil
}

// saySeenAs says how the part makes its holder seen, by the last segment of the id.
func saySeenAs(d PartDeclaration, _ *PartInfo) (SayPartOutput, error) {
	params, err := parseSeenAs(jsontext.Value(d.Params))
	if err != nil {
		return SayPartOutput{}, err
	}
	if params.Does != "" {
		return does("its body does " + SeenWords(params.Does)), nil
	}
	return does("drawn on it: " + SeenWords(params.Drawn)), nil
}
