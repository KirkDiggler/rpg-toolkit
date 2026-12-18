package main

import "fmt"

const threeWaysClaim = "The registry's entry decides how a condition is written: by hand as its own Go type, as a fixed list of parts, " +
	"or as its own machine recipe; each way saves in a different shape."

const (
	conditionsPath      = dnd5ePath + "conditions"
	runtimeField        = "Runtime"
	bindingsField       = "Bindings"
	initialField        = "Initial"
	statesField         = "States"
	recipeType          = "Recipe"
	partDeclarationType = "PartDeclaration"
	trackersField       = "Trackers"
)

func threeWaysAConditionIsWritten() figure {
	const machinePath = "mechanics/effects/machine"
	f := figure{
		name: "three-ways-a-condition-is-written", file: "docs/architecture/draw/three_ways_a_condition_is_written.go",
		claim: threeWaysClaim, width: 1260, height: 920,
	}
	f.band(5, 10, 20, 1240, 240, "", "THE REGISTRY'S ENTRY", "registry.go: descriptors")
	f.band(1, 10, 275, 340, 625, "1", "BY HAND", "Reckless Attack")
	f.band(2, 360, 275, 370, 625, "2", "A LIST OF PARTS", "Poisoned")
	f.band(3, 740, 275, 510, 625, "3", "ITS OWN RECIPE", "Raging")

	ways := box{kind: noteBox, title: "Which way an entry is written", layer: 5, x: 30, y: 70, w: 570, nameWidth: 170, rows: []row{
		{name: "composition set", value: "its own recipe: Raging"},
		{name: "linked, with parts", value: "a list of parts: Blessed, Baned, Poisoned, Dodging"},
		{name: "linked, no parts", value: "authored records: Linked effects"},
		{name: "neither", value: "by hand: the other 36 types"},
	}}
	entry := box{ref: typeRef{conditionsPath, "descriptor"}, layer: 5, x: 640, y: 80, w: 590, nameWidth: 110, rows: []row{
		{name: "ref"}, {name: "display", flag: 2}, {name: "composition", tone: "t3"}, {name: "linked"},
		{name: "load", tone: "t1"}, {name: "linkedParts", tone: "t2"},
	}}

	reckless := box{ref: typeRef{conditionsPath, "RecklessAttackCondition"}, layer: 1, x: 25, y: 315, w: 310, nameWidth: 125, rows: []row{
		{name: memberIDField}, {name: "subscriptionIDs"}, {name: "bus"},
	}}
	recklessData := box{ref: typeRef{conditionsPath, "RecklessAttackData"}, layer: 1, x: 25, y: 600, w: 310, nameWidth: 90, rows: []row{
		{name: refField, flag: 1}, {name: memberIDField},
	}}
	itself := box{kind: noteBox, title: "What Reckless Attack does itself", layer: 1, x: 25, y: 720, w: 310, nameWidth: 70, rows: []row{
		{name: "Apply", value: "subscribes 1 chain, 2 topics"},
		{name: "Remove", value: "unsubscribes its kept ids"},
		{name: "ends", value: "turn_start, rest"},
		{name: "answers", value: "its attacks, attacks on it"},
	}}

	part := box{ref: typeRef{dnd5ePath + "effects", partDeclarationType}, layer: 2, x: 375, y: 315, w: 340, nameWidth: 90, rows: []row{
		{name: keyField}, {name: kindField}, {name: paramsField}, {name: guardField}, {name: amountField}, {name: endScopeField},
	}}
	linkedData := box{ref: typeRef{conditionsPath, "LinkedConditionData"}, layer: 2, x: 375, y: 600, w: 340, nameWidth: 90, rows: []row{
		{name: refField}, {name: memberIDField}, {name: "Role"}, {name: bindingsField, flag: 4}, {name: runtimeField},
	}}

	definition := box{ref: typeRef{conditionsPath, "compositionDefinition"}, layer: 3, x: 760, y: 315, w: 470, nameWidth: 110, rows: []row{
		{name: "ref"}, {name: "display"}, {name: "bind", tone: "t3"}, {name: "validateState"},
	}}
	bound := box{ref: typeRef{conditionsPath, "boundComposition"}, layer: 3, x: 760, y: 460, w: 470, nameWidth: 110, rows: []row{
		{name: "bindings"}, {name: "recipe", tone: "t3"},
	}}
	recipe := box{ref: typeRef{machinePath, recipeType}, layer: 3, x: 760, y: 565, w: 470, nameWidth: 110, rows: []row{
		{name: refField}, {name: "Stacks"}, {name: initialField}, {name: bagField}, {name: trackersField}, {name: statesField, flag: 3},
	}}
	composed := box{ref: typeRef{conditionsPath, "ComposedData"}, layer: 3, x: 760, y: 750, w: 470, nameWidth: 110, rows: []row{
		{name: refField}, {name: memberIDField}, {name: "Origin"}, {name: bindingsField}, {name: runtimeField, flag: 4},
	}}
	f.boxes = []box{ways, entry, reckless, recklessData, itself, part, linkedData, definition, bound, recipe, composed}

	// The entry's load builds the hand-written type: a relationship about that row.
	p, q := entry.left(4), reckless.top(155)
	f.path(fmt.Sprintf("M%d %d H%d V%d", p.x, p.y, q.x, q.y-arrowSize), "1", p, q, down, dashedLine)
	f.label(150, 216, "loaderOf[RecklessAttackCondition]", "1")

	// The fixed parts are held by the entry's linkedParts field.
	p, q = entry.left(5), part.top(170)
	f.path(fmt.Sprintf("M%d %d H%d V%d", p.x, p.y, q.x, q.y-arrowSize), "2", p, q, down, "")

	// The recipe way: the entry's composition holds the definition; bind names
	// the bound shape; the bound shape holds the machine recipe.
	f.hook(entry.right(2), definition.titleRight(), "3", 14)
	f.hook(definition.right(2), bound.titleRight(), "3", 14)
	f.hook(bound.right(1), recipe.titleRight(), "3", 14)

	// What each hand-written type writes when it is saved.
	p, q = reckless.titleRight(), recklessData.titleRight()
	f.path(fmt.Sprintf("M%d %d H352 V%d H%d", p.x, p.y, q.y, q.x+arrowSize), "4", p, q, left, dashedLine)
	f.label(205, 590, "ToJSON / loadJSON", "4")

	// The saved list of parts must equal the entry's fixed list.
	p, q = linkedData.left(3), part.titleLeft()
	f.path(fmt.Sprintf("M%d %d H364 V%d H%d", p.x, p.y, q.y, q.x-arrowSize), "4", p, q, right, dashedLine)
	f.label(385, 505, "Bindings.Parts must equal", "4")
	f.label(385, 520, "the entry's linkedParts", "4")
	return f
}
