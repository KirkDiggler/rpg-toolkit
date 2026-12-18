package main

import "fmt"

const asDataClaim = "A condition written as data is a definition library of parts, benefit sets and definitions; " +
	"it is compiled, bound to a keeper and a receiver, checked against its holders, and lands as linked effects. Two of the six wished files load."

func aConditionAsData() figure {
	const (
		ownRefMissing = 1
		noArmorClass  = 2
		noPairFact    = 3
		noUseOrGiver  = 4
		noClassDice   = 5
		refused       = "refused at "
	)
	f := figure{
		name: "a-condition-as-data", file: "docs/architecture/draw/a_condition_as_data.go",
		claim: asDataClaim, width: 1320, height: 990,
	}
	f.band(3, 10, 20, 1300, 330, "", "THE AUTHORED FORMAT", "conditions/definition.go")
	f.band(1, 10, 365, 1300, 345, "", "FROM A FILE TO A HELD CONDITION", "")
	f.band(2, 10, 725, 1300, 245, "", "THE SIX WISHED FILES", "conditions/testdata/wished")

	library := box{ref: typeRef{conditionsPath, "DefinitionLibrary"}, layer: 3, x: 30, y: 70, w: 460, nameWidth: 110, rows: []row{
		{name: "Parts", tone: "t3"}, {name: "BenefitSets"}, {name: "Definitions", tone: "t3"},
	}}
	template := box{ref: typeRef{dnd5ePath + "effects", "PartTemplate"}, layer: 3, x: 30, y: 210, w: 460, nameWidth: 110, rows: []row{
		{name: kindField}, {name: paramsField}, {name: guardField}, {name: amountField},
	}}
	definition := box{ref: typeRef{conditionsPath, "EffectDefinition"}, layer: 3, x: 560, y: 70, w: 340, nameWidth: 110, rows: []row{
		{name: displayNameField}, {name: coordinatorField, tone: "t3"}, {name: maintenanceField, tone: "t3"}, {name: "Benefits", tone: "t3"},
	}}
	selection := box{ref: typeRef{conditionsPath, "PartSelection"}, layer: 3, x: 970, y: 70, w: 320, nameWidth: 70, rows: []row{
		{name: keyField}, {name: "Part"}, {name: setField},
	}}
	role := box{kind: constantsBox, ref: typeRef{conditionsPath, "DefinitionRole"}, layer: 3, x: 560, y: 230, w: 340, nameWidth: 160, rows: []row{
		{name: "DefinitionUser"}, {name: "DefinitionRecipient"},
	}}

	steps := box{kind: noteBox, title: "The steps, each a function in conditions", layer: 1, x: 30, y: 415, w: 620, nameWidth: 190, rows: []row{
		{name: "CompileDefinitions", value: "checks the whole file, or refuses it"},
		{name: "BindDefinition", value: "picks the keeper; one receiver record"},
		{name: "PrepareApplication", value: "checks every holder, attaches nothing"},
		{name: "CreateApplication", value: "the giving's own record, on the keeper"},
		{name: "CreateRecipient", value: "the receiver's record"},
	}}
	recipient := box{ref: typeRef{conditionsPath, "RecipientSpec"}, layer: 1, x: 30, y: 575, w: 620, nameWidth: 190, rows: []row{
		{name: memberIDField}, {name: refField, flag: ownRefMissing}, {name: "Parts"}, {name: "Lifetime"},
	}}
	requires := box{kind: noteBox, title: "What CompileDefinitions requires", layer: 1, x: 700, y: 415, w: 590, nameWidth: 150, rows: []row{
		{name: "the file", value: "parts and definitions; no unknown word"},
		{name: "a definition", value: "an id and a name"},
		{name: "coordinator", value: "user or recipient"},
		{name: "maintenance", value: "at least one maintenance part"},
		{name: "a selection", value: "a key, and one part or one set"},
		{name: concentrationKind, value: "at most one part claims it"},
		{name: "an end_on part", value: "a beat and a reason"},
	}}

	wished := box{kind: noteBox, title: "report.txt: whole file", layer: 2, x: 30, y: 775, w: 1260, nameWidth: 190, rows: []row{
		{name: "dodging", value: "loads"},
		{name: "reckless_attack", value: "loads"},
		{name: "guiding_bolt", value: refused + `"of"; its part "used-up" is refused at "end_when_used"`, flag: noUseOrGiver},
		{name: "prone", value: refused + `"pair.actor_adjacent"`, flag: noPairFact},
		{name: "shield_of_faith", value: refused + `"armor_class"`, flag: noArmorClass},
		{name: "sneak_attack", value: refused + `"dice_by_class_level"`, flag: noClassDice},
	}}
	f.boxes = []box{library, template, definition, selection, role, steps, recipient, requires, wished}

	p, q := library.left(0), template.titleLeft()
	f.path(fmt.Sprintf("M%d %d H18 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "3", p, q, right, "")
	f.curve(library.right(2), definition.titleLeft(), "3")
	f.curve(definition.right(2), selection.titleLeft(), "3")
	f.curve(definition.right(3), selection.titleLeft(), "3")
	p, q = definition.left(1), role.titleLeft()
	f.path(fmt.Sprintf("M%d %d H530 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "3", p, q, right, "")
	return f
}
