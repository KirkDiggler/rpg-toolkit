// Package effects is the leaf: a status effect is a named set of changes to
// counters a rulebook defines.
//
// It does not know what a counter means. Strength, armor class and advantage
// are the rulebook's words; the leaf only adds them up.
package effects

// Counter is a name a rulebook gives to a number it keeps: "str", "ac".
type Counter string

// Change adds Amount to one counter. A negative amount subtracts.
type Change struct {
	Counter Counter
	Amount  int
}

// Effect is a named status effect: the changes it makes while it is held.
type Effect struct {
	Name    string
	Changes []Change
}

// Total is what the held effects add to one counter.
func Total(counter Counter, held ...Effect) int {
	sum := 0
	for _, e := range held {
		for _, c := range e.Changes {
			if c.Counter == counter {
				sum += c.Amount
			}
		}
	}
	return sum
}
