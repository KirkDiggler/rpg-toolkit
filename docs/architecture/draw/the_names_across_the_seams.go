package main

const seamsClaim = "A rulebook name is written in a site file as a string an author chooses, saved as that string or as the ref's own, and sent on the wire as a typed enum or a string ref."

func theNamesAcrossTheSeams() figure {
	const spec = dnd5ePath + "encounter/dungeonspec"
	f := figure{name: "the-names-across-the-seams", file: "docs/architecture/draw/the_names_across_the_seams.go", claim: seamsClaim, width: 1260, height: 716}
	f.band(5, 10, 10, 1240, 130, "", "THE WIRE", "rpg-api-protos")
	f.band(4, 10, 160, 1240, 130, "", "JSON, AS A REF IS SAVED", "core/ref.go")
	f.band(3, 10, 310, 1240, 250, "", "A SITE FILE, AS AN AUTHOR WRITES IT", spec)
	f.band(2, 10, 580, 1240, 120, "", "THE RULEBOOK", "rulebooks/dnd5e/refs")

	wire := box{kind: noteBox, title: "What crosses to rpg-api and back", layer: 5, x: 30, y: 56, w: 1200, nameWidth: 120, rows: []row{
		{name: "Typed enums", value: "Weapon, Tool and Spell, among others, in dnd5e/api/v1alpha1/enums.proto; Armor again in v1alpha2"},
		{name: "String refs", value: "proto fields named *_ref: a rulebook name as module:type:id, or another module's"},
	}}
	saved := box{kind: noteBox, title: "A *core.Ref in JSON", layer: 4, x: 30, y: 206, w: 1200, nameWidth: 120, rows: []row{
		{name: "MarshalJSON", value: "writes the string module:type:id"},
		{name: "UnmarshalJSON", value: "reads that string, or an object with the three fields"},
	}}
	approach := box{ref: typeRef{spec, "ApproachSpec"}, layer: 3, x: 30, y: 356, w: 400, nameWidth: 90, rows: []row{
		{name: abilityField}, {name: "Tool", flag: 1}, {name: "DC"}, {name: keyField},
	}}
	prop := box{ref: typeRef{spec, "RoomPropBinding"}, layer: 3, x: 450, y: 356, w: 330, nameWidth: 80, rows: []row{
		{name: "Item", flag: 1}, {name: "Count"},
	}}
	monster := box{ref: typeRef{spec, "RoomMonsterSource"}, layer: 3, x: 800, y: 356, w: 430, nameWidth: 150, rows: []row{
		{name: refField}, {name: "AppearanceRef", flag: 2}, {name: "DefaultActivityRef", flag: 2},
	}}
	door := box{ref: typeRef{spec, "RoomWallDoor"}, layer: 3, x: 30, y: 496, w: 330, nameWidth: 80, rows: []row{
		{name: "AssetRef", flag: 3},
	}}
	rulebook := box{kind: noteBox, title: "Every rulebook name", layer: 2, x: 30, y: 626, w: 1200, nameWidth: 120, rows: []row{
		{name: "refs", value: "dnd5e:<type>:<id>, returned by an accessor in rulebooks/dnd5e/refs"},
	}}
	f.boxes = []box{wire, saved, approach, prop, monster, door, rulebook}

	f.path("M30 70 H19 V220 H23", "4", wire.titleLeft(), saved.titleLeft(), right, "")
	f.label(34, 150, "rpg-api maps a typed enum to a ref's id; ByID finds the ref", "4")
	f.path("M30 370 H19 V640 H23", "2", approach.titleLeft(), rulebook.titleLeft(), right, "")
	f.label(34, 574, "names a rulebook tool, or a custom item's plain id", "2")
	f.path("M615 432 V633", "2", prop.bottom(165), rulebook.top(585), down, "")
	f.label(625, 574, "names a rulebook item or a site item", "2")
	f.path("M1230 370 H1241 V640 H1237", "2", monster.titleRight(), rulebook.titleRight(), left, "")
	f.label(1000, 574, "names a rulebook monster", "2")
	return f
}
