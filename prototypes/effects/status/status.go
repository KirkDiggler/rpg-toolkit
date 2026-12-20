// Package status holds the status effects of the 5e rulebook: the small
// rules that conditions, spells and features are built from.
//
// Mission: name each rule a 5e status can impose, once, as data.
// Goals: a condition is a list of these; a caller can ask what applies.
// Anti-goals: no rolling, no timing, no sources, no conditions (tests
// compose them).
package status

// Effect is one status effect. Only this package's types are effects; a
// condition is a []Effect.
type Effect interface{ effect() }

// Ability is one of the six scores.
type Ability string

const (
	Str Ability = "str"
	Dex Ability = "dex"
	Con Ability = "con"
	Int Ability = "int"
	Wis Ability = "wis"
	Cha Ability = "cha"
)

// Roll is a kind of d20 roll.
type Roll string

const (
	Attack Roll = "attack"
	Save   Roll = "save"
	Check  Roll = "check"
)

// Side says whose roll it is: the holder's, or one made against the holder.
type Side string

const (
	ByHolder      Side = "by_holder"
	AgainstHolder Side = "against_holder"
)

// DamageType is a kind of damage.
type DamageType string

const (
	Bludgeoning DamageType = "bludgeoning"
	Piercing    DamageType = "piercing"
	Slashing    DamageType = "slashing"
	Fire        DamageType = "fire"
)

// Target says which d20 rolls an effect applies to. An empty field means
// any: Target{Roll: Attack, Side: ByHolder} covers every attack the holder
// makes, whatever the ability.
type Target struct {
	Roll    Roll
	Side    Side
	Ability Ability
}

// Covers reports whether an effect aimed at t applies to roll, the roll
// being made, described in full.
func (t Target) Covers(roll Target) bool {
	return (t.Roll == "" || t.Roll == roll.Roll) &&
		(t.Side == "" || t.Side == roll.Side) &&
		(t.Ability == "" || t.Ability == roll.Ability)
}

// Advantage on the rolls On covers.
type Advantage struct {
	On Target
}

// Disadvantage on the rolls On covers.
type Disadvantage struct {
	On Target
}

// AutoFail makes the rolls On covers fail without rolling.
type AutoFail struct {
	On Target
}

// SpeedZero sets the holder's speed to 0, whatever adds to it.
type SpeedZero struct{}

// Incapacitated means the holder can take no actions or reactions.
type Incapacitated struct{}

// AutoCrit turns a hit against the holder from within Within feet into a
// critical hit.
type AutoCrit struct {
	Within int
}

// RollBonus adds dice to the rolls On covers. Dice is a bare string ("1d4")
// for now; the toolkit has a dice type.
type RollBonus struct {
	On   Target
	Dice string
}

// AbilityBonus adds Amount to one ability score. A negative amount subtracts.
type AbilityBonus struct {
	Ability Ability
	Amount  int
}

// Resistance halves damage of one type taken by the holder.
type Resistance struct {
	Damage DamageType
}

// SpeedChange adds Feet to the holder's speed. A negative amount slows.
type SpeedChange struct {
	Feet int
}

func (Advantage) effect()     {}
func (Disadvantage) effect()  {}
func (AutoFail) effect()      {}
func (SpeedZero) effect()     {}
func (Incapacitated) effect() {}
func (AutoCrit) effect()      {}
func (RollBonus) effect()     {}
func (AbilityBonus) effect()  {}
func (Resistance) effect()    {}
func (SpeedChange) effect()   {}
