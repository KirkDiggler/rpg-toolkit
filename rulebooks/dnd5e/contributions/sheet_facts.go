// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package contributions

// Hand is what one of a member's hands holds, as its sheet answers it.
type Hand string

const (
	// HandEmpty is a hand with nothing equipped in it.
	HandEmpty Hand = "empty"
	// HandShield is a hand holding a shield.
	HandShield Hand = "shield"
	// HandWeapon is a hand holding a weapon.
	HandWeapon Hand = "weapon"
	// HandOther is a hand whose slot names an item that is neither a shield
	// nor a weapon, or one the inventory does not hold: something is there,
	// and the shape has no word for it.
	HandOther Hand = "other"
)

// SheetFacts is what a member's sheet says about it, read in one call, for
// the callers that hold a status game and ask its held statuses questions:
// the courier's fact makers in resolution and session's status reads. The
// sheet itself holds no game and reads no status; it only offers these
// facts, one type for both kinds of member, as [ClassLevels] is.
//
// A fact a sheet cannot establish is unknown, never a definite false or an
// empty value: a monster's stat block names an armor class, not a loadout,
// so whether it wears armor and what its hands hold are unknown for it.
//
// Its zero value is a sheet that answered nothing. The Numbers map is the
// caller's to keep or change.
type SheetFacts struct {
	// Armored is whether the member wears armor: armor, not a shield,
	// occupies its armor slot. Unknown for a monster.
	Armored Fact[bool]
	// Shield is whether the member has a shield in either hand. Known for
	// both kinds of member: a monster's answer is a known false, since its
	// stat block holds no loadout and any shield is already inside its
	// authored armor class.
	Shield Fact[bool]
	// ArmorClass is the sheet's own armor class, before any held status or
	// condition adds to it: the total of the sheet's SheetAC breakdown.
	ArmorClass int
	// Numbers is the member's own numbers, by the names a held status reads
	// them by ("<ability>_mod", "proficiency", and for a character
	// "<class>_level" and "level"): the sheet's Numbers.
	Numbers map[string]int
	// SpellSaveDC is the difficulty class of a save against the member's
	// spells; zero for a member that casts nothing, and for a monster.
	SpellSaveDC int
	// HitPoints is the member's current hit points.
	HitPoints int
	// MaxHitPoints is the member's maximum hit points.
	MaxHitPoints int
	// MainHand is what the main hand holds. Unknown for a monster.
	MainHand Fact[Hand]
	// OffHand is what the off hand holds. Unknown for a monster.
	OffHand Fact[Hand]
	// MainHandItem is the item id the main-hand slot names, known "" when the
	// hand is empty. Unknown for a monster.
	MainHandItem Fact[string]
	// OffHandItem is the item id the off-hand slot names, known "" when the
	// hand is empty. Unknown for a monster.
	OffHandItem Fact[string]
}
