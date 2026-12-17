package main

const aRefClaim = "A ref is a module, a type and an id; a string that does not parse is refused; and the rulebook writes each of its names once, as an accessor that returns one ref."

func aRef() figure {
	f := figure{name: "a-ref", file: "docs/architecture/draw/a_ref.go", claim: aRefClaim, width: 1260, height: 480}
	f.band(1, 10, 10, 1240, 200, "", "THE SHAPE OF A NAME", "core/ref.go")
	f.band(2, 10, 228, 1240, 236, "", "THE RULEBOOK'S NAMES, EACH WRITTEN ONCE", "rulebooks/dnd5e/refs")

	shape := box{ref: typeRef{corePath, refField}, layer: 1, x: 30, y: 62, w: 360, nameWidth: 90, rows: []row{
		{name: moduleField}, {name: typeField}, {name: "ID"},
	}}
	example := box{kind: exampleBox, ref: typeRef{corePath, refField}, layer: 1, x: 430, y: 62, w: 320, nameWidth: 85, rows: []row{
		{name: moduleField, value: `"dnd5e"`}, {name: typeField, value: `"tools"`}, {name: "ID", value: `"thieves-tools"`},
	}}
	refused := box{kind: noteBox, title: "What ParseString refuses", layer: 1, x: 790, y: 62, w: 440, nameWidth: 85, rows: []row{
		{name: "Nothing", value: "an empty string"},
		{name: "Too few", value: "fewer than 3 parts"},
		{name: "Too many", value: "more than 4 parts"},
		{name: "A bad part", value: "empty, or outside letters, digits, _ and dash"},
	}}
	minted := box{kind: noteBox, title: "rulebooks/dnd5e/refs, a leaf package that imports only core", layer: 2, x: 30, y: 280, w: 780, nameWidth: 110, rows: []row{
		{name: moduleField, value: `core.Module "dnd5e"; every ref the package mints carries it`},
		{name: "Types", value: "a constant of core.Type per type in module.go, one beside its namespace"},
		{name: "Names", value: "one unexported *core.Ref per name, built once at load"},
		{name: "Access", value: "one method per name, as in refs.Tools.ThievesTools()"},
	}}
	noNamespace := box{kind: noteBox, title: "Types that name no namespace", layer: 2, x: 830, y: 280, w: 420, nameWidth: 100, rows: []row{
		{name: "equipment", value: "a type constant no accessor mints", flag: 1},
		{name: "resources", value: "minted in character/character.go:777", flag: 1},
	}}
	grouped := box{kind: exampleBox, ref: typeRef{corePath, refField}, title: "core.Ref, its id in two parts", layer: 2, x: 830, y: 356, w: 420, nameWidth: 85, rows: []row{
		{name: moduleField, value: `"dnd5e"`}, {name: typeField, value: `"props"`}, {name: "ID", value: `"plushie:skeleton-dog"`},
	}}
	f.boxes = []box{shape, example, refused, minted, noNamespace, grouped}

	f.curve(shape.titleRight(), example.titleLeft(), "4")
	f.path("M790 76 H757", "3", refused.titleLeft(), example.titleRight(), left, dashedLine)
	f.path("M30 294 H19 V76 H23", "4", minted.titleLeft(), shape.titleLeft(), right, dashedLine)
	f.label(34, 200, "each accessor returns one *core.Ref", "4")
	return f
}
