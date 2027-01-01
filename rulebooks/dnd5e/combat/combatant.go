// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// ApplyDamageInput contains parameters for applying damage to a combatant.
// Supports multiple damage instances for attacks with multiple damage types
// (e.g., flametongue sword deals slashing + fire).
type ApplyDamageInput struct {
	// Instances contains individual damage amounts per type.
	// Each instance is applied separately so resistance can work per-type.
	Instances []DamageInstance

	// IsCritical indicates if this damage came from a critical hit.
	// Some features react differently to crits (e.g., Uncanny Dodge can't reduce crit damage from certain sources).
	IsCritical bool
}

// DamageInstance represents a single damage amount with its type.
// Multiple instances allow mixed-type damage (fire + slashing).
type DamageInstance struct {
	// Amount is the damage to apply (after modifiers, before resistance)
	Amount int

	// Type is the damage type (slashing, fire, etc.)
	// This is a string to avoid circular imports with the damage package.
	Type string
}

// ApplyDamageResult contains the outcome of applying damage.
type ApplyDamageResult struct {
	// TotalDamage is the sum of all damage applied
	TotalDamage int

	// CurrentHP is the combatant's HP after damage
	CurrentHP int

	// DroppedToZero is true if this damage reduced HP to 0
	DroppedToZero bool

	// PreviousHP is the HP before damage was applied
	PreviousHP int
}

// Member is what an effect may ASK a participant, and it is named for where
// one comes from: [github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx.Cast]
// hands out this surface and nothing wider.
//
// # Every method is a question
//
// There is no way to write through this interface, and that is the whole point
// of its existing. The read law says an effect reads the world, the other
// participants, and itself through the cast; the write law says an effect never
// mutates a sheet it does not own — it publishes, and the owning keeper applies.
// The second law was true by convention and unenforced: a cast member is the
// SAME object the keeper mutates, so any rule holding one could have called
// ApplyDamage on it. Now the compiler holds that line, and a rule author does
// not have to remember it.
//
// # It is not the keeper's view
//
// [Combatant] is. ApplyDamage and IsDirty are one responsibility — the write,
// and the bookkeeping that decides whether the sheet gets persisted — and it
// belongs to whoever owns the sheet. A rule reading a participant has no
// business with either, which is why neither is here.
//
// MarkClean sat beside them until rpg-project#319 Phase 6 and does not any
// more: nothing ever called it. resolve.go READS IsDirty to decide what to
// hand back and never clears it, so the clearing half was a contract with no
// second party — a host that persists a sheet is free to decide for itself
// when the sheet is clean.
//
// # Widening it is the escape, and it is pinned
//
// A cast member aliases the live sheet, so a type assertion back to a writer
// surface would restore everything this interface withholds, and
// TestNothingWidensACastMember refuses every one.
type Member interface {
	// GetID returns the combatant's unique identifier
	GetID() string

	// GetHitPoints returns current HP
	GetHitPoints() int

	// GetMaxHitPoints returns maximum HP
	GetMaxHitPoints() int

	// There is no AC question here. Armour class is the sheet's (SheetAC on a
	// character or monster) plus the held statuses the courier adds; a stored
	// number on the member would be a copy nobody refreshes.

	// HasShieldEquipped reports whether this combatant is carrying a shield.
	//
	// A MONSTER ANSWERS FALSE, and that is an answer rather than a gap. A
	// monster has no equipment slots to read: whatever defence its shield
	// gives is already inside the stat block AC its author wrote,
	// and nothing else about the sheet changes because it is holding one. The
	// rule that asks this question — Fighting Style (Protection)'s reaction —
	// is a character feature, so false is the correct answer for a monster
	// rather than a placeholder for one nobody has written.
	HasShieldEquipped() bool

	// CanReact reports whether this combatant's action economy has a reaction
	// left to spend.
	//
	// BOTH KINDS ANSWER FROM A REAL METER, and a monster's is the newer half.
	// It answered an unconditional true until 2026-09-11, on the reasoning
	// that a monster had no action economy to refuse with and its reacting
	// condition's own once-per-turn flag was meter enough. Dissonant Whispers
	// broke that: it spends a monster's reaction from outside any condition
	// the monster carries, and a flag on one reactor cannot see it. So a
	// monster keeps a reaction of its own, and since 2026-11-26
	// (rpg-project#1131) it is one slot of the turn's account its sheet holds,
	// given back at the start of its own turn. This question is the single
	// gate every reacting rule asks of either kind.
	//
	// A CHARACTER WITH NO FIGHT AROUND IT ALSO ANSWERS FALSE, which is the same
	// answer it gives today: a sheet outside combat carries no action economy
	// and reports zero of every slot, and a reaction cannot be spent out of the
	// turn order that grants it.
	CanReact() bool

	// AbilityScores returns all ability scores for attack/damage calculations
	AbilityScores() shared.AbilityScores

	// ProficiencyBonus returns the proficiency bonus for attack calculations
	ProficiencyBonus() int

	// PassivePerception returns the combatant's passive Perception score
	// (10 + Perception modifier, or a monster's fixed sense value). This is a
	// rulebook computation — callers (e.g. the encounter SDK's observer-set
	// gathering for Hide) must call this accessor rather than inlining the
	// 10+WIS+proficiency formula themselves. It says zero when the
	// combatant's held statuses cannot be read, which a caller using it as
	// the number to beat reads as blindness: the character and the monster
	// each answer ReadPassivePerception() (int, error), which every caller
	// moves to so it refuses in words, and then this method goes.
	PassivePerception() int
}

// Combatant represents an entity that can take damage in combat.
// Both Character and Monster implement this interface.
//
// It is [Member] plus the three methods only a sheet's KEEPER may reach: the
// damage write, and the dirty bookkeeping that decides whether the sheet is
// persisted. Resolution holds combatants because it applies damage and builds
// the dirty set; the cast hands out Members because a rule does neither.
type Combatant interface {
	Member

	// ApplyDamage reduces HP by the damage amount(s).
	// HP cannot go below 0.
	ApplyDamage(ctx context.Context, input *ApplyDamageInput) *ApplyDamageResult

	// IsDirty returns true if the combatant has been modified since last save
	IsDirty() bool
}
