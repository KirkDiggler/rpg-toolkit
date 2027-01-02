// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// ActivateCheck is the check an activation made before what it gives landed
// (a Hide's Stealth against the watchers), as the rules rolled and ruled it
// ([resolution.ActivationOutcome.Check]). Nothing here is computed: who
// watched, each watcher's number and whether it was beaten are resolution's.
type ActivateCheck struct {
	// Checker is who rolled: the activation's actor.
	Checker string
	// Skill is the rulebook's word for the skill rolled ("stealth").
	Skill string
	// Roll is the d20 face kept, and Total the check's total.
	Roll, Total int
	// Calculation is the sourced arithmetic of the check.
	Calculation *RollCalculation
	// DC is the number the check stood against, for a check against a DC;
	// zero against watchers.
	DC int
	// Verdicts are the check against each watcher, in the rules' order;
	// empty against a DC and when nobody watches.
	Verdicts []CheckVerdict
	// Passed is whether what the activation gives landed.
	Passed bool
}

// activationCheckRecord is the rules' check as the activation's beat records
// it ([encounter.RecordActivationInput.Check]), told to the checker alone
// (rpg-project#2028): a roll is the roller's, and the table reads what it
// gave. Nil for an activation that made no check.
func activationCheckRecord(check *resolution.CheckMade) *encounter.ActivationCheck {
	if check == nil {
		return nil
	}
	record := &encounter.ActivationCheck{
		Checker: encounter.MemberID(check.Checker), Skill: string(check.Skill),
		ToldTo: encounter.CheckToldChecker,
		Roll:   check.Roll, Total: check.Total, Calculation: rollCalculationFor(check.Calculation),
		DC: check.DC, Passed: check.Passed,
	}
	for _, v := range check.Against {
		record.Verdicts = append(record.Verdicts, encounter.CheckVerdict{
			Watcher: encounter.MemberID(v.Watcher), DC: v.DC, Beaten: v.Beaten,
		})
	}
	return record
}

// activateCheckOf is the recorded check on the verb's output, nil for none.
func activateCheckOf(record *encounter.ActivationCheck) *ActivateCheck {
	if record == nil {
		return nil
	}
	out := &ActivateCheck{
		Checker: string(record.Checker), Skill: record.Skill,
		Roll: record.Roll, Total: record.Total, Calculation: sessionRollCalculationFor(record.Calculation),
		DC: record.DC, Passed: record.Passed,
	}
	for _, v := range record.Verdicts {
		out.Verdicts = append(out.Verdicts, CheckVerdict{
			Watcher: Party{Kind: PartyMember, ID: string(v.Watcher)}, DC: v.DC, Beaten: v.Beaten,
		})
	}
	return out
}
