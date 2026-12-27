package main

const saveAskedClaim = "Statuses ask and the courier rolls; a hit-based status asks only on positive damage that does not drop its holder to zero."

func aSaveAskedByAStatus() figure {
	const rs = dnd5ePath + "resolution"
	const en = dnd5ePath + "encounter"
	const ss = dnd5ePath + "session"
	f := figure{name: "a-save-asked-by-a-status", file: "docs/architecture/draw/a_save_asked_by_a_status.go", claim: saveAskedClaim, width: 1260, height: 1030}
	f.band(4, 10, 20, 1240, 614, "", "THE STATUS ASKS; THE COURIER ROLLS", "")
	f.band(5, 10, 650, 1240, 360, "", "RECORD THE ROLL, THEN READ THE STORY", "")
	strike := box{ref: typeRef{rs, "StrikeInput"}, layer: 4, x: 30, y: 67, w: 215, nameWidth: 77, rows: []row{{name: rollerField}}}
	boundary := box{ref: typeRef{rs, "BoundaryInput"}, layer: 4, x: 30, y: 163, w: 215, nameWidth: 77, rows: []row{{name: rollerField}}}
	conc := box{kind: noteBox, title: "concentrating asks", layer: 4, x: 280, y: 67, w: 330, nameWidth: 70, rows: []row{
		{name: "On", value: "hurt: heard by its holder"}, {name: "Asks", value: "the holder, CON unless named"},
		{name: "DC", value: "10, or half the damage, higher"},
	}}
	part := box{kind: noteBox, title: "an end-on-save status asks", layer: 4, x: 280, y: 222, w: 330, nameWidth: 70, rows: []row{
		{name: "On", value: "its holder's turn end, or a hit"}, {name: "Asks", value: "its named ability and DC"},
	}}
	door := box{ref: typeRef{rs, "doorSave"}, layer: 4, x: 662, y: 140, w: 286, nameWidth: 105, rows: []row{
		{name: "Saver"}, {name: abilityField}, {name: "DC"}, {name: "By"}, {name: "Dice"},
	}}
	back := box{kind: noteBox, title: "Fired back", layer: 4, x: 990, y: 140, w: 228, nameWidth: 75, rows: []row{
		{name: "Subject", value: "save_result"}, {name: "With", value: "for, save"}, {name: "At", value: "its asker"},
	}}
	ends := box{kind: noteBox, title: "On the answer", layer: 4, x: 662, y: 380, w: 556, nameWidth: 128, rows: []row{
		{name: "Its own ending", value: "a failed concentration save ends concentrating"},
		{name: "With it", value: "everything carrying its link ends"},
	}}
	limit := box{kind: noteBox, title: "On damage", layer: 4, x: 30, y: 538, w: 780, nameWidth: 128, rows: []row{
		{name: "Ask only if", value: "positive damage to the holder, without a drop to zero"},
		{name: "Courier", value: "a save a status asked can pause on an offer at its die", flag: 1},
	}}
	output := box{ref: typeRef{rs, "SaveToTell"}, layer: 5, x: 30, y: 700, w: 335, nameWidth: 99, rows: []row{{name: "Source"}, {name: saveField}}}
	tell := box{ref: typeRef{en, "TellSavedInput"}, layer: 5, x: 446, y: 700, w: 354, nameWidth: 86, rows: []row{{name: "Saved"}}}
	read := box{ref: typeRef{ss, "SaveResult"}, layer: 5, x: 884, y: 700, w: 334, nameWidth: 95, rows: []row{
		{name: "Saver"}, {name: abilityField}, {name: "Source"}, {name: "Roll"},
	}}
	ordinary := box{kind: noteBox, title: "Ordinary save", layer: 5, x: 30, y: 850, w: 575, nameWidth: 101, rows: []row{
		{name: "Recorded", value: "for the saver and those who see them"},
		{name: "Shared view", value: "also read through party friends' stories"},
	}}
	concentrate := box{kind: noteBox, title: "Concentration", layer: 5, x: 640, y: 850, w: 578, nameWidth: 93, rows: []row{
		{name: "Roll", value: "in a check or a break, not Saved"}, {name: "Recorded", value: "for the whole encounter"},
	}}
	f.boxes = []box{strike, boundary, conc, part, door, back, ends, limit, output, tell, read, ordinary, concentrate}
	f.curve(strike.titleRight(), conc.titleLeft(), "4")
	f.curve(boundary.titleRight(), part.titleLeft(), "4")
	f.curve(conc.titleRight(), door.titleLeft(), "4")
	f.curve(part.titleRight(), point{door.x, door.y + 19}, "4")
	f.curve(door.titleRight(), back.titleLeft(), "4")
	f.curve(point{back.x + back.w/2, back.y + 70}, ends.titleRight(), "4")
	f.curve(output.titleRight(), tell.titleLeft(), "4")
	f.curve(tell.titleRight(), read.titleLeft(), "4")
	return f
}
