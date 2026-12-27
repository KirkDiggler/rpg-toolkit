package main

const givingClaim = "A giving is an id and what fills its holes; Give refuses in words, and what is held is saved as Data, " +
	"which Load gives again; a second giving does what the status's Again says."

const (
	statusField   = "Status"
	statusPackage = "rulebooks/dnd5e/status"
	againName     = "Again"
)

func aGiving() figure {
	f := figure{name: "a-giving", file: "docs/architecture/draw/a_giving.go", claim: givingClaim, width: 1260, height: 700}
	f.band(1, 10, 20, 1240, 195, "", "ONE GIVING", statusPackage)
	f.band(3, 10, 230, 1240, 210, "", "SAVED, AND GIVEN AGAIN AT LOAD", "")
	f.band(2, 14, 455, 1232, 225, "", "WHEN THE SAME STATUS IS GIVEN AGAIN", "")
	in := box{ref: typeRef{statusPackage, "GiveInput"}, layer: 1, x: 30, y: 70, w: 300, nameWidth: 80, rows: []row{
		{name: "ID"}, {name: withField},
	}}
	out := box{ref: typeRef{statusPackage, "GiveOutput"}, layer: 1, x: 390, y: 70, w: 300, nameWidth: 80, rows: []row{
		{name: statusField},
	}}
	refused := box{kind: noteBox, title: "What Give refuses with", layer: 1, x: 750, y: 70, w: 480, nameWidth: 140, rows: []row{
		{name: "ErrNotInGame", value: "no status called that on the list"},
		{name: "ErrBroken", value: "on the list, does not compile"},
		{name: "ErrNothingGiven", value: "a hole only a giving fills"},
		{name: "ErrCannotRead", value: "anything else, in its own words"},
	}}
	data := box{ref: typeRef{statusPackage, "Data"}, layer: 3, x: 30, y: 280, w: 300, nameWidth: 80, rows: []row{
		{name: "ID"}, {name: "Link"}, {name: withField}, {name: "Have"}, {name: "Marks"},
	}}
	load := box{ref: typeRef{statusPackage, "LoadInput"}, layer: 3, x: 390, y: 280, w: 300, nameWidth: 80, rows: []row{
		{name: "Saved"},
	}}
	loaded := box{ref: typeRef{statusPackage, "LoadOutput"}, layer: 3, x: 750, y: 280, w: 480, nameWidth: 80, rows: []row{
		{name: statusField},
	}}
	again := box{kind: constantsBox, ref: typeRef{statusPackage, againName}, layer: 2, x: 30, y: 505, w: 300, nameWidth: 140, rows: []row{
		{name: "AgainRefused"}, {name: "AgainStartsOver"}, {name: "AgainStacks"}, {name: "AgainOneApplies"},
	}}
	secondGiving := box{kind: noteBox, title: "What a second giving does", layer: 2, x: 390, y: 505, w: 840, nameWidth: 110, rows: []row{
		{name: "refused", value: "refused in words before anything is paid (RefusesGiving)"},
		{name: "starts over", value: "every copy held ends; it is given again"},
		{name: "stacks", value: "held beside the first; both count"},
		{name: "one applies", value: "held beside the first; only the first counts"},
	}}
	f.boxes = []box{in, out, refused, data, load, loaded, again, secondGiving}
	f.curve(in.titleRight(), out.titleLeft(), "1")
	f.curve(data.titleRight(), load.titleLeft(), "3")
	f.curve(load.titleRight(), loaded.titleLeft(), "3")
	f.curve(again.titleRight(), secondGiving.titleLeft(), "2")
	return f
}
