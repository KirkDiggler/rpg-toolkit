// Package actions defines inert, serializable action declarations shared by
// D&D 5e content producers and resolution machines.
//
// Definitions contain no executable behavior or lifecycle. Producers author or
// assemble them, while resolution selects a machine from the populated profile.
//
// A description populates exactly one profile (attack, cast, sequence or
// effect), or none when its whole effect is its price
// ([Definition.OnlyItsPrice]): a cost that gives a turn slot (Action Surge:
// one more action) or banks capacity (Step of the Wind's Dash: her speed in
// movement). A cost that only charges is not a description.
package actions
