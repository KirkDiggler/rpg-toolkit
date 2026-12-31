package actions

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// Definition identifies an action, its optional price, and the profile a
// resolution machine interprets. Exactly one profile must be populated, with
// one exception: a description may carry no profile when it is only its price
// ([Definition.OnlyItsPrice]), which is how Action Surge is said.
//
// The profile is how content chooses a sequence without naming one. A second
// arm is not a second kind of definition: it is a second thing content can
// declare, and the machine that reads it is chosen by which arm is populated
// rather than by what the definition is called.
type Definition struct {
	// Description is rulebook-authored explanatory content. It is prose, not a
	// rule: it is not in a declaration selector's allow-list, so editing it can
	// never change an action's identity.
	Description string               `json:"description,omitempty"`
	Ref         core.Ref             `json:"ref"`
	Name        string               `json:"name"`
	Cost        *combat.SpendProfile `json:"cost,omitempty"`
	Attack      *AttackProfile       `json:"attack,omitempty"`
	Cast        *CastProfile         `json:"cast,omitempty"`

	// Effect is the body of an action that does something to someone without
	// a weapon and without a spell: Second Wind's healing of its user, or a
	// named status put on its user, as Rage's raging.
	Effect *EffectProfile `json:"effect,omitempty"`

	// Sequence is the script arm: several component actions the same actor
	// performs under one declaration, which is the SRD's Multiattack. The
	// components are ordinary definitions on the same actor, so a sequence
	// adds a way to SAY a thing rather than a second way to author an attack.
	Sequence *SequenceProfile `json:"sequence,omitempty"`
}

// OnlyItsPrice reports whether this description is nothing but its price: it
// carries no profile, and its cost gives at least one of a turn's slots
// (GrantSlots) or banks capacity (Grants, or GrantsInSpeeds measured in its
// payer's speed). Action Surge is the first of the
// one kind (spend a use, take one more action) and Step of the Wind's Dash the
// first of the other (spend 1 ki and a bonus action, bank her speed in
// movement). A cost that only charges is not a description. Whoever runs a
// description asks here, so the rule is stated once.
func (d Definition) OnlyItsPrice() bool {
	return d.Attack == nil && d.Cast == nil && d.Sequence == nil && d.Effect == nil &&
		d.Cost != nil && (len(d.Cost.GrantSlots) > 0 || len(d.Cost.Grants) > 0 || len(d.Cost.GrantsInSpeeds) > 0)
}

// SpentCapacity returns which banked capacity this action spends, read from
// its own price: the one action-banked key of Cost.Capacity
// ([combat.IsActionBankedCapacity]). A flurry strike says flurry_strike, a
// Martial Arts bonus strike martial_arts_bonus_attack, Frenzy's bonus
// attack bonus_melee_attack, and the Attack action's own swing attack;
// movement spent beside it is not counted. An action that spends none says
// [combat.CapacityNone], truly. A price that spends two banked capacities
// (no attack does) is an error naming them, never "none": a reader such as
// resolution's FacetSpends leaves the fact out rather than say something
// false (rpg-toolkit#3239's review).
//
// It is read from the price rather than carried in a field beside it
// because the price is what the gate charges: a field could only repeat it
// or contradict it (rpg-project#2060). One fact then serves every capacity
// attack, whoever assembled it.
func (d Definition) SpentCapacity() (combat.CapacityType, error) {
	if d.Cost == nil {
		return combat.CapacityNone, nil
	}
	var spent []combat.CapacityType
	for _, key := range combat.CapacityTypes() {
		if d.Cost.Capacity[key] > 0 && combat.IsActionBankedCapacity(key) {
			spent = append(spent, key)
		}
	}
	switch len(spent) {
	case 0:
		return combat.CapacityNone, nil
	case 1:
		return spent[0], nil
	default:
		words := make([]string, len(spent))
		for i, key := range spent {
			words[i] = capacity.Words(key, d.Cost.Capacity[key])
		}
		return combat.CapacityNone, rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"the price spends %s; an attack spends one banked capacity", strings.Join(words, " and "))
	}
}

// StatusOnUser returns the id of the status this description gives its user,
// and whether it gives one: its effect lands on its user and is a status.
// Whoever asks "does she already hold it" asks here for which status, so that
// is stated once.
func (d Definition) StatusOnUser() (string, bool) {
	if d.Effect == nil || d.Effect.To != EffectSelf || d.Effect.Status == nil {
		return "", false
	}
	return d.Effect.Status.ID, true
}

// Validate reports whether the definition has complete identity, a valid
// optional price, and exactly one valid profile, or no profile when the
// description is only its price ([Definition.OnlyItsPrice]). Two or more
// profiles are always refused. The profile rule runs before the cost's own
// check, and a slot gift or a capacity grant counts toward it, so a malformed
// gift is refused by the cost's sentence rather than as a missing profile.
func (d Definition) Validate() error {
	if err := d.Ref.IsValid(); err != nil {
		return fmt.Errorf("action ref is invalid: %w", err)
	}
	if strings.TrimSpace(d.Name) == "" {
		return fmt.Errorf("action name must not be empty")
	}
	populated := 0
	if d.Attack != nil {
		populated++
	}
	if d.Cast != nil {
		populated++
	}
	if d.Sequence != nil {
		populated++
	}
	if d.Effect != nil {
		populated++
	}
	if populated > 1 {
		return fmt.Errorf("action must populate exactly one profile")
	}
	if populated == 0 && !d.OnlyItsPrice() {
		return fmt.Errorf("action must populate exactly one profile, or give a turn slot or capacity as its price")
	}
	if d.Cost != nil {
		if err := d.Cost.Validate(); err != nil {
			return fmt.Errorf("action cost is invalid: %w", err)
		}
	}
	if d.Attack != nil {
		if err := d.Attack.Validate(); err != nil {
			return fmt.Errorf("attack profile is invalid: %w", err)
		}
	}
	if d.Cast != nil {
		if err := d.Cast.Validate(); err != nil {
			return fmt.Errorf("cast profile is invalid: %w", err)
		}
	}
	if d.Effect != nil {
		if err := d.Effect.Validate(); err != nil {
			return fmt.Errorf("effect profile is invalid: %w", err)
		}
	}
	if d.Sequence != nil {
		if err := d.Sequence.Validate(); err != nil {
			return fmt.Errorf("sequence profile is invalid: %w", err)
		}
		// THE ONE REPERTOIRE QUESTION ANSWERABLE FROM HERE. A step naming
		// this very definition is the cheapest infinite recursion there is,
		// and it needs no other definition to spot. Every other
		// component check waits for [ResolveSequence].
		for index, step := range d.Sequence.Steps {
			if step.Action == d.Ref {
				return fmt.Errorf("sequence step %d names the sequence itself", index)
			}
		}
	}

	return nil
}

// Clone returns a deep copy whose mutable profile, cost, and declaration data
// do not alias the original definition.
func (d Definition) Clone() Definition {
	clone := d
	clone.Cost = CloneSpendProfile(d.Cost)
	if d.Attack != nil {
		attack := d.Attack.Clone()
		clone.Attack = &attack
	}
	if d.Cast != nil {
		cast := d.Cast.Clone()
		clone.Cast = &cast
	}
	if d.Effect != nil {
		effect := d.Effect.Clone()
		clone.Effect = &effect
	}
	if d.Sequence != nil {
		sequence := d.Sequence.Clone()
		clone.Sequence = &sequence
	}
	return clone
}

// CloneSpendProfile returns a deep copy of a compiled action price.
func CloneSpendProfile(in *combat.SpendProfile) *combat.SpendProfile {
	if in == nil {
		return nil
	}

	return &combat.SpendProfile{
		Slots:    cloneMap(in.Slots),
		Capacity: cloneMap(in.Capacity),
		Grants:   cloneMap(in.Grants),
		// GrantsInSpeeds, for the same reason (a Dash's one speed).
		GrantsInSpeeds: cloneMap(in.GrantsInSpeeds),
		// GrantSlots is a map like the rest; a copy that shared it would let
		// one definition's edit change another's price.
		GrantSlots: cloneMap(in.GrantSlots),
		Pools:      cloneMap(in.Pools),
		Requires:   cloneMap(in.Requires),
	}
}

func cloneMap[K comparable](in map[K]int) map[K]int {
	if in == nil {
		return nil
	}
	out := make(map[K]int, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
