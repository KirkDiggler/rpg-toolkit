package main

const courierRollsClaim = "A status asks a save as a step and the courier rolls it, then fires the result back at the status " +
	"that asked; a missing fact refuses the firing, through an effect or an ending."

func theCourierRollsWhatAStatusAsks() figure {
	const rs = dnd5ePath + "resolution"
	f := figure{
		name: "the-courier-rolls-what-a-status-asks", file: "docs/architecture/draw/the_courier_rolls_what_a_status_asks.go",
		claim: courierRollsClaim, width: 1260, height: 430,
	}
	f.band(1, 10, 20, 400, 225, "", "THE STATUS ASKS", statusPackage)
	f.band(4, 420, 20, 830, 225, "", "THE COURIER ROLLS AND FIRES BACK", rs)
	f.band(5, 10, 260, 1240, 155, "", "WHAT THE COURIER REFUSES", "")
	ask := box{ref: typeRef{statusPackage, "AskSave"}, layer: 1, x: 30, y: 70, w: 360, nameWidth: 90, rows: []row{
		{name: "To"}, {name: abilityField}, {name: "DC"}, {name: "For"}, {name: "DCFrom"},
	}}
	door := box{ref: typeRef{rs, "doorSave"}, layer: 4, x: 440, y: 70, w: 330, nameWidth: 90, rows: []row{
		{name: "Saver"}, {name: abilityField}, {name: "DC"}, {name: "By"}, {name: "Dice"},
	}}
	back := box{kind: noteBox, title: "Fired back", layer: 4, x: 820, y: 70, w: 410, nameWidth: 90, rows: []row{
		{name: "Subject", value: "save_result"}, {name: withField, value: "for, save"},
		{name: "At", value: "the status that asked, alone"},
		{name: "Answer", value: "a failed save ends it and its link"},
	}}
	refuse := box{kind: noteBox, title: "A missing fact", layer: 5, x: 30, y: 310, w: 1200, nameWidth: 160, rows: []row{
		{name: "Effect or ending", value: "a When that reads a fact the event leaves out refuses the firing"},
		{name: "Never", value: "read as false: nothing is heard and nothing is given"},
	}}
	f.boxes = []box{ask, door, back, refuse}
	f.curve(ask.titleRight(), door.titleLeft(), "4")
	f.curve(door.titleRight(), back.titleLeft(), "4")
	return f
}
