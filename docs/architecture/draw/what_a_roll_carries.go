package main

import "fmt"

const rollCarriesClaim = "A roll carries one contributions.Frame; a part's When reads four of its action facts through the rulebook's vocabulary, " +
	"and hand-written rules read most of the others directly."

const (
	abilityModifierField = "AbilityModifier"
	rollField            = "Roll"
)

func whatARollCarries() figure {
	const contributionsPath = dnd5ePath + "contributions"
	const notOffered, pairNotOffered, classNotOffered = 1, 2, 3
	f := figure{
		name: "what-a-roll-carries", file: "docs/architecture/draw/what_a_roll_carries.go",
		claim: rollCarriesClaim, width: 1320, height: 600,
	}
	f.band(4, 10, 20, 700, 560, "", "WHAT A ROLL CARRIES", contributionsPath)
	f.band(2, 760, 20, 550, 560, "", "WHO READS IT", "")

	frame := box{ref: typeRef{contributionsPath, "Frame"}, layer: 4, x: 25, y: 70, w: 300, nameWidth: 140, rows: []row{
		{name: "Actor"}, {name: "ActorClassLevels", flag: classNotOffered}, {name: "Target"}, {name: "Action", tone: "t4"},
		{name: "Pairs", tone: "t4"}, {name: "Complete"}, {name: "Held"}, {name: "HeldEffects"},
	}}
	action := box{ref: typeRef{contributionsPath, "ActionFacts"}, layer: 4, x: 365, y: 70, w: 330, nameWidth: 128, rows: []row{
		{name: rollField}, {name: abilityField}, {name: "Melee"}, {name: "WeaponPool"},
		{name: "Advantage", flag: notOffered}, {name: abilityModifierField, flag: notOffered}, {name: "Weapon", flag: notOffered},
		{name: "WeaponSlot", flag: notOffered}, {name: "Finesse", flag: notOffered}, {name: "RangedWeapon", flag: notOffered},
		{name: "TwoHanded", flag: notOffered}, {name: "OffHandWeapon", flag: notOffered}, {name: "OffHandAttack", flag: notOffered},
		{name: "Opportunity"},
	}}
	pair := box{ref: typeRef{contributionsPath, "PairFacts"}, layer: 4, x: 365, y: 420, w: 330, nameWidth: 128, rows: []row{
		{name: "From"}, {name: "To"}, {name: "DistanceCells", flag: pairNotOffered}, {name: "Stance", flag: pairNotOffered},
		{name: "Sees", flag: pairNotOffered},
	}}
	vocabulary := box{kind: noteBox, title: "Facts a part's When can read", layer: 2, x: 790, y: 70, w: 510, nameWidth: 150, rows: []row{
		{name: "action.ability", value: "effects.FactAbility"},
		{name: "action.melee", value: "effects.FactMelee"},
		{name: "action.weapon_pool", value: "effects.FactWeaponPool"},
		{name: "action.opportunity", value: "effects.FactOpportunity"},
	}}
	direct := box{kind: noteBox, title: "Not offered to a When; read by hand-written rules", layer: 2, x: 790, y: 230, w: 510, nameWidth: 125, rows: []row{
		{name: rollField, value: "attack roll rules: attackRollRule, isAttackRoll"},
		{name: "Advantage", value: "sneak attack"},
		{name: abilityModifierField, value: "two-weapon fighting"},
		{name: "Weapon", value: "dueling, great weapon, martial arts, shillelagh"},
		{name: "WeaponSlot", value: "shillelagh"},
		{name: "Finesse", value: "sneak attack"},
		{name: "RangedWeapon", value: "archery, dueling, great weapon, sneak attack"},
		{name: "TwoHanded", value: "dueling, great weapon"},
		{name: "OffHandWeapon", value: "dueling"},
		{name: "OffHandAttack", value: "two-weapon fighting"},
		{name: "DistanceCells", value: "prone, protection, pack tactics, sneak attack"},
		{name: "Stance", value: "pack tactics, sneak attack"},
		{name: "Sees", value: "faerie fire's held rule"},
		{name: "ActorClassLevels", value: "brutal critical, sneak attack, martial arts"},
	}}
	f.boxes = []box{frame, action, pair, vocabulary, direct}

	f.curve(frame.right(3), action.titleLeft(), "4")
	f.curve(frame.right(4), pair.titleLeft(), "4")

	readAs := func(from, to int) {
		p, q := action.right(from), vocabulary.left(to)
		mid := (p.x + q.x) / 2
		f.path(fmt.Sprintf("M%d %d C%d %d,%d %d,%d %d", p.x, p.y, mid, p.y, mid, q.y, q.x-arrowSize, q.y), "2", p, q, right, dashedLine)
	}
	readAs(1, 0)
	readAs(2, 1)
	readAs(3, 2)
	readAs(13, 3)
	f.label(712, 100, "read as", "2")
	return f
}
